// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/editor/figuras"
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

// finito es el número de un campo opcional, si lo lleva y es un número de verdad.
func finito(p *float64) (float64, bool) {
	if p == nil || math.IsNaN(*p) || math.IsInf(*p, 0) {
		return 0, false
	}
	return *p, true
}

func cierto(p *bool) bool { return p != nil && *p }

// siCierto es el booleano tal como lo escribe la web: `true`, o sin campo.
func siCierto(v bool) *bool {
	if !v {
		return nil
	}
	return &v
}

// redondoJS es `Math.round`: la mitad, hacia arriba también con negativos.
func redondoJS(v float64) float64 { return math.Floor(v + 0.5) }

// r2 redondea a centésimas, como `r2` y `cpx`.
func r2(v float64) float64 { return redondoJS(v*100) / 100 }

// ---- trazo ----

const (
	grosorMin = 0.5
	grosorMax = 24
)

// Grosores son los que ofrece el menú, en px del escenario (1 px = 1 pt del .pptx).
var Grosores = []float64{1, 2, 3, 4, 6, 8, 12}

// rayas son los tipos de trazo en múltiplos del grosor: raya, hueco… Los de OOXML.
var rayas = map[string][]float64{"dash": {4, 3}, "dot": {1, 3}, "dashDot": {4, 3, 1, 3}}

// Trazos son los tipos de trazo, en el orden del menú (el continuo va aparte: sin campo).
var Trazos = []string{"dash", "dot", "dashDot"}

// grosorDeSerie es el de una forma sin grosor propio: 3 en la línea y la flecha, 2 en lo demás.
func grosorDeSerie(forma string) float64 {
	if forma == "line" || forma == "arrow" {
		return 3
	}
	return 2
}

// GrosorDe es el grosor que se pinta: el propio, acotado, o el de serie.
func GrosorDe(v *float64, serie float64) float64 {
	n, ok := finito(v)
	if !ok || n <= 0 {
		return serie
	}
	return acotar(n, grosorMin, grosorMax)
}

// RayasDe es el `stroke-dasharray` de ese trazo con ese grosor; "" si es continuo.
func RayasDe(raya string, grosor float64) string {
	d := rayas[raya]
	partes := make([]string, len(d))
	for i, n := range d {
		partes[i] = figuras.N2(n * grosor)
	}
	return strings.Join(partes, " ")
}

// margenDeTrazo es lo que hay que meter hacia dentro el dibujo de una forma para que un
// borde más grueso que el de serie no se salga de la caja.
func margenDeTrazo(grosor float64) float64 { return max(0, grosor/2-1) }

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
	n, ok := finito(c.Opacidad)
	if !ok {
		return 1
	}
	return acotar(n, 0, 1)
}

// La sombra: hacia abajo, difuminada, de la tinta al 35 %. Es una sola en toda la suite (px
// del escenario); el .pptx lleva la misma.
const (
	sombraDY         = 4
	sombraDifuminado = 8
	sombraAlfa       = 0x59
)

// ---- texto de la caja ----

const margenMax = 120

// Margenes son los del menú; el primero de la web es el de serie (sin campo).
var Margenes = []float64{0, 8, 16, 24, 40}

// MargenDe es el margen propio del texto de la caja, si lo lleva.
func MargenDe(c Caja) (float64, bool) {
	n, ok := finito(c.Margen)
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

// sanearRecorte es `clampCrop`: cada lado entre 0 y 0,9, y entre los dos de un eje no más
// de 0,9.
func sanearRecorte(r RecorteImagen) RecorteImagen {
	lado := func(v float64) float64 {
		if math.IsNaN(v) {
			return 0
		}
		return acotar(v, 0, 0.9)
	}
	eje := func(a, z float64) (float64, float64) {
		if s := a + z; s > 0.9 {
			return a * 0.9 / s, z * 0.9 / s
		}
		return a, z
	}
	t, b := eje(lado(r.T), lado(r.B))
	l, d := eje(lado(r.L), lado(r.R))
	return RecorteImagen{T: r3(t), R: r3(d), B: r3(b), L: r3(l)}
}

// RecorteDe es el recorte saneado de la caja, o nil si no quita nada.
func RecorteDe(c Caja) *RecorteImagen {
	if c.Recorte == nil {
		return nil
	}
	r := sanearRecorte(*c.Recorte)
	if r == (RecorteImagen{}) {
		return nil
	}
	return &r
}

// Rect es un rectángulo en px del escenario.
type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// Encuadre es dónde se pinta una imagen de nw×nh px dentro de una caja de w×h: `ventana` es
// lo que se ve (el trozo recortado, entero y centrado, como `object-fit: contain`) e `imagen`
// la imagen completa respecto a la ventana, que la recorta.
func Encuadre(nw, nh, w, h float64, r *RecorteImagen) (ventana, imagen Rect) {
	var c RecorteImagen
	if r != nil {
		c = *r
	}
	nw, nh = max(1, nw), max(1, nh)
	vw, vh := nw*(1-c.L-c.R), nh*(1-c.T-c.B)
	k := min(w/vw, h/vh)
	return Rect{X: r2((w - vw*k) / 2), Y: r2((h - vh*k) / 2), W: r2(vw * k), H: r2(vh * k)},
		Rect{X: r2(-c.L * nw * k), Y: r2(-c.T * nh * k), W: r2(nw * k), H: r2(nh * k)}
}

// recortarCaja es la caja después de recortar: la imagen no cambia de escala ni de sitio en
// la diapositiva, y la caja se ciñe a lo que queda, como en PowerPoint. sw y sh son los px
// del escenario.
func recortarCaja(c Caja, nw, nh float64, recorte RecorteImagen, sw, sh float64) Caja {
	cw, ch := c.W/100*sw, c.H/100*sh
	antes := RecorteDe(c)
	ventana, imagen := Encuadre(nw, nh, cw, ch, antes)
	r := sanearRecorte(recorte)
	if antes == nil {
		antes = &RecorteImagen{}
	}
	// Con la caja volteada, lo que se quita por la izquierda del original sale por la derecha.
	izq, izq0 := r.L, antes.L
	if cierto(c.VolteoH) {
		izq, izq0 = r.R, antes.R
	}
	arr, arr0 := r.T, antes.T
	if cierto(c.VolteoV) {
		arr, arr0 = r.B, antes.B
	}
	w, h := imagen.W*(1-r.L-r.R), imagen.H*(1-r.T-r.B)
	// Lo que se mueve el centro va en los ejes de la caja: si está girada, se gira con ella.
	dx := ventana.X + (izq-izq0)*imagen.W + w/2 - cw/2
	dy := ventana.Y + (arr-arr0)*imagen.H + h/2 - ch/2
	giro := c.Giro
	if math.IsNaN(giro) || math.IsInf(giro, 0) {
		giro = 0
	}
	sen, cos := math.Sincos(giro * math.Pi / 180)
	cx := c.X/100*sw + cw/2 + dx*cos - dy*sen
	cy := c.Y/100*sh + ch/2 + dx*sen + dy*cos
	c.X, c.Y = r3((cx-w/2)/sw*100), r3((cy-h/2)/sh*100)
	c.W, c.H = r3(w/sw*100), r3(h/sh*100)
	c.Recorte = RecorteDe(Caja{Recorte: &r})
	return c
}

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
	n, ok := finito(p)
	if !ok || n <= 0 {
		return 0, false
	}
	return int(redondoJS(acotar(n, lo, hi))), true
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
	n, ok := finito(d.Avance)
	if !ok || n <= 0 {
		return 0, false
	}
	return redondoJS(acotar(n, 0.1, avanceMax)*10) / 10, true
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
// solo pasa lo que las dos tienen: opacidad y sombra. Nunca el contenido, el sitio ni el
// enlace.
func ponerAspecto(c, de Caja) Caja {
	misma := claseDe(c) == claseDe(de)
	if misma && c.Tipo == "shape" {
		c.Relleno, c.Trazo, c.Grosor, c.Raya = de.Relleno, de.Trazo, de.Grosor, de.Raya
	}
	if misma && claseDe(c) == "text" {
		c.Vertical, c.Margen = de.Vertical, de.Margen
	}
	c.Opacidad, c.Sombra = de.Opacidad, de.Sombra
	return c
}
