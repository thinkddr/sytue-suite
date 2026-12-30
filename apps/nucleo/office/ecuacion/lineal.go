// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lineal es la ecuación en una línea, en el formato lineal de las ecuaciones de Word («(a+b)/2», «x^2»,
// «∑_(i=1)^n a_i»): es lo que se lee donde no se pinta —un lector de pantalla, un .txt— y, pegado en
// Word, vuelve a ser una ecuación.
//
//nolint:gocyclo // una rama por clase de nodo: la ramificación ES la tabla
func (n *Nodo) Lineal() string {
	if n == nil {
		return ""
	}
	switch n.Tipo {
	case Fila:
		out := ""
		for i, h := range n.Hijos {
			t := h.Lineal()
			if i > 0 && n.Hijos[i-1].separa(h, out, t) {
				out += " "
			}
			out += t
		}
		return out
	case ID, Num, Op, Nario, Funcion, Letrero:
		return n.Texto
	case Espacio:
		if n.Ancho >= 0.3 {
			return " "
		}
		return ""
	case Fraccion:
		if n.SinRaya {
			return "(" + enGrupo(n.hijo(0)) + "¦" + enGrupo(n.hijo(1)) + ")"
		}
		return enGrupo(n.hijo(0)) + "/" + enGrupo(n.hijo(1))
	case Raiz:
		if i := n.hijo(1); !i.vacio() {
			return "√(" + i.Lineal() + "&" + n.hijo(0).Lineal() + ")"
		}
		return "√" + enGrupo(n.hijo(0))
	case Indices:
		out := n.hijo(0).Lineal()
		if h := n.hijo(2); h != nil && n.hijo(1) == nil && soloPrimas(h) {
			return out + h.Lineal() // f′
		}
		if h := n.hijo(1); h != nil {
			out += "_" + enGrupo(h)
		}
		if h := n.hijo(2); h != nil {
			out += "^" + enGrupo(h)
		}
		return out
	case Grupo:
		return n.Texto + n.hijo(0).Lineal() + n.Cierre
	case Matriz:
		return n.textoMatriz()
	case Acento:
		return n.hijo(0).Lineal() + n.Texto
	case Raya:
		return n.hijo(0).Lineal() + map[string]string{"overline": "̅", "underline": "̲", "overbrace": "⏞", "underbrace": "⏟"}[n.Texto]
	}
	return ""
}

// separa dice si entre lo escrito, que acaba en este nodo, y el siguiente va un espacio: detrás de una
// suma o de una función —salvo su argumento entre paréntesis— y donde se pegarían dos nombres («x^2 y»,
// «2 sin»).
func (n *Nodo) separa(detras *Nodo, escrito, sigue string) bool {
	if escrito == "" || sigue == "" || strings.HasPrefix(sigue, " ") {
		return false
	}
	if n.opera() {
		return n.Tipo != Funcion || detras.Tipo != Op && detras.Tipo != Grupo
	}
	ult, _ := utf8.DecodeLastRuneInString(escrito)
	pri, _ := utf8.DecodeRuneInString(sigue)
	return (n.Tipo == Indices || detras.opera()) && deNombre(ult) && deNombre(pri)
}

func deNombre(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// opera dice si un nodo es una suma o una función, con sus índices o sin ellos.
func (n *Nodo) opera() bool {
	n = n.nucleo()
	return n.Tipo == Funcion || n.Tipo == Nario
}

func (n *Nodo) textoMatriz() string {
	var b strings.Builder
	for i, c := range n.Hijos {
		switch {
		case i == 0:
		case i%n.Cols == 0:
			b.WriteByte('@')
		default:
			b.WriteByte('&')
		}
		b.WriteString(c.Lineal())
	}
	d := []rune(Datos.Entornos[n.Texto] + "  ")
	return strings.TrimSpace(string(d[0])) + "■(" + b.String() + ")" + strings.TrimSpace(string(d[1]))
}

// enGrupo pone entre paréntesis lo que no es un solo operando (un número, un nombre o un carácter):
// «x^10», pero «x^(n+1)».
func enGrupo(n *Nodo) string {
	s := n.Lineal()
	r := []rune(s)
	if len(r) <= 1 {
		return s
	}
	for _, c := range r {
		if !deNombre(c) {
			return "(" + s + ")"
		}
	}
	return s
}
