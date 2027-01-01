// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// hojaConDatos tiene doce filas de rótulo y tres series, y a su derecha sitio de sobra.
func hojaConDatos() sheetData {
	sd := sheetData{Name: "Datos", Cells: map[string]string{"A1": "Mes", "B1": "Norte", "C1": "Sur", "D1": "Centro"}}
	for i := range 12 {
		n := strconv.Itoa(i + 2)
		sd.Cells["A"+n], sd.Cells["B"+n], sd.Cells["C"+n], sd.Cells["D"+n] = "Mes "+strconv.Itoa(i+1), strconv.Itoa(20+i*3), strconv.Itoa(60-i*2), strconv.Itoa(30+(i*17)%23)
	}
	return sd
}

func graficoEn(id, tipo string, x, y float64) sheetChart {
	return sheetChart{ID: id, Type: tipo, Range: "A1:D13", X: &x, Y: &y}
}

// TestLosGraficosSalenEnElPapel: cada uno en su sitio, con su título, sus ejes y su leyenda, y
// una hoja que solo tiene gráficos también se imprime.
func TestLosGraficosSalenEnElPapel(t *testing.T) {
	t.Parallel()
	sd := hojaConDatos()
	g := graficoEn("g", "bar", 40+4*110, 28)
	g.Title, g.XTitle, g.Labels = "Ventas por zona", "Meses del año", true
	sd.Charts = []sheetChart{g}
	data := impresa(t, sd)
	paginas := textoDePDF(t, data)
	if len(paginas) != 1 {
		t.Fatalf("%d páginas", len(paginas))
	}
	for _, s := range []string{"Ventas por zona", "Meses del año", "Norte", "Sur", "Centro"} {
		if n := strings.Count(paginas[0], s); n == 0 || s == "Norte" && n < 2 { // la celda y la leyenda
			t.Errorf("%q sale %d veces", s, n)
		}
	}
	if !strings.Contains(string(data), "/S /Figure") || !strings.Contains(string(data), "/O /Layout /Placement /Block /BBox") {
		t.Error("el gráfico no es una figura con su sitio")
	}
	if errs := uacheck.Verificar(data); len(errs) > 0 {
		t.Errorf("no es PDF/UA: %v", errs)
	}

	solo := sheetData{Name: "Panel", Cells: map[string]string{}, Charts: []sheetChart{graficoEn("g", "line", 40, 28)}}
	solo.Charts[0].Sheet = "Datos"
	otra := impresoLibro(t, solo, hojaConDatos())
	if p := textoDePDF(t, otra); len(p) != 2 || !strings.Contains(p[0], "Centro") {
		t.Errorf("una hoja con un gráfico y nada más, con los datos en otra: %q", p)
	}
	solo.Charts[0].Sheet = "Borrada"
	if p := textoDePDF(t, impresoLibro(t, solo)); len(p) != 1 || !strings.Contains(p[0], "no tiene datos") {
		t.Errorf("sin sus datos: %q", p)
	}
}

// TestUnGraficoEntreDosPaginas sale recortado en las dos, y se dice una vez.
func TestUnGraficoEntreDosPaginas(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(60, 3)
	g := graficoEn("g", "bar", 40, 28+28*30)
	g.Range, g.Title = "A1:C9", "Partido"
	h := 500.0
	g.H = &h
	sd.Charts = []sheetChart{g}
	sd.Print = &impresionHoja{analisis.Impresion{Rows: "1:1"}}
	data := impresa(t, sd)
	if n := strings.Count(string(data), "/S /Figure"); n != 1 {
		t.Errorf("el gráfico partido se dice %d veces", n)
	}
	if errs := uacheck.Verificar(data); len(errs) > 0 {
		t.Errorf("no es PDF/UA: %v", errs)
	}
	capturar(t, data, "partido", 2)
}

// TestUnGraficoDinamicoEnElPapel pinta los datos de su tabla dinámica, no su total.
func TestUnGraficoDinamicoEnElPapel(t *testing.T) {
	t.Parallel()
	g := graficoEn("g", "bar", 40, 28+28*6)
	g.Range, g.Pivot = "A1:B4", "Resumen"
	var dinamica pivotSpec
	if err := json.Unmarshal([]byte(`{"name":"Resumen","source":"F1:G9","anchor":"A1","range":"A1:B4","rows":[{"field":0}],"cols":[],"values":[{"field":1,"fn":"sum"}]}`), &dinamica); err != nil {
		t.Fatal(err)
	}
	sd := sheetData{
		Name: "Datos", Charts: []sheetChart{g}, Pivots: []pivotSpec{dinamica},
		Cells: map[string]string{"A1": "Zona", "B1": "Suma de ventas", "A2": "Norte", "B2": "20", "A3": "Sur", "B3": "30", "A4": "Total general", "B4": "50"},
	}
	p := textoDePDF(t, impresa(t, sd))
	if len(p) != 1 || strings.Count(p[0], "Norte") != 2 || strings.Count(p[0], "Total general") != 1 {
		t.Errorf("la celda y el eje, sin el total: %q", p)
	}
}

// TestCapturaDeGraficos imprime todos los tipos, para mirarlos.
func TestCapturaDeGraficos(t *testing.T) {
	t.Parallel()
	sd := hojaConDatos()
	i := 0
	for _, tipo := range aspecto.TiposGrafico {
		x, y := 40+float64(i%2)*340, 28+14*28+float64(i/2)*252
		g := graficoEn(fmt.Sprint(i), tipo.Valor, x, y)
		if i%3 == 0 {
			g.Title = "Gráfico " + tipo.Valor
		}
		switch i % 4 {
		case 1:
			g.Legend = "right"
		case 2:
			g.Legend = "top"
		}
		if i < 5 {
			g.Trend = "linear"
		}
		sd.Charts = append(sd.Charts, g)
		i++
	}
	data := impresa(t, sd)
	if n := strings.Count(string(data), "/S /Figure"); n != i {
		t.Errorf("%d figuras de %d gráficos", n, i)
	}
	capturar(t, data, "graficos", 4)
}

// fotoDePrueba es un degradado con las esquinas de arriba marcadas; `hueca`, un disco sobre nada.
func fotoDePrueba(t *testing.T, hueca bool) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 160, 100))
	for y := range 100 {
		for x := range 160 {
			c := color.NRGBA{R: uint8(x * 255 / 160), G: 120, B: uint8(y * 255 / 100), A: 255}
			switch {
			case hueca && (x-80)*(x-80)+(y-50)*(y-50) > 45*45:
				c = color.NRGBA{}
			case x < 20 && y < 20:
				c = color.NRGBA{R: 255, A: 255}
			case x >= 140 && y < 20:
				c = color.NRGBA{G: 255, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// TestLasFigurasSalenEnElPapel: por debajo de los gráficos, con su texto como texto, y la imagen
// sin texto alternativo, contada.
func TestLasFigurasSalenEnElPapel(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(t, false)
	sd := hojaConDatos()
	sd.Figures = []sheetFigure{
		{ID: "i", Kind: "image", X: 500, Y: 40, W: 160, H: 100, Src: foto, Alt: "La foto de la planta"},
		{ID: "t", Kind: "shape", Shape: "rect", X: 500, Y: 160, W: 160, H: 80, Text: "Previsión del año que viene", Align: "left", VAlign: "top"},
		{ID: "s", Kind: "image", X: 500, Y: 260, W: 160, H: 100, Src: foto},
		{ID: "r", Kind: "image", X: 500, Y: 380, W: 160, H: 100, Src: "https://espia.example/a.png", Alt: "De fuera"},
		{ID: "n", Kind: "shape", Shape: "nada", X: 0, Y: 0, W: 10, H: 10},
	}
	sd.Charts = []sheetChart{graficoEn("g", "bar", 520, 60)}
	raw, err := json.Marshal(sheetModel{Sheets: []sheetData{sd}})
	if err != nil {
		t.Fatal(err)
	}
	data, inf, err := ExportPDFAccesible(KindSpreadsheet, "Libro", "es", stateWithContent(t, "doc:sheet", string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if inf.ImagenesSinAlt != 1 {
		t.Errorf("%d imágenes sin texto alternativo", inf.ImagenesSinAlt)
	}
	p := strings.Join(strings.Fields(strings.Join(textoDePDF(t, data), " ")), " ")
	if !strings.Contains(p, "Previsión del año que viene") || !strings.Contains(p, "De fuera") {
		t.Errorf("faltan textos: %q", p)
	}
	if n := strings.Count(string(data), "/S /Figure"); n != 3 {
		t.Errorf("%d figuras: las dos con texto alternativo y el gráfico", n)
	}
	if strings.Contains(string(data), "espia.example") {
		t.Error("la dirección de una imagen de fuera llega al papel")
	}
	if errs := uacheck.Verificar(data); len(errs) > 0 {
		t.Errorf("no es PDF/UA: %v", errs)
	}
}

// TestCapturaDeFiguras imprime cada forma y cada cosa que se le hace a una imagen, para mirarlo.
func TestCapturaDeFiguras(t *testing.T) {
	t.Parallel()
	foto, disco, media := fotoDePrueba(t, false), fotoDePrueba(t, true), 0.4
	sd := sheetData{Name: "Figuras", Cells: map[string]string{"A1": "Debajo", "H50": "fin"}}
	pon := func(i int, f sheetFigure) {
		f.ID, f.X, f.Y = strconv.Itoa(i), 60+float64(i%4)*190, 50+float64(i/4)*150
		if f.W == 0 {
			f.W, f.H = 150, 100
		}
		sd.Figures = append(sd.Figures, f)
	}
	for i, s := range []string{"rect", "ellipse", "triangle", "diamond", "pentagon", "hexagon", "star", "callout", "cylinder", "line", "arrow"} {
		pon(i, sheetFigure{Kind: "shape", Shape: s, Text: "Texto de " + s, Dash: []string{"", "dash", "dot", "dashDot"}[i%4], StrokeWidth: float64(i % 5)})
	}
	pon(11, sheetFigure{Kind: "shape", Shape: "arrow", Rot: 30, FlipH: true, Shadow: true, Stroke: "#DC2626", StrokeWidth: 6})
	pon(12, sheetFigure{Kind: "image", Src: foto})
	pon(13, sheetFigure{Kind: "image", Src: foto, FlipH: true, Rot: 20, Shadow: true})
	pon(14, sheetFigure{Kind: "image", Src: foto, Crop: &slideCrop{T: 0.1, R: 0.5}, Shadow: true, FlipV: true})
	pon(15, sheetFigure{Kind: "image", Src: disco, Shadow: true, Opacity: &media})
	pon(16, sheetFigure{Kind: "shape", Shape: "rect", Fill: "#FFFFFF", Shadow: true, Rot: 330, Align: "left", VAlign: "top", Size: 11, Text: "Un cuadro de texto girado, con unas cuantas palabras que no caben en un renglón\ny otro párrafo"})
	pon(17, sheetFigure{Kind: "shape", Shape: "star", Fill: "transparent", Shadow: true, Stroke: "#2563EB", StrokeWidth: 4})
	pon(18, sheetFigure{Kind: "shape", Shape: "ellipse", Opacity: &media, Text: "A medias", Bold: true, Size: 20, Shadow: true})
	pon(19, sheetFigure{Kind: "shape", Shape: "rect", Text: "derecha\nabajo", Align: "right", VAlign: "bottom", Color: "#F97316"})
	sd.Print = &impresionHoja{analisis.Impresion{FitW: 1}}
	capturar(t, impresa(t, sd), "figuras", 1)
}
