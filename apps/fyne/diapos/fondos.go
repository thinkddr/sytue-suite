// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// # De qué color es lo que hay detrás de una caja
//
// Es `slides/fondos.ts`, que cuenta las reglas: una rejilla de puntos de la caja y, en cada uno, lo
// que lo tapa pintado de abajo arriba. Los casos van con los de `diapos-accesibilidad.json`.

// pixeles es una imagen reducida: lo que mide la de verdad y los de la pequeña.
type pixeles struct {
	nw, nh float64
	img    *image.NRGBA
}

// parteDeFondo es un color y la parte de la caja que lo tiene detrás (de 0 a 1).
type parteDeFondo struct {
	color color.NRGBA
	parte float64
}

const (
	puntosDeRejilla = 8
	anchoEscenario  = 960.0
	// ladoReducida es el lado mayor de la imagen reducida (LADO de la web).
	ladoReducida = 64
)

var reducidas = struct {
	mu sync.Mutex
	m  map[string]*pixeles
}{m: map[string]*pixeles{}}

// pixelesDe es la imagen incrustada, reducida a la media de cada trozo; nil si no se puede leer.
func pixelesDe(src string) *pixeles {
	reducidas.mu.Lock()
	defer reducidas.mu.Unlock()
	if p, ok := reducidas.m[src]; ok {
		return p
	}
	var p *pixeles
	if img, ok := dibujo.Imagen(src); ok {
		p = reducir(img)
	}
	if len(reducidas.m) >= ladoReducida {
		clear(reducidas.m)
	}
	reducidas.m[src] = p
	return p
}

func reducir(img image.Image) *pixeles {
	b := img.Bounds()
	nw, nh := b.Dx(), b.Dy()
	if nw <= 0 || nh <= 0 {
		return nil
	}
	s := min(1, float64(ladoReducida)/float64(max(nw, nh)))
	w, h := max(1, int(math.Round(float64(nw)*s))), max(1, int(math.Round(float64(nh)*s)))
	entera := image.NewRGBA(image.Rect(0, 0, nw, nh)) // multiplicada por su opacidad: la media es la buena
	draw.Draw(entera, entera.Bounds(), img, b.Min, draw.Src)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			out.Set(x, y, mediaDe(entera, image.Rect(x*nw/w, y*nh/h, max(x*nw/w+1, (x+1)*nw/w), max(y*nh/h+1, (y+1)*nh/h))))
		}
	}
	return &pixeles{nw: float64(nw), nh: float64(nh), img: out}
}

func mediaDe(img *image.RGBA, r image.Rectangle) color.RGBA {
	var suma [4]int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for i := img.PixOffset(r.Min.X, y); i < img.PixOffset(r.Max.X, y); i++ {
			suma[i%4] += int(img.Pix[i])
		}
	}
	n := r.Dx() * r.Dy()
	return color.RGBA{uint8(suma[0] / n), uint8(suma[1] / n), uint8(suma[2] / n), uint8(suma[3] / n)} //nolint:gosec // medias de bytes
}

// tinte es un color sin redondear con su opacidad.
type tinte struct{ r, g, b, a float64 }

func tinteDe(c color.NRGBA) tinte {
	return tinte{float64(c.R), float64(c.G), float64(c.B), float64(c.A) / 255}
}

func (t tinte) sobre(d tinte) tinte {
	mezcla := func(x, y float64) float64 { return float64(x*t.a) + float64(y*(1-t.a)) }
	return tinte{mezcla(t.r, d.r), mezcla(t.g, d.g), mezcla(t.b, d.b), 1}
}

func (t tinte) redondo() color.NRGBA {
	r := func(v float64) uint8 { return uint8(math.Floor(v + 0.5)) }
	return color.NRGBA{r(t.r), r(t.g), r(t.b), 255}
}

// en es el píxel en (u, v), de 0 a 1.
func (p *pixeles) en(u, v float64) tinte {
	b := p.img.Bounds()
	i := func(t float64, n int) int { return min(max(int(math.Floor(t*float64(n))), 0), n-1) }
	return tinteDe(p.img.NRGBAAt(i(u, b.Dx()), i(v, b.Dy())))
}

// loQuePinta dice qué hace una caja en un punto: nada, un color, o algo que no se sabe.
type loQuePinta int

const (
	pintaNada loQuePinta = iota
	pintaColor
	pintaNoSeSabe
)

// pintaEn es lo que pinta `c` en el punto (u, v) de su caja, que mide `w` × `h` px.
func pintaEn(c Caja, u, v, w, h float64, leer func(string) *pixeles) (tinte, loQuePinta) {
	if u < 0 || u > 1 || v < 0 || v > 1 || esLinea(c) {
		return tinte{}, pintaNada
	}
	if c.Tipo == "image" {
		return pintaImagen(c, u, v, w, h, leer)
	}
	relleno, ok := rellenoOpaco(c)
	switch {
	case !ok && (seEscribe(c) || c.Tipo == "shape"):
		return tinte{}, pintaNada
	case ok && c.Forma == "ellipse" && float64((u-0.5)*(u-0.5))+float64((v-0.5)*(v-0.5)) > 0.25:
		return tinte{}, pintaNada
	case ok && (c.Forma == "ellipse" || c.Forma == "rect"):
		return tinteDe(relleno), pintaColor
	}
	return tinte{}, pintaNoSeSabe
}

// pintaImagen es pintaEn de una imagen, con su recorte y su volteo.
func pintaImagen(c Caja, u, v, w, h float64, leer func(string) *pixeles) (tinte, loQuePinta) {
	p := leer(c.Src)
	if p == nil {
		return tinte{}, pintaNoSeSabe
	}
	if cierto(c.VolteoH) {
		u = 1 - u
	}
	if cierto(c.VolteoV) {
		v = 1 - v
	}
	ventana, img := dibujo.Encuadre(p.nw, p.nh, w, h, c.Recorte.Limpio())
	x, y := float64(u*w)-ventana.X, float64(v*h)-ventana.Y
	if x < 0 || y < 0 || x > ventana.W || y > ventana.H {
		return tinte{}, pintaNada
	}
	t := p.en((x-img.X)/img.W, (y-img.Y)/img.H)
	if tono, ok := escena.LeerCorreccion(c.Tono); ok {
		n := t.redondo()
		n.R, n.G, n.B = tono.Pixel(n.R, n.G, n.B)
		t.r, t.g, t.b = float64(n.R), float64(n.G), float64(n.B)
	}
	return t, pintaColor
}

// fondoDeDiapo es lo que va debajo de todo: un color y, si la lleva, una imagen que la cubre.
type fondoDeDiapo struct {
	color  color.NRGBA
	imagen string
}

// punto pinta, de abajo arriba, lo que hay en (x, y) px de la diapositiva; false si no se sabe.
func (f fondoDeDiapo) punto(x, y, alto float64, detras []Caja, leer func(string) *pixeles) (tinte, bool) {
	t, seSabe := tinteDe(f.color), true
	if f.imagen != "" {
		p := leer(f.imagen)
		if seSabe = p != nil; seSabe {
			s := max(anchoEscenario/p.nw, alto/p.nh) // `cover`, centrada
			t = p.en((x-anchoEscenario/2)/(p.nw*s)+0.5, (y-alto/2)/(p.nh*s)+0.5).sobre(t)
		}
	}
	for _, c := range detras {
		w, h := c.W/100*anchoEscenario, c.H/100*alto
		if w <= 0 || h <= 0 {
			continue
		}
		sen, cos := math.Sincos(-GiroDe(c) * math.Pi / 180)
		dx, dy := x-c.X/100*anchoEscenario-w/2, y-c.Y/100*alto-h/2
		suyo, que := pintaEn(c, (float64(dx*cos)-float64(dy*sen))/w+0.5, (float64(dx*sen)+float64(dy*cos))/h+0.5, w, h, leer)
		suyo.a *= OpacidadDe(c)
		switch {
		case que == pintaNada:
		case que == pintaColor && suyo.a == 1:
			t, seSabe = suyo, true
		case que == pintaNoSeSabe:
			seSabe = false
		default:
			t = suyo.sobre(t)
		}
	}
	return t, seSabe
}

// coloresDetras son los colores que hay detrás de `b`, del que más ocupa al que menos; ninguno si de
// la mitad no se sabe. De varios se da la luz, que es lo que cuenta para leer: en 16 grises.
func coloresDetras(b Caja, detras []Caja, f fondoDeDiapo, alto float64, leer func(string) *pixeles) []parteDeFondo {
	if OpacidadDe(b) < 1 {
		return nil
	}
	if c, ok := rellenoOpaco(b); ok {
		return []parteDeFondo{{c, 1}}
	}
	w, h := b.W/100*anchoEscenario, b.H/100*alto
	cx, cy := b.X/100*anchoEscenario+w/2, b.Y/100*alto+h/2
	sen, cos := math.Sincos(GiroDe(b) * math.Pi / 180)
	var puntos []color.NRGBA
	for k := range puntosDeRejilla * puntosDeRejilla {
		dx := (float64(float64(k%puntosDeRejilla)+0.5)/puntosDeRejilla - 0.5) * w
		dy := (float64(float64(k/puntosDeRejilla)+0.5)/puntosDeRejilla - 0.5) * h
		if t, ok := f.punto(cx+float64(dx*cos)-float64(dy*sen), cy+float64(dx*sen)+float64(dy*cos), alto, detras, leer); ok {
			puntos = append(puntos, t.redondo())
		}
	}
	if len(puntos)*2 < puntosDeRejilla*puntosDeRejilla {
		return nil
	}
	liso := !slices.ContainsFunc(puntos, func(c color.NRGBA) bool { return c != puntos[0] })
	cuentas := map[color.NRGBA]int{}
	for _, c := range puntos {
		if !liso {
			c = grisDe(c)
		}
		cuentas[c]++
	}
	out := make([]parteDeFondo, 0, len(cuentas))
	for c, n := range cuentas {
		out = append(out, parteDeFondo{c, float64(n) / float64(len(puntos))})
	}
	slices.SortFunc(out, func(x, y parteDeFondo) int {
		return cmp.Or(cmp.Compare(y.parte, x.parte), cmp.Compare(hexDe(x.color), hexDe(y.color)))
	})
	return out
}

// grisDe es el gris con la misma luz, en 16 pasos.
func grisDe(c color.NRGBA) color.NRGBA {
	l := rico.Luminancia(c)
	v := l * 12.92
	if l > 0.0031308 {
		v = 1.055*math.Pow(l, 1/2.4) - 0.055
	}
	g := uint8(math.Floor(v*15+0.5) * 17)
	return color.NRGBA{g, g, g, 255}
}

// rellenoOpaco es el de una forma que lo tiene.
func rellenoOpaco(c Caja) (color.NRGBA, bool) {
	if c.Tipo != "shape" || esLinea(c) || c.Relleno == "transparent" {
		return color.NRGBA{}, false
	}
	return editor.Hex(cmp.Or(NormalizarHex(escena.ColorMedio(c.Relleno)), rellenoForma))
}
