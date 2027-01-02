// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Cómo se llama cada página cuando el documento lo dice: el `rotulos.ts` y el
// `RotulosDePagina.tsx` de la web.

// rotulosQueDicen son los de cada página, o nil si no dicen más que su número.
func (c *Contenido) rotulosQueDicen() []string {
	if c == nil || c.Rotulos == nil {
		return nil
	}
	for i, r := range c.Rotulos.Paginas {
		if r != strconv.Itoa(i+1) {
			return c.Rotulos.Paginas
		}
	}
	return nil
}

// rotuloDe es cómo se llama la página n: por su número si no tiene otro nombre.
func rotuloDe(rotulos []string, n int) string {
	if n >= 1 && n <= len(rotulos) {
		if r := strings.TrimSpace(rotulos[n-1]); r != "" {
			return r
		}
	}
	return strconv.Itoa(n)
}

// NombreDePagina es «iii (3)», o «3» si no se llama de otra forma.
func (c *Contenido) NombreDePagina(n int) string {
	numero := strconv.Itoa(n)
	if c == nil || c.Rotulos == nil {
		return numero
	}
	if r := rotuloDe(c.Rotulos.Paginas, n); r != numero {
		return r + " (" + numero + ")"
	}
	return numero
}

var numeroEntreParentesis = regexp.MustCompile(`\((\d+)\)$`)

// paginaQueSeLlama es la primera que se llama así; si ninguna, sin mirar las mayúsculas. 0 si no
// hay.
func paginaQueSeLlama(nombre string, rotulos []string) int {
	v := strings.TrimSpace(nombre)
	if v == "" {
		return 0
	}
	i := slices.IndexFunc(rotulos, func(r string) bool { return strings.TrimSpace(r) == v })
	if i < 0 {
		i = slices.IndexFunc(rotulos, func(r string) bool { return strings.EqualFold(strings.TrimSpace(r), v) })
	}
	return i + 1
}

// paginaEscrita es la página que alguien ha escrito: primero la que se llama así, que es lo
// que teclea quien viene de un índice impreso; si ninguna, la que hace ese número («3»,
// «(3)» o «iii (3)»).
func paginaEscrita(escrito string, rotulos []string) (int, bool) {
	v := strings.TrimSpace(escrito)
	if v == "" {
		return 0, false
	}
	if n := paginaQueSeLlama(v, rotulos); n > 0 {
		return n, true
	}
	if m := numeroEntreParentesis.FindStringSubmatch(v); m != nil {
		v = m[1]
	}
	n, err := strconv.Atoi(v)
	return n, err == nil
}

// ---- El diálogo ----

const maxPrimerRotulo = 999_999 // el del motor

var estilosDeRotulo = []struct{ id, muestra string }{
	{"D", "1, 2, 3"}, {"r", "i, ii, iii"}, {"R", "I, II, III"}, {"a", "a, b, c"}, {"A", "A, B, C"}, {"", ""},
}

type filaDeRotulos struct {
	desde, prefijo, primero *ui.Entrada
	estilo                  string
}

type dialogoRotulos struct {
	dialogoDePaginas
	filas []*filaDeRotulos
	// deAntes es lo que había.
	deAntes string
	// Lo que apaga «Aplicar»: dos tramos en la misma página, o nada cambiado.
	repetida, igual bool
}

// sinRotulos es como se ve un documento que no los tiene.
var sinRotulos = motor.TramoDeRotulos{Desde: 1, Estilo: "D", Primero: 1}

func nuevoDialogoRotulos(a *dialogoAbierto) *dialogoRotulos {
	d := &dialogoRotulos{dialogoDePaginas: dialogoDePaginas{a: a}}
	var tramos []motor.TramoDeRotulos
	if r := a.p.Contenido.Rotulos; r != nil {
		tramos = r.Tramos
	}
	// La primera página siempre tiene su tramo.
	if len(tramos) == 0 || tramos[0].Desde != 1 {
		tramos = slices.Insert(slices.Clone(tramos), 0, sinRotulos)
	}
	for _, t := range tramos {
		d.filas = append(d.filas, d.fila(t))
	}
	d.deAntes = fmt.Sprint(d.tramos())
	d.revisarFilas()
	return d
}

func (d *dialogoRotulos) fila(t motor.TramoDeRotulos) *filaDeRotulos {
	campo := func(clave, valor string) *ui.Entrada {
		e := entradaDialogo("", 0)
		e.Rotulo = d.a.t(clave)
		e.PonerTexto(valor)
		e.AlCambiar(func(string) {
			e.Invalida = false
			e.Refresh()
			d.alCambiar()
		})
		return e
	}
	return &filaDeRotulos{
		desde: campo("pdf.labels.from", strconv.Itoa(t.Desde)), estilo: t.Estilo,
		prefijo: campo("pdf.dialog.capas.prefix", t.Prefijo), primero: campo("pdf.dialog.capas.first", strconv.Itoa(t.Primero)),
	}
}

// revisarFilas dice si hay dos tramos en la misma página y si no se ha cambiado nada.
func (d *dialogoRotulos) revisarFilas() {
	vistas := map[string]bool{}
	d.repetida = false
	for _, f := range d.filas {
		v := strings.TrimSpace(f.desde.Texto())
		d.repetida = d.repetida || vistas[v]
		vistas[v] = true
	}
	d.igual = fmt.Sprint(d.tramos()) == d.deAntes
}

// alCambiar rehace el diálogo solo si cambia lo que enseña: con un plano de trescientas
// láminas, rehacerlo a cada tecla se nota.
func (d *dialogoRotulos) alCambiar() {
	repetida, igual := d.repetida, d.igual
	d.revisarFilas()
	if d.repetida != repetida || d.igual != igual {
		d.a.rehacer()
	}
}

func (d *dialogoRotulos) poner(filas []*filaDeRotulos) {
	d.filas = filas
	d.revisarFilas()
	d.a.rehacer()
}

func (d *dialogoRotulos) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	filas := make([]fyne.CanvasObject, len(d.filas))
	for i, f := range d.filas {
		filas[i] = d.vistaDeFila(i, f, ancho)
	}
	partes := []fyne.CanvasObject{
		textoDeDialogo(a.t("pdf.labels.note"), ancho),
		container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...),
	}
	if d.repetida {
		partes = append(partes, avisoDeColor(a.t("pdf.labels.repeated"), "danger-text", "danger-bg", ancho))
	}
	otro := ui.NuevoBoton(a.t("pdf.labels.add"), d.anadir).Con(ui.Secundario, ui.TallaSM)
	otro.Inerte = d.siguiente() > a.p.Contenido.Total
	botones := []fyne.CanvasObject{otro}
	if a.p.Contenido.Rotulos != nil {
		botones = append(botones, ui.NuevoBoton(a.t("pdf.labels.clear"), func() {
			d.poner([]*filaDeRotulos{d.fila(sinRotulos)})
		}).Con(ui.Fantasma, ui.TallaSM))
	}
	d.pie(a.t("pdf.apply"), d.repetida || d.igual, d.guardar)
	return d.montar(append(partes, container.New(&filaQueEnvuelve{hueco: tema.Espacio(2), ancho: ancho}, botones...))...)
}

// vistaDeFila son los cuatro campos y la papelera; en estrecho, en dos renglones.
func (d *dialogoRotulos) vistaDeFila(i int, f *filaDeRotulos, ancho float32) fyne.CanvasObject {
	a, hueco := d.a, tema.Espacio(2)
	quitar := botonBarra(iconos.Papelera, a.p.tv("pdf.labels.remove", i18n.Vars{"n": strings.TrimSpace(f.desde.Texto())}),
		ui.SueloTactil(ui.LadoIconoLG), iconos.TallaSM, func() { d.poner(slices.Delete(slices.Clone(d.filas), i, i+1)) })
	quitar.Inerte = i == 0
	f.desde.Inerte(i == 0)
	f.primero.Inerte(f.estilo == "")

	numero, estilo := tema.Espacio(28), tema.Espacio(36)
	prefijo := ancho - 2*numero - estilo - quitar.MinSize().Width - 4*hueco
	estrecha := prefijo < tema.Espacio(32)
	if estrecha {
		numero = (ancho - hueco - quitar.MinSize().Width - hueco) / 2
		estilo, prefijo = ancho-numero-hueco, numero
	}
	con := func(e *ui.Entrada, w float32) fyne.CanvasObject {
		e.Ancho = w
		return etiquetado(e.Rotulo, w, e)
	}
	muestras := make([]string, len(estilosDeRotulo))
	cual := 0
	for j, x := range estilosDeRotulo {
		muestras[j] = x.muestra
		if x.id == "" {
			muestras[j] = a.t("pdf.labels.none")
		}
		if x.id == f.estilo {
			cual = j
		}
	}
	elegir := selectorDialogo(muestras, cual, estilo, func(j int) {
		f.estilo = estilosDeRotulo[j].id
		d.poner(d.filas)
	})
	elegir.Rotulo = a.t("pdf.labels.style")
	piezas := []fyne.CanvasObject{
		con(f.desde, numero), etiquetado(elegir.Rotulo, estilo, elegir),
		con(f.prefijo, prefijo), con(f.primero, numero), quitar,
	}
	fila := ui.Fila{Hueco: hueco, AlPie: true}
	if estrecha {
		return container.New(ui.Columna{Hueco: tema.Espacio(1)}, container.New(fila, piezas[:2]...), container.New(fila, piezas[2:]...))
	}
	return container.New(fila, piezas...)
}

// siguiente es desde dónde empezaría otro tramo: la página que se mira o, si ya empieza uno
// ahí, detrás del último.
func (d *dialogoRotulos) siguiente() int {
	actual, ultima := d.a.p.PaginaActual, 0
	esta := false
	for _, t := range d.tramos() {
		esta, ultima = esta || t.Desde == actual, max(ultima, t.Desde)
	}
	if esta {
		return ultima + 1
	}
	return actual
}

func (d *dialogoRotulos) anadir() {
	d.poner(append(slices.Clone(d.filas), d.fila(motor.TramoDeRotulos{Desde: d.siguiente(), Estilo: "D", Primero: 1})))
}

func enteroDe(e *ui.Entrada) (int, error) { return strconv.Atoi(strings.TrimSpace(e.Texto())) }

func (d *dialogoRotulos) tramos() []motor.TramoDeRotulos {
	out := make([]motor.TramoDeRotulos, len(d.filas))
	for i, f := range d.filas {
		t := motor.TramoDeRotulos{Estilo: f.estilo, Prefijo: f.prefijo.Texto()}
		var err error
		if t.Desde, err = enteroDe(f.desde); err != nil {
			t.Desde = 0
		}
		if t.Primero, err = enteroDe(f.primero); err != nil && t.Estilo != "" {
			t.Primero = -1 // que se note que no es un número
		}
		out[i] = t
	}
	return out
}

func (d *dialogoRotulos) guardar() {
	bien := true
	for _, f := range d.filas {
		bien = enSusTopes(f.desde, 1, d.a.p.Contenido.Total) && bien
		if f.estilo != "" {
			bien = enSusTopes(f.primero, 0, maxPrimerRotulo) && bien
		}
	}
	if !bien {
		d.poner(d.filas)
		return
	}
	d.a.aplicarCon(d.cambio(), d.a.t("pdf.labels.saved"))
}

func (d *dialogoRotulos) cambio() api.PDFCambio {
	return api.PDFCambio{Op: "rotulos", Datos: d.tramos()}
}

// enSusTopes corrige un número fuera de sus topes al más cercano, a la vista: no se manda
// nada sin que se vea.
func enSusTopes(e *ui.Entrada, minimo, maximo int) bool {
	x, err := enteroDe(e)
	y := min(max(x, minimo), maximo)
	if err == nil && y == x {
		return true
	}
	e.PonerTexto(strconv.Itoa(y))
	e.Invalida = true
	e.Refresh()
	return false
}
