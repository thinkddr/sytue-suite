// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// FondoHastaElBorde extiende el fondo plano de una ventana móvil propia hasta
// los bordes laterales e inferior. Los controles siguen dentro de InteractiveArea.
// El tramo superior incluye la cabecera que Fyne añade a las ventanas secundarias:
// se conserva su fondo para que su título siga siendo legible en el tema claro.
func FondoHastaElBorde(raiz fyne.CanvasObject, fondo *canvas.Rectangle, tam fyne.Size) {
	if c := lienzoDe(raiz); EsTactil() && c != nil {
		sangrar(c)
		segura, _ := c.InteractiveArea()
		colocarFondoDeVentana(fondo, segura, c.Size())
		return
	}
	fondo.Move(fyne.NewPos(0, 0))
	fondo.Resize(tam)
}

// sangrar prolonga hasta el borde de la pantalla la pintura de lo que llega al del área
// útil: la barra, una lista, una hoja. Un iPhone tumbado se queda 62 puntos a cada lado para
// la cámara y un iPhone Duo 84 en uno solo, también de pie; sin esto cada pieza se cortaba
// ahí y se veía el lienzo. Lo hace el fork al pintar, así que no hay que tocar pieza por
// pieza y los mandos no se mueven. Abajo lo sigue haciendo cada una (FondoHastaElPie).
func sangrar(c fyne.Canvas) {
	if s, ok := c.(mobile.EdgeBleedCanvas); ok {
		s.SetEdgeBleed(true)
	}
}

func colocarFondoDeVentana(fondo *canvas.Rectangle, segura fyne.Position, total fyne.Size) {
	fondo.Move(fyne.NewPos(-segura.X, 0))
	fondo.Resize(fyne.NewSize(total.Width, max(0, total.Height-segura.Y)))
}

// FondoHoja es el token de lo que va detrás del contenido de una app: el lienzo, sobre el
// que va el papel de las tarjetas (ADR 0092).
const FondoHoja = "bg"

// FondoSuite es el lienzo común de la suite: el `bg` del tema, plano, en la raíz de la
// pantalla y sin cambiar el fondo propio de filas y tarjetas.
//
// Hasta el ADR 0092 el traslúcido pintaba aquí `--workspace-canvas` —un degradado de tres
// stops con una elipse cálida encima— en un ráster calculado píxel a píxel en cada
// redimensión. El lienzo es plano en los tres temas, igual que en la web, así que es una
// primitiva sólida y nada más: no gasta textura (una página desplazable puede ser más alta
// que la textura máxima de una GPU) ni trabajo al cambiar de tamaño.
type FondoSuite struct {
	widget.BaseWidget
	Variante tema.Variante
}

// NuevoFondoSuite construye el lienzo para esa apariencia.
func NuevoFondoSuite(v tema.Variante) *FondoSuite {
	f := &FondoSuite{Variante: v}
	f.ExtendBaseWidget(f)
	return f
}

// PonerVariante solo repinta cuando cambia la apariencia.
func (f *FondoSuite) PonerVariante(v tema.Variante) {
	if f.Variante == v {
		return
	}
	f.Variante = v
	f.Refresh()
}

func (f *FondoSuite) CreateRenderer() fyne.WidgetRenderer {
	r := &fondoSuiteRenderer{f: f, solido: canvas.NewRectangle(tema.Color("bg", f.Variante))}
	r.Refresh()
	return r
}

type fondoSuiteRenderer struct {
	f      *FondoSuite
	solido *canvas.Rectangle
	v      tema.Variante
}

func (r *fondoSuiteRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, 0) }
func (r *fondoSuiteRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.solido} }
func (r *fondoSuiteRenderer) Destroy()                     {}
func (r *fondoSuiteRenderer) Layout(t fyne.Size)           { r.solido.Resize(t) }

func (r *fondoSuiteRenderer) Refresh() {
	r.v = r.f.Variante
	r.solido.FillColor = tema.Color("bg", r.v)
	r.solido.Refresh()
}
