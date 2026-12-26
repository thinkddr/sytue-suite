// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/plist"
)

// Las salidas esperadas de estas pruebas son las que daban los trozos de Python que
// sustituye cada orden (Python 3.13, plistlib) con las mismas entradas.

type resultado struct {
	codigo          int
	salida, errores string
}

func correrCon(t *testing.T, ajustar func(*entorno), entrada string, args ...string) resultado {
	t.Helper()
	var salida, errores bytes.Buffer
	e := &entorno{
		entrada: strings.NewReader(entrada), salida: &salida, errores: &errores,
		ahora:      func() time.Time { return time.Date(2026, 6, 1, 12, 0, 0, 0, time.Local) },
		variable:   func(string) string { return "" },
		plistBuddy: "/no/existe/PlistBuddy",
	}
	if ajustar != nil {
		ajustar(e)
	}
	codigo := correr(e, args)
	return resultado{codigo, salida.String(), errores.String()}
}

func correrPrueba(t *testing.T, args ...string) resultado {
	t.Helper()
	return correrCon(t, nil, "", args...)
}

func escribir(t *testing.T, ruta string, datos []byte) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

func xml(t *testing.T, v any) []byte {
	t.Helper()
	datos, err := plist.Escribir(v)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func binario(t *testing.T, v any) []byte {
	t.Helper()
	datos, err := plist.EscribirBinario(v)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func comprobar(t *testing.T, got, quiero resultado) {
	t.Helper()
	if got != quiero {
		t.Errorf("resultado:\n got %#v\nquiero %#v", got, quiero)
	}
}

func TestUso(t *testing.T) {
	r := correrPrueba(t)
	if r.codigo != 2 || !strings.Contains(r.errores, "cifrado-xcode <raíz del repositorio>") {
		t.Errorf("sin orden: %#v", r)
	}
	comprobar(t, correrPrueba(t, "valor", "a"), resultado{2, "", "uso: apple-guion valor <plist> <clave>\n"})
	if r := correrPrueba(t, "otra"); r.codigo != 2 {
		t.Errorf("orden desconocida: %#v", r)
	}
}

func TestDerechosBase(t *testing.T) {
	dir := t.TempDir()
	perfil := map[string]any{
		"Entitlements":   map[string]any{"application-identifier": "TEAM.eu.sytue.one", "beta-reports-active": true, "x": int64(1)},
		"TeamIdentifier": []any{"TEAM"},
	}
	for _, formato := range []func(*testing.T, any) []byte{xml, binario} {
		ruta := escribir(t, filepath.Join(dir, "perfil.plist"), formato(t, perfil))
		destino := filepath.Join(dir, "derechos.plist")
		comprobar(t, correrPrueba(t, "derechos-base", ruta, destino, "eu.sytue.one"), resultado{})
		if got := leer(t, destino); got != plist.Cabecera+`<plist version="1.0">
<dict>
	<key>application-identifier</key>
	<string>TEAM.eu.sytue.one</string>
	<key>beta-reports-active</key>
	<true/>
	<key>com.apple.developer.team-identifier</key>
	<string>TEAM</string>
	<key>get-task-allow</key>
	<false/>
</dict>
</plist>
` {
			t.Errorf("derechos:\n%s", got)
		}
		comprobar(t, correrPrueba(t, "derechos-base", ruta, destino, "eu.sytue.otra"),
			resultado{1, "", "::error::el perfil embebido no corresponde al App ID eu.sytue.otra\n"})
	}
	// Sin TeamIdentifier ni application-identifier: el equipo de los derechos y el App
	// ID que se espera; beta-reports-active solo si es True (no un 1).
	ruta := escribir(t, filepath.Join(dir, "p2.plist"), xml(t, map[string]any{
		"Entitlements": map[string]any{"com.apple.developer.team-identifier": "T2", "beta-reports-active": int64(1)},
	}))
	destino := filepath.Join(dir, "d2.plist")
	comprobar(t, correrPrueba(t, "derechos-base", ruta, destino, "a.b"), resultado{})
	if got, err := plist.Dict([]byte(leer(t, destino))); err != nil || len(got) != 3 || got["application-identifier"] != "T2.a.b" {
		t.Errorf("sin TeamIdentifier: %#v %v", got, err)
	}
	vacio := escribir(t, filepath.Join(dir, "p3.plist"), xml(t, map[string]any{}))
	comprobar(t, correrPrueba(t, "derechos-base", vacio, destino, "a.b"),
		resultado{1, "", "::error::el perfil embebido no corresponde al App ID a.b\n"})
}

func TestFusionarYDominiosAsociados(t *testing.T) {
	dir := t.TempDir()
	destino := escribir(t, filepath.Join(dir, "d.plist"), xml(t, map[string]any{"z": int64(1), "k": true, "com.apple.developer.associated-domains": []any{"x"}}))
	adicionales := escribir(t, filepath.Join(dir, "a.plist"), binario(t, map[string]any{
		"k": false, "dt": time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "d": []byte{0, 1},
	}))
	comprobar(t, correrPrueba(t, "fusionar-derechos", destino, adicionales), resultado{})
	perfil := escribir(t, filepath.Join(dir, "p.plist"), xml(t, map[string]any{
		"Entitlements": map[string]any{"com.apple.developer.associated-domains": "*"},
	}))
	comprobar(t, correrPrueba(t, "dominios-asociados", perfil, destino, "eu.x", "sytue.eu"), resultado{})
	if got := leer(t, destino); got != plist.Cabecera+`<plist version="1.0">
<dict>
	<key>com.apple.developer.associated-domains</key>
	<array>
		<string>applinks:sytue.eu</string>
	</array>
	<key>d</key>
	<data>
	AAE=
	</data>
	<key>dt</key>
	<date>2026-01-02T03:04:05Z</date>
	<key>k</key>
	<false/>
	<key>z</key>
	<integer>1</integer>
</dict>
</plist>
` {
		t.Errorf("derechos:\n%s", got)
	}
	sin := escribir(t, filepath.Join(dir, "sin.plist"), xml(t, map[string]any{"Entitlements": map[string]any{}}))
	comprobar(t, correrPrueba(t, "dominios-asociados", sin, destino, "eu.x", "sytue.eu"), resultado{
		1, "",
		"::error::el perfil de eu.x no tiene la capacidad Associated Domains: actívala en Apple Developer y regenera el perfil.\n",
	})
}

func TestPermisos(t *testing.T) {
	dir := t.TempDir()
	app := filepath.Join(dir, "A.app")
	escribir(t, filepath.Join(app, "Info.plist"), []byte("x"))
	f := escribir(t, filepath.Join(app, "Contents", "f"), []byte("y"))
	if err := os.Symlink("/no/existe", filepath.Join(app, "roto")); err != nil {
		t.Fatal(err)
	}
	comprobar(t, correrPrueba(t, "permisos", app), resultado{})
	if err := os.Chmod(f, 0o640); err != nil {
		t.Fatal(err)
	}
	comprobar(t, correrPrueba(t, "permisos", app), resultado{1, "", "::error::Apple necesita lectura pública: Contents/f\n"})
	if err := os.Chmod(app, 0o750); err != nil {
		t.Fatal(err)
	}
	comprobar(t, correrPrueba(t, "permisos", app), resultado{1, "", "::error::Apple necesita lectura pública: .\n"})
	enlace := filepath.Join(dir, "B.app")
	if err := os.Symlink(app, enlace); err != nil {
		t.Fatal(err)
	}
	for _, ruta := range []string{enlace, filepath.Join(app, "Info.plist"), filepath.Join(dir, "no")} {
		comprobar(t, correrPrueba(t, "permisos", ruta), resultado{1, "", "::error::no existe un bundle Apple que comprobar\n"})
	}
}

// El Info.plist de un artefacto, con las claves en un orden que no es el alfabético.
var infoDesordenado = ordenado(
	"Z", "z", claveCodigo, "viejo", "A", []any{int64(1), ordenado("q", int64(2), "b", int64(1))},
	claveUso, true, "M", int64(1),
)

// ordenado es un dict con sus claves en el orden dado: clave, valor, clave, valor.
func ordenado(pares ...any) plist.Ordenado {
	var d plist.Ordenado
	for i := 0; i < len(pares); i += 2 {
		d = d.Poner(pares[i].(string), pares[i+1])
	}
	return d
}

// Lo que dejaba copiar_cifrado_apple en un Info.plist binario: el mismo orden, con
// el par al final.
const cifradoBinarioDePython = "62706c6973743030d501020304050607080d0e515a5141514d5f101d495453417070557365734e6f6e4578656d707445" +
	"6e6372797074696f6e5f1021495453456e6372797074696f6e4578706f7274436f6d706c69616e6365436f6465517aa2" +
	"08091001d20a0b0c0851715162100209556162632d310813151719395d5f6264696b6d6f700000000000000101000000" +
	"000000000f00000000000000000000000000000076"

func TestCifrado(t *testing.T) {
	dir := t.TempDir()
	canonico := escribir(t, filepath.Join(dir, "can.plist"), xml(t, map[string]any{claveUso: true, claveCodigo: "abc-1"}))
	info := escribir(t, filepath.Join(dir, "Info.plist"), xml(t, infoDesordenado))
	comprobar(t, correrPrueba(t, "cifrado", canonico, info), resultado{})
	if got := leer(t, info); got != plist.Cabecera+`<plist version="1.0">
<dict>
	<key>Z</key>
	<string>z</string>
	<key>A</key>
	<array>
		<integer>1</integer>
		<dict>
			<key>q</key>
			<integer>2</integer>
			<key>b</key>
			<integer>1</integer>
		</dict>
	</array>
	<key>M</key>
	<integer>1</integer>
	<key>ITSAppUsesNonExemptEncryption</key>
	<true/>
	<key>ITSEncryptionExportComplianceCode</key>
	<string>abc-1</string>
</dict>
</plist>
` {
		t.Errorf("Info.plist XML:\n%s", got)
	}
	escribir(t, info, binario(t, infoDesordenado))
	comprobar(t, correrPrueba(t, "cifrado", canonico, info), resultado{})
	if got := hex.EncodeToString([]byte(leer(t, info))); got != cifradoBinarioDePython {
		t.Errorf("Info.plist binario:\n%s", got)
	}
	// Exento: FALSE y sin código, que se quita del destino.
	escribir(t, canonico, xml(t, map[string]any{claveUso: false}))
	comprobar(t, correrPrueba(t, "cifrado", canonico, info), resultado{})
	if got, _ := plist.DictOrdenado([]byte(leer(t, info))); len(got) != 4 || got[3].Clave != claveUso || got[3].Valor != false {
		t.Errorf("exento: %#v", got)
	}
	for _, malo := range []map[string]any{
		{claveUso: true, claveCodigo: " abc"},
		{claveUso: true, claveCodigo: "[]"},
		{claveUso: true, claveCodigo: "a\tb"},
		{claveUso: true},
		{claveUso: false, claveCodigo: "x"},
		{claveUso: int64(0)},
		{},
	} {
		escribir(t, canonico, xml(t, malo))
		comprobar(t, correrPrueba(t, "cifrado", canonico, info),
			resultado{1, "", "error: el plist canónico debe declarar FALSE sin código o TRUE con código aprobado\n"})
	}
}

func TestCifradoXcode(t *testing.T) {
	exento := ordenado("Z", int64(1), claveUso, false, "A", "a")
	documentado := ordenado(claveCodigo, "c1", "Z", int64(1), claveUso, true)
	preparar := func(ios, macos plist.Ordenado) string {
		raiz := t.TempDir()
		escribir(t, filepath.Join(raiz, "apps", "fyne", "xcode", "Info-ios.plist"), xml(t, ios))
		escribir(t, filepath.Join(raiz, "apps", "fyne", "xcode", "Info-macos.plist"), xml(t, macos))
		return raiz
	}
	con := func(codigo string) func(*entorno) {
		return func(e *entorno) {
			e.variable = func(n string) string {
				if n == "SYTUE_APP_ENCRYPTION_EXPORT_CODE" {
					return codigo
				}
				return ""
			}
		}
	}
	raiz := preparar(exento, documentado)
	comprobar(t, correrCon(t, nil, "", "cifrado-xcode", raiz), resultado{0, "Cifrado: metadatos de exportación validados\n", ""})
	if got := leer(t, filepath.Join(raiz, "apps", "fyne", "xcode", "Info-ios.plist")); got != string(xml(t, exento)) {
		t.Errorf("sin código se reescribió:\n%s", got)
	}
	comprobar(t, correrCon(t, con("c2"), "", "cifrado-xcode", raiz), resultado{0, "Cifrado: código aportado por el workflow\n", ""})
	if got := leer(t, filepath.Join(raiz, "apps", "fyne", "xcode", "Info-ios.plist")); got != plist.Cabecera+`<plist version="1.0">
<dict>
	<key>Z</key>
	<integer>1</integer>
	<key>ITSAppUsesNonExemptEncryption</key>
	<true/>
	<key>A</key>
	<string>a</string>
	<key>ITSEncryptionExportComplianceCode</key>
	<string>c2</string>
</dict>
</plist>
` {
		t.Errorf("Info-ios.plist:\n%s", got)
	}
	if got := leer(t, filepath.Join(raiz, "apps", "fyne", "xcode", "Info-macos.plist")); !strings.Contains(got, "<string>c2</string>") {
		t.Errorf("Info-macos.plist:\n%s", got)
	}
	comprobar(t, correrCon(t, con(" c"), "", "cifrado-xcode", raiz), resultado{
		1, "",
		"error: SYTUE_APP_ENCRYPTION_EXPORT_CODE no contiene un código; se omite o se aporta el aprobado por Apple\n",
	})
	// Uno mal y nada se escribe, tampoco el que estaba bien.
	raiz = preparar(exento, ordenado(claveUso, true))
	comprobar(t, correrCon(t, con("c"), "", "cifrado-xcode", raiz), resultado{
		1, "",
		"error: apps/fyne/xcode/Info-macos.plist requiere FALSE sin código o el par TRUE + código no vacío; no se sube a Apple\n",
	})
	if got := leer(t, filepath.Join(raiz, "apps", "fyne", "xcode", "Info-ios.plist")); got != string(xml(t, exento)) {
		t.Errorf("se escribió antes de validar los dos:\n%s", got)
	}
}

const vtool = `Load command 9
      cmd LC_BUILD_VERSION
  cmdsize 32
 platform 2
    minos 16.4
      sdk 18.0
Load command 10
      cmd LC_SOURCE_VERSION
`

const vtoolDos = vtool + `Load command 11
      cmd LC_VERSION_MIN_IPHONEOS
  cmdsize 16
  version 13.0
      sdk 14.0
`

const otool = `Mach header
      magic  cputype cpusubtype  caps    filetype ncmds sizeofcmds      flags
MH_MAGIC_64    ARM64        ALL  0x00     EXECUTE    20       2024   NOUNDEFS
`

func TestMinimoIOS(t *testing.T) {
	const (
		ilegible = "::error::no se pudo leer el mínimo del Mach-O de iOS\n"
		noExec   = "::error::el Mach-O de iOS no es un ejecutable MH_EXECUTE\n"
	)
	for _, c := range []struct {
		nombre string
		args   []string
		quiero resultado
	}{
		{"exacto", []string{"16.4", vtool, otool, "exacto"}, resultado{}},
		{"por defecto exacto", []string{"16.4.0", vtool, otool}, resultado{}},
		{"otro mínimo", []string{"16.0", vtool, otool, "exacto"}, resultado{1, "", "::error::el Mach-O de iOS no declara el mínimo canónico 16.0\n"}},
		{"dos órdenes", []string{"16.4", vtoolDos, otool, "exacto"}, resultado{1, "", "::error::el Mach-O de iOS no declara el mínimo canónico 16.4\n"}},
		{"hasta", []string{"16.4", vtoolDos, otool, "hasta"}, resultado{}},
		{"hasta, por encima", []string{"15", vtoolDos, otool, "hasta"}, resultado{1, "", "::error::el Mach-O de iOS declara un mínimo fuera de 13.0..15: 16.4, 13.0\n"}},
		{"hasta, por debajo", []string{"17", strings.Replace(vtool, "16.4", "12.9", 1), otool, "hasta"}, resultado{1, "", "::error::el Mach-O de iOS declara un mínimo fuera de 13.0..17: 12.9\n"}},
		{"hasta, sin nada", []string{"17", "", otool, "hasta"}, resultado{1, "", "::error::el Mach-O de iOS declara un mínimo fuera de 13.0..17: \n"}},
		{"sin órdenes", []string{"16.4", "", otool, "exacto"}, resultado{1, "", "::error::el Mach-O de iOS no declara el mínimo canónico 16.4\n"}},
		{"sin minos", []string{"16.4", strings.Replace(vtool, "minos 16.4", "minos", 1), otool, "exacto"}, resultado{1, "", ilegible}},
		{"minos de otra orden", []string{"16.4", "      cmd LC_BUILD_VERSION\nLoad command 2\n    minos 16.4\n", otool, "exacto"}, resultado{1, "", ilegible}},
		{"dylib", []string{"16.4", vtool, strings.Replace(otool, "EXECUTE", "DYLIB", 1), "exacto"}, resultado{1, "", noExec}},
		{"sin filetype", []string{"16.4", vtool, "nada\n", "exacto"}, resultado{1, "", noExec}},
		{"fila corta", []string{"16.4", vtool, "filetype x\n\n", "exacto"}, resultado{1, "", noExec}},
		{"filetype en la última línea", []string{"16.4", vtool, "filetype\n", "exacto"}, resultado{1, "", noExec}},
		{"CRLF", []string{"16.4", vtool, strings.ReplaceAll(otool, "\n", "\r\n"), "exacto"}, resultado{}},
		// `cmd …[ \t]*\n` no casa con \r\n: no ve ninguna orden.
		{"CRLF en vtool", []string{"16.4", strings.ReplaceAll(vtool, "\n", "\r\n"), otool, "exacto"}, resultado{1, "", "::error::el Mach-O de iOS no declara el mínimo canónico 16.4\n"}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			comprobar(t, correrPrueba(t, append([]string{"minimo-ios"}, c.args...)...), c.quiero)
		})
	}
}

func TestValor(t *testing.T) {
	ruta := escribir(t, filepath.Join(t.TempDir(), "Info.plist"), binario(t, map[string]any{
		"CFBundleExecutable": "Sytue", "n": int64(3), "b": true, "f": 1.0,
	}))
	for clave, quiero := range map[string]string{"CFBundleExecutable": "Sytue", "n": "3", "b": "True", "f": "1.0"} {
		comprobar(t, correrPrueba(t, "valor", ruta, clave), resultado{0, quiero + "\n", ""})
	}
	if r := correrPrueba(t, "valor", ruta, "falta"); r.codigo != 1 || r.salida != "" {
		t.Errorf("clave que falta: %#v", r)
	}
}

func TestCadenasInfo(t *testing.T) {
	dir := t.TempDir()
	locales := filepath.Join(dir, "locales")
	escribir(t, filepath.Join(locales, "en.json"), []byte(`{"camara": "Use the \"camera\" \\ now", "micro": "Mic"}`))
	escribir(t, filepath.Join(locales, "es.json"), []byte(`{"camara": "Cámara", "micro": "Micró"}`))
	escribir(t, filepath.Join(locales, "pt.json"), []byte(`{"camara": "Câmara", "micro": "Mic pt"}`))
	escribir(t, filepath.Join(locales, "LEEME.md"), []byte("nada"))
	registro := filepath.Join(dir, "registro")
	// Un PlistBuddy que apunta cada llamada; Delete falla, como con una clave que no está.
	buddy := escribir(t, filepath.Join(dir, "PlistBuddy"), []byte(`#!/bin/sh
printf '%s|' "$@" >>"`+registro+`"; echo >>"`+registro+`"
case "$2" in Delete*) echo "Delete: Entry Does Not Exist" >&2; exit 1;; esac
echo añadido
`))
	if err := os.Chmod(buddy, 0o755); err != nil {
		t.Fatal(err)
	}
	recursos := filepath.Join(dir, "recursos")
	usar := func(e *entorno) { e.plistBuddy = buddy }
	comprobar(t, correrCon(t, usar, "", "cadenas-info", locales, "Info.plist", recursos,
		"NSCameraUsageDescription=camara", "NSMicrophoneUsageDescription=micro"), resultado{0, "añadido\nañadido\n", ""})
	if got := leer(t, registro); got != `-c|Delete :NSCameraUsageDescription|Info.plist|
-c|Add :NSCameraUsageDescription string Use the "camera" \ now|Info.plist|
-c|Delete :NSMicrophoneUsageDescription|Info.plist|
-c|Add :NSMicrophoneUsageDescription string Mic|Info.plist|
` {
		t.Errorf("PlistBuddy:\n%s", got)
	}
	for carpeta, quiero := range map[string]string{
		"en":    "\"NSCameraUsageDescription\" = \"Use the \\\"camera\\\" \\\\ now\";\n\"NSMicrophoneUsageDescription\" = \"Mic\";\n",
		"es":    "\"NSCameraUsageDescription\" = \"Cámara\";\n\"NSMicrophoneUsageDescription\" = \"Micró\";\n",
		"pt":    "\"NSCameraUsageDescription\" = \"Câmara\";\n\"NSMicrophoneUsageDescription\" = \"Mic pt\";\n",
		"pt-PT": "\"NSCameraUsageDescription\" = \"Câmara\";\n\"NSMicrophoneUsageDescription\" = \"Mic pt\";\n",
	} {
		if got := leer(t, filepath.Join(recursos, carpeta+".lproj", "InfoPlist.strings")); got != quiero {
			t.Errorf("%s.lproj:\n%s", carpeta, got)
		}
	}
	// Una clave que el catálogo no tiene: falla, como el KeyError.
	if r := correrCon(t, usar, "", "cadenas-info", locales, "Info.plist", recursos, "X=falta"); r.codigo != 1 {
		t.Errorf("clave que falta: %#v", r)
	}
	// Sin PlistBuddy no se puede seguir.
	if r := correrPrueba(t, "cadenas-info", locales, "Info.plist", recursos, "X=camara"); r.codigo != 1 {
		t.Errorf("sin PlistBuddy: %#v", r)
	}
}

// La clave de cada nombre es el inglés (así lo busca macOS), y es lo que se imprime para el
// Info.plist. VISTO EN ROJO con la clave del catálogo en su lugar: el menú salía en inglés.
func TestCadenasServicios(t *testing.T) {
	dir := t.TempDir()
	locales, recursos := filepath.Join(dir, "locales"), filepath.Join(dir, "recursos")
	escribir(t, filepath.Join(locales, "en.json"), []byte(`{"nota": "New \"note\"", "subir": "Upload"}`))
	escribir(t, filepath.Join(locales, "pt.json"), []byte(`{"nota": "Nova nota", "subir": "Enviar"}`))
	comprobar(t, correrPrueba(t, "cadenas-servicios", locales, recursos, "nota", "subir"), resultado{0, "New \"note\"\nUpload\n", ""})
	for carpeta, quiero := range map[string]string{
		"en":    `"New \"note\"" = "New \"note\"";` + "\n" + `"Upload" = "Upload";` + "\n",
		"pt-PT": `"New \"note\"" = "Nova nota";` + "\n" + `"Upload" = "Enviar";` + "\n",
	} {
		if got := leer(t, filepath.Join(recursos, carpeta+".lproj", "ServicesMenu.strings")); got != quiero {
			t.Errorf("%s.lproj:\n%s", carpeta, got)
		}
	}
	if r := correrPrueba(t, "cadenas-servicios", locales, recursos, "falta"); r.codigo != 1 {
		t.Errorf("clave que falta: %#v", r)
	}
}

func TestPerfilCandidato(t *testing.T) {
	perfil := func(cambios map[string]any) string {
		p := map[string]any{
			"Entitlements":   map[string]any{"application-identifier": "TEAM.eu.sytue.one"},
			"Platform":       []any{"iOS"},
			"ExpirationDate": time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
			"CreationDate":   time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC),
			"Name":           "Perfil ñ",
		}
		for k, v := range cambios {
			p[k] = v
		}
		return string(xml(t, p))
	}
	const linea = "2026-05-06T07:08:09\tPerfil ñ\t/r/x.mobileprovision\n"
	for _, c := range []struct {
		nombre  string
		cambios map[string]any
		args    []string
		quiero  string
	}{
		{"iOS", nil, []string{"eu.sytue.one", "/r/x.mobileprovision", ""}, linea},
		{"IOS", map[string]any{"Platform": []any{"IOS"}}, []string{"eu.sytue.one", "/r/x.mobileprovision", ""}, linea},
		{"otro App ID", nil, []string{"eu.sytue.dos", "/r/x.mobileprovision", ""}, ""},
		{"Mac App Store", map[string]any{"Platform": []any{"OSX"}}, []string{"eu.sytue.one", "/r/x.mobileprovision", "mac"}, linea},
		{"iOS no es de Mac", nil, []string{"eu.sytue.one", "/r/x.mobileprovision", "mac"}, ""},
		{"Developer ID", map[string]any{"Platform": []any{"OSX"}, "ProvisionsAllDevices": true}, []string{"eu.sytue.one", "/r/x.mobileprovision", "developerid"}, linea},
		{"Developer ID sin todos los dispositivos", map[string]any{"Platform": []any{"OSX"}}, []string{"eu.sytue.one", "/r/x.mobileprovision", "developerid"}, ""},
		{"caducado", map[string]any{"ExpirationDate": time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}, []string{"eu.sytue.one", "/r/x.mobileprovision", ""}, ""},
		{"de desarrollo", map[string]any{"ProvisionedDevices": []any{"a"}}, []string{"eu.sytue.one", "/r/x.mobileprovision", ""}, ""},
		{"con depuración", map[string]any{"Entitlements": map[string]any{"application-identifier": "T.eu.sytue.one", "get-task-allow": true}}, []string{"eu.sytue.one", "/r/x.mobileprovision", ""}, ""},
		{"com.apple.application-identifier", map[string]any{"Platform": []any{"OSX"}, "Entitlements": map[string]any{"com.apple.application-identifier": "T.eu.sytue.one"}}, []string{"eu.sytue.one", "/r/x.mobileprovision", "mac"}, linea},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			comprobar(t, correrCon(t, nil, perfil(c.cambios), append([]string{"perfil-candidato"}, c.args...)...), resultado{0, c.quiero, ""})
		})
	}
	comprobar(t, correrCon(t, nil, "no es un plist", "perfil-candidato", "a", "b", ""), resultado{})
}

// La caducidad se comparaba con la hora local como si fuera UTC: ahoraIngenuo da esa
// hora de pared, en UTC y en microsegundos.
func TestAhoraIngenuo(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 123456789, time.FixedZone("UTC+5", 5*3600))
	l := t0.Local()
	quiero := time.Date(l.Year(), l.Month(), l.Day(), l.Hour(), l.Minute(), l.Second(), 123456000, time.UTC)
	if got := ahoraIngenuo(t0); !got.Equal(quiero) || got.Location() != time.UTC {
		t.Errorf("ahoraIngenuo = %v, quiero %v", got, quiero)
	}
}

func TestPublicarAcotado(t *testing.T) {
	sh := func(guion string) []string { return []string{"/bin/sh", "-c", guion, "paquete.ipa"} }
	publicar := func(limite string, orden []string) resultado {
		return correrPrueba(t, append([]string{"publicar-acotado", limite}, orden...)...)
	}
	comprobar(t, publicar("5", sh("echo hola; echo mal >&2")), resultado{0, "", "hola\nmal\n"})
	comprobar(t, publicar("5", sh("echo x; exit 7")), resultado{7, "", "x\n"})
	comprobar(t, publicar("5", sh("echo ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE; exit 1")), resultado{3, "", "ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE\n"})
	comprobar(t, publicar("5", sh("echo ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE")), resultado{0, "", "ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE\n"})
	comprobar(t, publicar("5", sh("kill -TERM $$")), resultado{241, "", ""})
	comprobar(t, publicar("5", sh(`printf 'a\r\nb\rc\n'`)), resultado{0, "", "a\nb\nc\n"})
	comprobar(t, publicar(" 1e400 ", sh("echo si")), resultado{0, "", "si\n"})
	comprobar(t, publicar("0", sh("echo no")), resultado{2, "", ""})
	comprobar(t, publicar("-1", sh("echo no")), resultado{2, "", ""})
	if r := publicar("x", sh("echo no")); r.codigo != 1 || r.salida != "" {
		t.Errorf("límite que no es un número: %#v", r)
	}
	// El hijo de la orden también muere: si quedara vivo, sujetaría el temporal y
	// la prueba tardaría lo que su sleep.
	inicio := time.Now()
	comprobar(t, publicar("0.3", sh("echo empieza; sleep 30 & wait")), resultado{
		124, "",
		"empieza\n::warning::tiempo agotado (0.3s) subiendo paquete.ipa (intento 1/2)\n" +
			"empieza\n::warning::tiempo agotado (0.3s) subiendo paquete.ipa (intento 2/2)\n",
	})
	if d := time.Since(inicio); d > 10*time.Second {
		t.Errorf("el tiempo agotado tardó %v", d)
	}
	for f, quiero := range map[float64]string{900: "900", 1.5: "1.5", 1e6: "1e+06", 1234567: "1.23457e+06", 1e-5: "1e-05", 1e21: "1e+21", 1e100: "1e+100"} {
		if got := formatoG(f); got != quiero {
			t.Errorf("formatoG(%v) = %q, quiero %q", f, got, quiero)
		}
	}
}

func TestNotariaEstado(t *testing.T) {
	for _, c := range []struct {
		entrada, id string
		quiero      resultado
	}{
		{`{"id": "ABC-def", "status": "Accepted"}`, "abc-DEF", resultado{0, "Accepted\n", ""}},
		{`{"id": "x", "status": "In Progress"}`, "x", resultado{0, "In Progress\n", ""}},
		{`{"id": "x", "status": "Invalid"}`, "x", resultado{0, "Invalid\n", ""}},
		{`{"status": "Accepted"}`, "", resultado{0, "Accepted\n", ""}},
		{`{"id": "x", "status": "Accepted"}`, "y", resultado{1, "", ""}},
		{`{"id": "x", "status": "Rejected"}`, "x", resultado{1, "", ""}},
		{`{"id": 3, "status": "Accepted"}`, "3", resultado{1, "", ""}},
		{`[1]`, "x", resultado{1, "", ""}},
		{`null`, "x", resultado{1, "", ""}},
		{`Error: no encontrado`, "x", resultado{1, "", ""}},
	} {
		comprobar(t, correrCon(t, nil, c.entrada, "notaria-estado", c.id), c.quiero)
	}
}

func TestInfoSonda(t *testing.T) {
	dir := t.TempDir()
	toml := escribir(t, filepath.Join(dir, "FyneApp.toml"), []byte("[Details]\nID = \"eu.sytue.qa\"\nName = \"x\"\n[Development]\nesquema = \"sytue-qa\"\n"))
	destino := filepath.Join(dir, "Info.plist")
	comprobar(t, correrPrueba(t, "info-sonda", toml, destino), resultado{})
	if got := leer(t, destino); got != plist.Cabecera+`<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>probe</string>
	<key>CFBundleIdentifier</key>
	<string>eu.sytue.qa</string>
	<key>CFBundleName</key>
	<string>Sytue Keychain QA</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleURLTypes</key>
	<array>
		<dict>
			<key>CFBundleURLSchemes</key>
			<array>
				<string>sytue-qa</string>
			</array>
		</dict>
	</array>
</dict>
</plist>
` {
		t.Errorf("Info.plist:\n%s", got)
	}
	// Sin esquema falla, y el Info.plist queda vacío (se abría antes de construirlo).
	escribir(t, toml, []byte("[Details]\nID = \"eu.sytue.qa\"\n"))
	if r := correrPrueba(t, "info-sonda", toml, destino); r.codigo != 1 || leer(t, destino) != "" {
		t.Errorf("sin esquema: %#v %q", r, leer(t, destino))
	}
}
