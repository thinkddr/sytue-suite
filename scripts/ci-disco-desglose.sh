#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# ¿QUÉ llena el disco del CI? Lo mide desde dentro de un job, sin entrar en el
# frontal: el volumen /srv/ci es el `/` del contenedor del job, y desde ahí se
# ven el Docker del CI (por el proxy: /system/df e /images/json, que el proxy sí
# abre), el BuildKit del CI (`buildctl du`, que solo lee), las cachés del host
# montadas en el job y el directorio de trabajo de este runner.
#
#   scripts/ci-disco-desglose.sh
#
# Solo lee: no borra nada ni toma cerrojos. Lo que no puede medir lo dice y
# sigue. Lo llama `ci-disco-libre.sh` cuando no deja empezar un job, y el flujo
# `disco-ci` cada hora, para que cada rojo por disco traiga su porqué.
#
# Por qué existe (2026-12-21): el volumen del CI (229 GB) amaneció con 26-36 GB
# libres y pasó el día entre 4 y 13 GB, cuando la poda del frontal lo deja en el
# 45 % (unos 126 GB libres). Sin entrar en el frontal no había forma de saber
# qué ocupaba el resto.
set -uo pipefail

DOCKER_SOCK="${DOCKER_HOST:-unix:///run/sytue-ci/docker.sock}"
DOCKER_SOCK="${DOCKER_SOCK#unix://}"
BUILDKIT="${BUILDKIT_HOST:-unix:///run/sytue-ci/buildkitd.sock}"
CACHES="${SYTUE_DISCO_CACHES:-$HOME/.cache/go-build $HOME/go/pkg/mod $HOME/.cache/golangci-lint $HOME/.cache/sytue-descargas $HOME/.cache/sytue-trivy-host}"
TRABAJO="${SYTUE_DISCO_TRABAJO:-/__w}"
# du sobre la caché de Go (cientos de miles de ficheros) puede tardar: con un
# tope, un desglose lento no se come el tiempo del job.
TOPE_DU="${SYTUE_DISCO_TOPE_DU:-120}"

gb() { awk -v b="${1:-0}" 'BEGIN{printf "%.1f GB", b/1073741824}'; }

seccion() { printf '\n── %s\n' "$1"; }

seccion "volúmenes (¿comparten el disco de / ?)"
# Dentro del contenedor, el st_dev de un montaje no coincide con el del overlay de
# `/` aunque debajo esté el mismo sistema de ficheros (medido el 2026-12-21: todo
# «otro disco» con las mismas cifras). Se comparan tamaño y usado de df; el usado,
# con 1 GB de margen: entre dos `df` del mismo disco ocupado cambia (con la cifra
# exacta, hasta `/` salía «otro disco» de sí mismo).
cifras() { df -Pk "$1" 2>/dev/null | awk 'NR==2{print $2" "$3}'; }
raiz_cifras="$(cifras /)"
for ruta in / $TRABAJO $CACHES; do
  [ -e "$ruta" ] || { printf '  %-45s no está montado en este job\n' "$ruta"; continue; }
  mismo="otro disco"
  if awk -v a="$(cifras "$ruta")" -v b="$raiz_cifras" 'BEGIN{
       split(a, x, " "); split(b, y, " "); d = x[2] - y[2]; if (d < 0) d = -d
       exit !(x[1] != "" && x[1] == y[1] && d < 1048576) }'; then
    mismo="mismo disco que /"
  fi
  df -Pk "$ruta" 2>/dev/null | awk -v r="$ruta" -v m="$mismo" \
    'NR==2{printf "  %-45s %4d GB de %4d GB usados, %4d GB libres  (%s)\n", r, $3/1048576, $2/1048576, $4/1048576, m}'
done

seccion "Docker del CI (/images/json)"
# El programa va en un heredoc y no entre comillas simples: así puede usar
# comillas dentro, y bookworm trae Python 3.11, que no admite `\"` en una f-string.
read -r -d '' RESUMEN_DOCKER <<'PY'
import json, sys
from datetime import datetime, timezone
imgs = json.load(sys.stdin)
d = {}
def g(b):
    return f"{(b or 0) / 1073741824:.1f} GB"
# Size cuenta las capas compartidas en cada imagen; SharedSize (con ?shared-size=1)
# dice cuánto de eso comparte: Size - SharedSize es lo que es solo suyo.
propio = sum((i.get('Size') or 0) - max(i.get('SharedSize') or 0, 0) for i in imgs)
print(f"  imágenes: {len(imgs)}; {g(propio)} solo suyos, más lo compartido entre ellas")
def nombre(i):
    t = [x for x in (i.get('RepoTags') or []) if x != '<none>:<none>']
    if t:
        return t[0].rsplit(':', 1)[0]
    dg = [x for x in (i.get('RepoDigests') or []) if x != '<none>@<none>']
    return dg[0].split('@')[0] + ' (por digest)' if dg else '(colgante)'
ahora = datetime.now(timezone.utc).timestamp()
grupos = {}
for i in imgs:
    gr = grupos.setdefault(nombre(i), [0, 0, ahora])
    gr[0] += 1
    gr[1] += i.get('Size') or 0
    gr[2] = min(gr[2], i.get('Created') or ahora)
print('  imágenes por repositorio, las 25 que más ocupan (el tamaño cuenta las capas compartidas):')
for k, (n, s, c) in sorted(grupos.items(), key=lambda x: -x[1][1])[:25]:
    print(f"    {g(s):>9}  {n:4d}  la más vieja de hace {int((ahora - c) / 3600):5d} h  {k}")
PY
if [ -S "$DOCKER_SOCK" ] && command -v curl >/dev/null && command -v python3 >/dev/null; then
  if img_json="$(curl -fsS --max-time 90 --unix-socket "$DOCKER_SOCK" 'http://docker/images/json?shared-size=1' 2>&1)"; then
    python3 -c "$RESUMEN_DOCKER" <<<"$img_json" || echo "  /images/json contestó algo que no se entiende"
  else
    echo "  el proxy de Docker no contestó a /images/json: ${img_json:0:200}"
  fi
else
  echo "  sin socket de Docker ($DOCKER_SOCK), curl o python3: no se mide"
fi

seccion "Docker del CI: contenedores (/system/df?type=container)"
# El proxy no abre /containers, pero sí /system/df. Con ?type=container solo
# calcula lo escrito por cada contenedor: un contenedor de job que sigue vivo
# porque su runner murió a medias (el job se queda sin log) no lo poda nadie.
read -r -d '' RESUMEN_CONTENEDORES <<'PY'
import json, sys, time
d = json.load(sys.stdin)
cont = d.get('Containers') or []
vols = d.get('Volumes') or []
def g(b):
    return f"{(b or 0) / 1073741824:.1f} GB"
ahora = time.time()
total = sum(c.get('SizeRw') or 0 for c in cont)
print(f"  contenedores: {len(cont)}, {g(total)} escritos en sus capas")
estados = {}
for c in cont:
    e = c.get('State', '?')
    n, b = estados.get(e, (0, 0))
    estados[e] = (n + 1, b + (c.get('SizeRw') or 0))
for e, (n, b) in sorted(estados.items()):
    print(f"    {e:10s} {n:4d}  {g(b):>9}")
print("  los 20 que más han escrito:")
for c in sorted(cont, key=lambda c: -(c.get('SizeRw') or 0))[:20]:
    horas = int((ahora - (c.get('Created') or ahora)) / 3600)
    nombre = (c.get('Names') or ['?'])[0][:48]
    print(f"    {g(c.get('SizeRw')):>9}  {c.get('State', '?'):8s} hace {horas:4d} h  {nombre}  {str(c.get('Image', '?'))[:40]}")
if vols:
    tam = sorted((v.get('UsageData') or {}).get('Size', 0) or 0 for v in vols)
    sin_uso = [v for v in vols if ((v.get('UsageData') or {}).get('RefCount', 1) or 0) == 0]
    anonimos = [v for v in sin_uso if len(v.get('Name', '')) == 64 and all(ch in '0123456789abcdef' for ch in v.get('Name', ''))]
    def pct(p):
        return tam[min(len(tam) - 1, int(len(tam) * p))]
    print(f"  volúmenes: {len(vols)}, {g(sum(tam))}; mediana {g(pct(0.5))}, p95 {g(pct(0.95))}, máximo {g(tam[-1])}")
    print(f"    sin ningún contenedor: {len(sin_uso)} ({g(sum((v.get('UsageData') or {}).get('Size', 0) or 0 for v in sin_uso))}), anónimos de ellos: {len(anonimos)}")
    for v in sorted(vols, key=lambda v: -((v.get('UsageData') or {}).get('Size', 0) or 0))[:5]:
        u = v.get('UsageData') or {}
        print(f"    {g(u.get('Size')):>9}  usado por {u.get('RefCount', '?')}  {v.get('CreatedAt', '?')[:16]}  {str(v.get('Name', '?'))[:20]}")
PY
if [ -S "$DOCKER_SOCK" ] && command -v curl >/dev/null && command -v python3 >/dev/null; then
  if df_json="$(curl -fsS --max-time 300 --unix-socket "$DOCKER_SOCK" 'http://docker/system/df?type=container&type=volume' 2>&1)"; then
    python3 -c "$RESUMEN_CONTENEDORES" <<<"$df_json" || echo "  /system/df contestó algo que no se entiende"
  else
    echo "  el proxy de Docker no contestó a /system/df en 300 s: ${df_json:0:200}"
  fi
else
  echo "  sin socket de Docker ($DOCKER_SOCK), curl o python3: no se mide"
fi

seccion "BuildKit del CI (buildctl du)"
if command -v buildctl >/dev/null; then
  # La última línea de `du` es el total; las de arriba, cada registro de caché.
  timeout 120 buildctl --addr "$BUILDKIT" --timeout 30 du 2>/dev/null | tail -3 | sed 's/^/  /' ||
    echo "  el BuildKit del CI no contestó ($BUILDKIT)"
else
  echo "  este job no trae buildctl: no se mide (accion.sh buildctl lo instala)"
fi

seccion "caché de compilación de Go, por último uso (el mtime que Go pone al usarla)"
if [ -d "$HOME/.cache/go-build" ]; then
  timeout "$TOPE_DU" find "$HOME/.cache/go-build" -type f -printf '%T@ %A@ %s\n' 2>/dev/null |
    awk -v ahora="$(date +%s)" '
      { u = ($1 > $2 ? $1 : $2); h = (ahora - u) / 3600
        b = (h < 6 ? "a) menos de 6 h" : h < 24 ? "b) de 6 h a 1 día" : h < 120 ? "c) de 1 a 5 días" : "d) más de 5 días")
        t[b] += $3; n[b]++ }
      END { for (k in t) printf "  %-22s %8.1f GB  %8d ficheros\n", k, t[k]/1073741824, n[k] }' | sort
else
  echo "  este job no monta la caché de Go"
fi

seccion "cachés del host montadas en el job y trabajo de este runner"
for ruta in $CACHES "$TRABAJO"/*; do
  [ -e "$ruta" ] || continue
  bytes="$(timeout "$TOPE_DU" du -sxb "$ruta" 2>/dev/null | cut -f1)"
  if [ -n "$bytes" ]; then
    printf '  %10s  %s\n' "$(gb "$bytes")" "$ruta"
  else
    printf '  %10s  %s\n' "> ${TOPE_DU} s" "$ruta"
  fi
done
exit 0
