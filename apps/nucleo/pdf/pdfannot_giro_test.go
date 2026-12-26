package pdf

import (
	"fmt"
	"image"
	"testing"
)

// cajaRoja da el rectángulo de píxeles rojos de un render, en coordenadas de
// la imagen y con los extremos incluidos.
func cajaRoja(img *image.RGBA) image.Rectangle {
	caja := image.Rectangle{Min: image.Pt(1<<30, 1<<30), Max: image.Pt(-1, -1)}
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.R > 200 && c.G < 60 && c.B < 60 {
				caja.Min.X, caja.Min.Y = min(caja.Min.X, x), min(caja.Min.Y, y)
				caja.Max.X, caja.Max.Y = max(caja.Max.X, x), max(caja.Max.Y, y)
			}
		}
	}
	return caja
}

// pdfConAnotacionRoja arma una página con una sola anotación cuya apariencia
// rellena de rojo su /BBox entera.
func pdfConAnotacionRoja(t *testing.T, pagina, anotacion, extraAP string) []byte {
	t.Helper()
	ap := "1 0 0 rg -1000 -1000 3000 3000 re f"
	return pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R ` + pagina + ` /Annots [4 0 R] /Contents 6 0 R >>`,
		`<< /Type /Annot /Subtype /Square ` + anotacion + ` /AP << /N 5 0 R >> >>`,
		fmt.Sprintf("<< /Type /XObject /Subtype /Form %s /Length %d >>\nstream\n%s\nendstream", extraAP, len(ap), ap),
		"<< /Length 0 >>\nstream\n\nendstream",
	})
}

// rojoAntesYDespuesDeAplanar pinta la página tal cual y después de aplanar sus
// anotaciones, y devuelve dónde sale el rojo en cada caso.
func rojoAntesYDespuesDeAplanar(t *testing.T, datos []byte) (antes, despues image.Rectangle) {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	aplanado, err := AplanarAnotacionesPDF(d)
	if err != nil {
		t.Fatalf("AplanarAnotacionesPDF: %v", err)
	}
	d2, err := LeerPDF(aplanado)
	if err != nil {
		t.Fatalf("LeerPDF del aplanado: %v", err)
	}
	img2, err := d2.RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render del aplanado: %v", err)
	}
	return cajaRoja(img), cajaRoja(img2)
}

// Una apariencia con /Matrix (un campo girado, un sello en vertical) se
// aplanaba con la /Matrix aplicada dos veces: una en el «cm» que la coloca y
// otra en el propio «Do». El campo salía fuera de su sitio.
func TestAplanarNoAplicaDosVecesLaMatrix(t *testing.T) {
	datos := pdfConAnotacionRoja(t, `/MediaBox [0 0 200 200]`, `/Rect [50 50 60 90]`,
		`/BBox [0 0 40 10] /Matrix [0 1 -1 0 0 0]`)
	antes, despues := rojoAntesYDespuesDeAplanar(t, datos)
	if quiero := image.Rect(50, 110, 59, 149); antes != quiero {
		t.Fatalf("pintada, el rojo ocupa %v; quería %v (su /Rect)", antes, quiero)
	}
	if despues != antes {
		t.Errorf("aplanada, el rojo ocupa %v; pintada ocupaba %v", despues, antes)
	}
}

// Con NoRotate (bit 5 de /F) la anotación se queda derecha aunque la página
// tenga /Rotate, girando alrededor de la esquina superior izquierda de /Rect
// (§12.5.3). Es bug2082236.pdf de pdf.js: una nota de 10×20 sobre una página
// con /Rotate 270 que Poppler pinta de pie dentro de su marco, y nosotros
// tumbada y fuera de él. Aplanarla tiene que dejarla igual.
func TestNoRotateQuedaDerechaEnPaginaGirada(t *testing.T) {
	const pagina = `/MediaBox [0 0 200 100] /Rotate 270`
	const ap = `/BBox [0 0 10 20]`

	antes, despues := rojoAntesYDespuesDeAplanar(t,
		pdfConAnotacionRoja(t, pagina, `/Rect [120 30 130 50] /F 20`, ap))
	// De pie: 10 de ancho y 20 de alto, con la esquina en su sitio.
	if quiero := image.Rect(50, 80, 59, 99); antes != quiero {
		t.Errorf("con NoRotate el rojo ocupa %v; quería %v", antes, quiero)
	}
	if despues != antes {
		t.Errorf("aplanada, el rojo ocupa %v; pintada ocupaba %v", despues, antes)
	}

	// Sin la marca gira con la página, como cualquier otra.
	antes, _ = rojoAntesYDespuesDeAplanar(t,
		pdfConAnotacionRoja(t, pagina, `/Rect [120 30 130 50] /F 4`, ap))
	if quiero := image.Rect(50, 70, 69, 79); antes != quiero {
		t.Errorf("sin NoRotate el rojo ocupa %v; quería %v", antes, quiero)
	}
}
