// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// La AUTOCORRECCIÓN al escribir: comillas tipográficas en el idioma del documento, rayas,
// puntos suspensivos, mayúscula al empezar frase y una lista propia. Es `autocorreccion.ts`,
// con los mismos vectores. Aquí están las reglas y la preferencia; quien las aplica al folio es
// [Folio.teclear].

// Autocorreccion es la preferencia de quien escribe, con la misma forma que en la web.
type Autocorreccion struct {
	Activa    bool        `json:"activa"`
	Comillas  bool        `json:"comillas"`
	Signos    bool        `json:"signos"`
	Mayuscula bool        `json:"mayuscula"`
	Lista     [][2]string `json:"lista"`
}

// TopeDeLista es cuántas sustituciones propias caben: más es un diccionario, no una lista.
const TopeDeLista = 200

// claveAutocorreccion es la suya en el almacén por persona.
const claveAutocorreccion = "sytue-docus-autocorreccion"

func listaDeFabrica() [][2]string {
	return [][2]string{{"(c)", "©"}, {"(r)", "®"}, {"(tm)", "™"}, {"->", "→"}, {"<-", "←"}}
}

// AutocorreccionDeFabrica lo lleva todo encendido.
func AutocorreccionDeFabrica() Autocorreccion {
	return Autocorreccion{Activa: true, Comillas: true, Signos: true, Mayuscula: true, Lista: listaDeFabrica()}
}

// leerAutocorreccion lee lo guardado tolerando lo que falte o sobre.
func leerAutocorreccion(guardado string) Autocorreccion {
	out := AutocorreccionDeFabrica()
	var v map[string]any
	if json.Unmarshal([]byte(guardado), &v) != nil {
		return out
	}
	for clave, donde := range map[string]*bool{
		"activa": &out.Activa, "comillas": &out.Comillas, "signos": &out.Signos, "mayuscula": &out.Mayuscula,
	} {
		*donde = v[clave] != false
	}
	if filas, ok := v["lista"].([]any); ok {
		out.Lista = [][2]string{}
		for _, f := range filas {
			par, _ := f.([]any)
			if len(par) < 2 || len(out.Lista) == TopeDeLista {
				continue
			}
			de, ok1 := par[0].(string)
			a, ok2 := par[1].(string)
			if ok1 && ok2 && de != "" {
				out.Lista = append(out.Lista, [2]string{de, a})
			}
		}
	}
	return out
}

// PreferenciaAutocorreccion es la de quien ha entrado.
func PreferenciaAutocorreccion() Autocorreccion {
	if editor.Personal == nil {
		return AutocorreccionDeFabrica()
	}
	return leerAutocorreccion(editor.Personal.Leer(claveAutocorreccion))
}

// GuardarAutocorreccion la recuerda en este equipo.
func GuardarAutocorreccion(a Autocorreccion) {
	if editor.Personal == nil {
		return
	}
	b, _ := json.Marshal(a) // cadenas y booleanos: no falla
	editor.Personal.Poner(claveAutocorreccion, string(b))
}

// comillas es «abre, cierra, abre simple, cierra simple» por idioma. El apóstrofo es siempre «’».
var comillas = func() map[string][4]string {
	out := map[string][4]string{
		"nb": {"«", "»", "‘", "’"},
		"fr": {"«\u202f", "\u202f»", "“", "”"}, // con su espacio fino de no separación por dentro
		"hr": {"„", "”", "‘", "’"}, "pl": {"„", "”", "«", "»"}, "ro": {"„", "”", "«", "»"}, "hu": {"„", "”", "»", "«"},
	}
	for _, l := range []string{"es", "it", "pt", "el"} {
		out[l] = [4]string{"«", "»", "“", "”"}
	}
	for _, l := range []string{"de", "cs", "sk", "sl", "lt", "bg", "is", "et"} {
		out[l] = [4]string{"„", "“", "‚", "‘"}
	}
	for _, l := range []string{"sv", "fi", "da"} {
		out[l] = [4]string{"”", "”", "’", "’"}
	}
	return out
}()

func comillasDe(idioma string) [4]string {
	base, _, _ := strings.Cut(strings.ToLower(idioma), "-")
	if c, ok := comillas[base]; ok {
		return c
	}
	return [4]string{"“", "”", "‘", "’"} // en, ga, mt, nl, lv y lo que no esté arriba
}

// Correccion es lo que cambia: las runas que se quitan de antes del cursor, lo que se pone en
// su lugar y si la tecla ya va dentro.
type Correccion struct {
	Quitar int
	Poner  string
	Tecla  bool
}

// Tras estas abreviaturas el punto no acaba la frase. Las de los idiomas de la suite.
var abreviaturas = func() map[string]bool {
	out := map[string]bool{}
	for a := range strings.FieldsSeq("etc ej p pp pág págs art núm nº sr sra srta dr dra d dña prof ing lic vol ed fig cap tel aprox " +
		"e.g i.e eg ie vs mr mrs ms st no inc ltd approx dept " +
		"z.b bzw usw ca nr str evtl ggf inkl d.h u.a vgl abs " +
		"m mm mme mlle av env ex p.ex cf " +
		"sig dott ecc es pag sigg bijv enz dhr mevr blz tj tzn np ul str. prof") {
		out[a] = true
	}
	return out
}()

const (
	blancoJS   = `\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`
	signosAbre = "«“„‘‚(\"'¿¡[—–\u202f"
	cierres    = `["'»”’)\]]*[` + blancoJS + `]+$`
)

var (
	reDireccion = expresion.Perezosa(`(?i)://|^www\.|@|\\|^[/~]|\.[a-z]{2,}/`)
	reTrasSigno = expresion.Perezosa(`[-!<]--$`)
	reConSenas  = expresion.Perezosa(`[\p{Lu}\p{N}.\\/_=]`)
	reFinFrase  = expresion.Perezosa(`([^` + blancoJS + `]*)[.!?…]` + cierres)
	reTrasPunto = expresion.Perezosa(`…` + cierres)
	reTrasDuda  = expresion.Perezosa(`[!?]` + cierres)
	reCifras    = expresion.Perezosa(`^\d+$`)
)

func abreAntes(r rune) bool {
	return editor.EsBlancoJS(r) || strings.ContainsRune("([{<«“„‘‚¿¡—–/-", r)
}

func delimita(r rune) bool { return editor.EsBlancoJS(r) || strings.ContainsRune(".,;:!?)]}»”", r) }

// corregir es lo que cambia al escribir `tecla` tras `antes`, el texto del párrafo hasta el
// cursor. Una regla por tecla: la lista propia manda sobre las demás, porque alguien la escribió.
//
//nolint:gocyclo,gocognit // una regla tras otra, por orden de prioridad: leídas juntas se ve cuál manda
func corregir(antes string, tecla rune, idioma string, pref Autocorreccion) (Correccion, bool) {
	nada := Correccion{}
	if !pref.Activa {
		return nada, false
	}
	palabra := antes
	if i := strings.LastIndexFunc(antes, editor.EsBlancoJS); i >= 0 {
		_, n := utf8.DecodeRuneInString(antes[i:])
		palabra = antes[i+n:]
	}
	junto := palabra
	if !editor.EsBlancoJS(tecla) {
		junto += string(tecla)
	}
	if reDireccion.MatchString(junto) { // una dirección a medio escribir no se toca
		return nada, false
	}
	previa, _ := utf8.DecodeLastRuneInString(antes)
	if delimita(tecla) {
		for _, par := range pref.Lista {
			antesDe, ok := strings.CutSuffix(antes, par[0])
			if par[0] == "" || !ok {
				continue
			}
			// «gato» no cambia dentro de «agato»; lo que empieza por un signo, pegado sí («a->»).
			r, _ := utf8.DecodeRuneInString(par[0])
			p, _ := utf8.DecodeLastRuneInString(antesDe)
			if unicode.IsLetter(r) && antesDe != "" && !abreAntes(p) {
				continue
			}
			return Correccion{Quitar: utf8.RuneCountInString(par[0]), Poner: par[1]}, true
		}
	}
	if pref.Comillas && (tecla == '"' || tecla == '\'') {
		c := comillasDe(idioma)
		abre := antes == "" || abreAntes(previa)
		switch {
		case tecla == '"' && abre:
			return Correccion{Poner: c[0], Tecla: true}, true
		case tecla == '"':
			return Correccion{Poner: c[1], Tecla: true}, true
		case abre:
			return Correccion{Poner: c[2], Tecla: true}, true
		case c[2] != c[3] && strings.LastIndex(antes, c[2]) > strings.LastIndex(antes, c[3]):
			return Correccion{Poner: c[3], Tecla: true}, true // cierra la simple que haya abierta
		}
		return Correccion{Poner: "’", Tecla: true}, true
	}
	if pref.Signos {
		if tecla == '.' && strings.HasSuffix(antes, "..") && !strings.HasSuffix(antes, "...") {
			return Correccion{Quitar: 2, Poner: "…", Tecla: true}, true
		}
		if tecla != '-' && tecla != '>' && strings.HasSuffix(antes, "--") && !reTrasSigno.MatchString(antes) {
			// Entre espacios, la raya corta; pegada a algo, la larga de incisos y diálogos.
			p, _ := utf8.DecodeLastRuneInString(strings.TrimSuffix(antes, "--"))
			if editor.EsBlancoJS(tecla) && editor.EsBlancoJS(p) {
				return Correccion{Quitar: 2, Poner: "–"}, true
			}
			return Correccion{Quitar: 2, Poner: "—"}, true
		}
	}
	if pref.Mayuscula && delimita(tecla) {
		return mayusculaInicial(antes, palabra, tecla)
	}
	return nada, false
}

func mayusculaInicial(antes, palabra string, tecla rune) (Correccion, bool) {
	limpia := strings.TrimLeft(palabra, signosAbre)
	primera, n := utf8.DecodeRuneInString(limpia)
	// «iPhone», «pH», «a.m.»: quien pone una mayúscula, un punto o una cifra dentro sabe qué
	// escribe. Y «a)» es el rótulo de un apartado, no una frase.
	if limpia == "" || !unicode.Is(unicode.Ll, primera) || reConSenas.MatchString(limpia) || tecla == ')' {
		return Correccion{}, false
	}
	if mayus := unicode.ToUpper(primera); mayus != primera && empiezaFrase(antes[:len(antes)-len(limpia)]) {
		return Correccion{Quitar: utf8.RuneCountInString(limpia), Poner: string(mayus) + limpia[n:]}, true
	}
	return Correccion{}, false
}

// empiezaFrase dice si lo que se escriba tras `previo` empieza frase.
func empiezaFrase(previo string) bool {
	s := strings.TrimRight(previo, signosAbre)
	if strings.TrimFunc(s, editor.EsBlancoJS) == "" {
		return true
	}
	m := reFinFrase.FindStringSubmatch(s)
	// Un «…» puede seguir en minúscula; el punto, no, salvo el de una abreviatura.
	if m == nil || reTrasPunto.MatchString(s) {
		return false
	}
	if reTrasDuda.MatchString(s) {
		return true
	}
	p := strings.ToLower(strings.TrimLeft(m[1], "«“„‘‚(\"'¿¡["))
	r, n := utf8.DecodeRuneInString(p)
	return !abreviaturas[p] && (n != len(p) || !unicode.IsLetter(r)) && !reCifras.MatchString(p)
}
