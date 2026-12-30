// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Los tiradores del lienzo
//
// Los nudos de una malla, sus asas y las esquinas de una perspectiva. Son decenas y cada uno hace lo
// suyo, así que cada uno lleva el foco, para moverlo con las flechas. El puntero sigue siendo del
// lienzo (sobre_lienzo.go).

// tiradorPuesto es dónde se dibuja uno, y cómo.
type tiradorPuesto struct {
	En     punto
	Nombre string
	// Elegido es un nudo que se mueve con los demás; Cuadrado, uno que hace esquina, y Pequenyo, un asa.
	Elegido, Cuadrado, Pequenyo bool
	// Oculto es que solo se ve con el puntero encima o con el foco.
	Oculto bool
	// Tinta y Filo son sus colores y Lado lo que mide, si no son los de todos.
	Tinta, Filo color.NRGBA
	Lado        float32
}

var (
	_ duenyoDePuntos = (*LienzoEditor)(nil)
	_ conFormaPropia = (*LienzoEditor)(nil)
)

// ladoAsaMenor es el del asa de un nudo (`size-2`).
const ladoAsaMenor = 2 * 0.25 * tema.Rem

// colocarTiradores pone cada uno en su sitio.
func (l *LienzoEditor) colocarTiradores() {
	hay := l.sobre.Tiradores
	if !l.trabajando() {
		hay = nil
	}
	l.puntos = conPuntos(l.puntos, max(len(l.puntos), len(hay)), l)
	lado := ui.SueloTactil(ladoToqueAsa)
	for i, m := range l.puntos {
		en := fyne.Position{}
		ver := i < len(hay)
		if ver {
			en = l.desdeMarco(hay[i].En)
			ver = l.dentro(en) // fuera del lienzo no se podría coger, y taparía el panel
		}
		m.poner(en, lado, ver)
	}
}

// seguirTiradores enseña el que tiene el puntero encima, si es de los que no se ven.
func (l *LienzoEditor) seguirTiradores() {
	antes := l.bajoElPuntero
	l.bajoElPuntero = -1
	if l.encima && l.trabajando() && len(l.sobre.Tiradores) > 0 {
		l.bajoElPuntero = l.asaEn(l.raton) - primerTirador
	}
	for _, i := range [...]int{antes, l.bajoElPuntero} {
		if antes != l.bajoElPuntero && i >= 0 && i < len(l.sobre.Tiradores) && l.sobre.Tiradores[i].Oculto {
			l.puntos[i].Refresh()
		}
	}
}

func (l *LienzoEditor) tirador(i int) tiradorPuesto {
	if i < 0 || i >= len(l.sobre.Tiradores) {
		return tiradorPuesto{Oculto: true}
	}
	return l.sobre.Tiradores[i]
}

func (l *LienzoEditor) nombreDelPunto(i int) string { return l.tirador(i).Nombre }

func (l *LienzoEditor) tintaDelPunto(i int, v tema.Variante) (relleno, borde color.NRGBA) {
	t := l.tirador(i)
	switch {
	case t.Oculto && i != l.bajoElPuntero && !l.puntos[i].enfocado:
		return color.NRGBA{}, color.NRGBA{}
	case t.Elegido:
		borde = tema.Color("primary", v)
	default:
		borde = color.NRGBA{A: 128}
	}
	if t.Tinta != (color.NRGBA{}) {
		return t.Tinta, t.Filo
	}
	return blancoDeAsa, borde
}

func (l *LienzoEditor) formaDelPunto(i int) formaDePunto {
	t := l.tirador(i)
	f := formaDePunto{lado: ladoAsa, filo: 1, cuadrado: t.Cuadrado}
	if t.Pequenyo {
		f.lado = ladoAsaMenor
	}
	if t.Lado > 0 {
		f.lado = t.Lado
	}
	if t.Elegido {
		f.filo = 2
	}
	return f
}

func (l *LienzoEditor) puntoEnfocado(int) {}

func (l *LienzoEditor) puntoTocado(en fyne.Position) { l.Tapped(&fyne.PointEvent{Position: en}) }

func (l *LienzoEditor) teclaEnPunto(i int, k fyne.KeyName, paso float64) {
	if l.trabajando() {
		l.Obra.teclaEnTirador(i, k, paso)
	}
}
