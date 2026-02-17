package api

import (
	"context"
	"testing"

	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
)

func TestMockClient_GetByInscricao(t *testing.T) {
	client := NewMockClient()
	ctx := context.Background()

	tests := []struct {
		name       string
		inscricao  string
		wantErr    bool
	}{
		{
			name:      "existing property",
			inscricao: "045.123.0001-5",
			wantErr:   false,
		},
		{
			name:      "non-existing property",
			inscricao: "999.999.9999-9",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prop, err := client.GetByInscricao(ctx, tt.inscricao)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if prop.Inscricao != tt.inscricao {
					t.Errorf("Inscricao = %v, want %v", prop.Inscricao, tt.inscricao)
				}
			}
		})
	}
}

func TestMockClient_SearchByAddress(t *testing.T) {
	client := NewMockClient()
	ctx := context.Background()

	tests := []struct {
		name      string
		query     port.AddressQuery
		wantCount int
	}{
		{
			name:      "search by street",
			query:     port.AddressQuery{Street: "Paulista"},
			wantCount: 1,
		},
		{
			name:      "search by neighborhood",
			query:     port.AddressQuery{Neighborhood: "Jardins"},
			wantCount: 2, // Oscar Freire and Alameda Santos
		},
		{
			name:      "search no results",
			query:     port.AddressQuery{Street: "NonExistent"},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := client.SearchByAddress(ctx, tt.query)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result.Total != tt.wantCount {
				t.Errorf("Total = %v, want %v", result.Total, tt.wantCount)
			}
		})
	}
}

func TestMockClient_SearchByGeo(t *testing.T) {
	client := NewMockClient()
	ctx := context.Background()

	// Search near Avenida Paulista
	result, err := client.SearchByGeo(ctx, port.GeoQuery{
		Latitude:     -23.5614,
		Longitude:    -46.6558,
		RadiusMeters: 1000,
	})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}

	if result.Total == 0 {
		t.Error("expected at least one result near Avenida Paulista")
	}
}

func TestMockClient_GetMarketAnalysis(t *testing.T) {
	client := NewMockClient()
	ctx := context.Background()

	tests := []struct {
		name         string
		neighborhood string
	}{
		{
			name:         "known neighborhood",
			neighborhood: "Jardins",
		},
		{
			name:         "unknown neighborhood returns mock data",
			neighborhood: "Mooca",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysis, err := client.GetMarketAnalysis(ctx, tt.neighborhood)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if analysis.Neighborhood != tt.neighborhood {
				t.Errorf("Neighborhood = %v, want %v", analysis.Neighborhood, tt.neighborhood)
			}

			if analysis.AverageSquareMeter == 0 {
				t.Error("expected non-zero average")
			}
		})
	}
}
