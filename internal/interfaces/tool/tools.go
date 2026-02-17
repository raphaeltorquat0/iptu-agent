// Package tool provides ADK tool implementations for the IPTU agent.
package tool

import (
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/service"
	"google.golang.org/adk/tool"
)

// Provider creates ADK tools backed by the property service.
type Provider struct {
	svc *service.PropertyService
}

// NewProvider creates a new tool provider.
func NewProvider(svc *service.PropertyService) *Provider {
	return &Provider{svc: svc}
}

// GetAllTools returns all available IPTU tools.
func (p *Provider) GetAllTools() ([]tool.Tool, error) {
	builders := []func() (tool.Tool, error){
		p.consultaInscricaoTool,
		p.buscaEnderecoTool,
		p.buscaGeoTool,
		p.analiseMercadoTool,
		p.compararImoveisTool,
	}

	tools := make([]tool.Tool, 0, len(builders))
	for _, builder := range builders {
		t, err := builder()
		if err != nil {
			return nil, err
		}
		tools = append(tools, t)
	}

	return tools, nil
}
