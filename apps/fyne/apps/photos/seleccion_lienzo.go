// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Lo seleccionado, sobre la foto
//
// La línea que anda por su borde, o lo de fuera tapado (`SeleccionALaVista.tsx`).

// Cómo se enseña lo seleccionado. Con todas menos la primera se ve también lo cogido a medias.
const (
	vistaHormigas     = "hormigas"
	vistaRoja         = "rojo"
	vistaByN          = "byn"
	vistaTransparente = "transparente"
	vistaNinguna      = "ninguna"
)

// tapas son de qué se tapa lo de fuera en cada una.
var tapas = map[string]color.NRGBA{
	vistaRoja: {R: 225, G: 40, B: 40, A: 150}, "negro": {A: 255}, "blanco": {R: 255, G: 255, B: 255, A: 255},
}

const (
	// ladoRaya es lo que mide cada raya, en puntos, y vueltaDeRayas, lo que tardan en volver a
	// estar igual.
	ladoRaya      = 5
	vueltaDeRayas = 850 * time.Millisecond
)

// seleccionPintada son los objetos con los que se ve.
type seleccionPintada struct {
	tapa     *canvas.Image
	hormigas *canvas.Raster
	andar    ui.Latido
	// De qué son la tapa y la línea que hay hechas.
	coge  *image.Alpha
	vista string
	linea lineaQueAnda
	// fase es cuánto han andado las rayas, de 0 a 1.
	fase float64
}

func nuevaSeleccionPintada(l *LienzoEditor) *seleccionPintada {
	r := &seleccionPintada{tapa: canvas.NewImageFromImage(nil)}
	r.tapa.ScaleMode, r.tapa.FillMode = canvas.ImageScaleSmooth, canvas.ImageFillStretch
	r.hormigas = canvas.NewRaster(func(w, h int) image.Image {
		foto, k, hay := l.dondeCae(w, h)
		if r.coge == nil || w <= 0 || h <= 0 || !hay {
			return image.NewNRGBA(image.Rect(0, 0, 1, 1))
		}
		r.linea.poner(r.coge, w, h, foto)
		return r.linea.pintada(ladoRaya*max(1, entero(k)), r.fase)
	})
	r.tapa.Hide()
	r.hormigas.Hide()
	return r
}

// colocar pone lo seleccionado sobre la foto, que ocupa esa caja. De cerca, la línea va por toda la mesa.
func (r *seleccionPintada) colocar(l *LienzoEditor, pos fyne.Position, tam fyne.Size) {
	s := l.sobre
	conLinea := s.Vista == vistaHormigas
	ver := l.trabajando() && s.Seleccion != nil && s.Vista != vistaNinguna
	if ver && !conLinea && (r.coge != s.Seleccion || r.vista != s.Vista) {
		r.tapa.Image = tapada(s.Seleccion, s.Vista)
	}
	if r.tapa.Hidden = !ver || conLinea; r.tapa.Hidden {
		r.tapa.Image = nil
	}
	r.coge, r.vista = s.Seleccion, s.Vista
	r.hormigas.Hidden = !ver || !conLinea
	r.tapa.Move(pos)
	r.tapa.Resize(tam)
	if l.deCerca() {
		pos, tam = fyne.Position{}, l.todo
	}
	r.hormigas.Move(pos)
	r.hormigas.Resize(tam)
	switch anda := !r.hormigas.Hidden && !ui.MenosMovimiento(); {
	case !anda:
		r.andar.Parar()
	case !r.andar.Andando():
		r.andar.Arrancar(vueltaDeRayas, func(fase float32) {
			// De punto en punto: entre uno y otro no hay nada nuevo que pintar.
			if ahora := math.Floor(float64(fase)*2*ladoRaya) / (2 * ladoRaya); ahora != r.fase {
				r.fase = ahora
				r.hormigas.Refresh()
			}
		})
	}
}

// tapada es la foto tapada por donde no está seleccionada; en blanco y negro, la selección sola.
func tapada(coge *image.Alpha, vista string) *image.NRGBA {
	m := image.NewNRGBA(coge.Rect)
	w, h := coge.Rect.Dx(), coge.Rect.Dy()
	cuadro := max(4, int(math.Round(float64(max(w, h))/96)))
	tapa := tapas[vista]
	for i, a := range coge.Pix {
		p := m.Pix[4*i : 4*i+4]
		switch vista {
		case vistaByN:
			p[0], p[1], p[2], p[3] = a, a, a, 255
			continue
		case vistaTransparente: // los cuadros de siempre
			tapa = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
			if (i%w/cuadro+i/w/cuadro)%2 == 0 {
				tapa = color.NRGBA{R: 204, G: 204, B: 204, A: 255}
			}
		}
		p[0], p[1], p[2], p[3] = tapa.R, tapa.G, tapa.B, uint8((uint32(tapa.A)*(255-uint32(a))+127)/255) //nolint:gosec // de 0 a 255
	}
	return m
}

// lineaQueAnda es el borde de una selección en una imagen de ese tamaño: sus píxeles y a cuántos
// pasos está cada uno yendo por él. Así las rayas miden lo mismo vaya la línea hacia donde vaya.
type lineaQueAnda struct {
	coge  *image.Alpha
	foto  recuadroDeFoto
	img   *image.NRGBA
	donde []int
	pasos []int
}

// poner la rehace si es otra, de otro tamaño o con la foto en otro sitio.
func (l *lineaQueAnda) poner(coge *image.Alpha, w, h int, foto recuadroDeFoto) {
	if l.coge == coge && l.foto == foto && l.img.Rect.Dx() == w && l.img.Rect.Dy() == h {
		return
	}
	l.coge, l.foto, l.img = coge, foto, image.NewNRGBA(image.Rect(0, 0, w, h))
	if (foto == recuadroDeFoto{0, 0, float32(w), float32(h), 0}) {
		l.donde, l.pasos = porSuBorde(cogidos(coge, w, h), w, h)
		return
	}
	// Con un píxel más por cada lado: el borde de la mesa no lo es de lo seleccionado.
	donde, pasos := porSuBorde(cogidosAhi(coge, w+2, h+2, foto), w+2, h+2)
	l.donde, l.pasos = donde[:0], pasos[:0]
	for n, i := range donde {
		if x, y := i%(w+2)-1, i/(w+2)-1; x >= 0 && y >= 0 && x < w && y < h {
			l.donde, l.pasos = append(l.donde, y*w+x), append(l.pasos, pasos[n])
		}
	}
}

func (l *lineaQueAnda) pintada(raya int, fase float64) *image.NRGBA {
	corre := int(math.Round(float64(2*raya) * (1 - fase)))
	for n, i := range l.donde {
		tinta := uint8(0)
		if (l.pasos[n]+corre)%(2*raya) < raya {
			tinta = 255
		}
		p := l.img.Pix[4*i : 4*i+4]
		p[0], p[1], p[2], p[3] = tinta, tinta, tinta, 255
	}
	return l.img
}

// cogidos es qué píxeles están dentro, con la cobertura llevada a otro tamaño.
func cogidos(coge *image.Alpha, w, h int) []bool {
	dentro := make([]bool, w*h)
	cw, ch := coge.Rect.Dx(), coge.Rect.Dy()
	type entre struct {
		i, j int // los dos de al lado
		k    int // lo que pesa el segundo, de 0 a 256
	}
	enEje := func(n, tope int) []entre {
		r := make([]entre, n)
		for i := range r {
			v := max(0, (float64(i)+0.5)*float64(tope)/float64(n)-0.5)
			a := min(int(v), tope-1)
			r[i] = entre{a, min(a+1, tope-1), int(256 * (v - float64(a)))}
		}
		return r
	}
	xs := enEje(w, cw)
	for y, v := range enEje(h, ch) {
		arriba, abajo := coge.Pix[v.i*coge.Stride:][:cw], coge.Pix[v.j*coge.Stride:][:cw]
		fila := dentro[y*w:][:w]
		for x, u := range xs {
			a := int(arriba[u.i])*(256-u.k) + int(arriba[u.j])*u.k
			b := int(abajo[u.i])*(256-u.k) + int(abajo[u.j])*u.k
			fila[x] = a*(256-v.k)+b*v.k > 127<<16
		}
	}
	return dentro
}

// cogidosAhi es lo mismo con la foto en un sitio cualquiera de una imagen de ese tamaño, que tiene un
// píxel de más por cada lado. Fuera de la foto no hay nada dentro.
func cogidosAhi(coge *image.Alpha, w, h int, foto recuadroDeFoto) []bool {
	dentro := make([]bool, w*h)
	m, cw, ch := invertir(foto.desde(coge.Rect)), coge.Rect.Dx(), coge.Rect.Dy()
	for i := range dentro {
		x, y := float64(i%w)-0.5, float64(i/w)-0.5
		u, v := m[0]*x+m[1]*y+m[2], m[3]*x+m[4]*y+m[5]
		if u < 0 || v < 0 || u >= float64(cw) || v >= float64(ch) {
			continue
		}
		u, v = max(0, u-0.5), max(0, v-0.5)
		a, b := int(u), int(v)
		c, d := min(a+1, cw-1), min(b+1, ch-1)
		ku, kv := u-float64(a), v-float64(b)
		en := func(x, y int) float64 { return float64(coge.Pix[y*coge.Stride+x]) }
		dentro[i] = (en(a, b)*(1-ku)+en(c, b)*ku)*(1-kv)+(en(a, d)*(1-ku)+en(c, d)*ku)*kv > 127
	}
	return dentro
}

// porSuBorde recorre los píxeles de dentro que tienen al lado uno que no lo está.
func porSuBorde(dentro []bool, w, h int) (donde, pasos []int) {
	fuera := func(x, y int) bool { return x < 0 || y < 0 || x >= w || y >= h || !dentro[y*w+x] }
	falta := make([]bool, w*h)
	var todos []int
	for i := range dentro {
		if x, y := i%w, i/w; dentro[i] && (fuera(x-1, y) || fuera(x+1, y) || fuera(x, y-1) || fuera(x, y+1)) {
			falta[i] = true
			todos = append(todos, i)
		}
	}
	// Los que se tocan por un lado, antes que los de esquina.
	vecinos := [...][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	siguiente := func(i int) int {
		x, y := i%w, i/w
		for _, d := range vecinos {
			if u, v := x+d[0], y+d[1]; u >= 0 && v >= 0 && u < w && v < h && falta[v*w+u] {
				return v*w + u
			}
		}
		return -1
	}
	for _, primero := range todos {
		for i, paso := primero, 0; i >= 0 && falta[i]; i, paso = siguiente(i), paso+1 {
			falta[i] = false
			donde, pasos = append(donde, i), append(pasos, paso)
		}
	}
	return donde, pasos
}
