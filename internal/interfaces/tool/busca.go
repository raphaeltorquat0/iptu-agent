package tool

import (
	"fmt"

	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

// BuscaEnderecoInput is the input for address search.
type BuscaEnderecoInput struct {
	Logradouro string `json:"logradouro" jsonschema:"Nome da rua ou avenida (ex: Avenida Paulista)"`
	Numero     string `json:"numero,omitempty" jsonschema:"Número do imóvel"`
	Bairro     string `json:"bairro,omitempty" jsonschema:"Nome do bairro"`
}

// BuscaOutput is the output for search operations.
type BuscaOutput struct {
	Total    int              `json:"total"`
	Imoveis  []ConsultaOutput `json:"imoveis,omitempty"`
	Mensagem string           `json:"mensagem,omitempty"`
}

func (p *Provider) buscaEnderecoTool() (tool.Tool, error) {
	handler := func(ctx tool.Context, input BuscaEnderecoInput) (BuscaOutput, error) {
		result, err := p.svc.SearchByAddress(ctx, port.AddressQuery{
			Street:       input.Logradouro,
			Number:       input.Numero,
			Neighborhood: input.Bairro,
		})
		if err != nil {
			return BuscaOutput{
				Total:    0,
				Mensagem: err.Error(),
			}, nil
		}

		imoveis := make([]ConsultaOutput, 0, len(result.Properties))
		for _, prop := range result.Properties {
			imoveis = append(imoveis, ConsultaOutput{
				Encontrado:     true,
				Inscricao:      prop.Inscricao,
				Endereco:       prop.Address.ShortAddress(),
				Bairro:         prop.Address.Neighborhood,
				AreaTerreno:    prop.Area.Land,
				AreaConstruida: prop.Area.Built,
				ValorVenal:     prop.Valuation.VenalValue.String(),
				ValorIPTU:      prop.Valuation.TaxValue.String(),
				ValorM2:        prop.Valuation.SquareMeter.String(),
				TipoImovel:     string(prop.Classification.Type),
			})
		}

		return BuscaOutput{
			Total:    result.Total,
			Imoveis:  imoveis,
			Mensagem: fmt.Sprintf("Encontrados %d imóveis", result.Total),
		}, nil
	}

	return functiontool.New(functiontool.Config{
		Name:        "busca_iptu_endereco",
		Description: "Busca imóveis por endereço (logradouro, número e/ou bairro). Retorna lista de imóveis com dados de IPTU.",
	}, handler)
}

// BuscaGeoInput is the input for geo search.
type BuscaGeoInput struct {
	Latitude   float64 `json:"latitude" jsonschema:"Latitude do ponto central da busca"`
	Longitude  float64 `json:"longitude" jsonschema:"Longitude do ponto central da busca"`
	RaioMetros int     `json:"raio_metros" jsonschema:"Raio de busca em metros (máximo 1000)"`
}

func (p *Provider) buscaGeoTool() (tool.Tool, error) {
	handler := func(ctx tool.Context, input BuscaGeoInput) (BuscaOutput, error) {
		result, err := p.svc.SearchByGeo(ctx, port.GeoQuery{
			Latitude:     input.Latitude,
			Longitude:    input.Longitude,
			RadiusMeters: input.RaioMetros,
		})
		if err != nil {
			return BuscaOutput{
				Total:    0,
				Mensagem: err.Error(),
			}, nil
		}

		imoveis := make([]ConsultaOutput, 0, len(result.Properties))
		for _, prop := range result.Properties {
			imoveis = append(imoveis, ConsultaOutput{
				Encontrado:     true,
				Inscricao:      prop.Inscricao,
				Endereco:       prop.Address.ShortAddress(),
				Bairro:         prop.Address.Neighborhood,
				AreaTerreno:    prop.Area.Land,
				AreaConstruida: prop.Area.Built,
				ValorVenal:     prop.Valuation.VenalValue.String(),
				ValorIPTU:      prop.Valuation.TaxValue.String(),
				ValorM2:        prop.Valuation.SquareMeter.String(),
				TipoImovel:     string(prop.Classification.Type),
			})
		}

		return BuscaOutput{
			Total:    result.Total,
			Imoveis:  imoveis,
			Mensagem: fmt.Sprintf("Encontrados %d imóveis em raio de %dm", result.Total, input.RaioMetros),
		}, nil
	}

	return functiontool.New(functiontool.Config{
		Name:        "busca_iptu_geo",
		Description: "Busca imóveis próximos a uma coordenada geográfica (latitude/longitude) dentro de um raio em metros.",
	}, handler)
}
