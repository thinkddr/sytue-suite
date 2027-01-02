// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// Lo que se ve de una hoja en el papel y no está en sus celdas: el formato condicional, el estilo
// de las tablas con su fila de totales, los minigráficos, las casillas y el color de una máscara. Lo
// calcula office/aspecto, el mismo que pinta la app; aquí se pone en cada celda impresa.

// aspectoHoja es lo de una hoja, ya calculado.
type aspectoHoja struct {
	motor     *formula.Engine
	nombre    string
	sd        *sheetData
	idioma    string
	decorado  map[aspecto.Celda]*aspecto.Decoracion
	tablas    []aspecto.TablaCompilada
	marcos    []marcoTabla
	minis     map[aspecto.Celda]aspecto.Minigrafico
	casillas  bool // la hoja tiene alguna
	filaVista func(f int) bool
}

// marcoTabla es el contorno de una tabla sobre lo que se ve de ella.
type marcoTabla struct {
	f1, f2, c1, c2 int
	filo           int // la última fila de su cabecera, con una raya algo más gruesa debajo; -1 sin ella
	color          string
}

// sanearLista lee una lista del modelo como la lee la app: lo que ella descartaría al abrir la hoja,
// aquí tampoco sale.
func sanearLista[C, T any](lista any, sanear func(C) (T, bool)) (out []T) {
	b, err := json.Marshal(lista)
	if err != nil {
		return nil
	}
	var crudos []json.RawMessage
	_ = json.Unmarshal(b, &crudos)
	for _, raw := range crudos {
		var c C
		if json.Unmarshal(raw, &c) != nil {
			continue
		}
		if x, ok := sanear(c); ok {
			out = append(out, x)
		}
	}
	return out
}

func tablasDeAspecto(sd *sheetData) []aspecto.TablaCompilada {
	return aspecto.CompilarTablas(sanearLista(sd.Tables, func(c aspecto.TablaCruda) (aspecto.Tabla, bool) {
		t := c.Sanear()
		if t == nil {
			return aspecto.Tabla{}, false
		}
		return *t, true
	}))
}

// coloresDeDinamicas son los de las tablas dinámicas con estilo.
func coloresDeDinamicas(sd *sheetData) []aspecto.TablaCompilada {
	return aspecto.CompilarDinamicas(sanearLista(sd.Pivots, func(p any) (analisis.Dinamica, bool) {
		return analisis.SanearDinamica(p, func(any) (any, bool) { return nil, false }, aspecto.RangoValido)
	}))
}

func minigraficosDe(sd *sheetData) map[aspecto.Celda]aspecto.Minigrafico {
	out := map[aspecto.Celda]aspecto.Minigrafico{}
	for _, m := range sanearLista(sd.Sparklines, aspecto.MinigraficoCrudo.Sanear) {
		if rc, ok := formula.ParseRangeRef(m.Cell); ok {
			out[aspecto.Celda{C: rc.C1, F: rc.R1}] = m
		}
	}
	return out
}

// aspectoDe calcula el de una hoja hasta la fila y la columna `topeF` y `topeC` (en base 1), que
// es hasta donde se imprime.
func aspectoDe(eng *formula.Engine, nombre string, sd *sheetData, idioma string, topeF, topeC int) *aspectoHoja {
	a := &aspectoHoja{motor: eng, nombre: nombre, sd: sd, idioma: idioma, tablas: append(tablasDeAspecto(sd), coloresDeDinamicas(sd)...), minis: minigraficosDe(sd)}
	a.casillas = slices.ContainsFunc(sd.Validations, func(v dataValidation) bool { return v.Type == validacionCasilla })
	a.filaVista = func(f int) bool { return sd.altoImpreso(f+1) > 0 }
	a.decorado = aspecto.Condicionales(eng, nombre, sanearLista(sd.CondFormats, aspecto.ReglaCruda.Sanear), a.valor, topeC, topeF, aspecto.SerialDeHoy())
	for _, t := range a.tablas {
		f1, f2 := tramoVisto(t.Rect.R1, min(t.Rect.R2, topeF-1), a.filaVista)
		c1, c2 := tramoVisto(t.Rect.C1, min(t.Rect.C2, topeC-1), func(c int) bool { return sd.anchoImpreso(c+1) > 0 })
		if f1 <= f2 && c1 <= c2 {
			m := marcoTabla{f1: f1, f2: f2, c1: c1, c2: c2, filo: -1, color: aspecto.EstiloDe(t.T.Style).Borde}
			if t.Cab && f1 < t.Cuerpo1 {
				m.filo = t.Cuerpo1 - 1
			}
			a.marcos = append(a.marcos, m)
		}
	}
	return a
}

// tramoVisto encoge [a, b] hasta lo primero y lo último que se ve.
func tramoVisto(a, b int, vista func(int) bool) (int, int) {
	for a <= b && !vista(a) {
		a++
	}
	for a <= b && !vista(b) {
		b--
	}
	return a, b
}

func (a *aspectoHoja) valor(c, f int) formula.Value { return a.motor.ValueAt(a.nombre, c, f) }

// vestir pone en la celda (f, c), en base 1, lo que le dan las tablas, el formato condicional, su
// máscara y su casilla o su minigráfico. Un relleno condicional gana al de la celda, y el de la
// celda al de la tabla; el color de una máscara, a cualquier otro.
func (a *aspectoHoja) vestir(out *pdfdoc.CeldaRejilla, f, c int, k float64) {
	celda := aspecto.Celda{C: c - 1, F: f - 1}
	calculada := false // lo que dice no es lo de la celda
	if info, ok := aspecto.InfoTablaEn(a.tablas, celda.C, celda.F); ok {
		fondo, tinta := info.Colores()
		if out.Fondo == "" {
			out.Fondo = sinAlmohadilla(fondo)
		}
		if info.Papel == aspecto.PapelTotal && info.Bandas == nil {
			a.total(out, info)
			calculada = true
		}
		if info.Papel != aspecto.PapelCuerpo {
			out.Negrita = true
		}
		if tinta != "" && out.Color == "" {
			out.Color = sinAlmohadilla(tinta)
		}
	}
	if d := a.decorado[celda]; d != nil {
		a.decorar(out, d, k)
	}
	if _, tinta := textoYTinta(a.valor(celda.C, celda.F), a.sd.Formats[A1Ref(f, c)]); tinta != "" && !calculada {
		out.Color = sinAlmohadilla(tinta)
	}
	if marcada, ok := a.casilla(celda); ok {
		a.pintarCasilla(out, marcada, k)
	} else if m, ok := a.minis[celda]; ok {
		out.Fragmento, out.Iconos = pdfdoc.Fragmento{}, nil
		valores := a.numeros(m.Range)
		out.Dibujo = func(ancho, _ float64) pdfdoc.Dibujo {
			const aire = 4 // el `px-1` de la celda
			px := puntosPorPx * k
			return pdfdoc.Dibujo{X: aire * px, Escala: px, Trazos: trazosDe(aspecto.MarcasMini(valores, m.Type, m.Color, max(ancho/px-2*aire, 1)))}
		}
	}
	for _, m := range a.marcos {
		m.poner(&out.Bordes, celda, k)
	}
}

// validacionCasilla es el tipo de la validación de una casilla.
const validacionCasilla = "checkbox"

// casillasDe son los rangos con casillas, para saber hasta dónde se imprime. Una columna o una fila
// enteras no llevan el papel hasta el final de la hoja.
func casillasDe(sd *sheetData) (out []formula.Rect) {
	for _, v := range sd.Validations {
		if r, ok := formula.ParseRangeRef(v.Range); ok && v.Type == validacionCasilla && r.R2 < maxFilasHoja-1 && r.C2 < maxColumnasHoja-1 {
			out = append(out, r)
		}
	}
	return out
}

// casilla dice si la celda se ve como una casilla y si está marcada: con un texto o un número
// escritos se ve lo escrito. Manda la última validación que la cubre.
func (a *aspectoHoja) casilla(celda aspecto.Celda) (marcada, si bool) {
	if !a.casillas {
		return false, false
	}
	for _, v := range slices.Backward(a.sd.Validations) {
		r, ok := formula.ParseRangeRef(v.Range)
		if !ok || celda.F < r.R1 || celda.F > r.R2 || celda.C < r.C1 || celda.C > r.C2 {
			continue
		}
		if v.Type != validacionCasilla {
			return false, false
		}
		switch x := a.valor(celda.C, celda.F).(type) {
		case bool:
			return x, true
		case string:
			return false, x == ""
		}
		return false, false
	}
	return false, false
}

// pintarCasilla la dibuja en el centro de la celda, como `casillaSvg`.
func (a *aspectoHoja) pintarCasilla(out *pdfdoc.CeldaRejilla, marcada bool, k float64) {
	const lado = 16
	tinta := cmp.Or(out.Color, "000000")
	trazos := []pdfdoc.Trazo{{D: pdfdoc.Rectangulo(2, 2, 12, 12), Color: tinta, Grosor: 1.25}}
	clave := "sheet.checkbox.off"
	if marcada {
		clave = "sheet.checkbox.on"
		trazos = append(trazos, pdfdoc.Trazo{D: "M4 8.2L7 11L12.2 4.8", Color: tinta, Grosor: 1.75})
	}
	out.Fragmento, out.Iconos, out.AltDibujo = pdfdoc.Fragmento{}, nil, textoPapel(a.idioma, clave)
	out.Dibujo = func(ancho, alto float64) pdfdoc.Dibujo {
		px := puntosPorPx * k
		return pdfdoc.Dibujo{X: (ancho - lado*px) / 2, Y: (alto - lado*px) / 2, Escala: px, Trazos: trazos}
	}
}

func (a *aspectoHoja) decorar(out *pdfdoc.CeldaRejilla, d *aspecto.Decoracion, k float64) {
	if d.Relleno != "" {
		out.Fondo = sinAlmohadilla(d.Relleno)
	}
	if d.Tinta != "" {
		out.Color = sinAlmohadilla(d.Tinta)
	}
	if d.Barra != nil {
		ini, fin := d.Barra.Tramo()
		out.Barra, out.ColorBarra = [2]float64{ini, fin}, sinAlmohadilla(d.Barra.Color)
	}
	out.EscalaIcono = puntosPorPx * k
	if d.Icono != "" {
		out.Iconos = append(out.Iconos, pdfdoc.Icono{Trazos: trazosDe(aspecto.MarcasIcono(d.Icono))})
	}
	if d.Senal != "" {
		tinta := "#000000"
		if out.Color != "" {
			tinta = "#" + out.Color
		}
		out.Iconos = append(out.Iconos, pdfdoc.Icono{
			Trazos: trazosDe(aspecto.MarcasSenal(d.Senal, tinta)), Alt: textoPapel(a.idioma, "sheet.cond."+d.Senal),
		})
	}
}

// total es el texto de una celda de la fila de totales, con el formato de la suya o, si no
// tiene, el de la última del cuerpo. La primera columna sin función dice «Total».
func (a *aspectoHoja) total(out *pdfdoc.CeldaRejilla, info aspecto.InfoTabla) {
	v, hay := info.Total(a.valor, func(f int) bool { return !a.filaVista(f) })
	out.Texto, out.Alinear, out.Cursiva = "", pdfdoc.Izquierda, false
	if !hay {
		if info.Col == 0 {
			out.Texto = textoPapel(a.idioma, "sheet.total")
		}
		return
	}
	out.Texto = formula.Display(v)
	n, numero := v.(float64)
	if !numero {
		return
	}
	out.Alinear, out.Reducir, out.Desborda = pdfdoc.Derecha, true, false
	for _, f := range []int{info.Rect.R2, info.Cuerpo2} {
		if fm, ok := a.sd.Formats[A1Ref(f+1, info.Rect.C1+info.Col+1)]; ok {
			out.Texto = textoVisto(n, fm)
			return
		}
	}
}

// numeros son los del rango en orden de lectura; lo que no es un número, 0.
func (a *aspectoHoja) numeros(rango string) (out []float64) {
	r, ok := formula.ParseRangeRef(rango)
	if !ok || int64(r.R2-r.R1+1)*int64(r.C2-r.C1+1) > maxCeldasRejilla {
		return nil
	}
	for f := r.R1; f <= r.R2; f++ {
		for c := r.C1; c <= r.C2; c++ {
			n, _ := a.valor(c, f).(float64)
			out = append(out, n)
		}
	}
	return out
}

// poner pinta en la celda el trozo de contorno que le toca, si no tiene ya un borde suyo.
func (m marcoTabla) poner(b *[4]pdfdoc.Borde, celda aspecto.Celda, k float64) {
	if celda.F < m.f1 || celda.F > m.f2 || celda.C < m.c1 || celda.C > m.c2 {
		return
	}
	raya := func(lado int, toca bool, px float64) {
		if toca && b[lado].Grosor == 0 {
			b[lado] = pdfdoc.Borde{Grosor: max(px*puntosPorPx*min(k, 1), 0.3), Color: sinAlmohadilla(m.color)}
		}
	}
	raya(0, celda.F == m.f1, 1)
	raya(1, celda.C == m.c2, 1)
	raya(2, celda.F == m.filo, 1.5)
	raya(2, celda.F == m.f2, 1)
	raya(3, celda.C == m.c1, 1)
}

// sinAlmohadilla es un color como lo pide el PDF: «RRGGBB». Lo que no es un color no pinta.
func sinAlmohadilla(hex string) string { return strings.TrimPrefix(hex, "#") }

// trazosDe son unas marcas como las pinta el PDF.
func trazosDe(ms []aspecto.Marca) []pdfdoc.Trazo {
	out := make([]pdfdoc.Trazo, 0, len(ms))
	for _, m := range ms {
		t := pdfdoc.Trazo{D: m.D, Relleno: sinAlmohadilla(m.Fill), Color: sinAlmohadilla(m.Stroke), Grosor: m.SW, Opacidad: m.Op, Redondo: m.Round}
		switch m.K {
		case "rect":
			t.D = pdfdoc.Rectangulo(m.X, m.Y, m.W, m.H)
		case "circle":
			t.D = pdfdoc.Circulo(m.CX, m.CY, m.R)
		case "line":
			t.D, t.Relleno, t.Grosor = "M"+aspecto.Num(m.X1)+" "+aspecto.Num(m.Y1)+"L"+aspecto.Num(m.X2)+" "+aspecto.Num(m.Y2), "", 1
		case "text":
			t = pdfdoc.Trazo{Texto: m.Text, X: m.X, Y: m.Y, Tam: m.Size, Relleno: sinAlmohadilla(m.Fill)}
			switch m.Anchor {
			case "middle":
				t.Ancla = pdfdoc.Centro
			case "end":
				t.Ancla = pdfdoc.Derecha
			}
		}
		out = append(out, t)
	}
	return out
}
