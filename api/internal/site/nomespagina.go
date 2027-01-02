package site

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// As páginas de detalhe usam estas consultas curtas para o título e a 404; o
// conteúdo vem do endpoint de resumo. A página da empresa não: ela sai pronta de
// FornecedorResumo (spec 070).

func (s *Store) NomeOrgao(ctx context.Context, slug string) (nome string, err error) {
	err = s.pool.QueryRow(ctx, `select nm_orgao_lista from marts.mart_orgao where slug_orgao = $1`, slug).Scan(&nome)
	return nome, err
}

func (s *Store) NomeFornecedor(ctx context.Context, raiz string) (nome string, err error) {
	if !raizValida.MatchString(raiz) {
		return "", pgx.ErrNoRows
	}
	err = s.pool.QueryRow(ctx, `select nm_fornecedor from marts.mart_fornecedor where raiz_cnpj = $1 and cod_fornecedor = $1`, raiz).Scan(&nome)
	return NomeEmpresa(nome), err
}

func (s *Store) NomeContrato(ctx context.Context, slugOrgao, slugContrato string) (numero, orgao string, err error) {
	err = s.pool.QueryRow(ctx, `select nu_contrato, nm_orgao from marts.mart_contrato where slug_orgao = $1 and slug_contrato = $2`,
		slugOrgao, slugContrato).Scan(&numero, &orgao)
	return numero, orgao, err
}

func (s *Store) NomeRamo(ctx context.Context, slug string) (nome string, err error) {
	err = s.pool.QueryRow(ctx, `select ramo from marts.mart_ramo where slug_ramo = $1`, slug).Scan(&nome)
	return nome, err
}
