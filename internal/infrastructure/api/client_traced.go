package api

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphaeltorquat0/iptu-agent/internal/domain/entity"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
)

// TracedClient wraps a PropertyRepository with logging and metrics.
type TracedClient struct {
	inner  port.PropertyRepository
	logger *slog.Logger
}

// NewTracedClient creates a new traced client wrapper.
func NewTracedClient(inner port.PropertyRepository, logger *slog.Logger) *TracedClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &TracedClient{
		inner:  inner,
		logger: logger,
	}
}

// GetByInscricao retrieves a property with tracing.
func (c *TracedClient) GetByInscricao(ctx context.Context, inscricao string) (*entity.Property, error) {
	start := time.Now()
	logger := c.logger.With(
		"operation", "GetByInscricao",
		"inscricao", inscricao,
	)

	logger.DebugContext(ctx, "starting property lookup")

	prop, err := c.inner.GetByInscricao(ctx, inscricao)

	duration := time.Since(start)
	if err != nil {
		logger.ErrorContext(ctx, "property lookup failed",
			"duration_ms", duration.Milliseconds(),
			"error", err,
		)
		return nil, err
	}

	logger.InfoContext(ctx, "property lookup succeeded",
		"duration_ms", duration.Milliseconds(),
		"neighborhood", prop.Address.Neighborhood,
	)

	return prop, nil
}

// SearchByAddress searches with tracing.
func (c *TracedClient) SearchByAddress(ctx context.Context, query port.AddressQuery) (*entity.SearchResult, error) {
	start := time.Now()
	logger := c.logger.With(
		"operation", "SearchByAddress",
		"street", query.Street,
		"neighborhood", query.Neighborhood,
	)

	logger.DebugContext(ctx, "starting address search")

	result, err := c.inner.SearchByAddress(ctx, query)

	duration := time.Since(start)
	if err != nil {
		logger.ErrorContext(ctx, "address search failed",
			"duration_ms", duration.Milliseconds(),
			"error", err,
		)
		return nil, err
	}

	logger.InfoContext(ctx, "address search succeeded",
		"duration_ms", duration.Milliseconds(),
		"total_results", result.Total,
	)

	return result, nil
}

// SearchByGeo searches with tracing.
func (c *TracedClient) SearchByGeo(ctx context.Context, query port.GeoQuery) (*entity.SearchResult, error) {
	start := time.Now()
	logger := c.logger.With(
		"operation", "SearchByGeo",
		"lat", query.Latitude,
		"lng", query.Longitude,
		"radius_m", query.RadiusMeters,
	)

	logger.DebugContext(ctx, "starting geo search")

	result, err := c.inner.SearchByGeo(ctx, query)

	duration := time.Since(start)
	if err != nil {
		logger.ErrorContext(ctx, "geo search failed",
			"duration_ms", duration.Milliseconds(),
			"error", err,
		)
		return nil, err
	}

	logger.InfoContext(ctx, "geo search succeeded",
		"duration_ms", duration.Milliseconds(),
		"total_results", result.Total,
	)

	return result, nil
}

// GetMarketAnalysis retrieves analysis with tracing.
func (c *TracedClient) GetMarketAnalysis(ctx context.Context, neighborhood string) (*entity.MarketAnalysis, error) {
	start := time.Now()
	logger := c.logger.With(
		"operation", "GetMarketAnalysis",
		"neighborhood", neighborhood,
	)

	logger.DebugContext(ctx, "starting market analysis")

	analysis, err := c.inner.GetMarketAnalysis(ctx, neighborhood)

	duration := time.Since(start)
	if err != nil {
		logger.ErrorContext(ctx, "market analysis failed",
			"duration_ms", duration.Milliseconds(),
			"error", err,
		)
		return nil, err
	}

	logger.InfoContext(ctx, "market analysis succeeded",
		"duration_ms", duration.Milliseconds(),
		"total_properties", analysis.TotalProperties,
		"classification", analysis.Classification,
	)

	return analysis, nil
}

// Ensure TracedClient implements PropertyRepository.
var _ port.PropertyRepository = (*TracedClient)(nil)
