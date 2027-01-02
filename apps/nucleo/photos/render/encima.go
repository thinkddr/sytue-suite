// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"image/draw"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"git.sytue.eu/sytue/one/apps/nucleo/fuentes"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// ladoSombra es el lado largo en el que se desenfoca una sombra: es suave, y a tamaño real
// serían cientos de megas en una foto de 24 Mpx.
const ladoSombra = 1024

// encimaDe es dónde se nota una forma o un texto, y su color si no es uno solo: el contorno y
// la sombra van por debajo, y los tres se funden juntos con la foto.
func encimaDe(parar parada, p domain.Paso, w, h int) (alfa, operacion, int) {
	q := p.Params
	largo := float64(max(w, h))
	dentro, contorno, pesa := coberturaDe(parar, p, w, h, q["borde"]*largo)
	if q["borde"] == 0 && q["sombra"] == 0 {
		return dentro, nil, pesa
	}
	sombra := nada
	if q["sombra"] > 0 {
		k := min(1, ladoSombra/largo)
		sw, sh := max(1, int(math.Round(float64(w)*k))), max(1, int(math.Round(float64(h)*k)))
		lado := float64(max(sw, sh))
		a, b, _ := coberturaDe(parar, p, sw, sh, q["borde"]*lado)
		plano := image.NewNRGBA(image.Rect(0, 0, sw, sh))
		porFilas(sh, func(y int) {
			for x := range sw {
				plano.Pix[plano.PixOffset(x, y)] = a8(max(a(nil, x, y), b(nil, x, y)))
			}
		})
		plano = desenfocar(plano, q["sombraradio"]/2*lado)
		sen, cos := math.Sincos(q["sombraangulo"] * math.Pi / 180)
		dx, dy := q["sombradistancia"]*lado*cos, q["sombradistancia"]*lado*sen
		kx, ky := float64(sw)/float64(w), float64(sh)/float64(h)
		sombra = func(_ *rgb, x, y int) float64 {
			u, v := (float64(x)+0.5)*kx-dx, (float64(y)+0.5)*ky-dy
			if u < 0 || v < 0 || u > float64(sw) || v > float64(sh) {
				return 0
			}
			var m [4]uint8
			bilineal(plano, u-0.5, v-0.5, m[:])
			return float64(m[0]) / 255 * q["sombra"]
		}
		pesa += len(plano.Pix)
	}
	capas := [3]struct {
		donde alfa
		color rgb
	}{
		{sombra, rgb{q["rs"], q["gs"], q["bs"]}},
		{contorno, rgb{q["rb"], q["gb"], q["bb"]}},
		{dentro, rgb{q["r"], q["g"], q["b"]}},
	}
	donde := func(_ *rgb, x, y int) float64 {
		deja := 1.0
		for i := range capas {
			deja *= 1 - capas[i].donde(nil, x, y)
		}
		return 1 - deja
	}
	return donde, func(c, _ *rgb, x, y int) {
		var s rgb
		total := 0.0
		for i := range capas {
			a := capas[i].donde(nil, x, y)
			for j := range s {
				s[j] += (capas[i].color[j] - s[j]) * a
			}
			total += (1 - total) * a
		}
		for j := range s {
			c[j] = s[j] / max(total, 1e-6)
		}
	}, pesa
}

func nada(*rgb, int, int) float64 { return 0 }

// coberturaDe es lo que ocupa una forma o un texto y lo que ocupa con `borde` píxeles más por
// cada lado, y lo que pesan sus planos.
func coberturaDe(parar parada, p domain.Paso, w, h int, borde float64) (dentro, contorno alfa, pesa int) {
	if p.Tipo == domain.PasoTexto {
		return textoDe(parar, p, w, h, borde)
	}
	d := formaDe(p, w, h)
	dentro = func(_ *rgb, x, y int) float64 { return clamp01(0.5 - d(float64(x)+0.5, float64(y)+0.5)) }
	if borde == 0 {
		return dentro, nada, 0
	}
	return dentro, func(_ *rgb, x, y int) float64 { return clamp01(0.5 + borde - d(float64(x)+0.5, float64(y)+0.5)) }, 0
}

// formaDe es a cuántos píxeles queda un punto del borde de una forma; dentro, negativos.
func formaDe(p domain.Paso, w, h int) func(x, y float64) float64 {
	q := p.Params
	x0, y0 := q["x"]*float64(w), q["y"]*float64(h)
	dx, dy := q["ancho"]*float64(w), q["alto"]*float64(h)
	medio := q["grosor"] * float64(max(w, h)) / 2
	cx, cy, ax, ay := x0+dx/2, y0+dy/2, max(math.Abs(dx)/2, 0.5), max(math.Abs(dy)/2, 0.5)
	var distancia func(x, y float64) float64
	switch int(q["figura"]) {
	case 0:
		distancia = func(x, y float64) float64 {
			ex, ey := math.Abs(x-cx)-ax, math.Abs(y-cy)-ay
			return math.Hypot(max(ex, 0), max(ey, 0)) + min(max(ex, ey), 0)
		}
	case 1:
		distancia = func(x, y float64) float64 {
			ex, ey := (x-cx)/ax, (y-cy)/ay
			k0, k1 := math.Hypot(ex, ey), math.Hypot(ex/ax, ey/ay)
			if k1 < 1e-9 {
				return -min(ax, ay)
			}
			return k0 * (k0 - 1) / k1
		}
	default:
		medio = max(medio, 0.5)
		largo := max(math.Hypot(dx, dy), 1e-6)
		ux, uy := dx/largo, dy/largo
		punta := min(largo, 8*medio)
		flecha := int(q["figura"]) == 3
		x1, y1 := x0+dx, y0+dy
		distancia = func(x, y float64) float64 {
			d := aSegmento(x, y, x0, y0, x1, y1)
			if flecha {
				bx, by := x1-ux*punta, y1-uy*punta
				d = min(d,
					aSegmento(x, y, x1, y1, bx-uy*punta*0.6, by+ux*punta*0.6),
					aSegmento(x, y, x1, y1, bx+uy*punta*0.6, by-ux*punta*0.6))
			}
			return d - medio
		}
		return distancia
	}
	if medio == 0 {
		return distancia
	}
	return func(x, y float64) float64 { return math.Abs(distancia(x, y)+medio) - medio } // hueca, por dentro
}

func aSegmento(x, y, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	s := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		s = clamp01(((x-x0)*dx + (y-y0)*dy) / l)
	}
	return math.Hypot(x-x0-s*dx, y-y0-s*dy)
}

// letras son las tres del texto, en el orden del parámetro `fuente`: las mismas que carga
// la web, que es lo que hace que lo que se escribió ocupe lo mismo al exportarlo.
var letras = [3]func() (*sfnt.Font, error){
	letra("IBMPlexSans-SemiBold.ttf"), letra("Figtree-Bold.ttf"), letra(fuentes.Mono),
}

func letra(fichero string) func() (*sfnt.Font, error) {
	return sync.OnceValues(func() (*sfnt.Font, error) { return sfnt.Parse(fuentes.Leer(fichero)) })
}

// interlinea y subida, en veces el tamaño de la letra: las de la web son las mismas.
const (
	interlinea = 1.2
	subida     = 0.95
)

// textoDe dibuja el texto centrado en (x, y), sin ajuste entre parejas de letras: el
// navegador y sfnt lo leen de tablas distintas, y así las dos cuentas son la misma suma.
// Con `borde`, además su contorno, y lo que pesan los planos, que son solo el trozo del marco
// que ocupa.
func textoDe(parar parada, p domain.Paso, w, h int, borde float64) (dentro, contorno alfa, pesa int) {
	f, err := letras[int(p.Params["fuente"])]()
	if err != nil { // Las letras van embebidas: solo si están rotas, y lo diría su prueba.
		return nada, nada, 0
	}
	var buf sfnt.Buffer
	ppem := fixed.I(int(f.UnitsPerEm()))
	cuerpo := p.Params["tamanyo"] * float64(h)
	escala := cuerpo / 64 / float64(f.UnitsPerEm())
	sen, cos := math.Sincos(p.Params["angulo"] * math.Pi / 180)
	cx, cy := p.Params["x"]*float64(w), p.Params["y"]*float64(h)
	lineas := strings.Split(p.Texto, "\n")
	porLetras := func(una func(trazado sfnt.Segments, en puntoDeLetra)) {
		for i, linea := range lineas {
			var ids []sfnt.GlyphIndex
			var avances []float64
			ancho := 0.0
			for _, c := range linea {
				id, _ := f.GlyphIndex(&buf, c)
				a, _ := f.GlyphAdvance(&buf, id, ppem, font.HintingNone)
				ids, avances = append(ids, id), append(avances, float64(a)*escala)
				ancho += avances[len(avances)-1]
			}
			x := -ancho / 2
			y := (float64(i)*interlinea + subida - float64(len(lineas))*interlinea/2) * cuerpo
			for k, id := range ids {
				if parar() != nil {
					return
				}
				if trazado, err := f.LoadGlyph(&buf, id, ppem, nil); err == nil && len(trazado) > 0 {
					una(trazado, func(q fixed.Point26_6) (float64, float64) {
						lx, ly := x+float64(q.X)*escala, y+float64(q.Y)*escala
						return cx + lx*cos - ly*sen, cy + lx*sen + ly*cos
					})
				}
				x += avances[k]
			}
		}
	}
	marco := image.Rect(0, 0, w, h)
	var ocupa image.Rectangle
	porLetras(func(trazado sfnt.Segments, en puntoDeLetra) {
		ocupa = ocupa.Union(cajaDeLetra(trazado, en).Inset(-int(math.Ceil(borde))).Intersect(marco))
	})
	if ocupa.Empty() {
		return nada, nada, 0
	}
	plano := image.NewAlpha(ocupa)
	porLetras(func(trazado sfnt.Segments, en puntoDeLetra) { dibujarLetra(plano, trazado, en) })
	if borde == 0 {
		return delPlano(plano), nada, len(plano.Pix)
	}
	gordo := image.NewAlpha(ocupa)
	porLetras(func(trazado sfnt.Segments, en puntoDeLetra) { contornearLetra(gordo, trazado, en, borde) })
	return delPlano(plano), delPlano(gordo), len(plano.Pix) + len(gordo.Pix)
}

func delPlano(plano *image.Alpha) alfa {
	return func(_ *rgb, x, y int) float64 {
		if !(image.Point{X: x, Y: y}).In(plano.Rect) {
			return 0
		}
		return float64(plano.Pix[plano.PixOffset(x, y)]) / 255
	}
}

// contornearLetra repasa el trazado de una letra con un lápiz redondo de `borde` píxeles por
// cada lado, como `strokeText` en el navegador.
func contornearLetra(plano *image.Alpha, trazado sfnt.Segments, en puntoDeLetra, borde float64) {
	var ix, iy, x, y float64 // dónde empezó este contorno y dónde va el lápiz
	recta := func(x1, y1 float64) {
		caja := image.Rect(
			int(math.Floor(min(x, x1)-borde)), int(math.Floor(min(y, y1)-borde)),
			int(math.Ceil(max(x, x1)+borde))+1, int(math.Ceil(max(y, y1)+borde))+1,
		).Intersect(plano.Rect)
		for py := caja.Min.Y; py < caja.Max.Y; py++ {
			fila := plano.Pix[plano.PixOffset(plano.Rect.Min.X, py):]
			for px := caja.Min.X; px < caja.Max.X; px++ {
				if v := &fila[px-plano.Rect.Min.X]; *v < 255 {
					*v = max(*v, a8(borde+0.5-aSegmento(float64(px)+0.5, float64(py)+0.5, x, y, x1, y1)))
				}
			}
		}
		x, y = x1, y1
	}
	for _, s := range trazado {
		x0, y0 := x, y
		ax, ay := en(s.Args[0])
		bx, by := en(s.Args[1])
		cx, cy := en(s.Args[2])
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			recta(ix, iy)
			ix, iy, x, y = ax, ay, ax, ay
		case sfnt.SegmentOpLineTo:
			recta(ax, ay)
		case sfnt.SegmentOpQuadTo:
			for i := range 8 {
				t := float64(i+1) / 8
				u := 1 - t
				recta(u*u*x0+2*u*t*ax+t*t*bx, u*u*y0+2*u*t*ay+t*t*by)
			}
		case sfnt.SegmentOpCubeTo:
			for i := range 12 {
				t := float64(i+1) / 12
				u := 1 - t
				recta(u*u*u*x0+3*u*u*t*ax+3*u*t*t*bx+t*t*t*cx, u*u*u*y0+3*u*u*t*ay+3*u*t*t*by+t*t*t*cy)
			}
		}
	}
	recta(ix, iy)
}

// puntoDeLetra lleva un punto del trazado a su sitio en el marco.
type puntoDeLetra = func(fixed.Point26_6) (float64, float64)

// cajaDeLetra es lo que ocupa una letra, que puede salirse del marco.
func cajaDeLetra(trazado sfnt.Segments, en puntoDeLetra) image.Rectangle {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, s := range trazado {
		n := map[sfnt.SegmentOp]int{sfnt.SegmentOpMoveTo: 1, sfnt.SegmentOpLineTo: 1, sfnt.SegmentOpQuadTo: 2, sfnt.SegmentOpCubeTo: 3}[s.Op]
		for _, q := range s.Args[:n] {
			x, y := en(q)
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	return image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1))+1, int(math.Ceil(y1))+1)
}

// dibujarLetra rellena una letra en su propia caja, que es lo que cuesta memoria: un lienzo
// del tamaño de la foto serían cientos de megas en una de 24 Mpx. Lo que se sale del marco
// tampoco se guarda, que una letra puede ser mucho más grande que él.
func dibujarLetra(plano *image.Alpha, trazado sfnt.Segments, en puntoDeLetra) {
	caja := cajaDeLetra(trazado, en).Intersect(plano.Rect)
	if caja.Empty() {
		return
	}
	a := func(q fixed.Point26_6) (float32, float32) {
		x, y := en(q)
		return float32(x - float64(caja.Min.X)), float32(y - float64(caja.Min.Y))
	}
	r := vector.NewRasterizer(caja.Dx(), caja.Dy())
	for _, s := range trazado {
		ax, ay := a(s.Args[0])
		bx, by := a(s.Args[1])
		dx, dy := a(s.Args[2])
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			r.ClosePath()
			r.MoveTo(ax, ay)
		case sfnt.SegmentOpLineTo:
			r.LineTo(ax, ay)
		case sfnt.SegmentOpQuadTo:
			r.QuadTo(ax, ay, bx, by)
		case sfnt.SegmentOpCubeTo:
			r.CubeTo(ax, ay, bx, by, dx, dy)
		}
	}
	r.ClosePath()
	letra := image.NewAlpha(image.Rect(0, 0, caja.Dx(), caja.Dy()))
	r.Draw(letra, letra.Rect, image.Opaque, image.Point{})
	draw.Draw(plano, caja, letra, image.Point{}, draw.Over)
}

// cajaDe es el trozo del marco que puede ocupar una capa: el de su forma o su texto, y si no,
// entero.
func (q *pintor) cajaDe(p domain.Paso) image.Rectangle {
	marco := image.Rect(0, 0, q.w, q.h)
	largo := float64(max(q.w, q.h))
	v := p.Params
	mas := v["borde"]*largo + 2
	if v["sombra"] > 0 {
		mas += (v["sombradistancia"] + 1.5*v["sombraradio"]) * largo
	}
	var r image.Rectangle
	switch p.Tipo {
	case domain.PasoImagen:
		src := q.otras.de(p, q.enSitio())
		if src == nil {
			return image.Rectangle{}
		}
		return colocar(v, q.w, q.h, src).caja(marco)
	case domain.PasoTrazado:
		return q.dibujar(p).Dibujo.Caja().Intersect(marco)
	case domain.PasoForma:
		x0, y0 := v["x"]*float64(q.w), v["y"]*float64(q.h)
		x1, y1 := x0+v["ancho"]*float64(q.w), y0+v["alto"]*float64(q.h)
		if v["figura"] >= 2 {
			mas += 6 * v["grosor"] * largo // la punta de la flecha
		}
		r = image.Rect(int(min(x0, x1)), int(min(y0, y1)), int(math.Ceil(max(x0, x1)))+1, int(math.Ceil(max(y0, y1)))+1)
	case domain.PasoTexto:
		// El texto girado cabe en el círculo de su diagonal, y una letra se sale de su avance.
		ancho, alto := MedidaDelTexto(p, float64(q.h))
		medio := math.Hypot(ancho, alto)/2 + v["tamanyo"]*float64(q.h)
		cx, cy := v["x"]*float64(q.w), v["y"]*float64(q.h)
		r = image.Rect(int(cx-medio), int(cy-medio), int(cx+medio)+1, int(cy+medio)+1)
	default:
		return marco
	}
	return r.Inset(-int(math.Ceil(mas))).Intersect(marco)
}
