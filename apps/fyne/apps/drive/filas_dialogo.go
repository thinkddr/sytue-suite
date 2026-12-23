// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// lineaFila es una línea de texto de una fila, con el texto entero: Layout recorta desde él
// y no desde lo que cupo la vez anterior.
type lineaFila struct {
	texto *canvas.Text
	todo  string
	esc   tema.Escalon
	peso  ui.Peso
}

func nuevaLinea(texto string, esc tema.Escalon, peso ui.Peso, token string, v tema.Variante) lineaFila {
	return lineaFila{texto: ui.Texto(texto, esc, peso, tema.Color(token, v)), todo: texto, esc: esc, peso: peso}
}

// filaDialogo es una fila de las listas de los diálogos —qué ocupa más, duplicados, cómo
// quedan los nombres, lo que hay en un ZIP—: casilla, tesela, sus líneas y, a la derecha,
// un dato y un botón. Lo que no lleva es nil.
type filaDialogo struct {
	casilla *ui.Eleccion
	tesela  *ui.TeselaTipo
	lineas  []lineaFila
	derecha *canvas.Text
	boton   fyne.CanvasObject
	filete  *canvas.Rectangle
}

var _ fyne.Layout = (*filaDialogo)(nil)

const (
	ladoTeselaDialogo float32 = 32
	rellenoXFila      float32 = 3 * 0.25 * tema.Rem
	rellenoYFila      float32 = 2 * 0.25 * tema.Rem
	huecoFila         float32 = 3 * 0.25 * tema.Rem
)

// objeto monta la fila; `filete` es la raya de arriba, que la primera no lleva.
func (f *filaDialogo) objeto(filete bool, v tema.Variante) fyne.CanvasObject {
	f.filete = canvas.NewRectangle(ui.BordeConOpacidad("border", 0.6, color.NRGBA{}, v))
	f.filete.Hidden = !filete
	hijos := []fyne.CanvasObject{f.filete}
	if f.casilla != nil {
		hijos = append(hijos, f.casilla)
	}
	if f.tesela != nil {
		hijos = append(hijos, f.tesela.Objetos()...)
	}
	for _, l := range f.lineas {
		hijos = append(hijos, l.texto)
	}
	if f.derecha != nil {
		hijos = append(hijos, f.derecha)
	}
	if f.boton != nil {
		hijos = append(hijos, f.boton)
	}
	return container.New(f, hijos...)
}

func (f *filaDialogo) altoLineas() (alto float32) {
	for _, l := range f.lineas {
		alto += l.esc.Linea
	}
	return alto
}

func (f *filaDialogo) alto() float32 {
	alto := f.altoLineas()
	if f.tesela != nil {
		alto = max(alto, ladoTeselaDialogo)
	}
	if f.casilla != nil {
		alto = max(alto, ui.SueloTactil(f.casilla.MinSize().Height))
	}
	if f.boton != nil {
		alto = max(alto, f.boton.MinSize().Height)
	}
	return alto
}

func (f *filaDialogo) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, 2*rellenoYFila+f.alto())
}

func (f *filaDialogo) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	alto := f.alto()
	centro := func(h float32) float32 { return rellenoYFila + (alto-h)/2 }
	f.filete.Move(fyne.NewPos(0, 0))
	f.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	x, derecha := rellenoXFila, t.Width-rellenoXFila
	if f.casilla != nil {
		m := f.casilla.MinSize()
		f.casilla.Move(fyne.NewPos(x, centro(m.Height)))
		f.casilla.Resize(m)
		x += m.Width + huecoFila
	}
	if f.tesela != nil {
		f.tesela.Colocar(x, centro(ladoTeselaDialogo))
		x += ladoTeselaDialogo + huecoFila
	}
	if f.boton != nil {
		m := f.boton.MinSize()
		derecha -= m.Width
		f.boton.Move(fyne.NewPos(derecha, centro(m.Height)))
		f.boton.Resize(m)
		derecha -= huecoFila
	}
	if f.derecha != nil {
		w := ui.Medir(f.derecha.Text, tema.TextoSM, ui.Normal).Width
		derecha -= w
		ui.ColocarTexto(f.derecha, tema.TextoSM, derecha, centro(tema.TextoSM.Linea))
		derecha -= huecoFila
	}
	y := centro(f.altoLineas())
	for _, l := range f.lineas {
		ui.Truncar(l.texto, l.todo, l.esc, l.peso, max(derecha-x, 0))
		ui.ColocarTexto(l.texto, l.esc, x, y)
		y += l.esc.Linea
	}
}

// listaDialogo mete las filas en su marco; con `alto`, en una caja de ese alto que se
// desplaza por dentro.
func listaDialogo(filas []fyne.CanvasObject, alto float32, v tema.Variante) fyne.CanvasObject {
	var dentro fyne.CanvasObject = container.New(ui.Columna{}, filas...)
	if alto > 0 && dentro.MinSize().Height > alto {
		dentro = container.New(ui.AltoFijo(alto), container.NewVScroll(dentro))
	}
	return ui.DentroDeCaja(marcoLista(v, tema.RadioMD), ui.MargenXY(tema.Borde, tema.Borde), dentro)
}
