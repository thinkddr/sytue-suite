// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// adjuntar es AdjuntarFicheroPDF seguido de volver a abrir lo que sale.
func adjuntar(t *testing.T, d *PDFDoc, nombre, contenido, descripcion string) *PDFDoc {
	t.Helper()
	salida, err := AdjuntarFicheroPDF(d, nombre, []byte(contenido), descripcion)
	if err != nil {
		t.Fatalf("AdjuntarFicheroPDF(%q): %v", nombre, err)
	}
	if !bytes.HasPrefix(salida, d.buf) {
		t.Fatalf("adjuntar reescribió el documento: tiene que ir anexado")
	}
	return reabrir(t, salida)
}

// quitarAdjunto es QuitarAdjuntoPDF seguido de volver a abrir lo que sale.
func quitarAdjunto(t *testing.T, d *PDFDoc, nombre string, cual int) (*PDFDoc, []byte) {
	t.Helper()
	salida, err := QuitarAdjuntoPDF(d, nombre, cual)
	if err != nil {
		t.Fatalf("QuitarAdjuntoPDF(%q, %d): %v", nombre, cual, err)
	}
	return reabrir(t, salida), salida
}

func nombresYCuales(lista []Adjunto) []string {
	out := make([]string, len(lista))
	for i, a := range lista {
		out[i] = a.Nombre + "#" + strconv.Itoa(a.Cual)
	}
	return out
}

// Un fichero adjuntado se ve en la lista con lo que se dijo de él y sale igual
// que entró; el MIME lo pone la extensión.
func TestAdjuntarFichero(t *testing.T) {
	const xml = `<factura><total>119.00</total></factura>`
	d := adjuntar(t, docConAdjuntos(t, ""), "../../factura.xml", xml, "Factura\nelectrónica")
	lista := d.AdjuntosDelDocumento()
	if len(lista) != 1 {
		t.Fatalf("adjuntos = %+v, quería 1", lista)
	}
	a := lista[0]
	if a.Nombre != "factura.xml" || a.Descripcion != "Factura electrónica" || a.Pagina != -1 {
		t.Errorf("adjunto = %+v; quería factura.xml, sin la ruta, con su descripción y del documento", a)
	}
	if a.TamanoBytes != len(xml) || !strings.HasSuffix(a.Tipo, "/xml") {
		t.Errorf("tamaño = %d, tipo = %q; quería %d y un MIME de XML", a.TamanoBytes, a.Tipo, len(xml))
	}
	datos, err := d.ExtraerAdjunto("factura.xml", 0)
	if err != nil || string(datos) != xml {
		t.Fatalf("ExtraerAdjunto = %q, %v; quería %q", datos, err, xml)
	}
	// Un nombre que no sea ASCII se lee igual.
	d = adjuntar(t, d, "presupuesto año.ods", "hoja", "")
	if got := nombresYCuales(d.AdjuntosDelDocumento()); strings.Join(got, ",") != "factura.xml#0,presupuesto año.ods#0" {
		t.Errorf("adjuntos = %v", got)
	}
}

// Dos que se llaman igual son dos, cada uno con su contenido, y el árbol sigue
// ordenado por sus claves, que no se repiten.
func TestAdjuntarDosQueSeLlamanIgual(t *testing.T) {
	d := docConAdjuntos(t,
		`/Names << /EmbeddedFiles 4 0 R >>`,
		`<< /Names [(b.txt) 5 0 R] >>`,
		`<< /Type /Filespec /F (b.txt) /EF << /F 6 0 R >> >>`,
		flujoAdjunto("de antes"))
	d = adjuntar(t, d, "b.txt", "uno", "")
	d = adjuntar(t, d, "a.txt", "dos", "")
	d = adjuntar(t, d, "b.txt", "tres", "")
	if got := nombresYCuales(d.AdjuntosDelDocumento()); strings.Join(got, ",") != "a.txt#0,b.txt#0,b.txt#1,b.txt#2" {
		t.Fatalf("adjuntos = %v; quería los cuatro, en el orden de sus claves", got)
	}
	for cual, quiere := range []string{"de antes", "uno", "tres"} {
		if datos, err := d.ExtraerAdjunto("b.txt", cual); err != nil || string(datos) != quiere {
			t.Errorf("b.txt#%d = %q, %v; quería %q", cual, datos, err, quiere)
		}
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	nombres, _ := d.resolver(raiz["Names"]).(pdfDict)
	arbol, _ := d.resolver(nombres["EmbeddedFiles"]).(pdfDict)
	hojas, _ := d.hojasDelArbolDeNombres(arbol, 0)
	claves := make([]string, 0, len(hojas))
	for _, h := range hojas {
		claves = append(claves, h.clave)
	}
	if strings.Join(claves, "|") != "a.txt|b.txt|b.txt (2)|b.txt (3)" {
		t.Errorf("claves = %q; quería únicas y ordenadas", claves)
	}
}

// Un árbol con /Kids se conserva entero, y uno que no se ha podido leer entero
// no se reescribe: se perderían las hojas que no se leyeron.
func TestAdjuntarConservaElArbol(t *testing.T) {
	d := docConAdjuntos(t,
		`/Names 4 0 R`,
		`<< /EmbeddedFiles 5 0 R /Dests << >> >>`,
		`<< /Kids [6 0 R 7 0 R] >>`,
		`<< /Limits [(a) (a)] /Names [(a) 8 0 R] >>`,
		`<< /Limits [(c) (c)] /Names [(c) 9 0 R] >>`,
		`<< /Type /Filespec /F (a.txt) /EF << /F 10 0 R >> >>`,
		`<< /Type /Filespec /F (c.txt) /EF << /F 11 0 R >> >>`,
		flujoAdjunto("A"), flujoAdjunto("C"))
	d = adjuntar(t, d, "b.txt", "B", "")
	if got := nombresYCuales(d.AdjuntosDelDocumento()); strings.Join(got, ",") != "a.txt#0,b.txt#0,c.txt#0" {
		t.Fatalf("adjuntos = %v", got)
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if _, ok := raiz["Names"].(pdfRef); !ok {
		t.Errorf("el /Names indirecto se reescribe en su sitio, no en el catálogo")
	}
	nombres, _ := d.resolver(raiz["Names"]).(pdfDict)
	if _, ok := nombres["Dests"]; !ok {
		t.Errorf("se perdió el resto del /Names: %v", nombres)
	}

	// x.txt cuelga a diez niveles y no se lista; notas.txt es un clip de la
	// página, y quitarlo también reescribe el árbol.
	hondo := docConPaginaYAdjuntos(t, `/Names << /EmbeddedFiles 4 0 R >>`, `/Annots [16 0 R]`,
		`<< /Kids [5 0 R] >>`, `<< /Kids [6 0 R] >>`, `<< /Kids [7 0 R] >>`, `<< /Kids [8 0 R] >>`,
		`<< /Kids [9 0 R] >>`, `<< /Kids [10 0 R] >>`, `<< /Kids [11 0 R] >>`, `<< /Kids [12 0 R] >>`,
		`<< /Kids [13 0 R] >>`, `<< /Names [(x) 14 0 R] >>`,
		`<< /Type /Filespec /F (x.txt) /EF << /F 15 0 R >> >>`, flujoAdjunto("X"),
		`<< /Type /Annot /Subtype /FileAttachment /Rect [10 10 30 30] /FS 17 0 R >>`,
		`<< /Type /Filespec /F (notas.txt) /EF << /F 18 0 R >> >>`, flujoAdjunto("N"))
	for _, err := range []error{
		func() error { _, err := AdjuntarFicheroPDF(hondo, "y.txt", []byte("Y"), ""); return err }(),
		func() error { _, err := QuitarAdjuntoPDF(hondo, "notas.txt", 0); return err }(),
	} {
		var entrada *InputError
		if !errors.As(err, &entrada) {
			t.Errorf("con un árbol más hondo de lo que se lee: %v; quería que se negara", err)
		}
	}
}

// Quitar un adjunto lo quita de verdad: no queda en el fichero, ni en la lista
// /AF de un PDF/A-3, ni como documento inicial de una cartera. Y el que se llama
// igual sigue ahí.
func TestQuitarAdjunto(t *testing.T) {
	d := docConAdjuntos(t,
		`/Names << /EmbeddedFiles 4 0 R >> /AF [5 0 R 6 0 R] /Collection << /D (b.txt) /View /D >>`,
		`<< /Names [(b.txt) 5 0 R (b.txt 2) 6 0 R] >>`,
		`<< /Type /Filespec /F (b.txt) /EF << /F 7 0 R >> >>`,
		`<< /Type /Filespec /F (b.txt) /EF << /F 8 0 R >> >>`,
		flujoAdjunto("SECRETO-QUE-SE-VA"), flujoAdjunto("lo que se queda"))
	d, salida := quitarAdjunto(t, d, "b.txt", 0)
	if bytes.Contains(salida, []byte("SECRETO-QUE-SE-VA")) {
		t.Fatalf("el fichero quitado sigue dentro del documento")
	}
	lista := d.AdjuntosDelDocumento()
	if len(lista) != 1 {
		t.Fatalf("adjuntos = %+v; quería solo el otro", lista)
	}
	if datos, err := d.ExtraerAdjunto("b.txt", 0); err != nil || string(datos) != "lo que se queda" {
		t.Errorf("el que queda = %q, %v", datos, err)
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if af := arrayResuelto(d, raiz["AF"]); len(af) != 1 {
		t.Errorf("/AF = %v; quería solo la ficha que queda", af)
	}
	col, _ := d.resolver(raiz["Collection"]).(pdfDict)
	if _, ok := col["D"]; ok || col["View"] != pdfName("D") {
		t.Errorf("/Collection = %v; quería sin el documento inicial quitado y con lo demás", col)
	}

	// El último: el /Names se va entero si no le queda nada.
	d, _ = quitarAdjunto(t, d, "b.txt", 0)
	raiz, _ = d.resolver(d.trailer["Root"]).(pdfDict)
	if len(d.AdjuntosDelDocumento()) != 0 || raiz["Names"] != nil {
		t.Errorf("adjuntos = %+v, /Names = %v; quería ninguno", d.AdjuntosDelDocumento(), raiz["Names"])
	}

	var falta *OperationFailure
	if _, err := QuitarAdjuntoPDF(d, "b.txt", 0); !errors.As(err, &falta) || falta.Status != 404 {
		t.Errorf("quitar uno que no está: %v; quería un 404", err)
	}
}

// Un clip de una página se quita con su anotación.
func TestQuitarAdjuntoDeUnaPagina(t *testing.T) {
	d := docConPaginaYAdjuntos(t, "", `/Annots [4 0 R 7 0 R]`,
		`<< /Type /Annot /Subtype /FileAttachment /Rect [10 10 30 30] /FS 5 0 R >>`,
		`<< /Type /Filespec /F (notas.txt) /EF << /F 6 0 R >> >>`,
		flujoAdjunto("APUNTES-QUE-SE-VAN"),
		`<< /Type /Annot /Subtype /Text /Rect [40 40 60 60] /Contents (se queda) >>`)
	d, salida := quitarAdjunto(t, d, "notas.txt", 0)
	if bytes.Contains(salida, []byte("APUNTES-QUE-SE-VAN")) || len(d.AdjuntosDelDocumento()) != 0 {
		t.Fatalf("el clip sigue: %+v", d.AdjuntosDelDocumento())
	}
	p, _ := d.Pagina(0)
	anots := arrayResuelto(d, p.dict["Annots"])
	if len(anots) != 1 {
		t.Fatalf("/Annots = %v; quería solo la nota", anots)
	}
	if nota, _ := d.resolver(anots[0]).(pdfDict); nota["Subtype"] != pdfName("Text") {
		t.Errorf("queda %v; quería la nota de texto", nota)
	}
}

// metadatosPDFA es un XMP que declara esa parte de PDF/A.
func metadatosPDFA(parte string) string {
	xmp := `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description rdf:about="" xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/">` +
		`<pdfaid:part>` + parte + `</pdfaid:part><pdfaid:conformance>B</pdfaid:conformance>` +
		`</rdf:Description></rdf:RDF></x:xmpmeta>`
	return `<< /Type /Metadata /Subtype /XML /Length ` + strconv.Itoa(len(xmp)) + ` >>` + "\nstream\n" + xmp + "\nendstream"
}

// PDF/A-3 admite cualquier fichero si va como pide (y sigue siéndolo); A-1 no
// admite ninguno y A-2 solo otros PDF/A.
func TestAdjuntarAUnPDFA(t *testing.T) {
	pdfa := func(parte string) *PDFDoc {
		return docConAdjuntos(t, `/Metadata 4 0 R`, metadatosPDFA(parte))
	}
	noPDFA := pdfConFormulario(t)
	for _, c := range []struct {
		parte, quiere string
		datos         []byte
	}{
		{"1", "", []byte("hoja")},
		{"2", "", []byte("hoja")},
		{"2", "", noPDFA},
		{"3", "3b", []byte("hoja")},
	} {
		t.Run("PDF/A-"+c.parte, func(t *testing.T) {
			d := pdfa(c.parte)
			salida, err := AdjuntarFicheroPDF(d, "datos.bin", c.datos, "")
			if err != nil {
				t.Fatal(err)
			}
			if cambio := ArchivalChange(d, salida); (cambio == "") != (c.quiere != "") {
				t.Errorf("ArchivalChange = %q", cambio)
			}
			n := reabrir(t, salida)
			if got := n.DeclaraPDFA(); got != c.quiere {
				t.Fatalf("declara %q; quería %q", got, c.quiere)
			}
			if c.parte != "3" {
				return
			}
			raiz, _ := n.resolver(n.trailer["Root"]).(pdfDict)
			af := arrayResuelto(n, raiz["AF"])
			ficha, _ := n.resolver(af[len(af)-1]).(pdfDict)
			ef, _ := n.resolver(ficha["EF"]).(pdfDict)
			st, _ := n.flujoDelAdjunto(ef)
			params, _ := n.resolver(st.Dict["Params"]).(pdfDict)
			if len(af) != 1 || ficha["AFRelationship"] == nil || st.Dict["Subtype"] != pdfName("application/octet-stream") || params["ModDate"] == nil {
				t.Errorf("/AF = %v, ficha = %v, flujo = %v; quería lo que pide PDF/A-3", af, ficha, st.Dict)
			}
		})
	}
	// Un PDF/A dentro de un PDF/A-2 es lo único que A-2 admite.
	d := pdfa("2")
	conPDFA, err := AdjuntarFicheroPDF(d, "anexo.pdf", d.buf, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := reabrir(t, conPDFA).DeclaraPDFA(); got != "2b" {
		t.Errorf("un PDF/A-2 con otro PDF/A dentro declara %q; quería 2b", got)
	}
}

// Un documento firmado no se cambia sin confirmarlo, y confirmado va anexado: lo
// firmado sigue intacto. Uno cifrado no se cambia.
func TestAdjuntosDeUnDocumentoFirmadoOCifrado(t *testing.T) {
	esc := nuevoEscenario(t)
	id := esc.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	firmado := firmarPara(t, reabrir(t, pdfConFormulario(t)), id, nil)
	entrada := EditOperationInput{Fields: map[string]string{"op": "adjuntar", "nombre": "a.txt"}, Attachment: []byte("A")}
	if _, err := ApplyEditOperation(reabrir(t, firmado), entrada); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("sin confirmar: %v; quería ErrInvalidaFirmas", err)
	}
	d := reabrir(t, firmado)
	d.PermitirInvalidarFirmas()
	res, err := ApplyEditOperation(d, entrada)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(res.Data, firmado) {
		t.Errorf("confirmado, adjuntar tiene que ir anexado")
	}
	if f := unaFirma(t, verificar(t, res.Data, esc.opciones(time.Now()))); !f.Integra {
		t.Errorf("la firma dejó de estar íntegra: %+v", f)
	}

	// Protegido entero: se cambia, y sigue pidiendo su contraseña.
	protegido, err := ProtegerPDF(reabrir(t, pdfConFormulario(t)), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	cifrado, err := LeerPDFConClave(protegido, "x")
	if err != nil {
		t.Fatal(err)
	}
	conAdjunto, err := AdjuntarFicheroPDF(cifrado, "a.txt", []byte("A"), "")
	if err != nil {
		t.Fatalf("adjuntar a un protegido: %v", err)
	}
	if _, err := LeerPDF(conAdjunto); !errors.Is(err, ErrPDFClaveIncorrecta) {
		t.Errorf("tras adjuntar, sin contraseña: %v; quería que la pidiera", err)
	}
	d2, err := LeerPDFConClave(conAdjunto, "x")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := d2.ExtraerAdjunto("a.txt", 0); err != nil || string(b) != "A" {
		t.Errorf("el adjunto = %q, %v", b, err)
	}
	sinAdjunto, err := QuitarAdjuntoPDF(d2, "a.txt", 0)
	if err != nil {
		t.Fatalf("quitar de un protegido: %v", err)
	}
	if _, err := LeerPDF(sinAdjunto); !errors.Is(err, ErrPDFClaveIncorrecta) {
		t.Errorf("tras quitar, sin contraseña: %v; quería que la pidiera", err)
	}

	// Solo los adjuntos cifrados, y abierto sin su contraseña: no hay con qué
	// cifrar uno nuevo ni leer los que se reescribirían.
	soloAdjuntos, err := LeerPDF(pdfConAdjuntoCifrado(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []func(*PDFDoc) error{
		func(d *PDFDoc) error { _, err := AdjuntarFicheroPDF(d, "b.txt", []byte("B"), ""); return err },
		func(d *PDFDoc) error { _, err := QuitarAdjuntoPDF(d, "a.txt", 0); return err },
	} {
		err := op(soloAdjuntos)
		if !errors.Is(err, errAdjuntosCifrado) {
			t.Errorf("adjuntos sin su clave: %v; quería que se negara", err)
			continue
		}
		// Con su código: es lo que la pantalla traduce a su lengua.
		if f := DescribeOperationError(err); f.Code != "pdf_attachments_encrypted" || f.Status != 422 {
			t.Errorf("adjuntos sin su clave: %+v; quería pdf_attachments_encrypted", f)
		}
	}
}

// La operación del motor: lee los campos y el fichero, y dice qué falta.
func TestOperacionesDeAdjuntos(t *testing.T) {
	d := docConAdjuntos(t, "")
	res, err := ApplyEditOperation(d, EditOperationInput{
		Fields:     map[string]string{"op": "adjuntar", "nombre": "notas.txt", "descripcion": "Las notas"},
		Attachment: []byte("hola"),
	})
	if err != nil {
		t.Fatal(err)
	}
	conUno := reabrir(t, res.Data)
	if lista := conUno.AdjuntosDelDocumento(); len(lista) != 1 || lista[0].Descripcion != "Las notas" {
		t.Fatalf("adjuntos = %+v", lista)
	}
	res, err = ApplyEditOperation(conUno, EditOperationInput{Fields: map[string]string{"op": "quitar-adjunto", "nombre": "notas.txt", "cual": "0"}})
	if err != nil {
		t.Fatal(err)
	}
	if lista := reabrir(t, res.Data).AdjuntosDelDocumento(); len(lista) != 0 {
		t.Fatalf("adjuntos = %+v; quería ninguno", lista)
	}
	for _, campos := range []map[string]string{
		{"op": "adjuntar", "nombre": "x.txt"},
		{"op": "quitar-adjunto"},
		{"op": "quitar-adjunto", "nombre": "notas.txt", "cual": "-1"},
	} {
		var entrada *InputError
		if _, err := ApplyEditOperation(conUno, EditOperationInput{Fields: campos}); !errors.As(err, &entrada) {
			t.Errorf("%v: %v; quería un error de entrada", campos, err)
		}
	}
	_, err = AdjuntarFicheroPDF(d, "x.txt", make([]byte, MaxAttachmentBytes+1), "")
	if f := DescribeOperationError(err); err == nil || f.Code != "payload_too_large" || f.Status != 413 {
		t.Errorf("uno de más de %d bytes: %v; quería payload_too_large", MaxAttachmentBytes, err)
	}
	var falta *InputError
	if _, err := AdjuntarFicheroPDF(d, "../", []byte("x"), ""); !errors.As(err, &falta) {
		t.Errorf("sin nombre utilizable: %v; quería que se negara", err)
	}
}

// adjuntarAPagina es la operación de adjuntar con `pagina` y lo que se pida.
func adjuntarAPagina(d *PDFDoc, campos map[string]string, datos string) (EditOperationResult, error) {
	f := map[string]string{"op": "adjuntar", "nombre": "acta.txt", "pagina": "1"}
	maps.Copy(f, campos)
	return ApplyEditOperation(d, EditOperationInput{Fields: f, Attachment: []byte(datos)})
}

// Un fichero adjunto a una página es el clip de Foxit y Acrobat: una anotación
// /FileAttachment donde se pidió, con su apariencia. Sale en la lista de
// adjuntos con su página y en los comentarios, se extrae como entró, y quitarlo
// se lleva el clip.
func TestAdjuntarAUnaPagina(t *testing.T) {
	d := docConAdjuntos(t, "")
	res, err := adjuntarAPagina(d, map[string]string{"descripcion": "El acta", "x": "30", "y": "70", "autor": "Ana"}, "ACTA")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(res.Data, d.buf) {
		t.Fatal("tiene que ir anexado")
	}
	d2 := reabrir(t, res.Data)
	lista := d2.AdjuntosDelDocumento()
	if len(lista) != 1 || lista[0].Nombre != "acta.txt" || lista[0].Pagina != 0 || lista[0].Descripcion != "El acta" {
		t.Fatalf("adjuntos = %+v; quería acta.txt en la página 1", lista)
	}
	if b, err := d2.ExtraerAdjunto("acta.txt", 0); err != nil || string(b) != "ACTA" {
		t.Errorf("ExtraerAdjunto = %q, %v", b, err)
	}
	anots := d2.AnotacionesDelDocumento()
	if len(anots) != 1 {
		t.Fatalf("comentarios = %+v; quería el clip", anots)
	}
	if a := anots[0]; a.Tipo != "FileAttachment" || a.Texto != "El acta" || a.Autor != "Ana" ||
		a.Rect != [4]float64{30, 70 - ladoDelClip, 30 + ladoDelClip, 70} {
		t.Errorf("clip = %+v", a)
	}
	// Con apariencia propia: sin ella, cada lector pinta el clip a su manera o,
	// como pdf.js, no pinta nada.
	p, _ := d2.Pagina(0)
	clip, _ := d2.resolver(arrayResuelto(d2, p.dict["Annots"])[0]).(pdfDict)
	ap, _ := d2.resolver(clip["AP"]).(pdfDict)
	if st, ok := d2.resolver(ap["N"]).(*pdfStream); !ok {
		t.Error("el clip no tiene apariencia")
	} else if c, err := d2.datosDeFlujo(st); err != nil || !bytes.Contains(c, []byte(" c\n")) {
		t.Errorf("la apariencia no dibuja el clip: %q, %v", c, err)
	}
	if clip["Name"] != pdfName("Paperclip") || clip["F"] != int64(4) {
		t.Errorf("/Name %v, /F %v; quería Paperclip e imprimible", clip["Name"], clip["F"])
	}

	d3, _ := quitarAdjunto(t, d2, "acta.txt", 0)
	if len(d3.AnotacionesDelDocumento()) != 0 || len(d3.AdjuntosDelDocumento()) != 0 {
		t.Errorf("quitado, quedan %+v y %+v", d3.AnotacionesDelDocumento(), d3.AdjuntosDelDocumento())
	}
}

// Sin posición, arriba a la izquierda dentro del margen; con una que se sale un
// poco del borde, se mete dentro; con una que no es de la página, se niega.
func TestAdjuntarAUnaPaginaDonde(t *testing.T) {
	d := docConAdjuntos(t, "")
	caja := d.paginas[0].Caja
	for _, c := range []struct {
		x, y   string
		quiere [2]float64
	}{
		{"", "", [2]float64{caja[0] + 24, caja[3] - 24}},
		{"-5", "", [2]float64{caja[0], caja[3] - 24}},
		{"", strconv.FormatFloat(caja[3]+3, 'f', -1, 64), [2]float64{caja[0] + 24, caja[3]}},
	} {
		res, err := adjuntarAPagina(d, map[string]string{"x": c.x, "y": c.y}, "x")
		if err != nil {
			t.Fatalf("x %q y %q: %v", c.x, c.y, err)
		}
		a := reabrir(t, res.Data).AnotacionesDelDocumento()
		if len(a) != 1 || a[0].Rect[0] != c.quiere[0] || a[0].Rect[3] != c.quiere[1] {
			t.Errorf("x %q y %q: %+v; quería la esquina en %v", c.x, c.y, a, c.quiere)
		}
	}
	for _, campos := range []map[string]string{
		{"x": "5000"}, {"y": "-300"}, {"x": "NaN"}, {"x": "uno"}, {"pagina": "9"}, {"pagina": "0"},
	} {
		var entrada *InputError
		if _, err := adjuntarAPagina(d, campos, "x"); !errors.As(err, &entrada) {
			t.Errorf("%v: %v; quería un error de entrada", campos, err)
		}
	}
}

// Sobre una firma es un comentario: va anexado sin pedir permiso y la firma
// sigue íntegra; una certificación /P 1 no lo admite sin permiso, y con él se
// anexa igual. En un protegido, sigue protegido.
func TestAdjuntarAUnaPaginaFirmadaOProtegida(t *testing.T) {
	esc := nuevoEscenario(t)
	id := esc.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	firmado := firmarPara(t, reabrir(t, pdfConFormulario(t)), id, nil)
	res, err := adjuntarAPagina(reabrir(t, firmado), nil, "A")
	if err != nil {
		t.Fatalf("sobre una firma: %v", err)
	}
	if !bytes.HasPrefix(res.Data, firmado) {
		t.Error("tiene que ir anexado")
	}
	if f := unaFirma(t, verificar(t, res.Data, esc.opciones(time.Now()))); !f.Integra {
		t.Errorf("la firma dejó de estar íntegra: %+v", f)
	}

	p1, err := os.ReadFile(filepath.Join("testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adjuntarAPagina(reabrir(t, p1), nil, "A"); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("/P 1 sin permiso: %v; quería ErrInvalidaFirmas", err)
	}
	d := reabrir(t, p1)
	d.PermitirInvalidarFirmas()
	if res, err := adjuntarAPagina(d, nil, "A"); err != nil || !bytes.HasPrefix(res.Data, p1) {
		t.Fatalf("/P 1 con permiso: %v; quería anexarlo", err)
	}

	protegido, err := ProtegerPDF(reabrir(t, pdfConFormulario(t)), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	cifrado, err := LeerPDFConClave(protegido, "x")
	if err != nil {
		t.Fatal(err)
	}
	res, err = adjuntarAPagina(cifrado, map[string]string{"descripcion": "SECRETO-DEL-CLIP"}, "CONTENIDO-SECRETO")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerPDF(res.Data); !errors.Is(err, ErrPDFClaveIncorrecta) {
		t.Errorf("sin contraseña: %v; quería que la pidiera", err)
	}
	if bytes.Contains(res.Data, []byte("SECRETO")) {
		t.Error("el clip o el fichero van en claro")
	}
	d4, err := LeerPDFConClave(res.Data, "x")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := d4.ExtraerAdjunto("acta.txt", 0); err != nil || string(b) != "CONTENIDO-SECRETO" {
		t.Errorf("el adjunto = %q, %v", b, err)
	}
}
