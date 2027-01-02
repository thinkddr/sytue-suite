#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# PRUEBA DE HUMO DE LAS APPS DE ANDROID EN UN EMULADOR: instala cada app, la abre, la
# deja correr y falla si se ha caído. Es lo que hace `android-emulador.yml`.
#
#   bash apps/fyne/scripts/android-humo.sh [--segundos 60] [--salida dir] <dir con los AAB>
#   bash apps/fyne/scripts/android-humo.sh revisar <logcat> <paquete>   # solo el juicio
#
# Los AAB son los de `empaquetar.sh android` (`sytue-<app>-android-sin-firmar.aab`), los
# mismos que firma release-mobile.yml: lo que se prueba es lo que se publica. Cada uno
# pasa a un APK universal con bundletool y una clave de depuración de usar y tirar, que
# solo vive en este job. Necesita el SDK con el emulador y su imagen
# (`accion.sh android-sdk android-emulador`, que deja ANDROID_HOME y
# ANDROID_EMULADOR_IMAGEN), bundletool y un JDK.
#
# CUÁNDO SE DA POR CAÍDA UNA APP, en su logcat (que se vacía antes de abrirla):
#   - `FATAL EXCEPTION` de su proceso (Java: la actividad o un hilo de la JNI);
#   - `panic:` o `fatal error:` (Go: un pánico o un error del runtime, que el driver
#     móvil de Fyne manda a logcat con la etiqueta «Fyne»);
#   - `Fatal signal` de su proceso (una caída nativa: SIGSEGV en el cgo, por ejemplo);
#   - o que pasados los segundos su proceso ya no esté, aunque no haya dejado rastro: el
#     último trozo de lo que escribe Go antes de morir puede no llegar a logcat.
# Un FATAL EXCEPTION de OTRO proceso (una app de Google de la imagen) se avisa y no
# cuenta: no es nuestro.
set -euo pipefail

# revisar <logcat> <paquete>: imprime las líneas que delatan una caída de <paquete> y
# sale con 1 si hay alguna; las de otros procesos van a stderr como aviso.
revisar() {
  local logcat="$1" paquete="$2"
  awk -v pq="$paquete" '
    function nuestra(l) {
      # Los puntos son literales. Un proceso de «eu.sytue.mail2» no es Mail.
      i = index(l, pq)
      return i && substr(l, i + length(pq), 1) !~ /[[:alnum:]_.]/
    }
    # La ventana de error sigue viva, incluso cuando falló todo el arranque.
    /sincuenta: la app no se pudo abrir sin cuenta/ { print; malas++; next }
    /ANR in / && nuestra($0) { print; malas++; next }
    # FATAL EXCEPTION: el proceso va en una de las líneas siguientes («Process: x, PID: n»).
    /FATAL EXCEPTION/ { pendiente = $0; quedan = 4; next }
    quedan > 0 {
      quedan--
      if ($0 ~ /Process: /) {
        if (nuestra($0)) { print pendiente; print; malas++ } else { print "aviso, de otro proceso: " $0 > "/dev/stderr" }
        quedan = 0; pendiente = ""
        next
      }
      if (quedan == 0 && pendiente != "") { print pendiente; malas++; pendiente = "" }
    }
    /(^|[^a-z])panic: |fatal error: / { print; malas++; next }
    # Una caída nativa: «Fatal signal 11 (SIGSEGV) … pid 1234 (eu.sytue.mail)».
    /Fatal signal [0-9]+/ {
      if (nuestra($0)) { print; malas++ } else { print "aviso, de otro proceso: " $0 > "/dev/stderr" }
    }
    END {
      if (pendiente != "") { print pendiente; malas++ }
      exit (malas > 0 ? 1 : 0)
    }
  ' "$logcat"
}

if [ "${1:-}" = revisar ]; then
  revisar "${2:?uso: $0 revisar <logcat> <paquete>}" "${3:?uso: $0 revisar <logcat> <paquete>}"
  exit $?
fi

segundos=60
salida="${RUNNER_TEMP:-/tmp}/android-humo"
while [ "$#" -gt 0 ]; do
  case "$1" in
    --segundos) segundos="${2:?}"; shift 2 ;;
    --salida) salida="${2:?}"; shift 2 ;;
    -*) echo "::error::opción desconocida: $1" >&2; exit 2 ;;
    *) break ;;
  esac
done
dir="${1:?uso: $0 [--segundos N] [--salida dir] <dir con los AAB>}"
[[ "$segundos" =~ ^[0-9]+$ ]] && [ "$segundos" -ge 10 ] || { echo "::error::--segundos tiene que ser un número de 10 o más" >&2; exit 2; }
: "${ANDROID_HOME:?falta ANDROID_HOME: accion.sh android-sdk android-emulador}"
: "${ANDROID_EMULADOR_IMAGEN:?falta ANDROID_EMULADOR_IMAGEN: accion.sh android-emulador}"
for h in adb emulator bundletool keytool unzip; do
  command -v "$h" >/dev/null 2>&1 || { echo "::error::falta $h" >&2; exit 1; }
done
# Con `while read` y no mapfile: corre en el Mac del runner, con el bash 3.2 de macOS.
aabs=()
while IFS= read -r aab; do aabs+=("$aab"); done < <(find "$dir" -maxdepth 1 -name 'sytue-*-android-sin-firmar.aab' | sort)
[ "${#aabs[@]}" -gt 0 ] || { echo "::error::no hay ningún AAB en $dir" >&2; exit 1; }
mkdir -p "$salida"
# Solo el AVD efímero. Ni ANDROID_SERIAL ni un dispositivo USB ni otro
# emulador pueden convertirse en el destino de una instalación o un borrado.
avd="sytue-humo-$$"
puerto="${SYTUE_HUMO_PUERTO:-5578}"
[[ "$puerto" =~ ^[0-9]{4}$ ]] && (( puerto >= 5554 && puerto <= 5682 && puerto % 2 == 0 )) || {
  echo "::error::puerto de consola de emulador inválido" >&2; exit 2; }
serie="emulator-$puerto"
en_emulador() { adb -s "$serie" "$@"; }
es_nuestro() {
  [ "$(en_emulador emu avd name 2>/dev/null | tr -d '\r' | sed -n '1p')" = "$avd" ]
}
dispositivos="$(adb devices)"
if awk -v serie="$serie" '$1 == serie { encontrado = 1 } END { exit !encontrado }' <<<"$dispositivos"; then
  echo "::error::$serie está ocupado. Elige otro puerto con SYTUE_HUMO_PUERTO." >&2
  exit 1
fi
trabajo="$(mktemp -d)"
export ANDROID_AVD_HOME="$trabajo/avd"
mkdir -p "$ANDROID_AVD_HOME"

emulador_pid=""
terminar() {
  if [ -n "$emulador_pid" ]; then
    kill "$emulador_pid" 2>/dev/null || true
    wait "$emulador_pid" 2>/dev/null || true
  fi
  rm -rf "$trabajo"
}
trap terminar EXIT
trap 'exit 143' INT TERM

# La clave de depuración: de este job y de nadie más. Un APK sin firmar no se instala.
keytool -genkeypair -keystore "$trabajo/humo.p12" -storetype PKCS12 -storepass android \
  -alias humo -keypass android -keyalg RSA -keysize 2048 -validity 1 \
  -dname "CN=Sytue prueba de humo" >/dev/null 2>&1

# El emulador, sin ventana ni sonido y sin instantáneas: cada ronda empieza de cero.
echo "no" | "$ANDROID_HOME/cmdline-tools/latest/bin/avdmanager" create avd -n "$avd" \
  -k "$ANDROID_EMULADOR_IMAGEN" --device pixel_7 --force >/dev/null
emulator -avd "$avd" -port "$puerto" -no-window -no-audio -no-boot-anim -no-snapshot -wipe-data \
  -gpu swiftshader_indirect -memory 4096 >"$salida/emulador.log" 2>&1 &
emulador_pid=$!
arranque=0
until [ "$(en_emulador shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" = 1 ]; do
  arranque=$((arranque + 5))
  [ "$arranque" -lt 600 ] || { echo "::error::el emulador no arrancó en 10 minutos (ver emulador.log)" >&2; exit 1; }
  kill -0 "$emulador_pid" 2>/dev/null || { echo "::error::el emulador se cerró al arrancar (ver emulador.log)" >&2; exit 1; }
  sleep 5
done
es_nuestro || { echo "::error::$serie no es el emulador de esta prueba" >&2; exit 1; }
echo "emulador listo en ${arranque} s ($ANDROID_EMULADOR_IMAGEN)"
# Sin animaciones y con la pantalla despierta: lo que se mide es la app.
for a in window_animation_scale transition_animation_scale animator_duration_scale; do
  en_emulador shell settings put global "$a" 0 || true
done
en_emulador shell svc power stayon true || true
en_emulador shell input keyevent 82 || true

# El primer arranque y cada producto integrado deben mostrar una ventana
# del paquete. Se conservan las capturas para revisar lo que dibujó Fyne.
abrir_y_revisar() {
  local nombre="$1" espera="$2" vivo
  shift 2
  en_emulador shell am start -W "$@" >"$salida/$nombre-inicio.txt" 2>&1 || true
  sleep "$espera"
  vivo="$(en_emulador shell pidof "$paquete" 2>/dev/null | tr -d '\r' || true)"
  en_emulador logcat -d -v threadtime >"$salida/$nombre-logcat.txt"
  en_emulador shell dumpsys window >"$salida/$nombre-ventanas.txt"
  en_emulador exec-out screencap -p >"$salida/$nombre.png"
  if ! revisar "$salida/$nombre-logcat.txt" "$paquete" >"$salida/$nombre-caidas.txt"; then
    motivo="se cayó: $(head -1 "$salida/$nombre-caidas.txt")"
  elif [ -z "$vivo" ]; then
    motivo="a los $espera s su proceso ya no estaba"
  elif ! grep -Fq 'Status: ok' "$salida/$nombre-inicio.txt"; then
    motivo="el sistema no confirmó el arranque"
  elif ! grep -F "$paquete/" "$salida/$nombre-ventanas.txt" | grep -E 'mCurrentFocus=|mFocusedApp=' >/dev/null; then
    motivo="su ventana no está delante"
  elif [ ! -s "$salida/$nombre.png" ]; then
    motivo="sin captura de la ventana"
  fi
  [ -z "$motivo" ] || motivo="$nombre: $motivo"
}

fallidas=()
resumen=()
for aab in "${aabs[@]}"; do
  app="$(basename "$aab" -android-sin-firmar.aab)"
  app="${app#sytue-}"
  paquete="$(bundletool dump manifest --bundle "$aab" | sed -n 's/.*package="\([^"]*\)".*/\1/p' | head -1)"
  [ -n "$paquete" ] || { echo "::error::$aab no declara paquete" >&2; fallidas+=("$app"); continue; }
  bundletool build-apks --bundle "$aab" --output "$trabajo/$app.apks" --mode=universal --overwrite \
    --ks "$trabajo/humo.p12" --ks-pass pass:android --ks-key-alias humo --key-pass pass:android >/dev/null
  unzip -o -q "$trabajo/$app.apks" universal.apk -d "$trabajo/$app"
  echo "── $app ($paquete)"
  es_nuestro || { echo "::error::se perdió el emulador de esta prueba" >&2; exit 1; }
  if ! en_emulador install -r -g "$trabajo/$app/universal.apk" >"$salida/$app-instalar.txt" 2>&1; then
    echo "::error::$app no se instala: $(tail -1 "$salida/$app-instalar.txt")"
    fallidas+=("$app"); resumen+=("| $app | no se instala |"); continue
  fi
  en_emulador logcat -c
  motivo=""
  # El lanzador abre el componente de MAIN/LAUNCHER explícitamente. Un
  # intento implícito de am start busca también DEFAULT y no lo encuentra.
  actividad="$(en_emulador shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -p "$paquete" | tr -d '\r' | tail -1)"
  if [[ "$actividad" == "$paquete/"* ]]; then
    abrir_y_revisar "$app" "$segundos" -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -n "$actividad"
  else
    motivo="el sistema no encontró la actividad de inicio de $paquete"
  fi
  secciones="$(bash "$(dirname "$0")/empaquetar.sh" secciones-humo "$app")"
  for esquema in $secciones; do
    [ -z "$motivo" ] || break
    echo "  $esquema"
    abrir_y_revisar "$app-$esquema" 5 -a android.intent.action.VIEW -d "$esquema:/" -p "$paquete"
  done
  es_nuestro || { echo "::error::se perdió el emulador de esta prueba" >&2; exit 1; }
  en_emulador uninstall "$paquete" >/dev/null
  if [ -n "$motivo" ]; then
    echo "::error::$app $motivo (logcat en $app-logcat.txt)"
    fallidas+=("$app"); resumen+=("| $app | $motivo |")
  else
    echo "  ✓ abierta $segundos s sin caerse"
    resumen+=("| $app | bien |")
  fi
done

if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  {
    echo "### Prueba de humo en el emulador ($ANDROID_EMULADOR_IMAGEN, $segundos s por app)"
    echo
    echo "| App | Resultado |"
    echo "| --- | --- |"
    printf '%s\n' ${resumen[@]+"${resumen[@]}"}
  } >>"$GITHUB_STEP_SUMMARY"
fi
if [ "${#fallidas[@]}" -gt 0 ]; then
  echo "::error::se caen en el emulador: ${fallidas[*]}" >&2
  exit 1
fi
echo "las ${#aabs[@]} apps abren y siguen vivas a los $segundos s"
