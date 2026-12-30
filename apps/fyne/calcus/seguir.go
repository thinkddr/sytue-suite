// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Los objetos que flotan sobre la hoja —gráficos, segmentaciones, imágenes y formas— siguen a la
// celda en la que empiezan cuando la rejilla cambia debajo: al insertar o borrar filas o columnas,
// al cambiar su medida y al ocultarlas. Es el gemelo de `sheets/seguir.ts`, con los vectores
// `seguir` de `calcus-funciones.json`: se corren, pero no se estiran.
//
// ponytail: al filtrar o plegar un esquema no se mueven, igual que en la web.

// ejeHoja son las filas o las columnas de una hoja: dónde empieza la primera y lo que mide cada
// una (una oculta, 0).
type ejeHoja struct {
	origen float64
	mide   func(i int) float64
}

// posicionTras es `posicionTras`: dónde queda, en su eje, lo que empezaba en p. d es lo que se
// inserta o se borra, si es eso.
func posicionTras(p float64, antes, despues ejeHoja, d *formula.Desplazamiento) float64 {
	if p < antes.origen {
		return p // sobre los encabezados: no hay celda debajo
	}
	i, dentro := 0, p-antes.origen
	for m := antes.mide(0); dentro >= m && i < MaxFilas; m = antes.mide(i) {
		dentro -= m
		i++
	}
	if d != nil && i >= d.Desde {
		if fin := d.Desde - d.Cantidad; d.Cantidad < 0 && i < fin {
			i, dentro = d.Desde, 0
		} else {
			i += d.Cantidad
		}
	}
	x := despues.origen
	for k := range i {
		x += despues.mide(k)
	}
	return min(TopePosicion, redondeoJS(x+min(dentro, despues.mide(i))))
}

// rejillaHoja es la geometría de la hoja activa en un momento: la de sus columnas y la de sus filas.
type rejillaHoja struct{ cols, filas ejeHoja }

// rejillaDe la toma ahora. Sus medidas y lo oculto son de la foto: no cambian después.
func (l *Libro) rejillaDe() rejillaHoja {
	h := l.h()
	oculta := func(lista []bool) func(int) bool {
		return func(i int) bool { return i < len(lista) && lista[i] }
	}
	eje := func(grupos []analisis.Grupo, cabecera float32, medidas map[string]float64, serie, tope float32, oculta func(int) bool) ejeHoja {
		o := anchoCanal(analisis.Niveles(grupos))
		if l.ConEncabezados() {
			o += cabecera
		}
		return ejeHoja{origen: float64(o), mide: func(i int) float64 {
			if oculta(i) {
				return 0
			}
			return float64(medidaDe(medidas, i, serie, tope))
		}}
	}
	return rejillaHoja{
		cols:  eje(h.grupFilas, AnchoCabecera, h.anchos, AnchoCelda, AnchoMax, oculta(l.ColumnasOcultas())),
		filas: eje(h.grupCols, AltoCelda, h.altos, AltoCelda, AltoMax, oculta(l.FilasOcultas())),
	}
}

// seguirCeldas pone los objetos de la hoja activa en la celda que tenían debajo en `antes`; d es
// lo que se ha insertado o borrado, si es eso. Va dentro del paso de deshacer ya anotado, y no
// toca los objetos de la foto. Con la hoja protegida sin permiso para los objetos, nada.
func (l *Libro) seguirCeldas(antes rejillaHoja, d *formula.Desplazamiento) {
	h := l.h()
	if len(h.graficos)+len(h.segs)+len(h.figuras) == 0 || h.proteccion != nil && !h.proteccion.Objects {
		return
	}
	ahora := l.rejillaDe()
	ahora.cols.origen, ahora.filas.origen = antes.cols.origen, antes.filas.origen
	tras := func(x, y float64) (float64, float64) {
		if d == nil || !d.Filas {
			x = posicionTras(x, antes.cols, ahora.cols, d)
		}
		if d == nil || d.Filas {
			y = posicionTras(y, antes.filas, ahora.filas, d)
		}
		return x, y
	}
	poner := func(px, py **float64, x, y float64) {
		if nx, ny := tras(x, y); nx != x || ny != y {
			*px, *py = &nx, &ny
		}
	}
	h.graficos, h.segs, h.figuras = slices.Clone(h.graficos), slices.Clone(h.segs), slices.Clone(h.figuras)
	for i := range h.graficos {
		x, y := h.graficos[i].Posicion()
		poner(&h.graficos[i].X, &h.graficos[i].Y, x, y)
	}
	for i := range h.segs {
		x, y := h.segs[i].Posicion()
		poner(&h.segs[i].X, &h.segs[i].Y, float64(x), float64(y))
	}
	for i := range h.figuras {
		f := &h.figuras[i]
		f.X, f.Y = tras(f.X, f.Y)
	}
}
