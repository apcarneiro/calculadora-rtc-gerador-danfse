// No seu fork: pkg/danfse/gerador.go
package danfse

import (
	"context"
	"github.com/registrobr/calculadora-rtc-gerador-danfse/internal/app"
	"github.com/registrobr/calculadora-rtc-gerador-danfse/internal/domain/enums"
	"github.com/registrobr/calculadora-rtc-gerador-danfse/internal/service"
	"fmt"
)

// Opcoes controla os parâmetros opcionais da geração do DANFSe.
type Opcoes struct {
	Situacao enums.SituacaoNotaTipo
	Canhoto  bool
}

// Generator wrapper to internal generator service.
type Generator struct {
	svc service.ServicoGeracaoPdf
}

func NewGenerator(xmlMaxSizeBytes int) (*Generator, error) {

	svc, err := app.NewPdfService(xmlMaxSizeBytes)
	if err != nil {
		return nil, fmt.Errorf("error on DANFSe generator initialization: %w", err)
	}

	return &Generator{svc: svc}, nil
}

// BuildPDF receives NFS-e XML and returns PDF file bytes
func (g *Generator) BuildPDF(ctx context.Context, xmlBytes []byte, opts Opcoes) ([]byte, error) {
	if opts.Situacao == "" {
		opts.Situacao = enums.VALIDA
	}

	pdfBytes, err := g.svc.Executar(ctx, xmlBytes, opts.Situacao, opts.Canhoto)
	if err != nil {
		return nil, fmt.Errorf("error on generate DANFSe PDF: %w", err)
	}

	return pdfBytes, nil
}
