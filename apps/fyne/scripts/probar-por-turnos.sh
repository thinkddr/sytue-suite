#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# probar-por-turnos.sh TURNOS PAQUETE [indicadores de go test…]
#
# Todas las pruebas de un paquete, repartidas en TURNOS procesos de dos en dos, cada uno
# con su propio plazo. Es para CertiPDF, que con `-race` ya no cabe en los 35 minutos: son
# muchas y cortas, no hay una lenta que arreglar.
#
# ci-desktop las reparte igual, pero compila el binario una vez porque allí no hay caché
# entre ejecuciones. Aquí sí: con `go test -run`, un turno en verde no se repite si no
# cambia nada de lo que usa.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

turnos="${1:?faltan los turnos}" paquete="${2:?falta el paquete}"
shift 2
dir="$(mktemp -d "${TMPDIR:-/tmp}/turnos.XXXXXX")"
trap 'rm -rf "$dir"' EXIT

# Lo que corre `go test` sin `-run`: también las semillas de los fuzz y los ejemplos.
go test "$@" -list . "$paquete" >"$dir/lista"
grep -E '^(Test|Fuzz|Example)' "$dir/lista" >"$dir/todas"
echo "    $paquete: $(wc -l <"$dir/todas" | tr -d ' ') pruebas en $turnos turnos"

turno() {
  local n="$1" estas
  shift
  estas="$(awk -v t="$n" -v n="$turnos" 'NR % n == t' "$dir/todas" | paste -sd'|' -)"
  [ -n "$estas" ] || { echo "  ✗ el turno $n de $paquete está vacío." >&2; return 1; }
  go test "$@" -run "^($estas)\$" "$paquete"
}

fallo=0
for ((i = 0; i < turnos; i += 2)); do
  turno "$i" "$@" & uno=$!
  dos=""
  if [ $((i + 1)) -lt "$turnos" ]; then turno $((i + 1)) "$@" & dos=$!; fi
  wait "$uno" || fallo=1
  [ -z "$dos" ] || wait "$dos" || fallo=1
done
exit "$fallo"
