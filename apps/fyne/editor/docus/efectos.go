// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// Los efectos del texto decorativo: cómo se pintan y el panel que los pone (`EfectosDeTexto.tsx`).

// capaDeLetra es una copia de una letra que va debajo de ella: a cuánto y de qué color. Fyne no sabe
// trazar ni difuminar un texto, así que el contorno y la sombra son copias alrededor.
type capaDeLetra struct {
	dx, dy float32
	color  color.NRGBA
}

// efectosDe son las capas de un tramo, de abajo arriba: la sombra y, encima, el contorno.
func efectosDe(e rico.Estilo, z float32) []capaDeLetra {
	var out []capaDeLetra
	anillo := func(x, y, radio float64, c color.NRGBA, opaco float64) {
		c.A = uint8(math.Round(float64(c.A) * opaco))
		for k := range 8 {
			seno, coseno := math.Sincos(float64(k) * math.Pi / 4)
			out = append(out, capaDeLetra{float32(x+radio*coseno) * z, float32(y+radio*seno) * z, c})
		}
	}
	trazo := e.Contorno.Px / 2 // la otra mitad queda debajo de la letra
	if s := e.Sombra; s.Color != "" {
		c, _ := rico.ColorEscrito("#" + s.Color)
		if s.Desenfoque > 0 {
			anillo(s.X, s.Y, trazo+0.7*s.Desenfoque, c, 0.05)
			anillo(s.X, s.Y, trazo+0.35*s.Desenfoque, c, 0.12)
			c.A = 0x40
		} else if trazo > 0 {
			anillo(s.X, s.Y, trazo, c, 1)
		}
		out = append(out, capaDeLetra{float32(s.X) * z, float32(s.Y) * z, c})
	}
	if trazo > 0 {
		c := e.Color
		if e.Contorno.Color != "" {
			c, _ = rico.ColorEscrito("#" + e.Contorno.Color)
		}
		anillo(0, 0, trazo, c, 1)
	}
	return out
}

// conCapas pinta las de un texto que va en `pos`.
func conCapas(objs []fyne.CanvasObject, s string, e rico.Estilo, z float32, pos fyne.Position, capas []capaDeLetra) []fyne.CanvasObject {
	for _, c := range capas {
		e.Color = c.color
		t := textoContenido(s, e, z)
		t.Move(pos.AddXY(c.dx, c.dy))
		objs = append(objs, t)
	}
	return objs
}

// ponerEfecto es la orden `textEffect`: sobre lo elegido o, sin nada elegido, la palabra del cursor.
func (f *Folio) ponerEfecto(valor string) {
	if ds, ok := efectos.Declaraciones(valor); ok {
		f.enPalabra(func() { f.porTramos(func(e *rico.Edicion, d, h int) { e.PonerEfecto(d, h, ds) }) })
	}
}

// BotonEfectos es «Efectos de texto», en la cinta de Docus y en la de Diapos, que se lo da con el
// folio de la caja en la que se escribe.
func BotonEfectos(c *editor.Contexto, f *Folio) *editor.BotonCinta {
	return botonCuerpoDe(c, f, iconos.EdEfectosTexto, "format.textEffects", cuerpoEfectos)
}

// FichaEfectos es lo mismo en la hoja del teléfono, en la de los dos.
func FichaEfectos(c *editor.Contexto, f *Folio, cerrar func()) *editor.BotonFichaMovil {
	b := f.fichaCuerpo(c, iconos.EdEfectosTexto, "format.textEffects", cuerpoEfectos, cerrar)
	b.Inerte = b.Inerte || f == nil
	return b
}

// efectosSueltos son los que se ponen con su color, y si el tramo lo lleva, cuál.
var efectosSueltos = []struct {
	id     string
	puesto func(rico.Estilo) string
}{
	{"outline", func(e rico.Estilo) string {
		if e.Contorno.Px > 0 && e.Contorno.Color == "" {
			return strings.TrimPrefix(hexDe(e.Color), "#")
		}
		return e.Contorno.Color
	}},
	{"shadow", func(e rico.Estilo) string {
		if e.Sombra.EsResplandor() {
			return ""
		}
		return e.Sombra.Color
	}},
	{"glow", func(e rico.Estilo) string {
		if e.Sombra.EsResplandor() {
			return e.Sombra.Color
		}
		return ""
	}},
}

func cuerpoEfectos(c *editor.Contexto, f *Folio, _ func()) fyne.CanvasObject {
	o, col := formulario()
	paleta := append([]string{"transparent"}, editor.PaletaContenido...)
	var pintar func()
	mandar := func(orden editor.Comando, v string) { c.Mandar(orden, v); pintar() }
	poner := func(v string) { mandar(editor.EfectoTexto, v) }
	pintar = func() {
		a, b := f.orden()
		if a.b != b.b {
			b = punto{a.b, f.largo(a.b)}
		}
		est := f.edicion(a.b).Formato(a.p, b.p)
		muestras := make([]*muestraDeEfecto, 0, len(efectos.Muestras))
		for _, m := range efectos.Muestras {
			x := nuevaMuestra("A", rico.Estilo{Peso: 700, Tamano: 24}, func() { poner(m.ID) })
			x.estilo.Color, _ = rico.ColorEscrito(m.Color)
			x.estilo.Contorno, _ = efectos.LeerContorno(m.Contorno)
			x.estilo.Sombra, _ = efectos.LeerSombra(m.Sombra)
			x.Nombre, x.Inerte = nombreDeMuestra(c, m), c.SoloLectura
			x.puesta = est.Color == x.estilo.Color && est.Contorno == x.estilo.Contorno && est.Sombra == x.estilo.Sombra
			muestras = append(muestras, x)
		}
		nada := filaDeAccion(c.Traducir("format.effect.none"), func() { poner("none") })
		filas := append(make([]fyne.CanvasObject, 0, 8+len(efectosSueltos)), rejilla(4, muestras...), nada, rayaDeCuerpo())
		for _, s := range efectosSueltos {
			actual := "transparent"
			if v := s.puesto(est); v != "" {
				actual = "#" + v
			}
			rotulo := c.Traducir("format.effect." + s.id)
			color := editor.NuevaMuestraCinta(c, iconos.EdColorTexto, rotulo, actual, paleta, func(v string) {
				poner(s.id + ":" + strings.TrimPrefix(v, "transparent"))
			})
			color.Inerte = c.SoloLectura
			filas = append(filas, filaAjuste(rotulo, color))
		}
		filas = append(filas, filasDeRayas(c, est, paleta, mandar)...)
		col.Objects = filas
		ui.Reajustar(col)
	}
	pintar()
	return o
}

// nombreDeMuestra la dice por lo que lleva: «Contorno, Sombra, Color #DC2626».
func nombreDeMuestra(c *editor.Contexto, m efectos.Muestra) string {
	var partes []string
	hex := m.Color
	if m.Contorno != "" {
		partes = append(partes, c.Traducir("format.effect.outline"))
		hex = m.Contorno[len(m.Contorno)-len("#000000"):]
	}
	if s, _ := efectos.LeerSombra(m.Sombra); s.EsResplandor() {
		partes = append(partes, c.Traducir("format.effect.glow"))
	} else if s.Color != "" {
		partes = append(partes, c.Traducir("format.effect.shadow"))
	}
	return strings.Join(append(partes, c.Traducir("palette.color", i18n.Vars{"hex": hex})), ", ")
}

// muestraDeEfecto es una de la galería: un texto como quedará, sobre papel blanco en los dos temas.
type muestraDeEfecto struct {
	ui.Pulsable
	texto  string
	estilo rico.Estilo
	alto   float32
	puesta bool
	dibujo fyne.CanvasObject // en vez del texto, la muestra entera
}

func nuevaMuestra(texto string, estilo rico.Estilo, alPulsar func()) *muestraDeEfecto {
	x := &muestraDeEfecto{texto: texto, estilo: estilo, alto: tema.Espacio(12)}
	x.AlPulsar = alPulsar
	x.ExtendBaseWidget(x)
	return x
}

func (m *muestraDeEfecto) MinSize() fyne.Size {
	m.ExtendBaseWidget(m)
	return fyne.NewSize(m.alto*10/12, m.alto)
}

func (m *muestraDeEfecto) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &muestraRenderer{m: m, papel: canvas.NewRectangle(rico.Papel), aro: ui.NuevoAro(tema.RadioSM, ui.SinHueco, v), letra: container.NewWithoutLayout()}
	r.papel.CornerRadius = tema.RadioSM
	if m.dibujo != nil {
		r.letra.Add(m.dibujo)
	} else {
		pos := fyne.NewPos(0, 0)
		a := textoContenido(m.texto, m.estilo, 1)
		r.medida = a.MinSize()
		r.letra.Objects = append(conCapas(nil, m.texto, m.estilo, 1, pos, efectosDe(m.estilo, 1)), a)
		r.letra.Objects = rayasDe(r.letra.Objects, m.estilo, color.NRGBA{}, 1, pos.AddXY(0, ascFuente*m.estilo.Tamano), r.medida.Width)
	}
	r.objetos = r.aro.Antes(r.papel, r.letra)
	r.Refresh()
	return r
}

type muestraRenderer struct {
	m       *muestraDeEfecto
	papel   *canvas.Rectangle
	aro     *ui.Aro
	letra   *fyne.Container
	medida  fyne.Size
	objetos []fyne.CanvasObject
}

func (r *muestraRenderer) MinSize() fyne.Size           { return r.m.MinSize() }
func (r *muestraRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *muestraRenderer) Destroy()                     {}

func (r *muestraRenderer) Layout(t fyne.Size) {
	r.papel.Resize(t)
	r.aro.Colocar(t)
	if d := r.m.dibujo; d != nil {
		borde := tema.Espacio(1)
		r.letra.Resize(t)
		d.Move(fyne.NewSquareOffsetPos(borde))
		d.Resize(t.SubtractWidthHeight(2*borde, 2*borde))
		return
	}
	r.letra.Resize(r.medida)
	r.letra.Move(fyne.NewPos((t.Width-r.medida.Width)/2, (t.Height-r.medida.Height)/2))
}

func (r *muestraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.papel.StrokeColor, r.papel.StrokeWidth = tema.Color("border", v), tema.Borde
	if r.m.Encima() {
		r.papel.StrokeColor = tema.Color("border-strong", v)
	}
	if r.m.puesta {
		r.papel.StrokeColor, r.papel.StrokeWidth = tema.Color("accent", v), 2*tema.Borde
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.m.Enfocado())
	canvas.Refresh(r.m)
}
