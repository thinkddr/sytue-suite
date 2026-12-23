// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// EL CUADERNO COMO TABLERO (TableroDeNotas.tsx): una columna por estado de una etiqueta y,
// delante, las notas que no la llevan. No guarda nada nuevo: mover una nota de columna es
// ponerle ese estado. Se arrastra por el asa o se mueve desde «⋯», que vale igual con el
// teclado (WCAG 2.5.7).

// columnaTablero es una columna. Sin Estado, las notas que no llevan la etiqueta.
type columnaTablero struct {
	Estado, Nombre, Color string
	Notas                 []Nota
}

// estadoDe es el estado de esa etiqueta que lleva la nota, si lleva alguno que siga existiendo.
func estadoDe(n Nota, tag api.Tag) string {
	i := slices.IndexFunc(n.Estados, func(s api.NoteState) bool { return s.TagID == tag.ID })
	if i < 0 || !slices.ContainsFunc(tag.States, func(s api.TagState) bool { return s.ID == n.Estados[i].StateID }) {
		return ""
	}
	return n.Estados[i].StateID
}

// columnasDe son las columnas de `tag` con las notas de `notas`, en el orden en que llegan.
func columnasDe(tag api.Tag, notas []Nota, sin string) []columnaTablero {
	cols := []columnaTablero{{Nombre: sin}}
	for _, s := range tag.States {
		if s.ID != "" {
			cols = append(cols, columnaTablero{Estado: s.ID, Nombre: strings.TrimSpace(s.Emoji + " " + s.Name), Color: s.Color})
		}
	}
	for _, n := range notas {
		e := estadoDe(n, tag)
		i := slices.IndexFunc(cols, func(c columnaTablero) bool { return c.Estado == e })
		cols[i].Notas = append(cols[i].Notas, n)
	}
	return cols
}

// conEstado son los estados de una nota con el de `tag` cambiado: son excluyentes dentro de la
// etiqueta. Vacío, se lo quita.
func conEstado(estados []api.NoteState, tag api.Tag, estado string) []api.NoteState {
	resto := slices.DeleteFunc(slices.Clone(estados), func(s api.NoteState) bool { return s.TagID == tag.ID })
	for _, s := range tag.States {
		if s.ID == estado && estado != "" {
			resto = append(resto, api.NoteState{TagID: tag.ID, TagName: tag.Name, StateID: s.ID, Name: s.Name, Emoji: s.Emoji, Color: s.Color})
		}
	}
	return resto
}

// tablero es la etiqueta con la que se está mirando el cuaderno, si se mira así.
func (p *Pantalla) tablero() (api.Tag, bool) {
	if p.vista != VistaCuaderno || p.activo.ID == "" || p.bloqueado || p.lote != nil || p.fueraDelTablero {
		return api.Tag{}, false
	}
	return p.etiqueta(p.recuerdos.tableros[p.activo.ID])
}

func (p *Pantalla) enTablero() bool { _, ok := p.tablero(); return ok }

func (p *Pantalla) etiqueta(id string) (api.Tag, bool) {
	i := slices.IndexFunc(p.etiquetas, func(t api.Tag) bool { return t.ID == id })
	if i < 0 {
		return api.Tag{}, false
	}
	return p.etiquetas[i], true
}

// etiquetaDeTablero es con la que se abre: la última de este cuaderno, o la primera.
func (p *Pantalla) etiquetaDeTablero() string {
	if tag, ok := p.etiqueta(p.recuerdos.tableros[p.activo.ID]); ok {
		return tag.ID
	}
	if len(p.etiquetas) == 0 {
		return ""
	}
	return p.etiquetas[0].ID
}

// Las medidas del tablero (TableroDeNotas.tsx).
var (
	anchoColumnaTablero = 18 * float32(tema.Rem) // w-72
	altoColumnaTablero  = 12 * float32(tema.Rem) // min-h-48
)

// parteColumnaTelefono es cuánto del ancho toma una columna en el teléfono: el resto deja
// asomar la siguiente (`max-sm:w-[min(82vw,18rem)]`).
const parteColumnaTelefono = 0.82

// arrastreNotas es lo que se mira mientras se arrastra una tarjeta.
type arrastreNotas struct {
	p        *Pantalla
	columnas []fyne.CanvasObject
	aros     []*canvas.Rectangle
	scroll   ui.AutoScrollArrastre
}

func (p *Pantalla) vistaTablero(tag api.Tag, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	nombres := make([]string, len(p.etiquetas))
	elegida := 0
	for i, x := range p.etiquetas {
		nombres[i] = x.Name
		if x.ID == tag.ID {
			elegida = i
		}
	}
	etiquetas := ui.NuevoSelector(nombres, func(i int) { p.verTablero(p.etiquetas[i].ID) }).Con(ui.CampoSM)
	etiquetas.Elegida, etiquetas.Rotulo = elegida, t("board.tag", nil)
	cerrar := ui.NuevoBoton(t("board.close", nil), func() { p.verTablero("") }).Con(ui.Fantasma, ui.TallaSM)

	cols := columnasDe(tag, p.lienzo.Notas, t("board.none", nil))
	ancho, margen := anchoColumnaTablero, tema.Espacio(6)
	if w := p.anchoVentana(); w < ui.CorteSM {
		ancho, margen = min(ancho, w*parteColumnaTelefono), tema.Espacio(4)
	}
	a := &arrastreNotas{p: p, columnas: make([]fyne.CanvasObject, len(cols)), aros: make([]*canvas.Rectangle, len(cols))}
	for i := range cols {
		a.columnas[i] = p.columnaDeTablero(a, tag, cols, i, ancho, v)
	}
	x := float32(0)
	if p.propia.lado != nil {
		x = p.propia.lado.X()
	}
	p.propia.lado = ui.NuevoDesplazaLado(container.New(filaColumnas{ancho: ancho}, a.columnas...), 0, func() fyne.Scrollable { return p.propia.scroll })
	p.propia.lado.Mostrar(x, 0)
	return p.desplazarPropia(container.New(ui.Margen{Izq: margen, Der: margen, Arr: tema.Espacio(4), Abj: tema.Espacio(4)},
		container.New(ui.Columna{Hueco: tema.Espacio(3)},
			container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 2, Partir: true, SaltoFila: tema.Espacio(2)}, etiquetas, cerrar),
			p.propia.lado)))
}

// filaColumnas las pone una al lado de otra, todas tan altas como la que más.
type filaColumnas struct{ ancho float32 }

func (f filaColumnas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	alto := altoColumnaTablero
	for _, o := range objs {
		alto = max(alto, altoDe(o, f.ancho))
	}
	n := float32(len(objs))
	return fyne.NewSize(n*f.ancho+max(n-1, 0)*tema.Espacio(3), alto)
}

func (f filaColumnas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for i, o := range objs {
		o.Move(fyne.NewPos(float32(i)*(f.ancho+tema.Espacio(3)), 0))
		o.Resize(fyne.NewSize(f.ancho, t.Height))
	}
}

// cajaTablero es la de una columna o una tarjeta, con su borde y su margen.
func cajaTablero(fondo color.NRGBA, radio, margen float32, v tema.Variante, dentro fyne.CanvasObject) fyne.CanvasObject {
	r := canvas.NewRectangle(fondo)
	r.CornerRadius, r.StrokeWidth, r.StrokeColor = radio, tema.Borde, tema.Color("border-subtle", v)
	m := margen + tema.Borde
	return container.NewStack(r, container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, dentro))
}

func (p *Pantalla) columnaDeTablero(a *arrastreNotas, tag api.Tag, cols []columnaTablero, i int, ancho float32, v tema.Variante) fyne.CanvasObject {
	c := cols[i]
	margen := tema.Espacio(3)
	interior := ancho - 2*(margen+tema.Borde)
	var cabeza []fyne.CanvasObject
	if c.Color != "" {
		cabeza = append(cabeza, punto(tema.Espacio(2.5), tonoO(c.Color, tema.Color("text-subtle", v))))
	}
	cabeza = append(cabeza, lineaTok(c.Nombre, tema.TextoSM, ui.SemiNegrita, "text", v),
		lineaTok(strconv.Itoa(len(c.Notas)), tema.TextoXS, ui.Medio, "text-muted", v))
	hijos := []fyne.CanvasObject{container.New(&filaElastica{hueco: tema.Espacio(2), elastico: len(cabeza) - 2}, cabeza...)}
	for _, n := range c.Notas {
		hijos = append(hijos, p.tarjetaDeTablero(a, tag, cols, i, n, interior, v))
	}
	if len(c.Notas) == 0 {
		hijos = append(hijos, container.NewStack(ui.NuevoBordeDiscontinuo(tema.Borde, tema.RadioMD, "border-subtle"),
			container.New(ui.Margen{Izq: margen, Arr: margen, Der: margen, Abj: margen},
				ui.NuevoParrafo(p.tr.T("board.empty", nil), tema.TextoSM, ui.Normal, "text-subtle", v).A(interior-2*margen))))
	}
	fondo := tema.Color("bg-subtle", v)
	fondo.A /= 2 // bg-bg-subtle/50
	aro := canvas.NewRectangle(color.NRGBA{})
	aro.StrokeColor, aro.StrokeWidth, aro.CornerRadius = tema.Color("indicator", v), tema.AnilloFoco, tema.RadioLG
	aro.Hide()
	a.aros[i] = aro
	return container.NewStack(cajaTablero(fondo, tema.RadioLG, margen, v, container.New(ui.Columna{Hueco: tema.Espacio(2)}, hijos...)), aro)
}

// tarjetaDeTablero es una nota: su título y cómo empieza, que la abren en el cuaderno, el asa y
// «⋯» con las otras columnas.
func (p *Pantalla) tarjetaDeTablero(a *arrastreNotas, tag api.Tag, cols []columnaTablero, col int, n Nota, ancho float32, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	nombre := cmp.Or(resumenNota(n.Titulo, n.Contenido, 80), t("note.untitled", nil))
	margen := tema.Espacio(2)
	interior := ancho - 2*(margen+tema.Borde)
	var asa *ui.AsaArrastre
	var menu *ui.BotonIcono
	if p.puedeEscribir() {
		rotulo := t("common.more", nil) + ": " + nombre
		menu = enVozBaja(ui.NuevoBotonIcono(iconos.Puntos, rotulo, func() {
			var el []fyne.CanvasObject
			for i, c := range cols {
				if i != col {
					el = append(el, ui.NuevoElementoMenu(t("board.moveTo", i18n.Vars{"name": c.Nombre}), iconos.Ninguno, func() { p.moverEnTablero(n, tag, c) }))
				}
			}
			m := ui.NuevoMenu(el...)
			m.Rotulo = rotulo
			m.Mostrar(menu)
		}))
		asa = a.asa(n, tag, cols, col, t("history.move", nil)+": "+nombre)
		asa.AlPulsar = menu.AlPulsar
		interior -= asa.MinSize().Width + menu.MinSize().Width + 2*tema.Espacio(1)
	}
	tinta := "text"
	if n.Terminada() {
		tinta = "text-muted"
	}
	titulo := ui.NuevoParrafo(nombre, tema.TextoSM, ui.Medio, tinta, v).A(interior).Recortado(3)
	titulo.Tachado = n.Terminada()
	texto := []fyne.CanvasObject{titulo}
	if s := principioDoc(n.Doc, 120); n.Titulo != "" && s != "" {
		texto = append(texto, ui.NuevoParrafo(s, tema.TextoXS, ui.Normal, "text-subtle", v).A(interior).Recortado(2))
	}
	abrir := ui.NuevaFilaPulsable(nombre, container.New(ui.Columna{}, texto...), func() { p.abrirDelTablero(n) })
	abrir.SinRelleno, abrir.Radio, abrir.AltoMinimo = true, tema.RadioSM, tema.TextoSM.Linea
	piezas := []fyne.CanvasObject{abrir}
	elastico := 0
	if menu != nil {
		piezas, elastico = []fyne.CanvasObject{asa, abrir, menu}, 1
	}
	return cajaTablero(tema.Color("surface", v), tema.RadioMD, margen, v,
		container.New(&filaElastica{hueco: tema.Espacio(1), elastico: elastico, arriba: true, encoger: true}, piezas...))
}

// abrirDelTablero enseña la nota en el cuaderno, que se sigue mirando como tablero la próxima vez.
func (p *Pantalla) abrirDelTablero(n Nota) {
	p.lienzo.Seleccionada, p.llegada, p.fueraDelTablero = n.ID, n.ID, true
	p.Repintar()
}

func (p *Pantalla) moverEnTablero(n Nota, tag api.Tag, a columnaTablero) {
	if estadoDe(n, tag) == a.Estado {
		return
	}
	p.iniciar(func() { p.marcarEstado(n.ID, tag.ID, a.Estado) })
}

// columnaEn es la que está bajo esa posición de la ventana, o -1.
func (a *arrastreNotas) columnaEn(pos fyne.Position) int {
	dentro := func(o fyne.CanvasObject) bool {
		q, t := pos.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(o)), o.Size()
		return q.X >= 0 && q.Y >= 0 && q.X < t.Width && q.Y < t.Height
	}
	if a.p.propia.lado == nil || !dentro(a.p.propia.lado) {
		return -1
	}
	return slices.IndexFunc(a.columnas, dentro)
}

func (a *arrastreNotas) marcar(destino int) {
	for i, aro := range a.aros {
		aro.Hidden = i != destino
		aro.Refresh()
	}
}

func (a *arrastreNotas) asa(n Nota, tag api.Tag, cols []columnaTablero, col int, rotulo string) *ui.AsaArrastre {
	asa := ui.NuevaAsaArrastre(rotulo)
	asa.EnElRecorrido(false) // con el teclado se mueve desde «⋯»
	asa.Puede = func() bool { return a.p.enTablero() && a.p.puedeEscribir() }
	marcar := func(pos fyne.Position) {
		d := a.columnaEn(pos)
		if d == col {
			d = -1
		}
		a.marcar(d)
	}
	asa.AlArrastrar = func(pos fyne.Position) {
		marcar(pos)
		a.scroll.Actualizar(a.p.propia.scroll, pos, func(dx, dy float32) {
			a.p.propia.lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-dx, 0)})
			a.p.propia.scroll.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -dy)})
			marcar(pos)
		})
	}
	limpiar := func() { a.scroll.Parar(); a.marcar(-1) }
	asa.AlSoltar = func(pos fyne.Position) {
		d := a.columnaEn(pos)
		limpiar()
		if d >= 0 {
			a.p.moverEnTablero(n, tag, cols[d])
		}
	}
	asa.AlCancelar = limpiar
	return asa
}
