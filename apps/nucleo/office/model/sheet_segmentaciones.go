// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Las segmentaciones y las escalas de tiempo, en el papel: sus tarjetas como en la hoja, sin los
// botones. La que no tiene qué enseñar —se quitó su filtro o su tabla, o su columna está en blanco—
// no se imprime: lo que diría es para quien está delante de la hoja.

// Las medidas de las dos tarjetas (`SlicerPanel.tsx` y `EscalaPanel.tsx`), en px.
const (
	anchoSegmentacion = 176.0
	altoMaxLista      = 224.0
	rellenoLista      = 4.0
	altoFilaLista     = 20.0
	filasLista        = 10 // las que caben enteras
	margenFilaLista   = 6.0
	letraTarjeta      = 12.0
	lineaTarjeta      = 16.0

	anchoEscala  = 384.0
	arribaEscala = 6.0
	altoElegido  = 30.0 // con el hueco de debajo
	altoGrupos   = 16.0
	altoPeriodo  = 28.0
	letraRegla   = 10.0
)

// tarjeta va juntando los trazos de una.
type tarjeta struct {
	l      *libroImpreso
	ancho  float64
	trazos []pdfdoc.Trazo
}

func (t *tarjeta) caja(x, y, w, h float64, relleno string) {
	t.trazos = append(t.trazos, pdfdoc.Trazo{D: pdfdoc.Rectangulo(x, y, w, h), Relleno: relleno})
}

// texto escribe s recortado a lo que cabe, centrado en una línea de alto h.
func (t *tarjeta) texto(s string, x, y, h, cabe float64, tr pdfdoc.Trazo) {
	medir := func(s string) float64 { return t.l.doc.Medir(pdfdoc.Fragmento{Texto: s, Negrita: tr.Negrita}, tr.Tam) }
	tr.Texto, tr.X, tr.Y = recortarTexto(s, cabe, medir), x, y+h/2+tr.Tam*0.35
	t.trazos = append(t.trazos, tr)
}

// sobrePapel es un color de la suite, a esa opacidad, sobre el blanco del papel.
func sobrePapel(nombre string, alfa float64) string {
	c := tokens.Color(nombre, tokens.Light)
	c.A = tokens.Alfa(alfa)
	c = tokens.SobreSRGB(c, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	hex := func(b uint8) string { return strings.ToUpper(strconv.FormatUint(uint64(b)+256, 16)[1:]) }
	return hex(c.R) + hex(c.G) + hex(c.B)
}

// segmentaciones son las tarjetas de una hoja.
func (l *libroImpreso) segmentaciones(nombre string, sd *sheetData) []flotante {
	var out []flotante
	for _, s := range sd.Slicers {
		var f flotante
		var ok bool
		if aspecto.PorPagina[s.Dates] > 0 {
			f, ok = l.escalaDeTiempo(nombre, sd, s)
		} else {
			f, ok = l.segmentacion(nombre, sd, s)
		}
		if !ok {
			continue
		}
		f.x, f.y = 96, 48 // donde las pone la hoja si no dicen otra cosa
		if s.X != nil {
			f.x = *s.X
		}
		if s.Y != nil {
			f.y = *s.Y
		}
		out = append(out, f)
	}
	return out
}

// segmentacion es la de una lista de valores. En la hoja se desplaza; en el papel van los primeros.
func (l *libroImpreso) segmentacion(nombre string, sd *sheetData, s sheetSlicer) (flotante, bool) {
	campo, entradas := l.entradasDe(nombre, sd, s)
	if len(entradas) == 0 {
		return flotante{}, false
	}
	const b = aspecto.Borde
	caben := min(len(entradas), filasLista)
	lista := min(float64(len(entradas))*altoFilaLista+2*rellenoLista, altoMaxLista)
	pie := b + aspecto.AltoCabecera + lista
	alto := pie + b + 2*aspecto.RellenoLeyenda + aspecto.LineaLeyenda + b
	t := l.tarjeta(anchoSegmentacion, alto, campo)
	tinta, tenue := sobrePapel("accent-800", 1), sobrePapel("neutral-500", 1)
	elegida := sobrePapel("primary-500", 0.1)
	var elegidos []string
	for i, e := range entradas {
		dice := cmp.Or(e.Rotulo, e.Valor, textoPapel(l.idioma, "slicer.blanks"))
		if !e.Oculto {
			elegidos = append(elegidos, dice)
		}
		if i >= caben {
			continue
		}
		x, y := b+rellenoLista, b+aspecto.AltoCabecera+rellenoLista+float64(i)*altoFilaLista
		w := anchoSegmentacion - 2*x
		fila := pdfdoc.Trazo{Tam: letraTarjeta, Relleno: tenue}
		cabe := w - 2*margenFilaLista
		if !e.Oculto {
			fila.Relleno = tinta
			t.caja(x, y, w, altoFilaLista, elegida)
			// El tic, para que no lo diga solo el color.
			tx, ty := x+w-margenFilaLista, y+altoFilaLista/2
			n := aspecto.Num
			t.trazos = append(t.trazos, pdfdoc.Trazo{D: "M" + n(tx-10) + " " + n(ty) + "L" + n(tx-7) + " " + n(ty+3) + "L" + n(tx-1) + " " + n(ty-4), Color: tinta, Grosor: 1.25, Redondo: true})
			cabe -= 20
		}
		t.texto(dice, x+margenFilaLista, y, altoFilaLista, cabe, fila)
	}
	cuenta := textoPapel(l.idioma, "slicer.count", "selected", strconv.Itoa(len(elegidos)), "total", strconv.Itoa(len(entradas)))
	t.caja(b, pie, anchoSegmentacion-2*b, b, bordePapel)
	t.texto(cuenta, b+aspecto.MargenTarjeta, pie+b+aspecto.RellenoLeyenda, aspecto.LineaLeyenda, anchoSegmentacion-2*aspecto.MargenTarjeta, pdfdoc.Trazo{Tam: aspecto.LetraLeyenda, Relleno: tenue})
	dice := textoPapel(l.idioma, "slicer.card.label", "field", campo)
	if n := len(elegidos); n > 0 && n < len(entradas) {
		if n > caben {
			elegidos = append(elegidos[:caben:caben], "…")
		}
		dice += " — " + strings.Join(elegidos, ", ")
	}
	return t.flotante(alto, dice+" ("+cuenta+")"), true
}

// tarjeta empieza una con su marco y el nombre del campo en la cabecera.
func (l *libroImpreso) tarjeta(ancho, alto float64, campo string) *tarjeta {
	const b = aspecto.Borde
	t := &tarjeta{l: l, ancho: ancho}
	t.trazos = []pdfdoc.Trazo{{D: pdfdoc.Rectangulo(b/2, b/2, ancho-b, alto-b), Relleno: "FFFFFF", Color: bordePapel, Grosor: b}}
	t.caja(b, aspecto.AltoCabecera, ancho-2*b, b, bordePapel)
	t.texto(campo, b+aspecto.MargenTarjeta, b, aspecto.AltoCabecera-b, ancho-2*b-2*aspecto.MargenTarjeta, pdfdoc.Trazo{Tam: letraTarjeta, Negrita: true, Relleno: sobrePapel("accent-800", 1)})
	return t
}

func (t *tarjeta) flotante(alto float64, alt string) flotante {
	return flotante{w: t.ancho, h: alto, objeto: pdfdoc.Objeto{Alt: alt, Dibujos: []pdfdoc.Dibujo{{Escala: 1, Trazos: t.trazos}}}}
}

// escalaDeTiempo es la de una regla de fechas, con la página de lo elegido o la última.
func (l *libroImpreso) escalaDeTiempo(nombre string, sd *sheetData, s sheetSlicer) (flotante, bool) {
	f := l.fechasDe(nombre, sd, s)
	if !f.Hay {
		return flotante{}, false
	}
	const b = aspecto.Borde
	const margen = b + aspecto.MargenTarjeta
	r, region := l.rotulosDinamica(nil), formula.RegionDe(l.idioma).Region
	regla := b + aspecto.AltoCabecera + arribaEscala + altoElegido + altoGrupos
	alto := regla + b + altoPeriodo + b + aspecto.MargenTarjeta + b
	t := l.tarjeta(anchoEscala, alto, f.Campo)
	tinta, apagado := sobrePapel("accent-800", 1), sobrePapel("neutral-600", 1)

	elegido := textoPapel(l.idioma, "timeline.all")
	a, c := 1, 0 // ninguno elegido
	if f.Filtra != nil {
		elegido = aspecto.RotuloTramo(s.Dates, *f.Filtra, r, region)
		a, c = aspecto.PeriodoDe(s.Dates, f.Filtra.Desde), aspecto.PeriodoDe(s.Dates, f.Filtra.Hasta)
	}
	const util = anchoEscala - 2*margen
	t.texto(elegido, margen, b+aspecto.AltoCabecera+arribaEscala, lineaTarjeta+8, util, pdfdoc.Trazo{Tam: letraTarjeta, Relleno: tinta})

	t.trazos = append(t.trazos, pdfdoc.Trazo{D: pdfdoc.Rectangulo(margen+b/2, regla+b/2, util-b, altoPeriodo+b), Color: bordePapel, Grosor: b})
	primero, n := f.Primero(s.Dates), aspecto.PorPagina[s.Dates]
	paso := (util - 2*b) / float64(n)
	for k := range n {
		i, x := primero+k, margen+b+float64(k)*paso
		texto := pdfdoc.Trazo{Tam: letraRegla, Ancla: pdfdoc.Centro, Relleno: tinta}
		if k > 0 {
			t.caja(x-b, regla+b, b, altoPeriodo, bordePapel)
		}
		if i >= a && i <= c {
			t.caja(x, regla+b, paso, altoPeriodo, sobrePapel("primary", 1))
			texto.Relleno, texto.Negrita = "FFFFFF", true
		}
		t.texto(aspecto.RotuloCorto(s.Dates, i, r, region), x+paso/2, regla+b, altoPeriodo, paso-b, texto)
		g := aspecto.GrupoPeriodo(s.Dates, i, region)
		if g == "" || k > 0 && g == aspecto.GrupoPeriodo(s.Dates, i-1, region) {
			continue
		}
		largo := 1
		for k+largo < n && aspecto.GrupoPeriodo(s.Dates, i+largo, region) == g {
			largo++
		}
		t.texto(g, x, regla-altoGrupos, altoGrupos, float64(largo)*paso, pdfdoc.Trazo{Tam: letraRegla, Relleno: apagado})
	}
	return t.flotante(alto, textoPapel(l.idioma, "timeline.card.label", "field", f.Campo)+" — "+elegido), true
}

// ---- de dónde salen ----

// entradasDe son el nombre del campo de una segmentación y sus valores; ninguno si ya no filtra
// nada de la hoja.
func (l *libroImpreso) entradasDe(nombre string, sd *sheetData, s sheetSlicer) (campo string, entradas []aspecto.EntradaFiltro) {
	if s.Pivot != "" {
		o, ok := l.origenDe(nombre, sd, s)
		if !ok {
			return "", nil
		}
		return o.campo, aspecto.EntradasDinamica(o.rejilla, o.tabla.DefDinamica, s.Col, l.rotulosDinamica(&o))
	}
	campo, valores, ok := l.columnaDe(nombre, sd, s.Col)
	if !ok {
		return "", nil
	}
	af := sd.AutoFilter
	return campo, aspecto.EntradasFiltro(valores, func(i int) string {
		return textoVisto(valores[i], sd.Formats[A1Ref(af.Row+2+i, s.Col+1)])
	}, af.Excl[strconv.Itoa(s.Col)])
}

// fechasDe es lo que enseña una escala de tiempo.
func (l *libroImpreso) fechasDe(nombre string, sd *sheetData, s sheetSlicer) (f aspecto.FechasEscala) {
	var valores []formula.Value
	var tramo aspecto.TramoFechas
	var filtra bool
	if s.Pivot != "" {
		o, ok := l.origenDe(nombre, sd, s)
		if !ok {
			return f
		}
		f.Campo = o.campo
		for _, fila := range o.rejilla[1:] {
			valores = append(valores, fila[s.Col])
		}
		tramo, filtra = aspecto.TramoDeDinamica(o.tabla, s.Col)
	} else {
		if f.Campo, valores, f.Activa = l.columnaDe(nombre, sd, s.Col); !f.Activa {
			return f
		}
		c := sd.AutoFilter.Cond[strconv.Itoa(s.Col)]
		tramo, filtra = aspecto.TramoDeCondicion(c.Op, c.A, c.B, operandoFiltro)
	}
	if filtra {
		f.Filtra = &tramo
	}
	f.Limites, f.Horas, f.Hay = aspecto.LimitesDe(valores)
	return f
}

// columnaDe son el nombre de una columna del autofiltro —su cabecera, o su letra— y los valores de
// su cuerpo; false si el autofiltro no la cubre.
func (l *libroImpreso) columnaDe(nombre string, sd *sheetData, col int) (campo string, valores []formula.Value, ok bool) {
	af := sd.AutoFilter
	if af == nil || col < af.C1 || col > af.C2 {
		return "", nil, false
	}
	campo = cmp.Or(textoVisto(l.motor.ValueAt(nombre, col, af.Row), sd.Formats[A1Ref(af.Row+1, col+1)]), formula.NumToCol(col))
	for f := af.Row + 1; f < ultimaFilaDelFiltro(af, *sd); f++ {
		valores = append(valores, l.motor.ValueAt(nombre, col, f))
	}
	return campo, valores, true
}

// origenSegmentado es la tabla dinámica que filtra una tarjeta, con los valores de su origen.
type origenSegmentado struct {
	tabla   analisis.Dinamica
	rejilla [][]formula.Value
	campo   string
	hoja    *sheetData
	r       formula.Rect
}

func (l *libroImpreso) origenDe(nombre string, sd *sheetData, s sheetSlicer) (o origenSegmentado, ok bool) {
	i := slices.IndexFunc(sd.Pivots, func(p pivotSpec) bool { return p.Name == s.Pivot })
	if i < 0 {
		return o, false
	}
	if o.tabla, ok = analisis.SanearDinamica(comoAny(sd.Pivots[i]), func(any) (any, bool) { return nil, false }, aspecto.RangoValido); !ok {
		return o, false
	}
	o.hoja = sd
	if o.tabla.SourceSheet != "" {
		j := slices.Index(l.nombres, o.tabla.SourceSheet)
		if j < 0 {
			return o, false
		}
		o.hoja, nombre = &l.modelo.Sheets[j], o.tabla.SourceSheet
	}
	r, ok := formula.ParseRangeRef(o.tabla.Source)
	if !ok || r.C1 < 0 || r.C2 < r.C1 || r.C2 >= maxColumnasHoja || s.Col < 0 || s.Col > r.C2-r.C1 {
		return o, false
	}
	ancho := r.C2 - r.C1 + 1
	if ancho <= 0 || ancho > maxColumnasHoja {
		return o, false
	}
	o.r = r
	ultima := 0
	for _, c := range sortedCells(*o.hoja) {
		ultima = max(ultima, c.row)
	}
	for f := r.R1; f <= max(min(r.R2, ultima), r.R1); f++ {
		fila := make([]formula.Value, ancho)
		for c := range fila {
			fila[c] = l.motor.ValueAt(nombre, r.C1+c, f)
		}
		o.rejilla = append(o.rejilla, fila)
	}
	o.campo = cmp.Or(formula.Display(o.rejilla[0][s.Col]), textoPapel(l.idioma, "common.columnN", "n", strconv.Itoa(s.Col+1)))
	return o, true
}

// formatoDe es el del primer valor de un campo que lo lleva.
func (o *origenSegmentado) formatoDe(campo int) numFmtSpec {
	for i := range o.rejilla {
		if f, ok := o.hoja.Formats[A1Ref(o.r.R1+i+2, o.r.C1+campo+1)]; ok {
			return f
		}
	}
	return numFmtSpec{}
}

// rotulosDinamica son los que hacen falta para leer los elementos de un campo, en el idioma de quien
// imprime. Sin origen, cada valor se lee como está.
func (l *libroImpreso) rotulosDinamica(o *origenSegmentado) analisis.RotulosDinamica {
	region := formula.RegionDe(l.idioma)
	return analisis.RotulosDinamica{
		Blank:   textoPapel(l.idioma, "pivot.blank"),
		Quarter: func(q int) string { return textoPapel(l.idioma, "pivot.quarter", "n", strconv.Itoa(q)) },
		Month: func(m int) string {
			s, _ := formula.ConMascara("mmm", float64(aspecto.SerialDeFecha(2001, m-1, 1)), region.Region)
			return s
		},
		Day: func(d float64) string {
			s, _ := numfmt.AplicarEn(region, "date", 0, "", d)
			return s
		},
		Show: func(v formula.Value, campo int) string {
			if o == nil || campo < 0 {
				return formula.Display(v)
			}
			return textoVisto(v, o.formatoDe(campo))
		},
	}
}
