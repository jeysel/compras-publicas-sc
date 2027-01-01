#!/usr/bin/env bash
# Confere o site publicado (specs 068 e 069): só leitura, um pedido por vez, com pausa de 2 s.
# Para no primeiro 403, 429 ou 444. Sai com 1 se algum item falhar.
#
# Uso: scripts/validar-producao.sh <endereço> <hash do main-*.css> [hash do main-*.js]
# Ex.: scripts/validar-producao.sh https://exemplo.test DZ4x8a1b
# Os hashes são os dos arquivos da versão nova, como em "main-DZ4x8a1b.css". Sem o
# do .js, vale o que estiver na página.
set -u

if [ $# -lt 2 ] || [ $# -gt 3 ]; then
  echo "Uso: $0 <endereço> <hash do main-*.css> [hash do main-*.js]" >&2
  exit 2
fi
base=${1%/}
hash_css=$2
hash_js=${3:-}
agente="AceiteProducao/1.0"
pausa=2

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
falhas=0
primeiro=1

# item <descrição> <comando...>: OK se o comando der certo.
item() {
  local descricao=$1
  shift
  if "$@"; then
    echo "OK     $descricao"
  else
    echo "FALHA  $descricao"
    falhas=$((falhas + 1))
  fi
}

# pedir <caminho> <nome> [cabeçalho]: guarda nome.corpo e nome.cab, e põe o status em $codigo.
pedir() {
  local extra=()
  [ -n "${3:-}" ] && extra=(-H "$3")
  [ "$primeiro" = 1 ] || sleep "$pausa"
  primeiro=0
  codigo=$(curl -sS --max-time 30 -A "$agente" ${extra[@]+"${extra[@]}"} \
    -D "$tmp/$2.cab" -o "$tmp/$2.corpo" -w '%{http_code}' "$base$1" 2>"$tmp/erro")
  case "$codigo" in
    403 | 429 | 444)
      echo "PARADO $1 respondeu $codigo. Nenhum outro pedido foi feito."
      exit 1
      ;;
    000)
      # O 444 fecha a conexão sem resposta, e o curl só vê a queda.
      echo "PARADO $1 sem resposta: $(head -1 "$tmp/erro"). Nenhum outro pedido foi feito."
      exit 1
      ;;
  esac
}

# valor <nome> <cabeçalho>: o valor do cabeçalho, sem o fim de linha do HTTP.
valor() {
  tr -d '\r' <"$tmp/$1.cab" | awk -v c="$2" 'BEGIN { c = tolower(c) ":" }
    tolower(substr($0, 1, length(c))) == c { v = substr($0, length(c) + 1); sub(/^ +/, "", v); print v; exit }'
}

um_de() {
  local valor=$1 aceito
  shift
  for aceito in "$@"; do [ "$valor" = "$aceito" ] && return 0; done
  return 1
}
contem() { [[ $1 == *"$2"* ]]; }
linha() { tr -d '\r' <"$tmp/robots.corpo" | grep -qxF "$1"; }

# 1. Páginas
while read -r caminho nome; do
  pedir "$caminho" "$nome"
  item "$caminho: 200 (veio $codigo)" [ "$codigo" = 200 ]
done <<'FIM'
/ inicio
/orgaos orgaos
/fornecedores fornecedores
/ramos ramos
/contratos contratos
/metodologia metodologia
/como-foi-feito como
/ramos/obras-e-construcao ramo
/anos/2026 ano
FIM

# 2. Arquivos da versão nova
for tipo in css js; do
  esperado=$hash_css
  [ "$tipo" = js ] && esperado=$hash_js
  arquivo=$(grep -oE "/static/assets/main-[A-Za-z0-9_-]+\.$tipo" "$tmp/inicio.corpo" | head -1)
  if [ -n "$esperado" ]; then
    item "/: traz main-$esperado.$tipo (veio ${arquivo:-nenhum})" [ "$arquivo" = "/static/assets/main-$esperado.$tipo" ]
  else
    item "/: traz um main-*.$tipo (veio ${arquivo:-nenhum})" [ -n "$arquivo" ]
  fi
  [ -n "$arquivo" ] || continue
  pedir "$arquivo" "main-$tipo"
  item "$arquivo: 200 (veio $codigo)" [ "$codigo" = 200 ]
  cache=$(valor "main-$tipo" Cache-Control)
  item "$arquivo: immutable (veio \"$cache\")" contem "$cache" immutable
done

# 3. Molde que guarda as linhas do texto
for nome in inicio orgaos fornecedores ramos contratos; do
  item "$nome: data-reserva no HTML" grep -q 'data-reserva="' "$tmp/$nome.corpo"
done

# 4. Datas da Metodologia prontas no servidor
item "/metodologia: #datas com texto no HTML" grep -qE '<p id="datas">[^<]*[^<[:space:]]' "$tmp/metodologia.corpo"

# 5. robots.txt
pedir /robots.txt robots
item "/robots.txt: 200 (veio $codigo)" [ "$codigo" = 200 ]
cache=$(valor robots Cache-Control)
# A aplicação manda 300. Na resposta ao navegador, a borda aumenta para 4 h (14400)
# o prazo menor que isso. O valor exato é conferido nos testes em Go (spec 069).
item "/robots.txt: public, max-age=300 ou 14400 (veio \"$cache\")" \
  um_de "$cache" "public, max-age=300" "public, max-age=14400"
for caminho in home/resumo metodologia/resumo orgaos/ fornecedores/ ramos/ anos/ contratos/ 'contratos$'; do
  item "/robots.txt: Allow: /api/v1/$caminho" linha "Allow: /api/v1/$caminho"
done
item "/robots.txt: Disallow: /api/" linha "Disallow: /api/"

# 6. Resumo da inicial
pedir /api/v1/home/resumo resumo
item "/api/v1/home/resumo: 200 (veio $codigo)" [ "$codigo" = 200 ]
cache=$(valor resumo Cache-Control)
item "/api/v1/home/resumo: public, max-age=60 (veio \"$cache\")" [ "$cache" = "public, max-age=60" ]
robo=$(valor resumo X-Robots-Tag)
item "/api/v1/home/resumo: X-Robots-Tag noindex (veio \"$robo\")" [ "$robo" = noindex ]

# 7. Arquivos sem hash no nome
for arquivo in favicon.svg compartilhar.png; do
  pedir "/static/$arquivo" "$arquivo"
  item "$arquivo: 200 (veio $codigo)" [ "$codigo" = 200 ]
  cache=$(valor "$arquivo" Cache-Control)
  item "$arquivo: max-age=86400 (veio \"$cache\")" contem "$cache" max-age=86400
  etag=$(valor "$arquivo" ETag)
  item "$arquivo: ETag (veio ${etag:-nenhum})" [ -n "$etag" ]
  [ -n "$etag" ] || continue
  pedir "/static/$arquivo" "$arquivo-de-novo" "If-None-Match: $etag"
  item "$arquivo: 304 ao repetir com o ETag (veio $codigo)" [ "$codigo" = 304 ]
done

echo
if [ "$falhas" -gt 0 ]; then
  echo "RESULTADO: $falhas item(ns) com FALHA"
  exit 1
fi
echo "RESULTADO: tudo OK"
