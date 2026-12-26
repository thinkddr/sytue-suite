#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# ¿Cabe este job en el disco del CI? Si no cabe AHORA, se hace sitio y se espera
# turno. Solo si no llega a caber en todo el plazo se para, y lo hace al empezar,
# diciendo qué ocupa el disco, en vez de a los veinte minutos con «no space left
# on device».
#
#   scripts/ci-disco-libre.sh [GB que necesita el job, 20 por defecto]
#
# Dentro del contenedor del job, `/` es la capa del Docker del CI. Comparte disco
# con todo lo demás del CI: el BuildKit, el trabajo de los cuatro runners y las
# cachés del host (medido el 2026-12-21: mismas cifras de df en `/`, `/__w` y
# /var/cache/sytue-ci). Se miran también los inodos: un build ya murió con 31 GB
# libres y la tabla de inodos llena. El 28/09, con el disco al 100 %, los tres
# `trivy image` de la v3.7.14 cayeron a medio construir.
#
# TRES COSAS, por este orden (2026-12-21, después de un día entero de rojos por
# disco con 4-36 GB libres en un volumen de 228 GB):
#
#   1. RESERVA. Mirar el libre no basta: cuatro jobs que miran a la vez ven el
#      mismo hueco, entran los cuatro y lo llenan entre todos. Cada job que pasa
#      deja una reserva con sus GB, y el siguiente descuenta las de los demás. La
#      reserva es un fichero con un cerrojo (flock) que sostiene un proceso del
#      propio job: muere con el contenedor del job, termine como termine
#      (cancelado incluido), y con él la reserva. Un fichero sin cerrojo es de un
#      job que ya no existe y se borra. Las reservas viven en
#      /var/cache/sytue-ci/descargas/reservas-disco del frontal, visto como
#      /run/sytue-ci/reservas-disco o dentro de ~/.cache/sytue-descargas, según lo
#      que monte el job. Si no monta ninguno, no reserva: solo espera.
#   2. SITIO. Si falta, se poda la caché de compilación de Go compartida (si el job
#      la monta) con scripts/ci-podar-cache-go.sh y sus mismas garantías: llegó a
#      59 GB el 2026-12-21 con un tope de 12. Una sola poda a la vez.
#   3. TURNO. Si sigue sin caber, espera a que acaben otros jobs o pase la poda del
#      frontal (sytue-podar-ci, cada 15 min), hasta SYTUE_DISCO_ESPERA_MIN minutos.
#
# Ajustes (para las pruebas y para casos raros; los flujos usan los de por
# defecto): SYTUE_DISCO_RUTA, SYTUE_DISCO_ESPERA_MIN, SYTUE_DISCO_INTERVALO (s),
# SYTUE_DISCO_RESERVAS (directorio, u `off`), SYTUE_DISCO_RESERVA_SEG (vida máxima
# del proceso que sostiene la reserva: 4 h, más que el `timeout: 3h` del runner),
# SYTUE_DISCO_GO_BUILD y SYTUE_DISCO_DESGLOSE.
set -euo pipefail
min="${1:-20}"
ruta="${SYTUE_DISCO_RUTA:-/}"
espera_min="${SYTUE_DISCO_ESPERA_MIN:-20}"
intervalo="${SYTUE_DISCO_INTERVALO:-60}"
vida="${SYTUE_DISCO_RESERVA_SEG:-14400}"
aqui="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
go_build="${SYTUE_DISCO_GO_BUILD:-$HOME/.cache/go-build}"
desglose="${SYTUE_DISCO_DESGLOSE:-$aqui/ci-disco-desglose.sh}"

libre() { df -Pk "$ruta" | awk 'NR==2{print int($4/1048576)}'; }
inodos() { df -Pi "$ruta" | awk 'NR==2{if($2>0)print int($3*100/$2); else print 0}'; }

# Dónde se dejan las reservas: el primero que exista de los dos montajes del mismo
# directorio del host. Sin ninguno, «off».
reservas="${SYTUE_DISCO_RESERVAS:-}"
if [ -z "$reservas" ]; then
  reservas=off
  if [ -d /run/sytue-ci/reservas-disco ]; then
    reservas=/run/sytue-ci/reservas-disco
  elif [ -d "$HOME/.cache/sytue-descargas" ]; then
    reservas="$HOME/.cache/sytue-descargas/reservas-disco"
  fi
fi
if [ "$reservas" != off ] && ! mkdir -p "$reservas" 2>/dev/null; then
  echo "::warning::no se puede escribir en $reservas: este job no reserva disco, solo mira el libre"
  reservas=off
fi

# GB reservados por los jobs vivos. Lo que no tiene cerrojo es de un job que ya
# terminó: fuera. Se llama con el cerrojo de admisión tomado, así que nadie está a
# medio crear la suya.
reservado() {
  local total=0 f gb
  [ "$reservas" = off ] && { echo 0; return; }
  for f in "$reservas"/*.res; do
    [ -e "$f" ] || continue
    if flock -n "$f" true 2>/dev/null; then
      rm -f "$f"
      continue
    fi
    read -r gb _ <"$f" 2>/dev/null || gb=0
    [[ $gb =~ ^[0-9]+$ ]] || gb=0
    total=$((total + gb))
  done
  echo "$total"
}

cuantas() {
  [ "$reservas" = off ] && { echo 0; return; }
  local n=0 f
  for f in "$reservas"/*.res; do [ -e "$f" ] && n=$((n + 1)); done
  echo "$n"
}

# Deja la reserva de este job: un proceso aparte hereda el cerrojo y lo sostiene
# hasta que muere el contenedor del job (o pasa $vida). setsid y sin salida
# heredada: si no, el paso no termina hasta que acabe el proceso. Y sin el
# descriptor 8, el cerrojo de admisión: heredado, lo sostendría también, y nadie
# más podría pedir turno mientras viva este job.
reservar() {
  local f
  f="$reservas/$(date +%s)-${GITHUB_RUN_ID:-local}-${GITHUB_JOB:-job}-$$.res"
  printf '%s %s %s/%s\n' "$min" "${GITHUB_RUN_ID:-local}" "${GITHUB_WORKFLOW:-?}" "${GITHUB_JOB:-?}" >"$f"
  exec 9<"$f"
  flock -x 9
  setsid -f sleep "$vida" </dev/null >/dev/null 2>&1 8>&-
  exec 9<&-
  echo "reserva: $min GB hasta que termine este job ($(basename "$f"))"
}

# Poda la caché de Go compartida, si el job la monta y nadie la está podando ya.
podar_go() {
  [ -d "$go_build" ] || return 0
  local cerrojo="/dev/null"
  [ "$reservas" != off ] && cerrojo="$reservas/.poda-go"
  (
    flock -n 7 || { echo "otro job ya está podando la caché de Go"; exit 0; }
    SYTUE_CI_CACHE_GO_BUILD="$go_build" SYTUE_CI_CACHE_GO_MOD="$HOME/go/pkg/mod" \
      "$aqui/ci-podar-cache-go.sh" || true
  ) 7>>"$cerrojo"
}

fin=$(($(date +%s) + espera_min * 60))
podado=0
aviso=0
while :; do
  if [ "$reservas" != off ]; then
    exec 8>>"$reservas/.admision"
    flock -w 120 8 || true
  fi
  l="$(libre)"
  i="$(inodos)"
  r="$(reservado)"
  disponible=$((l - r))
  if [ "$disponible" -ge "$min" ] && [ "$i" -lt 95 ]; then
    echo "disco del CI: ${l} GB libres, ${r} GB reservados por otros jobs, inodos al ${i} % (este job pide ${min} GB)"
    [ "$reservas" != off ] && reservar
    [ "$reservas" != off ] && exec 8>&-
    exit 0
  fi
  [ "$reservas" != off ] && exec 8>&-

  if [ "$podado" = 0 ]; then
    podado=1
    echo "disco del CI: ${l} GB libres, ${r} GB reservados por $(cuantas) jobs, inodos al ${i} %; este job pide ${min} GB: se poda la caché de Go"
    podar_go
    continue
  fi
  if [ "$(date +%s)" -ge "$fin" ]; then
    echo "::error::El disco del CI tiene ${l} GB libres (${r} GB reservados por otros jobs) y los inodos al ${i} %; este job necesita ${min} GB y no ha cabido en ${espera_min} min. No se empieza para no morir a medias con «no space left on device». Lo que ocupa el disco, abajo; la poda del frontal es sytue-podar-ci (docs/operations.md#poda-ci-frontal)." >&2
    "$desglose" || true
    exit 1
  fi
  if [ $(($(date +%s) - aviso)) -ge 300 ]; then
    aviso="$(date +%s)"
    echo "esperando sitio: ${l} GB libres, ${r} GB reservados por $(cuantas) jobs, inodos al ${i} %; este job pide ${min} GB (como mucho hasta las $(date -d "@$fin" +%H:%M 2>/dev/null || echo "$fin"))"
  fi
  sleep "$intervalo"
done
