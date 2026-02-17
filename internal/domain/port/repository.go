// Package port defines the ports (interfaces) for the hexagonal architecture.
package port

import (
	"context"

	"github.com/raphaeltorquat0/iptu-agent/internal/domain/entity"
)

// PropertyRepository defines the interface for property data access.
// This is a driven port (infrastructure side).
type PropertyRepository interface {
	// GetByInscricao retrieves a property by its IPTU inscription number.
	GetByInscricao(ctx context.Context, inscricao string) (*entity.Property, error)

	// SearchByAddress searches properties by address components.
	SearchByAddress(ctx context.Context, query AddressQuery) (*entity.SearchResult, error)

	// SearchByGeo searches properties within a geographic radius.
	SearchByGeo(ctx context.Context, query GeoQuery) (*entity.SearchResult, error)

	// GetMarketAnalysis returns market analysis for a neighborhood.
	GetMarketAnalysis(ctx context.Context, neighborhood string) (*entity.MarketAnalysis, error)
}

// AddressQuery represents address search parameters.
type AddressQuery struct {
	Street       string
	Number       string
	Neighborhood string
	Page         int
	PerPage      int
}

// GeoQuery represents geographic search parameters.
type GeoQuery struct {
	Latitude     float64
	Longitude    float64
	RadiusMeters int
	Page         int
	PerPage      int
}

// Validate validates the geo query parameters.
func (q GeoQuery) Validate() error {
	if q.Latitude == 0 || q.Longitude == 0 {
		return ErrInvalidCoordinates
	}
	if q.RadiusMeters <= 0 {
		return ErrInvalidRadius
	}
	return nil
}

// CacheRepository defines the interface for caching.
type CacheRepository interface {
	// Get retrieves a cached value.
	Get(ctx context.Context, key string) ([]byte, error)

	// Set stores a value in cache with TTL.
	Set(ctx context.Context, key string, value []byte, ttlSeconds int) error

	// Delete removes a cached value.
	Delete(ctx context.Context, key string) error
}
