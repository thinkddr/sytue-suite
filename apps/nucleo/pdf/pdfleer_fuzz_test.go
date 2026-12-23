// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdf/pdftest"
)

// semillasDeLectura son PDFs pequeños que tocan las partes del lector que más
// se ejercitan: texto, figuras, imágenes, anotaciones, campos, flujos de
// objetos y firmas.
func semillasDeLectura(f *testing.F) [][]byte {
	const fuente = `/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> ` +
		`/XObject << /Im1 6 0 R >> >>`
	contenido := "BT /F1 12 Tf 10 50 Td (Hola) Tj ET 1 0 0 rg 10 10 30 30 re f " +
		"q 20 0 0 20 50 50 cm /Im1 Do Q 0 0 1 RG 2 w 0 0 m 100 100 l S"
	pagina := `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R ` + fuente +
		` /Annots [5 0 R 7 0 R] >>`
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [7 0 R] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		pagina,
		"<< /Length " + strconv.Itoa(len(contenido)) + " >>\nstream\n" + contenido + "\nendstream",
		`<< /Type /Annot /Subtype /Square /Rect [60 10 90 40] /C [0 1 0] /BE << /S /C /I 1 >> >>`,
		"<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Length 12 >>\n" +
			"stream\n\xff\x00\x00\x00\xff\x00\x00\x00\xff\xff\xff\xff\nendstream",
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (n) /V (valor) /Rect [10 70 90 90] /MK << /BC [0 0 0] >> >>`,
	}
	ficheros := []string{"sin-firmas-flujos.pdf", "firma-valida-flujos.pdf"}
	out := make([][]byte, 0, 3+len(ficheros))
	out = append(out,
		pdftest.Minimo(f, `<< /Size 4 /Root 1 0 R >>`, nil),
		pdftest.Minimo(f, `<< /Size 8 /Root 1 0 R >>`, objs),
		pdftest.Minimo(f, `<< /Size 7 /Root 1 0 R >>`, objetosDeColor()),
	)
	for _, nombre := range ficheros {
		datos, err := os.ReadFile(filepath.Join("testdata", "pdf", nombre))
		if err != nil {
			f.Fatal(err)
		}
		out = append(out, datos)
	}
	return out
}

// objetosDeColor es una página con lo que convierte colores: espacios
// calibrados y Lab, una tinta plana y un DeviceN con su transformación en
// PostScript, y sombreados de tipo 1 y 2. Sin ella el fuzzer no llegaba al NaN
// de una función que tumbaba la curva de un CalRGB (`TestColorNaNNoTumbaElPintado`).
func objetosDeColor() []string {
	contenido := "/C0 cs 0.5 scn 0 0 50 50 re f /C1 CS 50 10 -10 SCN 0 0 m 90 90 l S " +
		"/C2 cs 0.3 0.6 scn 60 60 20 20 re f /Sh0 sh /Sh1 sh"
	cal := `[/CalRGB << /WhitePoint [0.9505 1 1.089] /Gamma [1.8 2.2 2.4] >>]`
	ps := func(dominio, programa string) string {
		return "<< /FunctionType 4 /Domain [" + dominio + "] /Range [0 1 0 1 0 1] /Length " +
			strconv.Itoa(len(programa)) + " >>\nstream\n" + programa + "\nendstream"
	}
	return []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Resources << ` +
			`/ColorSpace << /C0 [/Separation /X ` + cal + ` 5 0 R] /C1 [/Lab << /WhitePoint [0.9505 1 1.089] >>] ` +
			`/C2 [/DeviceN [/A /B] ` + cal + ` 6 0 R] >> /Shading << ` +
			`/Sh0 << /ShadingType 2 /ColorSpace [/Separation /X ` + cal + ` 5 0 R] /Coords [0 0 100 0] ` +
			`/Function << /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >> >> ` +
			`/Sh1 << /ShadingType 1 /ColorSpace /DeviceRGB /Function 6 0 R >> >> >> >>`,
		"<< /Length " + strconv.Itoa(len(contenido)) + " >>\nstream\n" + contenido + "\nendstream",
		ps("0 1", "{ dup 0.5 mul exch dup 1 exch sub }"),
		ps("0 1 0 1", "{ 2 copy add 2 div }"),
	}
}

// FuzzLeerPDF: ningún fichero hace caer al lector. Se abre o se rechaza con un
// error, y lo que se abre se pinta, se lee, se verifica y se exporta sin caerse.
func FuzzLeerPDF(f *testing.F) {
	for _, s := range semillasDeLectura(f) {
		f.Add(s)
	}
	f.Fuzz(func(_ *testing.T, datos []byte) {
		recorrerDocumento(datos)
	})
}

// recorrerDocumento abre el PDF y, si se abre, hace con él lo que hace la app:
// pintarlo, sacar su texto, listar lo que lleva, verificar y exportar.
func recorrerDocumento(datos []byte) {
	if len(datos) > 1<<20 {
		return
	}
	d, err := LeerPDF(datos)
	if err != nil {
		return
	}
	for i := 0; i < d.NumPaginas() && i < 2; i++ {
		_, _ = d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: 0.25})
		_, _ = d.RenderizarPaginaSVG(i, OpcionesRender{Escala: 0.25})
		_, _ = d.TextoDePagina(i)
		_, _ = d.ImagenesColocadas(i)
	}
	_ = d.CamposDelFormulario()
	_ = d.AnotacionesDelDocumento()
	_ = d.EnlacesDelDocumento()
	_ = d.IndiceDelDocumento()
	_ = d.AdjuntosDelDocumento()
	_ = d.CapasDelDocumento()
	_ = d.PortfolioDelDocumento()
	_ = d.FormularioXFA()
	_ = d.FirmasDelDocumento()
	_ = d.VerificarFirmas(OpcionesVerificacion{})
	_ = d.ComprobarArchivo()
	_, _ = d.ExportarXFDF("f.pdf")
	_, _ = d.ExportarComentariosFDF("f.pdf")
	_, _ = d.ExportarComentariosXFDF("f.pdf")
}

// FuzzImportarComentarios: ningún fichero de comentarios hace caer a quien lo trae, y el
// documento que queda se abre.
func FuzzImportarComentarios(f *testing.F) {
	pagina := pdftest.Minimo(f, `<< /Size 5 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`, `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Rotate 90 >>`,
	})
	d, err := LeerPDF(pagina)
	if err != nil {
		f.Fatal(err)
	}
	f.Add([]byte(xfdfDeAcrobat))
	con, _, err := ImportarComentariosPDF(d, []byte(xfdfDeAcrobat))
	if err != nil {
		f.Fatal(err)
	}
	if d, err = LeerPDF(con); err != nil {
		f.Fatal(err)
	}
	for _, exportar := range []func(string) ([]byte, error){d.ExportarComentariosXFDF, d.ExportarComentariosFDF} {
		if s, err := exportar(""); err == nil {
			f.Add(s)
		}
	}
	f.Fuzz(func(t *testing.T, datos []byte) {
		if len(datos) > 1<<20 {
			return
		}
		d, err := LeerPDF(pagina)
		if err != nil {
			t.Fatal(err)
		}
		if out, _, err := ImportarComentariosPDF(d, datos); err == nil {
			if _, err := LeerPDF(out); err != nil {
				t.Fatalf("lo que queda no se abre: %v", err)
			}
		}
	})
}

// Lo que el fuzzing encontró, reducido a mano a una página: cada caso tiraba el
// proceso entero antes de su arreglo.
func TestLoQueTirabaElLector(t *testing.T) {
	casos := []struct{ que, contenido, recursos string }{
		{"DeviceN sin nombres de tinta", "/CS0 cs 1 sc 0 0 10 10 re f", "<< /ColorSpace << /CS0 [/DeviceN] >> >>"},
	}
	for _, c := range casos {
		t.Run(c.que, func(t *testing.T) {
			recorrerDocumento(pdfConContenido(t, c.contenido, "/Resources "+c.recursos))
		})
	}
	// Las que rompían la estructura, enteras: no hay página que construir.
	ficheros := []struct{ que, datos string }{
		// La entrada de la tabla se queda sin tipo: lo que sigue es un
		// comentario hasta el final, con el startxref dentro.
		{"tabla xref cortada sin tipo", "%PDF-1.4\nxref\n0 1\n0 0 %startxref 9"},
	}
	for _, f := range ficheros {
		t.Run(f.que, func(_ *testing.T) {
			recorrerDocumento([]byte(f.datos))
		})
	}
}
