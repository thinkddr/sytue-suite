// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"fyne.io/fyne/v2"
)

// # Lo que cambia y no se ve
//
// Los filtros rápidos de Mail estuvieron una semana filtrando la lista con el botón apagado:
// el código cambiaba `Activo` y nadie refrescaba el widget. Las pruebas miraban el campo y
// pasaban. Aquí se mira la pantalla: se repinta TODO y, si la imagen cambia, lo que había no
// era lo que la app creía estar enseñando.

const (
	// cambioDeColor es lo que tiene que variar un canal (de 255) para contar: menos es el
	// suavizado del borde de una letra.
	cambioDeColor = 24
	// asomaBastante es lo que tiene que asomar un pulsable por detrás de otro para poder
	// pulsarlo ahí: medio dedo.
	asomaBastante = 24
	// ladoQueSeVe es el lado mínimo de la zona distinta: el cursor de un campo parpadea y
	// mide dos.
	ladoQueSeVe = 4
)

// SinRepintar repinta todo lo que hay en el lienzo y devuelve los widgets más interiores que
// se ven distintos después: los que cambiaron de estado sin su Refresh.
func SinRepintar(c fyne.Canvas) []string {
	antes := quieta(c)
	raices := append([]fyne.CanvasObject{c.Content()}, c.Overlays().List()...)
	for _, r := range raices {
		repintar(r)
	}
	fyne.DoAndWait(func() {})
	ahora := c.Capture()
	dif := distintos(antes, ahora)
	if dif == nil {
		return nil
	}
	guardar(antes, ahora)
	escala := float32(antes.Bounds().Dx()) / c.Size().Width
	var out []string
	for _, r := range slices.Backward(raices) {
		buscarDistintos(r, fyne.Position{}, caja{0, 0, c.Size().Width, c.Size().Height}, dif, escala, &out)
	}
	return out
}

// quieta es la pantalla cuando deja de cambiar sola: lo que una carga trae a mitad no es algo
// sin repintar.
func quieta(c fyne.Canvas) image.Image {
	era := c.Capture()
	for range 20 {
		time.Sleep(25 * time.Millisecond)
		fyne.DoAndWait(func() {})
		ahora := c.Capture()
		if distintos(era, ahora) == nil {
			return ahora
		}
		era = ahora
	}
	return era
}

// guardar deja en SYTUE_REPASO_DIR lo que se veía y lo que debía verse, numerado.
func guardar(antes, ahora image.Image) {
	dir := os.Getenv("SYTUE_REPASO_DIR")
	if dir == "" {
		return
	}
	hechas, _ := filepath.Glob(filepath.Join(dir, "*-antes.png"))
	for k, img := range map[string]image.Image{"antes": antes, "ahora": ahora} {
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%02d-%s.png", len(hechas), k))) //nolint:gosec // G703: la carpeta que da quien repasa
		if err != nil {
			return
		}
		_ = png.Encode(f, img)
		_ = f.Close()
	}
}

// repintar refresca de dentro afuera, para que lo de fuera recoloque con los tamaños ya al día.
func repintar(o fyne.CanvasObject) {
	if o == nil || !o.Visible() {
		return
	}
	for _, h := range append([]fyne.CanvasObject(nil), hijos(o)...) {
		repintar(h)
	}
	if w, es := o.(fyne.Widget); es {
		w.Refresh()
	}
}

// mapa dice qué píxeles son distintos entre dos capturas.
type mapa struct {
	ancho, alto int
	si          []bool
}

// distintos compara dos capturas; nil si son la misma imagen.
func distintos(a, b image.Image) *mapa {
	an, al := a.Bounds().Dx(), a.Bounds().Dy()
	m := &mapa{ancho: an, alto: al, si: make([]bool, an*al)}
	hay := false
	if b.Bounds() != a.Bounds() {
		return nil
	}
	pa, okA := a.(*image.NRGBA)
	pb, okB := b.(*image.NRGBA)
	for y := range al {
		for x := range an {
			var d int
			if okA && okB {
				i := pa.PixOffset(x, y)
				for k := range 3 {
					d = max(d, absoluto(int(pa.Pix[i+k])-int(pb.Pix[i+k])))
				}
			} else {
				r1, g1, b1, _ := a.At(x, y).RGBA()
				r2, g2, b2, _ := b.At(x, y).RGBA()
				d = max(absoluto(int(r1>>8)-int(r2>>8)), absoluto(int(g1>>8)-int(g2>>8)), absoluto(int(b1>>8)-int(b2>>8)))
			}
			if d > cambioDeColor {
				m.si[y*an+x], hay = true, true
			}
		}
	}
	if !hay {
		return nil
	}
	return m
}

func absoluto(n int) int { return max(n, -n) }

// quitar dice si dentro de la caja hay una zona distinta que se note, y la da por explicada.
func (m *mapa) quitar(b caja, escala float32) bool {
	x0, y0 := max(int(b.x0*escala), 0), max(int(b.y0*escala), 0)
	x1, y1 := min(int(math.Ceil(float64(b.x1*escala))), m.ancho), min(int(math.Ceil(float64(b.y1*escala))), m.alto)
	dx0, dy0, dx1, dy1 := m.ancho, m.alto, -1, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if m.si[y*m.ancho+x] {
				dx0, dy0, dx1, dy1 = min(dx0, x), min(dy0, y), max(dx1, x), max(dy1, y)
			}
		}
	}
	lado := int(ladoQueSeVe * escala)
	if dx1-dx0+1 < lado || dy1-dy0+1 < lado {
		return false
	}
	for y := y0; y < y1; y++ {
		clear(m.si[y*m.ancho+x0 : y*m.ancho+x1])
	}
	return true
}

// buscarDistintos apunta los widgets que PINTAN algo distinto y lo da por explicado, de arriba
// abajo: el fondo de la app también está detrás de un icono que cambió, y no es el que falla.
func buscarDistintos(o fyne.CanvasObject, base fyne.Position, corte caja, m *mapa, escala float32, out *[]string) {
	if o == nil || !o.Visible() {
		return
	}
	p, t := base.Add(o.Position()), o.Size()
	ve := caja{p.X, p.Y, p.X + t.Width, p.Y + t.Height}
	if _, es := o.(fyne.Scrollable); es {
		corte = ve.y(corte)
	}
	pinta := false
	for _, h := range slices.Backward(hijos(o)) {
		switch h.(type) {
		case fyne.Widget, *fyne.Container:
			buscarDistintos(h, p, corte, m, escala, out)
		default:
			q, u := p.Add(h.Position()), h.Size()
			suya := caja{q.X, q.Y, q.X + u.Width, q.Y + u.Height}.y(corte)
			if h.Visible() && !suya.vacia() && m.quitar(suya, escala) {
				pinta = true
			}
		}
	}
	if pinta {
		*out = append(*out, describir(o))
	}
}

// Tapados son los pulsables a la vista cuyo centro cae sobre otro que no es suyo: se ven y
// el toque se lo lleva el de encima. Mira solo la capa de arriba, que es la que recibe, y no
// cuenta lo que pasa al desplazar por debajo de algo que flota (el «+»): se desplaza y ya está.
func Tapados(c fyne.Canvas) []string {
	raiz := c.Overlays().Top()
	if raiz == nil {
		raiz = c.Content()
	}
	type visto struct {
		o      fyne.CanvasObject
		padres []fyne.CanvasObject
		caja   caja
		rueda  fyne.CanvasObject // el desplazable en el que va
	}
	var vistos []visto
	var ir func(o fyne.CanvasObject, base fyne.Position, corte caja, padres []fyne.CanvasObject, rueda fyne.CanvasObject)
	ir = func(o fyne.CanvasObject, base fyne.Position, corte caja, padres []fyne.CanvasObject, rueda fyne.CanvasObject) {
		if o == nil || !o.Visible() {
			return
		}
		p, t := base.Add(o.Position()), o.Size()
		ve := caja{p.X, p.Y, p.X + t.Width, p.Y + t.Height}.y(corte)
		if _, es := o.(fyne.Tappable); es && !ve.vacia() {
			vistos = append(vistos, visto{o, padres, ve, rueda})
			padres = append(padres[:len(padres):len(padres)], o)
		}
		if _, es := o.(fyne.Scrollable); es {
			corte, rueda = ve, o
		}
		for _, h := range hijos(o) {
			ir(h, p, corte, padres, rueda)
		}
	}
	ir(raiz, fyne.Position{}, caja{0, 0, c.Size().Width, c.Size().Height}, nil, nil)
	var out []string
	for i, v := range vistos {
		x, y := (v.caja.x0+v.caja.x1)/2, (v.caja.y0+v.caja.y1)/2
		// El último del árbol que contiene el punto es el que lo recibe.
		for j := len(vistos) - 1; j > i; j-- {
			w := vistos[j]
			if x < w.caja.x0 || x >= w.caja.x1 || y < w.caja.y0 || y >= w.caja.y1 {
				continue
			}
			suyo := false
			for _, p := range w.padres {
				suyo = suyo || p == v.o
			}
			// Asoma lo bastante por algún lado (el velo de un diálogo): se pulsa alrededor.
			rodea := max(w.caja.x0-v.caja.x0, v.caja.x1-w.caja.x1, w.caja.y0-v.caja.y0, v.caja.y1-w.caja.y1) >= asomaBastante
			pasa := v.rueda != nil && w.rueda == nil
			if !suyo && !rodea && !pasa {
				out = append(out, describir(v.o)+" debajo de "+describir(w.o))
			}
			break
		}
	}
	return out
}
