// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/image/vector"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/camino"
)

// maxLadoSombra acota el mapa de una sombra: difuminada, con esto sobra.
const maxLadoSombra = 640

// Sombra es la de unos trazos en una caja de w×h: su silueta, difuminada con esa desviación
// típica, de un color y con esa opacidad. Es un mapa, que PDF no difumina. Va donde los trazos: la
// mueve quien la pide.
func Sombra(trazos []Trazo, w, h, sigma float64, tinta string, alfa float64) (Trazo, bool) {
	margen := 3 * sigma
	w, h = w+2*margen, h+2*margen
	q := min(1, maxLadoSombra/max(w, h))
	s := silueta{w: max(1, int(math.Ceil(w*q))), h: max(1, int(math.Ceil(h*q))), q: q, margen: margen}
	s.alfa = make([]float64, s.w*s.h)
	for _, t := range trazos {
		s.trazo(t)
	}
	mapa, ok := MapaDeSombra(s.alfa, s.w, sigma*q, tinta, alfa)
	return Trazo{Imagen: mapa, X: -margen, Y: -margen, Ancho: float64(s.w) / q, Alto: float64(s.h) / q}, ok
}

// MapaDeSombra difumina y tiñe una silueta, que es la opacidad de 0 a 1 de cada punto de un mapa de
// ese ancho: un PNG.
func MapaDeSombra(silueta []float64, ancho int, sigma float64, tinta string, alfa float64) ([]byte, bool) {
	n, err := strconv.ParseUint(tinta, 16, 32)
	if err != nil {
		return nil, false
	}
	alto := len(silueta) / ancho
	difuminar(silueta, ancho, alto, sigma)
	img := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	for i, a := range silueta {
		img.SetNRGBA(i%ancho, i/ancho, color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: uint8(math.Round(255 * a * alfa))}) //nolint:gosec // G115: a y alfa no pasan de 1
	}
	var b bytes.Buffer
	if png.Encode(&b, img) != nil {
		return nil, false
	}
	return b.Bytes(), true
}

// BordesSuaves deja de una imagen la mitad de dentro de su borde difuminado, con esa desviación típica en
// píxeles.
func BordesSuaves(img *image.NRGBA, sigma float64) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	// Un aire transparente alrededor: el borde de la imagen también es un borde.
	aire := int(math.Ceil(3 * sigma))
	an := w + 2*aire
	alfa := make([]float64, an*(h+2*aire))
	for y := range h {
		for x := range w {
			alfa[(y+aire)*an+x+aire] = float64(img.Pix[y*img.Stride+4*x+3]) / 255
		}
	}
	difuminar(alfa, an, h+2*aire, sigma)
	for y := range h {
		for x := range w {
			i := y*img.Stride + 4*x + 3
			img.Pix[i] = uint8(math.Round(float64(img.Pix[i]) * min(1, max(0, 2*alfa[(y+aire)*an+x+aire]-1)))) //nolint:gosec // G115: no pasa de 255
		}
	}
}

// SombrasDentro pinta en la imagen su sombra interior y su bisel (escena.SombrasDentro), a `k` píxeles por
// px: lo que queda dentro de ella y fuera de su silueta corrida y difuminada.
func SombrasDentro(img *image.NRGBA, sombras []escena.SombraDentro, k float64) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	for _, s := range sombras {
		n, err := strconv.ParseUint(strings.TrimPrefix(s.Color, "#"), 16, 32)
		if err != nil {
			continue
		}
		tinta := [3]float64{float64(n >> 16 & 255), float64(n >> 8 & 255), float64(n & 255)}
		dx, dy := int(math.Round(s.DX*k)), int(math.Round(s.DY*k))
		aire := int(math.Ceil(3*s.Sigma*k)) + max(dx, -dx, dy, -dy) // también se mira corrida
		an, al := w+2*aire, h+2*aire
		alfa := make([]float64, an*al)
		for y := range h {
			for x := range w {
				alfa[(y+aire)*an+x+aire] = float64(img.Pix[y*img.Stride+4*x+3]) / 255
			}
		}
		difuminar(alfa, an, al, s.Sigma*k)
		for y := range h {
			for x := range w {
				i := y*img.Stride + 4*x
				if img.Pix[i+3] == 0 {
					continue
				}
				a := s.Alfa * (1 - alfa[(y+aire-dy)*an+x+aire-dx])
				if s.Canto {
					a *= alfa[(y+aire+dy)*an+x+aire+dx]
				}
				for c := range 3 {
					img.Pix[i+c] = uint8(math.Round(float64(img.Pix[i+c])*(1-a) + tinta[c]*a)) //nolint:gosec // G115: entre dos colores
				}
			}
		}
	}
}

// silueta es la opacidad de unos trazos en un mapa a escala q, con un margen alrededor.
type silueta struct {
	w, h      int
	q, margen float64
	alfa      []float64
}

func (s *silueta) punto(x, y float64) (float32, float32) {
	return float32((x + s.margen) * s.q), float32((y + s.margen) * s.q)
}

func (s *silueta) trazo(t Trazo) {
	if t.Imagen != nil {
		s.imagen(t)
		return
	}
	tramos := lineasDe(t.D)
	if _, ok := colorPDF(t.Relleno); ok {
		s.sumar(s.rellenar(tramos), nil)
	}
	if _, ok := colorPDF(t.Color); !ok || t.Grosor <= 0 {
		return
	}
	// El filete, un rectángulo por segmento.
	r := vector.NewRasterizer(s.w, s.h)
	for _, l := range tramos {
		for i := 1; i < len(l); i++ {
			a, b := l[i-1], l[i]
			largo := math.Hypot(b[0]-a[0], b[1]-a[1])
			if largo == 0 {
				continue
			}
			nx, ny := (a[1]-b[1])/largo*t.Grosor/2, (b[0]-a[0])/largo*t.Grosor/2
			r.MoveTo(s.punto(a[0]+nx, a[1]+ny))
			r.LineTo(s.punto(b[0]+nx, b[1]+ny))
			r.LineTo(s.punto(b[0]-nx, b[1]-ny))
			r.LineTo(s.punto(a[0]-nx, a[1]-ny))
			r.ClosePath()
		}
	}
	s.sumar(r, nil)
}

func (s *silueta) rellenar(tramos [][][2]float64) *vector.Rasterizer {
	r := vector.NewRasterizer(s.w, s.h)
	for _, l := range tramos {
		for i, p := range l {
			if i == 0 {
				r.MoveTo(s.punto(p[0], p[1]))
			} else {
				r.LineTo(s.punto(p[0], p[1]))
			}
		}
		r.ClosePath()
	}
	return r
}

// imagen pone lo opaco de una imagen, dentro de su recorte.
func (s *silueta) imagen(t Trazo) {
	img, _, err := image.Decode(bytes.NewReader(t.Imagen))
	if err != nil {
		return
	}
	x0, y0 := s.punto(t.X, t.Y)
	x1, y1 := s.punto(t.X+t.Ancho, t.Y+t.Alto)
	mapa := image.NewNRGBA(image.Rect(0, 0, s.w, s.h))
	draw.ApproxBiLinear.Scale(mapa, image.Rect(int(x0), int(y0), int(math.Ceil(float64(x1))), int(math.Ceil(float64(y1)))), img, img.Bounds(), draw.Src, nil)
	d := t.D
	if d == "" {
		d = Rectangulo(t.X, t.Y, t.Ancho, t.Alto)
	}
	s.sumar(s.rellenar(lineasDe(d)), mapa)
}

// sumar añade lo pintado; con `mapa`, por su opacidad.
func (s *silueta) sumar(r *vector.Rasterizer, mapa *image.NRGBA) {
	m := image.NewAlpha(image.Rect(0, 0, s.w, s.h))
	r.Draw(m, m.Bounds(), image.Opaque, image.Point{})
	for i := range s.alfa {
		a := float64(m.Pix[i]) / 255
		if mapa != nil {
			a *= float64(mapa.Pix[4*i+3]) / 255
		}
		s.alfa[i] = max(s.alfa[i], a)
	}
}

// difuminar es una gaussiana, primero por filas y después por columnas.
func difuminar(alfa []float64, ancho, alto int, sigma float64) {
	radio := int(math.Ceil(3 * sigma))
	pesos, suma := make([]float64, 2*radio+1), 0.0
	for i := range pesos {
		x := float64(i-radio) / max(sigma, 0.01)
		pesos[i] = math.Exp(-x * x / 2)
		suma += pesos[i]
	}
	pasada := func(largo, saltos, paso, salto int) {
		fila := make([]float64, largo)
		for j := range saltos {
			for i := range fila {
				fila[i] = alfa[j*salto+i*paso]
			}
			for i := range largo {
				v := 0.0
				for k, p := range pesos {
					if n := i + k - radio; n >= 0 && n < largo {
						v += p * fila[n]
					}
				}
				alfa[j*salto+i*paso] = v / suma
			}
		}
	}
	pasada(ancho, alto, 1, ancho)
	pasada(alto, ancho, ancho, 1)
}

// lineasDe es un trazado en líneas rectas, cada tramo suyo aparte.
func lineasDe(d string) (out [][][2]float64) {
	const pasos = 12 // por curva
	var cur [][2]float64
	cerrar := func() {
		if len(cur) > 1 {
			out = append(out, cur)
		}
		cur = nil
	}
	for _, op := range camino.PDF(d) {
		partes := strings.Fields(op)
		n := make([]float64, len(partes)-1)
		for i := range n {
			n[i], _ = strconv.ParseFloat(partes[i], 64)
		}
		switch partes[len(partes)-1] {
		case "m":
			cerrar()
			cur = append(cur, [2]float64{n[0], n[1]})
		case "l":
			cur = append(cur, [2]float64{n[0], n[1]})
		case "c":
			p := cur[len(cur)-1]
			for i := 1; i <= pasos; i++ {
				t := float64(i) / pasos
				u := 1 - t
				bez := func(k int) float64 {
					return u*u*u*p[k] + 3*u*u*t*n[k] + 3*u*t*t*n[2+k] + t*t*t*n[4+k]
				}
				cur = append(cur, [2]float64{bez(0), bez(1)})
			}
		case "h":
			if len(cur) > 0 {
				cur = append(cur, cur[0])
				cerrar()
			}
		}
	}
	cerrar()
	return out
}
