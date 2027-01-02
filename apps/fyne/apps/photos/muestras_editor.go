// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"math"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Las muestras: los puntos de la foto de los que se mira el color
//
// Van con ella, y se cogen donde están (`useMuestras.ts` y `MuestrasALaVista`). Qué color hay en cada una
// lo dice la tarjeta de información.

// primeraMuestra es la primera de las que se cogen, contando desde cero a partir de ahí.
const primeraMuestra = 3000

// muestraLlevada es la que se arrastra; movida, que ya se ha ido de donde se cogió.
type muestraLlevada struct {
	i      int
	en     punto
	movida bool
}

type muestra struct {
	en     punto
	modelo int
}

// lasMuestras son las de la foto, con la que se está llevando en su sitio de ahora.
func (t *taller) lasMuestras() []muestra {
	suyas := t.lasAyudas().Muestras
	todas := make([]muestra, len(suyas))
	for i, s := range suyas {
		todas[i] = muestra{punto{s.Params["x"], s.Params["y"]}, int(s.Params["modelo"])}
		if g := t.gesto; g != nil && g.muestra != nil && g.muestra.i == i && g.muestra.movida {
			todas[i].en = g.muestra.en
		}
	}
	return todas
}

func (t *taller) cabenMuestras() bool {
	return !t.deFrente() && len(t.lasAyudas().Muestras) < model.MaxMuestras
}

func dentroDeLaFoto(p punto) punto {
	return punto{preciso(acotado(p[0], 0, 1)), preciso(acotado(p[1], 0, 1))}
}

func (t *taller) ponerMuestra(p punto, modelo int) {
	if t.cabenMuestras() {
		p = dentroDeLaFoto(p)
		t.conAyudas("", func(a *model.Ayudas) {
			a.Muestras = append(a.Muestras, model.Muestra{Params: map[string]float64{"x": p[0], "y": p[1], "modelo": float64(modelo)}})
		})
	}
}

// conMuestra cambia una.
func (t *taller) conMuestra(i int, clave string, params map[string]float64) {
	t.conAyudas(clave, func(a *model.Ayudas) {
		if i < len(a.Muestras) {
			for k, v := range params {
				a.Muestras[i].Params[k] = v
			}
		}
	})
}

func (t *taller) moverMuestra(i int, p punto, clave string) {
	p = dentroDeLaFoto(p)
	t.conMuestra(i, clave, map[string]float64{"x": p[0], "y": p[1]})
}

func (t *taller) quitarMuestra(i int) {
	t.conAyudas("", func(a *model.Ayudas) {
		if i < len(a.Muestras) {
			a.Muestras = slices.Delete(a.Muestras, i, i+1)
		}
	})
}

// ---- Con el puntero y con el teclado ----

func (t *taller) cogerMuestra(g *gesto, i int) bool {
	if i >= len(t.lasMuestras()) {
		return false
	}
	g.muestra = &muestraLlevada{i: i}
	t.gesto = g
	return true
}

func (t *taller) llevarMuestra(g *muestraLlevada, p punto) {
	g.movida, g.en = true, dentroDeLaFoto(t.punto(p, comoVa{}))
	t.a.pintarEncima()
	t.informar()
}

// dejarMuestra es soltarla: se queda con el foco, para seguir con las flechas.
func (t *taller) dejarMuestra(g *muestraLlevada) {
	if g.movida {
		t.moverMuestra(g.i, g.en, "")
	}
	t.a.ed.lienzo.muestras.enfocar(g.i)
}

// teclaEnMuestra es de la que tiene el foco: las flechas la mueven un píxel —diez, a zancadas—, y Suprimir
// la quita.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay seis con sentido.
func (t *taller) teclaEnMuestra(i int, k fyne.KeyName, deLargo bool) {
	todas := t.lasMuestras()
	if t.editor() == nil || i >= len(todas) {
		return
	}
	paso, hoja := 1.0, t.enQue().hoja
	if deLargo {
		paso = 10
	}
	lleva := func(dx, dy float64) {
		en := todas[i].en
		t.moverMuestra(i, punto{en[0] + dx*paso/float64(hoja.X), en[1] + dy*paso/float64(hoja.Y)}, "muestra:"+strconv.Itoa(i))
	}
	switch k {
	case fyne.KeyLeft:
		lleva(-1, 0)
	case fyne.KeyRight:
		lleva(1, 0)
	case fyne.KeyUp:
		lleva(0, -1)
	case fyne.KeyDown:
		lleva(0, 1)
	case fyne.KeyDelete, fyne.KeyBackspace:
		t.quitarMuestra(i)
	}
}

// ---- En el lienzo ----

// muestrasPuestas es dónde se dibujan, y cómo se llama cada una; sueltas, que se pueden coger.
type muestrasPuestas struct {
	en      []punto
	nombres []string
	sueltas bool
}

func (t *taller) muestrasPuestas() (s muestrasPuestas) {
	if !t.ayuda.Informacion {
		return s
	}
	s.sueltas = t.puesta == herramientaMover && !t.a.ed.recortando && !t.nivel
	for i, m := range t.lasMuestras() {
		s.en, s.nombres = append(s.en, m.en), append(s.nombres, t.nombreDeMuestra(i))
	}
	return s
}

func (t *taller) nombreDeMuestra(i int) string {
	return t.a.v.Traduce("editor.sampleN", i18n.Vars{"n": i + 1})
}

const (
	ladoDeMarca  = 3 * 0.25 * tema.Rem // `size-3`
	letraDeMarca = 10
)

// marcaDeMuestra es un aro blanco con su raya negra, y su número al lado.
type marcaDeMuestra struct {
	fuera, dentro *canvas.Circle
	caja          *canvas.Rectangle
	numero        *canvas.Text
}

// muestrasConFoco las dibuja, y reparte lo que recibe el foco de cada una. El puntero es del lienzo.
type muestrasConFoco struct {
	l      *LienzoEditor
	marcas []marcaDeMuestra
	puntos []*puntoConFoco
}

func (d *muestrasConFoco) objetos() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 4*len(d.marcas)+len(d.puntos))
	for _, m := range d.marcas {
		objs = append(objs, m.fuera, m.dentro, m.caja, m.numero)
	}
	for _, p := range d.puntos {
		objs = append(objs, p)
	}
	return objs
}

func (d *muestrasConFoco) colocar() {
	hay := d.l.sobre.Muestras
	if d.l.tamPx.Width <= 0 {
		hay = muestrasPuestas{}
	}
	d.puntos = conPuntos(d.puntos, max(len(d.puntos), len(hay.en)), d)
	negro, blanco := color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for i := len(d.marcas); i < len(d.puntos); i++ {
		m := marcaDeMuestra{
			canvas.NewCircle(color.Transparent), canvas.NewCircle(color.Transparent), canvas.NewRectangle(conVelo(negro, 0.7)),
			ui.Texto(strconv.Itoa(i+1), escalonDeMarca, ui.Medio, blanco),
		}
		m.fuera.StrokeColor, m.fuera.StrokeWidth, m.dentro.StrokeColor, m.dentro.StrokeWidth = negro, 1, blanco, 1
		m.caja.CornerRadius = tema.RadioSM
		d.marcas = append(d.marcas, m)
	}
	for i, p := range d.puntos {
		var en fyne.Position
		ver := i < len(hay.en)
		if ver {
			en = d.l.desdeMarco(hay.en[i])
			ver = d.l.dentro(en)
		}
		d.marcas[i].colocar(en, ver)
		p.poner(en, ui.SueloTactil(tema.Espacio(6)), ver && hay.sueltas)
	}
}

var escalonDeMarca = tema.Escalon{Tam: letraDeMarca, Linea: 3.5 * 0.25 * tema.Rem}

func (m marcaDeMuestra) colocar(en fyne.Position, ver bool) {
	en = fyne.NewPos(redondo(en.X), redondo(en.Y))
	for i, c := range [...]*canvas.Circle{m.dentro, m.fuera} {
		lado := ladoDeMarca + 2*float32(i)
		c.Move(en.SubtractXY(lado/2, lado/2))
		c.Resize(fyne.NewSquareSize(lado))
	}
	ancho := ui.Medir(m.numero.Text, escalonDeMarca, ui.Medio).Width
	caja := en.AddXY(tema.Espacio(2), -escalonDeMarca.Linea)
	m.caja.Move(caja)
	m.caja.Resize(fyne.NewSize(ancho+2*tema.Espacio(1), escalonDeMarca.Linea))
	ui.ColocarTexto(m.numero, escalonDeMarca, caja.X+tema.Espacio(1), caja.Y)
	for _, o := range [...]fyne.CanvasObject{m.fuera, m.dentro, m.caja, m.numero} {
		if o.Visible() != ver {
			if ver {
				o.Show()
			} else {
				o.Hide()
			}
		}
		o.Refresh()
	}
}

// muestraEn es la que se coge en ese punto, la más cercana, o sinAsa.
func (l *LienzoEditor) muestraEn(p fyne.Position) int {
	cual, cerca := sinAsa, float32(math.MaxFloat32)
	if s := l.sobre.Muestras; s.sueltas {
		for i, m := range s.en {
			if d := lejos(p, l.desdeMarco(m)); d <= ui.SueloTactil(tema.Espacio(6))/2 && d <= cerca {
				cual, cerca = primeraMuestra+i, d
			}
		}
	}
	return cual
}

func (d *muestrasConFoco) enfocar(i int) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(d.l); c != nil && i < len(d.puntos) && d.puntos[i].Visible() {
		c.Focus(d.puntos[i])
	}
}

func (d *muestrasConFoco) nombreDelPunto(i int) string {
	if s := d.l.sobre.Muestras; i < len(s.nombres) {
		return s.nombres[i]
	}
	return ""
}

func (*muestrasConFoco) tintaDelPunto(int, tema.Variante) (relleno, borde color.NRGBA) {
	return color.NRGBA{}, color.NRGBA{}
}

func (d *muestrasConFoco) teclaEnPunto(i int, k fyne.KeyName, paso float64) {
	if d.l.Obra != nil {
		d.l.Obra.teclaEnMuestra(i, k, paso > pasoCapa)
	}
}

func (*muestrasConFoco) puntoEnfocado(int) {}

func (d *muestrasConFoco) puntoTocado(en fyne.Position) { d.l.tocar(en) }

// MouseDown y MouseUp son del lienzo.
func (d *muestrasConFoco) MouseDown(e *desktop.MouseEvent) { d.l.MouseDown(e) }

// MouseUp lo suelta.
func (d *muestrasConFoco) MouseUp(e *desktop.MouseEvent) { d.l.MouseUp(e) }
