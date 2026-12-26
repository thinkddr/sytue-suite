// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ortografia dice qué palabras de un texto están mal escritas y qué se quiso decir, con el
// corrector del sistema: el de macOS, el de Windows y, en Linux, los diccionarios de Hunspell que
// traen las distribuciones. Aquí no se reparte ninguno, y el texto no sale del equipo.
package ortografia

import (
	"slices"
	"strings"
	"sync"
	"unicode"
)

// diccionario es el corrector de un idioma.
type diccionario interface {
	Sabe(palabra string) bool
	Sugiere(palabra string) []string
	// Aprende la da por buena desde ahora, también en las demás aplicaciones si el sistema lo admite.
	Aprende(palabra string)
}

// Falta es una palabra mal escrita, en runas del texto.
type Falta struct {
	Desde, Hasta int
	Palabra      string
}

// maxSugerencias son las que caben en el menú.
const maxSugerencias = 6

// maxLetras son las que se revisan de un texto.
const maxLetras = 50_000

// minParaDudar son las palabras que hacen falta para decir que un texto no está en ese idioma.
const minParaDudar = 5

// maxRecordadas son las palabras de las que se guarda la respuesta.
const maxRecordadas = 20_000

// abierto es un diccionario con lo que ya ha contestado. dic es nil si el sistema no lo tiene.
type abierto struct {
	mu       sync.Mutex
	listo    bool
	idioma   string
	dic      diccionario
	alfabeto *unicode.RangeTable
	sabe     map[string]bool
}

var (
	muAbiertos sync.Mutex
	abiertos   = map[string]*abierto{}
)

func abrir(idioma string) *abierto {
	muAbiertos.Lock()
	defer muAbiertos.Unlock()
	a := abiertos[idioma]
	if a == nil {
		a = &abierto{idioma: idioma, alfabeto: alfabetoDe(idioma), sabe: map[string]bool{}}
		abiertos[idioma] = a
	}
	return a
}

// con llama con el diccionario ya leído, y de uno en uno. No llama si no lo hay.
func (a *abierto) con(f func(diccionario)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.listo {
		a.listo, a.dic = true, delSistema(a.idioma)
	}
	if a.dic != nil {
		f(a.dic)
	}
}

// Idiomas son los que se prueban con un texto: el suyo, el de la interfaz y el del sistema.
func Idiomas(suyos ...string) []string {
	var salen []string
	for _, i := range suyos {
		if i = normal(i); i == "" {
			continue
		}
		base, region, _ := strings.Cut(i, "-")
		k := slices.IndexFunc(salen, func(x string) bool { b, _, _ := strings.Cut(x, "-"); return b == base })
		switch {
		case k < 0:
			salen = append(salen, i)
		case region != "" && salen[k] == base:
			salen[k] = i // «es» y un sistema en «es-MX»
		}
	}
	return salen
}

// normal deja «es_ES.UTF-8» y «ES-es» en «es-ES»; lo que no es un idioma, en nada.
func normal(i string) string {
	i, _, _ = strings.Cut(strings.TrimSpace(i), ".")
	i, _, _ = strings.Cut(i, "@")
	trozos := strings.Split(strings.ReplaceAll(i, "_", "-"), "-")
	base := strings.ToLower(trozos[0])
	if len(base) < 2 || len(base) > 3 || strings.Trim(base, "abcdefghijklmnopqrstuvwxyz") != "" || base == "und" {
		return ""
	}
	for _, t := range trozos[1:] {
		if len(t) == 2 {
			return base + "-" + strings.ToUpper(t)
		}
	}
	return base
}

// Faltas son las palabras mal escritas del texto según el idioma con el que hay menos, y ese idioma.
// Con más de la mitad mal no es ninguno de ellos, y no se señala nada. La primera vez lee el
// diccionario, que puede tardar un segundo: no se llama desde la interfaz.
func Faltas(texto string, idiomas []string) (faltas []Falta, idioma string) {
	ps := palabrasDe(texto)
	menos := -1
	for _, i := range idiomas {
		a := abrir(i)
		a.con(func(d diccionario) {
			fs, malas := a.faltas(d, ps)
			if menos < 0 || malas < menos {
				faltas, idioma, menos = fs, i, malas
			}
		})
		if menos == 0 {
			break
		}
	}
	if len(ps) >= minParaDudar && 2*menos > len(ps) {
		return nil, idioma
	}
	return faltas, idioma
}

// Sugerencias son las palabras que se quiso escribir, la más probable primero.
func Sugerencias(palabra, idioma string) (salen []string) {
	abrir(idioma).con(func(d diccionario) { salen = d.Sugiere(palabra) })
	return salen
}

// Aprender la da por buena en ese idioma.
func Aprender(palabra, idioma string) {
	a := abrir(idioma)
	a.con(func(d diccionario) {
		d.Aprende(palabra)
		clear(a.sabe)
	})
}

// faltas son las que se señalan. malas cuenta además las escritas en otro alfabeto, que no se
// señalan, pero dicen que el idioma no es ese.
func (a *abierto) faltas(d diccionario, ps []Falta) (son []Falta, malas int) {
	for _, p := range ps {
		if !a.deSuAlfabeto(p.Palabra) {
			malas++
			continue
		}
		if a.bien(d, p.Palabra) {
			continue
		}
		malas++
		trozos := porGuiones(p)
		antes := len(son)
		for _, t := range trozos {
			if len(trozos) > 1 && t.Palabra != "" && !a.bien(d, t.Palabra) {
				son = append(son, t)
			}
		}
		if len(son) == antes {
			son = append(son, p)
		}
	}
	return son, malas
}

func (a *abierto) bien(d diccionario, palabra string) bool {
	bien, visto := a.sabe[palabra]
	if !visto {
		if len(a.sabe) >= maxRecordadas {
			clear(a.sabe)
		}
		bien = d.Sabe(palabra)
		a.sabe[palabra] = bien
	}
	return bien
}

func (a *abierto) deSuAlfabeto(palabra string) bool {
	for _, r := range palabra {
		if unicode.IsLetter(r) && !unicode.Is(a.alfabeto, r) {
			return false
		}
	}
	return true
}

func alfabetoDe(idioma string) *unicode.RangeTable {
	base, _, _ := strings.Cut(idioma, "-")
	switch base {
	case "el":
		return unicode.Greek
	case "bg", "ru", "uk", "be", "mk", "sr":
		return unicode.Cyrillic
	case "he":
		return unicode.Hebrew
	case "ar", "fa", "ur":
		return unicode.Arabic
	case "hy":
		return unicode.Armenian
	case "ka":
		return unicode.Georgian
	default:
		return unicode.Latin
	}
}

func porGuiones(p Falta) []Falta {
	var son []Falta
	desde := p.Desde
	for t := range strings.SplitSeq(p.Palabra, "-") {
		largo := len([]rune(t))
		son = append(son, Falta{desde, desde + largo, t})
		desde += largo + 1
	}
	return son
}

// palabrasDe son las que se revisan. No son palabras las direcciones, los nombres de fichero, lo que
// lleva cifras ni las siglas.
func palabrasDe(texto string) []Falta {
	r := []rune(texto)
	r = r[:min(len(r), maxLetras)]
	var son []Falta
	for i := 0; i < len(r); {
		if unicode.IsSpace(r[i]) {
			i++
			continue
		}
		fin := i
		for fin < len(r) && !unicode.IsSpace(r[fin]) {
			fin++
		}
		if !esDireccion(r[i:fin]) {
			son = append(son, enPalabras(r[i:fin], i)...)
		}
		i = fin
	}
	return son
}

// esDireccion: «www.sytue.eu», «yo@sytue.eu», «C:\notas», «informe.pdf», «una_variable».
func esDireccion(r []rune) bool {
	for i, x := range r {
		dentro := i > 0 && i+1 < len(r) && unicode.IsLetter(r[i-1]) && unicode.IsLetter(r[i+1])
		if x == '@' || x == '\\' || x == '_' || x == '.' && dentro || x == ':' && i+1 < len(r) && r[i+1] == '/' || x == '#' && i == 0 {
			return true
		}
	}
	return false
}

func enPalabras(r []rune, desde int) []Falta {
	var son []Falta
	for i := 0; i < len(r); {
		if !enPalabra(r, i) {
			i++
			continue
		}
		fin, cifras := i, false
		for fin < len(r) && enPalabra(r, fin) {
			cifras = cifras || unicode.IsNumber(r[fin])
			fin++
		}
		if p := r[i:fin]; !cifras && !esSigla(p) {
			son = append(son, Falta{desde + i, desde + fin, string(p)})
		}
		i = fin
	}
	return son
}

// enPalabra: las letras y, entre dos de ellas, el apóstrofo, el guion y el punto de «col·lecció».
func enPalabra(r []rune, i int) bool {
	if unicode.IsLetter(r[i]) || unicode.IsNumber(r[i]) {
		return true
	}
	if i == 0 {
		return false
	}
	if unicode.IsMark(r[i]) || r[i] == '\u00ad' || r[i] == '\u200c' || r[i] == '\u200d' {
		return enPalabra(r, i-1)
	}
	return strings.ContainsRune("'’-·‑", r[i]) && i+1 < len(r) && unicode.IsLetter(r[i+1]) &&
		(unicode.IsLetter(r[i-1]) || unicode.IsMark(r[i-1]))
}

// esSigla: una letra suelta, o hasta cinco en mayúsculas («IBAN»).
func esSigla(p []rune) bool {
	if len(p) == 1 {
		return true
	}
	for _, r := range p {
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return len(p) <= 5
}
