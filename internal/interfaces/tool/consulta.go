package tool

import (
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

// ConsultaInput is the input for the inscription lookup tool.
type ConsultaInput struct {
	Inscricao string `json:"inscricao" jsonschema:"Número de inscrição do IPTU (ex: 045.123.0001-5)"`
}

// ConsultaOutput is the output for the inscription lookup tool.
type ConsultaOutput struct {
	Encontrado     bool    `json:"encontrado"`
	Inscricao      string  `json:"inscricao,omitempty"`
	Endereco       string  `json:"endereco,omitempty"`
	Bairro         string  `json:"bairro,omitempty"`
	AreaTerreno    float64 `json:"area_terreno_m2,omitempty"`
	AreaConstruida float64 `json:"area_construida_m2,omitempty"`
	ValorVenal     string  `json:"valor_venal,omitempty"`
	ValorIPTU      string  `json:"valor_iptu,omitempty"`
	ValorM2        string  `json:"valor_m2,omitempty"`
	TipoImovel     string  `json:"tipo_imovel,omitempty"`
	Erro           string  `json:"erro,omitempty"`
}

func (p *Provider) consultaInscricaoTool() (tool.Tool, error) {
	handler := func(ctx tool.Context, input ConsultaInput) (ConsultaOutput, error) {
		prop, err := p.svc.GetProperty(ctx, input.Inscricao)
		if err != nil {
			return ConsultaOutput{
				Encontrado: false,
				Erro:       err.Error(),
			}, nil
		}

		return ConsultaOutput{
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
		}, nil
	}

	return functiontool.New(functiontool.Config{
		Name:        "consulta_iptu_inscricao",
		Description: "Consulta dados de IPTU de um imóvel pelo número de inscrição. Retorna valor venal, área, endereço, valor do IPTU e preço por m².",
	}, handler)
}
