// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command widgetkit-apple compila las extensiones de Apple de las apps (widgets de
// WidgetKit, su puente SytueWidgetBridge y el proveedor de archivos) con el SDK real,
// comprueba los productos y, con --insertar, los mete en un host ya empaquetado y firma
// ese contenido anidado.
//
//	go run ./tools/widgetkit-apple --plataforma ios|macos --salida DIR [--sin-widgets]
//	    [--conjunto] [--version X.Y.Z] [--build N]
//	    [--insertar HOST.app --destino ios|macappstore|developerid --identidad ID] [app…]
//
// Desde un guion cuyo directorio no sea la raíz: `go -C "$RAIZ" run
// ./tools/widgetkit-apple …` con rutas absolutas.
//
// El catálogo y sus validaciones son los de tools/internal/catalogo (los del proyecto
// de Xcode), no otra tabla. Sin --insertar no firma. Nunca publica ni modifica
// capacidades o perfiles.
//
// Con --conjunto, la extensión de widgets es la de Sytue One en las tiendas de Apple
// (`<app>-widgets-conjunto`, tools/generar-xcode): el mismo identificador y derechos que
// la de siempre, con los widgets de las secciones que el anfitrión lleva dentro. Sin él,
// la de siempre, que es la del .dmg de Developer ID.
//
// Salida: una línea de JSON por producto comprobado y, al insertar, el resumen; los
// errores, como `::error::WidgetKit: …` y salida 1; un uso incorrecto, salida 2. Era
// apps/fyne/scripts/widgetkit-apple.py, con las mismas órdenes y la misma salida.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
)

// widgetkit es la herramienta, con las fronteras con el sistema sustituibles en las
// pruebas.
type widgetkit struct {
	raiz            string // la raíz del repositorio
	salida, errores io.Writer
	// ejecutar lanza una orden (codesign --timestamp, con reintentos); capturar
	// devuelve su salida estándar; identificadorFirma, el signing ID de una dylib.
	ejecutar           func(orden []string) error
	capturar           func(orden []string) (string, error)
	identificadorFirma func(ruta string) (string, error)
	// leerMachO lee las arquitecturas de un ejecutable (macho.go).
	leerMachO func(ruta string) ([]rodaja, error)
}

func nuevo(raiz string, salida, errores io.Writer) *widgetkit {
	s := nuevoSistema(salida, errores)
	return &widgetkit{
		raiz: raiz, salida: salida, errores: errores,
		ejecutar: s.ejecutar, capturar: s.capturar, identificadorFirma: s.identificadorFirma,
		leerMachO: leerMachO,
	}
}

func main() {
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(nuevo(raiz, os.Stdout, os.Stderr).principal(os.Args[1:]))
}

const uso = "uso: widgetkit-apple --salida DIR --plataforma {ios,macos} [--sin-widgets] [--conjunto]\n" +
	"       [--version X.Y.Z] [--build N] [--insertar HOST] [--destino {ios,macappstore,developerid}]\n" +
	"       [--identidad ID] [app ...]"

// errorDeUso es un error de argparse: uso y salida 2.
type errorDeUso string

func (e errorDeUso) Error() string { return string(e) }

// salidaCatalogo es un error del catálogo (sys.exit en Python): el mensaje tal cual y
// salida 1, sin el prefijo de las anotaciones de GitHub.
type salidaCatalogo struct{ error }

// delCatalogo envuelve un error de tools/internal/catalogo: sus validaciones salían
// con sys.exit; un fichero que no se puede leer era un OSError, con la anotación.
func delCatalogo(err error) error {
	var ruta *fs.PathError
	if errors.As(err, &ruta) {
		return err
	}
	return salidaCatalogo{err}
}

type opciones struct {
	salida, plataforma, version, build, insertar, destino, identidad string
	conSalida, conInsertar, sinWidgets, conjunto                     bool
	apps                                                             []string
}

func leerOpciones(args []string) (*opciones, error) {
	o := &opciones{}
	valores := map[string]*string{
		"--salida": &o.salida, "--plataforma": &o.plataforma, "--version": &o.version,
		"--build": &o.build, "--insertar": &o.insertar, "--destino": &o.destino, "--identidad": &o.identidad,
	}
	soloApps := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if soloApps || !strings.HasPrefix(a, "-") || a == "-" {
			o.apps = append(o.apps, a)
			continue
		}
		nombre, valor, conIgual := strings.Cut(a, "=")
		switch {
		case a == "--":
			soloApps = true
		case a == "--sin-widgets":
			o.sinWidgets = true
		case a == "--conjunto":
			o.conjunto = true
		case valores[nombre] != nil:
			if !conIgual {
				if i+1 >= len(args) || (strings.HasPrefix(args[i+1], "-") && args[i+1] != "-") {
					return nil, errorDeUso("el argumento " + nombre + " necesita un valor")
				}
				i++
				valor = args[i]
			}
			*valores[nombre] = valor
			o.conSalida = o.conSalida || nombre == "--salida"
			o.conInsertar = o.conInsertar || nombre == "--insertar"
		default:
			return nil, errorDeUso("argumento desconocido: " + a)
		}
	}
	if err := o.comprobar(); err != nil {
		return nil, err
	}
	return o, nil
}

// comprobar: lo obligatorio y las opciones de valores fijos (required y choices).
func (o *opciones) comprobar() error {
	var faltan []string
	if !o.conSalida {
		faltan = append(faltan, "--salida")
	}
	if o.plataforma == "" {
		faltan = append(faltan, "--plataforma")
	}
	if len(faltan) > 0 {
		return errorDeUso("faltan los argumentos obligatorios: " + strings.Join(faltan, ", "))
	}
	if o.plataforma != "ios" && o.plataforma != "macos" {
		return errorDeUso("--plataforma: «" + o.plataforma + "» no es ios ni macos")
	}
	if o.destino != "" && !slices.Contains([]string{"ios", "macappstore", "developerid"}, o.destino) {
		return errorDeUso("--destino: «" + o.destino + "» no es ios, macappstore ni developerid")
	}
	return nil
}

// principal es el programa entero; devuelve el código de salida.
func (w *widgetkit) principal(args []string) int {
	err := w.correr(args)
	var deUso errorDeUso
	var deCatalogo salidaCatalogo
	switch {
	case err == nil:
		return 0
	case errors.As(err, &deUso):
		fmt.Fprintln(w.errores, uso)
		fmt.Fprintln(w.errores, "widgetkit-apple: error: "+deUso.Error())
		return 2
	case errors.As(err, &deCatalogo):
		fmt.Fprintln(w.errores, deCatalogo.error)
		return 1
	default:
		fmt.Fprintln(w.errores, "::error::WidgetKit: "+err.Error())
		return 1
	}
}

var (
	versionValida = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	buildValido   = regexp.MustCompile(`^[1-9]\d*$`)
)

func (w *widgetkit) correr(args []string) error {
	o, err := leerOpciones(args)
	if err != nil {
		return err
	}
	apps, err := w.seleccion(o)
	if err != nil {
		return err
	}
	if o.conInsertar {
		if err := w.comprobarInsercion(o, apps); err != nil {
			return err
		}
	} else if o.destino != "" || o.identidad != "" {
		return errorDeUso("--destino y --identidad sólo se usan con --insertar")
	}
	if o.version != "" && !versionValida.MatchString(o.version) {
		return errorDeUso("--version debe ser X.Y.Z")
	}
	if o.build != "" && !buildValido.MatchString(o.build) {
		return errorDeUso("--build debe ser un entero positivo")
	}
	base := filepath.Join(resolver(o.salida), o.plataforma)
	productos := filepath.Join(base, "productos")
	if err := w.ejecutar(w.xcodebuild(o, apps, base)); err != nil {
		return err
	}
	if err := w.verificar(productos, o.plataforma, apps, o.version, o.build, !o.sinWidgets, o.conjunto); err != nil {
		return err
	}
	if !o.conInsertar {
		return nil
	}
	return w.insertar(productos, resolver(o.insertar), o.destino, o.identidad, apps[0], !o.sinWidgets, o.conjunto)
}

// seleccion son las apps pedidas (o todas las del catálogo con alguna extensión).
func (w *widgetkit) seleccion(o *opciones) ([]*catalogo.App, error) {
	cat, err := catalogo.Cargar(w.raiz)
	if err != nil {
		return nil, delCatalogo(err)
	}
	conExtension := map[string]*catalogo.App{}
	var todas []string
	for _, a := range cat.Apps {
		if a.Archivos || (!o.sinWidgets && a.ConWidget()) {
			conExtension[a.Clave] = a
			todas = append(todas, a.Clave)
		}
	}
	nombres := o.apps
	if len(nombres) == 0 {
		nombres = todas
	}
	apps := make([]*catalogo.App, 0, len(nombres))
	for i, n := range nombres {
		if conExtension[n] == nil || slices.Contains(nombres[:i], n) {
			return nil, errorDeUso("las apps deben pertenecer al catálogo WidgetKit y no repetirse")
		}
		apps = append(apps, conExtension[n])
	}
	if o.conjunto && (o.sinWidgets || slices.ContainsFunc(apps, func(a *catalogo.App) bool { return len(a.Conjunto) == 0 })) {
		return nil, errorDeUso("--conjunto es para los widgets de una app que lleva otras dentro (conjunto_apple)")
	}
	return apps, nil
}

// comprobarInsercion: compilar se puede siempre (el CI lo hace); meterlo en un host
// firmado, solo con el interruptor SYTUE_WIDGETS_APPLE encendido (Sytue.xcconfig), una
// sola app y la versión y el build del host.
func (w *widgetkit) comprobarInsercion(o *opciones, apps []*catalogo.App) error {
	if !o.sinWidgets {
		encendido, err := catalogo.WidgetsApple(w.raiz)
		if err != nil {
			return delCatalogo(err)
		}
		if !encendido {
			return errorDeUso("SYTUE_WIDGETS_APPLE está apagado: ningún host lleva WidgetKit")
		}
	}
	if len(apps) != 1 || o.destino == "" || o.identidad == "" {
		return errorDeUso("insertar requiere una app, --destino y --identidad")
	}
	if (o.destino == "ios") != (o.plataforma == "ios") {
		return errorDeUso("el destino debe coincidir con la plataforma compilada")
	}
	info, err := plistDelHost(o.insertar, o.plataforma)
	if err != nil {
		return err
	}
	// Una clave que falta es el KeyError de Python: `'CFBundleVersion'`.
	leer := func(clave string) (any, error) {
		v, ok := info[clave]
		if !ok {
			return nil, errors.New("'" + clave + "'")
		}
		return v, nil
	}
	if o.version != "" {
		v, err := leer("CFBundleShortVersionString")
		if err != nil {
			return err
		}
		if texto, ok := v.(string); !ok || texto != o.version {
			return errorDeUso("la versión y el build deben coincidir con el host")
		}
	}
	if o.build != "" {
		v, err := leer("CFBundleVersion")
		if err != nil {
			return err
		}
		if textoPy(v) != o.build {
			return errorDeUso("la versión y el build deben coincidir con el host")
		}
	}
	for _, c := range []struct {
		clave string
		valor *string
	}{{"CFBundleShortVersionString", &o.version}, {"CFBundleVersion", &o.build}} {
		if *c.valor != "" {
			continue
		}
		v, err := leer(c.clave)
		if err != nil {
			return err
		}
		*c.valor = textoPy(v)
	}
	return nil
}

// xcodebuild compila el puente y las extensiones de las apps sin firmar, para las
// arquitecturas de la tienda.
func (w *widgetkit) xcodebuild(o *opciones, apps []*catalogo.App, base string) []string {
	sdk, archs := "macosx", "arm64 x86_64"
	if o.plataforma == "ios" {
		sdk, archs = "iphoneos", "arm64"
	}
	orden := []string{
		"xcodebuild", "-project", filepath.Join(catalogo.Xcode(w.raiz), catalogo.Proyecto),
		"-configuration", "Release", "-sdk", sdk, "-jobs", "2",
	}
	if !o.sinWidgets {
		orden = append(orden, "-target", catalogo.PuenteWidgets)
	}
	for _, a := range apps {
		if !o.sinWidgets {
			objetivo := a.Clave + "-widgets"
			if o.conjunto {
				objetivo += "-conjunto"
			}
			orden = append(orden, "-target", objetivo)
		}
		if a.Archivos {
			orden = append(orden, "-target", a.Clave+"-archivos")
		}
	}
	orden = append(orden, "build", "SYMROOT="+base, "OBJROOT="+filepath.Join(base, "objetos"),
		"CONFIGURATION_BUILD_DIR="+filepath.Join(base, "productos"), "ARCHS="+archs,
		"ONLY_ACTIVE_ARCH=NO", "CODE_SIGN_STYLE=Manual", "CODE_SIGNING_ALLOWED=NO",
		"CODE_SIGNING_REQUIRED=NO", "CODE_SIGN_IDENTITY=", "DEVELOPMENT_TEAM=")
	if o.version != "" {
		orden = append(orden, "MARKETING_VERSION="+o.version)
	}
	if o.build != "" {
		orden = append(orden, "CURRENT_PROJECT_VERSION="+o.build)
	}
	return orden
}
