// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"debug/macho"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
)

// Inserción de los productos en un .ipa (o .app de macOS) ya empaquetado. El ejecutable
// del host es un Mach-O de verdad (machOPrueba) con lo que la prueba diga que enlaza
// (`carga`) y su rpath; las órdenes de Apple no se lanzan: `capturar` contesta como
// apple-firma.sh, y `ejecutar` las anota y, si la prueba lo pide, imita lo que harían
// en disco (swift-stdlib-tool).

func escribir(t *testing.T, ruta, contenido string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

func modo(t *testing.T, ruta string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// tras es el valor que sigue a `opcion` en la orden.
func tras(orden []string, opcion string) string {
	i := slices.Index(orden, opcion)
	if i < 0 || i+1 >= len(orden) {
		return ""
	}
	return orden[i+1]
}

type insercionPrueba struct {
	t                     *testing.T
	raiz, productos, host string
	perfil, carga, rpath  string
	identificador         string
	app                   *catalogo.App
	comandos, lecturas    [][]string
	// cola va detrás del Mach-O del host (sus cadenas); con crudo, el host es solo eso.
	cola       string
	crudo      *string
	machos     []string // los ejecutables que se leyeron como Mach-O
	alEjecutar func(orden []string)
	salida     bytes.Buffer
}

func nuevaInsercion(t *testing.T) *insercionPrueba {
	t.Helper()
	raiz := t.TempDir()
	i := &insercionPrueba{
		t: t, raiz: raiz, productos: filepath.Join(raiz, "productos"),
		host: filepath.Join(raiz, "ipa", "Payload", "Sytue Rooms.app"), perfil: filepath.Join(raiz, "perfil.mobileprovision"),
		carga: "@rpath/SytueWidgetBridge.framework/SytueWidgetBridge", rpath: "@executable_path/Frameworks",
		app: &catalogo.App{Clave: "rooms", ID: "eu.sytue.rooms"},
	}
	for _, nombre := range []string{"Sytue-rooms-Widgets.appex", "SytueWidgetBridge.framework"} {
		escribir(t, filepath.Join(i.productos, nombre, "main"), "fixture-ejecutable")
	}
	escribirPlist(t, filepath.Join(i.host, "Info.plist"), map[string]any{
		"CFBundleIdentifier": "eu.sytue.rooms",
		"CFBundleExecutable": "main", "CFBundleShortVersionString": "3.14.0", "CFBundleVersion": "37",
	})
	escribir(t, filepath.Join(i.host, "main"), "fixture-host")
	escribir(t, i.perfil, "fixture-perfil-sin-datos-reales")
	return i
}

func (i *insercionPrueba) capturar(orden []string) (string, error) {
	i.lecturas = append(i.lecturas, orden)
	if !slices.Contains(orden, "perfil-ruta") {
		i.t.Fatalf("lectura inesperada %v", orden)
	}
	return i.perfil + "\n", nil
}

func (i *insercionPrueba) ejecutar(orden []string) error {
	i.comandos = append(i.comandos, orden)
	if i.alEjecutar != nil {
		i.alEjecutar(orden)
	}
	return nil
}

func (i *insercionPrueba) identificadorFirma(ruta string) (string, error) {
	if i.identificador == "" {
		i.t.Fatalf("se pidió el signing ID de %s", ruta)
	}
	return i.identificador, nil
}

// ejecutableHost deja el ejecutable del host (en Contents/MacOS si es de macOS).
func (i *insercionPrueba) ejecutableHost() {
	i.t.Helper()
	ruta := filepath.Join(i.host, "main")
	if esDirectorio(filepath.Join(i.host, "Contents", "MacOS")) {
		ruta = filepath.Join(i.host, "Contents", "MacOS", "main")
	}
	if i.crudo != nil {
		escribir(i.t, ruta, *i.crudo)
		return
	}
	machOPrueba{
		tipo: macho.TypeExec, minimo: "16.0", arquitecturas: []string{"arm64"},
		bibliotecas: []string{i.carga, "/usr/lib/libSystem.B.dylib"}, rpaths: []string{i.rpath},
	}.escribir(i.t, ruta, []byte(i.cola))
}

func (i *insercionPrueba) leerMachO(ruta string) ([]rodaja, error) {
	i.machos = append(i.machos, ruta)
	return leerMachO(ruta)
}

func (i *insercionPrueba) insertar(destino string, conWidgets bool) error {
	i.salida.Reset()
	i.ejecutableHost()
	w := &widgetkit{
		raiz: raizRepo(i.t), salida: &i.salida, errores: io.Discard,
		ejecutar: i.ejecutar, capturar: i.capturar, identificadorFirma: i.identificadorFirma, leerMachO: i.leerMachO,
	}
	return w.insertar(i.productos, i.host, destino, "Distribución de pruebas", i.app, conWidgets, false)
}

// aMacOS convierte el host y la extensión en los de un .app de macOS.
func (i *insercionPrueba) aMacOS() {
	contenido := filepath.Join(i.host, "Contents")
	if err := os.MkdirAll(filepath.Join(contenido, "MacOS"), 0o755); err != nil {
		i.t.Fatal(err)
	}
	for de, a := range map[string]string{"Info.plist": "Info.plist", "main": filepath.Join("MacOS", "main")} {
		if err := os.Rename(filepath.Join(i.host, de), filepath.Join(contenido, a)); err != nil {
			i.t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(i.productos, "Sytue-rooms-Widgets.appex", "Contents"), 0o755); err != nil {
		i.t.Fatal(err)
	}
	i.rpath = "@executable_path/../Frameworks"
}

// firmas son las órdenes `codesign … -s …` (las que firman, no las que verifican).
func (i *insercionPrueba) firmas() [][]string {
	var firmas [][]string
	for _, c := range i.comandos {
		if c[0] == "codesign" && slices.Contains(c, "-s") {
			firmas = append(firmas, c)
		}
	}
	return firmas
}

func (i *insercionPrueba) con(elemento string) [][]string {
	var ordenes [][]string
	for _, c := range i.comandos {
		if slices.Contains(c, elemento) {
			ordenes = append(ordenes, c)
		}
	}
	return ordenes
}

// leyoElHost: se miró qué enlaza el ejecutable del host (lo que antes era otool).
func (i *insercionPrueba) leyoElHost() bool {
	return len(i.machos) > 0
}

func ultimos(ordenes [][]string) []string {
	u := make([]string, len(ordenes))
	for n, c := range ordenes {
		u[n] = c[len(c)-1]
	}
	return u
}

// simularSwiftStdlib es lo que swift-stdlib-tool deja en disco: crea
// --unsigned-destination/<platform> y llama a `extra` con esa carpeta.
func simularSwiftStdlib(t *testing.T, eraDirectorio *[]bool, extra func(soporte string)) func([]string) {
	t.Helper()
	return func(orden []string) {
		if !slices.Contains(orden, "swift-stdlib-tool") {
			return
		}
		destino := tras(orden, "--unsigned-destination")
		if eraDirectorio != nil {
			*eraDirectorio = append(*eraDirectorio, esDirectorio(destino) && !esEnlace(destino))
		}
		soporte := filepath.Join(destino, tras(orden, "--platform"))
		if err := os.MkdirAll(soporte, 0o777); err != nil {
			t.Fatal(err)
		}
		if extra != nil {
			extra(soporte)
		}
	}
}

func sinOrdenes(t *testing.T, i *insercionPrueba) {
	t.Helper()
	if len(i.comandos) != 0 {
		t.Fatalf("ejecutó %v", i.comandos)
	}
}

func TestFirmaAnidadaPerfil0644YSwiftSupportDentroDelIPA(t *testing.T) {
	i := nuevaInsercion(t)
	var creadoAntes []bool
	i.alEjecutar = simularSwiftStdlib(t, &creadoAntes, nil)
	sinError(t, i.insertar("ios", true))
	if !reflect.DeepEqual(creadoAntes, []bool{true}) {
		t.Fatalf("el destino de swift-stdlib-tool no existía como directorio real antes: %v", creadoAntes)
	}
	if existe(filepath.Join(i.raiz, "ipa", "SwiftSupport")) {
		t.Fatal("quedó un SwiftSupport vacío en el ipa")
	}
	perfil := filepath.Join(i.host, "PlugIns", "Sytue-rooms-Widgets.appex", "embedded.mobileprovision")
	if leer(t, perfil) != leer(t, i.perfil) || modo(t, perfil) != 0o644 {
		t.Fatalf("perfil anidado %q con modo %o", leer(t, perfil), modo(t, perfil))
	}
	if !slices.Contains(i.comandos[0], "verificar-perfil-grupo") {
		t.Fatalf("la primera orden no es la guarda del perfil: %v", i.comandos[0])
	}
	swift := i.con("swift-stdlib-tool")
	if len(swift) == 0 {
		t.Fatal("no se llamó a swift-stdlib-tool")
	}
	if tras(swift[0], "--unsigned-destination") != filepath.Join(i.raiz, "ipa", "SwiftSupport") || slices.Contains(swift[0], "--strip-bitcode") {
		t.Fatalf("swift-stdlib-tool %v", swift[0])
	}
	firmas := i.firmas()
	if len(firmas) != 2 || !strings.HasSuffix(firmas[0][len(firmas[0])-1], "SytueWidgetBridge.framework") ||
		!strings.HasSuffix(firmas[1][len(firmas[1])-1], "Sytue-rooms-Widgets.appex") {
		t.Fatalf("firmas %v: primero el puente y luego la extensión", firmas)
	}
	if slices.Contains(ultimos(firmas), i.host) {
		t.Fatal("firmó el host: lo firma después quien empaqueta")
	}
	// El resumen es el json.dumps de widgetkit-apple.py.
	quiero := `{"host": "eu.sytue.rooms", "extensions": ["eu.sytue.rooms.widgets"], "distribution": "ios", ` +
		`"profileVerified": true, "nestedSignaturesVerified": true}` + "\n"
	if i.salida.String() != quiero {
		t.Fatalf("resumen\n%s\nquiero\n%s", i.salida.String(), quiero)
	}
}

func TestDriveIncorporaFileProviderConSuPerfilYSinLlaveroDeLaSuite(t *testing.T) {
	i := nuevaInsercion(t)
	i.app.Archivos = true
	escribir(t, filepath.Join(i.productos, "Archivos.appex", "main"), "fixture-proveedor")
	sinError(t, i.insertar("ios", true))
	if leer(t, filepath.Join(i.host, "PlugIns", "Archivos.appex", "embedded.mobileprovision")) != leer(t, i.perfil) {
		t.Fatal("el proveedor no lleva su perfil")
	}
	guardas := i.con("verificar-perfil-grupo")
	if len(guardas) != 2 {
		t.Fatalf("%d guardas de perfil, no 2", len(guardas))
	}
	if !reflect.DeepEqual(guardas[1][4:8], []string{"eu.sytue.rooms.archivos", "ios", "group.eu.sytue.rooms", "NSFileProtectionComplete"}) ||
		guardas[1][8] != "VHC5QW7BZ3.eu.sytue.rooms.shared" {
		t.Fatalf("guarda del proveedor %v", guardas[1])
	}
	firmas := ultimos(i.firmas())
	if firmas[len(firmas)-1] != filepath.Join(i.host, "PlugIns", "Archivos.appex") || slices.Contains(firmas, i.host) {
		t.Fatalf("firmas %v", firmas)
	}
	if !strings.Contains(i.salida.String(), `"extensions": ["eu.sytue.rooms.widgets", "eu.sytue.rooms.archivos"]`) {
		t.Fatalf("resumen %s", i.salida.String())
	}
}

func TestFileProviderSinWidgetNoNecesitaPuenteNiSuPerfil(t *testing.T) {
	i := nuevaInsercion(t)
	i.app.Archivos = true
	escribir(t, filepath.Join(i.productos, "Archivos.appex", "main"), "fixture-proveedor")
	i.carga = "sin-puente"
	sinError(t, i.insertar("ios", false))
	entradas, err := os.ReadDir(filepath.Join(i.host, "PlugIns"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entradas) != 1 || entradas[0].Name() != "Archivos.appex" {
		t.Fatalf("PlugIns %v", entradas)
	}
	if i.leyoElHost() {
		t.Fatal("miró si el host carga el puente sin hacer falta")
	}
	for _, c := range i.comandos {
		if strings.Contains(strings.Join(c, " "), ".widgets") {
			t.Fatalf("una orden toca los widgets: %v", c)
		}
	}
	if !reflect.DeepEqual(ultimos(i.firmas()), []string{filepath.Join(i.host, "PlugIns", "Archivos.appex")}) {
		t.Fatalf("firmas %v", i.firmas())
	}
}

func TestHostFueraDePayloadNoPuedeEscribirSwiftSupport(t *testing.T) {
	i := nuevaInsercion(t)
	fuera := filepath.Join(i.raiz, "Sytue Rooms.app")
	if err := os.Rename(i.host, fuera); err != nil {
		t.Fatal(err)
	}
	i.host = fuera
	conError(t, i.insertar("ios", true), "Payload real")
	sinOrdenes(t, i)
}

func TestPuenteNoCargadoNoProduceWidgetInutil(t *testing.T) {
	i := nuevaInsercion(t)
	i.carga = "/System/Library/Frameworks/Foundation.framework/Foundation"
	conError(t, i.insertar("ios", true), "no carga el puente")
	sinOrdenes(t, i)
}

func TestNombreORutaParcialDelPuenteNoAutorizaInsercion(t *testing.T) {
	for _, carga := range []string{
		"@rpath/SytueWidgetBridge.framework/SytueWidgetBridgeOtro",
		"@rpath/SytueWidgetBridge.framework/../SytueWidgetBridge",
		"@rpath/SytueWidgetBridge.framework/Versions/B/SytueWidgetBridge",
		"/Library/Frameworks/SytueWidgetBridge.framework/SytueWidgetBridge",
	} {
		t.Run(carga, func(t *testing.T) {
			i := nuevaInsercion(t)
			i.carga = carga
			conError(t, i.insertar("ios", true), "no carga el puente")
			sinOrdenes(t, i)
		})
	}
}

func TestHostIOSQueAbreElPuentePorDlopenNoNecesitaEnlazarlo(t *testing.T) {
	// El host de `fyne package --target ios` no enlaza ningún framework: lo abre
	// notify_apple.go con dlopen. release-desktop 42390120840 caía aquí con photos.
	i := nuevaInsercion(t)
	i.carga = "/System/Library/Frameworks/Foundation.framework/Foundation"
	i.rpath = "otra"
	i.cola = "\x00cabecera\x00@executable_path/Frameworks/SytueWidgetBridge.framework/SytueWidgetBridge\x00resto"
	sinError(t, i.insertar("ios", true))
	if i.leyoElHost() {
		t.Fatal("miró qué enlaza un host que abre el puente por dlopen")
	}
	if !esDirectorio(filepath.Join(i.host, "Frameworks", "SytueWidgetBridge.framework")) {
		t.Fatal("el puente no quedó en Frameworks del host")
	}
}

func TestUnaRutaDlopenParecidaNoVale(t *testing.T) {
	for _, c := range []struct{ nombre, ruta string }{
		{"otro-nombre", "@executable_path/Frameworks/SytueWidgetBridge.framework/SytueWidgetBridgeOtro\x00"},
		{"subiendo", "@executable_path/../Frameworks/SytueWidgetBridge.framework/SytueWidgetBridge\x00"},
		{"sin-nulo", "@executable_path/Frameworks/SytueWidgetBridge.framework/SytueWidgetBridge"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			i := nuevaInsercion(t)
			i.carga = "/System/Library/Frameworks/Foundation.framework/Foundation"
			i.cola = "x" + c.ruta
			conError(t, i.insertar("ios", true), "no carga el puente")
			sinOrdenes(t, i)
		})
	}
}

func TestUnEjecutableVacioNoAbreElPuente(t *testing.T) {
	i := nuevaInsercion(t)
	vacio := ""
	i.crudo = &vacio
	conError(t, i.insertar("ios", true), "el ejecutable del host")
}

func TestLaRutaDlopenEsLaDeNotifyApple(t *testing.T) {
	fuente := leer(t, filepath.Join(raizRepo(t), "apps", "nucleo", "widgets", "notify_apple.go"))
	ruta := "@executable_path/Frameworks/" + catalogo.PuenteWidgets + ".framework/" + catalogo.PuenteWidgets
	if !strings.Contains(fuente, `dlopen("`+ruta+`"`) {
		t.Fatal("notify_apple.go ya no abre el puente en la ruta que tools/widgetkit-apple busca en el host")
	}
}

func TestPuenteVersionadoEnElBundleEsValido(t *testing.T) {
	i := nuevaInsercion(t)
	i.carga = "@rpath/SytueWidgetBridge.framework/Versions/A/SytueWidgetBridge"
	sinError(t, i.insertar("ios", true))
}

func TestRpathParcialNoEsRutaValida(t *testing.T) {
	i := nuevaInsercion(t)
	i.rpath += "Otro"
	conError(t, i.insertar("ios", true), "no puede resolver")
	sinOrdenes(t, i)
}

func TestNoSustituyePlugInsFueraDelHost(t *testing.T) {
	i := nuevaInsercion(t)
	fuera := filepath.Join(i.raiz, "fuera")
	if err := os.Mkdir(fuera, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fuera, filepath.Join(i.host, "PlugIns")); err != nil {
		t.Fatal(err)
	}
	conError(t, i.insertar("ios", true), "dentro del host")
	if entradas, _ := os.ReadDir(fuera); len(entradas) != 0 {
		t.Fatalf("escribió fuera del host: %v", entradas)
	}
}

func TestRecursosAnidadosCopiadosConUmask077QuedanLegiblesAntesDeFirmar(t *testing.T) {
	i := nuevaInsercion(t)
	appex := filepath.Join(i.productos, "Sytue-rooms-Widgets.appex")
	recursos := filepath.Join(appex, "Contents", "Resources")
	escribir(t, filepath.Join(recursos, "Icon.png"), "png")
	puenteInfo := filepath.Join(i.productos, "SytueWidgetBridge.framework", "Resources")
	escribir(t, filepath.Join(puenteInfo, "Info.plist"), "plist")
	for ruta, m := range map[string]fs.FileMode{
		filepath.Join(recursos, "Icon.png"): 0o600, recursos: 0o700, filepath.Join(appex, "main"): 0o700,
		filepath.Join(puenteInfo, "Info.plist"): 0o600, puenteInfo: 0o700,
	} {
		if err := os.Chmod(ruta, m); err != nil {
			t.Fatal(err)
		}
	}
	modosAlFirmar := map[string]map[string]fs.FileMode{}
	var destinoEraDir []bool
	swift := simularSwiftStdlib(t, &destinoEraDir, func(soporte string) {
		for _, ruta := range []string{filepath.Join(i.host, "Frameworks", "libswiftCore.dylib"), filepath.Join(soporte, "libswiftCore.dylib")} {
			if err := os.WriteFile(ruta, []byte("dylib"), 0o666); err != nil {
				t.Fatal(err)
			}
		}
	})
	i.alEjecutar = func(orden []string) {
		swift(orden)
		if orden[0] != "codesign" || !slices.Contains(orden, "-s") {
			return
		}
		objetivo := orden[len(orden)-1]
		modos := map[string]fs.FileMode{}
		err := filepath.WalkDir(objetivo, func(ruta string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			relativa, err := filepath.Rel(objetivo, ruta)
			modos[relativa] = modo(t, ruta)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		modosAlFirmar[filepath.Base(objetivo)] = modos
	}
	i.identificador = "com.apple.dt.runtime.swiftCore"
	previa := cambiarUmask(0o077)
	err := i.insertar("ios", true)
	cambiarUmask(previa)
	sinError(t, err)
	if !reflect.DeepEqual(destinoEraDir, []bool{true}) {
		t.Fatalf("el destino de swift-stdlib-tool no era un directorio: %v", destinoEraDir)
	}
	for objetivo, esperados := range map[string]map[string]fs.FileMode{
		"Sytue-rooms-Widgets.appex":   {"Contents/Resources/Icon.png": 0o644, "Contents/Resources": 0o755, "main": 0o755},
		"SytueWidgetBridge.framework": {"Resources/Info.plist": 0o644, "Resources": 0o755},
	} {
		vistos, ok := modosAlFirmar[objetivo]
		if !ok {
			t.Fatalf("no se firmó %s: %v", objetivo, modosAlFirmar)
		}
		for ruta, m := range esperados {
			if vistos[ruta] != m {
				t.Fatalf("%s/%s al firmar: %o, no %o", objetivo, ruta, vistos[ruta], m)
			}
		}
	}
	soporte := filepath.Join(i.raiz, "ipa", "SwiftSupport")
	if modo(t, soporte) != 0o755 || modo(t, filepath.Join(soporte, "iphoneos", "libswiftCore.dylib")) != 0o644 {
		t.Fatalf("SwiftSupport %o y su dylib %o; se esperaba 0755 y 0644", modo(t, soporte), modo(t, filepath.Join(soporte, "iphoneos", "libswiftCore.dylib")))
	}
	if !strings.HasSuffix(i.salida.String(), `"nestedSignaturesVerified": true, "swiftSupport": {"libswiftCore.dylib": "com.apple.dt.runtime.swiftCore"}}`+"\n") {
		t.Fatalf("resumen %s", i.salida.String())
	}
}

func TestMacOSFirmaAntesDelHostConElPerfilDelDestinoCorrecto(t *testing.T) {
	for _, destino := range []string{"macappstore", "developerid"} {
		t.Run(destino, func(t *testing.T) {
			i := nuevaInsercion(t)
			i.aMacOS()
			sinError(t, i.insertar(destino, true))
			perfil := filepath.Join(i.host, "Contents", "PlugIns", "Sytue-rooms-Widgets.appex", "Contents", "embedded.provisionprofile")
			if modo(t, perfil) != 0o644 {
				t.Fatalf("perfil con modo %o, no 0644", modo(t, perfil))
			}
			if len(i.lecturas) < 1 || !i.leyoElHost() {
				t.Fatalf("lecturas %v, Mach-O leídos %v", i.lecturas, i.machos)
			}
			if l := i.lecturas[0]; l[len(l)-1] != destino {
				t.Fatalf("el perfil se buscó para %v, no para %s", l, destino)
			}
			swift := i.con("swift-stdlib-tool")
			if len(swift) == 0 || slices.Contains(swift[0], "--unsigned-destination") || !slices.Contains(swift[0], "--options=runtime") {
				t.Fatalf("swift-stdlib-tool %v", swift)
			}
			for _, firma := range i.firmas() {
				if !slices.Contains(firma, "--timestamp") || firma[len(firma)-1] == i.host {
					t.Fatalf("firma %v: sin --timestamp o sobre el host", firma)
				}
			}
		})
	}
}

func TestSwiftStdlibEliminaResiduosOriginalYFirmaDylibsEnMacOS(t *testing.T) {
	i := nuevaInsercion(t)
	i.aMacOS()
	frameworks := filepath.Join(i.host, "Contents", "Frameworks")
	dylib := filepath.Join(frameworks, "libswiftCore.dylib")
	i.alEjecutar = func(orden []string) {
		if !slices.Contains(orden, "swift-stdlib-tool") {
			return
		}
		escribir(t, dylib, "dylib")
		if err := os.Chmod(dylib, 0o600); err != nil {
			t.Fatal(err)
		}
		escribir(t, dylib+".original", "expired-serial-33")
	}
	sinError(t, i.insertar("macappstore", true))
	if existe(dylib + ".original") {
		t.Fatal("quedó libswiftCore.dylib.original")
	}
	if modo(t, dylib) != 0o644 {
		t.Fatalf("la dylib quedó con %o, no 0644", modo(t, dylib))
	}
	if !slices.Contains(ultimos(i.firmas()), dylib) {
		t.Fatalf("no firmó %s", dylib)
	}
	var verificadas []string
	for _, c := range i.comandos {
		if len(c) >= 3 && slices.Equal(c[:3], []string{"codesign", "--verify", "--strict"}) {
			verificadas = append(verificadas, c[len(c)-1])
		}
	}
	if !slices.Contains(verificadas, dylib) {
		t.Fatalf("no verificó %s: %v", dylib, verificadas)
	}
}

func TestSwiftStdlibEliminaResiduosOriginalEnIOSYRechazaBasuraEnFrameworks(t *testing.T) {
	i := nuevaInsercion(t)
	frameworks := filepath.Join(i.host, "Frameworks")
	soporte := filepath.Join(i.raiz, "ipa", "SwiftSupport", "iphoneos")
	var eraDir []bool
	i.alEjecutar = simularSwiftStdlib(t, &eraDir, func(soporteReal string) {
		escribir(t, filepath.Join(frameworks, "libswiftCore.dylib"), "dylib")
		escribir(t, filepath.Join(frameworks, "libswiftCore.dylib.original"), "backup")
		escribir(t, filepath.Join(soporteReal, "libswiftCore.dylib"), "unsigned")
		escribir(t, filepath.Join(soporteReal, "libswiftCore.dylib.original"), "unsigned-backup")
	})
	i.identificador = "com.apple.dt.runtime.swiftCore"
	sinError(t, i.insertar("ios", true))
	if !reflect.DeepEqual(eraDir, []bool{true}) {
		t.Fatalf("el destino de swift-stdlib-tool no era un directorio: %v", eraDir)
	}
	if existe(filepath.Join(frameworks, "libswiftCore.dylib.original")) || existe(filepath.Join(soporte, "libswiftCore.dylib.original")) {
		t.Fatal("quedaron residuos .original")
	}
	firmados := ultimos(i.firmas())
	if !slices.Contains(firmados, filepath.Join(frameworks, "libswiftCore.dylib")) || slices.Contains(firmados, filepath.Join(soporte, "libswiftCore.dylib")) {
		t.Fatalf("firmados %v: la dylib de Frameworks sí, la de SwiftSupport no", firmados)
	}

	if err := os.Remove(filepath.Join(soporte, "libswiftCore.dylib")); err != nil {
		t.Fatal(err)
	}
	i.alEjecutar = simularSwiftStdlib(t, nil, func(string) {
		escribir(t, filepath.Join(frameworks, "libswiftCore.dylib"), "dylib")
	})
	conError(t, i.insertar("ios", true), "SwiftSupport no coincide con Frameworks: [] != ['libswiftCore.dylib']")

	i.alEjecutar = func(orden []string) {
		if slices.Contains(orden, "swift-stdlib-tool") {
			escribir(t, filepath.Join(frameworks, "libswiftCore.dylib.bak"), "basura")
		}
	}
	conError(t, i.insertar("ios", true), "contenido no admitido en Frameworks: libswiftCore.dylib.bak")
}

func TestSwiftSupportVacioEnIOSSeEliminaParaEvitar90430(t *testing.T) {
	i := nuevaInsercion(t)
	var eraDir []bool
	i.alEjecutar = simularSwiftStdlib(t, &eraDir, func(soporte string) {
		escribir(t, filepath.Join(soporte, "libswiftCore.dylib.original"), "backup")
	})
	sinError(t, i.insertar("ios", true))
	if !reflect.DeepEqual(eraDir, []bool{true}) {
		t.Fatalf("destino directorio %v", eraDir)
	}
	if existe(filepath.Join(i.raiz, "ipa", "SwiftSupport")) {
		t.Fatal("quedó un SwiftSupport vacío: App Store lo rechaza (ITMS-90430)")
	}
	i.alEjecutar = simularSwiftStdlib(t, nil, func(soporte string) {
		escribir(t, filepath.Join(soporte, "basura.txt"), "basura")
	})
	conError(t, i.insertar("ios", true), "contenido no admitido en SwiftSupport: basura.txt")
}

func TestSwiftSupportEnlazadoNoSeToca(t *testing.T) {
	i := nuevaInsercion(t)
	fuera := filepath.Join(i.raiz, "fuera")
	if err := os.Mkdir(fuera, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fuera, filepath.Join(i.raiz, "ipa", "SwiftSupport")); err != nil {
		t.Fatal(err)
	}
	conError(t, i.insertar("ios", true), "SwiftSupport no puede ser un enlace simbólico")
	if len(i.con("swift-stdlib-tool")) != 0 {
		t.Fatal("llamó a swift-stdlib-tool con SwiftSupport enlazado")
	}
}

func TestUnaOrdenQueFallaParaLaInsercion(t *testing.T) {
	i := nuevaInsercion(t)
	i.ejecutableHost()
	w := &widgetkit{
		raiz: raizRepo(t), salida: io.Discard, errores: io.Discard, capturar: i.capturar, leerMachO: i.leerMachO,
		identificadorFirma: i.identificadorFirma, ejecutar: func(orden []string) error {
			i.comandos = append(i.comandos, orden)
			return &errorOrden{orden: orden, codigo: 3}
		},
	}
	err := w.insertar(i.productos, i.host, "ios", "Distribución de pruebas", i.app, true, false)
	var orden *errorOrden
	if !errors.As(err, &orden) || len(i.comandos) != 1 || !slices.Contains(i.comandos[0], "verificar-perfil-grupo") {
		t.Fatalf("error %v tras %v", err, i.comandos)
	}
	if existe(filepath.Join(i.host, "PlugIns", "Sytue-rooms-Widgets.appex")) {
		t.Fatal("copió la extensión con el perfil rechazado")
	}
}
