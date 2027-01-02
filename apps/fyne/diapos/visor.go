// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image/color"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// Lo que se usa AL PRESENTAR además de pasar diapositivas: la cuadrícula para saltar a una
// (G), el lápiz (D, y E para borrarlo) y el ensayo que cronometra cada diapositiva. Es lo de
// `Presentation` y `CuadriculaPresentando` de la web.

// ---- cuadrícula ----

// Medidas de la cuadrícula: el hueco (y el margen) de 16, de dos a cinco columnas según el
// ancho, 1400 de tope y el `4.5rem` de abajo.
const (
	huecoCuadricula float32 = 16
	topeCuadricula  float32 = 1400
	columnaMinima   float32 = 240
)

// cuadricula son todas las diapositivas que se enseñan (las ocultas no), para saltar a una
// mientras se presenta. Las flechas van de miniatura en miniatura, Intro la abre y Escape la
// cierra; un clic en el hueco, también.
type cuadricula struct {
	widget.BaseWidget
	p        *Presentacion
	casillas []*casillaVisor
	elegida  int
	fondo    *canvas.Rectangle
	desliz   *container.Scroll
}

var _ fyne.Tappable = (*cuadricula)(nil)

func nuevaCuadricula(p *Presentacion) *cuadricula {
	c := &cuadricula{p: p, fondo: canvas.NewRectangle(tinta)}
	ocultas := Saltables(p.M.Diapos)
	objs := make([]fyne.CanvasObject, 0, len(p.M.Diapos))
	for i := range p.M.Diapos {
		if i < len(ocultas) && ocultas[i] {
			continue
		}
		if i == p.Diapo {
			c.elegida = len(c.casillas)
		}
		k := nuevaCasillaVisor(c, i)
		c.casillas = append(c.casillas, k)
		objs = append(objs, k)
	}
	c.desliz = container.NewVScroll(container.New(&repartoCuadricula{p: p}, objs...))
	c.ExtendBaseWidget(c)
	return c
}

// Tapped es el clic en el hueco.
func (c *cuadricula) Tapped(*fyne.PointEvent) { c.p.verCuadricula(false) }

// Tecla atiende la que es suya y dice si lo era.
func (c *cuadricula) Tecla(k fyne.KeyName) bool {
	switch k { //nolint:exhaustive // las demás se miran abajo
	case fyne.KeyEscape:
		c.p.verCuadricula(false)
		return true
	case fyne.KeyReturn, fyne.KeyEnter:
		c.abrir()
		return true
	case fyne.KeyPageUp, fyne.KeyPageDown, fyne.KeyBackspace:
		return true // no pasan de diapositiva con la cuadrícula delante
	}
	cajas := make([]ui.CajaRejilla, len(c.casillas))
	for i, o := range c.casillas {
		cajas[i] = ui.CajaRejilla{X: o.Position().X, Y: o.Position().Y, Ancho: o.Size().Width, Alto: o.Size().Height}
	}
	if a := ui.VecinoEnRejilla(cajas, c.elegida, k); a >= 0 {
		antes := c.elegida
		c.elegida = a
		c.casillas[antes].Refresh()
		c.casillas[a].Refresh()
		c.aLaVista()
	}
	return k == fyne.KeyRight || k == fyne.KeyLeft || k == fyne.KeyUp || k == fyne.KeyDown ||
		k == fyne.KeyHome || k == fyne.KeyEnd
}

func (c *cuadricula) abrir() {
	if c.elegida < len(c.casillas) {
		c.casillas[c.elegida].Tapped(nil)
	}
}

// aLaVista desplaza lo justo para que se vea la elegida.
func (c *cuadricula) aLaVista() {
	if c.elegida >= len(c.casillas) {
		return
	}
	o, alto := c.casillas[c.elegida], c.desliz.Size().Height
	y := o.Position().Y
	a := min(max(c.desliz.Offset.Y, y+o.Size().Height+huecoCuadricula-alto), max(y-huecoCuadricula, 0))
	if a != c.desliz.Offset.Y {
		c.desliz.Offset.Y = a
		c.desliz.Refresh()
	}
}

func (c *cuadricula) AccessibilityLabel() string             { return c.p.t("slides.present.grid", nil) }
func (c *cuadricula) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

func (c *cuadricula) CreateRenderer() fyne.WidgetRenderer { return &cuadriculaRenderer{c: c} }

type cuadriculaRenderer struct {
	c      *cuadricula
	puesta bool
}

func (r *cuadriculaRenderer) MinSize() fyne.Size { return fyne.NewSize(1, 1) }
func (r *cuadriculaRenderer) Destroy()           {}
func (r *cuadriculaRenderer) Refresh()           { canvas.Refresh(r.c) }
func (r *cuadriculaRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.c.fondo, r.c.desliz}
}

func (r *cuadriculaRenderer) Layout(t fyne.Size) {
	ui.FondoHastaElBorde(r.c, r.c.fondo, t)
	r.c.desliz.Resize(t)
	if !r.puesta && t.Height > 1 {
		r.puesta = true
		r.c.aLaVista() // se abre por la diapositiva en la que se está
	}
}

// repartoCuadricula son las columnas de la cuadrícula, centradas.
type repartoCuadricula struct {
	p     *Presentacion
	ancho float32
}

// medida es la casilla —la diapositiva y su número— y cuántas van por fila a ese ancho.
func (l *repartoCuadricula) medida(ancho float32) (cols int, casilla fyne.Size) {
	cols = min(max(int(ancho/columnaMinima), 2), 5)
	w := float32(math.Floor(float64((min(ancho, topeCuadricula) - 2*huecoCuadricula - float32(cols-1)*huecoCuadricula) / float32(cols))))
	w = max(w, 1)
	return cols, fyne.NewSize(w, w*l.p.M.AltoEscenario()/AnchoEscenario+tema.Espacio(1)+tema.TextoXS.Linea)
}

func (l *repartoCuadricula) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if l.ancho == 0 {
		return fyne.NewSize(1, 1)
	}
	cols, c := l.medida(l.ancho)
	filas := float32((len(objs) + cols - 1) / cols)
	return fyne.NewSize(1, huecoCuadricula+filas*(c.Height+huecoCuadricula)-huecoCuadricula+tema.Espacio(18))
}

func (l *repartoCuadricula) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.ancho = t.Width
	cols, c := l.medida(t.Width)
	x0 := (t.Width - float32(cols)*c.Width - float32(cols-1)*huecoCuadricula) / 2
	for i, o := range objs {
		o.Move(fyne.NewPos(x0+float32(i%cols)*(c.Width+huecoCuadricula),
			huecoCuadricula+float32(i/cols)*(c.Height+huecoCuadricula)))
		o.Resize(c)
	}
}

// casillaVisor es una diapositiva de la cuadrícula: entera, con sus animaciones hechas, y su
// número debajo. La actual lleva el acento alrededor.
type casillaVisor struct {
	widget.BaseWidget
	c      *cuadricula
	indice int
}

var (
	_ fyne.Tappable      = (*casillaVisor)(nil)
	_ desktop.Cursorable = (*casillaVisor)(nil)
)

func nuevaCasillaVisor(c *cuadricula, i int) *casillaVisor {
	k := &casillaVisor{c: c, indice: i}
	k.ExtendBaseWidget(k)
	return k
}

// Tapped salta a ella y cierra la cuadrícula.
func (k *casillaVisor) Tapped(*fyne.PointEvent) { k.c.p.saltar(k.indice) }

func (k *casillaVisor) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (k *casillaVisor) AccessibilityLabel() string {
	return k.c.p.t("slides.link.goTo", i18nVars{"n": k.indice + 1})
}
func (k *casillaVisor) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (k *casillaVisor) CreateRenderer() fyne.WidgetRenderer {
	p := k.c.p
	l := NuevoLienzo(p.M, k.indice)
	l.ConPasos, l.Paso, l.Radio = true, Pasos(p.M.Diapos[k.indice]), radioVistaPrevia
	l.Variante = tema.Oscuro
	l.Rotulo = func(c string) string { return p.t(c, nil) }
	r := &casillaVisorRenderer{
		k: k, lienzo: l,
		num:    ui.Texto(strconv.Itoa(k.indice+1), tema.TextoXS, ui.Normal, papel),
		actual: canvas.NewRectangle(color.Transparent),
		aro:    ui.NuevoAro(radioVistaPrevia, ui.SinHueco, tema.Oscuro),
	}
	r.actual.StrokeColor, r.actual.StrokeWidth = tema.Color("primary", tema.Oscuro), 3
	r.actual.CornerRadius = radioVistaPrevia + 5
	r.objetos = append(r.aro.Objetos(), r.actual, l, r.num)
	r.Refresh()
	return r
}

type casillaVisorRenderer struct {
	k       *casillaVisor
	lienzo  *Lienzo
	num     *canvas.Text
	actual  *canvas.Rectangle
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *casillaVisorRenderer) MinSize() fyne.Size           { return fyne.NewSize(1, 1) }
func (r *casillaVisorRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *casillaVisorRenderer) Destroy()                     {}

func (r *casillaVisorRenderer) Layout(t fyne.Size) {
	d := fyne.NewSize(t.Width, max(t.Height-tema.Espacio(1)-tema.TextoXS.Linea, 1))
	r.lienzo.Resize(d)
	r.aro.Colocar(d)
	// `outline: 3px` con `outline-offset: 2px`.
	r.actual.Move(fyne.NewPos(-5, -5))
	r.actual.Resize(d.Add(fyne.NewSquareSize(10)))
	ui.ColocarTexto(r.num, tema.TextoXS, (t.Width-ui.Medir(r.num.Text, tema.TextoXS, ui.Normal).Width)/2, t.Height-tema.TextoXS.Linea)
}

func (r *casillaVisorRenderer) Refresh() {
	c := r.k.c
	r.aro.Ver(c.elegida < len(c.casillas) && c.casillas[c.elegida] == r.k)
	r.actual.Hidden = r.k.indice != c.p.Diapo
	canvas.Refresh(r.k)
}

// verCuadricula abre o cierra la cuadrícula (G). Con la vista del moderador abierta sale en
// SU ventana (ver moderadorRenderer.Objects) y el público no la ve.
func (p *Presentacion) verCuadricula(abierta bool) {
	if abierta == (p.cuadricula != nil) {
		return
	}
	p.cuadricula, p.cifras = nil, ""
	if abierta {
		p.cuadricula = nuevaCuadricula(p)
	}
	p.voz.tapar()
	p.Refresh()
	p.anunciar()
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		c.Unfocus() // las flechas son de la cuadrícula, no del botón que la ha abierto
	}
}

func (p *Presentacion) alternarCuadricula() { p.verCuadricula(p.cuadricula == nil) }

// saltar va al principio de una diapositiva, y con eso la cuadrícula ha terminado.
func (p *Presentacion) saltar(diapo int) {
	p.verCuadricula(false)
	p.Ir(diapo, 0)
}

// ---- lápiz ----

// alternarLapiz coge o suelta el lápiz (D): se dibuja sobre la diapositiva y el clic deja de
// avanzar. Un puntero cada vez: apaga el láser.
func (p *Presentacion) alternarLapiz() {
	p.Lapiz = !p.Lapiz
	p.Laser, p.laserEn = false, nil
	p.Refresh()
}

// borrarTrazos borra lo dibujado en la diapositiva que se ve (E).
func (p *Presentacion) borrarTrazos() {
	delete(p.trazos, p.M.Diapos[p.Diapo].ID)
	p.Refresh()
}

func (p *Presentacion) hayTrazos() bool { return len(p.trazos[p.M.Diapos[p.Diapo].ID]) > 0 }

// capaLapiz es la hoja en la que se dibuja, del tamaño del escenario. Solo está puesta con el
// lápiz en la mano: sin él, lo dibujado se ve y el clic pasa a lo de debajo.
type capaLapiz struct {
	widget.BaseWidget
	p *Presentacion
	// dibujando es la diapositiva del trazo a medias: si se pasa a otra, allí empieza uno nuevo.
	dibujando string
}

var (
	_ fyne.Tappable      = (*capaLapiz)(nil)
	_ fyne.Draggable     = (*capaLapiz)(nil)
	_ desktop.Cursorable = (*capaLapiz)(nil)
)

func nuevaCapaLapiz(p *Presentacion) *capaLapiz {
	c := &capaLapiz{p: p}
	c.ExtendBaseWidget(c)
	return c
}

// enEscenario pasa un punto de la capa a px del escenario.
func (c *capaLapiz) enEscenario(p fyne.Position) fyne.Position {
	k := AnchoEscenario / max(c.Size().Width, 1)
	return fyne.NewPos(p.X*k, p.Y*k)
}

// Tapped es un toque sin mover: un punto.
func (c *capaLapiz) Tapped(e *fyne.PointEvent) { c.p.trazar(c.enEscenario(e.Position), true) }

// Dragged alarga el trazo, que empieza donde empezó el arrastre.
func (c *capaLapiz) Dragged(e *fyne.DragEvent) {
	if id := c.p.M.Diapos[c.p.Diapo].ID; c.dibujando != id {
		c.dibujando = id
		c.p.trazar(c.enEscenario(e.Position.SubtractXY(e.Dragged.DX, e.Dragged.DY)), true)
	}
	c.p.trazar(c.enEscenario(e.Position), false)
}

func (c *capaLapiz) DragEnd() { c.dibujando = "" }

func (c *capaLapiz) Cursor() desktop.Cursor { return desktop.CrosshairCursor }

func (c *capaLapiz) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// trazar apunta un punto en la diapositiva que se ve, en un trazo nuevo o en el último. Es de
// la sesión: no se guarda con la presentación.
func (p *Presentacion) trazar(pt fyne.Position, nuevo bool) {
	id := p.M.Diapos[p.Diapo].ID
	if p.trazos == nil {
		p.trazos = map[string][][]fyne.Position{}
	}
	suyos := p.trazos[id]
	if nuevo || len(suyos) == 0 {
		p.trazos[id] = append(suyos, []fyne.Position{pt})
	} else {
		suyos[len(suyos)-1] = append(suyos[len(suyos)-1], pt)
	}
	if p.r == nil {
		return
	}
	if nuevo {
		p.Refresh() // aparece el botón de borrar, y lo anterior se compone en una imagen
		return
	}
	p.r.alargar(suyos[len(suyos)-1])
	canvas.Refresh(p)
}

// svgTrazos son los trazos ya hechos, como los pinta la web.
func svgTrazos(trazos [][]fyne.Position, alto float32) []byte {
	var b strings.Builder
	figuras.CabeceraSVG(&b, float64(AnchoEscenario), float64(alto))
	rojo := hexDe(rojoLaser)
	for _, t := range trazos {
		if len(t) == 1 { // un punto: `oksvg` no pinta un camino sin largo
			b.WriteString(`<circle cx="` + n2(float64(t[0].X)) + `" cy="` + n2(float64(t[0].Y)) +
				`" r="` + n2(grosorLapiz/2.0) + `" fill="` + rojo + `"/>`)
			continue
		}
		b.WriteString(`<path d="` + caminoDeTrazo(t) + `" fill="none" stroke="` + rojo + `" stroke-width="` +
			n2(grosorLapiz) + `" stroke-linecap="round" stroke-linejoin="round"/>`)
	}
	b.WriteString("</svg>")
	return []byte(b.String())
}

// pintarTrazos compone los de la diapositiva: los terminados en una imagen, y el último como
// líneas sueltas, que son las que se alargan sin rehacer nada mientras se dibuja.
func (r *presentacionRenderer) pintarTrazos() {
	p := r.p
	r.tinta, r.vivo = nil, r.vivo[:0]
	suyos := p.trazos[p.M.Diapos[p.Diapo].ID]
	if len(suyos) == 0 {
		return
	}
	if hechos := suyos[:len(suyos)-1]; len(hechos) > 0 && r.escenario.Width > 1 {
		r.tinta = colocado(iconos.DeSVG(svgTrazos(hechos, p.M.AltoEscenario()), r.escenario), r.origen)
	}
	ultimo := suyos[len(suyos)-1]
	r.vivo = append(r.vivo, r.punto(ultimo[0]))
	for i := 2; i <= len(ultimo); i++ {
		r.alargar(ultimo[:i])
	}
}

func (r *presentacionRenderer) escalaEscenario() float32 { return r.escenario.Width / AnchoEscenario }

// punto es el remate redondo de un trazo, que hace también de unión entre dos tramos.
func (r *presentacionRenderer) punto(p fyne.Position) fyne.CanvasObject {
	k := r.escalaEscenario()
	lado := grosorLapiz * k
	c := canvas.NewCircle(rojoLaser)
	c.Resize(fyne.NewSquareSize(lado))
	c.Move(r.origen.AddXY(p.X*k-lado/2, p.Y*k-lado/2))
	return c
}

// alargar añade el último tramo del trazo que se está dibujando.
func (r *presentacionRenderer) alargar(trazo []fyne.Position) {
	n := len(trazo)
	if n < 2 {
		return
	}
	k := r.escalaEscenario()
	l := canvas.NewLine(rojoLaser)
	l.StrokeWidth = grosorLapiz * k
	l.Position1 = r.origen.AddXY(trazo[n-2].X*k, trazo[n-2].Y*k)
	l.Position2 = r.origen.AddXY(trazo[n-1].X*k, trazo[n-1].Y*k)
	r.vivo = append(r.vivo, l, r.punto(trazo[n-1]))
}

// ---- ensayo ----

// Ensayar cronometra cada diapositiva mientras se presenta, sin que nada avance solo, y al
// salir, por donde sea, entrega lo que ha estado cada una.
func (p *Presentacion) Ensayar(alAcabar func(map[string]time.Duration)) {
	ahora := p.reloj()
	p.ensayo = &Ensayo{ID: claveDeEnsayo(p.M.Diapos, p.Diapo), Desde: ahora}
	p.alEnsayar = alAcabar
	p.ArmarAvance() // para el que hubiera
	p.pararTic = cadaSegundo(func() {
		if p.r != nil {
			p.r.contar()
			canvas.Refresh(p)
		}
	})
	p.Refresh()
}

func (p *Presentacion) reloj() time.Time {
	if p.Ahora != nil {
		return p.Ahora()
	}
	return time.Now()
}

// terminar para los relojes y la voz, y entrega el ensayo, una sola vez: se sale con la tecla, con el
// botón o cerrando la ventana.
func (p *Presentacion) terminar() {
	if p.parar != nil {
		p.parar()
		p.parar = nil
	}
	p.espera = nil
	p.voz.callar()
	if p.ensayo == nil {
		return
	}
	e, entregar := p.ensayo.Pasar(p.ensayo.ID, p.reloj()), p.alEnsayar
	p.ensayo, p.alEnsayar = nil, nil
	p.pararTic()
	if entregar != nil {
		entregar(e.Lleva)
	}
}

// contar escribe lo que llevan la diapositiva y el ensayo entero.
func (r *presentacionRenderer) contar() {
	p := r.p
	if p.ensayo == nil {
		return
	}
	e := p.ensayo.Pasar(p.ensayo.ID, p.reloj())
	seg := func(d time.Duration) string { return Transcurrido(int(d / time.Second)) }
	r.cuenta.Text = p.t("slides.rehearse.now", i18nVars{"slide": seg(e.Lleva[e.ID]), "total": seg(e.Total())})
	r.cuenta.Refresh()
	m := ui.Medir(r.cuenta.Text, tema.TextoSM, ui.Normal)
	x, y := MargenBotonesVisor, MargenBotonesVisor
	r.papelCuenta.Move(fyne.NewPos(x, y))
	r.papelCuenta.Resize(fyne.NewSize(m.Width+2*tema.Espacio(2), tema.TextoSM.Linea+2*tema.Espacio(1)))
	ui.ColocarTexto(r.cuenta, tema.TextoSM, x+tema.Espacio(2), y+tema.Espacio(1))
}

// Ensayar abre la presentación desde el principio cronometrando cada diapositiva.
func (e *Editor) Ensayar() *Presentacion { return e.ensayar(e.m) }

func (e *Editor) ensayar(m *Modelo) *Presentacion {
	// Sin la voz grabada: se está cronometrando a quien habla.
	p := Presentar(m, m.primeraVisible(), false, e.Idioma, e.ctx.T, e.Almacen)
	p.Ensayar(e.guardarEnsayo)
	return p
}

// guardarEnsayo pregunta si se guardan los tiempos de un ensayo, y los escribe en un solo
// paso de deshacer. Uno de menos de un segundo es haber abierto y cerrado. Lo bloqueado para
// quien presenta se queda con sus tiempos; lo demás se guarda igual.
func (e *Editor) guardarEnsayo(lleva map[string]time.Duration) {
	total := Ensayo{Lleva: lleva}.Total()
	if e.ctx.SoloLectura || total < time.Second {
		return
	}
	e.ctx.Confirmar(e.zona, "action.save", "slides.rehearse.save", false, func() {
		suyas := tiemposPorDiapo(lleva)
		maps.DeleteFunc(suyas, func(id string, _ time.Duration) bool { return !e.autorizado() && e.m.DiapoBloqueada(id) })
		e.cambiar(func() { aplicarEnsayo(e.m.Diapos, suyas) }, true)
		e.refrescarCinta() // ya se puede elegir «con los tiempos ensayados»
	}, editor.OpcionConfirmar{
		Vars: i18nVars{"total": Transcurrido(int(total / time.Second))},
	})
}

// ---- enlaces ----

// mismasCajas dice si las capas pulsables que hay son ya las de `cajas`, para no quitarle el
// foco a una por repintar.
func mismasCajas(enlaces []*enlaceCaja, cajas []Caja) bool {
	return slices.EqualFunc(enlaces, cajas, func(e *enlaceCaja, c Caja) bool { return reflect.DeepEqual(e.caja, c) })
}
