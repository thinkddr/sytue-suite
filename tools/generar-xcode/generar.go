// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// generador reúne lo que se lee una vez (catálogo, interruptor, grupo, idiomas) y
// lo que se ha generado, en orden.
type generador struct {
	raiz         string
	cat          *catalogo.Catalogo
	widgetsApple bool
	entorno      []string // el de empaquetar.sh: SYTUE_WIDGETS_APPLE resuelto
	grupo        string   // GrupoWidgets, solo si alguna app tiene widget
	idiomas      []idioma

	// Las llamadas a empaquetar.sh, hechas antes y en paralelo (ver precalcular).
	mu      sync.Mutex
	guiones map[string]string

	rutas     []string
	contenido map[string][]byte
}

// idioma es un locale de apps/nucleo/i18n con lo que de él lleva la extensión.
type idioma struct {
	nombre, cadenas, plurales string
}

func nuevoGenerador(raiz string) (*generador, error) {
	cat, err := catalogo.Cargar(raiz)
	if err != nil {
		return nil, err
	}
	g := &generador{raiz: cat.Raiz, cat: cat, guiones: map[string]string{}, contenido: map[string][]byte{}}
	if g.widgetsApple, err = catalogo.WidgetsApple(g.raiz); err != nil {
		return nil, err
	}
	if g.entorno, err = catalogo.EntornoEmpaquetar(g.raiz); err != nil {
		return nil, err
	}
	if g.algunaConWidget() {
		if g.grupo, err = catalogo.GrupoWidgets(g.raiz); err != nil {
			return nil, err
		}
		if g.idiomas, err = idiomasWidgets(g.raiz, g.cat); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func (g *generador) algunaConWidget() bool {
	for _, a := range g.cat.Apps {
		if a.ConWidget() {
			return true
		}
	}
	return false
}

func (g *generador) algunaConArchivos() bool {
	for _, a := range g.cat.Apps {
		if a.Archivos {
			return true
		}
	}
	return false
}

func (g *generador) idiomasNombres() []string {
	nombres := make([]string, 0, len(g.idiomas))
	for _, i := range g.idiomas {
		nombres = append(nombres, i.nombre)
	}
	return nombres
}

func (g *generador) escribir(ruta string, contenido []byte) {
	if _, ya := g.contenido[ruta]; !ya {
		g.rutas = append(g.rutas, ruta)
	}
	g.contenido[ruta] = contenido
}

func (g *generador) texto(ruta, contenido string) { g.escribir(ruta, []byte(contenido)) }

// --- empaquetar.sh -------------------------------------------------------------

// llamada es una invocación de empaquetar.sh: con `entorno`, con el interruptor de
// los widgets resuelto aquí (derechos-tienda y derechos-sesion, como generar.py).
type llamada struct {
	args    []string
	entorno bool
}

func (l llamada) clave() string { return fmt.Sprint(l.entorno, l.args) }

// llamadas son todas las que hará la generación: cada una son ~200 ms de bash y en
// serie se llevaban la mitad del tiempo de generar.py.
func (g *generador) llamadas() []llamada {
	cmd := func(a *catalogo.App) string { return filepath.Join(catalogo.Fyne(g.raiz), "cmd", a.Clave) }
	var ls []llamada
	for _, a := range g.cat.Apps {
		if len(a.Conjunto) > 0 {
			ls = append(ls, llamada{args: []string{"nombre-apple", cmd(a)}})
		}
		if a.Archivos {
			for _, p := range []string{"macos", "ios"} {
				ls = append(ls, llamada{args: []string{"derechos-archivos", cmd(a), catalogo.Equipo, p}})
			}
		}
		if a.ContenidaEn == "" {
			ls = append(ls, llamada{args: []string{"derechos-tienda", cmd(a), catalogo.Equipo}, entorno: true},
				llamada{args: []string{"derechos-sesion", cmd(a), catalogo.Equipo, "ios"}, entorno: true})
		}
	}
	return ls
}

// precalcular hace todas las llamadas a empaquetar.sh en paralelo. Cada una solo lee
// el árbol, y el resultado se guarda por llamada: el orden de los ficheros no cambia.
func (g *generador) precalcular() error {
	ls := g.llamadas()
	errs := make([]error, len(ls))
	turnos := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, l := range ls {
		wg.Add(1)
		turnos <- struct{}{}
		go func() {
			defer func() { <-turnos; wg.Done() }()
			_, errs[i] = g.empaquetar(l)
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (g *generador) empaquetar(l llamada) (string, error) {
	g.mu.Lock()
	salida, ya := g.guiones[l.clave()]
	g.mu.Unlock()
	if ya {
		return salida, nil
	}
	var entorno []string
	if l.entorno {
		entorno = g.entorno
	}
	salida, err := catalogo.Empaquetar(g.raiz, entorno, l.args...)
	if err != nil {
		return "", err
	}
	g.mu.Lock()
	g.guiones[l.clave()] = salida
	g.mu.Unlock()
	return salida, nil
}

func (g *generador) nombreTienda(a *catalogo.App) (string, error) {
	if len(a.Conjunto) == 0 {
		return a.Nombre, nil
	}
	salida, err := g.empaquetar(llamada{args: []string{"nombre-apple", filepath.Join(catalogo.Fyne(g.raiz), "cmd", a.Clave)}})
	return strings.TrimSpace(salida), err
}

func (g *generador) derechos(orden string, a *catalogo.App, extra ...string) (string, error) {
	args := append([]string{orden, filepath.Join(catalogo.Fyne(g.raiz), "cmd", a.Clave), catalogo.Equipo}, extra...)
	return g.empaquetar(llamada{args: args, entorno: orden != "derechos-archivos"})
}

// --- La generación --------------------------------------------------------------

// generar deja en g todo lo que es de esta herramienta, en el orden de generar.py.
func (g *generador) generar() error {
	if err := g.precalcular(); err != nil {
		return err
	}
	for _, p := range []string{"ios", "macos"} {
		g.texto("Info-"+p+".plist", infoPlist(p))
	}
	if g.algunaConWidget() {
		g.texto("widgets/Puente-Info.plist", plist.Texto(map[string]any{
			"CFBundleDevelopmentRegion": "en", "CFBundleExecutable": "$(EXECUTABLE_NAME)",
			"CFBundleIdentifier": "$(PRODUCT_BUNDLE_IDENTIFIER)", "CFBundleInfoDictionaryVersion": "6.0",
			"CFBundleName": "$(PRODUCT_NAME)", "CFBundlePackageType": "FMWK",
			"CFBundleShortVersionString": "$(MARKETING_VERSION)", "CFBundleVersion": "$(CURRENT_PROJECT_VERSION)",
		}))
		// Manifiesto de privacidad de las extensiones: no rastrean, no recogen datos y no
		// usan ninguna API de «motivo requerido» (ni UserDefaults, ni fechas de ficheros, ni
		// systemUptime). Leen un JSON del App Group con FileHandle. Si eso cambia, se
		// declara aquí.
		g.texto("widgets/PrivacyInfo.xcprivacy", plist.Texto(map[string]any{
			"NSPrivacyTracking": false, "NSPrivacyTrackingDomains": []any{},
			"NSPrivacyCollectedDataTypes": []any{}, "NSPrivacyAccessedAPITypes": []any{},
		}))
		for _, i := range g.idiomas {
			g.texto("widgets/locales/"+i.nombre+".lproj/Localizable.strings", i.cadenas)
			g.texto("widgets/locales/"+i.nombre+".lproj/Localizable.stringsdict", i.plurales)
		}
	}
	proyecto, err := g.pbxproj()
	if err != nil {
		return err
	}
	g.texto(catalogo.Proyecto+"/project.pbxproj", proyecto)
	g.texto(catalogo.Proyecto+"/project.xcworkspace/contents.xcworkspacedata",
		"<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<Workspace\n   version = \"1.0\">\n"+
			"   <FileRef\n      location = \"self:\">\n   </FileRef>\n</Workspace>\n")
	for _, a := range g.cat.Apps {
		var err error
		if a.ContenidaEn != "" {
			err = g.generarContenida(a)
		} else {
			err = g.generarApp(a)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// generarContenida: sin target en las tiendas de Apple, solo lo que usan el .dmg de
// Developer ID y la CLI (empaquetar.sh lee el manifiesto de aquí) y sus extensiones.
func (g *generador) generarContenida(a *catalogo.App) error {
	if err := g.generarArchivos(a); err != nil {
		return err
	}
	privacidad, err := privacidadApp(g.raiz, a, nil)
	if err != nil {
		return err
	}
	g.texto(a.Clave+"/PrivacyInfo.xcprivacy", privacidad)
	return g.generarWidgets(a, false)
}

func (g *generador) generarArchivos(a *catalogo.App) error {
	if !a.Archivos {
		return nil
	}
	for _, p := range []string{"macos", "ios"} {
		derechos, err := g.derechos("derechos-archivos", a, p)
		if err != nil {
			return err
		}
		g.texto(a.Clave+"/archivos/"+p+".entitlements", derechos)
	}
	g.texto(a.Clave+"/archivos/Info.plist", infoArchivos())
	return nil
}

func (g *generador) generarWidgets(a *catalogo.App, conjunto bool) error {
	if !a.ConWidget() {
		return nil
	}
	g.texto(a.Clave+"/widgets/Info.plist", plist.Texto(g.infoWidgets(a)))
	icono, err := iconoWidgets(filepath.Join(catalogo.Fyne(g.raiz), "cmd", a.Clave, a.Icono))
	if err != nil {
		return err
	}
	g.escribir(a.Clave+"/widgets/Icon.png", icono)
	if conjunto && len(a.Conjunto) > 0 {
		info, err := g.infoWidgetsConjunto(a)
		if err != nil {
			return err
		}
		g.texto(a.Clave+"/widgets-conjunto/Info.plist", info)
	}
	for _, p := range []string{"ios", "macos"} {
		g.texto(a.Clave+"/widgets/"+p+".entitlements", catalogo.DerechosWidgets(a, p, g.grupo))
	}
	return nil
}

func (g *generador) generarApp(a *catalogo.App) error {
	c := a.Clave
	esquema, err := g.esquema(a)
	if err != nil {
		return err
	}
	g.texto(catalogo.Proyecto+"/xcshareddata/xcschemes/"+c+".xcscheme", esquema)
	// Una composición nativa común para todas, con sus vectores y colores de
	// branding/marks. Los Icon.png de cmd siguen sirviendo a los otros sistemas.
	descriptor, capas, err := iconoApple(g.raiz, a)
	if err != nil {
		return err
	}
	g.texto(c+"/AppIcon.icon/icon.json", pyjson.DebeCon(descriptor, pyjson.Opciones{Sangria: 2})+"\n")
	for _, capa := range capas {
		g.texto(c+"/AppIcon.icon/Assets/"+capa.nombre, capa.dibujo)
	}
	// LOS DERECHOS DE LA MAC APP STORE, los de empaquetar.sh (y su guardián), no otros.
	tienda, err := g.derechos("derechos-tienda", a)
	if err != nil {
		return err
	}
	g.texto(c+"/tienda.entitlements", tienda)
	// La misma sesión de la suite y el contenedor que usa el empaquetador, fusionados
	// con los enlaces y extensiones propios de cada producto.
	sesion, err := g.derechos("derechos-sesion", a, "ios")
	if err != nil {
		return err
	}
	ios, err := cuerpoPlist(sesion)
	if err != nil {
		return err
	}
	if a.Enlaces != "" {
		ios += "\t<key>com.apple.developer.associated-domains</key><array><string>applinks:" +
			a.Enlaces + "." + catalogo.Dominio + "</string></array>\n"
	}
	if err := g.generarArchivos(a); err != nil {
		return err
	}
	g.texto(c+"/ios.entitlements", plistDeUnaLinea(ios))
	privacidad, err := privacidadApp(g.raiz, a, g.cat)
	if err != nil {
		return err
	}
	g.texto(c+"/PrivacyInfo.xcprivacy", privacidad)
	return g.generarWidgets(a, true)
}

// --- Plists ---------------------------------------------------------------------

// plistDeUnaLinea es el plist de una línea por clave de empaquetar.sh: el mismo
// formato que sus derechos, para que se puedan unir.
func plistDeUnaLinea(cuerpo string) string {
	return "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" " +
		"\"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n<plist version=\"1.0\"><dict>\n" + cuerpo + "</dict></plist>\n"
}

// cuerpoPlist es lo de dentro del <dict> de un plist de una línea por clave.
func cuerpoPlist(texto string) (string, error) {
	_, despues, ok := strings.Cut(texto, "<dict>\n")
	fin := strings.LastIndex(despues, "</dict>")
	if !ok || fin < 0 {
		return "", fmt.Errorf("los derechos de empaquetar.sh no son un plist de una línea por clave:\n%s", texto)
	}
	return despues[:fin], nil
}

// infoPlist son los dos Info.plist compartidos de los targets de app.
//
// Algoritmos estándar y distribución sin Francia: FALSE indica exención de
// documentación, no ausencia de cifrado. Revisar antes de habilitar Francia.
// ci_post_clone.sh admite TRUE + código si el workflow de la app aporta el que Apple
// aprobó; TRUE sin código bloquea la subida (error 90592).
func infoPlist(plataforma string) string {
	comunes := `	<key>CFBundleDevelopmentRegion</key><string>en</string>
	<key>CFBundleExecutable</key><string>$(EXECUTABLE_NAME)</string>
	<key>CFBundleIdentifier</key><string>$(PRODUCT_BUNDLE_IDENTIFIER)</string>
	<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
	<key>CFBundleName</key><string>$(PRODUCT_NAME)</string>
	<key>CFBundlePackageType</key><string>$(PRODUCT_BUNDLE_PACKAGE_TYPE)</string>
	<key>CFBundleShortVersionString</key><string>$(MARKETING_VERSION)</string>
	<key>CFBundleVersion</key><string>$(CURRENT_PROJECT_VERSION)</string>
	<key>ITSAppUsesNonExemptEncryption</key><false/>
`
	extras := map[string]string{
		// Sin UIRequiresFullScreen, con 120 Hz y con ratón: ver `plist_apple` (empaquetar.sh).
		"ios": `	<key>CADisableMinimumFrameDurationOnPhone</key><true/>
	<key>CFBundleDisplayName</key><string>$(PRODUCT_NAME)</string>
	<key>LSRequiresIPhoneOS</key><true/>
	<key>LSSupportsOpeningDocumentsInPlace</key><true/>
	<key>UIApplicationSceneManifest</key><dict>
		<key>UIApplicationSupportsMultipleScenes</key><false/>
	</dict>
	<key>UIApplicationSupportsIndirectInputEvents</key><true/>
	<key>UIFileSharingEnabled</key><true/>
	<key>UILaunchScreen</key><dict/>
	<key>UIRequiredDeviceCapabilities</key><array><string>arm64</string></array>
	<key>UISupportedInterfaceOrientations</key><array>
		<string>UIInterfaceOrientationPortrait</string>
		<string>UIInterfaceOrientationLandscapeLeft</string>
		<string>UIInterfaceOrientationLandscapeRight</string>
	</array>
	<key>UISupportedInterfaceOrientations~ipad</key><array>
		<string>UIInterfaceOrientationPortrait</string>
		<string>UIInterfaceOrientationPortraitUpsideDown</string>
		<string>UIInterfaceOrientationLandscapeLeft</string>
		<string>UIInterfaceOrientationLandscapeRight</string>
	</array>
`,
		"macos": `	<key>LSApplicationCategoryType</key><string>public.app-category.productivity</string>
	<key>LSMinimumSystemVersion</key><string>$(MACOSX_DEPLOYMENT_TARGET)</string>
	<key>NSHighResolutionCapable</key><true/>
	<key>NSSupportsAutomaticGraphicsSwitching</key><true/>
`,
	}
	// El aviso que encabeza los Info.plist versionados: --comprobar exige estos bytes.
	aviso := "<!--\n  SPDX-License-Identifier: Apache-2.0\n" +
		"  Copyright (c) 2026 Daniel Delgado Ramos\n\n" +
		"  GENERADO por tools/generar-xcode para los targets de app de Sytue.xcodeproj.\n" +
		"  plist_apple añade los esquemas, documentos y permisos de cada app.\n" +
		"  Cifrado estándar sin distribución en Francia: exento de documentación (FALSE).\n" +
		"  Ver apps/fyne/appstore/README.md, «Cifrado».\n-->\n"
	return strings.Replace(plistDeUnaLinea(comunes+extras[plataforma]), "<plist version=", aviso+"<plist version=", 1)
}

// infoArchivos es el Info.plist de la extensión File Provider
// (NSFileProviderReplicatedExtension).
func infoArchivos() string {
	return plistDeUnaLinea(`	<key>CFBundleDevelopmentRegion</key><string>en</string>
	<key>CFBundleDisplayName</key><string>Sytue Drive</string>
	<key>CFBundleExecutable</key><string>$(EXECUTABLE_NAME)</string>
	<key>CFBundleIdentifier</key><string>$(PRODUCT_BUNDLE_IDENTIFIER)</string>
	<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
	<key>CFBundleName</key><string>$(PRODUCT_NAME)</string>
	<key>CFBundlePackageType</key><string>$(PRODUCT_BUNDLE_PACKAGE_TYPE)</string>
	<key>CFBundleShortVersionString</key><string>$(MARKETING_VERSION)</string>
	<key>CFBundleVersion</key><string>$(CURRENT_PROJECT_VERSION)</string>
	<key>NSExtension</key><dict>
		<key>NSExtensionFileProviderDocumentGroup</key><string>$(SYTUE_GRUPO_ARCHIVOS)</string>
		<key>NSExtensionFileProviderSupportsEnumeration</key><true/>
		<key>NSExtensionPointIdentifier</key><string>com.apple.fileprovider-nonui</string>
		<key>NSExtensionPrincipalClass</key><string>$(PRODUCT_MODULE_NAME).Proveedor</string>
	</dict>
`)
}

func (g *generador) infoWidgets(a *catalogo.App) map[string]any {
	return map[string]any{
		"CFBundleDevelopmentRegion": "en", "CFBundleDisplayName": a.Nombre,
		"CFBundleExecutable": "$(EXECUTABLE_NAME)", "CFBundleIdentifier": "$(PRODUCT_BUNDLE_IDENTIFIER)",
		"CFBundleInfoDictionaryVersion": "6.0", "CFBundleName": "$(PRODUCT_NAME)",
		"CFBundlePackageType": "XPC!", "CFBundleShortVersionString": "$(MARKETING_VERSION)",
		"CFBundleVersion": "$(CURRENT_PROJECT_VERSION)", "ITSAppUsesNonExemptEncryption": false,
		"NSExtension":       map[string]any{"NSExtensionPointIdentifier": "com.apple.widgetkit-extension"},
		"SytueWidgetBundle": a.ID, "SytueWidgetProduct": a.Marca,
		"SytueWidgetGroup": g.grupo, "SytueWidgetScheme": "sytue-" + a.Marca,
		"SytueWidgetActions": a.WidgetAcciones,
	}
}

// infoWidgetsConjunto es el Info.plist de la extensión de widgets de un conjunto: la
// del anfitrión con su nombre de tienda y `SytueWidgetSecciones`, lo que
// Widgets.swift lee de cada sección (SytueWidgetConfiguration(section:)). El `kind` de
// cada una es `<id>.widgets.<producto>[.<acción>]`; el del anfitrión no cambia
// (`<id>.widgets`).
func (g *generador) infoWidgetsConjunto(a *catalogo.App) (string, error) {
	datos := g.infoWidgets(a)
	nombre, err := g.nombreTienda(a)
	if err != nil {
		return "", err
	}
	datos["CFBundleDisplayName"] = nombre
	secciones, err := g.cat.SeccionesConWidget(a)
	if err != nil {
		return "", err
	}
	lista := make([]any, 0, len(secciones))
	for _, s := range secciones {
		lista = append(lista, map[string]any{
			"product": s.Marca, "scheme": "sytue-" + s.Marca,
			"actions": s.WidgetAcciones, "name": s.Nombre,
		})
	}
	datos["SytueWidgetSecciones"] = lista
	return plist.Texto(datos), nil
}

// --- Idiomas --------------------------------------------------------------------

// clavesWidgets son las cadenas del cliente Go que lleva la extensión: las mismas
// traducciones, ninguna segunda tabla por idioma.
func clavesWidgets(cat *catalogo.Catalogo) []string {
	var claves []string
	for _, c := range []string{
		"open", "compose", "create", "newNote", "newContact", "addPhotos",
		"newDocument", "newSpreadsheet", "newPresentation", "openToUpdate", "notes", "rows",
		"pending", "channels", "photos", "episodes", "apps", "calendars", "address_books", "storage",
		"allDay", "now", "next", "today", "tomorrow", "live", "recent", "albums",
		"noEventsToday", "noUpcoming", "events", "withEvents", "toSign", "greetingMorning", "greetingAfternoon", "greetingEvening",
		// La casilla de una tarea (ADR 0096): para VoiceOver, «Completar: <tarea>».
		"complete",
		// Los dos eventos inventados de la galería de widgets (SytueWidgetTimeline.sample).
		"sampleMeeting", "sampleLunch",
	} {
		claves = append(claves, "widgets."+c)
	}
	for _, a := range cat.Apps {
		if a.ConWidget() {
			claves = append(claves, "app."+a.Marca+".description")
		}
	}
	for _, c := range []string{"files", "documents", "contacts"} {
		claves = append(claves, "dataflow.item."+c)
	}
	return append(claves, "widgets.updatedAgo")
}

// idiomasWidgets lee apps/nucleo/i18n/locales y da, por idioma, el
// Localizable.strings y el Localizable.stringsdict de la extensión.
func idiomasWidgets(raiz string, cat *catalogo.Catalogo) ([]idioma, error) {
	carpeta := filepath.Join(raiz, "apps", "nucleo", "i18n", "locales")
	entradas, err := os.ReadDir(carpeta)
	if err != nil {
		return nil, err
	}
	claves := clavesWidgets(cat)
	var idiomas []idioma
	for _, e := range entradas {
		nombre := e.Name()
		if !strings.HasSuffix(nombre, ".json") {
			continue
		}
		crudo, err := os.ReadFile(filepath.Join(carpeta, nombre)) //nolint:gosec // G304: los locales del árbol.
		if err != nil {
			return nil, err
		}
		var mensajes map[string]any
		if err := json.Unmarshal(crudo, &mensajes); err != nil {
			return nil, fmt.Errorf("i18n/locales/%s: %w", nombre, err)
		}
		i, err := idiomaDe(nombre, mensajes, claves)
		if err != nil {
			return nil, err
		}
		idiomas = append(idiomas, i)
	}
	return idiomas, nil
}

func idiomaDe(nombre string, mensajes map[string]any, claves []string) (idioma, error) {
	textos := make(map[string]string, len(claves))
	for _, clave := range claves {
		texto, _ := mensajes[clave].(string)
		if texto == "" {
			return idioma{}, fmt.Errorf("i18n/locales/%s no traduce %s", nombre, clave)
		}
		textos[clave] = texto
	}
	var lineas strings.Builder
	for _, clave := range claves {
		// «Actualizado {time}» con el «hace 20 min» de RelativeDateTimeFormatter: en
		// Localizable.strings el hueco es %@ y no puede haber otro formato suelto.
		texto := textos[clave]
		if strings.Contains(texto, "%") || (clave == "widgets.updatedAgo") != strings.Contains(texto, "{time}") {
			return idioma{}, fmt.Errorf("i18n/locales/%s: %s no es un texto fijo con el hueco que toca", nombre, clave)
		}
	}
	for _, clave := range claves {
		fmt.Fprintf(&lineas, "%s = %s;\n", pyjson.Cadena(clave, true),
			pyjson.Cadena(strings.ReplaceAll(textos[clave], "{time}", "%@"), false))
	}
	plural, _ := mensajes["notifications.unread"].(map[string]any)
	if otro, _ := plural["other"].(string); otro == "" {
		return idioma{}, fmt.Errorf("i18n/locales/%s no traduce notifications.unread", nombre)
	}
	reglas := map[string]any{"NSStringFormatSpecTypeKey": "NSStringPluralRuleType", "NSStringFormatValueTypeKey": "lld"}
	for k, v := range plural {
		texto, ok := v.(string)
		if !ok {
			return idioma{}, fmt.Errorf("i18n/locales/%s no traduce notifications.unread", nombre)
		}
		reglas[k] = strings.ReplaceAll(texto, "{count}", "%lld")
	}
	diccionario := map[string]any{"notifications.unread": map[string]any{"NSStringLocalizedFormatKey": "%#@value@", "value": reglas}}
	return idioma{nombre: strings.TrimSuffix(nombre, ".json"), cadenas: lineas.String(), plurales: plist.Texto(diccionario)}, nil
}

// --- Privacidad -------------------------------------------------------------------

// EL MANIFIESTO DE PRIVACIDAD DE CADA APP (`<app>/PrivacyInfo.xcprivacy`, en la raíz del
// .app de iOS y en Contents/Resources del de macOS). Apple lo exige a las apps de iOS
// desde mayo de 2024: las API de «motivo requerido» que el binario usa, con su motivo,
// y los datos que recoge. Las quince son Go (Fyne) y comparten casi todo lo nativo, así
// que lo que cambia de una a otra sale de su FyneApp.toml y de su
// `appstore/<app>/privacidad.txt`.
//
// Las API, comprobadas el 2026-11-25 en el Go de la cadena, el fork de Fyne y GLFW
// (ninguna app las llama por su cuenta en Swift u Objective-C: `grep` en apps/fyne y
// apps/nucleo):
//
//   - Fechas de ficheros (stat, fstat, lstat, fstatat): `os.Stat` y `File.Stat` de Go,
//     en los ficheros del contenedor de la app y del App Group (ajustes, sesión,
//     widgets, cachés): C617.1. Las que abren ficheros que la persona elige
//     (`ficheros`, `extensiones` o `archivos` en su FyneApp.toml: el selector del
//     sistema, «Abrir con», el proveedor de Drive) los miden también: 3B52.1.
//   - Hora desde el arranque (mach_absolute_time): el reloj monótono del runtime de Go
//     y los temporizadores de GLFW, para medir lo que pasa dentro de la app: 35F9.1.
//   - Espacio en disco (statfs, fstatfs): SQLite de github.com/mattn/go-sqlite3, que en
//     Apple mira el sistema de ficheros de la base antes de escribir en ella (el almacén
//     cifrado de Matrix): E174.1. Lo enlazan las quince (`go list -deps`).
//   - UserDefaults: en macOS, GLFW registra sus valores por defecto en el dominio de la
//     app y Fyne lee la apariencia: CA92.1. En iOS no se usa; el manifiesto es el mismo
//     para los dos.
//
// Ni rastreo ni dominios de rastreo: no hay SDK de terceros, anuncios ni analítica.
func apiPrivacidad() map[string][]string {
	return map[string][]string{
		"NSPrivacyAccessedAPICategoryDiskSpace":      {"E174.1"},
		"NSPrivacyAccessedAPICategoryFileTimestamp":  {"C617.1"},
		"NSPrivacyAccessedAPICategorySystemBootTime": {"35F9.1"},
		"NSPrivacyAccessedAPICategoryUserDefaults":   {"CA92.1"},
	}
}

// datosPrivacidad son los tipos de dato de `appstore/<app>/privacidad.txt` («App
// Privacy»), con el nombre que les da el manifiesto. Uno que no esté aquí para el
// generador: lo declarado en la tienda y en el binario no puede divergir.
var datosPrivacidad = map[string]string{
	"Contact Info: Name":                    "NSPrivacyCollectedDataTypeName",
	"Contact Info: Email Address":           "NSPrivacyCollectedDataTypeEmailAddress",
	"Contact Info: Phone Number":            "NSPrivacyCollectedDataTypePhoneNumber",
	"Contact Info: Physical Address":        "NSPrivacyCollectedDataTypePhysicalAddress",
	"Contact Info: Other User Contact Info": "NSPrivacyCollectedDataTypeOtherUserContactInfo",
	"Contacts: Contacts":                    "NSPrivacyCollectedDataTypeContacts",
	"Financial Info: Other Financial Info":  "NSPrivacyCollectedDataTypeOtherFinancialInfo",
	"Identifiers: User ID":                  "NSPrivacyCollectedDataTypeUserID",
	"Identifiers: Device ID":                "NSPrivacyCollectedDataTypeDeviceID",
	"Usage Data: Product Interaction":       "NSPrivacyCollectedDataTypeProductInteraction",
	"User Content: Audio Data":              "NSPrivacyCollectedDataTypeAudioData",
	"User Content: Emails or Text Messages": "NSPrivacyCollectedDataTypeEmailsOrTextMessages",
	"User Content: Other User Content":      "NSPrivacyCollectedDataTypeOtherUserContent",
	"User Content: Photos or Videos":        "NSPrivacyCollectedDataTypePhotosorVideos",
}

var finalidadesPrivacidad = map[string]string{"App Functionality": "NSPrivacyCollectedDataTypePurposeAppFunctionality"}

// datosRecogidos son los tipos de dato de la etiqueta «App Privacy» de la app, en la
// forma del manifiesto.
func datosRecogidos(raiz, clave string) ([]any, error) {
	ruta := filepath.Join(catalogo.Fyne(raiz), "appstore", clave, "privacidad.txt")
	crudo, err := os.ReadFile(ruta) //nolint:gosec // G304: la etiqueta de privacidad del árbol.
	if err != nil {
		return nil, err
	}
	lineas := lineasPython(string(crudo))
	sinSeguimiento := false
	for _, l := range lineas {
		sinSeguimiento = sinSeguimiento || l == "¿Se usan para seguimiento (tracking)? NO, ninguno"
	}
	if !sinSeguimiento {
		return nil, fmt.Errorf("%s: el manifiesto solo sabe de apps sin seguimiento", ruta)
	}
	type dato struct {
		tipo  string
		valor map[string]any
	}
	var datos []dato
	for _, linea := range lineas {
		columnas := strings.Split(linea, "|")
		for i := range columnas {
			columnas[i] = recortarPython(columnas[i])
		}
		if len(columnas) != 5 || columnas[0] == "Tipo de dato" {
			continue
		}
		tipo, finalidad, vinculado, seguimiento := columnas[0], columnas[1], columnas[2], columnas[3]
		nombre, conocido := datosPrivacidad[tipo]
		proposito, conocida := finalidadesPrivacidad[finalidad]
		if !conocido || !conocida || (vinculado != "Sí" && vinculado != "No") || seguimiento != "No" {
			return nil, fmt.Errorf("%s: «%s» no tiene equivalente en el manifiesto de privacidad", ruta, linea)
		}
		datos = append(datos, dato{tipo: nombre, valor: map[string]any{
			"NSPrivacyCollectedDataType":         nombre,
			"NSPrivacyCollectedDataTypeLinked":   vinculado == "Sí",
			"NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []any{proposito},
		}})
	}
	if len(datos) == 0 {
		return nil, fmt.Errorf("%s no declara ningún dato", ruta)
	}
	sort.SliceStable(datos, func(i, j int) bool { return datos[i].tipo < datos[j].tipo })
	lista := make([]any, 0, len(datos))
	for _, d := range datos {
		lista = append(lista, d.valor)
	}
	return lista, nil
}

// privacidadApp es el PrivacyInfo.xcprivacy de una app host.
//
// El de un conjunto (Sytue One, con `cat`) es el de todo lo que lleva dentro: los
// ficheros que eligen sus secciones y los datos de su etiqueta, que ya es la unión
// (appstore/<app>/privacidad.txt, play/generar.ts). El .dmg de Developer ID usa el
// mismo fichero; declarar de más ahí no cambia nada.
func privacidadApp(raiz string, a *catalogo.App, cat *catalogo.Catalogo) (string, error) {
	api := apiPrivacidad()
	todas := []*catalogo.App{a}
	if cat != nil {
		todas = append(todas, cat.Secciones(a)...)
	}
	for _, b := range todas {
		if b.Ficheros || b.Extensiones != "" || b.Archivos {
			api["NSPrivacyAccessedAPICategoryFileTimestamp"] = append(api["NSPrivacyAccessedAPICategoryFileTimestamp"], "3B52.1")
			break
		}
	}
	datos, err := datosRecogidos(raiz, a.Clave)
	if err != nil {
		return "", err
	}
	tipos := make([]string, 0, len(api))
	for k := range api {
		tipos = append(tipos, k)
	}
	sort.Strings(tipos)
	accedidas := make([]any, 0, len(tipos))
	for _, k := range tipos {
		motivos := api[k]
		sort.Strings(motivos)
		accedidas = append(accedidas, map[string]any{"NSPrivacyAccessedAPIType": k, "NSPrivacyAccessedAPITypeReasons": motivos})
	}
	return plist.Texto(map[string]any{
		"NSPrivacyTracking": false, "NSPrivacyTrackingDomains": []any{},
		"NSPrivacyCollectedDataTypes": datos, "NSPrivacyAccessedAPITypes": accedidas,
	}), nil
}

// lineasPython es str.splitlines() de Python: corta también en \r, \v, \f, \x1c-\x1e,
// \x85, U+2028 y U+2029, y \r\n cuenta como uno.
func lineasPython(s string) []string {
	var lineas []string
	inicio := 0
	runas := []rune(s)
	for i := 0; i < len(runas); i++ {
		switch runas[i] {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
		case '\r':
			lineas = append(lineas, string(runas[inicio:i]))
			if i+1 < len(runas) && runas[i+1] == '\n' {
				i++
			}
			inicio = i + 1
			continue
		default:
			continue
		}
		lineas = append(lineas, string(runas[inicio:i]))
		inicio = i + 1
	}
	if inicio < len(runas) {
		lineas = append(lineas, string(runas[inicio:]))
	}
	return lineas
}

// recortarPython es str.strip() de Python: los blancos de Unicode y además los
// separadores \x1c-\x1f, que unicode.IsSpace no cuenta.
func recortarPython(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) })
}
