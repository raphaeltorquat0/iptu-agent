package entity

import (
	"testing"
)

func TestAddress_FullAddress(t *testing.T) {
	tests := []struct {
		name    string
		address Address
		want    string
	}{
		{
			name: "complete address",
			address: Address{
				Street:       "Avenida Paulista",
				Number:       "1500",
				Complement:   "Sala 101",
				Neighborhood: "Bela Vista",
				City:         "São Paulo",
				State:        "SP",
			},
			want: "Avenida Paulista, 1500 - Sala 101, Bela Vista - São Paulo/SP",
		},
		{
			name: "address without complement",
			address: Address{
				Street:       "Rua Augusta",
				Number:       "2000",
				Neighborhood: "Consolação",
				City:         "São Paulo",
				State:        "SP",
			},
			want: "Rua Augusta, 2000, Consolação - São Paulo/SP",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.address.FullAddress(); got != tt.want {
				t.Errorf("FullAddress() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAddress_ShortAddress(t *testing.T) {
	addr := Address{
		Street:       "Avenida Paulista",
		Number:       "1500",
		Neighborhood: "Bela Vista",
	}

	want := "Avenida Paulista, 1500 - Bela Vista"
	if got := addr.ShortAddress(); got != want {
		t.Errorf("ShortAddress() = %v, want %v", got, want)
	}
}

func TestMoney_String(t *testing.T) {
	tests := []struct {
		name  string
		money Money
		want  string
	}{
		{"zero", Money(0), "R$ 0.00"},
		{"integer", Money(1000), "R$ 1000.00"},
		{"decimal", Money(1234.56), "R$ 1234.56"},
		{"large", Money(1500000), "R$ 1500000.00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.money.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestArea_TotalArea(t *testing.T) {
	tests := []struct {
		name string
		area Area
		want float64
	}{
		{
			name: "with building",
			area: Area{Land: 500, Built: 200},
			want: 200,
		},
		{
			name: "land only",
			area: Area{Land: 500, Built: 0},
			want: 500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.area.TotalArea(); got != tt.want {
				t.Errorf("TotalArea() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGeoLocation_IsValid(t *testing.T) {
	tests := []struct {
		name string
		geo  *GeoLocation
		want bool
	}{
		{
			name: "valid coordinates",
			geo:  &GeoLocation{Latitude: -23.5614, Longitude: -46.6558},
			want: true,
		},
		{
			name: "zero latitude",
			geo:  &GeoLocation{Latitude: 0, Longitude: -46.6558},
			want: false,
		},
		{
			name: "zero longitude",
			geo:  &GeoLocation{Latitude: -23.5614, Longitude: 0},
			want: false,
		},
		{
			name: "nil",
			geo:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.geo.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClassifyMarket(t *testing.T) {
	tests := []struct {
		avgM2 float64
		want  MarketClassification
	}{
		{25000, MarketClassificationLuxury},
		{18000, MarketClassificationHigh},
		{12000, MarketClassificationMediumHigh},
		{6000, MarketClassificationMedium},
		{3000, MarketClassificationEconomic},
	}

	for _, tt := range tests {
		t.Run(string(tt.want), func(t *testing.T) {
			if got := ClassifyMarket(tt.avgM2); got != tt.want {
				t.Errorf("ClassifyMarket(%v) = %v, want %v", tt.avgM2, got, tt.want)
			}
		})
	}
}

func TestSearchResult_HasMore(t *testing.T) {
	tests := []struct {
		name   string
		result SearchResult
		want   bool
	}{
		{
			name:   "has more pages",
			result: SearchResult{Total: 100, Page: 1, PerPage: 10},
			want:   true,
		},
		{
			name:   "last page",
			result: SearchResult{Total: 10, Page: 1, PerPage: 10},
			want:   false,
		},
		{
			name:   "empty result",
			result: SearchResult{Total: 0, Page: 1, PerPage: 10},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.HasMore(); got != tt.want {
				t.Errorf("HasMore() = %v, want %v", got, tt.want)
			}
		})
	}
}
