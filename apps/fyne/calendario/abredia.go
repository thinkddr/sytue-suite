// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// abreDia abre un día en la vista de día. Es dos `<button>` de la web: la cabecera de
// cada columna de la semana (`data-abre-dia` de TimeGrid, sin redondear) y el número del
// día en el mes (`NumeroDia` de CalendarGrid, redondo).
//
// Va DEBAJO del texto que lo rotula —su fondo es el `hover:` del botón— y recibe igual
// la pulsación, porque el texto no se pulsa. Puntero, teclado y rol de botón son los de
// `ui.Pulsable`.
type abreDia struct {
	ui.Pulsable
	rotulo string
	radio  float32
	// encima es el fondo con el puntero encima; nil, `bg-surface-sunken`.
	encima func(tema.Variante) color.NRGBA
}

func nuevoAbreDia(rotulo string, radio float32, dia time.Time, abrir func(time.Time)) *abreDia {
	b := &abreDia{rotulo: rotulo, radio: radio}
	b.AlPulsar = func() { abrir(dia) }
	b.ExtendBaseWidget(b)
	return b
}

// rotuloAbrirDia es ese `aria-label`: «Ver el día 18 de noviembre» (`grid.openDay`).
func (p *Pantalla) rotuloAbrirDia(d time.Time) string {
	return p.t("grid.openDay", i18n.Vars{"date": i18n.FormatDayMonthLong(p.locale(), d)})
}

// AccessibilityLabel es el `aria-label` de la web: «Ver el día 18 de noviembre».
func (b *abreDia) AccessibilityLabel() string { return b.rotulo }

func (b *abreDia) MinSize() fyne.Size { return fyne.NewSize(0, 0) }

func (b *abreDia) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &abreDiaRenderer{b: b, fondo: canvas.NewRectangle(color.NRGBA{}), aro: ui.NuevoAro(b.radio, 0, v).Abierto()}
	r.fondo.CornerRadius = b.radio
	r.objetos = append([]fyne.CanvasObject{r.fondo}, r.aro.Objetos()...)
	r.aro.Ver(false)
	return r
}

type abreDiaRenderer struct {
	b       *abreDia
	fondo   *canvas.Rectangle
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *abreDiaRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *abreDiaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *abreDiaRenderer) Destroy()                     {}

func (r *abreDiaRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.aro.Colocar(t)
}

func (r *abreDiaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = color.NRGBA{}
	if r.b.Encima() {
		r.fondo.FillColor = tema.Color("surface-sunken", v)
		if r.b.encima != nil {
			r.fondo.FillColor = r.b.encima(v)
		}
	}
	r.fondo.Refresh()
	r.aro.Ver(r.b.Enfocado())
}
