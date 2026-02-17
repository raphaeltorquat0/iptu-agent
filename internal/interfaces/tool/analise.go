package tool

import (
	"fmt"

	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

// AnaliseMercadoInput is the input for market analysis.
type AnaliseMercadoInput struct {
	Bairro string `json:"bairro" jsonschema:"Nome do bairro para análise (ex: Jardins, Moema, Pinheiros)"`
}

// AnaliseMercadoOutput is the output for market analysis.
type AnaliseMercadoOutput struct {
	Bairro                string `json:"bairro"`
	TotalImoveis          int    `json:"total_imoveis"`
	MediaValorVenal       string `json:"media_valor_venal"`
	MediaM2               string `json:"media_m2"`
	ValorMinimo           string `json:"valor_minimo"`
	ValorMaximo           string `json:"valor_maximo"`
	PercentualResidencial string `json:"percentual_residencial"`
	PercentualComercial   string `json:"percentual_comercial"`
	Classificacao         string `json:"classificacao"`
	Analise               string `json:"analise"`
	Erro                  string `json:"erro,omitempty"`
}

func (p *Provider) analiseMercadoTool() (tool.Tool, error) {
	handler := func(ctx tool.Context, input AnaliseMercadoInput) (AnaliseMercadoOutput, error) {
		analysis, err := p.svc.GetMarketAnalysis(ctx, input.Bairro)
		if err != nil {
			return AnaliseMercadoOutput{
				Bairro: input.Bairro,
				Erro:   err.Error(),
			}, nil
		}

		// Generate textual analysis
		classDesc := marketClassificationDescription(string(analysis.Classification))

		analise := fmt.Sprintf(
			"O bairro %s possui %d imóveis cadastrados, com valor médio de %s por m². "+
				"É classificado como região de %s. "+
				"%.1f%% dos imóveis são residenciais e %.1f%% comerciais. "+
				"Os valores variam de %s a %s.",
			analysis.Neighborhood,
			analysis.TotalProperties,
			analysis.AverageSquareMeter.String(),
			classDesc,
			analysis.ResidentialPercent,
			analysis.CommercialPercent,
			analysis.MinValue.String(),
			analysis.MaxValue.String(),
		)

		return AnaliseMercadoOutput{
			Bairro:                analysis.Neighborhood,
			TotalImoveis:          analysis.TotalProperties,
			MediaValorVenal:       analysis.AverageVenalValue.String(),
			MediaM2:               analysis.AverageSquareMeter.String(),
			ValorMinimo:           analysis.MinValue.String(),
			ValorMaximo:           analysis.MaxValue.String(),
			PercentualResidencial: fmt.Sprintf("%.1f%%", analysis.ResidentialPercent),
			PercentualComercial:   fmt.Sprintf("%.1f%%", analysis.CommercialPercent),
			Classificacao:         classDesc,
			Analise:               analise,
		}, nil
	}

	return functiontool.New(functiontool.Config{
		Name:        "analise_mercado_bairro",
		Description: "Retorna análise de mercado imobiliário de um bairro, incluindo valor médio do m², estatísticas e classificação de mercado.",
	}, handler)
}

func marketClassificationDescription(class string) string {
	switch class {
	case "luxury":
		return "luxo"
	case "high":
		return "alto padrão"
	case "medium_high":
		return "médio-alto padrão"
	case "medium":
		return "médio padrão"
	case "economic":
		return "econômico"
	default:
		return class
	}
}
