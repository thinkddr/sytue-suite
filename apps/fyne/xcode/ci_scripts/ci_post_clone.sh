#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# XCODE CLOUD, NADA MÁS CLONAR. Lo ejecuta él solo antes de cada acción (archivar para iOS,
# archivar para macOS…), cada una en su máquina, y deja lo que la imagen de Apple no trae y
# la fase «Compilar el Go» de Sytue.xcodeproj necesita:
#
#   1. version.xcconfig: CFBundleShortVersionString del tag (tienda-v3.12.0 o v3.12.0 →
#      3.12.0) y
#      CFBundleVersion, el número de build de Xcode Cloud (CI_BUILD_NUMBER).
#   2. Go, el de deploy/sytue-git/versions.env verificado por sha256 (accion.sh, lo mismo
#      que el CI y Codemagic), y la CLI de Fyne fijada. Con él, el cifrado: exento de
#      documentación sin Francia, o el código aprobado de la app (tools/apple-guion).
#   3. Los módulos de la app del esquema, AQUÍ y no en la fase de Xcode: los forks de Fyne
#      son PRIVADOS (github.com/thinkddr/{fyne,typesetting,glfw}) y aquí están las
#      credenciales.
#
# Sin secretos en el repositorio: a los forks privados (typesetting y glfw; fyne es público)
# entra Xcode Cloud con su acceso a GitHub, una vez aprobados en cada producto; la variable
# SECRETA SYTUE_GIT_FORKS_TOKEN del flujo es la alternativa. Ver «Xcode Cloud» en
# docs/operations.md.
set -euo pipefail

# El repositorio de este guion, para sus herramientas Go: en Xcode Cloud es el mismo que
# CI_PRIMARY_REPOSITORY_PATH; el guardián lo apunta a una carpeta temporal.
RAIZ_GUION="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
cd "${CI_PRIMARY_REPOSITORY_PATH:?esto lo ejecuta Xcode Cloud}"
app="${CI_XCODE_SCHEME:?}"

preparar_cifrado() {
  # FALSE sin código: algoritmos estándar y distribución sin Francia, no «sin cifrado».
  # Revisar esta exención antes de habilitar Francia o incorporar algoritmos propios.
  # El código del workflow de ESTA app se usa solo si Apple aprobó sus documentos:
  # TRUE sin código válido tumba la subida con 90592. Nunca hay un código por defecto.
  # Valida los Info.plist de las dos plataformas antes de escribir ninguno y, con
  # SYTUE_APP_ENCRYPTION_EXPORT_CODE, les pone TRUE y ese código.
  env -u GOOS -u GOARCH GOFLAGS=-mod=readonly GOWORK=off CGO_ENABLED=0 \
    go -C "$RAIZ_GUION" run ./tools/apple-guion cifrado-xcode "$PWD"
}

# El guardián prueba los plists con el Go que ya tenga, sin instalarlo, archivar ni subir
# un build.
if [ "${1:-}" = --solo-cifrado ]; then
  preparar_cifrado
  exit 0
fi

# 1. LA VERSIÓN. Las ramas manuales TAMBIÉN suben a App Store Connect. Apple las clona
# sin tags y con poco historial: git describe no ve la release de la que salen. Se leen
# las referencias remotas y se amplía SOLO el historial del commit que se está probando,
# sin cambiar HEAD ni traer la historia de todos los tags. Un tag de otra rama o una RC
# no puede convertirse en la versión de esta app.
version_de_rama() {
  local version refs profundidad ancestros
  version="$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude '*[-+]*' 2>/dev/null || true)"
  if [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    printf '%s\n' "$version"
    return 0
  fi
  refs="$(git ls-remote --tags origin 'refs/tags/v*')" || return 1
  for profundidad in 0 32 128 512; do
    if [ "$profundidad" -gt 0 ]; then
      [ "$(git rev-parse --is-shallow-repository)" = true ] || break
      git fetch --quiet --deepen="$profundidad" --no-tags origin "$(git rev-parse HEAD)" || return 1
    fi
    # La mayor vX.Y.Z cuyo commit es antecesor de HEAD. Sin Go (aún no está instalado)
    # ni python3: awk, con los commits de HEAD antes del «--» y las referencias después.
    ancestros="$(git rev-list HEAD)" || return 1
    version="$(printf '%s\n--\n%s\n' "$ancestros" "$refs" | awk '
function cifra(x) { sub(/^0+/, "", x); return x == "" ? "0" : x }
# 1 si la versión a (tres cifras sin ceros a la izquierda, con puntos) es mayor que b.
function mayor(a, b,    x, y, i) {
  split(a, x, "."); split(b, y, ".")
  for (i = 1; i <= 3; i++) {
    if (length(x[i]) != length(y[i])) return length(x[i]) > length(y[i])
    if (x[i] != y[i]) return x[i] > y[i]
  }
  return 0
}
!refs { if ($0 == "--") refs = 1; else for (i = 1; i <= NF; i++) ancestro[$i] = 1; next }
NF != 2 { next }
{
  ref = $2; pelado = 0
  # Los tags anotados apuntan primero al objeto tag: su ^{} es el commit.
  if (length(ref) > 3 && substr(ref, length(ref) - 2) == "^{}") { pelado = 1; ref = substr(ref, 1, length(ref) - 3) }
  if (ref !~ /^refs\/tags\/v[0-9]+\.[0-9]+\.[0-9]+$/) next
  split(substr(ref, 12), v, ".")
  clave = cifra(v[1]) "." cifra(v[2]) "." cifra(v[3])
  if (!(clave in tags) || pelado) tags[clave] = $1
}
END {
  mejor = ""
  for (clave in tags) if ((tags[clave] in ancestro) && (mejor == "" || mayor(clave, mejor))) mejor = clave
  if (mejor != "") print "v" mejor
}')" || return 1
    if [ -n "$version" ]; then
      # Lo necesita también empaquetar.sh para la versión que incrusta en el Go.
      git fetch --quiet --depth=1 --no-tags origin "refs/tags/$version:refs/tags/$version" || return 1
      printf '%s\n' "$version"
      return 0
    fi
  done
  return 1
}

version="${CI_TAG:-}"
if [ -z "$version" ]; then
  version="$(version_de_rama)" || {
    # Alternativa explícita para un checkout al que Apple no deje hacer fetch. La pone
    # quien encarga el build, desde la release publicada; nunca FyneApp.toml (0.1.0).
    version="${SYTUE_APP_VERSION:-}"
  }
fi
# Los flujos arrancan con `tienda-vX.Y.Z`, no con cada release: 30 subidas por tag agotan
# el cupo diario de la cuenta de Apple. Un `vX.Y.Z` vale para un build lanzado a mano.
version="${version#tienda-}"
version="${version#v}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || [ "$version" = 0.0.0 ]; then
  echo "error: no se puede resolver una versión estable de este commit; no se sube 0.0.0." >&2
  echo "  Usa un tag tienda-vX.Y.Z, permite fetch al repositorio o declara SYTUE_APP_VERSION desde la release publicada." >&2
  exit 1
fi
printf 'MARKETING_VERSION = %s\nCURRENT_PROJECT_VERSION = %s\n' "$version" "${CI_BUILD_NUMBER:?}" \
  >apps/fyne/xcode/version.xcconfig
echo "$app $version ($CI_BUILD_NUMBER) para ${CI_PRODUCT_PLATFORM:-?}"
# El guardián prueba la resolución con repositorios shallow sin instalar ni compilar Go.
[ "${1:-}" != --solo-version ] || exit 0

# 2. Go, el cifrado y la CLI de Fyne.
bash .github/actions/toolchain/accion.sh go
export PATH="/usr/local/go/bin:$HOME/.sytue-toolchain/go/bin:$HOME/go/bin:$PATH"
export GOTOOLCHAIN=local GOPRIVATE='github.com/thinkddr/*'
preparar_cifrado
# Con el token, forks.sh lo prueba contra GitHub y deja a git leyendo los forks con él. Sin
# él queda el acceso que Xcode Cloud tenga a esos repositorios (repositorios adicionales).
if [ -n "${SYTUE_GIT_FORKS_TOKEN:-}" ]; then
  bash .github/actions/toolchain/forks.sh
fi
# Con el guion y no `go install …@v`: la CLI lleva el fork de Fyne de la app.
bash .github/actions/toolchain/fyne-cli.sh apps/fyne \
  "$(sed -n 's/^FYNE_TOOLS_VERSION=//p' deploy/sytue-git/versions.env)" >/dev/null

# 3. Los módulos que compila esta app en esta plataforma (los de macOS, con `tienda`), con
# las etiquetas de la fase de Xcode: `conjunto` en Sytue One, que lleva sus secciones dentro
# («SYTUE ONE EN LAS TIENDAS DE APPLE» en empaquetar.sh).
goos=ios
[ "${CI_PRODUCT_PLATFORM:-}" != macOS ] || goos=darwin
etiquetas="tienda,$(bash apps/fyne/scripts/empaquetar.sh etiquetas-apple "$app")"
(cd apps/fyne && GOOS="$goos" GOARCH=arm64 CGO_ENABLED=1 go list -deps -tags "$etiquetas" "./cmd/$app" >/dev/null) || {
  echo "error: no se bajan los módulos de apps/fyne/cmd/$app. Si es «could not read Username»" >&2
  echo "  o un 401, 403 o 404 de github.com/thinkddr: App Store Connect → Xcode Cloud → $app →" >&2
  echo "  Ajustes → Repositorios → «Conceder» en los que pide (o SYTUE_GIT_FORKS_TOKEN, secreta)." >&2
  exit 1
}
