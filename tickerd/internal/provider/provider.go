// Package provider defines the single interface every market-data source sits
// behind. Swapping Finnhub for Polygon, or adding a crypto venue, is an
// implementation of this interface plus a config change — never a change to
// ingest, snapshot, or scoring code. Every price a provider returns carries its
// own Source, so provenance survives all the way into the database.
package provider

import (
	"context"
	"time"

	"github.com/vandan08/StockSimulator/tickerd/internal/market"
)

// Capabilities declares which operations a given provider actually supports, so
// the ingest layer can route work to a provider that can serve it rather than
// discovering a gap at runtime. A free equities feed and a crypto venue support
// different subsets.
type Capabilities struct {
	Quotes           bool
	DailyBars        bool
	CorporateActions bool
	StreamTrades     bool
}

// MarketDataProvider is the contract for a data source. Implementations must be
// safe for concurrent use: the ingest singleton calls them from multiple
// goroutines. Every method must honour ctx cancellation and deadlines.
type MarketDataProvider interface {
	// Name is the stable provider identifier stored as Source on every row it
	// produces, e.g. "finnhub", "twelvedata", "binance".
	Name() string

	// Quote returns the latest available quote for one symbol. Live plane.
	Quote(ctx context.Context, sym market.Symbol) (market.Quote, error)

	// DailyBars returns adjusted daily bars in [from, to], ascending by date.
	DailyBars(ctx context.Context, sym market.Symbol, from, to time.Time) ([]market.Bar, error)

	// CorporateActions returns splits and dividends with ex-dates in [from, to].
	CorporateActions(ctx context.Context, sym market.Symbol, from, to time.Time) ([]market.CorporateAction, error)

	// StreamTrades subscribes to live trades for syms and emits them on out until
	// ctx is cancelled. It reconnects internally on transient failures and returns
	// a non-nil error only on unrecoverable ones. Callers must drain out.
	StreamTrades(ctx context.Context, syms []market.Symbol, out chan<- market.Trade) error

	// Capabilities reports which of the above are supported.
	Capabilities() Capabilities
}
