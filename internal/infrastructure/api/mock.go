// Package api provides the IPTU API client implementation.
package api

import (
	"context"
	"math/rand"
	"strings"

	"github.com/raphaeltorquat0/iptu-agent/internal/domain/entity"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
	pkgerrors "github.com/raphaeltorquat0/iptu-agent/pkg/errors"
)

// Ensure MockClient implements PropertyRepository.
var _ port.PropertyRepository = (*MockClient)(nil)

// MockClient is a mock implementation for development and testing.
type MockClient struct {
	properties map[string]*entity.Property
}

// NewMockClient creates a new mock client with sample data.
func NewMockClient() *MockClient {
	m := &MockClient{
		properties: make(map[string]*entity.Property),
	}
	m.loadSampleData()
	return m
}

func (m *MockClient) loadSampleData() {
	samples := []entity.Property{
		{
			Inscricao: "045.123.0001-5",
			Address: entity.Address{
				Street: "Avenida Paulista", Number: "1500",
				Neighborhood: "Bela Vista", ZipCode: "01310-100",
				City: "São Paulo", State: "SP",
			},
			Area:       entity.Area{Land: 500.0, Built: 1200.0},
			Valuation:  entity.Valuation{VenalValue: 15000000, TaxValue: 75000, SquareMeter: 12500},
			Classification: entity.Classification{Type: entity.PropertyTypeCommercial, Usage: "Escritório", Standard: "Alto"},
			Location:   &entity.GeoLocation{Latitude: -23.5614, Longitude: -46.6558},
			ReferenceYear: 2024,
		},
		{
			Inscricao: "045.123.0002-3",
			Address: entity.Address{
				Street: "Rua Oscar Freire", Number: "800",
				Neighborhood: "Jardins", ZipCode: "01426-001",
				City: "São Paulo", State: "SP",
			},
			Area:       entity.Area{Land: 300.0, Built: 450.0},
			Valuation:  entity.Valuation{VenalValue: 8500000, TaxValue: 42500, SquareMeter: 18889},
			Classification: entity.Classification{Type: entity.PropertyTypeCommercial, Usage: "Loja", Standard: "Alto"},
			Location:   &entity.GeoLocation{Latitude: -23.5665, Longitude: -46.6720},
			ReferenceYear: 2024,
		},
		{
			Inscricao: "045.123.0003-1",
			Address: entity.Address{
				Street: "Alameda Santos", Number: "1200",
				Neighborhood: "Jardins", ZipCode: "01418-100",
				City: "São Paulo", State: "SP",
			},
			Area:       entity.Area{Land: 200.0, Built: 150.0},
			Valuation:  entity.Valuation{VenalValue: 2800000, TaxValue: 14000, SquareMeter: 18667},
			Classification: entity.Classification{Type: entity.PropertyTypeResidential, Usage: "Apartamento", Standard: "Alto"},
			Location:   &entity.GeoLocation{Latitude: -23.5620, Longitude: -46.6590},
			ReferenceYear: 2024,
		},
		{
			Inscricao: "078.456.0001-2",
			Address: entity.Address{
				Street: "Rua Augusta", Number: "2500",
				Neighborhood: "Consolação", ZipCode: "01413-100",
				City: "São Paulo", State: "SP",
			},
			Area:       entity.Area{Land: 150.0, Built: 120.0},
			Valuation:  entity.Valuation{VenalValue: 1200000, TaxValue: 6000, SquareMeter: 10000},
			Classification: entity.Classification{Type: entity.PropertyTypeResidential, Usage: "Apartamento", Standard: "Médio"},
			Location:   &entity.GeoLocation{Latitude: -23.5530, Longitude: -46.6620},
			ReferenceYear: 2024,
		},
		{
			Inscricao: "089.789.0001-8",
			Address: entity.Address{
				Street: "Avenida Faria Lima", Number: "3000",
				Neighborhood: "Itaim Bibi", ZipCode: "04538-132",
				City: "São Paulo", State: "SP",
			},
			Area:       entity.Area{Land: 2000.0, Built: 15000.0},
			Valuation:  entity.Valuation{VenalValue: 180000000, TaxValue: 900000, SquareMeter: 12000},
			Classification: entity.Classification{Type: entity.PropertyTypeCommercial, Usage: "Torre Comercial", Standard: "Luxo"},
			Location:   &entity.GeoLocation{Latitude: -23.5870, Longitude: -46.6820},
			ReferenceYear: 2024,
		},
		{
			Inscricao: "032.111.0001-4",
			Address: entity.Address{
				Street: "Rua Haddock Lobo", Number: "595",
				Neighborhood: "Cerqueira César", ZipCode: "01414-001",
				City: "São Paulo", State: "SP",
			},
			Area:       entity.Area{Land: 250.0, Built: 200.0},
			Valuation:  entity.Valuation{VenalValue: 3500000, TaxValue: 17500, SquareMeter: 17500},
			Classification: entity.Classification{Type: entity.PropertyTypeResidential, Usage: "Casa", Standard: "Alto"},
			Location:   &entity.GeoLocation{Latitude: -23.5580, Longitude: -46.6680},
			ReferenceYear: 2024,
		},
	}

	for i := range samples {
		m.properties[samples[i].Inscricao] = &samples[i]
	}
}

// GetByInscricao retrieves a property by inscription number.
func (m *MockClient) GetByInscricao(_ context.Context, inscricao string) (*entity.Property, error) {
	if prop, ok := m.properties[inscricao]; ok {
		return prop, nil
	}
	return nil, pkgerrors.NotFoundError("property", inscricao)
}

// SearchByAddress searches properties by address.
func (m *MockClient) SearchByAddress(_ context.Context, query port.AddressQuery) (*entity.SearchResult, error) {
	var results []entity.Property

	street := strings.ToLower(query.Street)
	neighborhood := strings.ToLower(query.Neighborhood)

	for _, prop := range m.properties {
		match := true

		if street != "" && !strings.Contains(strings.ToLower(prop.Address.Street), street) {
			match = false
		}
		if query.Number != "" && prop.Address.Number != query.Number {
			match = false
		}
		if neighborhood != "" && !strings.Contains(strings.ToLower(prop.Address.Neighborhood), neighborhood) {
			match = false
		}

		if match {
			results = append(results, *prop)
		}
	}

	return &entity.SearchResult{
		Total:      len(results),
		Page:       1,
		PerPage:    10,
		Properties: results,
	}, nil
}

// SearchByGeo searches properties within a radius.
func (m *MockClient) SearchByGeo(_ context.Context, query port.GeoQuery) (*entity.SearchResult, error) {
	var results []entity.Property
	radiusDeg := float64(query.RadiusMeters) / 111000.0

	for _, prop := range m.properties {
		if prop.Location == nil {
			continue
		}

		dLat := abs(prop.Location.Latitude - query.Latitude)
		dLng := abs(prop.Location.Longitude - query.Longitude)

		if dLat <= radiusDeg && dLng <= radiusDeg {
			results = append(results, *prop)
		}
	}

	return &entity.SearchResult{
		Total:      len(results),
		Page:       1,
		PerPage:    10,
		Properties: results,
	}, nil
}

// GetMarketAnalysis returns market analysis for a neighborhood.
func (m *MockClient) GetMarketAnalysis(_ context.Context, neighborhood string) (*entity.MarketAnalysis, error) {
	neighborhoodLower := strings.ToLower(neighborhood)

	var total, residential, commercial int
	var sum, min, max float64 = 0, 999999999999, 0

	for _, prop := range m.properties {
		if strings.Contains(strings.ToLower(prop.Address.Neighborhood), neighborhoodLower) {
			total++
			m2 := float64(prop.Valuation.SquareMeter)
			sum += m2
			if m2 < min {
				min = m2
			}
			if m2 > max {
				max = m2
			}
			if prop.Classification.Type == entity.PropertyTypeResidential {
				residential++
			} else {
				commercial++
			}
		}
	}

	if total == 0 {
		// Return mock data for any neighborhood
		return &entity.MarketAnalysis{
			Neighborhood:        neighborhood,
			TotalProperties:     rand.Intn(5000) + 500,
			AverageVenalValue:   entity.Money(3000000 + rand.Intn(5000000)),
			AverageSquareMeter:  entity.Money(8000 + rand.Intn(12000)),
			MinValue:            entity.Money(500000 + rand.Intn(1000000)),
			MaxValue:            entity.Money(10000000 + rand.Intn(50000000)),
			StandardDeviation:   entity.Money(2000 + rand.Intn(3000)),
			ResidentialPercent:  float64(55 + rand.Intn(30)),
			CommercialPercent:   float64(15 + rand.Intn(30)),
			Classification:      entity.MarketClassificationMediumHigh,
		}, nil
	}

	avg := sum / float64(total)

	return &entity.MarketAnalysis{
		Neighborhood:        neighborhood,
		TotalProperties:     total,
		AverageVenalValue:   entity.Money(avg * 150),
		AverageSquareMeter:  entity.Money(avg),
		MinValue:            entity.Money(min * 100),
		MaxValue:            entity.Money(max * 200),
		StandardDeviation:   entity.Money((max - min) / 4),
		ResidentialPercent:  float64(residential) / float64(total) * 100,
		CommercialPercent:   float64(commercial) / float64(total) * 100,
		Classification:      entity.ClassifyMarket(avg),
	}, nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
