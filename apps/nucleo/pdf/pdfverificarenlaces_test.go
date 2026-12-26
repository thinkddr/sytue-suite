package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// Un campo rellenado después de firmar cuyo dibujo se reescribe en el mismo
// objeto, como hace iText 7 (DSS1376-rev_n-*.pdf, de las pruebas de DSS): es
// rellenarlo, salvo que ese dibujo lo use algo más que el campo.
func TestVerificarAparienciaReescritaEnSuSitio(t *testing.T) {
	esc := nuevoEscenario(t)
	id := esc.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	flujo := func(s string) string {
		return fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 180 20] /Length %d >>\nstream\n%s\nendstream", len(s), s)
	}
	// El objeto 5 es el widget y el 6 su dibujo; `extra` va del 7 en adelante.
	montarCon := func(dibujo, campos, recursos, widget string, extra ...string) []byte {
		objs := append([]string{
			`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [` + campos + `] /DA (/Helv 0 Tf 0 g) >> >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [` + campos + `] /Resources ` + recursos + ` >>`,
			"<< /Length 0 >>\nstream\n\nendstream",
			widget,
			dibujo,
		}, extra...)
		return pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs)
	}
	montar := func(campos, recursos, widget string, extra ...string) []byte {
		return montarCon(flujo("0 g"), campos, recursos, widget, extra...)
	}
	campo := func(ft, nombre, resto string) string {
		return `<< /Type /Annot /Subtype /Widget /FT /` + ft + ` /T (` + nombre + `) /Rect [20 200 200 220] /DA (/Helv 10 Tf 0 g) ` + resto + ` >>`
	}
	texto := func(resto string) string { return campo("Tx", "nombre", resto) }
	for _, c := range []struct {
		que     string
		pdf     []byte
		relleno bool
	}{
		{"su propio dibujo", montar("5 0 R", "<< >>", texto("/AP << /N 6 0 R >>")), true},
		// /N es el normal, /R al pasar el ratón y /D al pulsar.
		{"los tres dibujos", montar("5 0 R", "<< >>", texto("/AP << /N 6 0 R /R 6 0 R /D 6 0 R >>")), true},
		{"con el /AP aparte", montar("5 0 R", "<< >>", texto("/AP 7 0 R"), "<< /N 6 0 R /R 6 0 R /D 6 0 R >>"), true},
		{"un hijo de un campo con nombre", montar("7 0 R", "<< >>",
			"<< /Type /Annot /Subtype /Widget /Parent 7 0 R /Rect [20 200 200 220] /AP << /N 6 0 R >> >>",
			"<< /FT /Tx /T (datos) /Kids [5 0 R] >>"), true},
		{"también dibujado en la página", montar("5 0 R", "<< /XObject << /Fm 6 0 R >> >>", texto("/AP << /N 6 0 R >>")), false},
		{"dibujado dentro de otro dibujo de la página", montar("5 0 R", "<< /XObject << /Fm 7 0 R >> >>", texto("/AP << /N 6 0 R >>"),
			"<< /Type /XObject /Subtype /Form /BBox [0 0 9 9] /Resources << /XObject << /Ap 6 0 R >> >> /Length 0 >>\nstream\n\nendstream"), false},
		{"un flujo que no usa nadie", montar("5 0 R", "<< >>", texto("")), false},
		{"un dibujo que antes no era un flujo", montarCon("<< /BBox [0 0 180 20] >>", "5 0 R", "<< >>", texto("/AP << /N 6 0 R >>")), false},
		{"compartido con otro campo", montar("5 0 R 7 0 R", "<< >>", texto("/AP << /N 6 0 R >>"),
			campo("Tx", "otro", "/AP << /N 6 0 R >>")), false},
		{"el /AP aparte, compartido", montar("5 0 R 8 0 R", "<< >>", texto("/AP 7 0 R"), "<< /N 6 0 R >>",
			campo("Tx", "otro", "/AP 7 0 R")), false},
		{"el /AP aparte, enlazado desde otra clave", montar("5 0 R", "<< >>", texto("/AP 7 0 R /MK 7 0 R"), "<< /N 6 0 R >>"), false},
		{"el /AP aparte con el flujo en otra clave", montar("5 0 R", "<< >>", texto("/AP 7 0 R"), "<< /N 6 0 R /X 6 0 R >>"), false},
		{"una clave del widget que no es /AP", montar("5 0 R", "<< >>", texto("/AP << /N 6 0 R >> /MK << /I 6 0 R >>")), false},
		{"el dibujo de un estado", montar("5 0 R", "<< >>", texto("/AP << /N << /Si 6 0 R >> >>")), false},
		{"una casilla, que elige entre dibujos", montar("5 0 R", "<< >>", campo("Btn", "acepto", "/AS /Off /AP << /N 6 0 R >>")), false},
		{"un campo de firma", montar("5 0 R", "<< >>", campo("Sig", "otra", "/AP << /N 6 0 R >>")), false},
		{"una anotación que no es de ningún campo", montar("5 0 R", "<< >>",
			"<< /Type /Annot /Subtype /Square /Rect [20 200 200 220] /AP << /N 6 0 R >> >>"), false},
	} {
		t.Run(c.que, func(t *testing.T) {
			firmado := firmarPara(t, reabrir(t, c.pdf), id, nil)
			pdf := anexarRevision(t, firmado, 6, flujo("BT /Helv 10 Tf 2 6 Td (Luis Gil) Tj ET"))
			f := unaFirma(t, verificar(t, pdf, esc.opciones(time.Now())))
			if !c.relleno {
				if f.Veredicto != VeredictoModificada || f.Cambios.Alcance != AlcanceOtros {
					t.Fatalf("veredicto=%s motivos=%v cambios=%+v; quería «modificada»", f.Veredicto, f.Motivos, f.Cambios)
				}
				return
			}
			if f.Veredicto != VeredictoValida || f.Cambios.Alcance != AlcanceFormulario || len(f.Cambios.Campos) != 1 {
				t.Fatalf("veredicto=%s motivos=%v cambios=%+v; quería un campo rellenado", f.Veredicto, f.Motivos, f.Cambios)
			}
		})
	}
	// Y el campo que se rellenó es el del dibujo, con su nombre completo, al que
	// alcanzan los candados de la firma.
	pdf := anexarRevision(t, firmarPara(t, reabrir(t, montar("7 0 R", "<< >>",
		"<< /Type /Annot /Subtype /Widget /Parent 7 0 R /Rect [20 200 200 220] /AP << /N 6 0 R >> >>",
		"<< /FT /Tx /T (datos) /Kids [5 0 R] >>")), id, nil), 6, flujo("1 g"))
	if f := unaFirma(t, verificar(t, pdf, esc.opciones(time.Now()))); !slices.Equal(f.Cambios.Campos, []string{"datos"}) {
		t.Fatalf("campos = %v", f.Cambios.Campos)
	}
}

// Los topes del índice de enlaces: si no se pudo ver todo, no se admite nada.
func TestIndiceDeEnlacesConTopes(t *testing.T) {
	grande := &PDFDoc{objs: map[int]pdfObj{}, xref: map[int]xrefEntrada{}}
	for i := range maxObjetosIndexados + 1 {
		grande.xref[i+1] = xrefEntrada{}
		grande.objs[i+1] = pdfNull{}
	}
	if indexarEnlaces(grande) != nil {
		t.Fatal("pasado el tope de objetos, el índice debería no valer")
	}
	delete(grande.xref, 1)
	if indexarEnlaces(grande) == nil {
		t.Fatal("justo en el tope, el índice debería valer")
	}

	hondo := func(n int) pdfObj {
		var o pdfObj = pdfRef{Num: 9}
		for range n {
			o = pdfDict{"K": o}
		}
		return o
	}
	var ruta string
	if !enlacesEn(hondo(maxProfEnlaces), nil, func(_ int, r []pdfName) { ruta = fmt.Sprint(r) }) ||
		ruta != "["+strings.TrimSpace(strings.Repeat("K ", maxProfEnlaces))+"]" {
		t.Fatalf("en el tope: ruta %s", ruta)
	}
	if enlacesEn(hondo(maxProfEnlaces+1), nil, func(int, []pdfName) {}) {
		t.Fatal("pasado el tope de profundidad, el índice debería no valer")
	}
	roto := &PDFDoc{objs: map[int]pdfObj{1: hondo(maxProfEnlaces + 1)}, xref: map[int]xrefEntrada{1: {}}}
	if indexarEnlaces(roto) != nil {
		t.Fatal("un objeto demasiado hondo debería invalidar el índice")
	}
	// Los arrays también cuentan para la profundidad y para la ruta.
	if !enlacesEn(pdfArray{pdfArray{pdfRef{Num: 9}}}, nil, func(_ int, r []pdfName) { ruta = fmt.Sprint(r) }) || ruta != "[[] []]" {
		t.Fatalf("ruta en arrays: %s", ruta)
	}
	var arrays pdfObj = pdfRef{Num: 9}
	for range maxProfEnlaces + 1 {
		arrays = pdfArray{arrays}
	}
	if enlacesEn(arrays, nil, func(int, []pdfName) {}) {
		t.Fatal("pasado el tope de profundidad en arrays, el índice debería no valer")
	}
	if !enlacesEn((*pdfStream)(nil), nil, func(int, []pdfName) { t.Fatal("un flujo nulo no enlaza nada") }) {
		t.Fatal("un flujo nulo no debería invalidar el índice")
	}
}
