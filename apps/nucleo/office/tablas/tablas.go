// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package tablas son los estilos de tabla de Docus y de Diapos: una familia (de líneas, cuadrícula,
// media u oscura) en uno de seis colores, y qué partes de la tabla se distinguen. La tabla dice el suyo
// en `data-estilo-tabla="media-blue encabezado filas"` y cada celda lleva en su `style` el aspecto que
// le toca, que es lo que calcula este paquete. Es el espejo de `editor/estilosTabla.ts`; los vectores
// (`test/vectores/tablas.json`) comparan los dos.
package tablas

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Atributo es el de la tabla que dice su estilo.
const Atributo = "data-estilo-tabla"

// Familias y Colores, en el orden de la galería.
var (
	Familias = []string{"lineas", "rejilla", "media", "oscura"}
	Colores  = []string{"slate", "blue", "green", "amber", "red", "violet"}
)

// Las partes que se distinguen.
const (
	Encabezado = "encabezado"
	Total      = "total"
	Filas      = "filas"
	Primera    = "primera"
	Ultima     = "ultima"
	Columnas   = "columnas"
)

// Partes, en el orden de las casillas de Office.
var Partes = []string{Encabezado, Total, Filas, Primera, Ultima, Columnas}

// tonos son, de cada color, el del encabezado (que lleva letra blanca), el de las rayas y dos de fondo.
var tonos = map[string][4]string{
	"slate":  {"475569", "94A3B8", "CBD5E1", "F1F5F9"},
	"blue":   {"2563EB", "93C5FD", "BFDBFE", "EFF6FF"},
	"green":  {"15803D", "86EFAC", "BBF7D0", "F0FDF4"},
	"amber":  {"B45309", "FCD34D", "FDE68A", "FFFBEB"},
	"red":    {"DC2626", "FCA5A5", "FECACA", "FEF2F2"},
	"violet": {"7C3AED", "C4B5FD", "DDD6FE", "F5F3FF"},
}

// Estilo es el de una tabla. El valor cero es que no lleva.
type Estilo struct {
	Familia, Color string
	Partes         []string // las encendidas, en el orden de Partes
}

// ID es el de la galería: `media-blue`.
func (e Estilo) ID() string { return e.Familia + "-" + e.Color }

// Con dice si esa parte está encendida.
func (e Estilo) Con(parte string) bool { return slices.Contains(e.Partes, parte) }

// Hay dice si la tabla lleva un estilo.
func (e Estilo) Hay() bool { return e.Familia != "" }

// String es el valor del atributo.
func (e Estilo) String() string {
	if !e.Hay() {
		return ""
	}
	return strings.Join(append([]string{e.ID()}, e.Partes...), " ")
}

// PorID es el estilo con ese id y las partes de `partes`; el valor cero, si no es de la galería.
func PorID(id string, partes ...string) Estilo {
	familia, color, _ := strings.Cut(id, "-")
	if !slices.Contains(Familias, familia) || !slices.Contains(Colores, color) {
		return Estilo{}
	}
	e := Estilo{Familia: familia, Color: color}
	for _, p := range Partes {
		if slices.Contains(partes, p) {
			e.Partes = append(e.Partes, p)
		}
	}
	return e
}

// Leer es el estilo que dice el atributo de una tabla.
func Leer(v string) Estilo {
	f := strings.Fields(v)
	if len(f) == 0 {
		return Estilo{}
	}
	return PorID(f[0], f[1:]...)
}

// ConOrden es el estilo que deja la orden `tableStyle` sobre el puesto: un id conserva las partes que
// hubiera, `parte:total` enciende o apaga una y «none» lo quita. False, no es una orden.
func (e Estilo) ConOrden(orden string) (Estilo, bool) {
	if orden == "none" {
		return Estilo{}, true
	}
	if parte, ok := strings.CutPrefix(orden, "parte:"); ok {
		if !e.Hay() || !slices.Contains(Partes, parte) {
			return e, false
		}
		quedan := slices.Clone(e.Partes)
		if k := slices.Index(quedan, parte); k >= 0 {
			quedan = slices.Delete(quedan, k, k+1)
		} else {
			quedan = append(quedan, parte)
		}
		return PorID(e.ID(), quedan...), true
	}
	partes := []string{Encabezado, Filas} // las de uno recién elegido
	if e.Hay() {
		partes = e.Partes
	}
	nuevo := PorID(orden, partes...)
	return nuevo, nuevo.Hay()
}

// Sitio es dónde está una celda en la rejilla de su tabla, y cuántas filas y columnas ocupa.
type Sitio struct{ F, C, Filas, Columnas int }

// Raya es la de un lado; sin grosor no la hay.
type Raya struct {
	Px    int
	Color string // RRGGBB
}

// Aspecto es el de una celda. Los colores van como RRGGBB; vacío, el de serie.
type Aspecto struct {
	Fondo, Tinta string
	Negrita      bool
	Bordes       [4]Raya // arriba, derecha, abajo e izquierda
}

// Parte es lo que una de un estilo da a sus celdas, con sus rayas: las de fuera y las que separan sus
// filas y sus columnas. Una sin decir deja la que hubiera.
type Parte struct {
	Fondo, Tinta                                    string
	Negrita                                         bool
	Arriba, Abajo, Lados, EntreFilas, EntreColumnas Raya
}

func todas(r Raya) Parte {
	return Parte{Arriba: r, Abajo: r, Lados: r, EntreFilas: r, EntreColumnas: r}
}

// DeEstilo son las partes de un estilo. Banda es la de una fila o una columna alterna, y Extremo, la de
// la primera o la última columna.
type DeEstilo struct{ Toda, Banda, Encabezado, Total, Extremo Parte }

const blanco = "FFFFFF"

// Definicion es lo que da cada parte del estilo.
func (e Estilo) Definicion() DeEstilo {
	t := tonos[e.Color]
	fuerte, medio, claro, tenue := t[0], t[1], t[2], t[3]
	d := DeEstilo{Banda: Parte{Fondo: tenue}, Extremo: Parte{Negrita: true}}
	switch e.Familia {
	case "lineas":
		d.Toda = Parte{Arriba: Raya{1, fuerte}, Abajo: Raya{1, fuerte}}
		d.Encabezado = Parte{Negrita: true, Abajo: Raya{1, fuerte}}
		d.Total = Parte{Negrita: true, Arriba: Raya{1, fuerte}}
	case "rejilla":
		d.Toda = todas(Raya{1, medio})
		d.Encabezado = Parte{Negrita: true, Abajo: Raya{2, medio}}
		d.Total = Parte{Negrita: true, Arriba: Raya{2, medio}}
	case "media":
		d.Toda = todas(Raya{1, medio})
		d.Encabezado = todas(Raya{1, fuerte})
		d.Encabezado.Fondo, d.Encabezado.Tinta, d.Encabezado.Negrita = fuerte, blanco, true
		d.Total = Parte{Negrita: true, Arriba: Raya{2, fuerte}}
	case "oscura":
		plena := Parte{Fondo: fuerte, Tinta: blanco, Negrita: true}
		d.Toda = todas(Raya{1, blanco})
		d.Toda.Fondo, d.Banda.Fondo = tenue, claro
		d.Encabezado, d.Total, d.Extremo = plena, plena, plena
		d.Encabezado.Abajo, d.Total.Arriba = Raya{2, blanco}, Raya{2, blanco}
	}
	return d
}

// poner da una parte a la celda, sobre lo que ya hay. arriba, derecha, abajo e izquierda dicen si da a
// ese borde de la parte.
func (a *Aspecto) poner(p Parte, arriba, derecha, abajo, izquierda bool) {
	a.Fondo, a.Tinta, a.Negrita = cmp.Or(p.Fondo, a.Fondo), cmp.Or(p.Tinta, a.Tinta), a.Negrita || p.Negrita
	elegir := func(fuera bool, x, y Raya) Raya {
		if fuera {
			return x
		}
		return y
	}
	for k, r := range [4]Raya{
		elegir(arriba, p.Arriba, p.EntreFilas), elegir(derecha, p.Lados, p.EntreColumnas),
		elegir(abajo, p.Abajo, p.EntreFilas), elegir(izquierda, p.Lados, p.EntreColumnas),
	} {
		a.Bordes[k] = cmp.Or(r, a.Bordes[k])
	}
}

// Aspectos es el de cada celda de una tabla de filas × columnas con ese estilo.
func (e Estilo) Aspectos(celdas []Sitio, filas, columnas int) []Aspecto {
	d := e.Definicion()
	con := map[string]bool{}
	for _, p := range e.Partes {
		con[p] = true
	}
	alterna := func(n int, saltaUna bool) bool {
		if saltaUna {
			n--
		}
		return n%2 == 0
	}
	sueltas := make([]Aspecto, len(celdas))
	for k, s := range celdas {
		a := &sueltas[k]
		izquierda, derecha := s.C == 0, s.C+s.Columnas >= columnas
		a.poner(d.Toda, s.F == 0, derecha, s.F+s.Filas >= filas, izquierda)
		switch {
		case con[Encabezado] && s.F == 0:
			a.poner(d.Encabezado, true, derecha, true, izquierda)
		case con[Total] && s.F+s.Filas >= filas:
			a.poner(d.Total, true, derecha, true, izquierda)
		default:
			extremo := con[Primera] && izquierda || con[Ultima] && derecha
			if con[Filas] && alterna(s.F, con[Encabezado]) || con[Columnas] && !extremo && alterna(s.C, con[Primera]) {
				a.poner(d.Banda, false, derecha, false, izquierda)
			}
			if extremo {
				a.poner(d.Extremo, false, derecha, false, izquierda)
			}
		}
	}
	return conRayasComunes(sueltas, celdas, filas, columnas)
}

// conRayasComunes hace que la raya que comparten dos celdas sea una: las dos dicen la que gana, que es
// la más gruesa y, si son iguales, la de antes.
func conRayasComunes(sueltas []Aspecto, celdas []Sitio, filas, columnas int) []Aspecto {
	rejilla := map[[2]int]int{}
	for k, s := range celdas {
		for f := s.F; f < min(s.F+s.Filas, filas); f++ {
			for c := s.C; c < min(s.C+s.Columnas, columnas); c++ {
				rejilla[[2]int{f, c}] = k
			}
		}
	}
	raya := func(f, c, lado int) Raya {
		if k, ok := rejilla[[2]int{f, c}]; ok {
			return sueltas[k].Bordes[lado]
		}
		return Raya{}
	}
	gana := func(antes, despues Raya) Raya {
		if despues.Px > antes.Px {
			return despues
		}
		return antes
	}
	out := slices.Clone(sueltas)
	for k, s := range celdas {
		b := &out[k].Bordes
		if s.F > 0 {
			b[0] = gana(raya(s.F-1, s.C, 2), b[0])
		}
		if s.C+s.Columnas < columnas {
			b[1] = gana(b[1], raya(s.F, s.C+s.Columnas, 3))
		}
		if s.F+s.Filas < filas {
			b[2] = gana(b[2], raya(s.F+s.Filas, s.C, 0))
		}
		if s.C > 0 {
			b[3] = gana(raya(s.F, s.C-1, 1), b[3])
		}
	}
	return out
}

// EsFondo dice si el estilo puede dar ese fondo (RRGGBB, o vacío): otro es de quien escribe.
func (e Estilo) EsFondo(c string) bool {
	d := e.Definicion()
	return c == "" || slices.Contains([]string{d.Toda.Fondo, d.Banda.Fondo, d.Encabezado.Fondo, d.Total.Fondo, d.Extremo.Fondo}, c)
}

// EsTinta es lo mismo del color de la letra.
func (e Estilo) EsTinta(c string) bool {
	d := e.Definicion()
	return c == "" || slices.Contains([]string{d.Encabezado.Tinta, d.Total.Tinta, d.Extremo.Tinta}, c)
}

// Lados son los de los bordes, en su orden.
var Lados = [4]string{"top", "right", "bottom", "left"}

// CSS es la raya como un valor de `border-<lado>`.
func (r Raya) CSS() string {
	if r.Px == 0 {
		return "none"
	}
	return strconv.Itoa(r.Px) + "px solid #" + r.Color
}
