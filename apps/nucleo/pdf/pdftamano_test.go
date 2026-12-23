// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

// paginasConDeTodo tiene tres páginas: una de pie de 200 × 300 con de todo encima, una tumbada de
// 300 × 200 girada 90° y una de 100 × 150 con /UserUnit 2.
func paginasConDeTodo(t *testing.T) *PDFDoc {
	t.Helper()
	flujo := func(dict, c string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(c), c)
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [8 0 R 20 0 R] >> /Outlines 11 0 R
			/OpenAction [3 0 R /FitH 280] /StructTreeRoot 14 0 R /MarkInfo << /Marked true >>
			/Dests << /sitio [3 0 R /FitR 20 30 120 130] /corto [3 0 R /XYZ 110] /quieto [4 0 R /XYZ 10 20 0] >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 220 320] /CropBox [10 10 210 310] /TrimBox [20 20 200 300] /BleedBox [10 10 210 310]
			/Resources << /Pattern << /P1 7 0 R >> /Font << /Helv << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >>
			/VP [<< /Type /Viewport /BBox [10 10 110 110] /Measure << /Subtype /RL /R (1:50) /X [<< /U (m) /C 0.5 >> << /U (cm) /C 100 >>] >> >>]
			/Contents 6 0 R /Annots [8 0 R 9 0 R 10 0 R 13 0 R 21 0 R] /Thumb 7 0 R >>`,
		`<< /Type /Page /Parent 2 0 R /Rotate 90 /MediaBox [0 0 200 300] /Contents 12 0 R /Annots [<< /Type /Annot /Subtype /Link /Rect [10 20 30 40] /Dest [3 0 R /XYZ 110 210 null] >>] >>`,
		`<< /Type /Page /Parent 2 0 R /UserUnit 2 /MediaBox [0 0 100 150] /Contents 12 0 R >>`,
		flujo(``, `1 0 0 rg 0 0 220 9 re f /Pattern cs /P1 scn 20 20 60 60 re f 0 0 1 rg 110 160 100 150 re f`),
		flujo(`/Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 20 20] /XStep 20 /YStep 20 /Resources << >> /Matrix [1 0 0 1 10 10]`, `0 1 0 rg 0 0 10 20 re f`),
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /Rect [30 200 90 220] /P 3 0 R /BS << /S /S >> /MK << /BC [0] >> >>`,
		`<< /Type /Annot /Subtype /Line /Rect [30 100 90 120] /L [35 110 85 110] /Border [0 0 2 [3 1]] /LL 8 /RD [1 1 1 1] /DA (/Helv 9 Tf)
			/Measure 22 0 R /DS (font: Helvetica 12pt; color:#000000)
			/RC (<p style="font-size:14.0pt">hola</p>) >>`,
		`<< /Type /Annot /Subtype /Ink /Rect [100 100 140 140] /InkList [[100 100 140 140] [100 140 140 100]] /BS 13 0 R >>`,
		`<< /Type /Outlines /First 15 0 R /Last 15 0 R /Count 1 >>`,
		flujo(``, `0 0 1 rg 0 0 20 20 re f`),
		`<< /W 3 /D [2 1] >>`,
		`<< /Type /StructTreeRoot /K 16 0 R >>`,
		`<< /Title (Uno) /Parent 11 0 R /Dest [3 0 R /XYZ 10 310 0] >>`,
		`<< /Type /StructElem /S /Document /P 14 0 R /K [17 0 R 18 0 R 19 0 R 23 0 R] >>`,
		`<< /Type /StructElem /S /Figure /P 16 0 R /Pg 3 0 R /A << /O /Layout /BBox [20 20 80 80] >> >>`,
		`<< /Type /StructElem /S /Figure /P 16 0 R /K << /Type /MCR /Pg 3 0 R /MCID 0 >> /A [<< /O /Layout /BBox [20 20 80 80] >> 0] >>`,
		`<< /Type /StructElem /S /Figure /P 16 0 R /Pg 4 0 R /A << /O /Layout /BBox [20 20 80 80] >> >>`,
		`<< /FT /Tx /T (padre) /DA (/Helv 12 Tf) /Kids [21 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 20 0 R /T (hijo) /Rect [30 240 90 260] /P 3 0 R >>`,
		`<< /Subtype /RL /R (1:1) /X [<< /U (mm) /C 0.5 >>] /D [<< /U (mm) /C 1 >>] >>`,
		`<< /Type /StructElem /S /Figure /P 16 0 R /K [<< /Type /MCR /Pg 3 0 R /MCID 1 >>] /A << /O /Layout /BBox [20 20 80 80] >> >>`,
	}
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

func conOtroTamano(t *testing.T, d *PDFDoc, fields map[string]string) *PDFDoc {
	t.Helper()
	fields["op"] = "tamano"
	r, err := ApplyToolOperation(d, fields)
	if err != nil {
		t.Fatal(err)
	}
	out, err := LeerPDF(r.Data)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func casiIguales(a []float64, b ...float64) bool {
	return slices.EqualFunc(a, b, func(x, y float64) bool { return math.Abs(x-y) < 0.01 })
}

func TestCambiarElTamanoDeLasPaginas(t *testing.T) {
	d := paginasConDeTodo(t)
	out := conOtroTamano(t, d, map[string]string{"papel": "400,600", "paginas": "1"})
	p := out.paginas[0]
	if p.Ancho != 400 || p.Alto != 600 || p.dict["CropBox"] != nil && p.Caja != p.media || p.dict["Thumb"] != nil {
		t.Fatalf("la hoja mide %g × %g, %v", p.Ancho, p.Alto, p.dict)
	}
	if otra := out.paginas[1]; otra.Ancho != d.paginas[1].Ancho || otra.media != d.paginas[1].media {
		t.Error("ha cambiado una página que no se pedía")
	}
	l := &lienzo{d: out}
	reales := l.reales
	// De [10 10 210 310] a [0 0 400 600]: se resta 10 y se dobla.
	if v := reales(p.dict["TrimBox"]); !casiIguales(v, 20, 20, 380, 580) {
		t.Errorf("/TrimBox = %v", v)
	}
	if p.dict["BleedBox"] != nil {
		t.Error("una /BleedBox igual a la página entera se vuelve la de la hoja")
	}

	anots, _ := out.resolver(p.dict["Annots"]).(pdfArray)
	anot := func(i int) pdfDict { a, _ := out.resolver(anots[i]).(pdfDict); return a }
	campo, linea, tinta := anot(0), anot(1), anot(2)
	if da := comoCadena(anot(4)["DA"]); da != "/Helv 24 Tf" {
		t.Errorf("la letra del campo que la toma de su padre es %q", da)
	}
	if tinta["DA"] != nil {
		t.Errorf("la tinta no lleva letra, y ahora %v", tinta["DA"])
	}
	if c := out.CamposDelFormulario(); len(c) != 2 || c[0].Nombre != "nombre" || c[1].Nombre != "padre.hijo" {
		t.Errorf("los campos son %+v", c)
	}
	if v := reales(campo["Rect"]); !casiIguales(v, 40, 380, 160, 420) {
		t.Errorf("el campo está en %v", v)
	}
	if da := comoCadena(campo["DA"]); da != "/Helv 20 Tf 0 g" {
		t.Errorf("la letra del campo es %q", da)
	}
	if bs, _ := out.resolver(campo["BS"]).(pdfDict); comoReal(bs["W"]) != 2 {
		t.Errorf("el borde del campo es %v", bs)
	}
	for k, v := range map[pdfName][]float64{"Rect": {40, 180, 160, 220}, "L": {50, 200, 150, 200}, "RD": {2, 2, 2, 2}} {
		if va := reales(linea[k]); !casiIguales(va, v...) {
			t.Errorf("la línea: /%s = %v, quería %v", k, va, v)
		}
	}
	borde, _ := out.resolver(linea["Border"]).(pdfArray)
	if len(borde) != 4 || comoReal(borde[2]) != 4 || !casiIguales(reales(borde[3]), 6, 2) || comoReal(linea["LL"]) != 16 {
		t.Errorf("la línea: /Border = %v, /LL = %v", borde, linea["LL"])
	}
	if da, ds, rc := comoCadena(linea["DA"]), comoCadena(linea["DS"]), comoCadena(linea["RC"]); da != "/Helv 18 Tf" ||
		ds != "font: Helvetica 24pt; color:#000000" || rc != `<p style="font-size:28pt">hola</p>` {
		t.Errorf("la letra de la línea: %q, %q, %q", da, ds, rc)
	}
	trazos, _ := out.resolver(tinta["InkList"]).(pdfArray)
	if len(trazos) != 2 || !casiIguales(reales(trazos[1]), 180, 260, 260, 180) {
		t.Errorf("la tinta va por %v", trazos)
	}
	if bs, _ := out.resolver(tinta["BS"]).(pdfDict); comoReal(bs["W"]) != 6 || !casiIguales(reales(bs["D"]), 4, 2) {
		t.Errorf("el trazo de la tinta es %v", bs)
	}

	// Lo que se midió sigue midiendo lo mismo.
	factor := func(quien pdfDict, eje pdfName, i int) (float64, string) {
		m, _ := out.resolver(quien["Measure"]).(pdfDict)
		f, _ := out.resolver(m[eje]).(pdfArray)
		if i >= len(f) {
			return 0, ""
		}
		uno, _ := out.resolver(f[i]).(pdfDict)
		return comoReal(out.resolver(uno["C"])), comoCadena(out.resolver(m["R"]))
	}
	if x, r := factor(linea, "X", 0); x != 0.25 || r != "1:0.5" {
		t.Errorf("la medida de la línea: %g, %q", x, r)
	}
	if v, _ := factor(linea, "D", 0); v != 1 {
		t.Errorf("de una unidad a otra no cambia nada: %g", v)
	}
	zonas, _ := out.resolver(p.dict["VP"]).(pdfArray)
	zona, _ := out.resolver(zonas[0]).(pdfDict)
	x, r := factor(zona, "X", 0)
	if cm, _ := factor(zona, "X", 1); !casiIguales(reales(zona["BBox"]), 0, 0, 200, 200) || x != 0.25 || cm != 100 || r != "1:25" {
		t.Errorf("la zona medida: %v, %g, %q", zona, x, r)
	}
}

func TestLosDestinosVanConLaPagina(t *testing.T) {
	out := conOtroTamano(t, paginasConDeTodo(t), map[string]string{"papel": "400,600", "paginas": "1"})
	l := &lienzo{d: out}
	cat := out.catalogo()
	indice, _ := out.resolver(cat["Outlines"]).(pdfDict)
	uno, _ := out.resolver(indice["First"]).(pdfDict)
	dests, _ := out.resolver(cat["Dests"]).(pdfDict)
	anots, _ := out.resolver(out.paginas[1].dict["Annots"]).(pdfArray)
	enlace, _ := out.resolver(anots[0]).(pdfDict)
	for nombre, c := range map[string]struct {
		dest   pdfObj
		quiero []float64
	}{
		"marcador": {uno["Dest"], []float64{0, 600, 0}},
		"apertura": {cat["OpenAction"], []float64{540}},
		"nombre":   {dests["sitio"], []float64{20, 40, 220, 240}},
		"a medias": {dests["corto"], []float64{200}},
		"de otra":  {dests["quieto"], []float64{10, 20, 0}},
		// Lo que era null, que es «como esté», se queda.
		"enlace": {enlace["Dest"], []float64{200, 400, 0}},
	} {
		v, _ := out.resolver(c.dest).(pdfArray)
		if len(v) < 3 {
			t.Errorf("%s: %v", nombre, v)
			continue
		}
		if va := l.reales(v[2:]); !casiIguales(va, c.quiero...) {
			t.Errorf("%s: va a %v, quería %v", nombre, va, c.quiero)
		}
	}
	if v, _ := out.resolver(enlace["Dest"]).(pdfArray); !esNulo(v[4]) {
		t.Errorf("el zoom del enlace era null y es %v", v[4])
	}
	if v := l.reales(enlace["Rect"]); !casiIguales(v, 10, 20, 30, 40) {
		t.Errorf("el enlace es de una página que no cambia, y está en %v", v)
	}

	// Las cajas de las figuras etiquetadas van en las coordenadas de su página.
	raiz, _ := out.resolver(cat["StructTreeRoot"]).(pdfDict)
	doc, _ := out.resolver(raiz["K"]).(pdfDict)
	if doc == nil {
		lista, _ := out.resolver(raiz["K"]).(pdfArray)
		doc, _ = out.resolver(lista[0]).(pdfDict)
	}
	figuras, _ := out.resolver(doc["K"]).(pdfArray)
	for i, quiero := range [][]float64{{20, 20, 140, 140}, {20, 20, 140, 140}, {20, 20, 80, 80}, {20, 20, 140, 140}} {
		f, _ := out.resolver(figuras[i]).(pdfDict)
		a, _ := out.resolver(f["A"]).(pdfDict)
		if lista, ok := out.resolver(f["A"]).(pdfArray); ok {
			a, _ = out.resolver(lista[0]).(pdfDict)
		}
		if v := l.reales(a["BBox"]); !casiIguales(v, quiero...) {
			t.Errorf("la figura %d está en %v, quería %v", i, v, quiero)
		}
	}
}

func esNulo(v pdfObj) bool {
	_, nulo := v.(pdfNull)
	return nulo || v == nil
}

// Lo que se ve es lo de antes en otro papel: los mosaicos se mueven con lo que rellenan, y lo que
// escondía el recorte sigue sin verse.
func TestElDibujoVaConLaPagina(t *testing.T) {
	d := paginasConDeTodo(t)
	for nombre, c := range map[string]struct {
		pagina int
		campos map[string]string
		x, y   int // dónde queda la esquina de la página de antes, a 1 punto por píxel
		escala float64
	}{
		"mayor y ajustada":       {0, map[string]string{"papel": "500,600"}, 50, 0, 2},
		"a la izquierda":         {0, map[string]string{"papel": "500,600", "posicion": "superior-izquierda"}, 0, 0, 2},
		"a la derecha":           {0, map[string]string{"papel": "500,600", "posicion": "inferior-derecha"}, 100, 0, 2},
		"arriba":                 {0, map[string]string{"papel": "400,700", "posicion": "superior-centro"}, 0, 0, 2},
		"abajo":                  {0, map[string]string{"papel": "400,700", "posicion": "inferior-centro"}, 0, 100, 2},
		"mayor sin ampliar":      {0, map[string]string{"papel": "400,500", "contenido": "reducir"}, 100, 100, 1},
		"menor y reducida":       {0, map[string]string{"papel": "100,150", "contenido": "reducir"}, 0, 0, 0.5},
		"menor sin reducir":      {0, map[string]string{"papel": "100,100", "contenido": "igual", "orientacion": "vertical"}, -50, -100, 1},
		"con margen":             {0, map[string]string{"papel": "440,640", "margen": "20"}, 20, 20, 2},
		"tumbada, sin decirlo":   {1, map[string]string{"papel": "400,600"}, 0, 0, 2},
		"tumbada, puesta de pie": {1, map[string]string{"papel": "600,400", "orientacion": "vertical"}, 0, 167, 1.3333},
		"en unidades dobles":     {2, map[string]string{"papel": "400,500", "contenido": "igual"}, 100, 100, 2},
	} {
		t.Run(nombre, func(t *testing.T) {
			antes, err := d.RenderizarPaginaRGBA(c.pagina, OpcionesRender{Escala: c.escala, SinAnotaciones: true})
			if err != nil {
				t.Fatal(err)
			}
			out := conOtroTamano(t, d, c.campos)
			ahora, err := out.RenderizarPaginaRGBA(c.pagina, OpcionesRender{Escala: 1, SinAnotaciones: true})
			if err != nil {
				t.Fatal(err)
			}
			var hoja [2]int
			if _, err := fmt.Sscanf(c.campos["papel"], "%d,%d", &hoja[0], &hoja[1]); err != nil {
				t.Fatal(err)
			}
			if c.pagina == 1 {
				hoja[0], hoja[1] = hoja[1], hoja[0]
			}
			if va := [2]int{ahora.Rect.Dx(), ahora.Rect.Dy()}; va != hoja {
				t.Fatalf("la hoja se ve de %v, quería %v", va, hoja)
			}
			fuera, distintos := 0, 0
			for y := range ahora.Rect.Dy() {
				for x := range ahora.Rect.Dx() {
					va, quiero := ahora.RGBAAt(x, y), antes.RGBAAt(0, 0)
					quiero.R, quiero.G, quiero.B = 255, 255, 255
					dentro := x >= c.x && y >= c.y && x < c.x+antes.Rect.Dx() && y < c.y+antes.Rect.Dy()
					if dentro {
						quiero = antes.RGBAAt(x-c.x, y-c.y)
					}
					if va != quiero {
						if dentro {
							distintos++
						} else {
							fuera++
						}
					}
				}
			}
			topes := [2]int{}
			if c.escala == 1.3333 { // el borde de una figura cae en medio de un píxel
				topes = [2]int{ahora.Rect.Dx() * ahora.Rect.Dy() / 100, ahora.Rect.Dy()}
			}
			if distintos > topes[0] || fuera > topes[1] {
				t.Errorf("%d píxeles distintos dentro y %d fuera", distintos, fuera)
			}
		})
	}
}

func TestUnMosaicoSeEscribeUnaVez(t *testing.T) {
	pagina := `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 300] /Contents 6 0 R /Resources << /Pattern << /P1 5 0 R /P2 << /PatternType 2 /Shading << /ShadingType 2 /ColorSpace /DeviceGray /Coords [0 0 200 0] /Function << /FunctionType 2 /Domain [0 1] /N 1 >> >> >> /P3 null >> >> >>`
	d := reabrir(t, pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`, pagina, strings.Replace(pagina, "[0 0 200 0]", "[0 0 0 300]", 1),
		"<< /PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 20 20] /XStep 20 /YStep 20 /Resources << >> /Length 17 >>\nstream\n0 0 10 20 re f   \nendstream",
		"<< /Length 1 >>\nstream\nn\nendstream",
	}))
	out := conOtroTamano(t, d, map[string]string{"papel": "400,600"})
	var refs [2]pdfRef
	for i := range refs {
		recursos, _ := out.resolver(out.paginas[i].dict["Resources"]).(pdfDict)
		mosaicos, _ := out.resolver(recursos["Pattern"]).(pdfDict)
		refs[i], _ = mosaicos["P1"].(pdfRef)
		degradado, _ := out.resolver(mosaicos["P2"]).(pdfDict)
		if v := (&lienzo{d: out}).reales(degradado["Matrix"]); !casiIguales(v, 2, 0, 0, 2, 0, 0) {
			t.Errorf("el degradado de la página %d va con %v", i+1, v)
		}
		sombra, _ := out.resolver(degradado["Shading"]).(pdfDict)
		if v := (&lienzo{d: out}).reales(sombra["Coords"]); !casiIguales(v, 0, 0, [2]float64{200, 0}[i], [2]float64{0, 300}[i]) {
			t.Errorf("la página %d lleva el degradado de otra: %v", i+1, v)
		}
	}
	if refs[0] != refs[1] || refs[0].Num == 0 {
		t.Errorf("el mosaico de las dos páginas es %v", refs)
	}
}

// Las cajas de imprenta se quedan con lo que se veía de ellas; la que no dice nada, fuera.
func TestLasCajasDeImprentaVanConLaPagina(t *testing.T) {
	for caja, c := range map[string]struct {
		campos map[string]string
		quiero []float64
	}{
		"[20 30 120 130]":    {map[string]string{"papel": "400,600"}, []float64{40, 60, 240, 260}},
		"[-50 -50 100 100]":  {map[string]string{"papel": "440,640", "margen": "20"}, []float64{20, 20, 220, 220}},
		"[0 0 200 300]":      {map[string]string{"papel": "440,640", "margen": "20"}, nil},
		"[0.3 0.3 200 300]":  {map[string]string{"papel": "440,640", "margen": "20"}, nil},
		"[0 10 200 300]":     {map[string]string{"papel": "400,600"}, []float64{0, 20, 400, 600}},
		"[10 0 200 300]":     {map[string]string{"papel": "400,600"}, []float64{20, 0, 400, 600}},
		"[20 30 20.5 130]":   {map[string]string{"papel": "2000,3000"}, nil},
		"[20 30 120 30.5]":   {map[string]string{"papel": "2000,3000"}, nil},
		"[20 30 24 130]":     {map[string]string{"papel": "100,150"}, nil},
		"[20 30 120 34]":     {map[string]string{"papel": "100,150"}, nil},
		"[210 310 250 350]":  {map[string]string{"papel": "440,640", "margen": "20"}, nil},
		"[120 130 20 30]":    {map[string]string{"papel": "400,600"}, []float64{40, 60, 240, 260}},
		"[20 30 27 36.9999]": {map[string]string{"papel": "100,150"}, []float64{10, 15, 13.5, 18.5}},
	} {
		d := reabrir(t, pdfMinimo(t, `<< /Size 4 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 300] /ArtBox ` + caja + ` >>`,
		}))
		out := conOtroTamano(t, d, c.campos)
		if v := (&lienzo{d: out}).reales(out.paginas[0].dict["ArtBox"]); !casiIguales(v, c.quiero...) {
			t.Errorf("%s: %v, quería %v", caja, v, c.quiero)
		}
	}
}

// Rehace el documento: con firmas, pregunta antes.
func TestElTamanoDeLoFirmadoPregunta(t *testing.T) {
	firmado, err := os.ReadFile("testdata/pdf/certificacion-p1.pdf")
	if err != nil {
		t.Fatal(err)
	}
	o := TamanoDePagina{Papel: [2]float64{400, 600}, Contenido: ContenidoAjustado}
	d := reabrir(t, firmado)
	if _, err := CambiarTamanoPDF(d, o); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("sin preguntar: %v", err)
	}
	d.PermitirInvalidarFirmas()
	if _, err := CambiarTamanoPDF(d, o); err != nil {
		t.Error(err)
	}
}

func TestTamanosQueNoSePueden(t *testing.T) {
	d := paginasConDeTodo(t)
	for nombre, c := range map[string]map[string]string{
		"sin papel":             {},
		"un lado solo":          {"papel": "400"},
		"diminuto":              {"papel": "400,9"},
		"enorme":                {"papel": "400,14401"},
		"una letra":             {"papel": "400,a"},
		"otra orientación":      {"papel": "400,600", "orientacion": "torcida"},
		"otro contenido":        {"papel": "400,600", "contenido": "estirar"},
		"todo margen":           {"papel": "400,600", "margen": "200"},
		"otra posición":         {"papel": "400,600", "posicion": "medio"},
		"una página que no hay": {"papel": "400,600", "paginas": "9"},
	} {
		c["op"] = "tamano"
		if _, err := ApplyToolOperation(d, c); err == nil {
			t.Errorf("%s: se ha aceptado", nombre)
		}
	}
	igual := docDePrueba(t, "hola")
	p := igual.paginas[0]
	_, err := CambiarTamanoPDF(igual, TamanoDePagina{Papel: [2]float64{p.Alto, p.Ancho}, Contenido: ContenidoAjustado})
	var fallo *OperationFailure
	if !errors.As(err, &fallo) || fallo.Code != "pdf_size_same" {
		t.Errorf("ya medía eso: %v", err)
	}
	if out := conOtroTamano(t, igual, map[string]string{"papel": numPDF(p.Alto) + "," + numPDF(p.Ancho), "orientacion": "horizontal"}); out.paginas[0].Ancho != p.Alto {
		t.Errorf("tumbada a propósito, mide %g", out.paginas[0].Ancho)
	}
	if s := textos(t, mustBytes(t, igual))[0]; !strings.Contains(s, "hola") {
		t.Errorf("el texto es %q", s)
	}
}

func mustBytes(t *testing.T, d *PDFDoc) []byte {
	t.Helper()
	b, err := CambiarTamanoPDF(d, TamanoDePagina{Papel: [2]float64{300, 300}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestElTamanoConservaElFormulario(t *testing.T) {
	out := conOtroTamano(t, paginasConDeTodo(t), map[string]string{"papel": "400,600"})
	campos := out.CamposDelFormulario()
	if len(campos) != 2 || campos[0].Nombre != "nombre" || campos[1].Nombre != "padre.hijo" {
		t.Fatalf("quedan %+v", campos)
	}
	if r := campos[0].Rect; !casiIguales(r[:], 40, 380, 160, 420) {
		t.Errorf("el campo va a %v", r)
	}
	if r, err := RellenarFormularioPDF(out, map[string]string{"nombre": "Ana"}); err != nil {
		t.Error(err)
	} else if v := reabrir(t, r).CamposDelFormulario()[0].Valor; v != "Ana" {
		t.Errorf("rellenado dice %q", v)
	}
}

// Un degradado escrito dentro de los recursos, sin objeto propio, también va con la página.
func TestUnDegradadoSueltoVaConLaPagina(t *testing.T) {
	const c = "/Pattern cs /S1 scn 0 0 200 300 re f"
	d := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 300] /Contents 4 0 R /Resources << /Pattern << /S1 <<
			/PatternType 2 /Shading << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 200 0]
			/Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> >> >> >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(c), c),
	}))
	ahora, err := conOtroTamano(t, d, map[string]string{"papel": "400,600"}).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct{ en, rojo int }{{10, 249}, {200, 128}, {390, 6}} {
		if p := ahora.RGBAAt(x.en, 300); math.Abs(float64(p.R)-float64(x.rojo)) > 6 {
			t.Errorf("en %d el rojo es %d, quería %d", x.en, p.R, x.rojo)
		}
	}
}
