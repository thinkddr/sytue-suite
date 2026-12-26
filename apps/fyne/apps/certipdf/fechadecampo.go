// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// eligeDia dice si lo que se escribe en ese campo se puede elegir en un calendario.
func eligeDia(x Campo) bool {
	return x.Tipo == "texto" && !x.VariasLineas && !x.SoloLectura && !x.Calculado && x.Formato.EligeDia()
}

// elegirDia abre el calendario colgado del campo, en la fecha que tenga escrita, y escribe la
// elegida con su patrón.
func (l *PanelLateral) elegirDia(disparador fyne.CanvasObject, x Campo) {
	r := l.respuestas()
	valor := r.valor(x)
	var escrita time.Time
	if d, hay := x.Formato.Dia(valor); hay {
		escrita = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
	}
	ui.MostrarMes(disparador, l.idioma(), escrita, time.Local, func(d time.Time) {
		r.poner(x, x.Formato.ConDia(valor, d))
		r.dejar()
	})
}

// abrirConAlt hace que Alt y flecha abajo abran lo que se elige en ese campo.
func abrirConAlt(e *ui.Entrada, abrir func()) {
	e.AlAtajo = func(s fyne.Shortcut) bool {
		c, es := s.(*desktop.CustomShortcut)
		if !es || c.Modifier != fyne.KeyModifierAlt || c.KeyName != fyne.KeyDown {
			return false
		}
		abrir()
		return true
	}
}

// conCalendario es una entrada del panel con el botón que lo abre.
func (c *panelCampos) conCalendario(e *ui.Entrada, x Campo) fyne.CanvasObject {
	abrir := func() { c.l.elegirDia(e, x) }
	abrirConAlt(e, abrir)
	b := ui.NuevoBoton("", abrir).Con(ui.Fantasma, ui.TallaSM)
	b.SoloIcono, b.Icono, b.TamIcono, b.Rotulo = true, iconos.Calendario, iconos.TallaSM, c.t("pdf.fields.pickDate")
	lado := b.MinSize().Width
	e.MargenDerecho = lado
	return container.New(alFinal{lado}, e, b)
}

/*
botonDeCampo es el que sale junto a un campo de la página mientras se está en él: el
calendario de una fecha, o quitar una imagen. No está en el tabulador: con el teclado se hace
desde el propio campo.

Al apretarlo, el foco se va del campo, y el botón con él. Por eso apunta que está apretado:
hasta soltarlo tiene que seguir en su sitio.
*/
type botonDeCampo struct {
	ui.Pulsable
	icono    iconos.Icono
	apretado bool
}

var (
	_ desktop.Mouseable = (*botonDeCampo)(nil)
	_ mobile.Touchable  = (*botonDeCampo)(nil)
)

func nuevoBotonDeCampo(icono iconos.Icono, nombre string, f func()) *botonDeCampo {
	b := &botonDeCampo{icono: icono}
	b.Nombre, b.AlPulsar = nombre, f
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonDeCampo) Disabled() bool { return true }

// Enable y Disable completan fyne.Disableable: nunca coge el foco.
func (b *botonDeCampo) Enable() {}

// Disable: ver Enable.
func (b *botonDeCampo) Disable() {}

// MouseDown llega antes de que el campo pierda el foco.
func (b *botonDeCampo) MouseDown(e *desktop.MouseEvent) {
	b.apretado = true
	b.Pulsable.MouseDown(e)
}

// MouseUp llega antes que Tapped, que ya no necesita que siga puesto.
func (b *botonDeCampo) MouseUp(e *desktop.MouseEvent) {
	b.apretado = false
	b.Pulsable.MouseUp(e)
}

// TouchDown es MouseDown con el dedo.
func (b *botonDeCampo) TouchDown(*mobile.TouchEvent) { b.apretado = true }

// TouchUp es MouseUp con el dedo.
func (b *botonDeCampo) TouchUp(*mobile.TouchEvent) { b.apretado = false }

// TouchCancel: el dedo se ha ido a otra parte.
func (b *botonDeCampo) TouchCancel(*mobile.TouchEvent) { b.apretado = false }

func (b *botonDeCampo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonDeCampoRenderer{b: b, fondo: canvas.NewRectangle(nil), icono: iconos.Trazo(b.icono, tema.Espacio(3.5), "text", v)}
	r.fondo.CornerRadius, r.fondo.StrokeWidth = tema.RadioMD, tema.Borde
	r.Refresh()
	return r
}

type botonDeCampoRenderer struct {
	b     *botonDeCampo
	fondo *canvas.Rectangle
	icono *iconos.Dibujo
}

func (r *botonDeCampoRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *botonDeCampoRenderer) Destroy()           {}
func (r *botonDeCampoRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.icono.Objeto()}
}

func (r *botonDeCampoRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	lado := min(tema.Espacio(3.5), t.Width, t.Height)
	r.icono.Colocar((t.Width-lado)/2, (t.Height-lado)/2, lado)
}

func (r *botonDeCampoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := "surface"
	if r.b.Encima() {
		fondo = "bg-subtle"
	}
	r.fondo.FillColor, r.fondo.StrokeColor = tema.Color(fondo, v), tema.Color("border", v)
	r.fondo.Refresh()
}

// alLado es el botón de un campo mientras se está en él, puesto en su sitio de la hoja: por
// fuera, para no tapar lo escrito, si queda papel.
func (z *campoHoja) alLado() fyne.CanvasObject {
	conBoton := (z.abierto || z.Enfocado()) && (eligeDia(z.x) || z.s.Imagen != nil && z.r.hayImagen(z.x))
	if !conBoton && (z.boton == nil || !z.boton.apretado) {
		return nil
	}
	if z.boton == nil {
		if z.s.Imagen != nil {
			z.boton = nuevoBotonDeCampo(iconos.Cerrar, z.p.t("image.remove"), func() { z.r.ponerImagen(z.x, nil) })
		} else {
			z.boton = nuevoBotonDeCampo(iconos.Calendario, z.p.t("pdf.fields.pickDate"), func() { z.p.panel.elegirDia(z, z.x) })
		}
	}
	lado := ui.SueloTactil(tema.Espacio(6))
	c, zoom := z.h.cajaVista(z.s.Rect), z.h.zoom
	ancho, alto := MedidaPapel(z.h.vista(), zoom)
	x := float32((c.X+c.Ancho)*zoom) + tema.Espacio(1)
	if x+lado > ancho {
		x = float32((c.X+c.Ancho)*zoom) - lado
	}
	y := float32((c.Y+c.Alto/2)*zoom) - lado/2
	z.boton.Resize(fyne.NewSize(lado, lado))
	z.boton.Move(fyne.NewPos(x, max(min(y, alto-lado), 0)))
	return z.boton
}
