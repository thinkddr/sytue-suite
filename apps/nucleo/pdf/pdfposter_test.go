// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
)

// cuadros es una página de 200×100 vistos, dentro de un papel más grande, con un color distinto
// cada 20 puntos: lo que falte, sobre o esté cambiado de sitio se nota.
func cuadros(t *testing.T, giro int) *PDFDoc {
	t.Helper()
	ancho, alto := 200, 100
	if giro%180 != 0 {
		ancho, alto = 100, 200
	}
	var b strings.Builder
	for y := 0; y < alto; y += 20 {
		for x := 0; x < ancho; x += 20 {
			fmt.Fprintf(&b, "%.2f %.2f %.2f rg %d %d 20 20 re f ", float64(x)/200, float64(y)/200, float64((x+y)%60)/60, 50+x, 30+y)
		}
	}
	return reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R /PageLabels << /Nums [0 << /S /r >>] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /CropBox [50 30 %d %d] /Rotate %d /Contents 4 0 R >>`, 50+ancho, 30+alto, giro),
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", b.Len(), b.String()),
	}))
}

// Cortadas por sus marcas y puestas una junto a otra, las hojas son la página ampliada.
func TestElPosterCortadoYPegadoEsLaPagina(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90, 180, 270} {
		for _, solape := range []float64{0, 10} {
			d := cuadros(t, giro)
			o := OpcionesPoster{Escala: 2, Papel: [2]float64{200, 160}, Solape: solape}
			columnas, filas, papel := CuadriculaDePoster(200, 100, o)
			out, err := PosterPDF(d, o)
			if err != nil {
				t.Fatal(err)
			}
			r := reabrir(t, out)
			if columnas != 3 || filas != 2 || r.NumPaginas() != 6 {
				t.Fatalf("%d×%d, %d hojas", columnas, filas, r.NumPaginas())
			}
			pegado := image.NewRGBA(image.Rect(0, 0, 800, 400))
			for h := range 6 {
				img := pintada(t, r, h) // a 2 píxeles por punto
				if img.Rect.Dx() != int(2*papel[0]) || img.RGBAAt(20, 20) != (color.RGBA{255, 255, 255, 255}) {
					t.Fatalf("la hoja mide %v, o no tiene margen: %v", img.Rect, img.RGBAAt(20, 20))
				}
				// Lo que se ve entre los cortes de dentro, que van por la mitad de lo repetido.
				x0, y0 := float64(h%3)*(papel[0]-36-solape), float64(h/3)*(papel[1]-36-solape)
				dentro := image.Rect(36+int(solape), 36+int(solape), int(2*papel[0]-36-solape), int(2*papel[1]-36-solape))
				if h%3 == 0 {
					dentro.Min.X = 36
				}
				if h/3 == 0 {
					dentro.Min.Y = 36
				}
				draw.Draw(pegado, dentro.Add(image.Pt(int(2*x0)-36, int(2*y0)-36)), img, dentro.Min, draw.Src)
			}
			entera, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4})
			if err != nil {
				t.Fatal(err)
			}
			mismaHoja(t, fmt.Sprintf("giro %d, solape %v", giro, solape), pegado, entera)
		}
	}
}

func TestCuadriculaDePoster(t *testing.T) {
	t.Parallel()
	a4 := [2]float64{595, 842}
	for _, c := range []struct {
		ancho, alto float64
		o           OpcionesPoster
		dice        string
	}{
		{595, 842, OpcionesPoster{Escala: 1.8, Papel: a4, Solape: 14}, "2×2 [595 842]"},
		{595, 842, OpcionesPoster{Escala: 2, Papel: a4}, "2×4 [842 595]"}, // de pie serían nueve
		{842, 1191, OpcionesPoster{Escala: 1, Papel: a4, Solape: 14}, "2×2 [595 842]"},
		{1191, 842, OpcionesPoster{Escala: 1, Papel: a4, Solape: 14}, "2×2 [842 595]"},
		{100, 100, OpcionesPoster{Escala: 1, Papel: a4}, "1×1 [595 842]"},
		{559, 806, OpcionesPoster{Escala: 1, Papel: a4}, "1×1 [595 842]"}, // justa
		{595, 842, OpcionesPoster{Escala: 1.5}, "2×2 [595 842]"},
		{756, 100, OpcionesPoster{Escala: 1, Papel: [2]float64{792, 792}, Solape: 14}, "1×1 [792 792]"},
		{1248.3333333333335, 100, OpcionesPoster{Escala: 1.2, Papel: [2]float64{792, 792}, Solape: 14}, "2×1 [792 792]"},
	} {
		columnas, filas, papel := CuadriculaDePoster(c.ancho, c.alto, c.o)
		if got := fmt.Sprintf("%d×%d %v", columnas, filas, papel); got != c.dice {
			t.Errorf("%v×%v %+v: %s; quería %s", c.ancho, c.alto, c.o, got, c.dice)
		}
	}
}

// Las marcas dicen por dónde se corta y el rótulo, dónde va cada hoja.
func TestElPosterLlevaMarcasYRotulo(t *testing.T) {
	t.Parallel()
	r := disponer(t, PagePoster, map[string]string{
		"escala": "200", "papel": "200,160", "solape": "10", "marcas": "1", "rotulo": "Plano 日本, página {pagina}: {fila}-{columna}",
	}, cuadros(t, 0))
	if r.NumPaginas() != 6 {
		t.Fatalf("%d hojas", r.NumPaginas())
	}
	for h := range 6 {
		if dicho, quiere := dichoEn(t, r, h), fmt.Sprintf("Plano 日本, página i (1): %d-%d", h/3+1, h%3+1); dicho != quiere {
			t.Errorf("hoja %d: %q; quería %q", h+1, dicho, quiere)
		}
		img := pintada(t, r, h)
		oscuro := func(x, y float64) bool {
			return img.RGBAAt(int(2*x), int(2*y)).R < 200 || img.RGBAAt(int(2*x)-1, int(2*y)).R < 200 || img.RGBAAt(int(2*x), int(2*y)-1).R < 200
		}
		izq, der, arr, aba := 23.0, 177.0, 23.0, 137.0
		if h%3 == 0 {
			izq = 18
		}
		if h%3 == 2 { // el póster acaba antes que la hoja: 400 - 2·154
			der = 18 + 92
		}
		if h/3 == 0 {
			arr = 18
		} else {
			aba = 18 + 200 - 114
		}
		for _, p := range [][2]float64{{izq, 8}, {der, 8}, {izq, 152}, {der, 152}, {8, arr}, {8, aba}, {192, arr}, {192, aba}} {
			if !oscuro(p[0], p[1]) {
				t.Errorf("hoja %d: no hay marca en %v", h+1, p)
			}
		}
	}
	sin := disponer(t, PagePoster, map[string]string{"papel": "200,160"}, cuadros(t, 0))
	if c := pintada(t, sin, 0).RGBAAt(36, 16); c.R != 255 || dichoEn(t, sin, 0) != "" {
		t.Errorf("sin pedirlas hay marcas o rótulo: %v", c)
	}
}

// Lo que apunta a la página lleva a su primera hoja, y las hojas se numeran como hojas.
func TestElPosterConservaLosMarcadores(t *testing.T) {
	t.Parallel()
	r := disponer(t, PagePoster, map[string]string{"escala": "150", "paginas": "2,3"}, libroDePrueba(t, "uno", "es"))
	if got := indiceEscrito(r); r.NumPaginas() != 8 || got != "uno capitulo:0 >uno apartado:4" || r.Rotulos() != nil {
		t.Errorf("%d hojas, %q, %v", r.NumPaginas(), got, r.Rotulos())
	}
}

// Con varias por hoja, cada una se llama como su primera página; las de un folleto o un póster
// no son páginas de nada.
func TestComoSeLlamanLasHojas(t *testing.T) {
	t.Parallel()
	datos, err := EscribirRotulosPDF(paginasDePrueba(t, 5), []TramoDeRotulos{{Desde: 1, Estilo: "r"}, {Desde: 3, Estilo: "D", Primero: 7}})
	if err != nil {
		t.Fatal(err)
	}
	for op, quiere := range map[string]string{PageSheets: "i 7 8", "folleto": "", PagePoster: ""} {
		campos := map[string]string{"porhoja": "2", "escala": "50", "papel": "400,400"}
		if op == "folleto" {
			op, campos["folleto"] = PageSheets, "1"
		}
		got := ""
		if r := disponer(t, op, campos, reabrir(t, datos)).Rotulos(); r != nil {
			got = strings.Join(r.Paginas, " ")
		}
		if got != quiere {
			t.Errorf("%s: %q; quería %q", op, got, quiere)
		}
	}
}

func TestElPosterNoSeDesboca(t *testing.T) {
	t.Parallel()
	for campos, codigo := range map[string]string{
		"escala=2000 papel=200,200": "pdf_poster_too_big", "escala=5": "", "escala=x": "", "papel=595": "", "papel=50,50": "", "papel=100,100 solape=70": "pdf_poster_too_big", "solape=200": "", "anotaciones=x": "",
	} {
		pide := map[string]string{}
		for _, c := range strings.Fields(campos) {
			k, v, _ := strings.Cut(c, "=")
			pide[k] = v
		}
		_, err := ApplyPageLayout(PagePoster, pide, paginasDePrueba(t, 9))
		if err == nil {
			t.Errorf("%s no da error", campos)
		} else if f := DescribeOperationError(err); f.Status != 400 || (f.Code == "pdf_poster_too_big") != (codigo != "") {
			t.Errorf("%s: %+v", campos, f)
		}
	}
}

// Con los comentarios, sin ellos, o ni los campos: al dibujar, en una copia para el papel y al
// recomponer las hojas.
func TestQueSeImprime(t *testing.T) {
	t.Parallel()
	d := docConAnotaciones(t,
		`<< /Type /Annot /Subtype /Square /Rect [10 100 50 150] /IC [1 0 0] /C [1 0 0] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Rect [60 100 100 150] /MK << /BG [0 0 1] >> /AP << /N 7 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 40 50] /Length 25 >>\nstream\n0 0 1 rg 0 0 40 50 re f  \nendstream",
	)
	hay := func(img *image.RGBA) string {
		var rojo, azul bool
		for i := 0; i < len(img.Pix); i += 4 {
			rojo = rojo || img.Pix[i] == 255 && img.Pix[i+2] == 0
			azul = azul || img.Pix[i] == 0 && img.Pix[i+2] == 255
		}
		return fmt.Sprintf("comentario %v, campo %v", rojo, azul)
	}
	for ver, quiere := range map[string]string{
		"": "comentario true, campo true", "sin-comentarios": "comentario false, campo true", "solo-pagina": "comentario false, campo false",
	} {
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 2, Ver: QueSeImprime(ver)})
		if err != nil {
			t.Fatal(err)
		}
		if got := hay(img); got != quiere {
			t.Errorf("dibujada con %q: %s", ver, got)
		}
		for op, campos := range map[string]map[string]string{
			PagePrint: {"paginas": "1"}, PageSheets: {"porhoja": "2"}, PagePoster: {"escala": "50", "papel": "300,300"}, "folleto": {"folleto": "1"},
			"imagen": {"imagen": "1"},
		} {
			campos["anotaciones"] = ver
			if op == "imagen" {
				if got := hay(pintada(t, disponer(t, PagePrint, campos, d), 0)); got != quiere {
					t.Errorf("como imagen con %q: %s", ver, got)
				}
				continue
			}
			if op == "folleto" {
				op = PageSheets
			}
			r := disponer(t, op, campos, d)
			if op == PagePrint && (r.NumPaginas() != 1 || strings.Contains(string(r.buf), "/Square") != strings.Contains(quiere, "comentario true")) {
				t.Errorf("para imprimir una con %q quedan %d, o el comentario que no sale", ver, r.NumPaginas())
			}
			if got := hay(pintada(t, r, 0)); got != quiere {
				t.Errorf("%s con %q: %s", op, ver, got)
			}
			if anots, _ := r.resolver(r.paginas[0].dict["Annots"]).(pdfArray); op != PagePrint && len(anots) > 0 {
				t.Errorf("%s con %q: quedan %d anotaciones", op, ver, len(anots))
			}
		}
		lote, err := RenderView(t.Context(), d, map[string]string{"paginas": "1", "anotaciones": ver})
		if err != nil || strings.Contains(string(lote.Data), "ff0000") != strings.Contains(quiere, "comentario true") {
			t.Errorf("en un lote con %q: %v", ver, err)
		}
	}
	if _, err := RenderView(t.Context(), d, map[string]string{"paginas": "1", "anotaciones": "x"}); err == nil {
		t.Error("anotaciones=x no da error")
	}
}
