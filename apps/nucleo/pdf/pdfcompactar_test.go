// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"strconv"
	"strings"
	"testing"
)

// docParaCompactar son dos páginas con la misma imagen en dos objetos y un
// cuadrado cada una cuya apariencia es también la misma en dos objetos, como
// quedan dos documentos combinados que llevaban el mismo logotipo. Cada imagen
// lleva su máscara, también repetida: las imágenes no son iguales hasta que se
// comparte la máscara.
func docParaCompactar(t *testing.T, extraCatalogo string, extras ...string) *PDFDoc {
	t.Helper()
	pixeles := strings.Repeat("\x10\x80\xf0\x20", 48*48*3/4)
	imagen := func(mascara int) string {
		return `<< /Type /XObject /Subtype /Image /Width 48 /Height 48 /ColorSpace /DeviceRGB /BitsPerComponent 8 /SMask ` +
			strconv.Itoa(mascara) + ` 0 R /Length ` + strconv.Itoa(len(pixeles)) + " >>\nstream\n" + pixeles + "\nendstream"
	}
	alfa := strings.Repeat("\xff\x80", 48*48/2)
	mascara := `<< /Type /XObject /Subtype /Image /Width 48 /Height 48 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length ` +
		strconv.Itoa(len(alfa)) + " >>\nstream\n" + alfa + "\nendstream"
	contenido := func(texto string) string {
		c := `q 100 0 0 100 50 50 cm /Im0 Do Q BT /F1 12 Tf 10 10 Td (` + texto + `) Tj ET`
		return `<< /Length ` + strconv.Itoa(len(c)) + " >>\nstream\n" + c + "\nendstream"
	}
	cuadro := `0 0 1 rg 0 0 20 20 re f`
	apariencia := `<< /Type /XObject /Subtype /Form /BBox [0 0 20 20] /Length ` + strconv.Itoa(len(cuadro)) + " >>\nstream\n" + cuadro + "\nendstream"
	pagina := func(imagen, contenido, anot int) string {
		return `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /XObject << /Im0 ` + strconv.Itoa(imagen) +
			` 0 R >> /Font << /F1 9 0 R >> >> /Contents ` + strconv.Itoa(contenido) + ` 0 R /Annots [` + strconv.Itoa(anot) + ` 0 R] >>`
	}
	objs := make([]string, 0, 15+len(extras))
	objs = append(objs,
		`<< /Type /Catalog /Pages 2 0 R `+extraCatalogo+` >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		pagina(5, 7, 10),
		pagina(6, 8, 11),
		imagen(14),
		imagen(15),
		contenido("Uno"),
		contenido("Dos"),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
		`<< /Type /Annot /Subtype /Square /Rect [150 150 170 170] /AP << /N 12 0 R >> >>`,
		`<< /Type /Annot /Subtype /Square /Rect [150 150 170 170] /AP << /N 13 0 R >> >>`,
		apariencia,
		apariencia,
		mascara,
		mascara,
	)
	objs = append(objs, extras...)
	return reabrir(t, pdfMinimo(t, `<< /Size `+strconv.Itoa(len(objs)+1)+` /Root 1 0 R >>`, objs))
}

// Comprimir sin pérdida escribe los diccionarios en flujos de objetos y las
// referencias en un flujo /XRef, y lo que sale se ve y se lee igual.
func TestComprimirEscribeFlujosDeObjetos(t *testing.T) {
	d := docParaCompactar(t, "")
	salida, res, err := ComprimirPDF(d, CompresionSinPerdida)
	if err != nil {
		t.Fatal(err)
	}
	if res.Despues >= res.Antes {
		t.Fatalf("no bajó: %d → %d", res.Antes, res.Despues)
	}
	if !bytes.Contains(salida, []byte("/ObjStm")) || !bytes.Contains(salida, []byte("/XRef")) {
		t.Fatal("no hay flujos de objetos ni flujo de referencias")
	}
	if bytes.Contains(salida, []byte("\nxref\n")) || bytes.Contains(salida, []byte("/Catalog")) {
		t.Error("queda la tabla clásica o un diccionario en claro")
	}
	n := reabrir(t, salida)
	enSuSitio(t, n)
	if n.NumPaginas() != 2 {
		t.Fatalf("%d páginas; quería 2", n.NumPaginas())
	}
	for i, quiere := range []string{"Uno", "Dos"} {
		if texto, err := n.TextoPlano(i); err != nil || !strings.Contains(texto, quiere) {
			t.Errorf("página %d: %q, %v; quería %q", i+1, texto, err, quiere)
		}
		if !mismosPixeles(t, d, n, i) {
			t.Errorf("la página %d no se ve igual", i+1)
		}
	}
}

// La imagen repetida viaja una vez, con su máscara, y las dos páginas la nombran; las dos
// apariencias iguales siguen siendo dos, porque rellenar o cambiar una no puede
// cambiar la otra.
func TestComprimirCompartePixelesYNoApariencias(t *testing.T) {
	n := reabrir(t, mustComprimir(t, docParaCompactar(t, "")))
	imagenes, apariencias := make([]int, 0, 2), make([]int, 0, 2)
	for i := range 2 {
		p, err := n.Pagina(i)
		if err != nil {
			t.Fatal(err)
		}
		recursos, _ := n.resolver(p.dict["Resources"]).(pdfDict)
		xobjs, _ := n.resolver(recursos["XObject"]).(pdfDict)
		imagenes = append(imagenes, numDeRef(xobjs["Im0"]))
		anots, _ := n.resolver(p.dict["Annots"]).(pdfArray)
		anot, _ := n.resolver(anots[0]).(pdfDict)
		ap, _ := n.resolver(anot["AP"]).(pdfDict)
		apariencias = append(apariencias, numDeRef(ap["N"]))
	}
	if imagenes[0] == 0 || imagenes[0] != imagenes[1] {
		t.Errorf("imágenes %v; quería la misma", imagenes)
	}
	if apariencias[0] == 0 || apariencias[0] == apariencias[1] {
		t.Errorf("apariencias %v; quería dos distintas", apariencias)
	}
}

// PDF/A-1 es de PDF 1.4: ni flujos de objetos ni flujo de referencias. Desde
// PDF/A-2 sí.
func TestComprimirPDFA1SigueConLaTablaClasica(t *testing.T) {
	for _, c := range []struct {
		parte   string
		clasica bool
	}{{"1", true}, {"2", false}} {
		d := docParaCompactar(t, `/Metadata 16 0 R`, metadatosPDFA(c.parte))
		salida := mustComprimir(t, d)
		if got := reabrir(t, salida).DeclaraPDFA(); got != c.parte+"b" {
			t.Fatalf("PDF/A-%s: declara %q", c.parte, got)
		}
		if clasica := bytes.Contains(salida, []byte("\nxref\n")) && !bytes.Contains(salida, []byte("/ObjStm")); clasica != c.clasica {
			t.Errorf("PDF/A-%s: tabla clásica = %v; quería %v", c.parte, clasica, c.clasica)
		}
	}
}

// Un documento protegido se comprime con su protección y la tabla clásica: lo
// que va en un flujo de objetos se cifra con el flujo, no cadena a cadena.
func TestComprimirProtegidoSigueConLaTablaClasica(t *testing.T) {
	protegido, err := ProtegerPDF(docParaCompactar(t, ""), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDFConClave(protegido, "x")
	if err != nil {
		t.Fatal(err)
	}
	salida, _, err := ComprimirPDF(d, CompresionSinPerdida)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(salida, []byte("/ObjStm")) || !bytes.Contains(salida, []byte("/Encrypt")) {
		t.Fatal("quería la tabla clásica y la protección")
	}
	n, err := LeerPDFConClave(salida, "x")
	if err != nil {
		t.Fatal(err)
	}
	if texto, err := n.TextoPlano(1); err != nil || !strings.Contains(texto, "Dos") {
		t.Errorf("página 2: %q, %v", texto, err)
	}
}

// enSuSitio comprueba que cada objeto de un flujo de objetos está en la
// posición que dice su fila de la xref. Nuestro lector lo busca por su número en
// la cabecera del flujo, pero otros van directos a la posición.
func enSuSitio(t *testing.T, d *PDFDoc) {
	t.Helper()
	vistos := 0
	for num, e := range d.xref {
		if !e.enFlujo {
			continue
		}
		fl, err := d.flujoDeObjetos(e.flujoNum)
		if err != nil {
			t.Fatal(err)
		}
		cabecera := strings.Fields(string(fl.datos[:fl.primero]))
		if 2*e.flujoIdx >= len(cabecera) || cabecera[2*e.flujoIdx] != strconv.Itoa(num) {
			t.Fatalf("el objeto %d no está en la posición %d del flujo %d", num, e.flujoIdx, e.flujoNum)
		}
		vistos++
	}
	if vistos == 0 {
		t.Fatal("ningún objeto en un flujo de objetos")
	}
}

func mustComprimir(t *testing.T, d *PDFDoc) []byte {
	t.Helper()
	salida, res, err := ComprimirPDF(d, CompresionSinPerdida)
	if err != nil {
		t.Fatal(err)
	}
	if res.Despues >= res.Antes {
		t.Fatalf("no bajó: %d → %d", res.Antes, res.Despues)
	}
	return salida
}

func mismosPixeles(t *testing.T, a, b *PDFDoc, pagina int) bool {
	t.Helper()
	var imgs [2]*image.RGBA
	for i, d := range []*PDFDoc{a, b} {
		img, err := d.RenderizarPaginaRGBA(pagina, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		imgs[i] = img
	}
	return imgs[0].Bounds() == imgs[1].Bounds() && bytes.Equal(imgs[0].Pix, imgs[1].Pix)
}

// Lo comprimido se firma anexando, con su propio flujo /XRef detrás, y la firma
// valida.
func TestComprimidoSeFirmaAnexando(t *testing.T) {
	comprimido := mustComprimir(t, docParaCompactar(t, ""))
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(reabrir(t, comprimido), OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(firmado, comprimido) {
		t.Fatal("se reescribió el documento; tenía que anexarse")
	}
	if err := validarFirma(firmado); err != nil {
		t.Fatalf("la firma no valida: %v", err)
	}
	if texto, err := reabrir(t, firmado).TextoPlano(1); err != nil || !strings.Contains(texto, "Dos") {
		t.Errorf("página 2: %q, %v", texto, err)
	}
}

// Con más de cien diccionarios hay varios flujos de objetos, y la tabla de
// referencias va comprimida con la predicción PNG.
func TestComprimirDocumentoLargo(t *testing.T) {
	const paginas = 200
	// 1 el catálogo, 2 el árbol, 3 la fuente; cada página en 4+2i y su
	// contenido justo detrás.
	var kids strings.Builder
	objs := make([]string, 0, 3+2*paginas)
	objs = append(objs, `<< /Type /Catalog /Pages 2 0 R >>`, "", `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`)
	for i := range paginas {
		c := `BT /F1 12 Tf 10 10 Td (Hoja ` + strconv.Itoa(i+1) + `) Tj ET`
		objs = append(objs,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /Font << /F1 3 0 R >> >> /Contents `+strconv.Itoa(5+2*i)+` 0 R >>`,
			`<< /Length `+strconv.Itoa(len(c))+" >>\nstream\n"+c+"\nendstream")
		kids.WriteString(strconv.Itoa(4+2*i) + " 0 R ")
	}
	objs[1] = `<< /Type /Pages /Kids [` + kids.String() + `] /Count ` + strconv.Itoa(paginas) + ` >>`
	d := reabrir(t, pdfMinimo(t, `<< /Size `+strconv.Itoa(len(objs)+1)+` /Root 1 0 R >>`, objs))
	salida := mustComprimir(t, d)
	if n := bytes.Count(salida, []byte("/ObjStm")); n < 3 {
		t.Errorf("%d flujos de objetos; quería al menos 3", n)
	}
	if !bytes.Contains(salida, []byte("/Predictor 12")) {
		t.Error("la tabla de referencias no va comprimida")
	}
	n := reabrir(t, salida)
	enSuSitio(t, n)
	if n.NumPaginas() != paginas {
		t.Fatalf("%d páginas; quería %d", n.NumPaginas(), paginas)
	}
	for _, i := range []int{0, 99, 100, paginas - 1} {
		if texto, err := n.TextoPlano(i); err != nil || !strings.Contains(texto, "Hoja "+strconv.Itoa(i+1)) {
			t.Errorf("página %d: %q, %v", i+1, texto, err)
		}
	}
}
