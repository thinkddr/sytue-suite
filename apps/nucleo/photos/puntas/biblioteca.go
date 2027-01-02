// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Pincel es uno de una biblioteca: una punta con su nombre y con lo que se pone al cogerlo.
type Pincel struct {
	Nombre string      `json:"nombre"`
	Radio  float64     `json:"radio"`
	Dureza float64     `json:"dureza"`
	Punta  model.Punta `json:"punta"`
	// Mezcla es cómo se funde lo que pinta; vacía, normal.
	Mezcla string `json:"mezcla,omitempty"`
	// Con es la herramienta con la que se coge, de [Herramientas]; vacía, la que esté puesta.
	Con string `json:"con,omitempty"`
}

// Herramientas son las que trabajan con un pincel de la biblioteca.
var Herramientas = []string{"pintar", "borrar", "pincel"}

// Fichero es una biblioteca guardada.
type Fichero struct {
	Version  int      `json:"version"`
	Nombre   string   `json:"nombre,omitempty"`
	Pinceles []Pincel `json:"pinceles"`
}

// Topes de un fichero de pinceles que viene de fuera.
const (
	MaxPinceles = 500
	MaxFichero  = 64 << 20
	maxRadio    = 0.5
	minRadio    = 0.0005
)

// Los ficheros que no son una biblioteca de pinceles.
var errNoEs = fmt.Errorf("%w: eso no es un fichero de pinceles", model.ErrInvalidInput)

// Leer abre una biblioteca: de las de aquí, o en el formato ABR, que es en el que se reparten casi
// todos los pinceles que hay por ahí.
func Leer(b []byte) (Fichero, error) {
	if len(b) > MaxFichero {
		return Fichero{}, errNoEs
	}
	if limpio := bytes.TrimSpace(b); len(limpio) > 0 && limpio[0] == '{' {
		return leerPropio(limpio)
	}
	pinceles, err := leerABR(b)
	if err != nil {
		return Fichero{}, err
	}
	return Fichero{Version: 1, Pinceles: pinceles}, nil
}

func leerPropio(b []byte) (f Fichero, err error) {
	if err := json.Unmarshal(b, &f); err != nil || f.Version != 1 || len(f.Pinceles) == 0 || len(f.Pinceles) > MaxPinceles {
		return Fichero{}, errNoEs
	}
	f.Nombre = recortado(f.Nombre)
	for i, p := range f.Pinceles {
		if err := p.Punta.Valida(); err != nil {
			return Fichero{}, err
		}
		f.Pinceles[i] = p.saneado()
	}
	return f, nil
}

// saneado es el mismo, sin nada que la app no pueda poner.
func (p Pincel) saneado() Pincel {
	p.Nombre = recortado(p.Nombre)
	p.Radio, p.Dureza = min(maxRadio, max(minRadio, p.Radio)), entre(p.Dureza)
	if !slices.Contains(model.Mezclas, p.Mezcla) {
		p.Mezcla = ""
	}
	if !slices.Contains(Herramientas, p.Con) {
		p.Con = ""
	}
	return p
}

// recortado es un nombre que se puede enseñar, venga de donde venga.
func recortado(s string) string {
	s = strings.TrimSpace(strings.Map(func(c rune) rune {
		if c == utf8.RuneError || unicode.IsControl(c) {
			return ' '
		}
		return c
	}, s))
	if r := []rune(s); len(r) > model.MaxNombre {
		s = string(r[:model.MaxNombre])
	}
	return s
}

// maxDibujado es lo que pueden ocupar juntos los dibujos de un pincel, con su papel y los de las
// puntas que lleva dentro: la mitad de lo que cabe pintado en una foto.
const maxDibujado = model.MaxPuntosPincel / 2 * 10

// ConForma es ese pincel con otro dibujo más, sacado de una imagen. `cual` es en qué punta: 0 la suya,
// y desde el 1, las que lleva dentro.
func ConForma(p model.Punta, cual int, img *image.NRGBA, color bool) (model.Punta, error) {
	return con(p, cual, img, func(q *model.Punta) { conDibujo(q, DeImagen(img, color)) })
}

// ConPapel es ese pincel con esa imagen de papel.
func ConPapel(p model.Punta, cual int, img *image.NRGBA) (model.Punta, error) {
	return con(p, cual, img, func(q *model.Punta) { conTextura(q, DeImagen(img, false)) })
}

func con(p model.Punta, cual int, img *image.NRGBA, hacer func(*model.Punta)) (model.Punta, error) {
	if cual < 0 || cual > len(p.Otras) || img.Rect.Empty() {
		return p, fmt.Errorf("%w: ese pincel no lleva esa punta", model.ErrInvalidInput)
	}
	p = conLa(p, cual, hacer)
	encoger(&p)
	return p, p.Valida()
}

// encoger reduce los dibujos de un pincel, empezando siempre por el que más ocupa, hasta que caben.
func encoger(p *model.Punta) {
	for {
		var mayor *model.Dibujo
		suma := 0
		mirar := func(d *model.Dibujo) {
			if suma += len(d.Pix); mayor == nil || len(d.Pix) > len(mayor.Pix) {
				mayor = d
			}
		}
		for _, q := range puntasDe(p) {
			for i := range q.Dibujos {
				mirar(&q.Dibujos[i])
			}
			if q.Textura != nil {
				mirar(q.Textura)
			}
		}
		if suma <= maxDibujado {
			return
		}
		*mayor = reducida(mayor.Ancho, mayor.Alto, max(mayor.Ancho, mayor.Alto)*3/4, mayor.Color, mayor.En)
	}
}

func puntasDe(p *model.Punta) []*model.Punta {
	todas := make([]*model.Punta, 1, 1+len(p.Otras))
	todas[0] = p
	for i := range p.Otras {
		todas = append(todas, &p.Otras[i])
	}
	return todas
}

// Vista es un dibujo para enseñarlo, de `lado` como mucho: en negro si no lleva su color.
func Vista(d model.Dibujo, lado int) *image.NRGBA {
	if d.SeriePropia() {
		d, _ = Serie(d.Serie)
	}
	k := min(1, float64(lado)/float64(max(d.Ancho, d.Alto)))
	w, h := max(1, int(math.Round(float64(d.Ancho)*k))), max(1, int(math.Round(float64(d.Alto)*k)))
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := media(d.Ancho, d.Alto, w, h, x, y, d.En)
			for n, v := range c {
				img.Pix[img.PixOffset(x, y)+n] = byte(math.Round(255 * entre(v)))
			}
		}
	}
	return img
}

// Recortada es lo que coge una máscara de una imagen de su mismo tamaño, y nada más que eso; nil si no
// coge nada.
func Recortada(img *image.NRGBA, coge *image.Alpha) *image.NRGBA {
	caja := image.Rectangle{}
	for y := range coge.Rect.Dy() {
		for x := range coge.Rect.Dx() {
			if coge.Pix[y*coge.Stride+x] > 0 && img.Pix[y*img.Stride+4*x+3] > 0 {
				caja = caja.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if caja.Empty() {
		return nil
	}
	sale := image.NewNRGBA(image.Rectangle{Max: caja.Size()})
	for y := range caja.Dy() {
		de := img.Pix[(y+caja.Min.Y)*img.Stride+4*caja.Min.X:][:4*caja.Dx()]
		a := sale.Pix[y*sale.Stride:][:4*caja.Dx()]
		copy(a, de)
		for x := range caja.Dx() {
			a[4*x+3] = byte((uint32(de[4*x+3])*uint32(coge.Pix[(y+caja.Min.Y)*coge.Stride+caja.Min.X+x]) + 127) / 255) //nolint:gosec // G115: 255·255/255 cabe
		}
	}
	return sale
}

// DeImagen es la forma de una punta sacada de una imagen. Sin color, lo oscuro pinta y lo claro no,
// como un sello; con él, pinta la imagen misma.
func DeImagen(img *image.NRGBA, color bool) model.Dibujo {
	tope := model.MaxLadoPunta
	if color {
		tope /= 2
	}
	return reducida(img.Rect.Dx(), img.Rect.Dy(), tope, color, func(x, y int) [4]float64 {
		p := img.Pix[img.PixOffset(img.Rect.Min.X+x, img.Rect.Min.Y+y):]
		c := [4]float64{float64(p[0]) / 255, float64(p[1]) / 255, float64(p[2]) / 255, float64(p[3]) / 255}
		if !color {
			c[3] *= 1 - (0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2])
		}
		return c
	})
}

// reducida es un dibujo de w×h llevado a lo que cabe en una punta: cada píxel, la media de los suyos.
func reducida(w, h, tope int, color bool, en func(x, y int) [4]float64) model.Dibujo {
	k := max(1, float64(max(w, h))/float64(tope))
	an, al := max(1, int(math.Round(float64(w)/k))), max(1, int(math.Round(float64(h)/k)))
	return model.NuevoDibujo(an, al, color, func(x, y int) [4]float64 { return media(w, h, an, al, x, y, en) })
}

// media es el píxel (x, y) de una imagen de w×h llevada a an×al: la de los suyos, y de su color según
// lo que tape cada uno.
func media(w, h, an, al, x, y int, en func(x, y int) [4]float64) (s [4]float64) {
	x0, x1 := x*w/an, max(x*w/an+1, (x+1)*w/an)
	y0, y1 := y*h/al, max(y*h/al+1, (y+1)*h/al)
	for j := y0; j < y1; j++ {
		for i := x0; i < x1; i++ {
			c := en(i, j)
			for n := range 3 {
				s[n] += c[n] * c[3]
			}
			s[3] += c[3]
		}
	}
	if s[3] > 0 {
		for n := range 3 {
			s[n] /= s[3]
		}
	}
	s[3] /= float64((x1 - x0) * (y1 - y0))
	return s
}
