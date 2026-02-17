// Package service contains domain services with business logic.
package service

import (
	"context"
	"fmt"

	"github.com/raphaeltorquat0/iptu-agent/internal/domain/entity"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
)

// PropertyService provides business logic for property operations.
type PropertyService struct {
	repo port.PropertyRepository
}

// NewPropertyService creates a new PropertyService.
func NewPropertyService(repo port.PropertyRepository) *PropertyService {
	return &PropertyService{repo: repo}
}

// GetProperty retrieves a single property by inscription.
func (s *PropertyService) GetProperty(ctx context.Context, inscricao string) (*entity.Property, error) {
	if inscricao == "" {
		return nil, ErrEmptyInscricao
	}

	prop, err := s.repo.GetByInscricao(ctx, inscricao)
	if err != nil {
		return nil, fmt.Errorf("get property %s: %w", inscricao, err)
	}

	return prop, nil
}

// SearchByAddress searches properties by address.
func (s *PropertyService) SearchByAddress(ctx context.Context, query port.AddressQuery) (*entity.SearchResult, error) {
	if query.Street == "" && query.Neighborhood == "" {
		return nil, ErrEmptySearchQuery
	}

	// Apply defaults
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PerPage <= 0 {
		query.PerPage = 10
	}
	if query.PerPage > 100 {
		query.PerPage = 100
	}

	result, err := s.repo.SearchByAddress(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("search by address: %w", err)
	}

	return result, nil
}

// SearchByGeo searches properties by geographic location.
func (s *PropertyService) SearchByGeo(ctx context.Context, query port.GeoQuery) (*entity.SearchResult, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}

	// Apply defaults and limits
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PerPage <= 0 {
		query.PerPage = 10
	}
	if query.PerPage > 100 {
		query.PerPage = 100
	}
	if query.RadiusMeters > MaxSearchRadiusMeters {
		query.RadiusMeters = MaxSearchRadiusMeters
	}

	result, err := s.repo.SearchByGeo(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("search by geo: %w", err)
	}

	return result, nil
}

// GetMarketAnalysis returns market analysis for a neighborhood.
func (s *PropertyService) GetMarketAnalysis(ctx context.Context, neighborhood string) (*entity.MarketAnalysis, error) {
	if neighborhood == "" {
		return nil, ErrEmptyNeighborhood
	}

	analysis, err := s.repo.GetMarketAnalysis(ctx, neighborhood)
	if err != nil {
		return nil, fmt.Errorf("get market analysis for %s: %w", neighborhood, err)
	}

	// Enrich with classification
	analysis.Classification = entity.ClassifyMarket(float64(analysis.AverageSquareMeter))

	return analysis, nil
}

// CompareProperties compares multiple properties.
func (s *PropertyService) CompareProperties(ctx context.Context, inscricoes []string) (*ComparisonResult, error) {
	if len(inscricoes) < MinCompareProperties {
		return nil, ErrTooFewProperties
	}
	if len(inscricoes) > MaxCompareProperties {
		return nil, ErrTooManyProperties
	}

	result := &ComparisonResult{
		Properties: make([]entity.Property, 0, len(inscricoes)),
		Errors:     make(map[string]string),
	}

	var values []float64

	for _, inscricao := range inscricoes {
		prop, err := s.repo.GetByInscricao(ctx, inscricao)
		if err != nil {
			result.Errors[inscricao] = err.Error()
			continue
		}

		result.Properties = append(result.Properties, *prop)
		values = append(values, float64(prop.Valuation.VenalValue))
	}

	if len(values) < MinCompareProperties {
		return result, ErrInsufficientData
	}

	// Calculate statistics
	result.Statistics = calculateStatistics(values)

	return result, nil
}

// ComparisonResult holds property comparison data.
type ComparisonResult struct {
	Properties []entity.Property
	Errors     map[string]string
	Statistics ComparisonStatistics
}

// ComparisonStatistics holds comparison statistics.
type ComparisonStatistics struct {
	MinValue      entity.Money
	MaxValue      entity.Money
	AverageValue  entity.Money
	ValueSpread   float64 // Percentage difference between min and max
}

func calculateStatistics(values []float64) ComparisonStatistics {
	if len(values) == 0 {
		return ComparisonStatistics{}
	}

	min, max, sum := values[0], values[0], 0.0

	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		sum += v
	}

	avg := sum / float64(len(values))
	spread := 0.0
	if min > 0 {
		spread = ((max - min) / min) * 100
	}

	return ComparisonStatistics{
		MinValue:     entity.Money(min),
		MaxValue:     entity.Money(max),
		AverageValue: entity.Money(avg),
		ValueSpread:  spread,
	}
}
