// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/Tabs.tsx

import (
	"cmp"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Las pestañas de Tabs.tsx: versalitas con aire, subrayado de cobre en la activa y una
// línea de un píxel que recorre toda la tira.
//
//	pestaña   `px-3 py-2.5 text-base font-medium border-b-2`
//	          → 18 de caja de línea + 20 de relleno + 2 de subrayado = 40
//	tira      `flex gap-1 border-b` → 4 entre pestañas y 1 de línea: 41 en total
//	panel     `pt-4` → 16
//
// El subrayado de la pestaña y la línea de la tira SE APILAN, igual que en el
// navegador: el `border-b` es del contenedor y se pinta debajo de sus hijos, así que en
// la activa se ven los dos. Quitar uno de los dos deja la tira flotando.
var (
	pestanaPX   = tema.Espacio(3)   // px-3
	pestanaPY   = tema.Espacio(2.5) // py-2.5
	huecoTira   = tema.Espacio(1)   // gap-1
	rellenoPane = tema.Espacio(4)   // pt-4 del panel
)

// SubrayadoPestana es el `border-b-2` que lleva TODA pestaña: en la activa es cobre y
// en las demás es transparente, que es lo que hace que cambiar de pestaña no mueva ni
// un píxel del rótulo.
const SubrayadoPestana float32 = 2

// AltoPestana es lo que ocupa una pestaña: `py-2.5` sobre la caja de línea de
// `text-base`, más su subrayado. Con el rem de 16 son 44.
var AltoPestana = tema.TextoBase.Linea + 2*pestanaPY + SubrayadoPestana

// AltoTiraPestanas es la tira entera, con la línea de un píxel de debajo: 45.
var AltoTiraPestanas = AltoPestana + tema.Borde

// altoPestana y altoTiraPestanas son los de arriba con el suelo del dedo: 44 con
// `pointer-coarse:min-h-11`, como la web (medían 40 en el teléfono).
func altoPestana() float32      { return sueloTactil(AltoPestana) }
func altoTiraPestanas() float32 { return altoPestana() + tema.Borde }

// Pestana es una pestaña. Se declara desde Pestanas y no suelta, pero es pública
// porque una pantalla puede querer su medida.
type Pestana struct {
	pulsable

	// Rotulo va en versalitas; el nombre accesible es el rótulo tal cual se escribió.
	Rotulo string
	// Icono es opcional, a la izquierda del rótulo con `gap-2`.
	Icono fyne.CanvasObject
	// Activa es `aria-selected`.
	Activa bool
	// AlMover recibe −1 o +1 con las flechas, y 0 o el último con Inicio y Fin. Lo
	// pone la tira: las flechas mueven el foco entre pestañas, que es lo que un
	// `tablist` tiene que hacer.
	AlMover func(delta int, extremo bool)
}

var _ fyne.Widget = (*Pestana)(nil)

// NuevaPestana crea una pestaña con su rótulo.
func NuevaPestana(rotulo string, alPulsar func()) *Pestana {
	p := &Pestana{Rotulo: rotulo}
	p.Nombre, p.AlPulsar = rotulo, alPulsar
	p.ExtendBaseWidget(p)
	return p
}

// AccessibilityLabel es el rótulo sin pasar por las versalitas: lo que se lee en voz
// alta no tiene por qué ir en mayúsculas, que es solo la presentación.
func (p *Pestana) AccessibilityLabel() string { return p.Rotulo }

// TypedKey añade a Intro las flechas, Inicio y Fin del patrón `tablist` de la WAI.
func (p *Pestana) TypedKey(e *fyne.KeyEvent) {
	if p.AlMover != nil {
		switch e.Name {
		case fyne.KeyRight:
			p.AlMover(1, false)
			return
		case fyne.KeyLeft:
			p.AlMover(-1, false)
			return
		case fyne.KeyHome:
			p.AlMover(0, true)
			return
		case fyne.KeyEnd:
			p.AlMover(1, true)
			return
		default: // las demás teclas las resuelve la cáscara: Intro activa
		}
	}
	p.pulsable.TypedKey(e)
}

// MedidaPestana es lo que ocupa: el rótulo como se escribe (ADR 0092), el `px-3` y,
// si lo lleva, el icono con su hueco.
func MedidaPestana(p *Pestana) fyne.Size {
	ancho := MedirVersal(p.Rotulo, tema.TextoBase, Medio) + 2*pestanaPX
	if p.Icono != nil {
		ancho += CajaIcono + huecoFila
	}
	return fyne.NewSize(ancho, altoPestana())
}

// CreateRenderer construye rótulo, ficha modernized (Marco) y subrayado (Carril).
func (p *Pestana) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pestanaRenderer{
		p:         p,
		aro:       NuevoAro(0, SinHueco, v).Abierto(), // no tiene caja en Carril
		ficha:     NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.Forma("radius-control")),
		subrayado: canvas.NewRectangle(color.NRGBA{}),
	}
	r.rotulo = NuevoVersal(p.Rotulo, tema.TextoBase, Medio, color.NRGBA{})
	r.objetos = append(r.aro.Antes(r.ficha.Objetos()...), r.subrayado)
	if p.Icono != nil {
		r.objetos = append(r.objetos, p.Icono)
	}
	r.objetos = append(r.objetos, r.rotulo.Objetos()...)
	// Se pinta YA, antes de devolverlo. El rótulo nace con el color a cero y lo pone
	// `Refresh`, y Fyne NO llama a `Refresh` antes del primer pintado: sin esta línea
	// la pestaña sale INVISIBLE hasta que algo la repinte. Medido: 0 píxeles de tinta
	// recién montada, 1 623 después de un `Refresh`. Es la regla 7 del paquete.
	r.Refresh()
	return r
}

type pestanaRenderer struct {
	p         *Pestana
	aro       *Aro
	ficha     *Caja
	subrayado *canvas.Rectangle
	rotulo    *Versal
	objetos   []fyne.CanvasObject
}

func (r *pestanaRenderer) MinSize() fyne.Size           { return MedidaPestana(r.p) }
func (r *pestanaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pestanaRenderer) Destroy()                     {}

// Layout coloca icono y rótulo centrados en el hueco que deja el subrayado (Carril) o
// dentro de la ficha con esquina de control (Marco, estilos modernized; fue una píldora
// hasta el 2026-12-20).
func (r *pestanaRenderer) Layout(t fyne.Size) {
	if tema.EsMarco() {
		altoFicha := min(t.Height, max(t.Height-tema.Espacio(2), tema.Espacio(9)))
		py := (t.Height - altoFicha) / 2
		MoverCaja(r.ficha, fyne.NewPos(0, py), fyne.NewSize(t.Width, altoFicha))
		r.ficha.CambiarRadio(tema.Forma("radius-control"))
		r.aro.CambiarRadio(tema.Forma("radius-control"))
		r.aro.Colocar(t)
		r.subrayado.Hide()
		x := pestanaPX
		if r.p.Icono != nil {
			r.p.Icono.Move(fyne.NewPos(x, (t.Height-CajaIcono)/2))
			r.p.Icono.Resize(fyne.NewSize(CajaIcono, CajaIcono))
			x += CajaIcono + huecoFila
		}
		r.rotulo.Colocar(x, (t.Height-tema.TextoBase.Linea)/2)
		return
	}
	r.aro.CambiarRadio(0)
	r.aro.Colocar(t)
	r.subrayado.Show()
	r.subrayado.Move(fyne.NewPos(0, t.Height-SubrayadoPestana))
	r.subrayado.Resize(fyne.NewSize(t.Width, SubrayadoPestana))

	interior := t.Height - SubrayadoPestana
	x := pestanaPX
	if r.p.Icono != nil {
		r.p.Icono.Move(fyne.NewPos(x, (interior-CajaIcono)/2))
		r.p.Icono.Resize(fyne.NewSize(CajaIcono, CajaIcono))
		x += CajaIcono + huecoFila
	}
	r.rotulo.Colocar(x, (interior-tema.TextoBase.Linea)/2)
}

// Refresh pinta los tres estados de Tabs.tsx: activa, al pasar por encima y en reposo.
func (r *pestanaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if tema.EsMarco() {
		texto, fondo, borde := tema.Color("text-muted", v), tema.Color("surface-raised", v), tema.Color("border-subtle", v)
		switch {
		case r.p.Activa:
			texto, fondo, borde = tema.Color("text", v), tema.Color("selected", v), tema.Color("border-strong", v)
		case r.p.encima:
			texto, fondo, borde = tema.Color("text", v), tema.Color("bg-subtle", v), tema.Color("border-strong", v)
		}
		r.ficha.Pintar(fondo, borde)
		r.subrayado.Hide()
		r.aro.Ver(r.p.enfocado)
		r.aro.Pintar(v)
		r.rotulo.Pintar(texto)
		r.Layout(r.p.Size())
		return
	}
	r.ficha.Pintar(color.NRGBA{}, color.NRGBA{})
	r.subrayado.Show()
	texto, linea := tema.Color("text-muted", v), color.NRGBA{}
	switch {
	case r.p.Activa:
		// El color lo lleva el SUBRAYADO; si también lo llevara el texto saldrían dos
		// colores en una misma palabra.
		texto, linea = tema.Color("text", v), tema.Color("indicator", v)
	case r.p.encima:
		texto, linea = tema.Color("text", v), tema.Color("border-strong", v)
	}
	r.aro.Ver(r.p.enfocado)
	r.aro.Pintar(v)
	r.subrayado.FillColor = linea
	r.subrayado.Refresh()
	r.rotulo.Pintar(texto)
}

// Pestanas es Tabs.tsx entero: la tira con su línea y, debajo, el contenido de la
// pestaña elegida con el `pt-4`.
//
// La tira se DESLIZA (`overflow-x-auto`): las que no caben se recortan y se alcanzan con el
// dedo, la flecha o el teclado. Por eso no pide el ancho de todas: en Bases hay una por
// tabla, y en un teléfono se pintaban fuera de la ventana.
type Pestanas struct {
	pulsable

	// Rotulos son las pestañas, en orden.
	Rotulos []string
	// Paneles es el contenido de cada una, en el mismo orden. Puede tener menos
	// entradas que rótulos —o ninguna— si la pantalla pinta el contenido por su
	// cuenta.
	Paneles []fyne.CanvasObject
	// Activa es el índice de la elegida.
	Activa int
	// AlCambiar avisa del cambio. La pestaña se activa igual sin él.
	AlCambiar func(int)
	// Fondo es el token de lo que hay detrás, en el que se funde la tira cuando no cabe.
	// Vacío, la hoja (FondoHojaEn); en un diálogo, `surface`.
	Fondo string

	pestanas []*Pestana
	tira     *TiraDeslizable
}

var _ fyne.Widget = (*Pestanas)(nil)

// NuevasPestanas crea la tira con sus rótulos.
func NuevasPestanas(rotulos []string, paneles []fyne.CanvasObject) *Pestanas {
	p := &Pestanas{Rotulos: rotulos, Paneles: paneles}
	p.Nombre = "pestañas"
	p.ExtendBaseWidget(p)
	return p
}

// AccessibilityRole: la tira agrupa; quien se pulsa es cada pestaña.
func (p *Pestanas) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// Elegir cambia de pestaña y avisa.
func (p *Pestanas) Elegir(i int) {
	if i < 0 || i >= len(p.Rotulos) || i == p.Activa {
		return
	}
	p.Activa = i
	for j, t := range p.pestanas {
		t.Activa = j == i
		t.Refresh()
	}
	if p.tira != nil {
		p.tira.Elegido = p.pestanas[i]
	}
	p.Refresh()
	if p.AlCambiar != nil {
		p.AlCambiar(i)
	}
}

// PestanaActiva es la pestaña elegida, para devolverle el foco cuando lo que lo tenía
// en el panel desaparece (el `[role="tab"][aria-selected="true"]` de la web); nil
// antes de pintarse.
func (p *Pestanas) PestanaActiva() *Pestana {
	if p.Activa < 0 || p.Activa >= len(p.pestanas) {
		return nil
	}
	return p.pestanas[p.Activa]
}

// MedidaPestanas es la tira más, si hay panel, su `pt-4` y el alto del contenido. El ancho
// es el del panel: la tira se lleva el que le den.
func MedidaPestanas(p *Pestanas) fyne.Size {
	m := fyne.NewSize(0, altoTiraPestanas())
	if panel := p.panel(); panel != nil {
		m.Height += rellenoPane + panel.MinSize().Height
		m.Width = panel.MinSize().Width
	}
	return m
}

func (p *Pestanas) panel() fyne.CanvasObject {
	if p.Activa < 0 || p.Activa >= len(p.Paneles) {
		return nil
	}
	return p.Paneles[p.Activa]
}

// CreateRenderer construye las pestañas y la línea de la tira.
func (p *Pestanas) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pestanasRenderer{p: p, linea: canvas.NewRectangle(tema.Color("border", v))}
	p.pestanas = nil
	enTira := make([]fyne.CanvasObject, 0, len(p.Rotulos))
	for i, rotulo := range p.Rotulos {
		t := NuevaPestana(rotulo, nil)
		t.Activa = i == p.Activa
		t.AlPulsar = func() { p.Elegir(i) }
		t.AlMover = func(delta int, extremo bool) {
			destino := i + delta
			if extremo {
				destino = 0
				if delta > 0 {
					destino = len(p.Rotulos) - 1
				}
			}
			// Circular, como las flechas de un `tablist`.
			destino = (destino + len(p.Rotulos)) % len(p.Rotulos)
			p.Elegir(destino)
			if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
				enfocar(c, p.pestanas[destino])
			}
		}
		p.pestanas = append(p.pestanas, t)
		enTira = append(enTira, t)
	}
	p.tira = NuevaTiraDeslizable(0, huecoTira, enTira...)
	p.tira.AnchoPropio, p.tira.Difuminar = true, cmp.Or(p.Fondo, FondoHojaEn(v))
	if t := p.PestanaActiva(); t != nil {
		p.tira.Elegido = t
	}
	r.rehacer()
	return r
}

type pestanasRenderer struct {
	p       *Pestanas
	linea   *canvas.Rectangle
	panel   fyne.CanvasObject
	objetos []fyne.CanvasObject
}

func (r *pestanasRenderer) rehacer() {
	r.panel = r.p.panel()
	r.objetos = []fyne.CanvasObject{r.linea, r.p.tira}
	if r.panel != nil {
		r.objetos = append(r.objetos, r.panel)
	}
}

func (r *pestanasRenderer) MinSize() fyne.Size           { return MedidaPestanas(r.p) }
func (r *pestanasRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pestanasRenderer) Destroy()                     {}

// Layout pone la tira a todo el ancho, la línea debajo de ella y el panel a partir del
// `pt-4`.
func (r *pestanasRenderer) Layout(t fyne.Size) {
	r.p.tira.Resize(fyne.NewSize(t.Width, altoPestana()))
	r.p.tira.Refresh() // sin cambiar de tamaño también hay que traer la elegida a la vista
	r.linea.Move(fyne.NewPos(0, altoPestana()))
	r.linea.Resize(fyne.NewSize(t.Width, tema.Borde))
	if r.panel != nil {
		y := altoTiraPestanas() + rellenoPane
		r.panel.Move(fyne.NewPos(0, y))
		r.panel.Resize(fyne.NewSize(t.Width, max(t.Height-y, 0)))
	}
}

// Refresh repinta la línea y cambia el panel visible.
func (r *pestanasRenderer) Refresh() {
	r.linea.FillColor = tema.Color("border", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.linea.Hidden = tema.EsMarco()
	r.linea.Refresh()
	for _, t := range r.p.pestanas {
		t.Refresh()
	}
	if r.panel != r.p.panel() {
		r.rehacer()
	}
	r.Layout(r.p.Size()) // cambiar de pestaña no cambia el tamaño de la tira
}
