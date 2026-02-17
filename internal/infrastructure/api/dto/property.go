// Package dto contains Data Transfer Objects for API communication.
package dto

import (
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/entity"
)

// PropertyResponse represents the API response for a single property.
type PropertyResponse struct {
	Inscricao         string  `json:"inscricao"`
	Endereco          string  `json:"endereco"`
	Numero            string  `json:"numero"`
	Complemento       string  `json:"complemento,omitempty"`
	Bairro            string  `json:"bairro"`
	CEP               string  `json:"cep"`
	Cidade            string  `json:"cidade,omitempty"`
	Estado            string  `json:"estado,omitempty"`
	AreaTerreno       float64 `json:"area_terreno"`
	AreaConstruida    float64 `json:"area_construida"`
	ValorVenal        float64 `json:"valor_venal"`
	ValorVenalRef     int     `json:"valor_venal_referencia,omitempty"`
	ValorIPTU         float64 `json:"valor_iptu"`
	AnoExercicio      int     `json:"ano_exercicio"`
	TipoImovel        string  `json:"tipo_imovel"`
	UsoPrincipal      string  `json:"uso_principal,omitempty"`
	PadraoConstrutivo string  `json:"padrao_construtivo,omitempty"`
	Latitude          float64 `json:"latitude,omitempty"`
	Longitude         float64 `json:"longitude,omitempty"`
}

// ToEntity converts DTO to domain entity.
func (p *PropertyResponse) ToEntity() *entity.Property {
	prop := &entity.Property{
		Inscricao: p.Inscricao,
		Address: entity.Address{
			Street:       p.Endereco,
			Number:       p.Numero,
			Complement:   p.Complemento,
			Neighborhood: p.Bairro,
			ZipCode:      p.CEP,
			City:         defaultString(p.Cidade, "São Paulo"),
			State:        defaultString(p.Estado, "SP"),
		},
		Area: entity.Area{
			Land:  p.AreaTerreno,
			Built: p.AreaConstruida,
		},
		Valuation: entity.Valuation{
			VenalValue: entity.Money(p.ValorVenal),
			TaxValue:   entity.Money(p.ValorIPTU),
		},
		Classification: entity.Classification{
			Type:     mapPropertyType(p.TipoImovel),
			Usage:    p.UsoPrincipal,
			Standard: p.PadraoConstrutivo,
		},
		ReferenceYear: p.AnoExercicio,
	}

	// Calculate price per square meter
	if p.AreaConstruida > 0 {
		prop.Valuation.SquareMeter = entity.Money(p.ValorVenal / p.AreaConstruida)
	} else if p.AreaTerreno > 0 {
		prop.Valuation.SquareMeter = entity.Money(p.ValorVenal / p.AreaTerreno)
	}

	// Set geolocation if available
	if p.Latitude != 0 && p.Longitude != 0 {
		prop.Location = &entity.GeoLocation{
			Latitude:  p.Latitude,
			Longitude: p.Longitude,
		}
	}

	return prop
}

// SearchResponse represents a paginated search response.
type SearchResponse struct {
	Total      int                `json:"total"`
	Page       int                `json:"page"`
	PerPage    int                `json:"per_page"`
	Properties []PropertyResponse `json:"properties"`
}

// ToEntity converts search response to domain entity.
func (r *SearchResponse) ToEntity() *entity.SearchResult {
	result := &entity.SearchResult{
		Total:      r.Total,
		Page:       r.Page,
		PerPage:    r.PerPage,
		Properties: make([]entity.Property, len(r.Properties)),
	}

	for i, p := range r.Properties {
		result.Properties[i] = *p.ToEntity()
	}

	return result
}

// MarketAnalysisResponse represents market analysis API response.
type MarketAnalysisResponse struct {
	Bairro                string  `json:"bairro"`
	MediaValorVenal       float64 `json:"media_valor_venal"`
	MediaM2               float64 `json:"media_m2"`
	TotalImoveis          int     `json:"total_imoveis"`
	ValorMinimo           float64 `json:"valor_minimo"`
	ValorMaximo           float64 `json:"valor_maximo"`
	DesvioPadrao          float64 `json:"desvio_padrao"`
	PercentualResidencial float64 `json:"percentual_residencial"`
	PercentualComercial   float64 `json:"percentual_comercial"`
}

// ToEntity converts market analysis response to domain entity.
func (r *MarketAnalysisResponse) ToEntity() *entity.MarketAnalysis {
	return &entity.MarketAnalysis{
		Neighborhood:        r.Bairro,
		TotalProperties:     r.TotalImoveis,
		AverageVenalValue:   entity.Money(r.MediaValorVenal),
		AverageSquareMeter:  entity.Money(r.MediaM2),
		MinValue:            entity.Money(r.ValorMinimo),
		MaxValue:            entity.Money(r.ValorMaximo),
		StandardDeviation:   entity.Money(r.DesvioPadrao),
		ResidentialPercent:  r.PercentualResidencial,
		CommercialPercent:   r.PercentualComercial,
		Classification:      entity.ClassifyMarket(r.MediaM2),
	}
}

func mapPropertyType(t string) entity.PropertyType {
	switch t {
	case "Residencial", "residencial":
		return entity.PropertyTypeResidential
	case "Comercial", "comercial":
		return entity.PropertyTypeCommercial
	case "Misto", "misto":
		return entity.PropertyTypeMixed
	case "Industrial", "industrial":
		return entity.PropertyTypeIndustrial
	case "Terreno", "terreno":
		return entity.PropertyTypeLand
	default:
		return entity.PropertyTypeResidential
	}
}

func defaultString(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
