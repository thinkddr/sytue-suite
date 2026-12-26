// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"debug/macho"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

const (
	puntoWidgets  = "com.apple.widgetkit-extension"
	puntoArchivos = "com.apple.fileprovider-nonui"
	idPuente      = "eu.sytue.widgetbridge"
)

// productoWidgets es el .appex de widgets de `a`; con `conjunto`, el de Sytue One en
// las tiendas de Apple.
func productoWidgets(a *catalogo.App, conjunto bool) string {
	nombre := "Sytue-" + a.Clave + "-Widgets"
	if conjunto {
		nombre += "-Conjunto"
	}
	return nombre + ".appex"
}

// textoPy es str() de Python para un valor de plist.
func textoPy(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case string:
		return x
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return pyjson.Float(x)
	}
	return fmt.Sprint(v)
}

// minimoApple es el mínimo de Sytue.xcconfig (IPHONEOS_ o MACOSX_DEPLOYMENT_TARGET).
func minimoApple(raiz, plataforma string) ([]int, error) {
	clave := "MACOSX_DEPLOYMENT_TARGET"
	if plataforma == "ios" {
		clave = "IPHONEOS_DEPLOYMENT_TARGET"
	}
	datos, err := os.ReadFile(filepath.Join(catalogo.Xcode(raiz), "Sytue.xcconfig")) //nolint:gosec // G304: el xcconfig del árbol.
	if err != nil {
		return nil, err
	}
	valores := regexp.MustCompile(`(?m)^`+clave+` = (\d+\.\d+(?:\.\d+)?)$`).FindAllStringSubmatch(string(datos), -1)
	if len(valores) != 1 {
		return nil, fmt.Errorf("Sytue.xcconfig debe declarar un mínimo único de %s", plataforma) //nolint:staticcheck // ST1005: empieza por el nombre del fichero.
	}
	return version(valores[0][1]), nil
}

func version(texto string) []int {
	partes := strings.Split(texto, ".")
	numeros := make([]int, 0, len(partes))
	for _, n := range partes {
		v, _ := strconv.Atoi(n)
		numeros = append(numeros, v)
	}
	return numeros
}

// tres es (m + (0, 0))[:3].
func tres(v []int) [3]int {
	var t [3]int
	copy(t[:], v)
	return t
}

type esperado struct{ nombre, identificador, punto string }

// Los dos símbolos públicos del puente (WidgetBridge.swift), con el guion bajo de C.
const (
	simboloRecarga = "_sytue_widgets_reload"
	simboloCuenta  = "_sytue_widgets_instalados"
)

// verificar comprueba los productos reales, no solo los ajustes declarados de Xcode:
// identificador, versión y build, tipo de extensión, tipo de Mach-O, arquitecturas,
// mínimo real del enlace y, en el puente, sus dos símbolos públicos. Escribe una línea
// de JSON por producto.
func (w *widgetkit) verificar(productos, plataforma string, apps []*catalogo.App, ver, build string, incluirWidgets, conjunto bool) error {
	var esperados []esperado
	for _, a := range apps {
		if a.Archivos {
			esperados = append(esperados, esperado{"Archivos.appex", a.ID + ".archivos", puntoArchivos})
		}
	}
	if incluirWidgets {
		for _, a := range apps {
			esperados = append(esperados, esperado{productoWidgets(a, conjunto), a.ID + ".widgets", puntoWidgets})
		}
		esperados = append(esperados, esperado{catalogo.PuenteWidgets + ".framework", idPuente, ""})
	}
	for _, e := range esperados {
		if err := w.verificarProducto(productos, plataforma, e, ver, build); err != nil {
			return err
		}
	}
	return nil
}

func (w *widgetkit) verificarProducto(productos, plataforma string, e esperado, ver, build string) error {
	extension := e.punto != ""
	ejecutable, err := ejecutableDelProducto(filepath.Join(productos, e.nombre), plataforma, e, ver, build)
	if err != nil {
		return err
	}
	rodajas, err := w.leerMachO(ejecutable)
	if err != nil {
		return fmt.Errorf("%s: %w", e.nombre, err)
	}
	if err := verificarMachO(e.nombre, rodajas, extension); err != nil {
		return err
	}
	arquitecturas, minimos, err := w.verificarDestino(e, rodajas, plataforma)
	if err != nil {
		return err
	}
	if !extension {
		if err := verificarPuente(e.nombre, rodajas); err != nil {
			return err
		}
	}
	linea, err := pyjson.Codificar(pyjson.Objeto{}.Con("producto", e.nombre).Con("plataforma", plataforma).
		Con("arquitecturas", arquitecturas).Con("minimos", minimos).Con("firmado", false), pyjson.Linea)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w.salida, linea)
	return err
}

// ejecutableDelProducto lee el Info.plist del producto, comprueba su identificador, su
// versión y build y su tipo de extensión, y devuelve la ruta de su ejecutable.
func ejecutableDelProducto(bundle, plataforma string, e esperado, ver, build string) (string, error) {
	extension := e.punto != ""
	info := filepath.Join(bundle, "Info.plist")
	if plataforma == "macos" && extension {
		info = filepath.Join(bundle, "Contents", "Info.plist")
	}
	// Los frameworks de macOS tienen la forma versionada.
	if !esFichero(info) && plataforma == "macos" && !extension {
		info = filepath.Join(bundle, "Resources", "Info.plist")
	}
	crudo, err := os.ReadFile(info) //nolint:gosec // G304: un producto de Xcode de la carpeta de salida.
	if err != nil {
		return "", err
	}
	datos, err := plist.Dict(crudo)
	if err != nil {
		return "", fmt.Errorf("%s: %w", info, err)
	}
	switch {
	case datos["CFBundleIdentifier"] != e.identificador:
		return "", errors.New(e.nombre + ": identificador del producto incorrecto")
	case ver != "" && datos["CFBundleShortVersionString"] != ver:
		return "", errors.New(e.nombre + ": versión distinta a la del host")
	case build != "" && textoPy(datos["CFBundleVersion"]) != build:
		return "", errors.New(e.nombre + ": build distinto al del host")
	}
	nombreEjecutable, ok := datos["CFBundleExecutable"].(string)
	if !ok {
		return "", errors.New("'CFBundleExecutable'")
	}
	ejecutable := filepath.Join(bundle, nombreEjecutable)
	if plataforma == "macos" && extension {
		ejecutable = filepath.Join(bundle, "Contents", "MacOS", nombreEjecutable)
	}
	if extension {
		ext, _ := datos["NSExtension"].(map[string]any)
		if ext["NSExtensionPointIdentifier"] != e.punto {
			return "", errors.New(e.nombre + ": tipo de extensión incorrecto")
		}
	}
	return ejecutable, nil
}

// verificarPuente exige en cada arquitectura del puente sus dos símbolos públicos (lo
// que daba `nm -gU`).
func verificarPuente(nombre string, rodajas []rodaja) error {
	for _, r := range rodajas {
		if !slices.Contains(r.globales, simboloRecarga) {
			return errors.New(nombre + ": falta el puente público de actualización")
		}
		// Sin él la app no sabe si hay un widget puesto y nunca se registra para que el
		// Hub la despierte (apps/fyne/sesion/despertar.go): fallaría en silencio.
		if !slices.Contains(r.globales, simboloCuenta) {
			return errors.New(nombre + ": falta el puente público que cuenta los widgets puestos")
		}
	}
	return nil
}

// verificarMachO mira que cada arquitectura sea un ejecutable (las extensiones) o una
// biblioteca dinámica (el puente), no un objeto ni un archivo.
func verificarMachO(nombre string, rodajas []rodaja, extension bool) error {
	quiero := macho.TypeDylib
	if extension {
		quiero = macho.TypeExec
	}
	tipos := make([]string, 0, len(rodajas))
	mal := len(rodajas) == 0
	for _, r := range rodajas {
		tipos = append(tipos, r.tipo.String())
		mal = mal || r.tipo != quiero
	}
	if mal {
		return fmt.Errorf("%s: el resultado no tiene el tipo Mach-O esperado (%s, no %s)", nombre, quiero, strings.Join(tipos, " "))
	}
	return nil
}

// verificarDestino mira las arquitecturas y el mínimo real de cada una (el de
// LC_BUILD_VERSION o LC_VERSION_MIN_*): el del Info.plist no basta, el enlazador puede
// poner otro.
func (w *widgetkit) verificarDestino(e esperado, rodajas []rodaja, plataforma string) ([]string, [][]int, error) {
	arquitecturas := make([]string, 0, len(rodajas))
	minimos := [][]int{}
	for _, r := range rodajas {
		arquitecturas = append(arquitecturas, r.arquitectura)
		minimos = append(minimos, r.minimos...)
	}
	esperadas := []string{"arm64"}
	if plataforma != "ios" {
		esperadas = []string{"arm64", "x86_64"}
	}
	if !mismoConjunto(arquitecturas, esperadas) {
		return nil, nil, fmt.Errorf("%s: arquitecturas incorrectas %s", e.nombre, strings.Join(arquitecturas, " "))
	}
	minimo := []int{16, 0}
	if plataforma != "ios" || e.punto != puntoArchivos {
		var err error
		if minimo, err = minimoApple(w.raiz, plataforma); err != nil {
			return nil, nil, err
		}
	}
	if len(minimos) != len(esperadas) || slices.ContainsFunc(minimos, func(m []int) bool { return tres(m) != tres(minimo) }) {
		return nil, nil, fmt.Errorf("%s: mínimo real incorrecto %s", e.nombre, reprMinimos(minimos))
	}
	return arquitecturas, minimos, nil
}

func mismoConjunto(a, b []string) bool {
	for _, x := range a {
		if !slices.Contains(b, x) {
			return false
		}
	}
	for _, x := range b {
		if !slices.Contains(a, x) {
			return false
		}
	}
	return true
}

// reprMinimos es repr() de la lista de tuplas: [(15, 0), (13, 0, 1)].
func reprMinimos(minimos [][]int) string {
	partes := make([]string, len(minimos))
	for i, m := range minimos {
		numeros := make([]string, len(m))
		for j, n := range m {
			numeros[j] = strconv.Itoa(n)
		}
		partes[i] = "(" + strings.Join(numeros, ", ") + ")"
	}
	return "[" + strings.Join(partes, ", ") + "]"
}
