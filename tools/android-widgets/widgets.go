// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
	"git.sytue.eu/sytue/one/tools/internal/toml"
	"git.sytue.eu/sytue/one/tools/internal/xmlpy"
)

const (
	espacioAndroid = "http://schemas.android.com/apk/res/android"
	attr           = "{" + espacioAndroid + "}"
	nombre         = attr + "name"
)

// registrados es el `ET.register_namespace("android", …)` del guion.
var registrados = map[string]string{espacioAndroid: "android"}

// fondoGo: el widget al día con la app cerrada (ADR 0078, enmienda del 2026-11-06,
// pieza 6): el trabajo RefrescoWidgets va siempre; con fondoGo carga Go sin actividad
// y lee (RefrescarSinVentana), y One releva la señal de cambios a las demás
// (RelevoWidgets). ENCENDIDO el 2026-11-07 por decisión del dueño, ANTES de la prueba
// del runbook en un teléfono («Android: el widget con la app cerrada»): si esa prueba
// falla, se vuelve a false aquí y el trabajo vuelve a solo repintar. Se cambia AQUÍ, en
// un commit revisado; nunca con una variable del runner. (Era FONDO_GO en
// android-widgets.py.)
const fondoGo = true

// avisosDelReceptor: el del propio widget y los del sistema que cambian lo pintado —la
// hora, la zona y el idioma—, que Android sí entrega a un receptor declarado aunque la
// app esté cerrada (WidgetSnapshot.cambiaLoPintado). El receptor sigue sin exportar: solo
// el sistema y la propia app pueden mandárselos.
var avisosDelReceptor = []string{
	"android.appwidget.action.APPWIDGET_UPDATE",
	"android.intent.action.TIME_SET",
	"android.intent.action.TIMEZONE_CHANGED",
	"android.intent.action.LOCALE_CHANGED",
}

// muestraCalendar es la muestra de Calendar en el selector de widgets; las demás apps
// enseñan qué son. Las dos ocupan el mismo nombre de recurso.
const (
	muestra         = "sytue_widget_preview.xml"
	muestraCalendar = "sytue_widget_preview_calendar.xml"
)

// etiquetas son los rótulos del widget y su clave en los catálogos de i18n, en el
// orden en que salen en assets/sytue-widget.json.
var etiquetas = [][2]string{
	{"open", "widgets.open"},
	{"compose", "widgets.compose"},
	{"create", "widgets.create"},
	{"upload", "widgets.addPhotos"},
	// La casilla de una tarea (ADR 0096): para TalkBack, «Completar: <tarea>».
	{"complete", "widgets.complete"},
	{"open_to_update", "widgets.openToUpdate"},
	{"unread", "notifications.unread"},
	{"files", "dataflow.item.files"},
	{"events", "widgets.events"},
	{"documents", "dataflow.item.documents"},
	{"contacts", "dataflow.item.contacts"},
	{"notes", "widgets.notes"},
	{"rows", "widgets.rows"},
	{"pending", "widgets.pending"},
	{"channels", "widgets.channels"},
	{"photos", "widgets.photos"},
	{"episodes", "widgets.episodes"},
	{"apps", "widgets.apps"},
	{"calendars", "widgets.calendars"},
	{"address_books", "widgets.address_books"},
	{"storage_percent", "widgets.storage"},
	// Los rótulos que dibuja el widget de Calendar, Photos, Cast y One (2026-12-06): el
	// «Ahora» de un evento en curso, el «Todo el día», el «En directo», el saludo de One…
	{"all_day", "widgets.allDay"},
	{"now", "widgets.now"},
	{"next", "widgets.next"},
	{"today", "widgets.today"},
	{"tomorrow", "widgets.tomorrow"},
	{"live", "widgets.live"},
	{"recent", "widgets.recent"},
	{"albums", "widgets.albums"},
	{"no_events_today", "widgets.noEventsToday"},
	{"no_upcoming", "widgets.noUpcoming"},
	{"with_events", "widgets.withEvents"},
	{"to_sign", "widgets.toSign"},
	{"greeting_morning", "widgets.greetingMorning"},
	{"greeting_afternoon", "widgets.greetingAfternoon"},
	{"greeting_evening", "widgets.greetingEvening"},
	// «Actualizado: 14:05»: en Android la hora absoluta, porque la vista se queda con el
	// texto con que se pintó y nada garantiza repintarla al desbloquear (Widgets.java).
	{"updated_at", "widgets.updatedAt"},
}

// muestras son los eventos inventados de la muestra de Calendar, los mismos de Apple.
var muestras = map[string]string{
	"sample_meeting": "widgets.sampleMeeting", "sample_lunch": "widgets.sampleLunch",
}

// crear es el rótulo de «create» en cada producto: el de Calendar es «Crear evento».
var crear = map[string]string{
	"contacts": "widgets.newContact", "notes": "widgets.newNote", "docs": "widgets.newDocument",
	"sheets": "widgets.newSpreadsheet", "slides": "widgets.newPresentation",
}

var (
	reBundle  = regexp.MustCompile(`^eu\.sytue\.[a-z][a-z0-9]*$`)
	reEsquema = regexp.MustCompile(`^sytue-[a-z][a-z0-9]*$`)
)

// widget es el catálogo del widget de una app: lo que va a assets/sytue-widget.json y
// lo que el manifiesto y los recursos necesitan de él.
type widget struct {
	id, nombre string
	producto   string
	locales    []string // en el orden de los ficheros
	recursos   map[string]map[string]string
	json       pyjson.Objeto
}

// metadatos lee el catálogo del widget de appdir: su FyneApp.toml y los catálogos de
// i18n de apps/nucleo.
func metadatos(fyne, appdir string) (*widget, error) {
	texto, err := os.ReadFile(filepath.Join(appdir, "FyneApp.toml")) //nolint:gosec // G304: el FyneApp.toml de la app que se empaqueta.
	if err != nil {
		return nil, err
	}
	datos, err := toml.Decodificar(string(texto))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(appdir, "FyneApp.toml"), err)
	}
	detalles, err := tabla(datos, "Details")
	if err != nil {
		return nil, err
	}
	desarrollo, err := tabla(datos, "Development")
	if err != nil {
		return nil, err
	}
	bundle, err1 := cadena(detalles, "ID")
	esquema, err2 := cadena(desarrollo, "esquema")
	nombreApp, err3 := cadena(detalles, "Name")
	if err := errors.Join(err1, err2, err3); err != nil {
		return nil, err
	}
	if !reBundle.MatchString(bundle) || !reEsquema.MatchString(esquema) {
		return nil, errors.New("identificador o esquema de widget inválido")
	}
	producto := strings.TrimPrefix(esquema, "sytue-")
	if rawConjunto, ok := desarrollo["conjunto_apple"].(string); ok && strings.TrimSpace(rawConjunto) != "" && producto != "" {
		nombreApp = "Sytue " + strings.ToUpper(producto[:1]) + producto[1:]
	}
	acciones, err := accionesWidget(desarrollo, producto)
	if err != nil {
		return nil, err
	}
	w := &widget{id: bundle, nombre: nombreApp, producto: producto, recursos: map[string]map[string]string{}}
	locales, err := w.leerLocales(fyne, producto)
	if err != nil {
		return nil, err
	}
	w.json = pyjson.Objeto{}.Con("version", 1).Con("id", bundle).Con("name", nombreApp).Con("scheme", esquema).
		Con("product", producto).Con("actions", acciones).Con("locales", locales)
	return w, nil
}

// accionesWidget son las de widget_acciones, sin «search», comprobadas contra las
// permitidas del producto (tools/internal/catalogo).
func accionesWidget(desarrollo map[string]any, producto string) ([]string, error) {
	declaradas := ""
	if v, ok := desarrollo["widget_acciones"]; ok {
		s, esCadena := v.(string)
		if !esCadena {
			return nil, errors.New("widget_acciones no es una cadena")
		}
		declaradas = s
	}
	// «search» ya no es una acción de los widgets (2026-11-24, ADR 0078): se ignora si un
	// FyneApp.toml aún la declara (Mail, que cambia en otra rama).
	acciones := []string{}
	for a := range strings.SplitSeq(declaradas, ",") {
		if a != "search" {
			acciones = append(acciones, a)
		}
	}
	permitidas := catalogo.AccionesPermitidas(producto)
	bien := len(acciones) > 0 && acciones[0] == "open"
	vistas := map[string]bool{}
	for _, a := range acciones {
		bien = bien && !vistas[a] && slices.Contains(permitidas, a)
		vistas[a] = true
	}
	if !bien {
		return nil, errors.New("acciones del widget no permitidas")
	}
	return acciones, nil
}

// leerLocales son los rótulos de cada idioma de apps/nucleo/i18n/locales.
func (w *widget) leerLocales(fyne, producto string) (pyjson.Objeto, error) {
	dir := filepath.Join(filepath.Dir(filepath.Clean(fyne)), "nucleo", "i18n", "locales")
	fuentes, err := ficherosCon(dir, ".json")
	if err != nil {
		return nil, err
	}
	locales := pyjson.Objeto{}
	for _, fuente := range fuentes {
		datos, err := os.ReadFile(filepath.Join(dir, fuente)) //nolint:gosec // G304: los catálogos de i18n del árbol.
		if err != nil {
			return nil, err
		}
		v, err := pyjson.LeerOrdenado(datos)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fuente, err)
		}
		catalogoI18n, ok := v.(pyjson.Objeto)
		if !ok {
			return nil, fmt.Errorf("%s no es un objeto", fuente)
		}
		rotulos := pyjson.Objeto{}
		for _, e := range etiquetas {
			valor, err := clave(catalogoI18n, e[1], fuente)
			if err != nil {
				return nil, err
			}
			rotulos = rotulos.Con(e[0], valor)
		}
		// Sin datos (sin sesión, caducado), el widget dice qué es la app en vez de quedarse
		// en blanco, con «Abrir» debajo: la misma descripción que el de Apple.
		descripcion, err := clave(catalogoI18n, "app."+producto+".description", fuente)
		if err != nil {
			return nil, err
		}
		rotulos = rotulos.Con("description", descripcion)
		// Y «create» con el rótulo de su producto, en su sitio.
		crearValor, err := clave(catalogoI18n, valorO(crear, producto, "widgets.create"), fuente)
		if err != nil {
			return nil, err
		}
		rotulos = rotulos.Con("create", crearValor)
		locale := strings.TrimSuffix(fuente, ".json")
		locales = locales.Con(locale, rotulos)
		w.locales = append(w.locales, locale)
		if w.recursos[locale], err = w.recursosDe(rotulos, catalogoI18n, fuente); err != nil {
			return nil, err
		}
	}
	en, _ := locales.Valor("en")
	enObj, _ := en.(pyjson.Objeto)
	noLeidos, _ := enObj.Valor("unread")
	if _, ok := noLeidos.(pyjson.Objeto); !ok {
		return nil, errors.New("catálogo nativo incompleto")
	}
	return locales, nil
}

// recursosDe son los textos que el sistema enseña sin la app, los de escribirNombres: el
// nombre, «Abrir», la descripción y la muestra del selector. Uno que no es una cadena lo
// rechaza escribirNombres.
func (w *widget) recursosDe(rotulos, catalogoI18n pyjson.Objeto, fuente string) (map[string]string, error) {
	recursos := map[string]string{"name": w.nombre}
	for _, c := range []string{"open", "description"} {
		valor, _ := rotulos.Valor(c)
		if s, ok := valor.(string); ok {
			recursos[c] = s
		}
	}
	for c, k := range muestras {
		valor, err := clave(catalogoI18n, k, fuente)
		if err != nil {
			return nil, err
		}
		if s, ok := valor.(string); ok {
			recursos[c] = s
		}
	}
	return recursos, nil
}

// clave es `catalogo[clave]`: un KeyError si no está.
func clave(o pyjson.Objeto, c, fuente string) (any, error) {
	v, ok := o.Valor(c)
	if !ok {
		return nil, fmt.Errorf("KeyError: %s (%s)", strconv.Quote(c), fuente)
	}
	return v, nil
}

func valorO(m map[string]string, clave, otro string) string {
	if v, ok := m[clave]; ok {
		return v
	}
	return otro
}

func tabla(datos map[string]any, clave string) (map[string]any, error) {
	v, ok := datos[clave].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("FyneApp.toml sin la tabla [%s]", clave)
	}
	return v, nil
}

func cadena(datos map[string]any, clave string) (string, error) {
	v, ok := datos[clave].(string)
	if !ok {
		return "", fmt.Errorf("FyneApp.toml sin la cadena %s", clave)
	}
	return v, nil
}

// ficherosCon son los nombres de dir que acaban en sufijo, ordenados (el
// `sorted(dir.glob("*" + sufijo))` del guion).
func ficherosCon(dir, sufijo string) ([]string, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var nombres []string
	for _, e := range entradas {
		if strings.HasSuffix(e.Name(), sufijo) {
			nombres = append(nombres, e.Name())
		}
	}
	return nombres, nil
}

// fondo pone el trabajo del widget y, con Go, el relevo de One y el permiso de red
// del trabajo.
func fondo(raiz, app *xmlpy.Elemento, appid string, conGo bool) error {
	for _, n := range []string{"eu.sytue.nativo.RefrescoWidgets", "eu.sytue.nativo.RelevoWidgets"} {
		if app.ConAtributo("*", nombre, n) != nil {
			return errors.New("componente del refresco de widgets duplicado: " + n)
		}
	}
	// BIND_JOB_SERVICE: solo el sistema puede arrancarlo, y JobScheduler no lo encola sin él.
	servicio := app.Sub("service", xmlpy.Atributo{Nombre: nombre, Valor: "eu.sytue.nativo.RefrescoWidgets"},
		xmlpy.Atributo{Nombre: attr + "permission", Valor: "android.permission.BIND_JOB_SERVICE"},
		xmlpy.Atributo{Nombre: attr + "exported", Valor: "false"})
	valorGo := "false"
	if conGo {
		valorGo = "true"
	}
	servicio.Sub("meta-data", xmlpy.Atributo{Nombre: nombre, Valor: "eu.sytue.widgets.go"},
		xmlpy.Atributo{Nombre: attr + "value", Valor: valorGo})
	if !conGo {
		return nil
	}
	// Exportado sin permiso a propósito: un permiso `signature` no vale entre quince apps
	// con quince certificados. RelevoWidgets.call comprueba al llamante (One, firma fijada).
	app.Sub("provider", xmlpy.Atributo{Nombre: nombre, Valor: "eu.sytue.nativo.RelevoWidgets"},
		xmlpy.Atributo{Nombre: attr + "authorities", Valor: appid + ".sytue.widgets"},
		xmlpy.Atributo{Nombre: attr + "exported", Valor: "true"},
		xmlpy.Atributo{Nombre: attr + "grantUriPermissions", Valor: "false"})
	// El trabajo con red (setRequiredNetworkType) lo exige desde Android 14.
	const red = "android.permission.ACCESS_NETWORK_STATE"
	if raiz.ConAtributo("uses-permission", nombre, red) == nil {
		raiz.Insertar(raiz.Indice(app), xmlpy.Nuevo("uses-permission", xmlpy.Atributo{Nombre: nombre, Valor: red}))
	}
	return nil
}

func escribirXML(ruta string, raiz *xmlpy.Elemento) error {
	if err := comopython.CrearCarpetas(filepath.Dir(ruta)); err != nil {
		return err
	}
	return xmlpy.Escribir(ruta, raiz, registrados)
}

// iconosFyne son los únicos recursos que genera Fyne. Nuevos recursos exigen revisar
// su conservación.
var iconosFyne = []string{
	"icon.png", "ic_launcher.png", "ic_launcher_foreground.png",
	"ic_launcher_background.png", "ic_launcher_monochrome.png", "ic_launcher.xml", "ic_launcher_round.xml",
}

// iconos copia a res los iconos de Fyne (original es el res/ del APK) y devuelve los
// atributos de <application> que los nombran.
func iconos(original, res string) ([]xmlpy.Atributo, error) {
	adaptativo, legado := false, ""
	err := recorrer(original, func(ruta, rel string) error {
		partes := strings.Split(filepath.ToSlash(rel), "/")
		base := filepath.Base(ruta)
		deIconos := strings.HasPrefix(partes[0], "mipmap-") || strings.HasPrefix(partes[0], "drawable")
		if len(partes) != 2 || !slices.Contains(iconosFyne, base) || !deIconos {
			return errors.New("recurso Fyne nuevo que no se puede descartar: " + rel)
		}
		destino := filepath.Join(res, rel)
		if err := comopython.CrearCarpetas(filepath.Dir(destino)); err != nil {
			return err
		}
		if filepath.Ext(base) == ".png" {
			if base == "icon.png" || base == "ic_launcher.png" {
				legado = "@" + strings.Split(partes[0], "-")[0] + "/" + strings.TrimSuffix(base, ".png")
			}
			return copiarFichero(ruta, destino)
		}
		adaptativo = true
		// El XML del APK es binario; se reconstruye por sus capas PNG existentes.
		icono, err := iconoAdaptativo(original, partes[0])
		if err != nil {
			return err
		}
		return escribirXML(destino, icono)
	})
	switch {
	case err != nil:
		return nil, err
	case adaptativo:
		return []xmlpy.Atributo{
			{Nombre: attr + "icon", Valor: "@mipmap/ic_launcher"},
			{Nombre: attr + "roundIcon", Valor: "@mipmap/ic_launcher_round"},
		}, nil
	case legado != "":
		return []xmlpy.Atributo{{Nombre: attr + "icon", Valor: legado}}, nil
	}
	return nil, errors.New("APK sin el icono original de Fyne")
}

func iconoAdaptativo(original, carpeta string) (*xmlpy.Elemento, error) {
	raiz := xmlpy.Nuevo("adaptive-icon")
	for _, capa := range []string{"background", "foreground", "monochrome"} {
		if capa == "monochrome" && !strings.Contains(carpeta, "v33") {
			continue
		}
		n := "ic_launcher_" + capa
		if !hayEnAlgunaCarpeta(original, n+".png") {
			if capa == "monochrome" {
				continue
			}
			return nil, errors.New("falta la capa de icono " + capa)
		}
		raiz.Sub(capa, xmlpy.Atributo{Nombre: attr + "drawable", Valor: "@mipmap/" + n})
	}
	return raiz, nil
}

// hayEnAlgunaCarpeta es `list(dir.glob("*/" + nombre))` no vacío.
func hayEnAlgunaCarpeta(dir, nombreFichero string) bool {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entradas {
		if _, err := os.Lstat(filepath.Join(dir, e.Name(), nombreFichero)); err == nil {
			return true
		}
	}
	return false
}

// recorrer llama a cada con los ficheros de dir en el orden de
// `sorted(dir.rglob("*"))` (por componentes, que es el de WalkDir), con su ruta
// relativa. Un dir que no existe no tiene ficheros, como en rglob.
func recorrer(dir string, cada func(ruta, rel string) error) error {
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info, err := os.Stat(ruta); err != nil || !info.Mode().IsRegular() {
			return nil //nolint:nilerr // is_file(): un enlace roto o una carpeta no son ficheros.
		}
		rel, err := filepath.Rel(dir, ruta)
		if err != nil {
			return err
		}
		return cada(ruta, rel)
	})
}

// preparar es la edición conectada: los widgets, el trabajo con la app cerrada y
// los iconos, enlazados con aapt2.
func preparar(o opciones) error {
	// La demo de los cimientos no es un producto (eu.sytue.fyne.demo, sin tienda): no
	// lleva widgets, y su identificador no pasa la validación de los de la suite.
	// Sin esto, release-mobile se caía al empaquetarla y no salía ningún AAB.
	if filepath.Base(resolver(o.appdir)) == "demo" {
		return nil
	}
	w, err := metadatos(o.fyne, o.appdir)
	if err != nil {
		return err
	}
	raiz, err := xmlpy.Leer(o.manifiesto)
	if err != nil {
		return err
	}
	app := raiz.Primero("application")
	if paquete, ok := raiz.Valor("package"); !ok || paquete != w.id || app == nil {
		return errors.New("el manifiesto no corresponde al producto")
	}
	if app.ConAtributo("receiver", nombre, "eu.sytue.nativo.Widgets") != nil {
		return errors.New("receptor de widgets duplicado")
	}
	temporal, err := os.MkdirTemp("", "sytue-android-widget-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(temporal) }()
	res := filepath.Join(temporal, "res")
	if err := copiarArbol(filepath.Join(o.fyne, "android", "res"), res); err != nil {
		return err
	}
	if err := elegirMuestra(res, w.producto); err != nil {
		return err
	}
	atributos, err := iconos(filepath.Join(o.apkRoot, "res"), res)
	if err != nil {
		return err
	}
	app.PonerVarios(atributos)
	receptorDeWidgets(app, w.nombre)
	if err := fondo(raiz, app, w.id, fondoGo); err != nil {
		return err
	}
	manifiesto := filepath.Join(temporal, "AndroidManifest.xml")
	if err := escribirXML(manifiesto, raiz); err != nil {
		return err
	}
	if err := w.escribirNombres(res); err != nil {
		return err
	}
	compilado, enlazado := filepath.Join(temporal, "compiled.zip"), filepath.Join(temporal, "resources.apk")
	if err := o.aapt("compile", "--dir", res, "-o", compilado); err != nil {
		return err
	}
	if err := o.aapt("link", "-o", enlazado, "--manifest", manifiesto, "-I", o.androidJar,
		"--min-sdk-version", strconv.Itoa(o.minSDK), "--target-sdk-version", strconv.Itoa(o.targetSDK),
		"--auto-add-overlay", compilado); err != nil {
		return err
	}
	// Cambiar la tabla sin cambiar los XML enlazados dejaría referencias inválidas.
	if err := sustituirRecursos(o.apkRoot, enlazado); err != nil {
		return err
	}
	assets := filepath.Join(o.apkRoot, "assets")
	if err := comopython.CrearCarpeta(assets); err != nil {
		return err
	}
	texto, err := pyjson.Codificar(w.json, pyjson.Opciones{Unicode: true, Compacto: true})
	if err != nil {
		return err
	}
	return comopython.Escribir(filepath.Join(assets, "sytue-widget.json"), []byte(texto))
}

// receptorDeWidgets declara el AppWidgetProvider de la app, con los avisos que lo repintan.
func receptorDeWidgets(app *xmlpy.Elemento, nombreApp string) {
	receptor := app.Sub("receiver", xmlpy.Atributo{Nombre: nombre, Valor: "eu.sytue.nativo.Widgets"},
		xmlpy.Atributo{Nombre: attr + "exported", Valor: "false"}, xmlpy.Atributo{Nombre: attr + "label", Valor: nombreApp})
	filtro := receptor.Sub("intent-filter")
	for _, accion := range avisosDelReceptor {
		filtro.Sub("action", xmlpy.Atributo{Nombre: nombre, Valor: accion})
	}
	receptor.Sub("meta-data", xmlpy.Atributo{Nombre: nombre, Valor: "android.appwidget.provider"},
		xmlpy.Atributo{Nombre: attr + "resource", Valor: "@xml/sytue_widget_info"})
}

// elegirMuestra deja en res una sola muestra para el selector de widgets, la del producto.
func elegirMuestra(res, producto string) error {
	calendar := filepath.Join(res, "layout", muestraCalendar)
	if producto == "calendar" {
		return os.Rename(calendar, filepath.Join(res, "layout", muestra))
	}
	return os.Remove(calendar)
}

// escribirNombres deja en cada idioma el nombre del widget, su «Abrir» —el layout inicial
// también lleva el idioma del SO antes del primer callback— y lo que el selector de
// widgets dice de él debajo del nombre (android:description), que era otra vez el nombre.
func (w *widget) escribirNombres(res string) error {
	for _, locale := range w.locales {
		recursos := xmlpy.Nuevo("resources")
		for _, c := range []string{"name", "open", "description", "sample_meeting", "sample_lunch"} {
			texto, ok := w.recursos[locale][c]
			if !ok {
				return fmt.Errorf("el rótulo «%s» de %s no es una cadena", c, locale)
			}
			recursos.Sub("string", xmlpy.Atributo{Nombre: "name", Valor: "sytue_widget_" + c},
				xmlpy.Atributo{Nombre: "formatted", Valor: "false"}).Texto = strings.ReplaceAll(texto, "'", `\'`)
		}
		calificador := "values-" + locale
		if locale == "en" {
			calificador = "values"
		}
		if err := escribirXML(filepath.Join(res, calificador, "sytue_widget.xml"), recursos); err != nil {
			return err
		}
	}
	return nil
}

// resolver es `Path(ruta).resolve()`: absoluta y sin enlaces simbólicos, aunque no exista.
func resolver(ruta string) string {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return ruta
	}
	if resuelta, err := filepath.EvalSymlinks(abs); err == nil {
		return resuelta
	}
	return abs
}
