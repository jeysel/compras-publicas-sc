package mensal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

// ChaveTravaBanco é o identificador fixo do pg_try_advisory_lock da atualização mensal (R4).
const ChaveTravaBanco int64 = 570570570

// EstadoExecucao registra em qual etapa uma execução está ou parou (R8).
type EstadoExecucao struct {
	ID          string            `json:"id"`
	Data        string            `json:"data"`
	Etapa       string            `json:"etapa"`
	Concluida   bool              `json:"concluida"`
	Destino     string            `json:"destino,omitempty"` // servidor e banco em que o aplicar começou
	IniciadaEm  string            `json:"iniciada_em"`
	Atualizada  string            `json:"atualizada_em"`
	Tempos      map[string]string `json:"tempos,omitempty"`
	Erro        string            `json:"erro,omitempty"`
}

// ValidarRaiz garante que a pasta raiz está fora de qualquer repositório git e
// tem permissão restrita ao usuário (0700, sem leitura/escrita para grupo ou outros, R7).
func ValidarRaiz(raiz string) (string, error) {
	if strings.TrimSpace(raiz) == "" {
		return "", errors.New("raiz das execuções não informada")
	}
	abs, err := filepath.Abs(raiz)
	if err != nil {
		return "", fmt.Errorf("caminho inválido para raiz: %w", err)
	}
	// Verifica se algum diretório ancestral contém .git
	cur := abs
	for {
		if _, err := os.Stat(filepath.Join(cur, ".git")); err == nil {
			return "", fmt.Errorf("a raiz (%s) não pode ficar dentro de um repositório git", abs)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	info, err := os.Stat(abs)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(abs, 0o700); err != nil {
			return "", fmt.Errorf("erro ao criar raiz: %w", err)
		}
		info, err = os.Stat(abs)
	}
	if err != nil {
		return "", fmt.Errorf("erro ao inspecionar raiz: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("a raiz (%s) não é um diretório", abs)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("permissão insegura na raiz (%04o): exige acesso só para o usuário (0700)", info.Mode().Perm())
	}
	return abs, nil
}

// TravaLocal mantém um flock exclusivo em <raiz>/.trava (R4).
type TravaLocal struct {
	f *os.File
}

// AdquirirTravaLocal tenta obter a trava exclusiva na estação sem bloquear.
func AdquirirTravaLocal(raiz string) (*TravaLocal, error) {
	p := filepath.Join(raiz, ".trava")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir arquivo de trava: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("já existe uma atualização mensal em andamento nesta estação")
	}
	return &TravaLocal{f: f}, nil
}

// Liberar solta a trava local.
func (t *TravaLocal) Liberar() {
	if t == nil || t.f == nil {
		return
	}
	_ = syscall.Flock(int(t.f.Fd()), syscall.LOCK_UN)
	_ = t.f.Close()
	t.f = nil
}

// AdquirirTravaBanco tenta obter a trava consultiva no Postgres (R4).
func AdquirirTravaBanco(ctx context.Context, conn *pgx.Conn) error {
	var ok bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, ChaveTravaBanco).Scan(&ok); err != nil {
		return fmt.Errorf("erro ao adquirir trava no banco: %w", err)
	}
	if !ok {
		return errors.New("já existe uma atualização mensal em andamento neste banco")
	}
	return nil
}

// LiberarTravaBanco solta a trava consultiva no Postgres.
func LiberarTravaBanco(ctx context.Context, conn *pgx.Conn) {
	if conn == nil {
		return
	}
	_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, ChaveTravaBanco)
}

// PrepararPastaExecucao cria ou retoma a pasta AAAA-MM-DD (ou AAAA-MM-DD-2, -3...
// se a anterior do mesmo dia já foi concluída, R8).
// Se houver execução interrompida no dia e retomar=true, devolve a mesma pasta e seu estado.
func PrepararPastaExecucao(raiz string, hoje time.Time, retomar bool) (pasta string, estado EstadoExecucao, retomada bool, err error) {
	base := hoje.Format("2006-01-02")
	for idx := 1; idx < 100; idx++ {
		nome := base
		if idx > 1 {
			nome = fmt.Sprintf("%s-%d", base, idx)
		}
		cand := filepath.Join(raiz, nome)
		stPath := filepath.Join(cand, "estado.json")
		if _, statErr := os.Stat(cand); os.IsNotExist(statErr) {
			if err := os.MkdirAll(cand, 0o700); err != nil {
				return "", EstadoExecucao{}, false, err
			}
			now := time.Now().Format(time.RFC3339)
			estado = EstadoExecucao{
				ID:         nome,
				Data:       base,
				Etapa:      "preparar",
				IniciadaEm: now,
				Atualizada: now,
				Tempos:     map[string]string{},
			}
			if err := SalvarEstado(cand, estado); err != nil {
				return "", EstadoExecucao{}, false, err
			}
			return cand, estado, false, nil
		}
		if b, readErr := os.ReadFile(stPath); readErr == nil {
			var st EstadoExecucao
			if json.Unmarshal(b, &st) == nil {
				if st.Concluida {
					continue
				}
				if retomar {
					if st.Tempos == nil {
						st.Tempos = map[string]string{}
					}
					return cand, st, true, nil
				}
				// Não retomar: cria próxima pasta numerada
				continue
			}
		}
	}
	return "", EstadoExecucao{}, false, errors.New("muitas execuções no mesmo dia")
}

// SalvarEstado grava estado.json de forma atômica na pasta da execução.
func SalvarEstado(pasta string, st EstadoExecucao) error {
	st.Atualizada = time.Now().Format(time.RFC3339)
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(pasta, "estado.json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(pasta, "estado.json"))
}

// CopiarComHash copia um arquivo preservando o original e confere o SHA-256 (R10).
func CopiarComHash(origem, destino string) (string, error) {
	hashOrig, _, err := HashArquivo(origem)
	if err != nil {
		return "", fmt.Errorf("erro ao calcular hash da origem: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(destino), 0o700); err != nil {
		return "", err
	}
	in, err := os.Open(origem)
	if err != nil {
		return "", err
	}
	defer in.Close()
	tmp := destino + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return "", err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return "", err
	}
	hashDest, _, err := HashArquivo(tmp)
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	if hashDest != hashOrig {
		os.Remove(tmp)
		return "", fmt.Errorf("hash divergente após cópia de %s", filepath.Base(origem))
	}
	if err := os.Rename(tmp, destino); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return hashDest, nil
}

// InicializarAcervo copia recursivamente os arquivos de origemDir para acervoDir,
// conferindo o SHA-256 de cada arquivo e mantendo os originais intactos (R10).
func InicializarAcervo(origemDir, acervoDir string) (int, error) {
	if err := os.MkdirAll(acervoDir, 0o700); err != nil {
		return 0, err
	}
	copiados := 0
	err := filepath.WalkDir(origemDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(origemDir, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(acervoDir, rel)
		if _, err := CopiarComHash(path, dest); err != nil {
			return err
		}
		copiados++
		return nil
	})
	return copiados, err
}

// PromoverParaAcervo move a versão atual do arquivo em acervo/ para acervo/.anterior/
// e copia o novo arquivo validado para acervo/, permitindo desfazer depois (R9, R46).
func PromoverParaAcervo(novoArquivo, acervoDir, nomeRelativo string) error {
	destino := filepath.Join(acervoDir, nomeRelativo)
	anterior := filepath.Join(acervoDir, ".anterior", nomeRelativo)
	if _, err := os.Stat(destino); err == nil {
		if _, err := CopiarComHash(destino, anterior); err != nil {
			return fmt.Errorf("erro ao guardar versão anterior no acervo: %w", err)
		}
	}
	if _, err := CopiarComHash(novoArquivo, destino); err != nil {
		return fmt.Errorf("erro ao promover arquivo para o acervo: %w", err)
	}
	return nil
}

// RestaurarAcervo restaura os arquivos guardados em acervo/.anterior/ de volta para acervo/ (R46).
func RestaurarAcervo(acervoDir string) (int, error) {
	antDir := filepath.Join(acervoDir, ".anterior")
	if _, err := os.Stat(antDir); os.IsNotExist(err) {
		return 0, nil
	}
	restaurados := 0
	err := filepath.WalkDir(antDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(antDir, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(acervoDir, rel)
		if _, err := CopiarComHash(path, dest); err != nil {
			return err
		}
		restaurados++
		return nil
	})
	return restaurados, err
}

// ListarExecucoesAntigas lista execuções concluídas além das 2 mais recentes (R11).
func ListarExecucoesAntigas(raiz string) ([]string, error) {
	entries, err := os.ReadDir(raiz)
	if err != nil {
		return nil, err
	}
	var concluidas []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "acervo" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(raiz, e.Name(), "estado.json"))
		if err != nil {
			continue
		}
		var st EstadoExecucao
		if json.Unmarshal(b, &st) == nil && st.Concluida {
			concluidas = append(concluidas, e.Name())
		}
	}
	sort.Strings(concluidas)
	if len(concluidas) <= 2 {
		return nil, nil
	}
	return concluidas[:len(concluidas)-2], nil
}

// LimparExecucoesAntigas apaga apenas as execuções listadas, somente se confirmar=true (R11).
func LimparExecucoesAntigas(raiz string, confirmar bool) ([]string, error) {
	antigas, err := ListarExecucoesAntigas(raiz)
	if err != nil || !confirmar {
		return antigas, err
	}
	for _, nome := range antigas {
		if err := os.RemoveAll(filepath.Join(raiz, nome)); err != nil {
			return antigas, err
		}
	}
	return antigas, nil
}
