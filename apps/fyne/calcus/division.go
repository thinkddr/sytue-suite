// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// # La ventana dividida (`split` de la hoja, `analisis.Division`)
//
// La rejilla de verdad —la que se edita, se arrastra y lee un lector de pantalla— es UNA, y está
// en el panel activo; los demás son su imagen: otra rejilla sobre el mismo libro, tapada por un
// velo que recoge lo que se le haga. Al pulsar en un velo, la rejilla se muda a ese panel y se
// lleva la pulsación, como en la web. Los de una misma columna van juntos a lo ancho y los de una
// misma fila, a lo alto; por dónde va cada uno es de quien mira y no se guarda.

// panelHoja es un trozo de la ventana: 0, el primero de su eje, y 1, el segundo.
type panelHoja struct{ x, y int }

// panelesPartidos son los que hay, por orden de lectura.
func panelesPartidos(d *analisis.Division) []panelHoja {
	out := []panelHoja{{}}
	if d == nil {
		return out
	}
	if d.X > 0 {
		out = append(out, panelHoja{x: 1})
	}
	if d.Y > 0 {
		for _, p := range slices.Clone(out) {
			out = append(out, panelHoja{p.x, 1})
		}
	}
	return out
}

// grosorCorte es lo que mide la barra entre dos paneles.
const grosorCorte float32 = 5

// ventanaPartida es por dónde va cada panel y lo que se pinta en ellos.
type ventanaPartida struct {
	marco *fyne.Container
	// elegido es el que se ha pulsado; puesto, donde está la rejilla.
	elegido, puesto panelHoja
	// vaX y vaY son por dónde va cada columna y cada fila de paneles, en px de la hoja.
	vaX, vaY [2]float32
	// marca dice de qué hoja y de qué celdas son.
	marca   string
	espejos map[panelHoja]*espejo
	cortes  [2]*corteVentana
	// deLaFormula es el panel donde se escribe una fórmula, mientras se señala en otro.
	deLaFormula *panelHoja
	ocupada     bool
}

// ---- el libro ----

// Division es la ventana dividida de la hoja activa, o nil. Lo inmovilizado manda.
func (l *Libro) Division() *analisis.Division {
	if h := l.h(); h.fijas == (Fijas{}) && h.division.Hay() {
		return h.division
	}
	return nil
}

// Dividir es el comando `split`: parte la ventana (nil la deja entera) y suelta lo inmovilizado.
func (l *Libro) Dividir(d *analisis.Division) {
	h := l.h()
	if h.fijas == (Fijas{}) && (d == h.division || d != nil && h.division != nil && *d == *h.division) {
		return
	}
	l.anotar()
	l.h().division, l.h().fijas = d, Fijas{}
}

// dividir atiende el comando: sin valor conmuta, por encima y a la izquierda de la celda activa;
// con él, `{"x": 200}` mueve un corte y `{"x": 0}` lo quita.
func (c *Lienzo) dividir(valor string) bool {
	antes := c.Libro.Division()
	if valor == "" {
		if antes != nil {
			c.Libro.Dividir(nil)
			return true
		}
		d := c.Rejilla.divisionAqui()
		if d == nil {
			return false
		}
		c.ventana.elegido = panelHoja{1, 1}
		c.Libro.Dividir(d)
		return true
	}
	todo := map[string]any{}
	if antes != nil {
		todo = map[string]any{"x": float64(antes.X), "col": float64(antes.Col), "y": float64(antes.Y), "row": float64(antes.Row)}
	}
	if json.Unmarshal([]byte(valor), &todo) != nil {
		return false
	}
	c.Libro.Dividir(analisis.SanearDivision(todo))
	return true
}

// divisionAqui es dónde parte «Dividir», según lo que se ve ahora.
func (r *Rejilla) divisionAqui() *analisis.Division {
	z := r.z()
	ox, oy := r.origen()
	return analisis.DivisionEn(r.sel.C, r.sel.F,
		ejeVisto(r.mapaCols(), r.desX, r.Size().Width/z-ox, MaxColumnas), ejeVisto(r.mapa(), r.desY, r.Size().Height/z-oy, MaxFilas))
}

func ejeVisto(e eje, corrido, visto float32, tope int) analisis.EjeVisto {
	k := e.puestoEn(corrido)
	out := analisis.EjeVisto{Desde: float64(e.inicio(k) - corrido), Visto: float64(visto)}
	for ; e.inicio(k)-corrido < visto && e.fila(k) < tope; k++ {
		out.Indices = append(out.Indices, e.fila(k))
		out.Medidas = append(out.Medidas, float64(e.inicio(k+1)-e.inicio(k)))
	}
	return out
}

// ---- los paneles en la ventana ----

// repartoPaneles es el del marco: la rejilla en su panel, sus imágenes en los demás y las barras.
type repartoPaneles struct{ lz *Lienzo }

func (r repartoPaneles) MinSize([]fyne.CanvasObject) fyne.Size { return r.lz.Rejilla.MinSize() }

func (r repartoPaneles) Layout(_ []fyne.CanvasObject, t fyne.Size) { r.lz.ponerPaneles(t) }

// alPrincipio deja la hoja en A1 y la rejilla en el primer panel: se ha abierto otra.
func (c *Lienzo) alPrincipio() {
	v := &c.ventana
	v.elegido, v.puesto, v.vaX, v.vaY, v.marca, v.deLaFormula = panelHoja{}, panelHoja{}, [2]float32{}, [2]float32{}, "", nil
	rj := c.Rejilla
	rj.desX, rj.desY, rj.sinNumeros, rj.sinLetras = 0, 0, false, false
}

// ponerPaneles lleva la rejilla a su panel, si ha cambiado, y pone al día los demás.
func (c *Lienzo) ponerPaneles(t fyne.Size) {
	v, rj := &c.ventana, c.Rejilla
	if v.ocupada {
		return
	}
	v.ocupada = true
	defer func() { v.ocupada = false }()
	d := c.Libro.Division()
	paneles := panelesPartidos(d)
	if d == nil {
		d = &analisis.Division{}
	}
	mudada := c.mudarRejilla(d)

	ox, oy := rj.origenEntero()
	x, y := c.corteDe(0, d.X, ox, t.Width), c.corteDe(1, d.Y, oy, t.Height)
	poner := func(o fyne.CanvasObject, p panelHoja) {
		pos, tam := fyne.NewPos(0, 0), t
		if d.X > 0 {
			pos.X, tam.Width = tramoDePanel(p.x, x, t.Width)
		}
		if d.Y > 0 {
			pos.Y, tam.Height = tramoDePanel(p.y, y, t.Height)
		}
		o.Move(pos)
		o.Resize(tam)
	}
	poner(rj, v.puesto)
	if mudada {
		rj.Refresh()
	}
	objetos := []fyne.CanvasObject{rj}
	for _, p := range paneles {
		if p == v.puesto {
			continue
		}
		e := v.espejos[p]
		if e == nil {
			e = nuevoEspejo(c, p)
			v.espejos[p] = e
		}
		poner(e.rj, p)
		poner(e.velo, p)
		e.copiar(rj, v.vaX[p.x], v.vaY[p.y])
		objetos = append(objetos, e.rj, e.velo)
	}
	for i, hay := range []bool{d.X > 0, d.Y > 0} {
		if hay {
			objetos = append(objetos, v.cortes[i].colocar(i == 1, []float32{x, y}[i], t, rj.SoloLectura)...)
		}
	}
	if !slices.Equal(objetos, v.marco.Objects) {
		v.marco.Objects = objetos
		v.marco.Refresh()
	}
}

// tramoDePanel es dónde empieza y lo que mide un panel, con el corte en `corte`.
func tramoDePanel(i int, corte, total float32) (pos, tam float32) {
	if i == 0 {
		return 0, corte
	}
	return corte + grosorCorte, max(total-corte-grosorCorte, 0)
}

// mudarRejilla la lleva por donde vaya el panel elegido, y al dividir o al abrir una hoja dividida
// pone los segundos en su celda. Devuelve si algo ha cambiado.
func (c *Lienzo) mudarRejilla(d *analisis.Division) bool {
	v, rj := &c.ventana, c.Rejilla
	aqui, marca := v.elegido, ""
	if d.X == 0 {
		aqui.x = 0
	}
	if d.Y == 0 {
		aqui.y = 0
	}
	if d.Hay() {
		marca = fmt.Sprint(c.Libro.Activa(), d.X > 0, d.Col, d.Y > 0, d.Row)
	}
	v.vaX[v.puesto.x], v.vaY[v.puesto.y] = rj.desX, rj.desY
	if aqui == v.puesto && marca == v.marca {
		return false
	}
	if marca != v.marca {
		v.vaX[1], v.vaY[1] = rj.mapaCols().borde(d.Col), rj.mapa().borde(d.Row)
	}
	v.puesto, v.marca = aqui, marca
	rj.desX, rj.desY = v.vaX[aqui.x], v.vaY[aqui.y]
	rj.sinNumeros, rj.sinLetras = aqui.x == 1, aqui.y == 1
	return true
}

// trasPintar copia lo que acaba de pintar la rejilla en los demás paneles.
func (c *Lienzo) trasPintar() {
	if v := &c.ventana; !v.ocupada && (len(v.marco.Objects) > 1 || c.Libro.Division() != nil) {
		c.ponerPaneles(v.marco.Size())
	}
}

// otroPanel es F6: el siguiente, o el anterior, dando la vuelta.
func (c *Lienzo) otroPanel(atras bool) {
	paneles, v := panelesPartidos(c.Libro.Division()), &c.ventana
	paso := 1
	if atras {
		paso = len(paneles) - 1
	}
	v.elegido = paneles[(slices.Index(paneles, v.puesto)+paso)%len(paneles)]
	c.trasPintar()
}

// traerRejilla la muda al panel `p`, que se ha pulsado. Con una fórmula que espera una
// referencia, señalar en otro panel no la cierra, y al acabarla se vuelve; cualquier otra cosa a
// medias se guarda, como al pulsar otra celda.
func (c *Lienzo) traerRejilla(p panelHoja) {
	v := &c.ventana
	switch {
	case c.fx == nil || !c.fx.listoParaSeñalar():
		c.guardarEdicion()
		v.deLaFormula = nil
	case v.deLaFormula == nil:
		de := v.puesto
		v.deLaFormula = &de
	}
	v.elegido = p
	c.trasPintar()
}

// volverALaFormula lleva la rejilla al panel de la celda, escrita ya su fórmula.
func (c *Lienzo) volverALaFormula() {
	v := &c.ventana
	if p := v.deLaFormula; p != nil {
		v.deLaFormula, v.elegido = nil, *p
		c.trasPintar()
	}
}

// correrPanel desplaza uno que no es el activo, y con él los de su columna y los de su fila.
func (c *Lienzo) correrPanel(e *espejo, dx, dy float32) {
	v, rj := &c.ventana, c.Rejilla
	e.rj.Desplazar(dx, dy)
	v.vaX[e.p.x], v.vaY[e.p.y] = e.rj.desX, e.rj.desY
	rj.desX, rj.desY = v.vaX[v.puesto.x], v.vaY[v.puesto.y]
	rj.Refresh()
}

// ---- la imagen de la hoja en un panel ----

// espejo es la hoja en un panel que no es el activo: solo se mira y se desplaza.
type espejo struct {
	lz   *Lienzo
	p    panelHoja
	rj   *Rejilla
	velo *velo
	// Sus propias tarjetas: las del lienzo están en el panel activo.
	juego juegoTarjetas
}

func nuevoEspejo(c *Lienzo, p panelHoja) *espejo {
	e := &espejo{lz: c, p: p, rj: NuevaRejilla(c.Libro), juego: nuevoJuegoTarjetas(true)}
	e.rj.espejo, e.rj.sinNumeros, e.rj.sinLetras = true, p.x == 1, p.y == 1
	e.rj.Flotantes = func(vw vista) []fyne.CanvasObject { return c.flotantesCon(vw, &e.juego) }
	e.velo = &velo{e: e}
	e.velo.ExtendBaseWidget(e.velo)
	return e
}

// copiar le da lo que se ve en la rejilla y la deja desplazada hasta (desX, desY).
func (e *espejo) copiar(de *Rejilla, desX, desY float32) {
	m := e.rj
	m.sel, m.ext, m.rangoSel, m.destRell = de.sel, de.ext, de.rangoSel, de.destRell
	m.resaltes, m.comentarios, m.resalteComentario = de.resaltes, de.comentarios, de.resalteComentario
	m.personal, m.rastreo, m.reparto, m.refsFx = de.personal, de.rastreo, de.reparto, de.refsFx
	m.medida, m.salto = de.medida, de.salto
	m.Zoom, m.SoloLectura, m.T = de.Zoom, de.SoloLectura, de.T
	m.escrito = nil
	if de.editando {
		texto := de.ed.Texto()
		m.escrito = &texto
	}
	m.crecer(desX, desY)
	m.desX, m.desY = clampF(desX, 0, m.maxDesX()), clampF(desY, 0, m.maxDesY())
	m.Refresh()
}

// velo tapa un espejo y recoge lo que se le haga. No se enfoca: a los paneles se va con F6.
type velo struct {
	widget.BaseWidget
	e *espejo
}

var (
	_ fyne.Tappable          = (*velo)(nil)
	_ fyne.SecondaryTappable = (*velo)(nil)
	_ fyne.Draggable         = (*velo)(nil)
	_ fyne.Scrollable        = (*velo)(nil)
	_ desktop.Mouseable      = (*velo)(nil)
	_ desktop.Hoverable      = (*velo)(nil)
	_ desktop.Cursorable     = (*velo)(nil)
)

func (v *velo) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(nil))
}

// MouseDown trae la rejilla y le da la pulsación. El soltar le llega ya a ella, que no la vio
// bajar: de ahí `porSoltar`.
func (v *velo) MouseDown(e *desktop.MouseEvent) {
	rj := v.e.lz.Rejilla
	v.e.lz.traerRejilla(v.e.p)
	rj.MouseDown(e)
	rj.porSoltar = true
}

func (*velo) MouseUp(*desktop.MouseEvent) {}

// Tapped es el toque con el dedo, que no trae MouseDown.
func (v *velo) Tapped(e *fyne.PointEvent) {
	v.e.lz.traerRejilla(v.e.p)
	v.e.lz.Rejilla.Tapped(e)
}

// TappedSecondary es la pulsación larga.
func (v *velo) TappedSecondary(e *fyne.PointEvent) {
	v.e.lz.traerRejilla(v.e.p)
	v.e.lz.Rejilla.TappedSecondary(e)
}

// Scrolled desplaza el panel sin traer la rejilla, como en Excel.
func (v *velo) Scrolled(e *fyne.ScrollEvent) {
	v.e.lz.correrPanel(v.e, -e.Scrolled.DX, -e.Scrolled.DY)
}

// Dragged lo desplaza con el dedo.
func (v *velo) Dragged(e *fyne.DragEvent) { v.e.lz.correrPanel(v.e, -e.Dragged.DX, -e.Dragged.DY) }

func (*velo) DragEnd() {}

// El puntero no pasa a lo de debajo, que no hace nada.
func (*velo) MouseIn(*desktop.MouseEvent)    {}
func (*velo) MouseMoved(*desktop.MouseEvent) {}
func (*velo) MouseOut()                      {}
func (*velo) Cursor() desktop.Cursor         { return desktop.CrosshairCursor }

// ---- las barras ----

// corteVentana es la barra entre dos paneles: se arrastra, se mueve con las flechas, y con Supr, con
// dos clics o al llevarla al borde se quita.
type corteVentana struct {
	barra *canvas.Rectangle
	asa   *ui.Separador
	// va es por dónde lo lleva el puntero, y tope, hasta dónde llega, en px de la pantalla sin las
	// cabeceras; donde, por dónde está.
	va              *float32
	donde, tope, cz float32
}

// corteDe es por dónde se parte el eje `i`, en px de la pantalla: `corte` si nadie lo está
// llevando, y siempre con sitio para el otro panel.
func (c *Lienzo) corteDe(i, corte int, cabeceras, total float32) float32 {
	if corte == 0 {
		return 0
	}
	k, z := c.ventana.cortes[i], c.Rejilla.z()
	if k == nil {
		k = c.nuevoCorte(i)
		c.ventana.cortes[i] = k
	}
	k.tope, k.cz, k.donde = max(total-cabeceras*z-grosorCorte, 0), z, float32(corte)*z
	if k.va != nil {
		k.donde = *k.va
	}
	k.asa.Paso = 24 * z
	return max(min(k.donde+cabeceras*z, total-analisis.PanelMin*z-grosorCorte), 0)
}

// colocar pone la barra; sin permiso para editar solo se ve.
func (k *corteVentana) colocar(tumbada bool, en float32, t fyne.Size, fija bool) []fyne.CanvasObject {
	k.barra.FillColor = tema.Color("border-strong", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	pos, tam := fyne.NewPos(en, 0), fyne.NewSize(grosorCorte, t.Height)
	agarre := ui.SueloTactil(ui.AnchoSeparadorPanel)
	posAsa, tamAsa := fyne.NewPos(en+(grosorCorte-agarre)/2, 0), fyne.NewSize(agarre, t.Height)
	if tumbada {
		pos, tam = fyne.NewPos(0, en), fyne.NewSize(t.Width, grosorCorte)
		posAsa, tamAsa = fyne.NewPos(0, en+(grosorCorte-agarre)/2), fyne.NewSize(t.Width, agarre)
	}
	k.barra.Move(pos)
	k.barra.Resize(tam)
	if fija {
		return []fyne.CanvasObject{k.barra}
	}
	k.asa.Move(posAsa)
	k.asa.Resize(tamAsa)
	return []fyne.CanvasObject{k.barra, k.asa}
}

func (c *Lienzo) nuevoCorte(i int) *corteVentana {
	k := &corteVentana{barra: canvas.NewRectangle(nil)}
	poner := func(px float32) {
		clave := "x"
		if i == 1 {
			clave = "y"
		}
		if px < analisis.PanelMin || px > k.tope/k.cz-analisis.PanelMin+0.5 {
			px = 0
		}
		c.Rejilla.mandar(CmdDividir, fmt.Sprintf(`{%q:%d}`, clave, int(math.Round(float64(px)))))
		if px == 0 {
			c.Rejilla.recuperarFoco()
		}
	}
	k.asa = ui.NuevoSeparador(c.t("pdf.view.split.bar", nil), func() float32 { return k.donde }, func(px float32) {
		px = clampF(px, 0, k.tope)
		if !k.asa.Arrastrando() { // con las flechas no se pierde el panel
			m := analisis.PanelMin * k.cz
			px = max(min(px, k.tope-m), m)
		}
		k.va = &px
		c.trasPintar()
	})
	k.asa.Tumbado = i == 1
	k.asa.AlSoltar = func() {
		if k.va != nil {
			px := *k.va / k.cz
			k.va = nil
			poner(px)
		}
	}
	k.asa.Restablecer = func() { k.va = nil; poner(0) }
	return k
}
