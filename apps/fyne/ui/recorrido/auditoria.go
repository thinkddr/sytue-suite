// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// ladoDedo es el objetivo táctil de la suite (`pointer-coarse:min-h-[max(44px,2.75rem)]`).
const ladoDedo = 44

// auditoria mide cada pantalla del retrato fiel y junta lo que un teléfono no perdona:
//
//	dedo       un pulsable de menos de 44 de alto o de ancho
//	fuera      un pulsable que se sale por un lado de la pantalla o de su panel
//	corte      un texto que se sale por la derecha de lo que lo recorta, sin su «…»
//	encima     dos textos pintados uno sobre otro
//	contraste  un texto por debajo de 4,5:1 (3:1 desde 24 px) contra lo que tiene detrás
//
// Es una lista para MIRAR, no una puerta: lo apagado, por ejemplo, sale en contraste y
// está bien. Cada defecto sale una vez, con la primera pantalla en que se vio.
type auditoria struct {
	vistos map[string]*hallazgo
}

type hallazgo struct {
	regla, que, dato, pantalla string
	veces                      int
}

func (a *auditoria) anota(regla, que, dato, pantalla string) {
	if a.vistos == nil {
		a.vistos = map[string]*hallazgo{}
	}
	k := regla + "\t" + que
	if h := a.vistos[k]; h != nil {
		h.veces++
		return
	}
	a.vistos[k] = &hallazgo{regla, que, dato, pantalla, 1}
}

// caja es un trozo visible: esquina y lados, ya recortado por quien lo contiene.
type caja struct{ x0, y0, x1, y1 float32 }

func (b caja) y(o caja) caja {
	return caja{max(b.x0, o.x0), max(b.y0, o.y0), min(b.x1, o.x1), min(b.y1, o.y1)}
}
func (b caja) vacia() bool { return b.x1-b.x0 < 1 || b.y1-b.y0 < 1 }

type textoVisto struct {
	t    *canvas.Text
	caja caja
}

// pantalla mide lo que hay a la vista: la capa de más arriba, o el contenido sin capas.
func (a *auditoria) pantalla(c fyne.Canvas, img image.Image, nombreCaptura string) {
	raiz := c.Overlays().Top()
	if raiz == nil {
		raiz = c.Content()
	}
	tam := c.Size()
	r := &repaso{a: a, donde: nombreCaptura, img: img, escala: float32(img.Bounds().Dx()) / tam.Width}
	r.ir(raiz, fyne.Position{}, caja{0, 0, tam.Width, tam.Height}, false)
	r.pisados()
	if _, util := c.InteractiveArea(); util == tam { // con bordes de verdad ya mira Costuras
		for _, f := range Banda(c, PieDeTelefono) {
			a.anota("banda", f, "", nombreCaptura)
		}
	}
}

type repaso struct {
	a      *auditoria
	donde  string
	img    image.Image
	escala float32
	textos []textoVisto
}

// ir baja por el árbol con lo que recorta a cada uno. `deLado` es que algo de más arriba
// se desliza de lado: ahí salirse por la derecha es lo normal.
func (r *repaso) ir(o fyne.CanvasObject, base fyne.Position, corte caja, deLado bool) {
	if o == nil || !o.Visible() {
		return
	}
	p, t := base.Add(o.Position()), o.Size()
	mia := caja{p.X, p.Y, p.X + t.Width, p.Y + t.Height}
	ve := mia.y(corte)
	if txt, es := o.(*canvas.Text); es {
		r.texto(txt, p, corte, deLado)
		return
	}
	if _, es := o.(fyne.Tappable); es && !ve.vacia() {
		r.pulsable(o, mia, corte, deLado)
	}
	if sc, es := o.(*container.Scroll); es {
		corte = ve
		deLado = deLado || sc.Direction == container.ScrollHorizontalOnly || sc.Direction == container.ScrollBoth
	}
	// Una tira (`ui.TiraDeslizable`, que aquí no se puede importar) también.
	if _, es := o.(interface{ AnchoContenido() float32 }); es {
		corte, deLado = ve, true
	}
	if corte.vacia() {
		return
	}
	for _, h := range hijos(o) {
		r.ir(h, p, corte, deLado)
	}
}

func (r *repaso) pulsable(o fyne.CanvasObject, mia, corte caja, deLado bool) {
	if d, es := o.(fyne.Disableable); es && d.Disabled() {
		return
	}
	an, al := mia.x1-mia.x0, mia.y1-mia.y0
	if an < ladoDedo-0.5 || al < ladoDedo-0.5 {
		r.a.anota("dedo", describir(o), fmt.Sprintf("%.0f×%.0f", an, al), r.donde)
	}
	if !deLado && (mia.x0 < corte.x0-1 || mia.x1 > corte.x1+1) {
		r.a.anota("fuera", describir(o), fmt.Sprintf("x %.0f–%.0f en %.0f–%.0f", mia.x0, mia.x1, corte.x0, corte.x1), r.donde)
	}
}

func (r *repaso) texto(t *canvas.Text, p fyne.Position, corte caja, deLado bool) {
	if strings.TrimSpace(t.Text) == "" || nrgba(t.Color).A == 0 {
		return
	}
	m := t.MinSize()
	mia := caja{p.X, p.Y, p.X + m.Width, p.Y + m.Height}
	ve := mia.y(corte)
	if ve.vacia() || ve.y1-ve.y0 < m.Height*0.6 {
		return // fuera de la vista, o a medio desplazar
	}
	if !deLado && mia.x1 > corte.x1+1 {
		r.a.anota("corte", "«"+t.Text+"»", fmt.Sprintf("acaba en %.0f y se ve hasta %.0f", mia.x1, corte.x1), r.donde)
	}
	r.contraste(t, ve)
	r.textos = append(r.textos, textoVisto{t, ve})
}

// pisados son los pares de textos que comparten sitio. El alto se encoge a la franja de
// las letras: dos líneas apretadas comparten interlineado sin tocarse.
func (r *repaso) pisados() {
	franja := func(b caja) caja {
		aire := (b.y1 - b.y0) * 0.25
		return caja{b.x0, b.y0 + aire, b.x1, b.y1 - aire}
	}
	for i, a := range r.textos {
		for _, b := range r.textos[i+1:] {
			c := franja(a.caja).y(franja(b.caja))
			if c.x1-c.x0 > 3 && c.y1-c.y0 > 2 {
				r.a.anota("encima", "«"+a.t.Text+"» y «"+b.t.Text+"»", fmt.Sprintf("%.0f×%.0f en (%.0f, %.0f)", c.x1-c.x0, c.y1-c.y0, c.x0, c.y0), r.donde)
			}
		}
	}
}

// contraste compara la tinta con el color que más se repite en la caja del texto. Si la
// tinta no aparece ahí, el texto está tapado por otra cosa y no se mide.
func (r *repaso) contraste(t *canvas.Text, b caja) {
	cuadro := image.Rect(int(b.x0*r.escala), int(b.y0*r.escala), int(b.x1*r.escala), int(b.y1*r.escala)).Intersect(r.img.Bounds())
	cuenta := map[color.NRGBA]int{}
	for y := cuadro.Min.Y; y < cuadro.Max.Y; y++ {
		for x := cuadro.Min.X; x < cuadro.Max.X; x++ {
			cuenta[nrgba(r.img.At(x, y))]++
		}
	}
	var fondo color.NRGBA
	for c, n := range cuenta {
		if n > cuenta[fondo] {
			fondo = c
		}
	}
	tinta := nrgba(t.Color)
	if tinta.A < 255 {
		tinta = sobre(tinta, fondo)
	}
	if cuenta[tinta] == 0 {
		return
	}
	pide := 4.5
	if t.TextSize >= 24 {
		pide = 3
	}
	if v := razon(tinta, fondo); v < pide-0.05 {
		r.a.anota("contraste", "«"+t.Text+"»", fmt.Sprintf("%.2f:1 (%s sobre %s)", v, hex(tinta), hex(fondo)), r.donde)
	}
}

func sobre(c, fondo color.NRGBA) color.NRGBA {
	a := float64(c.A) / 255
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*a + float64(y)*(1-a))) }
	return color.NRGBA{R: m(c.R, fondo.R), G: m(c.G, fondo.G), B: m(c.B, fondo.B), A: 255}
}

// razon es la relación de contraste de WCAG.
func razon(a, b color.NRGBA) float64 {
	lum := func(c color.NRGBA) float64 {
		f := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= 0.04045 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
	}
	x, y := lum(a), lum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// guardar escribe la lista, por regla y por lo que más se repite.
func (a *auditoria) guardar(ruta string) error {
	hs := make([]*hallazgo, 0, len(a.vistos))
	for _, h := range a.vistos {
		hs = append(hs, h)
	}
	sort.Slice(hs, func(i, j int) bool {
		if hs[i].regla != hs[j].regla {
			return hs[i].regla < hs[j].regla
		}
		if hs[i].veces != hs[j].veces {
			return hs[i].veces > hs[j].veces
		}
		return hs[i].que < hs[j].que
	})
	var b strings.Builder
	for _, h := range hs {
		fmt.Fprintf(&b, "%s\t%s\t%s\t×%d\t%s\n", h.regla, h.que, h.dato, h.veces, h.pantalla)
	}
	return os.WriteFile(ruta, []byte(b.String()), 0o600) //nolint:gosec // la ruta la pone quien lanza el test
}
