// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Presente es otra persona que tiene el documento abierto. El nombre va vacío hasta que se
// conoce: el servicio dice quién está por su identificador, y el nombre llega con su cursor.
type Presente struct{ ID, Nombre string }

// Los avatares de la cabecera (`EditorHeader.tsx`): `h-7 w-7 border-2 -ml-1.5`, y cuatro.
const (
	maxPresentes  = 4
	bordePresente = 2
)

var ladoPresente, solapePresente = tema.Espacio(7), tema.Espacio(1.5)

// filaPresentes es la fila de avatares de quien está dentro.
type filaPresentes struct {
	widget.BaseWidget
	ctx     *Contexto
	pintado []Presente
	dentro  []string // los que además están en la llamada
	fila    *fyne.Container
}

func nuevaFilaPresentes(ctx *Contexto) *filaPresentes {
	f := &filaPresentes{ctx: ctx, fila: container.NewWithoutLayout()}
	f.ExtendBaseWidget(f)
	return f
}

// alDia rehace los avatares si ha cambiado quién está, en el documento o en su llamada.
func (f *filaPresentes) alDia() {
	quien, dentro := slices.Clone(f.ctx.Presentes), []string{}
	for i, p := range quien {
		nombre, si := f.ctx.enLlamada(p.ID)
		if nombre != "" {
			quien[i].Nombre = nombre
		}
		if si {
			dentro = append(dentro, p.ID)
		}
	}
	if slices.Equal(f.pintado, quien) && slices.Equal(f.dentro, dentro) {
		return
	}
	f.pintado, f.dentro = quien, dentro
	f.fila.Objects = nil
	for i, p := range quien[:min(len(quien), maxPresentes)] {
		nombre := p.Nombre
		if nombre == "" {
			nombre = f.ctx.Traducir("header.peer")
		}
		enLlamada := slices.Contains(dentro, p.ID)
		if enLlamada {
			nombre = f.ctx.Traducir("call.peer", i18n.Vars{"name": nombre})
		}
		o := ui.NuevaPista(nombre, nuevoAvatarPresente(p, nombre, enLlamada))
		o.Move(fyne.NewPos(float32(i)*(ladoPresente-solapePresente), 0))
		o.Resize(fyne.NewSquareSize(ladoPresente))
		f.fila.Add(o)
	}
	f.Refresh()
}

func (f *filaPresentes) MinSize() fyne.Size {
	n := len(f.fila.Objects)
	if n == 0 {
		return fyne.Size{}
	}
	return fyne.NewSize(ladoPresente+float32(n-1)*(ladoPresente-solapePresente), ladoPresente)
}

func (f *filaPresentes) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(f.fila)
}

// AccessibilityLabel es «3 personas más en el documento», que cuenta también a las que no caben.
func (f *filaPresentes) AccessibilityLabel() string {
	return f.ctx.Traducir("header.peers", i18n.Vars{"count": len(f.pintado)})
}

// AccessibilityRole es el `role="group"`.
func (f *filaPresentes) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// avatarPresente es un disco del color de la persona, el de su cursor, con dos letras. No es
// [ui.Avatar]: aquel saca el color del nombre, y aquí sale del identificador.
type avatarPresente struct {
	widget.BaseWidget
	p      Presente
	nombre string
	disco  *canvas.Rectangle
	aro    *canvas.Rectangle // `ring-2 ring-success`: está en la llamada
	letras *canvas.Text
}

func nuevoAvatarPresente(p Presente, nombre string, enLlamada bool) *avatarPresente {
	corto := []rune(p.Nombre)
	if len(corto) == 0 {
		corto = []rune(p.ID)
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	a := &avatarPresente{
		p: p, nombre: nombre, disco: canvas.NewRectangle(tema.Color(tokens.Persona(p.ID), v)),
		letras: ui.Texto(strings.ToUpper(string(corto[:min(len(corto), 2)])), tema.Texto2XS, ui.SemiNegrita, tema.Color("neutral-0", v)),
	}
	a.disco.StrokeWidth, a.disco.CornerRadius = bordePresente, ladoPresente/2
	a.aro = canvas.NewRectangle(color.Transparent)
	a.aro.StrokeWidth, a.aro.CornerRadius, a.aro.Hidden = bordePresente, ladoPresente/2+bordePresente, !enLlamada
	a.ExtendBaseWidget(a)
	return a
}

func (a *avatarPresente) MinSize() fyne.Size { return fyne.NewSquareSize(ladoPresente) }

func (a *avatarPresente) CreateRenderer() fyne.WidgetRenderer {
	r := &avatarPresenteRenderer{a}
	r.Refresh()
	return r
}

// AccessibilityLabel es su nombre, o el genérico si no se conoce.
func (a *avatarPresente) AccessibilityLabel() string { return a.nombre }

// AccessibilityRole es el de [ui.Avatar]: Fyne no tiene uno de imagen.
func (a *avatarPresente) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

type avatarPresenteRenderer struct{ a *avatarPresente }

func (r *avatarPresenteRenderer) MinSize() fyne.Size { return r.a.MinSize() }
func (r *avatarPresenteRenderer) Destroy()           {}
func (r *avatarPresenteRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.a.aro, r.a.disco, r.a.letras}
}

func (r *avatarPresenteRenderer) Layout(t fyne.Size) {
	r.a.disco.Resize(t)
	r.a.aro.Move(fyne.NewPos(-bordePresente, -bordePresente))
	r.a.aro.Resize(t.AddWidthHeight(2*bordePresente, 2*bordePresente))
	m := ui.Medir(r.a.letras.Text, tema.Texto2XS, ui.SemiNegrita)
	ui.ColocarTexto(r.a.letras, tema.Texto2XS, (t.Width-m.Width)/2, (t.Height-tema.Texto2XS.Linea)/2)
}

func (r *avatarPresenteRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.a.disco.FillColor, r.a.disco.StrokeColor = tema.Color(tokens.Persona(r.a.p.ID), v), tema.Color("surface", v)
	r.a.aro.StrokeColor = tema.Color("success", v)
	r.a.disco.Refresh()
	r.a.aro.Refresh()
}
