#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)
#
# Construye las imágenes de Sytue Suite y las sube a TU registro, con los nombres
# que espera el chart de Helm (global.imageRegistry/<repositorio>:<tag>).
#
#   bash deploy/helm/publicar-imagenes.sh <registro> <dominio> [tag]
#   bash deploy/helm/publicar-imagenes.sh ghcr.io/mi-org suite.miempresa.eu
#   bash deploy/helm/publicar-imagenes.sh --listar [grupo…]
#
# Antes: `docker login <registro>`. El tag por defecto es el del chart
# (image.tag de los subcharts); si usas otro, pásalo también a Helm con
# --set global.image.tag=<tag>. Las apps web hornean su dominio público al
# compilarse, por eso se pide aquí.
#
# Esta es la ÚNICA lista de imágenes: .github/workflows/imagenes.yml, que publica
# las de cada release, la pide con --listar y construye con este mismo guion.
#
# Grupos (por defecto, `servicios web`: las que usa el chart):
#   servicios     los servicios Go; sirven para cualquier dominio
#   web           las apps Astro; compiladas para <dominio> y solo para él
#   todo-en-uno   la suite en un contenedor (deploy/todo-en-uno), sin Kubernetes
#
# Entorno:
#   PLATAFORMA  linux/amd64 (por defecto) o linux/arm64
#   GRUPOS      grupos que se construyen, separados por espacios
#   SOLO        solo estas imágenes de esos grupos, separadas por espacios
#   SUFIJO      se añade al tag (imagenes.yml: -amd64 y -arm64, que luego une)
#   SUBIR       1 (por defecto) sube; 0 solo construye, para comprobar que compila
set -euo pipefail

SERVICIOS=(ai analytics bases calendar cast contacts docs drive hub id integrations mail notes ocr pages rooms syerp syphotos)
CLOUD=(api builder controller)
WEB=(account bases calcus calendar cast certipdf cloud-dashboard console contacts diapos docus drive erp mail notes pages photos portal rooms www)

listar() { # listar <grupo…> → un nombre de imagen por línea
  local grupo
  for grupo in "$@"; do
    case "$grupo" in
      servicios) printf 'sytue-%s\n' "${SERVICIOS[@]}" cast-transcoder "${CLOUD[@]/#/cloud-}" ;;
      web) printf 'sytue-frontend-%s\n' "${WEB[@]}" ;;
      todo-en-uno) echo sytue-todo-en-uno ;;
      *) echo "Grupo desconocido: «$grupo» (servicios, web o todo-en-uno)." >&2; return 2 ;;
    esac
  done
}

read -ra GRUPOS <<<"${GRUPOS:-servicios web}"
if [ "${1:-}" = "--listar" ]; then
  shift
  [ $# -gt 0 ] || set -- "${GRUPOS[@]}"
  listar "$@"
  exit
fi

REGISTRO="${1:?uso: $0 <registro> <dominio> [tag]}"
DOMINIO="${2:?uso: $0 <registro> <dominio> [tag]}"
RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TAG="${3:-$(sed -n 's/^  tag: "\(.*\)"$/\1/p' "$RAIZ/deploy/helm/charts/id/values.yaml" | head -1)}"
[ -n "$TAG" ] || { echo "No encuentro el tag por defecto del chart; pásalo como tercer argumento." >&2; exit 2; }
PLATAFORMA="${PLATAFORMA:-linux/amd64}"
COMMIT="$(git -C "$RAIZ" rev-parse --short HEAD 2>/dev/null || echo dev)"
case "${SUBIR:-1}" in
  1) salida=(--push) ;;
  0) salida=(--output type=cacheonly) ;;
  *) echo "SUBIR vale 1 o 0, no «${SUBIR}»." >&2; exit 2 ;;
esac

construir() { # construir <repositorio> <dockerfile> <contexto> [args…]
  local repo="$1" df="$2" ctx="$3"; shift 3
  local destino="${REGISTRO}/${repo}:${TAG}${SUFIJO:-}"
  echo "▸ ${destino} (${PLATAFORMA})"
  docker buildx build --platform "$PLATAFORMA" "${salida[@]}" \
    --build-arg "VERSION=${TAG}" --build-arg "COMMIT=${COMMIT}" "$@" \
    -t "$destino" -f "$RAIZ/$df" "$RAIZ/$ctx"
}

imagen() { # imagen <nombre> → la construye con su Dockerfile y su contexto
  local nombre="$1" corto
  case "$nombre" in
    sytue-frontend-*)
      # Apps web (Astro): una imagen por app, compilada para el dominio público.
      corto="${nombre#sytue-frontend-}"
      construir "$nombre" apps/frontend/Dockerfile apps/frontend --target runtime \
        --build-arg "APP=${corto}" \
        --build-arg "PUBLIC_OIDC_ISSUER=https://id.${DOMINIO}" \
        --build-arg "PUBLIC_HUB_URL=https://hub.${DOMINIO}" \
        --build-arg "PUBLIC_SYTUE_HUB_BASE_URL=https://hub.${DOMINIO}" \
        --build-arg "PUBLIC_SYTUE_DRIVE_BASE_URL=https://drive.${DOMINIO}" \
        --build-arg "PUBLIC_SYTUE_DOCS_BASE_URL=https://docs.${DOMINIO}" \
        --build-arg "PUBLIC_SYTUE_CLOUD_API_URL=https://cloud.${DOMINIO}/api"
      ;;
    sytue-todo-en-uno) construir "$nombre" deploy/todo-en-uno/Dockerfile . ;;
    sytue-cast-transcoder) construir "$nombre" services/cast/Dockerfile.transcoder . ;;
    sytue-cloud-*) construir "$nombre" "services/cloud/Dockerfile.${nombre#sytue-cloud-}" . ;;
    # Servicios Go: services/<svc>/Dockerfile → sytue-<svc>
    *) construir "$nombre" "services/${nombre#sytue-}/Dockerfile" . ;;
  esac
}

lista="$(listar "${GRUPOS[@]}")"
if [ -n "${SOLO:-}" ]; then
  read -ra pedidas <<<"$SOLO"
  for nombre in "${pedidas[@]}"; do
    grep -qxF -- "$nombre" <<<"$lista" || { echo "«$nombre» no está en los grupos ${GRUPOS[*]}." >&2; exit 2; }
  done
  lista="$(printf '%s\n' "${pedidas[@]}")"
fi
while IFS= read -r nombre; do
  imagen "$nombre" </dev/null
done <<<"$lista"
if [ "${SUBIR:-1}" = 1 ]; then
  echo "✓ Imágenes publicadas en ${REGISTRO} con el tag ${TAG}${SUFIJO:-}."
else
  echo "✓ Imágenes construidas, sin subir."
fi
