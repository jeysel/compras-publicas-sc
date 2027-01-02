package site

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// A página do contrato usa esta consulta curta para o título e a 404; o conteúdo vem da
// API. As de empresa, órgão, ramo e ano saem prontas das funções de resumo (specs 070 e 072). O nome da empresa serve à lista de contratos.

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
