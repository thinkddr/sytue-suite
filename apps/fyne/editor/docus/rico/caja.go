// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// El BORDE y el SOMBREADO de un párrafo (`paragraphBorder` y `paragraphShading` de
// canvas/ordenes.ts): `border`, `background-color` y `padding` en el `style` del propio
// bloque. Es CSS corriente: una app sin actualizar los conserva sin pintarlos.

// Borde es una raya: su grosor en px (0, ninguna) y su color. Una de puntos, de trazos o
// doble se pinta continua, con su grosor.
type Borde struct {
	Grosor float32
	Color  color.NRGBA
}

// Caja es la de un párrafo. Los lados van como en CSS: arriba, derecha, abajo, izquierda.
type Caja struct {
	Bordes  [4]Borde
	Relleno [4]float32
	Fondo   color.NRGBA // A == 0, ninguno
}

// Hueco es lo que la caja separa el texto de su borde de fuera, por ese lado.
func (c Caja) Hueco(lado int) float32 { return c.Bordes[lado].Grosor + c.Relleno[lado] }

// llevaCaja son los bloques de texto, los que la web enmarca. Una celda tiene la suya.
var llevaCaja = map[atom.Atom]bool{
	atom.P: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Blockquote: true, atom.Li: true,
}

// LadosDeCaja son los nombres de los cuatro lados, en el orden de CSS.
var LadosDeCaja = [4]string{"top", "right", "bottom", "left"}

var reDeCaja = expresion.Perezosa(`^(?:padding(?:-(?:top|right|bottom|left))?|border(?:-(?:top|right|bottom|left))?(?:-(?:width|style|color))?|border-image)$`)

// deCaja dice si una propiedad es del borde o del relleno.
func deCaja(prop string) bool { return reDeCaja.MatchString(prop) }

// leer aplica las declaraciones de borde y relleno de un `style` y devuelve las que no
// entiende. Un navegador reescribe a su manera lo que se le pone (`border-width: 1px;
// border-style: solid;…`), así que se leen las tres formas.
//
//nolint:gocyclo // una rama por forma de escribirlo: la ramificación ES la tabla
func (c *Caja) leer(css string, tamano float32) []string {
	var sin []string
	var grosor [4]float32
	var tinta [4]color.NRGBA
	raya := [4]bool{}
	for i := range grosor {
		grosor[i], tinta[i] = 3, Tinta // `medium` y `currentColor`: lo que vale un borde sin decirlo
	}
	para := func(prop, que string) []int { // los lados de `border-top-style`, o los cuatro
		for i, l := range LadosDeCaja {
			if prop == que+"-"+l || strings.HasPrefix(prop, que+"-"+l+"-") {
				return []int{i}
			}
		}
		return []int{0, 1, 2, 3}
	}
	for _, d := range declaraciones(css) {
		prop, valor := strings.ToLower(d[0]), strings.ToLower(d[1])
		if !deCaja(prop) {
			continue
		}
		bien := true
		switch lados := para(prop, "border"); {
		case strings.HasPrefix(prop, "padding"):
			bien = lista4(valor, para(prop, "padding"), func(i int, v string) bool {
				n, ok := largoCSS(v, tamano)
				c.Relleno[i] = max(n, 0)
				return ok && n >= 0
			})
		case prop == "border-image":
			bien = valor == "initial" || valor == "none"
		case strings.HasSuffix(prop, "-width"):
			bien = lista4(valor, lados, func(i int, v string) bool { return ponerGrosor(&grosor[i], v) })
		case strings.HasSuffix(prop, "-style"):
			bien = lista4(valor, lados, func(i int, v string) bool { return ponerRaya(&raya[i], v) })
		case strings.HasSuffix(prop, "-color"):
			bien = lista4(valor, lados, func(i int, v string) bool { return ponerTinta(&tinta[i], v) })
		default: // `border` y `border-<lado>`: grosor, trazo y color, en cualquier orden
			for _, i := range lados {
				raya[i] = false
				for _, v := range palabrasCSS(valor) {
					bien = bien && (ponerGrosor(&grosor[i], v) || ponerRaya(&raya[i], v) || ponerTinta(&tinta[i], v))
				}
			}
		}
		if !bien {
			sin = append(sin, prop)
		}
	}
	for i := range c.Bordes {
		if raya[i] && grosor[i] > 0 {
			c.Bordes[i] = Borde{grosor[i], tinta[i]}
		}
	}
	return sin
}

// lista4 reparte uno, dos, tres o cuatro valores entre los lados, como en CSS.
func lista4(valor string, lados []int, poner func(int, string) bool) bool {
	vs := palabrasCSS(valor)
	if len(vs) == 0 || len(vs) > len(lados) {
		return false
	}
	bien := true
	for k, i := range lados {
		bien = poner(i, vs[[4][4]int{{}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(vs)-1][k]]) && bien
	}
	return bien
}

// palabrasCSS parte por espacios sin romper un `rgb(1, 2, 3)`.
func palabrasCSS(valor string) []string {
	var out []string
	dentro, ini := 0, -1
	for i, r := range valor + " " {
		switch r {
		case '(':
			dentro++
		case ')':
			dentro--
		}
		switch {
		case r == ' ' && dentro <= 0:
			if ini >= 0 {
				out = append(out, valor[ini:i])
			}
			ini = -1
		case ini < 0:
			ini = i
		}
	}
	return out
}

func ponerGrosor(g *float32, v string) bool {
	n, ok := largoCSS(v, 0)
	if con, hay := map[string]float32{"thin": 1, "medium": 3, "thick": 5}[v]; hay {
		n, ok = con, true
	}
	if !ok || n < 0 || n > 100 {
		return false
	}
	*g = n
	return true
}

func ponerRaya(r *bool, v string) bool {
	switch v {
	case "solid", "dashed", "dotted", "double":
		*r = true
	case "none", "hidden", "initial":
		*r = false
	default:
		return false
	}
	return true
}

func ponerTinta(t *color.NRGBA, v string) bool {
	c, ok := colorCSS(v)
	if ok {
		*t = c
	}
	return ok
}

// ---- las órdenes ----

const bordeDeParrafo = "1px solid rgb(71, 85, 105)" // `BORDE` de ordenes.ts, como lo escribe el navegador

// AlternarBorde es `bordeDeParrafo` sobre los bloques dados: un lado se alterna —si no lo
// llevan todos, se pone a todos—, «box» pone los cuatro y «none» los quita. Dice si había
// algún bloque que enmarcar.
func AlternarBorde(es []*Edicion, valor string) bool {
	es = slices.DeleteFunc(slices.Clone(es), func(e *Edicion) bool { return !e.enmarcable() })
	lado := slices.Index(LadosDeCaja[:], valor)
	if len(es) == 0 || lado < 0 && valor != "box" && valor != "none" {
		return false
	}
	lleva := func(e *Edicion) bool { return aplicar(estiloBase, e.cont).Caja.Bordes[lado].Grosor > 0 }
	poner := valor == "box"
	if lado >= 0 {
		poner = slices.ContainsFunc(es, func(e *Edicion) bool { return !lleva(e) })
	}
	for _, e := range es {
		e.ponerBordes(lado, poner)
	}
	return true
}

// enmarcable dice si el bloque es de los que llevan caja, entero.
func (e *Edicion) enmarcable() bool {
	return e.cubre() && llevaCaja[e.cont.DataAtom] && !e.EnRegion() && !esEntradaBib(e.cont)
}

// ponerBordes reescribe los bordes del bloque: el lado dado (o los cuatro, con -1) puesto o
// quitado, y los demás como estaban. Con los cuatro iguales va el `border` entero.
func (e *Edicion) ponerBordes(lado int, poner bool) {
	bordes := aplicar(estiloBase, e.cont).Caja.Bordes
	var css [4]string
	for i, b := range bordes {
		if b.Grosor > 0 {
			css[i] = fnum(float64(b.Grosor)) + "px solid " + rgbDe(b.Color)
		}
		if lado < 0 || lado == i {
			css[i] = map[bool]string{true: bordeDeParrafo}[poner]
		}
	}
	quitarDeclaraciones(e.cont, func(p string) bool { return deCaja(p) && strings.HasPrefix(p, "border") })
	if css[0] != "" && css[0] == css[1] && css[1] == css[2] && css[2] == css[3] {
		ponerDeclaracion(e.cont, "border", css[0])
	} else {
		for i, v := range css {
			ponerDeclaracion(e.cont, "border-"+LadosDeCaja[i], v)
		}
	}
	e.aire()
}

// Sombrear es `sombreado`: el fondo del bloque, o ninguno con "" o «transparent».
func (e *Edicion) Sombrear(valor string) bool {
	if !e.enmarcable() {
		return false
	}
	if c, ok := colorCSS(valor); ok && c.A > 0 {
		valor = rgbDe(c)
	} else {
		valor = ""
	}
	ponerDeclaracion(e.cont, "background-color", valor)
	e.aire()
	return true
}

// aire pone el relleno que separa el texto del borde o del fondo; sin ninguno, ninguno.
func (e *Edicion) aire() {
	c := aplicar(estiloBase, e.cont).Caja
	v := ""
	switch {
	case c.Fondo.A > 0 || c.Bordes[1].Grosor > 0 || c.Bordes[3].Grosor > 0:
		v = "4px 8px"
	case c.Bordes[0].Grosor > 0 || c.Bordes[2].Grosor > 0:
		v = "4px 0px"
	}
	quitarDeclaraciones(e.cont, func(p string) bool { return strings.HasPrefix(p, "padding-") })
	ponerDeclaracion(e.cont, "padding", v)
}

// rgbDe escribe un color opaco como lo serializa el navegador.
func rgbDe(c color.NRGBA) string { return fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B) }

// quitarDeclaraciones quita del `style` de n las propiedades que cumplen `es`.
func quitarDeclaraciones(n *html.Node, es func(prop string) bool) {
	for _, d := range declaraciones(atributo(n, "style")) {
		if es(strings.ToLower(d[0])) {
			ponerDeclaracion(n, d[0], "")
		}
	}
}
