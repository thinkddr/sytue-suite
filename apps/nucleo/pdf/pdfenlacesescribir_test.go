// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"
	"time"
)

func enlazado(t *testing.T, d *PDFDoc, c CambiosDeEnlaces) *PDFDoc {
	t.Helper()
	out, err := CambiarEnlacesPDF(d, c)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

func TestPonerCambiarYQuitarEnlaces(t *testing.T) {
	t.Parallel()
	d := enlazado(t, paginasDePrueba(t, 3), CambiosDeEnlaces{Poner: []EnlaceNuevo{
		{Pagina: 0, Rect: [4]float64{10, 10, 60, 20}, AdondeLleva: AdondeLleva{URL: " www.example.org/año?a=1&b=2 "}},
		{Pagina: 0, Rect: [4]float64{10, 30, 60, 40}, AdondeLleva: AdondeLleva{Destino: 2}},
		{Pagina: 1, Rect: [4]float64{10, 50, 60, 60}, AdondeLleva: AdondeLleva{URL: "ana@example.org"}},
	}})
	quiero := []Enlace{
		{Pagina: 0, Rect: [4]float64{10, 10, 60, 20}, URL: "https://www.example.org/a%C3%B1o?a=1&b=2", Destino: -1},
		{Pagina: 0, Rect: [4]float64{10, 30, 60, 40}, Destino: 2},
		{Pagina: 1, Rect: [4]float64{10, 50, 60, 60}, URL: "mailto:ana@example.org", Destino: -1},
	}
	if got := d.EnlacesDelDocumento(); !slices.Equal(got, quiero) {
		t.Fatalf("puestos: %+v", got)
	}
	// No son comentarios, y no se ven: ni recuadro ni nada.
	if len(d.AnotacionesDelDocumento()) != 0 {
		t.Error("un enlace no es un comentario")
	}
	if _, hay := tintaEn(pintada(t, d, 0), nil); hay {
		t.Error("el enlace se pinta")
	}
	d = enlazado(t, d, CambiosDeEnlaces{
		Cambiar: []EnlaceCambiado{{Indice: 0, AdondeLleva: AdondeLleva{Destino: 1}}, {Indice: 1, AdondeLleva: AdondeLleva{URL: "https://example.com"}}},
		Quitar:  []int{2},
	})
	quiero = []Enlace{
		{Pagina: 0, Rect: [4]float64{10, 10, 60, 20}, Destino: 1},
		{Pagina: 0, Rect: [4]float64{10, 30, 60, 40}, URL: "https://example.com", Destino: -1},
	}
	if got := d.EnlacesDelDocumento(); !slices.Equal(got, quiero) {
		t.Errorf("cambiados: %+v", got)
	}
	if a := d.paginas[1].dict["Annots"]; a != nil {
		t.Errorf("la página sin enlaces se queda con /Annots %v", a)
	}
}

// Lo que no es un enlace ni se toca ni cambia los números, y uno escrito dentro de /Annots
// se cambia en su sitio.
func TestCambiarUnEnlaceEntreOtrasAnotaciones(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "q Q", `/Annots [5 0 R << /Type /Annot /Subtype /Link /Rect [1 1 9 9] /A << /S /JavaScript /JS (x) >> >> `+
		`<< /Type /Annot /Subtype /Link /Rect [20 20 40 30] /C [1 0 0] /A << /S /URI /URI (https://uno.example) >> >> 6 0 R]`,
		`<< /Type /Annot /Subtype /Text /Rect [50 50 68 68] /Contents (nota) >>`,
		`<< /Type /Annot /Subtype /Link /Rect [20 40 40 50] /Dest [3 0 R /Fit] >>`))
	d = enlazado(t, d, CambiosDeEnlaces{Cambiar: []EnlaceCambiado{{Indice: 0, AdondeLleva: AdondeLleva{URL: "https://dos.example"}}}, Quitar: []int{1}})
	anots := arrayResuelto(d, d.paginas[0].dict["Annots"])
	if got := d.EnlacesDelDocumento(); len(anots) != 3 || len(got) != 1 || got[0].URL != "https://dos.example" || len(d.AnotacionesDelDocumento()) != 1 {
		t.Errorf("quedan %d anotaciones y los enlaces %+v", len(anots), got)
	}
	if ad, _ := d.resolver(anots[2]).(pdfDict); ad["C"] == nil {
		t.Error("cambiar el destino ha cambiado su aspecto")
	}
}

func TestEnlacesImposibles(t *testing.T) {
	t.Parallel()
	bien := [4]float64{10, 10, 60, 20}
	for nombre, c := range map[string]CambiosDeEnlaces{
		"nada":           {},
		"javascript":     {Poner: []EnlaceNuevo{{Rect: bien, AdondeLleva: AdondeLleva{URL: "javascript:alert(1)"}}}},
		"fichero":        {Poner: []EnlaceNuevo{{Rect: bien, AdondeLleva: AdondeLleva{URL: "file:///etc/passwd"}}}},
		"no es nada":     {Poner: []EnlaceNuevo{{Rect: bien, AdondeLleva: AdondeLleva{URL: "hola a todos"}}}},
		"otra página":    {Poner: []EnlaceNuevo{{Rect: bien, AdondeLleva: AdondeLleva{Destino: 9}}}},
		"en otra página": {Poner: []EnlaceNuevo{{Pagina: 9, Rect: bien}}},
		"sin área":       {Poner: []EnlaceNuevo{{Rect: [4]float64{10, 10, 10, 20}}}},
		"no hay cuál":    {Quitar: []int{0}},
		"ni qué cambiar": {Cambiar: []EnlaceCambiado{{Indice: -1}}},
	} {
		if _, err := CambiarEnlacesPDF(paginasDePrueba(t, 1), c); err == nil {
			t.Errorf("%s: no da error", nombre)
		}
	}
}

// En una página girada el salto va a la esquina que se ve arriba a la izquierda.
func TestElSaltoVaArribaDeLaPagina(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfMinimo(t, `<< /Size 5 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /CropBox [10 20 190 90] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Rotate 90 >>`,
	}))
	d = enlazado(t, d, CambiosDeEnlaces{Poner: []EnlaceNuevo{
		{Rect: [4]float64{20, 30, 40, 50}, AdondeLleva: AdondeLleva{Destino: 0}}, {Rect: [4]float64{20, 60, 40, 80}, AdondeLleva: AdondeLleva{Destino: 1}},
	}})
	var donde [][]float64
	d.recorrerEnlaces(func(_ Enlace, s sitioDeEnlace) {
		dest, _ := d.resolver(s.dict["Dest"]).(pdfArray)
		donde = append(donde, (&lienzo{d: d}).reales(dest[2:4]))
	})
	if !slices.Equal(donde[0], []float64{10, 90}) || !slices.Equal(donde[1], []float64{0, 0}) {
		t.Errorf("los saltos van a %v", donde)
	}
}

func TestEnlacesDeLasDireccionesEscritas(t *testing.T) {
	t.Parallel()
	d := paginaConTexto(t, "BT /F1 6 Tf 7 TL 5 80 Td (Ver https://example.org/a_\\(b\\), \\(www.example.com\\).) Tj T* "+
		"(Escribe a ana@example.org. Versi\xf3n 1.2, a las 10:30) Tj ET")
	d = enlazado(t, d, CambiosDeEnlaces{Direcciones: true})
	got := d.EnlacesDelDocumento()
	urls := make([]string, 0, len(got))
	for _, e := range got {
		urls = append(urls, e.URL)
	}
	if !slices.Equal(urls, []string{"https://example.org/a_(b)", "https://www.example.com", "mailto:ana@example.org"}) {
		t.Fatalf("salen %q", urls)
	}
	// Cada uno cubre sus letras y no las de al lado.
	tinta := func(e Enlace) bool {
		return e.Rect[3]-e.Rect[1] > 5 && e.Rect[3]-e.Rect[1] < 8 && e.Rect[2]-e.Rect[0] > 40
	}
	if !tinta(got[0]) || !tinta(got[1]) || !tinta(got[2]) || got[0].Rect[0] < 15 || got[0].Rect[2] > got[1].Rect[0] {
		t.Errorf("las zonas: %+v", got)
	}
	// Partida tras un guion es una sola, con una zona por renglón; lo que dice un campo no
	// se enlaza.
	partida := reabrir(t, pdfConContenido(t, "BT /F1 6 Tf 7 TL 5 80 Td (https://example.org/uno-) Tj T* (dos y ya) Tj ET", `/Resources << /Font << /F1 << /Type /Font `+
		`/Subtype /Type1 /BaseFont /Helvetica >> >> >> /Annots [<< /Type /Annot /Subtype /FreeText /Rect [5 10 95 30] /Contents (www.example.com) /DA (0 g /Helv 8 Tf) >>]`))
	if e := enlazado(t, partida, CambiosDeEnlaces{Direcciones: true}).EnlacesDelDocumento(); len(e) != 2 || e[0].URL != "https://example.org/uno-dos" || e[1].URL != e[0].URL || e[1].Rect[2] > 20 {
		t.Errorf("la partida: %+v", e)
	}
	// Pegada al número de su nota, dentro de un paréntesis que se cierra a la mitad, sola, o con un «#» que no lleva a nada.
	pegadas := paginaConTexto(t, "BT /F1 4 Tf 7 TL 5 80 Td (1https://a.example/uno. xwww.no.example) Tj T* (\\(ver http://b.example/x\\):otra=1\\)) Tj T* (se admite http:// y www. mas) Tj T* (http://c.example/z#.) Tj ET")
	urls = urls[:0]
	for _, e := range enlazado(t, pegadas, CambiosDeEnlaces{Direcciones: true}).EnlacesDelDocumento() {
		urls = append(urls, e.URL)
	}
	if !slices.Equal(urls, []string{"https://a.example/uno", "http://b.example/x", "http://c.example/z"}) {
		t.Errorf("las pegadas: %q", urls)
	}
	// Los que ya lo tienen no se repiten.
	if _, err := CambiarEnlacesPDF(d, CambiosDeEnlaces{Direcciones: true}); !errors.Is(err, ErrSinDirecciones) {
		t.Errorf("otra vez: %v", err)
	}
}

// Las que no llevan enlace también se pulsan: al abrir el documento se dice dónde están.
func TestLasDireccionesEscritasSeAbren(t *testing.T) {
	t.Parallel()
	d := paginaConTexto(t, "BT /F1 6 Tf 7 TL 5 80 Td (www.example.org y WWW.example.net) Tj T* (ana@example.org) Tj T* (http://ana@c.example) Tj ET")
	d = enlazado(t, d, CambiosDeEnlaces{Poner: []EnlaceNuevo{{Rect: d.direccionesDeLaPagina(0)[0].Rect, AdondeLleva: AdondeLleva{URL: "https://otro.example"}}}})
	hay, _ := Summary(d, 0)["direcciones"].([]Enlace)
	if len(hay) != 3 || hay[0].URL != "https://WWW.example.net" || hay[1].URL != "http://ana@c.example" || hay[2].URL != "mailto:ana@example.org" || hay[0].Destino != -1 || hay[0].Rect[0] < 40 {
		t.Errorf("salen %+v", hay)
	}
	deOtra := Enlace{Pagina: 1, Rect: hay[0].Rect}
	if otra := d.direccionesEscritas([]int{0}, []Enlace{deOtra}, plazo{}); len(otra) != 4 {
		t.Errorf("el enlace de otra página tapa la dirección: %+v", otra)
	}
	if hay, _ := Summary(d, time.Nanosecond)["direcciones"].([]Enlace); len(hay) != 0 {
		t.Errorf("sin tiempo salen %+v", hay)
	}
	for texto, quiere := range map[string]bool{"nada que ver": false, "www. sin más": true, "http://x": true, "a@b": true, "Www.Ejemplo.es": true} {
		if puedeLlevarDireccion(texto) != quiere {
			t.Errorf("%q", texto)
		}
	}
}

func TestEnlacesEnUnDocumentoFirmado(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/pdf/certificacion-p3-con-comentario.pdf")
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, raw)
	poner := CambiosDeEnlaces{Poner: []EnlaceNuevo{{Rect: [4]float64{10, 10, 60, 20}, AdondeLleva: AdondeLleva{URL: "https://example.org"}}}}
	con := enlazado(t, d, poner)
	if f := con.VerificarFirmas(OpcionesVerificacion{}); !bytes.HasPrefix(con.buf, raw) || f[0].Cambios.Alcance != AlcancePermitidos {
		t.Errorf("poner uno tras /P 3: %+v", f[0].Cambios)
	}
	cambiar := CambiosDeEnlaces{Cambiar: []EnlaceCambiado{{Indice: 0, AdondeLleva: AdondeLleva{URL: "https://otro.example"}}}}
	if _, err := CambiarEnlacesPDF(con, cambiar); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("cambiar uno se pregunta: %v", err)
	}
	con.PermitirInvalidarFirmas()
	if got := enlazado(t, con, cambiar).EnlacesDelDocumento(); len(got) != 1 || got[0].URL != "https://otro.example" {
		t.Errorf("con permiso: %+v", got)
	}
	if raw, err = os.ReadFile("testdata/pdf/certificacion-p1.pdf"); err != nil {
		t.Fatal(err)
	}
	if _, err := CambiarEnlacesPDF(reabrir(t, raw), poner); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("tras /P 1 se pregunta: %v", err)
	}
}

// El árbol puede llevar la misma página dos veces: lo que se pone, se cambia o se quita en
// una está en la otra, y no se pierde lo de ninguna.
func TestEnlacesDeUnaPaginaRepetida(t *testing.T) {
	d, err := LeerPDF(pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 3 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Resources << /Font << /F 5 0 R >> >> >>",
		"<< /Length 47 >>\nstream\nBT /F 12 Tf 20 200 Td (www.example.org) Tj ET   \nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if d = enlazado(t, d, CambiosDeEnlaces{Direcciones: true}); len(d.EnlacesDelDocumento()) != 2 {
		t.Errorf("la dirección se enlazó más de una vez: %+v", d.EnlacesDelDocumento())
	}
	d = enlazado(t, d, CambiosDeEnlaces{Poner: []EnlaceNuevo{
		{Pagina: 0, Rect: [4]float64{10, 10, 50, 50}, AdondeLleva: AdondeLleva{Destino: 1}},
		{Pagina: 1, Rect: [4]float64{60, 10, 90, 50}, AdondeLleva: AdondeLleva{Destino: 1}},
	}})
	if n := len(d.EnlacesDelDocumento()); n != 6 {
		t.Fatalf("hay %d enlaces, quería los 3 en las dos páginas", n)
	}
	// El primero de cada página, que es el mismo.
	d = enlazado(t, d, CambiosDeEnlaces{Quitar: []int{0, 3}})
	if hay := d.EnlacesDelDocumento(); len(hay) != 4 || hay[0].URL != "" || hay[1].URL != "" {
		t.Errorf("al quitar uno quedan %+v", hay)
	}
}
