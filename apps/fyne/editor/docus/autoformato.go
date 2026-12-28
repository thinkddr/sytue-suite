// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// El AUTOFORMATO Markdown al escribir (`canvas/autoformato.ts`), con las mismas reglas: «# »,
// «> », «- », «1. » y «[ ] » al principio de un párrafo, y `**negrita**`, `*cursiva*` y
// `~~tachado~~` al cerrar la marca. La preferencia es de quien escribe (editor.AutoformatoActivo).

// reglaDeBloque es lo que hace un espacio tecleado tras `antes`, el texto del párrafo hasta el
// cursor: el estilo de párrafo, o la lista. En una viñeta solo vale «[ ]», que la pasa a casillas.
type reglaDeBloque struct {
	estilo string // «h1»…«h3», «blockquote»; vacío es una lista
	clase  rico.ClaseDeLista
	inicio int  // el número de una numerada
	hecha  bool // la casilla empieza marcada
}

var (
	reCasilla = expresion.Perezosa(`^\[( |x|X)?\]$`)
	reNumero  = expresion.Perezosa(`^(\d{1,3})[.)]$`)
)

func reglaDelEspacio(antes string, enVineta bool) (reglaDeBloque, bool) {
	s := strings.ReplaceAll(antes, "\u00a0", " ")
	if m := reCasilla.FindStringSubmatch(s); m != nil {
		return reglaDeBloque{clase: rico.Casillas, hecha: strings.EqualFold(m[1], "x")}, true
	}
	if enVineta {
		return reglaDeBloque{}, false
	}
	switch s {
	case "#", "##", "###":
		return reglaDeBloque{estilo: "h" + strconv.Itoa(len(s))}, true
	case ">":
		return reglaDeBloque{estilo: "blockquote"}, true
	case "-", "*", "+":
		return reglaDeBloque{clase: rico.Vinetas}, true
	}
	if m := reNumero.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1]) // son cifras
		return reglaDeBloque{clase: rico.Numerada, inicio: n}, true
	}
	return reglaDeBloque{}, false
}

// Cada patrón casa el FINAL del texto: la marca de cierre recién escrita. Lo de dentro no
// empieza ni acaba en blanco, y la apertura no va pegada a una letra ni a la misma marca:
// `**negrita*` aún no es cursiva.
var enLinea = []struct {
	re    *regexp.Regexp
	marca rico.Marca
}{
	{patronDeMarca("*", 2), rico.Negrita},
	{patronDeMarca("_", 2), rico.Negrita},
	{patronDeMarca("~", 2), rico.Tachado},
	{patronDeMarca("*", 1), rico.Cursiva},
	{patronDeMarca("_", 1), rico.Cursiva},
}

func patronDeMarca(signo string, veces int) *regexp.Regexp {
	marca, borde := regexp.QuoteMeta(strings.Repeat(signo, veces)), "[^"+signo+blancoJS+"]"
	return regexp.MustCompile(`(?:^|[^` + signo + `\p{L}\p{N}])` + marca + "(" + borde + "(?:[^" + signo + "]*" + borde + ")?)" + marca + "$")
}

// reglaDelCierre es la marca que cierra `texto`, lo escrito hasta el cursor con la tecla
// incluida: qué pone, y lo que queda dentro sin las marcas.
func reglaDelCierre(texto string) (m rico.Marca, dentro string, signos int, ok bool) {
	for _, p := range enLinea {
		if g := p.re.FindStringSubmatchIndex(texto); g != nil {
			return p.marca, texto[g[2]:g[3]], len(texto) - g[3], true
		}
	}
	return 0, "", 0, false
}

// autoformatear atiende la tecla si dispara una regla, y dice si lo ha hecho. Lo tecleado y el
// formato van en dos pasos: el primer Ctrl+Z deja «# » escrito tal cual.
func (f *Folio) autoformatear(r rune) bool {
	if f.haySeleccion() || !editor.AutoformatoActivo() || !strings.ContainsRune(" *_~", r) {
		return false
	}
	e := f.edicion(f.cur.b)
	if !e.AdmiteAutoformato(f.cur.p) {
		return false
	}
	if r == ' ' {
		return f.formatoDeBloque(e)
	}
	m, dentro, signos, ok := reglaDelCierre(e.Seguido(f.cur.p) + string(r))
	if !ok {
		return false
	}
	f.escribir(string(r))
	f.antesDeCambiar(false)
	e = f.edicion(f.cur.b)
	fin, largo := f.cur.p-signos, utf8.RuneCountInString(dentro)
	e.Sustituir(fin, f.cur.p, "")
	e.Sustituir(fin-largo-signos, fin-largo, "")
	fin -= signos
	e.Marcar(fin-largo, fin, m, true)
	e.Marcar(fin, fin, m, false) // lo que se escriba después ya no lo lleva
	f.cur.p = fin
	f.anc = f.cur
	f.cambiado()
	return true
}

func (f *Folio) formatoDeBloque(e *rico.Edicion) bool {
	clase, enLista := e.ClaseDeLista()
	// Un título, una cita o una casilla ya son lo suyo; en una numerada no se cambia nada.
	if b := e.Bloque(); enLista && clase != rico.Vinetas || !enLista && b != "p" && b != "div" {
		return false
	}
	antes := string([]rune(e.Texto())[:f.cur.p])
	regla, ok := reglaDelEspacio(antes, enLista)
	if !ok {
		return false
	}
	f.escribir(" ")
	f.antesDeCambiar(false)
	e = f.edicion(f.cur.b)
	e.Sustituir(0, f.cur.p, "")
	lugar := e.Lugar
	if regla.estilo != "" {
		e.CambiarTipo(regla.estilo)
	} else {
		lugar, _ = e.HacerLista(regla.clase)
		lugar.MarcarCasilla(regla.hecha)
		if regla.clase == rico.Numerada && regla.inicio != 1 {
			lugar.EmpezarLista(strconv.Itoa(regla.inicio))
		}
	}
	f.irA(lugar, 0)
	f.reestructurado()
	return true
}
