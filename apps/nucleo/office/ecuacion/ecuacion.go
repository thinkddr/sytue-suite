// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ecuacion son las ecuaciones de los documentos. Una ecuación ES su texto en LaTeX corriente,
// que es lo que guarda el documento; de él sale el árbol (Leer) y, del árbol, todo lo demás: lo que
// pinta la app nativa (Maquetar), lo que pinta el navegador y va a los ficheros de ODF (MathML), lo que
// va a los de Word (OMML) y cómo se lee en una línea (Lineal).
//
// El gemelo de la web es packages/office/src/editor/ecuaciones.ts, con la misma tabla
// (ecuaciones.json) y los mismos vectores (test/vectores/docus-ecuaciones.json).
package ecuacion

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Tipo es la clase de un nodo.
type Tipo uint8

const (
	Fila     Tipo = iota // Hijos, uno tras otro
	ID                   // una letra o un símbolo; con Recta, un nombre sin inclinar
	Num                  // un número
	Op                   // un operador, una relación, un paréntesis suelto
	Letrero              // texto corriente: \text{…}
	Espacio              // Ancho, en em
	Funcion              // sin, lim…
	Nario                // ∑, ∫…
	Fraccion             // [numerador, denominador]; con SinRaya, un coeficiente binomial
	Raiz                 // [radicando, índice]
	Indices              // [base, abajo, arriba]: uno de los dos puede faltar
	Grupo                // [contenido] entre Texto y Cierre, que crecen con él
	Matriz               // Hijos son sus celdas por filas de Cols; Texto, su entorno
	Acento               // [base] con el acento Texto, un carácter combinable
	Raya                 // [base] con Texto «overline», «underline», «overbrace» o «underbrace»
)

// Nodo es una pieza de una ecuación.
type Nodo struct {
	Tipo    Tipo
	Texto   string
	Cierre  string
	Hijos   []*Nodo // un hijo que falta es nil
	Cols    int
	Ancho   float64
	Recta   bool
	SinRaya bool
}

// Hueco es lo que marca en una plantilla el sitio por rellenar.
const Hueco = "□"

//go:embed ecuaciones.json
var tablaJSON []byte

// Tabla son los símbolos, las funciones y las plantillas, con su orden de lucirse.
type Tabla struct {
	Griego        [][2]string       `json:"griego"`
	Operadores    [][2]string       `json:"operadores"`
	Relaciones    [][2]string       `json:"relaciones"`
	Flechas       [][2]string       `json:"flechas"`
	Simbolos      [][2]string       `json:"simbolos"`
	Narios        [][2]string       `json:"narios"`
	Alias         map[string]string `json:"alias"`
	Funciones     []string          `json:"funciones"`
	Limites       []string          `json:"limites"`
	Acentos       [][2]string       `json:"acentos"`
	Cierres       map[string]string `json:"cierres"`
	Delimitadores map[string]string `json:"delimitadores"`
	Entornos      map[string]string `json:"entornos"`
	Plantillas    [][2]string       `json:"plantillas"`
}

// Datos es la tabla compartida con la web.
var Datos = func() Tabla {
	var t Tabla
	if err := json.Unmarshal(tablaJSON, &t); err != nil {
		panic(err) // va embebida: es un error de programación
	}
	return t
}()

// simbolo es lo que es una orden de un carácter.
type simbolo struct {
	texto string
	tipo  Tipo
}

var (
	ordenes  = map[string]simbolo{} // «alpha» → α
	nombres  = map[string]string{}  // α → «alpha»
	deQueEs  = map[string]Tipo{}    // α → ID
	binarios = map[string]bool{"+": true, "-": true, "∗": true}
	relacion = map[string]bool{"=": true, "<": true, ">": true, ":": true}
)

func init() {
	for _, g := range []struct {
		lista [][2]string
		tipo  Tipo
		clase map[string]bool
	}{
		{Datos.Griego, ID, nil},
		{Datos.Operadores, Op, binarios},
		{Datos.Relaciones, Op, relacion},
		{Datos.Flechas, Op, relacion},
		{Datos.Simbolos, ID, nil},
		{Datos.Narios, Nario, nil},
	} {
		for _, s := range g.lista {
			ordenes[s[0]], nombres[s[1]], deQueEs[s[1]] = simbolo{s[1], g.tipo}, s[0], g.tipo
			if g.clase != nil {
				g.clase[s[1]] = true
			}
		}
	}
	for a, de := range Datos.Alias {
		ordenes[a] = ordenes[de]
	}
}

func fila(hs ...*Nodo) *Nodo { return &Nodo{Tipo: Fila, Hijos: hs} }

// recoger es la fila de unos nodos, o el nodo si es uno: las filas de dentro se deshacen.
func recoger(hs []*Nodo) *Nodo {
	out := make([]*Nodo, 0, len(hs))
	for _, h := range hs {
		switch {
		case h == nil:
		case h.Tipo == Fila:
			out = append(out, h.Hijos...)
		default:
			out = append(out, h)
		}
	}
	if len(out) == 1 {
		return out[0]
	}
	return fila(out...)
}

// vacio dice si de un nodo no se ve nada.
func (n *Nodo) vacio() bool { return n == nil || n.Tipo == Fila && len(n.Hijos) == 0 }

// hijo es el hijo i, o nil.
func (n *Nodo) hijo(i int) *Nodo {
	if i < len(n.Hijos) {
		return n.Hijos[i]
	}
	return nil
}

// suelto es el nodo de un carácter escrito tal cual, o nil si es un blanco.
func suelto(r rune) *Nodo {
	switch r {
	case '−':
		r = '-'
	case '*':
		r = '∗'
	case '⋅', '·':
		r = '⋅'
	}
	s := string(r)
	if t, ok := deQueEs[s]; ok {
		return &Nodo{Tipo: t, Texto: s}
	}
	switch {
	case unicode.IsSpace(r):
		return nil
	case unicode.IsDigit(r):
		return &Nodo{Tipo: Num, Texto: s}
	case unicode.IsLetter(r) || s == Hueco:
		return &Nodo{Tipo: ID, Texto: s}
	}
	return &Nodo{Tipo: Op, Texto: s}
}

// limites dice si los índices de un nodo van encima y debajo cuando la ecuación va aparte: los de una
// suma o un límite sí; los de una integral, al lado.
func (n *Nodo) limites() bool {
	switch n.Tipo {
	case Nario:
		return !strings.ContainsAny(n.Texto, "∫∬∭∮")
	case Funcion:
		return slices.Contains(Datos.Limites, n.Texto)
	case Raya:
		return strings.HasSuffix(n.Texto, "brace")
	default:
		return false
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// inicial es el primer carácter de un texto.
func inicial(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}
