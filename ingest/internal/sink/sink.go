package sink

import (
	"context"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
)

// OriginalTrocado descreve um contrato cujo valor original publicado mudou na fonte (R28/R29).
type OriginalTrocado struct {
	CodUnidadeGestora string
	CodGestao         string
	NuContrato        string
	VlMantido         string
	VlAnterior        string
	VlNovo            string
	VlAtual           string
	DtInclusao        string
}

// MudancasDatas resume contratos em que apenas datas mudaram (sem troca do valor original, R34).
type MudancasDatas struct {
	Assinatura       int64
	AnoAssinatura    int64
	FimOriginal      int64
	Inclusao         int64
}

// OutraGestao registra um contrato que chegou com o mesmo (UG, número) e outra gestão (R35).
type OutraGestao struct {
	CodUnidadeGestora string
	NuContrato        string
	GestaoAnterior    string
	GestaoNova        string
}

// UpsertPreview contém o impacto calculado antes de efetivar a escrita.
type UpsertPreview struct {
	TotalAtual        int64
	Novas             int64
	Atualizadas       int64
	Preservadas       int64
	SigefAlterados    int64
	SicopAlterados    int64
	// Ausentes são os sistemas de origem sem nenhum registro no arquivo.
	Ausentes          []SistemaAusente
	OriginaisTrocados []OriginalTrocado
	VoltaramOriginal  int64
	MudancasDatas     MudancasDatas
	OutraGestao       []OutraGestao
}

// SistemaAusente é um sistema que o arquivo não trouxe. UltimaCarga vem de
// control.pipeline_metadata (AAAA-MM-DD) e fica vazia quando não há registro.
type SistemaAusente struct {
	Nome        string
	UltimaCarga string
}

// UpsertOptions controla o comportamento de dry-run, confirmação e datas da carga.
type UpsertOptions struct {
	DryRun  bool
	Confirm func(preview UpsertPreview) bool
	// DataDownload (AAAA-MM-DD) é a data em que o arquivo foi baixado do portal (R24).
	// Se vazio, usa a data atual em America/Sao_Paulo.
	DataDownload string
	// PeriodoAte (AAAA-MM-DD) é a data final do período pedido ao portal (R21/R23).
	// Se informado e anterior a DataDownload, os contratos são atualizados mas a data
	// do sistema não avança (arquivo só de anos anteriores).
	PeriodoAte string
}

// UpsertResult resume o resultado real da operação de carga/upsert.
type UpsertResult struct {
	Preview     UpsertPreview
	Inseridas   int64
	Atualizadas int64
	TotalFinal  int64
	Applied     bool
}

// Sink abstrai o destino de carga (Postgres agora; GCS/BigQuery na spec 048).
type Sink interface {
	Upsert(ctx context.Context, rows []normalizer.Row, opts UpsertOptions) (*UpsertResult, error)
	Close(ctx context.Context) error
}
