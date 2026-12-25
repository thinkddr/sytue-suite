// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// arrastreDeIndice es el marcador que se está moviendo por su asa.
type arrastreDeIndice struct {
	activo bool
	// desde es dónde se cogió: lo que se vaya de lado son niveles.
	desde float32
	// filas son las que se ven.
	filas  []*filaDelIndice
	scroll ui.AutoScrollArrastre
}

// filaDelIndice es la de un marcador, con la señal de dónde caería el que se arrastra: una raya
// encima o debajo, o un marco si va dentro.
type filaDelIndice struct {
	clave int
	caja  *fyne.Container
	// linea es la primera, sin lo que se abre debajo, y margen, su sangría.
	linea  fyne.CanvasObject
	margen float32
	senal  *canvas.Rectangle
	parte  parteDeFila
	nivel  int
}

func (x *panelIndice) nuevaFila(m Marcador, linea, todo fyne.CanvasObject) fyne.CanvasObject {
	f := &filaDelIndice{clave: m.clave, linea: linea, margen: sangriaIndice(m.Nivel), senal: canvas.NewRectangle(nil)}
	f.senal.Hide()
	f.caja = container.New(f, todo, f.senal)
	x.arrastre.filas = append(x.arrastre.filas, f)
	return f.caja
}

func (f *filaDelIndice) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (f *filaDelIndice) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	const grueso = 2
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	izq, y, alto := sangriaIndice(f.nivel), float32(-grueso-1), float32(grueso)
	switch f.parte {
	case dentroDeLaFila:
		izq, y, alto = f.margen, 0, f.linea.Size().Height
	case detrasDeLaFila:
		y = t.Height + 1
	case antesDeLaFila:
	}
	f.senal.Move(fyne.NewPos(izq, y))
	f.senal.Resize(fyne.NewSize(t.Width-izq, alto))
}

func (f *filaDelIndice) senalar(parte parteDeFila, nivel int) {
	tinta := tema.Color("primary", varianteDeAhora())
	s := f.senal
	s.FillColor, s.StrokeColor, s.StrokeWidth, s.CornerRadius = tinta, nil, 0, 0
	if parte == dentroDeLaFila {
		s.FillColor, s.StrokeColor, s.StrokeWidth, s.CornerRadius = nil, tinta, 2, radioFila
	}
	f.parte, f.nivel = parte, nivel
	s.Show()
	f.Layout(f.caja.Objects, f.caja.Size())
	s.Refresh()
}

// asa mueve el marcador con lo que cuelga de él. Las flechas hacen lo que los botones de «Más».
func (x *panelIndice) asa(clave int) *ui.AsaArrastre {
	return mandoDe(&x.mandos, "asa "+strconv.Itoa(clave), func() *ui.AsaArrastre {
		a := ui.NuevaAsaArrastre(x.t("pdf.outline.drag"))
		a.Talla, a.TamIcono = ui.TallaXS, 14
		a.AlTeclear = func(k *fyne.KeyEvent) bool {
			switch k.Name {
			case fyne.KeyUp:
				x.mover(clave, -1, "asa")
			case fyne.KeyDown:
				x.mover(clave, 1, "asa")
			case fyne.KeyLeft:
				x.sangrar(clave, -1, "asa")
			case fyne.KeyRight:
				x.sangrar(clave, 1, "asa")
			default:
				return false
			}
			return true
		}
		a.AlArrastrar = func(pos fyne.Position) { x.arrastrar(clave, pos) }
		a.AlSoltar = func(pos fyne.Position) {
			x.arrastre.dejar()
			if _, _, _, ms := x.dondeCae(clave, pos); ms != nil {
				x.poner(ms, clave, "asa")
			}
		}
		a.AlCancelar = x.arrastre.dejar
		return a
	})
}

func (a *arrastreDeIndice) dejar() {
	a.activo = false
	a.scroll.Parar()
	for _, f := range a.filas {
		f.senal.Hide()
	}
}

func (x *panelIndice) arrastrar(clave int, pos fyne.Position) {
	if !x.arrastre.activo {
		x.arrastre.activo, x.arrastre.desde = true, pos.X
	}
	marcar := func() {
		en, parte, nivel, ms := x.dondeCae(clave, pos)
		for _, f := range x.arrastre.filas {
			if ms == nil || f != en {
				f.senal.Hide()
				continue
			}
			f.senalar(parte, nivel)
		}
	}
	marcar()
	if s := x.l.desplazador; s != nil {
		x.arrastre.scroll.Actualizar(s, pos, func(_, dy float32) {
			s.ScrollToOffset(fyne.NewPos(s.Offset.X, s.Offset.Y+dy))
			marcar()
		})
	}
}

// dondeCae es en qué fila, en qué parte de ella y en qué nivel, y cómo queda el índice; nil si ahí no
// se puede soltar.
func (x *panelIndice) dondeCae(clave int, pos fyne.Position) (*filaDelIndice, parteDeFila, int, []Marcador) {
	filas := x.arrastre.filas
	if len(filas) == 0 {
		return nil, "", 0, nil
	}
	d := fyne.CurrentApp().Driver()
	de, izq := filas[0], d.AbsolutePositionForObject(filas[0].linea)
	for _, f := range filas {
		if p := d.AbsolutePositionForObject(f.linea); p.Y <= pos.Y {
			de, izq = f, p
		}
	}
	if pos.X < izq.X || pos.X > izq.X+de.linea.Size().Width {
		return nil, "", 0, nil
	}
	parte := dentroDeLaFila
	switch alto := (pos.Y - izq.Y) / de.linea.Size().Height; {
	case alto < 0.25:
		parte = antesDeLaFila
	case alto > 0.75:
		parte = detrasDeLaFila
	}
	i := x.donde(clave)
	nivel := x.borrador[i].Nivel + int(math.Round(float64((pos.X-x.arrastre.desde)/sangriaIndice(1))))
	ms, va, puede := soltarMarcador(x.borrador, i, x.donde(de.clave), parte, nivel)
	if !puede {
		return nil, "", 0, nil
	}
	return de, parte, ms[va].Nivel, ms
}
