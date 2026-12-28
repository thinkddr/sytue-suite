// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// listaPlegada es lo que comparten las que van plegadas bajo el índice —los destinos con nombre y
// los artículos—: se leen al abrirlas, y cada cosa lleva su menú. Es `ListaPlegada.tsx`.
type listaPlegada struct {
	l              *PanelLateral
	titulo, ayuda  string
	abierto, leida bool
	// de es el documento pedido. Mientras se lee otro se siguen viendo los del último que llegó.
	de      *Contenido
	leyendo bool
	fallo   string
	mandos  mandos
	tras    trasUnCambio
	vista   *fyne.Container

	// Lo de cada una: cuántos hay, leerlos, lo que va bajo la ayuda y los menús que se ven, con su
	// nombre.
	total      func() int
	pedir      func(listo func(error))
	desplegado func(ancho float32, quieto bool) []fyne.CanvasObject
	menus      func() []menuDeFila
}

type menuDeFila struct{ id, nombre string }

// trasUnCambio es a cuál va el foco cuando llegue la lista nueva, si el que lo tenía ya no está:
// al que se llama así o, si no, al que quede en ese sitio; con -1, al botón de añadir.
type trasUnCambio struct {
	nombre string
	lugar  int
}

func (x *listaPlegada) t(clave string) string { return x.l.t(clave, nil) }

func (x *listaPlegada) enElPanel(ancho float32) fyne.CanvasObject {
	if x.vista == nil {
		x.vista = container.New(ui.Columna{})
	}
	x.leer()
	x.componer()
	return container.New(ui.Margen{Arr: tema.Espacio(1)}, container.New(anchoFijo{ancho: ancho}, x.vista))
}

func (x *listaPlegada) leer() {
	p := x.l.pant
	if !x.abierto || x.de == x.l.c || p == nil {
		return
	}
	de := x.l.c
	x.de, x.leyendo = de, true
	x.pedir(func(err error) {
		if x.de != de {
			return
		}
		x.leyendo, x.fallo = false, ""
		if err != nil {
			x.fallo = p.mensajeDeError(err, "pdf.error.open")
		} else {
			x.leida = true
		}
		x.rehacer()
	})
}

// rehacer la compone con el panel ya puesto. Al abrirse o cerrarse mide otra cosa, y sin recolocar
// el panel entero la sección de debajo se quedaba encima de esta.
func (x *listaPlegada) rehacer() {
	x.componer()
	if s := x.l.desplazador; s != nil {
		ui.Reponer(s, s.Content)
	}
}

func (x *listaPlegada) componer() {
	x.mandos.empezar()
	x.vista.Objects = []fyne.CanvasObject{x.cuerpo(anchoUtil() - 2*tema.Espacio(1))}
	x.vista.Refresh()
	x.recogerFoco()
}

func (x *listaPlegada) cuerpo(ancho float32) fyne.CanvasObject {
	cabeza := mandoDe(&x.mandos, "cabeza", func() *detalles {
		return nuevoDetalles("", false, func(a bool) {
			x.abierto = a
			x.leer()
			x.rehacer()
		})
	})
	cabeza.resumen = x.t(x.titulo)
	if n := x.total(); n > 0 {
		cabeza.resumen += " " + strconv.Itoa(n)
	}
	cabeza.Nombre = cabeza.resumen
	partes := []fyne.CanvasObject{cabeza}
	if x.abierto {
		ancho := ancho - 2*(tema.Borde+tema.Espacio(2))
		partes = append(partes, notaDialogo(x.t(x.ayuda), ancho))
		if x.fallo != "" {
			partes = append(partes, ui.NuevoParrafo(x.fallo, tema.TextoXS, ui.Normal, "danger-text", varianteDeAhora()).A(ancho))
		}
		// Mientras se lee otro documento, los que se ven no son los suyos.
		partes = append(partes, x.desplegado(ancho, x.l.trabajando() || x.leyendo || !x.leida)...)
	}
	return nuevoRecuadroDe(container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...), ancho)
}

// botonDePoner es el de debajo, que añade uno.
func (x *listaPlegada) botonDePoner(texto string, quieto bool, f func()) fyne.CanvasObject {
	poner := mandoDe(&x.mandos, "poner", func() *Accion {
		return paraElDedo(botonPanel("", tema.Texto2XS, tema.Espacio(1), f))
	})
	poner.Texto, poner.Inerte = texto, quieto
	poner.Refresh()
	return container.New(alPrincipio{}, poner)
}

// filaPlegada es una cosa de la lista. Un marcador sin página no lleva a ningún sitio.
type filaPlegada struct {
	id, detalle, opciones string
	m                     Marcador
	ir                    func()
	menu                  []opcionDeFila
}

// opcionDeFila es una de su menú; la última es la que lo quita.
type opcionDeFila struct {
	clave string
	hacer func()
}

func (x *listaPlegada) fila(f filaPlegada, ancho float32, quieto bool) fyne.CanvasObject {
	menu := mandoDe(&x.mandos, "menu "+f.id, func() *ui.BotonIcono { return botonBarra(iconos.Puntos, "", ui.LadoIconoSM, 14, nil) })
	menu.Rotulo = f.opciones
	// Sin soltar el foco: con el teclado, el menú lo devuelve aquí al cerrarse.
	menu.AlPulsar = func() { x.menu(f, quieto).Mostrar(menu) }

	ir := mandoDe(&x.mandos, "ir "+f.id, nuevaFilaIndice)
	ir.m, ir.detalle = f.m, f.detalle
	ir.ancho = ancho - menu.MinSize().Width - tema.Espacio(1)
	ir.dedo, ir.Inerte = true, f.m.Pagina < 0
	ir.AlPulsar = f.ir
	ir.Nombre = f.m.Titulo
	if f.m.Pagina >= 0 {
		ir.Nombre += ". " + x.l.t("pdf.page.n", i18n.Vars{"n": strconv.Itoa(f.m.Pagina + 1)})
	}
	if f.detalle != "" {
		ir.Nombre += ". " + f.detalle
	}
	ir.Refresh()
	return container.New(aLosLados{}, ir, menu)
}

func (x *listaPlegada) menu(f filaPlegada, quieto bool) *ui.Menu {
	elementos := make([]fyne.CanvasObject, len(f.menu))
	for i, o := range f.menu {
		e := ui.NuevoElementoMenu(x.t(o.clave), iconos.Ninguno, o.hacer)
		e.Denso, e.Inerte, e.Peligro = true, quieto, i == len(f.menu)-1
		elementos[i] = e
	}
	m := ui.NuevoMenu(elementos...)
	m.Rotulo = f.opciones
	return m
}

// recogerFoco: si el mando que tenía el teclado ya no está, pasa al menú que toca.
func (x *listaPlegada) recogerFoco() {
	c := fyne.CurrentApp().Driver().CanvasForObject(x.vista)
	if c == nil || c.Focused() == nil || !x.mandos.perdido(c.Focused()) {
		return
	}
	if f, es := x.dondeToca().(fyne.Focusable); es {
		c.Focus(f)
	} else {
		c.Unfocus()
	}
}

// dondeToca es el menú del que se cambió, el del que quede en su sitio o, sin ninguno, el de añadir.
func (x *listaPlegada) dondeToca() fyne.CanvasObject {
	if menus := x.menus(); len(menus) > 0 && x.tras.lugar >= 0 {
		toca := menus[min(x.tras.lugar, len(menus)-1)]
		for _, m := range menus {
			if toca.nombre != x.tras.nombre && m.nombre == x.tras.nombre {
				toca = m
			}
		}
		if menu := x.mandos.puestos["menu "+toca.id]; menu != nil {
			return menu
		}
	}
	return x.mandos.puestos["poner"]
}
