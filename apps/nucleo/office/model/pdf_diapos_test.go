// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// bandera es una imagen de 80 × 40 partida en cuatro: roja, verde, azul y amarilla.
func bandera(t *testing.T) string {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 80, 40))
	for y := range 40 {
		for x := range 80 {
			im.SetNRGBA(x, y, [4]color.NRGBA{{R: 220, A: 255}, {G: 160, A: 255}, {B: 220, A: 255}, {R: 240, G: 200, A: 255}}[y/20*2+x/40])
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// pdfDeDiapos exporta un modelo y comprueba que es un PDF accesible.
func pdfDeDiapos(t *testing.T, nombre, modelo string, reparto RepartoPDF) ([]byte, InformePDF) {
	t.Helper()
	data, inf, err := ExportPDFDiapos("Presentación", "es", ImpresionDiapos{Reparto: reparto}, stateWithContent(t, "doc:slides", modelo))
	if err != nil {
		t.Fatal(err)
	}
	if errs := uacheck.Verificar(data); len(errs) > 0 {
		t.Errorf("%s: verificador PDF/UA: %v", nombre, errs)
	}
	if fallos, err := uacheck.VeraPDF(data); err == nil && len(fallos) > 0 {
		t.Errorf("%s: veraPDF PDF/UA-1: %v", nombre, fallos)
	}
	if dir := os.Getenv("SYTUE_PDF_VOLCAR"); dir != "" {
		_ = os.WriteFile(filepath.Join(dir, nombre+".pdf"), data, 0o600)
	}
	return data, inf
}

// paginaPDF pinta una página sobre papel blanco, a un px por punto; con SYTUE_CAPTURAS la deja allí,
// al doble.
func paginaPDF(t *testing.T, nombre string, data []byte, i int) func(x, y float64) color.RGBA {
	t.Helper()
	d, err := LeerPDF(data)
	if err != nil {
		t.Fatal(err)
	}
	pintar := func(escala float64) *image.RGBA {
		img, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: escala})
		if err != nil {
			t.Fatal(err)
		}
		out := image.NewRGBA(img.Bounds())
		draw.Draw(out, out.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
		draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Over)
		return out
	}
	if dir := os.Getenv("SYTUE_CAPTURAS"); dir != "" {
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("pdf-%s-%d.png", nombre, i+1))) //nolint:gosec // la ruta la pone quien lanza el test
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, pintar(1.5)); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	img := pintar(1)
	return func(x, y float64) color.RGBA { return img.RGBAAt(int(x), int(y)) }
}

func casiEl(c color.RGBA, hex string, holgura float64) bool {
	var r, g, b uint8
	_, _ = fmt.Sscanf(hex, "%02X%02X%02X", &r, &g, &b)
	return math.Abs(float64(c.R)-float64(r)) <= holgura && math.Abs(float64(c.G)-float64(g)) <= holgura && math.Abs(float64(c.B)-float64(b)) <= holgura
}

const diapoTexto = `{"id":"a","boxes":[
{"id":"t","x":5,"y":5,"w":60,"h":14,"html":"<h1>El título de la charla</h1>"},
{"id":"c","x":5,"y":22,"w":42,"h":62,"html":"<p>Texto con <b>negrita</b>, <i>cursiva</i>, <u>subrayado</u>, <s>tachado</s>, <span style=\"color:#DC2626;font-size:32px\">rojo grande</span>, <span style=\"background-color:#FDE68A\">resaltado</span>, H<sub>2</sub>O y x<sup>2</sup>.</p><ul><li>Uno</li><li>Dos, que es lo bastante largo para seguir en otra línea<ul><li>Dentro</li></ul></li></ul><ol><li>Primero</li><li>Segundo</li></ol>"},
{"id":"j","x":52,"y":22,"w":42,"h":26,"valign":"middle","pad":12,"html":"<p style=\"text-align:justify\">Un párrafo justificado que ocupa unas cuantas líneas para que se vea que los dos bordes quedan rectos menos en la última.</p>"},
{"id":"g","x":58,"y":56,"w":32,"h":14,"rot":-12,"html":"<p style=\"text-align:center;font-family:Georgia\">Girado, con <a href=\"https://sytue.eu\">un enlace</a></p>"},
{"id":"s","x":56,"y":78,"w":38,"h":14,"shadow":true,"opacity":0.8,"html":"<h2 style=\"text-align:right\">Con sombra</h2>"}]}`

// TestElPDFEsLaDiapositiva: cada diapositiva es una página de su tamaño con lo que lleva en su sitio.
func TestElPDFEsLaDiapositiva(t *testing.T) {
	t.Parallel()
	b := bandera(t)
	modelo := `{"theme":"arena","master":{"boxes":[{"id":"m","x":88,"y":93,"w":10,"h":6,"html":"<p style=\"text-align:right\">{n}/{total}</p>"}],
	"layouts":[{"id":"l","name":"L","boxes":[],"decor":[{"id":"d","x":0,"y":0,"w":2,"h":100,"kind":"shape","shape":"rect","fill":"#7C3AED","stroke":"transparent","html":""}]}]},"slides":[` +
		diapoTexto + `,
	{"id":"b","bg":"#0A0A0A","layout":"l","connectors":[
		{"id":"k","kind":"straight","from":{"boxId":"r"},"to":{"boxId":"e"},"endArrow":true,"strokeWidth":3},
		{"id":"k2","kind":"curved","from":{"boxId":"p"},"to":{"boxId":"r"},"startArrow":true,"stroke":"#16A34A","dash":"dash"}],"boxes":[
		{"id":"r","x":10,"y":10,"w":20,"h":20,"kind":"shape","shape":"rect","fill":"#2563EB","stroke":"transparent","html":"<p style=\"text-align:center\">En la forma</p>"},
		{"id":"e","x":50,"y":10,"w":20,"h":20,"kind":"shape","shape":"ellipse","fill":"#DC2626","opacity":0.5,"html":""},
		{"id":"f","x":75,"y":10,"w":20,"h":20,"rot":90,"flipH":true,"kind":"shape","shape":"arrow","stroke":"#FDE68A","strokeWidth":6,"html":""},
		{"id":"p","x":10,"y":50,"w":15,"h":25,"kind":"shape","shape":"star","fill":"#FDE68A","dash":"dot","html":""},
		{"id":"y","x":30,"y":50,"w":12,"h":25,"kind":"shape","shape":"cylinder","fill":"#475569","stroke":"#FFFFFF","html":""},
		{"id":"o","x":46,"y":50,"w":18,"h":25,"kind":"shape","shape":"callout","fill":"#FFFFFF","shadow":true,"html":"<p>Texto oscuro</p>"}]},
	{"id":"c","bgImage":"` + b + `","boxes":[
		{"id":"i","x":10,"y":10,"w":30,"h":30,"kind":"image","alt":"Una bandera","src":"` + b + `","html":""},
		{"id":"i2","x":50,"y":10,"w":20,"h":40,"kind":"image","src":"` + b + `","crop":{"t":0,"r":0.5,"b":0.5,"l":0},"html":"","shadow":true},
		{"id":"i3","x":75,"y":10,"w":20,"h":20,"rot":45,"flipH":true,"kind":"image","decorative":true,"src":"` + b + `","html":"","link":"https://sytue.eu"},
		{"id":"v","x":10,"y":60,"w":30,"h":30,"kind":"media","mediaType":"video","src":"x","html":""},
		{"id":"v2","x":45,"y":60,"w":20,"h":30,"kind":"media","mediaType":"video","poster":"` + b + `","src":"x","html":""},
		{"id":"v3","x":70,"y":60,"w":20,"h":30,"kind":"media","mediaType":"audio","src":"x","html":""}]},
	{"id":"oculta","hidden":true,"boxes":[{"id":"z","x":5,"y":5,"w":60,"h":14,"html":"<h1>Escondida</h1>"}]},
	{"id":"d","bg":"#FFFFFF","boxes":[
		{"id":"tb","x":5,"y":5,"w":50,"h":40,"html":"<table><tr><th colspan=\"2\">Cabecera</th><th>Tres</th></tr><tr><td rowspan=\"2\">Alta</td><td>b</td><td><p>c</p></td></tr><tr><td style=\"background-color:#BBF7D0\">d</td><td>e</td></tr></table>"},
		{"id":"tc","x":60,"y":5,"w":35,"h":30,"html":"<table style=\"border-collapse:collapse\"><tr><td style=\"width:70%;border-bottom:3px solid #DC2626;padding:5px 10px\">Con lo suyo</td><td style=\"vertical-align:bottom;color:#2563EB\">Abajo</td></tr><tr><td>uno<br>dos<br>tres</td><td style=\"vertical-align:middle\">medio</td></tr></table>"},
		{"id":"gb","x":5,"y":50,"w":40,"h":45,"kind":"chart","html":"","chart":{"type":"bar","title":"Ventas","legend":"bottom","labels":true,"grid":[["","2025","2026"],["Ene","10","4"],["Feb","15","8"],["Mar","7","12"]]}},
		{"id":"gp","x":50,"y":50,"w":22,"h":45,"kind":"chart","alt":"Un reparto","html":"","chart":{"type":"pie","variant":"doughnut","grid":[["","v"],["A","3"],["B","5"]]}},
		{"id":"gl","x":75,"y":50,"w":22,"h":45,"kind":"chart","html":"","chart":{"type":"line","variant":"area","grid":[["","v"],["A","3"],["B","5"],["C","2"]]}}]},
	{"id":"e","boxes":[
		{"id":"s1","x":5,"y":5,"w":40,"h":40,"kind":"smartart","html":"","smartart":{"layout":"list","items":[{"text":"Primero"},{"text":"Segundo, que es más largo"},{"text":"Tercero"}]}},
		{"id":"s2","x":50,"y":5,"w":45,"h":40,"kind":"smartart","html":"","smartart":{"layout":"process","items":[{"text":"Uno"},{"text":"Dos"},{"text":"Tres"}]}},
		{"id":"s3","x":5,"y":50,"w":40,"h":45,"kind":"smartart","html":"","smartart":{"layout":"cycle","items":[{"text":"Uno"},{"text":"Dos"},{"text":"Tres"}]}},
		{"id":"s4","x":50,"y":50,"w":45,"h":45,"kind":"smartart","html":"","smartart":{"layout":"hierarchy","items":[{"text":"Raíz"},{"text":"Hijo","level":1},{"text":"Hija","level":1}]}}]}]}`
	data, inf := pdfDeDiapos(t, "diapos", modelo, "")
	d, err := LeerPDF(data)
	if err != nil {
		t.Fatal(err)
	}
	if n := d.NumPaginas(); n != 5 {
		t.Fatalf("salen %d páginas y son 5: la oculta no va", n)
	}
	if n := strings.Count(string(data), "/MediaBox [0 0 960.00 540.00]"); n != 5 {
		t.Errorf("%d páginas miden 960 × 540", n)
	}
	if inf.ImagenesSinAlt != 1 || inf.ImagenesPerdidas != 0 || len(inf.Sustituidos) != 0 {
		t.Errorf("informe = %+v; solo falta el texto de la recortada", inf)
	}
	for _, quiero := range []string{"/Alt (Una bandera)", "/Alt (Un reparto)", "/Alt (Ventas. 2025: Ene 10, Feb 15, Mar 7. 2026: Ene 4, Feb 8, Mar 12)", "/S /H1 ", "/S /TH ", "/S /L ", "/ColSpan 2", "/RowSpan 2", "/URI (https://sytue.eu)"} {
		mustContain(t, "pdf", string(data), quiero)
	}

	// El texto es texto, en su orden, y no va el de la que está oculta.
	texto := ""
	for i := range d.NumPaginas() {
		plano, err := d.TextoPlano(i)
		if err != nil {
			t.Fatal(err)
		}
		texto += strings.Join(strings.Fields(plano), " ") + "\n"
	}
	for _, quiero := range []string{"El título de la charla", "Texto con negrita, cursiva, subrayado, tachado, rojo grande", "En la forma", "Cabecera", "Segundo, que es más largo", "1/6", "6/6"} {
		mustContain(t, "texto", texto, quiero)
	}
	if strings.Contains(texto, "Escondida") {
		t.Error("sale el texto de la oculta")
	}

	en := paginaPDF(t, "diapos", data, 0)
	if c := en(5, 535); !casiEl(c, "FED7AA", 2) {
		t.Errorf("el fondo del tema pinta %v", c)
	}
	en = paginaPDF(t, "diapos", data, 1)
	for _, q := range []struct {
		que    string
		x, y   float64
		hex    string
		margen float64
	}{
		{"el fondo propio", 900, 400, "0A0A0A", 2},
		{"la franja del diseño", 8, 300, "7C3AED", 2},
		{"el rectángulo", 105, 62, "2563EB", 2},
		{"la elipse al 50 %", 576, 108, "731818", 3},
		{"la esquina de la elipse", 484, 58, "0A0A0A", 4},
		{"la estrella", 168, 340, "FDE68A", 2},
		{"el cilindro", 345, 370, "475569", 2},
		{"el asta de la flecha girada", 816, 100, "FDE68A", 6},
		{"el conector entre las dos", 380, 108, "FED7AA", 40},
	} {
		if c := en(q.x, q.y); !casiEl(c, q.hex, q.margen) {
			t.Errorf("%s: en (%v, %v) hay %v y es %s", q.que, q.x, q.y, c, q.hex)
		}
	}
	en = paginaPDF(t, "diapos", data, 2)
	for _, q := range []struct {
		que  string
		x, y float64
		hex  string
	}{
		{"el fondo, cuarto de arriba a la izquierda", 20, 20, "DC0000"},
		{"el de abajo a la derecha", 940, 520, "F0C800"},
		{"la imagen entera, en medio de su caja", 100, 70, "DC0000"},
		{"y su mitad derecha", 370, 70, "00A000"},
		{"la recortada solo enseña el rojo", 660, 200, "DC0000"},
		{"y debajo de ella, su sombra", 576, 214, "018601"},
		{"y más allá, el fondo", 576, 250, "00A000"},
	} {
		if c := en(q.x, q.y); !casiEl(c, q.hex, 12) {
			t.Errorf("%s: en (%v, %v) hay %v y es %s", q.que, q.x, q.y, c, q.hex)
		}
	}
	en = paginaPDF(t, "diapos", data, 3)
	if c := en(250, 125); !casiEl(c, "BBF7D0", 3) {
		t.Errorf("la celda con fondo pinta %v", c)
	}
	paginaPDF(t, "diapos", data, 4)
}

// TestLasLetrasDelPDF: la de remate sale con remates y la de ancho fijo con ancho fijo, también en
// negrita y en cursiva, que esa cara no trae y se fingen.
func TestLasLetrasDelPDF(t *testing.T) {
	t.Parallel()
	const fija = `<p style=\"font-family:'Courier New';font-size:28px\">`
	data, _ := pdfDeDiapos(t, "letras", `{"slides":[{"id":"a","bg":"#FFFFFF","boxes":[
	{"id":"p","x":5,"y":2,"w":90,"h":14,"html":"<p style=\"font-family:Arial;font-size:28px\">Palo seco</p>"},
	{"id":"r","x":5,"y":16,"w":90,"h":14,"html":"<p style=\"font-family:Georgia;font-size:28px\">Con remate, <b>negrita</b> y <i>cursiva</i></p>"},
	{"id":"i","x":5,"y":30,"w":90,"h":14,"html":"`+fija+`iiiiiiiiii</p>"},
	{"id":"w","x":5,"y":44,"w":90,"h":14,"html":"`+fija+`WWWWWWWWWW</p>"},
	{"id":"b","x":5,"y":58,"w":90,"h":14,"html":"`+fija+`<b>iiiiiiiiii</b></p>"},
	{"id":"c","x":5,"y":72,"w":90,"h":14,"html":"`+fija+`<i>|</i></p>"},
	{"id":"m","x":5,"y":86,"w":90,"h":14,"html":"<p style=\"font-family:monospace;font-size:28px;color:#2563EB\">for i := 0 { <b><i>Привет</i></b> Ωμέγα }</p>"}]}]}`, "")
	for _, quiero := range []string{"+LiberationSans", "+LiberationSerif", "+LiberationSerif-Bold", "+LiberationSerif-Italic", "+JetBrainsMono-Regular"} {
		mustContain(t, "pdf", string(data), quiero)
	}
	en := paginaPDF(t, "letras", data, 0)
	tinta := func(arriba float64) (ancho, cuanta float64) {
		izq, der := 960.0, 0.0
		for y := arriba / 100 * 540; y < (arriba+14)/100*540; y++ {
			for x := range 960 {
				if c := en(float64(x), y); c.R < 250 {
					izq, der, cuanta = min(izq, float64(x)), max(der, float64(x)), cuanta+255-float64(c.R)
				}
			}
		}
		return der - izq, cuanta
	}
	i, delgada := tinta(30)
	w, _ := tinta(44)
	b, gorda := tinta(58)
	palo, _ := tinta(72)
	if math.Abs(i-w) > 8 || math.Abs(i-b) > 4 || w < 160 || w > 175 {
		t.Errorf("diez íes miden %v, diez uves dobles %v y diez íes en negrita %v; todas 168", i, w, b)
	}
	if gorda < 1.15*delgada {
		t.Errorf("la negrita pinta %v y la normal %v", gorda, delgada)
	}
	if palo < 5 || palo > 12 { // de pie no llega a tres
		t.Errorf("un palo en cursiva ocupa %v a lo ancho", palo)
	}
}

// TestLosDocumentosReparten: cuántas páginas salen de siete diapositivas con cada reparto.
func TestLosDocumentosReparten(t *testing.T) {
	t.Parallel()
	ds := make([]string, 7)
	for i := range ds {
		ds[i] = fmt.Sprintf(`{"id":"d%d","bg":"#%02X2020","notes":"Nota de la %d.\n\nOtro párrafo.","boxes":[{"id":"t","x":5,"y":5,"w":90,"h":20,"html":"<h1>Diapositiva %d</h1>"}]}`, i, 40*i, i+1, i+1)
	}
	modelo := `{"slides":[` + strings.Join(ds, ",") + `]}`
	for _, c := range []struct {
		reparto RepartoPDF
		paginas int
	}{{"", 7}, {"notas", 7}, {"2", 4}, {"3", 3}, {"4", 2}, {"6", 2}, {"9", 1}, {"no existe", 7}} {
		nombre := "reparto-" + string(c.reparto)
		data, _ := pdfDeDiapos(t, nombre, modelo, c.reparto)
		d, err := LeerPDF(data)
		if err != nil {
			t.Fatal(err)
		}
		if d.NumPaginas() != c.paginas {
			t.Errorf("con %q salen %d páginas y son %d", c.reparto, d.NumPaginas(), c.paginas)
		}
		if _, err := ExportReparto(KindPresentation, "P", "es", ImpresionDiapos{Reparto: c.reparto}, stateWithContent(t, "doc:slides", modelo)); (err == nil) != c.reparto.Valido() {
			t.Errorf("pedir %q desde fuera da %v", c.reparto, err)
		}
		if c.reparto.Valido() && c.reparto != "" {
			paginaPDF(t, nombre, data, 0)
		}
	}
}

// TestLasOcultasSalenSiSePiden: de serie el PDF lleva lo que se presenta; pidiéndolas, todas y en su
// orden, con el reparto que sea.
func TestLasOcultasSalenSiSePiden(t *testing.T) {
	t.Parallel()
	caja := `"boxes":[{"id":"t","x":5,"y":5,"w":90,"h":20,"html":"<p>%s</p>"}]`
	una := func(id, texto, mas string) string {
		return `{"id":"` + id + `",` + mas + fmt.Sprintf(caja, texto) + `}`
	}
	con := `{"slides":[` + una("a", "Primera", "") + "," + una("b", "Escondida", `"hidden":true,`) + "," + una("c", "Tercera", "") + `]}`
	for _, c := range []struct {
		modelo  string
		que     ImpresionDiapos
		paginas int
		quiero  []string
	}{
		{con, ImpresionDiapos{}, 2, []string{"Primera", "Tercera"}},
		{con, ImpresionDiapos{Ocultas: true}, 3, []string{"Primera", "Escondida", "Tercera"}},
		{con, ImpresionDiapos{Reparto: "2"}, 1, []string{"Primera", "Tercera"}},
		{con, ImpresionDiapos{Reparto: "2", Ocultas: true}, 2, []string{"Primera", "Escondida", "Tercera"}},
		{con, ImpresionDiapos{Reparto: RepartoNotas, Ocultas: true}, 3, []string{"Primera", "Escondida", "Tercera"}},
		// Todas ocultas: salen de cualquier modo, que un PDF sin páginas no se abre.
		{`{"slides":[` + una("b", "Escondida", `"hidden":true,`) + `]}`, ImpresionDiapos{}, 1, []string{"Escondida"}},
	} {
		data, err := ExportReparto(KindPresentation, "P", "es", c.que, stateWithContent(t, "doc:slides", c.modelo))
		if err != nil {
			t.Fatal(err)
		}
		d, err := LeerPDF(data)
		if err != nil {
			t.Fatal(err)
		}
		var salen []string
		for i := range d.NumPaginas() {
			texto, err := d.TextoPlano(i)
			if err != nil {
				t.Fatal(err)
			}
			for _, palabra := range strings.Fields(texto) {
				if len(palabra) > 1 { // el pie de los repartos, «1 / 2», no es de las diapositivas
					salen = append(salen, palabra)
				}
			}
		}
		if d.NumPaginas() != c.paginas || !slices.Equal(salen, c.quiero) {
			t.Errorf("%+v: %d páginas con %q; quiero %d con %q", c.que, d.NumPaginas(), salen, c.paginas, c.quiero)
		}
	}
}
