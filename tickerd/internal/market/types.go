// Package market defines the core domain types shared across the tickerd worker:
// the asset taxonomy, price observations, and corporate actions. These types are
// deliberately free of provider- or storage-specific detail so that every layer
// (ingest, snapshot, scoring) speaks the same vocabulary.
package market

import "time"

// Symbol is a provider-agnostic ticker, e.g. "NVDA", "SPY", "BTC". Crypto symbols
// are the base asset only; the trading venue is carried separately on the asset
// record (see the plan's primary_venue rule), never baked into the symbol.
type Symbol string

// Class is the asset taxonomy the scoring engine reasons about. It drives both the
// benchmark mapping and the class-level volatility normaliser (σ_c). It is distinct
// from Section, which is a per-contest game-design bucket derived from Class + vol.
type Class string

const (
	LargeCapStock Class = "large_cap_stock"
	MidCapStock   Class = "mid_cap_stock"
	SectorETF     Class = "sector_etf"
	BroadETF      Class = "broad_etf"
	LargeCrypto   Class = "large_crypto"
	AltCrypto     Class = "alt_crypto"
)

// Valid reports whether c is a known class.
func (c Class) Valid() bool {
	switch c {
	case LargeCapStock, MidCapStock, SectorETF, BroadETF, LargeCrypto, AltCrypto:
		return true
	default:
		return false
	}
}

// IsCrypto reports whether the class trades 24/7 rather than on an exchange session.
func (c Class) IsCrypto() bool { return c == LargeCrypto || c == AltCrypto }

// Section is the role bucket a pick occupies within a contest team. Assignment is
// computed from Class and the asset's trailing-volatility tier, then frozen per
// contest. See the plan's §6 (Sections).
type Section string

const (
	Anchor   Section = "anchor"
	Striker  Section = "striker"
	Wildcard Section = "wildcard"
)

// Quote is a single point-in-time price observation. Used by the live plane; never
// by settlement (settlement reads Bar.AdjClose from immutable snapshots instead).
type Quote struct {
	Symbol Symbol
	Price  float64
	At     time.Time
	Source string // provider name, for provenance
}

// Bar is one OHLCV daily bar. AdjClose is split- and dividend-adjusted and is the
// ONLY price the scoring engine is permitted to read — Close is retained for audit
// and for detecting late-applied corporate actions, but scoring never uses it.
type Bar struct {
	Symbol   Symbol
	Date     time.Time // session date at 00:00 in the exchange's local zone
	Open     float64
	High     float64
	Low      float64
	Close    float64 // raw close — audit only
	AdjClose float64 // adjusted close — the scoring input
	Volume   int64
	Source   string
}

// Trade is a single executed trade off a streaming feed. Live plane only.
type Trade struct {
	Symbol Symbol
	Price  float64
	Size   float64
	At     time.Time
	Source string
}

// ActionType enumerates the corporate actions that force a price adjustment.
type ActionType string

const (
	Split    ActionType = "split"
	Dividend ActionType = "dividend"
)

// CorporateAction records a split or dividend. A 10:1 split is Ratio=10; a $0.24
// dividend is Amount=0.24. These are what make raw Close diverge from AdjClose, and
// mishandling them is the plan's documented #1 correctness trap.
type CorporateAction struct {
	Symbol Symbol
	ExDate time.Time
	Type   ActionType
	Ratio  float64 // for splits: new shares per old share
	Amount float64 // for dividends: cash per share
	Source string
}
