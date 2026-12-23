// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command android-binario hace dos arreglos que `fyne package` no deja hacer, sobre el
// binario que produce.
//
//	go run ./tools/android-binario target-sdk <AndroidManifest.xml compilado> <nivel>
//	go run ./tools/android-binario leer-target-sdk <AndroidManifest.xml compilado>
//	go run ./tools/android-binario min-sdk <AndroidManifest.xml compilado> <nivel>
//	go run ./tools/android-binario leer-min-sdk <AndroidManifest.xml compilado>
//	go run ./tools/android-binario alineacion <lib.so> <bytes mínimos>
//	go run ./tools/android-binario servicio-en-primer-plano <AndroidManifest.xml compilado> <clase> <tipo>
//	go run ./tools/android-binario leer-servicio <AndroidManifest.xml compilado> <clase>
//	go run ./tools/android-binario imagen-en-imagen <AndroidManifest.xml compilado>
//	go run ./tools/android-binario leer-imagen-en-imagen <AndroidManifest.xml compilado>
//
// POR QUÉ EXISTE. La CLI de Fyne (fyne.io/tools v1.7.2) fija el targetSdkVersion en
// código —29 con `fyne package`, 35 con `fyne release` (mobile/build.go)— y rechaza un
// `<uses-sdk>` en nuestro manifiesto (binres.go: «manual declaration of uses-sdk ... not
// supported»). Google Play exige 36 a toda app nueva y a toda actualización desde el
// 31/08/2026, así que ninguna de las dos órdenes produce algo que Play acepte. Se
// compila con `fyne package` —la cadena ya verificada, con su `-checklinkname=0`, que
// `fyne release` pisaría con su `-ldflags -w`— y aquí se cambia el ENTERO del atributo
// en el manifiesto binario, en el sitio: mismo tamaño, ningún otro byte se mueve.
// El mínimo se cambia por el mismo camino: la protección automática de Play activada
// para la suite exige API 24, y la CLI deja minSdkVersion en 21.
//
// `servicio-en-primer-plano` añade `android:foregroundServiceType` al `<service>` de esa
// clase. La CLI no sabe escribirlo (su tabla de atributos es anterior a la API 29) y con
// target 34 o más Android mata el servicio sin él. Aquí sí se mueven bytes: la cadena va al
// FINAL del pool (las demás no cambian de índice), el mapa de recursos se alarga con ceros
// hasta ella —un 0 es «sin recurso», como cualquier cadena que no es un atributo— y el
// atributo entra en su sitio por identificador, que es como Android los recorre.
//
// `imagen-en-imagen` añade `android:supportsPictureInPicture="true"` a la <activity> por el
// mismo camino (la CLI tampoco conoce ese atributo, de la API 24): sin él Android lanza
// IllegalStateException al pedir la imagen dentro de imagen.
//
// `alineacion` comprueba que cada PT_LOAD de la .so esté alineado a 16 KiB, que es lo
// que Play exige a las apps con target 35 o más (páginas de 16 KiB de Android 15).
//
// Era apps/fyne/scripts/android-binario.py: las mismas órdenes, los mismos mensajes y el
// mismo código de salida (1 ante cualquier fallo, con el motivo en la salida de errores).
// Los bytes que escribe son los mismos; lo fijan sus pruebas.
package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
)

// uso es lo que imprime con una orden que no conoce, como el `sys.exit(__doc__)` de antes.
const uso = `Dos arreglos que ` + "`fyne package`" + ` no deja hacer, sobre el binario que produce.

  android-binario target-sdk <AndroidManifest.xml compilado> <nivel>
  android-binario leer-target-sdk <AndroidManifest.xml compilado>
  android-binario min-sdk <AndroidManifest.xml compilado> <nivel>
  android-binario leer-min-sdk <AndroidManifest.xml compilado>
  android-binario alineacion <lib.so> <bytes mínimos>
  android-binario servicio-en-primer-plano <AndroidManifest.xml compilado> <clase> <tipo>
  android-binario leer-servicio <AndroidManifest.xml compilado> <clase>
  android-binario imagen-en-imagen <AndroidManifest.xml compilado>
  android-binario leer-imagen-en-imagen <AndroidManifest.xml compilado>
`

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// ejecutar es la orden entera: lo que imprimiría y el código de salida. Las pruebas la
// llaman sin compilar nada.
func ejecutar(args []string, salida, errores io.Writer) int {
	if err := despachar(args, salida); err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	return 0
}

// orden es cada subórden: cuántos argumentos lleva y qué hace con ellos.
type orden struct {
	args  int
	hacer func(args []string, salida io.Writer) error
}

var ordenes = map[string]orden{
	"target-sdk":      {2, func(a []string, s io.Writer) error { return ponerNivel(s, a[0], a[1], targetSDK, "targetSdkVersion") }},
	"leer-target-sdk": {1, func(a []string, s io.Writer) error { return leerSDK(s, a[0], targetSDK, "targetSdkVersion") }},
	"min-sdk":         {2, func(a []string, s io.Writer) error { return ponerNivel(s, a[0], a[1], minSDK, "minSdkVersion") }},
	"leer-min-sdk":    {1, func(a []string, s io.Writer) error { return leerSDK(s, a[0], minSDK, "minSdkVersion") }},
	"servicio-en-primer-plano": {3, func(a []string, s io.Writer) error {
		banderas, err := enteroPython(a[2], 0)
		if err != nil {
			return err
		}
		return servicioEnPrimerPlano(s, a[0], a[1], banderas)
	}},
	"imagen-en-imagen":      {1, func(a []string, s io.Writer) error { return imagenEnImagen(s, a[0]) }},
	"leer-imagen-en-imagen": {1, func(a []string, s io.Writer) error { return leerImagenEnImagen(s, a[0]) }},
	"leer-servicio":         {2, func(a []string, s io.Writer) error { return leerServicio(s, a[0], a[1]) }},
	"alineacion": {2, func(a []string, s io.Writer) error {
		minimo, err := enteroPython(a[1], 10)
		if err != nil {
			return err
		}
		return alineacion(s, a[0], minimo)
	}},
}

func despachar(args []string, salida io.Writer) error {
	if len(args) > 0 {
		if o, ok := ordenes[args[0]]; ok && len(args) == o.args+1 {
			return o.hacer(args[1:], salida)
		}
	}
	return fmt.Errorf("%s", strings.TrimRight(uso, "\n"))
}

func ponerNivel(salida io.Writer, ruta, nivel string, recurso uint32, nombre string) error {
	n, err := enteroPython(nivel, 10)
	if err != nil {
		return err
	}
	return ponerSDK(salida, ruta, n, recurso, nombre)
}

// enteroPython lee un número como el `int(texto, base)` de Python, que es lo que hacía
// el guion con sus argumentos: blancos alrededor, signo, guiones bajos entre cifras y,
// con base 0, los prefijos 0x, 0o y 0b. Sin tope: el rango lo decide quien lo usa.
func enteroPython(texto string, base int) (*big.Int, error) {
	malo := fmt.Errorf("invalid literal for int() with base %d: %q", base, texto)
	s := strings.TrimSpace(texto)
	negativo := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		negativo = s[0] == '-'
		s = s[1:]
	}
	b := base
	if base == 0 {
		b, s = prefijoPython(s)
	}
	if s == "" || s[0] == '_' || s[len(s)-1] == '_' || strings.Contains(s, "__") {
		return nil, malo
	}
	limpio := strings.ReplaceAll(s, "_", "")
	// Con base 0, un decimal no admite ceros a la izquierda salvo que sea todo ceros.
	if base == 0 && b == 10 && len(limpio) > 1 && limpio[0] == '0' && strings.Trim(limpio, "0") != "" {
		return nil, malo
	}
	v, ok := new(big.Int).SetString(limpio, b)
	if !ok || strings.ContainsAny(limpio, "+-") {
		return nil, malo
	}
	if negativo {
		v.Neg(v)
	}
	return v, nil
}

// prefijoPython es la base que dice el prefijo (0x, 0o, 0b; sin él, 10) y lo que queda
// detrás, para `int(texto, 0)`.
func prefijoPython(s string) (int, string) {
	if len(s) < 2 || s[0] != '0' {
		return 10, s
	}
	var b int
	switch s[1] {
	case 'x', 'X':
		b = 16
	case 'o', 'O':
		b = 8
	case 'b', 'B':
		b = 2
	default:
		return 10, s
	}
	// 0x_ff: el guion bajo puede ir justo tras el prefijo.
	return b, strings.TrimPrefix(s[2:], "_")
}

func leer(ruta string) ([]byte, error) {
	return os.ReadFile(ruta) //nolint:gosec // G304: el fichero que pide quien la llama (empaquetar.sh), como hacía el guion.
}

func escribir(ruta string, datos []byte) error {
	// Como el open(ruta, "wb") de antes: el fichero ya existe y conserva sus permisos.
	return os.WriteFile(ruta, datos, 0o600) //nolint:gosec // G703: el manifiesto que acaba de leer, en su sitio.
}
