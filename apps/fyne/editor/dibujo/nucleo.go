// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package dibujo es lo que comparten una caja de Diapos y una figura de una hoja de Calcus, que
// en la web salen de los mismos componentes: el dibujo de una forma, la imagen recortada, y el
// giro, el volteo, la sombra y la opacidad con que se pinta.
package dibujo

import "git.sytue.eu/sytue/one/apps/nucleo/office/figuras"

// El dibujo de una forma y su trazo están en el núcleo (`office/figuras`), que es de donde los
// toma también la exportación a PDF.

// Colores de contenido por defecto de una forma.
const (
	RellenoForma = figuras.RellenoForma
	TrazoForma   = figuras.TrazoForma
)

// Forma es lo que hace falta para dibujar una: su figura, sus colores y su trazo.
type Forma = figuras.Forma

// GrosorDeSerie, GrosorDe, RayasDe, Finito, Redondo, R2 y R3 son los de `office/figuras`.
func GrosorDeSerie(forma string) float64         { return figuras.GrosorDeSerie(forma) }
func GrosorDe(v *float64, serie float64) float64 { return figuras.GrosorDe(v, serie) }
func RayasDe(raya string, grosor float64) string { return figuras.RayasDe(raya, grosor) }
func Finito(p *float64) (float64, bool)          { return figuras.Finito(p) }
func Redondo(v float64) float64                  { return figuras.Redondo(v) }
func R2(v float64) float64                       { return figuras.R2(v) }
func R3(v float64) float64                       { return figuras.R3(v) }
