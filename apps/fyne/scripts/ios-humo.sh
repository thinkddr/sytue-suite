#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Arranque en frío de los .app de «empaquetar.sh iossimulator», sin cuenta
# ni sesión anterior. Nunca selecciona un simulador existente por «booted».
# bash apps/fyne/scripts/ios-humo.sh [--segundos 10] [--salida dir] apps/fyne/dist
set -euo pipefail

segundos=10
salida="${RUNNER_TEMP:-/tmp}/ios-humo"
while [ "$#" -gt 0 ]; do
  case "$1" in
    --segundos) segundos="${2:?}"; shift 2 ;;
    --salida) salida="${2:?}"; shift 2 ;;
    -*) echo "::error::opción desconocida: $1" >&2; exit 2 ;;
    *) break ;;
  esac
done
dir="${1:?falta el directorio con los .app del Simulador}"
[[ "$segundos" =~ ^[0-9]+$ ]] && [ "$segundos" -ge 5 ] || { echo "::error::--segundos necesita al menos 5" >&2; exit 2; }
shopt -s nullglob
apps=("$dir"/sytue-*-iossimulator.app)
[ "${#apps[@]}" -gt 0 ] || { echo "::error::no hay .app del Simulador en $dir" >&2; exit 1; }
mkdir -p "$salida"
salida="$(cd "$salida" && pwd)"
sim() { xcrun simctl "$@"; }
udid="$(sim create "Sytue-humo-$$" "${SYTUE_HUMO_IPHONE:-iPhone 17}")"
[[ "$udid" =~ ^[a-fA-F0-9-]{36}$ ]] || { echo "::error::simctl create no devolvió un identificador" >&2; exit 1; }
limpiar() {
  sim shutdown "$udid" >/dev/null 2>&1 || true
  sim delete "$udid"
}
trap limpiar EXIT
trap 'exit 143' INT TERM
sim bootstatus "$udid" -b >"$salida/arranque.log"
# simctl puede terminar con código cero aunque la migración haya fallado.
if grep -Fq 'Data Migration Failed' "$salida/arranque.log"; then
  echo "::error::falló la migración de iOS en el simulador (ver $salida/arranque.log)" >&2
  exit 1
fi

# La consola sigue unida al proceso hasta que este sale. No basta con que
# launch devuelva un PID: una ventana de error local también sigue viva.
capturar() {
  local nombre="$1" espera="$2"
  sleep "$espera"
  kill -0 "$consola" 2>/dev/null || return 1
  sim io "$udid" screenshot "$salida/$nombre.png" || return 1
  [ -s "$salida/$nombre.png" ] || return 1
  ! grep -E 'sincuenta: la app no se pudo abrir sin cuenta|panic: |fatal error: |Terminating app due to uncaught exception' "$registro"
}
probar() {
  local esquema secciones
  sim install "$udid" "$ruta" || return 1
  xcrun simctl launch --console "$udid" "$id" >"$registro" 2>&1 &
  consola=$!
  capturar "$nombre" "$segundos" || return 1
  secciones="$(bash "$(dirname "$0")/empaquetar.sh" secciones-humo "$nombre")" || return 1
  for esquema in $secciones; do
    echo "  $esquema"
    sim openurl "$udid" "$esquema:/" || return 1
    capturar "$nombre-$esquema" 5 || return 1
  done
}

mal=0
for ruta in "${apps[@]}"; do
  nombre="$(basename "$ruta" -iossimulator.app)"
  nombre="${nombre#sytue-}"
  id="$(plutil -extract CFBundleIdentifier raw "$ruta/Info.plist")"
  registro="$salida/$nombre.log"
  echo "── $nombre ($id)"
  consola=""
  if ! probar; then
    echo "::error::$nombre no completó el arranque en el simulador (ver $registro)" >&2
    mal=1
  fi
  if [ -n "$consola" ]; then
    sim terminate "$udid" "$id" >/dev/null 2>&1 || true
    kill "$consola" 2>/dev/null || true
    wait "$consola" 2>/dev/null || true
  fi
done
exit "$mal"
