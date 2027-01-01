// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// vestida es la celda de una hoja como sale en el papel.
func vestida(sd sheetData, topeF, topeC int) func(ref string) pdfdoc.CeldaRejilla {
	m := &sheetModel{Sheets: []sheetData{sd}}
	eng, nombres := motorDelLibro(m)
	a := aspectoDe(eng, nombres[0], &sd, "es", topeF, topeC)
	return func(ref string) pdfdoc.CeldaRejilla {
		f, c, _ := ParseA1(ref)
		out := celdaImpresa(eng, nombres[0], sd, f, c, 1)
		a.vestir(&out, f, c, 1)
		return out
	}
}

// hojaVestida lleva una tabla con totales y todas las clases de regla que pintan.
func hojaVestida() sheetData {
	sd := sheetData{Name: "Ventas", Cells: map[string]string{"A1": "Mes", "B1": "Ventas", "C1": "Coste", "D1": "Margen", "E1": "Plan", "F1": "Tendencia"}, Styles: map[string]cellStyle{}, Formats: map[string]numFmtSpec{}}
	meses := []string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto"}
	cero := 0
	for i, mes := range meses {
		n := strconv.Itoa(i + 2)
		sd.Cells["A"+n], sd.Cells["B"+n], sd.Cells["C"+n] = mes, strconv.Itoa(1200+(i*i*137)%900), strconv.Itoa(1500-i*70)
		sd.Cells["D"+n], sd.Cells["E"+n] = "=B"+n+"-C"+n, strconv.Itoa(40+i*8)
		sd.Formats["B"+n], sd.Formats["C"+n] = numFmtSpec{ID: "currency", Decimals: &cero}, numFmtSpec{ID: "currency", Decimals: &cero}
	}
	sd.Tables = []sheetTable{{Name: "Ventas", Range: "A1:F10", Style: "blue", TotalsRow: true, Totals: map[string]string{"1": "sum", "2": "average", "3": "count"}}}
	sd.CondFormats = []condRule{
		{Range: "B2:B9", Kind: "dataBar", Color: "#93C5FD"},
		{Range: "C2:C9", Kind: "colorScale", Scale: []string{"#FEE2E2", "#FEF9C3", "#DCFCE7"}},
		{Range: "D2:D9", Kind: "iconSet", Icons: "arrows"},
		{Range: "D2:D9", Op: "lt", Value: "0", TextColor: "#B91C1C"},
		{Range: "E2:E9", Kind: "above", Fill: "#BBF7D0"},
		{Range: "D2:D9", Kind: "dataBar", Color: "#FDBA74"},
		{Range: "A2:A9", Kind: "formula", Formula: "=$B2>2000", Fill: "#FDE68A"},
	}
	for f := 2; f <= 9; f++ {
		n := strconv.Itoa(f)
		sd.Sparklines = append(sd.Sparklines, sheetSparkline{Cell: "F" + n, Range: "B" + n + ":E" + n, Type: []string{"line", "column", "winloss"}[f%3]})
	}
	return sd
}

// TestElPapelLlevaElAspectoDeLaHoja: el relleno condicional gana al de la celda y el de la celda
// al de la tabla; la fila de totales se calcula, y la barra, el icono y la señal van con su celda.
func TestElPapelLlevaElAspectoDeLaHoja(t *testing.T) {
	t.Parallel()
	sd := hojaVestida()
	sd.Styles["A3"] = cellStyle{Fill: "#FFFFFF"}
	sd.Styles["A5"] = cellStyle{Fill: "#123456"}
	celda := vestida(sd, 10, 6)

	if c := celda("A1"); c.Fondo != "2563EB" || c.Color != "FFFFFF" || !c.Negrita {
		t.Errorf("la cabecera: %+v", c)
	}
	if celda("A2").Fondo != "" || celda("A3").Fondo != "FFFFFF" || celda("B3").Fondo != "EFF6FF" {
		t.Error("las bandas no van en las filas alternas, o tapan el relleno de la celda")
	}
	if c := celda("A5"); c.Fondo != "123456" {
		t.Errorf("el relleno de la celda no gana al de la tabla: %+v", c)
	}
	if c := celda("A9"); c.Fondo != "FDE68A" { // 1200+(49*137)%900 = 1613: no llega
		if n, _ := strconv.Atoi(sd.Cells["B9"]); n > 2000 {
			t.Errorf("la regla de fórmula no pinta: %+v", c)
		}
	}
	if c := celda("B4"); c.ColorBarra != "93C5FD" || c.Barra[0] != 0 || c.Barra[1] <= 0 || c.Barra[1] > 1 {
		t.Errorf("la barra de datos: %v %s", c.Barra, c.ColorBarra)
	}
	if c := celda("C2"); !strings.EqualFold(c.Fondo, "DCFCE7") {
		t.Errorf("el máximo de la escala de colores: %s", c.Fondo)
	}
	d := celda("D2") // 1200−1500: negativo, el menor de la columna
	if d.Color != "B91C1C" || len(d.Iconos) != 1 || d.Iconos[0].Trazos[0].Relleno != "DC2626" || d.Barra[1] <= d.Barra[0] {
		t.Errorf("letra, icono y barra negativa: %+v", d)
	}
	if e := celda("E9"); e.Fondo != "BBF7D0" || len(e.Iconos) != 1 || e.Iconos[0].Alt != "Por encima de la media" {
		t.Errorf("la señal de la media: %+v", e)
	}
	if f := celda("F2"); f.Dibujo == nil || len(f.Dibujo(72, 18).Trazos) == 0 || strings.TrimSpace(f.Texto) != "" {
		t.Error("el minigráfico no sale")
	}

	suma := 0
	for f := 2; f <= 9; f++ {
		n, _ := strconv.Atoi(sd.Cells["B"+strconv.Itoa(f)])
		suma += n
	}
	if c := celda("A10"); c.Texto != "Total" || !c.Negrita || c.Fondo != "EFF6FF" {
		t.Errorf("el rótulo de los totales: %+v", c)
	}
	if c := celda("B10"); strings.Map(soloCifras, c.Texto) != strconv.Itoa(suma) || !strings.Contains(c.Texto, "€") || c.Alinear != pdfdoc.Derecha {
		t.Errorf("la suma es %q, quiere %d con el formato de la columna", c.Texto, suma)
	}
	if c := celda("D10"); c.Texto != "8" {
		t.Errorf("la cuenta es %q", c.Texto)
	}
	if a, f := celda("A1").Bordes, celda("F10").Bordes; a[0].Color != "BFDBFE" || a[3].Grosor == 0 || a[2].Grosor <= a[0].Grosor || a[1].Grosor != 0 || f[1].Grosor == 0 || f[2].Grosor == 0 {
		t.Errorf("el contorno: %+v y %+v", a, f)
	}

	// Con una fila oculta, los totales son los de lo que se ve.
	sd.HiddenRows = []analisis.Tramo{{Start: 8, End: 8}}
	n, _ := strconv.Atoi(sd.Cells["B9"])
	if c := vestida(sd, 10, 6)("B10"); strings.Map(soloCifras, c.Texto) != strconv.Itoa(suma-n) {
		t.Errorf("la suma cuenta lo oculto: %q", c.Texto)
	}
}

// TestElPapelLlevaLoQueSeVeEnLaCelda: el color de su máscara, que gana al suyo y al de una regla, el
// superíndice y el subíndice, y las casillas, también las vacías.
func TestElPapelLlevaLoQueSeVeEnLaCelda(t *testing.T) {
	t.Parallel()
	rojo := numFmtSpec{ID: "custom", Mask: "0;[Rojo]-0"}
	sd := sheetData{
		Name:    "V",
		Cells:   map[string]string{"A1": "-5", "A2": "5", "A3": "m2", "A4": "CO2", "B1": "TRUE", "B2": "=1>2", "B4": "hola", "C1": "Un rótulo que no cabe en la suya"},
		Formats: map[string]numFmtSpec{"A1": rojo, "A2": rojo},
		Styles:  map[string]cellStyle{"A1": {Color: "#0000FF"}, "A2": {Color: "#0000FF"}, "A3": {Sup: true}, "A4": {Sub: true}, "B1": {Color: "#16A34A"}},
		Validations: []dataValidation{
			{Range: "B1:B6", Type: "checkbox"}, {Range: "D1:D1048576", Type: "checkbox"}, {Range: "B5", Type: "list", Values: []string{"a"}},
		},
		CondFormats: []condRule{{Range: "A1:A2", Op: "lt", Value: "9", TextColor: "#CA8A04"}},
	}
	v := vestida(sd, 6, 4)
	for ref, quiero := range map[string]string{"A1": "DC2626", "A2": "CA8A04"} {
		if c := v(ref); c.Color != quiero {
			t.Errorf("%s sale %s y debe salir %s", ref, c.Color, quiero)
		}
	}
	if a, b := v("A3").Indice, v("A4").Indice; a != 1 || b != -1 {
		t.Errorf("el superíndice y el subíndice: %d y %d", a, b)
	}
	for ref, quiero := range map[string]string{"B1": "Marcada", "B2": "Sin marcar", "B3": "Sin marcar", "B4": "", "B5": "", "D3": "Sin marcar"} {
		c := v(ref)
		if c.AltDibujo != quiero || (c.Dibujo != nil) != (quiero != "") || quiero != "" && c.Texto != "" {
			t.Errorf("%s es %q (%q) y debe ser %q", ref, c.AltDibujo, c.Texto, quiero)
		}
	}
	if d := v("B1").Dibujo(72, 18); len(d.Trazos) != 2 || d.Trazos[0].Color != "16A34A" || d.X != 30 || d.Y != 3 {
		t.Errorf("la casilla marcada: %+v", d)
	}
	data := impresa(t, sd)
	if n := strings.Count(string(data), "/S /Figure"); n != 4 { // B1:B3 y B6; la columna D entera no lleva el papel hasta ella
		t.Errorf("%d casillas", n)
	}
	if errs := uacheck.Verificar(data); len(errs) > 0 {
		t.Errorf("no es PDF/UA: %v", errs)
	}
	capturar(t, data, "celdas", 1)
}

func soloCifras(r rune) rune {
	if r >= '0' && r <= '9' {
		return r
	}
	return -1
}

// TestLaHojaVestidaSeImprime: el PDF entero, con la tabla que llega más allá de lo escrito.
func TestLaHojaVestidaSeImprime(t *testing.T) {
	t.Parallel()
	data := impresa(t, hojaVestida())
	texto := strings.Join(textoDePDF(t, data), "\n")
	for _, s := range []string{"Mes", "Enero", "Agosto", "Total"} {
		if !strings.Contains(texto, s) {
			t.Errorf("falta %q en el papel", s)
		}
	}
	if errs := uacheck.Verificar(data); len(errs) > 0 {
		t.Errorf("no es PDF/UA: %v", errs)
	}
	capturar(t, data, "vestida", 1)

	// Una tabla sobre celdas en blanco también se imprime, y unas reglas raras no rompen nada.
	vacia := sheetData{
		Name: "V", Cells: map[string]string{}, Tables: []sheetTable{{Name: "T", Range: "A1:C4"}, {Name: "", Range: "zz"}},
		CondFormats: []condRule{{Range: "nada"}, {Range: "A1:XFD1048576", Kind: "formula", Formula: "=MOD(ROW(),2)=0", Fill: "#EEEEEE"}, {Range: "A1", Kind: "otra"}},
	}
	if p := textoDePDF(t, impresa(t, vacia)); len(p) != 1 {
		t.Errorf("la tabla vacía sale en %d páginas", len(p))
	}
}

// TestLosTextosDelPapelSonLosDeLaWeb compara papel.json con el catálogo que se saca de la web.
func TestLosTextosDelPapelSonLosDeLaWeb(t *testing.T) {
	t.Parallel()
	textos := textosPapel()
	if len(textos) != 26 {
		t.Errorf("papel.json trae %d idiomas", len(textos))
	}
	for idioma, m := range textos {
		b, err := os.ReadFile("../../../fyne/catalogos/office/" + idioma + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var web map[string]any
		if err := json.Unmarshal(b, &web); err != nil {
			t.Fatal(err)
		}
		if len(m) != len(textos["en"]) {
			t.Errorf("%s trae %d textos y el inglés %d", idioma, len(m), len(textos["en"]))
		}
		for k, v := range m {
			if web[k] != v {
				t.Errorf("%s, %s: %q y la web dice %q", idioma, k, v, web[k])
			}
		}
	}
	if s := textoPapel("pt-BR", "chart.card.label", "title", "X"); !strings.HasSuffix(s, ": X") {
		t.Errorf("la variable no se pone: %q", s)
	}
}
