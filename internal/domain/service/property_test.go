package service

import (
	"context"
	"errors"
	"testing"

	"github.com/raphaeltorquat0/iptu-agent/internal/domain/entity"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
)

// mockRepository is a mock implementation for testing.
type mockRepository struct {
	properties     map[string]*entity.Property
	searchResults  *entity.SearchResult
	marketAnalysis *entity.MarketAnalysis
	err            error
}

func (m *mockRepository) GetByInscricao(_ context.Context, inscricao string) (*entity.Property, error) {
	if m.err != nil {
		return nil, m.err
	}
	if prop, ok := m.properties[inscricao]; ok {
		return prop, nil
	}
	return nil, errors.New("not found")
}

func (m *mockRepository) SearchByAddress(_ context.Context, _ port.AddressQuery) (*entity.SearchResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.searchResults, nil
}

func (m *mockRepository) SearchByGeo(_ context.Context, _ port.GeoQuery) (*entity.SearchResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.searchResults, nil
}

func (m *mockRepository) GetMarketAnalysis(_ context.Context, _ string) (*entity.MarketAnalysis, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.marketAnalysis, nil
}

func TestPropertyService_GetProperty(t *testing.T) {
	testProp := &entity.Property{
		Inscricao: "045.123.0001-5",
		Address: entity.Address{
			Street:       "Avenida Paulista",
			Number:       "1500",
			Neighborhood: "Bela Vista",
		},
	}

	tests := []struct {
		name       string
		inscricao  string
		repo       *mockRepository
		wantErr    bool
		wantErrMsg string
	}{
		{
			name:      "success",
			inscricao: "045.123.0001-5",
			repo: &mockRepository{
				properties: map[string]*entity.Property{
					"045.123.0001-5": testProp,
				},
			},
			wantErr: false,
		},
		{
			name:       "empty inscription",
			inscricao:  "",
			repo:       &mockRepository{},
			wantErr:    true,
			wantErrMsg: "inscription number is required",
		},
		{
			name:      "not found",
			inscricao: "999.999.9999-9",
			repo: &mockRepository{
				properties: map[string]*entity.Property{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewPropertyService(tt.repo)
			got, err := svc.GetProperty(context.Background(), tt.inscricao)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				if tt.wantErrMsg != "" && err.Error() != tt.wantErrMsg {
					t.Errorf("error = %v, want %v", err.Error(), tt.wantErrMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if got.Inscricao != tt.inscricao {
				t.Errorf("Inscricao = %v, want %v", got.Inscricao, tt.inscricao)
			}
		})
	}
}

func TestPropertyService_SearchByAddress(t *testing.T) {
	tests := []struct {
		name    string
		query   port.AddressQuery
		repo    *mockRepository
		wantErr bool
	}{
		{
			name: "success with street",
			query: port.AddressQuery{
				Street: "Avenida Paulista",
			},
			repo: &mockRepository{
				searchResults: &entity.SearchResult{
					Total:      1,
					Page:       1,
					PerPage:    10,
					Properties: []entity.Property{},
				},
			},
			wantErr: false,
		},
		{
			name: "success with neighborhood",
			query: port.AddressQuery{
				Neighborhood: "Jardins",
			},
			repo: &mockRepository{
				searchResults: &entity.SearchResult{
					Total: 5,
				},
			},
			wantErr: false,
		},
		{
			name:    "empty query",
			query:   port.AddressQuery{},
			repo:    &mockRepository{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewPropertyService(tt.repo)
			_, err := svc.SearchByAddress(context.Background(), tt.query)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPropertyService_SearchByGeo(t *testing.T) {
	tests := []struct {
		name    string
		query   port.GeoQuery
		wantErr bool
	}{
		{
			name: "valid query",
			query: port.GeoQuery{
				Latitude:     -23.5614,
				Longitude:    -46.6558,
				RadiusMeters: 500,
			},
			wantErr: false,
		},
		{
			name: "invalid coordinates",
			query: port.GeoQuery{
				Latitude:     0,
				Longitude:    -46.6558,
				RadiusMeters: 500,
			},
			wantErr: true,
		},
		{
			name: "radius too large - should be capped",
			query: port.GeoQuery{
				Latitude:     -23.5614,
				Longitude:    -46.6558,
				RadiusMeters: 5000,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{
				searchResults: &entity.SearchResult{Total: 0},
			}
			svc := NewPropertyService(repo)
			_, err := svc.SearchByGeo(context.Background(), tt.query)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPropertyService_GetMarketAnalysis(t *testing.T) {
	tests := []struct {
		name         string
		neighborhood string
		repo         *mockRepository
		wantErr      bool
	}{
		{
			name:         "success",
			neighborhood: "Jardins",
			repo: &mockRepository{
				marketAnalysis: &entity.MarketAnalysis{
					Neighborhood:       "Jardins",
					TotalProperties:    1000,
					AverageSquareMeter: 18000,
				},
			},
			wantErr: false,
		},
		{
			name:         "empty neighborhood",
			neighborhood: "",
			repo:         &mockRepository{},
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewPropertyService(tt.repo)
			result, err := svc.GetMarketAnalysis(context.Background(), tt.neighborhood)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result.Classification == "" {
				t.Error("expected classification to be set")
			}
		})
	}
}

func TestPropertyService_CompareProperties(t *testing.T) {
	props := map[string]*entity.Property{
		"001": {Inscricao: "001", Valuation: entity.Valuation{VenalValue: 1000000}},
		"002": {Inscricao: "002", Valuation: entity.Valuation{VenalValue: 2000000}},
		"003": {Inscricao: "003", Valuation: entity.Valuation{VenalValue: 3000000}},
	}

	tests := []struct {
		name       string
		inscricoes []string
		wantErr    bool
	}{
		{
			name:       "valid comparison",
			inscricoes: []string{"001", "002", "003"},
			wantErr:    false,
		},
		{
			name:       "too few properties",
			inscricoes: []string{"001"},
			wantErr:    true,
		},
		{
			name:       "too many properties",
			inscricoes: []string{"001", "002", "003", "004", "005", "006"},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{properties: props}
			svc := NewPropertyService(repo)
			result, err := svc.CompareProperties(context.Background(), tt.inscricoes)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(result.Properties) == 0 {
					t.Error("expected properties in result")
				}
				if result.Statistics.MinValue == 0 {
					t.Error("expected statistics to be calculated")
				}
			}
		})
	}
}
