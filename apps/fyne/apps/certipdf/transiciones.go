// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Cómo entra cada página al presentar (ISO 32000-1 §12.4.4) y el diálogo que lo cambia:
// `efectosDePagina.ts` y `Transiciones.tsx`. Los pinta `presentacion.go`.

// ---- Los efectos ----

// trozoVisto es [x, y, ancho, alto], en fracciones de la pantalla.
type trozoVisto [4]float64

type capaVista struct{ dx, dy, escala float64 } // cuánto está corrida

// fotograma es cómo se ven las dos páginas en un instante.
type fotograma struct {
	// recorte es lo que se ve de la que entra; nil, entera.
	recorte     []trozoVisto
	opacidad    float64 // la de la que entra
	entra, sale capaVista
	// saleDelante: la que se va pasa por delante de la que entra.
	saleDelante bool
}

const (
	bandasDePersiana = 8
	// Las celdas de «Dissolve» y «Glitter».
	celdasAncho, celdasAlto = 32, 20
)

// rumboDe es hacia dónde va, con la y hacia abajo.
var rumboDe = map[int][2]float64{0: {1, 0}, 90: {0, -1}, 180: {-1, 0}, 270: {0, 1}}

// azarDeCelda va de 0 a 1, parece al azar y siempre es el mismo para la misma celda.
func azarDeCelda(i int) float64 {
	x := math.Sin(float64(i+1)*12.9898) * 43758.5453
	return x - math.Floor(x)
}

func celdasVistas(seVe func(x, y float64, i int) bool) []trozoVisto {
	out := []trozoVisto{}
	for i := range celdasAncho * celdasAlto {
		c, f := float64(i%celdasAncho), float64(i/celdasAncho)
		if seVe((c+0.5)/celdasAncho, (f+0.5)/celdasAlto, i) {
			out = append(out, trozoVisto{c / celdasAncho, f / celdasAlto, 1.0 / celdasAncho, 1.0 / celdasAlto})
		}
	}
	return out
}

// fotogramaDe es cómo se ven las dos páginas en `t`, de 0 a 1.
func fotogramaDe(tr motor.Transicion, t float64) fotograma {
	quieta := capaVista{escala: 1}
	f := fotograma{opacidad: 1, entra: quieta, sale: quieta}
	rumbo := rumboDe[tr.Grados]
	corrida := func(cuanto, escala float64) capaVista {
		return capaVista{rumbo[0] * cuanto, rumbo[1] * cuanto, escala}
	}
	deFuera := []trozoVisto{{0, 0, 1, t / 2}, {0, 1 - t/2, 1, t / 2}}
	switch tr.Estilo {
	case "Split":
		f.recorte = deFuera
		if tr.HaciaFuera {
			f.recorte = []trozoVisto{{0, (1 - t) / 2, 1, t}}
		}
	case "Blinds":
		for i := range bandasDePersiana {
			f.recorte = append(f.recorte, trozoVisto{0, float64(i) / bandasDePersiana, 1, t / bandasDePersiana})
		}
	case "Box":
		f.recorte = append(f.recorte, deFuera[0], deFuera[1], trozoVisto{0, t / 2, t / 2, 1 - t}, trozoVisto{1 - t/2, t / 2, t / 2, 1 - t})
		if tr.HaciaFuera {
			f.recorte = []trozoVisto{{(1 - t) / 2, (1 - t) / 2, t, t}}
		}
	case "Wipe":
		f.recorte = []trozoVisto{map[int]trozoVisto{0: {0, 0, t, 1}, 90: {0, 1 - t, 1, t}, 180: {1 - t, 0, t, 1}, 270: {0, 0, 1, t}}[tr.Grados]}
	case "Dissolve":
		f.recorte = celdasVistas(func(_, _ float64, i int) bool { return azarDeCelda(i) < t })
	case "Glitter": // una banda de celdas sueltas que cruza la página
		if tr.Grados == 315 {
			rumbo = [2]float64{0.5, 0.5}
		}
		f.recorte = celdasVistas(func(x, y float64, i int) bool {
			return (x*rumbo[0]+y*rumbo[1])*0.7+azarDeCelda(i)*0.3 < t
		})
	case "Push":
		f.entra, f.sale = corrida(t-1, 1), corrida(t, 1)
	case "Cover":
		f.entra = corrida(t-1, 1)
	case "Uncover":
		f.sale, f.saleDelante = corrida(t, 1), true
	case "Fly":
		escala := cmp.Or(tr.Escala, 1)
		switch {
		case tr.Grados == -1 && escala == 1: // sin adónde ir
			f.opacidad = t
		case tr.HaciaFuera:
			f.sale, f.saleDelante = corrida(t, 1+(escala-1)*t), true
		default:
			f.entra = corrida(t-1, escala+(1-escala)*t)
		}
	default:
		f.opacidad = t
	}
	if tr.Vertical {
		for i, r := range f.recorte {
			f.recorte[i] = trozoVisto{r[1], r[0], r[3], r[2]}
		}
	}
	return f
}

// lamina es la pantalla entera con esa página en su caja: lo que se mueve al pasar.
func lamina(pagina image.Image, w, h int, caja image.Rectangle) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Rect, image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(m, caja, image.NewUniform(ColorPapel), image.Point{}, draw.Src)
	if pagina != nil {
		xdraw.ApproxBiLinear.Scale(m, caja, pagina, pagina.Bounds(), draw.Over, nil)
	}
	return m
}

// pintarFotograma compone las dos láminas, que miden lo mismo que `m`.
func pintarFotograma(m, entra, sale *image.RGBA, f fotograma) {
	poner := func(l *image.RGBA, c capaVista) {
		w, h := float64(m.Rect.Dx()), float64(m.Rect.Dy())
		en := func(x, medida float64) int { return int(math.Round((x + 0.5) * medida)) }
		r := image.Rect(en(c.dx-c.escala/2, w), en(c.dy-c.escala/2, h), en(c.dx+c.escala/2, w), en(c.dy+c.escala/2, h))
		if r.Size() == m.Rect.Size() {
			draw.Draw(m, r, l, image.Point{}, draw.Src)
		} else {
			xdraw.ApproxBiLinear.Scale(m, r, l, l.Rect, draw.Src, nil)
		}
	}
	switch {
	case f.saleDelante:
		copy(m.Pix, entra.Pix)
		poner(sale, f.sale)
	case f.recorte != nil:
		copy(m.Pix, sale.Pix)
		for _, t := range f.recorte {
			en := func(x float64, medida int) int { return int(math.Round(x * float64(medida))) }
			w, h := m.Rect.Dx(), m.Rect.Dy()
			r := image.Rect(en(t[0], w), en(t[1], h), en(t[0]+t[2], w), en(t[1]+t[3], h))
			draw.Draw(m, r, entra, r.Min, draw.Src)
		}
	case f.opacidad < 1:
		k := int(f.opacidad * 256)
		for i, antes := range sale.Pix {
			m.Pix[i] = uint8((int(antes)*(256-k) + int(entra.Pix[i])*k) >> 8) //nolint:gosec // G115: entre dos bytes
		}
	default:
		poner(sale, f.sale)
		poner(entra, f.entra)
	}
}

// ---- El diálogo ----

var estilosDeTransicion = []struct{ id, clave string }{
	{"", "slides.trans.none"},
	{"Fade", "slides.trans.fade"},
	{"Wipe", "pdf.trans.wipe"},
	{"Push", "pdf.trans.push"},
	{"Cover", "pdf.trans.cover"},
	{"Uncover", "pdf.trans.uncover"},
	{"Fly", "slides.effect.fly"},
	{"Split", "pdf.trans.split"},
	{"Box", "pdf.trans.box"},
	{"Blinds", "pdf.trans.blinds"},
	{"Dissolve", "pdf.trans.dissolve"},
	{"Glitter", "pdf.trans.glitter"},
}

var clavesDeRumbo = map[int]string{
	0: "pdf.trans.right", 90: "pdf.trans.up", 180: "pdf.trans.left", 270: "pdf.trans.down", 315: "pdf.trans.diagonal",
}

// sentidoDePaso es lo que cambia dentro de un estilo, con el rótulo de cada cosa que dice.
type sentidoDePaso struct {
	vertical, haciaFuera bool
	grados               int
	claves               []string
}

// sentidosDe es lo que da a elegir la norma en ese estilo. «Volar» puede no ir a ningún sitio y
// solo cambiar de tamaño: no se ofrece, pero si lo trae se respeta.
func sentidosDe(estilo string, de motor.Transicion) []sentidoDePaso {
	hacia := func(grados ...int) (out []sentidoDePaso) {
		for _, g := range grados {
			out = append(out, sentidoDePaso{grados: g, claves: []string{clavesDeRumbo[g]}})
		}
		return out
	}
	ida := func(ya []sentidoDePaso) (out []sentidoDePaso) {
		for _, s := range ya {
			fuera := s
			fuera.haciaFuera = true
			s.claves, fuera.claves = append(slices.Clone(s.claves), "pdf.trans.in"), append(slices.Clone(s.claves), "pdf.trans.out")
			out = append(out, s, fuera)
		}
		return out
	}
	bandas := []sentidoDePaso{{claves: []string{"pdf.trans.horizontal"}}, {vertical: true, claves: []string{"pdf.trans.vertical"}}}
	switch estilo {
	case "Wipe":
		return hacia(0, 180, 270, 90)
	case "Push", "Cover", "Uncover":
		return hacia(0, 270)
	case "Glitter":
		return hacia(0, 270, 315)
	case "Fly":
		suyos := ida(hacia(0, 270))
		if de.Grados == -1 {
			suyos = append(suyos, ida([]sentidoDePaso{{grados: -1}})...)
		}
		return suyos
	case "Split":
		return ida(bandas)
	case "Box":
		return ida([]sentidoDePaso{{}})
	case "Blinds":
		return bandas
	}
	return nil
}

type dialogoTransiciones struct {
	dialogoDePaginas
	de               motor.Transicion // la de la página que se mira
	paginas          *campoDePaginas
	estilo, sentido  int
	segundos, espera *ui.Entrada
}

func nuevoDialogoTransiciones(a *dialogoAbierto) *dialogoTransiciones {
	d := &dialogoTransiciones{
		dialogoDePaginas: dialogoDePaginas{a: a}, paginas: nuevoCampoDePaginas(a.p.Contenido.Total, a.rehacer),
		segundos: entradaDialogo("", 0), espera: entradaDialogo("", 0),
	}
	if n := a.p.PaginaActual; n >= 1 && n <= len(a.p.Contenido.Paginas) && a.p.Contenido.Paginas[n-1].Transicion != nil {
		d.de = *a.p.Contenido.Paginas[n-1].Transicion
	}
	d.estilo = max(0, slices.IndexFunc(estilosDeTransicion, func(e struct{ id, clave string }) bool { return e.id == d.de.Estilo }))
	d.sentido = max(0, slices.IndexFunc(sentidosDe(d.de.Estilo, d.de), func(s sentidoDePaso) bool {
		return s.vertical == d.de.Vertical && s.haciaFuera == d.de.HaciaFuera && s.grados == d.de.Grados
	}))
	cifra := func(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
	d.segundos.PonerTexto(cifra(cmp.Or(d.de.Segundos, 1)))
	if d.de.Espera > 0 {
		d.espera.PonerTexto(cifra(d.de.Espera))
	}
	d.segundos.Rotulo, d.espera.Rotulo = a.t("slides.transition.duration"), a.t("slides.advance")
	for _, e := range []*ui.Entrada{d.segundos, d.espera} {
		e.AlCambiar(func(string) { a.rehacer() })
	}
	return d
}

// elegida es lo que dice el diálogo; false si algún tiempo no se entiende.
func (d *dialogoTransiciones) elegida() (motor.Transicion, bool) {
	t := motor.Transicion{Estilo: estilosDeTransicion[d.estilo].id}
	bien := true
	leer := func(e *ui.Entrada, minimo, maximo float64) float64 {
		texto := strings.ReplaceAll(strings.TrimSpace(e.Texto()), ",", ".")
		if texto == "" && minimo == 0 {
			return 0
		}
		x, err := strconv.ParseFloat(texto, 64)
		bien = bien && err == nil && x >= minimo && x <= maximo
		return x
	}
	t.Espera = leer(d.espera, 0, 24*60*60)
	if t.Estilo == "" {
		return t, bien
	}
	t.Segundos = leer(d.segundos, 0.1, 60)
	t.Escala = d.de.Escala // solo cuenta en «Volar»
	if s := sentidosDe(t.Estilo, d.de); len(s) > 0 {
		t.Vertical, t.HaciaFuera, t.Grados = s[d.sentido].vertical, s[d.sentido].haciaFuera, s[d.sentido].grados
	}
	return t, bien
}

func (d *dialogoTransiciones) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	elegir := func(clave string, rotulos []string, cual int, f func(int)) fyne.CanvasObject {
		s := selectorDialogo(rotulos, cual, ancho, func(i int) { f(i); a.rehacer() })
		s.Rotulo = a.t(clave)
		return etiquetado(s.Rotulo, ancho, s)
	}
	estilos := make([]string, len(estilosDeTransicion))
	for i, e := range estilosDeTransicion {
		estilos[i] = a.t(e.clave)
	}
	partes := []fyne.CanvasObject{
		d.paginas.vista(a.p.tv, "", ancho),
		elegir("pdf.labels.style", estilos, d.estilo, func(i int) { d.estilo, d.sentido = i, 0 }),
	}
	if suyos := sentidosDe(estilosDeTransicion[d.estilo].id, d.de); len(suyos) > 0 {
		rotulos := make([]string, len(suyos))
		for i, s := range suyos {
			dichos := make([]string, len(s.claves))
			for j, clave := range s.claves {
				dichos[j] = a.t(clave)
			}
			rotulos[i] = strings.Join(dichos, " · ")
		}
		partes = append(partes, elegir("pdf.trans.direction", rotulos, d.sentido, func(i int) { d.sentido = i }))
	}
	d.segundos.Ancho, d.espera.Ancho = ancho, ancho
	if d.estilo > 0 {
		partes = append(partes, etiquetado(d.segundos.Rotulo, ancho, d.segundos))
	}
	partes = append(partes, etiquetado(d.espera.Rotulo, ancho, d.espera, notaDialogo(a.t("pdf.trans.advance.hint"), ancho)))
	if ui.MenosMovimiento() {
		partes = append(partes, textoDeDialogo(a.t("pdf.trans.reduced"), ancho))
	}
	_, cuales := d.paginas.cuantas()
	_, tiempos := d.elegida()
	d.pie(a.t("pdf.apply"), !cuales || !tiempos, func() {
		t, _ := d.elegida()
		a.aplicarCon(api.PDFCambio{Op: "transiciones", Campos: d.paginas.en(map[string]string{}), Datos: t}, a.t("pdf.trans.saved"))
	})
	return d.montar(partes...)
}
