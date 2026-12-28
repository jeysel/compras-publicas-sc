package sink

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/documentos"
)

// tabelasDeDocumentos cria as tabelas da spec 055. Nenhuma tem nome, documento,
// histórico nem observação. Um mês só existe uma vez por etapa.
const tabelasDeDocumentos = `
	CREATE SCHEMA IF NOT EXISTS raw;
	CREATE TABLE IF NOT EXISTS raw.documentos_mes (
		etapa varchar NOT NULL,
		mes date NOT NULL,
		url text NOT NULL,
		baixado_em timestamptz NOT NULL,
		tamanho bigint NOT NULL,
		sha256 varchar NOT NULL,
		fl_completo boolean NOT NULL,
		fl_reparado boolean NOT NULL,
		qt_linhas bigint NOT NULL,
		qt_com_contrato bigint NOT NULL,
		dt_ultimo_documento date,
		PRIMARY KEY (etapa, mes)
	);
	ALTER TABLE raw.documentos_mes ADD COLUMN IF NOT EXISTS dt_ultimo_documento date;
	CREATE TABLE IF NOT EXISTS raw.documentos_contrato (
		etapa varchar NOT NULL,
		mes date NOT NULL,
		cod_ug_documento varchar NOT NULL,
		cod_ug_empenho varchar,
		nu_contrato varchar NOT NULL,
		sistema_origem varchar NOT NULL,
		fl_dois_numeros boolean NOT NULL,
		tipo_documento varchar NOT NULL,
		fl_credor_ug_documento boolean,
		fl_credor_ug_empenho boolean,
		cod_ug_obra varchar,
		vl_documentos numeric(18, 2) NOT NULL,
		qt_linhas bigint NOT NULL,
		FOREIGN KEY (etapa, mes) REFERENCES raw.documentos_mes (etapa, mes) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS ix_documentos_contrato_mes ON raw.documentos_contrato (etapa, mes);
	CREATE TABLE IF NOT EXISTS raw.documentos_sem_contrato (
		etapa varchar NOT NULL,
		mes date NOT NULL,
		nm_modalidade varchar NOT NULL,
		qt_linhas bigint NOT NULL,
		PRIMARY KEY (etapa, mes, nm_modalidade),
		FOREIGN KEY (etapa, mes) REFERENCES raw.documentos_mes (etapa, mes) ON DELETE CASCADE
	);`

// BaseDeContratos lê a chave e o documento de cada contrato. O documento fica só
// em memória, já reduzido ao que se compara.
func (s *PostgresSink) BaseDeContratos(ctx context.Context) (documentos.Base, error) {
	linhas, err := s.conn.Query(ctx, `SELECT cdunidadegestora, nucontrato, coalesce(idcontratado, '') FROM raw.contratos`)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler raw.contratos: %w", err)
	}
	base := documentos.Base{}
	var unidade, numero, documento string
	_, err = pgx.ForEachRow(linhas, []any{&unidade, &numero, &documento}, func() error {
		base[numero] = append(base[numero], documentos.Registro{
			UnidadeGestora: unidade, Raiz: documentos.RaizDoDocumento(documento),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler raw.contratos: %w", err)
	}
	return base, nil
}

// SubstituirDocumentos troca o mês inteiro do arquivo em uma transação.
func (s *PostgresSink) SubstituirDocumentos(ctx context.Context, a documentos.Arquivo, r *documentos.Resumo) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, tabelasDeDocumentos); err != nil {
		return fmt.Errorf("erro ao criar as tabelas de documentos: %w", err)
	}
	mes, err := time.Parse("2006-01", a.Mes)
	if err != nil {
		return fmt.Errorf("mês inválido: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM raw.documentos_mes WHERE etapa = $1 AND mes = $2`, a.Etapa, mes); err != nil {
		return fmt.Errorf("erro ao retirar o período anterior: %w", err)
	}

	ultimo, err := time.Parse(time.DateOnly, r.UltimoDocumento)
	if err != nil {
		return fmt.Errorf("arquivo sem data do último documento: %w", err)
	}

	contratos := make([][]any, 0, len(r.Contratos))
	for k, v := range r.Contratos {
		contratos = append(contratos, []any{a.Etapa, mes, k.UnidadeDocumento, nulo(k.UnidadeEmpenho),
			k.Contrato, k.Sistema, k.DoisNumeros, k.Tipo, mesmoCredor(k.CredorDoDocumento), mesmoCredor(k.CredorDoEmpenho),
			nulo(k.UnidadeDaObra), pgtype.Numeric{Int: big.NewInt(v.Centavos), Exp: -2, Valid: true}, v.Linhas})
	}
	semContrato := make([][]any, 0, len(r.SemContrato))
	for modalidade, n := range r.SemContrato {
		semContrato = append(semContrato, []any{a.Etapa, mes, modalidade, n})
	}
	for _, t := range []struct {
		nome    string
		colunas []string
		linhas  [][]any
	}{
		{"documentos_mes", []string{"etapa", "mes", "url", "baixado_em", "tamanho", "sha256",
			"fl_completo", "fl_reparado", "qt_linhas", "qt_com_contrato", "dt_ultimo_documento"}, [][]any{{a.Etapa, mes, a.URL, a.BaixadoEm, a.Tamanho,
			a.SHA256, a.Completo, a.Reparo != nil, r.Linhas, r.ComContrato, ultimo}}},
		{"documentos_contrato", []string{"etapa", "mes", "cod_ug_documento", "cod_ug_empenho", "nu_contrato",
			"sistema_origem", "fl_dois_numeros", "tipo_documento", "fl_credor_ug_documento", "fl_credor_ug_empenho",
			"cod_ug_obra", "vl_documentos", "qt_linhas"}, contratos},
		{"documentos_sem_contrato", []string{"etapa", "mes", "nm_modalidade", "qt_linhas"}, semContrato},
	} {
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"raw", t.nome}, t.colunas, pgx.CopyFromRows(t.linhas)); err != nil {
			return fmt.Errorf("erro ao gravar raw.%s: %w", t.nome, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("erro ao efetuar commit da transação: %w", err)
	}
	return nil
}

func nulo(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func mesmoCredor(c documentos.Comparacao) any {
	if c == documentos.SemComparacao {
		return nil
	}
	return c == documentos.MesmoCredor
}
