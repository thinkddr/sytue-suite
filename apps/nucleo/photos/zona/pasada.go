// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package zona

import (
	"container/heap"
	"image"
	"math"
)

const (
	// alma es el trozo del pincel que coge siempre, haya lo que haya debajo.
	alma = 0.3
	// aguanta es cuánto puede cambiar la foto por el camino, de 0 a 1, antes de que un borde pare.
	aguanta = 0.16
)

// Pasada es lo que coge una pincelada que se para en los bordes de la foto: por donde pasa el
// centro, todo, y de ahí al filo del pincel, lo que se alcanza sin cruzar ninguno. `linea` va en
// fracciones de la foto, y `radio`, en las de su lado largo.
func Pasada(foto *image.NRGBA, linea []Punto, radio float64) *image.Alpha {
	w, h := foto.Rect.Dx(), foto.Rect.Dy()
	coge := image.NewAlpha(image.Rect(0, 0, w, h))
	if len(linea) == 0 {
		return coge
	}
	r := max(1, radio*float64(max(w, h)))
	enPixeles := make([]Punto, len(linea))
	caja := image.Rectangle{}
	for i, p := range linea {
		x, y := p[0]*float64(w), p[1]*float64(h)
		enPixeles[i] = Punto{x, y}
		caja = caja.Union(image.Rect(int(math.Floor(x-r)), int(math.Floor(y-r)), int(math.Ceil(x+r))+1, int(math.Ceil(y+r))+1))
	}
	caja = caja.Intersect(coge.Rect)
	bw := caja.Dx()
	lejos := make([]float32, bw*caja.Dy()) // menos de cero: no lo toca el pincel
	var cola monton
	for i := range lejos {
		d := aLaLinea(enPixeles, float64(caja.Min.X+i%bw)+0.5, float64(caja.Min.Y+i/bw)+0.5)
		switch {
		case d > r:
			lejos[i] = -1
		case d <= max(0.75, r*alma):
			cola = append(cola, paso{donde: i})
		default:
			lejos[i] = math.MaxFloat32
		}
	}
	color := func(i, c int) float64 {
		return float64(foto.Pix[foto.PixOffset(caja.Min.X+i%bw, caja.Min.Y+i/bw)+c])
	}
	for len(cola) > 0 {
		k := heap.Pop(&cola).(paso) //nolint:errcheck,forcetypeassert // la cola solo lleva pasos
		if k.lleva > lejos[k.donde] {
			continue
		}
		coge.Pix[(caja.Min.Y+k.donde/bw)*coge.Stride+caja.Min.X+k.donde%bw] = 255
		for lado, v := range [...]int{k.donde - 1, k.donde + 1, k.donde - bw, k.donde + bw} {
			if v < 0 || v >= len(lejos) || lejos[v] < 0 || (lado < 2 && v/bw != k.donde/bw) {
				continue
			}
			salto := 0.0
			for c := range 3 {
				salto = max(salto, math.Abs(color(k.donde, c)-color(v, c)))
			}
			// El grano de la foto no cuenta: solo lo que cambia de verdad.
			lleva := k.lleva + float32(max(0, salto/255-0.012))
			if lleva < lejos[v] && lleva <= aguanta {
				lejos[v] = lleva
				heap.Push(&cola, paso{v, lleva})
			}
		}
	}
	return coge
}

// aLaLinea es lo que hay de un punto a la línea.
func aLaLinea(linea []Punto, x, y float64) float64 {
	cerca := math.Hypot(x-linea[0][0], y-linea[0][1])
	for i := 1; i < len(linea); i++ {
		a, b := linea[i-1], linea[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		s := 0.0
		if largo := dx*dx + dy*dy; largo > 0 {
			s = min(1, max(0, ((x-a[0])*dx+(y-a[1])*dy)/largo))
		}
		cerca = min(cerca, math.Hypot(x-a[0]-s*dx, y-a[1]-s*dy))
	}
	return cerca
}
