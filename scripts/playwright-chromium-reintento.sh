#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# `playwright install --with-deps chromium` con reintentos.
#
# POR QUÉ EXISTE. `--with-deps` instala con apt las bibliotecas que necesita
# Chromium, y apt baja los índices de deb.debian.org. El 2026-11-25 (ci-frontend de
# v3.27.3, ejecución 45712055771) el runner no llegó a conectar con ese espejo
# («connection timed out»): apt no encontró ningún paquete, Chromium no se instaló
# y las cinco pruebas de navegador de `accesibilidad-office` cayeron sin haber
# arrancado («Looks like Playwright was just installed»). Ningún fallo del código;
# la release, en rojo igual.
#
# QUÉ HACE. Pide a apt que reintente cada descarga (Acquire::Retries, solo si el
# job es root y hay apt: el contenedor de CI) y repite la instalación entera hasta
# cuatro veces, con espera creciente. Si la cuarta también falla, sale con su
# código: un espejo caído de verdad sigue siendo rojo, con lo que contestó.
#
# Uso: scripts/playwright-chromium-reintento.sh [directorio con node_modules]
set -uo pipefail

cd "${1:-.}" || exit 1

if [ "$(id -u)" = 0 ] && [ -d /etc/apt/apt.conf.d ]; then
  printf 'Acquire::Retries "5";\nAcquire::http::Timeout "30";\n' >/etc/apt/apt.conf.d/80-sytue-reintentos
fi

# En el contenedor unificado (Go + Bun, sin Node), Playwright se invoca con Bun.
# Si la caché del navegador es compartida entre runners (/github/home/.cache/ms-playwright),
# serializamos sólo la descarga del binario con flock; las bibliotecas de sistema
# (install-deps) son locales de cada contenedor y corren en paralelo.
playwright_cli() {
  bun ./node_modules/.bin/playwright "$@"
}

chromium_listo() {
  local ruta
  ruta="$(bun -e 'import {chromium} from "playwright"; console.log(chromium.executablePath())' 2>/dev/null || true)"
  [ -n "$ruta" ] && [ -x "$ruta" ]
}

instalar_chromium() {
  local cache_dir="${PLAYWRIGHT_BROWSERS_PATH:-$HOME/.cache/ms-playwright}"
  if ! chromium_listo; then
    if [ -d "$cache_dir" ] && [ -w "$cache_dir" ] && command -v flock >/dev/null 2>&1; then
      (
        flock -w 300 9
        chromium_listo || playwright_cli install chromium
      ) 9>"$cache_dir/.sytue-install.lock" || return $?
    else
      playwright_cli install chromium || return $?
    fi
  else
    echo "  chromium de Playwright: de la caché del runner, sin descargar"
  fi
  if [ "$(uname -s)" = Linux ] && [ "$(id -u)" = 0 ]; then
    playwright_cli install-deps chromium || return $?
  fi
}

intento=1
while true; do
  instalar_chromium && exit 0
  codigo=$?
  [ "$intento" -lt 4 ] || exit "$codigo"
  echo "::warning::playwright chromium falló (intento $intento de 4); se reintenta en $((intento * 20)) s"
  sleep $((intento * 20))
  intento=$((intento + 1))
done
