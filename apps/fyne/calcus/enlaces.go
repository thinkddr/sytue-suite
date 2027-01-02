// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
)

// Enlaces de una celda: el destino de `=HYPERLINK(destino; [nombre])` y la URL escrita tal
// cual. Es `sheets/enlaces.ts` de la web: la celda se pinta subrayada, Ctrl/⌘+clic y
// Alt+Intro la abren, y la celda activa enseña un chip con el destino. Solo `http`,
// `https` y `mailto`: un `javascript:` o un `file:` que llegue de un libro importado o de
// un coeditor no se vuelve nunca algo que se pulsa.

// pistaEnlace es el corte barato antes de mirar la celda: el pintor pregunta por cada
// celda visible en cada pintado.
var pistaEnlace = expresion.Perezosa(`(?i)hyperlink|https?:|mailto:`)

// hrefSeguro es el enlace que se puede abrir para un texto, o "" si no es uno permitido.
func hrefSeguro(texto string) string { return htmltext.HrefSeguro(texto) }

// Enlace es lo que abre la celda: el destino de su `=HYPERLINK(…)` de raíz, evaluado con
// el motor (`HYPERLINK(A1&"/x")` sigue a A1), o su literal si es una URL. "" si no hay.
func (l *Libro) Enlace(c, f int) string {
	html := l.HTML(c, f)
	if html == "" || !pistaEnlace.MatchString(html) {
		return ""
	}
	crudo := strings.TrimSpace(textoPlano(html))
	if !strings.HasPrefix(crudo, "=") {
		return hrefSeguro(crudo)
	}
	l.sincronizarOcultas()
	destino, ok := l.motor.DestinoHyperlink(l.Hoja(), c, f)
	if !ok {
		return ""
	}
	return hrefSeguro(destino)
}

// rotuloEnlace es lo que enseña el chip: la máquina de una web (sin «www.») o la
// dirección de un correo.
func rotuloEnlace(href string) string { return htmltext.RotuloEnlace(href) }

// abrirEnlace lleva el enlace al sistema por las puertas de la suite.
func abrirEnlace(a api.Abridor, href string) error { return api.AbrirEnlace(a, href) }

// AbrirEnlace abre el enlace de la celda (c, f), si lo tiene. Lo usan Ctrl/⌘+clic,
// Alt+Intro y el chip. `AlAbrirEnlace` lo sustituye (pruebas); si no, va al sistema.
func (r *Rejilla) AbrirEnlace(c, f int) bool {
	href := r.L.Enlace(c, f)
	if href == "" {
		return false
	}
	r.abrirDestino(href)
	return true
}

func (r *Rejilla) abrirDestino(href string) {
	if r.AlAbrirEnlace != nil {
		r.AlAbrirEnlace(href)
	} else if a := fyne.CurrentApp(); a != nil {
		_ = abrirEnlace(a, href)
	}
}
