// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Lo que un formulario ADMITE en un campo de texto y cómo lo ENSEÑA: sus guiones
// de pulsaciones (/AA /K), validación (/AA /V) y formato (/AA /F).
//
// Un impreso con una fecha la pide «dd/mm/aaaa», no deja escribir letras en un
// importe y rechaza un porcentaje de 140. Acrobat y Foxit lo hacen ejecutando
// esos guiones; aquí, igual que con los cálculos (pdfformcalculo.go), se
// RECONOCEN sin ejecutar nada ajeno:
//
//   - Lo que Acrobat genera desde sus diálogos es UNA llamada a una de sus
//     funciones con argumentos literales —AFDate_KeystrokeEx("dd/mm/yyyy"),
//     AFRange_Validate(true, 0, true, 100)— y se entiende como lo que es.
//   - Lo escrito a mano pasa al evaluador acotado (pdfformguion.go) con el
//     `event` de una pulsación o de una validación: event.rc = false rechaza, y
//     el texto de app.alert es lo que se le dice a la persona.
//   - Lo que no se entiende no valida ni rechaza nada, como hasta ahora.
//
// Al RELLENAR, un valor que el formulario rechazaría no se escribe: el error es
// ErrValorDeCampo con el nombre del campo. Al LEER, FormatoCampo dice a la
// pantalla qué se espera, para avisar al vuelo y enseñar un ejemplo.
package pdf

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ErrValorDeCampo es un valor que el propio formulario rechaza: no cumple el
// formato de sus pulsaciones o su validación dice que no.
var ErrValorDeCampo = errors.New("pdf: el formulario no admite ese valor")

// CampoRechazado es ErrValorDeCampo con el campo que no lo admite y, si el
// formulario lo explica con app.alert, sus palabras.
type CampoRechazado struct {
	Campo string
	// Aviso es el texto del app.alert del formulario, tal cual: lo escribió quien
	// hizo el impreso, y en su idioma.
	Aviso string
}

func (e *CampoRechazado) Error() string {
	if e.Aviso != "" {
		return fmt.Sprintf("%v: el campo %q (%s)", ErrValorDeCampo, e.Campo, e.Aviso)
	}
	return fmt.Sprintf("%v: el campo %q", ErrValorDeCampo, e.Campo)
}

func (e *CampoRechazado) Unwrap() error { return ErrValorDeCampo }

// FormatoCampo es lo que el formulario espera en un campo de texto, tal y como
// lo entiende el motor. Es para que la pantalla avise al vuelo y enseñe un
// ejemplo; quien decide al rellenar es el motor.
type FormatoCampo struct {
	// Clase es qué se espera: "numero", "porcentaje", "fecha", "hora" o
	// "mascara" (códigos postales, teléfonos y máscaras propias). Vacía si solo
	// hay un rango.
	Clase string `json:"clase,omitempty"`
	// Patron es el de la fecha o la hora tal y como lo escribe el formulario
	// («dd/mm/yyyy», «h:MM tt»), o la máscara («99999-9999»: 9 cifra, A letra, O
	// letra o cifra, X cualquier carácter, * lo que quede).
	Patron string `json:"patron,omitempty"`
	// Ejemplo es un valor que se admite y, si se enseña de otra manera, cómo se
	// enseña: «31/12/2026», «1234.56 → 1,234.56 €».
	Ejemplo string `json:"ejemplo,omitempty"`
	// Admite es una expresión regular, válida en Go y en JavaScript, que el valor
	// entero tiene que cumplir. Vacía si no se comprueba al vuelo. En una fecha
	// es necesaria y no suficiente: que el día exista lo mira el motor.
	Admite string `json:"admite,omitempty"`
	// Minimo y Maximo son los extremos de AFRange_Validate, incluidos.
	Minimo *float64 `json:"minimo,omitempty"`
	Maximo *float64 `json:"maximo,omitempty"`
}

const (
	// maxLlamadaAF acota el guion que se mira como llamada de Acrobat.
	maxLlamadaAF = 1024
	// maxMascara acota una máscara o un patrón: las de verdad son una línea.
	maxMascara = 64
	// maxAvisoCampo acota el texto de un app.alert que se devuelve.
	maxAvisoCampo = 500
)

// Los formatos numerados de AFDate_Format y AFTime_Format.
var (
	formatosDeFecha = []string{
		"m/d", "m/d/yy", "mm/dd/yy", "mm/yy", "d-mmm", "d-mmm-yy", "dd-mmm-yy",
		"yy-mm-dd", "mmm-yy", "mmmm-yy", "mmm d, yyyy", "mmmm d, yyyy", "m/d/yy h:MM tt", "m/d/yy HH:MM",
	}
	formatosDeHora = []string{"HH:MM", "h:MM tt", "HH:MM:ss", "h:MM:ss tt"}
)

// especialAF es uno de los formatos fijos de AFSpecial_*: su máscara de formato,
// lo que admite al confirmar (las expresiones de Acrobat) y un ejemplo.
type especialAF struct{ patron, admite, ejemplo string }

var especialesAF = []especialAF{
	{"99999", `^\d{5}$`, "12345"},
	{"99999-9999", `^\d{5}[.\- ]?\d{4}$`, "12345-6789"},
	{"(999) 999-9999", `^(?:\d{3}[.\- ]?\d{4}|\d{3}[.\- ]?\d{3}[.\- ]?\d{4}|\(\d{3}\)[.\- ]?\d{3}[.\- ]?\d{4}|011[.\- \d]*)$`, "(555) 123-4567"},
	{"999-99-9999", `^\d{3}[.\- ]?\d{2}[.\- ]?\d{4}$`, "123-45-6789"},
}

// Lo que admiten AFNumber_Keystroke y AFPercent_Keystroke al confirmar: con
// separadores de punto, solo punto decimal; con los de coma (2 y 3), los dos.
const (
	admiteNumeroPunto = `^\s*[+-]?(?:\d+(?:\.\d*)?|\.\d+)\s*$`
	admiteNumeroComa  = `^\s*[+-]?(?:\d+(?:[.,]\d*)?|[.,]\d+)\s*$`
)

// llamadaAF reconoce un guion que es UNA llamada a una función de Acrobat con
// argumentos literales («AFDate_FormatEx("dd/mm/yyyy");»): su nombre y sus
// argumentos, que son float64, string o bool. Se lee con las fichas del
// evaluador, así que una cadena se entiende igual en los dos sitios.
func llamadaAF(codigo string) (string, []any, bool) {
	if len(codigo) > maxLlamadaAF || !strings.HasPrefix(strings.TrimSpace(codigo), "AF") {
		return "", nil, false
	}
	f, err := fichasDeGuion(codigo)
	if err != nil || len(f) < 4 || f[0].clase != 'i' || f[1].clase != 'p' || f[1].texto != "(" {
		return "", nil, false
	}
	var args []any
	i := 2
	for f[i].clase != 'p' || f[i].texto != ")" {
		if len(args) > 0 {
			if f[i].clase != 'p' || f[i].texto != "," {
				return "", nil, false
			}
			i++
		}
		v, n, ok := argumentoAF(f[i:])
		if !ok || len(args) >= 8 {
			return "", nil, false
		}
		args = append(args, v)
		i += n
	}
	i++
	if f[i].clase == 'p' && f[i].texto == ";" {
		i++
	}
	if f[i].clase != 0 {
		return "", nil, false
	}
	return f[0].texto, args, true
}

// argumentoAF lee un literal: un número (con su signo), una cadena o true/false.
func argumentoAF(f []fichaGuion) (any, int, bool) {
	switch {
	case f[0].clase == 'n':
		return f[0].num, 1, true
	case f[0].clase == 's':
		return f[0].texto, 1, true
	case f[0].clase == 'i' && (f[0].texto == "true" || f[0].texto == "false"):
		return f[0].texto == "true", 1, true
	case f[0].clase == 'p' && (f[0].texto == "-" || f[0].texto == "+") && f[1].clase == 'n':
		if f[0].texto == "-" {
			return -f[1].num, 2, true
		}
		return f[1].num, 2, true
	}
	return nil, 0, false
}

func argEntero(args []any, i int) (int, bool) {
	if i >= len(args) {
		return 0, false
	}
	v, ok := args[i].(float64)
	if !ok || v != float64(int(v)) || v < 0 || v > 1000 {
		return 0, false
	}
	return int(v), true
}

func argTexto(args []any, i int) (string, bool) {
	if i >= len(args) {
		return "", false
	}
	s, ok := args[i].(string)
	return s, ok && len([]rune(s)) <= maxMascara
}

// patronDeFechaAF es el patrón de una llamada AFDate_* o AFTime_*: el que trae
// la versión «Ex» o el de la lista por su número. `ex` y `num` son los nombres
// de las dos versiones; falso si no es ninguna.
func patronDeFechaAF(nombre string, args []any, ex, num string, lista []string) (string, bool) {
	if len(args) != 1 {
		return "", false
	}
	switch nombre {
	case ex:
		p, ok := argTexto(args, 0)
		return p, ok && piezasDeFecha(p) != nil
	case num:
		if n, ok := argEntero(args, 0); ok && n < len(lista) {
			return lista[n], true
		}
	}
	return "", false
}

// esperaFechaAF reconoce las cuatro familias de fecha y hora de una vez: la
// clase ("fecha" u "hora") y el patrón.
func esperaFechaAF(nombre string, args []any, sufijo string) (clase, patron string, ok bool) {
	if p, ok := patronDeFechaAF(nombre, args, "AFDate_"+sufijo+"Ex", "AFDate_"+sufijo, formatosDeFecha); ok {
		return "fecha", p, true
	}
	if p, ok := patronDeFechaAF(nombre, args, "AFTime_"+sufijo+"Ex", "AFTime_"+sufijo, formatosDeHora); ok {
		return "hora", p, true
	}
	return "", "", false
}

// pulsacionAF es lo que exige una función de pulsaciones de Acrobat al
// confirmar el valor: su clase, su patrón, la expresión que lo admite y un
// ejemplo de lo que se teclea.
type pulsacionAF struct {
	clase, patron, admite, ejemplo string
}

// pulsacionDeAcrobat reconoce AFNumber_Keystroke, AFPercent_Keystroke,
// AFDate_Keystroke(Ex), AFTime_Keystroke(Ex), AFSpecial_Keystroke y
// AFSpecial_KeystrokeEx. Un ejemplo que el propio campo no admitiría (un patrón
// raro como «s0», con una cifra escrita detrás de los segundos) no se enseña.
func pulsacionDeAcrobat(codigo string) (pulsacionAF, bool) {
	p, ok := pulsacionReconocida(codigo)
	if ok && !p.cumple(p.ejemplo) {
		p.ejemplo = ""
	}
	return p, ok
}

func pulsacionReconocida(codigo string) (pulsacionAF, bool) {
	nombre, args, ok := llamadaAF(codigo)
	if !ok {
		return pulsacionAF{}, false
	}
	if nombre == "AFTime_Keystroke" && len(args) == 1 {
		return pulsacionDeHora(args), true
	}
	if clase, patron, ok := esperaFechaAF(nombre, args, "Keystroke"); ok {
		ejemplo := escribirFecha(patron, fechaDeEjemplo)
		return pulsacionAF{clase: clase, patron: patron, admite: admiteFecha(patron), ejemplo: ejemplo}, true
	}
	switch nombre {
	case "AFNumber_Keystroke", "AFPercent_Keystroke":
		return pulsacionDeNumero(nombre, args)
	case "AFSpecial_Keystroke":
		if n, ok := argEntero(args, 0); ok && len(args) == 1 && n < len(especialesAF) {
			e := especialesAF[n]
			return pulsacionAF{clase: "mascara", patron: e.patron, admite: e.admite, ejemplo: e.ejemplo}, true
		}
	case "AFSpecial_KeystrokeEx":
		if m, ok := argTexto(args, 0); ok && len(args) == 1 && m != "" {
			return pulsacionAF{clase: "mascara", patron: m, admite: admiteMascara(m), ejemplo: ejemploDeMascara(m)}, true
		}
	}
	return pulsacionAF{}, false
}

// pulsacionDeHora es AFTime_Keystroke. Al confirmar, Acrobat lee la hora sin
// mirar el formato (AFParseTime: horas y minutos, y segundos y am/pm si vienen),
// así que se admite eso con cualquier formato, y también con el patrón escrito
// en vez del número que generan algunas herramientas: el argumento solo elige el
// ejemplo que se enseña.
func pulsacionDeHora(args []any) pulsacionAF {
	const admitida = "HH:MM:ss"
	muestra := admitida
	if n, ok := argEntero(args, 0); ok && n < len(formatosDeHora) {
		muestra = formatosDeHora[n]
	}
	ejemplo := escribirFecha(muestra, fechaDeEjemplo)
	return pulsacionAF{clase: "hora", patron: admitida, admite: admiteFecha(admitida), ejemplo: ejemplo}
}

func pulsacionDeNumero(nombre string, args []any) (pulsacionAF, bool) {
	sep, ok := argEntero(args, 1)
	if !ok {
		return pulsacionAF{}, false
	}
	if nombre == "AFNumber_Keystroke" && len(args) != 6 || nombre == "AFPercent_Keystroke" && (len(args) < 2 || len(args) > 3) {
		return pulsacionAF{}, false
	}
	p := pulsacionAF{clase: "numero", admite: admiteNumeroPunto, ejemplo: "1234.56"}
	if nombre == "AFPercent_Keystroke" {
		p.clase, p.ejemplo = "porcentaje", "0.25"
	}
	if sep == 2 || sep == 3 {
		p.admite, p.ejemplo = admiteNumeroComa, strings.Replace(p.ejemplo, ".", ",", 1)
	}
	return p, true
}

// cumple dice si el valor entero se admite. Vacío se admite siempre: es lo que
// hacen todas las funciones de Acrobat.
func (p pulsacionAF) cumple(valor string) bool {
	if valor == "" || p.admite == "" {
		return true
	}
	re, err := regexp.Compile(p.admite)
	if err != nil || !re.MatchString(valor) {
		return false
	}
	if p.clase == "fecha" || p.clase == "hora" {
		_, ok := leerFecha(p.patron, valor)
		return ok
	}
	return true
}

// admiteMascara es lo que admite AFSpecial_KeystrokeEx: el valor con los
// literales de la máscara, o solo lo que va en sus huecos («1234567» para
// «999-9999»), que es lo que Acrobat deja teclear.
func admiteMascara(mascara string) string {
	var lleno, huecos strings.Builder
	for _, r := range mascara {
		hueco := huecoDeMascara(r)
		if hueco == "" {
			lleno.WriteString(regexp.QuoteMeta(string(r)))
			continue
		}
		lleno.WriteString(hueco)
		huecos.WriteString(hueco)
	}
	if lleno.String() == huecos.String() {
		return "^" + lleno.String() + "$"
	}
	return "^(?:" + lleno.String() + "|" + huecos.String() + ")$"
}

// huecoDeMascara es lo que admite una letra de máscara, o "" si es un literal.
func huecoDeMascara(r rune) string {
	switch r {
	case '9':
		return `\d`
	case 'A':
		return `[A-Za-z]`
	case 'O':
		return `[A-Za-z0-9]`
	case 'X':
		return `[\s\S]`
	case '*':
		return `[\s\S]*`
	}
	return ""
}

// ejemploDeMascara rellena una máscara con cifras y letras que la cumplen.
func ejemploDeMascara(mascara string) string {
	var sb strings.Builder
	cifra, letra := 0, 0
	for _, r := range mascara {
		switch r {
		case '9':
			sb.WriteByte("1234567890"[cifra%10])
			cifra++
		case 'A', 'O', 'X':
			sb.WriteByte("ABCDEFGHIJ"[letra%10])
			letra++
		case '*':
			sb.WriteString("…")
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// rangoDeAcrobat reconoce AFRange_Validate(bMayor, nMayor, bMenor, nMenor): los
// extremos que se exigen, nil el que no.
func rangoDeAcrobat(codigo string) (minimo, maximo *float64, ok bool) {
	nombre, args, ok := llamadaAF(codigo)
	if !ok || nombre != "AFRange_Validate" || len(args) != 4 {
		return nil, nil, false
	}
	conMin, ok1 := args[0].(bool)
	nMin, ok2 := args[1].(float64)
	conMax, ok3 := args[2].(bool)
	nMax, ok4 := args[3].(float64)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, nil, false
	}
	if conMin {
		minimo = &nMin
	}
	if conMax {
		maximo = &nMax
	}
	return minimo, maximo, true
}

// dentroDeRango es AFRange_Validate: lo vacío y lo que no es un número no se
// comprueban, como en Acrobat (AFMakeNumber da null y no hay nada que medir).
func dentroDeRango(valor string, minimo, maximo *float64) bool {
	v, ok := numeroEstricto(valor)
	if valor == "" || !ok {
		return true
	}
	return (minimo == nil || v >= *minimo) && (maximo == nil || v <= *maximo)
}

// formatoDeAcrobat es el texto que dibuja una función de formato de Acrobat, y
// si el guion es una de las que se reconocen. Un valor que el formato no sabe
// leer se dibuja tal cual.
func formatoDeAcrobat(codigo, valor string) (string, bool) {
	nombre, args, ok := llamadaAF(codigo)
	if !ok {
		return valor, false
	}
	if _, patron, ok := esperaFechaAF(nombre, args, "Format"); ok {
		if t, leida := fechaGuardada(patron, valor); leida {
			return escribirFecha(patron, t), true
		}
		return valor, true
	}
	switch nombre {
	case "AFNumber_Format", "AFPercent_Format":
		return formatoDeNumero(nombre, args, valor)
	case "AFSpecial_Format":
		if n, ok := argEntero(args, 0); ok && len(args) == 1 && n < len(especialesAF) {
			return especialConFormato(n, valor), true
		}
	}
	return valor, false
}

func formatoDeNumero(nombre string, args []any, valor string) (string, bool) {
	dec, ok1 := argEntero(args, 0)
	sep, ok2 := argEntero(args, 1)
	if !ok1 || !ok2 {
		return valor, false
	}
	if nombre == "AFPercent_Format" {
		if len(args) > 3 {
			return valor, false
		}
		if v, ok := numeroEstricto(valor); ok {
			return numeroConFormato(v*100, dec, sep, 0, "%", false), true
		}
		return valor, true
	}
	if len(args) != 6 {
		return valor, false
	}
	neg, ok3 := argEntero(args, 2)
	moneda, ok4 := argTexto(args, 4)
	delante, ok5 := args[5].(bool)
	if !ok3 || !ok4 || !ok5 {
		return valor, false
	}
	if v, ok := numeroEstricto(valor); ok {
		return numeroConFormato(v, dec, sep, neg, moneda, delante), true
	}
	return valor, true
}

// especialConFormato es AFSpecial_Format: el valor puesto en la máscara del
// formato. El teléfono va con prefijo si trae diez cifras o más.
func especialConFormato(n int, valor string) string {
	if valor == "" {
		return ""
	}
	mascara := especialesAF[n].patron
	if n == 2 && len(conMascara("9999999999", valor)) < 10 {
		mascara = "999-9999"
	}
	return conMascara(mascara, valor)
}

// conMascara es util.printx: el valor puesto en la máscara. 9 toma la siguiente
// cifra, A la siguiente letra, X la siguiente letra o cifra, ? el siguiente
// carácter y * el resto; > y < pasan a mayúsculas o minúsculas, = deja como
// viene y \ escapa. Lo demás se copia, hasta que el valor se acaba.
func conMascara(mascara, valor string) string {
	fuente := []rune(valor)
	var sb strings.Builder
	i, escapada := 0, false
	caso := func(r rune) rune { return r }
	tomar := func(vale func(rune) bool) {
		for i < len(fuente) {
			r := fuente[i]
			i++
			if vale(r) {
				sb.WriteRune(caso(r))
				return
			}
		}
	}
	for _, m := range mascara {
		if escapada {
			sb.WriteRune(m)
			escapada = false
			continue
		}
		if i >= len(fuente) {
			break
		}
		switch m {
		case '?':
			tomar(func(rune) bool { return true })
		case '9':
			tomar(esCifraASCII)
		case 'A':
			tomar(esLetraASCII)
		case 'X':
			tomar(func(r rune) bool { return esCifraASCII(r) || esLetraASCII(r) })
		case '*':
			for ; i < len(fuente); i++ {
				sb.WriteRune(caso(fuente[i]))
			}
		case '\\':
			escapada = true
		case '>':
			caso = unicode.ToUpper
		case '<':
			caso = unicode.ToLower
		case '=':
			caso = func(r rune) rune { return r }
		default:
			sb.WriteRune(m)
		}
	}
	return sb.String()
}

func esCifraASCII(r rune) bool { return r >= '0' && r <= '9' }
func esLetraASCII(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }

// descripcionDeFormato es lo que un guion de formato dice que se espera, para
// enseñarlo cuando el campo no trae guion de pulsaciones: su clase, su patrón y
// un valor de ejemplo.
func descripcionDeFormato(codigo string) (clase, patron, ejemplo string) {
	nombre, args, ok := llamadaAF(codigo)
	if !ok {
		return "", "", ""
	}
	if clase, patron, ok := esperaFechaAF(nombre, args, "Format"); ok {
		return clase, patron, escribirFecha(patron, fechaDeEjemplo)
	}
	switch nombre {
	case "AFNumber_Format":
		return "numero", "", "1234.56"
	case "AFPercent_Format":
		return "porcentaje", "", "0.25"
	case "AFSpecial_Format":
		if n, ok := argEntero(args, 0); ok && n < len(especialesAF) {
			return "mascara", especialesAF[n].patron, especialesAF[n].ejemplo
		}
	}
	return "", "", ""
}

// formatoEsperado reúne para la pantalla lo que dicen los tres guiones. Nil si
// ninguno es de los que se reconocen.
func formatoEsperado(formato, pulsacion, validacion string) *FormatoCampo {
	var f FormatoCampo
	if p, ok := pulsacionDeAcrobat(pulsacion); ok {
		f.Clase, f.Patron, f.Admite, f.Ejemplo = p.clase, p.patron, p.admite, p.ejemplo
	} else {
		f.Clase, f.Patron, f.Ejemplo = descripcionDeFormato(formato)
	}
	if minimo, maximo, ok := rangoDeAcrobat(validacion); ok {
		f.Minimo, f.Maximo = minimo, maximo
		if !dentroDeRango(f.Ejemplo, minimo, maximo) {
			f.Ejemplo = ejemploEnRango(f.Ejemplo, minimo, maximo)
		}
	}
	if f.Ejemplo != "" {
		if visto, ok := formatoDeAcrobat(formato, f.Ejemplo); ok && visto != f.Ejemplo {
			f.Ejemplo += " → " + visto
		}
	}
	if f == (FormatoCampo{}) {
		return nil
	}
	return &f
}

// ejemploEnRango cambia un ejemplo que AFRange_Validate rechazaría por el
// extremo del que se sale, con la misma coma decimal: un número de 1 a 4 no se
// enseña con 1234.56 (xfdfJavaScriptForms.pdf de iText). Vacío si el rango no
// admite nada.
func ejemploEnRango(ejemplo string, minimo, maximo *float64) string {
	v, _ := numeroEstricto(ejemplo)
	extremo := maximo
	if minimo != nil && v < *minimo {
		extremo = minimo
	}
	if extremo == nil {
		return ""
	}
	s := strconv.FormatFloat(*extremo, 'f', -1, 64)
	if strings.Contains(ejemplo, ",") {
		s = strings.Replace(s, ".", ",", 1)
	}
	if !dentroDeRango(s, minimo, maximo) {
		return ""
	}
	return s
}

// esCalculoConocido dice si ese guion de cálculo es de los que se saben hacer.
func esCalculoConocido(codigo string) bool {
	return reNotacion.MatchString(codigo) || reCalculoSimple.MatchString(codigo) || esGuionDeCalculo(codigo) || reGuionCodigo.MatchString(codigo)
}

// leerGuiones guarda los guiones de cálculo, formato, pulsaciones y validación
// de un campo de texto, y lo que la pantalla necesita saber de ellos.
func (d *PDFDoc) leerGuiones(c *CampoFormulario, dict pdfDict) {
	c.calculo, c.guionFormato = d.javascriptDeAccion(dict, "C"), d.javascriptDeAccion(dict, "F")
	c.pulsacion, c.validacion = d.javascriptDeAccion(dict, "K"), d.javascriptDeAccion(dict, "V")
	c.Calculado = esCalculoConocido(c.calculo)
	c.Formato = formatoEsperado(c.guionFormato, c.pulsacion, c.validacion)
	c.FormatoPuesto, c.Cuenta = formatoPuesto(c.pulsacion, c.guionFormato), cuentaDeCampo(c.calculo)
	d.leerCodigo(c, dict)
}

// comprobarValores mira, ANTES de escribir nada, que el formulario admite cada
// valor nuevo de sus campos de texto. Uno que no cambia no se mira: no lo está
// escribiendo nadie ahora, y un impreso que ya venía con un valor raro se tiene
// que poder seguir rellenando. Tampoco un campo calculado: lo que se escriba en
// él se pisa. El primero que no se admite, en el orden del formulario, es el
// error.
func comprobarValores(campos []CampoFormulario, valores map[string]string) error {
	var actuales map[string]string
	for _, c := range campos {
		nuevo, hay := valores[c.Nombre]
		if !hay || c.Tipo != CampoTexto || c.Calculado || nuevo == c.Valor || (c.pulsacion == "" && c.validacion == "") {
			continue
		}
		if actuales == nil {
			actuales = valoresParaGuiones(campos, valores)
		}
		valorDe := func(nombre string) (string, bool) {
			v, hay := actuales[nombre]
			return v, hay
		}
		if err := c.rechazo(nuevo, valorDe); err != nil {
			return err
		}
	}
	return nil
}

// rechazo es lo que dicen del valor el guion de pulsaciones y luego el de
// validación, en el orden en que Acrobat los ejecuta. Nil si lo admiten.
func (c CampoFormulario) rechazo(valor string, valorDe func(string) (string, bool)) error {
	for _, g := range []struct {
		codigo string
		tecleo bool
	}{{c.pulsacion, true}, {c.validacion, false}} {
		if g.codigo == "" {
			continue
		}
		if acepta, aviso := admiteGuion(g.codigo, valor, g.tecleo, valorDe); !acepta {
			if letras := []rune(aviso); len(letras) > maxAvisoCampo {
				aviso = string(letras[:maxAvisoCampo]) + "…"
			}
			return &CampoRechazado{Campo: c.Nombre, Aviso: aviso}
		}
	}
	return nil
}

// admiteGuion es lo que dice de un valor UN guion de pulsaciones (tecleo) o de
// validación, y el aviso con que lo dice. Lo que no se entiende, admite.
func admiteGuion(codigo, valor string, tecleo bool, valorDe func(string) (string, bool)) (bool, string) {
	if tecleo {
		if p, ok := pulsacionDeAcrobat(codigo); ok {
			return p.cumple(valor), ""
		}
	} else if minimo, maximo, ok := rangoDeAcrobat(codigo); ok {
		return dentroDeRango(valor, minimo, maximo), ""
	}
	v, entendido := validarConGuion(codigo, valor, tecleo, valorDe)
	if !entendido {
		return true, ""
	}
	return v.acepta, v.aviso
}
