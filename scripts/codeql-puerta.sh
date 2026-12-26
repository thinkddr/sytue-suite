#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# La puerta de CodeQL del job `codeql` de security.yml.
#
#   scripts/codeql-puerta.sh <resultado.sarif>...
#
# POR QUÉ EXISTE. sytue-suite pasa CodeQL (security-extended) en cada PR, y su check
# «CodeQL» se pone en rojo con una alerta de seguridad alta o crítica. Las PR de
# sincronización de v4.0.41 a v4.0.44 se quedaron sin fusionar por cuatro alertas
# altas que nacieron aquí (Mail y el proveedor de sesión de Android) y que aquí nadie
# veía: el problema se descubría en la suite, una release después de otra. Esta
# puerta aplica el MISMO criterio sobre sytue-one antes de que nada salga.
#
# EL CRITERIO, el del check de la suite con su configuración por defecto:
#   - una regla con `security-severity` cuenta si vale 7.0 o más (alta, crítica);
#   - una regla sin `security-severity` cuenta si su nivel es `error`;
#   - un resultado suprimido en el código (`suppressions`) no cuenta.
# Hay una diferencia, y es a propósito: el check de una PR solo mira las alertas
# NUEVAS en lo que toca la PR; aquí no hay base con la que comparar (sytue-one es
# privado y sin code scanning), así que cuenta TODO lo que hay en el árbol. Lo que
# se decida aceptar va con fecha en compliance/supply-chain/codeql-aceptadas.tsv
# (regla, ruta y la huella de línea de CodeQL): una alerta nueva de la misma regla
# en el mismo fichero no queda tapada, y cambiar la línea obliga a mirarla otra vez.
#
# Las alertas salen como anotaciones (`::error file=…,line=…`), en el resumen del
# job, y el código de salida es 1 si queda alguna sin aceptar.
set -euo pipefail

[ "$#" -gt 0 ] || { echo "uso: codeql-puerta.sh <resultado.sarif>..." >&2; exit 2; }
command -v jq >/dev/null 2>&1 || { echo "✗ codeql-puerta.sh necesita jq (accion.sh jq)" >&2; exit 2; }

ACEPTADAS="${CODEQL_ACEPTADAS:-compliance/supply-chain/codeql-aceptadas.tsv}"
HOY="${CODEQL_HOY:-$(date -u +%F)}"
RESUMEN="${GITHUB_STEP_SUMMARY:-/dev/null}"

# Una línea por resultado que cuenta: regla, ruta, línea, huella, severidad, mensaje.
# Las reglas de los packs de consultas van en `tool.extensions[].rules`, no en el
# driver: se juntan las dos listas por id.
FILTRO='
  .runs[] as $run
  | ([($run.tool.driver.rules // [])[], (($run.tool.extensions // [])[] | (.rules // [])[])]
     | map({key: .id, value: {
         sev: (.properties["security-severity"] // ""),
         nivel: (.defaultConfiguration.level // "warning")}})
     | from_entries) as $reglas
  | ($run.results // [])[]
  | select(((.suppressions // []) | length) == 0)
  | ($reglas[.ruleId] // {sev: "", nivel: "warning"}) as $r
  | (.level // $r.nivel) as $nivel
  | select(if $r.sev != "" then ($r.sev | tonumber) >= 7.0 else $nivel == "error" end)
  | [ .ruleId,
      (.locations[0].physicalLocation.artifactLocation.uri // "?"),
      ((.locations[0].physicalLocation.region.startLine // 1) | tostring),
      (.partialFingerprints.primaryLocationLineHash // "-"),
      (if $r.sev != "" then $r.sev else $nivel end),
      (.message.text | gsub("[\t\r\n]+"; " ")) ]
  | @tsv'

# La lista de aceptadas sin comentarios ni líneas vacías: regla, ruta, huella, caduca, motivo.
aceptadas=""
if [ -f "$ACEPTADAS" ]; then
  aceptadas="$(grep -vE '^[[:space:]]*(#|$)' "$ACEPTADAS" || true)"
fi

aceptada() {  # <regla> <ruta> <huella> → 0 si está aceptada y en fecha
  local regla ruta huella caduca _motivo
  while IFS=$'\t' read -r regla ruta huella caduca _motivo; do
    [ "$regla" = "$1" ] && [ "$ruta" = "$2" ] && [ "$huella" = "$3" ] || continue
    if [[ "$caduca" > "$HOY" || "$caduca" == "$HOY" ]]; then
      return 0
    fi
    echo "::warning file=$2::La aceptación de $1 en $2 caducó el $caduca: vuelve a contar."
    return 1
  done <<<"$aceptadas"
  return 1
}

malas=0 toleradas=0
vistas="" definidas=""
{
  echo "### CodeQL (security-extended): alertas altas y críticas"
  echo
} >>"$RESUMEN"
for sarif in "$@"; do
  [ -s "$sarif" ] || { echo "✗ $sarif no existe o está vacío: sin SARIF no hay veredicto." >&2; exit 2; }
  definidas+="$(jq -r '.runs[] | ((.tool.driver.rules // [])[], ((.tool.extensions // [])[] | (.rules // [])[])) | .id' "$sarif")"$'\n'
  while IFS=$'\t' read -r regla ruta linea huella sev mensaje; do
    [ -n "$regla" ] || continue
    vistas+="$regla"$'\t'"$ruta"$'\t'"$huella"$'\n'
    if aceptada "$regla" "$ruta" "$huella"; then
      toleradas=$((toleradas + 1))
      echo "aceptada: $regla en $ruta:$linea ($sev)"
      echo "- aceptada: \`$regla\` en \`$ruta:$linea\` ($sev)" >>"$RESUMEN"
      continue
    fi
    malas=$((malas + 1))
    # La anotación no deja en el registro ni el fichero ni la línea, y solo se guardan diez.
    echo "sin aceptar: $regla en $ruta:$linea ($sev)"
    echo "::error file=$ruta,line=$linea,title=CodeQL $regla ($sev)::$mensaje"
    echo "- **\`$regla\`** ($sev) en \`$ruta:$linea\` — huella \`$huella\`: $mensaje" >>"$RESUMEN"
  done < <(jq -r "$FILTRO" "$sarif")
done

# Una aceptación que ya no casa con nada es una lista que miente: se avisa para
# quitarla. Solo las de reglas que este análisis ha pasado: cada job del matrix ve
# un lenguaje, y la de Java no tiene por qué aparecer en el de Go.
while IFS=$'\t' read -r regla ruta huella _caduca _motivo; do
  [ -n "$regla" ] || continue
  grep -qxF "$regla" <<<"$definidas" || continue
  grep -qxF "$regla"$'\t'"$ruta"$'\t'"$huella" <<<"$vistas" || \
    echo "::warning file=$ACEPTADAS::$regla en $ruta ($huella) ya no aparece: quítala de la lista."
done <<<"$aceptadas"

if [ "$malas" -gt 0 ]; then
  echo "✗ CodeQL: $malas alerta(s) alta(s) o crítica(s) sin aceptar ($toleradas aceptada(s))."
  echo "Arréglalas, o acéptalas con fecha y motivo en $ACEPTADAS. En sytue-suite pararían la PR de sincronización."
  exit 1
fi
[ "$toleradas" -gt 0 ] || echo "- ninguna" >>"$RESUMEN"
echo "OK: CodeQL sin alertas altas ni críticas por aceptar ($toleradas aceptada(s))."
