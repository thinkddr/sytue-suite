// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/plist"
)

// Regresiones de los metadatos que la herramienta observa antes de firmar los widgets
// y el proveedor de archivos. Los ejecutables son Mach-O de verdad (machOPrueba); las
// órdenes de Apple que quedan (codesign, swift-stdlib-tool, apple-firma.sh) se
// sustituyen: `capturar` responde lo que diría la orden y `ejecutar` solo la anota.

func raizRepo(t *testing.T) string {
	t.Helper()
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		t.Fatal(err)
	}
	return raiz
}

func escribirPlist(t *testing.T, ruta string, datos map[string]any) {
	t.Helper()
	crudo, err := plist.Escribir(datos)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, crudo, 0o600); err != nil {
		t.Fatal(err)
	}
}

// producto son productos de Xcode ya compilados: la extensión de widgets y el puente.
type producto struct {
	t                                                            *testing.T
	dir                                                          string
	apps                                                         []*catalogo.App
	plataforma, minimo, arquitecturas, tipo, simbolo, instalados string
}

func nuevoProducto(t *testing.T) *producto {
	t.Helper()
	p := &producto{
		t: t, dir: filepath.Join(t.TempDir(), "productos"), apps: []*catalogo.App{{Clave: "rooms", ID: "eu.sytue.rooms"}},
		plataforma: "ios", minimo: "15.0", arquitecturas: "arm64", tipo: "EXECUTE",
		simbolo: "_sytue_widgets_reload", instalados: "_sytue_widgets_instalados",
	}
	p.bundle("Sytue-rooms-Widgets.appex", "eu.sytue.rooms.widgets", true)
	p.bundle("SytueWidgetBridge.framework", "eu.sytue.widgetbridge", false)
	return p
}

func (p *producto) bundle(nombre, identificador string, extension bool) {
	contenido := filepath.Join(p.dir, nombre)
	if p.plataforma == "macos" && extension {
		contenido = filepath.Join(contenido, "Contents")
	}
	info := map[string]any{"CFBundleIdentifier": identificador, "CFBundleExecutable": "main"}
	if extension {
		info["NSExtension"] = map[string]any{"NSExtensionPointIdentifier": puntoWidgets}
	}
	escribirPlist(p.t, filepath.Join(contenido, "Info.plist"), info)
}

// capturar: la verificación ya no lanza nada para leer los productos.
func (p *producto) capturar(orden []string) (string, error) {
	p.t.Fatalf("orden inesperada %v", orden)
	return "", nil
}

// ejecutables deja en cada producto su ejecutable Mach-O con el tipo, el mínimo y las
// arquitecturas de la prueba (el puente, siempre biblioteca dinámica).
func (p *producto) ejecutables() {
	p.t.Helper()
	tipos := map[string]macho.Type{"EXECUTE": macho.TypeExec, "DYLIB": macho.TypeDylib, "OBJECT": macho.TypeObj}
	entradas, err := os.ReadDir(p.dir)
	if err != nil {
		p.t.Fatal(err)
	}
	for _, e := range entradas {
		ruta := filepath.Join(p.dir, e.Name(), "main")
		m := machOPrueba{tipo: macho.TypeDylib, minimo: p.minimo, arquitecturas: strings.Fields(p.arquitecturas)}
		if strings.HasSuffix(e.Name(), ".appex") {
			m.tipo = tipos[p.tipo]
			if p.plataforma == "macos" {
				ruta = filepath.Join(p.dir, e.Name(), "Contents", "MacOS", "main")
			}
		} else {
			m.simbolos = []string{p.simbolo, p.instalados, "U:_objc_msgSend"}
		}
		m.escribir(p.t, ruta, nil)
	}
}

func (p *producto) verificar(version, build string, incluirWidgets bool) (string, error) {
	p.ejecutables()
	var salida bytes.Buffer
	w := &widgetkit{raiz: raizRepo(p.t), salida: &salida, errores: &salida, capturar: p.capturar, leerMachO: leerMachO}
	err := w.verificar(p.dir, p.plataforma, p.apps, version, build, incluirWidgets, false)
	return salida.String(), err
}

func sinError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("falló: %v", err)
	}
}

func conError(t *testing.T, err error, texto string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), texto) {
		t.Fatalf("error %v, se esperaba «%s»", err, texto)
	}
}

func TestProductoIOSRealModerno(t *testing.T) {
	salida, err := nuevoProducto(t).verificar("", "", true)
	sinError(t, err)
	quiero := `{"producto": "Sytue-rooms-Widgets.appex", "plataforma": "ios", "arquitecturas": ["arm64"], "minimos": [[15, 0]], "firmado": false}` + "\n" +
		`{"producto": "SytueWidgetBridge.framework", "plataforma": "ios", "arquitecturas": ["arm64"], "minimos": [[15, 0]], "firmado": false}` + "\n"
	if salida != quiero {
		t.Errorf("salida\n%s\nquiero\n%s", salida, quiero)
	}
}

func TestElMinimoDelEnlaceAntiguoNoSeOcultaConPlistModerno(t *testing.T) {
	p := nuevoProducto(t)
	p.minimo = "7.0"
	_, err := p.verificar("", "", true)
	conError(t, err, "mínimo real incorrecto [(7, 0)]")
}

func TestObjetoOArchiveNoEsExtensionEjecutable(t *testing.T) {
	p := nuevoProducto(t)
	p.tipo = "OBJECT"
	_, err := p.verificar("", "", true)
	conError(t, err, "tipo Mach-O")
}

func TestNoAceptaArquitecturaDeSimulador(t *testing.T) {
	p := nuevoProducto(t)
	p.arquitecturas = "x86_64"
	_, err := p.verificar("", "", true)
	conError(t, err, "arquitecturas incorrectas x86_64")
}

func TestPuenteSinExportacionNoActualizariaWidgets(t *testing.T) {
	p := nuevoProducto(t)
	p.simbolo = "_otro_simbolo"
	_, err := p.verificar("", "", true)
	conError(t, err, "puente público")
}

func TestPuenteSinContarLosWidgetsNoDespertariaLaApp(t *testing.T) {
	// Visto en rojo sin la comprobación: el puente sin el contador pasaba.
	p := nuevoProducto(t)
	p.instalados = "_otro_simbolo"
	_, err := p.verificar("", "", true)
	conError(t, err, "cuenta los widgets")
}

func TestProductoMacOSUniversalConMinimo13(t *testing.T) {
	p := nuevoProducto(t)
	p.plataforma, p.minimo, p.arquitecturas = "macos", "13.0", "arm64 x86_64"
	p.bundle("Sytue-rooms-Widgets.appex", "eu.sytue.rooms.widgets", true)
	salida, err := p.verificar("", "", true)
	sinError(t, err)
	if !strings.Contains(salida, `"arquitecturas": ["arm64", "x86_64"], "minimos": [[13, 0], [13, 0]]`) {
		t.Errorf("salida %s", salida)
	}
}

func TestExtensionConVersionAnteriorSeRechazaAntesDeFirmar(t *testing.T) {
	_, err := nuevoProducto(t).verificar("3.14.0", "37", true)
	conError(t, err, "versión distinta")
}

func TestExtensionDeOtroBuildSeRechaza(t *testing.T) {
	p := nuevoProducto(t)
	for _, nombre := range []string{"Sytue-rooms-Widgets.appex", "SytueWidgetBridge.framework"} {
		ruta := filepath.Join(p.dir, nombre, "Info.plist")
		crudo, err := os.ReadFile(ruta) //nolint:gosec // G304: fichero de la prueba.
		if err != nil {
			t.Fatal(err)
		}
		info, err := plist.Dict(crudo)
		if err != nil {
			t.Fatal(err)
		}
		info["CFBundleShortVersionString"], info["CFBundleVersion"] = "3.14.0", "36"
		escribirPlist(t, ruta, info)
	}
	_, err := p.verificar("3.14.0", "37", true)
	conError(t, err, "build distinto")
}

func TestFileProviderIOSRequiereMinimo16YSuTipoReal(t *testing.T) {
	p := nuevoProducto(t)
	p.apps = []*catalogo.App{{Clave: "drive", ID: "eu.sytue.drive", Archivos: true}}
	info := map[string]any{
		"CFBundleIdentifier": "eu.sytue.drive.archivos", "CFBundleExecutable": "main",
		"NSExtension": map[string]any{"NSExtensionPointIdentifier": puntoArchivos},
	}
	ruta := filepath.Join(p.dir, "Archivos.appex", "Info.plist")
	escribirPlist(t, ruta, info)
	p.minimo = "16.0"
	_, err := p.verificar("", "", false)
	sinError(t, err)
	p.minimo = "15.0"
	_, err = p.verificar("", "", false)
	conError(t, err, "mínimo real")
	p.minimo = "16.0"
	info["NSExtension"] = map[string]any{"NSExtensionPointIdentifier": puntoWidgets}
	escribirPlist(t, ruta, info)
	_, err = p.verificar("", "", false)
	conError(t, err, "tipo de extensión")
}

// El Info.plist que deja Xcode es binario; también se lee.
func TestProductoConInfoPlistBinario(t *testing.T) {
	p := nuevoProducto(t)
	// bplist00 de {"CFBundleIdentifier": "eu.sytue.widgetbridge", "CFBundleExecutable": "main"},
	// escrito con plistlib.dumps(fmt=FMT_BINARY).
	binario := []byte("bplist00\xd2\x01\x02\x03\x04_\x10\x12CFBundleIdentifier_\x10\x12CFBundleExecutable_\x10\x15eu.sytue.widgetbridgeTmain\x08\r\"7O\x00\x00\x00\x00\x00\x00\x01\x01\x00\x00\x00\x00\x00\x00\x00\x05\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00T")
	if err := os.WriteFile(filepath.Join(p.dir, "SytueWidgetBridge.framework", "Info.plist"), binario, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := p.verificar("", "", true)
	sinError(t, err)
}

// machOPrueba es un Mach-O de 64 bits para las pruebas: fino con una arquitectura,
// universal con varias. Cada rodaja lleva LC_BUILD_VERSION con el mínimo, una
// LC_LOAD_DYLIB por biblioteca, una LC_RPATH por ruta y, si hay símbolos, LC_SYMTAB
// (los que empiezan por «U:» van sin definir).
type machOPrueba struct {
	tipo                          macho.Type
	minimo                        string
	arquitecturas                 []string
	bibliotecas, rpaths, simbolos []string
}

func escribirMachO(t *testing.T, ruta string, tipo macho.Type, minimo string, arquitecturas ...string) {
	t.Helper()
	machOPrueba{tipo: tipo, minimo: minimo, arquitecturas: arquitecturas}.escribir(t, ruta, nil)
}

// escribir deja el Mach-O en `ruta`, con `cola` detrás (bytes que no son de ninguna
// orden, como las cadenas del ejecutable).
func (m machOPrueba) escribir(t *testing.T, ruta string, cola []byte) {
	t.Helper()
	crudo := m.bytes()
	crudo = append(crudo, cola...)
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, crudo, 0o600); err != nil {
		t.Fatal(err)
	}
}

func (m machOPrueba) bytes() []byte {
	cpus := map[string][2]uint32{
		"arm64": {uint32(macho.CpuArm64), 0}, "arm64e": {uint32(macho.CpuArm64), 2},
		"x86_64": {uint32(macho.CpuAmd64), 3}, "x86_64h": {uint32(macho.CpuAmd64), 8},
	}
	if len(m.arquitecturas) == 1 {
		return m.rodaja(cpus[m.arquitecturas[0]])
	}
	// fat_header y fat_arch van en big endian; cada rodaja, alineada a 4096.
	be := binary.BigEndian
	cab := be.AppendUint32(nil, macho.MagicFat)
	cab = be.AppendUint32(cab, uint32(len(m.arquitecturas)))
	var cuerpo []byte
	for _, a := range m.arquitecturas {
		rodaja := m.rodaja(cpus[a])
		desplazamiento := 4096 * (1 + (len(cuerpo)+4095)/4096)
		cuerpo = append(cuerpo, make([]byte, desplazamiento-4096-len(cuerpo))...)
		for _, x := range []uint32{cpus[a][0], cpus[a][1], uint32(desplazamiento), uint32(len(rodaja)), 12} {
			cab = be.AppendUint32(cab, x)
		}
		cuerpo = append(cuerpo, rodaja...)
	}
	return append(append(cab, make([]byte, 4096-len(cab))...), cuerpo...)
}

func (m machOPrueba) rodaja(cpu [2]uint32) []byte {
	le := binary.LittleEndian
	v := version(m.minimo)
	minos := uint32(v[0])<<16 | uint32(v[1])<<8
	if len(v) > 2 {
		minos |= uint32(v[2])
	}
	conCadena := func(orden, cabecera uint32, cadena string, resto ...uint32) []byte {
		tam := (int(cabecera) + len(cadena) + 1 + 7) &^ 7
		b := le.AppendUint32(nil, orden)
		b = le.AppendUint32(b, uint32(tam))
		b = le.AppendUint32(b, cabecera)
		for _, x := range resto {
			b = le.AppendUint32(b, x)
		}
		b = append(b, cadena...)
		return append(b, make([]byte, tam-len(b))...)
	}
	// LC_BUILD_VERSION: cmd, cmdsize, platform (iOS), minos, sdk, ntools.
	var ordenes []byte
	for _, x := range []uint32{0x32, 24, 2, minos, 27 << 16, 0} {
		ordenes = le.AppendUint32(ordenes, x)
	}
	n := uint32(1)
	for _, b := range m.bibliotecas { // LC_LOAD_DYLIB: nombre, timestamp, versiones
		ordenes = append(ordenes, conCadena(0xc, 24, b, 2, 0x10000, 0x10000)...)
		n++
	}
	for _, r := range m.rpaths { // LC_RPATH
		ordenes = append(ordenes, conCadena(0x8000001c, 12, r)...)
		n++
	}
	var tabla, cadenas []byte
	if len(m.simbolos) > 0 {
		cadenas = []byte{0}
		for _, s := range m.simbolos {
			tipo, seccion := byte(0x0f), byte(1) // N_SECT|N_EXT
			if nombre, ok := strings.CutPrefix(s, "U:"); ok {
				s, tipo, seccion = nombre, 0x01, 0 // N_UNDF|N_EXT
			}
			tabla = le.AppendUint32(tabla, uint32(len(cadenas)))
			tabla = append(tabla, tipo, seccion, 0, 0)
			tabla = le.AppendUint64(tabla, 0)
			cadenas = append(append(cadenas, s...), 0)
		}
		n++
	}
	tamOrdenes := len(ordenes)
	if len(m.simbolos) > 0 {
		tamOrdenes += 24
	}
	var b []byte
	for _, x := range []uint32{macho.Magic64, cpu[0], cpu[1], uint32(m.tipo), n, uint32(tamOrdenes), 0, 0} {
		b = le.AppendUint32(b, x)
	}
	b = append(b, ordenes...)
	if len(m.simbolos) > 0 { // LC_SYMTAB: symoff, nsyms, stroff, strsize
		simbolos := uint32(32 + tamOrdenes)
		for _, x := range []uint32{0x2, 24, simbolos, uint32(len(m.simbolos)), simbolos + uint32(len(tabla)), uint32(len(cadenas))} {
			b = le.AppendUint32(b, x)
		}
		b = append(append(b, tabla...), cadenas...)
	}
	return b
}

// Lo que antes daban lipo, otool y vtool sale igual del propio fichero: las
// arquitecturas en su orden, el tipo y el mínimo, con el parche solo si lo hay.
func TestLeeMachOFinoYUniversal(t *testing.T) {
	dir := t.TempDir()
	universal := filepath.Join(dir, "universal")
	escribirMachO(t, universal, macho.TypeExec, "13.0.1", "x86_64", "arm64")
	rodajas, err := leerMachO(universal)
	if err != nil {
		t.Fatal(err)
	}
	if len(rodajas) != 2 || rodajas[0].arquitectura != "x86_64" || rodajas[1].arquitectura != "arm64" ||
		rodajas[0].tipo != macho.TypeExec || reprMinimos(append(rodajas[0].minimos, rodajas[1].minimos...)) != "[(13, 0, 1), (13, 0, 1)]" {
		t.Fatalf("universal %+v", rodajas)
	}
	fino := filepath.Join(dir, "fino")
	escribirMachO(t, fino, macho.TypeDylib, "15.0", "arm64e")
	rodajas, err = leerMachO(fino)
	if err != nil {
		t.Fatal(err)
	}
	if len(rodajas) != 1 || rodajas[0].arquitectura != "arm64e" || rodajas[0].tipo != macho.TypeDylib || reprMinimos(rodajas[0].minimos) != "[(15, 0)]" {
		t.Fatalf("fino %+v", rodajas)
	}
	completo := filepath.Join(dir, "completo")
	machOPrueba{
		tipo: macho.TypeDylib, minimo: "13.0", arquitecturas: []string{"arm64", "x86_64"},
		bibliotecas: []string{"@rpath/Uno.framework/Uno", "/usr/lib/libSystem.B.dylib"}, rpaths: []string{"@executable_path/../Frameworks"},
		simbolos: []string{"_definido", "U:_ajeno", "_otro"},
	}.escribir(t, completo, nil)
	rodajas, err = leerMachO(completo)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rodajas {
		if !slices.Equal(r.bibliotecas, []string{"@rpath/Uno.framework/Uno", "/usr/lib/libSystem.B.dylib"}) ||
			!slices.Equal(r.rpaths, []string{"@executable_path/../Frameworks"}) || !slices.Equal(r.globales, []string{"_definido", "_otro"}) {
			t.Fatalf("completo %+v", r)
		}
	}
	texto := filepath.Join(dir, "texto")
	if err := os.WriteFile(texto, []byte("no es un Mach-O"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := leerMachO(texto); err == nil {
		t.Fatal("leyó como Mach-O un fichero de texto")
	}
}
