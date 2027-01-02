// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// anchoCampoTalla es el `w-16` de RibbonTalla.
var anchoCampoTalla = tema.Espacio(16)

// CampoTalla es RibbonTalla, el tamaño de letra de las tres apps: se elige de la lista o se
// escribe el que sea y se acepta con Intro. Escribir a medias y salir no cambia nada.
type CampoTalla struct {
	widget.BaseWidget

	// Tope es el mayor que se acepta, en puntos; cero, el de Docus y Diapos.
	Tope float64
	// Enteros redondea lo escrito: Calcus guarda el tamaño en puntos enteros.
	Enteros  bool
	AlElegir func(puntos float64)

	campo  *ui.Entrada
	flecha *SelectorCinta
	// puesto es el tamaño actual tal y como se enseña.
	puesto string
	// mostrar lleva el campo a la vista al entrar en él con el teclado (la banda se desliza).
	mostrar func()
}

var _ fyne.Widget = (*CampoTalla)(nil)

// NuevoCampoTalla lo crea con el tamaño actual, en puntos. `rotulo` es el nombre accesible, ya
// traducido, y es el del campo y el de la lista.
func NuevoCampoTalla(rotulo string, puntos float64, loc i18n.Locale, alElegir func(puntos float64)) *CampoTalla {
	c := &CampoTalla{AlElegir: alElegir}
	if puntos > 0 { // sin tamaño conocido, vacío
		c.puesto = i18n.FormatNumber(loc, puntos)
	}
	ops := make([]Opcion, len(Puntos))
	for i, n := range Puntos {
		ops[i] = Opcion{Valor: escribePuntos(n), Rotulo: i18n.FormatNumber(loc, n)}
	}
	c.flecha = NuevoSelectorCinta(rotulo, DerSelector, ops, escribePuntos(puntos), func(v string) {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			c.elegir(n)
		}
	})
	c.flecha.SoloFlecha, c.flecha.ancla = true, c

	c.campo = ui.NuevaEntrada("").ConPropia(ui.CampoPropio{
		MargenX: IzqSelector, MargenY: (AltoSelectorCinta - tema.TextoXS.Linea - 2*tema.Borde) / 2,
		Texto: tema.TextoXS, Borde: "border", Radio: tema.RadioSM, Tactil: true,
	})
	c.campo.Rotulo, c.campo.Radio, c.campo.ElegirAlEntrar = rotulo, tema.RadioSM, true
	c.campo.MargenDerecho = c.flecha.MinSize().Width
	c.campo.PonerTexto(c.puesto)
	c.campo.AlTeclear = c.tecla
	c.campo.AlEnfocar = func(dentro bool) {
		switch {
		case !dentro:
			c.campo.PonerTexto(c.puesto) // como el `onBlur`: lo que no se aceptó se olvida
		case c.mostrar != nil:
			c.mostrar()
		}
	}
	c.ExtendBaseWidget(c)
	return c
}

func escribePuntos(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

// Inerte es `disabled`, en el campo y en la lista.
func (c *CampoTalla) Inerte(si bool) *CampoTalla {
	c.campo.Inerte(si)
	c.flecha.Inerte = si
	return c
}

// Texto es lo que enseña el campo.
func (c *CampoTalla) Texto() string { return c.campo.Texto() }

// Campo es donde se escribe (pruebas).
func (c *CampoTalla) Campo() *ui.Entrada { return c.campo }

// Lista es la flecha con los tamaños que se ofrecen (pruebas).
func (c *CampoTalla) Lista() *SelectorCinta { return c.flecha }

// tecla: Intro acepta lo escrito y Escape vuelve al tamaño de antes.
func (c *CampoTalla) tecla(k *fyne.KeyEvent) bool {
	switch k.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		n, vale := LeerPuntos(c.campo.Texto(), c.Tope)
		cambia := c.campo.Texto() != c.puesto
		c.olvidar()
		if vale && cambia {
			if c.Enteros {
				n = math.Floor(n + 0.5)
			}
			c.elegir(n)
		}
	case fyne.KeyEscape:
		c.olvidar()
	default:
		return false
	}
	return true
}

func (c *CampoTalla) elegir(n float64) {
	if c.AlElegir != nil {
		c.AlElegir(n)
	}
}

// olvidar deja el campo como al entrar en él.
func (c *CampoTalla) olvidar() {
	c.campo.PonerTexto(c.puesto)
	c.campo.TypedShortcut(&fyne.ShortcutSelectAll{})
}

// escribiendo dice si hay algo a medio escribir en el campo.
func (c *CampoTalla) escribiendo() bool {
	return c.campo.Enfocado() && c.campo.Texto() != c.puesto
}

// seguir continúa en este campo lo que se estaba escribiendo en `viejo`: la cinta se rehace
// entera con cada cambio del documento, también con los de otra persona.
func (c *CampoTalla) seguir(viejo *CampoTalla) {
	lz := fyne.CurrentApp().Driver().CanvasForObject(viejo)
	if lz == nil {
		return
	}
	texto, cursor := viejo.campo.Texto(), viejo.campo.PosicionDelCursor()
	lz.Focus(c.campo)
	c.campo.PonerTextoAlFinal(texto)
	c.campo.PonerCursor(cursor)
}

// MinSize es `w-16` por `h-7`; con el dedo, la flecha mide lo que pide el dedo.
func (c *CampoTalla) MinSize() fyne.Size {
	c.ExtendBaseWidget(c)
	f := c.flecha.MinSize()
	return fyne.NewSize(anchoCampoTalla-DerSelector+f.Width, f.Height)
}

// CreateRenderer pone la flecha encima del campo, a la derecha.
func (c *CampoTalla) CreateRenderer() fyne.WidgetRenderer {
	return &campoTallaRenderer{c: c, objetos: []fyne.CanvasObject{c.campo, c.flecha}}
}

type campoTallaRenderer struct {
	c       *CampoTalla
	objetos []fyne.CanvasObject
}

func (r *campoTallaRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *campoTallaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *campoTallaRenderer) Destroy()                     {}

func (r *campoTallaRenderer) Layout(t fyne.Size) {
	w := r.c.flecha.MinSize().Width
	r.c.campo.Resize(t)
	r.c.flecha.Resize(fyne.NewSize(w, t.Height))
	r.c.flecha.Move(fyne.NewPos(t.Width-w, 0))
}

func (r *campoTallaRenderer) Refresh() {
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// campoTallaEn busca el primer CampoTalla de un trozo de la cinta que cumpla `f`.
func campoTallaEn(o fyne.CanvasObject, f func(*CampoTalla) bool) *CampoTalla {
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *CampoTalla:
		if f(x) {
			return x
		}
	case *fyne.Container:
		hijos = x.Objects
	case *Grupo:
		hijos = x.Controles
	}
	for _, h := range hijos {
		if c := campoTallaEn(h, f); c != nil {
			return c
		}
	}
	return nil
}
