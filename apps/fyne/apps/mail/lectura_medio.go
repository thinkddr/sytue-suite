// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// # Las `@media` de un correo
//
// Un boletín adaptable trae su maqueta de teléfono en `@media (max-width: 600px)`, y algunos
// la suya de noche en `(prefers-color-scheme: dark)`. En la web las contesta el navegador con
// el ancho del marco; aquí, el lector con el de su tarjeta.

// medioLectura es dónde se lee: el ancho del cuerpo en px y si es de noche. El cero no contesta
// a ninguna condición: es el de imprimir y citar.
type medioLectura struct {
	ancho  float32
	oscuro bool
}

var (
	reMedia     = expresion.Perezosa(`(?i)@media\b([^{;]*)\{|<style\b[^>]*\bmedia\s*=\s*["']([^"']*)["']`)
	reCondicion = expresion.Perezosa(`^\(\s*(min|max)-(?:device-)?width\s*:\s*([0-9.]+)(px|em|rem)\s*\)$`)
	reNoche     = expresion.Perezosa(`^\(\s*prefers-color-scheme\s*:\s*(dark|light)\s*\)$`)
	reQueNoche  = expresion.Perezosa(`(?i)prefers-color-scheme\s*:\s*dark`)
)

// casa dice si se cumple una lista de consultas. La que no se entiende no casa, como en el
// navegador.
func (m medioLectura) casa(consulta string) bool {
	return slices.ContainsFunc(strings.Split(strings.ToLower(consulta), ","), m.casaUna)
}

func (m medioLectura) casaUna(consulta string) bool {
	for i, parte := range strings.Split(consulta, " and ") {
		parte = strings.TrimSpace(parte)
		if i == 0 && !strings.HasPrefix(parte, "(") {
			if t := strings.TrimSpace(strings.TrimPrefix(parte, "only ")); t != "screen" && t != "all" {
				return false
			}
			continue
		}
		if !m.cumple(parte) {
			return false
		}
	}
	return true
}

func (m medioLectura) cumple(condicion string) bool {
	if m.ancho <= 0 {
		return false
	}
	if c := reNoche.FindStringSubmatch(condicion); c != nil {
		return m.oscuro == (c[1] == "dark")
	}
	c := reCondicion.FindStringSubmatch(condicion)
	if c == nil {
		return false
	}
	v, err := strconv.ParseFloat(c[2], 32)
	if err != nil {
		return false
	}
	if c[3] != "px" {
		v *= 16
	}
	if c[1] == "min" {
		return m.ancho >= float32(v)
	}
	return m.ancho <= float32(v)
}

// mediosDe son las consultas con condición que trae un correo, sin repetir.
func mediosDe(original string) []string {
	var out []string
	for _, c := range reMedia.FindAllStringSubmatch(original, 200) {
		if q := c[1] + c[2]; strings.Contains(q, "(") && !slices.Contains(out, q) {
			out = append(out, q)
		}
	}
	return out
}

// respuestas dice cuáles casan: mientras no cambien, el correo se lee igual y no hay que volver
// a sanearlo al estirar la ventana.
func (m medioLectura) respuestas(consultas []string) string {
	var b strings.Builder
	for _, q := range consultas {
		if m.casa(q) {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	return b.String()
}
