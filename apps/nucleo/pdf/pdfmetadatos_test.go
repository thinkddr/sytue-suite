// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestEditarMetadatosCambiaSoloLoQueSePide es el check de la pieza: corregir el
// título no puede borrar el autor ni la fecha de creación, porque entonces
// arreglar una cosa estropea otra sin avisar.
func TestEditarMetadatosCambiaSoloLoQueSePide(t *testing.T) {
	salida, _, err := EditarMetadatosPDF(docDePrueba(t, "informe"), Metadatos{
		Titulo: new("Informe anual 2026"),
		Autor:  new("Sytue"),
	})
	if err != nil {
		t.Fatalf("EditarMetadatosPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF con metadatos no abre: %v", err)
	}
	h := d.Huella()
	if h.Titulo != "Informe anual 2026" {
		t.Errorf("título = %q", h.Titulo)
	}
	if h.Autor != "Sytue" {
		t.Errorf("autor = %q", h.Autor)
	}

	// Y ahora SOLO el asunto: el título y el autor tienen que sobrevivir.
	segunda, _, err := EditarMetadatosPDF(d, Metadatos{Asunto: new("Cuentas")})
	if err != nil {
		t.Fatalf("segunda edición: %v", err)
	}
	d2, err := LeerPDF(segunda)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	h2 := d2.Huella()
	if h2.Titulo != "Informe anual 2026" || h2.Autor != "Sytue" {
		t.Errorf("se perdió lo anterior al tocar el asunto: %+v", h2)
	}
	if h2.Asunto != "Cuentas" {
		t.Errorf("asunto = %q", h2.Asunto)
	}
}

// TestMetadatoVacioBorra: es la única forma de quitar el nombre del autor sin
// borrar todo lo demás, que es lo que hace SanearMetadatosPDF.
func TestMetadatoVacioBorra(t *testing.T) {
	conAutor, _, err := EditarMetadatosPDF(docDePrueba(t, "x"), Metadatos{
		Titulo: new("Contrato"), Autor: new("Ana Pérez"),
	})
	if err != nil {
		t.Fatalf("EditarMetadatosPDF: %v", err)
	}
	d, err := LeerPDF(conAutor)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	sinAutor, _, err := EditarMetadatosPDF(d, Metadatos{Autor: new("")})
	if err != nil {
		t.Fatalf("borrar el autor: %v", err)
	}
	d2, err := LeerPDF(sinAutor)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	h := d2.Huella()
	if h.Autor != "" {
		t.Errorf("autor = %q, quería vacío", h.Autor)
	}
	if h.Titulo != "Contrato" {
		t.Errorf("borrar el autor se llevó el título: %q", h.Titulo)
	}
}

func TestLaHuellaDiceElIdioma(t *testing.T) {
	for catalogo, idioma := range map[string]string{"": "", "/Lang (es-ES)": "es-ES", "/Lang <FEFF0065006C>": "el", "/Lang /es": ""} {
		if h := docParaLaWeb(t, catalogo).Huella(); h.Idioma != idioma {
			t.Errorf("%q: %q", catalogo, h.Idioma)
		}
	}
}

// TestEditarMetadatosNoTocaLoAnterior: va por anexo, así que una firma previa
// sigue verificando su rango. Corregir un título no puede tirar una firma.
func TestEditarMetadatosNoTocaLoAnterior(t *testing.T) {
	base, err := ImagenesAPDF([]ImagenAPagina{{Datos: pngDePrueba(t, 40, 40, false), Nombre: "s.png"}})
	if err != nil {
		t.Fatalf("ImagenesAPDF: %v", err)
	}
	doc, err := LeerPDF(base)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	salida, _, err := EditarMetadatosPDF(doc, Metadatos{Titulo: new("Escaneo")})
	if err != nil {
		t.Fatalf("EditarMetadatosPDF: %v", err)
	}
	if len(salida) <= len(base) || !bytes.Equal(salida[:len(base)], base) {
		t.Fatal("el anexo tocó los bytes originales")
	}
}

// TestMetadatosSeLimpian: un título con controles ensucia la barra de cualquier
// visor que lo pinte tal cual.
func TestMetadatosSeLimpian(t *testing.T) {
	if got := recortarMetadato("  Informe\x00\x07\r\nanual\tde\n\uffff20\x7f\ufffe26\rfirmado \r\n "); got != "Informe anual de 2026 firmado" {
		t.Errorf("recortarMetadato = %q", got)
	}
	largo := strings.Repeat("a", maxLargoMetadato+50)
	if got := recortarMetadato(largo); len([]rune(got)) != maxLargoMetadato {
		t.Errorf("largo = %d, quería el tope de %d", len([]rune(got)), maxLargoMetadato)
	}
}

// TestEditarMetadatosSinNadaQueCambiar: pedirlo sin campos es un error de quien
// llama, y decirlo evita devolver una copia idéntica que parece un cambio.
func TestEditarMetadatosSinNadaQueCambiar(t *testing.T) {
	if _, _, err := EditarMetadatosPDF(docDePrueba(t, "x"), Metadatos{}); err == nil {
		t.Error("sin ninguna propiedad debería fallar")
	}
}

// Un flujo de xref que su propia tabla no cuenta (issue-90-example.pdf de pdfplumber): lo
// nuevo no lleva su número, que pypdf seguiría leyendo el flujo. Con uno disparatado, tampoco
// se deja de guardar.
func TestLoNuevoNoPisaElFlujoDeXref(t *testing.T) {
	t.Parallel()
	for _, num := range []int{4, maxObjetosAnexo} {
		var b bytes.Buffer
		b.WriteString("%PDF-1.5\n")
		tabla := "00000000"
		for i, o := range []string{
			"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>",
		} {
			tabla += fmt.Sprintf("01%04X00", b.Len())
			fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
		}
		xref := b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n<< /Type /XRef /Size 4 /W [1 2 1] /Root 1 0 R /Filter /ASCIIHexDecode /Length %d >>\nstream\n%s>\nendstream\nendobj\nstartxref\n%d\n%%%%EOF\n", num, len(tabla)+1, tabla, xref)
		doc, _ := editado(t, b.Bytes(), Metadatos{Titulo: new("Nuevo")})
		if n := bytes.Count(doc.buf, fmt.Appendf(nil, "\n%d 0 obj\n", num)); doc.reparado || n != 1 || doc.Huella().Titulo != "Nuevo" {
			t.Errorf("el objeto %d está %d veces (reparado: %v): %q", num, n, doc.reparado, doc.Huella().Titulo)
		}
		if _, err := AdjuntarFicheroPDF(doc, "a.txt", []byte("uno"), ""); err != nil {
			t.Errorf("con el objeto %d no se adjunta: %v", num, err)
		}
	}
}

// El título es el nombre del documento y sigue con él; el autor y lo demás de /Info son
// historial, salvo que se hayan corregido en Propiedades. En otro documento, o al censurar, no
// viaja ni el título.
func TestElTituloSigueConElDocumento(t *testing.T) {
	t.Parallel()
	const titulo = "Ελληνικά (acta) é"
	todas := Metadatos{
		Titulo: new(titulo), Autor: new("Ana"), Asunto: new("Cuentas"), Palabras: new("uno, dos"),
		Propias: []Propiedad{{Nombre: "Nº de expediente", Valor: "X-14 (é)"}},
	}
	datos, _, err := EditarMetadatosPDF(docDePrueba(t, "una", "dos"), todas)
	if err != nil {
		t.Fatal(err)
	}
	corregido := reabrir(t, datos)
	// El mismo, hecho por otro programa.
	ajeno := reabrir(t, datos)
	info, _ := ajeno.resolver(ajeno.trailer["Info"]).(pdfDict)
	info["Producer"] = pdfString("Otro")
	for _, d := range []*PDFDoc{corregido, ajeno} {
		quiere := huellaDelDocumento{Titulo: titulo}
		if d == corregido {
			quiere = huellaDelDocumento{Titulo: titulo, Autor: "Ana", Asunto: "Cuentas", Palabras: "uno, dos", Productor: productorSytue, Propias: todas.Propias}
		}
		probarLoQueQueda(t, d, quiere)
	}

	// Entero, aunque en Propiedades no se pueda escribir tanto, y en una línea.
	largo := strings.Repeat("ñ", maxLargoMetadato+1)
	info, _ = corregido.resolver(corregido.trailer["Info"]).(pdfDict)
	info["Subject"], info["Notas"], info["Vacia"] = cadenaUTF16("uno\r\n"+largo), cadenaUTF16(largo), pdfString("")
	salida, err := BorrarPaginasPDF(corregido, []int{0})
	if err != nil {
		t.Fatal(err)
	}
	if h := reabrir(t, salida).huellaEntera(); h.Asunto != "uno "+largo || len(h.Propias) != 2 || h.Propias[0] != (Propiedad{Nombre: "Notas", Valor: largo}) {
		t.Errorf("quedan %d bytes del asunto y %d propias", len(h.Asunto), len(h.Propias))
	}
}

func probarLoQueQueda(t *testing.T, d *PDFDoc, queda huellaDelDocumento) {
	t.Helper()
	for _, c := range []struct {
		nombre string
		hacer  func() ([]byte, error)
		quiere huellaDelDocumento
	}{
		{"comentar", func() ([]byte, error) {
			return AnadirAnotacionesPDF(d, []Anotacion{{Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "x"}})
		}, queda},
		{"comprimir", func() ([]byte, error) {
			b, _, err := ComprimirPDF(d, CompresionSinPerdida)
			return b, err
		}, queda},
		{"borrar una página", func() ([]byte, error) { return BorrarPaginasPDF(d, []int{0}) }, queda},
		{"reordenar", func() ([]byte, error) { return ExtraerPaginasPDF(d, []int{1, 0}) }, queda},
		{"extraer una página", func() ([]byte, error) { return ExtraerPaginasPDF(d, []int{0}) }, huellaDelDocumento{}},
		{"combinar", func() ([]byte, error) { return CombinarPDF(d, docDePrueba(t, "otro")) }, huellaDelDocumento{}},
		{"censurar", func() ([]byte, error) {
			return RedactarPDF(d, []AreaRedaccion{{X1: 10, Y1: 10, X2: 30, Y2: 30}})
		}, huellaDelDocumento{}},
		{"limpiar los metadatos", func() ([]byte, error) { return SanearMetadatosPDF(d) }, huellaDelDocumento{}},
	} {
		salida, err := c.hacer()
		if err != nil {
			t.Errorf("%s: %v", c.nombre, err)
			continue
		}
		if h := reabrir(t, salida).Huella(); fmt.Sprintf("%+v", h) != fmt.Sprintf("%+v", c.quiere) {
			t.Errorf("%s: queda %+v, quería %+v", c.nombre, h, c.quiere)
		}
	}
	protegido, err := ProtegerPDF(d, OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	if abierto, err := LeerPDFConClave(protegido, "x"); err != nil || abierto.Huella().Titulo != queda.Titulo || bytes.Contains(protegido, cadenaUTF16(queda.Titulo)) {
		t.Errorf("protegido: %v", err)
	}
}

// Uno con una página puesta dos veces, o con una escrita dentro del árbol, sigue siendo él.
func TestElTituloDeUnoConPaginasRepetidas(t *testing.T) {
	t.Parallel()
	const pagina = "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>"
	for _, hijas := range []string{"3 0 R 3 0 R", "3 0 R " + pagina} {
		d := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R /Info 4 0 R >>", []string{
			"<< /Type /Catalog /Pages 2 0 R /Lang (el) >>", "<< /Type /Pages /Kids [" + hijas + "] /Count 2 >>", pagina, "<< /Title (Acta) >>",
		}))
		if d.NumPaginas() != 2 {
			t.Fatalf("[%s]: %d páginas", hijas, d.NumPaginas())
		}
		for _, c := range []struct {
			orden          []int
			titulo, idioma string
		}{{[]int{0, 1}, "Acta", "el"}, {[]int{1, 0}, "Acta", "el"}, {[]int{0, 0}, "", ""}, {[]int{1}, "", ""}} {
			out, err := ExtraerPaginasPDF(d, c.orden)
			if err != nil {
				t.Fatal(err)
			}
			if h := reabrir(t, out).Huella(); h.Titulo != c.titulo || c.titulo != "" && h.Idioma != c.idioma {
				t.Errorf("[%s] %v: %+v", hijas, c.orden, h)
			}
		}
	}
	// Las mismas páginas, pero una de otro, es otro documento.
	a, b := docDePrueba(t, "una", "dos"), docDePrueba(t, "una", "dos")
	e := &PDFEnsamblador{pendientes: []paginaPendiente{{origen: a}, {origen: b, indice: 1}}}
	if e.documentoEntero() != nil {
		t.Error("dos medios documentos pasan por uno")
	}
	if e.pendientes[1].origen = a; e.documentoEntero() != a {
		t.Error("uno con todas sus páginas no se reconoce")
	}
}

// En un PDF/A va también en el XMP, que es donde la norma lo busca; PDF/A-4 no admite /Info.
func TestElTituloDeUnPDFA(t *testing.T) {
	t.Parallel()
	for parte, conInfo := range map[string]bool{"1": true, "2": true, "4": false} {
		conTitulo := strings.Replace(metadatosPDFA(parte), "</pdfaid:part>", `</pdfaid:part><dc:title xmlns:dc="http://purl.org/dc/elements/1.1/"><rdf:Alt><rdf:li xml:lang="x-default">Uno &amp; dos</rdf:li></rdf:Alt></dc:title>`, 1)
		cuerpo := conTitulo[strings.Index(conTitulo, "stream\n")+7 : strings.LastIndex(conTitulo, "\nendstream")]
		if parte == "4" {
			cuerpo = strings.Replace(cuerpo, "<pdfaid:conformance>B</pdfaid:conformance>", "<pdfaid:rev>2020</pdfaid:rev>", 1)
		}
		d := docParaCompactar(t, `/Metadata 16 0 R`, flujoDePrueba("/Type /Metadata /Subtype /XML", cuerpo))
		n := reabrir(t, mustComprimir(t, d))
		if n.DeclaraPDFA() == "" {
			t.Fatalf("PDF/A-%s: ya no lo es", parte)
		}
		if h := n.Huella(); h.Titulo != "Uno & dos" {
			t.Errorf("PDF/A-%s: título %q", parte, h.Titulo)
		}
		info, _ := n.resolver(n.trailer["Info"]).(pdfDict)
		if (info != nil) != conInfo || conInfo && textoDeObjeto(n, info["Title"]) != "Uno & dos" {
			t.Errorf("PDF/A-%s: /Info %v", parte, info)
		}
	}
}
