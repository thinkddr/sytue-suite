// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// atajosVacio es la tarjeta de atajos bajo «Selecciona una conversación» de MessageReader.tsx:
// seis teclas con lo que hacen, centradas y pasando de línea en `max-w-md`.
type atajosVacio struct {
	widget.BaseWidget

	teclas  []*ui.Tecla
	rotulos []string
	titulo  string
}

var _ fyne.Accessible = (*atajosVacio)(nil)

// Medidas de la tarjeta, en px de CSS.
var (
	anchoAtajosVacio   float32 = 28 * tema.Rem     // max-w-md
	margenXAtajosVacio         = tema.Espacio(4)   // px-4
	margenYAtajosVacio         = tema.Espacio(3)   // py-3
	huecoXAtajosVacio          = tema.Espacio(4)   // gap-x-4
	huecoYAtajosVacio          = tema.Espacio(2)   // gap-y-2
	huecoTeclaVacio            = tema.Espacio(1.5) // gap-1.5
	// huecoVacioAtajos es el `gap-6` con el estado vacío.
	huecoVacioAtajos = tema.Espacio(6)
)

func nuevosAtajosVacio(t *i18n.Translator) *atajosVacio {
	a := &atajosVacio{titulo: t.T("shortcuts.title", nil)}
	for _, x := range [][2]string{
		{"C", "shortcuts.compose"},
		{"/", "shortcuts.search"},
		{"J / K", "shortcuts.next"},
		{"R", "shortcuts.reply"},
		{"E", "shortcuts.archive"},
		{"?", "shortcuts.help"},
	} {
		a.teclas = append(a.teclas, ui.TeclaSuperficie(x[0]))
		a.rotulos = append(a.rotulos, t.T(x[1], nil))
	}
	a.ExtendBaseWidget(a)
	return a
}

// lineas reparte los atajos en la tarjeta, y da el ancho de cada uno y el de la tarjeta.
func (a *atajosVacio) lineas(cabe float32) (lineas [][]int, anchos []float32, ancho float32) {
	todo := 2*(margenXAtajosVacio+tema.Borde) - huecoXAtajosVacio
	for i, k := range a.teclas {
		w := ui.MedidaTecla(k).Width + huecoTeclaVacio + ui.Medir(a.rotulos[i], tema.TextoXS, ui.Normal).Width
		anchos, todo = append(anchos, w), todo+w+huecoXAtajosVacio
	}
	ancho = min(todo, anchoAtajosVacio, cabe)
	return ui.RepartirEnLineas(anchos, ancho-2*(margenXAtajosVacio+tema.Borde), func(int) float32 { return huecoXAtajosVacio }), anchos, ancho
}

// medida es lo que ocupa la tarjeta en un sitio de ese ancho.
func (a *atajosVacio) medida(cabe float32) fyne.Size {
	l, _, ancho := a.lineas(cabe)
	n := float32(len(l))
	return fyne.NewSize(ancho, 2*(margenYAtajosVacio+tema.Borde)+n*ui.LadoTecla+(n-1)*huecoYAtajosVacio)
}

// AccessibilityLabel dice los atajos con palabras: las teclas son dibujo.
func (a *atajosVacio) AccessibilityLabel() string {
	out := make([]string, len(a.teclas))
	for i, k := range a.teclas {
		out[i] = k.Texto + ", " + a.rotulos[i]
	}
	return a.titulo + ". " + strings.Join(out, ". ")
}

// AccessibilityRole implementa fyne.Accessible.
func (a *atajosVacio) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// CreateRenderer compone la tarjeta. Termina en Refresh (regla 7 de `ui`).
func (a *atajosVacio) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &atajosVacioRenderer{a: a, caja: ui.NuevaCaja(tema.Color("surface", v), tema.Color("border-subtle", v), tema.RadioXL)}
	r.objetos = r.caja.Objetos()
	for i, k := range a.teclas {
		r.textos = append(r.textos, ui.Texto(a.rotulos[i], tema.TextoXS, ui.Normal, tema.Color("text-muted", v)))
		r.objetos = append(r.objetos, k, r.textos[i])
	}
	r.Refresh()
	return r
}

type atajosVacioRenderer struct {
	a       *atajosVacio
	caja    *ui.Caja
	textos  []*canvas.Text
	objetos []fyne.CanvasObject
}

func (r *atajosVacioRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, 0) }
func (r *atajosVacioRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *atajosVacioRenderer) Destroy()                     {}

func (r *atajosVacioRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	lineas, anchos, _ := r.a.lineas(t.Width)
	y := margenYAtajosVacio + tema.Borde
	for _, l := range lineas {
		x := (t.Width + huecoXAtajosVacio) / 2
		for _, i := range l {
			x -= (anchos[i] + huecoXAtajosVacio) / 2
		}
		for _, i := range l {
			m := ui.MedidaTecla(r.a.teclas[i])
			r.a.teclas[i].Move(fyne.NewPos(x, y))
			r.a.teclas[i].Resize(m)
			ui.ColocarTexto(r.textos[i], tema.TextoXS, x+m.Width+huecoTeclaVacio, y+(m.Height-tema.TextoXS.Linea)/2)
			x += anchos[i] + huecoXAtajosVacio
		}
		y += ui.LadoTecla + huecoYAtajosVacio
	}
}

func (r *atajosVacioRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.caja.Pintar(tokens.Aplanar(tema.Color("surface", v), 0.8, tema.Color("bg", v)), tema.Color("border-subtle", v)) // bg-surface/80
	for _, x := range r.textos {
		x.Color = tema.Color("text-muted", v)
		x.Refresh()
	}
	for _, k := range r.a.teclas {
		k.Refresh()
	}
}

// colocarVacio centra el estado vacío y, debajo, la tarjeta de atajos: solo desde `sm:`, donde
// hay teclado que valga, y si cabe entera.
func (r *lectorRenderer) colocarVacio(t fyne.Size) {
	tam, si := fyne.Size{}, r.conAtajos && r.ventana() >= ui.CorteSM
	if si {
		if il := r.vacio.Ilustracion; il != nil {
			il.Show()
		}
		tam = r.atajos.medida(t.Width - 2*huecoVacioAtajos)
		si = r.vacio.MedidaVacio(t.Width)+huecoVacioAtajos+tam.Height <= t.Height
	}
	verlo(r.atajos, si)
	if !si {
		centrarVacio(r.vacio, fyne.NewPos(0, 0), t)
		return
	}
	alto := huecoVacioAtajos + tam.Height
	centrarVacio(r.vacio, fyne.NewPos(0, 0), t.SubtractWidthHeight(0, alto))
	r.atajos.Move(fyne.NewPos((t.Width-tam.Width)/2, r.vacio.Position().Y+r.vacio.Size().Height+huecoVacioAtajos))
	r.atajos.Resize(tam)
}
