# Spec 069: erro de arquivo estático não fica no cache da borda

## Tipo
[ ] Nova feature  [ ] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Publicada em produção em 01/01/2027, na versão `175e40a`. Rollback: `2b10a3f`.

## Resumo
Um 404 de `/static/` sai com `no-store`, e o `robots.txt` ganha prazo de cache de 5 minutos.

## Contexto
Em 01/01/2027, na publicação da [spec 068](../068-estabilidade-visual-e-leitura-pelo-google/spec.md),
o CSS novo respondeu 404 no endereço público por cerca de 3 minutos, e a página ficou sem estilo. Os
pods novos já o serviam. O `robots.txt` antigo também continuou na borda depois da troca.

## Causa
- Na troca de versão, pods novos e antigos atendem juntos. A página vem de um pod novo, e o pedido do
  CSS pode cair em um antigo, que não tem o arquivo e responde 404.
- O `http.FileServer` apaga o `Cache-Control` nos erros. Sem esse cabeçalho, a borda guarda um 404 por
  3 minutos e o entrega a todos.
- O `robots.txt` também saía sem `Cache-Control`, e a borda o guarda por 120 minutos.

## Requirements (EARS)
- **R1.** IF o caminho em `/static/` não existir ou for um diretório, THEN THE SYSTEM SHALL responder
  404 com `Cache-Control: no-store`.
- **R2.** WHEN o arquivo existir, THE SYSTEM SHALL responder com os mesmos cabeçalhos de antes.
- **R3.** THE SYSTEM SHALL servir o `robots.txt` com `Cache-Control: public, max-age=300`.

## Design
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| Conferir o arquivo antes e responder o 404 sem chamar o `FileServer` | Pôr o cabeçalho e chamar o `FileServer` | Ele apaga o `Cache-Control` nos erros |
| `no-store` só no erro | Prazo curto | Um erro guardado por qualquer prazo atinge todos os visitantes |

## O que sobra
Durante a troca, um pedido isolado ainda pode cair em um pod antigo e receber 404. O `no-store` só
impede que o erro fique guardado: recarregar a página resolve. A proteção vale quando o pod antigo já
tem esta versão; na publicação dela própria, os pods que saem ainda são os anteriores.

### Prazo do `robots.txt` no navegador
Na resposta ao navegador, a borda aumenta para 4 horas (`max-age=14400`) o prazo menor que isso. A
cópia dela mesma segue os 300 segundos: em 01/01/2027, venceu depois de 5 minutos. O validador aceita
os dois valores, e o exato é conferido nos testes em Go. A configuração da borda não muda.

## Fora do escopo
- Configuração da borda e do servidor de entrada.
- Manter os arquivos da versão anterior na imagem nova, ou os da nova nos pods antigos.

## Testes
- `api/internal/httpapi/server_test.go`: R1, R2 e R3.
- `scripts/validar-producao.sh`: R3, com `max-age=300` ou `14400`. O 404 não é conferido em produção, só nos testes.

## Ver também
- [Spec 027](../027-cache-busting-vite-static/spec.md): cache dos arquivos com hash no nome.
- [Spec 068](../068-estabilidade-visual-e-leitura-pelo-google/spec.md): `ETag` e `robots.txt`.
