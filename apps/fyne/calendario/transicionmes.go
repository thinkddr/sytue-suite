// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Transición visual al cambiar de periodo según la vista —mes, semana, 3 días, día,
// agenda o mini-mes— (pareja en la web:
// apps/frontend/apps/calendar/src/components/transicionMes.ts y styles/app.css).
//
// Desliza el contenido en la dirección del periodo nuevo (`±24` dp en las vistas
// principales, `±12` dp en el mini-mes) mientras un velo del color de su superficie se
// desvanece de 1 a 0 en 200 ms con `ui.CurvaEstandar` (`--ease-standard`). Sobre un fondo
// uniforme, el velo equivale matemáticamente a subir la opacidad de 0 a 1 sin rasterizar
// mapas de bits en CPU ni asignar memoria por fotograma, y sin interceptar clics ni
// toques. Respeta siempre `ui.MenosMovimiento()`.
const (
	// DuracionTransicionMes es el `200ms` de `app.css` y `ui.DuracionNormal`.
	DuracionTransicionMes = 200 * time.Millisecond
	// DesplazamientoMes es el `24px` (`--sytue-mes-dx`) de las vistas principales.
	DesplazamientoMes float32 = 24
	// DesplazamientoMiniMes es el `12px` (`--sytue-mes-dx`) del mini-mes.
	DesplazamientoMiniMes float32 = 12
)

// empezarTransicionMes arranca la animación de cambio de periodo. Variable por los
// guardianes: el driver de pruebas termina `a.Start()` en el acto, y así se pueden
// inspeccionar fotogramas intermedios sin interferir con `empezarAnimacion` (la hoja).
var empezarTransicionMes = func(a *fyne.Animation) { a.Start() }

// indiceMes es el índice lineal de mes (`año × 12 + mes`), independiente del día.
func indiceMes(d time.Time, loc *time.Location) int {
	if loc != nil {
		d = d.In(loc)
	}
	return d.Year()*12 + int(d.Month()) - 1
}

// indiceDia es el índice lineal de día local (en UTC medianoche, inmune a cambios DST).
func indiceDia(d time.Time, loc *time.Location) int {
	if loc != nil {
		d = d.In(loc)
	}
	return int(time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// direccionMes devuelve +1 si `ahora` cae en un mes posterior a `antes`, -1 si es anterior
// y 0 si ambos pertenecen al mismo mes.
func direccionMes(antes, ahora time.Time, loc *time.Location) int {
	a, b := indiceMes(antes, loc), indiceMes(ahora, loc)
	switch {
	case b > a:
		return 1
	case b < a:
		return -1
	}
	return 0
}

// direccionDia devuelve +1 si `ahora` cae en un día posterior a `antes`, -1 si es anterior
// y 0 si ambos son el mismo día.
func direccionDia(antes, ahora time.Time, loc *time.Location) int {
	a, b := indiceDia(antes, loc), indiceDia(ahora, loc)
	switch {
	case b > a:
		return 1
	case b < a:
		return -1
	}
	return 0
}

// direccionSemana devuelve +1/-1/0 comparando el inicio de semana (`InicioSemana`, que
// respeta el primer día configurado) de `antes` y `ahora`.
func direccionSemana(antes, ahora time.Time, loc *time.Location) int {
	if loc != nil {
		antes, ahora = antes.In(loc), ahora.In(loc)
	}
	return direccionDia(InicioSemana(antes), InicioSemana(ahora), loc)
}

// colorConAlfa devuelve `c` con su canal alfa multiplicado por `alfa` (en [0, 1]).
func colorConAlfa(c color.Color, alfa float32) color.NRGBA {
	n, _ := color.NRGBAModel.Convert(c).(color.NRGBA)
	if alfa <= 0 {
		n.A = 0
		return n
	}
	if alfa >= 1 {
		return n
	}
	n.A = uint8(float32(n.A)*alfa + 0.5)
	return n
}

// transicionMes mantiene el estado de una animación de cambio de periodo en curso.
type transicionMes struct {
	anim     *fyne.Animation
	activa   bool
	dir      int
	maxDX    float32
	progreso float32
}

// iniciar arranca una entrada direccional de `maxDX` hacia el centro. Si ya había una en
// curso, la detiene antes para que pulsaciones seguidas no se pisen. Con
// `ui.MenosMovimiento()` (o `dir == 0`) queda en reposo al instante.
func (t *transicionMes) iniciar(dir int, maxDX float32, alPaso func()) {
	t.parar()
	if dir == 0 || maxDX <= 0 || ui.MenosMovimiento() {
		return
	}
	t.activa = true
	t.dir = dir
	t.maxDX = maxDX
	t.progreso = 0
	var a *fyne.Animation
	a = fyne.NewAnimation(DuracionTransicionMes, func(p float32) {
		if t.anim != a {
			return
		}
		if p < 0 {
			p = 0
		}
		if p >= 1 {
			t.activa, t.anim, t.dir, t.progreso = false, nil, 0, 1
		} else {
			t.progreso = p
		}
		if alPaso != nil {
			alPaso()
		}
	})
	a.Curve = ui.CurvaEstandar
	t.anim = a
	// Pinta el primer fotograma (`progreso == 0`) en el acto para evitar un destello
	// previo antes del primer tick del reloj de animación.
	if alPaso != nil {
		alPaso()
	}
	empezarTransicionMes(a)
}

// parar detiene cualquier animación activa y vuelve al estado de reposo.
func (t *transicionMes) parar() {
	if t.anim != nil {
		a := t.anim
		t.anim = nil
		a.Stop()
	}
	t.activa, t.dir, t.progreso = false, 0, 0
}

// enCurso dice si hay una transición animándose ahora mismo.
func (t *transicionMes) enCurso() bool { return t.activa }

// dx es el desplazamiento horizontal del fotograma actual: `±maxDX` en 0 y 0 en 1.
func (t *transicionMes) dx() float32 {
	if !t.activa {
		return 0
	}
	return float32(t.dir) * t.maxDX * (1 - t.progreso)
}

// alfaVelo es la opacidad del velo del fondo: 1 en 0 y 0 al acabar.
func (t *transicionMes) alfaVelo() float32 {
	if !t.activa {
		return 0
	}
	return 1 - t.progreso
}

// marcoTransicion envuelve un hijo sobre un fondo sólido (`fondo`) para deslizarlo en
// horizontal (`trans.dx()`) con un velo del mismo color (`trans.alfaVelo()`) y recorte
// (`IsClip`), usado por la lista de agenda y la lista del día en el teléfono.
type marcoTransicion struct {
	widget.BaseWidget
	hijo     fyne.CanvasObject
	trans    *transicionMes
	fondo    string
	renderer *marcoTransicionRenderer
}

var _ fyne.Widget = (*marcoTransicion)(nil)

func nuevoMarcoTransicion(hijo fyne.CanvasObject, trans *transicionMes, fondo string) *marcoTransicion {
	m := &marcoTransicion{hijo: hijo, trans: trans, fondo: fondo}
	m.ExtendBaseWidget(m)
	return m
}

func (m *marcoTransicion) ponerHijo(hijo fyne.CanvasObject) {
	m.hijo = hijo
	if r := m.renderer; r != nil {
		r.objetos[0] = hijo
		r.Layout(m.Size())
		canvas.Refresh(m)
	}
}

func (m *marcoTransicion) recolocar() {
	if r := m.renderer; r != nil {
		r.Layout(m.Size())
		canvas.Refresh(m)
	}
}

func (m *marcoTransicion) CreateRenderer() fyne.WidgetRenderer {
	velo := canvas.NewRectangle(color.NRGBA{})
	velo.Hide()
	r := &marcoTransicionRenderer{
		m:       m,
		velo:    velo,
		objetos: []fyne.CanvasObject{m.hijo, velo},
	}
	m.renderer = r
	return r
}

type marcoTransicionRenderer struct {
	m       *marcoTransicion
	velo    *canvas.Rectangle
	objetos []fyne.CanvasObject
}

// IsClip recorta el desplazamiento horizontal del cambio de periodo (`overflow-x-clip`).
func (r *marcoTransicionRenderer) IsClip() {}

func (r *marcoTransicionRenderer) MinSize() fyne.Size {
	if r.m.hijo == nil {
		return fyne.Size{}
	}
	return r.m.hijo.MinSize()
}

func (r *marcoTransicionRenderer) Objects() []fyne.CanvasObject { return r.objetos }

func (r *marcoTransicionRenderer) Destroy() {
	if r.m.renderer == r {
		r.m.renderer = nil
	}
}

func (r *marcoTransicionRenderer) Layout(t fyne.Size) {
	var dx, alfa float32
	if r.m.trans != nil {
		dx = r.m.trans.dx()
		alfa = r.m.trans.alfaVelo()
	}
	if r.m.hijo != nil {
		r.m.hijo.Move(fyne.NewPos(dx, 0))
		r.m.hijo.Resize(t)
	}
	if alfa > 0 {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		r.velo.FillColor = colorConAlfa(tema.Color(r.m.fondo, v), alfa)
		r.velo.Move(fyne.NewPos(0, 0))
		r.velo.Resize(t)
		r.velo.Show()
		r.velo.Refresh()
	} else {
		r.velo.Hide()
	}
}

func (r *marcoTransicionRenderer) Refresh() {
	r.Layout(r.m.Size())
	if r.m.hijo != nil {
		r.m.hijo.Refresh()
	}
	canvas.Refresh(r.m)
}
