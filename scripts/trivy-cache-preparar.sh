#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# Reutiliza la base de vulnerabilidades de Trivy montada en el host
# (/var/cache/sytue-ci/trivy → /github/home/.cache/sytue-trivy-host) sin
# provocar contención en los BoltDB locales de Trivy (`fanal.db`):
#   - `actualizar`: bajo flock exclusivo refresca `db/` si falta o tiene > 2 h.
#   - `semilla <destino>`: bajo flock compartido copia `db/` al directorio de
#     caché privado del job o worker (`TRIVY_CACHE_DIR=<destino>`).
#
# Si no existe el directorio del host (pruebas unitarias o jobs CI-04 sin
# montaje compartido), no hace nada y Trivy usa su caché efímera habitual.
set -euo pipefail

HOST_CACHE="${SYTUE_TRIVY_HOST_CACHE:-/github/home/.cache/sytue-trivy-host}"
TTL_MIN="${SYTUE_TRIVY_DB_TTL_MIN:-120}"
LOCK="$HOST_CACHE/.db.lock"

[ -d "$HOST_CACHE" ] || exit 0
command -v flock >/dev/null 2>&1 || exit 0

modo="${1:-}"
case "$modo" in
  actualizar)
    command -v trivy >/dev/null 2>&1 || exit 0
    (
      flock -x 9
      fresco=""
      if [ -s "$HOST_CACHE/db/trivy.db" ] && [ -s "$HOST_CACHE/db/metadata.json" ]; then
        fresco="$(find "$HOST_CACHE/db/metadata.json" -mmin "-$TTL_MIN" 2>/dev/null || true)"
      fi
      if [ -z "$fresco" ]; then
        if ! trivy image --download-db-only --cache-dir "$HOST_CACHE"; then
          echo "⚠ No se pudo refrescar la caché compartida de Trivy; cada escaneo descargará su base" >&2
        fi
      fi
    ) 9>"$LOCK"
    ;;
  semilla)
    destino="${2:?falta directorio destino para la caché privada de Trivy}"
    mkdir -p "$destino"
    (
      flock -s 9
      if [ -s "$HOST_CACHE/db/trivy.db" ] && [ -s "$HOST_CACHE/db/metadata.json" ]; then
        rm -rf "$destino/db"
        cp -a "$HOST_CACHE/db" "$destino/db"
      fi
    ) 9>"$LOCK"
    ;;
  *)
    echo "uso: $0 actualizar | semilla <dir>" >&2
    exit 2
    ;;
esac
