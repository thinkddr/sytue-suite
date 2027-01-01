// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

const (
	bordeMenuMovil             float32 = 24
	decidirGesto               float32 = 12
	abrirMenuMovil             float32 = 64
	cerrarMenuMovil            float32 = 48
	actualizarListaMovil       float32 = 72
	dominioGesto               float32 = 1.5
	ladoIndicadorRefresco      float32 = 36
	iconoIndicadorRefresco     float32 = 18
	recorridoIndicadorRefresco float32 = 52
)

// esperaMantener es cuánto hace falta mantener el dedo quieto para disparar la acción
// secundaria (selección múltiple en móvil), igual que `useLongPress.ts` en la web.
var esperaMantener = 450 * time.Millisecond

// MantenerDisponible permite a un control [fyne.SecondaryTappable] decir si ahora mismo
// admite pulsación larga en el móvil (por ejemplo, una foto o una tarjeta solo fuera del
// modo selección). Sin implementarlo, se entiende disponible.
type MantenerDisponible interface {
	MantenerDisponible() bool
}

// ConHijosGestos permite a un widget compuesto (bandejas, listas virtualizadas,
// historiales) exponer al árbitro de gestos móviles los hijos visibles por los que debe
// bajar; el recorrido recorta siempre al rectángulo del propio widget.
type ConHijosGestos interface {
	HijosGestos() []fyne.CanvasObject
}

// RefrescoLista describes a list that can be refreshed. Arriba reads its actual
// scroll offset; Puede also checks loading, selection, connectivity and lifetime.
// The callback is the app's existing refresh action and runs on the UI thread.
type RefrescoLista struct {
	Arriba, Puede func() bool
	Actualizar    func()
	// Revision changes on account, folder, filter or view changes. A gesture
	// started on a previous revision never refreshes its replacement.
	Revision func() uint64
}

// RevisionLista adapts an app's non-negative request sequence without allowing a
// negative or wrapped signed counter to become an unrelated unsigned revision.
func RevisionLista(sequence int) uint64 {
	if sequence < 0 {
		return 0
	}
	return uint64(sequence)
}

// RefrescarAlTirar marks a list without intercepting its rows, taps or scrolling.
// The mobile canvas arbitrates a single touch sequence before dispatching it.
// Desktop input and accessibility continue to use the original controls.
func RefrescarAlTirar(content fyne.CanvasObject, options *RefrescoLista) fyne.CanvasObject {
	if !esMovil() {
		return content
	}
	// The wrapper sizes its content but never places it. A list kept between repaints
	// still had the offset of its previous parent: an empty strip above it and its last
	// rows behind whatever comes below.
	content.Move(fyne.Position{})
	w := &listaActualizable{content: content, options: options}
	w.ExtendBaseWidget(w)
	return w
}

type listaActualizable struct {
	widget.BaseWidget
	content fyne.CanvasObject
	options *RefrescoLista
}

func (l *listaActualizable) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(l.content)
}

func (l *listaActualizable) disponible() bool {
	return l.Visible() && l.options != nil && l.options.Actualizar != nil && l.options.Arriba != nil && l.options.Arriba() &&
		(l.options.Puede == nil || l.options.Puede())
}

// raizGestos owns one filter per canvas. It is part of the content tree, never a
// transparent input overlay; it has no Touchable, Tappable or Draggable methods.
type raizGestos struct {
	widget.BaseWidget
	content     fyne.CanvasObject
	canvas      fyne.Canvas
	gestos      gestosMoviles
	primerPlano bool
}

func conGestosMoviles(content fyne.CanvasObject) fyne.CanvasObject {
	if !esMovil() {
		return content
	}
	w := &raizGestos{content: content, primerPlano: true}
	w.ExtendBaseWidget(w)
	return w
}

func (w *raizGestos) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	sombra := NuevaSombra(tema.SombraMD, ladoIndicadorRefresco/2)
	sombra.Objeto().Hide()
	disco := canvas.NewCircle(tema.Color("surface-raised", v))
	disco.StrokeColor = tema.Color("border", v)
	disco.StrokeWidth = tema.Borde
	disco.Hidden = true
	glifo := iconos.Trazo(iconos.Rotar, iconoIndicadorRefresco, "text-muted", v)
	glifo.Objeto().Hide()
	atras := iconos.Trazo(iconos.ChevronIzquierda, iconoIndicadorRefresco, "text-muted", v)
	atras.Objeto().Hide()
	r := &rendererGestos{
		WidgetRenderer: widget.NewSimpleRenderer(w.content),
		root:           w,
		sombra:         sombra,
		disco:          disco,
		glifo:          glifo,
		atras:          atras,
	}
	w.gestos.alIndicador = r.colocarIndicador
	return r
}

type rendererGestos struct {
	fyne.WidgetRenderer
	root   *raizGestos
	sombra *Sombra
	disco  *canvas.Circle
	// glifo es el de tirar para refrescar; atras, el de volver desde el borde.
	glifo, atras *iconos.Dibujo
}

func (r *rendererGestos) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.root.content, r.sombra.Objeto(), r.disco, r.glifo.Objeto(), r.atras.Objeto()}
}

// colocarIndicador lleva el disco con el dedo: baja desde arriba al tirar para refrescar y
// sale del borde izquierdo al volver.
func (r *rendererGestos) colocarIndicador() {
	g := &r.root.gestos
	refresca := g.capturado && g.clase == gestoActualizar && g.arrastreY > 0
	vuelve := g.capturado && g.clase == gestoAtras && g.arrastreX > 0
	if !refresca && !vuelve {
		if r.disco.Visible() {
			r.sombra.Objeto().Hide()
			r.disco.Hide()
			r.glifo.Objeto().Hide()
			r.atras.Objeto().Hide()
			canvas.Refresh(r.disco)
		}
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	t := r.root.Size()
	asoma := func(d float32) float32 {
		return float32(1-math.Exp(float64(-d/90)))*(recorridoIndicadorRefresco+ladoIndicadorRefresco) - ladoIndicadorRefresco
	}
	glifo, otro := r.glifo, r.atras
	pos, basta := fyne.NewPos((t.Width-ladoIndicadorRefresco)/2, asoma(g.arrastreY)), g.arrastreY >= actualizarListaMovil
	if vuelve {
		glifo, otro = r.atras, r.glifo
		y := g.inicio.Y - r.arriba() - ladoIndicadorRefresco/2
		pos, basta = fyne.NewPos(asoma(g.arrastreX), min(max(y, 0), t.Height-ladoIndicadorRefresco)), g.arrastreX >= abrirMenuMovil
	}
	tam := fyne.NewSize(ladoIndicadorRefresco, ladoIndicadorRefresco)
	r.disco.FillColor = tema.Color("surface-raised", v)
	r.disco.StrokeColor = tema.Color("border", v)
	r.disco.Move(pos)
	r.disco.Resize(tam)
	r.sombra.Ajustar(pos, tam, v)
	tinta := "text-muted"
	if basta {
		tinta = "primary-text"
	}
	glifo.Tenir(tinta, v)
	glifo.Colocar(pos.X+(ladoIndicadorRefresco-iconoIndicadorRefresco)/2, pos.Y+(ladoIndicadorRefresco-iconoIndicadorRefresco)/2, iconoIndicadorRefresco)
	r.sombra.Objeto().Show()
	r.disco.Show()
	glifo.Objeto().Show()
	otro.Objeto().Hide()
	r.disco.Refresh()
}

// arriba es dónde empieza la raíz dentro del lienzo, que es donde se miden los toques.
func (r *rendererGestos) arriba() float32 {
	c := r.root.canvas
	if c == nil {
		return 0
	}
	margen, _ := c.InteractiveArea()
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(r.root).Y + margen.Y
}

func (r *rendererGestos) Layout(size fyne.Size) {
	r.WidgetRenderer.Layout(size)
	r.colocarIndicador()
	w := r.root
	c := lienzoDe(w)
	if c == nil {
		return
	}
	if c == w.canvas {
		sincronizarExclusionMenuMovil(c)
		return
	}
	if !instalarGestosMoviles(c, &w.gestos) {
		return
	}
	w.canvas = c
	w.gestos.canvas = c
	sincronizarExclusionMenuMovil(c)
}

func instalarGestosMoviles(c fyne.Canvas, gestos *gestosMoviles) bool {
	filter, supported := c.(mobile.TouchFilterCanvas)
	if !supported {
		return false
	}
	filter.SetTouchFilter(gestos.filtrar)
	if observer, ok := c.(mobile.TouchObserverCanvas); ok {
		observer.SetTouchObserver(gestos.observarPulsacion)
	}
	return true
}

func (r *rendererGestos) Refresh() {
	r.WidgetRenderer.Refresh()
	r.colocarIndicador()
	sincronizarExclusionMenuMovil(r.root.canvas)
}

// Recompute from the live canvas content: a renderer belonging to an old app view
// must never restore Android's small menu exclusion after a dialog or detail opens.
func sincronizarExclusionMenuMovil(c fyne.Canvas) {
	if c == nil {
		return
	}
	root, ok := c.Content().(*raizGestos)
	available := ok && root.canvas == c && root.primerPlano && !root.gestos.bloqueado()
	if _, editing := c.Focused().(mobile.Keyboardable); editing {
		available = false
	}
	if available {
		a := armazonEn(root.content)
		// Con un «atrás» a la vista el borde es del sistema, que ya sabe volver.
		available = a != nil && menuPorGesto(a) && atrasVisible(c) == nil
	}
	actualizarExclusionGestos(c, available)
}

type claseGesto uint8

const (
	gestoPendiente claseGesto = iota
	gestoMenu
	gestoCerrarMenu
	gestoActualizar
	gestoAtras
	gestoMantener
)

type gestosMoviles struct {
	canvas            fyne.Canvas
	id                int
	inicio            fyne.Position
	hora              time.Time
	menu              *Armazon
	cierre            *Armazon
	atras             *vuelta
	lista             *listaActualizable
	mantener          fyne.SecondaryTappable
	mantenerReloj     *time.Timer
	secuencia         uint64
	clase             claseGesto
	revision          uint64
	arrastreX         float32 // lo recorrido al volver, para el indicador
	arrastreY         float32
	alIndicador       func()
	activo, capturado bool
	pulsado           pulsableMovil
	pulsadoID         int
	pulsadoInicio     fyne.Position
	arrastre          arrastreCancelable
	arrastreID        int
}

// El observador refleja el estado visual sin convertir los botones en Touchable: hacerlo
// impediría que un arrastre iniciado sobre ellos llegase al desplazador de la lista.
type pulsableMovil interface {
	fyne.CanvasObject
	pulsacionDisponible() bool
	pulsacionDePuntero(bool)
}

// Descarta la operación provisional antes del DragEnd con el que el driver cierra
// una cancelación del sistema. Es distinto de cancelar la edición de un campo.
type arrastreCancelable interface {
	fyne.Draggable
	CancelarArrastre()
}

func (g *gestosMoviles) soltarPulsacion() {
	if g.pulsado != nil {
		g.pulsado.pulsacionDePuntero(false)
		g.pulsado = nil
	}
}

func (g *gestosMoviles) observarInicio(e mobile.FilterEvent, resultado mobile.FilterResult) {
	g.soltarPulsacion()
	if g.arrastre != nil && g.arrastreID != e.ID {
		g.arrastre.CancelarArrastre()
	}
	g.arrastre = nil
	if resultado == mobile.FilterClaim {
		return
	}
	for _, v := range slices.Backward(e.Path) {
		if a, ok := v.(arrastreCancelable); ok && g.arrastre == nil {
			g.arrastre, g.arrastreID = a, e.ID
		}
		if b, ok := v.(pulsableMovil); ok && g.pulsado == nil && b.Visible() && b.pulsacionDisponible() {
			g.pulsado, g.pulsadoID, g.pulsadoInicio = b, e.ID, e.Position
			b.pulsacionDePuntero(true)
		}
	}
}

func (g *gestosMoviles) observarPulsacion(e mobile.FilterEvent, resultado mobile.FilterResult) {
	if e.Phase == mobile.FilterBegin {
		g.observarInicio(e, resultado)
		return
	}
	g.terminarArrastre(e)
	if g.pulsado == nil || e.ID != g.pulsadoID {
		return
	}
	dx, dy := e.Position.X-g.pulsadoInicio.X, e.Position.Y-g.pulsadoInicio.Y
	if e.Phase == mobile.FilterEnd || e.Phase == mobile.FilterCancel || resultado == mobile.FilterClaim ||
		dx*dx+dy*dy > decidirGesto*decidirGesto || !g.pulsado.Visible() || !g.pulsado.pulsacionDisponible() {
		g.soltarPulsacion()
	}
}

func (g *gestosMoviles) terminarArrastre(e mobile.FilterEvent) {
	if g.arrastre == nil || e.ID != g.arrastreID {
		return
	}
	if e.Phase == mobile.FilterCancel {
		g.arrastre.CancelarArrastre()
	}
	if e.Phase == mobile.FilterEnd || e.Phase == mobile.FilterCancel {
		g.arrastre = nil
	}
}

func (g *gestosMoviles) actualizarIndicador(dy float32) {
	nuevo := max(dy, 0)
	if g.arrastreY == nuevo {
		return
	}
	g.arrastreY = nuevo
	if g.alIndicador != nil {
		g.alIndicador()
	}
}

func (g *gestosMoviles) pararMantener() {
	g.secuencia++
	if g.mantenerReloj != nil {
		g.mantenerReloj.Stop()
		g.mantenerReloj = nil
	}
}

func (g *gestosMoviles) armarMantener() {
	if g.mantener == nil || esperaMantener <= 0 || fyne.CurrentApp() == nil {
		return
	}
	g.pararMantener()
	seq := g.secuencia
	g.mantenerReloj = time.AfterFunc(esperaMantener, func() {
		fyne.Do(func() { g.dispararMantener(seq) })
	})
}

func (g *gestosMoviles) dispararMantener(seq uint64) {
	if g.secuencia != seq {
		return
	}
	g.mantenerReloj = nil
	g.activarMantener()
}

// activarMantener dispara TappedSecondary sobre el objetivo mientras el dedo sigue apoyado
// y reclama la secuencia para que soltar el dedo no abra el elemento ni dispare otro gesto.
func (g *gestosMoviles) activarMantener() bool {
	if !g.activo || g.capturado || g.bloqueado() || g.listaCambiada() || g.mantener == nil {
		g.pararMantener()
		g.mantener = nil
		return false
	}
	co, ok := g.mantener.(fyne.CanvasObject)
	if !ok || !co.Visible() || objetivoMantener(co) == nil {
		g.pararMantener()
		g.mantener = nil
		return false
	}
	app := fyne.CurrentApp()
	if g.canvas != nil && app != nil {
		if cObj := app.Driver().CanvasForObject(co); cObj == nil || (cObj != g.canvas && cObj.Content() != g.canvas.Content()) {
			g.pararMantener()
			g.mantener = nil
			return false
		}
	}
	ev := &fyne.PointEvent{AbsolutePosition: g.inicio}
	if app != nil {
		margen := fyne.Position{}
		if g.canvas != nil {
			margen, _ = areaInteractivaLienzo(g.canvas)
		}
		ev.Position = g.inicio.Subtract(margen).Subtract(app.Driver().AbsolutePositionForObject(co))
	}
	target := g.mantener
	g.pararMantener()
	g.soltarPulsacion()
	g.mantener = nil
	g.menu, g.cierre, g.lista, g.atras = nil, nil, nil, nil
	g.clase = gestoMantener
	g.capturado = true
	target.TappedSecondary(ev)
	return true
}

func (g *gestosMoviles) cancelar() {
	g.pararMantener()
	g.soltarPulsacion()
	if g.arrastre != nil {
		g.arrastre.CancelarArrastre()
		g.arrastre = nil
	}
	menu, cierre := g.menu, g.cierre
	teniaIndicador := g.arrastreY > 0 || g.arrastreX > 0
	g.activo, g.capturado = false, false
	g.menu, g.cierre, g.lista, g.atras, g.mantener = nil, nil, nil, nil, nil
	g.clase = gestoPendiente
	g.arrastreX, g.arrastreY = 0, 0
	if teniaIndicador && g.alIndicador != nil {
		g.alIndicador()
	}
	if menu != nil && menu.arrastrandoCajon {
		menu.cancelarArrastreCajon()
	}
	if cierre != nil && cierre.arrastrandoCajon {
		cierre.cancelarArrastreCajon()
	}
}

func (g *gestosMoviles) bloqueado() bool {
	return g.canvas != nil && (g.canvas.Overlays().Top() != nil || dialogoArriba(g.canvas) != nil)
}

func (g *gestosMoviles) filtrar(e mobile.FilterEvent) mobile.FilterResult {
	switch e.Phase {
	case mobile.FilterBegin:
		return g.empezar(e)
	case mobile.FilterCancel:
		g.cancelar()
		return mobile.FilterPass
	case mobile.FilterMove, mobile.FilterEnd:
		if !g.activo || e.ID != g.id {
			return mobile.FilterPass
		}
		return g.seguir(e)
	}
	return mobile.FilterPass
}

func (g *gestosMoviles) empezar(e mobile.FilterEvent) mobile.FilterResult {
	sincronizarExclusionMenuMovil(g.canvas)
	g.cancelar()
	if g.bloqueado() || e.Position.X < 0 || e.Position.Y < 0 {
		return mobile.FilterPass
	}
	left := bordeIzquierdoLienzo(g.canvas)
	g.buscarAtras(e, left)
	edita, bloqueaLista := g.editando(), false
	if !edita {
		edita, bloqueaLista = g.recolectarObjetivos(e, left)
	}
	if edita {
		// Escribiendo, el borde solo vuelve: ni menú, ni refrescar, ni mantener.
		atras := g.atras
		g.cancelar()
		if atras == nil {
			return mobile.FilterPass
		}
		g.atras = atras
	}
	if bloqueaLista {
		g.lista = nil
	}
	if g.atras != nil {
		g.menu = nil
	}
	if g.menu == nil && g.cierre == nil && g.lista == nil && g.atras == nil && g.mantener == nil {
		return mobile.FilterPass
	}
	g.id, g.inicio, g.hora, g.activo = e.ID, e.Position, e.Time, true
	if g.lista != nil && g.lista.options.Revision != nil {
		g.revision = g.lista.options.Revision()
	}
	if g.mantener != nil {
		g.armarMantener()
	}
	return mobile.FilterDefer
}

func esControlDeEscritura(o fyne.CanvasObject) bool {
	switch o.(type) {
	case *Entrada, *AreaTexto, mobile.Keyboardable:
		return true
	}
	return false
}

func bloqueaRefrescoMovil(o fyne.CanvasObject) bool {
	switch o.(type) {
	case *BotonFlotante, *Aviso, *AsaArrastre:
		return true
	}
	return false
}

// MovilDePrueba hace que RefrescarAlTirar y la raíz de gestos se monten como en un
// teléfono en los guardianes de OTROS paquetes (el driver de pruebas es de escritorio);
// devuelve con qué volver a como estaba. Solo pruebas, como TactilDePrueba.
func MovilDePrueba(si bool) (restaurar func()) {
	antes := esMovil
	esMovil = func() bool { return si }
	return func() { esMovil = antes }
}

// TirarDePrueba pasa por el filtro de toques del teléfono un dedo que se apoya en `desde`
// (coordenadas del lienzo) y baja `dy`, y dice si el filtro lo tomó por tirar para
// refrescar; si pasó del umbral, ya llamó a `Actualizar`. Si no lo toma, el toque sigue
// hasta el control de debajo, que es lo que haría el driver. Solo pruebas, para los
// guardianes de OTROS paquetes, que no llegan a `gestosMoviles`.
func TirarDePrueba(c fyne.Canvas, desde fyne.Position, dy float32) bool {
	g := &gestosMoviles{canvas: c}
	t0 := time.Unix(100, 0)
	ev := func(f mobile.FilterPhase, y float32, ms int) mobile.FilterEvent {
		return mobile.FilterEvent{Phase: f, ID: 1, Position: fyne.NewPos(desde.X, desde.Y+y), Time: t0.Add(time.Duration(ms) * time.Millisecond)}
	}
	if g.filtrar(ev(mobile.FilterBegin, 0, 0)) == mobile.FilterPass {
		return false
	}
	defer g.cancelar()
	g.filtrar(ev(mobile.FilterMove, dy/2, 50))
	tomado := g.clase == gestoActualizar
	g.filtrar(ev(mobile.FilterEnd, dy, 100))
	return tomado
}

// MantenerDePrueba pasa por el filtro de toques del teléfono un dedo que se apoya en `en`
// (coordenadas del lienzo), se desplaza `desplazamiento` durante `espera` y se suelta;
// dice si el filtro lo tomó como pulsación larga (y ya llamó a TappedSecondary). Solo
// pruebas, para los guardianes de OTROS paquetes.
func MantenerDePrueba(c fyne.Canvas, en fyne.Position, espera time.Duration, desplazamiento fyne.Delta) bool {
	g := &gestosMoviles{canvas: c}
	t0 := time.Unix(100, 0)
	ev := func(f mobile.FilterPhase, dx, dy float32, dt time.Duration) mobile.FilterEvent {
		return mobile.FilterEvent{Phase: f, ID: 1, Position: fyne.NewPos(en.X+dx, en.Y+dy), Time: t0.Add(dt)}
	}
	if g.filtrar(ev(mobile.FilterBegin, 0, 0, 0)) == mobile.FilterPass {
		return false
	}
	defer g.cancelar()
	g.filtrar(ev(mobile.FilterMove, desplazamiento.DX, desplazamiento.DY, espera))
	tomado := g.capturado && g.clase == gestoMantener
	g.filtrar(ev(mobile.FilterEnd, desplazamiento.DX, desplazamiento.DY, espera+20*time.Millisecond))
	return tomado
}

func puntoEnObjeto(d fyne.Driver, o fyne.CanvasObject, punto, rMin, rMax fyne.Position) bool {
	if o == nil || !o.Visible() {
		return false
	}
	pos := d.AbsolutePositionForObject(o)
	tam := o.Size()
	x0, y0 := max(pos.X, rMin.X), max(pos.Y, rMin.Y)
	x1, y1 := min(pos.X+tam.Width, rMax.X), min(pos.Y+tam.Height, rMax.Y)
	return punto.X >= x0 && punto.X < x1 && punto.Y >= y0 && punto.Y < y1
}

func recortarObjeto(d fyne.Driver, o fyne.CanvasObject, rMin, rMax fyne.Position) (fyne.Position, fyne.Position) {
	pos := d.AbsolutePositionForObject(o)
	tam := o.Size()
	return fyne.NewPos(max(pos.X, rMin.X), max(pos.Y, rMin.Y)),
		fyne.NewPos(min(pos.X+tam.Width, rMax.X), min(pos.Y+tam.Height, rMax.Y))
}

func areaInteractivaLienzo(c fyne.Canvas) (fyne.Position, fyne.Size) {
	pos, tam := c.InteractiveArea()
	if tam.Width <= 0 || tam.Height <= 0 {
		return fyne.Position{}, c.Size()
	}
	return pos, tam
}

func objetivoMantener(o fyne.CanvasObject) fyne.SecondaryTappable {
	if o == nil || !o.Visible() || esControlDeEscritura(o) {
		return nil
	}
	if _, raw := o.(mobile.Touchable); raw {
		return nil
	}
	st, ok := o.(fyne.SecondaryTappable)
	if !ok {
		return nil
	}
	if m, ok := o.(MantenerDisponible); ok && !m.MantenerDisponible() {
		return nil
	}
	return st
}

func esInteractivoMovil(o fyne.CanvasObject) bool {
	if esControlDeEscritura(o) || bloqueaRefrescoMovil(o) {
		return true
	}
	switch o.(type) {
	case fyne.Tappable, fyne.Draggable, mobile.Touchable:
		return true
	}
	return false
}

func cubreMantenerMovil(o fyne.CanvasObject) bool {
	if esInteractivoMovil(o) {
		return true
	}
	if v, ok := o.(*canvas.Rectangle); ok && v.FillColor != nil {
		tam := v.Size()
		if tam.Width > 2 && tam.Height > 2 {
			_, _, _, a := v.FillColor.RGBA()
			return a > 0
		}
	}
	return false
}

// recolectarObjetivos combina `e.Path` con un recorrido del árbol visible del lienzo:
// en Fyne `touchPath` se queda solo con el último hermano visible que cubre el punto, de
// modo que las capas hermanas a pantalla completa (`CapaFlotante` del FAB y `PilaAvisos`
// sin avisos en ese punto) eclipsaban `*Armazon`, `*listaActualizable` y las filas o
// miniaturas con pulsación larga.
func (g *gestosMoviles) recolectarObjetivos(e mobile.FilterEvent, left float32) (edita, bloqueaLista bool) {
	var rutaMantener fyne.SecondaryTappable
	for _, object := range e.Path {
		if esControlDeEscritura(object) {
			return true, true
		}
		if bloqueaRefrescoMovil(object) {
			bloqueaLista = true
		}
		g.anotarObjetivo(object, e.Position.X, left)
		if st := objetivoMantener(object); st != nil {
			rutaMantener = st
		} else if esInteractivoMovil(object) {
			rutaMantener = nil
		}
	}
	g.mantener = rutaMantener
	if g.canvas == nil || g.canvas.Content() == nil {
		return false, bloqueaLista
	}
	app := fyne.CurrentApp()
	if app == nil {
		return false, bloqueaLista
	}
	margen, tam := areaInteractivaLienzo(g.canvas)
	r := &recorridoObjetivos{
		g:            g,
		d:            app.Driver(),
		pos:          e.Position.Subtract(margen),
		rawX:         e.Position.X,
		left:         left,
		ruta:         e.Path,
		rutaMantener: rutaMantener,
		mantener:     rutaMantener,
	}
	r.bloqueaLista = bloqueaLista
	r.recorrer(g.canvas.Content(), fyne.NewPos(0, 0), fyne.NewPos(tam.Width, tam.Height))
	g.mantener = r.mantener
	return r.edita, r.bloqueaLista
}

type recorridoObjetivos struct {
	g                   *gestosMoviles
	d                   fyne.Driver
	pos                 fyne.Position
	rawX                float32
	left                float32
	ruta                []fyne.CanvasObject
	rutaMantener        fyne.SecondaryTappable
	mantener            fyne.SecondaryTappable
	edita, bloqueaLista bool
}

func (r *recorridoObjetivos) recorrer(o fyne.CanvasObject, rMin, rMax fyne.Position) {
	if o == nil || !o.Visible() || r.edita {
		return
	}
	switch v := o.(type) {
	case *PilaAvisos:
		r.recorrerAvisos(v, rMin, rMax)
	case *BarraSuite:
		r.recorrerBarraSuite(v, rMin, rMax)
	case *Armazon:
		r.recorrerArmazon(v, rMin, rMax)
	case *Lateral, *listaActualizable, *container.Scroll, *container.Clip, *DesplazaLado, ConHijosGestos:
		r.recorrerRecortado(o, rMin, rMax)
	default:
		if hijos, contenedor := hijosDirectosGestos(o); contenedor {
			for _, h := range hijos {
				r.recorrer(h, rMin, rMax)
			}
			return
		}
		r.clasificarHoja(o, rMin, rMax)
	}
}

func (r *recorridoObjetivos) recorrerAvisos(v *PilaAvisos, rMin, rMax fyne.Position) {
	for _, h := range v.objetosAvisos() {
		if a, es := h.(*Aviso); es && puntoEnObjeto(r.d, a, r.pos, rMin, rMax) {
			r.bloqueaLista = true
			r.mantener = nil
		}
	}
}

func (r *recorridoObjetivos) recorrerBarraSuite(v *BarraSuite, rMin, rMax fyne.Position) {
	if v.buscador.panel != nil && v.buscador.panel.Visible() && puntoEnObjeto(r.d, v.buscador.panel, r.pos, rMin, rMax) {
		r.bloqueaLista = true
		r.mantener = nil
		return
	}
	if !puntoEnObjeto(r.d, v, r.pos, rMin, rMax) {
		return
	}
	if v.buscador.campo != nil && puntoEnObjeto(r.d, v.buscador.campo, r.pos, rMin, rMax) {
		r.edita, r.bloqueaLista, r.mantener = true, true, nil
		return
	}
	r.bloqueaLista = true
	r.mantener = nil
}

func (r *recorridoObjetivos) recorrerArmazon(v *Armazon, rMin, rMax fyne.Position) {
	if !puntoEnObjeto(r.d, v, r.pos, rMin, rMax) {
		return
	}
	r.g.anotarObjetivo(v, r.rawX, r.left)
	nMin, nMax := recortarObjeto(r.d, v, rMin, rMax)
	if v.CajonAbierto {
		r.recorrer(v.Menu, nMin, nMax)
		return
	}
	barra := v.BarraMovil
	if barra == nil && v.barra != nil {
		barra = v.barra
	}
	for _, h := range []fyne.CanvasObject{barra, v.Carril, v.Menu, v.Panel, v.Contenido} {
		r.recorrer(h, nMin, nMax)
	}
}

func (r *recorridoObjetivos) recorrerRecortado(o fyne.CanvasObject, rMin, rMax fyne.Position) {
	if !puntoEnObjeto(r.d, o, r.pos, rMin, rMax) {
		return
	}
	if l, es := o.(*listaActualizable); es && l.disponible() {
		r.g.lista = l
	}
	if st := objetivoMantener(o); st != nil {
		r.mantener = st
	}
	nMin, nMax := recortarObjeto(r.d, o, rMin, rMax)
	hijos, _ := hijosDirectosGestos(o)
	for _, h := range hijos {
		r.recorrer(h, nMin, nMax)
	}
}

func (r *recorridoObjetivos) clasificarHoja(o fyne.CanvasObject, rMin, rMax fyne.Position) {
	if !puntoEnObjeto(r.d, o, r.pos, rMin, rMax) {
		return
	}
	if esControlDeEscritura(o) {
		r.edita, r.bloqueaLista, r.mantener = true, true, nil
		return
	}
	if bloqueaRefrescoMovil(o) {
		r.bloqueaLista = true
	}
	if st := objetivoMantener(o); st != nil {
		if !enRutaTactil(r.ruta, o) || r.rutaMantener == st {
			r.mantener = st
		}
		return
	}
	if cubreMantenerMovil(o) && (r.mantener == nil || r.mantener != r.rutaMantener || !enRutaTactil(r.ruta, o)) {
		r.mantener = nil
	}
}

func hijosDirectosGestos(o fyne.CanvasObject) ([]fyne.CanvasObject, bool) {
	switch v := o.(type) {
	case *raizGestos:
		return []fyne.CanvasObject{v.content}, true
	case *Armazon:
		if v.CajonAbierto {
			return []fyne.CanvasObject{v.Menu}, true
		}
		return []fyne.CanvasObject{v.Carril, v.Menu, v.Panel, v.Contenido}, true
	case *Lateral:
		return []fyne.CanvasObject{v.Cabecera, v.Cuerpo, v.Pie}, true
	case *listaActualizable:
		return []fyne.CanvasObject{v.content}, true
	case *DesplazaLado:
		return []fyne.CanvasObject{v.Contenido}, true
	case *Pista:
		return []fyne.CanvasObject{v.Hijo}, true
	case *container.Scroll:
		return []fyne.CanvasObject{v.Content}, true
	case *container.Clip:
		return []fyne.CanvasObject{v.Content}, true
	case *container.Split:
		return []fyne.CanvasObject{v.Leading, v.Trailing}, true
	case *container.ThemeOverride:
		return []fyne.CanvasObject{v.Content}, true
	case *fyne.Container:
		return v.Objects, true
	case ConHijosGestos:
		return v.HijosGestos(), true
	case conHijos:
		return v.hijosDeCajon(), true
	}
	return nil, false
}

// editando dice si el teclado del teléfono está puesto.
func (g *gestosMoviles) editando() bool {
	if g.canvas == nil {
		return false
	}
	_, es := g.canvas.Focused().(mobile.Keyboardable)
	return es
}

func bordeIzquierdoLienzo(c fyne.Canvas) float32 {
	if c == nil {
		return 0
	}
	position, _ := c.InteractiveArea()
	return position.X
}

func (g *gestosMoviles) anotarObjetivo(object fyne.CanvasObject, posX, left float32) {
	if a, ok := object.(*Armazon); ok {
		if posX >= left && posX <= left+bordeMenuMovil && menuPorGesto(a) {
			g.menu = a
		} else if cierreMenuPorGesto(a) {
			g.cierre = a
		}
	}
	if list, ok := object.(*listaActualizable); ok && list.disponible() {
		g.lista = list
	}
}

func menuPorGesto(a *Armazon) bool {
	return a.Visible() && a.Menu != nil && !a.CajonAbierto && (!a.DetalleAbierto || a.MenuEnDetalle) &&
		(a.Size().Width < Estrecho || a.Carril != nil)
}

func cierreMenuPorGesto(a *Armazon) bool {
	return a.Visible() && a.Menu != nil && a.CajonAbierto &&
		(a.Size().Width < Estrecho || a.Carril != nil)
}

func (g *gestosMoviles) seguir(e mobile.FilterEvent) mobile.FilterResult {
	if g.capturado && g.clase == gestoMantener {
		if e.Phase == mobile.FilterEnd {
			g.cancelar()
		}
		return mobile.FilterClaim
	}
	if e.Phase == mobile.FilterEnd && !g.enLaMismaVista(e.Path) {
		g.cancelar()
		return mobile.FilterClaim
	}
	// Volver puede ir despacio: el disco dice en todo momento qué pasará al soltar.
	if g.bloqueado() || (g.clase != gestoAtras && !g.hora.IsZero() && e.Time.Sub(g.hora) > 2*time.Second) {
		return g.terminarSinAccion()
	}
	if g.listaCambiada() {
		g.cancelar()
		return mobile.FilterClaim
	}
	if !g.capturado {
		if result := g.decidir(e); result != mobile.FilterClaim {
			return result
		}
	}
	if e.Phase != mobile.FilterEnd {
		g.aplicarArrastre(e.Position)
		return mobile.FilterClaim
	}
	return g.soltar(e)
}

func (g *gestosMoviles) listaCambiada() bool {
	return g.lista != nil && g.lista.options.Revision != nil && g.lista.options.Revision() != g.revision
}

func (g *gestosMoviles) aplicarArrastre(pos fyne.Position) {
	dx, dy, _, _ := g.distancias(pos)
	switch g.clase {
	case gestoMenu:
		if g.menu != nil && menuPorGesto(g.menu) {
			g.menu.arrastrarAperturaCajon(dx)
		}
	case gestoCerrarMenu:
		if g.cierre != nil && cierreMenuPorGesto(g.cierre) {
			g.cierre.arrastrarCierreCajon(dx)
		}
	case gestoActualizar:
		if g.lista != nil && g.lista.disponible() {
			g.actualizarIndicador(dy)
		} else {
			g.actualizarIndicador(0)
		}
	case gestoAtras:
		g.arrastreX = max(dx, 0)
		if g.alIndicador != nil {
			g.alIndicador()
		}
	default:
	}
}

func (g *gestosMoviles) sigueEnVista(path []fyne.CanvasObject, expected fyne.CanvasObject) bool {
	if expected == nil {
		return false
	}
	if enRutaTactil(path, expected) {
		return true
	}
	return g.canvas != nil && objetoVisibleEnArbol(g.canvas.Content(), expected)
}

func objetoVisibleEnArbol(o, buscado fyne.CanvasObject) bool {
	if o == nil || !o.Visible() {
		return false
	}
	if o == buscado {
		return true
	}
	hijos, _ := hijosDirectosGestos(o)
	for _, h := range hijos {
		if objetoVisibleEnArbol(h, buscado) {
			return true
		}
	}
	return false
}

func (g *gestosMoviles) enLaMismaVista(path []fyne.CanvasObject) bool {
	return (g.menu == nil || g.sigueEnVista(path, g.menu)) &&
		(g.cierre == nil || g.sigueEnVista(path, g.cierre)) &&
		(g.atras == nil || g.atras.vigente()) &&
		(g.lista == nil || g.sigueEnVista(path, g.lista))
}

func (g *gestosMoviles) mantenerListo(e mobile.FilterEvent, x, y float32) bool {
	return g.mantener != nil && esperaMantener > 0 && !g.hora.IsZero() &&
		e.Time.Sub(g.hora) >= esperaMantener && x < decidirGesto && y < decidirGesto
}

func (g *gestosMoviles) gestoDeArrastre(dx, dy, x, y float32) (claseGesto, bool) {
	switch {
	case dx >= decidirGesto && x >= dominioGesto*y && g.atras != nil && g.atras.vigente():
		return gestoAtras, true
	case dx >= decidirGesto && x >= dominioGesto*y && g.menu != nil && menuPorGesto(g.menu):
		return gestoMenu, true
	case dx <= -decidirGesto && x >= dominioGesto*y && g.cierre != nil && cierreMenuPorGesto(g.cierre):
		return gestoCerrarMenu, true
	case dy >= decidirGesto && y >= dominioGesto*x && g.lista != nil && g.lista.disponible():
		return gestoActualizar, true
	default:
		return gestoPendiente, false
	}
}

func (g *gestosMoviles) decidir(e mobile.FilterEvent) mobile.FilterResult {
	dx, dy, x, y := g.distancias(e.Position)
	if g.mantenerListo(e, x, y) && g.activarMantener() {
		return mobile.FilterClaim
	}
	if clase, ok := g.gestoDeArrastre(dx, dy, x, y); ok {
		g.pararMantener()
		g.mantener = nil
		g.clase, g.capturado = clase, true
		if clase == gestoActualizar {
			g.actualizarIndicador(dy)
		}
		return mobile.FilterClaim
	}
	if x >= decidirGesto || y >= decidirGesto || e.Phase == mobile.FilterEnd {
		g.cancelar()
		return mobile.FilterPass
	}
	return mobile.FilterDefer
}

func (g *gestosMoviles) distancias(position fyne.Position) (dx, dy, x, y float32) {
	dx, dy = position.X-g.inicio.X, position.Y-g.inicio.Y
	x, y = float32(math.Abs(float64(dx))), float32(math.Abs(float64(dy)))
	return dx, dy, x, y
}

func (g *gestosMoviles) soltar(e mobile.FilterEvent) mobile.FilterResult {
	dx, dy, x, y := g.distancias(e.Position)
	menu, cierre, list, atras, kind := g.menu, g.cierre, g.lista, g.atras, g.clase
	sigueMenu := g.sigueEnVista(e.Path, menu)
	sigueCierre := g.sigueEnVista(e.Path, cierre)
	sigueLista := g.sigueEnVista(e.Path, list)
	teniaIndicador := g.arrastreY > 0 || g.arrastreX > 0
	g.pararMantener()
	g.activo, g.capturado = false, false
	g.menu, g.cierre, g.lista, g.atras, g.mantener = nil, nil, nil, nil, nil
	g.clase = gestoPendiente
	g.arrastreX, g.arrastreY = 0, 0
	if teniaIndicador && g.alIndicador != nil {
		g.alIndicador()
	}
	switch kind {
	case gestoMenu:
		soltarAperturaMenu(menu, dx, x, y, sigueMenu)
	case gestoCerrarMenu:
		soltarCierreMenu(cierre, dx, x, y, sigueCierre)
	case gestoActualizar:
		if dy >= actualizarListaMovil && y >= x && sigueLista && list.disponible() {
			list.options.Actualizar()
		}
	case gestoAtras:
		g.soltarAtras(atras, dx, x, y)
	default:
	}
	return mobile.FilterClaim
}

func soltarAperturaMenu(menu *Armazon, dx, x, y float32, enVista bool) {
	if menu == nil {
		return
	}
	if dx < abrirMenuMovil || x < dominioGesto*y || !enVista || !menuPorGesto(menu) {
		menu.cancelarArrastreCajon()
		return
	}
	// Use the existing button action so app-owned drawer state stays in sync.
	bar, ok := menu.barraMovil().(*BarraMovil)
	if !ok || bar.AlMenu == nil {
		menu.AbrirCajon()
		return
	}
	bar.AlMenu()
	if !menu.arrastrandoCajon {
		return
	}
	if !menu.CajonAbierto {
		menu.cancelarArrastreCajon()
		return
	}
	desde := menu.entrada
	menu.arrastrandoCajon = false
	if menu.AlCajon != nil {
		menu.AlCajon(true)
	}
	menu.animarHaciaAbierto(desde)
}

func soltarCierreMenu(cierre *Armazon, dx, x, y float32, enVista bool) {
	if cierre == nil {
		return
	}
	if -dx >= cerrarMenuMovil && x >= dominioGesto*y && enVista && cierreMenuPorGesto(cierre) {
		cierre.cerrarDesdeMando()
		return
	}
	cierre.cancelarArrastreCajon()
}

func enRutaTactil(path []fyne.CanvasObject, expected fyne.CanvasObject) bool {
	return slices.Contains(path, expected)
}

func (g *gestosMoviles) terminarSinAccion() mobile.FilterResult {
	claimed := g.capturado
	g.cancelar()
	if claimed {
		return mobile.FilterClaim
	}
	return mobile.FilterPass
}
