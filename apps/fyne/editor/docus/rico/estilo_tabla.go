// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// El estilo de una tabla del documento o de una caja, puesto en sus celdas. Al elegir uno se reemplaza
// el aspecto que tuviera; al meter, quitar o mover filas y columnas se vuelve a repartir, y los colores
// que haya puesto quien escribe se quedan. Espejo de `canvas/estiloDeTabla.ts`.

// Estilo es el de la tabla; el valor cero, si no lleva.
func (t *Tabla) Estilo() tablas.Estilo {
	if t == nil {
		return tablas.Estilo{}
	}
	return tablas.Leer(atributo(t.nodo, tablas.Atributo))
}

// PonerEstilo es la orden `tableStyle` sobre la tabla; false, no cambia nada.
func (t *Tabla) PonerEstilo(orden string) bool {
	if t == nil {
		return false
	}
	puesto := t.Estilo()
	e, vale := puesto.ConOrden(orden)
	if !vale || !e.Hay() && !puesto.Hay() {
		return false
	}
	if !strings.HasPrefix(orden, "parte:") {
		t.sinAspecto()
	}
	if e.Hay() {
		ponerAtributo(t.nodo, tablas.Atributo, e.String())
		repartirEstilo(t.nodo)
	}
	return true
}

func esFondo(prop string) bool { return prop == "background" || prop == "background-color" }

func esBorde(prop string) bool { return strings.HasPrefix(prop, "border") && deCaja(prop) }

// sinAspecto quita el de la tabla: el de su estilo, el que trajera de fuera y la cabecera alternada.
func (t *Tabla) sinAspecto() {
	quitarAtributo(t.nodo, tablas.Atributo)
	quitarAtributo(t.nodo, marcaCabecera)
	for _, tr := range filasDe(t.nodo) {
		quitarDeclaraciones(tr, esFondo)
		for _, td := range celdasDe(tr) {
			quitarDeclaraciones(td, func(prop string) bool {
				return esFondo(prop) || prop == "color" || prop == "font-weight" || esBorde(prop)
			})
			sinLetraBlanca(td)
		}
	}
}

// sinLetraBlanca quita la que un fichero pone en el texto y no en la celda: no se leería sobre lo claro.
func sinLetraBlanca(n *html.Node) {
	for h := range n.ChildNodes() {
		if c, ok := hexEscrito(declaracion(h, "color")); ok && c == "FFFFFF" {
			ponerDeclaracion(h, "color", "")
		}
		sinLetraBlanca(h)
	}
}

// hexEscrito es un color de un `style` como RRGGBB; vacío, si no lo hay. False, no se entiende.
func hexEscrito(v string) (string, bool) {
	if v == "" {
		return "", true
	}
	c, ok := colorCSS(v)
	if !ok || c.A == 0 {
		return "", ok
	}
	return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B), true
}

// repartirEstilo vuelve a dar a cada celda lo que le toca por su sitio. Sin estilo no hace nada.
func repartirEstilo(tabla *html.Node) {
	e := tablas.Leer(atributo(tabla, tablas.Atributo))
	if !e.Hay() {
		return
	}
	r := leerRejilla(tabla, 0)
	sitios := make([]tablas.Sitio, len(r.Celdas))
	for k, c := range r.Celdas {
		sitios[k] = tablas.Sitio{F: c.Fila, C: c.Col, Filas: c.Filas, Columnas: c.Cols}
	}
	for k, a := range e.Aspectos(sitios, r.Filas, r.Cols) {
		vestirCelda(r.Celdas[k].nodo, e, a)
	}
}

func vestirCelda(td *html.Node, e tablas.Estilo, a tablas.Aspecto) {
	escrito := func(hex string) string {
		if hex == "" {
			return ""
		}
		c, _ := colorCSS("#" + hex)
		return rgbDe(c)
	}
	fondo, bien := hexEscrito(declaracion(td, "background-color"))
	if c, abreviado := fondoAbreviado(td); abreviado {
		fondo, bien = hexEscrito(rgbDe(c))
	}
	if bien && e.EsFondo(fondo) {
		ponerDeclaracion(td, "background", "")
		ponerDeclaracion(td, "background-color", escrito(a.Fondo))
	}
	if c, ok := hexEscrito(declaracion(td, "color")); ok && e.EsTinta(c) {
		ponerDeclaracion(td, "color", escrito(a.Tinta))
	}
	peso := ""
	if a.Negrita {
		peso = "700"
	}
	ponerDeclaracion(td, "font-weight", peso)
	quitarDeclaraciones(td, esBorde)
	for i, lado := range tablas.Lados {
		v := "none"
		if b := a.Bordes[i]; b.Px > 0 {
			v = fmt.Sprintf("%dpx solid %s", b.Px, escrito(b.Color))
		}
		ponerDeclaracion(td, "border-"+lado, v)
	}
}

// SusBordes son los que se pintan de la celda: los que dice su `style` y, en los lados de los que no
// dice nada, `deSerie`. False, no dice ninguno.
func (c *Celda) SusBordes(deSerie Borde) (out [4]Borde, dice bool) {
	out = [4]Borde{deSerie, deSerie, deSerie, deSerie}
	var propia Caja
	for _, d := range declaraciones(atributo(c.nodo, "style")) {
		prop := strings.ToLower(d[0])
		if !esBorde(prop) {
			continue
		}
		if !dice {
			dice, propia = true, c.caja()
		}
		uno := false
		for i, l := range LadosDeCaja {
			if strings.HasPrefix(prop, "border-"+l) {
				out[i], uno = propia.Bordes[i], true
			}
		}
		if !uno && prop != "border-image" {
			out = propia.Bordes
		}
	}
	return out, dice
}
