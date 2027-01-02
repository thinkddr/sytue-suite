// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
)

// # El estilo de los objetos
//
// Es `slides/estilo.ts` de la web: grosor y tipo de trazo, opacidad, sombra, volteo,
// márgenes y alineación del texto, recorte de una imagen, imagen de fondo, enlace web y
// duraciones. Todo es opcional, lo que no se entiende se ignora al pintar —nunca al leer:
// el documento se conserva— y las dos cumplen los mismos vectores
// (`test/vectores/diapos-funciones.json`, que recorre funciones_test.go).

func puntero[T any](v T) *T { return &v }

func cierto(p *bool) bool { return p != nil && *p }

// siCierto es el booleano tal como lo escribe la web: `true`, o sin campo.
func siCierto(v bool) *bool {
	if !v {
		return nil
	}
	return &v
}

// ---- trazo ----

// ---- recorte ----

// RecorteDe es el recorte saneado de la caja, o nil si no quita nada.
func RecorteDe(c Caja) *dibujo.Recorte { return c.Recorte.Limpio() }

// recortarCaja es la caja después de recortar (dibujo.Recortar): aquí mide en % del escenario,
// que tiene sw×sh px.
func recortarCaja(c Caja, nw, nh float64, recorte dibujo.Recorte, sw, sh float64) Caja {
	r, queda := dibujo.Recortar(dibujo.Rect{X: c.X / 100 * sw, Y: c.Y / 100 * sh, W: c.W / 100 * sw, H: c.H / 100 * sh},
		aspectoDe(c, 1), c.Recorte, nw, nh, recorte)
	c.X, c.Y, c.W, c.H = r3(r.X/sw*100), r3(r.Y/sh*100), r3(r.W/sw*100), r3(r.H/sh*100)
	c.Recorte = queda
	return c
}

// ---- volteo ----

// seVoltea dice si la caja se puede voltear: solo las imágenes y las formas, porque un texto
// del revés no se lee.
func seVoltea(c Caja) bool { return c.Tipo == "image" || c.Tipo == "shape" }

// VolteoDe es el volteo que se pinta, en horizontal y en vertical.
func VolteoDe(c Caja) (h, v bool) {
	if !seVoltea(c) {
		return false, false
	}
	return cierto(c.VolteoH), cierto(c.VolteoV)
}

// voltearCajas voltea las cajas `ids`, cada una sobre su centro.
func voltearCajas(cs []Caja, ids []string, vertical bool) []Caja {
	sel := conjunto(ids)
	fuera := slices.Clone(cs)
	for i := range fuera {
		c := &fuera[i]
		if !sel[c.ID] || !seVoltea(*c) {
			continue
		}
		p := &c.VolteoH
		if vertical {
			p = &c.VolteoV
		}
		*p = siCierto(!cierto(*p))
	}
	return fuera
}

// ---- opacidad y sombra ----

// OpacidadDe es la opacidad con la que se pinta la caja, de 0 a 1.
func OpacidadDe(c Caja) float64 {
	n, ok := dibujo.Finito(c.Opacidad)
	if !ok {
		return 1
	}
	return acotar(n, 0, 1)
}

// ---- texto de la caja ----

const margenMax = 120

// Margenes son los del menú; el primero de la web es el de serie (sin campo).
var Margenes = []float64{0, 8, 16, 24, 40}

// MargenDe es el margen propio del texto de la caja, si lo lleva.
func MargenDe(c Caja) (float64, bool) {
	n, ok := dibujo.Finito(c.Margen)
	if !ok {
		return 0, false
	}
	return acotar(n, 0, margenMax), true
}

// verticalDe es la alineación vertical guardada: "middle", "bottom" o "" (arriba).
func verticalDe(v string) string {
	if v == "middle" || v == "bottom" {
		return v
	}
	return ""
}

// ---- recorte ----

// ---- imagen de fondo ----

// reImagenIncrustada es una imagen que se puede pintar de fondo: solo mapa de bits y en
// base64, así que no hay nada que descargar.
var reImagenIncrustada = expresion.Perezosa(`^data:image/(?:png|jpeg|webp|gif);base64,[A-Za-z0-9+/]+={0,2}$`)

// FondoImagen es la imagen de fondo de la diapositiva, si es una que se pueda pintar.
func FondoImagen(d Diapo) string {
	if !reImagenIncrustada.MatchString(d.ImagenFondo) {
		return ""
	}
	return d.ImagenFondo
}

// ---- enlace web ----

// EnlaceDe es el enlace de la caja que se puede abrir, o "": solo http, https y mailto.
func EnlaceDe(c Caja) string { return htmltext.EnlaceWeb(c.Enlace) }

// ---- tiempos ----

const (
	durMin        = 100
	durMax        = 20_000
	transicionMax = 5000
	avanceMax     = 3600
)

// milis es un tiempo opcional en ms, acotado y entero; false si no lo lleva o no vale.
func milis(p *float64, lo, hi float64) (int, bool) {
	n, ok := dibujo.Finito(p)
	if !ok || n <= 0 {
		return 0, false
	}
	return int(dibujo.Redondo(acotar(n, lo, hi))), true
}

// DuracionDe es la duración propia de una animación en ms; false si lleva la de su efecto.
func DuracionDe(a Anim) (int, bool) { return milis(a.Dur, durMin, durMax) }

// RetardoDe es lo que espera la animación antes de empezar, en ms (0 si no lleva).
func RetardoDe(a Anim) int {
	n, _ := milis(a.Retardo, 1, durMax)
	return n
}

// TransicionMSDe es la duración propia de la transición en ms.
func TransicionMSDe(d Diapo) (int, bool) { return milis(d.TransicionMS, durMin, transicionMax) }

// AvanceDe son los segundos ensayados de la diapositiva, con una décima.
func AvanceDe(d Diapo) (float64, bool) {
	n, ok := dibujo.Finito(d.Avance)
	if !ok || n <= 0 {
		return 0, false
	}
	return dibujo.Redondo(acotar(n, 0.1, avanceMax)*10) / 10, true
}

// ---- igualar tamaño y copiar formato ----

// igualarTamano iguala el ancho ("w"), el alto ("h") o los dos ("wh") de las cajas `ids` a
// los de `ref`, la primera que se eligió. Cada una conserva su esquina.
func igualarTamano(cs []Caja, ids []string, ref, que string) []Caja {
	j := slices.IndexFunc(cs, func(c Caja) bool { return c.ID == ref })
	if j < 0 {
		return cs
	}
	r, sel := cs[j], conjunto(ids)
	fuera := slices.Clone(cs)
	for i := range fuera {
		c := &fuera[i]
		if !sel[c.ID] || c.ID == ref {
			continue
		}
		if que != "h" {
			c.W = r.W
		}
		if que != "w" {
			c.H = r.H
		}
	}
	return fuera
}

// claseDe es la clase de una caja: "text" si no la dice.
func claseDe(c Caja) string {
	if c.Tipo == "" {
		return "text"
	}
	return c.Tipo
}

// ponerAspecto es `pegarFormato`: el aspecto de `de` puesto en `c`. Entre clases distintas
// solo pasa lo que las dos tienen: opacidad y sombra, y los efectos entre una imagen y una forma. Nunca el contenido, el sitio ni el
// enlace.
func ponerAspecto(c, de Caja) Caja {
	misma := claseDe(c) == claseDe(de)
	if misma && c.Tipo == "shape" {
		c.Relleno, c.Trazo, c.Grosor, c.Raya = de.Relleno, de.Trazo, de.Grosor, de.Raya
	}
	if misma && claseDe(c) == "text" {
		c.Vertical, c.Margen = de.Vertical, de.Margen
	}
	if misma && c.Tipo == "image" {
		c.Tono = de.Tono
	}
	if seVoltea(c) && seVoltea(de) {
		c.Resplandor, c.Suave, c.Reflejo = de.Resplandor, de.Suave, de.Reflejo
		c.Interior, c.Bisel = de.Interior, de.Bisel
	}
	c.Opacidad, c.Sombra = de.Opacidad, de.Sombra
	return c
}
