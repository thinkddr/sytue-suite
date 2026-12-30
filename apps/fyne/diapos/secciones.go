// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Secciones de una presentación, como `slides/secciones.ts` de la web: una sección es una
// marca (Diapo.Seccion, su nombre) en la diapositiva que la empieza y llega hasta la
// siguiente. Los casos que cumplen las dos están en
// `packages/office/test/vectores/diapos-secciones.json`.

// topeNombreSeccion es MAX_NOMBRE_SECCION.
const topeNombreSeccion = 200

// Seccion es un tramo de diapositivas; sin nombre, las de antes de la primera marca.
type Seccion struct {
	Nombre   string
	Desde, N int
}

// Secciones son las de la presentación, en orden; ninguna si no hay marcas.
func (m *Modelo) Secciones() []Seccion {
	var out []Seccion
	for i, d := range m.Diapos {
		if d.Seccion != "" || i == 0 {
			out = append(out, Seccion{Nombre: d.Seccion, Desde: i})
		}
		out[len(out)-1].N++
	}
	if len(out) == 1 && out[0].Nombre == "" {
		return nil
	}
	return out
}

func sinSeccion(d Diapo) Diapo {
	d.Seccion = ""
	return d
}

// quitarDiapo es `borrarDiapo`: si llevaba la marca, la hereda la siguiente de su sección.
func (m *Modelo) quitarDiapo(i int) Diapo {
	d := m.Diapos[i]
	m.Diapos = slices.Delete(m.Diapos, i, i+1)
	if i < len(m.Diapos) && m.Diapos[i].Seccion == "" {
		m.Diapos[i].Seccion = d.Seccion
	}
	return d
}

// seccionDe es el nombre de la sección en la que está la diapositiva `i`; "" si en ninguna con nombre.
func seccionDe(ds []Diapo, i int) string {
	for ; i >= 0; i-- {
		if ds[i].Seccion != "" {
			return ds[i].Seccion
		}
	}
	return ""
}

// insertarConSecciones es la función del mismo nombre de la web: mete `nuevas` —que ya traen la
// marca de su sección— en `pos`. Las de detrás siguen en la sección en la que estaban, y unirse a
// la de delante si se llama igual no abre otra.
func insertarConSecciones(ds []Diapo, pos int, nuevas []Diapo, predeterminada string) []Diapo {
	todas := slices.Insert(slices.Clone(ds), pos, nuevas...)
	if !slices.ContainsFunc(nuevas, func(d Diapo) bool { return d.Seccion != "" }) {
		return todas
	}
	fin := pos + len(nuevas)
	if fin < len(todas) && todas[fin].Seccion == "" {
		todas[fin].Seccion = cmp.Or(seccionDe(ds, pos-1), predeterminada)
	}
	todas[0].Seccion = cmp.Or(todas[0].Seccion, predeterminada)
	for _, i := range []int{fin, pos} {
		if i > 0 && i < len(todas) && todas[i].Seccion == seccionDe(todas, i-1) {
			todas[i].Seccion = ""
		}
	}
	return todas
}

// Mover es `reorderSlides`: lleva la diapositiva `desde` a la posición `hasta`. Entra en la
// sección de la que queda delante; delante de todas, o al principio de la SUYA, pasa a
// empezarla. Devuelve si ha cambiado algo.
func (m *Modelo) Mover(desde, hasta int) bool {
	if !m.valida(desde) || !m.valida(hasta) || desde == hasta {
		return false
	}
	suya := "" // la diapositiva que empieza su sección, si no es ella
	if m.Diapos[desde].Seccion == "" {
		for _, d := range m.Diapos[:desde] {
			if d.Seccion != "" {
				suya = d.ID
			}
		}
	}
	d := sinSeccion(m.quitarDiapo(desde))
	if hasta < len(m.Diapos) {
		if sig := &m.Diapos[hasta]; sig.Seccion != "" && (hasta == 0 || sig.ID == suya) {
			d.Seccion, sig.Seccion = sig.Seccion, ""
		}
	}
	m.Diapos = slices.Insert(m.Diapos, hasta, d)
	return true
}

// PonerSeccion es `ponerSeccion`: empieza (o renombra) una en la diapositiva `i`, y si es la
// primera que se añade deja las de delante en otra llamada `predeterminada`.
func (m *Modelo) PonerSeccion(i int, nombre, predeterminada string) {
	nombre = strings.TrimSpace(nombre)
	if r := []rune(nombre); len(r) > topeNombreSeccion {
		nombre = string(r[:topeNombreSeccion])
	}
	if nombre == "" || !m.valida(i) {
		return
	}
	if m.Diapos[0].Seccion == "" {
		m.Diapos[0].Seccion = predeterminada
	}
	m.Diapos[i].Seccion = nombre
}

// QuitarSeccion es `quitarSeccion`: une la que empieza en `i` a la anterior. La primera solo
// se quita si es la única.
func (m *Modelo) QuitarSeccion(i int) {
	if m.valida(i) && (i > 0 || len(m.Secciones()) <= 1) {
		m.Diapos[i].Seccion = ""
	}
}

// QuitarSecciones es `quitarSecciones`: las quita todas y deja las diapositivas.
func (m *Modelo) QuitarSecciones() {
	for i := range m.Diapos {
		m.Diapos[i].Seccion = ""
	}
}

// MoverSeccion es `moverSeccion`: sube (-1) o baja (1) entera la que empieza en `i`.
func (m *Modelo) MoverSeccion(i, paso int) {
	todas := m.Secciones()
	k := slices.IndexFunc(todas, func(s Seccion) bool { return s.Desde == i })
	if paso < 0 {
		k--
	}
	// Una sin nombre no puede ir detrás de otra: se uniría a ella.
	if k < 0 || k+1 >= len(todas) || todas[k].Nombre == "" {
		return
	}
	a, b := todas[k], todas[k+1]
	m.Diapos = slices.Concat(m.Diapos[:a.Desde], m.Diapos[b.Desde:b.Desde+b.N], m.Diapos[a.Desde:b.Desde], m.Diapos[b.Desde+b.N:])
}

// ---- en el editor ----

// seguir deja activa la diapositiva `id`, que ha podido cambiar de sitio.
func (e *Editor) seguir(id string) {
	e.activa = max(slices.IndexFunc(e.m.Diapos, func(d Diapo) bool { return d.ID == id }), 0)
}

// NombrarSeccion pregunta el nombre y empieza una sección en la diapositiva `i`, o cambia el
// de la que ya empieza ahí.
func (e *Editor) NombrarSeccion(i int) {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(e.raiz)
	if lienzo == nil || e.ctx.SoloLectura || e.patron || !e.m.valida(i) {
		return
	}
	valor := e.m.Diapos[i].Seccion
	if valor == "" {
		valor = e.t("slides.section.untitled")
	}
	d := ui.Pregunta(e.t("slides.section.name"), valor, e.t("ui.cancel"), e.t("ui.save"), e.t("ui.required"),
		func(nombre string) {
			e.cambiar(func() { e.m.PonerSeccion(i, nombre, e.t("slides.section.default")) }, true)
		})
	d.RotuloCerrar = e.t("ui.close")
	d.Mostrar(lienzo)
}

// menuSeccion son las acciones de la sección `k`, las del menú de su cabecera en la web.
func (e *Editor) menuSeccion(disparador fyne.CanvasObject, secciones []Seccion, k int) {
	i := secciones[k].Desde
	acciones := []struct {
		clave  string
		inerte bool
		hacer  func()
	}{
		{"tile.rename", false, func() { e.NombrarSeccion(i) }},
		{"common.moveUp", k == 0, func() { e.moverSeccion(i, -1) }},
		{"common.moveDown", k == len(secciones)-1, func() { e.moverSeccion(i, 1) }},
		{"slides.section.remove", k == 0 && len(secciones) > 1, func() { e.cambiar(func() { e.m.QuitarSeccion(i) }, true) }},
		{"slides.section.removeAll", false, func() { e.cambiar(e.m.QuitarSecciones, true) }},
	}
	objetos := make([]fyne.CanvasObject, 0, len(acciones))
	for _, a := range acciones {
		op := ui.NuevoElementoMenu(e.t(a.clave), iconos.Ninguno, a.hacer)
		op.Denso, op.Inerte = true, a.inerte
		objetos = append(objetos, op)
	}
	menu := ui.NuevoMenu(objetos...)
	menu.Rotulo = e.rotuloMenuSeccion(secciones[k])
	menu.Mostrar(disparador)
}

func (e *Editor) moverSeccion(i, paso int) {
	e.cambiar(func() {
		activa := e.m.Diapos[e.activa].ID
		e.m.MoverSeccion(i, paso)
		e.seguir(activa)
	}, true)
}

func (e *Editor) nombreSeccion(s Seccion) string {
	if s.Nombre == "" {
		return e.t("slides.section.default")
	}
	return s.Nombre
}

func (e *Editor) rotuloMenuSeccion(s Seccion) string {
	return e.ctx.Traducir("tile.more.label", i18n.Vars{"title": e.nombreSeccion(s)})
}

// ---- en el carril ----

// desplegarActiva despliega la sección de la activa cuando acaba de serlo.
func (c *carrilDiapos) desplegarActiva(secciones []Seccion) {
	ds := c.e.m.Diapos
	if c.e.activa >= len(ds) || ds[c.e.activa].ID == c.vista {
		return
	}
	c.vista = ds[c.e.activa].ID
	for _, s := range secciones {
		if c.e.activa >= s.Desde && c.e.activa < s.Desde+s.N {
			delete(c.plegadas, ds[s.Desde].ID)
		}
	}
}

func (c *carrilDiapos) cabecera(secciones []Seccion, k int, conMenu bool) *cabeceraSeccion {
	e, s := c.e, secciones[k]
	id := e.m.Diapos[s.Desde].ID
	h := &cabeceraSeccion{nombre: e.nombreSeccion(s), n: s.N, plegada: c.plegadas[id]}
	accion := "sheet.outline.collapse"
	if h.plegada {
		accion = "sheet.outline.expand"
	}
	h.Nombre = h.nombre + ", " + strconv.Itoa(s.N) + ". " + e.t(accion)
	h.AlPulsar = func() {
		if c.plegadas == nil {
			c.plegadas = map[string]bool{}
		}
		c.plegadas[id] = !c.plegadas[id]
		c.rehacer()
	}
	if conMenu {
		h.menu = editor.NuevoBotonCinta(iconos.Ed(0), e.rotuloMenuSeccion(s), nil)
		h.menu.Glifo, h.menu.LadoGlifo = iconos.TrazoConTinta(iconos.Puntos, 14, color.NRGBA{}), 14
		h.menu.AlPulsar = func() { e.menuSeccion(h.menu, secciones, k) }
	}
	h.ExtendBaseWidget(h)
	return h
}

// destino es el puesto de la miniatura más cercana a donde se suelta `m`.
func (c *carrilDiapos) destino(m *Miniatura, delta float32) int {
	eje := func(o fyne.CanvasObject) float32 {
		if c.tira {
			return o.Position().X
		}
		return o.Position().Y
	}
	hasta, cerca := m.Indice, max(delta, -delta)
	for _, o := range c.pila.Objects {
		if x, ok := o.(*Miniatura); ok {
			if d := eje(x) - eje(m) - delta; max(d, -d) < cerca {
				hasta, cerca = x.Indice, max(d, -d)
			}
		}
	}
	return hasta
}

// ---- la cabecera ----

// anchoSeccionTira es el `max-md:w-24` de la cabecera en la tira de un teléfono, y
// ladoChevronSeccion el `size-3` de su flecha.
var (
	anchoSeccionTira               = tema.Espacio(24)
	ladoChevronSeccion             = tema.Espacio(3)
	altoSeccion                    = tema.Espacio(7)
	_                  fyne.Widget = (*cabeceraSeccion)(nil)
)

// cabeceraSeccion es `CabeceraSeccion.tsx`: la flecha, el nombre recortado y cuántas
// diapositivas tiene; pulsarla la pliega, y el botón «…» abre su menú.
type cabeceraSeccion struct {
	ui.Pulsable

	nombre  string
	n       int
	plegada bool
	menu    *editor.BotonCinta // nil = solo lectura
}

func (h *cabeceraSeccion) MinSize() fyne.Size {
	h.ExtendBaseWidget(h)
	return fyne.NewSize(anchoSeccionTira, ui.SueloTactil(altoSeccion))
}

func (h *cabeceraSeccion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	flecha := iconos.EdChevronAbajo
	if h.plegada {
		flecha = iconos.EdChevronDer
	}
	tinta := tema.Color("text-muted", v)
	r := &cabeceraSeccionRenderer{
		h:      h,
		aro:    ui.NuevoAro(tema.RadioSM, ui.SinHueco, v).Abierto(),
		caja:   ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioSM),
		flecha: iconos.TrazoEdConTinta(flecha, ladoChevronSeccion, tinta),
		texto:  ui.Texto(h.nombre, tema.TextoXS, ui.Medio, tinta),
		cuenta: ui.Texto(strconv.Itoa(h.n), tema.Texto2XS, ui.Normal, tinta),
	}
	r.objetos = append(r.aro.Objetos(), r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.flecha.Objeto(), r.texto, r.cuenta)
	if h.menu != nil {
		r.objetos = append(r.objetos, h.menu)
	}
	r.Refresh()
	return r
}

type cabeceraSeccionRenderer struct {
	h             *cabeceraSeccion
	aro           *ui.Aro
	caja          *ui.Caja
	flecha        *iconos.Dibujo
	texto, cuenta *canvas.Text
	objetos       []fyne.CanvasObject
}

func (r *cabeceraSeccionRenderer) MinSize() fyne.Size           { return r.h.MinSize() }
func (r *cabeceraSeccionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *cabeceraSeccionRenderer) Destroy()                     {}

func (r *cabeceraSeccionRenderer) Layout(t fyne.Size) {
	p1 := tema.Espacio(1)
	ancho := t.Width
	if r.h.menu != nil {
		lado := min(r.h.menu.MinSize().Width, t.Width/2)
		ancho -= lado
		r.h.menu.Resize(fyne.NewSize(lado, t.Height))
		r.h.menu.Move(fyne.NewPos(ancho, 0))
	}
	r.aro.Colocar(fyne.NewSize(ancho, t.Height))
	r.caja.Redimensionar(fyne.NewSize(ancho, t.Height))
	r.flecha.Colocar(p1, (t.Height-ladoChevronSeccion)/2, ladoChevronSeccion)
	cuenta := r.cuenta.MinSize()
	r.cuenta.Move(fyne.NewPos(ancho-p1-cuenta.Width, (t.Height-cuenta.Height)/2))
	r.cuenta.Resize(cuenta)
	x := 2*p1 + ladoChevronSeccion
	cabe := max(ancho-2*p1-cuenta.Width-x, 0)
	ui.Truncar(r.texto, r.h.nombre, tema.TextoXS, ui.Medio, cabe)
	alto := r.texto.MinSize().Height
	r.texto.Move(fyne.NewPos(x, (t.Height-alto)/2))
	r.texto.Resize(fyne.NewSize(cabe, alto))
}

func (r *cabeceraSeccionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo, tinta := color.NRGBA{}, tema.Color("text-muted", v)
	if r.h.Encima() {
		fondo, tinta = tema.Color("bg-subtle", v), tema.Color("text", v)
	}
	r.caja.Pintar(fondo, color.NRGBA{})
	r.flecha.TenirCon(tinta)
	r.texto.Color, r.cuenta.Color = tinta, tinta
	r.aro.Pintar(v)
	r.aro.Ver(r.h.Enfocado())
	r.Layout(r.h.Size())
	r.texto.Refresh()
	r.cuenta.Refresh()
}
