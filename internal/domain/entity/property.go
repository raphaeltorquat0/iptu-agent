// Package entity contains domain entities and value objects.
package entity

import (
	"fmt"
	"time"
)

// Property represents an IPTU property record.
type Property struct {
	Inscricao         string
	Address           Address
	Area              Area
	Valuation         Valuation
	Classification    Classification
	Location          *GeoLocation
	ReferenceYear     int
	LastUpdated       time.Time
}

// Address represents a property address.
type Address struct {
	Street       string
	Number       string
	Complement   string
	Neighborhood string
	ZipCode      string
	City         string
	State        string
}

// FullAddress returns formatted full address.
func (a Address) FullAddress() string {
	addr := fmt.Sprintf("%s, %s", a.Street, a.Number)
	if a.Complement != "" {
		addr += " - " + a.Complement
	}
	addr += fmt.Sprintf(", %s - %s/%s", a.Neighborhood, a.City, a.State)
	return addr
}

// ShortAddress returns a short formatted address.
func (a Address) ShortAddress() string {
	return fmt.Sprintf("%s, %s - %s", a.Street, a.Number, a.Neighborhood)
}

// Area represents property areas in square meters.
type Area struct {
	Land     float64
	Built    float64
}

// TotalArea returns the total area (land if no building).
func (a Area) TotalArea() float64 {
	if a.Built > 0 {
		return a.Built
	}
	return a.Land
}

// Valuation represents property valuation data.
type Valuation struct {
	VenalValue    Money
	TaxValue      Money
	SquareMeter   Money
}

// Money represents a monetary value in BRL.
type Money float64

// String returns formatted currency string.
func (m Money) String() string {
	return fmt.Sprintf("R$ %.2f", float64(m))
}

// Classification represents property classification.
type Classification struct {
	Type            PropertyType
	Usage           string
	Standard        string
}

// PropertyType represents the type of property.
type PropertyType string

const (
	PropertyTypeResidential PropertyType = "residential"
	PropertyTypeCommercial  PropertyType = "commercial"
	PropertyTypeMixed       PropertyType = "mixed"
	PropertyTypeIndustrial  PropertyType = "industrial"
	PropertyTypeLand        PropertyType = "land"
)

// GeoLocation represents geographic coordinates.
type GeoLocation struct {
	Latitude  float64
	Longitude float64
}

// IsValid checks if coordinates are valid.
func (g *GeoLocation) IsValid() bool {
	if g == nil {
		return false
	}
	return g.Latitude != 0 && g.Longitude != 0
}

// MarketAnalysis represents neighborhood market analysis.
type MarketAnalysis struct {
	Neighborhood        string
	TotalProperties     int
	AverageVenalValue   Money
	AverageSquareMeter  Money
	MinValue            Money
	MaxValue            Money
	StandardDeviation   Money
	ResidentialPercent  float64
	CommercialPercent   float64
	Classification      MarketClassification
}

// MarketClassification represents market tier.
type MarketClassification string

const (
	MarketClassificationLuxury     MarketClassification = "luxury"
	MarketClassificationHigh       MarketClassification = "high"
	MarketClassificationMediumHigh MarketClassification = "medium_high"
	MarketClassificationMedium     MarketClassification = "medium"
	MarketClassificationEconomic   MarketClassification = "economic"
)

// ClassifyMarket determines market classification from average price/m2.
func ClassifyMarket(avgM2 float64) MarketClassification {
	switch {
	case avgM2 > 20000:
		return MarketClassificationLuxury
	case avgM2 > 15000:
		return MarketClassificationHigh
	case avgM2 > 8000:
		return MarketClassificationMediumHigh
	case avgM2 > 4000:
		return MarketClassificationMedium
	default:
		return MarketClassificationEconomic
	}
}

// SearchResult represents a paginated search result.
type SearchResult struct {
	Properties []Property
	Total      int
	Page       int
	PerPage    int
}

// HasMore returns true if there are more pages.
func (r SearchResult) HasMore() bool {
	return r.Page*r.PerPage < r.Total
}
