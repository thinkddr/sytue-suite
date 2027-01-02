// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package efectos son los del texto decorativo: el contorno, la sombra y el resplandor de una letra.
// En el documento son CSS (`-webkit-text-stroke` y `text-shadow`), y un resplandor es una sombra que no
// se aparta de su letra. Es el espejo de `editor/efectos.ts`.
package efectos

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Las propiedades de CSS en las que van, además del color.
const (
	PropContorno = "-webkit-text-stroke"
	PropSombra   = "text-shadow"
)

// Contorno es el trazo de una letra, montado sobre su borde. Sin grosor no lo hay.
type Contorno struct {
	Px    float64
	Color string // RRGGBB; vacío, el de la letra
}

// Sombra es la de una letra, en px de CSS. Sin color no la hay.
type Sombra struct {
	X, Y, Desenfoque float64
	Color            string // RRGGBB
}

// EsResplandor dice si rodea la letra en vez de caer a un lado.
func (s Sombra) EsResplandor() bool { return s.Color != "" && s.X == 0 && s.Y == 0 }

// Por es el mismo en una medida en la que un px son k.
func (c Contorno) Por(k float64) Contorno { return Contorno{c.Px * k, c.Color} }

// Por es la misma en una medida en la que un px son k.
func (s Sombra) Por(k float64) Sombra { return Sombra{s.X * k, s.Y * k, s.Desenfoque * k, s.Color} }

func (c Contorno) CSS() string {
	if c.Px <= 0 {
		return "0"
	}
	if c.Color == "" {
		return px(c.Px)
	}
	return px(c.Px) + " #" + c.Color
}

func (s Sombra) CSS() string {
	if s.Color == "" {
		return "none"
	}
	return px(s.X) + " " + px(s.Y) + " " + px(s.Desenfoque) + " #" + s.Color
}

func px(n float64) string {
	n = math.Round(n*100) / 100
	if n == 0 {
		return "0"
	}
	return strconv.FormatFloat(n, 'f', -1, 64) + "px"
}

// Muestra es una de la galería: el color de la letra, su contorno y su sombra.
type Muestra struct{ ID, Color, Contorno, Sombra string }

// Muestras son las de la galería, en su orden.
var Muestras = []Muestra{
	{"ink-shadow", "#0A0A0A", "", "2px 2px 3px #94A3B8"},
	{"ink-outline", "#FFFFFF", "2px #0A0A0A", ""},
	{"ink-glow", "#0A0A0A", "", "0 0 6px #F97316"},
	{"blue-shadow", "#2563EB", "", "2px 2px 0 #94A3B8"},
	{"blue-outline", "#FFFFFF", "2px #2563EB", ""},
	{"red-outline", "#FFFFFF", "2px #DC2626", "2px 2px 3px #94A3B8"},
	{"amber-relief", "#D97706", "2px #0A0A0A", "2px 2px 0 #94A3B8"},
	{"violet-glow", "#FFFFFF", "2px #7C3AED", "0 0 6px #7C3AED"},
}

// Lo que pone cada efecto suelto, sin su color.
var sueltos = map[string][2]string{
	"outline": {PropContorno, "2px "},
	"shadow":  {PropSombra, "2px 2px 3px "},
	"glow":    {PropSombra, "0 0 6px "},
}

var reHex = expresion.Perezosa(`^#[0-9a-fA-F]{6}$`)

// Declaraciones son las de la orden `textEffect`: `none`, una de la galería, o un efecto con su color
// (`outline:#2563EB`; sin color, lo quita). Un valor vacío quita la propiedad.
func Declaraciones(orden string) ([][2]string, bool) {
	if orden == "none" {
		return [][2]string{{"color", ""}, {PropContorno, ""}, {PropSombra, ""}}, true
	}
	if i := slices.IndexFunc(Muestras, func(m Muestra) bool { return m.ID == orden }); i >= 0 {
		m := Muestras[i]
		return [][2]string{{"color", m.Color}, {PropContorno, m.Contorno}, {PropSombra, m.Sombra}}, true
	}
	cual, color, ok := strings.Cut(orden, ":")
	suelto, esta := sueltos[cual]
	switch {
	case !ok || !esta || color != "" && !reHex.MatchString(color):
		return nil, false
	case color == "":
		return [][2]string{{suelto[0], ""}}, true
	}
	return [][2]string{{suelto[0], suelto[1] + strings.ToUpper(color)}}, true
}

const (
	reColor  = `(#[0-9a-f]{3}|#[0-9a-f]{6}|rgb\(\d{1,3}, ?\d{1,3}, ?\d{1,3}\))`
	reMedida = `(0|-?\d{1,3}(?:\.\d+)?(?:px|pt))`
)

var (
	reContorno = expresion.Perezosa(`^` + reMedida + `(?: (?:currentcolor|` + reColor + `))?$`)
	reSombra   = expresion.Perezosa(`^(?:` + reColor + ` )?` + reMedida + ` ` + reMedida + `(?: ` + reMedida + `)?(?: ` + reColor + `)?$`)
)

func junto(v string) string { return strings.ToLower(strings.Join(strings.Fields(v), " ")) }

// LeerContorno lee un `-webkit-text-stroke`; no lo entiende si no es de los que escribe un editor.
func LeerContorno(v string) (Contorno, bool) {
	if v = junto(v); v == "none" {
		return Contorno{}, true
	}
	m := reContorno.FindStringSubmatch(v)
	if m == nil {
		return Contorno{}, false
	}
	n := enPx(m[1])
	if n <= 0 {
		return Contorno{}, n == 0
	}
	return Contorno{Px: n, Color: hex(m[2])}, true
}

// LeerSombra lee un `text-shadow` de una sola sombra con su color, delante o detrás.
func LeerSombra(v string) (Sombra, bool) {
	if v = junto(v); v == "none" {
		return Sombra{}, true
	}
	m := reSombra.FindStringSubmatch(v)
	if len(m) == 0 || (m[1] == "") == (m[5] == "") {
		return Sombra{}, false
	}
	s := Sombra{X: enPx(m[2]), Y: enPx(m[3]), Desenfoque: enPx(m[4]), Color: hex(m[1] + m[5])}
	return s, s.Desenfoque >= 0
}

func enPx(v string) float64 {
	n, _ := strconv.ParseFloat(strings.TrimRight(v, "pxt"), 64)
	if strings.HasSuffix(v, "pt") {
		n *= 96.0 / 72
	}
	return math.Round(n*100) / 100
}

// hex es un color ya reconocido como RRGGBB.
func hex(c string) string {
	if h, ok := strings.CutPrefix(c, "#"); ok {
		if len(h) == 3 {
			h = strings.Join([]string{h[:1], h[:1], h[1:2], h[1:2], h[2:], h[2:]}, "")
		}
		return strings.ToUpper(h)
	}
	if c == "" {
		return ""
	}
	out := "" // rgb(…)
	for n := range strings.SplitSeq(strings.Trim(c, "rgb()"), ",") {
		k, _ := strconv.Atoi(strings.TrimSpace(n))
		b := strconv.FormatInt(int64(min(k, 255)), 16)
		out += strings.Repeat("0", 2-len(b)) + b
	}
	return strings.ToUpper(out)
}
