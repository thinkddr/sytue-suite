// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

func celdas(t *testing.T, datos []byte, separador rune) [][]string {
	t.Helper()
	datos, ok := bytes.CutPrefix(datos, []byte("\xef\xbb\xbf"))
	if !ok {
		t.Fatal("la hoja va sin BOM: Excel la abriría con los acentos rotos")
	}
	l := csv.NewReader(bytes.NewReader(datos))
	l.Comma = separador
	filas, err := l.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return filas
}

func hojaDe(t *testing.T, campos map[string]string, files []FicheroSuelto, data string) FormOperationResult {
	t.Helper()
	r, err := ApplyFormSheet(t.Context(), campos, files, []byte(data))
	if err != nil {
		t.Fatalf("%v: %v", campos, err)
	}
	return r
}

// Una fila por documento y una columna por campo, los de todos en el orden del primero. Lo
// que no da ninguna fila se cuenta y no para a los demás.
func TestReunirLosDatosDeVariosFormularios(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	uno := formularioDePrueba(t, map[string]string{"nombre": "=HYPERLINK(\"x\")", "notas": "línea; uno\nlínea \"dos\"", "acepto": "Yes"})
	firmado, err := FirmarIncrementalPDF(uno, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	reglas, err := RellenarFormularioPDF(reabrir(t, formularioConReglas(t)), map[string]string{"importe": "1234,5", "codigo": "ES07", "nif": "00000014Z"})
	if err != nil {
		t.Fatal(err)
	}
	protegido, err := ProtegerPDF(docDePrueba(t, "x"), OpcionesProteccion{ContrasenaUsuario: "clave", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	files := []FicheroSuelto{
		{`C:\impresos\uno.pdf`, firmado},
		{"protegido.pdf", protegido},
		{"sin campos.pdf", docDePrueba(t, "x").buf},
		{"roto.pdf", []byte("no es un PDF")},
		{"dos.pdf", formularioConDefectos(t)},
		{"tres.pdf", reglas},
	}
	r := hojaDe(t, map[string]string{"op": "reunir", "idioma": "es", "fichero": "Fichero", "firmado": "Firmado"}, files, "")
	filas := celdas(t, r.Data, ';')
	columna := func(fila int, titulo string) string {
		k := slices.Index(filas[0], titulo)
		if k < 0 {
			t.Fatalf("no hay columna %q en %q", titulo, filas[0])
		}
		return filas[fila][k]
	}
	if len(filas) != 4 || !slices.Equal(filas[0][:4], []string{"Fichero", "nombre", "notas", "acepto"}) || slices.Contains(filas[0], "borrar") {
		t.Fatalf("%d filas con los títulos %q", len(filas), filas[0])
	}
	firma := slices.IndexFunc(uno.CamposDelFormulario(), func(c CampoFormulario) bool { return c.Tipo == CampoFirma })
	if firma >= 0 {
		t.Fatal("la prueba ya traía una firma")
	}
	nombreFirma := nombreDeLaFirma(t, firmado)
	for _, c := range []struct {
		fila           int
		titulo, quiero string
	}{
		{1, "Fichero", "uno.pdf"},
		{1, "nombre", "'=HYPERLINK(\"x\")"},
		{1, "notas", "línea; uno\nlínea \"dos\""},
		{1, "acepto", "Yes"},
		{1, nombreFirma, "Firmado"},
		{1, "talla", ""},
		{2, "Fichero", "dos.pdf"},
		{2, "nombre", ""},
		{2, "cliente.nombre", "Luis"},
		{2, "talla", "M"},
		{2, "sabores", "Fresa"},
		{2, nombreFirma, ""},
		{3, "importe", "1234,5"},
		{3, "nif", "00000014Z"},
		{3, "acepto", ""},
	} {
		if got := columna(c.fila, c.titulo); got != c.quiero {
			t.Errorf("%s de la fila %d = %q, quería %q", c.titulo, c.fila, got, c.quiero)
		}
	}
	informe := r.Report
	if informe.Documentos != 3 || informe.Campos != len(filas[0])-1 || fmt.Sprint(informe.Omitidos) != "[{protegido.pdf pdf_password_required} {sin campos.pdf pdf_no_fields} {roto.pdf "+informe.Omitidos[2].Motivo+"}]" {
		t.Errorf("informe = %+v", informe)
	}

	// En inglés, con comas y el número con punto; y con la contraseña, el protegido se abre.
	filas = celdas(t, hojaDe(t, map[string]string{"op": "reunir", "idioma": "en"}, files[5:], "").Data, ',')
	if filas[0][0] != "File" || columna(1, "importe") != "1234.5" {
		t.Errorf("en inglés = %q", filas)
	}
	r = hojaDe(t, map[string]string{"op": "reunir", "clave": "clave"}, files[1:2], "")
	if got := r.Report.Omitidos; len(got) != 1 || got[0].Motivo != "pdf_no_fields" {
		t.Errorf("con su contraseña = %+v", got)
	}
}

func nombreDeLaFirma(t *testing.T, pdf []byte) string {
	t.Helper()
	for _, c := range reabrir(t, pdf).CamposDelFormulario() {
		if c.Tipo == CampoFirma {
			return c.Nombre
		}
	}
	t.Fatal("no hay campo de firma")
	return ""
}

// En .xlsx, todo es texto salvo los números que el formulario trata como tales.
func TestReunirEnXLSX(t *testing.T) {
	relleno, err := RellenarFormularioPDF(reabrir(t, formularioConReglas(t)), map[string]string{"importe": "1234,5", "codigo": "ES<7>&", "nif": "00000014Z", "raro": "=1+1"})
	if err != nil {
		t.Fatal(err)
	}
	r := hojaDe(t, map[string]string{"op": "reunir", "formato": "xlsx"}, []FicheroSuelto{{"a.pdf", relleno}}, "")
	z, err := zip.NewReader(bytes.NewReader(r.Data), int64(len(r.Data)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := z.Open("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	xml, _ := io.ReadAll(f)
	for _, quiero := range []string{
		`<c r="A2" t="inlineStr"><is><t xml:space="preserve">a.pdf</t>`, `<v>1234.5</v>`, `>ES&lt;7&gt;&amp;</t>`, `>00000014Z</t>`,
		`>=1+1</t>`, `<c r="A1" s="1" t="inlineStr">`,
	} {
		if !strings.Contains(string(xml), quiero) {
			t.Errorf("falta %s en %s", quiero, xml)
		}
	}
	if strings.Contains(string(xml), "<f>") {
		t.Error("lleva una fórmula")
	}
	for i, quiero := range map[int]string{0: "A", 25: "Z", 26: "AA", 701: "ZZ", 702: "AAA", 16383: "XFD"} {
		if got := letraDeColumna(i); got != quiero {
			t.Errorf("la columna %d es %q, quería %q", i, got, quiero)
		}
	}
}

func ficherosDelZip(t *testing.T, datos []byte) (nombres []string, pdfs map[string][]byte) {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatal(err)
	}
	pdfs = map[string][]byte{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		nombres = append(nombres, f.Name)
		if pdfs[f.Name], err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
	}
	return nombres, pdfs
}

// Un PDF por fila, con lo que el formulario admite; lo que no, se dice con su fila y su campo.
func TestRepartirUnaHoja(t *testing.T) {
	impreso := []FicheroSuelto{{"impreso.pdf", formularioConReglas(t)}}
	hoja := "\ufeffPersona;codigo;edad;importe;nif;otra;total\r\n" +
		"ana/pérez;ES1;40;12,50;12345678Z;x;siete\r\n" +
		"Ana-Pérez;FR2;17;12.50;1;x;7\r\n" +
		";;;;;;\r\n" +
		";'=1+1;12;;12345678Z;x;7\r\n;;;;;;\r\n"
	r := hojaDe(t, map[string]string{"op": "repartir", "idioma": "es", "columna": "Persona"}, impreso, hoja)
	nombres, pdfs := ficherosDelZip(t, r.Data)
	if !slices.Equal(nombres, []string{"ana-pérez.pdf", "Ana-Pérez (2).pdf", "impreso 004.pdf"}) {
		t.Fatalf("nombres = %q", nombres)
	}
	for _, c := range []struct{ pdf, campo, quiero string }{
		{"ana-pérez.pdf", "codigo", "ES1"},
		{"ana-pérez.pdf", "importe", "12,50"},
		{"ana-pérez.pdf", "total", "12.5"},
		{"Ana-Pérez (2).pdf", "importe", "12.50"},
		{"Ana-Pérez (2).pdf", "codigo", ""},
		{"Ana-Pérez (2).pdf", "edad", ""},
		{"impreso 004.pdf", "nif", "12345678Z"},
		{"impreso 004.pdf", "codigo", ""},
	} {
		if got := campoDe(t, reabrir(t, pdfs[c.pdf]), c.campo).Valor; got != c.quiero {
			t.Errorf("%s de %s = %q, quería %q", c.campo, c.pdf, got, c.quiero)
		}
	}
	informe := r.Report
	if informe.Documentos != 3 || informe.Filas != 3 || !slices.Equal(informe.Sobrantes, []string{"otra"}) {
		t.Errorf("informe = %+v", informe)
	}
	rechazos := map[string]string{}
	for _, d := range informe.Rechazados {
		rechazos[d.Campo] = d.Filas + " " + d.Motivo
	}
	if fmt.Sprint(rechazos) != "map[codigo:3,5 formato edad:3,5 formato nif:3 formato]" {
		t.Errorf("rechazos = %v", rechazos)
	}

	// Lo mismo, junto en un solo PDF y ya sin campos.
	r = hojaDe(t, map[string]string{"op": "repartir", "unir": "1"}, impreso, hoja)
	if doc := reabrir(t, r.Data); r.ContentType != "application/pdf" || doc.NumPaginas() != 3 || len(doc.CamposDelFormulario()) != 0 {
		t.Errorf("unido: %s, %d páginas y %d campos", r.ContentType, doc.NumPaginas(), len(doc.CamposDelFormulario()))
	}
	// Y mirarla sin hacer nada.
	r = hojaDe(t, map[string]string{"op": "mirar-hoja"}, impreso, hoja)
	var vista struct {
		Columnas, Sobrantes []string
		Filas               int
	}
	if err := json.Unmarshal(r.Data, &vista); err != nil || len(vista.Columnas) != 7 || vista.Filas != 4 || !slices.Equal(vista.Sobrantes, []string{"Persona", "otra"}) {
		t.Errorf("vista = %+v, %v", vista, err)
	}
}

// Una casilla admite su estado, un sí o un no; una lista, solo lo que tiene.
func TestRepartirEntreLasOpcionesQueHay(t *testing.T) {
	impreso := []FicheroSuelto{{"a.pdf", formularioConDefectos(t)}}
	hoja := "acepto,talla,sabores,cliente.nombre,borrar\n" +
		"no,s,\"fresa\nChocolate, con leche\",Eva,x\n" +
		"Yes,XL,Vainilla,,x\n" +
		"quizá,,,\"dos\nlíneas\",x\n"
	r := hojaDe(t, map[string]string{"op": "repartir"}, impreso, hoja)
	_, pdfs := ficherosDelZip(t, r.Data)
	for _, c := range []struct{ pdf, campo, quiero string }{
		{"a 001.pdf", "acepto", ""},
		{"a 001.pdf", "talla", "S"},
		{"a 001.pdf", "sabores", "Fresa\nChocolate, con leche"},
		{"a 001.pdf", "cliente.nombre", "Eva"},
		{"a 002.pdf", "acepto", "Yes"},
		{"a 002.pdf", "talla", "M"},
		{"a 002.pdf", "sabores", "Fresa"},
		{"a 002.pdf", "cliente.nombre", ""},
		{"a 003.pdf", "acepto", "Yes"},
		{"a 003.pdf", "talla", ""},
		{"a 003.pdf", "sabores", ""},
	} {
		if got := campoDe(t, reabrir(t, pdfs[c.pdf]), c.campo).Valor; got != c.quiero && (c.quiero != "" || got != "Off") {
			t.Errorf("%s de %s = %q, quería %q", c.campo, c.pdf, got, c.quiero)
		}
	}
	if got := fmt.Sprint(r.Report.Rechazados[0].Campo, r.Report.Rechazados[1].Campo, r.Report.Rechazados[2].Campo, r.Report.Sobrantes); got != "tallasaboresacepto[borrar]" {
		t.Errorf("rechazados y sobrantes = %s", got)
	}
}

// La hoja llega como la guarda cada programa, y vuelve lo que salió al reunir.
func TestLaHojaDeCadaPrograma(t *testing.T) {
	impreso := []FicheroSuelto{{"a.pdf", formularioDePrueba(t, nil).buf}}
	utf16le := make([]byte, 0, 64)
	utf16le = append(utf16le, 0xff, 0xfe)
	for _, u := range utf16.Encode([]rune("nombre\tnotas\nPérez\tñ\n")) {
		utf16le = append(utf16le, byte(u), byte(u>>8))
	}
	for _, c := range []struct{ nombre, idioma, hoja, quiero string }{
		{"UTF-8", "es", "nombre,notas\nPérez,ñ", "Pérez"},
		{"Windows-1252", "es", "nombre;notas\nP\xe9rez;\xf1", "Pérez"},
		{"Windows-1250", "pl-PL", "nombre;notas\n\xa3\xf3d\x9f;x", "Łódź"},
		{"Windows-1251", "bg", "nombre;notas\n\xd1\xee\xf4\xe8\xff;x", "София"},
		{"UTF-16", "es", string(utf16le), "Pérez"},
		{"con la coma en el texto", "es", "nombre;notas\nPérez, Ana;x", "Pérez, Ana"},
		{"de vuelta", "es", "\ufeff" + "nombre;notas\n'-3;x", "-3"},
	} {
		r := hojaDe(t, map[string]string{"op": "repartir", "idioma": c.idioma}, impreso, c.hoja)
		_, pdfs := ficherosDelZip(t, r.Data)
		if got := campoDe(t, reabrir(t, pdfs["a 001.pdf"]), "nombre").Valor; got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.nombre, got, c.quiero)
		}
	}
}

// La coma decimal de la hoja, en un formulario que pide punto.
func TestElSeparadorDecimalDelFormulario(t *testing.T) {
	campo := CampoFormulario{Tipo: CampoTexto, Formato: &FormatoCampo{Clase: "numero"}, pulsacion: `AFNumber_Keystroke(2, 0, 0, 0, "", true);`}
	for celda, quiero := range map[string]string{"12,5": "12.5", "7": "7", "1,2,3": "1,2,3", "a,b": "a,b"} {
		if got, _ := campo.deHoja(celda); got != quiero {
			t.Errorf("%q → %q, quería %q", celda, got, quiero)
		}
	}
}

// Lo que diga la hoja de un total no es un aviso: lo pone el formulario.
func TestElTotalNoSeReparte(t *testing.T) {
	tres := 3
	d := cambiarCampos(t, reabrir(t, formularioConReglas(t)), CampoCambiado{Nombre: "total", MaxLongitud: &tres})
	r := hojaDe(t, map[string]string{"op": "repartir"}, []FicheroSuelto{{"a.pdf", d.buf}}, "importe,total\n7,catorce\n")
	if len(r.Report.Rechazados) != 0 {
		t.Errorf("rechaza %+v", r.Report.Rechazados)
	}
}

// Un formulario que pide punto no admite «1,234»: no es 1.234, y va como está escrito.
func TestElNumeroQueVaALaHoja(t *testing.T) {
	campo := CampoFormulario{Tipo: CampoTexto, Formato: &FormatoCampo{Clase: "numero"}, pulsacion: `AFNumber_Keystroke(2, 0, 0, 0, "", true);`}
	for valor, quiero := range map[string]celdaDeHoja{"1234.5": {"1234.5", true}, "1,234": {"1,234", false}} {
		campo.Valor = valor
		if got := campo.enHoja(""); got != quiero {
			t.Errorf("%q → %+v, quería %+v", valor, got, quiero)
		}
	}
}

func TestLoQueNoSeReparte(t *testing.T) {
	impreso := formularioDePrueba(t, nil).buf
	muchas := "nombre\n" + strings.Repeat("Ana\n", MaxFilasDeDatos)
	if r := hojaDe(t, map[string]string{"op": "mirar-hoja"}, []FicheroSuelto{{"a.pdf", impreso}}, muchas); !strings.Contains(string(r.Data), fmt.Sprint(MaxFilasDeDatos)) {
		t.Errorf("%s", r.Data)
	}
	protegido, err := ProtegerPDF(docDePrueba(t, "x"), OpcionesProteccion{ContrasenaUsuario: "clave", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		pdf          []byte
		hoja, quiero string
	}{
		{docDePrueba(t, "x").buf, "nombre\nAna", "pdf_no_fields"},
		{protegido, "nombre\nAna", "pdf_password_required"},
		{impreso, "Nombre completo\nAna", "pdf_sheet_no_columns"},
		{impreso, "", "pdf_sheet_no_columns"},
		{impreso, "nombre;notas\n;\n", "pdf_sheet_empty"},
		{impreso, muchas + "Ana", "pdf_sheet_too_many_rows"},
		{impreso, strings.Repeat("x", MaxHojaDeDatosBytes+1), "payload_too_large"},
	} {
		_, err := ApplyFormSheet(t.Context(), map[string]string{"op": "repartir"}, []FicheroSuelto{{"a.pdf", c.pdf}}, []byte(c.hoja))
		if f, ok := errors.AsType[*OperationFailure](err); !ok || f.Code != c.quiero {
			t.Errorf("%.30q: %v, quería %s", c.hoja, err, c.quiero)
		}
	}
	if _, err := ApplyFormSheet(t.Context(), map[string]string{"op": "reunir"}, nil, nil); err == nil {
		t.Error("reunir ningún documento tenía que fallar")
	}
}

// Rellenar un firmado no rompe su firma; juntar las filas en uno nuevo la pierde, y pregunta.
func TestRepartirUnFirmado(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(formularioDePrueba(t, nil), OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	files, hoja := []FicheroSuelto{{"a.pdf", firmado}}, "nombre\nAna\nEva\n"
	r := hojaDe(t, map[string]string{"op": "repartir"}, files, hoja)
	_, pdfs := ficherosDelZip(t, r.Data)
	if f := reabrir(t, pdfs["a 002.pdf"]).VerificarFirmas(OpcionesVerificacion{}); len(f) != 1 || !f[0].Integra {
		t.Errorf("firmas = %+v", f)
	}
	if _, err := ApplyFormSheet(t.Context(), map[string]string{"op": "repartir", "unir": "1"}, files, []byte(hoja)); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("unir sin confirmar: %v", err)
	}
	if r := hojaDe(t, map[string]string{"op": "repartir", "unir": "1", "invalidar_firmas": "1"}, files, hoja); reabrir(t, r.Data).NumPaginas() != 2 {
		t.Error("confirmado, no se unen")
	}
}

// El informe viaja en una cabecera: solo ASCII, y lo que no cabe se cuenta.
func TestElInformeCabeEnUnaCabecera(t *testing.T) {
	informe := &InformeDeDatos{Documentos: 2}
	for i := range 300 {
		informe.Omitidos = append(informe.Omitidos, DocumentoOmitido{Nombre: fmt.Sprintf("año %d %s.pdf", i, strings.Repeat("ñ", 200)), Motivo: "pdf_no_fields"})
	}
	cabecera := FormReportHeader(FormOperationResult{Report: informe})
	var got InformeDeDatos
	if err := json.Unmarshal([]byte(cabecera), &got); err != nil {
		t.Fatal(err)
	}
	if len(cabecera) > maxInformeDeDatos || strings.ContainsFunc(cabecera, func(r rune) bool { return r >= 0x7f || r < 0x20 }) {
		t.Errorf("%d bytes: %.80s", len(cabecera), cabecera)
	}
	if len(got.Omitidos) == 0 || len(got.Omitidos)+got.Mas != 300 || !strings.HasPrefix(got.Omitidos[0].Nombre, "año 0 ñ") {
		t.Errorf("caben %d y sobran %d", len(got.Omitidos), got.Mas)
	}
	if len(informe.Omitidos) != 300 || strings.HasSuffix(informe.Omitidos[0].Nombre, "…") {
		t.Error("ha recortado el informe de quien llama")
	}
	if FormReportHeader(FormOperationResult{}) != "" {
		t.Error("sin informe no hay cabecera")
	}
}

// Al reunir los datos de varios formularios, un código no es una columna: repite las demás.
func TestReunirSinLosCodigos(t *testing.T) {
	r := hojaDe(t, map[string]string{"op": "reunir"}, []FicheroSuelto{{"a.pdf", formularioConCodigos(t).buf}}, "")
	if got := celdas(t, r.Data, ',')[0]; !slices.Equal(got, []string{"File", "nombre", "notas", "acepto", "nif"}) {
		t.Errorf("columnas = %q", got)
	}
}

// Un nombre de campo no se ejecuta tampoco, y vuelve a ser el suyo; lo que el formulario ya
// decía no se rechaza aunque no sea de sus opciones.
func TestLoQueSeReuneSeReparte(t *testing.T) {
	raro := bytes.Replace(formularioConDefectos(t), []byte("/T (notas) /V (apunte)"), []byte("/T (=nota) /V (apunte)"), 1)
	raro = bytes.Replace(raro, []byte("/V [(Fresa)]"), []byte("/V [(Vieja)]"), 1)
	impreso := []FicheroSuelto{{"a.pdf", raro}}
	hoja := hojaDe(t, map[string]string{"op": "reunir"}, impreso, "").Data
	if got := celdas(t, hoja, ',')[0]; !slices.Contains(got, "'=nota") {
		t.Errorf("columnas = %q", got)
	}
	hoja = bytes.Replace(hoja, []byte("apunte"), []byte("otro"), 1)
	r := hojaDe(t, map[string]string{"op": "repartir"}, impreso, string(hoja))
	_, pdfs := ficherosDelZip(t, r.Data)
	if got := campoDe(t, reabrir(t, pdfs["a 001.pdf"]), "=nota").Valor; got != "otro" || len(r.Report.Rechazados) != 0 {
		t.Errorf("vuelve %q, sin %+v", got, r.Report.Rechazados)
	}
}
