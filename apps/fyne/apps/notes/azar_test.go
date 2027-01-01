// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// fuentesAzar son las notas de las que se parte y las que se pegan.
var fuentesAzar = []string{
	"",
	"<p>uno dos tres</p><p>cuatro <strong>cinco</strong> seis</p>",
	`<h1>Título</h1><ul><li>a</li><li>b<ul><li>c</li><li>d</li></ul></li></ul><p>fin</p>`,
	`<ol><li>uno</li><li>dos</li></ol><hr/><blockquote>cita</blockquote><pre>código
otra</pre>`,
	`<div class="task-row"><input type="checkbox"/> <span>hacer</span></div><div class="task-row"><input type="checkbox" checked=""/> <span>hecha</span></div>`,
	`<table><tbody><tr><td><p>a</p></td><td><p>b</p></td></tr><tr><td><p>c</p></td><td><p>d</p></td></tr></tbody></table><p>después</p>`,
	`<p>antes</p><div data-columnas="2"><div data-columna=""><p>izq</p></div><div data-columna=""><p>der</p></div></div><p>x</p>`,
	`<div data-panel="info"><p>x</p><p>y</p></div><details data-expandir=""><summary>T</summary><p>a</p><p>b</p></details>`,
	`<p>a <span data-estado="azul">EN CURSO</span> b <time datetime="2026-11-24">24 nov 2026</time> c</p><p>linea<br/>otra</p>`,
	`<ul data-tipo="decisiones"><li>una</li><li>dos</li></ul><p><a href="https://sytue.eu" target="_blank" rel="noopener noreferrer">enlace</a> y más</p>`,
	// Con algo que se guarda sin tocar (LeerNota).
	`<p>a</p><blockquote><blockquote>dentro</blockquote></blockquote><p>b</p>`,
}

// TestEditarAlAzar hace lo que haría alguien con prisa —escribir, seleccionar, pegar, mover,
// tablas, paneles, deshacer— en órdenes al azar, y tras cada paso comprueba que el editor sigue
// en pie, que avisa de lo que cambia, que la nota se vuelve a leer entera e igual, también
// después de pasar por el servicio, y que deshacerlo todo devuelve la de partida.
//
// Las semillas son fijas: un fallo se repite. `SYTUE_AZAR=5000` prueba más.
//
// VISTO EN ROJO: de aquí salieron los fallos de cajas_test.go y buena parte de los de
// fidelidad_test.go.
func TestEditarAlAzar(t *testing.T) {
	if conRaza {
		t.Skip("con -race el barrido de 150 semillas corre sin instrumentar en la pasada 1")
	}
	test.NewTempApp(t)
	desde, n := 0, 150
	if s := os.Getenv("SYTUE_AZAR"); s != "" {
		n, _ = strconv.Atoi(s)
	}
	if s := os.Getenv("SYTUE_AZAR_DESDE"); s != "" {
		desde, _ = strconv.Atoi(s)
	}
	tr := trInterno(t)
	for s := desde; s < desde+n && !t.Failed(); s++ {
		if clase, detalle := alAzar(t, tr, uint64(s)); clase != "" { //nolint:gosec // una semilla
			t.Errorf("semilla %d: %s\n%s", s, clase, detalle)
		}
	}
}

// estiloTabla es el `style` que el servicio reescribe a su manera en una tabla.
var estiloTabla = regexp.MustCompile(`<(table|td|th)((?: (?:data-numerada|scope|colspan|rowspan)="[^"]*")*) style="(?:border|text-align: left; border)[^"]*"`)

func sinEstiloTabla(h string) string { return estiloTabla.ReplaceAllString(normalizar(h), "<$1$2") }

// distinto enseña solo desde donde dos textos dejan de ser iguales.
func distinto(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	i = max(0, i-60)
	corta := func(s string) string { return s[min(i, len(s)):min(i+220, len(s))] }
	return "\n   uno  …" + corta(a) + "\n   otro …" + corta(b)
}

func alAzar(t *testing.T, tr *i18n.Translator, semilla uint64) (clase, detalle string) {
	r := rand.New(rand.NewPCG(semilla, 7))
	fuente := fuentesAzar[r.IntN(len(fuentesAzar))]
	if !LeerNota(fuente).Fiel() {
		t.Fatalf("fuente no fiel: %s", fuente)
	}
	e := NuevoEditorNota(tr, LeerNota(fuente), "")
	e.AutoformatoEnLinea = true
	e.Resize(fyne.NewSize(500, 400))
	var guardado string
	e.AlCambiar = func(h string) { guardado = h }
	rastro, antes := "", ""
	defer func() {
		if x := recover(); x != nil {
			clase, detalle = fmt.Sprintf("PÁNICO %v", x), fmt.Sprintf("fuente %s\nrastro%s\nantes %s\ncur %v ancla %v", fuente, rastro, antes, e.cur, e.ancla)
		}
	}()
	pos := func() Pos {
		if len(e.doc.Bloques) == 0 {
			return Pos{}
		}
		b := r.IntN(len(e.doc.Bloques))
		return e.acotar(Pos{b, r.IntN(largo(e.doc.Bloques[b]) + 1)})
	}
	elegir := func(xs ...string) string { return xs[r.IntN(len(xs))] }
	for range 25 {
		antes = e.HTML()
		curAntes, anclaAntes := e.cur, e.ancla
		var que string
		switch r.IntN(16) {
		case 0, 1:
			p := pos()
			que = fmt.Sprintf("mover%v", p)
			e.moverA(p)
		case 2, 3:
			a, b := pos(), pos()
			que = fmt.Sprintf("sel%v%v", a, b)
			e.ancla, e.cur = a, b
		case 4, 5:
			x := elegir("a", "hola", "ñ", "😀", "x\ny", "**n**")
			que = "escribir " + strconv.Quote(x)
			for _, c := range x {
				if c == '\n' {
					e.shift = true
					e.tecla(fyne.KeyReturn)
					e.shift = false
				} else {
					e.zona.TypedRune(c)
				}
			}
		case 6:
			x := elegir("-", "1.", "#", "##", ">", "```", "[]")
			que = "marcador " + x
			for _, c := range x + " " {
				e.zona.TypedRune(c)
			}
		case 7, 8, 9:
			k := []fyne.KeyName{fyne.KeyBackspace, fyne.KeyDelete, fyne.KeyReturn, fyne.KeyReturn, fyne.KeyTab, fyne.KeyLeft, fyne.KeyRight, fyne.KeyUp, fyne.KeyDown, fyne.KeyHome, fyne.KeyEnd}[r.IntN(11)]
			e.shift = r.IntN(4) == 0
			que = fmt.Sprintf("tecla %s shift=%v", k, e.shift)
			e.tecla(k)
			e.shift = false
		case 10, 11:
			o := elegir("b", "i", "u", "s", "code", "sub", "mark", "color", "vinetas", "numeros", "sangrar", "desangrar", "tarea", "regla", "limpiar", "tabla", "caja", "alinear", "bloque")
			v := ""
			switch o {
			case "color":
				v = "#b91c1c"
			case "alinear":
				v = elegir("left", "center", "right")
			case "bloque":
				v = elegir("p", "h1", "h3", "blockquote", "pre")
			case "caja":
				v = elegir("mayusculas", "minusculas", "titulo")
			}
			que = "orden " + o + " " + v
			e.Orden(o, v)
		case 12:
			o := elegir("filaEncima", "filaDebajo", "colAntes", "colDespues", "borrarFila", "borrarCol", "borrarTabla", "cabeceraFila", "cabeceraCol", "numerada", "combinarDerecha", "combinarAbajo", "separarCelda", "lineas", "ajuste")
			que = "tabla " + o
			e.Orden(o, "")
		case 13:
			o := elegir("decision", "panel_info", "panel_error", "expandir", "columnas2", "columnas3", "hoy")
			que = "comando " + o
			e.aplicarComando(comando{id: o})
		case 14:
			ops := e.opcionesDeBloque()
			if len(ops) == 0 {
				continue
			}
			op := ops[r.IntN(len(ops))]
			if op == nil || op.rotulo == e.tr.T("editor.convertTo", nil)+"…" {
				continue
			}
			que = "asa " + op.rotulo
			op.hacer()
		default:
			switch r.IntN(4) {
			case 0:
				d := LeerNota(fuentesAzar[r.IntN(len(fuentesAzar))])
				que = "pegar " + d.Original()
				e.Pegar(d)
			case 1:
				que = "pegar md"
				e.PegarConMarkdown("# t\n\n- a\n- b\n\ntexto **n**")
			case 2:
				i := r.IntN(max(len(e.doc.Bloques), 1))
				if len(e.doc.Bloques) == 0 {
					continue
				}
				j := r.IntN(len(e.doc.Bloques) + 1)
				que = fmt.Sprintf("llevar %d→%d", i, j)
				e.hacer(func() { e.cur = e.doc.LlevarBloque(i, j); e.ancla = e.cur })
			default:
				que = "texto"
				e.PegarTexto("uno\ndos\n\ntres")
			}
		}
		rastro += "\n  " + que
		det := func() string {
			return fmt.Sprintf("paso %s  (cur %v ancla %v)\nCAMBIO%s", que, curAntes, anclaAntes, distinto(sinEstiloTabla(antes), sinEstiloTabla(e.HTML())))
		}
		h := e.HTML()
		if h != antes && guardado != h {
			return "no se avisa", det()
		}
		if len(e.doc.Bloques) > 0 && (e.acotar(e.cur) != e.cur || e.acotar(e.ancla) != e.ancla) {
			return "cursor fuera", det() + fmt.Sprintf("\ncur %v ancla %v", e.cur, e.ancla)
		}
		l := LeerNota(h)
		if !l.Fiel() {
			return "no fiel tras", det() + "\nVUELTA" + distinto(normalizar(h), normalizar(l.HTML()))
		}
		if h2 := l.ParaEditar().ParaGuardar(); h2 != h {
			return "no se relee igual tras", det() + "\nVUELTA" + distinto(h, h2)
		}
		san := model.SanitizeHTML(h)
		ls := LeerNota(san)
		if !ls.Fiel() {
			return "del servicio vuelve sin poder editarse", det() + "\nSANEADO" + distinto(normalizar(h), normalizar(san))
		}
		if h2 := ls.ParaEditar().ParaGuardar(); strings.TrimSpace(sinEstiloTabla(h2)) != strings.TrimSpace(sinEstiloTabla(h)) {
			return "el servicio lo cambia", det() + "\nSERVICIO" + distinto(sinEstiloTabla(h), sinEstiloTabla(h2))
		}
		if n := len(e.deshacer); n > 0 && h != antes && r.IntN(4) == 0 {
			e.deshacerUno()
			e.rehacerUno()
			if e.HTML() != h {
				return "rehacer no devuelve", det()
			}
		}
	}
	for len(e.deshacer) > 0 {
		e.deshacerUno()
	}
	if got, want := e.HTML(), LeerNota(fuente).ParaEditar().ParaGuardar(); got != want {
		return "deshacer todo", fmt.Sprintf("rastro%s\nquiero %s\ntengo  %s", rastro, want, got)
	}
	return "", ""
}
