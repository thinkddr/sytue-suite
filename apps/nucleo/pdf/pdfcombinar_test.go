// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
)

// flujoDePrueba es un objeto flujo con su /Length bien puesto.
func flujoDePrueba(dict, cuerpo string) string {
	return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(cuerpo), cuerpo)
}

// paginaPintada pinta la página `i` de `datos` a escala 1.
func paginaPintada(t *testing.T, datos []byte, i int) *image.RGBA {
	t.Helper()
	img, err := reabrir(t, datos).RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// Al combinar, cada documento abre sus capas como las abría el suyo. Antes el
// resultado no llevaba /OCProperties y TODAS salían encendidas: pasaba en 9
// documentos del corpus, y en un plano con versiones enseña a la vez las dos.
func TestCombinarConservaLasCapas(t *testing.T) {
	t.Parallel()
	// El primero apaga su capa roja con /OFF.
	unaRoja := "/OC /A BDC 1 0 0 rg 0 0 100 100 re f EMC"
	primero := pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R] /D << /OFF [5 0 R] >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R " +
			"/Resources << /Properties << /A 5 0 R >> >> >>",
		flujoDePrueba("", unaRoja),
		"<< /Type /OCG /Name (Roja) >>",
	})
	// El segundo parte de todas apagadas y enciende solo la azul; su /Order
	// enseña solo la azul en el panel.
	dos := "/OC /B BDC 0 0 1 rg 0 0 50 100 re f EMC /OC /V BDC 0 1 0 rg 50 0 50 100 re f EMC"
	segundo := pdfMinimo(t, "<< /Size 7 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R 6 0 R] " +
			"/D << /BaseState /OFF /ON [5 0 R] /Order [5 0 R] /RBGroups [[5 0 R 6 0 R]] >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R " +
			"/Resources << /Properties << /B 5 0 R /V 6 0 R >> >> >>",
		flujoDePrueba("", dos),
		"<< /Type /OCG /Name (Azul) >>",
		"<< /Type /OCG /Name (Verde) >>",
	})
	sinCapas := pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>",
	})

	salida, err := CombinarPDF(reabrir(t, primero), reabrir(t, segundo), reabrir(t, sinCapas))
	if err != nil {
		t.Fatal(err)
	}
	if c := paginaPintada(t, salida, 0).RGBAAt(50, 50); c != blanco {
		t.Errorf("la capa que el primero apaga sale %v; quería el papel", c)
	}
	pag := paginaPintada(t, salida, 1)
	if c := pag.RGBAAt(25, 50); c != (color.RGBA{0, 0, 255, 255}) {
		t.Errorf("la capa que el segundo enciende sale %v; quería azul", c)
	}
	if c := pag.RGBAAt(75, 50); c != blanco {
		t.Errorf("la capa que el segundo deja apagada sale %v; quería el papel", c)
	}

	// En el panel de capas, cada una de cada documento y el grupo de opción
	// única del segundo.
	d := reabrir(t, salida)
	ocp := d.capas()
	def, _ := d.resolver(ocp["D"]).(pdfDict)
	nombres := func(v pdfObj) []string {
		arr, _ := d.resolver(v).(pdfArray)
		out := make([]string, 0, len(arr))
		for _, o := range arr {
			g, _ := d.resolver(o).(pdfDict)
			s, _ := d.resolver(g["Name"]).(pdfString)
			out = append(out, decodificarTextoPDF(s))
		}
		return out
	}
	if got := nombres(ocp["OCGs"]); !slices.Equal(got, []string{"Roja", "Azul", "Verde"}) {
		t.Errorf("/OCGs = %q", got)
	}
	if got := nombres(def["Order"]); !slices.Equal(got, []string{"Roja", "Azul"}) {
		t.Errorf("/Order = %q; quería el de cada documento", got)
	}
	if grupos, _ := d.resolver(def["RBGroups"]).(pdfArray); len(grupos) != 1 {
		t.Errorf("/RBGroups = %v; quería el del segundo", grupos)
	}

	// Con un solo documento con capas, las suyas tal cual.
	solo, err := CombinarPDF(reabrir(t, sinCapas), reabrir(t, primero))
	if err != nil {
		t.Fatal(err)
	}
	if c := paginaPintada(t, solo, 1).RGBAAt(50, 50); c != blanco {
		t.Errorf("combinado con uno sin capas, la apagada sale %v", c)
	}
}

// campoConDA es una página con un campo de texto cuya apariencia está vacía y
// que el lector tiene que redibujar (/NeedAppearances), con la letra, el color y
// la alineación que el documento pone en `forma` (/DA, /Q).
func campoConDA(t *testing.T, nombre, valor, forma string) []byte {
	t.Helper()
	return pdfMinimo(t, "<< /Size 7 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R] /NeedAppearances true " +
			forma + " /DR << /Font << /Helv 5 0 R >> >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Annots [4 0 R] >>",
		"<< /Type /Annot /Subtype /Widget /FT /Tx /T (" + nombre + ") /V (" + valor + ") " +
			"/Rect [10 30 190 70] /P 3 0 R /F 4 /AP << /N 6 0 R >> >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		flujoDePrueba("/Type /XObject /Subtype /Form /BBox [0 0 180 40]", ""),
	})
}

// Al combinar dos formularios, el resultado lo sigue siendo: los campos de los
// dos se dibujan —con /NeedAppearances, como en su documento— y se rellenan por
// separado aunque se llamen igual. Antes el resultado no llevaba /AcroForm: los
// campos sin apariencia salían en blanco y no había nada que rellenar.
func TestCombinarConservaLosFormularios(t *testing.T) {
	t.Parallel()
	negro := campoConDA(t, "nombre", "Ana", "/DA (/Helv 24 Tf 0 g)")
	conRojo := campoConDA(t, "nombre", "Luis", "/DA (/Helv 24 Tf 1 0 0 rg) /Q 2")
	salida, err := CombinarPDF(reabrir(t, negro), reabrir(t, conRojo))
	if err != nil {
		t.Fatal(err)
	}
	uno, dos := paginaPintada(t, salida, 0), paginaPintada(t, salida, 1)
	if n := tinta(uno); n < 30 {
		t.Errorf("el campo del primero no se dibuja (%d píxeles oscuros)", n)
	}
	if n := pixelesRojos(uno); n > 0 {
		t.Errorf("el campo del primero sale con el color del segundo (%d píxeles rojos)", n)
	}
	// El /DA y el /Q del segundo son otros: tiene que seguir dibujando en rojo
	// y alineado a la derecha.
	if n := pixelesRojos(dos); n < 30 {
		t.Errorf("el campo del segundo no sale con su /DA (%d píxeles rojos)", n)
	}
	if n := pixelesRojos(dos.SubImage(image.Rect(0, 0, 100, 100))); n > 0 {
		t.Errorf("el campo del segundo no sale alineado con su /Q (%d píxeles rojos a la izquierda)", n)
	}

	// Un /Fields ilegible no deja el resultado sin el /NeedAppearances de sus
	// widgets (form-bad-fields-array de qpdf). Mismo largo: el xref no se mueve.
	roto := bytes.Replace(negro, []byte("/Fields [4 0 R]"), []byte("/Fields /patata"), 1)
	sinLista, err := CombinarPDF(reabrir(t, roto), reabrir(t, roto))
	if err != nil {
		t.Fatal(err)
	}
	if n := tinta(paginaPintada(t, sinLista, 1)); n < 30 {
		t.Errorf("con /Fields ilegible el campo no se redibuja (%d píxeles oscuros)", n)
	}

	d := reabrir(t, salida)
	dr, _ := d.resolver(d.formulario()["DR"]).(pdfDict)
	if fuentes, _ := d.resolver(dr["Font"]).(pdfDict); fuentes["Helv"] == nil {
		t.Errorf("/DR = %v; quería la /Helv que nombran los /DA", dr)
	}
	campos := d.CamposDelFormulario()
	nombres := make([]string, 0, len(campos))
	valores := map[string]string{}
	for _, c := range campos {
		nombres = append(nombres, c.Nombre)
		valores[c.Nombre] = c.Valor
	}
	if !slices.Equal(nombres, []string{"nombre", "nombre_2"}) {
		t.Fatalf("campos = %q; quería los dos, con el segundo renombrado", nombres)
	}
	if valores["nombre"] != "Ana" || valores["nombre_2"] != "Luis" {
		t.Errorf("valores = %v", valores)
	}
	relleno, err := RellenarFormularioPDF(d, map[string]string{"nombre_2": "Eva"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range reabrir(t, relleno).CamposDelFormulario() {
		if quiero := map[string]string{"nombre": "Ana", "nombre_2": "Eva"}[c.Nombre]; c.Valor != quiero {
			t.Errorf("tras rellenar el segundo, %q = %q; quería %q", c.Nombre, c.Valor, quiero)
		}
	}
}

// Extraer una página de un formulario conserva sus campos, y solo los suyos: un
// campo con un widget en cada página no arrastra el de la que se queda fuera,
// que antes viajaba en sus /Kids sin página donde verse.
func TestExtraerConservaLosCamposDeSusPaginas(t *testing.T) {
	t.Parallel()
	original := pdfMinimo(t, "<< /Size 12 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [6 0 R 9 0 R 11 0 R] /NeedAppearances true " +
			"/DA (/Helv 24 Tf 0 g) /DR << /Font << /Helv 10 0 R >> >> >> >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Annots [7 0 R] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Annots [8 0 R] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Annots [9 0 R] >>",
		"<< /FT /Tx /T (total) /V (123) /Kids [7 0 R 8 0 R] >>",
		"<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [10 30 190 70] /P 3 0 R /F 4 >>",
		"<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [10 30 190 70] /P 4 0 R /F 4 >>",
		"<< /Type /Annot /Subtype /Widget /FT /Tx /T (otro) /V (x) /Rect [10 30 190 70] /P 5 0 R /F 4 >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /FT /Tx /T (dato) /V (sin widget) >>",
	})
	salida, err := ExtraerPaginasPDF(reabrir(t, original), []int{1})
	if err != nil {
		t.Fatal(err)
	}
	if n := tinta(paginaPintada(t, salida, 0)); n < 30 {
		t.Errorf("el campo de la página extraída no se dibuja (%d píxeles oscuros)", n)
	}
	d := reabrir(t, salida)
	campos := d.CamposDelFormulario()
	if len(campos) != 1 || campos[0].Nombre != "total" || campos[0].Valor != "123" {
		t.Errorf("campos = %+v; quería solo «total»", campos)
	}
	widgets := 0
	tam, _ := d.trailer["Size"].(int64)
	for n := 1; n < int(tam); n++ {
		if o, err := d.objeto(n); err == nil {
			if dict, ok := o.(pdfDict); ok && dict["Subtype"] == pdfName("Widget") {
				widgets++
			}
		}
	}
	if widgets != 1 {
		t.Errorf("el fichero lleva %d widgets; quería solo el de su página", widgets)
	}

	// Un documento que viaja entero lleva todos sus campos, también los que no
	// tienen widget —un dato oculto, un total—; uno del que viajan unas páginas,
	// solo los de esas páginas.
	nombres := func(datos []byte) []string {
		d := reabrir(t, datos)
		lista, _ := d.resolver(d.formulario()["Fields"]).(pdfArray)
		out := make([]string, 0, len(lista))
		for _, c := range lista {
			campo, _ := d.resolver(c).(pdfDict)
			s, _ := d.resolver(campo["T"]).(pdfString)
			out = append(out, decodificarTextoPDF(s))
		}
		return out
	}
	if got := nombres(salida); !slices.Equal(got, []string{"total"}) {
		t.Errorf("/Fields al extraer una página = %q", got)
	}
	combinado, err := CombinarPDF(reabrir(t, original), reabrir(t, campoConDA(t, "nombre", "Ana", "/DA (/Helv 24 Tf 0 g)")))
	if err != nil {
		t.Fatal(err)
	}
	if got := nombres(combinado); !slices.Equal(got, []string{"total", "otro", "dato", "nombre"}) {
		t.Errorf("/Fields al combinar = %q", got)
	}

	// Una página sin campos sale sin formulario.
	sinCampos, err := BorrarPaginasPDF(reabrir(t, original), []int{0, 1})
	if err != nil {
		t.Fatal(err)
	}
	if forma := reabrir(t, sinCampos).formulario(); forma == nil {
		t.Error("la página con «otro» sale sin formulario")
	}
}

// Sanear quita lo que habla de la procedencia, no lo que se ve: las capas
// ocultas siguen ocultas y el formulario sigue siéndolo. Del formulario no viaja
// el /XFA, que lleva la fecha y el identificador de la plantilla, y de las capas
// no viaja el /CreatorInfo, que dice con qué aplicación se hicieron.
func TestSanearConservaCapasYFormulario(t *testing.T) {
	t.Parallel()
	xfa := `<xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/" timeStamp="2009-01-01T00:00:00Z" uuid="c0ffee"></xdp:xdp>`
	contenido := "/OC /A BDC 1 0 0 rg 0 0 200 20 re f EMC"
	original := pdfMinimo(t, "<< /Size 9 /Root 1 0 R /Info 8 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [6 0 R] /D << /OFF [6 0 R] >> >> " +
			"/AcroForm << /Fields [4 0 R] /NeedAppearances true /DA (/Helv 24 Tf 0 g) " +
			"/DR << /Font << /Helv 5 0 R >> >> /XFA 7 0 R >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Annots [4 0 R] /Contents 9 0 R " +
			"/Resources << /Properties << /A 6 0 R >> >> >>",
		"<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /V (Ana) /Rect [10 30 190 70] /P 3 0 R /F 4 >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /OCG /Name (Oculta) /Usage << /CreatorInfo << /Creator (Illustrator) /Subtype /Artwork >> >> >>",
		flujoDePrueba("", xfa),
		"<< /Author (Quien) >>",
		flujoDePrueba("", contenido),
	})
	salida, err := SanearMetadatosPDF(reabrir(t, original))
	if err != nil {
		t.Fatal(err)
	}
	img := paginaPintada(t, salida, 0)
	if c := img.RGBAAt(100, 90); c != blanco {
		t.Errorf("la capa oculta sale %v tras sanear; quería el papel", c)
	}
	if n := tinta(img); n < 30 {
		t.Errorf("el campo no se dibuja tras sanear (%d píxeles oscuros)", n)
	}
	if campos := reabrir(t, salida).CamposDelFormulario(); len(campos) != 1 || campos[0].Valor != "Ana" {
		t.Errorf("campos tras sanear = %+v", campos)
	}
	for _, dato := range []string{"c0ffee", "timeStamp", "Quien", "Illustrator"} {
		if bytes.Contains(salida, []byte(dato)) {
			t.Errorf("«%s» sigue en el fichero saneado", dato)
		}
	}
}
