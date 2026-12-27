// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Los caracteres de «Insertar símbolo» de Docus y su búsqueda: el gemelo de `caracteres.ts`,
// con la misma lista (`docus-funciones.json`). Se busca por el propio carácter, por la letra sin
// su tilde, por el código («U+20AC», «20ac»), por el nombre de su grupo o por su nombre corto,
// el de la entidad HTML o el inglés.

// Caracter es uno de la lista. Los que no se ven llevan Nombre, la clave de su traducción, y
// Muestra, lo que se pinta en su botón.
type Caracter struct {
	C, Grupo, Cortos string
	Nombre, Muestra  string
}

var invisibles = []Caracter{
	{"\u00a0", "espacios", "nbsp", "chars.nbsp", "␣"},
	{"\u202f", "espacios", "nnbsp", "chars.nnbsp", "␣"},
	{"\u2011", "espacios", "nbhyphen", "chars.nbhyphen", "‑"},
	{"\u00ad", "espacios", "shy", "chars.shy", "¬"},
	{"\u2009", "espacios", "thinsp", "chars.thinsp", "␣"},
	{"\u2003", "espacios", "emsp", "chars.emsp", "␣"},
}

// listaCaracteres es «carácter nombre nombre…», separados por «;», por grupos.
var listaCaracteres = [][2]string{
	{"puntuacion", "— mdash;– ndash;… hellip;« laquo;» raquo;“ ldquo;” rdquo;„ bdquo;‘ lsquo;’ rsquo apostrophe;‚ sbquo;‹ lsaquo;› rsaquo;¿ iquest;¡ iexcl;· middot;• bull;‽ interrobang;§ sect;¶ para;† dagger;‡ ddagger;′ prime;″ prime;※ reference;‰ permil"},
	{"moneda", "€ euro;£ pound;¥ yen;$ dollar;¢ cent;zł zloty;₴ hryvnia;₺ lira;₽ ruble;₹ rupee;₿ bitcoin;¤ curren"},
	{"matematicas", "± plusmn;× times;÷ divide;− minus;≠ ne;≈ asymp;≡ equiv;≤ le;≥ ge;∞ infin;√ radic;∑ sum;∏ prod;∫ int;∂ part;∆ delta;∇ nabla;∈ isin;∉ notin;⊂ sub;⊆ sube;∪ cup;∩ cap;∅ empty;∀ forall;∃ exist;∧ and;∨ or;¬ not;∝ prop;∠ ang;⊥ perp;∥ parallel;° deg;¹ sup1;² sup2;³ sup3;½ frac12;¼ frac14;¾ frac34;⅓ frac13;⅔ frac23"},
	{"flechas", "← larr left;↑ uarr up;→ rarr right;↓ darr down;↔ harr;↕ varr;⇐ larr;⇑ uarr;⇒ rarr;⇓ darr;⇔ harr;↩ hookleft;↪ hookright;↗ nearr;↘ searr;↻ clockwise;↺ anticlockwise;➜ arrow"},
	{"latinas", "á aacute;à agrave;â acirc;ä auml;ã atilde;å aring;ą aogon;ā amacr;ă abreve;æ aelig;ç ccedil;ć cacute;č ccaron;ċ cdot;ď dcaron;đ dstrok;ð eth;é eacute;è egrave;ê ecirc;ë euml;ę eogon;ė edot;ě ecaron;ē emacr;ğ gbreve;ġ gdot;ģ gcedil;ħ hstrok;í iacute;ì igrave;î icirc;ï iuml;į iogon;ī imacr;ı inodot;ķ kcedil;ł lstrok;ľ lcaron;ĺ lacute;ļ lcedil;ñ ntilde;ń nacute;ň ncaron;ņ ncedil;ó oacute;ò ograve;ô ocirc;ö ouml;õ otilde;ő odblac;ø oslash;œ oelig;ř rcaron;ŕ racute;ś sacute;š scaron;ş scedil;ș scomma;ß szlig;ť tcaron;ț tcomma;þ thorn;ú uacute;ù ugrave;û ucirc;ü uuml;ű udblac;ů uring;ų uogon;ū umacr;ý yacute;ÿ yuml;ź zacute;ž zcaron;ż zdot;ª ordf;º ordm"},
	{"griego", "α alpha;β beta;γ gamma;δ delta;ε epsilon;ζ zeta;η eta;θ theta;ι iota;κ kappa;λ lambda;μ mu;ν nu;ξ xi;ο omicron;π pi;ρ rho;σ sigma;ς sigmaf;τ tau;υ upsilon;φ phi;χ chi;ψ psi;ω omega;Γ gamma;Δ delta;Θ theta;Λ lambda;Ξ xi;Π pi;Σ sigma;Φ phi;Ψ psi;Ω omega ohm"},
	{"simbolos", "© copy copyright;® reg registered;™ trade trademark;℠ servicemark;№ numero;℃ celsius;℉ fahrenheit;✓ check;✗ cross;☐ box;☑ boxcheck;★ star;☆ star;♥ heart hearts;♦ diams;♣ clubs;♠ spades;♪ note music;☎ phone;✉ mail envelope;⚠ warning;♻ recycle;☀ sun;☂ umbrella;■ square;□ square;▲ triangle;▼ triangle;● circle;○ circle;◆ diamond;◇ diamond"},
}

// Caracteres son todos, por grupos.
var Caracteres = func() []Caracter {
	out := append([]Caracter{}, invisibles...)
	for _, g := range listaCaracteres {
		for x := range strings.SplitSeq(g[1], ";") {
			c, cortos, _ := strings.Cut(x, " ")
			out = append(out, Caracter{C: c, Grupo: g[0], Cortos: cortos})
		}
	}
	return out
}()

// Codigo es «U+20AC»; de más de un carácter (zł), el del primero.
func (c Caracter) Codigo() string {
	r, _ := utf8.DecodeRuneInString(c.C)
	return fmt.Sprintf("U+%04X", r)
}

var reCodigo = expresion.Perezosa(`(?i)^(?:u\+|0x|\\u)?([0-9a-f]{4,5})$`)

// BuscarCaracteres son los que casan con `busca`; en blanco, todos.
func BuscarCaracteres(busca string, tr func(string) string) []Caracter {
	q := strings.TrimSpace(busca)
	if q == "" {
		return Caracteres
	}
	p := buscar.Plegar(q)
	largo := len([]rune(p))
	codigo := ""
	if m := reCodigo.FindStringSubmatch(q); m != nil {
		n, _ := strconv.ParseInt(m[1], 16, 32)
		codigo = fmt.Sprintf("U+%04X", n)
	}
	var out []Caracter
	for _, c := range Caracteres {
		vale := c.C == q || buscar.Plegar(c.C) == p || c.Codigo() == codigo
		if !vale && (largo > 1 || c.Grupo == "latinas") {
			for corto := range strings.SplitSeq(c.Cortos, " ") {
				vale = vale || strings.HasPrefix(corto, p)
			}
		}
		if !vale && largo > 2 {
			nombre := tr("chars.group." + c.Grupo)
			if c.Nombre != "" {
				nombre += " " + tr(c.Nombre)
			}
			vale = strings.Contains(buscar.Plegar(nombre), p)
		}
		if vale {
			out = append(out, c)
		}
	}
	return out
}
