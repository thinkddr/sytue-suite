// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command android-sesion genera los pines de la sesión de Android y su manifiesto a
// partir del catálogo revisado de Play.
//
//	go run ./tools/android-sesion java <destino> [--catalog <session-signers.json>] [--edicion conectada|local]
//	go run ./tools/android-sesion queries <destino> --package <appid>
//	go run ./tools/android-sesion components <destino> --package <appid>
//
// `<destino>` es un fichero (se crea su carpeta) o `-` para la salida estándar. Se
// llama desde la raíz del repositorio (`go -C "$RAIZ" run …`): apps/fyne se busca ahí, o
// donde diga `--fyne`.
//
// Ninguna consulta en tiempo de ejecución, variable de entorno ni la clave de subida
// amplía la confianza. El broker sigue apagado hasta que se registre la validación real
// de Binder/Keystore y el catálogo se revise para encenderlo.
//
// Sytue Office, la edición local (`--edicion local`, empaquetar.sh con
// SYTUE_ARBOL=cmd-local), no tiene sesión que compartir (PLAN-EDICION-LOCAL §7.2): su
// SesionFirmas sale apagado y SIN ningún paquete de confianza, sin leer el catálogo de la
// conectada ni sus `cmd/*/FyneApp.toml` (un árbol autónomo de la edición no los lleva). Las
// clases de la sesión van igual en su dex, porque Go pregunta por JNI si está habilitada
// (`sistema.SesionAndroidHabilitada`), y dicen que no; el manifiesto no declara broker.
//
// Era apps/fyne/scripts/android-sesion.py: las mismas órdenes y opciones, el mismo Java y
// el mismo manifiesto byte a byte, y los mismos códigos de salida (1 si el catálogo no
// vale, 2 si la orden está mal escrita).
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf16"

	"git.sytue.eu/sytue/one/tools/internal/toml"
)

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// errUso es una orden mal escrita: código 2, como argparse.
type errUso struct{ error }

// ejecutar es la orden entera: lo que imprimiría y el código de salida.
func ejecutar(args []string, salida, errores io.Writer) int {
	o, err := analizar(args)
	if errors.Is(err, errAyuda) {
		fmt.Fprint(salida, uso)
		return 0
	}
	if err == nil {
		err = o.hacer(salida)
	}
	var mal errUso
	switch {
	case err == nil:
		return 0
	case errors.As(err, &mal):
		fmt.Fprintf(errores, "%sandroid-sesion: error: %v\n", uso, mal.error)
		return 2
	default:
		fmt.Fprintf(errores, "android-sesion: %v\n", err)
		return 1
	}
}

const uso = "usage: android-sesion [-h] [--package PACKAGE] [--catalog CATALOG] [--edicion {conectada,local}] [--fyne FYNE] {java,queries,components} destination\n"

var errAyuda = errors.New("ayuda")

type opciones struct {
	operacion, destino string
	paquete            *string // nil: no se dio, como el None de argparse
	catalogo           string
	edicion            string
	fyne               string
}

// analizar lee los argumentos como argparse: las opciones en cualquier sitio, con
// `--opcion valor` o `--opcion=valor`, y abreviadas si no hay duda.
func analizar(args []string) (opciones, error) {
	o := opciones{edicion: "conectada", fyne: filepath.Join("apps", "fyne")}
	var posicionales []string
	nombres := []string{"package", "catalog", "edicion", "fyne", "help"}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			posicionales = append(posicionales, args[i+1:]...)
			i = len(args)
		case a == "-h":
			return o, errAyuda
		case strings.HasPrefix(a, "--"):
			nombre, valor, conIgual := strings.Cut(a[2:], "=")
			nombre, err := opcion(nombres, nombre)
			if err != nil {
				return o, err
			}
			if nombre == "help" {
				return o, errAyuda
			}
			if !conIgual {
				if i+1 >= len(args) || (strings.HasPrefix(args[i+1], "-") && args[i+1] != "-") {
					return o, errUso{fmt.Errorf("argument --%s: expected one argument", nombre)}
				}
				i++
				valor = args[i]
			}
			if err := o.poner(nombre, valor); err != nil {
				return o, err
			}
		case strings.HasPrefix(a, "-") && a != "-":
			return o, errUso{fmt.Errorf("unrecognized arguments: %s", a)}
		default:
			posicionales = append(posicionales, a)
		}
	}
	err := o.posicionales(posicionales)
	return o, err
}

func opcion(nombres []string, nombre string) (string, error) {
	var hay []string
	for _, n := range nombres {
		if n == nombre {
			return n, nil
		}
		if nombre != "" && strings.HasPrefix(n, nombre) {
			hay = append(hay, n)
		}
	}
	if len(hay) == 1 {
		return hay[0], nil
	}
	if len(hay) > 1 {
		return "", errUso{fmt.Errorf("ambiguous option: --%s could match --%s", nombre, strings.Join(hay, ", --"))}
	}
	return "", errUso{fmt.Errorf("unrecognized arguments: --%s", nombre)}
}

func (o *opciones) poner(nombre, valor string) error {
	switch nombre {
	case "package":
		o.paquete = &valor
	case "catalog":
		o.catalogo = valor
	case "fyne":
		o.fyne = valor
	default: // edicion
		if valor != "conectada" && valor != "local" {
			return errUso{fmt.Errorf("argument --edicion: invalid choice: '%s' (choose from 'conectada', 'local')", valor)}
		}
		o.edicion = valor
	}
	return nil
}

func (o *opciones) posicionales(p []string) error {
	if len(p) > 0 && !slices.Contains([]string{"java", "queries", "components"}, p[0]) {
		return errUso{fmt.Errorf("argument operation: invalid choice: '%s' (choose from 'java', 'queries', 'components')", p[0])}
	}
	switch {
	case len(p) < 2:
		faltan := []string{"operation", "destination"}[len(p):]
		return errUso{fmt.Errorf("the following arguments are required: %s", strings.Join(faltan, ", "))}
	case len(p) > 2:
		return errUso{fmt.Errorf("unrecognized arguments: %s", strings.Join(p[2:], " "))}
	}
	o.operacion, o.destino = p[0], p[1]
	if o.catalogo == "" {
		o.catalogo = filepath.Join(o.fyne, "android", "session-signers.json")
	}
	return nil
}

func (o opciones) hacer(salida io.Writer) error {
	var resultado string
	if o.edicion == "local" {
		// Ni catálogo ni metadatos de la conectada, y nada que declarar en el manifiesto.
		if o.operacion != "java" {
			return errUso{errors.New("Sytue Office declares no session broker: only `java`")} //nolint:staticcheck // ST1005: el mensaje de android-sesion.py, tal cual.
		}
		var err error
		if resultado, err = java(false, nil, nil, "local", rutas{}); err != nil {
			return err
		}
	} else {
		r := rutasDe(o.fyne)
		habilitado, items, err := catalogo(o.catalogo, r.metadatos)
		if err != nil {
			return err
		}
		if o.operacion == "java" {
			resultado, err = java(habilitado, items, nil, "conectada", r)
		} else {
			resultado, err = manifiesto(items, o.operacion, o.paquete)
		}
		if err != nil {
			return err
		}
	}
	if o.destino == "-" {
		_, err := fmt.Fprintln(salida, resultado)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(o.destino), 0o777); err != nil { //nolint:gosec // G301: como el mkdir de Python, con la umask de quien llama.
		return err
	}
	return os.WriteFile(o.destino, []byte(resultado), 0o666) //nolint:gosec // G306: un .java generado que compila javac; los permisos, los de write_text.
}

// rutas son los ficheros de la conectada que se cruzan con el catálogo.
type rutas struct {
	metadatos         string // apps/fyne/cmd: un FyneApp.toml por app
	catalogoProductos string // apps/nucleo/storage/products.txt
}

func rutasDe(fyne string) rutas {
	return rutas{filepath.Join(fyne, "cmd"), filepath.Join(fyne, "..", "nucleo", "storage", "products.txt")}
}

var (
	reAppID   = regexp.MustCompile(`^eu\.sytue\.[a-z]+$`)
	reHuella  = regexp.MustCompile(`^[a-f0-9]{64}$`)
	reEsquema = regexp.MustCompile(`^sytue-[a-z]+$`)
	reNombre  = regexp.MustCompile(`^[a-z]+$`)
)

// leerTexto es el read_text() de Python: UTF-8 y los finales de línea a «\n».
func leerTexto(ruta string) (string, error) {
	crudo, err := os.ReadFile(ruta) //nolint:gosec // G304: ficheros del repositorio que nombra quien llama.
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(strings.ReplaceAll(string(crudo), "\r\n", "\n"), "\r", "\n"), nil
}

// fyneApp es lo que se lee de un FyneApp.toml: su ID y, si se pide, su esquema.
func fyneApp(ruta string, conEsquema bool) (id, esquema string, err error) {
	texto, err := leerTexto(ruta)
	if err != nil {
		return "", "", err
	}
	doc, err := toml.Decodificar(texto)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", ruta, err)
	}
	id, err = valorDe(doc, ruta, "Details", "ID")
	if err != nil || !conEsquema || !reAppID.MatchString(id) {
		return id, "", err
	}
	esquema, err = valorDe(doc, ruta, "Development", "esquema")
	return id, esquema, err
}

func valorDe(doc map[string]any, ruta, tabla, clave string) (string, error) {
	t, ok := doc[tabla].(map[string]any)
	if !ok {
		return "", fmt.Errorf("%s: sin [%s]", ruta, tabla)
	}
	v, ok := t[clave].(string)
	if !ok {
		return "", fmt.Errorf("%s: [%s] sin %s de texto", ruta, tabla, clave)
	}
	return v, nil
}

func fyneApps(metadatos string) ([]string, error) {
	return filepath.Glob(filepath.Join(metadatos, "*", "FyneApp.toml"))
}

// catalogo lee el catálogo revisado y lo cruza con las apps de la conectada: quince
// paquetes, de una a ocho huellas SHA-256 cada uno, sin repetir y sin ninguno ajeno.
func catalogo(ruta, metadatos string) (bool, map[string][]string, error) {
	texto, err := leerTexto(ruta)
	if err != nil {
		return false, nil, err
	}
	var datos map[string]any
	if err := json.Unmarshal([]byte(texto), &datos); err != nil {
		return false, nil, err
	}
	habilitado, esBool := datos["runtime_enabled"].(bool)
	if !protocoloUno(datos["protocol_version"]) || !esBool {
		return false, nil, errors.New("invalid broker protocol or activation flag")
	}
	esperados := map[string]bool{}
	fuentes, err := fyneApps(metadatos)
	if err != nil {
		return false, nil, err
	}
	for _, f := range fuentes {
		id, _, err := fyneApp(f, false)
		if err != nil {
			return false, nil, err
		}
		if reAppID.MatchString(id) {
			esperados[id] = true
		}
	}
	items, err := paquetes(datos, esperados)
	if err != nil {
		return false, nil, err
	}
	if !mismasClaves(items, esperados) || len(esperados) != 15 {
		return false, nil, errors.New("the reviewed catalog must contain exactly the fifteen products")
	}
	return habilitado, items, nil
}

// protocoloUno es `!= 1` en Python, donde 1, 1.0 y True son iguales.
func protocoloUno(v any) bool {
	switch x := v.(type) {
	case float64:
		return x == 1
	case bool:
		return x
	}
	return false
}

func paquetes(datos map[string]any, esperados map[string]bool) (map[string][]string, error) {
	apps, ok := datos["apps"].([]any)
	if !ok {
		return nil, errors.New("the catalog has no list of apps")
	}
	items := map[string][]string{}
	for _, a := range apps {
		app, ok := a.(map[string]any)
		if !ok {
			return nil, errors.New("invalid, unknown or duplicate package")
		}
		appid, okID := app["package_name"].(string)
		pines, okPines := app["certificate_sha256"].([]any)
		if _, repetido := items[appid]; !okID || repetido || !esperados[appid] || !okPines || len(pines) < 1 || len(pines) > 8 {
			return nil, errors.New("invalid, unknown or duplicate package")
		}
		lista := make([]string, 0, len(pines))
		for _, p := range pines {
			pin, ok := p.(string)
			if !ok || !reHuella.MatchString(pin) {
				return nil, errors.New("invalid SHA256 certificate")
			}
			lista = append(lista, pin)
		}
		sort.Strings(lista)
		if len(slices.Compact(slices.Clone(lista))) != len(lista) {
			return nil, errors.New("duplicate certificate")
		}
		items[appid] = lista
	}
	return items, nil
}

func mismasClaves[V any](m map[string]V, conjunto map[string]bool) bool {
	if len(m) != len(conjunto) {
		return false
	}
	for k := range m {
		if !conjunto[k] {
			return false
		}
	}
	return true
}

// productos es el mapa producto de almacenamiento → paquete: cada app firmada con su
// esquema nativo (`sytue-one` es el Hub), sin huecos ni repetidos frente a products.txt.
func productos(items map[string][]string, r rutas) (map[string]string, error) {
	texto, err := leerTexto(r.catalogoProductos)
	if err != nil {
		return nil, err
	}
	esperados := strings.Fields(texto)
	conjunto := map[string]bool{}
	for _, p := range esperados {
		conjunto[p] = true
		if !reNombre.MatchString(p) {
			return nil, errors.New("invalid private storage product catalog")
		}
	}
	if len(esperados) != 15 || len(conjunto) != len(esperados) {
		return nil, errors.New("invalid private storage product catalog")
	}
	fuentes, err := fyneApps(r.metadatos)
	if err != nil {
		return nil, err
	}
	resultado := map[string]string{}
	vistos := map[string]bool{}
	for _, f := range fuentes {
		appid, esquema, err := fyneApp(f, true)
		if err != nil {
			return nil, err
		}
		if !reAppID.MatchString(appid) {
			continue
		}
		if !reEsquema.MatchString(esquema) {
			return nil, errors.New("invalid canonical native URL scheme")
		}
		producto := strings.TrimPrefix(esquema, "sytue-")
		if producto == "one" {
			producto = "hub"
		}
		_, firmada := items[appid]
		_, repetido := resultado[producto]
		if !firmada || vistos[appid] || !conjunto[producto] || repetido {
			return nil, errors.New("native metadata is missing, duplicated or inconsistent with the product catalog")
		}
		resultado[producto] = appid
		vistos[appid] = true
	}
	if !mismasClaves(resultado, conjunto) || !mismasClaves(items, vistos) {
		return nil, errors.New("canonical metadata must cover exactly the fifteen private products and signed apps")
	}
	return resultado, nil
}

// java es SesionFirmas.java. Con `productosApps` nil, el mapa sale de productos().
func java(habilitado bool, items map[string][]string, productosApps map[string]string, edicion string, r rutas) (string, error) {
	var origen string
	switch edicion {
	case "local":
		// Sin sesión: ni broker ni ningún paquete en quien confiar, sea cual sea el catálogo.
		if habilitado || len(items) > 0 || len(productosApps) > 0 {
			return "", errors.New("Sytue Office has no shared session: no broker, no trusted package") //nolint:staticcheck // ST1005: el mensaje de android-sesion.py, tal cual.
		}
		items, productosApps = nil, nil
		origen = "for Sytue Office, which shares no session (no broker, no trusted package)."
	case "conectada":
		if productosApps == nil {
			var err error
			if productosApps, err = productos(items, r); err != nil {
				return "", err
			}
		}
		origen = "from the reviewed final Play certificates."
	default:
		return "", errors.New("unknown edition")
	}
	lineas := []string{
		"// SPDX-License-Identifier: Apache-2.0",
		// El nombre del guion de antes, a propósito: el .java sale byte a byte igual que
		// el que generaba, y así lo fija su prueba.
		"// Generated by android-sesion.py " + origen,
		"package eu.sytue.nativo;",
		"import java.util.Arrays;",
		"import java.util.Collections;",
		"import java.util.LinkedHashMap;",
		"import java.util.LinkedHashSet;",
		"import java.util.Map;",
		"import java.util.Set;",
		"final class SesionFirmas {",
		fmt.Sprintf("    static final boolean HABILITADO = %t;", habilitado),
		"    static final Map<String, Set<String>> PAQUETES;",
		"    static final Map<String, String> PRODUCTOS;",
		"    static {",
		"        Map<String, Set<String>> pins = new LinkedHashMap<>();",
	}
	for _, appid := range ordenadas(items) {
		valores := make([]string, 0, len(items[appid]))
		for _, pin := range items[appid] {
			valores = append(valores, cadenaJSON(pin))
		}
		lineas = append(lineas, fmt.Sprintf("        pins.put(%s, Collections.unmodifiableSet(new LinkedHashSet<>(Arrays.asList(%s))));", cadenaJSON(appid), strings.Join(valores, ", ")))
	}
	lineas = append(lineas, "        PAQUETES = Collections.unmodifiableMap(pins);", "        Map<String, String> products = new LinkedHashMap<>();")
	for _, producto := range ordenadas(productosApps) {
		lineas = append(lineas, fmt.Sprintf("        products.put(%s, %s);", cadenaJSON(producto), cadenaJSON(productosApps[producto])))
	}
	lineas = append(lineas, "        PRODUCTOS = Collections.unmodifiableMap(products);", "    }", "    private SesionFirmas() {}", "}")
	return strings.Join(lineas, "\n") + "\n", nil
}

func ordenadas[V any](m map[string]V) []string {
	claves := make([]string, 0, len(m))
	for k := range m {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	return claves
}

// cadenaJSON es el json.dumps de Python para una cadena: comillas, los escapes cortos,
// \u00XX para el resto de controles y todo lo que no es ASCII como \uXXXX (pares
// suplentes incluidos). Lo que llega ya pasó por las expresiones del catálogo, pero así
// el Java no depende de ello.
func cadenaJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case strings.ContainsRune("\n\r\t\b\f", r):
			b.WriteString(map[rune]string{'\n': `\n`, '\r': `\r`, '\t': `\t`, '\b': `\b`, '\f': `\f`}[r])
		case r < 0x20 || r > 0x7e:
			for _, u := range utf16.Encode([]rune{r}) {
				fmt.Fprintf(&b, `\u%04x`, u)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// manifiesto es el trozo de AndroidManifest.xml de la sesión: los <queries> de los
// quince paquetes o el proveedor y la actividad de desbloqueo de `appid`.
func manifiesto(items map[string][]string, seccion string, appid *string) (string, error) {
	if appid == nil {
		return "", errors.New("the demo and unknown products cannot declare a session broker")
	}
	if _, ok := items[*appid]; !ok {
		return "", errors.New("the demo and unknown products cannot declare a session broker")
	}
	if seccion == "queries" {
		var b strings.Builder
		b.WriteString("\t<queries>\n")
		for _, item := range ordenadas(items) {
			fmt.Fprintf(&b, "\t\t<package android:name=\"%s\" />\n", item)
		}
		b.WriteString("\t</queries>")
		return b.String(), nil
	}
	return `	<provider android:name="eu.sytue.nativo.SesionProveedor"
        android:authorities="` + *appid + `.sytue.sesion"
        android:exported="true" android:grantUriPermissions="false">
        <meta-data android:name="eu.sytue.sesion.PROTOCOLO" android:value="1" />
    </provider>
    <activity android:name="eu.sytue.nativo.SesionDesbloqueo"
        android:exported="false" android:excludeFromRecents="true"
        android:theme="@android:style/Theme.Material.Light.Dialog.NoActionBar" />`, nil
}
