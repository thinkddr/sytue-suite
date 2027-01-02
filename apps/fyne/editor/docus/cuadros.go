// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Los cuadros de texto (rico/cuadros.go): sus órdenes y sus controles, que son los de
// `ribbon/docus/CuadroDeTexto.tsx`: los mismos en la cinta y en el teléfono.

// cuadroDelCursor es cómo es el cuadro en el que está el cursor.
func (f *Folio) cuadroDelCursor() editor.CuadroTexto {
	m := f.bloques[f.cur.b].Marco
	if m == nil {
		return editor.CuadroTexto{}
	}
	ancho := m.Ancho
	if q := f.cajas[f.cur.b].recuadro; ancho == 0 && q != nil {
		ancho = q.ancho
	}
	return editor.CuadroTexto{Lado: string(m.Lado), Ancho: int(math.Round(float64(ancho))), Fondo: m.Fondo(), Borde: m.Borde()}
}

// insertarCuadro pone un cuadro en el cursor o, con algo elegido, alrededor de sus párrafos.
func (f *Folio) insertarCuadro(a, b punto) {
	rodear := f.haySeleccion()
	lugares := f.lugaresSeleccion(a, b)
	f.antesDeCambiar(false)
	l, ok := f.doc.InsertarCuadro(f.doc.Bloques(), a.b, b.b, rodear)
	switch {
	case !ok:
		f.hist.atras = f.hist.atras[:len(f.hist.atras)-1]
	case rodear:
		f.volverA(lugares, a, b)
	default:
		f.irA(l, 0)
		f.reestructurado()
	}
}

func (f *Folio) quitarCuadro() {
	if f.bloques[f.cur.b].EnCapital() {
		f.ponerCapital("none")
		return
	}
	a, b := f.orden()
	lugares := f.lugaresSeleccion(a, b)
	m := f.bloques[f.cur.b].Marco
	if m == nil {
		return
	}
	f.antesDeCambiar(false)
	if l, _ := f.doc.QuitarCuadro(f.doc.Bloques()[f.cur.b].Marco); l != (rico.Lugar{}) {
		f.irA(l, 0)
		f.reestructurado()
		return
	}
	f.volverA(lugares, a, b)
}

// ---- moverlo ----

// Las medidas del tirador de un cuadro, en px de pantalla: `h-2 w-8` dentro de un botón `h-6 w-10`
// (CuadroOverlay.tsx), centrado en su borde de arriba.
var (
	tamTiradorCuadro  = fyne.NewSize(tema.Espacio(8), tema.Espacio(2))
	zonaTiradorCuadro = fyne.NewSize(tema.Espacio(10), tema.Espacio(6))
)

// arrastreCuadro es el de un cuadro por su tirador: desde dónde y hasta dónde, en px de la página.
type arrastreCuadro struct{ desde, hasta fyne.Position }

// cuadroAMover es la caja del cuadro del cursor, si se puede mover: en el teléfono el papel no tiene su
// ancho, y un punto de la pantalla no lo es de la página.
func (f *Folio) cuadroAMover() *recuadroMaq {
	if !f.editable() || !f.conCursor || f.enReflujo() || f.caja != nil || f.cur.b < 0 || f.cur.b >= len(f.cajas) {
		return nil
	}
	if q := f.cajas[f.cur.b].recuadro; q != nil && q.cuadro != nil {
		return q
	}
	return nil
}

func (f *Folio) enTiradorCuadro(pos fyne.Position) bool {
	q := f.cuadroAMover()
	if q == nil {
		return false
	}
	z := f.escala()
	ox, oy := f.pag.origen()
	return abs(pos.X-(ox+(q.x+q.ancho/2)*z)) <= zonaTiradorCuadro.Width/2 && abs(pos.Y-(oy+q.y*z)) <= zonaTiradorCuadro.Height/2
}

// cogerCuadro empieza a arrastrar el cuadro del cursor si en pos está su tirador.
func (f *Folio) cogerCuadro(pos fyne.Position) bool {
	if !f.enTiradorCuadro(pos) {
		return false
	}
	f.llevado = &arrastreCuadro{desde: pos, hasta: pos}
	return true
}

// soltarCuadro deja donde esté el que se arrastra.
func (f *Folio) soltarCuadro() {
	a, q := f.llevado, f.cuadroAMover()
	f.llevado = nil
	if a == nil || q == nil {
		return
	}
	d := a.hasta.Subtract(a.desde)
	z := f.escala()
	f.llevarCuadro(q.x+d.X/z, q.y+d.Y/z)
	f.pag.Refresh()
}

// llevarCuadro pone la esquina del cuadro del cursor en ese punto del folio. Con él ya cerca, lo que tiene
// encima mide lo que va a medir, y se mira otra vez.
func (f *Folio) llevarCuadro(x, y float32) {
	foto, antes := paso{f.doc.HTML(), f.cur, f.anc}, ""
	for range 2 {
		s, ok := f.sitioDeCuadro(x, y)
		if !ok || s.String() == antes {
			return
		}
		a, b := f.orden()
		lugares := f.lugaresSeleccion(a, b)
		if !f.doc.MoverCuadro(f.doc.Bloques()[f.cur.b].Marco, s.String()) {
			return
		}
		if antes == "" {
			f.apuntar(foto, false)
		}
		antes = s.String()
		f.volverA(lugares, a, b)
	}
}

// pintarTiradorCuadro añade el tirador del cuadro del cursor y, mientras se arrastra, dónde quedaría.
func (f *Folio) pintarTiradorCuadro(objs []fyne.CanvasObject, ox, oy, z float32, v tema.Variante) []fyne.CanvasObject {
	q := f.cuadroAMover()
	if q == nil {
		return objs
	}
	en := fyne.NewPos(ox+q.x*z, oy+q.y*z)
	primario := tema.Color("primary", v)
	if a := f.llevado; a != nil {
		en = en.Add(a.hasta.Subtract(a.desde))
		marco := canvas.NewRectangle(color.NRGBA{})
		marco.StrokeColor, marco.StrokeWidth = primario, 1
		marco.Move(en)
		marco.Resize(fyne.NewSize(q.ancho*z, q.alto*z))
		objs = append(objs, marco)
	}
	pildora := canvas.NewRectangle(primario)
	pildora.CornerRadius = tamTiradorCuadro.Height / 2
	pildora.Move(fyne.NewPos(en.X+(q.ancho*z-tamTiradorCuadro.Width)/2, en.Y-tamTiradorCuadro.Height/2))
	pildora.Resize(tamTiradorCuadro)
	return append(objs, pildora)
}

func cambiarCuadro(m *rico.Marco, c editor.Comando, valor string) bool {
	if m == nil {
		return false
	}
	switch c {
	case editor.LadoDeCuadro:
		return m.PonerLado(rico.LadoDeCuadro(valor))
	case editor.AnchoDeCuadro:
		n, err := strconv.ParseFloat(valor, 64)
		return err == nil && m.PonerAncho(n)
	case editor.FondoDeCuadro:
		m.PonerFondo(valor)
	default:
		m.PonerBorde(valor)
	}
	return true
}

// controlesDeCuadro son los del cuadro del cursor; ninguno, fuera de uno.
func controlesDeCuadro(c *editor.Contexto, q editor.CuadroTexto) []fyne.CanvasObject {
	if q.Lado == "" {
		return nil
	}
	var lados []editor.Opcion
	for _, l := range []rico.LadoDeCuadro{rico.CuadroIzquierda, rico.CuadroCentro, rico.CuadroDerecha} {
		lados = append(lados, editor.Opcion{Valor: string(l), Rotulo: c.Traducir("image.align." + string(l))})
	}
	lado := editor.NuevoSelectorCinta(c.Traducir("image.align"), AnchoSelectorAlinear, lados, q.Lado, func(v string) { c.Mandar(editor.LadoDeCuadro, v) })
	lado.Inerte = c.SoloLectura
	muestra := func(i iconos.Ed, clave, color string, paleta []string, cmd editor.Comando) fyne.CanvasObject {
		if color == "" {
			color = "transparent"
		}
		m := editor.NuevaMuestraCinta(c, i, c.Traducir(clave), color, paleta, func(v string) { c.Mandar(cmd, v) })
		m.Inerte = c.SoloLectura
		return m
	}
	quitar := editor.NuevoBotonCinta(iconos.EdPapelera, c.Traducir("textBox.remove"), func() { c.Mandar(editor.QuitarCuadroTexto, "") })
	quitar.Inerte = c.SoloLectura
	return []fyne.CanvasObject{
		lado, anchoDelCuadro(c, q.Ancho),
		muestra(iconos.EdResaltado, "paragraph.shading", q.Fondo, editor.PaletaResaltado, editor.FondoDeCuadro),
		muestra(iconos.EdColorTexto, "border.color.label", q.Borde, paletaRelleno, editor.BordeDeCuadro),
		quitar,
	}
}

// anchoDelCuadro es el campo del ancho. Se acepta con Intro, como el tamaño de letra: aplicarlo según se
// teclea encogería el cuadro con la primera cifra.
func anchoDelCuadro(c *editor.Contexto, ancho int) fyne.CanvasObject {
	puesto := strconv.Itoa(ancho)
	e := campoPanel("", anchoCampoMedida)
	e.Rotulo, e.ElegirAlEntrar = c.Traducir("image.width"), true
	e.PonerTexto(puesto)
	e.Inerte(c.SoloLectura)
	e.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		if v := strings.TrimSpace(e.Texto()); v != puesto {
			c.Mandar(editor.AnchoDeCuadro, v)
		}
		return true
	}
	e.AlEnfocar = func(dentro bool) {
		if !dentro {
			e.PonerTexto(puesto)
		}
	}
	return e
}

// botonCuadro es «Cuadro de texto» en el grupo de las formas: pulsado, con el cursor en uno.
func botonCuadro(c *editor.Contexto, f *Folio, inerte func(*editor.BotonCinta) *editor.BotonCinta) fyne.CanvasObject {
	b := editor.NuevoBotonCinta(iconos.EdCajaTexto, c.Traducir("slides.textBox"), func() { c.Mandar(editor.InsertarCuadroTexto, "") })
	b.Activo = f.cuadroDelCursor().Lado != ""
	b.Inerte = b.Activo
	return inerte(b)
}

// cuerpoCuadro son los controles en el teléfono.
func cuerpoCuadro(c *editor.Contexto, f *Folio, _ func()) fyne.CanvasObject {
	caja := container.New(ui.Fila{Hueco: tema.Espacio(2)})
	caja.Objects = controlesDeCuadro(c, f.cuadroDelCursor())
	return caja
}

// fichaCuadro inserta un cuadro o, con el cursor en uno, abre lo que se cambia de él.
func (f *Folio) fichaCuadro(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	if f.cuadroDelCursor().Lado != "" {
		return f.fichaCuerpo(c, iconos.EdCajaTexto, "slides.textBox", cuerpoCuadro, cerrar)
	}
	b := editor.NuevoBotonFichaMovil(iconos.EdCajaTexto, c.Traducir("slides.textBox"), false, func() {
		c.Mandar(editor.InsertarCuadroTexto, "")
		cerrar()
	})
	b.Inerte = c.SoloLectura
	return b
}
