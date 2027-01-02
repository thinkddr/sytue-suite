# shellcheck shell=bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# Lo que hace falta para que un guion del CI se pueda EJECUTAR también en el
# portátil. No es comodidad: los gates de pre-push ejecutan estos guiones, y un
# gate que solo pasa en Linux acaba normalizando el `git push --no-verify`, que
# es peor que no tener gate.
#
# Se importa, no se copia: lo usan `publicar-imagen-go.sh` y
# `publicar-imagen-frontend.sh`, que llevan siete `timeout` cada uno, y los
# generadores de la marca con su gate (`magick_con_rsvg`).

# `timeout` es de GNU coreutils y el macOS de serie no lo trae. Se define SOLO
# si falta, así que en Linux —donde corre el CI de verdad— sigue usándose el
# binario y esto no cambia nada.
#
# `perl -e alarm` y no un watchdog en bash: un watchdog mata el subshell pero
# deja vivo al hijo, que es justo lo que se quería acotar. Es el mismo recurso
# que ya usa el guardián del entorno efímero, por el mismo motivo. La alarma
# sobrevive al `exec` —POSIX conserva los temporizadores pendientes—, y SIGALRM
# sin manejador mata el proceso, que es el comportamiento que se busca.
if ! command -v timeout >/dev/null 2>&1; then
  timeout() {
    local segundos="$1"
    shift
    perl -e 'alarm shift; exec @ARGV' "$segundos" "$@"
  }
fi

# reintentar ejecuta un mandato que habla con una dependencia remota. Un error
# transitorio del registro no invalida una imagen que ya se construyó; se prueba
# de nuevo con una espera acotada y se devuelve el fallo real si persiste.
reintentar() { # <intentos> <espera en segundos> <mandato...>
  local intentos="$1" espera="$2" intento estado
  shift 2
  for ((intento = 1; intento <= intentos; intento++)); do
    if "$@"; then
      return 0
    else
      estado=$?
    fi
    [ "$intento" -eq "$intentos" ] && return "$estado"
    echo "${0##*/}: $* falló (intento $intento/$intentos); reintentando en ${espera}s" >&2
    sleep "$espera"
  done
}

# crane_reintentando es una orden de `crane` contra un registro, con su tope de tiempo
# y los reintentos de `reintentar`. La construcción ya se reintentaba y las órdenes de
# `crane` que la siguen no, así que un solo tropiezo del registro tumbaba el turno con
# la imagen ya construida y subida. Pasó dos veces:
#   - v3.27.8: `crane rebase` recibió «DENIED» de ghcr.io al leer el manifiesto que el
#     mismo turno acababa de subir con la misma credencial, y en ese turno el frontend
#     anterior hizo lo mismo sin problema.
#   - v3.27.3: `crane digest` de la base (`oven/bun`, en Docker Hub) se topó con el
#     límite de descargas sin cuenta (TOOMANYREQUESTS).
# Todas son repetibles: `digest` e `index append` dan lo mismo, y `append`, `mutate` y
# `rebase` reescriben la misma etiqueta. `rebase` se repite bien si falla antes de
# subir, como aquí; si fallara después, el reintento también fallaría y el turno se
# quedaría en rojo, como hasta ahora. CRANE_INTENTOS y CRANE_ESPERA (segundos)
# ajustan los reintentos; las pruebas ponen la espera a 0.
crane_reintentando() { # <tope en segundos> <argumentos de crane...>
  local tope="$1"
  shift
  reintentar "${CRANE_INTENTOS:-4}" "${CRANE_ESPERA:-45}" timeout "$tope" crane "$@"
}

# magick_con_rsvg deja delante en el PATH un ImageMagick que dibuje los SVG con
# librsvg, como el del CI, y devuelve 1 (con un aviso) si en este equipo no hay ninguno.
#
# El `imagemagick` de Homebrew viene SIN librsvg: dibuja los SVG por otra vía y los
# iconos salen distintos. Medido el 2026-12-28: 16 de ellos pasaban del umbral de
# `lint:marca` (hasta 0,118 en los de www) y el gate rechazaba cualquier empuje de
# frontend desde un Mac, sin que nadie hubiera tocado la marca. `imagemagick-full` sí lo
# lleva, pero Homebrew no lo pone en el PATH, así que se busca donde lo deja.
magick_con_rsvg() {
  local dir
  for dir in "" /opt/homebrew/opt/imagemagick-full/bin/ /usr/local/opt/imagemagick-full/bin/; do
    grep -q '(RSVG ' <<<"$("${dir}magick" -list format 2>/dev/null)" || continue
    [ -z "$dir" ] || export PATH="${dir%/}:$PATH"
    return 0
  done
  echo "⚠ ${0##*/}: no hay un ImageMagick con librsvg; los iconos no saldrían como en el CI." >&2
  echo "  En macOS: brew install imagemagick-full" >&2
  return 1
}
