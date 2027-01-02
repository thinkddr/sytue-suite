#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# EMPAQUETA apps/fyne PARA LOS CINCO DESTINOS: macOS, Linux, Windows, iOS y Android
# (ADR 0048). Una sola herramienta —`fyne package`— y una sola tabla: la de
# directorios que hay bajo `apps/fyne/cmd/`.
#
#   bash apps/fyne/scripts/empaquetar.sh linux            # todas las apps
#   bash apps/fyne/scripts/empaquetar.sh android demo     # una
#   bash apps/fyne/scripts/empaquetar.sh iossimulator rooms  # .app para el Simulador, sin firma
#   bash apps/fyne/scripts/empaquetar.sh macappstore calcus  # .pkg para la Mac App Store
#
# En ESCRITORIO lo que sale son BUNDLES, un instalador con varias apps (ver «LOS
# BUNDLES DE ESCRITORIO» más abajo): `dist/sytue-<bundle>-linux-amd64.tar.xz` (con su
# `instalar.sh`; `-arm64` con SYTUE_LINUX_ARCH=arm64), `…-windows-amd64-installer.exe`
# (NSIS) y `…-macos-universal.dmg`. En
# el MÓVIL, un paquete por app: `sytue-<app>-android-sin-firmar.aab` (Google Play; lo
# firma `release-mobile.yml` con la clave de subida, ver «Android: Play App Signing» en
# docs/operations.md) y el de iOS.
#
# # QUÉ APPS EXISTEN NO LO DICE ESTE GUION
#
# Lo dice el árbol: se empaqueta todo `apps/fyne/cmd/*/` que tenga su
# `FyneApp.toml` al lado. Ese fichero es el formato propio de Fyne —nombre,
# identificador de paquete, icono— y lo lee `fyne package` él mismo, así que aquí
# NO hay una segunda tabla de productos que mantener sincronizada. El escritorio y
# el móvil de Gio ya divergieron por tener dos; no se repite.
#
# Cuando aterricen las apps de verdad, cada una trae su `cmd/<app>/FyneApp.toml` y
# esta cadena las recoge sin tocar una línea.
#
# # POR QUÉ `--executable` EN ESCRITORIO Y NO EN MÓVIL
#
# En Linux, Windows y macOS el binario lo compila ESTE guion con su `go build`, y
# `fyne package` solo lo envuelve (tar.xz con su .desktop, .exe con su icono,
# bundle .app con su Info.plist). Es deliberado: los runners propios son ARM64 y lo
# que se publica es amd64, así que el compilador cruzado, el `PKG_CONFIG_LIBDIR` y
# las etiquetas de build tienen que estar en nuestras manos — cuatro versiones se
# publicaron con la arquitectura del runner sin que nada saliera en rojo.
#
# En Android e iOS no se puede: el empaquetador compila él una biblioteca por ABI y
# la mete en el paquete. Ahí se le deja compilar y se verifica lo que salga —con
# `--target android/arm64`, o mete las cuatro ABI y el APK se multiplica por cuatro.
#
# # LO QUE ESTE GUION NO HACE
#
# Firmar. En Android firma `release-mobile.yml` con jarsigner y la clave de SUBIDA
# (Play App Signing: la de la app la guarda Google). En macOS firma los .app si le dan
# `SYTUE_MACOS_IDENTIDAD` (Developer ID, runtime endurecido), pero el .dmg lo firma, lo
# notariza y lo verifica `apple-firma.sh`, que es quien trae el certificado en Codemagic.
# Cada destino lo dice con su nombre y su precio cuando le toca, en vez de fallar
# con un «command not found» dentro de la herramienta.
#
# # LA MAC APP STORE ES OTRA VARIANTE DE macOS, NO OTRO DESTINO
#
# `macappstore` compila lo mismo que `macos` —universal, mismo Info.plist— con la etiqueta
# `tienda` (sin actualizador propio, sesión en el llavero de protección de datos) y, en vez
# de un .dmg por bundle firmado con Developer ID, saca UN `.pkg` POR APP, que es lo que
# pide la tienda: el .app con App Sandbox y sus derechos mínimos (`derechos_tienda`), el
# perfil de Mac App Store embebido, firmado con el certificado de distribución
# (`SYTUE_MAS_IDENTIDAD`), y el .pkg con el de instalador (`SYTUE_MAS_INSTALADOR`). Los dos
# los deja en el llavero `apple-firma.sh preparar macappstore`. Ver «Mac App Store» en
# docs/operations.md. `fyne release --target darwin` no sirve aquí: firma con una plantilla
# de derechos fija, sin perfil embebido, y antes de que se pueda escribir el esquema.
set -euo pipefail

AQUI="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FYNE="$(cd "$AQUI/.." && pwd)"
# El árbol de apps que se empaqueta y el prefijo de sus ejecutables. Por defecto,
# `cmd` y `sytue-`: la edición conectada, como siempre. Con `SYTUE_ARBOL=cmd-local`
# se empaqueta Sytue Office, la edición local (PLAN-EDICION-LOCAL §7.2): sus
# ejecutables llevan `sytue-office-` para no pisar a los de la conectada.
ARBOL="${SYTUE_ARBOL:-cmd}"
if [ "$ARBOL" = cmd-local ]; then PREFIJO="${SYTUE_PREFIJO:-sytue-office-}"; else PREFIJO="${SYTUE_PREFIJO:-sytue-}"; fi
# Las etiquetas de Go de toda compilación. La edición local añade `edicionlocal`
# (PLAN §5.3), que deja fuera las llamadas (LiveKit y pion) de sus binarios.
#
# Y dos que solo hacen el binario más pequeño, sin cambiar lo que hace la app (medido en
# «Rendimiento de las apps nativas», docs/roadmap.md):
#   - `comprimido`: los catálogos de idioma y las letras de los PDF, en zip. Los hace
#     tools/comprimir-embebidos más abajo, antes de compilar.
#   - `no_text_template` (del fork de Fyne): sus traducciones, sin text/template. Ese paquete
#     llama a métodos por su nombre, y con él enlazado Go conserva todos los de todos los tipos.
ETIQUETAS_BASE=goolm,comprimido,no_text_template
if [ "$ARBOL" = cmd-local ]; then ETIQUETAS_BASE="$ETIQUETAS_BASE,edicionlocal"; fi
# La arquitectura del destino `linux`: amd64, lo que publica sytue-one, salvo que
# SYTUE_LINUX_ARCH diga arm64 (la release de Sytue Office en sytue-suite saca las dos). Va en el nombre del bundle (`sufijo linux`) y en el GOARCH. Los demás
# destinos llevan la suya.
LINUX_ARCH="${SYTUE_LINUX_ARCH:-amd64}"
case "$LINUX_ARCH" in amd64 | arm64) ;; *)
  echo "::error::SYTUE_LINUX_ARCH es amd64 o arm64, no «$LINUX_ARCH»" >&2
  exit 2
  ;;
esac
RAIZ="$(cd "$FYNE/../.." && pwd)"
SALIDA="$FYNE/dist"

# Una herramienta Go de tools/ (android-binario, android-sesion, android-widgets,
# android-mlkit, apple-guion, apple-perfil), con el Go del anfitrión y el módulo de la
# raíz: el entorno de la compilación cruzada (GOOS=android, CC del NDK, GOFLAGS de la app)
# no es el suyo, y con él `go run` la compilaría para el teléfono, como a los metadatos de
# más abajo. Solo usan la biblioteca estándar y tools/internal: no descargan ningún módulo, y con GOWORK=off y -mod=readonly corren igual en un árbol
# autónomo de Sytue Office, cuyo go.work no lista la raíz y cuyo vendor/ es del espacio de
# trabajo (medido con la caché de módulos vacía y GOPROXY=off). `-C` cambia también el
# directorio de la herramienta: las rutas que se le pasan son absolutas (`ruta_absoluta`).
# Va aquí arriba porque `cifrado-apple` y `verificar-permisos-apple` la usan enseguida.
herramienta_go() { # <herramienta> <argumentos…>
  local herramienta="$1"
  shift
  env -u GOOS -u GOARCH -u CC -u CXX -u CGO_CFLAGS -u CGO_CXXFLAGS -u CGO_LDFLAGS \
    GOFLAGS=-mod=readonly GOWORK=off CGO_ENABLED=0 go -C "$RAIZ" run "./tools/$herramienta" "$@"
}
# ruta_absoluta completa con el directorio actual una ruta relativa, para herramienta_go.
ruta_absoluta() { # <ruta>
  case "$1" in
  /*) printf '%s\n' "$1" ;;
  *) printf '%s/%s\n' "$PWD" "$1" ;;
  esac
}

plataforma="${1:-}"
case "$plataforma" in
linux | linux-tienda | windows | windows-tienda | macos | macappstore | android | ios) shift ;;
# `iossimulator`: un .app para el Simulador de iOS SIN cuenta de Apple, para barridos y
# pruebas de deep link. No se publica: firma ad hoc y sin perfil.
iossimulator) shift ;;
# `empaquetar.sh plist-simulador <app>` imprime el Info.plist base de ese .app: el test
# lo valida en cualquier sistema sin compilar nada.
plist-simulador | secciones-humo) shift ;;
# `empaquetar.sh nombre-movil <app>` imprime el nombre bajo el icono en iOS y Android.
nombre-movil) shift ;;
# `empaquetar.sh nombre-apple <app>` imprime su nombre en las tiendas de Apple («Sytue One»
# para el Hub, ver «SYTUE ONE EN LAS TIENDAS DE APPLE»), y `etiquetas-apple <app>`, sus
# etiquetas de Go ahí (sin `tienda`, que añade la Mac App Store). Los usan tools/generar-xcode,
# play/generar.ts, ci_scripts/ci_post_clone.sh y el test. `plist-tienda <app> <ios|macos>`
# imprime lo que plist_apple escribe de esquemas, documentos y permisos en esas tiendas.
nombre-apple | etiquetas-apple | plist-tienda | categoria-macos) shift ;;
# Expone la copia de metadatos canónicos para probar el plist efectivo sin un Mac.
cifrado-apple) shift ;;
# `empaquetar.sh verificar <artefacto> <goarch>` expone SOLO el guardián de
# arquitectura. Lo usa `empaquetar-test.sh`, que así prueba ESTE guion y no una
# copia suya; y sirve para auditar a mano un artefacto ya descargado.
verificar) shift ;;
verificar-permisos-apple) shift ;;
# `empaquetar.sh verificar-pie <ejecutable|.tar.xz>`: el guardián de PIE de Linux (FYP-06).
verificar-pie) shift ;;
# `empaquetar.sh tipos <app>` imprime los tipos MIME que esa app declara al sistema
# para «Abrir con». Por lo mismo: el test prueba la tabla de aquí, no una copia.
tipos) shift ;;
# `empaquetar.sh documentos-mac <app>` imprime las órdenes de PlistBuddy con las que el
# .app declara sus tipos de documento, y `registro-windows <app>`, las líneas de NSIS de
# «Abrir con» y «Aplicaciones predeterminadas»: el test mira las de aquí sin un Mac ni NSIS.
documentos-mac | registro-windows | mesa-windows) shift ;;
# `empaquetar.sh esquemas <linux|android|apple|windows> <app>` imprime lo que esa app
# registra de esquemas de más en ese sistema (`esquemas_extra_de`): el test lo mira.
esquemas) shift ;;
# `empaquetar.sh integracion <sistema> <app> …` corre las funciones de «LO QUE CADA APP PONE
# EN EL SISTEMA» sin empaquetar nada: el test las mira sin un Mac ni NSIS.
integracion) shift ;;
# `empaquetar.sh paquetes` imprime los bundles de escritorio, uno por línea, con su
# clave y sus apps; `empaquetar.sh publicables <plataforma>`, los instaladores que se
# publican de ella. Los usan el test, los workflows y `traer-instaladores.sh`, para
# que nadie repita la lista.
paquetes | publicables) shift ;;
# `empaquetar.sh java-android <android.jar>` compila el Java propio de Android contra ese
# android.jar y corre sus pruebas en la JVM (`java_android`), sin compilar ninguna app.
java-android) shift ;;
# `empaquetar.sh derechos-tienda <app> <equipo>` imprime los derechos (entitlements) con
# los que esa app se firma para la Mac App Store: el test los mira sin un Mac.
derechos-tienda | derechos-sesion) shift ;;
# `empaquetar.sh derechos-office <app> <equipo>` imprime los que Sytue Office
# (SYTUE_ARBOL=cmd-local) añade en iOS en vez de los de la sesión: su App Group.
derechos-office) shift ;;
# `empaquetar.sh refresco-ios <app>` imprime las órdenes de PlistBuddy del refresco del
# widget en segundo plano de iOS (`plist_refresco`), o nada: el test las mira sin un Mac.
refresco-ios) shift ;;
# `empaquetar.sh widgets-apple` imprime «si» o «no»: el interruptor de WidgetKit y del App
# Group de la suite (SYTUE_WIDGETS_APPLE de apps/fyne/xcode/Sytue.xcconfig). Lo pregunta
# release-desktop.yml antes de traer perfiles de widgets y Developer ID.
widgets-apple) shift ;;
# `empaquetar.sh derechos-archivos <app> <equipo> <ios|macos|app-ios>` imprime los de la
# extensión File Provider de esa app (`archivos = "si"`) y, con app-ios, los de la app en
# iOS. Los escribe tools/generar-xcode en el proyecto de Xcode.
derechos-archivos) shift ;;
# `empaquetar.sh version-code <vX.Y.Z>` imprime el versionCode de Android de ese tag.
version-code) shift ;;
# `empaquetar.sh instalar-sh "<bundle>"` imprime el `instalar.sh` del bundle de Linux:
# el test lo ejecuta de verdad contra un bundle de mentira.
instalar-sh) shift ;;
# `empaquetar.sh mime-office` imprime el shared-mime-info de los formatos nativos de
# Sytue Office (.docus, .calcus, .diapos), que el bundle de Linux de la edición lleva.
mime-office) shift ;;
# `empaquetar.sh xcode` es la fase de compilación de cada target de
# apps/fyne/xcode/Sytue.xcodeproj (Xcode Cloud): lee lo que Xcode exporta y no lleva
# argumentos. Ver «LA FASE DE XCODE» más abajo.
xcode) shift ;;
*)
  echo "uso: $0 {linux|linux-tienda|windows|windows-tienda|macos|macappstore|android|ios|iossimulator} [app...]" >&2
  echo "     $0 xcode   (solo desde una fase de Sytue.xcodeproj)" >&2
  echo "     $0 derechos-tienda <app|directorio> <equipo de Apple>" >&2
  echo "     $0 derechos-sesion <app|directorio> <equipo de Apple> <ios|developerid>" >&2
  echo "     $0 derechos-office <app|directorio> <equipo de Apple>   (SYTUE_ARBOL=cmd-local)" >&2
  echo "     $0 derechos-archivos <app|directorio> <equipo de Apple> <ios|macos|app-ios>" >&2
  echo "     $0 widgets-apple   (si|no: SYTUE_WIDGETS_APPLE de apps/fyne/xcode/Sytue.xcconfig)" >&2
  echo "     $0 refresco-ios <app|directorio>" >&2
  echo "     $0 plist-simulador <app>" >&2
  echo "     $0 nombre-apple <app|directorio>" >&2
  echo "     $0 etiquetas-apple <app|directorio>" >&2
  echo "     $0 categoria-macos <app|directorio>" >&2
  echo "     $0 plist-tienda <app> <ios|macos>" >&2
  echo "     $0 cifrado-apple <Info.plist canónico> <Info.plist del artefacto>" >&2
  echo "     $0 verificar <artefacto> <goarch>" >&2
  echo "     $0 verificar-pie <ejecutable|.tar.xz>" >&2
  echo "     $0 tipos <app|directorio>" >&2
  echo "     $0 documentos-mac <app|directorio>" >&2
  echo "     $0 registro-windows <app|directorio>" >&2
  echo "     $0 mesa-windows <carpeta>" >&2
  echo "     $0 esquemas <linux|android|apple|windows> <app|directorio>" >&2
  echo "     $0 integracion windows <app|directorio>" >&2
  echo "     $0 integracion linux <app|directorio> <.desktop> <carpeta share>" >&2
  echo "     $0 integracion apple <app|directorio> <Info.plist> <carpeta de recursos>" >&2
  echo "     $0 paquetes" >&2
  echo "     $0 publicables {linux|linux-tienda|windows|windows-tienda|macos|macappstore|android|android-sin-firmar|ios} [directorio]" >&2
  echo "     $0 version-code <vX.Y.Z>" >&2
  echo "     $0 instalar-sh <nombre del bundle>" >&2
  exit 2
  ;;
esac
# Las tiendas con agrupación en 7 apps (App Store de iOS, Mac App Store, Google Play en
# Android, Microsoft Store / WinGet en Windows y Flathub / Snap en Linux), donde una app
# puede llevar otras dentro (`conjunto_activo`, ver «SYTUE ONE EN LAS TIENDAS DE APPLE» y
# ADR 0099).
tienda_apple=""
case "$plataforma" in
android | android-sin-firmar | ios | iossimulator | macappstore | windows-tienda | linux-tienda | xcode | plist-simulador | secciones-humo | derechos-tienda | refresco-ios | nombre-apple | etiquetas-apple | plist-tienda) tienda_apple=si ;;
esac
# La Mac App Store es macOS con otra firma y otra caja; windows-tienda y linux-tienda
# empaquetan las siete apps por separado (una por paquete) con las secciones del conjunto.
tienda=""
tienda_escritorio=""
case "$plataforma" in
macappstore)
  plataforma=macos
  tienda=si
  ;;
windows-tienda)
  plataforma=windows
  tienda_escritorio=si
  ;;
linux-tienda)
  plataforma=linux
  tienda_escritorio=si
  ;;
esac

# --- Metadatos de cada app: UNA sola declaración, en su FyneApp.toml ----------
# `fyne package` lee ese fichero él solo; aquí se leen las cosas que hacen falta
# FUERA de la herramienta: el identificador de paquete, el nombre, el ESQUEMA de URL
# con el que las demás apps llaman a esta y el bundle de escritorio que la lleva.
metadato() { # <dir> <clave> [sección]
  if [ -n "${3:-}" ]; then
    local contenido
    contenido="$(awk -v seccion="$3" '/^[[:space:]]*\[/ { activa = ($0 ~ "^[[:space:]]*\\[" seccion "\\][[:space:]]*$") } activa' "$1/FyneApp.toml")"
    grep -qE "^[[:space:]]*$2[[:space:]]*=[[:space:]]*\"" <<<"$contenido" || return 1
    sed -n "s/^[[:space:]]*$2[[:space:]]*=[[:space:]]*\"\([^\"]*\)\".*/\1/p" <<<"$contenido" | head -1
  else
    sed -n "s/^[[:space:]]*$2[[:space:]]*=[[:space:]]*\"\([^\"]*\)\".*/\1/p" "$1/FyneApp.toml" | head -1
  fi
}

# --- SYTUE ONE EN LAS TIENDAS DE APPLE: UN BINARIO CON SECCIONES ----------------
# Decisión del dueño (2026-12-06, apps/fyne/conjunto/LEEME.md): SOLO en la App Store de iOS
# y en la Mac App Store, el Hub sale como «Sytue One» con Docus, Calcus, Diapos, CertiPDF,
# Cast, Bases y ERP dentro, como secciones del mismo binario; y Mail, con Contacts. Drive y
# Photos salieron el 2026-12-27: también ahí son su propia app. Lo declara el anfitrión en
# su FyneApp.toml (`conjunto_apple = "docus,…"`) y, en los empaquetados de esas tiendas
# (`tienda_apple`: ios, iossimulator, macappstore y la fase de Xcode), quiere decir:
#
#   - la etiqueta de Go `conjunto` (`etiquetas_go`), con la que cmd/<anfitrión> monta sus
#     secciones (cmd/hub/conjunto.go);
#   - el nombre «Sytue <Clave>», el de su esquema (`nombre_apple`): «Sytue One» y no «Sytue
#     Hub», en CFBundleName, CFBundleDisplayName y el .app;
#   - lo que el sistema tiene que saber de cada sección, sumado al anfitrión
#     (`con_secciones`): sus esquemas `sytue-<producto>` y sus `esquemas_extra` (lo que las
#     demás apps ya mandan a Docus o a Cast llega a Sytue One), sus tipos de documento, la
#     fototeca si alguna la lee (las claves de uso del Info.plist y el derecho de sandbox;
#     hoy ninguna, y la etiqueta `conjunto` deja PhotoKit fuera del binario) y sus
#     derechos de sandbox (`derechos_tienda`): la unión, y nunca `network.server`, porque una
#     app con llamadas no puede ir dentro (`conjunto_de`);
#   - las contenidas no se publican solas (`publicables ios|macappstore`) ni se empaquetan
#     sueltas para esas tiendas (`contenidas_apple`).
#
# LA EXTENSIÓN File Provider de Drive (Drive en «Archivos» y en el Finder, `archivos = "si"`)
# va atada al App ID de Drive —su App Group `group.<App ID>`, su grupo de llavero `.shared` y
# sus perfiles (`derechos_archivos`)—: la lleva Sytue Drive y nunca un anfitrión. Tampoco se
# suman `enlaces` ni `archivos` de las secciones.
#
# El refresco del widget en segundo plano de iOS es UNO por binario, el del anfitrión
# (`<App ID>.refresco`, `plist_refresco`): el fork registra el primero de
# BGTaskSchedulerPermittedIdentifiers. Los widgets de las secciones van en la extensión de
# WidgetKit del anfitrión (`SytueWidgetSecciones`, tools/generar-xcode).
#
# Android, el .dmg de Developer ID, Linux y Windows no cambian: ahí `tienda_apple` está
# vacía y cada app es su binario, con su nombre, su esquema y sus derechos, como siempre.

# Las apps que lleva dentro el anfitrión `<dir>` (su `conjunto_apple`), por nombre y una por
# línea, en su orden; nada si no declara ninguna. Lo que no puede ir dentro es rojo, no se
# salta: una app que no existe, la demo, ella misma, una que lleva otras (no se anidan),
# una con llamadas (pediría `network.server`) o una repetida.
conjunto_de() { # <dir del anfitrión>
  local lista n d vistas=" "
  lista="$(metadato "$1" conjunto_apple | tr -d ' ')"
  [ -n "$lista" ] || return 0
  for n in ${lista//,/ }; do
    d="$FYNE/$ARBOL/$n"
    if ! [[ "$n" =~ ^[a-z]+$ ]] || [ ! -f "$d/FyneApp.toml" ] || [ "$n" = demo ] || [ "$n" = "$(basename "$1")" ]; then
      echo "::error::$(basename "$1"): «$n» no es una app de $ARBOL que pueda ir dentro (conjunto_apple)" >&2
      return 1
    fi
    case "$vistas" in *" $n "*)
      echo "::error::$(basename "$1"): $n está dos veces en conjunto_apple" >&2
      return 1
      ;;
    esac
    vistas="$vistas$n "
    if [ -n "$(metadato "$d" conjunto_apple)" ]; then
      echo "::error::$(basename "$1"): $n lleva a su vez otras apps; un conjunto no va dentro de otro" >&2
      return 1
    fi
    printf '%s\n' "$n"
  done
}

# Todas las apps que van dentro de otra en las tiendas de Apple, por nombre, una por línea.
# Una app dentro de dos anfitriones es rojo: no se sabría a cuál se suma.
contenidas_apple() {
  local t c n vistas=" "
  for t in "$FYNE"/"$ARBOL"/*/FyneApp.toml; do
    [ -f "$t" ] || continue
    c="$(conjunto_de "$(dirname "$t")")" || return 1
    for n in $c; do
      case "$vistas" in *" $n "*)
        echo "::error::$n va dentro de dos apps (conjunto_apple): solo puede tener un anfitrión" >&2
        return 1
        ;;
      esac
      vistas="$vistas$n "
      printf '%s\n' "$n"
    done
  done
}

# Si ESTE empaquetado lleva las secciones de la app: en las tiendas de Apple y si la app las
# declara. Fuera de ellas, nunca.
conjunto_activo() { # <dir de la app>
  [ -n "${tienda_apple:-}" ] && [ -n "$(metadato "$1" conjunto_apple)" ]
}

# La app y, si `conjunto_activo`, sus secciones: un directorio por línea, la app primero.
con_secciones() { # <dir de la app>
  local c n
  printf '%s\n' "$1"
  conjunto_activo "$1" || return 0
  c="$(conjunto_de "$1")" || return 1
  for n in $c; do printf '%s\n' "$FYNE/$ARBOL/$n"; done
}

# Esquemas URL de las secciones contenidas cuando conjunto_activo está encendido
# (`sytue-docs`, `sytue-sheets`… en Sytue One; `sytue-contacts` en Sytue Mail).
esquemas_secciones() { # <dir de la app> -> esquemas separados por espacios
  local ds d s
  conjunto_activo "$1" || return 0
  ds="$(con_secciones "$1")" || return 1
  while IFS= read -r d; do
    [ "$d" != "$1" ] || continue
    s="$(metadato "$d" esquema)"
    [ -z "$s" ] || printf '%s ' "$s"
  done <<<"$ds"
}

# Las pruebas de arranque abren también las secciones de cada binario.
# La edición Office trae un .app o un AAB por producto.
if [ "$plataforma" = secciones-humo ]; then
  case "${1:?falta la app}" in office-*) exit 0 ;; esac
  [[ "$1" =~ ^[a-z]+$ ]] && [ -f "$FYNE/$ARBOL/$1/FyneApp.toml" ] || exit 1
  esquemas_secciones "$FYNE/$ARBOL/$1" || exit 1
  exit 0
fi

# «si» si la app o, con sus secciones (`con_secciones`), alguna de ellas declara `<clave> =
# "si"`: los ficheros que elige la persona y la fototeca. Nada si ninguna.
alguna_declara() { # <dir de la app> <clave>
  local ds d
  ds="$(con_secciones "$1")" || return 1
  while IFS= read -r d; do
    if [ "$(metadato "$d" "$2")" = si ]; then
      printf 'si'
      return 0
    fi
  done <<<"$ds"
}

# EL NOMBRE EN LAS TIENDAS DE APPLE. El de siempre (`Name`), salvo el de un anfitrión con sus
# secciones, que es el de la suite que lleva dentro, por su esquema: `sytue-one` → «Sytue
# One» (el Hub), `sytue-mail` → «Sytue Mail». Es el CFBundleName, el CFBundleDisplayName, el
# nombre del .app y el de la ficha (apps/fyne/appstore/<app>/<locale>/name.txt).
nombre_apple() { # <dir de la app>
  local clave
  if conjunto_activo "$1"; then
    clave="$(metadato "$1" esquema)"
    clave="${clave#sytue-}"
    if [[ "$clave" =~ ^[a-z]+$ ]]; then
      printf 'Sytue %s%s' "$(printf '%s' "${clave:0:1}" | tr '[:lower:]' '[:upper:]')" "${clave:1}"
      return 0
    fi
    echo "::error::$1: el anfitrión de un conjunto necesita un esquema sytue-<clave>" >&2
    return 1
  fi
  metadato "$1" Name
}

# Las etiquetas de Go de una app: las de toda compilación y, si `conjunto_activo`, `conjunto`.
# La Mac App Store añade `tienda` donde compila (compilar_mac). Todo lo que compila para las
# tiendas de Apple las saca de aquí, también ci_scripts/ci_post_clone.sh (`etiquetas-apple`).
etiquetas_go() { # <dir de la app>
  if conjunto_activo "$1"; then
    printf '%s,conjunto' "${ETIQUETAS_BASE:-goolm}"
  else
    printf '%s' "${ETIQUETAS_BASE:-goolm}"
  fi
}

# Una app que va dentro de otra no se empaqueta suelta para las tiendas de Apple: ahí no
# existe. Rojo, con el nombre del anfitrión, si se pide.
no_contenida_apple() { # <app>
  local n t c
  [ -n "${tienda_apple:-}" ] || return 0
  for t in "$FYNE"/"$ARBOL"/*/FyneApp.toml; do
    [ -f "$t" ] || continue
    c="$(conjunto_de "$(dirname "$t")")" || return 1
    for n in $c; do
      if [ "$n" = "$1" ]; then
        echo "::error::en las tiendas de Apple, $1 va dentro de $(basename "$(dirname "$t")") (conjunto_apple): empaqueta $(basename "$(dirname "$t")")" >&2
        return 1
      fi
    done
  done
}
if [ "$plataforma" = nombre-apple ] || [ "$plataforma" = etiquetas-apple ]; then
  d="${1:?uso: $0 $plataforma <app|directorio>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  [ -f "$d/FyneApp.toml" ] || {
    echo "::error::$1 no es una app de apps/fyne/$ARBOL con FyneApp.toml" >&2
    exit 1
  }
  con_secciones "$d" >/dev/null || exit 1
  if [ "$plataforma" = nombre-apple ]; then valor="$(nombre_apple "$d")"; else valor="$(etiquetas_go "$d")"; fi
  printf '%s\n' "$valor"
  exit 0
fi

# EL NOMBRE BAJO EL ICONO EN EL TELÉFONO (CFBundleDisplayName en iOS, android:label en
# Android). Ni iOS ni los lanzadores de Android dejan elegir letra, tamaño ni líneas: dan
# ~12 caracteres en una línea y, si no caben, iOS APRIETA el espaciado hasta que el
# espacio desaparece («SytueCalendar», visto en un iPhone el 2026-11-06) o corta con «…».
# Por eso, en los nombres de más de 12 caracteres («Sytue Calendar», «Sytue Contacts»,
# «Sytue CertiPDF», «Sytue Notepads») el espacio se cambia por un ESPACIO EN (U+2002), el
# doble de ancho, que sigue viéndose apretado. Experimental, decidido por el dueño: en los
# que caben se queda el espacio normal, que si no se vería más ancho que el resto, y en
# escritorio, la tienda y Ajustes el nombre es el de siempre (`Name` del FyneApp.toml),
# salvo el de un anfitrión con secciones en las tiendas de Apple (`nombre_apple`).
nombre_movil() { # <dir de la app>
  local n en
  # En las tiendas de Apple, el de la tienda (`nombre_apple`: «Sytue One»); en Android, `Name`.
  n="$(nombre_apple "$1")" || return 1
  # El espacio en se escribe por sus bytes UTF-8: así no depende del locale del runner
  # ni de que el editor lo conserve invisible en el fuente.
  printf -v en '\xe2\x80\x82'
  if [ "${#n}" -gt 12 ]; then
    n="${n/ /$en}"
  fi
  printf '%s' "$n"
}

# --- LOS BUNDLES DE ESCRITORIO --------------------------------------------------
# En macOS, Windows y Linux no se publica una app por instalador sino un instalador
# por BUNDLE, con varias apps dentro: «Sytue One» (el Hub y las de trabajo) y «Sytue
# Drive». Cada app sigue siendo su propio programa, con su icono, su esquema y sus
# tipos de fichero; el bundle es la caja. En el móvil no hay bundles: una app por
# producto, como piden las tiendas.
#
# Qué app va en qué bundle lo dice su FyneApp.toml (`bundle`), no una tabla de aquí.
# Una app sin él va sola, en un bundle con su nombre: así `empaquetar.sh linux demo`
# sigue sirviendo para probar, y el test exige que las de la suite lo declaren.
bundle_de() { # <dir de la app> -> clave del bundle
  local b
  b="$(metadato "$1" bundle)"
  printf '%s' "${b:-$(basename "$1")}"
}

# El nombre sale de la clave («one» → «Sytue One»): es el de la carpeta de Windows,
# el volumen del DMG y la entrada de «Aplicaciones instaladas».
nombre_bundle() { # <clave>
  printf 'Sytue %s%s' "$(printf '%s' "${1:0:1}" | tr '[:lower:]' '[:upper:]')" "${1:1}"
}

# «<clave> <app> <app>…», un bundle por línea, en orden de clave y de app.
paquetes() {
  local t d
  for t in "$FYNE"/"$ARBOL"/*/FyneApp.toml; do
    [ -f "$t" ] || continue
    d="$(dirname "$t")"
    printf '%s %s\n' "$(bundle_de "$d")" "$(basename "$d")"
  done | sort -s -k1,1 | awk '$1 != b { if (b != "") print l; b = $1; l = $1 } { l = l " " $2 } END { if (b != "") print l }'
}

sufijo() { # <plataforma> -> lo que va detrás de `sytue-<bundle>-`
  case "$1" in
  linux) printf 'linux-%s.tar.xz' "${LINUX_ARCH:-amd64}" ;;
  deb) printf 'linux-%s.deb' "${LINUX_ARCH:-amd64}" ;;
  linux-tienda) printf 'linux-tienda-%s.tar.xz' "${LINUX_ARCH:-amd64}" ;;
  windows) printf 'windows-amd64-installer.exe' ;;
  windows-tienda) printf 'windows-tienda-amd64-installer.exe' ;;
  macos) printf 'macos-universal.dmg' ;;
  # En Android no hay bundles: `<bundle>` es la app. Lo que sale de aquí va SIN firmar
  # y release-mobile.yml lo publica firmado con la clave de subida, con el otro nombre.
  android) printf 'android.aab' ;;
  android-sin-firmar) printf 'android-sin-firmar.aab' ;;
  # iOS, como Android: uno por app. Va a App Store Connect, no a la release.
  ios) printf 'ios.ipa' ;;
  # La Mac App Store, igual: un .pkg por app, a App Store Connect.
  macappstore) printf 'macos-tienda.pkg' ;;
  esac
}

# --- LOS DERECHOS DE SANDBOX DE LA MAC APP STORE --------------------------------
# La tienda exige App Sandbox, y dentro de él una app solo puede lo que su firma declara.
# Aquí está TODO lo que se declara y por qué; lo que no está, no se pide (la revisión de
# Apple pregunta por cada derecho, y `empaquetar-test.sh` es rojo si aparece uno de más):
#
#   - app-sandbox: lo exige la tienda.
#   - application-identifier y team-identifier: tienen que casar con el perfil embebido.
#   - network.client: toda la suite habla con sus servicios por HTTPS.
#   - network.server: SOLO las que tienen llamadas (`llamadas`, Rooms y Cast). WebRTC abre
#     sockets UDP locales (los candidatos ICE de LiveKit) por los que ENTRA el audio y el
#     vídeo, y abrirlos es de este derecho. El login de la tienda no escucha en ningún
#     puerto: vuelve por el esquema propio de la app, como en iOS
#     (apps/fyne/sesion/vuelta_tienda.go). Apple rechaza el derecho en una app que no lo
#     usa (mensaje automático de revisión del 17/10/2026).
#   - files.downloads.read-write: las quince guardan lo que se baja en Descargas
#     (`ficheros.Carpeta`), que dentro del sandbox es un enlace a la de verdad.
#   - application-groups y keychain-access-groups, las dos con `<equipo>.eu.sytue.suite`:
#     el tema, el idioma y la marca de sesión (apps/nucleo/ajustes) y la sesión misma
#     (apps/nucleo/auth) son de la SUITE, no de cada app. Sin grupo, quince contenedores.
#   - files.user-selected.read-write: solo las que abren ficheros que la persona elige
#     (`ficheros = "si"` en su FyneApp.toml).
#   - device.audio-input y device.camera: solo las que tienen llamadas (`llamadas`).
#   - personal-information.photos-library: solo las que leen la fototeca de Fotos
#     (`fototeca = "si"`, Photos y su copia de seguridad, apps/nucleo/carrete).
#   - Sytue One (un anfitrión con sus secciones, «SYTUE ONE EN LAS TIENDAS DE APPLE»): los
#     de arriba con lo que pida CUALQUIERA de sus secciones (`files.user-selected`, y la
#     cámara, el micrófono y network.server de Cast). Ninguna trae la fototeca ni el grupo
#     `.shared` del File Provider: Photos y Drive son su propia app.
#   - un SEGUNDO keychain-access-group, `<equipo>.<App ID>.shared`: solo las que llevan
#     la extensión File Provider (`archivos = "si"`, Drive). Ahí deja la app la contraseña
#     de aplicación con la que la extensión habla WebDAV, y es un grupo aparte para que la
#     extensión NO lea la sesión de la suite (apps/nucleo/sistema/archivos.go).
#
# Compartir la pantalla (Rooms, Cast) no lleva derecho: lo concede la persona en Ajustes
# del Sistema. Imprimir tampoco: se abre el documento en su visor (`ficheros.Imprimir`).
# EL INTERRUPTOR DE LOS WIDGETS DE APPLE: SYTUE_WIDGETS_APPLE en apps/fyne/xcode/Sytue.xcconfig
# (YES/NO), el mismo que lee tools/generar-xcode. Apagado, ningún host pide `group.eu.sytue.suite`
# ni lleva WidgetKit dentro, y Developer ID se firma sin perfil: es la firma de antes de
# los widgets, que no depende de nada registrado a mano en Developer Portal. La variable
# de entorno del mismo nombre (1/0) solo existe para los tests y para ensayar en un Mac;
# release-desktop.yml no la define. Un tag anterior al interruptor sale apagado.
widgets_apple_activos() {
  local valor="${SYTUE_WIDGETS_APPLE:-}"
  [ -n "$valor" ] || valor="$(sed -n 's/^SYTUE_WIDGETS_APPLE = \([A-Z]*\)$/\1/p' "$FYNE/xcode/Sytue.xcconfig" 2>/dev/null)"
  case "$valor" in
  1 | YES) return 0 ;;
  0 | NO | '') return 1 ;;
  *)
    echo "::error::SYTUE_WIDGETS_APPLE vale «$valor»: solo YES/NO en Sytue.xcconfig (o 1/0 en el entorno)" >&2
    exit 1
    ;;
  esac
}
if [ "$plataforma" = widgets-apple ]; then
  if widgets_apple_activos; then echo si; else echo no; fi
  exit 0
fi

# EL INTERRUPTOR DEL REFRESCO DEL WIDGET EN iOS: SYTUE_REFRESCO_APPLE en Sytue.xcconfig
# (YES/NO), y además los widgets encendidos. Va aparte de SYTUE_WIDGETS_APPLE porque la
# tarea la registra el driver del fork (parche 0016): con un tag sin él, el Info.plist
# pediría un modo de fondo que nadie usa. La variable de entorno (1/0), para los tests.
refresco_apple_activo() {
  local valor="${SYTUE_REFRESCO_APPLE:-}"
  [ -n "$valor" ] || valor="$(sed -n 's/^SYTUE_REFRESCO_APPLE = \([A-Z]*\)$/\1/p' "$FYNE/xcode/Sytue.xcconfig" 2>/dev/null)"
  case "$valor" in
  1 | YES) widgets_apple_activos ;;
  0 | NO | '') return 1 ;;
  *)
    echo "::error::SYTUE_REFRESCO_APPLE vale «$valor»: solo YES/NO en Sytue.xcconfig (o 1/0 en el entorno)" >&2
    exit 1
    ;;
  esac
}

# EL INTERRUPTOR DEL DESPERTAR DEL WIDGET EN iOS (push silencioso; enmienda del ADR 0039):
# SYTUE_DESPERTAR_APPLE en Sytue.xcconfig (YES/NO), y además los widgets encendidos. Con él,
# cada app con widget pide `remote-notification` en UIBackgroundModes (plist_refresco) y
# `aps-environment` en sus derechos (derechos_sesion). Va aparte porque quien entrega el
# token y el aviso es el driver del fork (parche 0017), y porque `aps-environment` exige la
# capacidad Push en los quince App ID y perfiles regenerados: encendido antes, la firma
# fallaría. La variable de entorno (1/0), para los tests.
despertar_apple_activo() {
  local valor="${SYTUE_DESPERTAR_APPLE:-}"
  [ -n "$valor" ] || valor="$(sed -n 's/^SYTUE_DESPERTAR_APPLE = \([A-Z]*\)$/\1/p' "$FYNE/xcode/Sytue.xcconfig" 2>/dev/null)"
  case "$valor" in
  1 | YES) widgets_apple_activos ;;
  0 | NO | '') return 1 ;;
  *)
    echo "::error::SYTUE_DESPERTAR_APPLE vale «$valor»: solo YES/NO en Sytue.xcconfig (o 1/0 en el entorno)" >&2
    exit 1
    ;;
  esac
}

# El código y las firmas leen los mismos grupos. Un equipo distinto no debe
# generar un paquete aparentemente válido que luego no puede abrir la sesión.
grupos_sesion_apple() { # [equipo esperado]
  local fuente="$RAIZ/apps/nucleo/ajustes/grupo_apple.go"
  GRUPO_LLAVERO_SUITE="$(sed -n 's/^const GrupoSuite = "\([A-Za-z0-9.]*\)"$/\1/p' "$fuente")"
  GRUPO_CONTENEDOR_SUITE="$(sed -n 's/^const GrupoContenedorSuite = "\(group\.[a-z0-9.]*\)"$/\1/p' "$fuente")"
  local equipo="${1:-${GRUPO_LLAVERO_SUITE%%.*}}"
  if ! [[ "$GRUPO_LLAVERO_SUITE" =~ ^[A-Z0-9]{10}\.[a-z0-9.]+$ && "$GRUPO_CONTENEDOR_SUITE" =~ ^group\.[a-z0-9.]+$ ]] || [ "${GRUPO_LLAVERO_SUITE%%.*}" != "$equipo" ]; then
    echo '::error::los grupos o el equipo de Apple no coinciden con ajustes/grupo_apple.go' >&2
    return 1
  fi
}

derechos_tienda() { # <dir de la app> <equipo de Apple (Team ID)>
  local appid equipo="${2:-}" clave ficheros fototeca llamadas
  appid="$(metadato "$1" ID)"
  [ -n "$appid" ] && [[ "$equipo" =~ ^[A-Z0-9]{10}$ ]] || {
    echo "::error::derechos de tienda: $1 no declara ID o «$equipo» no es un Team ID de Apple" >&2
    return 1
  }
  # Sytue One: lo que pide cualquiera de sus secciones (`alguna_declara`), incluyendo
  # llamadas (Cast). El File Provider y los grupos siguen siendo solo del anfitrión.
  ficheros="$(alguna_declara "$1" ficheros)" || return 1
  fototeca="$(alguna_declara "$1" fototeca)" || return 1
  llamadas="$(alguna_declara "$1" llamadas)" || return 1
  grupos_sesion_apple "$equipo" || return 1
  printf '<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">\n<plist version="1.0"><dict>\n'
  printf '\t<key>com.apple.application-identifier</key><string>%s.%s</string>\n' "$equipo" "$appid"
  printf '\t<key>com.apple.developer.team-identifier</key><string>%s</string>\n' "$equipo"
  for clave in app-sandbox network.client files.downloads.read-write; do
    printf '\t<key>com.apple.security.%s</key><true/>\n' "$clave"
  done
  [ "$llamadas" != si ] ||
    printf '\t<key>com.apple.security.network.server</key><true/>\n'
  # Preferencias y estado de acceso de Drive son de la suite, también sin widgets.
  # Se conserva el grupo legado únicamente para migrar las preferencias de MAS.
  printf '\t<key>com.apple.security.application-groups</key><array><string>%s</string><string>%s</string>' "$GRUPO_CONTENEDOR_SUITE" "$GRUPO_LLAVERO_SUITE"
  [ "$(metadato "$1" archivos)" != si ] || printf '<string>group.%s</string>' "$appid"
  printf '</array>\n'
  # SecItemAdd without an explicit agrp uses the FIRST group. Keep this app's
  # implicit private group first, exactly as iOS/Developer ID; Suite sessions use
  # their explicit shared group and File Provider keeps its separate credential.
  printf '\t<key>keychain-access-groups</key><array><string>%s.%s</string><string>%s</string>' "$equipo" "$appid" "$GRUPO_LLAVERO_SUITE"
  [ "$(metadato "$1" archivos)" != si ] || printf '<string>%s.%s.shared</string>' "$equipo" "$appid"
  printf '</array>\n'
  [ "$ficheros" != si ] ||
    printf '\t<key>com.apple.security.files.user-selected.read-write</key><true/>\n'
  [ "$llamadas" != si ] ||
    printf '\t<key>com.apple.security.device.audio-input</key><true/>\n\t<key>com.apple.security.device.camera</key><true/>\n'
  [ "$fototeca" != si ] ||
    printf '\t<key>com.apple.security.personal-information.photos-library</key><true/>\n'
  printf '</dict></plist>\n'
}
if [ "$plataforma" = derechos-tienda ]; then
  d="${1:?uso: $0 derechos-tienda <app|directorio> <equipo de Apple>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  derechos_tienda "$d" "${2:-}"
  exit $?
fi

# Los hosts móviles y Developer ID comparten la sesión. Las extensiones de
# archivos y widgets conservan sus propios derechos, sin este grupo de Keychain.
derechos_sesion() { # <dir> <equipo> <ios|developerid>
  local appid equipo="${2:-}" modo="${3:-}"
  appid="$(metadato "$1" ID)"
  [[ "$appid" =~ ^eu\.sytue\.[a-z]+$ ]] && [[ "$equipo" =~ ^[A-Z0-9]{10}$ ]] || return 1
  case "$modo" in ios | developerid) ;; *) return 1 ;; esac
  grupos_sesion_apple "$equipo" || return 1
  printf '<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">\n<plist version="1.0"><dict>\n'
  if [ "$modo" = developerid ]; then
    printf '\t<key>com.apple.application-identifier</key><string>%s.%s</string>\n' "$equipo" "$appid"
    printf '\t<key>com.apple.developer.team-identifier</key><string>%s</string>\n' "$equipo"
    [ "$(metadato "$1" llamadas)" != si ] || printf '\t<key>com.apple.security.device.audio-input</key><true/>\n\t<key>com.apple.security.device.camera</key><true/>\n'
    [ "$(metadato "$1" fototeca)" != si ] || printf '\t<key>com.apple.security.personal-information.photos-library</key><true/>\n'
  fi
  # La marca compartida de acceso al proveedor existe independientemente de WidgetKit.
  printf '\t<key>com.apple.security.application-groups</key><array><string>%s</string>' "$GRUPO_CONTENEDOR_SUITE"
  [ "$(metadato "$1" archivos)" != si ] || printf '<string>group.%s</string>' "$appid"
  printf '</array>\n'
  printf '\t<key>keychain-access-groups</key><array><string>%s.%s</string><string>%s</string>' "$equipo" "$appid" "$GRUPO_LLAVERO_SUITE"
  [ "$(metadato "$1" archivos)" != si ] || printf '<string>%s.%s.shared</string>' "$equipo" "$appid"
  printf '</array>\n'
  # El aviso silencioso del Hub que despierta la app para su widget (despertar_apple_activo):
  # solo en iOS y en las apps con widget. `production` es el de TestFlight y la App Store,
  # que es lo único que se firma aquí; el perfil tiene que autorizarlo (tools/apple-perfil).
  if [ "$modo" = ios ] && [ -n "$(metadato "$1" widget_acciones)" ] && despertar_apple_activo; then
    printf '\t<key>aps-environment</key><string>production</string>\n'
  fi
  printf '</dict></plist>\n'
}
if [ "$plataforma" = derechos-sesion ]; then
  d="${1:?uso: $0 derechos-sesion <app|directorio> <equipo de Apple> <ios|developerid>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  derechos_sesion "$d" "${2:-}" "${3:-}"
  exit $?
fi

# --- SYTUE OFFICE EN iOS (SYTUE_ARBOL=cmd-local, PLAN-EDICION-LOCAL F11) ---------------
# Sytue Office no tiene sesión de la suite: ni su Keychain compartido ni su App Group le
# sirven, y derechos_sesion no acepta sus App ID (`eu.sytue.office.<app>`). Lo que sí
# comparten sus apps en iOS es un App Group propio de la edición, `group.<ServicioLlavero>`
# de apps/nucleo/local/espacio/espacio.go (la única fuente de la identidad de la edición),
# para lo que es de toda la edición y no de cada app (D-17: perfil, IA, cuentas). El
# contenedor lo da `ficheros.CarpetaDeGrupo`. Hay que registrar el grupo en Apple Developer
# y asociarlo a los quince App ID antes de regenerar sus perfiles (PLAN §11, punto 5).
grupo_office_apple() {
  local g
  g="$(sed -n 's/^[[:space:]]*ServicioLlavero[[:space:]]*= "\(eu\.sytue\.[a-z.]*\)"$/group.\1/p' "$RAIZ/apps/nucleo/local/espacio/espacio.go")"
  [[ "$g" =~ ^group\.eu\.sytue\.[a-z.]+$ ]] || {
    echo '::error::no se lee el ServicioLlavero de apps/nucleo/local/espacio/espacio.go' >&2
    return 1
  }
  printf '%s\n' "$g"
}

derechos_office() { # <dir> <equipo>
  local appid equipo="${2:-}" grupo
  appid="$(metadato "$1" ID)"
  [[ "$appid" =~ ^eu\.sytue\.office\.[a-z]+$ && "$equipo" =~ ^[A-Z0-9]{10}$ ]] || {
    echo "::error::derechos de Sytue Office: $1 no es una app de cmd-local o «$equipo» no es un Team ID" >&2
    return 1
  }
  grupos_sesion_apple "$equipo" || return 1
  grupo="$(grupo_office_apple)" || return 1
  printf '<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">\n<plist version="1.0"><dict>\n'
  printf '\t<key>com.apple.security.application-groups</key><array><string>%s</string></array>\n' "$grupo"
  printf '</dict></plist>\n'
}
if [ "$plataforma" = derechos-office ]; then
  d="${1:?uso: $0 derechos-office <app|directorio> <equipo de Apple>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  derechos_office "$d" "${2:-}"
  exit $?
fi

# SytueIA.framework, el puente con Foundation Models (apps/fyne/xcode/ia-sistema), dentro
# de <App>.app/Frameworks y firmado con la identidad de la app. Solo Sytue Office: es su
# IA del sistema (apps/nucleo/local/asistente/sistema_ios.go lo abre con dlopen y, si no
# está, Ajustes lo dice). Se construye una vez por ejecución.
incorporar_ia_apple() { # <.app> <identidad>
  local fw="$ESCENARIO/ia-sistema/SytueIA.framework"
  if [ ! -d "$fw" ]; then
    bash "$FYNE/xcode/ia-sistema/construir.sh" iphoneos "$ESCENARIO/ia-sistema" >/dev/null || return 1
  fi
  mkdir -p "$1/Frameworks"
  rm -rf "$1/Frameworks/SytueIA.framework"
  cp -R "$fw" "$1/Frameworks/"
  chmod -R u+rwX,go+rX "$1/Frameworks/SytueIA.framework"
  codesign -f -s "$2" "$1/Frameworks/SytueIA.framework"
}

# --- LOS DERECHOS DE LA EXTENSIÓN FILE PROVIDER (apps/fyne/xcode/proveedor-archivos) ---
# Sytue Drive en el Finder y en Archivos. La extensión solo necesita la red y el grupo de
# llavero `<equipo>.<App ID>.shared`, donde la app le deja la credencial WebDAV; el grupo
# de apps registrado (`group.<App ID>`) es el de NSExtensionFileProviderDocumentGroup
# en ambos sistemas; el perfil de la extensión debe autorizarlo.
#   - macos: la extensión del Mac, con App Sandbox (la tienda lo exige) y network.client.
#   - ios: la extensión de iOS.
#   - app-ios: la APP en iOS. El primer grupo es su propio App ID, que es donde iOS guarda
#     sin grupo explícito: así la sesión sigue donde estaba (apps/nucleo/auth/store_apple.c).
derechos_archivos() { # <dir de la app> <equipo> <ios|macos|app-ios>
  local appid equipo="${2:-}"
  appid="$(metadato "$1" ID)"
  [ -n "$appid" ] && [[ "$equipo" =~ ^[A-Z0-9]{10}$ ]] && [ "$(metadato "$1" archivos)" = si ] || {
    echo "::error::derechos de archivos: $1 no declara ID ni archivos = \"si\", o «$equipo» no es un Team ID" >&2
    return 1
  }
  printf '<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">\n<plist version="1.0"><dict>\n'
  case "$3" in
  macos)
    printf '\t<key>com.apple.application-identifier</key><string>%s.%s.archivos</string>\n\t<key>com.apple.developer.team-identifier</key><string>%s</string>\n' "$equipo" "$appid" "$equipo"
    printf '\t<key>com.apple.security.app-sandbox</key><true/>\n\t<key>com.apple.security.network.client</key><true/>\n'
    grupos_sesion_apple "$equipo" || return 1
    printf '\t<key>com.apple.security.application-groups</key><array><string>group.%s</string><string>%s</string></array>\n' "$appid" "$GRUPO_CONTENEDOR_SUITE"
    printf '\t<key>keychain-access-groups</key><array><string>%s.%s.shared</string></array>\n' "$equipo" "$appid"
    ;;
  ios)
    printf '\t<key>application-identifier</key><string>%s.%s.archivos</string>\n\t<key>com.apple.developer.team-identifier</key><string>%s</string>\n' "$equipo" "$appid" "$equipo"
    printf '\t<key>com.apple.developer.default-data-protection</key><string>NSFileProtectionComplete</string>\n'
    grupos_sesion_apple "$equipo" || return 1
    printf '\t<key>com.apple.security.application-groups</key><array><string>group.%s</string><string>%s</string></array>\n' "$appid" "$GRUPO_CONTENEDOR_SUITE"
    printf '\t<key>keychain-access-groups</key><array><string>%s.%s.shared</string></array>\n' "$equipo" "$appid"
    ;;
  app-ios)
    printf '\t<key>keychain-access-groups</key><array><string>%s.%s</string><string>%s.%s.shared</string></array>\n' "$equipo" "$appid" "$equipo" "$appid"
    ;;
  *)
    echo "::error::derechos de archivos: plataforma «$3» (ios, macos o app-ios)" >&2
    return 1
    ;;
  esac
  printf '</dict></plist>\n'
}
if [ "$plataforma" = derechos-archivos ]; then
  d="${1:?uso: $0 derechos-archivos <app|directorio> <equipo de Apple> <ios|macos|app-ios>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  derechos_archivos "$d" "${2:-}" "${3:-}"
  exit $?
fi

# Las apps móviles publicables, una por línea: todo `cmd/<app>/FyneApp.toml` salvo
# la demo. La lista la da el árbol, como en el resto de este guion.
apps_moviles() {
  local t
  for t in "$FYNE"/"$ARBOL"/*/FyneApp.toml; do
    [ -f "$t" ] || continue
    # `movil = "no"` en [Development]: solo de escritorio (el Hub de Sytue Office: en el
    # móvil cada app va por separado y no hay lanzador).
    [ "$(metadato "$(dirname "$t")" movil)" = no ] && continue
    t="$(basename "$(dirname "$t")")"
    [ "$t" = demo ] || printf '%s\n' "$t"
  done
}

# EL versionCode DE ANDROID SALE DEL TAG, no del número de ejecución del CI:
#
#   vX.Y.Z  ->  X·1 000 000 + Y·1 000 + Z        (v3.6.23 -> 3006023)
#
# Play exige que crezca en cada subida y no deja reutilizar ninguno. El número de
# ejecución crece, pero es de CADA workflow y se reinicia si el workflow cambia de
# nombre; el tag es el mismo en Codemagic, en git.gay y en Play Console, y se lee a
# simple vista. Sin colisiones mientras Y y Z quepan en tres cifras —se exige, y es
# rojo si no— y X no pase de 2099 (el tope de Play es 2 100 000 000). Un parche de
# una rama vieja (v3.5.9 después de v3.6.0) sale MENOR y Play lo rechaza: es lo
# correcto, a Play solo sube la línea más nueva.
version_code() { # <vX.Y.Z | X.Y.Z>
  local v="${1#v}" x y z
  [[ "$v" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || {
    echo "::error::«$1» no es vX.Y.Z: no hay versionCode de Android sin un tag de release" >&2
    return 1
  }
  x=$((10#${BASH_REMATCH[1]})) y=$((10#${BASH_REMATCH[2]})) z=$((10#${BASH_REMATCH[3]}))
  [ "$x" -ge 1 ] && [ "$x" -le 2099 ] && [ "$y" -le 999 ] && [ "$z" -le 999 ] || {
    echo "::error::$1 no cabe en el versionCode (X de 1 a 2099, Y y Z hasta 999): cambia la fórmula en empaquetar.sh y en docs/operations.md" >&2
    return 1
  }
  printf '%d\n' $((x * 1000000 + y * 1000 + z))
}

# codesign con --timestamp, reintentando SOLO cuando el servicio de sellos de tiempo
# de Apple no contesta («A timestamp was expected but was not found»: release-desktop
# 45693645649 se quedó en rojo por eso). Cualquier otro fallo de codesign sale a la
# primera, con su salida.
codesign_sellado() { # <argumentos de codesign…>
  local salida intento
  for intento in 1 2 3 4; do
    if salida="$(codesign "$@" 2>&1)"; then
      [ -z "$salida" ] || printf '%s\n' "$salida" >&2
      return 0
    fi
    printf '%s\n' "$salida" >&2
    case "$salida" in
    *"A timestamp was expected but was not found"* | *"The timestamp service is not available"*) ;;
    *) return 1 ;;
    esac
    [ "$intento" -lt 4 ] || return 1
    echo "::warning::codesign sin sello de tiempo de Apple; reintento $intento de 3 en $((intento * 15)) s" >&2
    sleep $((intento * 15))
  done
}

# El instalador del bundle de Linux. POSIX sh y sin `make`, que no viene en muchos
# escritorios: copia cada programa, escribe su entrada del menú con rutas completas
# —`~/.local/bin` no está en el PATH de todos— y avisa al escritorio para que se
# entere de los esquemas y los tipos sin cerrar sesión.
# LOS FORMATOS NATIVOS DE SYTUE OFFICE EN LINUX: el .desktop declara sus tipos, pero el
# escritorio solo sabe que `informe.docus` ES `application/vnd.sytue.docus+zip` si un
# shared-mime-info se lo dice (si no, lo ve como un ZIP y «Abrir con» no ofrece Docus).
# Va en share/mime/packages/ y `instalar.sh` llama a update-mime-database.
mime_office() {
  cat <<'XML'
<?xml version="1.0" encoding="UTF-8"?>
<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
  <mime-type type="application/vnd.sytue.docus+zip">
    <comment>Sytue Docus document</comment>
    <comment xml:lang="es">Documento de Sytue Docus</comment>
    <sub-class-of type="application/zip"/>
    <glob pattern="*.docus"/>
  </mime-type>
  <mime-type type="application/vnd.sytue.calcus+zip">
    <comment>Sytue Calcus spreadsheet</comment>
    <comment xml:lang="es">Hoja de cálculo de Sytue Calcus</comment>
    <sub-class-of type="application/zip"/>
    <glob pattern="*.calcus"/>
  </mime-type>
  <mime-type type="application/vnd.sytue.diapos+zip">
    <comment>Sytue Diapos presentation</comment>
    <comment xml:lang="es">Presentación de Sytue Diapos</comment>
    <sub-class-of type="application/zip"/>
    <glob pattern="*.diapos"/>
  </mime-type>
</mime-info>
XML
}

instalar_sh() { # <nombre del bundle>
  printf '#!/bin/sh\n# %s para Linux: instala sus programas, cada uno con su entrada en el menú\n' "$1"
  cat <<'SH'
# de aplicaciones, su icono, su esquema de URL —con el que las apps se abren entre sí—
# y los tipos de fichero que abre.
#
#   ./instalar.sh            para ti, en ~/.local (sin contraseña)
#   sudo ./instalar.sh       para todo el equipo, en /usr/local
#   ./instalar.sh --quitar   lo desinstala (con sudo si se instaló con sudo)
#
# PREFIJO=/otra/carpeta lo pone en otra parte. El Hub pone al día los programas donde
# estén, si la carpeta es de quien lo usa.
set -eu
aqui=$(cd "$(dirname "$0")" && pwd)
if [ "$(id -u)" = 0 ]; then p=${PREFIJO:-/usr/local}; else p=${PREFIJO:-$HOME/.local}; fi
case "${1:-}" in
"") quitar= ;;
--quitar) quitar=si ;;
*) echo "uso: $0 [--quitar]" >&2; exit 2 ;;
esac
case "$p" in *[[:space:]]*)
  echo "instalar.sh: «$p» tiene espacios y el menú de aplicaciones no sabría abrir los programas" >&2
  exit 1 ;;
esac
datos="${XDG_DATA_HOME:-$HOME/.local/share}"
# LAS APPS POR DEFECTO para sus documentos (decisión del dueño, 25/09/2026): Calcus para
# .ods/.xlsx, Docus para .odt/.docx, Diapos para .odp/.pptx y CertiPDF para .pdf. Lo que
# había antes se apunta y `--quitar` lo devuelve, pero solo si sigue siendo nuestro: si
# el usuario ya lo cambió, no se le pisa. Una segunda instalación (una puesta al día) no lo
# vuelve a imponer. Con sudo no: `xdg-mime` escribe en el mimeapps.list de quien lo
# ejecuta, que sería root y no quien instala.
#
# Tres fases, por el orden en que las necesita el sistema: lo de antes se APUNTA antes de
# instalar los .desktop (con el nuestro ya puesto, `xdg-mime query` contesta con él aunque
# nadie lo haya elegido), se IMPONE después, y al quitar se DEVUELVE antes de borrarlos.
# «Sigue siendo nuestro» se lee en el mimeapps.list y no con `xdg-mime query`, que durante
# el desinstalado contestaba vacío (medido en el frontal con xdg-utils 1.1.3).
antes="$p/share/sytue/predeterminadas"
lista="${XDG_CONFIG_HOME:-$HOME/.config}/mimeapps.list"
predeterminar=si
if [ -n "${SUDO_USER:-}" ] || ! command -v xdg-mime >/dev/null 2>&1; then
  predeterminar=
  [ -n "$quitar" ] || echo "Sin xdg-mime o con sudo: las apps salen en «Abrir con», pero no quedan por defecto."
fi
es_nuestro() { # <tipo> <.desktop>: la línea de [Default Applications] es exactamente la nuestra
  [ -f "$lista" ] && awk -v a="$1=$2" -v b="$1=$2;" '
    /^\[/ { dentro = ($0 == "[Default Applications]"); next }
    dentro && ($0 == a || $0 == b) { hay = 1 }
    END { exit !hay }' "$lista"
}
predeterminadas() { # apuntar | imponer | devolver
  [ -n "$predeterminar" ] || return 0
  for d in "$aqui"/share/applications/*.desktop; do
    n=$(basename "$d")
    previos="$antes/$n"
    case "$1" in
    apuntar)
      [ ! -f "$previos" ] || continue
      mkdir -p "$antes"
      : >"$previos.nuevo"
      for mime in $(sed -n 's/^MimeType=//p' "$d" | tr ';' ' '); do
        # Los de Apple quedan en «Abrir con» pero no se imponen (decisión del dueño, 15/10/2026).
        case "$mime" in x-scheme-handler/* | application/vnd.apple.*) continue ;; esac
        printf '%s %s\n' "$mime" "$(xdg-mime query default "$mime" </dev/null 2>/dev/null || true)" >>"$previos.nuevo"
      done
      ;;
    imponer)
      [ -f "$previos.nuevo" ] || continue
      while read -r mime _; do xdg-mime default "$n" "$mime" </dev/null || true; done <"$previos.nuevo"
      mv "$previos.nuevo" "$previos"
      ;;
    devolver)
      [ -f "$previos" ] || continue
      while read -r mime previo; do
        es_nuestro "$mime" "$n" || continue
        if [ -n "$previo" ]; then
          xdg-mime default "$previo" "$mime" </dev/null || true
        else
          awk -v a="$mime=$n" -v b="$mime=$n;" '$0 != a && $0 != b' "$lista" >"$lista.sytue" && mv "$lista.sytue" "$lista"
        fi
      done <"$previos"
      rm -f "${previos:?}"
      rmdir "$antes" "$p/share/sytue" 2>/dev/null || true
      ;;
    esac
  done
}
if [ -n "$quitar" ]; then predeterminadas devolver; else predeterminadas apuntar; fi
for exe in "$aqui"/bin/*; do
  n=$(basename "$exe")
  if [ -n "$quitar" ]; then rm -f "$p/bin/$n"; else install -D -m 0755 "$exe" "$p/bin/$n"; fi
done
for d in "$aqui"/share/applications/*.desktop; do
  n=$(basename "$d" .desktop)
  if [ -n "$quitar" ]; then
    # El último lo escribe la app al abrirse: sin ella, D-Bus arrancaría lo que ya no está.
    rm -f "$p/share/applications/$n.desktop" "$p/share/pixmaps/$n.png" "$datos/dbus-1/services/$n.service"
  else
    install -D -m 0644 "$aqui/share/pixmaps/$n.png" "$p/share/pixmaps/$n.png"
    mkdir -p "$p/share/applications"
    sed -e "s|^Exec=|Exec=$p/bin/|" -e "s|^Icon=.*|Icon=$p/share/pixmaps/$n.png|" "$d" >"$p/share/applications/$n.desktop"
  fi
done
# «ENVIAR CON SYTUE MAIL» Y «SUBIR A SYTUE DRIVE» en el botón derecho del gestor de ficheros.
# Dolphin lee el menú de servicio de los datos de la persona o de los del sistema. Archivos de
# GNOME solo mira los guiones de la persona, así que con sudo no salen, y el nombre del fichero
# es el que enseña: va en el idioma de quien instala. Se reconocen por su segunda línea, por si
# ese idioma cambia entre instalar y quitar.
guiones="$datos/nautilus/scripts"
idioma=${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}
idioma=${idioma%%[_.@]*}
case "$idioma" in no | nn) idioma=nb ;; "" | *[!a-z]*) idioma=en ;; esac
for m in "$aqui"/share/kio/servicemenus/*.desktop; do
  [ -e "$m" ] || continue
  n=$(basename "$m" .desktop)
  for g in "$guiones"/*; do
    [ "$p/share" = "$datos" ] || break
    [ ! -f "$g" ] || [ "$(sed -n 2p "$g" | tr -d '\0')" != "# $n" ] || rm -f "$g"
  done
  if [ -n "$quitar" ]; then
    rm -f "$p/share/kio/servicemenus/$n.desktop"
    continue
  fi
  mkdir -p "$p/share/kio/servicemenus"
  sed -e "s|^Exec=|Exec=$p/bin/|" -e "s|^Icon=.*|Icon=$p/share/pixmaps/$n.png|" "$m" >"$p/share/kio/servicemenus/$n.desktop"
  chmod 0755 "$p/share/kio/servicemenus/$n.desktop" # KDE no ejecuta los de la persona sin esto
  [ "$p/share" = "$datos" ] || continue
  [ -d "$guiones" ] || command -v nautilus >/dev/null 2>&1 || continue
  nombre=$(sed -n "s/^Name\[$idioma\]=//p" "$m" | head -1)
  [ -n "$nombre" ] || nombre=$(sed -n 's/^Name=//p' "$m" | head -1)
  mkdir -p "$guiones"
  {
    printf '#!/bin/sh\n# %s\nprograma="%s"\n' "$n" "$p/bin/$(sed -n 's/^Exec=\([^ ]*\) .*/\1/p' "$m")"
    cat <<'GUION'
# Lo pone y lo quita el instalar.sh de Sytue. Archivos lo llama desde la carpeta abierta y con
# los nombres sueltos: con «./» delante, uno que se llame «algo:así» no se toma por un enlace.
n=$#
while [ "$n" -gt 0 ]; do
  f=$1
  shift
  case "$f" in /*) ;; *) f=./$f ;; esac
  [ ! -f "$f" ] || set -- "$@" "$f"
  n=$((n - 1))
done
[ "$#" -eq 0 ] || exec "$programa" "$@"
GUION
  } >"$guiones/$nombre"
  chmod 0755 "$guiones/$nombre"
done
# LA BÚSQUEDA DEL ESCRITORIO en Sytue Office. GNOME solo mira en las carpetas del sistema: lo
# suyo se pone con sudo.
for b in "$aqui"/share/krunner/dbusplugins/*.desktop "$aqui"/share/gnome-shell/search-providers/*.ini; do
  [ -e "$b" ] || continue
  d="$p/${b#"$aqui"/}"
  rm -f "$d"
  [ -z "$quitar" ] || continue
  case "$b" in *.ini) [ "$p/share" != "$datos" ] || continue ;; esac
  mkdir -p "$(dirname "$d")"
  sed "s|^Icon=\(.*\)|Icon=$p/share/pixmaps/\1.png|" "$b" >"$d"
done
# Los tipos propios (los formatos nativos de Sytue Office), para que el escritorio los
# reconozca por la extensión.
mime=
for x in "$aqui"/share/mime/packages/*.xml; do
  [ -e "$x" ] || continue
  mime=si
  if [ -n "$quitar" ]; then rm -f "$p/share/mime/packages/$(basename "$x")"; else install -D -m 0644 "$x" "$p/share/mime/packages/$(basename "$x")"; fi
done
if [ -n "$mime" ] && command -v update-mime-database >/dev/null 2>&1; then
  update-mime-database "$p/share/mime" >/dev/null 2>&1 || true
fi
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$p/share/applications" || true
fi
[ -n "$quitar" ] || predeterminadas imponer
if [ -n "$quitar" ]; then echo "Quitado de $p."; else echo "Instalado en $p."; fi
# DEPENDENCIA OPCIONAL: con wl-clipboard, en Wayland se copian imágenes (`wl-copy`) y se lee
# el portapapeles sin foco (`wl-paste`); sin él las apps funcionan y eso se queda fuera.
if [ -z "$quitar" ] && ! command -v wl-copy >/dev/null 2>&1; then
  echo "Opcional: instala wl-clipboard (apt/dnf/pacman install wl-clipboard) para copiar imágenes en Wayland."
fi
SH
}

# EL .app DEL SIMULADOR SE ARMA A MANO porque `fyne package --target iossimulator` pasa
# por xcodebuild y exige un Team ID (DetectIOSTeamID en build_iosapp.go de fyne.io/tools)
# aunque el Simulador no compruebe ninguna firma. Lo que Fyne pondría y aquí no hace falta:
# el catálogo de iconos y el perfil. El esquema, el micrófono y Face ID los añade después
# el mismo paso que en iOS.
plist_simulador() { # <dir de la app>
  local appid nombre
  appid="$(metadato "$1" ID)"
  # El de la tienda: el Simulador hace de iPhone (`nombre_apple`, «Sytue One» para el Hub).
  nombre="$(nombre_apple "$1")" || return 1
  [ -n "$appid" ] && [ -n "$nombre" ] || {
    echo "::error::$1: FyneApp.toml sin ID o sin Name" >&2
    return 1
  }
  cat <<P
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>$appid</string>
<key>CFBundleExecutable</key><string>${PREFIJO}$(basename "$1")</string>
<key>CFBundleName</key><string>$nombre</string>
<key>CFBundleDisplayName</key><string>$(nombre_movil "$1")</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>1</string>
<key>CFBundleShortVersionString</key><string>1.0</string>
<key>CFBundleIconFile</key><string>Icon.png</string>
<key>MinimumOSVersion</key><string>15.0</string>
<key>UIDeviceFamily</key><array><integer>1</integer><integer>2</integer></array>
<key>LSRequiresIPhoneOS</key><true/>
<key>LSSupportsOpeningDocumentsInPlace</key><true/>
<key>UIApplicationSceneManifest</key><dict><key>UIApplicationSupportsMultipleScenes</key><false/></dict>
<key>UIApplicationSupportsIndirectInputEvents</key><true/>
<key>UIFileSharingEnabled</key><true/>
<key>CADisableMinimumFrameDurationOnPhone</key><true/>
<key>UILaunchScreen</key><dict/>
<key>UISupportedInterfaceOrientations</key><array><string>UIInterfaceOrientationPortrait</string><string>UIInterfaceOrientationLandscapeLeft</string><string>UIInterfaceOrientationLandscapeRight</string></array>
<key>UISupportedInterfaceOrientations~ipad</key><array><string>UIInterfaceOrientationPortrait</string><string>UIInterfaceOrientationPortraitUpsideDown</string><string>UIInterfaceOrientationLandscapeLeft</string><string>UIInterfaceOrientationLandscapeRight</string></array>
</dict></plist>
P
}
if [ "$plataforma" = nombre-movil ]; then
  nombre_movil "$FYNE/$ARBOL/${1:?uso: $0 nombre-movil <app>}"
  exit $?
fi
if [ "$plataforma" = plist-simulador ]; then
  plist_simulador "$FYNE/$ARBOL/${1:?uso: $0 plist-simulador <app>}"
  exit $?
fi
if [ "$plataforma" = instalar-sh ]; then
  instalar_sh "${1:?uso: $0 instalar-sh <nombre del bundle>}"
  exit 0
fi
if [ "$plataforma" = mime-office ]; then
  mime_office
  exit 0
fi
if [ "$plataforma" = paquetes ]; then
  paquetes
  exit 0
fi
if [ "$plataforma" = version-code ]; then
  version_code "${1:?uso: $0 version-code <vX.Y.Z>}"
  exit $?
fi
if [ "$plataforma" = publicables ]; then
  case "${1:-}" in linux | deb | linux-tienda | windows | windows-tienda | macos | macappstore | android | android-sin-firmar | ios) ;; *)
    echo "uso: $0 publicables {linux|deb|linux-tienda|windows|windows-tienda|macos|macappstore|android|android-sin-firmar|ios} [directorio]" >&2
    exit 2
    ;;
  esac
  # Sin la demo, que no es un producto. Con directorio, las rutas, y ROJO si falta
  # alguno: publicar una release a la que le falta un bundle es lo que no se ve
  # hasta que alguien va a bajarlo.
  faltan=0
  # La lista en una variable y no un `case` dentro de `<(…)`: el bash 3.2 del Mac de
  # Codemagic toma el `)` del patrón por el cierre y el guion entero no se lee
  # («syntax error near unexpected token `apps_moviles'», v3.6.24, build
  # 6ab6cbfb40438575afb17ba6). Lo vigila empaquetar-test.sh.
  lista=paquetes
  case "$1" in android* | ios | macappstore | windows-tienda | linux-tienda) lista=apps_moviles ;; esac
  # En todas las tiendas de aplicaciones (Apple, Google Play, Windows Store/WinGet,
  # Flathub/Snap), las que van dentro de otra no salen solas. En Sytue Office (`cmd-local`)
  # ninguna declara `conjunto_apple`, así que `contenidas_apple` sale vacío.
  dentro=" "
  case "$1" in android* | ios | macappstore | windows-tienda | linux-tienda) dentro=" $(contenidas_apple | tr '\n' ' ')" || exit 1 ;; esac
  while read -r b _; do
    [ "$b" = demo ] && continue
    case "$dentro" in *" $b "*) continue ;; esac
    # El bundle de escritorio ya lleva su nombre («sytue-office»); una app móvil va con
    # el prefijo de su árbol (`sytue-office-` en Sytue Office), como su ejecutable.
    if [ "$lista" = apps_moviles ]; then f="${PREFIJO:-sytue-}$b-$(sufijo "$1")"; else f="sytue-$b-$(sufijo "$1")"; fi
    if [ -n "${2:-}" ]; then
      [ -f "$2/$f" ] || {
        echo "::error::falta $2/$f: $b no se ha empaquetado" >&2
        faltan=1
        continue
      }
      f="$2/$f"
    fi
    printf '%s\n' "$f"
  done < <("$lista")
  exit "$faltan"
fi

# --- «ABRIR CON»: de extensión a tipo MIME -------------------------------------
# Cada app declara en su FyneApp.toml las EXTENSIONES que abre (`extensiones`, que
# `TestCadaAppDeclaraLasExtensionesDeSuProducto` ata a lo que abre la web). Linux y
# Android las quieren como tipo MIME y Windows como extensión, así que la tabla que
# falta es esta, y es un hecho del mundo, no una decisión nuestra.
#
# Una extensión que no está aquí FALLA el empaquetado, no se salta: declarar un tipo
# a medias deja la app fuera de «Abrir con» sin que nadie se entere.
tipo_mime() { # <extensión> -> tipo MIME
  case "$1" in
  docx) printf 'application/vnd.openxmlformats-officedocument.wordprocessingml.document' ;;
  dotx) printf 'application/vnd.openxmlformats-officedocument.wordprocessingml.template' ;;
  xlsx) printf 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' ;;
  xlsm) printf 'application/vnd.ms-excel.sheet.macroEnabled.12' ;;
  xltx) printf 'application/vnd.openxmlformats-officedocument.spreadsheetml.template' ;;
  pptx) printf 'application/vnd.openxmlformats-officedocument.presentationml.presentation' ;;
  potx) printf 'application/vnd.openxmlformats-officedocument.presentationml.template' ;;
  odt) printf 'application/vnd.oasis.opendocument.text' ;;
  ott) printf 'application/vnd.oasis.opendocument.text-template' ;;
  ods) printf 'application/vnd.oasis.opendocument.spreadsheet' ;;
  ots) printf 'application/vnd.oasis.opendocument.spreadsheet-template' ;;
  odp) printf 'application/vnd.oasis.opendocument.presentation' ;;
  otp) printf 'application/vnd.oasis.opendocument.presentation-template' ;;
  pages) printf 'application/vnd.apple.pages' ;;
  numbers) printf 'application/vnd.apple.numbers' ;;
  key) printf 'application/vnd.apple.keynote' ;;
  pdf) printf 'application/pdf' ;;
  # Las de Sytue Office (SYTUE_ARBOL=cmd-local), que abre más formatos que la conectada.
  txt) printf 'text/plain' ;;
  md | markdown) printf 'text/markdown' ;;
  html | htm) printf 'text/html' ;;
  csv) printf 'text/csv' ;;
  tsv) printf 'text/tab-separated-values' ;;
  eml) printf 'message/rfc822' ;;
  ics) printf 'text/calendar' ;;
  vcf) printf 'text/vcard' ;;
  jpg | jpeg) printf 'image/jpeg' ;;
  png) printf 'image/png' ;;
  gif) printf 'image/gif' ;;
  webp) printf 'image/webp' ;;
  avif) printf 'image/avif' ;;
  bmp) printf 'image/bmp' ;;
  heic) printf 'image/heic' ;;
  heif) printf 'image/heif' ;;
  tiff | tif) printf 'image/tiff' ;;
  webm) printf 'video/webm' ;;
  mkv) printf 'video/x-matroska' ;;
  mp4) printf 'video/mp4' ;;
  m4v) printf 'video/x-m4v' ;;
  mov) printf 'video/quicktime' ;;
  3gp) printf 'video/3gpp' ;;
  avi) printf 'video/x-msvideo' ;;
  enex) printf 'application/enex+xml' ;;
  onex) printf 'application/onenote' ;;
  # Una exportación de Markdown en ZIP (Notepads de Sytue Office la importa).
  zip) printf 'application/zip' ;;
  # Los formatos nativos de Sytue Office (un ZIP sin pérdida del modelo de la suite).
  docus) printf 'application/vnd.sytue.docus+zip' ;;
  calcus) printf 'application/vnd.sytue.calcus+zip' ;;
  diapos) printf 'application/vnd.sytue.diapos+zip' ;;
  *)
    echo "::error::no sé el tipo MIME de .$1: añádelo a tipo_mime en empaquetar.sh" >&2
    return 1
    ;;
  esac
}

# Lo mismo para macOS, que no habla de tipos MIME sino de UTI. Los de OOXML y ODF se
# declaran además como importados (`plist_documentos`), por si el Mac no trae ninguna app
# que los defina; el del PDF es del sistema.
uti_de() { # <extensión> -> UTI
  case "$1" in
  docx) printf 'org.openxmlformats.wordprocessingml.document' ;;
  dotx) printf 'org.openxmlformats.wordprocessingml.template' ;;
  xlsx) printf 'org.openxmlformats.spreadsheetml.sheet' ;;
  xlsm) printf 'org.openxmlformats.spreadsheetml.sheet.macroenabled' ;;
  xltx) printf 'org.openxmlformats.spreadsheetml.template' ;;
  pptx) printf 'org.openxmlformats.presentationml.presentation' ;;
  potx) printf 'org.openxmlformats.presentationml.template' ;;
  odt) printf 'org.oasis-open.opendocument.text' ;;
  ott) printf 'org.oasis-open.opendocument.text-template' ;;
  ods) printf 'org.oasis-open.opendocument.spreadsheet' ;;
  ots) printf 'org.oasis-open.opendocument.spreadsheet-template' ;;
  odp) printf 'org.oasis-open.opendocument.presentation' ;;
  otp) printf 'org.oasis-open.opendocument.presentation-template' ;;
  pages) printf 'com.apple.iwork.pages.sffpages' ;;
  numbers) printf 'com.apple.iwork.numbers.sffnumbers' ;;
  key) printf 'com.apple.iwork.keynote.sffkey' ;;
  pdf) printf 'com.adobe.pdf' ;;
  txt) printf 'public.plain-text' ;;
  md | markdown) printf 'net.daringfireball.markdown' ;;
  html | htm) printf 'public.html' ;;
  csv) printf 'public.comma-separated-values-text' ;;
  tsv) printf 'public.tab-separated-values-text' ;;
  eml) printf 'com.apple.mail.email' ;;
  ics) printf 'com.apple.ical.ics' ;;
  vcf) printf 'public.vcard' ;;
  jpg | jpeg) printf 'public.jpeg' ;;
  png) printf 'public.png' ;;
  gif) printf 'com.compuserve.gif' ;;
  webp) printf 'org.webmproject.webp' ;;
  avif) printf 'public.avif' ;;
  bmp) printf 'com.microsoft.bmp' ;;
  heic) printf 'public.heic' ;;
  heif) printf 'public.heif' ;;
  tiff | tif) printf 'public.tiff' ;;
  webm) printf 'org.webmproject.webm' ;;
  mkv) printf 'org.matroska.mkv' ;;
  mp4) printf 'public.mpeg-4' ;;
  m4v) printf 'com.apple.m4v-video' ;;
  mov) printf 'com.apple.quicktime-movie' ;;
  3gp) printf 'public.3gpp' ;;
  avi) printf 'public.avi' ;;
  enex) printf 'com.evernote.enex' ;;
  onex) printf 'com.microsoft.onenote.onex' ;;
  zip) printf 'public.zip-archive' ;;
  docus) printf 'eu.sytue.office.docus' ;;
  calcus) printf 'eu.sytue.office.calcus' ;;
  diapos) printf 'eu.sytue.office.diapos' ;;
  *)
    echo "::error::no sé el UTI de .$1: añádelo a uti_de en empaquetar.sh" >&2
    return 1
    ;;
  esac
}

extensiones_de() { # <dir de la app> -> extensiones separadas por espacios
  local ds d e todas=" "
  if ! conjunto_activo "$1"; then
    sed -n 's/^[[:space:]]*extensiones[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$1/FyneApp.toml" | head -1 | tr ',' ' '
    return 0
  fi
  # Sytue One: las suyas y las de sus secciones (Docus, Calcus, Diapos, CertiPDF), sin repetir.
  ds="$(con_secciones "$1")" || return 1
  while IFS= read -r d; do
    for e in $(sed -n 's/^[[:space:]]*extensiones[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$d/FyneApp.toml" | head -1 | tr ',' ' '); do
      case "$todas" in *" $e "*) ;; *) todas="$todas$e " ;; esac
    done
  done <<<"$ds"
  todas="${todas# }"
  printf '%s\n' "${todas% }"
}

# UN SEGUNDO ESQUEMA (o más) por app: `[Development] esquemas_extra = "mailto"`. Mail de
# Sytue Office se ofrece así como programa de correo. Cada sistema lo apunta como
# CANDIDATO, nunca se lo quita a quien lo tenga: Linux en el `MimeType` del .desktop,
# Android en el intent-filter, macOS e iOS en CFBundleURLSchemes y Windows en
# `Capabilities\URLAssociations` (la persona lo elige en «Aplicaciones predeterminadas»;
# no se escribe `Classes\mailto`, que se lo quitaría a su programa de correo). La app lo
# lee en `Custom["esquemas_extra"]` (`--metadata`) y la cáscara lo entrega a
# `l.AlAbrirEnlace`. Un nombre que no sea un esquema (RFC 3986), el propio o uno de la
# suite FALLA el empaquetado.
esquemas_extra_de() { # <dir de la app> -> esquemas separados por espacios
  local e propio crudo lista=()
  propio="$(metadato "$1" esquema)"
  crudo="$(sed -n 's/^[[:space:]]*esquemas_extra[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$1/FyneApp.toml" | head -1)"
  [ -z "$crudo" ] || IFS=, read -ra lista <<<"$crudo"
  # `${lista[@]+…}`: sin esquemas extra (todas menos Mail) la lista está vacía, y el bash
  # 3.2 del Mac, con `set -u`, da «lista[@]: unbound variable» y para el empaquetado.
  for e in ${lista[@]+"${lista[@]}"}; do
    if ! [[ "$e" =~ ^[a-z][a-z0-9+.-]*$ ]] || [ "$e" = "$propio" ] || [[ "$e" == sytue* ]] ||
      [ "$e" = http ] || [ "$e" = https ] || [ "$e" = file ]; then
      echo "::error::$1: «$e» no vale como esquema extra (minúsculas, ni el propio, ni de la suite, ni web)" >&2
      return 1
    fi
    printf '%s ' "$e"
  done
}

# Sytue One registra además los esquemas de sus secciones, `sytue-docs`, `sytue-notes`… y sus
# `esquemas_extra`: los enlaces que las demás apps (y los widgets, y los avisos) mandan a un
# producto que en las tiendas de Apple ya no es una app suelta llegan a ella.
plist_esquemas() { # <dir de la app> -> órdenes de PlistBuddy de CFBundleURLTypes
  local appid esquema extra e i=1 ds d propio
  appid="$(metadato "$1" ID)"
  esquema="$(metadato "$1" esquema)"
  extra="$(esquemas_extra_de "$1")" || return 1
  ds="$(con_secciones "$1")" || return 1
  while IFS= read -r d; do
    [ "$d" != "$1" ] || continue
    propio="$(metadato "$d" esquema)"
    [[ "$propio" =~ ^sytue-[a-z]+$ ]] || {
      echo "::error::$d: una sección necesita su esquema sytue-<producto>" >&2
      return 1
    }
    extra="$extra$propio $(esquemas_extra_de "$d")" || return 1
  done <<<"$ds"
  printf '%s\n' "Add :CFBundleURLTypes array" "Add :CFBundleURLTypes:0 dict" \
    "Add :CFBundleURLTypes:0:CFBundleURLName string $appid" \
    "Add :CFBundleURLTypes:0:CFBundleURLSchemes array" \
    "Add :CFBundleURLTypes:0:CFBundleURLSchemes:0 string $esquema"
  for e in $extra; do
    printf 'Add :CFBundleURLTypes:0:CFBundleURLSchemes:%d string %s\n' "$i" "$e"
    i=$((i + 1))
  done
}

android_esquemas_extra() { # <esquemas> -> líneas <data> del intent-filter VIEW
  local e
  for e in $1; do
    printf '\n\t\t\t<data android:scheme="%s" />' "$e"
  done
}

nsis_esquemas_extra() { # <esquemas> <appid> <nombre> <ejecutable>
  [ -n "$1" ] || return 0
  local progid="$2.enlace" e cap="Software\\Sytue\\$2\\Capabilities"
  printf '  ; ESQUEMAS DE MÁS (%s): candidata en «Aplicaciones predeterminadas», sin quitárselos a nadie.\n' "${1% }"
  printf '  WriteRegStr HKCU "Software\\Classes\\%s" "" "URL:%s"\n' "$progid" "$3"
  printf '  WriteRegStr HKCU "Software\\Classes\\%s" "URL Protocol" ""\n' "$progid"
  printf '  WriteRegStr HKCU "Software\\Classes\\%s\\DefaultIcon" "" "$INSTDIR\\%s.exe,0"\n' "$progid" "$4"
  printf '  WriteRegStr HKCU "Software\\Classes\\%s\\shell\\open\\command" "" %s\n' "$progid" "'\"\$INSTDIR\\$4.exe\" \"%1\"'"
  printf '  WriteRegStr HKCU "%s" "ApplicationName" "%s"\n' "$cap" "$3"
  printf '  WriteRegStr HKCU "%s" "ApplicationDescription" "%s"\n' "$cap" "$3"
  for e in $1; do
    printf '  WriteRegStr HKCU "%s\\URLAssociations" "%s" "%s"\n' "$cap" "$e" "$progid"
  done
  printf '  WriteRegStr HKCU "Software\\RegisteredApplications" "%s" "%s"\n' "$3" "$cap"
}

nsis_quitar_esquemas_extra() { # <esquemas> <appid> <nombre>
  [ -n "$1" ] || return 0
  printf '  DeleteRegKey HKCU "Software\\Classes\\%s.enlace"\n' "$2"
  printf '  DeleteRegValue HKCU "Software\\RegisteredApplications" "%s"\n' "$3"
  printf '  DeleteRegKey HKCU "Software\\Sytue\\%s"\n' "$2"
  printf '  DeleteRegKey /ifempty HKCU "Software\\Sytue"\n'
}

# --- LO QUE CADA APP PONE EN EL SISTEMA -----------------------------------------
#
# Además de abrirse y de sus tipos de documento: los servicios de macOS, «Enviar a» y las
# acciones de Windows, y las acciones y palabras clave del menú de Linux. Se llaman en el
# empaquetado de cada sistema con la app ya construida; las que siguen vacías no ponen nada.
# `empaquetar.sh integracion` las corre sueltas.

# Los servicios que la app declara en su FyneApp.toml (`servicios = "correo,adjuntar"`) y, en
# las tiendas de Apple, los de sus secciones: `<nombre> <clave del catálogo> <campo> <tipo>`,
# uno por línea. El nombre es el del método que lo atiende
# (apps/nucleo/sistema/escritorio/servicios_darwin.go).
servicios_de() { # <dir de la app>
  local ds d s valor
  ds="$(con_secciones "$1")" || return 1
  while IFS= read -r d; do
    valor="$(metadato "$d" servicios)"
    for s in ${valor//,/ }; do
      case "$s" in
      nota) echo "$s shell.os.serviceNote NSSendTypes public.utf8-plain-text" ;;
      correo) echo "$s shell.os.serviceMail NSSendTypes public.utf8-plain-text" ;;
      adjuntar) echo "$s shell.os.sendMail NSSendFileTypes public.data" ;;
      subir) echo "$s shell.os.uploadDrive NSSendFileTypes public.data" ;;
      *)
        echo "::error::$d: «$s» no es un servicio (nota, correo, adjuntar, subir)" >&2
        return 1
        ;;
      esac
    done
  done <<<"$ds"
}

# Los servicios de macOS (`NSServices`) en el Info.plist y sus nombres por idioma en
# <recursos>/<idioma>.lproj/ServicesMenu.strings. Se puede repetir sobre el mismo plist.
servicios_apple() { # <dir de la app> <Info.plist> <carpeta de recursos>
  local servicios titulos nombre s clave campo tipo o i=0
  local claves=()
  servicios="$(servicios_de "$1")" || return 1
  /usr/libexec/PlistBuddy -c "Delete :NSServices" "$2" >/dev/null 2>&1 || true
  rm -f "$3"/*.lproj/ServicesMenu.strings
  [ -n "$servicios" ] || return 0
  nombre="$(nombre_apple "$1")" || return 1
  while read -r s clave campo tipo; do claves+=("$clave"); done <<<"$servicios"
  # Los nombres en inglés, uno por línea y en el mismo orden.
  titulos="$(herramienta_go apple-guion cadenas-servicios "$RAIZ/apps/nucleo/i18n/locales" "$(ruta_absoluta "$3")" "${claves[@]}")" || return 1
  /usr/libexec/PlistBuddy -c "Add :NSServices array" "$2" || return 1
  while read -r s clave campo tipo; do
    for o in " dict" ":NSMessage string $s" ":NSPortName string $nombre" ":NSMenuItem dict" \
      ":NSMenuItem:default string $(sed -n "$((i + 1))p" <<<"$titulos")" ":$campo array" ":$campo:0 string $tipo"; do
      /usr/libexec/PlistBuddy -c "Add :NSServices:$i$o" "$2" || return 1
    done
    i=$((i + 1))
  done <<<"$servicios"
}

# Lo que el instalador y el desinstalador de Windows ponen y quitan, en líneas de NSIS por
# la salida. Todo en HKCU: el instalador es por usuario.
nsis_integracion() { # <dir de la app> <appid> <nombre> <ejecutable>
  printf '  ; EL ICONO DE LOS AVISOS: Windows no lo saca del ejecutable, lo quiere en un fichero.\n'
  printf '  File "/oname=%s.png" "%s"\n' "$4" "$(ruta_absoluta "$1/$(metadato "$1" Icon)")"
  printf '  WriteRegStr HKCU "Software\\Classes\\AppUserModelId\\%s" "IconUri" "$INSTDIR\\%s.png"\n' "$2" "$4"
  # «Enviar a» del Explorador: arranca la app con las rutas elegidas por argumentos.
  [ "$(metadato "$1" enviar_a)" != si ] ||
    printf '  CreateShortCut "$SENDTO\\%s.lnk" "$INSTDIR\\%s.exe"\n' "$3" "$4"
}

# El acceso de «Enviar a» se quita siempre, también si esta versión ya no lo pone. La clave
# del identificador la borra entera quien llama.
nsis_quitar_integracion() { # <dir de la app> <appid> <nombre> <ejecutable>
  printf '  Delete "$INSTDIR\\%s.png"\n' "$4"
  printf '  Delete "$SENDTO\\%s.lnk"\n' "$3"
}

# Bloque compartido de asociaciones de fichero, esquemas extra e integración en Windows
# (reutilizado por los bundles de escritorio y los instaladores de Microsoft Store / WinGet).
nsis_registro_app() { # <dir> <appid> <nombre> <ejecutable> <extensiones> <esquemas_extra>
  local dir="$1" appid="$2" nombre="$3" ejecutable="$4" extensiones="$5" esquemas_extra="$6"
  cat <<NSI
$(nsis_abrir_con "$extensiones" "$appid" "$nombre" "$ejecutable")
$(nsis_esquemas_extra "$esquemas_extra" "$appid" "$nombre" "$ejecutable")
$(nsis_integracion "$dir" "$appid" "$nombre" "$ejecutable")
NSI
}

nsis_quitar_registro_app() { # <dir> <appid> <nombre> <ejecutable> <extensiones> <esquemas_extra>
  local dir="$1" appid="$2" nombre="$3" ejecutable="$4" extensiones="$5" esquemas_extra="$6"
  cat <<NSI
$(nsis_quitar_abrir_con "$extensiones" "$appid" "$nombre")
$(nsis_quitar_esquemas_extra "$esquemas_extra" "$appid" "$nombre")
$(nsis_quitar_integracion "$dir" "$appid" "$nombre" "$ejecutable")
NSI
}

# LINUX. Lo que la app añade a su entrada del menú, y en la carpeta share/ del bundle lo que
# `instalar_sh` copia (y quita con --quitar) además de applications/ y pixmaps/.

# Las palabras por las que se busca la app además de por su nombre, en inglés y en español.
# En los demás idiomas van las de su descripción (`app.<producto>.description`).
palabras_menu() { # <producto del esquema> <en|es>
  case "$1.$2" in
  mail.en) echo "email;e-mail;mail;message;inbox;" ;;
  mail.es) echo "correo;email;e-mail;mensaje;" ;;
  calendar.en) echo "calendar;event;appointment;meeting;agenda;" ;;
  calendar.es) echo "calendario;evento;cita;reunión;agenda;" ;;
  contacts.en) echo "contacts;people;address book;phone;" ;;
  contacts.es) echo "contactos;personas;agenda;teléfono;" ;;
  notes.en) echo "notes;notebook;memo;notepad;" ;;
  notes.es) echo "notas;cuaderno;apuntes;bloc;" ;;
  docs.en) echo "document;word processor;text;writer;docx;odt;" ;;
  docs.es) echo "documento;procesador de textos;texto;carta;docx;odt;" ;;
  sheets.en) echo "spreadsheet;calc;table;xlsx;ods;csv;" ;;
  sheets.es) echo "hoja de cálculo;cálculo;tabla;xlsx;ods;csv;" ;;
  slides.en) echo "presentation;slideshow;slides;pptx;odp;" ;;
  slides.es) echo "presentación;diapositivas;transparencias;pptx;odp;" ;;
  pdf.en) echo "pdf;reader;annotate;sign;signature;" ;;
  pdf.es) echo "pdf;lector;anotar;firmar;firma;" ;;
  drive.en) echo "files;cloud;storage;sync;folder;" ;;
  drive.es) echo "archivos;nube;almacenamiento;sincronizar;carpeta;" ;;
  photos.en) echo "photos;pictures;images;gallery;album;" ;;
  photos.es) echo "fotos;imágenes;galería;álbum;" ;;
  cast.en) echo "video;live;streaming;movie;" ;;
  cast.es) echo "vídeo;directo;emisión;película;" ;;
  rooms.en) echo "chat;messages;call;video call;meeting;channel;" ;;
  rooms.es) echo "chat;mensajes;llamada;videollamada;reunión;canal;" ;;
  bases.en) echo "database;table;records;" ;;
  bases.es) echo "base de datos;tabla;registros;" ;;
  erp.en) echo "invoice;customer;accounting;business;" ;;
  erp.es) echo "factura;cliente;contabilidad;empresa;" ;;
  one.en) echo "launcher;search;apps;suite;" ;;
  one.es) echo "lanzador;buscar;aplicaciones;suite;" ;;
  esac
}

# Un texto del catálogo en todos sus idiomas, uno por línea: `<idioma> <texto>`. Los catálogos
# llevan una clave por línea; el de la suite manda y, si no la tiene, el de la app.
textos_catalogo() { # <clave> <app>
  local carpeta textos=""
  for carpeta in "$RAIZ/apps/nucleo/i18n/locales" "$FYNE/catalogos/$2"; do
    [ -z "$textos" ] && [ -d "$carpeta" ] || continue
    textos="$(awk -v clave="  \"$1\": \"" '
      index($0, clave) == 1 {
        x = substr($0, length(clave) + 1)
        sub(/",?$/, "", x)
        n = split(FILENAME, r, "/")
        sub(/\.json$/, "", r[n])
        print r[n], x
      }' "$carpeta"/*.json)"
  done
  # Con una barra (una comilla, un \u) habría que deshacer el JSON y escapar el .desktop.
  if [ "$(grep -c . <<<"$textos")" != "$(find "$RAIZ/apps/nucleo/i18n/locales" -name '*.json' | grep -c .)" ] || [[ "$textos" == *\\* ]]; then
    echo "::error::«$1» falta en algún idioma o lleva un escape: no puede ir al menú de Linux" >&2
    return 1
  fi
  printf '%s\n' "$textos"
}

# Ese texto como clave de un .desktop: sin idioma el inglés, y cada idioma con el suyo.
nombres_desktop() { # <clave del .desktop> <clave del catálogo> <app> [coletilla]
  local textos
  textos="$(textos_catalogo "$2" "$3")" || return 1
  sed -n "s/^en \(.*\)/$1=\1${4:-}/p" <<<"$textos"
  sed "s/^\([a-z]*\) \(.*\)/$1[\1]=\2${4:-}/" <<<"$textos"
}

# Las acciones del icono de la app, `<clave del catálogo> <ruta del enlace>` por línea: las
# mismas que ponen el Dock y Windows, de su tabla (apps/fyne/ventana/accionesrapidas.go).
acciones_menu() { # <accionesSuite|accionesOffice> <producto>
  awk -v tabla="var $1 = " -v producto="\"$2\":" '
    index($0, tabla) == 1 { dentro = 1; next }
    /^}/ { dentro = 0 }
    dentro && $1 == producto {
      while (match($0, /[{]"[^"]*", "[^"]*"[}]/)) {
        x = substr($0, RSTART + 2, RLENGTH - 4)
        sub(/", "/, " ", x)
        print x
        $0 = substr($0, RSTART + RLENGTH)
      }
    }' "$FYNE/ventana/accionesrapidas.go"
}

# La búsqueda del Hub de Office en la de Plasma (KRunner) y en la de GNOME: dónde preguntarle.
# Contesta escritorio.ServirBusqueda, y la ruta es la de `rutaDeBusqueda` (buscador_linux.go).
buscador_linux() { # <identificador> <nombre> <carpeta share del bundle>
  local ruta textos
  ruta="/$(tr '.-' '/_' <<<"$1")/busqueda"
  textos="$(nombres_desktop Comment app.one.description hub)" || return 1
  mkdir -p "$3/krunner/dbusplugins" "$3/gnome-shell/search-providers"
  cat >"$3/krunner/dbusplugins/$1.desktop" <<D
[Desktop Entry]
Type=Service
X-KDE-ServiceTypes=Plasma/Runner
Name=$2
$textos
Icon=$1
X-KDE-PluginInfo-Name=$1
X-KDE-PluginInfo-Version=1.0
X-KDE-PluginInfo-License=Apache-2.0
X-KDE-PluginInfo-EnabledByDefault=true
X-Plasma-API=DBus
X-Plasma-DBusRunner-Service=$1
X-Plasma-DBusRunner-Path=$ruta
X-Plasma-Request-Actions-Once=true
X-Plasma-Runner-Min-Letter-Count=2
X-Plasma-Runner-Unique-Results=true
D
  cat >"$3/gnome-shell/search-providers/$1.ini" <<D
[Shell Search Provider]
DesktopId=$1.desktop
BusName=$1
ObjectPath=$ruta
Version=2
D
}

# El .desktop que deja `fyne package` ya trae Exec, MimeType y StartupWMClass, y se llama
# como el identificador, que es el `app_id` de Wayland y el WM_CLASS que pone la app en X11.
desktop_integracion() { # <dir de la app> <.desktop> <carpeta share del bundle>
  local app esquema producto tabla=accionesSuite coletilla="" ejecutable id textos acciones clave ruta
  local nombres="" grupos="" palabras="" icono
  app="$(basename "$1")"
  esquema="$(metadato "$1" esquema)"
  producto="${esquema#*-}"
  id="$(metadato "$1" ID)"
  ejecutable="$(sed -n 's/^Exec=\([^ ]*\).*/\1/p' "$2" | head -1)"
  # Con las dos ediciones instaladas, sus entradas del gestor de ficheros se distinguen.
  case "$esquema" in sytueoffice-*) tabla=accionesOffice coletilla=" (Office)" ;; esac

  if [ -n "$(palabras_menu "$producto" en)" ]; then
    textos="$(textos_catalogo "app.$producto.description" "$app")" || return 1
    palabras="Keywords=$(palabras_menu "$producto" en)
Keywords[es]=$(palabras_menu "$producto" es)
$(sed -n -e '/^e[ns] /d' -e 's/, /;/g' -e 's/^\([a-z]*\) \(.*\)/Keywords[\1]=\2;/p' <<<"$textos")"
  fi
  # El lanzador puede mostrar la acción fuera del menú de la aplicación.
  # Hereda su icono, incluida la ruta que fijan los distintos empaquetados.
  icono="$(sed -n 's/^Icon=//p' "$2" | head -1)"
  acciones="$(acciones_menu "$tabla" "$producto")"
  while read -r clave ruta; do
    [ -n "$clave" ] || continue
    nombres="$nombres${clave##*.};"
    textos="$(nombres_desktop Name "$clave" "$app")" || return 1
    # Entre comillas: en Exec, «?» y «&» son caracteres reservados.
    grupos="$grupos
[Desktop Action ${clave##*.}]
$textos
Icon=${icono:-$id}
Exec=$ejecutable \"$esquema:$ruta\"
"
  done <<<"$acciones"
  # Todo lo de [Desktop Entry] va detrás de su cabecera; los grupos, al final.
  # Por el entorno y no con -v: el awk de macOS no admite ahí un salto de línea.
  PALABRAS="$palabras" NOMBRES="$nombres" awk '
    BEGIN { palabras = ENVIRON["PALABRAS"]; nombres = ENVIRON["NOMBRES"] }
    /^Keywords(\[|=)/ && palabras != "" { next }
    /^(Actions|X-GNOME-UsesNotifications)=/ { next }
    { print }
    $0 == "[Desktop Entry]" {
      if (palabras != "") print palabras
      if (nombres != "") print "Actions=" nombres
      print "X-GNOME-UsesNotifications=true"
    }' "$2" >"$2.nuevo" && mv "$2.nuevo" "$2" || return 1
  printf '%s' "$grupos" >>"$2"

  # EL BOTÓN DERECHO DEL GESTOR DE FICHEROS. El menú de servicio de Dolphin; para Archivos de
  # GNOME, `instalar_sh` hace de él un guion.
  clave=""
  case "$esquema" in
  sytue-mail | sytueoffice-mail) clave=shell.os.sendMail ;;
  sytue-drive) clave=shell.os.uploadDrive ;;
  sytueoffice-one) buscador_linux "$id" "$(sed -n 's/^Name=//p' "$2" | head -1)" "$3" || return 1 ;;
  esac
  [ -n "$clave" ] || return 0
  textos="$(nombres_desktop Name "$clave" "$app" "$coletilla")" || return 1
  mkdir -p "$3/kio/servicemenus"
  # `application/octet-stream` es cualquier fichero, y ninguna carpeta (KIO,
  # kfileitemactions.cpp). KDE solo ejecuta los de la carpeta de la persona si son ejecutables.
  cat >"$3/kio/servicemenus/$id.desktop" <<D
[Desktop Entry]
Type=Service
MimeType=application/octet-stream;
Actions=$ejecutable;

[Desktop Action $ejecutable]
$textos
Icon=$id
Exec=$ejecutable %F
D
  chmod 0755 "$3/kio/servicemenus/$id.desktop"
}

tipos_de() { # <dir de la app> -> un tipo MIME por línea
  local ext
  for ext in $(extensiones_de "$1"); do
    tipo_mime "$ext" || return 1
    printf '\n'
  done
}

# EN macOS, LOS TIPOS DE DOCUMENTO del Info.plist: sin `CFBundleDocumentTypes` el Finder
# no ofrece la app en «Abrir con» ni deja ponerla por defecto. `LSHandlerRank Owner` es
# la que se dice dueña del formato; la primera vez que arranca, la app se pone además por
# defecto (`escritorio.Predeterminada`). El documento llega por el Apple Event
# `kAEOpenDocuments`, que atiende el fork de Fyne. Una orden de PlistBuddy por línea.
plist_documentos() { # <dir de la app>
  local ext uti mime rol rango i=0 j=0 k=0 vistos=" " exts="" e idx
  local todas
  todas="$(extensiones_de "$1")"
  for ext in $todas; do
    uti="$(uti_de "$ext")" || return 1
    mime="$(tipo_mime "$ext")" || return 1
    case "$vistos" in *" $uti "*) continue ;; esac
    vistos="$vistos$uti "
    # Los de iWork se abren convertidos y nunca se guardan en su formato: la app los LEE
    # y no se queda con ellos en un Mac que tenga Pages, Numbers o Keynote. Los libros con
    # macros, igual: se abren sin ellas y como copia aparte.
    case "$ext" in
    pages | numbers | key | xlsm) rol=Viewer rango=Alternate ;;
    *) rol=Editor rango=Owner ;;
    esac
    [ "$i" -gt 0 ] || printf 'Add :CFBundleDocumentTypes array\n'
    printf 'Add :CFBundleDocumentTypes:%d dict\n' "$i"
    printf 'Add :CFBundleDocumentTypes:%d:CFBundleTypeName string %s\n' "$i" "$(printf '%s' "$ext" | tr '[:lower:]' '[:upper:]')"
    printf 'Add :CFBundleDocumentTypes:%d:CFBundleTypeRole string %s\n' "$i" "$rol"
    printf 'Add :CFBundleDocumentTypes:%d:LSHandlerRank string %s\n' "$i" "$rango"
    printf 'Add :CFBundleDocumentTypes:%d:LSItemContentTypes array\n' "$i"
    printf 'Add :CFBundleDocumentTypes:%d:LSItemContentTypes:0 string %s\n' "$i" "$uti"
    i=$((i + 1))
    # Los UTI propios del sistema (public.*, com.apple.*, com.adobe.pdf, com.compuserve.gif)
    # ya están definidos por macOS/iOS y no se redeclaran como importados.
    case "$uti" in
    public.* | com.apple.* | com.adobe.pdf | com.compuserve.gif) continue ;;
    esac
    # Todas las extensiones de esta app que comparten este mismo UTI (p. ej. md + markdown).
    exts=""
    for e in $todas; do
      [ "$(uti_de "$e")" = "$uti" ] && exts="$exts $e"
    done
    case "$uti" in
    eu.sytue.office.*)
      [ "$k" -gt 0 ] || printf 'Add :UTExportedTypeDeclarations array\n'
      printf 'Add :UTExportedTypeDeclarations:%d dict\n' "$k"
      printf 'Add :UTExportedTypeDeclarations:%d:UTTypeIdentifier string %s\n' "$k" "$uti"
      printf 'Add :UTExportedTypeDeclarations:%d:UTTypeConformsTo array\n' "$k"
      printf 'Add :UTExportedTypeDeclarations:%d:UTTypeConformsTo:0 string public.zip-archive\n' "$k"
      printf 'Add :UTExportedTypeDeclarations:%d:UTTypeConformsTo:1 string public.composite-content\n' "$k"
      printf 'Add :UTExportedTypeDeclarations:%d:UTTypeTagSpecification dict\n' "$k"
      printf 'Add :UTExportedTypeDeclarations:%d:UTTypeTagSpecification:public.filename-extension array\n' "$k"
      idx=0
      for e in $exts; do
        printf 'Add :UTExportedTypeDeclarations:%d:UTTypeTagSpecification:public.filename-extension:%d string %s\n' "$k" "$idx" "$e"
        idx=$((idx + 1))
      done
      printf 'Add :UTExportedTypeDeclarations:%d:UTTypeTagSpecification:public.mime-type string %s\n' "$k" "$mime"
      k=$((k + 1))
      ;;
    *)
      [ "$j" -gt 0 ] || printf 'Add :UTImportedTypeDeclarations array\n'
      printf 'Add :UTImportedTypeDeclarations:%d dict\n' "$j"
      printf 'Add :UTImportedTypeDeclarations:%d:UTTypeIdentifier string %s\n' "$j" "$uti"
      printf 'Add :UTImportedTypeDeclarations:%d:UTTypeConformsTo array\n' "$j"
      printf 'Add :UTImportedTypeDeclarations:%d:UTTypeConformsTo:0 string public.data\n' "$j"
      printf 'Add :UTImportedTypeDeclarations:%d:UTTypeConformsTo:1 string public.composite-content\n' "$j"
      printf 'Add :UTImportedTypeDeclarations:%d:UTTypeTagSpecification dict\n' "$j"
      printf 'Add :UTImportedTypeDeclarations:%d:UTTypeTagSpecification:public.filename-extension array\n' "$j"
      idx=0
      for e in $exts; do
        printf 'Add :UTImportedTypeDeclarations:%d:UTTypeTagSpecification:public.filename-extension:%d string %s\n' "$j" "$idx" "$e"
        idx=$((idx + 1))
      done
      printf 'Add :UTImportedTypeDeclarations:%d:UTTypeTagSpecification:public.mime-type string %s\n' "$j" "$mime"
      j=$((j + 1))
      ;;
    esac
  done
}

# EN iOS, EL REFRESCO DEL WIDGET EN SEGUNDO PLANO (BGAppRefreshTask; enmienda del ADR 0078):
# `fetch` en UIBackgroundModes y el identificador de la tarea, `<App ID>.refresco`. Solo
# con su interruptor (`refresco_apple_activo`, que exige también el de los widgets) y en
# las apps con widget: sin lector, la app no tiene nada que refrescar. El fork de Fyne registra el PRIMERO de
# BGTaskSchedulerPermittedIdentifiers (parche 0016) y la suite pide uno cada 15 min
# (`sesion.CadaRefrescoEnFondo`). No es un derecho: no pide capacidad ni perfiles nuevos.
# Una orden de PlistBuddy por línea; nada si no toca.
#
# UIBackgroundModes se escribe SOLO aquí: plist_apple borra el array ENTERO antes de
# llamar a esto (para que apagar el interruptor lo quite de un plist incremental), así
# que un modo puesto en otro sitio —la plantilla, otra función— desaparecería en silencio.
# Un modo nuevo se añade a `modos`, como el `remote-notification` del despertar por aviso
# silencioso (despertar_apple_activo). empaquetar-test.sh falla si la clave sale escrita en
# otro sitio.
plist_refresco() { # <dir de la app>
  local appid i modos=()
  [ -n "$(metadato "$1" widget_acciones)" ] || return 0
  ! refresco_apple_activo || modos+=(fetch)
  # El despertar por el aviso silencioso del Hub (despertar_apple_activo, parche 0017).
  ! despertar_apple_activo || modos+=(remote-notification)
  [ "${#modos[@]}" -gt 0 ] || return 0
  appid="$(metadato "$1" ID)"
  [ -n "$appid" ] || {
    echo "::error::$1: FyneApp.toml sin ID" >&2
    return 1
  }
  for i in "${!modos[@]}"; do
    [ "$i" -gt 0 ] || echo 'Add :UIBackgroundModes array'
    echo "Add :UIBackgroundModes:$i string ${modos[$i]}"
  done
  [ "${modos[0]}" != fetch ] ||
    printf '%s\n' 'Add :BGTaskSchedulerPermittedIdentifiers array' \
      "Add :BGTaskSchedulerPermittedIdentifiers:0 string $appid.refresco"
}

# En Windows «Abrir con» es el registro: un ProgID de la app y su nombre en
# `OpenWithProgids` de cada extensión. Y para poder ser la PREDETERMINADA, sus
# `Capabilities\FileAssociations` y su fila en `RegisteredApplications`: es lo que la
# pone en Configuración › Aplicaciones › Aplicaciones predeterminadas. Windows 10 y 11 no
# dejan que un programa se ponga por defecto solo (el hash de UserChoice lo impide a
# propósito), así que la primera vez que arranca la app abre SU página de esa pantalla
# (`escritorio.Predeterminada`) y el usuario pulsa «Establecer predeterminada».
nsis_abrir_con() { # <extensiones> <appid> <nombre> <ejecutable>
  [ -n "$1" ] || return 0
  local progid="$2.documento" ext orden="'\"\$INSTDIR\\$4.exe\" \"%1\"'"
  printf '  ; «ABRIR CON»: la app se ofrece para %s.\n' "$1"
  printf '  WriteRegStr HKCU "Software\\Classes\\%s" "" "%s"\n' "$progid" "$3"
  printf '  WriteRegStr HKCU "Software\\Classes\\%s\\DefaultIcon" "" "$INSTDIR\\%s.exe,0"\n' "$progid" "$4"
  printf '  WriteRegStr HKCU "Software\\Classes\\%s\\shell\\open\\command" "" %s\n' "$progid" "$orden"
  local cap="Software\\Sytue\\$2\\Capabilities"
  printf '  WriteRegStr HKCU "%s" "ApplicationName" "%s"\n' "$cap" "$3"
  printf '  WriteRegStr HKCU "%s" "ApplicationDescription" "%s"\n' "$cap" "$3"
  for ext in $1; do
    printf '  WriteRegStr HKCU "Software\\Classes\\.%s\\OpenWithProgids" "%s" ""\n' "$ext" "$progid"
    printf '  WriteRegStr HKCU "%s\\FileAssociations" ".%s" "%s"\n' "$cap" "$ext" "$progid"
  done
  printf '  WriteRegStr HKCU "Software\\RegisteredApplications" "%s" "%s"\n' "$3" "$cap"
  # SHCNE_ASSOCCHANGED: sin él, el Explorador no se entera hasta reiniciar sesión.
  printf "  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'\n"
}

nsis_quitar_abrir_con() { # <extensiones> <appid> <nombre>
  [ -n "$1" ] || return 0
  local ext
  printf '  DeleteRegKey HKCU "Software\\Classes\\%s.documento"\n' "$2"
  printf '  DeleteRegValue HKCU "Software\\RegisteredApplications" "%s"\n' "$3"
  printf '  DeleteRegKey HKCU "Software\\Sytue\\%s"\n' "$2"
  printf '  DeleteRegKey /ifempty HKCU "Software\\Sytue"\n'
  for ext in $1; do
    printf '  DeleteRegValue HKCU "Software\\Classes\\.%s\\OpenWithProgids" "%s.documento"\n' "$ext" "$2"
  done
}

# OPENGL DE RESERVA EN WINDOWS (Mesa llvmpipe, que pinta con la CPU). Fyne necesita
# OpenGL 2.1 y un Windows sin controlador de la tarjeta —máquina virtual, escritorio
# remoto— solo tiene el 1.1 de «GDI Generic»: sin esto la app no abre (medido en Windows
# Server 2022). Va en `$INSTDIR\mesa` y NUNCA al lado de los .exe: ahí Windows lo
# cargaría antes que el del sistema y el controlador de la tarjeta no se usaría jamás.
# Lo carga solo la app que ve que el del sistema no llega (escritorio.RelanzarConReserva).
# Mismo apartar-y-poner que los .exe: una DLL en uso no se sobrescribe, pero se renombra.
MESA_FICHEROS="opengl32.dll libgallium_wgl.dll LICENCIAS.txt"
nsis_mesa() { # <carpeta con MESA_FICHEROS>
  local f
  printf '  ; OpenGL de reserva (Mesa llvmpipe): en su carpeta, nunca junto a los .exe.\n'
  printf '  SetOutPath "$INSTDIR\\mesa"\n'
  for f in $MESA_FICHEROS; do
    printf '  Delete "$INSTDIR\\mesa\\%s.viejo"\n' "$f"
    printf '  Rename "$INSTDIR\\mesa\\%s" "$INSTDIR\\mesa\\%s.viejo"\n' "$f" "$f"
    printf '  File "%s/%s"\n' "$1" "$f"
    printf '  Delete /REBOOTOK "$INSTDIR\\mesa\\%s.viejo"\n' "$f"
  done
  printf '  SetOutPath "$INSTDIR"\n'
}

nsis_quitar_mesa() {
  local f
  for f in $MESA_FICHEROS; do
    printf '  Delete "$INSTDIR\\mesa\\%s"\n' "$f"
    printf '  Delete "$INSTDIR\\mesa\\%s.viejo"\n' "$f"
  done
  printf '  RMDir "$INSTDIR\\mesa"\n'
}

# preparar_mesa deja en $ESCENARIO/mesa lo que instala nsis_mesa, bajado de la versión
# fijada en versions.env con su sha256 comprobado, y en $ESCENARIO/gl-diferido una
# libopengl32.a de CARGA DIFERIDA. go-gl y GLFW enlazan `-lopengl32`, y con la normal
# Windows carga el opengl32.dll del sistema al arrancar el proceso, antes de que la app
# pueda elegir: con la diferida se carga en la primera llamada, y el proceso relanzado
# con la reserva ya ha dicho de qué carpeta.
preparar_mesa() {
  local v sha f siete lib
  v="$(sed -n 's/^MESA_VERSION=//p' "$RAIZ/deploy/sytue-git/versions.env")"
  sha="$(sed -n 's/^MESA_MINGW_SHA256=//p' "$RAIZ/deploy/sytue-git/versions.env")"
  if [ -z "$v" ] || [ -z "$sha" ]; then
    echo "::error::versions.env no fija MESA_VERSION y MESA_MINGW_SHA256" >&2
    exit 1
  fi
  siete="$(command -v 7z || command -v 7za || command -v 7zz || true)"
  [ -n "$siete" ] || {
    echo "::error::falta 7z (paquete 7zip) para sacar el Mesa de reserva de Windows." >&2
    exit 1
  }
  f="mesa3d-$v-release-mingw.7z"
  bash "$RAIZ/deploy/sytue-git/bin/bajar-herramienta.sh" mesa3d "$v" "$f" "$sha" \
    "https://github.com/pal1000/mesa-dist-win/releases/download/$v/$f" "$ESCENARIO/$f" >&2
  "$siete" e -y -o"$ESCENARIO/mesa" "$ESCENARIO/$f" x64/opengl32.dll x64/libgallium_wgl.dll >/dev/null
  cat "$AQUI/mesa-licencias.txt" /usr/share/common-licenses/Apache-2.0 >"$ESCENARIO/mesa/LICENCIAS.txt"
  [ -z "$FIRMAR_WIN" ] || bash "$FIRMAR_WIN" firmar "$ESCENARIO"/mesa/*.dll
  lib="$("$CC_DESTINO" -print-file-name=libopengl32.a)"
  mkdir -p "$ESCENARIO/gl-diferido"
  {
    echo "LIBRARY opengl32.dll"
    echo EXPORTS
    x86_64-w64-mingw32-nm -g --defined-only "$lib" | awk '$2 == "I" { s = $3; sub(/^__imp_/, "", s); print s }' | sort -u
  } >"$ESCENARIO/gl-diferido/opengl32.def"
  x86_64-w64-mingw32-dlltool --input-def "$ESCENARIO/gl-diferido/opengl32.def" --dllname opengl32.dll \
    --output-delaylib "$ESCENARIO/gl-diferido/libopengl32.a"
  echo "· Mesa $v de reserva: $(du -ch "$ESCENARIO"/mesa/*.dll | tail -1 | cut -f1) sin comprimir" >&2
}

# opengl32_diferida falla si <exe> importa opengl32.dll al arrancar: con esa importación
# el Mesa de reserva no se puede cargar nunca, y la app sin controlador no abriría.
opengl32_diferida() { # <exe>
  local dll_importadas
  dll_importadas="$(x86_64-w64-mingw32-objdump -p "$1" | awk '/^The Import Tables/ { t = 1 } /^The Delay Import/ { t = 0 } t && /DLL Name:/ { print tolower($3) }')"
  if grep -qx opengl32.dll <<<"$dll_importadas"; then
    echo "::error::$1 carga opengl32.dll al arrancar: el Mesa de reserva no podría usarse (¿falta -L gl-diferido?)." >&2
    return 1
  fi
}

# «Abrir con» en Android: un VIEW por tipo MIME sobre `content://`, que es como
# llegan los ficheros desde Android 7 (un `file://` entre apps lanza
# FileUriExposedException). El Intent trae el permiso de lectura de ESE fichero,
# así que no hace falta pedir ninguno de almacenamiento, y el guardián de permisos
# de más abajo lo sigue exigiendo.
# firmar_ipa vuelve a firmar el .app de un IPA ya editado y lo empaqueta en su sitio.
# Los derechos son los que ya traía (los de su perfil de aprovisionamiento) más, en las
# apps dueñas de un host (`enlaces`), `com.apple.developer.associated-domains` con
# `applinks:<host>`: sin él iOS no pide el apple-app-site-association y el enlace de una
# reunión abre Safari. El perfil tiene que traer esa capacidad (Apple Developer >
# Identifiers > Associated Domains): si no, iOS rechaza instalar la app, así que se
# comprueba AQUÍ y no en el teléfono. La identidad es SYTUE_IOS_IDENTIDAD, la misma
# que firmó (`Apple Distribution: …`).
firmar_ipa() { # <dir del ipa abierto> <.app> <ipa de salida> <app id> <host o vacío> <fuentes>
  local dir="$1" app="$2" ipa host="$5" ent perfil perfil_ruta sesion equipo
  ipa="$(cd "$(dirname "$3")" && pwd)/$(basename "$3")"
  ent="$dir/derechos.plist"
  if [ ! -f "$app/embedded.mobileprovision" ]; then
    perfil_ruta="$(bash "$AQUI/apple-firma.sh" perfil-ruta "$4" ios)" || exit 1
    install -m 0644 "$perfil_ruta" "$app/embedded.mobileprovision"
  fi
  if ! codesign -d --entitlements :- "$app" >"$ent" 2>/dev/null || [ ! -s "$ent" ]; then
    perfil="$dir/perfil.plist"
    herramienta_go apple-perfil decodificar "$(ruta_absoluta "$app/embedded.mobileprovision")" ios >"$perfil" 2>/dev/null || {
      echo "::error::$ipa no trae un embedded.mobileprovision legible." >&2
      exit 1
    }
    # Los derechos del perfil (App ID y equipo), sin depuración, y beta-reports-active si
    # el perfil lo da; error si el perfil es de otra app.
    herramienta_go apple-guion derechos-base "$(ruta_absoluta "$perfil")" "$(ruta_absoluta "$ent")" "$4" || exit 1
  fi
  # La sesión compartida (el Keychain de la suite) desde que existe grupo_apple.go; un tag
  # anterior se firma con lo que trae. El App Group y su comprobación contra el perfil,
  # solo con el interruptor de los widgets encendido (widgets_apple_activos).
  if [ "${ARBOL:-cmd}" = cmd-local ]; then
    # Sytue Office: su App Group en vez de la sesión de la suite (derechos_office).
    grupos_sesion_apple || return 1
    equipo="${GRUPO_LLAVERO_SUITE%%.*}"
    sesion="$dir/sesion.plist"
    derechos_office "$6" "$equipo" >"$sesion" || return 1
    bash "$AQUI/apple-firma.sh" verificar-perfil-grupo "$app/embedded.mobileprovision" "$4" ios "$(grupo_office_apple)" "" "" "$sesion" || return 1
    herramienta_go apple-guion fusionar-derechos "$(ruta_absoluta "$ent")" "$(ruta_absoluta "$sesion")" || return 1
    rm -f "$sesion"
  elif [ -f "$RAIZ/apps/nucleo/ajustes/grupo_apple.go" ]; then
    grupos_sesion_apple || return 1
    equipo="${GRUPO_LLAVERO_SUITE%%.*}"
    sesion="$dir/sesion.plist"
    derechos_sesion "$6" "$equipo" ios >"$sesion" || return 1
    if [ "$(basename "$6")" != demo ]; then
      local grupo_perfil="$GRUPO_CONTENEDOR_SUITE"
      bash "$AQUI/apple-firma.sh" verificar-perfil-grupo "$app/embedded.mobileprovision" "$4" ios "$grupo_perfil" "" "$GRUPO_LLAVERO_SUITE" "$sesion" || return 1
    fi
    herramienta_go apple-guion fusionar-derechos "$(ruta_absoluta "$ent")" "$(ruta_absoluta "$sesion")" || return 1
    rm -f "$sesion"
  fi
  if [ -n "$host" ]; then
    if [ -z "${perfil:-}" ] || [ ! -s "${perfil:-}" ]; then
      perfil="$dir/perfil.plist"
      herramienta_go apple-perfil decodificar "$(ruta_absoluta "$app/embedded.mobileprovision")" ios >"$perfil" 2>/dev/null || {
        echo "::error::$ipa no trae un embedded.mobileprovision legible." >&2
        exit 1
      }
    fi
    herramienta_go apple-guion dominios-asociados "$(ruta_absoluta "$perfil")" "$(ruta_absoluta "$ent")" "$4" "$host" || exit 1
  fi
  # El ejecutable es el de `fyne package --target ios`, el camino oficial: ya no se
  # recompila (fyne.io/tools 1.7.4 no admite `fyne build` para iOS). Se comprueba.
  verificar_ios_paquete "$app" || return 1
  # La CLI escribe Info.plist con 0600 en su temporal; instalado pertenece a root
  # y Apple exige lectura pública (90255).
  chmod -R u+rwX,go+rX "$app"
  incorporar_widgets_apple "$app" "$6" ios "${SYTUE_IOS_IDENTIDAD:?}" || return 1
  [ "${ARBOL:-cmd}" != cmd-local ] || incorporar_ia_apple "$app" "${SYTUE_IOS_IDENTIDAD:?}" || return 1
  ! command -v xattr >/dev/null 2>&1 || xattr -cr "$app"
  codesign -f -s "${SYTUE_IOS_IDENTIDAD:?para volver a firmar el IPA hace falta SYTUE_IOS_IDENTIDAD}" \
    --entitlements "$ent" "$app"
  rm -f "$ent" "${perfil:-}"
  # Lo que App Store Connect rechaza al subir, mirado aquí: la firma tiene que cuadrar
  # con lo que se acaba de editar y el perfil tiene que viajar dentro.
  codesign --verify --strict "$app" || {
    echo "::error::la firma de $ipa no verifica tras volver a firmar." >&2
    exit 1
  }
  [ -f "$app/embedded.mobileprovision" ] || {
    echo "::error::$ipa no lleva embedded.mobileprovision: App Store Connect lo rechazaría." >&2
    exit 1
  }
  verificar_permisos_apple "$app" || exit 1
  chmod 0755 "$dir" "$dir/Payload"
  # Con mínimo iOS 15.0+ (Swift ABI estable en el sistema desde iOS 12.2),
  # swift-stdlib-tool crea SwiftSupport/iphoneos vacío; archivarlo en el IPA
  # provoca el rechazo ITMS-90430 («The file iphoneos doesn't have a signing ID»).
  if [ -d "$dir/SwiftSupport" ] && [ -z "$(find "$dir/SwiftSupport" -type f -name '*.dylib' -print -quit)" ]; then
    rm -rf "$dir/SwiftSupport"
  fi
  [ ! -d "$dir/SwiftSupport" ] || chmod -R u+rwX,go+rX "$dir/SwiftSupport"
  # SwiftSupport contiene las bibliotecas sin firmar que Apple necesita para
  # validar las extensiones Swift; Payload lleva sus copias firmadas.
  (
    cd "$dir"
    rm -f "$ipa"
    if [ -d SwiftSupport ]; then zip -qry "$ipa" Payload SwiftSupport; else zip -qry "$ipa" Payload; fi
  )
  rm -rf "$dir"
}

# firmar_tienda deja un .app listo para la Mac App Store: el perfil de Mac App Store de
# SU App ID embebido (`Contents/embedded.provisionprofile`), los derechos de sandbox de
# `derechos_tienda` con el equipo que dice el propio perfil, y la firma del certificado de
# distribución (`SYTUE_MAS_IDENTIDAD`). Y lo comprueba aquí: una app sin sandbox o con el
# perfil de otra la rechaza App Store Connect al subirla, cuarenta minutos después.
firmar_tienda() { # <.app> <dir de la app> <app id>
  local app="$1" dir="$2" appid="$3" perfil claro ent equipo firmados
  perfil="$(bash "$AQUI/apple-firma.sh" perfil-mac "$appid")" || exit 1
  echo "   perfil: $perfil"
  claro="$(mktemp)"
  ent="$(mktemp)"
  herramienta_go apple-perfil decodificar "$(ruta_absoluta "$perfil")" macappstore >"$claro" 2>/dev/null || {
    echo "::error::el perfil de $appid ($perfil) no se deja leer." >&2
    exit 1
  }
  equipo="$(/usr/libexec/PlistBuddy -c 'Print :TeamIdentifier:0' "$claro")"
  [ "$(/usr/libexec/PlistBuddy -c 'Print :Entitlements:com.apple.application-identifier' "$claro")" = "$equipo.$appid" ] || {
    echo "::error::el perfil $perfil no es el de $appid: firmaría con el App ID de otra app." >&2
    exit 1
  }
  derechos_tienda "$dir" "$equipo" >"$ent" || exit 1
  if [ "$(basename "$dir")" != demo ]; then
    grupos_sesion_apple "$equipo" || return 1
    local grupo_perfil="$GRUPO_CONTENEDOR_SUITE"
    bash "$AQUI/apple-firma.sh" verificar-perfil-grupo "$perfil" "$appid" macappstore "$grupo_perfil" "" "$GRUPO_LLAVERO_SUITE" "$ent" || return 1
  fi
  # El perfil del almacén privado es 0600. Dentro del instalador pertenece a
  # root y debe poder leerlo quien ejecuta la app (Apple rechaza 90255 si no).
  install -m 0644 "$perfil" "$app/Contents/embedded.provisionprofile"
  chmod -R u+rwX,go+rX "$app"
  incorporar_widgets_apple "$app" "$dir" macappstore "$SYTUE_MAS_IDENTIDAD" || return 1
  # Atributos extendidos fuera (un com.apple.FinderInfo hace fallar a codesign).
  xattr -cr "$app"
  codesign_sellado -f -s "$SYTUE_MAS_IDENTIDAD" --options runtime --timestamp --entitlements "$ent" "$app"
  rm -f "$claro" "$ent"
  codesign --verify --strict "$app" || {
    echo "::error::la firma de $app no verifica." >&2
    exit 1
  }
  verificar_permisos_apple "$app" || exit 1
  # Sin tubería hacia `grep -q` (ci-sin-azar-test.sh).
  firmados="$(codesign -d --entitlements - "$app" 2>/dev/null)"
  grep -q 'com.apple.security.app-sandbox' <<<"$firmados" || {
    echo "::error::$app firmado SIN App Sandbox: la Mac App Store lo rechaza." >&2
    exit 1
  }
}

# Cada fichero legible y cada directorio atravesable por todos (r y r-x), sin mirar ni
# seguir los enlaces simbólicos (tools/apple-guion permisos).
verificar_permisos_apple() { # <.app>: cada usuario debe poder verificar su firma
  herramienta_go apple-guion permisos "$(ruta_absoluta "$1")"
}

# El servicio en primer plano del Hub, o nada. SIN `android:foregroundServiceType`: el
# codificador de manifiestos de la CLI de Fyne (binres) lleva una tabla de atributos
# anterior a la API 29 y no lo conoce, como `autoVerify`. Lo añade `apk_a_aab` al
# binario (tools/android-binario servicio-en-primer-plano), y `verificar_aab` lo exige: con
# target 34 o más, `startForeground` sin él lanza MissingForegroundServiceTypeException.
# La propiedad es la justificación que Android pide a specialUse (y Play lee).
servicio_de_avisos() { # <si|""> -> <service> o nada
  [ -n "$1" ] || return 0
  printf '\n\t<service android:name="eu.sytue.nativo.Avisos"\n\t\tandroid:exported="false">\n'
  printf '\t\t<property android:name="android.app.PROPERTY_SPECIAL_USE_FGS_SUBTYPE"\n'
  printf '\t\t\tandroid:value="Keeps the Sytue Hub notification stream open so suite notifications arrive while the apps are closed, without Firebase" />\n'
  printf '\t</service>'
}

# Los avisos del sistema (clase AvisosSistema: ponerlos, sus botones y los programados), en
# todas. A la que programa recordatorios Android le avisa además al encender el teléfono y al
# actualizarla, que es cuando se pierden las alarmas.
receptor_avisos() { # <si|""> -> <receiver>
  printf '\n\t<receiver android:name="eu.sytue.nativo.AvisosSistema"\n\t\tandroid:exported="false"'
  if [ -z "$1" ]; then
    printf ' />'
    return 0
  fi
  printf '>\n\t\t<intent-filter>\n\t\t\t<action android:name="android.intent.action.BOOT_COMPLETED" />\n'
  printf '\t\t\t<action android:name="android.intent.action.MY_PACKAGE_REPLACED" />\n\t\t</intent-filter>\n\t</receiver>'
}

# La copia en segundo plano (TareaFondo): al encender el teléfono o al actualizar la app,
# Android descarta el disparador de MediaStore (no admite setPersisted); este receptor lo
# vuelve a armar sin tener que abrir Sytue Photos.
receptor_tarea_fondo() { # <si|""> -> <receiver> o nada
  [ -n "$1" ] || return 0
  printf '\n\t<receiver android:name="eu.sytue.nativo.TareaFondo$Reinicio"\n\t\tandroid:exported="false">\n'
  printf '\t\t<intent-filter>\n\t\t\t<action android:name="android.intent.action.BOOT_COMPLETED" />\n'
  printf '\t\t\t<action android:name="android.intent.action.MY_PACKAGE_REPLACED" />\n\t\t</intent-filter>\n\t</receiver>'
}

# Por donde el Hub pregunta si un recordatorio ya lo pone la app (clase AvisosPuestos), para
# que no suene dos veces, y por donde otra app le pide que los quite al salir de la cuenta.
# Exportado porque son otras apps: la clase las comprueba por su firma, al Hub solo le
# contesta sí o no a una clave que es un resumen, y a las demás, nada.
proveedor_avisos() { # <appid> <si|""> -> <provider> o nada
  [ -n "$2" ] || return 0
  printf '\n\t<provider android:name="eu.sytue.nativo.AvisosPuestos"\n\t\tandroid:authorities="%s.sytue.avisos"\n' "$1"
  printf '\t\tandroid:exported="true"\n\t\tandroid:grantUriPermissions="false" />'
}

# Drive en «Archivos» y en el selector de cualquier app (clase Documentos, que habla
# WebDAV con la credencial de `documentos.Asegurar`), o nada. `MANAGE_DOCUMENTS` no es un permiso que Drive PIDA: es el
# que Android exige a quien llame al proveedor, y solo lo tiene el propio sistema.
proveedor_documentos() { # <appid> <si|""> -> <provider> o nada
  [ -n "$2" ] || return 0
  printf '\n\t<provider android:name="eu.sytue.nativo.Documentos"\n\t\tandroid:authorities="%s.sytue.documentos"\n' "$1"
  printf '\t\tandroid:exported="true"\n\t\tandroid:grantUriPermissions="true"\n\t\tandroid:permission="android.permission.MANAGE_DOCUMENTS">\n'
  printf '\t\t<intent-filter>\n\t\t\t<action android:name="android.content.action.DOCUMENTS_PROVIDER" />\n\t\t</intent-filter>\n'
  printf '\t</provider>'
}

# Los ajustes de la edición en Sytue Office para Android (nucleo/local/espacio,
# compartir.go): cada app guarda su copia y al abrirse se trae lo más nuevo de las demás.
# El permiso es de FIRMA: Android solo lo concede a las apps firmadas con la misma clave
# que la que lo declara. Lo declaran las quince, y con otra clave la segunda no se instala
# (INSTALL_FAILED_DUPLICATE_PERMISSION): las quince van con la misma clave de firma de Play.
PERMISO_AJUSTES=eu.sytue.office.permission.AJUSTES

# El permiso, pedirlo, y las demás apps de la edición en `<queries>`: desde Android 11,
# PackageManager no enseña un paquete que no se declara, y sin verlas no se les pregunta.
ajustes_queries() { # <appid> -> <permission>, <uses-permission> y <queries>
  local t id
  printf '\t<permission android:name="%s"\n\t\tandroid:protectionLevel="signature" />\n' "$PERMISO_AJUSTES"
  printf '\t<uses-permission android:name="%s" />\n\t<queries>\n' "$PERMISO_AJUSTES"
  for t in "$FYNE/$ARBOL"/*/FyneApp.toml; do
    [ -f "$t" ] || continue
    id="$(metadato "$(dirname "$t")" ID)"
    [ -z "$id" ] || [ "$id" = "$1" ] || printf '\t\t<package android:name="%s" />\n' "$id"
  done
  printf '\t</queries>'
}

# El proveedor que sirve los ajustes de esta app (AjustesCompartidos.java). Exportado, para
# que lleguen las demás, y con el permiso, para que solo lleguen ellas: el sistema lo exige
# en `openFile`, pero NO en `call`, y por eso la clase mira además el paquete y la firma de
# quien llama. Sin `grantUriPermissions`: nadie recibe acceso por un URI.
ajustes_proveedor() { # <appid> -> <provider>
  printf '\t<provider android:name="eu.sytue.nativo.AjustesCompartidos"\n\t\tandroid:authorities="%s.sytue.ajustes"\n' "$1"
  printf '\t\tandroid:exported="true"\n\t\tandroid:grantUriPermissions="false"\n\t\tandroid:permission="%s" />' "$PERMISO_AJUSTES"
}

# Los permisos que el manifiesto PIDE: los `<uses-permission>` del volcado de aapt2, y no
# cualquier `android.permission.*` que aparezca —el proveedor de Drive EXIGE uno a quien
# lo llama (MANAGE_DOCUMENTS), y eso no es pedirlo—.
permisos_pedidos() { # volcado de `aapt2 dump xmltree` por la entrada -> «p1 p2 … »
  awk '/E: uses-permission/ {u=1; next} /E: / {u=0} u' | grep -o 'android\.permission\.[A-Z_]*' | sort -u | tr '\n' ' '
}

filtro_enlaces() { # <host> -> intent-filter de App Links o nada
  [ -n "$1" ] || return 0
  # Solo la raíz y la raíz con prefijo: es donde vive el enlace de una reunión. Todo
  # rooms.<dominio> se llevaría a la app páginas que no sabe abrir.
  # SIN `android:autoVerify`: el codificador de manifiestos de la CLI de Fyne (binres)
  # lleva una tabla de atributos anterior a la API 23 y muere con «failed to find table
  # ref by "attr/autoVerify"» (v3.6.25, build 6ab6e5eacd5b284e6a804327: las trece apps
  # salían y Rooms tumbaba el AAB de todas). Hoy no cambia nada: sin `assetlinks.json`
  # publicado no hay verificación que hacer (docs/operations.md, «App Links»). El día
  # que se publique, el atributo se añade después, en el binario (tools/android-binario).
  printf '\n\t\t<intent-filter>\n\t\t\t<action android:name="android.intent.action.VIEW" />\n'
  printf '\t\t\t<category android:name="android.intent.category.DEFAULT" />\n\t\t\t<category android:name="android.intent.category.BROWSABLE" />\n'
  printf '\t\t\t<data android:scheme="https" android:host="%s" android:path="/" />\n' "$1"
  printf '\t\t\t<data android:scheme="https" android:host="%s" android:path="/rooms/" />\n' "$1"
  printf '\t\t</intent-filter>'
}

filtro_documentos() { # <tipos, uno por línea> -> intent-filter o nada
  [ -n "$1" ] || return 0
  printf '\n\t\t<intent-filter>\n\t\t\t<action android:name="android.intent.action.VIEW" />\n'
  printf '\t\t\t<category android:name="android.intent.category.DEFAULT" />\n'
  printf '\t\t\t<data android:scheme="content" />\n'
  printf '%s\n' "$1" | while read -r t; do printf '\t\t\t<data android:mimeType="%s" />\n' "$t"; done
  printf '\t\t</intent-filter>'
}

# La declaración de cifrado (ITSAppUsesNonExemptEncryption: FALSE sin código o TRUE con
# el código aprobado) del Info.plist canónico al del artefacto, sin tocar nada más y en
# su formato y orden de claves (tools/apple-guion cifrado).
copiar_cifrado_apple() { # <Info.plist canónico> <Info.plist del artefacto>
  herramienta_go apple-guion cifrado "$(ruta_absoluta "$1")" "$(ruta_absoluta "$2")"
}

if [ "$plataforma" = cifrado-apple ]; then
  copiar_cifrado_apple "${1:?falta el Info.plist canónico}" "${2:?falta el Info.plist del artefacto}"
  exit $?
fi

if [ "$plataforma" = tipos ]; then
  # Una app por nombre o un directorio con su FyneApp.toml: lo segundo es para que el
  # test pueda ver el caso malo sin inventarse una app en `cmd/`.
  [ "$#" -eq 1 ] || {
    echo "uso: $0 tipos <app|directorio>" >&2
    exit 2
  }
  d="$1"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  [ -f "$d/FyneApp.toml" ] || {
    echo "::error::$1 no tiene FyneApp.toml" >&2
    exit 2
  }
  tipos_de "$d"
  exit $?
fi
if [ "$plataforma" = esquemas ]; then
  so="${1:?uso: $0 esquemas <linux|android|apple|windows> <app|directorio>}"
  d="${2:?uso: $0 esquemas <linux|android|apple|windows> <app|directorio>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$2"
  extra="$(esquemas_extra_de "$d")" || exit 1
  case "$so" in
  linux) for e in $extra; do printf 'x-scheme-handler/%s\n' "$e"; done ;;
  android) android_esquemas_extra "$extra" && printf '\n' ;;
  apple) plist_esquemas "$d" ;;
  windows)
    a="$(metadato "$d" ID)"
    nsis_esquemas_extra "$extra" "$a" "$(metadato "$d" Name)" "${PREFIJO}$(basename "$d")"
    nsis_quitar_esquemas_extra "$extra" "$a" "$(metadato "$d" Name)"
    ;;
  *) exit 2 ;;
  esac
  exit 0
fi
if [ "$plataforma" = integracion ]; then
  so="${1:?uso: $0 integracion <windows|linux|apple> <app|directorio> …}"
  d="${2:?uso: $0 integracion <windows|linux|apple> <app|directorio> …}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$2"
  case "$so" in
  windows)
    set -- "$d" "$(metadato "$d" ID)" "$(metadato "$d" Name)" "${PREFIJO}$(basename "$d")"
    nsis_integracion "$@" || exit 1
    nsis_quitar_integracion "$@" || exit 1
    ;;
  linux) desktop_integracion "$d" "${3:?falta el .desktop}" "${4:?falta la carpeta share}" || exit 1 ;;
  apple) servicios_apple "$d" "${3:?falta el Info.plist}" "${4:?falta la carpeta de recursos}" || exit 1 ;;
  *) exit 2 ;;
  esac
  exit 0
fi
if [ "$plataforma" = mesa-windows ]; then
  nsis_mesa "${1:?uso: $0 mesa-windows <carpeta>}"
  nsis_quitar_mesa
  exit 0
fi
if [ "$plataforma" = refresco-ios ]; then
  d="${1:?uso: $0 refresco-ios <app|directorio>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  plist_refresco "$d"
  exit $?
fi
# LOS PERMISOS QUE SE EXPLICAN en el Info.plist, `<clave del plist>=<clave del catálogo>`, uno
# por línea: Face ID (iOS), micrófono y cámara (las apps con `llamadas`) y la fototeca
# (`fototeca`: leerla para la copia de seguridad y guardar en ella lo que se baja; sin las
# dos claves, iOS y macOS matan la app al pedir el permiso, apps/nucleo/carrete). En Sytue
# One, lo que pida cualquiera de sus secciones.
usos_apple() { # <macos|ios|iossimulator> <dir de la app>
  local fototeca llamadas
  fototeca="$(alguna_declara "$2" fototeca)" || return 1
  llamadas="$(alguna_declara "$2" llamadas)" || return 1
  [ "$1" = macos ] || echo NSFaceIDUsageDescription=shell.lock.faceIdUsage
  [ "$llamadas" != "si" ] || printf '%s\n' NSMicrophoneUsageDescription=shell.call.microphoneUsage NSCameraUsageDescription=shell.call.cameraUsage
  [ "$fototeca" != "si" ] || printf '%s\n' NSPhotoLibraryUsageDescription=shell.photos.libraryUsage NSPhotoLibraryAddUsageDescription=shell.photos.libraryAddUsage
}

# `empaquetar.sh plist-tienda <app> <ios|macos>`: lo que plist_apple escribe en el Info.plist
# de esa app en las tiendas de Apple —el nombre, los esquemas, los tipos de documento, el
# refresco (iOS) y las claves de los permisos (`uso <clave>`)—, con las mismas funciones y sin
# un Mac: lo mira el test (y ahí se ve Sytue One con lo de sus secciones).
if [ "$plataforma" = plist-tienda ]; then
  d="$FYNE/$ARBOL/${1:?uso: $0 plist-tienda <app> <ios|macos>}"
  case "${2:-}" in ios | macos) ;; *)
    echo "uso: $0 plist-tienda <app> <ios|macos>" >&2
    exit 2
    ;;
  esac
  [ -f "$d/FyneApp.toml" ] || {
    echo "::error::apps/fyne/$ARBOL/$1 no existe o no tiene FyneApp.toml" >&2
    exit 1
  }
  no_contenida_apple "$1" || exit 1
  valor="$(nombre_apple "$d")" || exit 1
  printf 'nombre %s\n' "$valor"
  plist_esquemas "$d" || exit 1
  plist_documentos "$d" || exit 1
  [ "$2" = macos ] || plist_refresco "$d" || exit 1
  valor="$(usos_apple "$2" "$d")" || exit 1
  while IFS= read -r o; do [ -z "$o" ] || printf 'uso %s\n' "${o%%=*}"; done <<<"$valor"
  exit 0
fi

# Categoría de la Mac App Store para el Info.plist: debe coincidir con ficha.json
# (`BUSINESS` en Rooms, Cast y ERP; `PRODUCTIVITY` en el resto) para evitar avisos al subir.
categoria_macos() { # <dir de la app>
  case "$(basename "$1")" in
  rooms | cast | erp) printf '%s\n' "public.app-category.business" ;;
  *) printf '%s\n' "public.app-category.productivity" ;;
  esac
}
if [ "$plataforma" = categoria-macos ]; then
  d="${1:?uso: $0 categoria-macos <app|directorio>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  [ -f "$d/FyneApp.toml" ] || {
    echo "::error::$1 no es una app de apps/fyne/$ARBOL con FyneApp.toml" >&2
    exit 1
  }
  categoria_macos "$d"
  exit 0
fi

if [ "$plataforma" = documentos-mac ] || [ "$plataforma" = registro-windows ]; then
  d="${1:?uso: $0 $plataforma <app|directorio>}"
  [ -d "$d" ] || d="$FYNE/$ARBOL/$1"
  if [ "$plataforma" = documentos-mac ]; then
    plist_documentos "$d"
    exit $?
  fi
  e="$(extensiones_de "$d")"
  a="$(metadato "$d" ID)"
  nsis_abrir_con "$e" "$a" "$(metadato "$d" Name)" "${PREFIJO}$(basename "$d")"
  nsis_quitar_abrir_con "$e" "$a" "$(metadato "$d" Name)"
  exit 0
fi

command -v go >/dev/null 2>&1 || {
  echo "::error::falta Go" >&2
  exit 1
}

bash "$AQUI/preparar-livekit.sh"
# Los zip que embebe la etiqueta `comprimido`: menos de dos segundos, y siempre de este árbol.
herramienta_go comprimir-embebidos

# --- El módulo privado, comprobado ANTES de compilar --------------------------
# `apps/fyne/go.mod` reemplaza `go-text/typesetting` por un fork PRIVADO en
# github.com/thinkddr (ADR 0049): el parche que quita el `ceil` del conformador. Es privado a
# propósito —publicarlo mandaría la ruta al proxy y al registro de sumas
# públicos, que es la fuga que `compliance/supply-chain/README.md` §A da por
# cerrada—, así que sin `GOPRIVATE` el `go build` de más abajo se va al proxy
# público y muere con un 404 que no dice por qué.
#
# DESDE vendor/ no se descarga nada y GOPRIVATE no hace falta: es como compila un árbol
# autónomo de Sytue Office (con GOFLAGS=-mod=vendor y GOPROXY=off).
# Allí apps/fyne y apps/nucleo son un espacio de trabajo (go.work en la raíz) y vendor/
# está en la raíz; en un módulo suelto, en apps/fyne/vendor. Go lo usa con `-mod=vendor`
# y, sin `-mod`, en cuanto existe su modules.txt.
vendor_go=""
if [ -f "$FYNE/vendor/modules.txt" ]; then
  vendor_go="$FYNE/vendor"
elif [ -f "$RAIZ/go.work" ] && [ -f "$RAIZ/vendor/modules.txt" ]; then
  vendor_go="$RAIZ/vendor"
fi
desde_vendor=""
case " ${GOFLAGS:-} " in
*" -mod=vendor "*) desde_vendor=si ;;
*" -mod="*) ;;
*) [ -z "$vendor_go" ] || desde_vendor=si ;;
esac
if [ -z "$desde_vendor" ] && grep -q '^replace .*=> github\.com/thinkddr/' "$FYNE/go.mod" 2>/dev/null; then
  case "${GOPRIVATE:-}" in
  *github.com/thinkddr*) ;;
  *)
    echo "::error::apps/fyne depende de un módulo privado de github.com/thinkddr y GOPRIVATE no lo cubre." >&2
    echo "  export GOPRIVATE='github.com/thinkddr/*'" >&2
    echo "  y un token que lea los forks (en el CI, SYTUE_GIT_FORKS_TOKEN con forks.sh;" >&2
    echo "  en el piloto, su credential.helper). Sin esto se intenta proxy.golang.org." >&2
    exit 1
    ;;
  esac
fi

# --- EL GUARDIÁN: la arquitectura de lo que sale es la declarada ---------------
# Los runners propios son ARM64 y el servidor es x86_64. Ya hubo cuatro versiones
# publicadas con la arquitectura equivocada sin que nada se pusiera en rojo, porque
# nadie miraba el binario: compilaba, empaquetaba y salía verde.
#
# Se lee del PROPIO artefacto y no del entorno que lo construyó, que es justo lo
# que fallaba. `go version -m` devuelve el GOARCH grabado en el binario; en un APK
# no hay binario Go sino una .so por ABI, y el nombre del directorio ES la
# declaración.
#
# Se ve en rojo con `apps/fyne/scripts/empaquetar-test.sh`, que le da un binario de
# la arquitectura CONTRARIA y exige que falle.
binario_de() { # <fichero o bundle> -> el ejecutable de dentro, o vacío
  local f="$1" tmp
  case "$f" in
  *.tar.xz)
    # Sin `--wildcards`, que el bsdtar de macOS no tiene: se extrae entero —son
    # unos pocos megas— y se busca después el único fichero ejecutable.
    tmp="$(mktemp -d)"
    tar -xf "$f" -C "$tmp" 2>/dev/null || true
    find "$tmp" -type f -perm -u+x ! -name '*.png' ! -name '*.desktop' ! -name '*.sh' | head -1
    ;;
  *.app) find "$f/Contents/MacOS" -type f -perm -u+x 2>/dev/null | head -1 ;;
  *) printf '%s' "$f" ;;
  esac
}

arquitectura_de() { # <fichero o bundle> -> goarch, o vacío si no se sabe
  local f="$1" bin abis
  case "$f" in
  *.apk)
    abis="$(unzip -Z1 "$f" 2>/dev/null | sed -n 's|^lib/\([^/]*\)/.*|\1|p' | sort -u)"
    case "$abis" in
    arm64-v8a) printf 'arm64' ;;
    armeabi-v7a) printf 'arm' ;;
    x86_64) printf 'amd64' ;;
    "") printf '' ;;
    *) printf 'varias:%s' "$(tr '\n' '+' <<<"$abis")" ;;
    esac
    return 0
    ;;
  *) bin="$(binario_de "$f")" ;;
  esac
  [ -n "${bin:-}" ] && [ -f "$bin" ] || {
    printf ''
    return 0
  }
  go version -m "$bin" 2>/dev/null | sed -n 's/^.*[[:space:]]GOARCH=\([a-z0-9]*\).*$/\1/p' | head -1
}

verificar_arquitectura() { # <artefacto> <goarch esperado>
  local vista
  vista="$(arquitectura_de "$1")"
  [ -n "$vista" ] || {
    echo "::error::no se pudo leer la arquitectura de $1: no se publica lo que no se puede verificar." >&2
    return 1
  }
  [ "$vista" = "$2" ] || {
    echo "::error::$1 es $vista y se declaró $2." >&2
    echo "  Es el fallo de las cuatro versiones sin desplegar: el runner es ARM64 y el servidor x86_64." >&2
    return 1
  }
  echo "  arquitectura verificada: $vista"
}

# verificar_pie exige que un ejecutable de Linux sea PIE (FYP-06): sin `-buildmode=pie`
# sale `Type: EXEC` y el sistema no puede cargarlo en una dirección aleatoria (ASLR).
# Windows y macOS ya lo son por defecto.
verificar_pie() { # <ejecutable o .tar.xz>
  # Sin tubería hacia `grep -q`: con pipefail, el acierto corta la escritura de
  # `go version` (SIGPIPE) y la verificación saldría en rojo aunque fuera PIE.
  grep -qE '^[[:space:]]*build[[:space:]]+-buildmode=pie$' <<<"$(go version -m "$(binario_de "$1")" 2>/dev/null)" || {
    echo "::error::$1 no se ha compilado como PIE (-buildmode=pie)." >&2
    return 1
  }
  echo "  PIE verificado"
}

if [ "$plataforma" = verificar-pie ]; then
  verificar_pie "${1:?uso: $0 verificar-pie <ejecutable>}"
  exit $?
fi

if [ "$plataforma" = verificar ]; then
  [ "$#" -eq 2 ] || {
    echo "uso: $0 verificar <artefacto> <goarch>" >&2
    exit 2
  }
  verificar_arquitectura "$1" "$2"
  exit 0
fi
if [ "$plataforma" = verificar-permisos-apple ]; then
  [ $# -eq 1 ] || { echo 'uso: empaquetar.sh verificar-permisos-apple <app>' >&2; exit 2; }
  verificar_permisos_apple "$1"
  exit $?
fi

# Las pruebas de herramientas de tools/, con el mismo entorno que herramienta_go: las
# que el empaquetado corre antes de fiarse de ellas (con el aapt2 del SDK, si se le pasa
# en SYTUE_AAPT2 y SYTUE_ANDROID_JAR).
prueba_go() { # <herramienta>…
  local paquetes=() herramienta
  for herramienta in "$@"; do paquetes+=("./tools/$herramienta/"); done
  env -u GOOS -u GOARCH -u CC -u CXX -u CGO_CFLAGS -u CGO_CXXFLAGS -u CGO_LDFLAGS \
    GOFLAGS=-mod=readonly GOWORK=off CGO_ENABLED=0 go -C "$RAIZ" test -count=1 ${paquetes[@]+"${paquetes[@]}"}
}

# EL JAVA PROPIO DE ANDROID, compilado contra el android.jar de la API de destino y con sus
# pruebas en la JVM. Lo llaman la compilación de Android (abajo, justo antes de d8) y
# `empaquetar.sh java-android <android.jar>`, que ci-mobile corre en cada despacho sin NDK,
# aapt2 ni bundletool: hasta ahora este Java solo se compilaba al empaquetar una release de
# Android, y el de los widgets de las tandas del 2026-11-24 y 25 no lo había compilado
# nadie. Deja las clases en <carpeta>/cls, que es de donde las toma d8.
java_android() { # <android.jar> <carpeta>
  local ANDROID_JAR="$1" dex_tmp="$2" fork_fyne fuente prueba_sesion
  local java_propias
  # `go list -m` da el directorio de un módulo solo si ya está en la caché: en una máquina
  # recién hecha (Codemagic) salía VACÍO y javac buscaba `/internal/driver/mobile/app`
  # (build 6ab946479c453db833436cc8). Se descarga antes, y un vacío para aquí.
  # Desde vendor/ (un árbol autónomo de Sytue Office, con GOPROXY=off) no hay ni caché ni
  # descarga: el fork está en vendor/ con el nombre de módulo de Fyne, que es lo que se
  # compila, y `go mod download` fallaría.
  if [ -n "$desde_vendor" ] && [ -d "$vendor_go/fyne.io/fyne/v2/internal/driver/mobile/app" ]; then
    fork_fyne="$vendor_go/fyne.io/fyne/v2"
  else
    (cd "$FYNE" && go mod download fyne.io/fyne/v2)
    fork_fyne="$(cd "$FYNE" && go list -m -f '{{with .Replace}}{{.Dir}}{{else}}{{.Dir}}{{end}}' fyne.io/fyne/v2)"
  fi
  [ -n "$fork_fyne" ] && [ -d "$fork_fyne/internal/driver/mobile/app" ] || {
    echo "::error::no se encuentra el fork de Fyne en la caché de módulos ni en vendor/ («$fork_fyne»): sin él no hay dex." >&2
    exit 1
  }
  # Listas en arrays y no `$(find …)` troceado: una ruta con espacios se partiría. Con
  # `while read` y no mapfile, que bash 3.2 (el de macOS) no tiene.
  # Esta fuente siempre se genera antes de javac. Arrancar con ella evita
  # expandir una lista inicialmente vacía en el Bash 3.2 de macOS.
  java_propias=("$dex_tmp/generated/GoNativeActivity.java")
  while IFS= read -r fuente; do java_propias+=("$fuente"); done < <(find "$FYNE/android/java" -name '*.java')
  # Pins finales por paquete, no la firma de subida del AAB. La activación queda en
  # el catálogo revisado; nunca la cambia un env del runner ni una preferencia.
  # Sytue Office no tiene sesión que compartir (PLAN-EDICION-LOCAL §7.2): su SesionFirmas
  # sale apagado y sin ningún paquete de confianza, sin el catálogo de la conectada ni sus
  # cmd/*/FyneApp.toml, que un árbol autónomo de la edición no lleva. Lo mismo en sytue-one
  # que en sytue-suite: el mismo dex de la misma fuente.
  if [ "$ARBOL" = cmd-local ]; then
    herramienta_go android-sesion java "$dex_tmp/generated/eu/sytue/nativo/SesionFirmas.java" --fyne "$FYNE" --edicion local
  else
    herramienta_go android-sesion java "$dex_tmp/generated/eu/sytue/nativo/SesionFirmas.java" --fyne "$FYNE"
  fi
  java_propias+=("$dex_tmp/generated/eu/sytue/nativo/SesionFirmas.java")
  # El punto de entrada JNI es privado de GoNativeActivity. Conservar su receptor
  # y su vía de reserva, pero alimentar el lienzo con la misma área que Gestos.
  # Sólo se genera la actividad del dex, sin tocar la caché ni vendor. Si cambia
  # el contrato del fork, fallar en java-android antes de publicar las dos ediciones.
  for fuente in "$fork_fyne"/internal/driver/mobile/app/*.java; do
    if [ "${fuente##*/}" != GoNativeActivity.java ]; then
      java_propias+=("$fuente")
    fi
  done
  if ! awk '
    /insetsChanged\(insets\.getSystemWindowInsetTop\(\), insets\.getSystemWindowInsetBottom\(\),/ {
      if (getline <= 0 || !/insets\.getSystemWindowInsetLeft\(\), insets\.getSystemWindowInsetRight\(\)\);/) exit 1
      print "            Rect m = eu.sytue.nativo.AreaSegura.margenes(getWindow().getDecorView(), insets);"
      print "            insetsChanged(m.top, m.bottom, m.left, m.right);"
      llamadas++
      next
    }
    { print }
    END { if (llamadas != 1) exit 1 }
  ' "$fork_fyne/internal/driver/mobile/app/GoNativeActivity.java" >"$dex_tmp/generated/GoNativeActivity.java"; then
    echo "::error::ha cambiado el envío de márgenes de GoNativeActivity; revisar AreaSegura." >&2
    exit 1
  fi
  # `-encoding UTF-8`: los comentarios van en castellano, y un JDK con el locale en ASCII
  # (el contenedor del frontal) no compila ni una clase sin él.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -cp "$ANDROID_JAR" -d "$dex_tmp/cls" \
    "${java_propias[@]}" >/dev/null
  # El cliente WebDAV del proveedor de Drive es Java sin Android: su prueba corre aquí, en
  # la JVM del mismo JDK, antes de meterlo en ninguna APK.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/WebDAV.java" "$FYNE/android/prueba/eu/sytue/nativo/WebDAVPrueba.java" >/dev/null
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.WebDAVPrueba
  # Las reglas de los ajustes compartidos de Sytue Office (quién pide, a quién se le pide y
  # qué se sirve), y el estado de un árbol fijo, que es el fichero que lee Go
  # (TestElEstadoDeAndroidEsElMismoEnGoYEnJava): las dos mitades dicen lo mismo.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/AjustesReglas.java" "$FYNE/android/prueba/eu/sytue/nativo/AjustesCompartidosPrueba.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.AjustesCompartidosPrueba \
    "$FYNE/../nucleo/local/espacio/testdata/estado-android.json"
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/DocumentosIdentidad.java" "$FYNE/android/prueba/eu/sytue/nativo/DocumentosIdentidadPrueba.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.DocumentosIdentidadPrueba
  # La preferencia de Drive y la confianza del broker con el SesionFirmas que va en el dex:
  # el de la conectada con sus firmas de Play (DrivePreferenciaPrueba) y el de Sytue Office,
  # que no confía en nadie (SesionLocalPrueba).
  prueba_sesion=DrivePreferenciaPrueba
  if [ "$ARBOL" = cmd-local ]; then prueba_sesion=SesionLocalPrueba; fi
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/DrivePreferencia.java" "$FYNE/android/java/eu/sytue/nativo/SesionConfianza.java" \
    "$FYNE/android/java/eu/sytue/nativo/RefrescoReglas.java" \
    "$dex_tmp/generated/eu/sytue/nativo/SesionFirmas.java" "$FYNE/android/prueba/eu/sytue/nativo/$prueba_sesion.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" "eu.sytue.nativo.$prueba_sesion"
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/WidgetSnapshot.java" "$FYNE/android/prueba/eu/sytue/nativo/WidgetSnapshotPrueba.java" \
    "$FYNE/android/prueba/eu/sytue/nativo/WidgetsBloqueoPrueba.java"
  # El contrato del formato 3 es el mismo fichero que corren Go y Swift.
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.WidgetSnapshotPrueba \
    "$FYNE/../nucleo/widgets/testdata/contrato.tsv"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.WidgetsBloqueoPrueba
  # Las reglas del refresco del widget con la app cerrada y del relevo de One.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/RefrescoReglas.java" "$FYNE/android/prueba/eu/sytue/nativo/RefrescoReglasPrueba.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.RefrescoReglasPrueba
  # Las de la tarea en segundo plano (la copia de seguridad de Photos con la app cerrada).
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/RefrescoReglas.java" "$FYNE/android/java/eu/sytue/nativo/TareaReglas.java" \
    "$FYNE/android/prueba/eu/sytue/nativo/TareaReglasPrueba.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.TareaReglasPrueba
  # Las de los avisos programados: qué se hace con ellos al encender el teléfono.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/AvisosReglas.java" "$FYNE/android/prueba/eu/sytue/nativo/AvisosReglasPrueba.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.AvisosReglasPrueba
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/Margenes.java" "$FYNE/android/prueba/eu/sytue/nativo/MargenesPrueba.java" \
    "$FYNE/android/java/eu/sytue/nativo/GestosRegion.java" "$FYNE/android/prueba/eu/sytue/nativo/GestosRegionPrueba.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.MargenesPrueba
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.GestosRegionPrueba
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba" \
    "$FYNE/android/java/eu/sytue/nativo/SesionTrabajo.java" "$FYNE/android/prueba/eu/sytue/nativo/SesionTrabajoPrueba.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba" eu.sytue.nativo.SesionTrabajoPrueba
  # El puente con Gemini Nano contra un ML Kit de mentira (lo busca por reflexión; contra el
  # de verdad lo mira IASistemaContrato, más abajo, cuando la APK lo lleva). Con android.jar
  # porque IASistema nombra Context; las clases falsas de ML Kit están en android/prueba y
  # no van en ninguna APK.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -cp "$ANDROID_JAR" -d "$dex_tmp/prueba-ia" \
    "$FYNE/android/java/eu/sytue/nativo/IASistema.java" "$FYNE/android/prueba/eu/sytue/nativo/IASistemaPrueba.java" \
    "$FYNE/android/prueba/com/google/mlkit/genai/prompt/Generation.java" \
    "$FYNE/android/prueba/com/google/mlkit/genai/prompt/java/GenerativeModelFutures.java" \
    "$FYNE/android/prueba/com/google/mlkit/genai/common/DownloadCallback.java"
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba-ia" eu.sytue.nativo.IASistemaPrueba
  # El vídeo del sistema de Sytue Office (VideoSistema: MediaExtractor + MediaCodec para el
  # reproductor de Cast y Photos, y la miniatura de MediaMetadataRetriever) contra un
  # android.media de mentira (android/prueba/android), SIN android.jar: esas clases ocupan su
  # sitio en la JVM y ninguna va en una APK.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba-video" \
    "$FYNE/android/java/eu/sytue/nativo/VideoSistema.java" "$FYNE/android/prueba/eu/sytue/nativo/VideoSistemaPrueba.java" \
    "$FYNE"/android/prueba/android/*/*.java
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba-video" eu.sytue.nativo.VideoSistemaPrueba
  # La galería del teléfono (Carrete: fotos y vídeos de MediaStore, con la duración y los
  # lados de los vídeos que lee `carrete.deLineas`) contra un MediaStore de mentira, igual:
  # sin android.jar, con las clases de android/prueba/android a cualquier profundidad.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba-carrete" \
    "$FYNE/android/java/eu/sytue/nativo/Carrete.java" "$FYNE/android/prueba/eu/sytue/nativo/CarretePrueba.java" \
    "$FYNE"/android/prueba/android/*.java "$FYNE"/android/prueba/android/*/*.java "$FYNE"/android/prueba/android/*/*/*.java
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba-carrete" eu.sytue.nativo.CarretePrueba
  # La carpeta de Drive elegida con el selector (DR-12: ArbolDocumentos, ACTION_OPEN_DOCUMENT_TREE y
  # DocumentsContract) contra un Android de mentira con un proveedor como el del teléfono sobre
  # una carpeta temporal (android/prueba/arbol), también SIN android.jar.
  "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$dex_tmp/prueba-arbol" \
    "$FYNE/android/java/eu/sytue/nativo/ArbolDocumentos.java" "$FYNE/android/prueba/eu/sytue/nativo/ArbolDocumentosPrueba.java" \
    "$FYNE"/android/prueba/arbol/android/*/*.java
  "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/prueba-arbol" eu.sytue.nativo.ArbolDocumentosPrueba
}
if [ "$plataforma" = java-android ]; then
  [ $# -eq 1 ] && [ -f "$1" ] || { echo 'uso: empaquetar.sh java-android <android.jar>' >&2; exit 2; }
  java_tmp="$(mktemp -d)"
  java_android "$1" "$java_tmp"
  rm -rf "$java_tmp"
  echo "✓ el Java de Android ($ARBOL) compila contra $1 y pasan sus pruebas en la JVM"
  exit 0
fi

# --- ANDROID: del APK al AAB de Google Play ------------------------------------
# Play solo acepta AAB. `fyne release` lo arma, pero fija target 35 (Play pide 36) y
# su `-ldflags -w` pisa el `-checklinkname=0` sin el que Rooms no enlaza; así que se
# compila con `fyne package`, que es la cadena ya verificada, y aquí se hacen los
# MISMOS pasos que `convertAPKToAAB` de fyne.io/tools —aapt2 a formato proto,
# módulo `base` con manifest/ y dex/, bundletool build-bundle— más los niveles SDK y
# la comprobación de las páginas de 16 KiB. El AAB sale SIN firmar: lo firma
# release-mobile.yml con la clave de subida, que no pasa por aquí.
ANDROID_MIN_SDK=24
ANDROID_TARGET_SDK=36

apk_a_aab() { # <apk> <aab> <lib> <servicios> <imagen-en-imagen> <manifiesto-fuente> <appdir>
  local apk="$1" aab="$2" lib="$3" servicios="${4:-}" imagen="${5:-}" manifiesto="${6:?}" appdir="${7:?}" t s
  t="$(mktemp -d)"
  mkdir -p "$t/apk" "$t/base/manifest" "$t/base/dex" "$t/base/root"
  unzip -q "$apk" -d "$t/apk" -x 'META-INF/*'
  # Sytue Office (SYTUE_ARBOL=cmd-local): sin widgets ni broker de sesión, y con ML Kit si
  # va (`MLKIT`, preparado arriba): su manifiesto y sus recursos se enlazan con los iconos.
  local edicion=()
  if [ "$ARBOL" = cmd-local ]; then
    edicion=(--edicion local)
    [ -z "${MLKIT:-}" ] || edicion+=(--mlkit "$MLKIT" --r-java "$t/r")
  fi
  # tools/android-widgets corre desde la raíz (herramienta_go): todas las rutas, absolutas.
  herramienta_go android-widgets --fyne "$FYNE" --appdir "$appdir" --manifest "$manifiesto" \
    --apk-root "$t/apk" --aapt2 "$AAPT2" --android-jar "$ANDROID_JAR" \
    --min-sdk "$ANDROID_MIN_SDK" --target-sdk "$ANDROID_TARGET_SDK" ${edicion[@]+"${edicion[@]}"}
  cp "$DEX_PROPIO" "$t/apk/classes.dex"
  # ML Kit va DETRÁS del dex propio (classes2.dex…), que sigue siendo classes.dex: lo que
  # verificar_aab mira. Luego las R de sus bibliotecas con los identificadores de ESTA app,
  # y los META-INF/services de sus JAR (ServiceLoader de kotlinx-coroutines).
  if [ -n "${MLKIT:-}" ] && [ "$ARBOL" = cmd-local ]; then
    local i=1 n=2 rs=()
    while [ -f "$MLKIT/dex/classes$([ "$i" = 1 ] || echo "$i").dex" ]; do
      cp "$MLKIT/dex/classes$([ "$i" = 1 ] || echo "$i").dex" "$t/apk/classes$n.dex"
      i=$((i + 1)) n=$((n + 1))
    done
    while IFS= read -r s; do rs+=("$s"); done < <(find "$t/r" -name 'R.java')
    "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn -d "$t/r-cls" ${rs[@]+"${rs[@]}"}
    rs=()
    while IFS= read -r s; do rs+=("$s"); done < <(find "$t/r-cls" -name '*.class')
    mkdir -p "$t/r-dex"
    "$D8" --release --min-api "$ANDROID_MIN_SDK" --lib "$ANDROID_JAR" --output "$t/r-dex" ${rs[@]+"${rs[@]}"}
    cp "$t/r-dex/classes.dex" "$t/apk/classes$n.dex"
    rm -rf "$t/r" "$t/r-cls" "$t/r-dex"
    [ ! -d "$MLKIT/servicios/META-INF" ] || cp -R "$MLKIT/servicios/META-INF" "$t/apk/"
  fi
  # Sin la tabla de símbolos, que en el teléfono no lee nadie: 4,4 MB en Drive. Va aparte en
  # el AAB, donde Play la busca para poner nombres a un fallo en C y no la reparte.
  # Las trazas de Go no la usan.
  "$LLVM_OBJCOPY" --strip-debug "$t/apk/lib/arm64-v8a/lib$lib.so" "$t/lib$lib.so.sym"
  "$LLVM_OBJCOPY" --strip-unneeded "$t/apk/lib/arm64-v8a/lib$lib.so"
  herramienta_go android-binario alineacion "$t/apk/lib/arm64-v8a/lib$lib.so" 16384
  herramienta_go android-binario min-sdk "$t/apk/AndroidManifest.xml" "$ANDROID_MIN_SDK"
  herramienta_go android-binario target-sdk "$t/apk/AndroidManifest.xml" "$ANDROID_TARGET_SDK"
  # El tipo de cada servicio en primer plano, que la CLI no sabe escribir (ver
  # `servicio_de_avisos`).
  for s in $servicios; do
    herramienta_go android-binario servicio-en-primer-plano "$t/apk/AndroidManifest.xml" "${s%%:*}" "${s#*:}"
  done
  # `supportsPictureInPicture` (API 24), que la tabla de atributos de la CLI no conoce.
  [ "$imagen" != si ] || herramienta_go android-binario imagen-en-imagen "$t/apk/AndroidManifest.xml"
  # De vuelta a un APK (sin la firma de depuración de fyne) para que aapt2 lo pase a proto.
  (cd "$t/apk" && zip -q -r -X "$t/binario.apk" .)
  # Y comprobado con aapt2, que imprime el IDENTIFICADOR del atributo: con uno equivocado
  # (0x010104b7 en vez de 0x010104f7, pasó) aapt2 enseña el nombre bien y Android lo ignora.
  # (Sin `| grep -q`: con pipefail, grep cierra el pipe al acertar y aapt2 muere por SIGPIPE.)
  if [ "$imagen" = si ] && ! grep -q 'supportsPictureInPicture(0x010104f7)=true' \
    <<<"$("$AAPT2" dump xmltree "$t/binario.apk" --file AndroidManifest.xml)"; then
    echo "::error::$apk: supportsPictureInPicture no lleva el identificador de Android (0x010104f7)." >&2
    return 1
  fi
  "$AAPT2" convert --output-format proto -o "$t/proto.apk" "$t/binario.apk"
  unzip -q "$t/proto.apk" -d "$t/proto"
  # El módulo de bundletool: cada cosa en su carpeta, y lo que no tenga una, a root/.
  mv "$t/proto/AndroidManifest.xml" "$t/base/manifest/"
  mv "$t/proto"/*.dex "$t/base/dex/"
  for f in "$t/proto"/* "$t/proto"/.[!.]*; do
    [ -e "$f" ] || continue
    case "$(basename "$f")" in
    res | lib | assets | resources.pb) mv "$f" "$t/base/" ;;
    *) mv "$f" "$t/base/root/" ;;
    esac
  done
  rmdir "$t/base/root" 2>/dev/null || true
  (cd "$t/base" && zip -q -r -X "$t/base.zip" .)
  rm -f "$aab"
  bundletool build-bundle --modules "$t/base.zip" --output "$aab" \
    --metadata-file "com.android.tools.build.debugsymbols/arm64-v8a/lib$lib.so.sym:$t/lib$lib.so.sym"
  rm -rf "$t"
}

# Lo que Play mira del AAB, leído DEL AAB con bundletool y no de lo que se pidió:
# el paquete (que ya no se puede cambiar una vez subido), el versionCode del tag, el
# mínimo, target y el esquema con que las demás apps la abren.
verificar_aab() { # <aab> <paquete> <esquema> [«clase:tipo …» de los servicios] [si: proveedor de documentos] [si: imagen dentro de imagen]
  local m dex piezas=si
  m="$(bundletool dump manifest --bundle "$1")"
  # Las piezas de la conectada (widgets y broker de sesión): ni la demo ni Sytue Office.
  if [ "$2" = eu.sytue.fyne.demo ] || [ "$ARBOL" = cmd-local ]; then piezas=no; fi
  grep -q "package=\"$2\"" <<<"$m" || {
    echo "::error::$1 no es el paquete $2." >&2
    return 1
  }
  grep -q "android:versionCode=\"$build\"" <<<"$m" || {
    echo "::error::$1 no lleva el versionCode $build." >&2
    return 1
  }
  grep -q "android:targetSdkVersion=\"$ANDROID_TARGET_SDK\"" <<<"$m" || {
    echo "::error::$1 no apunta a la API $ANDROID_TARGET_SDK: Play lo rechazaría." >&2
    return 1
  }
  grep -q "android:minSdkVersion=\"$ANDROID_MIN_SDK\"" <<<"$m" || {
    echo "::error::$1 no exige la API mínima $ANDROID_MIN_SDK: la protección automática de Play lo rechazaría." >&2
    return 1
  }
  grep -q "android:scheme=\"$3\"" <<<"$m" || {
    echo "::error::$1 no declara el esquema $3." >&2
    return 1
  }
  # La demo (eu.sytue.fyne.demo) no es un producto y va sin widgets ni broker de sesión:
  # tools/android-widgets y tools/android-sesion no se los ponen, y aquí tampoco se le piden.
  # Sytue Office tampoco los lleva (PLAN-EDICION-LOCAL §7.2): `verificar_office`.
  if [ "$piezas" = si ] && { ! grep -q 'android:name="eu.sytue.nativo.Widgets"' <<<"$m" ||
    ! grep -q 'android:name="android.appwidget.provider"' <<<"$m" ||
    ! grep -q 'android:name="eu.sytue.nativo.SesionProveedor"' <<<"$m" ||
    ! grep -q 'android:name="eu.sytue.nativo.SesionDesbloqueo"' <<<"$m"; }; then
    echo "::error::$1 no declara el proveedor nativo de widgets, el broker de sesión y sus recursos." >&2
    return 1
  fi
  # El trabajo del widget con la app cerrada (RefrescoWidgets): sin BIND_JOB_SERVICE,
  # JobScheduler no lo encola. Con el relevo de One (tools/android-widgets, fondoGo), el
  # trabajo pide red, y Android 14+ lo rechaza sin ACCESS_NETWORK_STATE.
  if [ "$piezas" = si ] && ! grep -q 'android:name="eu.sytue.nativo.RefrescoWidgets"' <<<"$m"; then
    echo "::error::$1 no declara RefrescoWidgets: el widget no se repintaría ni refrescaría con la app cerrada." >&2
    return 1
  fi
  if grep -q 'android:name="eu.sytue.nativo.RelevoWidgets"' <<<"$m" &&
    ! grep -q 'android:name="android.permission.ACCESS_NETWORK_STATE"' <<<"$m"; then
    echo "::error::$1 releva los widgets sin ACCESS_NETWORK_STATE: Android 14+ no encolaría el trabajo con red." >&2
    return 1
  fi
  # El proveedor de la cámara de «Escanear» (clase Captura) va en las catorce.
  grep -q "android:authorities=\"$2.sytue.captura\"" <<<"$m" || {
    echo "::error::$1 no declara el proveedor $2.sytue.captura: «Escanear» no podría usar la cámara." >&2
    return 1
  }
  if [ -n "${5:-}" ] && ! grep -q "android:authorities=\"$2.sytue.documentos\"" <<<"$m"; then
    echo "::error::$1 no declara el proveedor de documentos: Drive no saldría en «Archivos»." >&2
    return 1
  fi
  # Uno por servicio en primer plano: con target 34 o más, `startForeground` sin él lanza
  # MissingForegroundServiceTypeException.
  if [ "$(grep -c "foregroundServiceType" <<<"$m")" -ne "$(printf '%s\n' ${4:-} | grep -c .)" ]; then
    echo "::error::$1 no lleva un foregroundServiceType por servicio en primer plano (${4:-}): Android 14+ los mataría al arrancar." >&2
    return 1
  fi
  # Sin el atributo, `enterPictureInPictureMode` lanza IllegalStateException y el botón
  # de la esquina no hace nada.
  if [ "${6:-}" = si ] && ! grep -q 'android:supportsPictureInPicture="true"' <<<"$m"; then
    echo "::error::$1 no declara supportsPictureInPicture: la imagen dentro de imagen no se abriría." >&2
    return 1
  fi
  # El dex es el que se compila aquí (ver DEX_PROPIO) y no el que trae la CLI de Fyne.
  # No se usa `unzip | grep -q`: grep puede encontrar la clase antes de que
  # unzip termine, cerrar el pipe y convertir un acierto en SIGPIPE bajo
  # `set -o pipefail`. Extraer primero conserva el estado real de unzip.
  dex="$(mktemp)"
  if ! unzip -p "$1" base/dex/classes.dex >"$dex"; then
    rm -f "$dex"
    echo "::error::$1 no contiene base/dex/classes.dex; no se puede validar el dex propio." >&2
    return 1
  fi
  if ! grep -qa 'Leu/sytue/nativo/Certificados;' "$dex"; then
    rm -f "$dex"
    echo "::error::$1 lleva el dex de la CLI de Fyne, no el del fork: «Abrir un fichero» cerraría la app." >&2
    return 1
  fi
  if [ "$piezas" = si ] && { ! grep -qa 'Leu/sytue/nativo/Widgets;' "$dex" || ! unzip -Z1 "$1" base/assets/sytue-widget.json >/dev/null 2>&1; }; then
    rm -f "$dex"
    echo "::error::$1 no contiene la implementación del widget o sus metadatos." >&2
    return 1
  fi
  rm -f "$dex"
  if [ "$ARBOL" = cmd-local ]; then verificar_office "$1" "$2" "$m" || return 1; fi
  echo "  AAB: $2, versionCode $build, mínimo $ANDROID_MIN_SDK, target $ANDROID_TARGET_SDK, $3:// comprobados"
}

# Lo propio de un AAB de Sytue Office (SYTUE_ARBOL=cmd-local), leído del AAB: sin las piezas
# de la conectada, los permisos justos (los de la app, `permisos_extra` del bucle, el de los
# ajustes compartidos y el de AICore si lleva ML Kit), los ajustes compartidos con su permiso
# de firma y, con ML Kit, sus clases, su arranque y SIN el canal de métricas.
verificar_office() { # <aab> <paquete> <manifiesto volcado>
  local m="$3" pedidos justificados d f t dex=0 ia=no
  for d in eu.sytue.nativo.Widgets eu.sytue.nativo.RefrescoWidgets eu.sytue.nativo.RelevoWidgets \
    eu.sytue.nativo.SesionProveedor eu.sytue.nativo.SesionDesbloqueo eu.sytue.nativo.Avisos eu.sytue.nativo.Documentos; do
    if grep -q "android:name=\"$d\"" <<<"$m"; then
      echo "::error::$1 declara $d, que es de la edición conectada (PLAN-EDICION-LOCAL §7.2)." >&2
      return 1
    fi
  done
  # El vídeo del sistema (MediaCodec y la miniatura de Cast y Photos) va en el dex propio.
  f="$(mktemp)"
  if ! unzip -p "$1" base/dex/classes.dex >"$f" || ! grep -qa 'Leu/sytue/nativo/VideoSistema;' "$f"; then
    rm -f "$f"
    echo "::error::$1 no lleva eu.sytue.nativo.VideoSistema: Cast y Photos no verían en la app lo que no es WebM." >&2
    return 1
  fi
  rm -f "$f"
  # Los ajustes compartidos (ajustes_queries, ajustes_proveedor). Sin el nivel de firma, los
  # secretos de la edición irían a cualquier app que pidiera el permiso. Cómo escribe
  # bundletool un `protectionLevel` o un booleano compilados (el nombre o el número) no se ha
  # visto en un AAB de verdad: se admiten los dos.
  d="$(grep -o '<permission [^>]*>' <<<"$m" | grep "android:name=\"$PERMISO_AJUSTES\"" || true)"
  grep -Eq 'android:protectionLevel="(signature|0x0*2|2)"' <<<"$d" || {
    echo "::error::$1 no declara $PERMISO_AJUSTES con protectionLevel=signature: los ajustes de la edición, secretos incluidos, quedarían al alcance de otras apps." >&2
    return 1
  }
  d="$(grep -o '<provider [^>]*>' <<<"$m" | grep 'android:name="eu.sytue.nativo.AjustesCompartidos"' || true)"
  { grep -q "android:authorities=\"$2.sytue.ajustes\"" <<<"$d" && grep -q "android:permission=\"$PERMISO_AJUSTES\"" <<<"$d" &&
    grep -Eq 'android:exported="(true|-1|0xffffffff)"' <<<"$d"; } || {
    echo "::error::$1 no declara AjustesCompartidos exportado, con la autoridad $2.sytue.ajustes y protegido con $PERMISO_AJUSTES." >&2
    return 1
  }
  for t in "$FYNE/$ARBOL"/*/FyneApp.toml; do
    f="$(metadato "$(dirname "$t")" ID)"
    [ "$f" = "$2" ] || grep -q "<package android:name=\"$f\"" <<<"$m" || {
      echo "::error::$1 no declara $f en <queries>: no vería sus ajustes." >&2
      return 1
    }
  done
  justificados="android.permission.INTERNET android.permission.POST_NOTIFICATIONS $PERMISO_AJUSTES ${permisos_extra[*]+${permisos_extra[*]}}"
  [ -z "${MLKIT:-}" ] || justificados="$justificados com.google.android.apps.aicore.service.BIND_SERVICE"
  justificados="$(tr -s ' ' '\n' <<<"$justificados" | sed '/^$/d' | sort -u | tr '\n' ' ')"
  pedidos="$(grep -o '<uses-permission [^>]*android:name="[^"]*"' <<<"$m" | sed 's/.*android:name="//; s/"$//' | sort -u | tr '\n' ' ')"
  [ "$pedidos" = "$justificados" ] || {
    echo "::error::$1 pide «$pedidos» y lo único justificado es «$justificados»." >&2
    return 1
  }
  if [ -n "${MLKIT:-}" ]; then
    for d in com.google.mlkit.common.internal.MlKitInitProvider com.google.mlkit.common.internal.MlKitComponentDiscoveryService \
      com.google.android.aicore com.google.android.gms.version; do
      grep -q "android:name=\"$d\"" <<<"$m" || {
        echo "::error::$1 lleva ML Kit sin declarar $d: la Prompt API no arrancaría o no vería AICore." >&2
        return 1
      }
    done
    grep -q "android:authorities=\"$2.mlkitinitprovider\"" <<<"$m" || {
      echo "::error::$1: el proveedor de ML Kit no lleva la autoridad de su paquete." >&2
      return 1
    }
    # El canal de las métricas de uso de ML Kit hacia Google NO se declara (tools/android-mlkit).
    if grep -q 'TransportBackendDiscovery\|JobInfoSchedulerService\|AlarmManagerSchedulerBroadcastReceiver' <<<"$m"; then
      echo "::error::$1 declara el transporte de métricas de Google: Sytue Office no manda nada que la persona no haya pedido." >&2
      return 1
    fi
    d="$(mktemp -d)"
    unzip -q "$1" 'base/dex/*.dex' -d "$d"
    for f in "$d"/base/dex/*.dex; do
      dex=$((dex + 1))
      if grep -qa 'Lcom/google/mlkit/genai/prompt/Generation;' "$f"; then ia=si; fi
    done
    rm -rf "$d"
    { [ "$ia" = si ] && [ "$dex" -gt 1 ]; } || {
      echo "::error::$1 no lleva las clases de la Prompt API de ML Kit en su dex." >&2
      return 1
    }
    echo "  ML Kit: Prompt API en $dex dex, arranque y AICore declarados, sin el canal de métricas"
  fi
}

# --- Qué apps -----------------------------------------------------------------
apps=()
if [ "$#" -gt 0 ]; then
  for a in "$@"; do
    [ -f "$FYNE/$ARBOL/$a/FyneApp.toml" ] || {
      echo "::error::apps/fyne/cmd/$a no existe o no tiene FyneApp.toml" >&2
      exit 1
    }
    # En las tiendas de Apple, Docus y las demás de un conjunto no existen solas.
    no_contenida_apple "$a" || exit 1
    apps+=("$a")
  done
else
  # Sin nombrarlas, todas; en las tiendas con conjunto (Apple, Android, Windows/Linux),
  # menos las que van dentro de otra (y sin `demo` en Android y tiendas de escritorio).
  dentro=" "
  [ -z "$tienda_apple" ] || dentro=" $(contenidas_apple | tr '\n' ' ')" || exit 1
  for t in "$FYNE"/"$ARBOL"/*/FyneApp.toml; do
    [ -f "$t" ] || continue
    nombre_dir="$(basename "$(dirname "$t")")"
    if [ "$nombre_dir" = demo ] && [ -n "$tienda_apple" ]; then continue; fi
    case "$plataforma" in
    android | ios | iossimulator) [ "$(metadato "$(dirname "$t")" movil)" != no ] || continue ;;
    esac
    case "$dentro" in *" $nombre_dir "*) continue ;; esac
    apps+=("$nombre_dir")
  done
fi
[ "${#apps[@]}" -gt 0 ] || {
  echo "::error::no hay ninguna app: apps/fyne/cmd/<app>/FyneApp.toml no existe para nadie" >&2
  exit 1
}

# --- La herramienta Fyne fijada ----------------------------------------------
# La CLI (fyne.io/tools) la fija FYNE_TOOLS_VERSION en deploy/sytue-git/versions.env
# y la instalan los workflows; la biblioteca de la app sigue declarada en go.mod.
CLI="$(command -v fyne || true)"
[ -z "$CLI" ] && [ -x "$HOME/go/bin/fyne" ] && CLI="$HOME/go/bin/fyne"
[ -n "$CLI" ] || {
  echo "::error::falta la CLI de Fyne. Instálala con:" >&2
  echo "  .github/actions/toolchain/fyne-cli.sh apps/fyne \$(sed -n 's/^FYNE_TOOLS_VERSION=//p' deploy/sytue-git/versions.env)" >&2
  echo "  (no «go install …@v»: compilaría la CLI sin el fork de Fyne de la app)" >&2
  exit 1
}

# --- Los identificadores de cliente OAuth de las cuentas de otros --------------
# `nube.ClienteGoogle`, `nube.ClienteGoogleSecreto` y `nube.ClienteMicrosoft`
# (apps/nucleo/local/nube): los clientes «App de escritorio» de Google y de Microsoft
# Entra con los que la edición entra en Drive, OneDrive, Calendar, Outlook, Teams y
# Google Chat sin que la persona registre el suyo (Calendar y Rooms los toman de
# `nube.ClientesCompilados`). Llegan del ENTORNO —en los workflows, de los secretos del
# mismo nombre— y entran con `-ldflags -X`: no se escriben en ningún fichero ni salen
# en el log. Sin ellos se compila como siempre y Ajustes pide a la persona el suyo.
# Los llevan los dos árboles: las apps de siempre, sin cuenta de Sytue, son las mismas
# (ADR 0116).
#
# DOS FORMAS, según quién lea GOFLAGS (medido con go1.27 y fyne.io/tools 1.7.4).
# `fyne build` (escritorio, y la recompilación de `fyne package` en Windows) parte
# GOFLAGS por espacios y junta en uno cada `-ldflags=`: va una entrada por variable
# (`goflags_oauth`). Un `go build` directo, y el de `fyne package` en Android, se quedan
# con el ÚLTIMO `-ldflags=` de GOFLAGS: ahí todo va en una entrada entre comillas, que
# Go entiende, o en la línea de `-ldflags` de la orden (`ldflags_oauth`).
oauth_x=()
for par in SYTUE_OFFICE_GOOGLE_CLIENT_ID:ClienteGoogle SYTUE_OFFICE_GOOGLE_CLIENT_SECRET:ClienteGoogleSecreto \
  SYTUE_OFFICE_MICROSOFT_CLIENT_ID:ClienteMicrosoft; do
  variable="${par%%:*}"
  valor="${!variable:-}"
  if [ -z "$valor" ]; then
    echo "::notice::OAuth: sin $variable, se compila sin él (Ajustes pide el de la persona)"
    continue
  fi
  # Sin espacios ni comillas, que GOFLAGS y el enlazador partirían. El valor no se
  # enseña ni al rechazarlo.
  [[ "$valor" =~ ^[A-Za-z0-9._~-]+$ ]] || {
    echo "::error::$variable no tiene la forma de un identificador de cliente OAuth (letras, cifras y . _ ~ -); no se muestra" >&2
    exit 1
  }
  oauth_x+=("-X=git.sytue.eu/sytue/one/apps/nucleo/local/nube.${par#*:}=$valor")
  echo "   OAuth: $variable va en los binarios"
done
goflags_oauth() { local x; for x in ${oauth_x[@]+"${oauth_x[@]}"}; do printf ' -ldflags=%s' "$x"; done; }
ldflags_oauth() { local x; for x in ${oauth_x[@]+"${oauth_x[@]}"}; do printf ' %s' "$x"; done; }

# EN iOS, POR UN `go` DE PASO (2026-12-06). `fyne package --target ios` compila con su
# propio `go build … -ldflags=-w` en la orden (build_iosapp.go de fyne.io/tools 1.7.4),
# que pisa el de GOFLAGS, y no deja pasar otro: sin esto los identificadores no
# llegaban al .ipa, que es el único ejecutable que va a la tienda (firmar_ipa ya no lo
# recompila). La CLI busca `go` en el PATH (`exec.Command("go", …)`) y le pasa el
# entorno del proceso (`environ` en runCmd), así que un `go` delante en el PATH puede
# añadir los `-X` al `-ldflags` que trae cada `go build` y dejar pasar lo demás tal
# cual. Mismo patrón que el `xcrun` de paso de más abajo. Los valores llegan por el
# entorno (SYTUE_OAUTH_LDFLAGS), como en Android por GOFLAGS: no se escriben en el
# guion que se genera.
escribir_go_oauth() { # <carpeta>
  mkdir -m 0700 -p "$1"
  cat >"$1/go" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
real="${SYTUE_GO_REAL:?falta SYTUE_GO_REAL}"
if [ "${1:-}" != build ] || [ -z "${SYTUE_OAUTH_LDFLAGS:-}" ]; then
  exec "$real" "$@"
fi
shift
x="${SYTUE_OAUTH_LDFLAGS# }"
orden=(build)
visto=0
siguiente=0
for a in "$@"; do
  if [ "$siguiente" = 1 ]; then
    orden+=("$a $x")
    siguiente=0
    continue
  fi
  case "$a" in
  -ldflags=* | --ldflags=*) orden+=("$a $x"); visto=1 ;;
  -ldflags | --ldflags) orden+=("$a"); siguiente=1; visto=1 ;;
  *) orden+=("$a") ;;
  esac
done
[ "$visto" = 0 ] || exec "$real" "${orden[@]}"
# Sin -ldflags en la orden, uno con solo los identificadores, delante de los paquetes.
# Sin recortar `orden`: con `set -u`, el bash 3.2 de macOS no es de fiar con las listas.
exec "$real" build "-ldflags=$x" "$@"
SH
  chmod 0700 "$1/go"
}

# COMPILA LA CLI, NO `go build`: con `--executable`, `fyne package` no compila
# (package.go:196 de fyne.io/tools) y por tanto no inyecta fyne_metadata_init.go
# (build.go:127 solo corre dentro de su propio build). Sin él, Metadata().ID/Name/
# Custom llegan vacíos: los ajustes no se cargan ni se guardan (preferences.go:134
# del fork) y el enchufe de URL de sesion.go no se abre. Windows no lo sufre porque
# ahí `fyne package` recompila. `fyne build` honra CC, GOARCH y GOFLAGS del entorno,
# así que la arquitectura se sigue mandando desde aquí. Y si no puede inyectar, la
# CLI avisa y SIGUE («omitting metadata»): aquí eso es rojo.
compilar_fyne() { # <salida> [--tags …]; GOOS lo pone --target, el resto viene del entorno
  local salida
  salida="$("$CLI" build --tags "${ETIQUETAS_BASE:-goolm}" --target "$objetivo" -o "$@" 2>&1)" || { printf '%s\n' "$salida" >&2; return 1; }
  case "$salida" in *"omitting metadata"*)
    printf '%s\n' "$salida" >&2
    echo "::error::fyne build no inyectó los metadatos de FyneApp.toml en $1" >&2
    return 1 ;;
  esac
  [ -z "$salida" ] || printf '%s\n' "$salida"
}

# iOS, el dispositivo o el Simulador y siempre arm64, con `fyne build` y el clang de su SDK.
# Desde el directorio de la app. En el Simulador, `-platform_version`: sin él el enlazador
# marca el Mach-O como de iPhone y el Simulador se niega a lanzarlo. Va por GOFLAGS, que es
# de donde `fyne build` lee. En el dispositivo, `-w` como pone la CLI en `fyne package`.
minimo_ios() {
  local minimo
  minimo="$(sed -n 's/^IPHONEOS_DEPLOYMENT_TARGET = \([0-9][0-9.]*\)$/\1/p' "$FYNE/xcode/Sytue.xcconfig")"
  [ -n "$minimo" ] && [ "$(printf '%s\n' "$minimo" | wc -l | tr -d ' ')" = 1 ] || {
    echo "::error::Sytue.xcconfig debe declarar un único mínimo de iOS." >&2
    return 1
  }
  printf '%s\n' "$minimo"
}

preparar_widgets_apple() { # <fuentes> <ios|macos> <versión> <build>
  unset SYTUE_WIDGET_PRODUCTOS SYTUE_EXTENSION_PRODUCTOS
  local opciones=() con_widgets=no
  if widgets_apple_activos && [ -n "$(metadato "$1" widget_acciones)" ]; then
    con_widgets=si
    # Sytue One: la extensión con los widgets de sus secciones (SytueWidgetSecciones).
    ! conjunto_activo "$1" || opciones=(--conjunto)
  elif [ "$(metadato "$1" archivos)" = si ]; then
    opciones=(--sin-widgets)
  else
    return 0
  fi
  # tools/widgetkit-apple corre desde la raíz (herramienta_go): la salida, absoluta.
  herramienta_go widgetkit-apple --salida "$ESCENARIO/widgets" --plataforma "$2" \
    --version "$3" --build "$4" ${opciones[@]+"${opciones[@]}"} "$(basename "$1")" || return 1
  export SYTUE_EXTENSION_PRODUCTOS="$ESCENARIO/widgets/$2/productos"
  [ "$con_widgets" != si ] || export SYTUE_WIDGET_PRODUCTOS="$SYTUE_EXTENSION_PRODUCTOS"
}

enlace_widgets_apple() { # <rpath del host>
  [ -n "${SYTUE_WIDGET_PRODUCTOS:-}" ] || return 0
  [ -d "$SYTUE_WIDGET_PRODUCTOS/SytueWidgetBridge.framework" ] || {
    echo "::error::falta el framework WidgetKit que debe cargar el host." >&2
    return 1
  }
  case "$1" in '@executable_path/Frameworks'|'@executable_path/../Frameworks') ;; *)
    echo '::error::ruta de carga WidgetKit no admitida.' >&2; return 1 ;; esac
  # dlsym no aporta un símbolo fuerte: needed_framework conserva el puente en
  # LC_LOAD_DYLIB. Darwin conserva esta flag y el RPATH en go:cgo_ldflag;
  # ambas exigen la excepción finita de abajo.
  # quoted.Split de Go sólo reconoce comillas al principio de cada argumento;
  # -F\"ruta\" las conservaría dentro del token y rompería //go:cgo_ldflag.
  printf '%s\n' "-F \"$SYTUE_WIDGET_PRODUCTOS\" -Wl,-needed_framework,SytueWidgetBridge -Wl,-rpath,$1"
}

permiso_enlace_widgets_apple() {
  # Sólo nuestro puente y estas dos ubicaciones dentro del bundle firmado;
  # ningún otro framework, flag, ruta externa ni argumento de usuario.
  printf '%s\n' '^-Wl,(-needed_framework,SytueWidgetBridge|-rpath,@executable_path/(\.\./)?Frameworks)$'
}

incorporar_widgets_apple() { # <host .app> <fuentes> <ios|macappstore|developerid> <identidad>
  local opciones=() plataforma_widget=macos host
  if widgets_apple_activos && [ -n "$(metadato "$2" widget_acciones)" ]; then
    ! conjunto_activo "$2" || opciones=(--conjunto)
  elif [ "$(metadato "$2" archivos)" = si ]; then
    opciones=(--sin-widgets)
  else
    return 0
  fi
  [ -n "${SYTUE_EXTENSION_PRODUCTOS:-}" ] || {
    echo "::error::no se prepararon las extensiones Apple antes de compilar el host." >&2
    return 1
  }
  [ "$3" != ios ] || plataforma_widget=ios
  # El host puede venir relativo al directorio de trabajo; tools/widgetkit-apple corre
  # desde la raíz (herramienta_go), así que va absoluto.
  case "$1" in /*) host="$1" ;; *) host="$PWD/$1" ;; esac
  herramienta_go widgetkit-apple --salida "$ESCENARIO/widgets" --plataforma "$plataforma_widget" \
    --insertar "$host" --destino "$3" --identidad "$4" ${opciones[@]+"${opciones[@]}"} "$(basename "$2")"
}

# EL BINARIO DE iOS SIN `fyne build` (2026-11-06): fyne.io/tools 1.7.4 ya no lo admite
# para iOS y el paquete de TestFlight sale entero de `fyne package --target ios` (el camino
# oficial). Quedan el Simulador y la fase de Xcode, que necesitan el binario suelto: aquí
# se escriben sus metadatos con herramientas/metadatos (lo que `fyne build` inyectaba) y
# se compila con `go build`, contra el Fyne de apps/fyne/go.mod (nuestro fork).
compilar_ios() { # <iphoneos|iphonesimulator> <salida>
  local sdk="$1" salida="$2" minimo="${IPHONEOS_DEPLOYMENT_TARGET:-}" raiz_sdk cc cxx fl ld widgets_fl="" etiquetas meta r=0
  shift 2
  [ "$#" -eq 0 ] || { echo "::error::compilar_ios no admite opciones de fyne build: $*" >&2; return 1; }
  [ -n "$minimo" ] || minimo="$(minimo_ios)" || return 1
  # Aparte de cualquier export: dentro, un xcrun que falla no pararía el guion (SC2155).
  raiz_sdk="$(xcrun --sdk "$sdk" --show-sdk-path)" || return 1
  cc="$(xcrun --sdk "$sdk" -f clang)" || return 1
  cxx="$(xcrun --sdk "$sdk" -f clang++)" || return 1
  if [ "$sdk" = iphoneos ]; then
    fl="-miphoneos-version-min=$minimo"
    # `-s` lleva dentro `-w`: ni DWARF ni símbolos locales, como el .ipa (verificar_ios_paquete).
    ld="-ldflags=-s"
  else
    fl="-mios-simulator-version-min=$minimo"
    ld="-ldflags=-extldflags=-Wl,-platform_version,ios-simulator,$minimo,$(xcrun --sdk "$sdk" --show-sdk-version)"
  fi
  fl="-isysroot $raiz_sdk $fl -arch arm64"
  # Los identificadores OAuth de Sytue Office, en el MISMO `-ldflags` (es un `go build`:
  # dos entradas en GOFLAGS y solo valdría la última). `$ld` no lleva espacios.
  [ -z "${oauth_x[*]+x}" ] || ld="'$ld$(ldflags_oauth)'"
  [ -z "${SYTUE_WIDGET_PRODUCTOS:-}" ] || widgets_fl="$(enlace_widgets_apple '@executable_path/Frameworks')" || return 1
  # Los metadatos con el Go del anfitrión: con GOOS=ios, `go run` compilaría la
  # herramienta para el iPhone y no podría ejecutarla.
  meta="$PWD/fyne_metadata_init.go"
  [ ! -e "$meta" ] || { echo "::error::$meta ya existe: no se pisa un fichero que no es de esta compilación" >&2; return 1; }
  etiquetas="$(env -u GOOS -u GOARCH -u CC -u CXX -u CGO_CFLAGS -u CGO_CXXFLAGS -u CGO_LDFLAGS -u GOFLAGS CGO_ENABLED=0 \
    go -C "$FYNE" run ./herramientas/metadatos -dir "$PWD" -salida "$meta")" || { rm -f "$meta"; return 1; }
  (
    # shellcheck disable=SC2030 # a propósito: el subshell acota el export a esta compilación
    export GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CGO_CFLAGS="$fl" CGO_CXXFLAGS="$fl" CGO_LDFLAGS="$fl${widgets_fl:+ $widgets_fl}" \
      CC="$cc" CXX="$cxx" GOFLAGS="-trimpath $ld"
    if [ -n "$widgets_fl" ]; then
      CGO_LDFLAGS_ALLOW="$(permiso_enlace_widgets_apple)"
      export CGO_LDFLAGS_ALLOW
    fi
    go build -tags "$(etiquetas_go "$PWD")${etiquetas:+,$etiquetas}" -o "$salida" .
  ) || r=$?
  rm -f "$meta"
  return "$r"
}

# Con `hasta`, el mínimo del Mach-O puede ser MENOR que el canónico, y el Info.plist
# manda: es el binario de `fyne package`, que la CLI enlaza siempre con iOS 13.0
# (mobile/build.go de fyne.io/tools) sin opción para cambiarlo. Nunca más alto.
verificar_minimo_ios() { # <ejecutable> <mínimo canónico> [exacto|hasta]
  local cabecera tipo bibliotecas
  cabecera="$(xcrun vtool -show-build "$1")" || return 1
  tipo="$(xcrun otool -hv "$1")" || return 1
  # Los LC_BUILD_VERSION y LC_VERSION_MIN_IPHONEOS de `vtool` y el filetype de `otool`
  # (tools/apple-guion minimo-ios).
  herramienta_go apple-guion minimo-ios "$2" "$cabecera" "$tipo" "${3:-exacto}" || return 1
  bibliotecas="$(xcrun otool -L "$1")" || return 1
  case "$bibliotecas" in *'@rpath/libswift'*)
    echo "::error::$1 enlaza Swift por @rpath sin soporte Swift empaquetado: no se publica." >&2
    return 1 ;;
  esac
  echo "  mínimo del Mach-O de iOS ${3:-exacto} $2; sin alias Swift por @rpath"
}

verificar_ios_paquete() { # <.app>
  local app="$1" minimo ejecutable
  minimo="$(minimo_ios)" || return 1
  ejecutable="$(herramienta_go apple-guion valor "$(ruta_absoluta "$app/Info.plist")" CFBundleExecutable)" || return 1
  [ -f "$app/$ejecutable" ] || { echo "::error::fyne package no dejó el ejecutable $ejecutable en la app" >&2; return 1; }
  # La CLI deja un Mach-O FAT aunque solo lleve arm64 (lipo -create). Se adelgaza a
  # arm64 antes de verificarlo y de firmarlo: es el mismo código, y lo que no sea solo
  # arm64 no pasa.
  if [ "$(head -c 4 "$app/$ejecutable" | od -An -tx1 | tr -d ' \n')" = cafebabe ]; then
    [ "$(xcrun lipo -archs "$app/$ejecutable")" = arm64 ] || {
      echo "::error::el ejecutable de iOS trae $(xcrun lipo -archs "$app/$ejecutable"), no solo arm64" >&2
      return 1
    }
    xcrun lipo "$app/$ejecutable" -thin arm64 -output "$app/$ejecutable.arm64" &&
      mv -f "$app/$ejecutable.arm64" "$app/$ejecutable" || return 1
  fi
  # Sin los símbolos locales, que son megas y en el iPhone no los lee nadie: lo mismo que
  # hace Go en macOS con `-s`. La CLI fija su `-ldflags=-w` y no deja pedirlo al compilar.
  # Antes de firmar, porque cambia el fichero.
  xcrun strip -S -x "$app/$ejecutable" || return 1
  verificar_arquitectura "$app/$ejecutable" arm64 &&
    verificar_minimo_ios "$app/$ejecutable" "$minimo" hasta
}

# macOS UNIVERSAL DE VERDAD, desde el directorio de la app: un Intel que reciba solo arm64
# muere con «Bad CPU type» y sin explicación. Go no pasa `-isysroot` al compilador de C al
# cruzar, y sin él no encuentra stdlib.h. Y EL MÍNIMO DE macOS LO FIJAMOS NOSOTROS: sin esto
# clang graba como minos la versión de la máquina (26.5 en Codemagic) y ningún Mac anterior
# abre la app. 13.0 es lo que exige Go 1.27 (Ventura).
compilar_mac() { # <salida> [--tags …]
  local salida="$1" cc widgets_fl="" goflags
  shift
  cc="$(xcrun -f clang)"
  cc="$cc -arch x86_64 -isysroot $(xcrun -sdk macosx -show-sdk-path)"
  [ -z "${SYTUE_WIDGET_PRODUCTOS:-}" ] || widgets_fl="$(enlace_widgets_apple '@executable_path/../Frameworks')" || return 1
  # `-s -w` como en Linux y Windows: `fyne build` solo los pone con --release. Sin ellos van
  # el DWARF y la tabla de símbolos, por dos arquitecturas. Las trazas de un panic no los usan.
  goflags="-trimpath -ldflags=-s -ldflags=-w$(goflags_oauth)"
  (
    # shellcheck disable=SC2030,SC2031 # a propósito: el subshell acota el export a esta compilación
    export MACOSX_DEPLOYMENT_TARGET=13.0 GOFLAGS="$goflags" CGO_ENABLED=1
    if [ -n "$widgets_fl" ]; then
      export CGO_LDFLAGS="${CGO_LDFLAGS:+$CGO_LDFLAGS }$widgets_fl"
      CGO_LDFLAGS_ALLOW="$(permiso_enlace_widgets_apple)"
      export CGO_LDFLAGS_ALLOW
    fi
    objetivo=darwin
    GOARCH=arm64 compilar_fyne "$salida.arm64" "$@"
    CC="$cc" GOARCH=amd64 compilar_fyne "$salida.x86_64" "$@"
  )
  lipo -create -output "$salida" "$salida.arm64" "$salida.x86_64"
  rm -f "$salida.arm64" "$salida.x86_64"
}

# Categoría freedesktop.org para .desktop y AppStream de Linux (Flathub y Snap).
categoria_linux() { # <app>
  case "$1" in
  hub) printf '%s\n' "Office;Network;" ;;
  mail) printf '%s\n' "Network;Email;Office;" ;;
  calendar) printf '%s\n' "Office;Calendar;" ;;
  notes) printf '%s\n' "Office;Utility;" ;;
  drive) printf '%s\n' "Network;FileTransfer;Utility;" ;;
  photos) printf '%s\n' "Graphics;Photography;Viewer;" ;;
  rooms) printf '%s\n' "Network;Chat;VideoConference;" ;;
  *) printf '%s\n' "Office;Utility;" ;;
  esac
}

# EL Info.plist DE macOS E iOS: lo que ni la CLI de Fyne ni Xcode escriben solos. Lo usan
# el bucle de abajo y la fase de Xcode, y se puede repetir sobre el mismo plist (cada clave
# se borra antes de escribirse: una compilación incremental de Xcode no lo regenera).
#   - CFBundleURLTypes: el esquema con el que las demás apps la abren.
#   - Solo iOS, con el interruptor del refresco (y el de los widgets): el refresco en
#     segundo plano del widget (`plist_refresco`).
#   - Solo macOS: los tipos de documento (`plist_documentos`; iOS no abre ficheros
#     sueltos), y LSMinimumSystemVersion y la categoría, que la plantilla de la CLI graba
#     mal (10.11 y «public.app-category.»; Go 1.27 exige 13).
#   - LOS PERMISOS QUE SE EXPLICAN. Sin su clave, macOS e iOS MATAN la app al pedir el
#     permiso, sin diálogo: Face ID (solo iOS: cualquiera de las quince lo pide al abrirse
#     con el bloqueo puesto, `sesion.desbloquear`) y micrófono y cámara (las apps con
#     `llamadas`). El texto sale del catálogo común, en inglés en el plist y en cada idioma
#     en su `InfoPlist.strings` (en macOS dentro de Contents/Resources).
plist_apple() { # <macos|ios|iossimulator> <dir de la app> <Info.plist> <carpeta de recursos>
  local p="$1" dir="$2" plist="$3" recursos="$4" appid esquema esquemas documentos o refresco nombre usos
  local claves=()
  appid="$(metadato "$dir" ID)"
  esquema="$(metadato "$dir" esquema)"
  documentos="$(plist_documentos "$dir")" || return 1
  esquemas="$(plist_esquemas "$dir")" || return 1
  /usr/libexec/PlistBuddy -c "Delete :CFBundleURLTypes" "$plist" >/dev/null 2>&1 || true
  # PlistBuddy y no `plutil -insert`: el segundo no sabe crear un array de diccionarios
  # anidado en una sola orden. El esquema propio y los de más (`plist_esquemas`).
  while IFS= read -r o; do /usr/libexec/PlistBuddy -c "$o" "$plist"; done <<<"$esquemas"
  # Una orden por llamada: con más de ~16 `-c` PlistBuddy aborta (SIGABRT).
  if [ -n "$documentos" ]; then
    /usr/libexec/PlistBuddy -c "Delete :CFBundleDocumentTypes" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :UTImportedTypeDeclarations" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :UTExportedTypeDeclarations" "$plist" >/dev/null 2>&1 || true
    while IFS= read -r o; do /usr/libexec/PlistBuddy -c "$o" "$plist"; done <<<"$documentos"
  fi
  # `Set` falla si la clave no existe, y el plist de iOS no las trae.
  [ "$p" != macos ] || /usr/libexec/PlistBuddy \
    -c "Set :LSMinimumSystemVersion 13.0" \
    -c "Set :LSApplicationCategoryType $(categoria_macos "$dir")" "$plist"
  # Sytue One: el nombre de la tienda (`nombre_apple`) y no el `Name` del FyneApp.toml, que
  # es el que ponen la plantilla de la CLI y el PRODUCT_NAME de Xcode en el resto de apps.
  if conjunto_activo "$dir"; then
    nombre="$(nombre_apple "$dir")" || return 1
    /usr/libexec/PlistBuddy -c "Delete :CFBundleName" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Add :CFBundleName string $nombre" "$plist"
    if [ "$p" = macos ]; then
      /usr/libexec/PlistBuddy -c "Delete :CFBundleDisplayName" "$plist" >/dev/null 2>&1 || true
      /usr/libexec/PlistBuddy -c "Add :CFBundleDisplayName string $nombre" "$plist"
    fi
  fi
  if [ "$p" != macos ]; then
    # El nombre bajo el icono (ver nombre_movil). La plantilla de la CLI y la de Xcode
    # ponen el Name tal cual.
    /usr/libexec/PlistBuddy -c "Delete :CFBundleDisplayName" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Add :CFBundleDisplayName string $(nombre_movil "$dir")" "$plist"
    /usr/libexec/PlistBuddy -c "Delete :UIFileSharingEnabled" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :LSSupportsOpeningDocumentsInPlace" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy \
      -c "Add :UIFileSharingEnabled bool true" \
      -c "Add :LSSupportsOpeningDocumentsInPlace bool true" "$plist"
    # El ciclo de vida por escenas (parche 0009 del fork): sin esta clave UIKit no conecta
    # ninguna escena, GoAppSceneDelegate no crea la ventana y, con el SDK de iOS 27, la app
    # muere al arrancar (_UIApplicationEvaluateRuntimeIssueForNoSceneLifecycleAdoption). La
    # configuración la da el delegado (application:configurationForConnectingSceneSession:),
    # así que no lleva UISceneConfigurations ni storyboard. La plantilla de la CLI no la trae.
    /usr/libexec/PlistBuddy -c "Delete :UIApplicationSceneManifest" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy \
      -c "Add :UIApplicationSceneManifest dict" \
      -c "Add :UIApplicationSceneManifest:UIApplicationSupportsMultipleScenes bool false" "$plist"
    # Las pantallas y los punteros de hoy, que la plantilla de la CLI no trae: 120 Hz en un
    # iPhone (sin CADisableMinimumFrameDurationOnPhone el sistema lo deja en 60) y los clics y
    # la rueda de un ratón o un trackpad como lo que son. Y fuera UIRequiresFullScreen: en un
    # iPad la app comparte pantalla y cambia de tamaño; con el SDK de iOS 27 el sistema ya no
    # le hace caso (TN3192), y las cuatro orientaciones que exige a cambio las lleva.
    # Sin UIRequiresFullScreen, App Store Connect exige pantalla de arranque real (error 90476):
    # la plantilla de la CLI escribe UILaunchStoryboardName=LaunchScreen sin storyboard en el
    # bundle, así que se quita y se declara UILaunchScreen (<dict/>, igual que plist_simulador
    # y xcode/Info-ios.plist; MinimumOSVersion es 15.0 >= 14).
    /usr/libexec/PlistBuddy -c "Delete :UIRequiresFullScreen" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :UILaunchStoryboardName" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :UILaunchScreen" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :CADisableMinimumFrameDurationOnPhone" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :UIApplicationSupportsIndirectInputEvents" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy \
      -c "Add :UILaunchScreen dict" \
      -c "Add :CADisableMinimumFrameDurationOnPhone bool true" \
      -c "Add :UIApplicationSupportsIndirectInputEvents bool true" "$plist"
    # El refresco del widget (`plist_refresco`): se borra siempre, para que apagar el
    # interruptor lo quite también de un plist incremental de Xcode.
    refresco="$(plist_refresco "$dir")" || return 1
    /usr/libexec/PlistBuddy -c "Delete :UIBackgroundModes" "$plist" >/dev/null 2>&1 || true
    /usr/libexec/PlistBuddy -c "Delete :BGTaskSchedulerPermittedIdentifiers" "$plist" >/dev/null 2>&1 || true
    if [ -n "$refresco" ]; then
      while IFS= read -r o; do /usr/libexec/PlistBuddy -c "$o" "$plist"; done <<<"$refresco"
    fi
  fi
  [ "$p" != macos ] || servicios_apple "$dir" "$plist" "$recursos" || return 1
  usos="$(usos_apple "$p" "$dir")" || return 1
  # Sin `read -a` de un `<(…)`: una clave por línea, a un array que el bash 3.2 del Mac lee.
  while IFS= read -r o; do [ -z "$o" ] || claves+=("$o"); done <<<"$usos"
  [ "${#claves[@]}" -gt 0 ] || return 0
  # Los textos de permiso en inglés en el Info.plist (con PlistBuddy) y en cada idioma del
  # catálogo en <recursos>/<idioma>.lproj/InfoPlist.strings; el de Portugal también como
  # pt-PT (tools/apple-guion cadenas-info).
  herramienta_go apple-guion cadenas-info "$RAIZ/apps/nucleo/i18n/locales" "$(ruta_absoluta "$plist")" \
    "$(ruta_absoluta "$recursos")" "${claves[@]}"
}

# --- LA FASE DE XCODE (apps/fyne/xcode/Sytue.xcodeproj, Xcode Cloud) -------------
# Xcode arma el .app, lo firma, lo archiva y lo sube a App Store Connect; esta fase solo
# pone dentro lo que Xcode no sabe hacer: el ejecutable de Go de la app del target
# (`SYTUE_APP`) y lo que su FyneApp.toml declara en el Info.plist. Todo lo demás sale de
# lo que Xcode exporta a sus fases. El macOS de ese proyecto es SIEMPRE el de la Mac App
# Store (etiqueta `tienda`, con sus derechos de sandbox en el target): el .dmg sigue
# saliendo de `empaquetar.sh macos`. Ver «Xcode Cloud» en docs/operations.md.
if [ "$plataforma" = xcode ]; then
  dir="$FYNE/$ARBOL/${SYTUE_APP:?lo define cada target de Sytue.xcodeproj}"
  salida="${TARGET_BUILD_DIR:?esto solo lo lanza una fase de Xcode}/${EXECUTABLE_PATH:?}"
  # Una app que va dentro de otra no tiene target (tools/generar-xcode), y su conjunto tiene que valer.
  no_contenida_apple "$SYTUE_APP" || exit 1
  con_secciones "$dir" >/dev/null || exit 1
  mkdir -p "$(dirname "$salida")"
  # Las dependencias WidgetKit ya están compiladas por Xcode; el ejecutable Go
  # también debe cargarlas para que WidgetCenter reciba Notify/Clear.
  if widgets_apple_activos && [ -n "$(metadato "$dir" widget_acciones)" ]; then
    export SYTUE_WIDGET_PRODUCTOS="${BUILT_PRODUCTS_DIR:?}"
  fi
  # ponytail: iOS sale solo arm64 aunque Xcode pida también x86_64 para el Simulador; un
  # Mac Intel no podría probarla en el suyo.
  case "${PLATFORM_NAME:?}" in
  iphoneos | iphonesimulator)
    (cd "$dir" && compilar_ios "$PLATFORM_NAME" "$salida")
    verificar_arquitectura "$salida" arm64
    destino_plist=ios
    ;;
  macosx)
    (cd "$dir" && compilar_mac "$salida" --tags "tienda,$(etiquetas_go "$dir")")
    destino_plist=macos
    ;;
  *)
    echo "::error::Sytue.xcodeproj no sabe compilar para $PLATFORM_NAME" >&2
    exit 1
    ;;
  esac
  plist_apple "$destino_plist" "$dir" "$TARGET_BUILD_DIR/${INFOPLIST_PATH:?}" \
    "$TARGET_BUILD_DIR/${UNLOCALIZED_RESOURCES_FOLDER_PATH:?}"
  exit 0
fi

# --- Versión del paquete ------------------------------------------------------
# `fyne package` exige x, x.y o x.y.z y rechaza cualquier otra forma, así que se
# compone aquí igual que en el empaquetado móvil de Gio: el tag de la release, o la
# última etiqueta del repositorio, o 0.0.0. El número de build es el de la
# ejecución del CI, que es monótono —lo que Play Store exige— y >0, que es lo que
# exige la herramienta.
version="${TAG:-}"
[ -n "$version" ] || version="$(git -C "$RAIZ" describe --tags --abbrev=0 2>/dev/null || true)"
version="${version#v}"
grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$' <<<"$version" || version="0.0.0"
# En Codemagic no existe GITHUB_RUN_NUMBER: su contador por workflow es BUILD_NUMBER.
build="${GITHUB_RUN_NUMBER:-${BUILD_NUMBER:-1}}"
[ "$build" -gt 0 ] 2>/dev/null || build=1
# En Android, el del TAG (ver `version_code`): es lo que Play compara. Sin tag queda el
# de la ejecución, y ese paquete no puede ir a Play —release-mobile.yml lo comprueba—.
if [ "$plataforma" = android ] && [ "$version" != 0.0.0 ]; then
  build="$(version_code "$version")"
fi

# --- Preparación por plataforma ------------------------------------------------
# GOARCH de lo que se publica en cada destino. Android va a arm64 y solo a arm64:
# es lo que llevan todos los teléfonos con los que se prueba, y cada ABI de más
# multiplica el tamaño del APK y el tiempo de compilación.
case "$plataforma" in
linux)
  # amd64 salvo SYTUE_LINUX_ARCH=arm64. Nativo cuando el destino es la máquina; amd64
  # desde ARM64 se cruza (los runners del frontal); lo demás no se sabe hacer.
  arch="$LINUX_ARCH"
  case "$arch:$(uname -m)" in
  amd64:x86_64 | amd64:amd64 | arm64:aarch64 | arm64:arm64)
    # shellcheck disable=SC2031 # el CC de quien llama, no el que compilar_ios/compilar_mac acotan a su subshell
    CC_DESTINO="${CC:-gcc}"
    ;;
  amd64:aarch64 | amd64:arm64)
    command -v x86_64-linux-gnu-gcc >/dev/null 2>&1 || {
      echo "::error::desde ARM64 hace falta x86_64-linux-gnu-gcc para publicar Linux/amd64." >&2
      echo "  Lo instala el perfil 'escritorio-amd64' de .github/actions/toolchain/accion.sh." >&2
      exit 1
    }
    CC_DESTINO=x86_64-linux-gnu-gcc
    export PKG_CONFIG_PATH=
    export PKG_CONFIG_LIBDIR=/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/share/pkgconfig
    ;;
  *)
    echo "::error::no sé publicar Linux/$arch desde $(uname -m): arm64 se compila en una máquina ARM64." >&2
    exit 1
    ;;
  esac
  # Las cabeceras de GL, X11 y xkbcommon, y sin root salen del sysroot de
  # `bash scripts/fyne-sdk-linux.sh` y `source ~/fyne-sdk/entorno.sh`. Verificado el
  # 2026-09-21 compilando apps/fyne/cmd/demo con él en el piloto.
  pkg-config --exists gl x11 xkbcommon wayland-client wayland-cursor wayland-egl 2>/dev/null || {
    echo "::error::faltan las cabeceras de GL/X11/Wayland/xkbcommon que Fyne necesita en Linux." >&2
    echo "  En el CI: .github/actions/toolchain/accion.sh escritorio-amd64" >&2
    echo "  Sin root: bash scripts/fyne-sdk-linux.sh && source ~/fyne-sdk/entorno.sh" >&2
    exit 1
  }
  ;;
windows)
  arch=amd64
  # Sin NSIS no hay bundle —el instalador es el que registra esquemas, tipos y AUMID de
  # cada app— y un .exe suelto ya no se publica: se para antes de compilar catorce apps.
  command -v makensis >/dev/null 2>&1 || {
    echo "::error::falta makensis (paquete nsis): el bundle de Windows es su instalador." >&2
    exit 1
  }
  # shellcheck disable=SC2031 # el CC de quien llama, como arriba
  CC_DESTINO="${CC:-}"
  [ -n "$CC_DESTINO" ] || CC_DESTINO="$(command -v x86_64-w64-mingw32-gcc || true)"
  [ -n "$CC_DESTINO" ] || {
    echo "::error::falta x86_64-w64-mingw32-gcc para cruzar a Windows/amd64 (paquete gcc-mingw-w64-x86-64)." >&2
    exit 1
  }
  # FIRMA (Azure Artifact Signing, ver «Windows: Azure Artifact Signing» en
  # docs/operations.md): con AZURE_SIGNING_ENDPOINT en el entorno se firman los .exe de
  # las apps, el desinstalador y el instalador, y cualquier fallo es rojo. Sin él (ci-desktop,
  # empaquetar-test.sh, una prueba a mano) sale sin firmar y lo dice; lo que NO puede pasar
  # es publicarlo así, y eso lo para release-desktop.yml verificando antes de adjuntar.
  FIRMAR_WIN="$RAIZ/deploy/sytue-git/bin/firmar-windows.sh"
  if [ -n "${AZURE_SIGNING_ENDPOINT:-}" ]; then
    for h in jsign osslsigncode openssl curl; do
      command -v "$h" >/dev/null 2>&1 || {
        echo "::error::falta $h para firmar Windows: .github/actions/toolchain/accion.sh jdk jsign osslsigncode" >&2
        exit 1
      }
    done
  else
    FIRMAR_WIN=""
    echo "::warning::sin AZURE_SIGNING_ENDPOINT: los instaladores de Windows salen SIN FIRMAR (no publicables)" >&2
  fi
  ;;
macos)
  arch=universal
  [ "$(uname -s)" = Darwin ] || {
    echo "::error::macOS se empaqueta en un Mac: el bundle .app y el DMG piden lipo y hdiutil." >&2
    echo "  En CI es el job 'macos' de release-desktop.yml, en el Mac propio (runner sytue-macos)." >&2
    echo "  El portátil del dueño NO se usa para builds." >&2
    exit 1
  }
  for h in lipo hdiutil xcrun; do
    command -v "$h" >/dev/null 2>&1 || {
      echo "::error::falta $h: hacen falta las Command Line Tools de Xcode." >&2
      exit 1
    }
  done
  # La variante de tienda no sale sin firmar: un .pkg sin las dos firmas no sirve para nada.
  if [ -n "$tienda" ]; then
    [ -n "${SYTUE_MAS_IDENTIDAD:-}" ] && [ -n "${SYTUE_MAS_INSTALADOR:-}" ] || {
      echo "::error::faltan SYTUE_MAS_IDENTIDAD (el certificado de distribución, «Apple Distribution: …») y" >&2
      echo "  SYTUE_MAS_INSTALADOR («3rd Party Mac Developer Installer: …»): los da" >&2
      echo "  «apple-firma.sh preparar macappstore <App ID>…»; en CI es el workflow 'macappstore-fyne'." >&2
      exit 1
    }
    for h in productbuild pkgutil codesign security; do
      command -v "$h" >/dev/null 2>&1 || {
        echo "::error::falta $h para armar y firmar el .pkg de la Mac App Store." >&2
        exit 1
      }
    done
  fi
  ;;
android)
  arch=arm64
  # EN LINUX ARM64, CON LA CLI DE FYNE DE AMD64. `archNDK()` (mobile/env.go de
  # fyne.io/tools) elige el NDK por la arquitectura CON LA QUE SE COMPILÓ LA CLI, y Google
  # no publica NDK para Linux ARM64: la nativa entra en pánico («unsupported GOARCH:
  # arm64»). Compilada con GOARCH=amd64 corre por qemu-user, igual que el clang del NDK
  # x86_64 (`accion.sh android-sdk`), y el `go build` que lanza sigue siendo el nativo.
  # Así compila release-mobile.yml en nuestros runners, sin Codemagic.
  if [ "$(uname -s)" = Linux ] && [ "$(uname -m)" != x86_64 ] &&
    ! grep -qE '^[[:space:]]*build[[:space:]]+GOARCH=amd64$' <<<"$(go version -m "$CLI" 2>/dev/null)"; then
    echo "::error::Android desde Linux/$(uname -m) necesita la CLI de Fyne de amd64: GOARCH=amd64 go install fyne.io/tools/cmd/fyne@v… (y qemu-user)." >&2
    exit 1
  fi
  export ANDROID_HOME="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
  [ -n "$ANDROID_HOME" ] && [ -d "$ANDROID_HOME" ] || {
    echo "::error::sin ANDROID_HOME (ni ANDROID_SDK_ROOT): hace falta el SDK de Android." >&2
    echo "  En el piloto: source ~/env-android.sh" >&2
    exit 1
  }
  if [ -z "${ANDROID_NDK_HOME:-}" ] && [ -n "${ANDROID_NDK_ROOT:-}" ]; then
    export ANDROID_NDK_HOME="$ANDROID_NDK_ROOT"
  fi
  # El SDK de Codemagic trae los NDK en `ndk/<versión>` sin exportar ninguna de las dos.
  if [ -z "${ANDROID_NDK_HOME:-}" ] && [ -d "$ANDROID_HOME/ndk" ]; then
    ANDROID_NDK_HOME="$(find "$ANDROID_HOME/ndk" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -1)"
    export ANDROID_NDK_HOME
  fi
  # El empaquetador de Fyne lee ANDROID_NDK_HOME; el de Gio leía ANDROID_NDK_ROOT.
  # Se aceptan los dos y se exporta el que mira ESTA herramienta, que es la clase de
  # detalle que hace fallar el build dentro y no aquí.
  [ -n "${ANDROID_NDK_HOME:-}" ] && [ -d "$ANDROID_NDK_HOME" ] || {
    echo "::error::sin ANDROID_NDK_HOME (ni ANDROID_NDK_ROOT): el NDK hace falta para el cgo de Android." >&2
    exit 1
  }
  command -v javac >/dev/null 2>&1 || [ -x "${JAVA_HOME:-/nada}/bin/javac" ] || {
    echo "::error::falta un JDK." >&2
    exit 1
  }
  # Lo que pasa el APK a AAB (ver `apk_a_aab`), comprobado antes de compilar catorce apps.
  for h in bundletool go zip unzip; do
    command -v "$h" >/dev/null 2>&1 || {
      echo "::error::falta $h para armar el AAB. bundletool: .github/actions/toolchain/accion.sh bundletool" >&2
      exit 1
    }
  done
  AAPT2="$(find "$ANDROID_HOME/build-tools" -name aapt2 -type f 2>/dev/null | sort -V | tail -1)"
  [ -n "$AAPT2" ] && [ -x "$AAPT2" ] || {
    echo "::error::sin aapt2 en $ANDROID_HOME/build-tools: ni se verifica el APK ni se arma el AAB." >&2
    exit 1
  }
  # Con el que apk_a_aab quita los símbolos de la .so. El `strip` del anfitrión no sabe de arm64.
  LLVM_OBJCOPY="$(find "$ANDROID_NDK_HOME/toolchains/llvm/prebuilt" -name llvm-objcopy 2>/dev/null | head -1)"
  [ -n "$LLVM_OBJCOPY" ] && [ -x "$LLVM_OBJCOPY" ] || {
    echo "::error::sin llvm-objcopy en $ANDROID_NDK_HOME: la .so saldría con su tabla de símbolos." >&2
    exit 1
  }
  # EL DEX DE LA APK SE COMPILA AQUÍ, NO LO PONE LA CLI. `fyne package` mete el dex que
  # fyne.io/tools lleva incrustado (dex.go), compilado del GoNativeActivity.java de la
  # Fyne de upstream, no del fork. El fork cambió `showFileOpen` a (String, boolean) y la
  # biblioteca busca esa firma al arrancar: con el dex viejo no la encuentra
  # («cannot find method showFileOpen») y «Abrir un fichero» tumbaba la app entera
  # («JNI DETECTED ERROR: mid == null»), medido en el emulador con v3.6.26. Y las clases
  # propias de apps/fyne/android/java (Certificados, Avisos…) no entraban en la APK.
  # Se hace lo mismo que gendex.go de fyne.io/tools, con las fuentes que de verdad van.
  D8="$(dirname "$AAPT2")/d8"
  ANDROID_JAR="$ANDROID_HOME/platforms/android-$ANDROID_TARGET_SDK/android.jar"
  [ -x "$D8" ] && [ -f "$ANDROID_JAR" ] || {
    echo "::error::falta d8 ($D8) o android.jar de la API $ANDROID_TARGET_SDK: sdkmanager 'platforms;android-$ANDROID_TARGET_SDK'." >&2
    exit 1
  }
  dex_tmp="$(mktemp -d)"
  java_android "$ANDROID_JAR" "$dex_tmp"
  SYTUE_AAPT2="$AAPT2" SYTUE_ANDROID_JAR="$ANDROID_JAR" prueba_go android-widgets
  clases=()
  while IFS= read -r fuente; do clases+=("$fuente"); done < <(find "$dex_tmp/cls" -name '*.class')
  "$D8" --min-api "$ANDROID_MIN_SDK" --lib "$ANDROID_JAR" --output "$dex_tmp" ${clases[@]+"${clases[@]}"}
  DEX_PROPIO="$dex_tmp/classes.dex"
  # ML KIT GENAI EN SYTUE OFFICE: la IA del sistema en Android (Gemini Nano por AICore, que
  # IASistema llama por reflexión). Solo la edición local y solo con SYTUE_MLKIT=si: sus
  # bibliotecas son propietarias de Google (ML Kit Terms of Service, Android SDK License) y
  # la Prompt API está en beta, así que meterlas es decisión del dueño. Por defecto la APK
  # sale sin ellas y Ajustes dice que la compilación no trae el puente. Sus bibliotecas salen de
  # android/mlkit/dependencias.tsv, con su sha256, de la caché o de su repositorio
  # (`tools/android-mlkit`); se dexan UNA vez aquí y cada app las lleva detrás de su dex, con
  # sus recursos y las R que les toca (`apk_a_aab`). Ver «ML Kit GenAI» en docs/operations.md.
  MLKIT=""
  if [ "$ARBOL" = cmd-local ] && [ "${SYTUE_MLKIT:-no}" = si ]; then
    MLKIT="$dex_tmp/mlkit"
    cache_maven="${SYTUE_MAVEN_CACHE:-$HOME/.cache/sytue/maven}"
    # tools/android-mlkit corre desde la raíz (herramienta_go): la caché, absoluta.
    case "$cache_maven" in /*) ;; *) cache_maven="$PWD/$cache_maven" ;; esac
    prueba_go android-mlkit
    herramienta_go android-mlkit bajar --fyne "$FYNE" --cache "$cache_maven"
    herramienta_go android-mlkit preparar --fyne "$FYNE" --cache "$cache_maven" --salida "$MLKIT"
    # El puente contra la API DE VERDAD, en la JVM: que cada método que IASistema busca por
    # reflexión existe en estas clases con la forma que espera. La prueba de arriba lo
    # ejercita contra una de mentira; esta ata la de mentira a la versión fijada.
    "$(command -v javac || echo "$JAVA_HOME/bin/javac")" --release 17 -encoding UTF-8 -nowarn \
      -cp "$ANDROID_JAR:$MLKIT/jars/*" -d "$dex_tmp/contrato-ia" \
      "$FYNE/android/java/eu/sytue/nativo/IASistema.java" "$FYNE/android/prueba/eu/sytue/nativo/IASistemaContrato.java"
    "$(command -v java || echo "$JAVA_HOME/bin/java")" -cp "$dex_tmp/contrato-ia:$MLKIT/jars/*:$ANDROID_JAR" \
      eu.sytue.nativo.IASistemaContrato
    # `--release`: sin información de depuración, que en estas bibliotecas son megas. Avisa
    # de que sus metadatos de Kotlin son más nuevos que él: d8 no los reescribe sin R8.
    mkdir -p "$MLKIT/dex"
    "$D8" --release --min-api "$ANDROID_MIN_SDK" --lib "$ANDROID_JAR" --output "$MLKIT/dex" \
      "$MLKIT"/jars/*.jar >"$MLKIT/d8.log" 2>&1 || {
      cat "$MLKIT/d8.log" >&2
      echo "::error::d8 no pudo dexar ML Kit." >&2
      exit 1
    }
    echo "ML Kit: $(find "$MLKIT/dex" -name 'classes*.dex' | wc -l | tr -d ' ') dex, $(du -sk "$MLKIT/dex" | cut -f1) KiB"
  fi
  ;;
ios)
  arch=arm64
  # UN PERFIL POR APP: el de App Store de su App ID. `apple-firma.sh preparar ios` los
  # deja instalados y cada app busca el suyo por su identificador (`perfil_ios`, más
  # abajo). SYTUE_IOS_PROFILE lo fija a mano, y entonces solo vale para UNA app: con
  # el perfil de otra, xcodebuild falla o, peor, firma con un App ID que no es el suyo.
  if [ -n "${SYTUE_IOS_PROFILE:-}" ] && [ "${#apps[@]}" -ne 1 ]; then
    echo "::error::SYTUE_IOS_PROFILE nombra UN perfil y se han pedido ${#apps[@]} apps: cada app lleva el suyo." >&2
    echo "  Quítalo (cada app busca su perfil instalado) o empaqueta una sola app." >&2
    exit 1
  fi
  # NO SE PUEDE HOY, Y EL MENSAJE LO DICE ENTERO. La alternativa —dejar que falle
  # dentro de xcodebuild dentro de fyne— es el fallo opaco que dentro de un año
  # nadie sabrá leer.
  if [ "$(uname -s)" != Darwin ]; then
    echo "::error::iOS se empaqueta en un Mac con Xcode; Apple no deja compilar para iOS fuera de su hardware." >&2
    echo "  En CI lo archiva Xcode Cloud con el tag tienda-v…." >&2
    exit 1
  fi
  command -v xcodebuild >/dev/null 2>&1 || {
    echo "::error::falta xcodebuild (Xcode completo, no solo las Command Line Tools)." >&2
    exit 1
  }
  # La identidad con la que firma xcodebuild y con la que se VUELVE a firmar después de
  # ponerle el esquema, las descripciones de los permisos y los Universal Links
  # (`firmar_ipa`). La imprime `apple-firma.sh preparar ios`.
  [ -n "${SYTUE_IOS_IDENTIDAD:-}" ] || {
    echo "::error::falta SYTUE_IOS_IDENTIDAD (p. ej. «Apple Distribution: Sytue Projects, S.L. (ABCDE12345)»):" >&2
    echo "  la da «apple-firma.sh preparar ios <App ID>…», que trae el certificado y los perfiles;" >&2
    echo "  en CI firma Xcode Cloud (tag tienda-v…). Para el Simulador no hace falta:" >&2
    echo "  empaquetar.sh iossimulator <app>" >&2
    exit 1
  }
  ;;
iossimulator)
  arch=arm64
  { [ "$(uname -s)" = Darwin ] && command -v xcrun >/dev/null 2>&1 &&
    xcrun --sdk iphonesimulator --show-sdk-path >/dev/null 2>&1; } || {
    echo "::error::el Simulador de iOS solo existe en un Mac con Xcode (falta el SDK iphonesimulator)." >&2
    exit 1
  }
  # ponytail: solo arm64 (Apple Silicon); un Mac Intel pediría GOARCH=amd64 aquí.
  [ "$(uname -m)" = arm64 ] || {
    echo "::error::el .app del Simulador sale arm64 y este Mac es $(uname -m)." >&2
    exit 1
  }
  ;;
esac

mkdir -p "$SALIDA"

# En escritorio lo de cada app se deja en un ESCENARIO y lo que llega a `dist/` es el
# bundle, que se arma después del bucle: `bundles/<clave>/` junta lo de sus apps.
ESCENARIO="$(mktemp -d)"
# `fyne package` REESCRIBE el FyneApp.toml que lee: sube el Build y lo guarda sin los
# comentarios. Cada app se empaqueta con su fichero y al salir —bien o mal— se deja el
# original, byte a byte; si no, un empaquetado en el Mac deja el árbol sucio.
mkdir -p "$ESCENARIO/toml"
restaurar_toml() {
  local c
  for c in "$ESCENARIO"/toml/*; do
    [ -e "$c" ] && cp "$c" "$FYNE/$ARBOL/$(basename "$c")/FyneApp.toml"
  done
  return 0
}
trap 'restaurar_toml; rm -rf "$ESCENARIO"' EXIT
[ "$plataforma" != windows ] || preparar_mesa

# La CLI de Fyne genera su propio proyecto con iOS 9. Xcode 27 solo admite desde
# iOS 15: el mínimo del proyecto versionado también debe llegar a ese proyecto
# temporal. XCODE_XCCONFIG_FILE prevalece sobre sus ajustes, sin cambiar la firma.
xcrun_ios_previo=""
if [ "$plataforma" = ios ]; then
  minimo_proyecto_ios="$(minimo_ios)"
  printf 'IPHONEOS_DEPLOYMENT_TARGET = %s\n' "$minimo_proyecto_ios" >"$ESCENARIO/ios.xcconfig"
  # En el Mac propio el llavero efímero del job no entra en `security list-keychains`,
  # que es donde DVTFoundation busca `Apple Distribution` al ejecutar el `xcodebuild`
  # de `fyne package`. Ese `xcodebuild` solo arma el envoltorio de recursos (`Info.plist`
  # y `Assets.car`); `firmar_ipa` embebe después el perfil `0644`, recompila el Mach-O
  # y firma con `codesign` (acotado al llavero efímero).
  xcrun_ios_previo="$(command -v xcrun || true)"
  if [ -n "$xcrun_ios_previo" ]; then
    mkdir -m 0700 -p "$ESCENARIO/ios-xcrun"
    cat >"$ESCENARIO/ios-xcrun/xcrun" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
if [ "${1:-}" = xcodebuild ]; then
  shift
  args=()
  for a in "$@"; do
    case "$a" in
      DEVELOPMENT_TEAM=* | CODE_SIGN_IDENTITY=* | PROVISIONING_PROFILE_SPECIFIER=* | CODE_SIGN_STYLE=*) ;;
      *) args+=("$a") ;;
    esac
  done
  exec "$SYTUE_XCRUN_REAL" xcodebuild ${args[@]+"${args[@]}"} \
    CODE_SIGN_STYLE=Manual CODE_SIGNING_ALLOWED=NO CODE_SIGNING_REQUIRED=NO \
    CODE_SIGN_IDENTITY= DEVELOPMENT_TEAM= PROVISIONING_PROFILE_SPECIFIER=
fi
exec "$SYTUE_XCRUN_REAL" "$@"
SH
    chmod 0700 "$ESCENARIO/ios-xcrun/xcrun"
  fi
fi

for app in "${apps[@]}"; do
  dir="$FYNE/$ARBOL/$app"
  [ -f "$dir/FyneApp.toml" ] && cp "$dir/FyneApp.toml" "$ESCENARIO/toml/$app"
  appid="$(metadato "$dir" ID)"
  # En las tiendas de Apple, el de la tienda («Sytue One», `nombre_apple`); en lo demás, `Name`.
  nombre="$(nombre_apple "$dir")" || exit 1
  con_secciones "$dir" >/dev/null || exit 1
  nombre_icono="$(nombre_movil "$dir")" # android:label, ver nombre_movil
  esquema="$(metadato "$dir" esquema)"
  # Las apps con LLAMADAS (Rooms, y Sytue One por llevar Cast dentro) usan el micrófono:
  # piden su permiso en Android y declaran para qué en el Info.plist, o macOS e iOS las
  # matan al abrirlo. Solo ellas: un permiso que nadie usa está prohibido (encargo v4 §4).
  llamadas="$(alguna_declara "$dir" llamadas)"
  # La imagen dentro de imagen de Android (Cast, dentro de Sytue One): el atributo va en el binario (apk_a_aab).
  pip="$(alguna_declara "$dir" imagenEnImagen)"
  # Las apps DUEÑAS DE UN HOST de la web (Rooms, `enlaces = "rooms"`): sus enlaces
  # https —el de una reunión, `rooms.<dominio>/?rooms=<id>`— abren la app en Android
  # (App Links, `autoVerify`) si el sitio publica su `assetlinks.json`. El dominio es
  # el de la suite que se empaqueta.
  enlaces="$(metadato "$dir" enlaces)"
  host_enlaces=""
  [ -z "$enlaces" ] || host_enlaces="$enlaces.${SYTUE_DOMINIO:-sytue.eu}"
  # USE_BIOMETRIC, en las catorce: BiometricPrompt la exige para el bloqueo de la sesión y
  # los cuadernos de Notepads (`escritorio.Verificar`, clase Biometria).
  permisos_extra=(android.permission.USE_BIOMETRIC)
  [ "$llamadas" != "si" ] || permisos_extra+=(android.permission.CAMERA android.permission.FOREGROUND_SERVICE android.permission.FOREGROUND_SERVICE_MEDIA_PROJECTION android.permission.MODIFY_AUDIO_SETTINGS android.permission.RECORD_AUDIO)
  # EL HUB SE QUEDA VIVO para avisar con las apps cerradas: un servicio en primer plano
  # (clase Avisos, `escritorio.MantenerAvisos`) de tipo specialUse, que es lo que es:
  # mantener abierto el flujo del Hub sin Firebase. Solo el Hub; las demás no lo llevan.
  # Y DRIVE ENTRA EN «ARCHIVOS» DE ANDROID: el proveedor de documentos, solo en su app.
  # SYTUE OFFICE (SYTUE_ARBOL=cmd-local) NO LLEVA NINGUNA DE LAS DOS (PLAN-EDICION-LOCAL
  # §7.2): el proveedor de documentos de Drive y el servicio de avisos del Hub hablan con
  # el servidor de la conectada, y la edición local no tiene servidor.
  documentos=""
  [ "$app" != drive ] || [ "$ARBOL" = cmd-local ] || documentos=si
  servicio_avisos=""
  # LA GALERÍA DEL TELÉFONO (`fototeca`, Photos): leerla para la copia de seguridad
  # (READ_MEDIA_IMAGES y READ_MEDIA_VIDEO desde la API 33, READ_EXTERNAL_STORAGE antes, y
  # el acceso parcial de la 34) y con el GPS de cada foto (ACCESS_MEDIA_LOCATION, o
  # Android lo borra al leer). Guardar en ella no pide nada desde la API 29. Clase Carrete.
  # Y la copia CON LA APP CERRADA (TareaFondo): saber si la red es de pago
  # (ACCESS_NETWORK_STATE: por defecto solo copia con Wi-Fi) y volver a programarse tras
  # reiniciar el teléfono (RECEIVE_BOOT_COMPLETED, que exige `setPersisted`).
  tarea_fondo=""
  if [ "$(metadato "$dir" fototeca)" = si ]; then
    tarea_fondo=si
    permisos_extra+=(android.permission.READ_MEDIA_IMAGES android.permission.READ_MEDIA_VIDEO android.permission.READ_MEDIA_VISUAL_USER_SELECTED android.permission.READ_EXTERNAL_STORAGE android.permission.ACCESS_MEDIA_LOCATION android.permission.ACCESS_NETWORK_STATE android.permission.RECEIVE_BOOT_COMPLETED)
  fi
  # LOS RECORDATORIOS SUENAN CON LA APP CERRADA (`escritorio.Programar`, AvisosSistema):
  # las alarmas se pierden al reiniciar el teléfono y hay que volver a ponerlas
  # (RECEIVE_BOOT_COMPLETED). El minuto justo —USE_EXACT_ALARM desde la API 33 y
  # SCHEDULE_EXACT_ALARM en la 31 y la 32— lo pide SOLO Calendar: sin él, Android puede
  # retrasar el aviso de una reunión hasta después de empezar. Google Play lo admite en las
  # apps de calendario. Una nota puede llegar unos minutos tarde.
  recordatorios="" avisos_puestos=""
  if [ "$app" = calendar ] || [ "$app" = notes ]; then
    recordatorios=si
    permisos_extra+=(android.permission.RECEIVE_BOOT_COMPLETED)
    [ "$app" != calendar ] || permisos_extra+=(android.permission.USE_EXACT_ALARM android.permission.SCHEDULE_EXACT_ALARM)
    # En Sytue Office no hay Hub que avise por ellas.
    [ "$ARBOL" = cmd-local ] || avisos_puestos=si
  fi
  if [ "$app" = hub ] && [ "$ARBOL" != cmd-local ]; then
    servicio_avisos=si
    [ "$llamadas" = si ] || permisos_extra+=(android.permission.FOREGROUND_SERVICE)
    permisos_extra+=(android.permission.FOREGROUND_SERVICE_SPECIAL_USE)
  fi
  [ -n "$appid" ] && [ -n "$nombre" ] || {
    echo "::error::apps/fyne/cmd/$app: FyneApp.toml sin ID o sin Name" >&2
    exit 1
  }
  # LAS APPS SON INDEPENDIENTES Y SE LLAMAN ENTRE SÍ, así que sin esquema una app
  # queda incomunicada: se instala y nadie puede abrirla desde otra. Es un fallo
  # de empaquetado, no un detalle opcional.
  [ -n "$esquema" ] || {
    echo "::error::apps/fyne/cmd/$app: FyneApp.toml no declara [Development] esquema." >&2
    echo "  Es el esquema de URL con el que las demás apps la abren (y el redirect_uri del login)." >&2
    exit 1
  }
  echo "== $nombre ($plataforma/$arch) · $appid · $esquema://"
  # Lo que se ofrece en «Abrir con». Vacío es lo normal: solo Docus, Calcus y Diapos
  # abren un fichero suelto.
  extensiones="$(extensiones_de "$dir")"
  tipos="$(tipos_de "$dir")" || exit 1
  # Los esquemas de más (`esquemas_extra_de`): `mailto` en Mail de Sytue Office.
  esquemas_extra="$(esquemas_extra_de "$dir")" || exit 1
  [ -z "$esquemas_extra" ] || echo "   también: ${esquemas_extra% }"
  # Los tipos de documento de macOS, comprobados antes de compilar (`plist_apple`).
  plist_documentos "$dir" >/dev/null || exit 1
  [ -z "$extensiones" ] || echo "   abre con: $extensiones"

  # El EJECUTABLE se llama `sytue-<app>`, no como el directorio temporal: ese
  # nombre acaba en /usr/local/bin y en el Exec del .desktop, así que tiene que
  # estar espaciado de nombres — dieciséis apps comparten ese directorio.
  ejecutable="${PREFIJO}$app"

  # La salida de `fyne package` cae al lado del fuente con el nombre de la app; se
  # limpia antes para no recoger la de una ejecución anterior.
  rm -rf "${dir:?}"/*.tar.xz "${dir:?}"/*.exe "${dir:?}"/*.app "${dir:?}"/*.apk "${dir:?}"/*.ipa \
    "${dir:?}/$ejecutable" "${dir:?}/AndroidManifest.xml"

  # `android/arm64` y no `android` a secas: sin la arquitectura, la herramienta
  # mete las CUATRO ABI en el APK —arm64-v8a, armeabi-v7a, x86 y x86_64— y el
  # paquete se multiplica por cuatro. Lo pilló el guardián de arquitectura la
  # primera vez que se ejecutó, que es exactamente para lo que está.
  # Y `darwin`, no `macos`: la herramienta no conoce ese nombre y muere con
  # «unsupported target operating system», ya con los dos binarios compilados.
  objetivo="$plataforma"
  [ "$plataforma" = android ] && objetivo=android/arm64
  [ "$plataforma" = macos ] && objetivo=darwin
  # `fyne build --target ios` no fija GOOS (build.go de fyne.io/tools) y deja el del
  # entorno: así compila para el Simulador y además inyecta los metadatos.
  [ "$plataforma" = iossimulator ] && objetivo=ios
  # `--metadata` manda sobre las tablas del TOML (package.go:280 va antes de
  # mergeMetadata): con `--release` (iOS) la CLI lee [Release] y no [Development]
  # (data.go:51-55) y el esquema se perdería → sesion.go fallaría al entrar.
  comunes=(--target "$objetivo" --app-version "$version" --app-build "$build" --metadata "esquema=$esquema")
  [ -z "$esquemas_extra" ] || comunes+=(--metadata "esquemas_extra=$(printf '%s' "${esquemas_extra% }" | tr ' ' ',')")

  unset SYTUE_WIDGET_PRODUCTOS SYTUE_EXTENSION_PRODUCTOS
  if [ "$plataforma" = ios ] || { [ "$plataforma" = macos ] && { [ -n "$tienda" ] || [ -n "${SYTUE_MACOS_IDENTIDAD:-}" ]; }; }; then
    preparar_widgets_apple "$dir" "$plataforma" "$version" "$build" || exit 1
  fi

  # --- ANDROID: el manifiesto es NUESTRO ---------------------------------------
  # `fyne package` usa el `AndroidManifest.xml` que encuentre en el directorio del
  # paquete y solo genera uno si no hay. Se aprovecha, porque el suyo tiene dos
  # problemas: pide WRITE_EXTERNAL_STORAGE y READ_EXTERNAL_STORAGE «por si acaso»
  # —justo lo que el encargo v4 §4 prohíbe— y no declara ningún deep link, con lo
  # que ninguna app podría abrir a otra.
  #
  # Se ESCRIBE aquí y no se versiona: dieciséis manifiestos a mano es lo que pidió
  # el dueño que no hubiera, y además se desincronizarían del FyneApp.toml.
  #
  # `android.app.lib_name` tiene que ser el que la herramienta usa para nombrar la
  # .so, o la actividad arranca y no encuentra el código. Es `androidPkgName(Name)`
  # —cada carácter que no sea alfanumérico pasa a `_`—; se reproduce aquí y se
  # VERIFICA después contra la .so que hay dentro del APK, que es lo que no se
  # puede dar por bueno.
  #
  # SIN `<uses-sdk>`: la herramienta lo rechaza explícitamente («manual declaration
  # of uses-sdk in AndroidManifest.xml not supported») porque lo escribe ella al
  # compilar los recursos. Medido el 2026-09-21.
  #
  # Eso deja minSdkVersion=21 y targetSdkVersion=29, que son los suyos. Play exige
  # target 36 desde el 31/08/2026 y su protección automática activada exige mínimo 24.
  # `apk_a_aab` fija ANDROID_MIN_SDK y ANDROID_TARGET_SDK en el manifiesto ya compilado
  # (tools/android-binario). OJO: el target cambia el
  # comportamiento en ejecución —de borde a borde obligatorio, ámbitos de
  # almacenamiento, permiso de avisos—, y eso solo se ve en un teléfono.
  if [ "$plataforma" = android ]; then
    # `launchMode="singleTask"`: con el modo por omisión (`standard`), volver del
    # navegador o pulsar un documento CREA OTRA actividad encima en vez de llamar a
    # `onNewIntent` de la que ya corre —que es por donde el fork de Fyne entrega la URL
    # (`GoNativeActivity.onNewIntent`)—. Sin esto no llegan ni la vuelta del login ni
    # los enlaces entrantes, y se ven dos ventanas de la misma app.
    # Girar y redimensionar cambia también screenSize/screenLayout. El driver
    # recompone el lienzo con size.Event: TODAS las apps conservan su actividad,
    # incluida una sin imagen en imagen, en vez de recrearla al girar.
    # Y no solo al girar: abrir o cerrar un plegable y mandar la app a otra pantalla cambia
    # `density` y `colorMode`; ponerle a una tableta la funda con teclado, un ratón o el
    # modo escritorio, `keyboard`, `navigation` y `touchscreen`; y la letra del sistema,
    # `fontScale` y `fontWeightAdjustment`. Sin declararlos, Android recreaba la actividad y
    # se perdía lo que hubiera a medias. `locale` se queda fuera: con otro idioma sí toca
    # empezar de nuevo. El codificador de `fyne package` no conoce density, colorMode ni
    # fontWeightAdjustment y los calla (valen 0); los pone `aapt2 link` en el AAB, que es lo
    # único que se publica.
    libname="$(printf '%s' "$nombre" | sed 's/[^a-zA-Z0-9]/_/g')"
    esquemas_sec="$(esquemas_secciones "$dir")" || exit 1
    sesion_queries=""
    sesion_components=""
    # Sytue Office no tiene sesión que compartir (PLAN-EDICION-LOCAL §7.2): sin broker. Lo
    # suyo es compartir los ajustes de la edición entre sus apps (ajustes_queries); ML Kit,
    # si va, lo añade `tools/android-widgets --edicion local` al enlazar.
    if [ "$app" != demo ] && [ "$ARBOL" != cmd-local ]; then
      sesion_queries="$(herramienta_go android-sesion queries - --fyne "$FYNE" --package "$appid")"
      sesion_components="$(herramienta_go android-sesion components - --fyne "$FYNE" --package "$appid")"
    elif [ "$ARBOL" = cmd-local ]; then
      sesion_queries="$(ajustes_queries "$appid")"
      sesion_components="$(ajustes_proveedor "$appid")"
    fi
    # `fyne package` solo admite GoNativeActivity en el manifiesto que lee (rechaza
    # cualquier segunda `<activity>`, como SesionDesbloqueo, y su codificador binres es
    # anterior a `<queries>`). El manifiesto completo con `<queries>`, SesionProveedor y
    # SesionDesbloqueo va a `$ESCENARIO/android-$app.xml`, que `apk_a_aab` enlaza después
    # con el `aapt2 link --manifest` real (API 36).
    permisos_extra_xml=""
    for p in ${permisos_extra[@]+"${permisos_extra[@]}"}; do
      case "$p" in
      android.permission.SCHEDULE_EXACT_ALARM | android.permission.READ_EXTERNAL_STORAGE)
        permisos_extra_xml="${permisos_extra_xml}"$'\n\t'"<uses-permission android:name=\"$p\" android:maxSdkVersion=\"32\" />"
        ;;
      *)
        permisos_extra_xml="${permisos_extra_xml}"$'\n\t'"<uses-permission android:name=\"$p\" />"
        ;;
      esac
    done
    manifiesto_android() { # <queries> <components>
      cat <<XML
<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android"
	package="$appid"
	android:versionCode="$build"
	android:versionName="$version">

	<uses-permission android:name="android.permission.INTERNET" />
	<uses-permission android:name="android.permission.POST_NOTIFICATIONS" />$permisos_extra_xml$([ "$llamadas" != si ] || printf '\n\t<uses-feature android:name="android.hardware.camera" android:required="false" />\n\t<uses-feature android:name="android.hardware.microphone" android:required="false" />')
${1:+
$1}
	<application android:label="$nombre_icono" android:debuggable="false">
	<activity android:name="org.golang.app.GoNativeActivity"
		android:label="$nombre_icono"
		android:configChanges="orientation|keyboardHidden|uiMode|screenSize|smallestScreenSize|screenLayout|density|keyboard|navigation|touchscreen|fontScale|fontWeightAdjustment|colorMode"
		android:exported="true"
		android:launchMode="singleTask"
		android:theme="@android:style/Theme">
		<meta-data android:name="android.app.lib_name" android:value="$libname" />
		<intent-filter>
			<action android:name="android.intent.action.MAIN" />
			<category android:name="android.intent.category.LAUNCHER" />
		</intent-filter>
		<intent-filter>
			<action android:name="android.intent.action.VIEW" />
			<category android:name="android.intent.category.DEFAULT" />
			<category android:name="android.intent.category.BROWSABLE" />
			<data android:scheme="$esquema" />$(android_esquemas_extra "$esquemas_extra$esquemas_sec")
		</intent-filter>$(filtro_enlaces "$host_enlaces")$(filtro_documentos "$tipos")
	</activity>

	<receiver android:name="org.golang.app.FyneNotificationReceiver"
		android:exported="false" />$(receptor_avisos "$recordatorios")$(proveedor_avisos "$appid" "$avisos_puestos")
	<provider android:name="eu.sytue.nativo.Captura"
		android:authorities="$appid.sytue.captura"
		android:exported="false"
		android:grantUriPermissions="true" />$(servicio_de_avisos "$servicio_avisos")$(proveedor_documentos "$appid" "$documentos")$([ "$llamadas" != si ] || printf '\n\t<service android:name="eu.sytue.nativo.PantallaServicio" android:exported="false" />')$([ "$tarea_fondo" != si ] || printf '\n\t<service android:name="eu.sytue.nativo.TareaFondo" android:permission="android.permission.BIND_JOB_SERVICE" android:exported="false" />')$(receptor_tarea_fondo "$tarea_fondo")${2:+
$2}
	</application>
</manifest>
XML
    }
    manifiesto_android "" "" >"$dir/AndroidManifest.xml"
    manifiesto_android "$sesion_queries" "$sesion_components" >"$ESCENARIO/android-$app.xml"
  fi

  case "$plataforma" in
  linux | windows | macos)
    exe="$dir/$ejecutable"
    [ "$plataforma" = windows ] && exe="$exe.exe"
    (
      cd "$dir"
      case "$plataforma" in
      linux)
        # UN SOLO BINARIO PARA X11 Y WAYLAND, que elige al arrancar: sin etiqueta `x11`
        # ni `wayland`, el GLFW 3.4 del fork lleva las dos plataformas y Fyne escoge
        # (`forcePlatform`): Wayland nativo donde el compositor decora las ventanas
        # (KWin, wlroots), X11 por XWayland donde exige decorar en el cliente (GNOME), y
        # X11 fuera de Wayland; FYNE_PLATFORM=x11|wayland lo fuerza. En Plasma va por
        # Wayland nativo desde el fork .13 (hoy .14) (el alfa del framebuffer ya es opaco). Las etiquetas
        # `nowayland,novulkan` que llevaba esto eran de Gio y en Fyne no las lee nadie.
        # `-trimpath` por GOFLAGS: `fyne build` solo lo añade con --release.
        # `-buildmode=pie` también (FYP-06): sin él, el ejecutable sale `Type: EXEC`, sin
        # ASLR. Lo comprueba verificar_pie al publicarlo.
        etiquetas=()
        [ -z "$tienda_escritorio" ] || etiquetas=(--tags "$(etiquetas_go "$dir")")
        CC="$CC_DESTINO" GOFLAGS="-trimpath -buildmode=pie -ldflags=-s -ldflags=-w$(goflags_oauth)" CGO_ENABLED=1 GOOS=linux GOARCH="$arch" \
          compilar_fyne "$exe" ${etiquetas[@]+"${etiquetas[@]}"}
        ;;
      windows)
        # EXPORTADAS, no delante del `go build`: en Windows `fyne package`
        # RECOMPILA aunque reciba `--executable`, para enlazar el .syso con el
        # icono, y toma CC y GOARCH del entorno. Con las variables solo en esta
        # línea, su recompilación salía con el gcc nativo del runner ARM64 y moría
        # en «windows.h: No such file or directory» (release-desktop, v3.5.5); y
        # el .syso se habría escrito para arm64. El subshell las acota a esta app.
        #
        # `-l:libssp.a`: esa recompilación añade `-fstack-protector-strong
        # -D_FORTIFY_SOURCE=3` (build.go de la CLI), y el MinGW 10 de Debian no
        # trae `__stack_chk_fail` propio: sin libssp el enlazado de GLFW falla. El
        # nombre de fichero y no `-lssp`, porque `ld` preferiría `libssp.dll.a` y
        # el .exe pediría en Windows una libssp-0.dll que nadie instala.
        # GOFLAGS también: la recompilación de `fyne package` solo pone -trimpath y
        # -s -w con --release, y es su binario el que se publica. Sin `-s -w`, los
        # catorce .exe del bundle Sytue One pasan de 2 GiB sin comprimir y makensis
        # falla con error #12345 (límite de mmap de 32 bits de NSIS).
        goflags_windows="-trimpath -ldflags=-s -ldflags=-w$(goflags_oauth)"
        # shellcheck disable=SC2030,SC2031 # a propósito: el subshell acota el export a esta app
        export CC="$CC_DESTINO" CGO_ENABLED=1 GOOS=windows GOARCH=amd64 GOFLAGS="$goflags_windows" \
          CGO_LDFLAGS="-L$ESCENARIO/gl-diferido ${CGO_LDFLAGS:-} -l:libssp.a -ldelayimp"
        go build -tags "$(etiquetas_go "$dir")" -trimpath -ldflags "-s -w -H windowsgui$(ldflags_oauth)" -o "$exe" .
        ;;
      macos)
        # La variante de la Mac App Store, con su etiqueta: sin actualizador propio y con
        # el llavero, la carpeta compartida y el panel de abrir que valen dentro del sandbox.
        etiquetas=()
        [ -z "$tienda" ] || etiquetas=(--tags "tienda,$(etiquetas_go "$dir")")
        compilar_mac "$exe" ${etiquetas[@]+"${etiquetas[@]}"}
        ;;
      esac
      nombre_extra=()
      [ -z "$tienda_escritorio" ] || ! conjunto_activo "$dir" || nombre_extra=(--name "$nombre")
      "$CLI" package --tags "$(etiquetas_go "$dir")" "${comunes[@]}" ${nombre_extra[@]+"${nombre_extra[@]}"} --executable "$(basename "$exe")"
    )
    rm -f "$exe"
    ;;
  iossimulator)
    app_sim="$dir/$nombre.app"
    mkdir -p "$app_sim"
    (cd "$dir" && compilar_ios iphonesimulator "$app_sim/$ejecutable")
    plist_simulador "$dir" >"$app_sim/Info.plist"
    cp "$dir/$(sed -n 's/^[[:space:]]*Icon[[:space:]]*=[[:space:]]*"\(.*\)".*/\1/p' "$dir/FyneApp.toml" | head -1)" "$app_sim/Icon.png"
    ;;
  android | ios)
    # FUERA EL SYSROOT DEL ANFITRIÓN. Quien compile aquí puede venir de haber
    # hecho `source ~/fyne-sdk/entorno.sh` para el destino de Linux, y eso deja
    # `CGO_LDFLAGS` apuntando a las bibliotecas x86_64 del anfitrión. El clang
    # del NDK las coge y muere con «libGLESv2.so is incompatible with
    # aarch64linux», que no dice en ningún sitio que sobre una variable. Medido
    # en el piloto el 2026-09-21.
    unset CGO_CFLAGS CGO_LDFLAGS PKG_CONFIG_PATH PKG_CONFIG_LIBDIR PKG_CONFIG_SYSROOT_DIR

    # Aquí compila la herramienta: una .so por ABI dentro del paquete, que no se
    # puede pre-construir con `go build`.
    extra=()
    # `--certificate`: sin él la CLI deja CODE_SIGN_IDENTITY vacío en el proyecto que
    # genera. El perfil es el de ESTA app (su App ID), no uno para todas.
    if [ "$plataforma" = android ] && conjunto_activo "$dir"; then
      extra+=(--name "$nombre")
    fi
    if [ "$plataforma" = ios ]; then
      perfil_ios="${SYTUE_IOS_PROFILE:-}"
      [ -n "$perfil_ios" ] || perfil_ios="$(bash "$AQUI/apple-firma.sh" perfil "$appid")" || exit 1
      echo "   perfil: $perfil_ios"
      extra=(--profile "$perfil_ios" --certificate "$SYTUE_IOS_IDENTIDAD" --release)
      # Lo que la app lee en ejecución: con --release la CLI lee [Release], y lo que no
      # esté ahí se toma de [Development]. Lo hacía la recompilación con `fyne build`;
      # ahora va en el único compilado, el de `fyne package` (el último --metadata manda).
      for clave in esquema esquemas_extra client_id extensiones; do
        if valor="$(metadato "$dir" "$clave" Release)" || valor="$(metadato "$dir" "$clave" Development)"; then
          extra+=(--metadata "$clave=$valor")
        fi
      done
      # El host de `fyne package` no enlaza el puente WidgetKit: lo abre la app con
      # dlopen (apps/nucleo/widgets/notify_apple.go). Un tag anterior no sabe hacerlo y
      # publicaría unos widgets que nunca se actualizan: se para aquí.
      if [ -n "${SYTUE_WIDGET_PRODUCTOS:-}" ] && ! grep -q 'SYTUE_PUENTE_DLOPEN' "$RAIZ/apps/nucleo/widgets/notify_apple.go" 2>/dev/null; then
        echo "::error::este tag no abre el puente WidgetKit por dlopen (apps/nucleo/widgets/notify_apple.go): con fyne package sus widgets no se actualizarían. Empaqueta un tag posterior." >&2
        exit 1
      fi
    fi
    # SIN `--src`: en móvil la herramienta lo rechaza («parameter --source-dir is
    # currently not supported for mobile builds») y hay que estar EN el
    # directorio del paquete principal. Medido el 2026-09-21.
    # `-checklinkname=0`: `wlynxg/anet` (lo que pion usa para listar las interfaces de
    # red en Android, vía la llamada nativa de Rooms) enlaza por `//go:linkname` con
    # `net.zoneCache`, y Go 1.27 lo rechaza al enlazar («invalid reference to
    # net.zoneCache»). Medido en el ADR 0046. Va por GOFLAGS porque `fyne package` no
    # pasa `-ldflags` en móvil sin `--release`, y Go aplica GOFLAGS salvo que la orden
    # lo pise. Se quita cuando anet deje de hacerlo.
    #
    # PÁGINAS DE 16 KiB: Play las exige a toda app con target 35 o más (Android 15).
    # `fyne release` pondría este mismo enlazado; con `fyne package` hay que pedirlo, y
    # se verifica en la .so antes de armar el AAB (`tools/android-binario alineacion`).
    #
    # `-w`: sin el DWARF, que nadie lee y eran 17 MB en Drive. `-s` no puede ir aquí, porque la
    # CLI mira con `nm` los símbolos de la .so; los quita `apk_a_aab`. Todo en el MISMO
    # `-ldflags` y entre comillas, con los identificadores OAuth de Sytue Office: la CLI deja
    # GOFLAGS tal cual a su `go build`, y con dos entradas solo valdría la última.
    #
    # `--pack-dyn-relocs=android`: las relocalizaciones, en el formato compacto que Android
    # lee desde la API 23: las de Drive pasan de 4,8 MB a 0,9.
    entorno_movil=(GOFLAGS=)
    [ "$plataforma" = android ] &&
      entorno_movil=("GOFLAGS='-ldflags=-checklinkname=0 -w$(ldflags_oauth)'"
        "CGO_LDFLAGS=-Wl,-z,max-page-size=16384 -Wl,--pack-dyn-relocs=android")
    if [ "$plataforma" = ios ]; then
      # -trimpath como el resto de binarios: sin él, las rutas del Mac que compila
      # quedan dentro del ejecutable que va a la tienda.
      entorno_movil=(GOFLAGS=-trimpath "XCODE_XCCONFIG_FILE=$ESCENARIO/ios.xcconfig")
      ruta_ios="$PATH"
      if [ -n "$xcrun_ios_previo" ]; then
        entorno_movil+=("SYTUE_XCRUN_REAL=$xcrun_ios_previo")
        ruta_ios="$ESCENARIO/ios-xcrun:$ruta_ios"
      fi
      # La CLI pone su propio `-ldflags=-w` en la orden y pisa el de GOFLAGS: los
      # identificadores OAuth entran por el `go` de paso (escribir_go_oauth).
      if [ -n "${oauth_x[*]+x}" ]; then
        [ -x "$ESCENARIO/ios-go/go" ] || escribir_go_oauth "$ESCENARIO/ios-go"
        entorno_movil+=("SYTUE_GO_REAL=$(command -v go)" "SYTUE_OAUTH_LDFLAGS=$(ldflags_oauth)")
        ruta_ios="$ESCENARIO/ios-go:$ruta_ios"
      fi
      entorno_movil+=("PATH=$ruta_ios")
    fi
    (cd "$dir" && env "${entorno_movil[@]}" "$CLI" package --tags "$(etiquetas_go "$dir")" "${comunes[@]}" ${extra[@]+"${extra[@]}"})
    ;;
  esac

  # `fyne package` no tiene `-o`: deja el artefacto al lado del fuente con el
  # nombre de la app. Se recoge por glob y se renombra a la forma que el portal
  # sabe leer (`sytue-<producto>-<plataforma>…`, ver descargas.ts). En escritorio va
  # al ESCENARIO, no a `dist/`: de ahí sale el bundle, que es lo que se publica, y
  # `caja` es el sitio donde ese bundle junta lo de sus apps.
  b="$(bundle_de "$dir")"
  caja="$ESCENARIO/bundles/$b"
  case "$plataforma" in linux | windows | macos) mkdir -p "$caja" ;; esac
  case "$plataforma" in
  linux) producido="$(find "$dir" -maxdepth 1 -name '*.tar.xz' | head -1)"; destino="$ESCENARIO/${PREFIJO}$app-linux-$arch.tar.xz" ;;
  windows) producido="$(find "$dir" -maxdepth 1 -name '*.exe' | head -1)"; destino="$ESCENARIO/${PREFIJO}$app-windows-amd64.exe" ;;
  macos) producido="$(find "$dir" -maxdepth 1 -name '*.app' | head -1)"; destino="$ESCENARIO/${PREFIJO}$app-macos-universal.app" ;;
  # El APK es un paso intermedio: lo que se publica es el AAB, que sale de él más abajo.
  android) producido="$(find "$dir" -maxdepth 1 -name '*.apk' | head -1)"; destino="$ESCENARIO/${PREFIJO}$app-android.apk" ;;
  # `fyne package` deja un .app (el .ipa es de `fyne release`): se recoge lo que haya y
  # más abajo sale SIEMPRE un .ipa, que es lo único que acepta App Store Connect.
  ios) producido="$(find "$dir" -maxdepth 1 \( -name '*.ipa' -o -name '*.app' \) | head -1)"; destino="$ESCENARIO/${PREFIJO}$app-ios.${producido##*.}" ;;
  iossimulator) producido="$app_sim"; destino="$SALIDA/${PREFIJO}$app-iossimulator.app" ;;
  esac
  [ -n "$producido" ] && [ -e "$producido" ] || {
    echo "::error::fyne package terminó bien y no dejó ningún artefacto en $dir" >&2
    exit 1
  }
  rm -rf "$destino"
  mv "$producido" "$destino"
  rm -f "$dir/AndroidManifest.xml"

  # --- QUE LAS DEMÁS APPS PUEDAN ABRIR ESTA -------------------------------------
  # El esquema ya está dentro del paquete en Android (el manifiesto de arriba). En
  # los otros tres destinos la herramienta no lo escribe, así que se añade al
  # artefacto ya construido, que es donde el sistema lo lee.
  case "$plataforma" in
  linux)
    # El .desktop del tar.xz sale con `Exec=<binario>` y sin MimeType, así que el
    # escritorio no sabe que este programa atiende `esquema://`. Se le añade el
    # manejador y el `%u` que le pasa la URL al abrirlo.
    reempaque="$(mktemp -d)"
    tar -xf "$destino" -C "$reempaque"
    entrada="$(find "$reempaque" -name '*.desktop' | head -1)"
    [ -n "$entrada" ] || {
      echo "::error::el tar.xz de $app no trae ningún .desktop: no se podría registrar el esquema." >&2
      exit 1
    }
    # Y los tipos de documento de «Abrir con» van en la MISMA línea: `MimeType` es
    # una sola clave y una segunda la pisaría. `%U` sirve para los dos, porque el gestor
    # de ficheros le pasa la ruta o `file://…`, y los dos los entiende `sesion`.
    # `%U` y no `%u`: con varios ficheros seleccionados, el gestor los pasa todos.
    esquemas_sec="$(esquemas_secciones "$dir")" || exit 1
    sed -i.bak "s|^Exec=.*|Exec=$ejecutable %U|" "$entrada" && rm -f "$entrada.bak"
    printf 'MimeType=x-scheme-handler/%s;%s%s%s\n' "$esquema" \
      "$(for e in $esquemas_sec; do printf 'x-scheme-handler/%s;' "$e"; done)" \
      "$(for e in $esquemas_extra; do printf 'x-scheme-handler/%s;' "$e"; done)" \
      "$(printf '%s' "$tipos" | tr '\n' ';' | sed 's/;*$/;/;s/^;$//')" >>"$entrada"
    # El Makefile de la CLI no viaja: el bundle trae su `instalar.sh`, que no pide
    # `make` (no viene en muchos escritorios) y registra las catorce apps de una vez.
    icono="$(find "$reempaque" -path '*/share/pixmaps/*' -type f | head -1)"
    # El binario va en <ejecutable>/usr/local/bin/ dentro del paquete (o en usr/bin
    # si el runner no tiene /usr/local): se busca, no se supone.
    binario="$(find "$reempaque" -path '*/bin/*' -type f | head -1)"
    [ -n "$icono" ] && [ -n "$binario" ] || {
      echo "::error::el tar.xz de $app no trae icono o ejecutable" >&2; exit 1; }
    # Suelo de glibc: hay DOS runners (Debian 12 cruzando desde ARM64 → glibc 2.36;
    # Ubuntu 24.04 nativo en AMD64 → 2.39) y el guardián de arquitectura no ve la
    # diferencia. Que el runner que gane la carrera no decida dónde arranca la app:
    # Debian 12 / Ubuntu 22.04 son el suelo. Nativo en Ubuntu 24.04 exigiría 2.38 (GLFW
    # usa -D_GNU_SOURCE → __isoc23_strtol): por eso release-desktop corre en node:24-bookworm.
    # El objdump NATIVO de un runner ARM64 no lee ELF x86-64 («file format not
    # recognized») y, con pipefail, el grep vacío mataba el guion sin decir nada
    # (release-desktop v3.5.12, Linux): se usa el del compilador cruzado si está,
    # y si no se puede leer se avisa en vez de morir.
    cruzado=x86_64-linux-gnu-objdump
    [ "$arch" != arm64 ] || cruzado=aarch64-linux-gnu-objdump
    lector="$(command -v "$cruzado" || command -v objdump || true)"
    glibc=""
    [ -z "$lector" ] || glibc="$("$lector" -T "$binario" 2>/dev/null |
      grep -oE 'GLIBC_[0-9]+\.[0-9]+' | sort -uV | tail -1 || true)"
    case "$glibc" in
      "") echo "::warning::no se pudo leer la versión de glibc que exige $destino (lector: ${lector:-ninguno})" >&2 ;;
      GLIBC_2.3[7-9]|GLIBC_2.[4-9][0-9])
        # SYTUE_PARA_ESTE_EQUIPO=1 es un paquete para instalarlo en el equipo que lo compila
        # (`./sytue-deploy --mode sytue-office` en sytue-suite): arranca aquí, que es lo que
        # importa, y no se publica. Ningún workflow lo pone (lo vigila tools/pruebasfyne).
        if [ "${SYTUE_PARA_ESTE_EQUIPO:-}" = 1 ]; then
          echo "  glibc mínima: ${glibc#GLIBC_} (solo para este equipo: no se publica)"
        else
          echo "::error::$destino exige $glibc: no arranca en Debian 12 / Ubuntu 22.04. ¿Se compiló nativo en Ubuntu 24.04?" >&2
          exit 1
        fi ;;
      *) echo "  glibc mínima: ${glibc#GLIBC_}" ;;
    esac
    if [ -n "$tienda_escritorio" ]; then
      # TIENDAS DE LINUX (Flathub y Snap): un paquete por app de las siete, con
      # el .desktop nombrado por su AppStream RDNN (`eu.sytue.<app>.desktop`), el
      # icono en hicolor/512x512/apps y el manifiesto AppStream MetaInfo.
      raiz_t="$ESCENARIO/linux-tienda/$app/${PREFIJO}$app"
      mkdir -p "$raiz_t/bin" "$raiz_t/share/applications" "$raiz_t/share/pixmaps" \
        "$raiz_t/share/icons/hicolor/512x512/apps" "$raiz_t/share/metainfo"
      cp "$binario" "$raiz_t/bin/$ejecutable"
      desktop_t="$raiz_t/share/applications/$appid.desktop"
      cp "$entrada" "$desktop_t"
      sed -i.bak "s|^Name=.*|Name=$nombre|; s|^Icon=.*|Icon=$appid|" "$desktop_t" && rm -f "$desktop_t.bak"
      grep -q '^Categories=' "$desktop_t" || printf 'Categories=%s\n' "$(categoria_linux "$app")" >>"$desktop_t"
      grep -q '^StartupWMClass=' "$desktop_t" || printf 'StartupWMClass=%s\n' "$ejecutable" >>"$desktop_t"
      cp "$dir/Icon.png" "$raiz_t/share/icons/hicolor/512x512/apps/$appid.png"
      cp "$dir/Icon.png" "$raiz_t/share/pixmaps/$appid.png"
      metainfo="$FYNE/linux/metainfo/$appid.metainfo.xml"
      if [ -f "$metainfo" ]; then
        cp "$metainfo" "$raiz_t/share/metainfo/$appid.metainfo.xml"
        if [ "$version" != 0.0.0 ]; then
          fecha_rel="$(date -u +%Y-%m-%d)"
          sed -i.bak "s|<release version=\"[^\"]*\" date=\"[^\"]*\"|<release version=\"$version\" date=\"$fecha_rel\"|" "$raiz_t/share/metainfo/$appid.metainfo.xml" && rm -f "$raiz_t/share/metainfo/$appid.metainfo.xml.bak"
        fi
      fi
      if grep -q '^application/vnd\.sytue\.' <<<"$tipos"; then
        mkdir -p "$raiz_t/share/mime/packages"
        mime_office >"$raiz_t/share/mime/packages/$appid.xml"
      fi
      desktop_integracion "$dir" "$desktop_t" "$raiz_t/share"
      destino_t="$SALIDA/${PREFIJO}$app-$(sufijo linux-tienda)"
      rm -f "$destino_t"
      tar -C "$ESCENARIO/linux-tienda/$app" -cJf "$destino_t" "${PREFIJO}$app"
      destino="$destino_t"
    else
      # AL BUNDLE, cada cosa donde la busca `instalar.sh`: el programa en bin/, su
      # entrada del menú (con el esquema y los tipos de arriba) y su icono.
      mkdir -p "$caja/sytue-$b/bin" "$caja/sytue-$b/share/applications" "$caja/sytue-$b/share/pixmaps"
      cp "$binario" "$caja/sytue-$b/bin/$ejecutable"
      cp "$entrada" "$caja/sytue-$b/share/applications/"
      cp "$icono" "$caja/sytue-$b/share/pixmaps/"
      if grep -q '^application/vnd\.sytue\.' <<<"$tipos"; then
        mkdir -p "$caja/sytue-$b/share/mime/packages"
        mime_office >"$caja/sytue-$b/share/mime/packages/sytue-office.xml"
      fi
      desktop_integracion "$dir" "$caja/sytue-$b/share/applications/$(basename "$entrada")" "$caja/sytue-$b/share"
    fi
    rm -rf "$reempaque"
    ;;
  macos | ios | iossimulator)
    # El esquema, los tipos de documento y los permisos, en el Info.plist del bundle
    # (`plist_apple`). Un .ipa (iOS con `--release`) sale YA FIRMADO: se abre, se edita su .app y se
    # vuelve a firmar al final con los derechos que la plantilla de la CLI no pone
    # (`firmar_ipa`). Sin esto el IPA salía sin esquema, sin las descripciones de los
    # permisos —y iOS mata la app al pedir el micrófono— y sin los Universal Links.
    bundle_ios="$destino"
    ipa_abierto=""
    if [ "$plataforma" = ios ]; then
      ipa_abierto="$(mktemp -d)"
      if [ "${destino##*.}" = ipa ]; then
        unzip -q "$destino" -d "$ipa_abierto"
      else
        # El .app firmado por xcodebuild, a la forma de un IPA: Payload/<Nombre>.app.
        mkdir "$ipa_abierto/Payload"
        mv "$destino" "$ipa_abierto/Payload/$nombre.app"
      fi
      bundle_ios="$(find "$ipa_abierto/Payload" -maxdepth 1 -name '*.app' | head -1)"
      destino="$SALIDA/${PREFIJO}$app-ios.ipa"
    fi
    plist="$destino/Contents/Info.plist"
    [ "$plataforma" = macos ] || plist="$bundle_ios/Info.plist"
    if [ -f "$plist" ]; then
      recursos="$bundle_ios"
      [ "$plataforma" != macos ] || recursos="$destino/Contents/Resources"
      plist_apple "$plataforma" "$dir" "$plist" "$recursos" || exit 1
      # El manifiesto de privacidad (apps/fyne/xcode/<app>/PrivacyInfo.xcprivacy, de
      # tools/generar-xcode), el mismo que pone el proyecto de Xcode: en la raíz del .app de iOS y en
      # Contents/Resources del de macOS, que es `recursos`. Antes de volver a firmar.
      #
      # Un tag anterior a los manifiestos (v3.25.1 y antes) no los trae: release-desktop
      # despachado desde main con `inputs.ref` usa ESTE script con las fuentes del tag, y
      # el `cp` sin más tumbaba la entrega entera (2026-11-25, «PrivacyInfo.xcprivacy: No
      # such file or directory»). Ese tag sale como salió entonces, sin manifiesto, con un
      # aviso; uno que sí lo tiene y no lo puede copiar sigue parando.
      if [ "$app" != demo ]; then
        manifiesto="$FYNE/xcode/$app/PrivacyInfo.xcprivacy"
        if [ -f "$manifiesto" ]; then
          cp "$manifiesto" "$recursos/PrivacyInfo.xcprivacy" || exit 1
          # Sytue Office (`cmd-local`) no tiene cuenta ni recoge datos: conserva las APIs
          # accedidas pero vacía NSPrivacyCollectedDataTypes para no contradecir su ficha.
          if [ "${ARBOL:-cmd}" = cmd-local ]; then
            /usr/libexec/PlistBuddy -c "Delete :NSPrivacyCollectedDataTypes" "$recursos/PrivacyInfo.xcprivacy" >/dev/null 2>&1 || true
            /usr/libexec/PlistBuddy -c "Add :NSPrivacyCollectedDataTypes array" "$recursos/PrivacyInfo.xcprivacy" >/dev/null 2>&1 || true
          fi
        else
          echo "::warning::$app: este tag no trae PrivacyInfo.xcprivacy (anterior a los manifiestos); se empaqueta sin él" >&2
        fi
      fi
      # La CLI no copia el cumplimiento de exportación del proyecto de Xcode.
      # La misma declaración autorizada llega al artefacto ANTES de volver a firmarlo.
      if [ "$plataforma" = ios ] || [ -n "$tienda" ]; then
        copiar_cifrado_apple "$FYNE/xcode/Info-$plataforma.plist" "$plist" || exit 1
      fi
      [ -z "$ipa_abierto" ] || firmar_ipa "$ipa_abierto" "$bundle_ios" "$destino" "$appid" "$host_enlaces" "$dir"
      # macOS con Developer ID (`SYTUE_MACOS_IDENTIDAD`): runtime endurecido, que es lo que
      # pide la notarización, y con él los derechos de micrófono y cámara, sin los que
      # macOS niega los dos en silencio aunque la persona diga que sí. Sin identidad, el
      # .app sale como siempre (sin endurecer, y ahí no hacen falta).
      if [ -n "$tienda" ]; then
        # La Mac App Store: sandbox, perfil embebido y certificado de distribución.
        firmar_tienda "$destino" "$dir" "$appid"
      elif [ "$plataforma" = macos ] && [ -n "${SYTUE_MACOS_IDENTIDAD:-}" ]; then
        derechos="$(mktemp)"
        chmod -R u+rwX,go+rX "$destino"
        if [ "$app" != demo ]; then
          # App Group y Keychain de la suite son derechos restringidos fuera de la tienda:
          # piden un perfil Developer ID (MAC_APP_DIRECT) que los autorice, dentro del .app.
          perfil="$(bash "$AQUI/apple-firma.sh" perfil-ruta "$appid" developerid)" || exit 1
          grupos_sesion_apple || exit 1
          equipo="${GRUPO_LLAVERO_SUITE%%.*}"
          derechos_sesion "$dir" "$equipo" developerid >"$derechos" || exit 1
          grupo_perfil="$GRUPO_CONTENEDOR_SUITE"
          bash "$AQUI/apple-firma.sh" verificar-perfil-grupo "$perfil" "$appid" developerid "$grupo_perfil" "" "$GRUPO_LLAVERO_SUITE" "$derechos" || exit 1
          install -m 0644 "$perfil" "$destino/Contents/embedded.provisionprofile"
          incorporar_widgets_apple "$destino" "$dir" developerid "$SYTUE_MACOS_IDENTIDAD" || exit 1
        else
          # Sin el interruptor, la firma de siempre: sin perfil y solo los derechos de las
          # llamadas. La sesión se queda en el llavero de cada app (compartido_darwin.go
          # mira en tiempo de ejecución si la firma trae el grupo de la suite).
          {
            printf '<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">\n<plist version="1.0"><dict>\n'
            [ "$llamadas" != si ] || printf '\t<key>com.apple.security.device.audio-input</key><true/>\n\t<key>com.apple.security.device.camera</key><true/>\n'
            [ "$(metadato "$dir" fototeca)" != si ] || printf '\t<key>com.apple.security.personal-information.photos-library</key><true/>\n'
            printf '</dict></plist>\n'
          } >"$derechos"
        fi
        ! command -v xattr >/dev/null 2>&1 || xattr -cr "$destino"
        codesign_sellado -f -s "$SYTUE_MACOS_IDENTIDAD" --options runtime --timestamp --entitlements "$derechos" "$destino"
        rm -f "$derechos"
        codesign --verify --strict "$destino" || {
          echo "::error::la firma Developer ID de $destino no verifica." >&2
          exit 1
        }
        verificar_permisos_apple "$destino" || exit 1
        # Sin tubería hacia `grep -q`: con pipefail, grep corta al primer acierto y
        # el acierto sale como fallo (ci-sin-azar-test.sh).
        [ "$llamadas" != si ] || grep -q 'device.audio-input' <<<"$(codesign -d --entitlements - "$destino" 2>/dev/null)" || {
          echo "::error::$destino firmado sin el derecho de micrófono: la llamada no oiría a nadie." >&2
          exit 1
        }
      fi
    else
      echo "::error::$destino no trae Info.plist: ni esquema, ni permisos, ni enlaces." >&2
      exit 1
    fi
    ;;
  esac

  # iOS es el único destino cuyo contenido no es un binario de Go legible desde
  # aquí (el ejecutable va dentro del bundle firmado): se verifica al instalarlo.
  if [ "$plataforma" != ios ]; then
    esperada="$arch"
    # En el universal de macOS el GOARCH grabado es el de una de las dos mitades;
    # quien manda es `lipo`, que ve las dos.
    if [ "$plataforma" = iossimulator ]; then
      # Firma AD HOC después de tocar el plist: el Simulador la exige y no mira quién firma.
      codesign -f -s - "$destino" >/dev/null
      verificar_arquitectura "$destino/$ejecutable" arm64
    elif [ "$plataforma" = macos ]; then
      archs="$(lipo -archs "$destino/Contents/MacOS/"* 2>/dev/null | tr ' ' '\n' | sort | tr '\n' ' ')"
      [ "$archs" = "arm64 x86_64 " ] || {
        echo "::error::$destino no es universal: lipo ve «$archs» y se declaró arm64 + x86_64." >&2
        exit 1
      }
      echo "  arquitectura verificada: universal (arm64 + x86_64)"
    else
      verificar_arquitectura "$destino" "$esperada"
      if [ "$plataforma" = linux ] && [ -f "$destino" ]; then
        verificar_pie "$destino" || exit 1
      fi
    fi
  fi

  # --- ANDROID: verificar el paquete, no fiarse de que la orden saliera en 0 ----
  # Tres cosas que solo se ven mirando dentro del APK, y las tres se han roto ya
  # en la cadena anterior: que el deep link esté declarado (si no, ninguna app
  # abre a esta y nadie se entera hasta que alguien pulsa un enlace), que no pida
  # permisos que nadie ha justificado, y que la biblioteca que la actividad busca
  # sea la que está dentro (si no, arranca y se cierra).
  if [ "$plataforma" = android ]; then
    aapt2="$AAPT2"
    if [ -n "$aapt2" ] && [ -x "$aapt2" ]; then
      manifiesto="$("$aapt2" dump xmltree --file AndroidManifest.xml "$destino" 2>/dev/null || true)"
      [ -z "$host_enlaces" ] || grep -q "\"$host_enlaces\"" <<<"$manifiesto" || {
        echo "::error::$destino no declara el App Link de $host_enlaces: los enlaces de reunión no abrirían la app." >&2
        exit 1
      }
      grep -q "\"$esquema\"" <<<"$manifiesto" || {
        echo "::error::$destino no declara el esquema $esquema: ninguna otra app podría abrirla." >&2
        exit 1
      }
      # Compartir la pantalla: sin el servicio de tipo mediaProjection declarado, Android
      # lanza una excepción al pulsar el botón. El permiso lo pide un fragmento
      # (PantallaPermiso), no una actividad: la CLI de Fyne solo empaqueta la
      # GoNativeActivity y rechaza cualquier otra.
      [ "$llamadas" != si ] || grep -q '"eu.sytue.nativo.PantallaServicio"' <<<"$manifiesto" || {
        echo "::error::$destino no declara PantallaServicio: compartir la pantalla fallaría." >&2
        exit 1
      }
      # POST_NOTIFICATIONS es el de los avisos de Android 13+: sin él el sistema se los
      # calla sin error (`escritorio.PrepararAvisos` lo pide en tiempo de ejecución).
      pedidos="$(permisos_pedidos <<<"$manifiesto")"
      justificados="$(printf '%s\n' android.permission.INTERNET android.permission.POST_NOTIFICATIONS ${permisos_extra[@]+"${permisos_extra[@]}"} | sort -u | tr '\n' ' ')"
      [ "$pedidos" = "$justificados" ] || {
        echo "::error::$destino pide «$pedidos» y lo único justificado es «$justificados»." >&2
        echo "  Los permisos «por si acaso» están prohibidos (encargo v4 §4)." >&2
        exit 1
      }
      # El volcado de aapt2 pone el nombre del meta-dato en una línea y su valor
      # en la SIGUIENTE, y las dos llevan `Raw: "…"`: un `sed` de una línea coge
      # el nombre («android.app.lib_name») y busca una .so que no existe.
      lib="$(awk '/"android\.app\.lib_name"/ {v=1; next}
                  v && /:value/ { sub(/.*Raw: "/, ""); sub(/".*/, ""); print; exit }' <<<"$manifiesto")"
      [ -n "$lib" ] || {
        echo "::error::$destino no declara android.app.lib_name." >&2
        exit 1
      }
      unzip -Z1 "$destino" "lib/arm64-v8a/lib$lib.so" >/dev/null 2>&1 || {
        echo "::error::$destino busca lib$lib.so y dentro no está: la actividad arrancaría y se cerraría." >&2
        exit 1
      }
      echo "  esquema $esquema, solo los permisos justificados y lib$lib.so comprobados"
    else
      echo "::error::sin aapt2 no se puede comprobar el esquema ni los permisos de $destino." >&2
      exit 1
    fi
    aab="$SALIDA/${PREFIJO}$app-$(sufijo android-sin-firmar)"
    # Los servicios en primer plano y su tipo (FOREGROUND_SERVICE_TYPE_*): specialUse el
    # de avisos del Hub, mediaProjection el de compartir la pantalla de Rooms.
    servicios_fg=""
    [ -z "$servicio_avisos" ] || servicios_fg="eu.sytue.nativo.Avisos:0x40000000"
    [ "$llamadas" != si ] || servicios_fg="$servicios_fg eu.sytue.nativo.PantallaServicio:0x20"
    apk_a_aab "$destino" "$aab" "$lib" "$servicios_fg" "$pip" "$ESCENARIO/android-$app.xml" "$dir"
    verificar_aab "$aab" "$appid" "$esquema" "$servicios_fg" "$documentos" "$pip"
    rm -f "$destino"
    destino="$aab"
  fi

  # --- WINDOWS: lo de esta app en el instalador de su bundle ---------------------
  # En Windows un esquema de URL es una clave del registro, no un metadato del
  # ejecutable, así que sin instalador las apps no se pueden llamar entre sí. El del
  # bundle (NSIS, se arma después del bucle) pone todas las suyas; aquí se deja el
  # ejecutable en la caja y lo que el instalador hace con él, al instalar y al quitar.
  if [ "$plataforma" = windows ] && [ -n "$tienda_escritorio" ]; then
    # MICROSOFT STORE (Win32) Y WINGET: un instalador NSIS por cada una de las
    # siete apps, firmado con Azure Artifact Signing, silencioso (`/S`) y con su
    # entrada ARP completa en HKCU (`DisplayName`, `Publisher`, `DisplayVersion`,
    # `UninstallString`, `QuietUninstallString`) para que Store y WinGet lo reconozcan.
    caja_t="$ESCENARIO/windows-tienda/$app"
    mkdir -p "$caja_t"
    cp "$destino" "$caja_t/$ejecutable.exe"
    opengl32_diferida "$caja_t/$ejecutable.exe" || exit 1
    esquemas_sec="$(esquemas_secciones "$dir")" || exit 1
    desinstalar="Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\$appid"
    publicado_t="$SALIDA/${PREFIJO}$app-$(sufijo windows-tienda)"
    rm -f "$publicado_t"
    firmar_desinstalador=""
    if [ -n "$FIRMAR_WIN" ]; then
      bash "$FIRMAR_WIN" firmar "$caja_t/$ejecutable.exe"
      firmar_desinstalador="!uninstfinalize 'bash \"$FIRMAR_WIN\" firmar \"%1\"' = 0"
    fi
    nsi_t="$caja_t/app.nsi"
    cat >"$nsi_t" <<NSI
Unicode true
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"
RequestExecutionLevel user
ManifestDPIAware true
SetCompressor /SOLID lzma
Name "$nombre"
OutFile "$publicado_t"
InstallDir "\$LOCALAPPDATA\\Programs\\$nombre"
InstallDirRegKey HKCU "$desinstalar" "InstallLocation"
BrandingText "Sytue"
$firmar_desinstalador
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Spanish"

Section "Instalar"
  SetOutPath "\$INSTDIR"
  Delete "\$INSTDIR\\$ejecutable.exe.viejo"
  Rename "\$INSTDIR\\$ejecutable.exe" "\$INSTDIR\\$ejecutable.exe.viejo"
  File "/oname=$ejecutable.exe" "$caja_t/$ejecutable.exe"
  Delete /REBOOTOK "\$INSTDIR\\$ejecutable.exe.viejo"
  CreateShortCut "\$SMPROGRAMS\\$nombre.lnk" "\$INSTDIR\\$ejecutable.exe"
$(for s in "$esquema" $esquemas_sec; do
      printf '  WriteRegStr HKCU "Software\\Classes\\%s" "" "URL:%s"\n' "$s" "$nombre"
      printf '  WriteRegStr HKCU "Software\\Classes\\%s" "URL Protocol" ""\n' "$s"
      printf '  WriteRegStr HKCU "Software\\Classes\\%s\\DefaultIcon" "" "$INSTDIR\\%s.exe,0"\n' "$s" "$ejecutable"
      printf '  WriteRegStr HKCU "Software\\Classes\\%s\\shell\\open\\command" "" %s\n' "$s" "'\"\$INSTDIR\\$ejecutable.exe\" \"%1\"'"
    done)
$(nsis_registro_app "$dir" "$appid" "$nombre" "$ejecutable" "$extensiones" "$esquemas_extra")
  WriteRegStr HKCU "Software\\Classes\\AppUserModelId\\$appid" "DisplayName" "$nombre"
$(nsis_mesa "$ESCENARIO/mesa")
  WriteRegStr HKCU "$desinstalar" "DisplayName" "$nombre"
  WriteRegStr HKCU "$desinstalar" "Publisher" "Sytue Projects, S.L."
  WriteRegStr HKCU "$desinstalar" "DisplayIcon" "\$INSTDIR\\$ejecutable.exe,0"
  WriteRegStr HKCU "$desinstalar" "UninstallString" '"\$INSTDIR\\Desinstalar.exe"'
  WriteRegStr HKCU "$desinstalar" "QuietUninstallString" '"\$INSTDIR\\Desinstalar.exe" /S'
  WriteRegStr HKCU "$desinstalar" "DisplayVersion" "$version"
  WriteRegStr HKCU "$desinstalar" "InstallLocation" "\$INSTDIR"
  WriteRegStr HKCU "$desinstalar" "URLInfoAbout" "https://sytue.eu"
  WriteRegDWORD HKCU "$desinstalar" "NoModify" 1
  WriteRegDWORD HKCU "$desinstalar" "NoRepair" 1
  WriteUninstaller "\$INSTDIR\\Desinstalar.exe"
SectionEnd

Section "Uninstall"
  Delete "\$INSTDIR\\$ejecutable.exe"
  Delete "\$INSTDIR\\$ejecutable.exe.viejo"
  Delete "\$SMPROGRAMS\\$nombre.lnk"
$(for s in "$esquema" $esquemas_sec; do
      printf '  DeleteRegKey HKCU "Software\\Classes\\%s"\n' "$s"
    done)
  DeleteRegKey HKCU "Software\\Classes\\AppUserModelId\\$appid"
$(nsis_quitar_registro_app "$dir" "$appid" "$nombre" "$ejecutable" "$extensiones" "$esquemas_extra")
$(nsis_quitar_mesa)
  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
  Delete "\$INSTDIR\\Desinstalar.exe"
  RMDir "\$INSTDIR"
  DeleteRegKey HKCU "$desinstalar"
SectionEnd
NSI
    makensis -V2 "$nsi_t"
    [ -z "$FIRMAR_WIN" ] || bash "$FIRMAR_WIN" firmar "$publicado_t"
    destino="$publicado_t"
  elif [ "$plataforma" = windows ]; then
    cp "$destino" "$caja/$ejecutable.exe"
    # El que se publica es el que recompiló `fyne package`: se mira ese.
    opengl32_diferida "$caja/$ejecutable.exe" || exit 1
    [ -f "$caja/icono" ] || printf '%s.exe' "$ejecutable" >"$caja/icono"
    # La que da nombre al bundle (`sytue-one` es el Hub) pone el icono de su entrada en
    # «Aplicaciones instaladas»; si no hay ninguna, la primera.
    [ "$esquema" != "sytue-$b" ] || printf '%s.exe' "$ejecutable" >"$caja/icono"
    cat >>"$caja/instalar.nsh" <<NSI
  ; --- $nombre ($esquema://) ---
  ; Lo que dejó su instalador SUELTO (uno por app, hasta que llegaron los bundles), en
  ; silencio y antes de escribir nada: quita sus claves y su carpeta, y así no quedan dos.
  ReadRegStr \$0 HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\$appid" "UninstallString"
  \${If} \$0 != ""
    \${GetParent} \$0 \$1
    ExecWait '"\$0" /S _?=\$1'
    Delete "\$0"
    RMDir "\$1"
    SetOutPath "\$INSTDIR"
  \${EndIf}
  ; Un ejecutable EN USO no se puede sobrescribir, pero sí renombrar: se aparta el viejo
  ; y se pone el nuevo al lado. Así el Hub pone al día las demás apps en silencio (/S)
  ; aunque estén abiertas, que siguen con el viejo hasta cerrarse.
  Delete "\$INSTDIR\\$ejecutable.exe.viejo"
  Rename "\$INSTDIR\\$ejecutable.exe" "\$INSTDIR\\$ejecutable.exe.viejo"
  File "/oname=$ejecutable.exe" "$caja/$ejecutable.exe"
  Delete /REBOOTOK "\$INSTDIR\\$ejecutable.exe.viejo"
  CreateShortCut "\$SMPROGRAMS\\$nombre.lnk" "\$INSTDIR\\$ejecutable.exe"
  ; EL PROTOCOLO: es lo que permite que otra app de la suite abra esta con
  ; $esquema://…  Va en HKCU porque el instalador es por usuario (sin UAC).
  WriteRegStr HKCU "Software\\Classes\\$esquema" "" "URL:$nombre"
  WriteRegStr HKCU "Software\\Classes\\$esquema" "URL Protocol" ""
  WriteRegStr HKCU "Software\\Classes\\$esquema\\DefaultIcon" "" "\$INSTDIR\\$ejecutable.exe,0"
  WriteRegStr HKCU "Software\\Classes\\$esquema\\shell\\open\\command" "" '"\$INSTDIR\\$ejecutable.exe" "%1"'
$(nsis_registro_app "$dir" "$appid" "$nombre" "$ejecutable" "$extensiones" "$esquemas_extra")
  ; LA AUMID: una app sin paquete no puede enseñar toasts con un identificador que
  ; Windows no conoce, y los avisos (los de Fyne y los que llevan clic en
  ; apps/nucleo/sistema/escritorio) usan el de la app. Es lo que registra también
  ; ToastNotificationManagerCompat para las apps Win32, sin acceso directo con AUMID.
  WriteRegStr HKCU "Software\\Classes\\AppUserModelId\\$appid" "DisplayName" "$nombre"
NSI
    cat >>"$caja/quitar.nsh" <<NSI
  Delete "\$INSTDIR\\$ejecutable.exe"
  Delete "\$INSTDIR\\$ejecutable.exe.viejo"
  Delete "\$SMPROGRAMS\\$nombre.lnk"
  DeleteRegKey HKCU "Software\\Classes\\$esquema"
  DeleteRegKey HKCU "Software\\Classes\\AppUserModelId\\$appid"
$(nsis_quitar_registro_app "$dir" "$appid" "$nombre" "$ejecutable" "$extensiones" "$esquemas_extra")
NSI
  fi

  # macOS: el .app, a la caja de su bundle con el nombre de la app, que es lo que el
  # Finder enseña en /Aplicaciones y en el Dock. El nombre del portal lo lleva el .dmg.
  if [ -n "$tienda" ]; then
    # LA MAC APP STORE: un .pkg POR APP, firmado con el certificado de INSTALADOR (no con
    # el de la app). Dentro va el .app con el nombre que verá el Finder, a /Applications.
    mkdir -p "$ESCENARIO/tienda/$app"
    mv "$destino" "$ESCENARIO/tienda/$app/$nombre.app"
    destino="$SALIDA/${PREFIJO}$app-$(sufijo macappstore)"
    rm -f "$destino"
    productbuild --component "$ESCENARIO/tienda/$app/$nombre.app" /Applications \
      --sign "$SYTUE_MAS_INSTALADOR" "$destino" >/dev/null
    firma_pkg="$(pkgutil --check-signature "$destino" 2>&1)" || {
      echo "::error::$destino no va firmado: $firma_pkg" >&2
      exit 1
    }
    grep -qF "$SYTUE_MAS_INSTALADOR" <<<"$firma_pkg" || {
      echo "::error::$destino no lo firma «$SYTUE_MAS_INSTALADOR»: $firma_pkg" >&2
      exit 1
    }
  elif [ "$plataforma" = macos ]; then
    rm -rf "$caja/$nombre.app"
    mv "$destino" "$caja/$nombre.app"
    destino="$caja/$nombre.app"
  fi

  echo "✓ $destino"
done

# --- LOS BUNDLES: lo único que se publica en escritorio --------------------------
case "$plataforma" in linux | windows | macos)
  for caja in "$ESCENARIO"/bundles/*/; do
    # La Mac App Store no lleva bundles: su .pkg por app ya está en `dist/`.
    [ -z "$tienda" ] || break
    # Las tiendas de Windows y Linux tampoco llevan bundles: cada app ya está en `dist/`.
    [ -z "$tienda_escritorio" ] || break
    caja="${caja%/}"
    b="$(basename "$caja")"
    nb="$(nombre_bundle "$b")"
    publicado="$SALIDA/sytue-$b-$(sufijo "$plataforma")"
    rm -rf "$publicado"
    case "$plataforma" in
    linux)
      # Paquete nativo .deb para Ubuntu y Debian, con la misma disposición bajo /usr
      # que instalar.sh aplica en su prefijo (binarios en /usr/bin, .desktop/iconos/MIME
      # en /usr/share). Se construye antes de añadir instalar.sh para no incluirlo.
      if command -v dpkg-deb >/dev/null 2>&1; then
        deb_out="$SALIDA/sytue-$b-$(sufijo deb)"
        deb_root="$(mktemp -d)"
        mkdir -p "$deb_root/DEBIAN" "$deb_root/usr/bin" "$deb_root/usr/share/applications" "$deb_root/usr/share/pixmaps"
        for exe in "$caja/sytue-$b"/bin/*; do
          [ -f "$exe" ] || continue
          install -m 0755 "$exe" "$deb_root/usr/bin/$(basename "$exe")"
        done
        for d in "$caja/sytue-$b"/share/applications/*.desktop; do
          [ -f "$d" ] || continue
          dn="$(basename "$d" .desktop)"
          [ ! -f "$caja/sytue-$b/share/pixmaps/$dn.png" ] ||
            install -m 0644 "$caja/sytue-$b/share/pixmaps/$dn.png" "$deb_root/usr/share/pixmaps/$dn.png"
          sed -e 's|^Exec=|Exec=/usr/bin/|' -e "s|^Icon=.*|Icon=/usr/share/pixmaps/$dn.png|" "$d" \
            >"$deb_root/usr/share/applications/$dn.desktop"
          chmod 0644 "$deb_root/usr/share/applications/$dn.desktop"
        done
        for m in "$caja/sytue-$b"/share/kio/servicemenus/*.desktop; do
          [ -f "$m" ] || continue
          mn="$(basename "$m" .desktop)"
          mkdir -p "$deb_root/usr/share/kio/servicemenus"
          sed -e 's|^Exec=|Exec=/usr/bin/|' -e "s|^Icon=.*|Icon=/usr/share/pixmaps/$mn.png|" "$m" \
            >"$deb_root/usr/share/kio/servicemenus/$mn.desktop"
          chmod 0755 "$deb_root/usr/share/kio/servicemenus/$mn.desktop"
        done
        for sp in "$caja/sytue-$b"/share/krunner/dbusplugins/*.desktop "$caja/sytue-$b"/share/gnome-shell/search-providers/*.ini; do
          [ -f "$sp" ] || continue
          rel="${sp#"$caja/sytue-$b/"}"
          mkdir -p "$deb_root/usr/$(dirname "$rel")"
          sed 's|^Icon=\(.*\)|Icon=/usr/share/pixmaps/\1.png|' "$sp" >"$deb_root/usr/$rel"
          chmod 0644 "$deb_root/usr/$rel"
        done
        for x in "$caja/sytue-$b"/share/mime/packages/*.xml; do
          [ -f "$x" ] || continue
          mkdir -p "$deb_root/usr/share/mime/packages"
          install -m 0644 "$x" "$deb_root/usr/share/mime/packages/$(basename "$x")"
        done
        cat >"$deb_root/DEBIAN/control" <<CTL
Package: sytue-$b
Version: $version
Section: utils
Priority: optional
Architecture: $arch
Maintainer: Sytue Projects, S.L. <hola@sytue.eu>
Homepage: https://sytue.eu
Depends: libc6, libgl1, libx11-6, libxcursor1, libxrandr2, libxinerama1, libxi6, libxxf86vm1, libwayland-client0, libwayland-cursor0, libwayland-egl1, libxkbcommon0
Recommends: wl-clipboard
Description: $nb
 Aplicaciones nativas de $nb para escritorio en Ubuntu y Debian.
CTL
        chmod 0644 "$deb_root/DEBIAN/control"
        for hook in postinst postrm; do
          cat >"$deb_root/DEBIAN/$hook" <<'HOOK'
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database -q /usr/share/applications || true
fi
if command -v update-mime-database >/dev/null 2>&1; then
  update-mime-database /usr/share/mime >/dev/null 2>&1 || true
fi
HOOK
          chmod 0755 "$deb_root/DEBIAN/$hook"
        done
        # En contenedores con umask 0000, mkdir crea directorios 0777 y dpkg-deb exige 0755..0775.
        find "$deb_root" -type d -exec chmod 0755 {} +
        rm -f "$deb_out"
        dpkg-deb --root-owner-group --build "$deb_root" "$deb_out" >/dev/null
        rm -rf "$deb_root"
        echo "✓ $deb_out: $nb (.deb)"
      fi
      # Una carpeta `sytue-<bundle>/` con bin/, share/ y el instalador: se descomprime
      # donde sea y `./instalar.sh` (o `sudo ./instalar.sh`) lo registra todo.
      instalar_sh "$nb" >"$caja/sytue-$b/instalar.sh"
      chmod 0755 "$caja/sytue-$b/instalar.sh"
      tar -C "$caja" -cJf "$publicado" "sytue-$b"
      ;;
    windows)
      # Un instalador por usuario (sin UAC) en %LOCALAPPDATA%\Programs\<bundle>, con
      # una sola entrada en «Aplicaciones instaladas»: la versión y la carpeta que
      # dejan ahí son las que leen `escritorio.Hermanas` y el propio instalador al
      # ponerse al día (`InstallDirRegKey`).
      clave="eu.sytue.bundle.$b"
      desinstalar="Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\$clave"
      nsi="$caja/bundle.nsi"
      # Primero los .exe de las apps, que el instalador mete tal cual; el desinstalador lo
      # escribe makensis y se firma por `!uninstfinalize` (NSIS ≥ 3.08) antes de meterlo.
      firmar_desinstalador=""
      if [ -n "$FIRMAR_WIN" ]; then
        bash "$FIRMAR_WIN" firmar "$caja"/*.exe
        firmar_desinstalador="!uninstfinalize 'bash \"$FIRMAR_WIN\" firmar \"%1\"' = 0"
      fi
      cat >"$nsi" <<NSI
Unicode true
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"
RequestExecutionLevel user
ManifestDPIAware true
SetCompressor /SOLID lzma
Name "$nb"
OutFile "$publicado"
InstallDir "\$LOCALAPPDATA\\Programs\\$nb"
; Si ya estaba instalado, en la MISMA carpeta: el Hub lo pone al día sin preguntar (/S).
InstallDirRegKey HKCU "$desinstalar" "InstallLocation"
BrandingText "Sytue"
$firmar_desinstalador
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Spanish"

Section "Instalar"
  SetOutPath "\$INSTDIR"
$(cat "$caja/instalar.nsh")
$(nsis_mesa "$ESCENARIO/mesa")
  ; UNA entrada para el bundle. Versión y carpeta: con ellas el Hub encuentra las
  ; apps de la suite y sabe si están al día (escritorio.Hermanas).
  WriteRegStr HKCU "$desinstalar" "DisplayName" "$nb"
  WriteRegStr HKCU "$desinstalar" "Publisher" "Sytue"
  WriteRegStr HKCU "$desinstalar" "DisplayIcon" "\$INSTDIR\\$(cat "$caja/icono"),0"
  ; Entre comillas: la carpeta lleva espacio («Sytue One») y Windows probaría antes
  ; «…\Programs\Sytue.exe» (FYP-05).
  WriteRegStr HKCU "$desinstalar" "UninstallString" '"\$INSTDIR\\Desinstalar.exe"'
  WriteRegStr HKCU "$desinstalar" "QuietUninstallString" '"\$INSTDIR\\Desinstalar.exe" /S'
  WriteRegStr HKCU "$desinstalar" "DisplayVersion" "$version"
  WriteRegStr HKCU "$desinstalar" "InstallLocation" "\$INSTDIR"
  WriteUninstaller "\$INSTDIR\\Desinstalar.exe"
SectionEnd

Section "Uninstall"
$(cat "$caja/quitar.nsh")
$(nsis_quitar_mesa)
  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
  Delete "\$INSTDIR\\Desinstalar.exe"
  RMDir "\$INSTDIR"
  DeleteRegKey HKCU "$desinstalar"
SectionEnd
NSI
      makensis -V2 "$nsi"
      [ -z "$FIRMAR_WIN" ] || bash "$FIRMAR_WIN" firmar "$publicado"
      ;;
    macos)
      # El DMG es lo que se instala arrastrando a /Aplicaciones, y un .app suelto
      # perdería los permisos al viajar en un zip. Todas las apps del bundle y, a su
      # lado, el alias a Aplicaciones.
      chmod 0755 "$caja"
      ln -s /Applications "$caja/Applications"
      # TAMAÑO EXPLÍCITO y HFS+. Con solo -srcfolder, hdiutil estima el tamaño de la
      # imagen y en Codemagic se queda corto: «hdiutil: create failed - No space left
      # on device» con 146 GiB libres en la máquina (v3.5.9 en la app 11, v3.5.12 en
      # la 1). Lo que ocupa la carpeta más un 20 % y 20 MB; HFS+ lo abre cualquier macOS.
      tam_mb="$(du -sm "$caja" | cut -f1)"
      hdiutil create -volname "$nb" -srcfolder "$caja" -ov -format UDZO \
        -fs HFS+ -size "$((tam_mb * 12 / 10 + 20))m" "$publicado" >/dev/null
      ;;
    esac
    echo "✓ $publicado: $nb"
  done
  ;;
esac

ls -la "$SALIDA"
