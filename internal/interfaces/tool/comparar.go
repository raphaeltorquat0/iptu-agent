package tool

import (
	"fmt"

	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

// CompararInput is the input for property comparison.
type CompararInput struct {
	Inscricoes []string `json:"inscricoes" jsonschema:"Lista de inscrições para comparar (2 a 5 imóveis)"`
}

// CompararOutput is the output for property comparison.
type CompararOutput struct {
	Imoveis     []ConsultaOutput `json:"imoveis"`
	Erros       map[string]string `json:"erros,omitempty"`
	MaiorValor  string           `json:"maior_valor,omitempty"`
	MenorValor  string           `json:"menor_valor,omitempty"`
	MediaValor  string           `json:"media_valor,omitempty"`
	Variacao    string           `json:"variacao_percentual,omitempty"`
	Comparativo string           `json:"comparativo,omitempty"`
	Erro        string           `json:"erro,omitempty"`
}

func (p *Provider) compararImoveisTool() (tool.Tool, error) {
	handler := func(ctx tool.Context, input CompararInput) (CompararOutput, error) {
		result, err := p.svc.CompareProperties(ctx, input.Inscricoes)
		if err != nil {
			return CompararOutput{
				Erro: err.Error(),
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

		comparativo := fmt.Sprintf(
			"Entre os %d imóveis comparados, a diferença entre o maior e menor valor venal é de %.1f%%. "+
				"O valor médio é de %s, variando de %s a %s.",
			len(result.Properties),
			result.Statistics.ValueSpread,
			result.Statistics.AverageValue.String(),
			result.Statistics.MinValue.String(),
			result.Statistics.MaxValue.String(),
		)

		return CompararOutput{
			Imoveis:     imoveis,
			Erros:       result.Errors,
			MaiorValor:  result.Statistics.MaxValue.String(),
			MenorValor:  result.Statistics.MinValue.String(),
			MediaValor:  result.Statistics.AverageValue.String(),
			Variacao:    fmt.Sprintf("%.1f%%", result.Statistics.ValueSpread),
			Comparativo: comparativo,
		}, nil
	}

	return functiontool.New(functiontool.Config{
		Name:        "comparar_imoveis",
		Description: "Compara múltiplos imóveis (2 a 5) por inscrição, mostrando valores lado a lado e estatísticas comparativas.",
	}, handler)
}
