// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// enlacePartido es el enlace de un valor de la ficha (un correo, una web) cuando NO cabe
// en su columna: se reparte en líneas partiendo por donde haga falta, que es el
// `min-w-0 break-words` de `linkClass` en ContactDetail.tsx.
//
// No es `ui.Enlace` porque ese es de un renglón y recorta con elipsis: de un correo
// largo se leería la mitad, y en el teléfono casi todos lo son. Con el valor de siempre
// —que cabe— la ficha sigue usando `ui.Enlace`; este solo entra cuando hace falta
// partir. Antes no pasaba ni una cosa ni otra: el valor pedía su ancho entero y
// empujaba la tarjeta y la cabecera fuera de la ventana.
//
//	línea    `text-base` (15,75/22), la tinta del token; subrayada al pasar   hoja
//	foco     el anillo de la suite alrededor de lo que ocupan las líneas       hoja
type enlacePartido struct {
	ui.Pulsable
	Texto string
	Token string
	// Ancho es el de reparto: lo pone `filaTipada` al colocar.
	Ancho float32
}

func nuevoEnlacePartido(texto, token string, alPulsar func()) *enlacePartido {
	e := &enlacePartido{Texto: texto, Token: token}
	e.Nombre, e.AlPulsar = texto, alPulsar
	e.ExtendBaseWidget(e)
	return e
}

// AccessibilityRole: es un `<a>`.
func (e *enlacePartido) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

// lineas es el reparto a ese ancho. La cuenta es la de `ui.Parrafo` con
// `PartirPalabras`: una sola, la del catálogo.
func (e *enlacePartido) lineas(ancho float32) []string {
	p := ui.NuevoParrafoConTinta(e.Texto, tema.TextoBase, ui.Normal, tema.Color(e.Token, tema.Claro))
	p.PartirPalabras = true
	return ui.LineasDe(p, ancho)
}

// medidaEnlacePartido es lo que ocupa a ese ancho: la línea más larga por tantas cajas
// de línea como salgan. Es la única cuenta: la usan el mínimo, `filaTipada` y la prueba.
func medidaEnlacePartido(e *enlacePartido, ancho float32) fyne.Size {
	var w float32
	ls := e.lineas(ancho)
	for _, l := range ls {
		w = max(w, ui.Medir(l, tema.TextoBase, ui.Normal).Width)
	}
	return fyne.NewSize(min(w, ancho), float32(len(ls))*tema.TextoBase.Linea)
}

func (e *enlacePartido) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &enlacePartidoRenderer{e: e, aro: ui.NuevoAroCon("focus-ring", tema.RadioSM, ui.SinHueco, v).Abierto()}
	r.Refresh()
	return r
}

type enlacePartidoRenderer struct {
	e      *enlacePartido
	aro    *ui.Aro
	textos []*canvas.Text
	ancho  float32
}

func (r *enlacePartidoRenderer) MinSize() fyne.Size {
	return medidaEnlacePartido(r.e, r.e.Ancho)
}

func (r *enlacePartidoRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(r.textos))
	for _, t := range r.textos {
		objs = append(objs, t)
	}
	return r.aro.Antes(objs...)
}

func (r *enlacePartidoRenderer) Destroy() {}

func (r *enlacePartidoRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	for i, x := range r.textos {
		ui.ColocarTexto(x, tema.TextoBase, 0, float32(i)*tema.TextoBase.Linea)
	}
}

// Refresh rehace las líneas si cambió el ancho, y repinta la tinta, el subrayado del
// `hover` y el anillo del foco.
func (r *enlacePartidoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.textos == nil || r.ancho != r.e.Ancho {
		r.ancho = r.e.Ancho
		r.textos = r.textos[:0]
		for _, l := range r.e.lineas(r.ancho) {
			r.textos = append(r.textos, ui.Texto(l, tema.TextoBase, ui.Normal, tema.Color(r.e.Token, v)))
		}
	}
	for _, x := range r.textos {
		x.Color = tema.Color(r.e.Token, v)
		x.TextStyle = fyne.TextStyle{Underline: r.e.Encima()}
		x.Refresh()
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.e.Enfocado())
	r.Layout(r.e.Size())
}
