// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Medidas del carril de miniaturas (§7.2 de SlidesCanvas.tsx). Van en PÍXELES y no en
// rem, y ese detalle costó dinero: lo de dentro se escala a THUMB_W píxeles, así que
// medir la caja en rem la ata al tamaño de letra de la raíz. Cuando la suite tenía 1 rem
// en 14 px, `w-40` daba 139 px y `w-32` 112, mientras el contenido
// seguía midiendo 128: cada miniatura recortaba 16 px de su lado derecho, medido en las
// tres ventanas de escritorio.
const (
	// THUMB_W.
	AnchoMiniatura float32 = 128
	// El carril: la miniatura más `p-2` a cada lado más el borde. La web lo escribe
	// como `THUMB_W + 32`.
	AnchoCarrilDiapos = AnchoMiniatura + 32
)

// Miniatura es una diapositiva del carril: se pulsa, se enfoca y se anuncia.
//
// Es un widget y no un contenedor porque tiene que hacer las tres cosas. El repartidor
// de eventos de Fyne solo desciende por contenedores y widgets, así que un árbol de
// primitivas sueltas es decorado mudo; y un `*fyne.Container` se anuncia siempre como
// «Container», que no es lo que tiene que oír quien navega con lector de pantalla.
type Miniatura struct {
	widget.BaseWidget

	M      *Modelo
	Indice int
	// Activa pinta el anillo de acento de 2 px que la web pone con `box-shadow`.
	Activa bool
	// AlElegir se llama al pulsarla o al activarla con Intro/Espacio.
	AlElegir func(int)
	// AlMover recibe el índice de destino con Ctrl/⌘+Mayús+↑/↓: reordenar sin ratón.
	// nil = el carril no se deja reordenar (solo lectura).
	AlMover func(hasta int)
	// Destino dice a qué puesto va al soltarla `delta` más allá, con lo que haya de por medio en
	// el carril. nil = solo miniaturas seguidas.
	Destino func(delta float32) int
	// AlAtajo recibe antes que nada los atajos con modificador y dice si eran suyos: los
	// del marco (Ctrl/⌘+P y el zoom), que con el foco aquí no le llegarían a la ventana.
	AlAtajo func(*desktop.CustomShortcut) bool
	// AlOcultar alterna «oculta al presentar» con Ctrl/⌘+Mayús+H, el atajo de
	// PowerPoint. nil = no se deja (solo lectura).
	AlOcultar func()
	// AlDuplicar duplica esta diapositiva con Ctrl/⌘+D, el atajo de PowerPoint y Slides.
	AlDuplicar func()
	// Rotulo traduce una clave del catálogo (para el nombre accesible).
	Rotulo func(clave string, n, total int) string
	// Horizontal indica que la miniatura va en la tira inferior del móvil, para que el
	// asa de reordenar (`grip`) mida el arrastre a lo largo del eje horizontal.
	Horizontal bool

	asa      *asaMiniatura
	enfocada bool
}

var (
	_ fyne.Widget       = (*Miniatura)(nil)
	_ fyne.Tappable     = (*Miniatura)(nil)
	_ fyne.Focusable    = (*Miniatura)(nil)
	_ fyne.Shortcutable = (*Miniatura)(nil)
	_ desktop.Hoverable = (*Miniatura)(nil)
)

// NuevaMiniatura crea la miniatura de la diapositiva `i`.
func NuevaMiniatura(m *Modelo, i int, alElegir func(int)) *Miniatura {
	t := &Miniatura{M: m, Indice: i, AlElegir: alElegir}
	t.asa = &asaMiniatura{t: t}
	t.asa.ExtendBaseWidget(t.asa)
	t.asa.Hide()
	t.ExtendBaseWidget(t)
	return t
}

// MedidaMiniatura es lo que ocupa: 128 de ancho y el alto que le toque por la
// proporción del lienzo (16:9 → 72, que es el `h-18` clásico).
func MedidaMiniatura(m *Modelo) fyne.Size {
	return fyne.NewSize(AnchoMiniatura, AnchoMiniatura*m.AltoEscenario()/AnchoEscenario)
}

func (t *Miniatura) Tapped(*fyne.PointEvent) { t.elegir() }

func (t *Miniatura) elegir() {
	if t.AlElegir != nil {
		t.AlElegir(t.Indice)
	}
}

func (t *Miniatura) MouseIn(*desktop.MouseEvent)    {}
func (t *Miniatura) MouseMoved(*desktop.MouseEvent) {}
func (t *Miniatura) MouseOut()                      {}

func (t *Miniatura) FocusGained() { t.enfocada = true; t.Refresh() }
func (t *Miniatura) FocusLost()   { t.enfocada = false; t.Refresh() }

// TypedRune activa con la barra espaciadora, como un `<button>`.
func (t *Miniatura) TypedRune(r rune) {
	if r == ' ' {
		t.elegir()
	}
}

// TypedKey activa con Intro.
func (t *Miniatura) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(t, e) { // Escape y «atrás» son del diálogo de encima
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		t.elegir()
	}
}

// TypedShortcut es el reordenado por teclado de la web: Ctrl (⌘ en Mac) + Mayús + ↑/↓
// lleva la diapositiva un puesto arriba o abajo. «El arrastre del carril no existe para
// quien navega con teclado, y el orden de las diapositivas no es un adorno».
func (t *Miniatura) TypedShortcut(s fyne.Shortcut) {
	c, ok := s.(*desktop.CustomShortcut)
	if ok && t.AlAtajo != nil && t.AlAtajo(c) {
		return
	}
	if ok && EsAtajoOcultar(c) {
		if t.AlOcultar != nil {
			t.AlOcultar()
		}
		return
	}
	if ok && EsAtajoDuplicar(c) {
		if t.AlDuplicar != nil {
			t.AlDuplicar()
		}
		return
	}
	if hasta := t.Indice + pasoDeDiapo(s); t.AlMover != nil && hasta != t.Indice && t.M.valida(hasta) {
		t.AlMover(hasta)
	}
}

// pasoDeDiapo es cuántos puestos pide mover la diapositiva esa combinación: Ctrl/⌘+Mayús y ↑
// (-1) o ↓ (1); 0 si es otra.
func pasoDeDiapo(s fyne.Shortcut) int {
	c, ok := s.(*desktop.CustomShortcut)
	if !ok || c.Modifier&fyne.KeyModifierShift == 0 ||
		c.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) == 0 {
		return 0
	}
	switch c.KeyName {
	case fyne.KeyUp:
		return -1
	case fyne.KeyDown:
		return 1
	default:
		return 0
	}
}

// AccessibilityLabel es el `aria-label` de la web: «Diapositiva {n} de {total}», y
// «…, oculta» si se salta al presentar.
func (t *Miniatura) AccessibilityLabel() string {
	clave := "slides.aria.slideOf"
	if t.oculta() {
		clave = "slides.aria.slideOfHidden"
	}
	if t.Rotulo == nil {
		return clave
	}
	s := t.Rotulo(clave, t.Indice+1, len(t.M.Diapos))
	if t.conVoz() {
		s += ". " + t.Rotulo("slides.narration.has", t.Indice+1, len(t.M.Diapos))
	}
	return s
}

// conVoz dice si su diapositiva lleva narración.
func (t *Miniatura) conVoz() bool {
	if t.Indice < 0 || t.Indice >= len(t.M.Diapos) {
		return false
	}
	_, ok := NarracionDe(t.M.Diapos[t.Indice])
	return ok
}

// oculta dice si su diapositiva se salta al presentar (la marca, no `Saltables`: en el
// carril se ve lo que hay marcado aunque estén todas).
func (t *Miniatura) oculta() bool {
	return t.Indice >= 0 && t.Indice < len(t.M.Diapos) && t.M.Diapos[t.Indice].EstaOculta()
}

// EsAtajoOcultar es `isHideSlideKey`: Ctrl (⌘ en Mac) + Mayús + H, sin Alt.
func EsAtajoOcultar(c *desktop.CustomShortcut) bool {
	return c.KeyName == fyne.KeyH && c.Modifier&fyne.KeyModifierShift != 0 &&
		c.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) != 0 &&
		c.Modifier&fyne.KeyModifierAlt == 0
}

// EsAtajoDuplicar es `esDuplicarDiapo`: Ctrl (⌘ en Mac) + D, sin Mayús ni Alt.
func EsAtajoDuplicar(c *desktop.CustomShortcut) bool {
	return c.KeyName == fyne.KeyD && c.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) != 0 &&
		c.Modifier&(fyne.KeyModifierShift|fyne.KeyModifierAlt) == 0
}

// atenuadoOculta es el `opacity-40` de la miniatura oculta: un velo del color del carril
// al 60 % deja ver la diapositiva al 40 %, que es lo que pinta la web.
const atenuadoOculta = 0.6

// AccessibilityRole es botón: elegir una diapositiva es una acción.
func (t *Miniatura) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// CreateRenderer compone la miniatura: la diapositiva escalada, el anillo de activa y
// el número. Los colores son los del tema EN VIGOR y se resuelven en Refresh: la
// miniatura guardaba la variante que le daba el editor al componer el carril, y al
// cambiar de tema en caliente el anillo, la placa del número y los marcadores de la
// diapositiva seguían en el anterior.
func (t *Miniatura) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	l := NuevoLienzo(t.M, t.Indice)
	l.AlTema = true
	l.AlinearDefecto = "center"
	// El número va en `text-2xs` sobre `bg-bg-subtle`, redondeado y con `leading-4`.
	placa := canvas.NewRectangle(tema.Color("bg-subtle", v))
	placa.CornerRadius = tema.RadioSM
	num := ui.Texto(strconv.Itoa(t.Indice+1), tema.Texto2XS, ui.Normal, tema.Color("text-muted", v))
	r := &miniaturaRenderer{
		t:      t,
		lienzo: l,
		// La web pinta el anillo con `box-shadow: 0 0 0 2px`, que va POR FUERA. `Aro`
		// es esa misma receta y ya la tiene medida.
		aro: ui.NuevoAroCon("primary", tema.RadioSM, 0, v),
		// Y las que no son la activa, `0 0 0 1px var(--sytue-border)`: sin él, una
		// diapositiva blanca sobre el carril blanco no se veía.
		contorno: canvas.NewRectangle(tema.Color("border", v)),
		velo:     canvas.NewRectangle(tokens.ConAlfa(tema.Color("surface", v), atenuadoOculta)),
		placa:    placa,
		num:      num,
		// `line-through` del número de una oculta: una raya de 1 px a media altura.
		tachon: canvas.NewRectangle(tema.Color("text-muted", v)),
		// Lleva voz: un altavoz en la esquina de abajo que deja libre el número.
		placaVoz: canvas.NewRectangle(tema.Color("surface", v)),
		altavoz:  iconos.TrazoEd(iconos.EdVolumen, LadoIconoAsaDiapo, "text-muted", v),
	}
	r.placaVoz.CornerRadius = tema.RadioSM
	// El aro va al PRINCIPIO: `foco.go` lo dice y aquí se ve — puesto detrás del
	// lienzo se ve el anillo de 2 px que sobresale; puesto delante, el rectángulo del
	// anillo TAPA la miniatura entera, que es lo que pasó la primera vez. El velo va
	// sobre el lienzo y bajo el número, que en la web no se atenúa.
	r.contorno.CornerRadius = tema.RadioSM + 1 // el radio de una sombra crece con su extensión
	r.objetos = append(append([]fyne.CanvasObject{r.contorno}, r.aro.Objetos()...), l, r.velo, placa, num, r.tachon, r.placaVoz, r.altavoz.Objeto())
	if t.asa != nil {
		r.objetos = append(r.objetos, t.asa)
	}
	r.Refresh()
	return r
}

type miniaturaRenderer struct {
	t        *Miniatura
	lienzo   *Lienzo
	aro      *ui.Aro
	contorno *canvas.Rectangle // el borde de 1 px por fuera, detrás del lienzo
	velo     *canvas.Rectangle
	placa    *canvas.Rectangle
	num      *canvas.Text
	tachon   *canvas.Rectangle
	placaVoz *canvas.Rectangle
	altavoz  *iconos.Dibujo
	objetos  []fyne.CanvasObject
}

func (r *miniaturaRenderer) MinSize() fyne.Size           { return MedidaMiniatura(r.t.M) }
func (r *miniaturaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *miniaturaRenderer) Destroy()                     {}

func (r *miniaturaRenderer) Layout(t fyne.Size) {
	r.lienzo.Resize(t)
	r.aro.Colocar(t)
	conAro := r.t.Activa || r.t.enfocada
	r.aro.Ver(conAro)
	// Detrás del lienzo, que es opaco: asoma 1 px por cada lado. Con el aro, sobra.
	r.contorno.Move(fyne.NewPos(-1, -1))
	r.contorno.Resize(fyne.NewSize(t.Width+2, t.Height+2))
	r.contorno.Hidden = conAro

	// `right-1 bottom-0.5`, con la caja de línea de `leading-4` (14 px) y `px-1`.
	const alto float32 = 14
	m := ui.Medir(r.num.Text, tema.Texto2XS, ui.Normal)
	ancho := m.Width + 2*tema.Espacio(1)
	x, y := t.Width-tema.Espacio(1)-ancho, t.Height-tema.Espacio(0.5)-alto
	r.placa.Resize(fyne.NewSize(ancho, alto))
	r.placa.Move(fyne.NewPos(x, y))
	ui.ColocarTexto(r.num, tema.Escalon{Tam: tema.Texto2XS.Tam, Linea: alto}, x+tema.Espacio(1), y)

	oculta := r.t.oculta()
	r.velo.Hidden, r.tachon.Hidden = !oculta, !oculta
	r.velo.Resize(t)
	r.tachon.Resize(fyne.NewSize(m.Width, 1))
	r.tachon.Move(fyne.NewPos(x+tema.Espacio(1), y+alto/2))

	// `bottom-1 left-1 h-5 w-5`, con el glifo de 14 centrado.
	lado := tema.Espacio(5)
	r.placaVoz.Hidden = !r.t.conVoz()
	r.altavoz.Ver(r.t.conVoz())
	r.placaVoz.Resize(fyne.NewSquareSize(lado))
	r.placaVoz.Move(fyne.NewPos(tema.Espacio(1), t.Height-tema.Espacio(1)-lado))
	r.altavoz.Colocar(tema.Espacio(1)+(lado-LadoIconoAsaDiapo)/2, t.Height-tema.Espacio(1)-(lado+LadoIconoAsaDiapo)/2, LadoIconoAsaDiapo)

	if r.t.asa != nil {
		mostrarAsa := len(r.t.M.Diapos) > 1 && r.t.AlMover != nil
		if mostrarAsa {
			r.t.asa.Show()
			tamAsa := MedidaAsaMiniatura()
			posAsa := fyne.NewPos(tema.Espacio(1), tema.Espacio(1))
			if ui.EsTactil() {
				posAsa = fyne.NewPos(0, 0)
			}
			r.t.asa.Move(posAsa)
			r.t.asa.Resize(tamAsa)
		} else {
			r.t.asa.Hide()
		}
	}
}

func (r *miniaturaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.lienzo.Variante != v {
		// Fyne refresca el lienzo antes que la miniatura cuando recorre el árbol, pero no
		// cuando se refresca ella sola: si su variante se ha quedado atrás, se rehace.
		r.lienzo.Refresh()
	}
	r.aro.Pintar(v)
	r.contorno.FillColor = tema.Color("border", v)
	r.contorno.Refresh()
	r.placa.FillColor = tema.Color("bg-subtle", v)
	r.num.Color = tema.Color("text-muted", v)
	r.velo.FillColor = tokens.ConAlfa(tema.Color("surface", v), atenuadoOculta)
	r.tachon.FillColor = r.num.Color
	r.placaVoz.FillColor = tema.Color("surface", v)
	r.altavoz.Tenir("text-muted", v)
	if r.t.asa != nil {
		r.t.asa.Refresh()
	}
	r.Layout(r.t.Size())
	canvas.Refresh(r.t)
}

// ---- asa de reordenar (`grip`) de la miniatura ----

// Medidas del asa de reordenar (`SlidesCanvas.tsx`): pastilla visual de 24×24 con el
// glifo `grip` de 14 px en `top-1 left-1`; en táctil la diana crece a 44×44.
var (
	LadoAsaMiniatura          = tema.Espacio(6)
	LadoIconoAsaDiapo float32 = 14
)

// MedidaAsaMiniatura declara la diana del asa de reordenar (24×24, o 44×44 en táctil).
func MedidaAsaMiniatura() fyne.Size {
	lado := ui.SueloTactil(LadoAsaMiniatura)
	return fyne.NewSize(lado, lado)
}

// asaMiniatura es el botón `grip` de la esquina superior izquierda de cada miniatura:
// reordena la diapositiva por arrastre (también con el dedo en la tira horizontal) o con
// flechas / Inicio / Fin.
type asaMiniatura struct {
	widget.BaseWidget

	t                *Miniatura
	acumX, acumY     float32
	encima, enfocado bool
	cancelado        bool
}

var (
	_ fyne.Widget       = (*asaMiniatura)(nil)
	_ fyne.Draggable    = (*asaMiniatura)(nil)
	_ fyne.Focusable    = (*asaMiniatura)(nil)
	_ fyne.Accessible   = (*asaMiniatura)(nil)
	_ desktop.Hoverable = (*asaMiniatura)(nil)
)

func (a *asaMiniatura) FocusGained()                   { a.enfocado = true; a.Refresh() }
func (a *asaMiniatura) FocusLost()                     { a.enfocado = false; a.Refresh() }
func (a *asaMiniatura) MouseIn(*desktop.MouseEvent)    { a.encima = true; a.Refresh() }
func (a *asaMiniatura) MouseMoved(*desktop.MouseEvent) {}
func (a *asaMiniatura) MouseOut()                      { a.encima = false; a.Refresh() }
func (a *asaMiniatura) TypedRune(rune)                 {}

func (a *asaMiniatura) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(a, e) || a.t.AlMover == nil || e == nil {
		return
	}
	n := len(a.t.M.Diapos)
	var hasta int
	switch e.Name {
	case fyne.KeyUp, fyne.KeyLeft:
		hasta = max(a.t.Indice-1, 0)
	case fyne.KeyDown, fyne.KeyRight:
		hasta = min(a.t.Indice+1, n-1)
	case fyne.KeyHome:
		hasta = 0
	case fyne.KeyEnd:
		hasta = n - 1
	default:
		return
	}
	if hasta != a.t.Indice {
		a.t.AlMover(hasta)
	}
}

func (a *asaMiniatura) Dragged(e *fyne.DragEvent) {
	if a.cancelado || a.t.AlMover == nil {
		return
	}
	a.acumX += e.Dragged.DX
	a.acumY += e.Dragged.DY
}

func (a *asaMiniatura) DragEnd() {
	if a.cancelado {
		a.cancelado = false
		a.acumX, a.acumY = 0, 0
		return
	}
	ax, ay := a.acumX, a.acumY
	a.acumX, a.acumY = 0, 0
	if a.t.AlMover == nil || len(a.t.M.Diapos) <= 1 {
		return
	}
	med := MedidaMiniatura(a.t.M)
	paso := med.Height + tema.Espacio(2)
	delta := ay
	if a.t.Horizontal {
		paso = med.Width + tema.Espacio(2)
		delta = ax
	}
	if paso <= 0 {
		return
	}
	pasos := int(math.Round(float64(delta / paso)))
	hasta := min(max(a.t.Indice+pasos, 0), len(a.t.M.Diapos)-1)
	if a.t.Destino != nil {
		hasta = a.t.Destino(delta)
	}
	if hasta != a.t.Indice {
		a.t.AlMover(hasta)
	}
}

// CancelarArrastre cancela el reordenado en curso sin mover la diapositiva.
func (a *asaMiniatura) CancelarArrastre() {
	a.cancelado, a.acumX, a.acumY = true, 0, 0
}

func (a *asaMiniatura) AccessibilityLabel() string             { return a.t.AccessibilityLabel() }
func (a *asaMiniatura) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (a *asaMiniatura) MinSize() fyne.Size {
	a.ExtendBaseWidget(a)
	return MedidaAsaMiniatura()
}

func (a *asaMiniatura) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &asaMiniaturaRenderer{
		a:     a,
		aro:   ui.NuevoAro(tema.RadioSM, ui.SinHueco, v),
		caja:  ui.NuevaCaja(tokens.ConAlfa(tema.Color("surface", v), 0.9), tema.Color("border", v), tema.RadioSM),
		glifo: iconos.Trazo(iconos.Arrastrar, LadoIconoAsaDiapo, "text-muted", v),
	}
	r.objetos = append(r.aro.Antes(r.caja.Objetos()...), r.glifo.Objeto())
	r.Refresh()
	return r
}

type asaMiniaturaRenderer struct {
	a       *asaMiniatura
	aro     *ui.Aro
	caja    *ui.Caja
	glifo   *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *asaMiniaturaRenderer) MinSize() fyne.Size           { return r.a.MinSize() }
func (r *asaMiniaturaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *asaMiniaturaRenderer) Destroy()                     {}

func (r *asaMiniaturaRenderer) Layout(t fyne.Size) {
	pos := fyne.NewPos(0, 0)
	if ui.EsTactil() {
		pos = fyne.NewPos(tema.Espacio(1), tema.Espacio(1))
	}
	tam := fyne.NewSize(LadoAsaMiniatura, LadoAsaMiniatura)
	ui.MoverCaja(r.caja, pos, tam)
	r.aro.ColocarEn(pos, tam)
	r.glifo.Colocar(pos.X+(LadoAsaMiniatura-LadoIconoAsaDiapo)/2, pos.Y+(LadoAsaMiniatura-LadoIconoAsaDiapo)/2, LadoIconoAsaDiapo)
}

func (r *asaMiniaturaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := tokens.ConAlfa(tema.Color("surface", v), 0.9)
	tinta := tema.Color("text-muted", v)
	if r.a.encima {
		fondo = tema.Color("surface", v)
		tinta = tema.Color("text", v)
	}
	r.caja.Pintar(fondo, tema.Color("border", v))
	r.glifo.TenirCon(tinta)
	r.aro.Pintar(v)
	r.aro.Ver(r.a.enfocado)
	r.Layout(r.a.Size())
}

// pila apila las miniaturas: `flex-col items-center gap-2 p-2`, o en fila
// (`max-sm:flex-row`) cuando el carril es la tira de un teléfono.
//
// No es `ui.Columna` porque esa ESTIRA los hijos al ancho del contenedor, y una
// miniatura estirada deja la diapositiva centrada dentro de una caja más ancha que
// ella: el anillo de la activa rodea la caja y no la diapositiva, y el número se va al
// borde del carril. Aquí el tamaño es fijo —128 por su proporción— y lo que se centra
// es la miniatura entera.
type pila struct {
	tam        fyne.Size
	horizontal bool
}

func (p pila) MinSize(objs []fyne.CanvasObject) fyne.Size {
	largo := 2 * tema.Espacio(2)
	for _, o := range objs {
		if p.horizontal {
			largo += p.medida(o).Width
		} else {
			largo += p.medida(o).Height
		}
	}
	largo += float32(max(len(objs)-1, 0)) * tema.Espacio(2)
	if p.horizontal {
		return fyne.NewSize(largo, p.tam.Height+2*tema.Espacio(2))
	}
	return fyne.NewSize(p.tam.Width+2*tema.Espacio(2), largo)
}

// medida es la de una miniatura, y la de la cabecera de una sección (secciones.go): del ancho
// de las miniaturas en la columna y de su alto en la tira.
func (p pila) medida(o fyne.CanvasObject) fyne.Size {
	if _, ok := o.(*cabeceraSeccion); !ok {
		return p.tam
	}
	if p.horizontal {
		return fyne.NewSize(anchoSeccionTira, p.tam.Height)
	}
	return fyne.NewSize(p.tam.Width, o.MinSize().Height)
}

func (p pila) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	// En la tira, arriba tras el `py-2`: lo que sobre por debajo es el sitio de la pista.
	x, y := tema.Espacio(2), tema.Espacio(2)
	if !p.horizontal {
		x = (t.Width - p.tam.Width) / 2
	}
	for _, o := range objs {
		m := p.medida(o)
		o.Resize(m)
		o.Move(fyne.NewPos(x, y))
		if p.horizontal {
			x += m.Width + tema.Espacio(2)
		} else {
			y += m.Height + tema.Espacio(2)
		}
	}
}
