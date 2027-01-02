// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"reflect"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// dialogoPases es `PasesDialog.tsx`: elegir una presentación personalizada (o crearla), ponerle
// nombre, añadirle diapositivas, ordenarlas y presentarla. Trabaja sobre una copia: «Guardar» y
// «Presentar» la escriben de una vez, en un solo paso de deshacer.
type dialogoPases struct {
	e     *Editor
	dlg   *ui.Dialogo
	pases []Pase
	cual  int // la elegida; -1, ninguna

	arriba, columnas *fyne.Container
	// presentar y, en `mas`, ensayar y presentar con Cast: lo que se hace con la elegida.
	presentar *ui.Boton
	mas       []*ui.Boton
	// Lo que hay que enfocar tras un cambio: la fila y, por orden, sus botones; y los que hay.
	foco  *focoPase
	filas [][]*ui.BotonIcono
}

type focoPase struct {
	fila    int
	botones []int // subir, bajar, quitar
}

const (
	pasSubir = iota
	pasBajar
	pasQuitar
)

// altoListaPase es el `max-h-72` de las dos listas.
var altoListaPase = tema.Espacio(72)

// AbrirPases enseña el diálogo «Presentaciones personalizadas».
func (e *Editor) AbrirPases() {
	c := fyne.CurrentApp().Driver().CanvasForObject(e.raiz)
	if c == nil {
		return
	}
	e.TerminarEscritura()
	d := &dialogoPases{e: e, pases: slices.Clone(e.m.Pases), cual: 0}
	if len(d.pases) == 0 && !e.ctx.SoloLectura {
		d.pases = []Pase{d.nuevo()}
	}
	d.cual = min(d.cual, len(d.pases)-1)
	d.arriba, d.columnas = container.New(ui.Columna{Hueco: tema.Espacio(3)}), container.New(dosColumnas{hueco: tema.Espacio(3)})
	secundario := func(i iconos.Ed, clave string, f func(Pase)) {
		b := ui.NuevoBoton(e.t(clave), func() { d.usar(f) }).Con(ui.Secundario, ui.TallaSM)
		b.Glifo = iconos.TrazoEd(i, tema.Espacio(4), "text", e.variante())
		d.mas = append(d.mas, b)
	}
	secundario(iconos.EdCronometro, "slides.rehearse", func(p Pase) { e.EnsayarPase(p) })
	if e.hayCast() {
		secundario(iconos.EdEmitirCast, "slides.cast.present", func(p Pase) { e.presentarConCast(&p) })
	}
	mas := container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(d.mas), Partir: true, SaltoFila: tema.Espacio(2)})
	for _, b := range d.mas {
		mas.Add(b)
	}
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		ui.NuevoParrafo(e.t("slides.shows.intro"), tema.TextoSM, ui.Normal, "text-muted", e.variante()), d.arriba, d.columnas, mas)

	d.presentar = ui.NuevoBoton(e.t("slides.present"), func() { d.usar(func(p Pase) { e.PresentarPase(p) }) })
	botones := []fyne.CanvasObject{ui.NuevoBoton(e.t("action.cancel"), func() { d.dlg.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)}
	if e.ctx.SoloLectura {
		botones[0] = ui.NuevoBoton(e.t("action.close"), func() { d.dlg.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	} else {
		botones = append(botones, ui.NuevoBoton(e.t("action.save"), func() { d.guardar(); d.dlg.Cerrar() }).Con(ui.Secundario, ui.TallaMD))
	}
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, append(botones, d.presentar)...)
	d.dlg = ui.NuevoDialogo(e.t("slides.shows"), cuerpo).Con(ui.DialogoLG, pie)
	d.dlg.RotuloCerrar = e.t("ui.close")
	d.rehacer()
	d.dlg.Mostrar(c)
	e.pases = d
}

// usar guarda lo cambiado, cierra y presenta la elegida como diga `f`.
func (d *dialogoPases) usar(f func(Pase)) {
	if d.cual < 0 {
		return
	}
	id := d.pases[d.cual].ID
	d.guardar()
	d.dlg.Cerrar()
	for _, p := range d.pases {
		if p.ID == id {
			f(p)
		}
	}
}

func (d *dialogoPases) nuevo() Pase {
	return Pase{ID: uuid(), Nombre: nombreLibre(d.pases, d.nombreDeSerie)}
}

func (d *dialogoPases) nombreDeSerie(n int) string {
	return d.e.ctx.Traducir("slides.shows.defaultName", i18nVars{"n": n})
}

// numero es «Diapositiva 3».
func (d *dialogoPases) numero(i int) string {
	return d.e.ctx.Traducir("slides.number", i18nVars{"n": i + 1})
}

// guardar escribe la copia si cambia algo. Un pase sin nombre toma el de serie; sin
// diapositivas, no se guarda.
func (d *dialogoPases) guardar() {
	for i := range d.pases {
		if textoPlano(d.pases[i].Nombre) == "" {
			d.pases[i].Nombre = nombreLibre(d.pases, d.nombreDeSerie)
		}
	}
	d.pases = pasesValidos(d.pases)
	if !d.e.ctx.SoloLectura && !reflect.DeepEqual(d.pases, d.e.m.Pases) {
		d.e.cambiar(func() { d.e.m.PonerPases(d.pases) }, true)
	}
}

// rehacer repinta el diálogo entero: al elegir, crear o quitar un pase.
func (d *dialogoPases) rehacer() {
	e, ro := d.e, d.e.ctx.SoloLectura
	var fila []fyne.CanvasObject
	if len(d.pases) > 0 {
		nombres := make([]string, len(d.pases))
		for i, p := range d.pases {
			nombres[i] = p.Nombre
			if textoPlano(p.Nombre) == "" {
				nombres[i] = "—"
			}
		}
		s := ui.NuevoSelector(nombres, func(i int) { d.cual = i; d.rehacer() })
		s.Elegida, s.Rotulo = max(d.cual, 0), e.t("slides.shows")
		fila = append(fila, s)
	}
	if !ro {
		quitar := ui.NuevoBoton(e.t("action.removeItem"), func() {
			d.pases = slices.Delete(d.pases, d.cual, d.cual+1)
			d.cual = min(0, len(d.pases)-1)
			d.rehacer()
		}).Con(ui.Fantasma, ui.TallaMD)
		quitar.Inerte = d.cual < 0
		fila = append(fila, ui.NuevoBoton(e.t("slides.shows.new"), func() {
			d.pases = append(d.pases, d.nuevo())
			d.cual = len(d.pases) - 1
			d.rehacer()
		}).Con(ui.Secundario, ui.TallaMD), quitar)
	}
	d.arriba.Objects = []fyne.CanvasObject{container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(fila), Partir: true, SaltoFila: tema.Espacio(2)}, fila...)}
	if d.cual >= 0 && !ro {
		i := d.cual
		campo := ui.NuevaEntrada("")
		campo.PonerTexto(d.pases[i].Nombre)
		campo.AlCambiar(func(s string) { d.pases[i].Nombre = s })
		d.arriba.Objects = append(d.arriba.Objects, ui.GrupoCampo(e.t("common.name"), false, campo, "", ""))
	}
	d.listas()
}

// listas repinta las dos listas: todas las diapositivas y las del pase.
func (d *dialogoPases) listas() {
	e := d.e
	d.columnas.Objects = nil
	d.presentar.Inerte = true
	if d.cual >= 0 {
		suyas := e.m.indicesDePase(d.pases[d.cual])
		d.presentar.Inerte = len(suyas) == 0
		if !e.ctx.SoloLectura {
			todas := make([]fyne.CanvasObject, len(e.m.Diapos))
			for i := range e.m.Diapos {
				mas := d.boton(iconos.Mas, "action.add", i, func() {
					p := &d.pases[d.cual]
					p.Diapos = append(slices.Clone(p.Diapos), e.m.Diapos[i].ID)
					d.listas()
				})
				todas[i] = d.fila(i, mas)
			}
			d.columnas.Add(d.columna("slides.present.grid", d.lista(todas)))
		}
		d.columnas.Add(d.columna("slides.shows.order", d.orden(suyas)))
	}
	d.presentar.Refresh()
	for _, b := range d.mas {
		b.Inerte = d.presentar.Inerte
		b.Refresh()
	}
	d.columnas.Refresh()
	if d.dlg != nil {
		d.dlg.Recolocar()
	}
	d.enfocar()
}

// orden es la lista de las que se presentan, con sus botones.
func (d *dialogoPases) orden(suyas []int) fyne.CanvasObject {
	e := d.e
	if len(suyas) == 0 {
		return ui.NuevoParrafo(e.t("slides.shows.empty"), tema.TextoSM, ui.Normal, "text-muted", e.variante())
	}
	ids := make([]string, len(suyas))
	for k, i := range suyas {
		ids[k] = e.m.Diapos[i].ID
	}
	poner := func(nuevas []string, fila int, botones ...int) {
		d.pases[d.cual].Diapos = nuevas
		d.foco = &focoPase{fila: min(fila, len(nuevas)-1), botones: botones}
		d.listas()
	}
	filas := make([]fyne.CanvasObject, len(suyas))
	d.filas = nil
	for k, i := range suyas {
		if e.ctx.SoloLectura {
			filas[k] = d.fila(i)
			continue
		}
		subir := d.boton(iconos.ChevronArriba, "common.moveUp", i, func() { poner(moverEn(ids, k, -1), k-1, pasSubir, pasBajar) })
		bajar := d.boton(iconos.ChevronAbajo, "common.moveDown", i, func() { poner(moverEn(ids, k, 1), k+1, pasBajar, pasSubir) })
		quitar := d.boton(iconos.Cerrar, "action.removeItem", i, func() { poner(slices.Delete(slices.Clone(ids), k, k+1), k, pasQuitar) })
		subir.Inerte, bajar.Inerte = k == 0, k == len(suyas)-1
		d.filas = append(d.filas, []*ui.BotonIcono{subir, bajar, quitar})
		filas[k] = d.fila(i, d.filas[k]...)
	}
	return d.lista(filas)
}

// lista mete las filas en su desplazamiento.
func (d *dialogoPases) lista(filas []fyne.CanvasObject) fyne.CanvasObject {
	cuerpo := container.New(ui.Columna{}, filas...)
	s := container.NewVScroll(cuerpo)
	s.SetMinSize(fyne.NewSize(0, min(cuerpo.MinSize().Height, altoListaPase)))
	return s
}

func (d *dialogoPases) columna(clave string, o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, ui.NuevoRotulo(d.e.t(clave), tema.TextoSM, ui.SemiNegrita, "text"), o)
}

func (d *dialogoPases) boton(i iconos.Icono, clave string, diapo int, alPulsar func()) *ui.BotonIcono {
	return ui.NuevoBotonIcono(i, d.e.t(clave)+": "+d.numero(diapo), alPulsar)
}

// fila es una diapositiva: su número (tachado si está oculta), su miniatura, su título y los botones.
func (d *dialogoPases) fila(i int, botones ...*ui.BotonIcono) fyne.CanvasObject {
	e := d.e
	titulo := TituloCast(e.m.Diapos[i])
	if titulo == "" {
		titulo = d.numero(i)
	}
	num := ui.NuevoParrafo(strconv.Itoa(i+1), tema.TextoXS, ui.Normal, "text-muted", e.variante())
	num.Tachado = e.m.Diapos[i].EstaOculta()
	mini := NuevoLienzo(e.m, i)
	mini.Rotulo = func(c string) string { return e.t(c) }
	mini.Variante, mini.AlTema, mini.Escala = e.variante(), true, anchoMiniFila/AnchoEscenario
	fila := container.New(ui.Fila{})
	for _, b := range botones {
		fila.Add(b)
	}
	return container.New(filaDiapo{alto: anchoMiniFila / float32(e.m.Proporcion())}, ui.NuevoLiso("border"), num, mini,
		ui.NuevoParrafo(titulo, tema.TextoSM, ui.Normal, "text", e.variante()).Recortado(1), fila)
}

// anchoMiniFila es la miniatura de una fila; el alto, el que pida la proporción.
const anchoMiniFila = 72

// filaDiapo coloca la raya de abajo, el número, la miniatura, el título —lo que sobre— y los
// botones, a la derecha.
type filaDiapo struct{ alto float32 }

func (f filaDiapo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	b := objs[4].MinSize()
	return fyne.NewSize(tema.Espacio(24)+anchoMiniFila+b.Width, max(f.alto, b.Height)+tema.Espacio(3)+tema.Borde)
}

func (f filaDiapo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	x, hueco := float32(0), tema.Espacio(2)
	botones := objs[4].MinSize().Width
	poner := func(o fyne.CanvasObject, w, h float32) {
		o.Resize(fyne.NewSize(w, h))
		o.Move(fyne.NewPos(x, (t.Height-tema.Borde-h)/2))
		x += w + hueco
	}
	poner(objs[1], tema.Espacio(6), ui.AltoA(objs[1], tema.Espacio(6)))
	poner(objs[2], anchoMiniFila, f.alto)
	ancho := max(t.Width-x-hueco-botones, 0)
	poner(objs[3], ancho, ui.AltoA(objs[3], ancho))
	poner(objs[4], botones, objs[4].MinSize().Height)
}

// enfocar lleva el foco a la fila que se acaba de mover, o a la que ocupa el sitio de la quitada.
func (d *dialogoPases) enfocar() {
	f := d.foco
	d.foco = nil
	c := fyne.CurrentApp().Driver().CanvasForObject(d.columnas)
	if f == nil || c == nil || f.fila < 0 || f.fila >= len(d.filas) {
		return
	}
	for _, n := range f.botones {
		if b := d.filas[f.fila][n]; !b.Inerte {
			c.Focus(b)
			return
		}
	}
}

// dosColumnas reparte el ancho a partes iguales, o apila si no caben dos (`md:grid-cols-2`).
type dosColumnas struct{ hueco float32 }

func (c dosColumnas) partido(ancho float32, n int) bool { return n > 1 && ancho >= 560 }

func (c dosColumnas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if !c.partido(t.Width, len(objs)) {
		ui.Columna{Hueco: c.hueco}.Layout(objs, t)
		return
	}
	w := (t.Width - c.hueco*float32(len(objs)-1)) / float32(len(objs))
	for i, o := range objs {
		o.Resize(fyne.NewSize(w, t.Height))
		o.Move(fyne.NewPos(float32(i)*(w+c.hueco), 0))
	}
}

func (c dosColumnas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return ui.Columna{Hueco: c.hueco}.MinSize(objs)
}

// AltoCon es el alto con ese ancho (ui.AltoA).
func (c dosColumnas) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	if !c.partido(ancho, len(objs)) {
		return ui.Columna{Hueco: c.hueco}.AltoCon(objs, ancho)
	}
	w := (ancho - c.hueco*float32(len(objs)-1)) / float32(len(objs))
	var alto float32
	for _, o := range objs {
		alto = max(alto, ui.AltoA(o, w))
	}
	return alto
}
