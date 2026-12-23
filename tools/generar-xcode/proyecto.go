// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"crypto/md5" //nolint:gosec // G501: identificadores estables del proyecto, no seguridad.
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
)

const (
	// proveedor es la extensión File Provider (Drive en el Finder y en Archivos): su
	// Swift, escrito a mano, vive en apps/fyne/xcode/proveedor-archivos y no lo genera
	// esta herramienta; su target, Info.plist y derechos, sí, en la carpeta de cada app
	// que declara `archivos = "si"`. File Provider replicado pide macOS 13 (el mínimo de
	// todas) e iOS 16.
	proveedor   = "proveedor-archivos"
	iosArchivos = "16.0"
	widgets     = "widgets"
	// xcodeVersion es la versión de Xcode con la que se escribió: sin ella, Xcode
	// ofrece «actualizar» el proyecto al abrirlo y lo reescribe.
	xcodeVersion = "2700"
	// dsymSwift: las extensiones en Swift (widgets, su puente y el proveedor de
	// archivos) sí las enlaza Xcode, con DWARF: con su dSYM, los informes de caída de
	// App Store Connect y Xcode Organizer salen simbolizados. La app no, ver
	// DEBUG_INFORMATION_FORMAT en Sytue.xcconfig.
	dsymSwift = "dwarf-with-dsym"
	// mascara es el buildActionMask de todas las fases.
	mascara = 2147483647
)

// fase es la de apps/fyne/scripts/empaquetar.sh: el Go de la app y su Info.plist.
const fase = `# La fase de apps/fyne/scripts/empaquetar.sh: el Go de la app (SYTUE_APP) y su Info.plist.
# Xcode arranca las fases con un PATH mínimo: Go y la CLI de Fyne donde los deja
# ci_scripts/ci_post_clone.sh en Xcode Cloud, o donde estén en un Mac de desarrollo.
export PATH="$HOME/.sytue-toolchain/go/bin:/usr/local/go/bin:$HOME/go/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"
export GOPRIVATE='github.com/thinkddr/*'
exec bash "$SRCROOT/../scripts/empaquetar.sh" xcode
`

// ident da los identificadores de objeto estables: los mismos en cada generación.
func ident(partes ...string) string {
	suma := md5.Sum([]byte(strings.Join(partes, "/"))) //nolint:gosec // G401: ver el import.
	return strings.ToUpper(hex.EncodeToString(suma[:])[:24])
}

var sinComillas = regexp.MustCompile(`^[A-Za-z0-9_./]+$`)

// valor escribe un valor del formato de texto de los proyectos de Xcode (el de
// NeXTSTEP): diccionarios con las claves ordenadas, listas y cadenas, entre comillas
// solo cuando hace falta.
func valor(v any, sangria string) string {
	dentro := sangria + "\t"
	switch x := v.(type) {
	case map[string]any:
		claves := make([]string, 0, len(x))
		for k := range x {
			claves = append(claves, k)
		}
		sort.Strings(claves)
		var b strings.Builder
		b.WriteString("{\n")
		for _, k := range claves {
			fmt.Fprintf(&b, "%s%s = %s;\n", dentro, valor(k, dentro), valor(x[k], dentro))
		}
		return b.String() + sangria + "}"
	case []string:
		var b strings.Builder
		b.WriteString("(\n")
		for _, e := range x {
			fmt.Fprintf(&b, "%s%s,\n", dentro, valor(e, dentro))
		}
		return b.String() + sangria + ")"
	case int:
		return valor(strconv.Itoa(x), sangria)
	case string:
		if sinComillas.MatchString(x) {
			return x
		}
		r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`)
		return `"` + r.Replace(x) + `"`
	}
	panic(fmt.Sprintf("valor: tipo %T", v))
}

// proyecto arma project.pbxproj: un target por app host (iOS y macOS a la vez), las
// extensiones de widgets y de archivos de cada app y el puente de WidgetKit.
type proyecto struct {
	g         *generador
	o         map[string]map[string]any
	raiz      string
	productos []string
	objetivos []string
	grupos    []string
	comunes   []string
	idiomas   []string
}

func (p *proyecto) fichero(clave, ruta, tipo string) string {
	id := ident("ref", clave)
	p.o[id] = map[string]any{"isa": "PBXFileReference", "lastKnownFileType": tipo, "path": ruta, "sourceTree": "<group>"}
	return id
}

// configuraciones crea Debug y Release; `release` nil es «las mismas que Debug».
func (p *proyecto) configuraciones(clave string, debug, release map[string]any, base string) string {
	if release == nil {
		release = debug
	}
	ids := make([]string, 0, 2)
	for _, c := range []struct {
		nombre  string
		ajustes map[string]any
	}{{"Debug", debug}, {"Release", release}} {
		obj := map[string]any{"isa": "XCBuildConfiguration", "buildSettings": c.ajustes, "name": c.nombre}
		if base != "" {
			obj["baseConfigurationReference"] = base
		}
		id := ident("config", clave, c.nombre)
		p.o[id] = obj
		ids = append(ids, id)
	}
	p.o[ident("configs", clave)] = map[string]any{
		"isa": "XCConfigurationList", "buildConfigurations": ids,
		"defaultConfigurationIsVisible": 0, "defaultConfigurationName": "Release",
	}
	return ident("configs", clave)
}

func (p *proyecto) producto(clave, tipo, ruta string) {
	p.o[ident("producto", clave)] = map[string]any{
		"isa": "PBXFileReference", "explicitFileType": tipo,
		"includeInIndex": 0, "path": ruta, "sourceTree": "BUILT_PRODUCTS_DIR",
	}
	p.productos = append(p.productos, ident("producto", clave))
}

func (p *proyecto) faseCompilacion(isa, id string, ficheros []string) {
	p.o[id] = map[string]any{"isa": isa, "buildActionMask": mascara, "files": ficheros, "runOnlyForDeploymentPostprocessing": 0}
}

func (p *proyecto) objetivo(clave, nombreProducto, tipo string, ajustes map[string]any, fases, dependencias []string) {
	if dependencias == nil {
		dependencias = []string{}
	}
	p.o[ident("target", clave)] = map[string]any{
		"isa":                    "PBXNativeTarget",
		"buildConfigurationList": p.configuraciones(clave, ajustes, nil, ""), "buildPhases": fases,
		"buildRules": []string{}, "dependencies": dependencias, "name": clave, "productName": nombreProducto,
		"productReference": ident("producto", clave), "productType": tipo,
	}
	p.objetivos = append(p.objetivos, ident("target", clave))
}

// extension es el target de la extensión File Provider de `a`. Devuelve su clave.
func (p *proyecto) extension(a *catalogo.App, hijos *[]string) string {
	c := a.Clave
	e := c + "-archivos"
	*hijos = append(*hijos, p.fichero(e+"/info", "archivos/Info.plist", "text.plist.xml"),
		p.fichero(e+"/macos", "archivos/macos.entitlements", "text.plist.entitlements"),
		p.fichero(e+"/ios", "archivos/ios.entitlements", "text.plist.entitlements"))
	p.producto(e, "wrapper.app-extension", "Archivos.appex")
	p.o[ident("bf", e)] = map[string]any{"isa": "PBXBuildFile", "fileRef": ident("ref", proveedor+"/swift")}
	p.faseCompilacion("PBXSourcesBuildPhase", ident("fuentes", e), []string{ident("bf", e)})
	ajustes := map[string]any{
		"PRODUCT_NAME": "Archivos", "PRODUCT_BUNDLE_IDENTIFIER": a.ID + ".archivos",
		"INFOPLIST_FILE":                        c + "/archivos/Info.plist",
		"INFOPLIST_FILE[sdk=macosx*]":           c + "/archivos/Info.plist",
		"CODE_SIGN_ENTITLEMENTS[sdk=macosx*]":   c + "/archivos/macos.entitlements",
		"CODE_SIGN_ENTITLEMENTS[sdk=iphoneos*]": c + "/archivos/ios.entitlements",
		// El NSExtensionFileProviderDocumentGroup del Info.plist: el grupo de apps
		// de los derechos de cada plataforma (empaquetar.sh derechos-archivos).
		"SYTUE_GRUPO_ARCHIVOS":              "group." + a.ID,
		"SYTUE_GRUPO_ARCHIVOS[sdk=macosx*]": "group." + a.ID,
		"IPHONEOS_DEPLOYMENT_TARGET":        iosArchivos, "SWIFT_VERSION": "5.0",
		"APPLICATION_EXTENSION_API_ONLY": "YES", "SKIP_INSTALL": "YES",
		"DEBUG_INFORMATION_FORMAT":             dsymSwift,
		"LD_RUNPATH_SEARCH_PATHS":              "$(inherited) @executable_path/../Frameworks @executable_path/../../Frameworks",
		"LD_RUNPATH_SEARCH_PATHS[sdk=macosx*]": "$(inherited) @executable_path/../Frameworks @executable_path/../../../../Frameworks",
	}
	p.objetivo(e, e, "com.apple.product-type.app-extension", ajustes, []string{ident("fuentes", e)}, nil)
	return e
}

// incluir mete el producto de `e` en el target de la app: fase de copia y dependencia.
func (p *proyecto) incluir(e string, fases, dependencias *[]string, clave string, carpeta int, nombre string, firmar bool) {
	atributos := []string{"RemoveHeadersOnCopy"}
	if firmar {
		atributos = append(atributos, "CodeSignOnCopy")
	}
	p.o[ident("bf-embebida", clave)] = map[string]any{
		"isa": "PBXBuildFile", "fileRef": ident("producto", e),
		"settings": map[string]any{"ATTRIBUTES": atributos},
	}
	p.o[ident("embeber", clave)] = map[string]any{
		"isa": "PBXCopyFilesBuildPhase", "buildActionMask": mascara,
		"dstPath": "", "dstSubfolderSpec": carpeta, "files": []string{ident("bf-embebida", clave)}, "name": nombre,
		"runOnlyForDeploymentPostprocessing": 0,
	}
	*fases = append(*fases, ident("embeber", clave))
	p.o[ident("proxy", e)] = map[string]any{
		"isa": "PBXContainerItemProxy", "containerPortal": p.raiz, "proxyType": 1,
		"remoteGlobalIDString": ident("target", e), "remoteInfo": e,
	}
	p.o[ident("dependencia", e)] = map[string]any{
		"isa": "PBXTargetDependency", "target": ident("target", e),
		"targetProxy": ident("proxy", e),
	}
	*dependencias = append(*dependencias, ident("dependencia", e))
}

// widgetsDe es el target de la extensión de widgets de `a`. Devuelve su clave.
//
// Con `conjunto`, el de un anfitrión en las tiendas de Apple (`<app>-widgets-conjunto`):
// el mismo identificador, derechos e icono, con su Info.plist (SytueWidgetSecciones) y
// los widgets de sus secciones. El de siempre sigue para el .dmg de Developer ID, que
// no lleva secciones.
func (p *proyecto) widgetsDe(a *catalogo.App, hijos *[]string, conjunto bool) (string, error) {
	c := a.Clave
	e := c + "-widgets"
	nombreProducto := "Sytue-" + c + "-Widgets"
	info := c + "/widgets/Info.plist"
	if conjunto {
		e += "-conjunto"
		nombreProducto += "-Conjunto"
		info = c + "/widgets-conjunto/Info.plist"
		*hijos = append(*hijos, p.fichero(e+"/info", "widgets-conjunto/Info.plist", "text.plist.xml"))
	} else {
		*hijos = append(*hijos, p.fichero(e+"/info", "widgets/Info.plist", "text.plist.xml"),
			p.fichero(e+"/macos", "widgets/macos.entitlements", "text.plist.entitlements"),
			p.fichero(e+"/ios", "widgets/ios.entitlements", "text.plist.entitlements"),
			p.fichero(e+"/icono", "widgets/Icon.png", "image.png"))
	}
	p.producto(e, "wrapper.app-extension", nombreProducto+".appex")
	fuentes := make([]string, 0, 2)
	for _, nombre := range []string{"snapshot", "vista"} {
		bf := ident("bf", e, nombre)
		p.o[bf] = map[string]any{"isa": "PBXBuildFile", "fileRef": ident("ref", widgets+"/"+nombre)}
		fuentes = append(fuentes, bf)
	}
	p.faseCompilacion("PBXSourcesBuildPhase", ident("fuentes", e), fuentes)
	recursos := make([]string, 0, 4)
	for _, r := range [][2]string{
		{"icono", ident("ref", c+"-widgets/icono")},
		{"privacidad", ident("ref", widgets+"/privacidad")},
		{"Localizable.strings", ident("idioma", "Localizable.strings")},
		{"Localizable.stringsdict", ident("idioma", "Localizable.stringsdict")},
	} {
		bf := ident("bf", e, r[0])
		p.o[bf] = map[string]any{"isa": "PBXBuildFile", "fileRef": r[1]}
		recursos = append(recursos, bf)
	}
	p.faseCompilacion("PBXResourcesBuildPhase", ident("recursos", e), recursos)
	indicadores, err := p.g.cat.IndicadoresWidgets(a, conjunto)
	if err != nil {
		return "", err
	}
	ajustes := map[string]any{
		"PRODUCT_NAME": nombreProducto, "PRODUCT_BUNDLE_IDENTIFIER": a.ID + ".widgets",
		"INFOPLIST_FILE": info, "INFOPLIST_FILE[sdk=macosx*]": info,
		"CODE_SIGN_ENTITLEMENTS[sdk=macosx*]":   c + "/widgets/macos.entitlements",
		"CODE_SIGN_ENTITLEMENTS[sdk=iphoneos*]": c + "/widgets/ios.entitlements",
		"SWIFT_VERSION":                         "5.0", "APPLICATION_EXTENSION_API_ONLY": "YES", "SKIP_INSTALL": "YES",
		"DEBUG_INFORMATION_FORMAT":             dsymSwift,
		"SWIFT_ACTIVE_COMPILATION_CONDITIONS":  indicadores,
		"ASSETCATALOG_COMPILER_APPICON_NAME":   "",
		"LD_RUNPATH_SEARCH_PATHS":              "$(inherited) @executable_path/../../Frameworks /usr/lib/swift",
		"LD_RUNPATH_SEARCH_PATHS[sdk=macosx*]": "$(inherited) @executable_path/../../../../Frameworks /usr/lib/swift",
		// La casilla de las tareas es un AppIntent (ADR 0096), que existe desde iOS 16: el
		// enlace flojo deja cargar la extensión en iOS 15.
		"OTHER_LDFLAGS": "$(inherited) -weak_framework AppIntents",
	}
	p.objetivo(e, nombreProducto, "com.apple.product-type.app-extension", ajustes,
		[]string{ident("fuentes", e), ident("recursos", e)}, nil)
	return e, nil
}

// comunesWidgets son el grupo de widgets/ (Swift, puente, privacidad e idiomas) y el
// target del puente, que comparten todas las extensiones de widgets.
func (p *proyecto) comunesWidgets() {
	hijos := make([]string, 0, 7)
	hijos = append(hijos,
		p.fichero(widgets+"/snapshot", "Snapshot.swift", "sourcecode.swift"),
		p.fichero(widgets+"/vista", "Widgets.swift", "sourcecode.swift"),
		p.fichero(widgets+"/puente", "Puente.swift", "sourcecode.swift"),
		p.fichero(widgets+"/info-puente", "Puente-Info.plist", "text.plist.xml"),
		p.fichero(widgets+"/privacidad", "PrivacyInfo.xcprivacy", "text.xml"))
	for _, nombre := range []string{"Localizable.strings", "Localizable.stringsdict"} {
		tipo := "text.plist.xml"
		if strings.HasSuffix(nombre, ".strings") {
			tipo = "text.plist.strings"
		}
		referencias := make([]string, 0, len(p.idiomas))
		for _, idioma := range p.idiomas {
			referencia := p.fichero(widgets+"/"+idioma+"/"+nombre, "locales/"+idioma+".lproj/"+nombre, tipo)
			p.o[referencia]["name"] = idioma
			referencias = append(referencias, referencia)
		}
		p.o[ident("idioma", nombre)] = map[string]any{"isa": "PBXVariantGroup", "children": referencias, "name": nombre, "sourceTree": "<group>"}
		hijos = append(hijos, ident("idioma", nombre))
	}
	p.o[ident("grupo", widgets)] = map[string]any{"isa": "PBXGroup", "path": widgets, "sourceTree": "<group>", "children": hijos}
	p.comunes = append(p.comunes, ident("grupo", widgets))
	e := catalogo.PuenteWidgets
	p.producto(e, "wrapper.framework", e+".framework")
	p.o[ident("bf", e)] = map[string]any{"isa": "PBXBuildFile", "fileRef": ident("ref", widgets+"/puente")}
	p.faseCompilacion("PBXSourcesBuildPhase", ident("fuentes", e), []string{ident("bf", e)})
	ajustes := map[string]any{
		"PRODUCT_NAME": e, "PRODUCT_BUNDLE_IDENTIFIER": "eu.sytue.widgetbridge",
		"INFOPLIST_FILE": "widgets/Puente-Info.plist", "INFOPLIST_FILE[sdk=macosx*]": "widgets/Puente-Info.plist",
		"SWIFT_VERSION": "5.0", "APPLICATION_EXTENSION_API_ONLY": "YES", "SKIP_INSTALL": "YES",
		"DEBUG_INFORMATION_FORMAT": dsymSwift,
		"DEFINES_MODULE":           "YES", "ASSETCATALOG_COMPILER_APPICON_NAME": "",
		"LD_DYLIB_INSTALL_NAME":   "@rpath/$(EXECUTABLE_PATH)",
		"LD_RUNPATH_SEARCH_PATHS": "$(inherited) /usr/lib/swift",
	}
	p.objetivo(e, e, "com.apple.product-type.framework", ajustes, []string{ident("fuentes", e)}, nil)
}

// contenida son las extensiones de una app que va dentro de su anfitrión en las
// tiendas de Apple: ni target de app ni esquema, pero sus extensiones siguen, para el
// .dmg de Developer ID (tools/widgetkit-apple).
func (p *proyecto) contenida(a *catalogo.App) error {
	var hijos []string
	if a.Archivos {
		p.extension(a, &hijos)
	}
	if a.ConWidget() {
		if _, err := p.widgetsDe(a, &hijos, false); err != nil {
			return err
		}
	}
	if len(hijos) > 0 {
		p.o[ident("grupo", a.Clave)] = map[string]any{"isa": "PBXGroup", "children": hijos, "path": a.Clave, "sourceTree": "<group>"}
		p.grupos = append(p.grupos, ident("grupo", a.Clave))
	}
	return nil
}

// app es el target de una app host, con sus extensiones.
func (p *proyecto) app(a *catalogo.App) error {
	c := a.Clave
	nombre, err := p.g.nombreTienda(a)
	if err != nil {
		return err
	}
	hijos := make([]string, 0, 8)
	hijos = append(hijos,
		p.fichero(c+"/assets", "AppIcon.icon", "folder.iconcomposer.icon"),
		p.fichero(c+"/tienda", "tienda.entitlements", "text.plist.entitlements"),
		p.fichero(c+"/privacidad", "PrivacyInfo.xcprivacy", "text.xml"))
	ajustes := map[string]any{
		"PRODUCT_NAME": nombre, "EXECUTABLE_NAME": "sytue-" + c,
		"PRODUCT_BUNDLE_IDENTIFIER": a.ID, "SYTUE_APP": c,
		"CODE_SIGN_ENTITLEMENTS[sdk=macosx*]": c + "/tienda.entitlements",
	}
	hijos = append(hijos, p.fichero(c+"/ios", "ios.entitlements", "text.plist.entitlements"))
	ajustes["CODE_SIGN_ENTITLEMENTS[sdk=iphoneos*]"] = c + "/ios.entitlements"
	fases, dependencias := []string{ident("recursos", c), ident("fase", c)}, []string{}
	if a.Archivos {
		e := p.extension(a, &hijos)
		ajustes["ALWAYS_EMBED_SWIFT_STANDARD_LIBRARIES"] = "YES"
		p.incluir(e, &fases, &dependencias, c, 13, "Embed Foundation Extensions", true)
	}
	if a.ConWidget() {
		e, err := p.widgetsDe(a, &hijos, false)
		if err != nil {
			return err
		}
		// Un conjunto lleva dentro la extensión con los widgets de sus secciones.
		if len(a.Conjunto) > 0 {
			if e, err = p.widgetsDe(a, &hijos, true); err != nil {
				return err
			}
		}
		// El target existe siempre; el host lo lleva dentro solo con el interruptor.
		if p.g.widgetsApple {
			ajustes["ALWAYS_EMBED_SWIFT_STANDARD_LIBRARIES"] = "YES"
			p.incluir(e, &fases, &dependencias, c+"-widgets", 13, "Embed WidgetKit", true)
			p.incluir(catalogo.PuenteWidgets, &fases, &dependencias, c+"-widgetbridge", 10, "Embed WidgetKit Bridge", true)
		}
	}
	p.o[ident("grupo", c)] = map[string]any{"isa": "PBXGroup", "children": hijos, "path": c, "sourceTree": "<group>"}
	p.grupos = append(p.grupos, ident("grupo", c))
	p.producto(c, "wrapper.application", nombre+".app")
	p.o[ident("bf", c)] = map[string]any{"isa": "PBXBuildFile", "fileRef": hijos[0]}
	// El manifiesto de privacidad va con los recursos: Xcode lo deja en la raíz del .app
	// de iOS y en Contents/Resources del de macOS, donde Apple lo busca.
	p.o[ident("bf", c, "privacidad")] = map[string]any{"isa": "PBXBuildFile", "fileRef": ident("ref", c+"/privacidad")}
	p.faseCompilacion("PBXResourcesBuildPhase", ident("recursos", c), []string{ident("bf", c), ident("bf", c, "privacidad")})
	// Siempre: Go lleva su propia caché y Xcode no sabe qué fuentes lee. La entrada es el
	// Info.plist que Xcode acaba de escribir (la fase lo retoca después) y la salida, el
	// ejecutable que Xcode firma al final.
	p.o[ident("fase", c)] = map[string]any{
		"isa": "PBXShellScriptBuildPhase", "alwaysOutOfDate": 1,
		"buildActionMask": mascara, "files": []string{}, "inputFileListPaths": []string{},
		"inputPaths": []string{"$(TARGET_BUILD_DIR)/$(INFOPLIST_PATH)"},
		"name":       "Compilar el Go", "outputFileListPaths": []string{},
		"outputPaths":                        []string{"$(TARGET_BUILD_DIR)/$(EXECUTABLE_PATH)"},
		"runOnlyForDeploymentPostprocessing": 0, "shellPath": "/bin/bash", "shellScript": fase,
	}
	p.objetivo(c, c, "com.apple.product-type.application", ajustes, fases, dependencias)
	return nil
}

// pbxproj es el project.pbxproj entero.
func (g *generador) pbxproj() (string, error) {
	p := &proyecto{g: g, o: map[string]map[string]any{}, raiz: ident("proyecto"), idiomas: g.idiomasNombres()}
	p.comunes = []string{
		p.fichero("xcconfig", "Sytue.xcconfig", "text.xcconfig"),
		p.fichero("info-ios", "Info-ios.plist", "text.plist.xml"),
		p.fichero("info-macos", "Info-macos.plist", "text.plist.xml"),
	}
	if g.algunaConArchivos() {
		p.o[ident("grupo", proveedor)] = map[string]any{
			"isa": "PBXGroup", "path": proveedor, "sourceTree": "<group>",
			"children": []string{p.fichero(proveedor+"/swift", "Proveedor.swift", "sourcecode.swift")},
		}
		p.comunes = append(p.comunes, ident("grupo", proveedor))
	}
	if g.algunaConWidget() { // g.idiomas solo se lee si hay widgets
		p.comunesWidgets()
	}
	for _, a := range g.cat.Apps {
		var err error
		if a.ContenidaEn != "" {
			err = p.contenida(a)
		} else {
			err = p.app(a)
		}
		if err != nil {
			return "", err
		}
	}
	p.o[ident("grupo", "productos")] = map[string]any{"isa": "PBXGroup", "children": p.productos, "name": "Products", "sourceTree": "<group>"}
	principal := append(append(append([]string{}, p.comunes...), p.grupos...), ident("grupo", "productos"))
	p.o[ident("grupo", "principal")] = map[string]any{"isa": "PBXGroup", "children": principal, "sourceTree": "<group>"}
	regiones := map[string]bool{"en": true, "Base": true}
	for _, i := range p.idiomas {
		regiones[i] = true
	}
	conocidas := make([]string, 0, len(regiones))
	for r := range regiones {
		conocidas = append(conocidas, r)
	}
	sort.Strings(conocidas)
	p.o[p.raiz] = map[string]any{
		"isa":                    "PBXProject",
		"attributes":             map[string]any{"BuildIndependentTargetsInParallel": 1, "LastUpgradeCheck": xcodeVersion},
		"buildConfigurationList": p.configuraciones("proyecto", map[string]any{"ONLY_ACTIVE_ARCH": "YES"}, map[string]any{}, p.comunes[0]),
		"compatibilityVersion":   "Xcode 14.0", "developmentRegion": "en", "hasScannedForEncodings": 0,
		"knownRegions": conocidas, "mainGroup": ident("grupo", "principal"),
		"productRefGroup": ident("grupo", "productos"), "projectDirPath": "", "projectRoot": "",
		"targets": p.objetivos,
	}
	// Los objetos por tipo y, dentro, por identificador: el orden en que los escribe Xcode.
	ids := make([]string, 0, len(p.o))
	for id := range p.o {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, _ := p.o[ids[i]]["isa"].(string)
		b, _ := p.o[ids[j]]["isa"].(string)
		if a != b {
			return a < b
		}
		return ids[i] < ids[j]
	})
	var cuerpo strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&cuerpo, "\t\t%s = %s;\n", id, valor(p.o[id], "\t\t"))
	}
	return "// !$*UTF8*$!\n{\n\tarchiveVersion = 1;\n\tclasses = {\n\t};\n\tobjectVersion = 56;\n" +
		"\tobjects = {\n" + cuerpo.String() + "\t};\n\trootObject = " + p.raiz + ";\n}\n", nil
}

// esquema es el .xcscheme compartido de una app host: Xcode Cloud solo ve esquemas
// compartidos.
func (g *generador) esquema(a *catalogo.App) (string, error) {
	nombre, err := g.nombreTienda(a)
	if err != nil {
		return "", err
	}
	ref := fmt.Sprintf(`<BuildableReference BuildableIdentifier = "primary" BlueprintIdentifier = "%s" `+
		`BuildableName = "%s.app" BlueprintName = "%s" ReferencedContainer = "container:%s">`+
		`</BuildableReference>`, ident("target", a.Clave), nombre, a.Clave, catalogo.Proyecto)
	return strings.NewReplacer("%(x)s", xcodeVersion, "%(r)s", ref).Replace(plantillaEsquema), nil
}

const plantillaEsquema = `<?xml version="1.0" encoding="UTF-8"?>
<Scheme LastUpgradeVersion = "%(x)s" version = "1.7">
   <BuildAction parallelizeBuildables = "YES" buildImplicitDependencies = "YES">
      <BuildActionEntries>
         <BuildActionEntry buildForTesting = "YES" buildForRunning = "YES" buildForProfiling = "YES" buildForArchiving = "YES" buildForAnalyzing = "YES">
            %(r)s
         </BuildActionEntry>
      </BuildActionEntries>
   </BuildAction>
   <TestAction buildConfiguration = "Debug" selectedDebuggerIdentifier = "Xcode.DebuggerFoundation.Debugger.LLDB" selectedLauncherIdentifier = "Xcode.DebuggerFoundation.Launcher.LLDB" shouldUseLaunchSchemeArgsEnv = "YES">
   </TestAction>
   <LaunchAction buildConfiguration = "Debug" selectedDebuggerIdentifier = "Xcode.DebuggerFoundation.Debugger.LLDB" selectedLauncherIdentifier = "Xcode.DebuggerFoundation.Launcher.LLDB" launchStyle = "0" useCustomWorkingDirectory = "NO" ignoresPersistentStateOnLaunch = "NO" debugDocumentVersioning = "YES" debugServiceExtension = "internal" allowLocationSimulation = "YES">
      <BuildableProductRunnable runnableDebuggingMode = "0">
         %(r)s
      </BuildableProductRunnable>
   </LaunchAction>
   <ProfileAction buildConfiguration = "Release" shouldUseLaunchSchemeArgsEnv = "YES" savedToolIdentifier = "" useCustomWorkingDirectory = "NO" debugDocumentVersioning = "YES">
      <BuildableProductRunnable runnableDebuggingMode = "0">
         %(r)s
      </BuildableProductRunnable>
   </ProfileAction>
   <AnalyzeAction buildConfiguration = "Debug">
   </AnalyzeAction>
   <ArchiveAction buildConfiguration = "Release" revealArchiveInOrganizer = "YES">
   </ArchiveAction>
</Scheme>
`
