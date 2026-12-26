// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # «Mover a…», con filtro
//
// La lista de destinos es la misma en el lector y en la barra de la selección. Con muchas
// carpetas lleva un campo encima: buscar una entre treinta con los ojos era lo lento.

// carpetasSinFiltro es hasta cuántas se eligen de un vistazo.
const carpetasSinFiltro = 8

// menuCarpetas es el menú y, si lo lleva, su campo.
type menuCarpetas struct {
	*ui.Menu
	filtro *ui.Entrada
}

// Mostrar abre el menú con el foco en el campo. Con el dedo no: el teclado taparía la lista.
func (m *menuCarpetas) Mostrar(disparador fyne.CanvasObject) {
	m.Menu.Mostrar(disparador)
	c := fyne.CurrentApp().Driver().CanvasForObject(disparador)
	if m.filtro != nil && c != nil && !ui.EsTactil() {
		c.Focus(m.filtro)
	}
}

func menuDeCarpetas(t *i18n.Translator, rotulo string, carpetas []Carpeta, elegir func(Carpeta)) *menuCarpetas {
	nombres := make([]string, 0, len(carpetas))
	for _, c := range carpetas {
		nombres = append(nombres, RotuloCarpeta(t, c.Nombre, c.Rol))
	}
	filas := func(cuales []int) []fyne.CanvasObject {
		out := make([]fyne.CanvasObject, 0, len(cuales))
		for _, i := range cuales {
			out = append(out, elementoGlifo(nombres[i], CarpetaD, false, func() { elegir(carpetas[i]) }))
		}
		return out
	}
	m := &menuCarpetas{}
	todas := OrdenarDestinos(nombres, "")
	if len(carpetas) <= carpetasSinFiltro {
		m.Menu = ui.NuevoMenu(filas(todas)...)
		m.Rotulo = rotulo
		return m
	}
	visibles := todas
	m.filtro = ui.NuevaEntrada(t.T("move.filter", nil)).Con(ui.CampoSM)
	m.filtro.Icono, m.filtro.Rotulo = iconos.Buscar, t.T("move.filter", nil)
	campo := container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1), Arr: tema.Espacio(1), Abj: tema.Espacio(1)}, m.filtro)
	con := func(cuales []int) []fyne.CanvasObject {
		els := append([]fyne.CanvasObject{campo}, filas(cuales)...)
		if len(cuales) == 0 {
			els = append(els, notaDeMenu(t.T("goTo.empty", nil)))
		}
		return els
	}
	m.Menu = ui.NuevoMenu(con(todas)...)
	m.Rotulo = rotulo
	m.filtro.AlCambiar(func(s string) {
		visibles = OrdenarDestinos(nombres, s)
		m.Reemplazar(con(visibles)...)
	})
	m.filtro.AlTeclear = func(k *fyne.KeyEvent) bool {
		switch k.Name {
		case fyne.KeyReturn, fyne.KeyEnter:
			if len(visibles) > 0 {
				i := visibles[0]
				m.Cerrar()
				elegir(carpetas[i])
			}
		case fyne.KeyDown:
			if c := fyne.CurrentApp().Driver().CanvasForObject(m.filtro); c != nil && len(visibles) > 0 {
				if e, es := m.Elementos[1].(fyne.Focusable); es {
					c.Focus(e)
				}
			}
		case fyne.KeyEscape:
			m.Cerrar()
		default:
			return false
		}
		return true
	}
	return m
}

// notaDeMenu es una frase dentro de un menú, que no es una acción.
func notaDeMenu(texto string) fyne.CanvasObject {
	return container.New(ui.Margen{
		Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(2), Abj: tema.Espacio(2),
	}, ui.NuevoRotulo(texto, tema.TextoSM, ui.Normal, "text-subtle"))
}
