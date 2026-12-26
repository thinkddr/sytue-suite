// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"math"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// imagenAmpliable es la imagen del visor: entera al abrirse, y ampliada con la rueda, dos
// toques o las teclas + - 0. Ampliada se arrastra, sin que se vea lo de fuera.
type imagenAmpliable struct {
	widget.BaseWidget

	img        *canvas.Image
	nombre     string // el del fichero, para el lector de pantalla
	zoom       float32
	desplazada fyne.Position
	rueda      time.Time
	enfocada   bool

	// alCambiar avisa de otra ampliación; alPasar, de las flechas (otra imagen).
	alCambiar func()
	alPasar   func(paso int)
}

var (
	_ fyne.Scrollable     = (*imagenAmpliable)(nil)
	_ fyne.Draggable      = (*imagenAmpliable)(nil)
	_ fyne.DoubleTappable = (*imagenAmpliable)(nil)
	_ fyne.Focusable      = (*imagenAmpliable)(nil)
)

// AltoVisor es lo que mide la imagen dentro del diálogo, y ruedaVisor lo que se espera entre
// dos pasos de la rueda: un gesto en el panel táctil son decenas de eventos.
const (
	AltoVisor  float32 = 440
	ruedaVisor         = 90 * time.Millisecond
)

func nuevaImagenAmpliable() *imagenAmpliable {
	m := &imagenAmpliable{img: canvas.NewImageFromImage(nil), zoom: 1}
	m.img.FillMode = canvas.ImageFillContain
	m.ExtendBaseWidget(m)
	return m
}

// AccessibilityLabel es el fichero y cuánto está ampliado.
func (m *imagenAmpliable) AccessibilityLabel() string { return m.nombre + ", " + m.tanto() }

// AccessibilityRole: Fyne no tiene el de imagen.
func (m *imagenAmpliable) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (m *imagenAmpliable) tanto() string {
	return strconv.Itoa(int(math.Round(float64(m.zoom)*100))) + " %"
}

// entera es lo que mide la imagen sin ampliar: lo que cabe en la caja.
func (m *imagenAmpliable) entera() fyne.Size {
	caja := m.Size()
	if m.img.Image == nil {
		return caja
	}
	b := m.img.Image.Bounds()
	ancho, alto := float32(b.Dx()), float32(b.Dy())
	if ancho <= 0 || alto <= 0 {
		return caja
	}
	k := min(caja.Width/ancho, caja.Height/alto)
	return fyne.NewSize(ancho*k, alto*k)
}

// ampliar pone otra ampliación; al alejar, lo arrastrado puede dejar hueco y se recoloca.
func (m *imagenAmpliable) ampliar(z float32) {
	if m.img.Image == nil {
		return
	}
	m.desplazada = fyne.NewPos(m.desplazada.X*z/m.zoom, m.desplazada.Y*z/m.zoom)
	m.zoom = z
	m.colocar()
	if m.alCambiar != nil {
		m.alCambiar()
	}
}

func (m *imagenAmpliable) paso(p int) { m.ampliar(ZoomSiguiente(m.zoom, p)) }

func (m *imagenAmpliable) colocar() {
	caja, tam := m.Size(), m.entera()
	tam = fyne.NewSize(tam.Width*m.zoom, tam.Height*m.zoom)
	m.desplazada = fyne.NewPos(AcotarArrastre(m.desplazada.X, tam.Width, caja.Width),
		AcotarArrastre(m.desplazada.Y, tam.Height, caja.Height))
	m.img.Resize(tam)
	m.img.Move(fyne.NewPos((caja.Width-tam.Width)/2+m.desplazada.X, (caja.Height-tam.Height)/2+m.desplazada.Y))
	m.img.Refresh()
}

// Scrolled amplía hacia arriba y aleja hacia abajo.
func (m *imagenAmpliable) Scrolled(e *fyne.ScrollEvent) {
	if e.Scrolled.DY == 0 || time.Since(m.rueda) < ruedaVisor {
		return
	}
	m.rueda = time.Now()
	if e.Scrolled.DY > 0 {
		m.paso(1)
	} else {
		m.paso(-1)
	}
}

// Dragged mueve la imagen ampliada.
func (m *imagenAmpliable) Dragged(e *fyne.DragEvent) {
	if m.zoom > 1 {
		m.desplazada = m.desplazada.Add(e.Dragged)
		m.colocar()
	}
}

// DragEnd no tiene nada que cerrar.
func (m *imagenAmpliable) DragEnd() {}

// DoubleTapped la amplía al doble, o la deja entera si ya lo estaba.
func (m *imagenAmpliable) DoubleTapped(*fyne.PointEvent) {
	if m.zoom > 1 {
		m.ampliar(1)
	} else {
		m.ampliar(2)
	}
}

func (m *imagenAmpliable) FocusGained() { m.enfocada = true; m.Refresh() }
func (m *imagenAmpliable) FocusLost()   { m.enfocada = false; m.Refresh() }

// TypedRune son las teclas de ampliar.
func (m *imagenAmpliable) TypedRune(r rune) {
	switch r {
	case '+', '=':
		m.paso(1)
	case '-':
		m.paso(-1)
	case '0':
		m.ampliar(1)
	}
}

// TypedKey son las flechas, que pasan de imagen; Escape es del diálogo.
func (m *imagenAmpliable) TypedKey(k *fyne.KeyEvent) {
	if ui.SubirEscape(m, k) || m.alPasar == nil {
		return
	}
	switch k.Name {
	case fyne.KeyLeft:
		m.alPasar(-1)
	case fyne.KeyRight:
		m.alPasar(1)
	default:
	}
}

func (m *imagenAmpliable) CreateRenderer() fyne.WidgetRenderer {
	return &ampliableRenderer{m: m, aro: ui.NuevoAro(tema.RadioMD, ui.SinHueco, tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Abierto()}
}

type ampliableRenderer struct {
	m   *imagenAmpliable
	aro *ui.Aro
}

// IsClip es el `overflow-hidden` del visor: lo ampliado no se sale de su caja. El aro va
// hacia dentro por lo mismo: por fuera se cortaría.
func (r *ampliableRenderer) IsClip()            {}
func (r *ampliableRenderer) MinSize() fyne.Size { return fyne.NewSize(0, AltoVisor) }
func (r *ampliableRenderer) Destroy()           {}
func (r *ampliableRenderer) Objects() []fyne.CanvasObject {
	return append([]fyne.CanvasObject{r.m.img}, r.aro.Objetos()...)
}

func (r *ampliableRenderer) Layout(t fyne.Size) {
	r.m.colocar()
	m := r.aro.Margen()
	r.aro.ColocarEn(fyne.NewSquareOffsetPos(m), t.SubtractWidthHeight(2*m, 2*m))
	r.aro.Ver(r.m.enfocada)
}

func (r *ampliableRenderer) Refresh() { r.Layout(r.m.Size()) }

// mandosDelVisor es la fila de debajo de la imagen: la anterior, alejar, el tanto por
// ciento (que la deja entera), ampliar, guardar en Drive y la siguiente.
func mandosDelVisor(t *i18n.Translator, m *imagenAmpliable, varias bool, alGuardar func()) (objeto fyne.CanvasObject, pintar func(nombre string)) {
	lado := func(b *ui.BotonIcono) *ui.BotonIcono {
		b.Lado, b.TamIcono = ui.SueloTactil(tema.Espacio(8)), iconos.TallaMD
		return b
	}
	menos := lado(ui.NuevoBotonIcono(iconos.Menos, t.T("viewer.zoomOut", nil), func() { m.paso(-1) }))
	mas := lado(ui.NuevoBotonIcono(iconos.Mas, t.T("viewer.zoomIn", nil), func() { m.paso(1) }))
	tanto := ui.NuevoBoton("100 %", func() { m.ampliar(1) }).Con(ui.Fantasma, ui.TallaSM)
	tanto.Rotulo = t.T("viewer.zoomReset", nil)
	nube := lado(ui.NuevoBotonIcono(iconos.Nube, "", alGuardar))
	fila := []fyne.CanvasObject{menos, tanto, mas, nube}
	if varias {
		antes := lado(ui.NuevoBotonIcono(iconos.ChevronIzquierda, t.T("attachment.previousImage", nil), func() { m.alPasar(-1) }))
		despues := lado(ui.NuevoBotonIcono(iconos.ChevronDerecha, t.T("attachment.nextImage", nil), func() { m.alPasar(1) }))
		fila = append(append([]fyne.CanvasObject{antes}, fila...), despues)
	}
	pintar = func(nombre string) {
		m.nombre, tanto.Texto = nombre, m.tanto()
		menos.Inerte, mas.Inerte = m.zoom <= 1, ZoomSiguiente(m.zoom, 1) == m.zoom
		nube.Rotulo = t.T("attachment.saveToDrive", i18n.Vars{"name": nombre})
		for _, o := range []fyne.CanvasObject{menos, tanto, mas, nube} {
			o.Refresh()
		}
	}
	return container.NewCenter(container.New(filaCentradaRooms{hueco: tema.Espacio(1)}, fila...)), pintar
}
