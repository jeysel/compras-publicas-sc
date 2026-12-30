package main

import (
	"github.com/jeysel/compras-publicas-sc/ingest/internal/mensal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
)

// retratarCSV resume um arquivo de contratos já lido, para comparar com o da
// atualização anterior. dia é a data do download (AAAA-MM-DD).
func retratarCSV(qual, caminho, dia string, rows []normalizer.Row, linhas int) (mensal.RetratoCSV, error) {
	hash, tam, err := mensal.HashArquivo(caminho)
	if err != nil {
		return mensal.RetratoCSV{}, err
	}
	r := mensal.RetratoCSV{Qual: qual, Bytes: tam, SHA256: hash, Linhas: linhas, Contratos: len(rows)}
	inclusao, assinatura := normalizer.ColumnIndex("dtinclusao"), normalizer.ColumnIndex("dtassinatura")
	data := func(v any) string {
		if s := colString(v); len(s) >= 10 {
			return s[:10]
		}
		return ""
	}
	for _, row := range rows {
		r.InclusaoRecente = max(r.InclusaoRecente, data(row[inclusao]))
		a := data(row[assinatura])
		r.AssinaturaMaxima = max(r.AssinaturaMaxima, a)
		if a <= dia {
			r.AssinaturaAteDia = max(r.AssinaturaAteDia, a)
		}
	}
	return r, nil
}
