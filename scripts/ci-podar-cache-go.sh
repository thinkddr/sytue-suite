#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# PONE TOPE A LA CACHÉ DE COMPILACIÓN DE GO QUE COMPARTEN LOS TRES RUNNERS.
#
#   ci-podar-cache-go.sh [raiz=/var/cache/sytue-ci] [tope_gb=12] [dias=7]
#
# Rutas sueltas con SYTUE_CI_CACHE_GO_BUILD y SYTUE_CI_CACHE_GO_MOD; el suelo, en
# minutos, con SYTUE_CI_CACHE_SUELO_MIN (360).
#
# POR QUÉ EXISTE. Desde que `/var/cache/sytue-ci/go-build` y `go-mod` se montan
# en todos los contenedores de job (ver .github/RUNNERS.md), la caché ya no se
# tira a cada ejecución: crece. Y crece sin techo. Medido en el piloto, que lleva
# meses compilando este mismo módulo: `~/.cache/go-build` = 28 GB con 143 604
# ficheros. El disco del frontal está al 76 % (137 de 180 GB) y ahí abajo también
# viven Pangolin y el SFU de Rooms EN PRODUCCIÓN: una caché sin tope no deja un
# CI lento, deja el frontal lleno. Ya pasó el 2026-09-20 —«la caché de módulos de
# Go del CI, envenenada por un disco lleno»—, donde un `go mod download` a medias
# dejó un zip truncado que luego se sirvió a todos los jobs.
#
# LA PODA DE GO NO BASTA, y se comprobó: Go recorta solo las entradas sin usar en
# 5 días (deja su marca en `trim.txt`, y en el piloto había corrido ese mismo
# día). Aun así eran 28 GB, porque en 5 días de compilar cabe mucho. El recorte
# por antigüedad es de Go; el TOPE no lo pone nadie, y es este guion.
#
# ───────────────────────────── POR QUÉ ES SEGURO MIENTRAS SE CONSTRUYE ────────
# Un job dura como mucho 3 h (`timeout: 3h` en los `config.yml` de los runners),
# y aquí no se borra NADA usado en las últimas 6 h. «Usado» lo dice el mtime, que
# Go pone a mano: cada vez que una construcción saca algo de la caché le hace
# `Chtimes` si su mtime tiene más de una hora (`mtimeInterval` en
# cmd/go/internal/cache, el mismo dato con el que Go recorta lo suyo a los 5
# días). Así que lo que un build en curso ha buscado tiene, como mucho, una hora
# de mtime, y lo protege el suelo con holgura; y lo que aún no ha buscado y se
# borra es un fallo de caché, que se recompila. Se exige además que el atime
# también sea viejo: con `relatime` no es un dato fino, pero nunca está de más.
#
# ESO VALE EN EL MOMENTO DE BORRAR, no en el de hacer la lista. El paso 2 lista
# primero y tarda minutos en borrar; el 2026-12-23 un job arrancó en medio, encontró
# en la caché lo que ya estaba apuntado para irse y se quedó sin ello al enlazar («no
# such file or directory» en 152 paquetes de la v4.1.0). Por eso cada fichero se
# vuelve a mirar justo antes de borrarlo.
#
# HASTA EL 2026-12-21 EL SUELO ERA DE 24 H, y medido sobre el atime, que con
# `relatime` solo se actualiza si tiene más de un día: con él, 24 h era el mínimo
# honrado. Pero 24 h es más de lo que la caché tarda en desbordarse: ese día
# llegó a 59 GB con el tope en 12, porque se escribió casi entera en menos de un
# día (un cambio de toolchain recompila todo, y los tests con -race y cobertura
# llevan sus propias variantes) y nada de eso era podable. Con el mtime de Go el
# suelo puede bajar a 6 h sin perder la garantía.
#
# Esa propiedad es la que evita repetir el incidente del 2026-09-21, en el que
# una limpieza global le borró las capas a un job a media construcción. Corre de
# madrugada en el frontal (ver el instalador) y, además, desde los propios jobs
# cuando el disco no les deja empezar (scripts/ci-disco-libre.sh) y cada hora en
# el flujo disco-ci: la caché es un montaje del host, la misma en todos.
#
# ───────────────────────────── QUÉ SE PODA Y QUÉ NO ───────────────────────────
# `go-build` es direccionable por contenido: cada fichero es independiente y
# borrar uno de más solo provoca que se recompile ese paquete. Se poda por
# fichero, sin riesgo.
#
# `go-mod` NO. Un módulo extraído es un ÁRBOL y Go no comprueba que esté
# completo: media carpeta borrada no se detecta, se lee, y el fallo sale luego en
# otro sitio —que es la forma exacta del envenenamiento del 2026-09-20—. Y
# además no hace falta: está acotado por `go.sum` y se midió en 209 MB para las
# imágenes de la suite, 2,1 GB en un puesto con meses de trabajo encima. Así que
# aquí solo se MIDE y se avisa.
# ponytail: techo conocido. El día que `go-mod` pase de su aviso, lo correcto no
# es borrar ficheros sueltos sino carpetas `<módulo>@<versión>` enteras por
# antigüedad; hasta entonces sería código sin un problema que resolver.
set -uo pipefail

raiz="${1:-${SYTUE_CI_CACHE_RAIZ:-/var/cache/sytue-ci}}"
tope_gb="${2:-${SYTUE_CI_CACHE_TOPE_GB:-12}}"
dias="${3:-${SYTUE_CI_CACHE_DIAS:-7}}"

# Dentro de un job (scripts/ci-disco-libre.sh) la caché no cuelga de una raíz común:
# go-build está en ~/.cache/go-build y go-mod en ~/go/pkg/mod. Allí se da la ruta.
construccion="${SYTUE_CI_CACHE_GO_BUILD:-$raiz/go-build}"
modulos="${SYTUE_CI_CACHE_GO_MOD:-$raiz/go-mod}"
tope=$((tope_gb * 1024 * 1024 * 1024))
# El suelo de protección, en minutos, que es lo que entienden `find -amin` y
# `-mmin`. `-atime +0` sería «más de 24 h» en días enteros y redondea hacia donde
# no queremos; en minutos se dice lo que se quiere decir.
protegido="${SYTUE_CI_CACHE_SUELO_MIN:-360}"

tam() { du -sb "$1" 2>/dev/null | cut -f1; }
gb() { awk -v b="${1:-0}" 'BEGIN { printf "%.1f", b / 1073741824 }'; }

[ -d "$construccion" ] || { echo "· no hay $construccion: nada que podar"; exit 0; }

antes="$(tam "$construccion")"
echo "── go-build: $(gb "$antes") GB antes (tope ${tope_gb} GB, antigüedad ${dias} d)"

# 1. POR ANTIGÜEDAD, sin usar ni por mtime ni por atime. El suelo sobra aquí
#    —$dias es mucho mayor—, pero se deja escrito para que la regla se lea en los
#    dos sitios y para que bajar `dias` por una urgencia no se coma la protección.
find "$construccion" -type f -mtime "+$dias" -atime "+$dias" -mmin "+$protegido" -amin "+$protegido" -delete 2>/dev/null

# 2. POR TAMAÑO, si aún sobra. Se borra lo menos usado primero, que es lo que
#    menos va a hacer falta luego, y se para en cuanto se entra en el tope.
ahora="$(tam "$construccion")"
if [ "${ahora:-0}" -gt "$tope" ]; then
  echo "── sigue en $(gb "$ahora") GB: se borra lo menos usado hasta bajar del tope"
  sobra=$((ahora - tope))
  # El suelo NO es decorativo en este paso: aquí sí se llega a ficheros
  # recientes, y es el único cerrojo que impide robarle el suelo a un job vivo.
  # Lo menos usado primero, por el mtime que Go pone al usar. Y se vuelve a mirar al
  # borrar (`-ot`, sin lanzar un proceso por fichero): lo que un job haya usado desde
  # que se hizo la lista ya no es más viejo que `corte`. Sin `corte`, no borra nada.
  corte="$(mktemp)"
  trap 'rm -f "$corte"' EXIT
  touch -d "$protegido minutes ago" "$corte"
  find "$construccion" -type f -mmin "+$protegido" -amin "+$protegido" -printf '%T@\t%s\t%p\0' 2>/dev/null |
    sort -zn |
    while IFS=$'\t' read -r -d '' _ bytes ruta; do
      [ "$sobra" -gt 0 ] || break
      [ "$ruta" -ot "$corte" ] || continue
      rm -f "$ruta" 2>/dev/null && sobra=$((sobra - bytes))
    done
fi

# Go guarda en trim.txt cuándo recortó por última vez; si lo borramos, vuelve a
# recortar antes de tiempo. Cuesta un fichero de 11 bytes dejarlo en su sitio.
find "$construccion" -mindepth 1 -type d -empty -delete 2>/dev/null

despues="$(tam "$construccion")"
echo "── go-build: $(gb "$despues") GB después (liberados $(gb $((antes - despues))) GB)"

if [ -d "$modulos" ]; then
  m="$(tam "$modulos")"
  echo "── go-mod: $(gb "$m") GB (no se poda; ver la cabecera)"
  if [ "${m:-0}" -gt $((5 * 1024 * 1024 * 1024)) ]; then
    echo "AVISO: go-mod pasa de 5 GB. Con los runners parados: rm -rf $modulos" >&2
  fi
fi

# Nunca falla: limpiar no es el trabajo, y un fallo aquí no puede parecerse a un
# CI roto. Es la misma regla que ci-podar-docker.sh.
exit 0
