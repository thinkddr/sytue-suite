// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"math"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// El índice de legibilidad del recuento: la facilidad de lectura de Flesch con los pesos de
// cada idioma (en español, Fernández Huerta). Es `legibilidad.ts`, con los mismos vectores. Un
// idioma sin fórmula publicada no da cifra: la de otro sería un número inventado.

var formulasLegibilidad = map[string][3]float64{ // base, por palabras/frase, por sílabas/palabra
	"es": {206.84, 1.02, 60},
	"en": {206.835, 1.015, 84.6},
	"de": {180, 1, 58.5},
	"fr": {207, 1.015, 73.6},
	"nl": {206.84, 0.93, 77},
	"it": {206, 1, 65},
	"pt": {248.835, 1.015, 84.6},
}

// Legibilidad es el índice (de 0 a 100: más alto, más fácil), su banda de INFLESZ y las
// palabras por frase.
type Legibilidad struct {
	Indice           int
	Banda            string // el final de su clave: muyFacil, facil, normal, dificil, muyDificil
	PalabrasPorFrase float64
}

const (
	vocales = "aeiouyàáâãäåæèéêëìíîïòóôõöøœùúûüýÿ"
	fuertes = "aeoàáâãäèéêëìíòóôõöùú" // las que no forman diptongo entre sí
)

var (
	rePalabra   = expresion.Perezosa(`[\p{L}\p{M}]+(?:['’][\p{L}\p{M}]+)*`)
	reMudaIngl  = expresion.Perezosa(`[^aeiouy]e$`)
	reTrasL     = expresion.Perezosa(`[^aeiouy]le$`)
	reMudaFranc = expresion.Perezosa(`[^aeiouyàâéèêëîïôùûü](?:e|es|ent)$`)
)

// silabas son las de una palabra por núcleos vocálicos, al menos una.
func silabas(palabra, idioma string) int {
	p := strings.ToLower(norm.NFC.String(palabra))
	separa := idioma == "es" || idioma == "it" || idioma == "pt"
	n, grupo := 0, 0
	var previa rune // la vocal anterior del mismo grupo
	cerrar := func() {
		if previa != 0 {
			if separa {
				n += max(1, grupo)
			} else {
				n++
			}
		}
		previa, grupo = 0, 0
	}
	for _, c := range p {
		if !strings.ContainsRune(vocales, c) {
			cerrar()
			continue
		}
		// «ão», «õe»: en portugués la nasal y lo que la sigue son una sílaba.
		if strings.ContainsRune(fuertes, c) && previa != 'ã' && previa != 'õ' {
			grupo++
		}
		previa = c
	}
	cerrar()
	// La e final muda: «phrase»; «fable» no.
	if n > 1 && idioma == "en" && reMudaIngl.MatchString(p) && !reTrasL.MatchString(p) {
		n--
	}
	if n > 1 && idioma == "fr" && reMudaFranc.MatchString(p) {
		n--
	}
	return max(1, n)
}

// frasesDe parte el texto en frases: por el punto seguido de blanco, de cierre o del final, y
// por párrafos, que un título sin punto también es una frase.
func frasesDe(texto string) []string {
	var out []string
	rs := []rune(texto)
	ini := 0
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && strings.ContainsRune(".!?…", rs[j]) {
			j++
		}
		corta := j > i && (j == len(rs) || EsBlancoJS(rs[j]) || strings.ContainsRune(`"'»”’)`, rs[j]))
		if j == i {
			for j < len(rs) && rs[j] == '\n' {
				j++
			}
			corta = j > i
		}
		if corta {
			out = append(out, string(rs[ini:i]))
			ini = j
		}
		i = max(j, i+1)
	}
	return append(out, string(rs[ini:]))
}

// LegibilidadDe es la de un texto; ok es false si el idioma no tiene fórmula o no hay palabras.
func LegibilidadDe(texto string, idioma language.Tag) (l Legibilidad, ok bool) {
	b, _ := idioma.Base()
	base := b.String()
	f, ok := formulasLegibilidad[base]
	if !ok {
		return l, false
	}
	palabras, nSilabas, frases := 0, 0, 0
	for _, frase := range frasesDe(texto) {
		ps := rePalabra.FindAllString(frase, -1)
		if len(ps) == 0 {
			continue
		}
		frases++
		palabras += len(ps)
		for _, p := range ps {
			nSilabas += silabas(p, base)
		}
	}
	if palabras == 0 {
		return l, false
	}
	porFrase := float64(palabras) / float64(frases)
	bruto := f[0] - f[1]*porFrase - f[2]*float64(nSilabas)/float64(palabras)
	l.Indice = int(math.Floor(min(100, max(0, bruto)) + 0.5))
	l.PalabrasPorFrase = math.Floor(porFrase*10+0.5) / 10
	switch {
	case l.Indice >= 80:
		l.Banda = "muyFacil"
	case l.Indice >= 65:
		l.Banda = "facil"
	case l.Indice >= 55:
		l.Banda = "normal"
	case l.Indice >= 40:
		l.Banda = "dificil"
	default:
		l.Banda = "muyDificil"
	}
	return l, true
}
