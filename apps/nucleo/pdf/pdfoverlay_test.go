// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de la superposición de texto (marcas de agua, encabezados/pies y
// numeración Bates).
//
// Lo que hay que demostrar aquí es que la capa se AÑADE y no SUSTITUYE: el
// contenido original tiene que seguir estando después. Un fallo en esa dirección
// no daría ningún error —el PDF sería válido— y se llevaría por delante el
// documento del usuario, así que cada caso vuelve a leer la salida y comprueba
// que lo de antes sigue ahí.
package pdf

import (
	"fmt"
	"image"
	"strings"
	"testing"
)

// textoDeTodasLasPaginas concatena el texto plano de un PDF ya escrito.
func textoDeTodasLasPaginas(t *testing.T, datos []byte) []string {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("releer el PDF: %v", err)
	}
	out := make([]string, d.NumPaginas())
	for i := range out {
		s, err := d.TextoPlano(i)
		if err != nil {
			t.Fatalf("TextoPlano(%d): %v", i, err)
		}
		out[i] = s
	}
	return out
}

func TestMarcaDeAguaNoBorraElContenido(t *testing.T) {
	doc := docDePrueba(t, "contrato importante", "segunda hoja")

	datos, err := MarcaDeAguaPDF(doc, "BORRADOR")
	if err != nil {
		t.Fatalf("MarcaDeAguaPDF: %v", err)
	}
	paginas := textoDeTodasLasPaginas(t, datos)
	if len(paginas) != 2 {
		t.Fatalf("páginas = %d, quería 2", len(paginas))
	}
	for i, quiero := range []string{"contrato importante", "segunda hoja"} {
		if !strings.Contains(paginas[i], quiero) {
			t.Errorf("la página %d perdió su contenido: %q", i, paginas[i])
		}
		if !strings.Contains(paginas[i], "BORRADOR") {
			t.Errorf("la página %d no lleva la marca de agua: %q", i, paginas[i])
		}
	}
}

func TestMarcaDeAguaLlevaOpacidad(t *testing.T) {
	// Sin ExtGState la marca taparía el texto de debajo en vez de velarlo.
	doc := docDePrueba(t, "x")
	datos, err := MarcaDeAguaPDF(doc, "CONFIDENCIAL")
	if err != nil {
		t.Fatalf("MarcaDeAguaPDF: %v", err)
	}
	if !strings.Contains(string(datos), "ExtGState") {
		t.Error("la marca de agua no declara /ExtGState: saldría opaca")
	}
	if !strings.Contains(string(datos), "/SytueCapaGS gs") {
		t.Error("el flujo de la capa no aplica el estado gráfico de opacidad")
	}
}

func TestNumerarPaginas(t *testing.T) {
	doc := docDePrueba(t, "a", "b", "c")

	datos, err := NumerarPaginasPDF(doc, "", "")
	if err != nil {
		t.Fatalf("NumerarPaginasPDF: %v", err)
	}
	paginas := textoDeTodasLasPaginas(t, datos)
	for i, quiero := range []string{"1 / 3", "2 / 3", "3 / 3"} {
		if !strings.Contains(paginas[i], quiero) {
			t.Errorf("página %d = %q, quería que contuviera %q", i, paginas[i], quiero)
		}
	}
}

func TestNumeracionBatesRellenaConCeros(t *testing.T) {
	// La numeración Bates identifica cada página de un expediente de forma única;
	// el relleno con ceros es lo que hace que ordenen bien como texto.
	doc := docDePrueba(t, "a", "b")

	datos, err := NumeracionBatesPDF(doc, "ACME-", 998, 6)
	if err != nil {
		t.Fatalf("NumeracionBatesPDF: %v", err)
	}
	paginas := textoDeTodasLasPaginas(t, datos)
	if !strings.Contains(paginas[0], "ACME-000998") {
		t.Errorf("página 0 = %q, quería ACME-000998", paginas[0])
	}
	// Y el correlativo sigue al pasar de página, empezando donde se le dijo.
	if !strings.Contains(paginas[1], "ACME-000999") {
		t.Errorf("página 1 = %q, quería ACME-000999", paginas[1])
	}
}

func TestBatesPorDefectoSeisDigitosDesdeUno(t *testing.T) {
	doc := docDePrueba(t, "a")
	datos, err := NumeracionBatesPDF(doc, "EXP", 0, 0)
	if err != nil {
		t.Fatalf("NumeracionBatesPDF: %v", err)
	}
	if got := textoDeTodasLasPaginas(t, datos)[0]; !strings.Contains(got, "EXP000001") {
		t.Errorf("= %q, quería EXP000001", got)
	}
}

func TestEncabezadoYPie(t *testing.T) {
	doc := docDePrueba(t, "cuerpo")

	datos, err := EncabezadoPiePDF(doc, "Confidencial", CapaSuperiorCen)
	if err != nil {
		t.Fatalf("EncabezadoPiePDF: %v", err)
	}
	got := textoDeTodasLasPaginas(t, datos)[0]
	if !strings.Contains(got, "Confidencial") || !strings.Contains(got, "cuerpo") {
		t.Errorf("= %q; deberían estar el encabezado y el cuerpo", got)
	}
}

func TestCapaSoloEnAlgunasPaginas(t *testing.T) {
	doc := docDePrueba(t, "uno", "dos", "tres")

	datos, err := SuperponerTextoPDF(doc, CapaTexto{
		Texto:       "SOLO AQUI",
		Posicion:    CapaInferiorCen,
		SoloPaginas: []int{1},
	})
	if err != nil {
		t.Fatalf("SuperponerTextoPDF: %v", err)
	}
	paginas := textoDeTodasLasPaginas(t, datos)
	if strings.Contains(paginas[0], "SOLO AQUI") {
		t.Error("la página 0 no debía llevar la capa")
	}
	if !strings.Contains(paginas[1], "SOLO AQUI") {
		t.Error("la página 1 debía llevar la capa")
	}
	if strings.Contains(paginas[2], "SOLO AQUI") {
		t.Error("la página 2 no debía llevar la capa")
	}
	// Y ninguna pierde lo suyo.
	for i, quiero := range []string{"uno", "dos", "tres"} {
		if !strings.Contains(paginas[i], quiero) {
			t.Errorf("la página %d perdió su contenido: %q", i, paginas[i])
		}
	}
}

func TestCapaSinTextoFalla(t *testing.T) {
	doc := docDePrueba(t, "x")
	if _, err := SuperponerTextoPDF(doc, CapaTexto{Texto: "   "}); err == nil {
		t.Error("una capa sin texto debería fallar en vez de escribir una vacía")
	}
}

func TestCapaConservaLaFuenteOriginal(t *testing.T) {
	// La letra de la capa va en su propio formulario: en los recursos de la página podría
	// llamarse como la del texto original, o como la de otra capa.
	doc := docDePrueba(t, "texto con su fuente")
	datos, err := EncabezadoPiePDF(doc, "pie", CapaInferiorCen)
	if err != nil {
		t.Fatalf("EncabezadoPiePDF: %v", err)
	}
	d2 := reabrir(t, datos)
	p, _ := d2.Pagina(0)
	rec, _ := d2.resolver(p.dict["Resources"]).(pdfDict)
	fuentes, _ := d2.resolver(rec["Font"]).(pdfDict)
	if fuentes["F1"] == nil || fuentes[letraDeCapa] != nil {
		t.Errorf("las fuentes de la página: %v; tenía F1 y no la de la capa", fuentes)
	}
	xobjetos, _ := d2.resolver(rec["XObject"]).(pdfDict)
	forma, ok := d2.resolver(xobjetos["SytueCapa"]).(*pdfStream)
	if !ok {
		t.Fatalf("la página no llama a la capa: %v", rec)
	}
	propios, _ := d2.resolver(forma.Dict["Resources"]).(pdfDict)
	if letras, _ := d2.resolver(propios["Font"]).(pdfDict); letras[letraDeCapa] == nil {
		t.Error("la capa no trae su fuente: el texto no se pintaría")
	}
}

// paginaEnBlanco es un PDF de una página vacía con esa caja y ese giro.
func paginaEnBlanco(t *testing.T, caja string, giro int) *PDFDoc {
	t.Helper()
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [%s] /Rotate %d /Contents 4 0 R >>`, caja, giro),
		"<< /Length 0 >>\nstream\n\nendstream",
	}
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

// En una página girada la capa va sobre la hoja como se ve: lo mismo que en una
// de esas medidas sin girar. Antes se ponía sobre la hoja sin girar, y en un
// escaneo apaisado el número Bates salía de lado y por otro borde: las 65
// páginas giradas del corpus.
func TestCapaEnPaginaGiradaComoSeVe(t *testing.T) {
	pintar := func(d *PDFDoc, capa CapaTexto) *image.RGBA {
		datos, err := SuperponerTextoPDF(d, capa)
		if err != nil {
			t.Fatal(err)
		}
		img, err := reabrir(t, datos).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	for _, pos := range []PosicionCapa{CapaInferiorDer, CapaSuperiorCen, CapaDiagonal} {
		capa := CapaTexto{Texto: "ACME-{pagina}", Posicion: pos}
		quiero := pintar(paginaEnBlanco(t, "0 0 400 300", 0), capa)
		for giro, caja := range map[int]string{90: "0 0 300 400", 180: "50 70 450 370", 270: "-20 30 280 430"} {
			got := pintar(paginaEnBlanco(t, caja, giro), capa)
			if got.Rect != quiero.Rect {
				t.Fatalf("girada %d: mide %v, no %v", giro, got.Rect, quiero.Rect)
			}
			distintos := 0
			for i := range got.Pix {
				if d := int(got.Pix[i]) - int(quiero.Pix[i]); d > 40 || d < -40 {
					distintos++
				}
			}
			if distintos > 0 {
				t.Errorf("%s, girada %d: %d muestras distintas de la página sin girar", pos, giro, distintos)
			}
		}
	}
}

// Las lenguas de la UE y el hebreo se escriben y se leen; lo que la letra no
// trae da un error que lo nombra. Antes, «?» y nadie lo decía.
func TestCapaEnCualquierLenguaDeLaUE(t *testing.T) {
	for _, texto := range []string{"ΕΜΠΙΣΤΕΥΤΙΚΟ", "ПОВЕРИТЕЛНО", "POUFNE — łódź", "Trúnaðarmál ő ű ħ", "סודי ביותר"} {
		datos, err := EncabezadoPiePDF(docDePrueba(t, "cuerpo"), texto, CapaSuperiorCen)
		if err != nil {
			t.Fatalf("%s: %v", texto, err)
		}
		if got := textoDeTodasLasPaginas(t, datos)[0]; !strings.Contains(got, texto) {
			t.Errorf("%q no se lee en la página: %q", texto, got)
		}
	}
	if _, err := MarcaDeAguaPDF(docDePrueba(t, "x"), "سري 机密"); err == nil || !strings.Contains(err.Error(), "机") {
		t.Errorf("lo que no se puede escribir debe decirse: %v", err)
	}
}

// La marca de agua va a la medida de la hoja y centrada, y un encabezado largo se
// achica para caber. La marca era siempre de 48 puntos: en un A4 no llegaba a la
// quinta parte de la diagonal, y en un plano ni se veía.
func TestTamanoDeLaCapa(t *testing.T) {
	tinta := func(d *PDFDoc, capa CapaTexto) (image.Rectangle, image.Rectangle) {
		datos, err := SuperponerTextoPDF(d, capa)
		if err != nil {
			t.Fatal(err)
		}
		img, err := reabrir(t, datos).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		caja := image.Rectangle{Min: img.Rect.Max, Max: img.Rect.Min}
		for y := range img.Rect.Dy() {
			for x := range img.Rect.Dx() {
				if img.RGBAAt(x, y).R < 200 {
					caja = image.Rect(min(caja.Min.X, x), min(caja.Min.Y, y), max(caja.Max.X, x+1), max(caja.Max.Y, y+1))
				}
			}
		}
		return caja, img.Rect
	}
	for _, hoja := range []string{"0 0 595 842", "0 0 1684 1191", "0 0 150 150"} {
		caja, papel := tinta(paginaEnBlanco(t, hoja, 0), CapaTexto{Texto: "BORRADOR", Posicion: CapaDiagonal})
		if f := float64(caja.Dx()) / float64(papel.Dx()); f < 0.55 || f > 0.85 {
			t.Errorf("hoja %s: la marca ocupa %.2f del ancho", hoja, f)
		}
		c, m := caja.Min.Add(caja.Max), papel.Max
		if dx, dy := max(c.X-m.X, m.X-c.X), max(c.Y-m.Y, m.Y-c.Y); dx > 4+m.X/50 || dy > 4+m.Y/50 {
			t.Errorf("hoja %s: la marca no está centrada: %v en %v", hoja, caja, papel)
		}
	}
	largo := strings.Repeat("Documento de trabajo ", 9)
	caja, papel := tinta(paginaEnBlanco(t, "0 0 595 842", 0), CapaTexto{Texto: largo, Posicion: CapaSuperiorCen})
	if caja.Min.X < 34 || caja.Max.X > papel.Max.X-34 || caja.Dx() < 500 {
		t.Errorf("el encabezado largo debe achicarse hasta caber entre los márgenes: %v", caja)
	}
}

// Un lector de pantalla no debe leer la capa como contenido.
func TestLaCapaEsUnArtefacto(t *testing.T) {
	for pos, clase := range map[PosicionCapa]string{CapaDiagonal: "Watermark", CapaSuperiorIzq: "Header", CapaInferiorDer: "Footer"} {
		datos, err := SuperponerTextoPDF(docDePrueba(t, "x"), CapaTexto{Texto: "capa", Posicion: pos})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(datos), "/Artifact <</Type /Pagination /Subtype /"+clase+">> BDC") {
			t.Errorf("%s: no va marcada como artefacto", pos)
		}
	}
}

func TestSuperponerSobreDocumentoSinPaginasFalla(t *testing.T) {
	if _, err := SuperponerTextoPDF(&PDFDoc{}, CapaTexto{Texto: "x"}); err == nil {
		t.Error("superponer sobre un documento sin páginas debería fallar")
	}
}

// La capa se coloca desde la esquina de la caja. En una página con /MediaBox
// [100 100 712 892] el número Bates iba a (540, 36), por debajo del papel: el
// documento salía «numerado» sin que se viera ningún número.
func TestBatesEnPaginaQueNoEmpiezaEnCero(t *testing.T) {
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [100 100 712 892] /Contents 4 0 R >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	datos, err := NumeracionBatesPDF(d, "EXP-", 1, 6)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := reabrir(t, datos).RenderizarPaginaPNG(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	// Abajo a la derecha, dentro del margen de media pulgada.
	if n := oscuros(t, raw, image.Rect(450, 740, 580, 760)); n < 50 {
		t.Errorf("el número Bates no se ve abajo a la derecha (%d píxeles oscuros)", n)
	}
}
