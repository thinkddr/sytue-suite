// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// limite de App Store Connect («App information» y «Platform version information»), en caracteres.
type limite struct {
	campo string
	tope  int
}

var limites = []limite{{"name", 30}, {"subtitle", 30}, {"promotional_text", 170}, {"description", 4000}, {"keywords", 100}}

// opcionales son los textos que pueden faltar.
var opcionales = []string{"subtitle"}

// locales son los que la API admite de los nuestros (apps/fyne/play/generar.ts, APPLE).
var locales = strings.Fields("cs da de-DE el en-US es-ES fi fr-FR hr hu it nl-NL no pl pt-PT ro sk sl-SI sv")

// captura es una clase de fichero → tipo de la API, plataforma y medida. Las
// medidas son las que la referencia «Screenshot specifications» da por
// OBLIGATORIAS a 2026-10-06: iPhone con Dynamic Island de pantalla mediana,
// iPad de 13" (las apps declaran UIDeviceFamily 1 y 2) y Mac 16:10.
type captura struct {
	clase, tipo, plataforma string
	ancho, alto             int
}

var capturas = []captura{
	{"iphone", "APP_IPHONE_61", "IOS", 1179, 2556},
	{"ipad", "APP_IPAD_PRO_3GEN_129", "IOS", 2048, 2732},
	{"mac", "APP_DESKTOP", "MAC_OS", 2880, 1800},
}

var categorias = []string{"PRODUCTIVITY", "BUSINESS", "PHOTO_AND_VIDEO", "FINANCE", "UTILITIES", "SOCIAL_NETWORKING"}

// Estados en los que una versión se puede editar, y en los que una revisión está viva.
var (
	editable   = []string{"PREPARE_FOR_SUBMISSION", "DEVELOPER_REJECTED", "REJECTED", "METADATA_REJECTED", "INVALID_BINARY"}
	enRevision = []string{"WAITING_FOR_REVIEW", "IN_REVIEW", "UNRESOLVED_ISSUES", "CANCELING"}
)

// datoRevision es un campo del detalle de revisión y la variable secreta que lo trae.
type datoRevision struct{ campo, variable string }

var datosRevision = []datoRevision{
	{"contactFirstName", "APPSTORE_CONTACTO_NOMBRE"},
	{"contactLastName", "APPSTORE_CONTACTO_APELLIDOS"},
	{"contactPhone", "APPSTORE_CONTACTO_TELEFONO"},
	{"contactEmail", "APPSTORE_CONTACTO_CORREO"},
	{"demoAccountName", "APPSTORE_DEMO_USUARIO"},
	{"demoAccountPassword", "APPSTORE_DEMO_CLAVE"},
}

// leer es el texto de un fichero sin los saltos finales.
func leer(ruta string) (string, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: rutas del repositorio.
	if err != nil {
		return "", err
	}
	if !utf8.Valid(datos) {
		return "", fmt.Errorf("%s: no es UTF-8", ruta)
	}
	return strings.TrimRight(string(datos), "\n"), nil
}

var (
	reID       = regexp.MustCompile(`(?m)^\s*ID\s*=\s*"([^"]+)"`)
	reConjunto = regexp.MustCompile(`(?m)^\s*conjunto_apple\s*=\s*"([^"]*)"`)
)

func (p *programa) bundleDe(app string) string {
	texto, err := leer(filepath.Join(p.cmd, app, "FyneApp.toml"))
	if err != nil {
		return ""
	}
	if m := reID.FindStringSubmatch(texto); m != nil {
		return m[1]
	}
	return ""
}

// lasDeLaTienda son las apps que Apple ve: las de cmd/ menos las que van dentro
// de otra como secciones (`conjunto_apple` de su FyneApp.toml: Sytue One lleva
// Docus, Cast…; Mail, Contacts). Las de dentro siguen en ficha.json y en
// appstore/ por si se nombran, pero ya no se publican por su cuenta.
func (p *programa) lasDeLaTienda() []string {
	entradas, err := os.ReadDir(p.cmd)
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
	}
	var todas []string
	for _, e := range entradas {
		if e.Name() == "demo" {
			continue
		}
		if info, err := os.Stat(filepath.Join(p.cmd, e.Name(), "FyneApp.toml")); err == nil && info.Mode().IsRegular() {
			todas = append(todas, e.Name())
		}
	}
	slices.Sort(todas)
	dentro := map[string]bool{}
	for _, app := range todas {
		texto, err := leer(filepath.Join(p.cmd, app, "FyneApp.toml"))
		if err != nil {
			panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
		}
		if m := reConjunto.FindStringSubmatch(texto); m != nil {
			for n := range strings.SplitSeq(m[1], ",") {
				if n = strings.TrimSpace(n); n != "" {
					dentro[n] = true
				}
			}
		}
	}
	var r []string
	for _, app := range todas {
		if !dentro[app] {
			r = append(r, app)
		}
	}
	return r
}

// png da (ancho, alto, tipo de color) del IHDR. El tipo 2 es RGB sin alfa, que es lo que pide Apple.
func png(ruta string) (ancho, alto, color int) {
	f, err := os.Open(ruta) //nolint:gosec // G304: capturas del repositorio.
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
	}
	defer f.Close()
	cabecera := make([]byte, 26)
	n, _ := f.Read(cabecera)
	cabecera = cabecera[:n]
	if len(cabecera) < 8 || string(cabecera[:8]) != "\x89PNG\r\n\x1a\n" {
		return 0, 0, -1
	}
	if len(cabecera) < 26 {
		panic(salir{fmt.Sprintf("appstore-publicar: %s: PNG truncado", ruta)})
	}
	return int(binary.BigEndian.Uint32(cabecera[16:20])), int(binary.BigEndian.Uint32(cabecera[20:24])), int(cabecera[25])
}

var reNumeroCaptura = regexp.MustCompile(`-(\d+)\.png$`)

func (p *programa) capturasDe(app, clase string) []string {
	d := filepath.Join(p.fichas, app, "capturas")
	entradas, err := os.ReadDir(d)
	if err != nil {
		return nil
	}
	re := regexp.MustCompile(`^` + regexp.QuoteMeta(clase) + `-[0-9]+\.png$`)
	var nombres []string
	for _, e := range entradas {
		if re.MatchString(e.Name()) {
			nombres = append(nombres, e.Name())
		}
	}
	numero := func(f string) int {
		n, _ := strconv.Atoi(reNumeroCaptura.FindStringSubmatch(f)[1])
		return n
	}
	slices.Sort(nombres)
	slices.SortStableFunc(nombres, func(a, b string) int { return numero(a) - numero(b) })
	r := make([]string, 0, len(nombres))
	for _, f := range nombres {
		r = append(r, filepath.Join(d, f))
	}
	return r
}

// ---------------------------------------------------------------- validación (--seco)

// notasRevision une las notas comunes, las de la app y las de la plataforma.
func notasRevision(ficha, datos map[string]any, plataforma string) string {
	revision := kk(ficha, "revision")
	porPlataforma, hay := appstore.Map(revision)["notas_por_plataforma"]
	if !hay {
		porPlataforma = map[string]any{}
	}
	pp, esDict := porPlataforma.(map[string]any)
	if !esDict {
		lanzar("notas_por_plataforma sólo admite IOS y MAC_OS")
	}
	for clave := range pp {
		if clave != "IOS" && clave != "MAC_OS" {
			lanzar("notas_por_plataforma sólo admite IOS y MAC_OS")
		}
	}
	notasApp, hay := datos["notas"]
	if !hay {
		notasApp = ""
	}
	notasPlat, hay := pp[plataforma]
	if !hay {
		notasPlat = ""
	}
	partes := make([]string, 0, 3)
	for _, parte := range []any{k(revision, "notas"), notasApp, notasPlat} {
		s, ok := parte.(string)
		if !ok {
			lanzar("las notas para la revisión tienen que ser texto")
		}
		partes = append(partes, s)
	}
	var notas []string
	for _, parte := range partes {
		if t := strings.TrimFunc(parte, espacioPy); t != "" {
			notas = append(notas, t)
		}
	}
	texto := strings.Join(notas, "\n\n")
	if len(texto) > 4000 {
		lanzar("las notas para la revisión de %s pasan de 4000 bytes", plataforma)
	}
	return texto
}

// espacioPy es str.isspace de Python: unicode.IsSpace más los separadores \x1c–\x1f.
func espacioPy(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

var reAppleID = regexp.MustCompile(`^\d{9,12}$`)

// pyStr es str() de Python para los valores de ficha.json que se citan en errores.
func pyStr(v any) string {
	if v == nil {
		return "None"
	}
	if s, ok := v.(string); ok {
		return s
	}
	return appstore.Str(v)
}

//nolint:gocognit,gocyclo // la validación del guion, comprobación a comprobación.
func (p *programa) validar(app string, ficha map[string]any) {
	datos := appstore.Map(km(ficha, "apps")[app])
	if !appstore.Verdad(km(ficha, "apps")[app]) {
		p.error("%s: no está en ficha.json", app)
		return
	}
	if p.bundleDe(app) == "" {
		p.error("%s: cmd/%s/FyneApp.toml sin ID", app, app)
	}
	if idTexto, _ := datos["id"].(string); !reAppleID.MatchString(idTexto) {
		p.error("%s: el Apple ID «%s» no es un número de App Store Connect", app, pyStr(datos["id"]))
	}
	for _, campo := range []string{"categoria", "secundaria"} {
		v, _ := datos[campo].(string)
		if _, esCadena := datos[campo].(string); !esCadena || !slices.Contains(categorias, v) {
			p.error("%s: %s «%s» no es una categoría de la App Store que usemos", app, campo, pyStr(datos[campo]))
		}
	}
	if reflect.DeepEqual(datos["categoria"], datos["secundaria"]) {
		p.error("%s: la categoría secundaria repite la principal", app)
	}
	d := filepath.Join(p.fichas, app)
	principal := ks(ficha, "idioma_principal")
	if !esDir(filepath.Join(d, principal)) {
		p.error("%s: falta la ficha en %s, el idioma principal", app, principal)
	}
	var locs []string
	if entradas, err := os.ReadDir(d); err == nil {
		for _, e := range entradas {
			locs = append(locs, e.Name())
		}
		slices.Sort(locs)
	}
	for _, loc := range locs {
		if loc == "capturas" || !esDir(filepath.Join(d, loc)) {
			continue
		}
		if !slices.Contains(locales, loc) {
			p.error("%s/%s: no es un locale de App Store Connect de los nuestros", app, loc)
			continue
		}
		for _, l := range limites {
			ruta := filepath.Join(d, loc, l.campo+".txt")
			if !esFichero(ruta) {
				if !slices.Contains(opcionales, l.campo) {
					p.error("%s/%s: falta %s.txt", app, loc, l.campo)
				}
				continue
			}
			texto, err := leer(ruta)
			if err != nil {
				panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
			}
			if n := utf8.RuneCountInString(texto); n == 0 || n > l.tope {
				p.error("%s/%s/%s.txt: %d caracteres (máximo %d)", app, loc, l.campo, n, l.tope)
			}
		}
	}
	for _, c := range capturas {
		ficheros := p.capturasDe(app, c.clase)
		if len(ficheros) < 1 || len(ficheros) > 10 {
			p.error("%s: %d capturas de %s (Apple pide de 1 a 10)", app, len(ficheros), c.clase)
		}
		for _, f := range ficheros {
			ancho, alto, color := png(f)
			if ancho != c.ancho || alto != c.alto {
				p.error("%s: %s es %d×%d y tiene que ser %d×%d", app, filepath.Base(f), ancho, alto, c.ancho, c.alto)
			}
			if color != 2 {
				p.error("%s: %s lleva canal alfa o paleta (tipo %d): Apple pide RGB sin transparencia", app, filepath.Base(f), color)
			}
		}
	}
	for _, plataforma := range []string{"IOS", "MAC_OS"} {
		if e := atrapar(func() { notasRevision(ficha, datos, plataforma) }, errRuntime); e != nil {
			p.error("%s: %s", app, e.msg)
		}
	}
}

var (
	reEquipo     = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	reCredencial = regexp.MustCompile(`(?i)password\s*[:=]|contraseña\s*[:=]`)
)

func (p *programa) validarComun(ficha map[string]any) {
	for _, campo := range []string{"soporte", "marketing", "privacidad"} {
		v, hay := ficha[campo]
		if !hay {
			v = ""
		}
		if !strings.HasPrefix(pyStr(v), "https://") {
			p.error("ficha.json: %s tiene que ser una URL https", campo)
		}
	}
	equipo, _ := ficha["equipo"].(string)
	if !reEquipo.MatchString(equipo) {
		p.error("ficha.json: equipo no es un Team ID de Apple")
	}
	vistos := map[string]bool{}
	repetido := false
	for _, a := range km(ficha, "apps") {
		id := pyjson.Debe(g(a, "id"), false)
		repetido = repetido || vistos[id]
		vistos[id] = true
	}
	if repetido {
		p.error("ficha.json: dos apps comparten el mismo Apple ID")
	}
	// La cuenta de prueba del revisor la pone el dueño en los secretos de GitHub Actions: aquí, jamás.
	if reCredencial.MatchString(textoJSON(ficha)) {
		p.error("ficha.json: lleva algo que parece una credencial; la cuenta de prueba no va en el repositorio")
	}
	if _, hay := ficha["ITSAppUsesNonExemptEncryption"]; (hay && ficha["ITSAppUsesNonExemptEncryption"] != nil) || strings.Contains(pyjson.Debe(ficha, false), "usesNonExemptEncryption") {
		p.error("ficha.json: el cifrado no se declara desde aquí (apps/fyne/appstore/README.md, «Cifrado»)")
	}
	edades := appstore.Map(ficha["edades"])
	for _, campo := range []string{"sharedLocation", "datingAndRelationships"} {
		if _, esBool := edades[campo].(bool); !esBool {
			p.error("ficha.json: edades.%s debe declararse como booleano (requisito App Store Connect)", campo)
		}
	}
}

// textoJSON es json.dumps(v, ensure_ascii=False) a efectos de buscar texto:
// cadenas escapadas como JSON pero sin escapar lo que no es ASCII. El orden de
// las claves no importa: lo buscado no puede cruzar de una cadena a otra.
func textoJSON(v any) string {
	var b strings.Builder
	var recorrer func(any)
	cadena := func(s string) {
		b.WriteByte('"')
		for _, r := range s {
			switch r {
			case '"':
				b.WriteString(`\"`)
			case '\\':
				b.WriteString(`\\`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			default:
				if r < 0x20 {
					fmt.Fprintf(&b, `\u%04x`, r)
				} else {
					b.WriteRune(r)
				}
			}
		}
		b.WriteByte('"')
	}
	recorrer = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			b.WriteString("{")
			i := 0
			for c, e := range x {
				if i > 0 {
					b.WriteString(", ")
				}
				i++
				cadena(c)
				b.WriteString(": ")
				recorrer(e)
			}
			b.WriteString("}")
		case []any:
			b.WriteString("[")
			for i, e := range x {
				if i > 0 {
					b.WriteString(", ")
				}
				recorrer(e)
			}
			b.WriteString("]")
		case string:
			cadena(x)
		default:
			b.WriteString(pyjson.Debe(x, false))
		}
	}
	recorrer(v)
	return b.String()
}

func esDir(ruta string) bool {
	info, err := os.Stat(ruta) //nolint:gosec // G703: rutas del repositorio.
	return err == nil && info.IsDir()
}

func esFichero(ruta string) bool {
	info, err := os.Stat(ruta) //nolint:gosec // G703: rutas del repositorio.
	return err == nil && info.Mode().IsRegular()
}
