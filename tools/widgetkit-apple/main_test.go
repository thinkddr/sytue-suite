// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"debug/macho"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
)

// La orden entera: opciones, xcodebuild, verificación e inserción, con las órdenes de
// Apple sustituidas.

// ejecucion es una pasada de principal() con lo que escribió y lo que lanzó.
type ejecucion struct {
	codigo          int
	salida, errores string
	ordenes         [][]string
	xcodebuild      []string
}

// correr lanza principal(args) sobre `raiz`; `alEjecutar` imita las órdenes que hacen
// algo en disco y devuelve su error.
func correr(t *testing.T, raiz string, capturar func([]string) (string, error), alEjecutar func([]string) error, args ...string) *ejecucion {
	t.Helper()
	var salida, errores bytes.Buffer
	e := &ejecucion{}
	w := &widgetkit{
		raiz: raiz, salida: &salida, errores: &errores, capturar: capturar, leerMachO: leerMachO,
		identificadorFirma: func(ruta string) (string, error) {
			t.Fatalf("se pidió el signing ID de %s", ruta)
			return "", nil
		},
		ejecutar: func(orden []string) error {
			e.ordenes = append(e.ordenes, orden)
			if orden[0] == "xcodebuild" {
				e.xcodebuild = orden
			}
			if alEjecutar == nil {
				return nil
			}
			return alEjecutar(orden)
		},
	}
	e.codigo = w.principal(args)
	e.salida, e.errores = salida.String(), errores.String()
	return e
}

// carpetaDeProductos es el CONFIGURATION_BUILD_DIR de la orden de xcodebuild.
func carpetaDeProductos(orden []string) string {
	for _, a := range orden {
		if carpeta, ok := strings.CutPrefix(a, "CONFIGURATION_BUILD_DIR="); ok {
			return carpeta
		}
	}
	return ""
}

// sinLecturas es un `capturar` para las pasadas que no deben llegar a leer nada.
func sinLecturas(t *testing.T) func([]string) (string, error) {
	t.Helper()
	return func(orden []string) (string, error) {
		t.Fatalf("lectura inesperada %v", orden)
		return "", nil
	}
}

func TestErroresDeUsoSalenCon2(t *testing.T) {
	raiz := raizRepo(t)
	salida := filepath.Join(t.TempDir(), "s")
	host := filepath.Join(t.TempDir(), "Payload", "Sytue Drive.app")
	escribirPlist(t, filepath.Join(host, "Info.plist"), map[string]any{
		"CFBundleIdentifier": "eu.sytue.drive",
		"CFBundleExecutable": "main", "CFBundleShortVersionString": "3.14.0", "CFBundleVersion": "37",
	})
	for _, c := range []struct {
		mensaje string
		args    []string
	}{
		{"faltan los argumentos obligatorios: --salida, --plataforma", nil},
		{"faltan los argumentos obligatorios: --plataforma", []string{"--salida", salida}},
		{"el argumento --salida necesita un valor", []string{"--plataforma", "ios", "--salida"}},
		{"el argumento --salida necesita un valor", []string{"--salida", "--plataforma", "ios"}},
		{"--plataforma: «tvos» no es ios ni macos", []string{"--salida", salida, "--plataforma", "tvos"}},
		{"--destino: «ipados» no es ios, macappstore ni developerid", []string{"--salida", salida, "--plataforma", "ios", "--destino", "ipados"}},
		{"argumento desconocido: --firmar", []string{"--salida", salida, "--plataforma", "ios", "--firmar"}},
		{"las apps deben pertenecer al catálogo WidgetKit y no repetirse", []string{"--salida", salida, "--plataforma", "ios", "nada"}},
		{"las apps deben pertenecer al catálogo WidgetKit y no repetirse", []string{"--salida", salida, "--plataforma", "ios", "rooms", "rooms"}},
		// Sin widgets, solo cuentan las apps con proveedor de archivos.
		{"las apps deben pertenecer al catálogo WidgetKit y no repetirse", []string{"--salida", salida, "--plataforma", "ios", "--sin-widgets", "rooms"}},
		{"--conjunto es para los widgets de una app que lleva otras dentro (conjunto_apple)", []string{"--salida", salida, "--plataforma", "ios", "--conjunto", "rooms"}},
		{"--conjunto es para los widgets de una app que lleva otras dentro (conjunto_apple)", []string{"--salida", salida, "--plataforma", "ios", "--conjunto"}},
		{"--conjunto es para los widgets de una app que lleva otras dentro (conjunto_apple)", []string{"--salida", salida, "--plataforma", "ios", "--conjunto", "--sin-widgets", "drive"}},
		{"--destino y --identidad sólo se usan con --insertar", []string{"--salida", salida, "--plataforma", "ios", "--destino", "ios"}},
		{"--destino y --identidad sólo se usan con --insertar", []string{"--salida", salida, "--plataforma", "ios", "--identidad", "X"}},
		{"--version debe ser X.Y.Z", []string{"--salida", salida, "--plataforma", "ios", "--version", "3.14"}},
		{"--build debe ser un entero positivo", []string{"--salida", salida, "--plataforma", "ios", "--build", "037"}},
		{"insertar requiere una app, --destino y --identidad", []string{
			"--salida", salida, "--plataforma", "ios", "--sin-widgets",
			"--insertar", host, "--destino", "ios", "drive",
		}},
		{"el destino debe coincidir con la plataforma compilada", []string{
			"--salida", salida, "--plataforma", "ios", "--sin-widgets",
			"--insertar", host, "--destino", "macappstore", "--identidad", "X", "drive",
		}},
		{"la versión y el build deben coincidir con el host", []string{
			"--salida", salida, "--plataforma", "ios", "--sin-widgets",
			"--insertar", host, "--destino", "ios", "--identidad", "X", "--version", "3.14.1", "drive",
		}},
		{"la versión y el build deben coincidir con el host", []string{
			"--salida", salida, "--plataforma", "ios", "--sin-widgets",
			"--insertar", host, "--destino", "ios", "--identidad", "X", "--build", "36", "drive",
		}},
	} {
		e := correr(t, raiz, sinLecturas(t), nil, c.args...)
		quiero := uso + "\nwidgetkit-apple: error: " + c.mensaje + "\n"
		if e.codigo != 2 || e.errores != quiero || e.salida != "" || len(e.ordenes) != 0 {
			t.Errorf("%v: código %d, órdenes %v, stderr\n%s", c.args, e.codigo, e.ordenes, e.errores)
		}
	}
}

func TestLosErroresDeEjecucionSonAnotaciones(t *testing.T) {
	raiz := raizRepo(t)
	salida := filepath.Join(t.TempDir(), "s")
	host := filepath.Join(t.TempDir(), "Payload", "Sytue Drive.app")
	escribirPlist(t, filepath.Join(host, "Info.plist"), map[string]any{"CFBundleIdentifier": "eu.sytue.drive", "CFBundleExecutable": "main"})
	insertar := []string{"--salida", salida, "--plataforma", "ios", "--sin-widgets", "--insertar", host, "--destino", "ios", "--identidad", "X"}
	for _, c := range []struct {
		mensaje string
		args    []string
	}{
		// El KeyError de Python: el host no dice su versión.
		{"'CFBundleShortVersionString'", append(slices.Clone(insertar), "drive")},
		{"'CFBundleShortVersionString'", append(slices.Clone(insertar), "--version", "3.14.0", "drive")},
		{"'CFBundleVersion'", append(slices.Clone(insertar), "--build", "37", "drive")},
		{"el host debe ser un bundle real", []string{
			"--salida", salida, "--plataforma", "ios", "--sin-widgets",
			"--insertar", filepath.Dir(host) + "/Otra.app", "--destino", "ios", "--identidad", "X", "drive",
		}},
	} {
		e := correr(t, raiz, sinLecturas(t), nil, c.args...)
		if e.codigo != 1 || e.errores != "::error::WidgetKit: "+c.mensaje+"\n" || len(e.ordenes) != 0 {
			t.Errorf("%v: código %d, órdenes %v, stderr %q", c.args, e.codigo, e.ordenes, e.errores)
		}
	}
	// xcodebuild que falla: el texto de CalledProcessError.
	e := correr(t, raiz, sinLecturas(t), func(orden []string) error { return &errorOrden{orden: orden, codigo: 65} },
		"--salida", salida, "--plataforma", "ios", "--sin-widgets")
	if e.codigo != 1 || !strings.HasPrefix(e.errores, "::error::WidgetKit: Command '['xcodebuild', '-project', ") ||
		!strings.HasSuffix(e.errores, "'DEVELOPMENT_TEAM=']' returned non-zero exit status 65.\n") {
		t.Errorf("código %d, stderr %q", e.codigo, e.errores)
	}
}

// Las validaciones del catálogo salían con sys.exit: el mensaje tal cual y salida 1.
func TestUnCatalogoRotoSaleConSuMensaje(t *testing.T) {
	raiz := t.TempDir()
	escribir(t, filepath.Join(raiz, "apps", "fyne", "cmd", "rota", "FyneApp.toml"),
		"[Details]\nName = \"Rota\"\nID = \"eu.sytue.rota\"\nIcon = \"Icon.png\"\n[Release]\nesquema = \"sytue-rota\"\nwidget_acciones = \"volar\"\n")
	e := correr(t, raiz, sinLecturas(t), nil, "--salida", filepath.Join(raiz, "s"), "--plataforma", "ios")
	if e.codigo != 1 || e.errores != "apps/fyne/cmd/rota/FyneApp.toml declara acciones de widget no admitidas\n" {
		t.Errorf("código %d, stderr %q", e.codigo, e.errores)
	}
	// Un árbol sin apps/fyne/cmd era un OSError: anotación de GitHub.
	e = correr(t, t.TempDir(), sinLecturas(t), nil, "--salida", filepath.Join(raiz, "s"), "--plataforma", "ios")
	if e.codigo != 1 || !strings.HasPrefix(e.errores, "::error::WidgetKit: ") {
		t.Errorf("código %d, stderr %q", e.codigo, e.errores)
	}
}

func parar(orden []string) error {
	if orden[0] == "xcodebuild" {
		return &errorOrden{orden: orden, codigo: 65}
	}
	return nil
}

// Las órdenes de xcodebuild que daba widgetkit-apple.py.
func TestXcodebuildEsElDePython(t *testing.T) {
	raiz := raizRepo(t)
	salida := filepath.Join(t.TempDir(), "s")
	base := resolver(salida)
	proyecto := filepath.Join(raiz, "apps", "fyne", "xcode", "Sytue.xcodeproj")
	comun := func(plataforma, archs string) []string {
		return []string{
			"build", "SYMROOT=" + base + "/" + plataforma, "OBJROOT=" + base + "/" + plataforma + "/objetos",
			"CONFIGURATION_BUILD_DIR=" + base + "/" + plataforma + "/productos", "ARCHS=" + archs, "ONLY_ACTIVE_ARCH=NO",
			"CODE_SIGN_STYLE=Manual", "CODE_SIGNING_ALLOWED=NO", "CODE_SIGNING_REQUIRED=NO", "CODE_SIGN_IDENTITY=", "DEVELOPMENT_TEAM=",
		}
	}
	for _, c := range []struct {
		args   []string
		quiero []string
	}{
		{
			[]string{"--plataforma", "macos", "--conjunto", "--salida", salida, "hub", "mail", "--version", "3.1.4", "--build", "7"},
			slices.Concat([]string{
				"xcodebuild", "-project", proyecto, "-configuration", "Release", "-sdk", "macosx", "-jobs", "2",
				"-target", "SytueWidgetBridge", "-target", "hub-widgets-conjunto", "-target", "mail-widgets-conjunto",
			},
				comun("macos", "arm64 x86_64"), []string{"MARKETING_VERSION=3.1.4", "CURRENT_PROJECT_VERSION=7"}),
		},
		{
			[]string{"--plataforma=ios", "--salida=" + salida, "drive", "rooms"},
			slices.Concat([]string{
				"xcodebuild", "-project", proyecto, "-configuration", "Release", "-sdk", "iphoneos", "-jobs", "2",
				"-target", "SytueWidgetBridge", "-target", "drive-widgets", "-target", "drive-archivos", "-target", "rooms-widgets",
			},
				comun("ios", "arm64")),
		},
		{
			[]string{"--plataforma", "ios", "--sin-widgets", "--salida", salida},
			slices.Concat([]string{
				"xcodebuild", "-project", proyecto, "-configuration", "Release", "-sdk", "iphoneos", "-jobs", "2",
				"-target", "drive-archivos",
			}, comun("ios", "arm64")),
		},
		{
			[]string{"--plataforma", "ios", "--salida", salida, "--", "rooms"},
			slices.Concat([]string{
				"xcodebuild", "-project", proyecto, "-configuration", "Release", "-sdk", "iphoneos", "-jobs", "2",
				"-target", "SytueWidgetBridge", "-target", "rooms-widgets",
			}, comun("ios", "arm64")),
		},
	} {
		e := correr(t, raiz, sinLecturas(t), parar, c.args...)
		if !reflect.DeepEqual(e.xcodebuild, c.quiero) || len(e.ordenes) != 1 {
			t.Errorf("%v:\n%q\nquiero\n%q", c.args, e.xcodebuild, c.quiero)
		}
	}
}

// Sin apps, todas las del catálogo con widgets o proveedor de archivos, en su orden.
func TestSinAppsCompilaTodoElCatalogo(t *testing.T) {
	raiz := raizRepo(t)
	cat, err := catalogo.Cargar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	quiero := []string{catalogo.PuenteWidgets}
	for _, a := range cat.Apps {
		if a.ConWidget() || a.Archivos {
			quiero = append(quiero, a.Clave+"-widgets")
		}
		if a.Archivos {
			quiero = append(quiero, a.Clave+"-archivos")
		}
	}
	e := correr(t, raiz, sinLecturas(t), parar, "--plataforma", "ios", "--salida", t.TempDir())
	var objetivos []string
	for i, a := range e.xcodebuild {
		if a == "-target" {
			objetivos = append(objetivos, e.xcodebuild[i+1])
		}
	}
	if !slices.Equal(objetivos, quiero) || len(objetivos) < 3 {
		t.Errorf("objetivos %v, quiero %v", objetivos, quiero)
	}
}

// Una pasada entera: compila (de mentira) los widgets de Rooms y comprueba lo compilado.
func TestCompilaYCompruebaSinInsertar(t *testing.T) {
	p := nuevoProducto(t)
	p.ejecutables()
	salida := filepath.Join(t.TempDir(), "s")
	e := correr(t, raizRepo(t), p.capturar, func(orden []string) error {
		if orden[0] == "xcodebuild" {
			return copiarArbol(p.dir, carpetaDeProductos(orden))
		}
		return nil
	}, "--salida", salida, "--plataforma", "ios", "rooms")
	quiero := `{"producto": "Sytue-rooms-Widgets.appex", "plataforma": "ios", "arquitecturas": ["arm64"], "minimos": [[15, 0]], "firmado": false}` + "\n" +
		`{"producto": "SytueWidgetBridge.framework", "plataforma": "ios", "arquitecturas": ["arm64"], "minimos": [[15, 0]], "firmado": false}` + "\n"
	if e.codigo != 0 || e.salida != quiero || e.errores != "" || len(e.ordenes) != 1 {
		t.Fatalf("código %d, órdenes %v\nsalida\n%s\nstderr\n%s", e.codigo, e.ordenes, e.salida, e.errores)
	}
}

// Drive en iOS sin WidgetKit: compila el proveedor de archivos con la versión y el
// build del host, lo comprueba y lo mete en el .ipa.
func TestInsertaElProveedorDeArchivosEnElHost(t *testing.T) {
	// La herramienta resuelve el host (Path.resolve()); en macOS TempDir cuelga de
	// /var, que es un enlace a /private/var.
	raiz, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	host := filepath.Join(raiz, "ipa", "Payload", "Sytue Drive.app")
	escribirPlist(t, filepath.Join(host, "Info.plist"), map[string]any{
		"CFBundleIdentifier": "eu.sytue.drive",
		"CFBundleExecutable": "main", "CFBundleShortVersionString": "3.14.0", "CFBundleVersion": "37",
	})
	escribir(t, filepath.Join(host, "main"), "fixture-host")
	perfil := filepath.Join(raiz, "perfil.mobileprovision")
	escribir(t, perfil, "fixture-perfil")
	capturar := func(orden []string) (string, error) {
		if !slices.Contains(orden, "perfil-ruta") {
			t.Fatalf("lectura inesperada %v", orden)
		}
		return perfil + "\n", nil
	}
	e := correr(t, raizRepo(t), capturar, func(orden []string) error {
		switch {
		case orden[0] == "xcodebuild":
			productos := carpetaDeProductos(orden)
			escribirPlist(t, filepath.Join(productos, "Archivos.appex", "Info.plist"), map[string]any{
				"CFBundleIdentifier": "eu.sytue.drive.archivos", "CFBundleExecutable": "main",
				"CFBundleShortVersionString": "3.14.0", "CFBundleVersion": "37",
				"NSExtension": map[string]any{"NSExtensionPointIdentifier": puntoArchivos},
			})
			escribirMachO(t, filepath.Join(productos, "Archivos.appex", "main"), macho.TypeExec, "16.0", "arm64")
		case slices.Contains(orden, "swift-stdlib-tool"):
			return os.MkdirAll(filepath.Join(tras(orden, "--unsigned-destination"), "iphoneos"), 0o755)
		}
		return nil
	}, "--salida", filepath.Join(raiz, "s"), "--plataforma", "ios", "--sin-widgets", "--insertar", host,
		"--destino", "ios", "--identidad", "Apple Distribution: Pruebas", "drive")
	quiero := `{"producto": "Archivos.appex", "plataforma": "ios", "arquitecturas": ["arm64"], "minimos": [[16, 0]], "firmado": false}` + "\n" +
		`{"host": "eu.sytue.drive", "extensions": ["eu.sytue.drive.archivos"], "distribution": "ios", "profileVerified": true, "nestedSignaturesVerified": true}` + "\n"
	if e.codigo != 0 || e.salida != quiero || e.errores != "" {
		t.Fatalf("código %d\nsalida\n%s\nstderr\n%s", e.codigo, e.salida, e.errores)
	}
	if !slices.Contains(e.xcodebuild, "MARKETING_VERSION=3.14.0") || !slices.Contains(e.xcodebuild, "CURRENT_PROJECT_VERSION=37") {
		t.Fatalf("xcodebuild sin la versión del host: %v", e.xcodebuild)
	}
	if !esFichero(filepath.Join(host, "PlugIns", "Archivos.appex", "embedded.mobileprovision")) || existe(filepath.Join(raiz, "ipa", "SwiftSupport")) {
		t.Fatal("el proveedor no quedó en el host con su perfil, o quedó un SwiftSupport vacío")
	}
	var firmas []string
	for _, o := range e.ordenes {
		if o[0] == "codesign" {
			firmas = append(firmas, strings.Join(o, " "))
		}
	}
	appex := filepath.Join(host, "PlugIns", "Archivos.appex")
	derechos := filepath.Join(raizRepo(t), "apps", "fyne", "xcode", "drive", "archivos", "ios.entitlements")
	if !slices.Equal(firmas, []string{
		"codesign -f -s Apple Distribution: Pruebas --entitlements " + derechos + " " + appex,
		"codesign --verify --strict " + appex,
	}) {
		t.Fatalf("firmas %q", firmas)
	}
}
