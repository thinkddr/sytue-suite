// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"image/draw"
	"slices"
)

// «Ajustar al contenido»: el zoom con que lo que tiene la página llena el ancho, sin sus márgenes. En
// la web, `useLoDibujado` de `VistaDividida.tsx`.

// hojaDibujada es una de la fila a la que se ajusta: lo que mide de ancho, y de dónde a dónde tiene
// algo, en puntos y como se ve.
type hojaDibujada struct {
	pagina       int
	ancho        float64
	desde, hasta float64
}

// lasAjustadas son las páginas a las que se ajusta el zoom, desde 1: una, o las dos de su fila.
func (p *Pantalla) lasAjustadas() []int {
	total := len(p.Contenido.Paginas)
	n := min(max(p.ajustada, 1), total)
	if !p.DosPaginas {
		return []int{n}
	}
	n -= (n - 1) % 2
	if n == total {
		return []int{n}
	}
	return []int{n, n + 1}
}

// filaDibujada es lo que tienen dibujado las páginas a las que se ajusta; ninguna, si están en blanco.
// `sabe` es falso mientras no haya llegado el dibujo de alguna. Se mide una vez al pedir el ajuste, y no
// con cada cambio: un comentario en el margen no mueve el zoom.
func (p *Pantalla) filaDibujada() (fila []hojaDibujada, sabe bool) {
	if p.tinta == nil {
		p.tinta = map[int]CajaSVG{}
	}
	for _, n := range p.lasAjustadas() {
		pag := p.Contenido.Paginas[n-1]
		caja, medida := p.tinta[n]
		if !medida {
			img := p.imagenes[n]
			if img == nil {
				img = p.viejas[n]
			}
			if img == nil && !p.fallidas[n] {
				return nil, false
			}
			caja = cajaDeTinta(img, pag)
			p.tinta[n] = caja
		}
		if caja.Ancho > 0 {
			desde, hasta := aLoAncho(caja, pag, p.giro)
			fila = append(fila, hojaDibujada{pagina: n, ancho: girada(pag, p.giro).Ancho, desde: desde, hasta: hasta})
		}
	}
	return fila, true
}

// anchoDeFila va de donde empieza lo de la primera a donde acaba lo de la última, sin el hueco.
func anchoDeFila(fila []hojaDibujada) float64 {
	una, otra := fila[0], fila[len(fila)-1]
	if len(fila) == 1 {
		return una.hasta - una.desde
	}
	return una.ancho - una.desde + otra.hasta
}

// enMedioDeLoDibujado es el desplazamiento que deja en medio lo que tiene esa fila, si se ajusta a ello.
func (p *Pantalla) enMedioDeLoDibujado() (x float32, hay bool) {
	if p.Ajuste != AjusteContenido || p.Contenido == nil || len(p.Contenido.Paginas) == 0 {
		return 0, false
	}
	fila, _ := p.filaDibujada()
	if len(fila) == 0 || len(p.hojas) < fila[len(fila)-1].pagina {
		return 0, false
	}
	en := func(h hojaDibujada, punto float64) float32 {
		return p.hojas[h.pagina-1].Position().X + float32(punto*p.Zoom)
	}
	una, otra := fila[0], fila[len(fila)-1]
	return max((en(una, una.desde)+en(otra, otra.hasta)-p.desplazar.Size().Width)/2, 0), true
}

// alLlegarElDibujo ajusta la ventana que lo esperaba.
func (p *Pantalla) alLlegarElDibujo(n int) {
	if p.Ajuste != AjusteContenido || p.Contenido == nil || p.desplazar == nil {
		return
	}
	if _, medida := p.tinta[n]; medida || !slices.Contains(p.lasAjustadas(), n) {
		return
	}
	p.encajar(p.anclar())
}

// aLoAncho es de dónde a dónde va esa caja a lo ancho de la página, vista con ese giro.
func aLoAncho(c CajaSVG, pag Pagina, giro int) (desde, hasta float64) {
	v := girarCaja(c, giro, pag.Ancho, pag.Alto)
	return v.X, v.X + v.Ancho
}

// cajaDeTinta es la parte de la página que no es papel en blanco, en sus puntos; vacía si lo es toda o no
// hay dibujo. En el motor, `cajaDeLoDibujado`.
func cajaDeTinta(img image.Image, pag Pagina) CajaSVG {
	if img == nil || img.Bounds().Empty() {
		return CajaSVG{}
	}
	pix, b := aRGBA(img), img.Bounds()
	const blanco = 0xf0
	x0, y0, x1, y1 := b.Dx(), b.Dy(), 0, 0
	for y := range b.Dy() {
		fila := pix.Pix[y*pix.Stride:][:b.Dx()*4]
		for x := range b.Dx() {
			if q := fila[x*4:][:3]; q[0] < blanco || q[1] < blanco || q[2] < blanco {
				x0, x1 = min(x0, x), max(x1, x+1)
				y0, y1 = min(y0, y), y+1
			}
		}
	}
	if x1 == 0 {
		return CajaSVG{}
	}
	ex, ey := pag.Ancho/float64(b.Dx()), pag.Alto/float64(b.Dy())
	return CajaSVG{X: float64(x0) * ex, Y: float64(y0) * ey, Ancho: float64(x1-x0) * ex, Alto: float64(y1-y0) * ey}
}

// aRGBA es esa imagen con sus píxeles a mano, desde (0, 0).
func aRGBA(img image.Image) *image.RGBA {
	if x, es := img.(*image.RGBA); es && x.Rect.Min == (image.Point{}) {
		return x
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, img, b.Min, draw.Src)
	return out
}
