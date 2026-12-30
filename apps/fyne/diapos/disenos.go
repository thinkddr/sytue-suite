// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Las disposiciones de la presentación
//
// Son `slides/disenos.ts` y `DisenosBarra.tsx`. Una presentación que no las ha tocado usa las
// tres de serie y no las lleva en el modelo; la primera que se edita, se crea o se borra
// convierte la lista en suya (`master.layouts`), y desde ahí manda esa.

const (
	// MaxDisenos y maxMarcadores son MAX_LAYOUTS y MAX_PLACEHOLDERS.
	MaxDisenos    = 24
	maxMarcadores = 12
)

// Disenos son las disposiciones que se ofrecen (`layoutsOf`): las de la presentación o, si no
// lleva lista, las tres de serie.
func (m *Modelo) Disenos(t func(string) string) []Diseno {
	if m.Patron != nil && m.Patron.Disenos != nil {
		return m.Patron.Disenos
	}
	serie := make([]Diseno, len(Disposiciones))
	for i, d := range Disposiciones {
		serie[i] = Diseno{ID: d.ID, Nombre: t(d.Clave), Cajas: cajasDe(d.ID, t)}
	}
	return serie
}

// diseno es la disposición `id` de las que se ofrecen, o nil.
func (m *Modelo) diseno(id string, t func(string) string) *Diseno {
	ds := m.Disenos(t)
	if i := slices.IndexFunc(ds, func(d Diseno) bool { return d.ID == id }); i >= 0 {
		return &ds[i]
	}
	return nil
}

// hacerSuyos escribe en el modelo la lista que se ofrece, para poder cambiarla.
func (m *Modelo) hacerSuyos(t func(string) string) {
	ds := slices.Clone(m.Disenos(t))
	if m.Patron == nil {
		m.Patron = &Patron{Cajas: []Caja{}}
	}
	m.Patron.Disenos = ds
}

// marcadoresDe son los marcadores de una disposición con identificadores nuevos
// (`boxesFromLayout`).
func marcadoresDe(d Diseno) []Caja {
	cs := slices.Clone(d.Cajas)
	for i := range cs {
		cs[i].ID = uuid()
	}
	return cs
}

// disenoPorDefecto es `defaultNewLayoutId`: el de título y contenido; si se ha borrado, el de
// la diapositiva activa, el primero con dos marcadores o el que haya.
func (m *Modelo) disenoPorDefecto(activa int, t func(string) string) string {
	if m.diseno(DispTituloCuerpo, t) != nil {
		return DispTituloCuerpo
	}
	if m.valida(activa) && m.diseno(m.Diapos[activa].Diseno, t) != nil {
		return m.Diapos[activa].Diseno
	}
	ds := m.Disenos(t)
	if len(ds) == 0 {
		return ""
	}
	return ds[max(0, slices.IndexFunc(ds, func(d Diseno) bool { return len(d.Cajas) >= 2 }))].ID
}

// NuevaDiapoCon es `newSlide` con las disposiciones de la presentación: la diapositiva guarda
// cuál lleva. Con una que no existe, en blanco.
func (m *Modelo) NuevaDiapoCon(id string, t func(string) string) Diapo {
	d := m.diseno(id, t)
	if d == nil {
		return Diapo{ID: uuid(), Cajas: []Caja{}}
	}
	return Diapo{ID: uuid(), Cajas: marcadoresDe(*d), Diseno: d.ID}
}

// añadirDiseno es `addLayout`: el identificador del nuevo, o "" si ya hay MaxDisenos.
func (m *Modelo) añadirDiseno(d Diseno, t func(string) string) string {
	if len(m.Disenos(t)) >= MaxDisenos {
		return ""
	}
	m.hacerSuyos(t)
	for n := 1; ; n++ {
		d.ID = fmt.Sprintf("diseno-%d", n)
		if m.indiceDiseno(d.ID) < 0 {
			break
		}
	}
	d.Nombre = recortarNombre(d.Nombre)
	m.Patron.Disenos = append(m.Patron.Disenos, d)
	return d.ID
}

// NuevoDiseno es `newLayout`: título y contenido.
func (m *Modelo) NuevoDiseno(nombre string, t func(string) string) string {
	return m.añadirDiseno(Diseno{Nombre: nombre, Cajas: cajasDe(DispTituloCuerpo, t)}, t)
}

// DuplicarDiseno es `duplicateLayout`: la copia lleva sus marcadores, sus formas y sus líneas.
func (m *Modelo) DuplicarDiseno(id, nombre string, t func(string) string) string {
	d := m.diseno(id, t)
	if d == nil {
		return ""
	}
	copia := *d
	copia.Nombre, copia.Cajas = nombre, marcadoresDe(*d)
	copia.Decor, copia.Conectores = slices.Clone(d.Decor), slices.Clone(d.Conectores)
	return m.añadirDiseno(copia, t)
}

// RenombrarDiseno es `renameLayout`.
func (m *Modelo) RenombrarDiseno(id, nombre string) {
	if j := m.indiceDiseno(id); j >= 0 {
		m.Patron.Disenos[j].Nombre = recortarNombre(nombre)
	}
}

// QuitarDiseno es `deleteLayout`: las diapositivas que la llevaban se quedan sin ella y con su
// contenido. Sin ninguna queda la lista vacía, que no es lo mismo que no haberla tocado.
func (m *Modelo) QuitarDiseno(id string) {
	j := m.indiceDiseno(id)
	if j < 0 {
		return
	}
	m.Patron.Disenos = append([]Diseno{}, slices.Delete(slices.Clone(m.Patron.Disenos), j, j+1)...)
	for i := range m.Diapos {
		if m.Diapos[i].Diseno == id {
			m.Diapos[i].Diseno = ""
		}
	}
}

// ---- en el editor ----

// ElegirDiseno es `selectLayout`: pasa a editar esa disposición, o el patrón con "".
func (e *Editor) ElegirDiseno(id string) {
	if id != "" && e.m.indiceDiseno(id) < 0 {
		e.cambiar(func() { e.m.hacerSuyos(e.t) }, false)
	}
	if id != "" && e.m.indiceDiseno(id) < 0 {
		e.recomponer() // no ha dejado (el patrón está bloqueado): el selector vuelve a lo que hay
		return
	}
	e.EditarDiseno(id)
}

// crearDiseno añade una disposición con `f` y pasa a editarla.
func (e *Editor) crearDiseno(f func() string) {
	if e.ctx.SoloLectura {
		return
	}
	if len(e.m.Disenos(e.t)) >= MaxDisenos {
		e.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia,
			e.ctx.Traducir("slides.layout.tooMany", i18n.Vars{"max": MaxDisenos}), ""))
		return
	}
	id := ""
	e.cambiar(func() { id = f() }, false)
	if id != "" && e.m.indiceDiseno(id) >= 0 {
		e.EditarDiseno(id)
	}
}

// NuevaDisposicion y DuplicarDisposicion son «Nueva disposición» y «Duplicar».
func (e *Editor) NuevaDisposicion() {
	e.crearDiseno(func() string {
		n := len(e.m.Disenos(e.t)) + 1
		return e.m.NuevoDiseno(e.ctx.Traducir("slides.layout.newName", i18n.Vars{"n": n}), e.t)
	})
}

// DuplicarDisposicion copia la que se edita.
func (e *Editor) DuplicarDisposicion() {
	d := e.m.diseno(e.DisenoEditado(), e.t)
	if d == nil {
		return
	}
	id, nombre := d.ID, e.ctx.Traducir("slides.layout.copyName", i18n.Vars{"name": d.Nombre})
	e.crearDiseno(func() string { return e.m.DuplicarDiseno(id, nombre, e.t) })
}

// EliminarDisposicion borra la que se edita, tras preguntar, y vuelve al patrón.
func (e *Editor) EliminarDisposicion() {
	d := e.m.diseno(e.DisenoEditado(), e.t)
	if d == nil || e.ctx.SoloLectura {
		return
	}
	id := d.ID
	e.ctx.Confirmar(e.raiz, "slides.layout.delete", "slides.layout.deleteConfirm", true, func() {
		e.cambiar(func() { e.m.QuitarDiseno(id) }, false)
		if e.m.indiceDiseno(id) < 0 {
			e.diseno = ""
			e.sel, e.extra = "", nil
		}
		e.recomponer()
		e.refrescarCinta()
	}, editor.OpcionConfirmar{Vars: i18n.Vars{"name": cmp.Or(d.Nombre, d.ID)}})
}

// soloTextoEnDiseno es `bloqueadoPorDiseno`: en una disposición no entran gráficos, diagramas,
// medios ni conectores, que son de las diapositivas. Lo dice y devuelve true.
func (e *Editor) soloTextoEnDiseno() bool {
	if e.DisenoEditado() == "" {
		return false
	}
	e.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, e.t("slides.layout.onlyText"), ""))
	return true
}

// bandaPatron es lo que va bajo la mini-barra mientras se edita el patrón: `bg-selected
// border-b px-3 py-1 flex flex-wrap items-center justify-between gap-x-3 gap-y-1`, con el
// aviso, la barra de disposiciones y «Cerrar patrón».
type bandaPatron struct {
	widget.BaseWidget
	fila     *fyne.Container
	elegir   *editor.SelectorCinta
	nombre   *editor.CampoCorto // nil editando el patrón
	acciones []*editor.BotonPanel
	cerrar   *editor.BotonPanel
}

// claveBandaPatron es la forma de la banda: se rehace solo cuando cambia, para no quitarle el
// foco al nombre mientras se escribe.
func (e *Editor) claveBandaPatron() string {
	ds := e.m.Disenos(e.t)
	partes := make([]string, 0, 1+2*len(ds))
	partes = append(partes, fmt.Sprint(e.diseno, ":", e.ctx.SoloLectura, ":", e.variante()))
	for _, d := range ds {
		partes = append(partes, d.ID, d.Nombre)
	}
	return strings.Join(partes, "\x1f")
}

func (e *Editor) bandaDelPatron() *bandaPatron {
	if clave := e.claveBandaPatron(); e.banda == nil || clave != e.claveBanda {
		e.banda, e.claveBanda = e.nuevaBandaPatron(), clave
	}
	return e.banda
}

func (e *Editor) nuevaBandaPatron() *bandaPatron {
	ro, ds := e.ctx.SoloLectura, e.m.Disenos(e.t)
	boton := func(i iconos.Ed, clave string, inerte bool, f func()) *editor.BotonPanel {
		b := editor.NuevoBotonPanel(i, e.t(clave), e.t(clave), f)
		b.Contorno, b.Inerte = true, inerte
		return b
	}
	// Los campos van por variable, como en la web: el interpolador no vuelve a leer lo
	// que sustituye, así que «{n}» llega literal al rótulo.
	aviso := e.ctx.Traducir("slides.master.banner", i18n.Vars{"fieldN": "{n}", "fieldTotal": "{total}"})
	if e.diseno != "" {
		aviso = e.t("slides.layout.banner")
	}
	b := &bandaPatron{cerrar: boton(iconos.EdTic, "slides.master.close", false, e.CerrarPatron)}
	ops := make([]editor.Opcion, 0, 1+len(ds))
	ops = append(ops, editor.Opcion{Valor: "", Rotulo: e.t("slides.layout.master")})
	for _, d := range ds {
		ops = append(ops, editor.Opcion{Valor: d.ID, Rotulo: cmp.Or(d.Nombre, d.ID)})
	}
	b.elegir = e.selectorPanel(e.t("slides.layout.editing"), tema.Espacio(44), ops, e.diseno, false, e.ElegirDiseno)
	barra := []fyne.CanvasObject{editor.CampoRotulado(e.t("slides.layout.editing"), b.elegir)}
	lleno := ro || len(ds) >= MaxDisenos
	b.acciones = []*editor.BotonPanel{boton(iconos.EdMas, "slides.layout.new", lleno, e.NuevaDisposicion)}
	if id := e.diseno; id != "" {
		b.nombre = e.piezas().CampoCorto(e.t("slides.layout.name"), "", e.m.diseno(id, e.t).Nombre, tema.Espacio(40), false,
			func(s string) (string, bool) {
				s = recortarNombre(s)
				e.cambiarLigero("", func() { e.m.RenombrarDiseno(id, s) })
				b.renombrar(id, cmp.Or(s, id))
				e.claveBanda = e.claveBandaPatron()
				e.refrescarCinta() // «Disposición» la enseña con su nombre
				return s, true
			})
		barra = append(barra, b.nombre.Campo)
		b.acciones = append(b.acciones, boton(iconos.EdDiapoNueva, "slides.layout.duplicate", lleno, e.DuplicarDisposicion),
			boton(iconos.EdPapelera, "slides.layout.delete", ro, e.EliminarDisposicion))
	}
	for _, a := range b.acciones {
		barra = append(barra, a)
	}
	b.fila = container.New(ui.FilaAuto{Hueco: tema.Espacio(3), SaltoFila: tema.Espacio(1), Partir: true, Derecha: 1, Entre: true},
		ui.NuevoParrafo(aviso, tema.TextoXS, ui.Normal, "text", e.variante()).A(ui.Medir(aviso, tema.TextoXS, ui.Normal).Width),
		container.New(barraDisenos{ui.FilaAuto{Hueco: tema.Espacio(2), SaltoFila: tema.Espacio(1), Partir: true, Derecha: len(barra)}}, barra...),
		b.cerrar)
	b.ExtendBaseWidget(b)
	return b
}

// renombrar pone el nombre nuevo en el selector.
func (b *bandaPatron) renombrar(id, nombre string) {
	for i := range b.elegir.Opciones {
		if b.elegir.Opciones[i].Valor == id {
			b.elegir.Opciones[i].Rotulo = nombre
		}
	}
	b.elegir.Refresh()
}

// barraDisenos es la fila de DisenosBarra.tsx. Partida, [ui.FilaAuto] no pide ancho, y dentro
// de otra fila se quedaría sin sitio: aquí pide el de su contenido en una línea.
type barraDisenos struct{ ui.FilaAuto }

func (b barraDisenos) MinSize(objs []fyne.CanvasObject) fyne.Size {
	b.Partir = false
	return b.FilaAuto.MinSize(objs)
}

// alto es el de la banda con ese ancho: `py-1`, las filas que salgan y el borde.
func (b *bandaPatron) alto(ancho float32) float32 {
	return 2*tema.Espacio(1) + ui.AltoA(b.fila, max(ancho-2*tema.Espacio(3), 1)) + tema.Borde
}

func (b *bandaPatron) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	return fyne.NewSize(1, b.alto(b.Size().Width))
}

func (b *bandaPatron) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.New(rellenoBanda{}, ui.NuevoLiso("selected"), ui.NuevoLiso("border"), b.fila))
}

// rellenoBanda coloca el fondo, el borde de abajo y la fila con su `px-3 py-1`.
type rellenoBanda struct{}

func (rellenoBanda) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (rellenoBanda) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	objs[2].Move(fyne.NewPos(tema.Espacio(3), tema.Espacio(1)))
	objs[2].Resize(fyne.NewSize(max(t.Width-2*tema.Espacio(3), 1), max(t.Height-2*tema.Espacio(1)-tema.Borde, 0)))
}
