// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package catalogo es el catálogo de las apps de apps/fyne tal como lo ven Apple y
// el proyecto de Xcode: qué apps hay, sus metadatos de FyneApp.toml, qué apps van
// dentro de otra en las tiendas de Apple (`conjunto_apple`), las acciones de sus
// widgets y los interruptores de Sytue.xcconfig.
//
// QUÉ APPS HAY LO DICE EL ÁRBOL, como en empaquetar.sh: cada
// `apps/fyne/cmd/<app>/FyneApp.toml` menos la demo. No hay una segunda tabla.
//
// Lo usan tools/generar-xcode (el proyecto de Xcode), tools/widgetkit-apple (las
// extensiones compiladas con el SDK), tools/apple-widgets (el registro en App Store
// Connect) y tools/apple-perfiles (los perfiles de aprovisionamiento).
// Era la mitad de apps/fyne/xcode/generar.py, que también importaban los guiones
// de Apple en Python (ya en Go).
//
// Los errores son los mensajes que daba generar.py con sys.exit, palabra por
// palabra: quien llama los imprime tal cual y sale con 1.
package catalogo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/plist"
)

const (
	// Equipo es el Team ID de Apple de la suite.
	Equipo = "VHC5QW7BZ3"
	// Dominio es el de la suite que se publica en las tiendas (empaquetar.sh: SYTUE_DOMINIO).
	Dominio = "sytue.eu"
	// Proyecto es el proyecto de Xcode generado, dentro de apps/fyne/xcode.
	Proyecto = "Sytue.xcodeproj"
	// PuenteWidgets es el framework que la app carga para avisar a WidgetKit.
	PuenteWidgets = "SytueWidgetBridge"
	// MaxSeccionesWidget es el tope de secciones con widget en la extensión de un
	// conjunto: WidgetBundleBuilder admite diez por bloque y el de las secciones
	// lleva una cada una.
	MaxSeccionesWidget = 10
	// Modulo es la ruta del módulo raíz: así se reconoce la raíz del repositorio.
	Modulo = "git.sytue.eu/sytue/one"
)

// accionesWidget son las acciones rápidas de los widgets, además de «open», por
// producto. Cada una abre un formulario, una pregunta o el selector del sistema que
// la persona confirma: un enlace del esquema nunca escribe nada solo (ADR 0078). La
// misma tabla en tools/android-widgets, SytueWidgetActions.allowed (Snapshot.swift) y
// WidgetSnapshot.accionPermitida (Java).
var accionesWidget = map[string][]string{
	"mail": {"compose"}, "calendar": {"create"}, "contacts": {"create"},
	"notes": {"create"}, "photos": {"upload"}, "docs": {"create"},
	"sheets": {"create"}, "slides": {"create"},
}

// AccionesPermitidas son las acciones de widget que admite el producto `marca`:
// «open» y las suyas.
func AccionesPermitidas(marca string) []string {
	return append([]string{"open"}, accionesWidget[marca]...)
}

// seccionesWidget son las secciones con widget dentro de un conjunto: un tipo de
// Swift por producto (SytueWidgetSection en widgets/Widgets.swift) y sus indicadores
// SYTUE_WIDGET_SECCION_*. Una sección que no esté aquí no tendría widget: el
// generador se para.
var seccionesWidget = []string{"docs", "sheets", "slides", "pdf", "drive", "photos", "cast", "bases", "erp", "contacts"}

// SeccionesWidget devuelve una copia de la lista de productos con tipo de sección.
func SeccionesWidget() []string { return slices.Clone(seccionesWidget) }

// App es una app de apps/fyne/cmd, con lo que su FyneApp.toml declara.
type App struct {
	Clave       string // el directorio de apps/fyne/cmd
	Nombre      string // [Details] Name
	ID          string // [Details] ID: el bundle de Apple
	Icono       string // [Details] Icon, relativo al directorio de la app
	Enlaces     string // subdominio de los enlaces universales, o vacío
	Archivos    bool   // archivos = "si": la extensión File Provider
	Ficheros    bool   // ficheros = "si": abre ficheros que elige la persona
	Extensiones string // los tipos de documento que abre, separados por comas
	Marca       string // el producto: el esquema sin «sytue-»
	// Conjunto son las apps que lleva dentro en las tiendas de Apple (conjunto_apple).
	Conjunto []string
	// ContenidaEn es su anfitrión en las tiendas de Apple, o vacío.
	ContenidaEn string
	// WidgetAcciones son las acciones de su widget; vacío es sin widget.
	WidgetAcciones []string
}

// ConWidget dice si la app tiene extensión de widgets.
func (a *App) ConWidget() bool { return len(a.WidgetAcciones) > 0 }

// Catalogo son las apps del árbol, en el orden de sus directorios.
type Catalogo struct {
	Raiz     string // la raíz del repositorio, absoluta
	Apps     []*App
	porClave map[string]*App
}

// Fyne es apps/fyne dentro de raiz.
func Fyne(raiz string) string { return filepath.Join(raiz, "apps", "fyne") }

// Xcode es apps/fyne/xcode dentro de raiz.
func Xcode(raiz string) string { return filepath.Join(raiz, "apps", "fyne", "xcode") }

// Guiones es apps/fyne/scripts dentro de raiz.
func Guiones(raiz string) string { return filepath.Join(raiz, "apps", "fyne", "scripts") }

// BuscarRaiz sube desde `desde` hasta el directorio cuyo go.mod es el del módulo
// raíz (apps/fyne y apps/nucleo tienen el suyo y se saltan). Así funciona igual con
// `go run ./tools/<x>` desde la raíz que con `go -C "$RAIZ" run …` desde un guion.
func BuscarRaiz(desde string) (string, error) {
	dir, err := filepath.Abs(desde)
	if err != nil {
		return "", err
	}
	for {
		datos, err := os.ReadFile(filepath.Join(dir, "go.mod")) //nolint:gosec // G304: el go.mod de un directorio que sube desde el actual.
		if err == nil && bytes.Contains(datos, []byte("\nmodule "+Modulo+"\n")) {
			return dir, nil
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			return "", fmt.Errorf("no se encuentra la raíz del repositorio (el go.mod de %s) desde %s", Modulo, desde)
		}
		dir = padre
	}
}

// Cargar lee el catálogo de raiz: las apps de cmd/, con su Conjunto y su ContenidaEn.
func Cargar(raiz string) (*Catalogo, error) {
	raiz, err := filepath.Abs(raiz)
	if err != nil {
		return nil, err
	}
	cmd := filepath.Join(Fyne(raiz), "cmd")
	entradas, err := os.ReadDir(cmd)
	if err != nil {
		return nil, err
	}
	c := &Catalogo{Raiz: raiz, porClave: map[string]*App{}}
	for _, e := range entradas {
		ruta := filepath.Join(cmd, e.Name(), "FyneApp.toml")
		if e.Name() == "demo" || !esFichero(ruta) {
			continue
		}
		toml, err := os.ReadFile(ruta) //nolint:gosec // G304: los FyneApp.toml del árbol.
		if err != nil {
			return nil, err
		}
		a, err := leerApp(e.Name(), string(toml))
		if err != nil {
			return nil, err
		}
		c.Apps = append(c.Apps, a)
		c.porClave[a.Clave] = a
	}
	for _, a := range c.Apps {
		for _, n := range a.Conjunto {
			dentro := c.porClave[n]
			if dentro == nil || n == a.Clave || len(dentro.Conjunto) > 0 || dentro.ContenidaEn != "" ||
				contar(a.Conjunto, n) != 1 {
				return nil, fmt.Errorf("apps/fyne/cmd/%s/FyneApp.toml: «%s» no puede ir dentro (conjunto_apple)", a.Clave, n)
			}
			dentro.ContenidaEn = a.Clave
		}
	}
	return c, nil
}

func esFichero(ruta string) bool {
	info, err := os.Stat(ruta)
	return err == nil && info.Mode().IsRegular()
}

func contar(lista []string, n string) int {
	veces := 0
	for _, x := range lista {
		if x == n {
			veces++
		}
	}
	return veces
}

func leerApp(clave, toml string) (*App, error) {
	a := &App{
		Clave: clave, Nombre: Metadato(toml, "Name"), ID: Metadato(toml, "ID"), Icono: Metadato(toml, "Icon"),
		Enlaces: Metadato(toml, "enlaces"), Archivos: Metadato(toml, "archivos") == "si",
		Ficheros: Metadato(toml, "ficheros") == "si", Extensiones: Metadato(toml, "extensiones"),
		Marca: strings.TrimPrefix(Metadato(toml, "esquema"), "sytue-"),
	}
	for n := range strings.SplitSeq(strings.ReplaceAll(Metadato(toml, "conjunto_apple"), " ", ""), ",") {
		if n != "" {
			a.Conjunto = append(a.Conjunto, n)
		}
	}
	if a.Nombre == "" || a.ID == "" || a.Icono == "" || a.Marca == "" {
		return nil, fmt.Errorf("apps/fyne/cmd/%s/FyneApp.toml no declara Name, ID, Icon o esquema", clave)
	}
	// «search» ya no es una acción de los widgets (2026-11-24, ADR 0078): el dueño los
	// quitó porque no aportaban. Se ignora si un FyneApp.toml aún la declara.
	acciones := Metadato(toml, "widget_acciones")
	if acciones != "" {
		for accion := range strings.SplitSeq(acciones, ",") {
			if accion != "search" {
				a.WidgetAcciones = append(a.WidgetAcciones, accion)
			}
		}
	}
	permitidas := AccionesPermitidas(a.Marca)
	vistas := map[string]bool{}
	admitidas := acciones == "" || slices.Contains(a.WidgetAcciones, "open")
	for _, accion := range a.WidgetAcciones {
		if vistas[accion] || !slices.Contains(permitidas, accion) {
			admitidas = false
		}
		vistas[accion] = true
	}
	if !admitidas {
		return nil, fmt.Errorf("apps/fyne/cmd/%s/FyneApp.toml declara acciones de widget no admitidas", clave)
	}
	return a, nil
}

// Metadato es el valor entre comillas de `clave = "…"` en un FyneApp.toml: la
// primera línea que lo declara, en cualquier tabla; vacío si no está.
func Metadato(toml, clave string) string {
	m := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(clave) + `\s*=\s*"([^"]*)"`).FindStringSubmatch(toml)
	if m == nil {
		return ""
	}
	return m[1]
}

// App es la app de clave `clave`, o nil.
func (c *Catalogo) App(clave string) *App { return c.porClave[clave] }

// Claves son las claves de todas las apps, en orden.
func (c *Catalogo) Claves() []string {
	claves := make([]string, 0, len(c.Apps))
	for _, a := range c.Apps {
		claves = append(claves, a.Clave)
	}
	return claves
}

// Secciones son las apps que `a` lleva dentro en las tiendas de Apple, en el orden
// de su FyneApp.toml.
func (c *Catalogo) Secciones(a *App) []*App {
	lista := make([]*App, 0, len(a.Conjunto))
	for _, n := range a.Conjunto {
		lista = append(lista, c.porClave[n])
	}
	return lista
}

// SeccionesConWidget son las secciones de `a` que tienen widget, comprobadas contra
// los tipos de Widgets.swift (SeccionesWidget) y el tope de una extensión.
func (c *Catalogo) SeccionesConWidget(a *App) ([]*App, error) {
	var con []*App
	for _, s := range c.Secciones(a) {
		if s.ConWidget() {
			con = append(con, s)
		}
	}
	for _, s := range con {
		if !slices.Contains(seccionesWidget, s.Marca) {
			return nil, fmt.Errorf("%s: la sección %s (%s) no tiene tipo en Widgets.swift (SeccionesWidget de tools/internal/catalogo)",
				a.Clave, s.Clave, s.Marca)
		}
	}
	if len(con) == 0 || len(con) > MaxSeccionesWidget {
		return nil, fmt.Errorf("%s: la extensión de un conjunto lleva de 1 a %d secciones con widget", a.Clave, MaxSeccionesWidget)
	}
	return con, nil
}

// IndicadoresWidgets son los SWIFT_ACTIVE_COMPILATION_CONDITIONS de la extensión de
// widgets de `a`: sus acciones y, con `conjunto` (la extensión de un anfitrión en las
// tiendas de Apple), las de cada sección.
func (c *Catalogo) IndicadoresWidgets(a *App, conjunto bool) (string, error) {
	var indicadores []string
	for _, accion := range a.WidgetAcciones {
		if accion != "open" {
			indicadores = append(indicadores, "SYTUE_WIDGET_ACTION_"+strings.ToUpper(accion))
		}
	}
	if conjunto {
		indicadores = append(indicadores, "SYTUE_WIDGET_CONJUNTO")
		secciones, err := c.SeccionesConWidget(a)
		if err != nil {
			return "", err
		}
		for _, s := range secciones {
			indicadores = append(indicadores, "SYTUE_WIDGET_SECCION_"+strings.ToUpper(s.Marca))
			if slices.ContainsFunc(s.WidgetAcciones, func(x string) bool { return x != "open" }) {
				indicadores = append(indicadores, "SYTUE_WIDGET_SECCION_"+strings.ToUpper(s.Marca)+"_ACCION")
			}
		}
	}
	return "$(inherited) " + strings.Join(indicadores, " "), nil
}

// Interruptor es un YES/NO de Sytue.xcconfig; la variable de entorno del mismo
// nombre (1/0, o YES/NO) manda, para pruebas.
func Interruptor(raiz, nombre string) (bool, error) {
	valor := os.Getenv(nombre)
	if valor == "" {
		datos, err := os.ReadFile(filepath.Join(Xcode(raiz), "Sytue.xcconfig")) //nolint:gosec // G304: el xcconfig del árbol.
		if err != nil {
			return false, err
		}
		valores := regexp.MustCompile(`(?m)^`+regexp.QuoteMeta(nombre)+` = ([A-Z]+)$`).FindAllStringSubmatch(string(datos), -1)
		if len(valores) > 1 {
			return false, fmt.Errorf("Sytue.xcconfig declara %s más de una vez", nombre) //nolint:staticcheck // ST1005: empieza por el nombre del fichero.
		}
		valor = "NO"
		if len(valores) == 1 {
			valor = valores[0][1]
		}
	}
	switch valor {
	case "1", "YES":
		return true, nil
	case "0", "NO":
		return false, nil
	}
	return false, fmt.Errorf("%s vale «%s»: solo YES/NO (o 1/0 en el entorno)", nombre, valor)
}

// WidgetsApple es el interruptor de WidgetKit y del App Group (SYTUE_WIDGETS_APPLE de
// Sytue.xcconfig). Apagado, los targets de los widgets siguen en el proyecto
// (tools/widgetkit-apple y el CI los compilan), pero ningún host los lleva dentro ni
// pide el App Group: es la firma de antes de los widgets. La variable de entorno
// (1/0) es la de empaquetar.sh, para pruebas.
func WidgetsApple(raiz string) (bool, error) { return Interruptor(raiz, "SYTUE_WIDGETS_APPLE") }

// DespertarApple es el despertar del widget por aviso silencioso en iOS
// (SYTUE_DESPERTAR_APPLE): lo mismo que `despertar_apple_activo` de empaquetar.sh,
// que es quien escribe `aps-environment`, y exige además los widgets. Con él,
// apple-widgets asegura la capacidad Push Notifications en el App ID de cada host
// con widget.
func DespertarApple(raiz string) (bool, error) {
	widgets, err := WidgetsApple(raiz)
	if err != nil || !widgets {
		return false, err
	}
	return Interruptor(raiz, "SYTUE_DESPERTAR_APPLE")
}

// GrupoWidgets es el App Group del contenedor de la suite (nunca el grupo de acceso
// al Keychain), con una sola fuente: apps/nucleo/ajustes/grupo_apple.go.
func GrupoWidgets(raiz string) (string, error) {
	datos, err := os.ReadFile(filepath.Join(raiz, "apps", "nucleo", "ajustes", "grupo_apple.go")) //nolint:gosec // G304: un fichero fijo del árbol.
	if err != nil {
		return "", err
	}
	grupos := regexp.MustCompile(`(?m)^const GrupoContenedorSuite = "(group\.[a-z0-9.]+)"$`).FindAllStringSubmatch(string(datos), -1)
	if len(grupos) != 1 {
		return "", errors.New("ajustes/grupo_apple.go debe declarar un único GrupoContenedorSuite")
	}
	return grupos[0][1], nil
}

// DerechosWidgets son los derechos de la extensión de widgets de `a` en `plataforma`
// (ios o macos), como plist.
func DerechosWidgets(a *App, plataforma, grupo string) string {
	datos := map[string]any{
		"com.apple.developer.team-identifier":   Equipo,
		"com.apple.security.application-groups": []any{grupo},
	}
	identificador := Equipo + "." + a.ID + ".widgets"
	if plataforma == "ios" {
		datos["application-identifier"] = identificador
		datos["com.apple.developer.default-data-protection"] = "NSFileProtectionComplete"
	} else {
		datos["com.apple.application-identifier"] = identificador
		datos["com.apple.security.app-sandbox"] = true
	}
	return plist.Texto(datos)
}

// Empaquetar ejecuta `bash apps/fyne/scripts/empaquetar.sh <args…>` y devuelve su
// salida estándar. `entorno` se añade al del proceso (nil: el del proceso tal cual).
func Empaquetar(raiz string, entorno []string, args ...string) (string, error) {
	orden := exec.CommandContext(context.Background(), "bash", append([]string{filepath.Join(Guiones(raiz), "empaquetar.sh")}, args...)...) //nolint:gosec // G204: el guion del árbol, argumentos sin shell.
	if entorno != nil {
		orden.Env = append(os.Environ(), entorno...)
	}
	var salida, errores bytes.Buffer
	orden.Stdout, orden.Stderr = &salida, &errores
	if err := orden.Run(); err != nil {
		return "", fmt.Errorf("empaquetar.sh %s: %w\n%s", strings.Join(args, " "), err, strings.TrimSpace(errores.String()))
	}
	return salida.String(), nil
}

// EntornoEmpaquetar es el interruptor de los widgets resuelto una vez, para que
// empaquetar.sh vea el mismo que el catálogo (SYTUE_WIDGETS_APPLE=1/0).
func EntornoEmpaquetar(raiz string) ([]string, error) {
	widgets, err := WidgetsApple(raiz)
	if err != nil {
		return nil, err
	}
	if widgets {
		return []string{"SYTUE_WIDGETS_APPLE=1"}, nil
	}
	return []string{"SYTUE_WIDGETS_APPLE=0"}, nil
}

// NombreTienda es el nombre en las tiendas de Apple: el de empaquetar.sh
// (`nombre-apple`), que para un conjunto es el de su esquema («Sytue One») y para
// las demás, su Name.
func NombreTienda(raiz string, a *App) (string, error) {
	if len(a.Conjunto) == 0 {
		return a.Nombre, nil
	}
	salida, err := Empaquetar(raiz, nil, "nombre-apple", filepath.Join(Fyne(raiz), "cmd", a.Clave))
	return strings.TrimSpace(salida), err
}

// DerechosArchivos son los derechos de la extensión de archivos de la app `clave` en
// `plataforma`: los de empaquetar.sh (derechos-archivos) y su guardián.
func DerechosArchivos(raiz, clave, plataforma string) (string, error) {
	return Empaquetar(raiz, nil, "derechos-archivos", filepath.Join(Fyne(raiz), "cmd", clave), Equipo, plataforma)
}
