// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"unicode"
)

// Cómo se llama fuera del PDF la letra de un texto. El PDF la nombra pegada y con su estilo
// —«ABCDEF+TimesNewRomanPS-BoldMT»—, y a veces por dentro, con un nombre que no tiene nadie: ahí se
// da una de las que hay en cualquier ordenador, que es lo que haría quien lo abra, pero mejor
// elegida.

// Las que hay en cualquier ordenador, de cada clase.
const (
	palosDeOficina   = "Arial"
	remateDeOficina  = "Times New Roman"
	maquinaDeOficina = "Courier New"
)

// familiasConocidas son las que hay que saberse, por su nombre pegado y en minúsculas.
var familiasConocidas = map[string]string{
	"timesnewroman": remateDeOficina, "times": remateDeOficina, "timesroman": remateDeOficina, "timesnew": remateDeOficina, "couriernew": maquinaDeOficina, "courier": maquinaDeOficina,
	"helvetica": palosDeOficina, "arial": palosDeOficina, "arialunicodems": "Arial Unicode MS", "arialblack": "Arial Black", "arialnarrow": "Arial Narrow", "comicsans": "Comic Sans MS",
	"trebuchet": "Trebuchet MS", "gillsans": "Gill Sans MT", "dejavusans": "DejaVu Sans", "dejavuserif": "DejaVu Serif", "dejavusansmono": "DejaVu Sans Mono", "dejavusanscondensed": "DejaVu Sans Condensed",
	"jetbrainsmono": "JetBrains Mono", "freesans": "FreeSans", "freeserif": "FreeSerif", "freemono": "FreeMono",
	"symbol": remateDeOficina, "zapfdingbats": "Segoe UI Symbol", "msgothic": "MS Gothic", "mspgothic": "MS PGothic", "msmincho": "MS Mincho", "mspmincho": "MS PMincho",
	"simsun": "SimSun", "nsimsun": "NSimSun", "simhei": "SimHei", "mingliu": "MingLiU", "pmingliu": "PMingLiU",
}

// comoOtra son familias hechas a la medida de una conocida, que es la que tiene la mayoría.
var comoOtra = []struct{ empieza, es string }{
	{"nimbusrom", remateDeOficina},
	{"texgyretermes", remateDeOficina},
	{"liberationserif", remateDeOficina},
	{"timesten", remateDeOficina},
	{"timesltstd", remateDeOficina},
	{"nimbussan", palosDeOficina},
	{"texgyreheros", palosDeOficina},
	{"liberationsans", palosDeOficina},
	{"nimbusmon", maquinaDeOficina},
	{"texgyrecursor", maquinaDeOficina},
	{"liberationmono", maquinaDeOficina},
}

// estilosDeNombre es lo que dice el nombre de una letra de cómo va, y no de cuál es.
var estilosDeNombre = []string{
	"BoldItalic", "BoldOblique", "BoldIt", "SemiBold", "Semibold", "DemiBold", "Demi", "ExtraBold", "Bold", "Italic", "Oblique", "Regular", "Roman", "Medium", "Book", "Normal", "It", "Bd", "Rg",
}

func familiaDeOficina(d *PDFDoc, f *fuentePDF) string {
	generica := palosDeOficina
	switch {
	case f.deAnchoFijo:
		generica = maquinaDeOficina
	case f.conRemate:
		generica = remateDeOficina
	}
	nombre := strings.TrimSpace(sinPrefijo(f.nombreBase))
	pegado := soloSusLetras(nombre)
	for _, x := range comoOtra {
		if strings.HasPrefix(pegado, x.empieza) && !strings.Contains(pegado, "narrow") {
			return x.es
		}
	}
	suya := familiaQueDice(d, f)
	for _, s := range []string{suya, nombre} {
		if s == "" {
			continue
		}
		if s = sinEstilo(s); strings.ContainsFunc(s, unicode.IsDigit) || len(soloSusLetras(s)) < 3 {
			continue // «CMR10», «F1», «AdvPS405B6»: su nombre por dentro
		}
		if n := familiasConocidas[soloSusLetras(s)]; n != "" {
			return n
		}
		return palabrasDelNombre(s)
	}
	return generica
}

// familiaQueDice es la /FontFamily de su descriptor, que es el nombre de verdad.
func familiaQueDice(d *PDFDoc, f *fuentePDF) string {
	origen := f.origen
	if des := arrayResuelto(d, origen["DescendantFonts"]); len(des) > 0 {
		if x, ok := des[0].(pdfDict); ok {
			origen = x
		}
	}
	desc, _ := d.resolver(origen["FontDescriptor"]).(pdfDict)
	return strings.TrimSpace(textoDeObjeto(d, desc["FontFamily"]))
}

// sinEstilo quita del nombre lo que dice de cómo va: «TimesNewRomanPS-BoldMT» es «TimesNewRoman».
func sinEstilo(s string) string {
	if familiasConocidas[soloSusLetras(s)] != "" {
		return s
	}
	if i := strings.IndexAny(s, ",-"); i > 0 {
		s = s[:i]
	}
	for quitado := true; quitado && familiasConocidas[soloSusLetras(s)] == ""; {
		quitado = false
		for _, x := range append([]string{"PSMT", "MT", "PS"}, estilosDeNombre...) {
			if sin := strings.TrimRight(strings.TrimSuffix(s, x), " _"); sin != s && len(sin) > 3 {
				s, quitado = sin, true
				break
			}
		}
	}
	return s
}

// soloSusLetras es un nombre sin espacios, guiones ni cifras, en minúsculas.
func soloSusLetras(s string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, s))
}

// palabrasDelNombre pone los espacios de «OpenSans», «SegoeUI» y «HelveticaNeueLTStd».
func palabrasDelNombre(s string) string {
	if strings.ContainsAny(s, " _") {
		return strings.ReplaceAll(s, "_", " ")
	}
	rs := []rune(s)
	var b strings.Builder
	for i, r := range rs {
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(rs[i-1]) || i+1 < len(rs) && unicode.IsUpper(rs[i-1]) && unicode.IsLower(rs[i+1])) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}
