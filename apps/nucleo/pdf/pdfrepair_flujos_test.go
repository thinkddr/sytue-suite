// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Reparaciones medidas frente a PDFium con PDF dañados a propósito: 64
// documentos válidos por 33 daños, y cada uno abierto por los dos (ver
// docs/architecture.md, «Reparar como PDFium»). Cada caso de aquí es uno en el
// que PDFium enseñaba el documento y nosotros no, o enseñábamos otra cosa.
package pdf

import (
	"bytes"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// docDosHojas: catálogo 1, árbol 2, páginas 3 y 4, contenidos 5 y 6 y fuente 7.
func docDosHojas(t *testing.T, uno, dos string) []byte {
	t.Helper()
	contenido := func(texto string) string {
		c := `BT /F1 12 Tf 10 10 Td (` + texto + `) Tj ET`
		return `<< /Length ` + strconv.Itoa(len(c)) + " >>\nstream\n" + c + "\nendstream"
	}
	pagina := func(c int) string {
		return `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /Font << /F1 7 0 R >> >> /Contents ` +
			strconv.Itoa(c) + ` 0 R >>`
	}
	return pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		pagina(5), pagina(6),
		contenido(uno), contenido(dos),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	})
}

// flujoDeTexto es un contenido que escribe texto, alargado con espacios hasta
// ocupar al menos largo bytes.
func flujoDeTexto(texto string, largo int) string {
	c := `BT /F1 12 Tf 10 10 Td (` + texto + `) Tj ET`
	c += strings.Repeat(" ", max(0, largo-len(c)))
	return `<< /Length ` + strconv.Itoa(len(c)) + " >>\nstream\n" + c + "\nendstream"
}

// textoDeTodo junta el texto de todas las páginas, una por línea.
func textoDeTodo(t *testing.T, d *PDFDoc) string {
	t.Helper()
	hojas := make([]string, 0, d.NumPaginas())
	for i := range d.NumPaginas() {
		texto, err := d.TextoPlano(i)
		if err != nil {
			t.Fatalf("página %d: %v", i+1, err)
		}
		hojas = append(hojas, strings.TrimSpace(texto))
	}
	return strings.Join(hojas, "\n")
}

var numeroDeStartxref = regexp.MustCompile(`startxref\s+(\d+)`)

// startxrefACero deja el último startxref apuntando a 0, con la misma anchura.
func startxrefACero(t *testing.T, pdf []byte) []byte {
	t.Helper()
	todos := numeroDeStartxref.FindAllSubmatchIndex(pdf, -1)
	if len(todos) == 0 {
		t.Fatal("no hay startxref")
	}
	m := todos[len(todos)-1]
	roto := bytes.Clone(pdf)
	copy(roto[m[2]:m[3]], strings.Repeat("0", m[3]-m[2]))
	return roto
}

// cortarDesde quita el fichero desde la última aparición de que.
func cortarDesde(t *testing.T, pdf []byte, que string) []byte {
	t.Helper()
	i := bytes.LastIndex(pdf, []byte(que))
	if i < 0 {
		t.Fatalf("no hay %q", que)
	}
	return bytes.Clone(pdf[:i])
}

// flujoXrefIlegible pisa con basura el principio de los datos del último flujo
// /XRef, sin cambiar su longitud.
func flujoXrefIlegible(t *testing.T, pdf []byte) []byte {
	t.Helper()
	i := bytes.LastIndex(pdf, []byte("/XRef"))
	j := bytes.Index(pdf[max(i, 0):], []byte("stream"))
	if i < 0 || j < 0 {
		t.Fatal("no hay flujo /XRef")
	}
	roto := bytes.Clone(pdf)
	copy(roto[i+j+len("stream\n"):], "basura!!")
	return roto
}

var entradaEnUso = regexp.MustCompile(`(\d{10}) \d{5} n`)

// offsetsACero pone a cero todas las entradas en uso de la tabla clásica.
func offsetsACero(t *testing.T, pdf []byte) []byte {
	t.Helper()
	roto := bytes.Clone(pdf)
	ms := entradaEnUso.FindAllSubmatchIndex(roto, -1)
	if len(ms) == 0 {
		t.Fatal("no hay tabla clásica")
	}
	for _, m := range ms {
		copy(roto[m[2]:m[3]], "0000000000")
	}
	return roto
}

// Un documento comprimido guarda el catálogo, el árbol y las páginas dentro de
// flujos de objetos: sin índice, no hay ni un diccionario suelto que barrer.
// PDFium lo abre entero: abre los flujos de objetos al reconstruir y toma el
// tráiler del diccionario del flujo /XRef. Nosotros decíamos que no había
// catálogo.
func TestRepararComprimido(t *testing.T) {
	comprimido := mustComprimir(t, docParaCompactar(t, ""))
	for _, c := range []struct {
		dano string
		pdf  []byte
	}{
		{"startxref a cero", startxrefACero(t, comprimido)},
		{"sin el final", cortarDesde(t, comprimido, "startxref")},
		{"flujo /XRef ilegible", flujoXrefIlegible(t, comprimido)},
	} {
		t.Run(c.dano, func(t *testing.T) {
			d, err := LeerPDF(c.pdf)
			if err != nil {
				t.Fatal(err)
			}
			if !d.EstabaDanado() {
				t.Error("no avisa de que se reparó")
			}
			if got := textoDeTodo(t, d); got != "Uno\nDos" {
				t.Errorf("texto %q; quería las dos hojas", got)
			}
		})
	}
}

// Una revisión incremental redefine el catálogo con una tabla clásica, y el
// flujo /XRef de debajo dice /Index [0 1]: el catálogo resuelve, pero el árbol de
// páginas vive en un flujo de objetos al que ya no llega ninguna entrada. No hay
// ni una página en claro que barrer. PDFium reconstruye y vuelve a probar, y
// enseña las dos hojas; nosotros decíamos que el catálogo no tenía /Pages.
func TestRepararArbolEnUnFlujoPerdido(t *testing.T) {
	comprimido := mustComprimir(t, docParaCompactar(t, ""))
	d := reabrir(t, comprimido)
	raiz, _ := d.trailer["Root"].(pdfRef)
	arbol, ok := d.resolver(raiz).(pdfDict)["Pages"].(pdfRef)
	if !ok {
		t.Fatal("el catálogo no apunta a su árbol")
	}
	pdf := anexarObjetos(t, comprimido, map[int]string{raiz.Num: `<< /Type /Catalog /Pages ` + strconv.Itoa(arbol.Num) + ` 0 R >>`})
	m := regexp.MustCompile(`/Index \[0 \d+\]`).FindIndex(pdf)
	if m == nil {
		t.Fatal("el flujo /XRef no trae /Index")
	}
	roto := bytes.Clone(pdf)
	copy(roto[m[0]:m[1]], "/Index [0 1]"+strings.Repeat(" ", m[1]-m[0]-len("/Index [0 1]")))
	r, err := LeerPDF(roto)
	if err != nil {
		t.Fatal(err)
	}
	if got := textoDeTodo(t, r); got != "Uno\nDos" {
		t.Errorf("texto %q; quería las dos hojas", got)
	}
	if !r.EstabaDanado() {
		t.Error("no avisa de que se reparó")
	}
}

// Cifrado con certificado y sin índice: el /Encrypt y el /ID solo están en el
// tráiler, y el tráiler hay que sacarlo de donde esté (la palabra «trailer» o
// el diccionario del flujo /XRef) para poder descifrar.
func TestRepararCifradoConCertificado(t *testing.T) {
	for _, c := range casosPubSec {
		t.Run(c.pdf, func(t *testing.T) {
			roto := startxrefACero(t, leerPubSec(t, c.pdf))
			d, err := LeerPDFConClave(roto, fichaDe(t, roto, c.p12, c.clave))
			if err != nil {
				t.Fatal(err)
			}
			if got := textoDeTodo(t, d); got != c.texto {
				t.Errorf("texto %q, quería %q", got, c.texto)
			}
		})
	}
}

// Con la tabla a ceros, cada objeto «está» en el byte 0, y lo primero que hay
// después de la cabecera es el objeto 1: el /Encrypt resolvía al catálogo y
// descifrar fallaba. Un objeto con otro número no es el que se pidió, y un
// /Encrypt que no resuelve es una tabla que no vale: se reconstruye. PDFium lo
// abre con la contraseña buena y no con otra.
func TestRepararProtegidoConLaTablaACero(t *testing.T) {
	protegido, err := ProtegerPDF(reabrir(t, docDosHojas(t, "Uno", "Dos")),
		OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	roto := offsetsACero(t, protegido)
	d, err := LeerPDFConClave(roto, "x")
	if err != nil {
		t.Fatal(err)
	}
	if got := textoDeTodo(t, d); got != "Uno\nDos" {
		t.Errorf("texto %q; quería las dos hojas", got)
	}
	if _, err := LeerPDFConClave(roto, "y"); !errors.Is(err, ErrPDFClaveIncorrecta) {
		t.Errorf("con otra contraseña: %v", err)
	}
}

// La misma tabla a ceros sin cifrar: cada página «era» el catálogo.
func TestRepararTablaACero(t *testing.T) {
	d, err := LeerPDF(offsetsACero(t, docDosHojas(t, "Uno", "Dos")))
	if err != nil {
		t.Fatal(err)
	}
	if got := textoDeTodo(t, d); got != "Uno\nDos" {
		t.Errorf("texto %q; quería las dos hojas", got)
	}
}

// Basura detrás del %%EOF (el relleno de una descarga, un adjunto mal cortado):
// la tabla sigue valiendo y no hay nada que reparar, esté el startxref cerca
// del final o lejos.
func TestBasuraDetrasDelFinal(t *testing.T) {
	for _, n := range []int{3000, 20000} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			pdf := append(docDosHojas(t, "Uno", "Dos"), bytes.Repeat([]byte("\x00relleno\r\n"), n/10)...)
			d, err := LeerPDF(pdf)
			if err != nil {
				t.Fatal(err)
			}
			if d.EstabaDanado() {
				t.Error("se reconstruyó un índice que estaba bien")
			}
			if got := textoDeTodo(t, d); got != "Uno\nDos" {
				t.Errorf("texto %q", got)
			}
		})
	}
}

// Lo que se abre se tiene que poder guardar. Con 3000 bytes de basura detrás
// del %%EOF el lector encontraba el startxref (ventana de 4104 bytes, la de
// PDFium) y el escritor no (buscaba en 2048), así que el documento se abría sin
// reparar y cambiarle el título fallaba con «no hay startxref al final». Medido
// con 1780 PDF dañados: los 64 de basura al final, y 7 cortados, no se podían
// guardar. El anexo va detrás de la basura, sin tocar un byte de lo que había.
func TestGuardarConBasuraDetrasDelFinal(t *testing.T) {
	original := append(docDosHojas(t, "Uno", "Dos"), bytes.Repeat([]byte("\x00relleno\r\n"), 300)...)
	d, err := LeerPDF(original)
	if err != nil {
		t.Fatal(err)
	}
	salida, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: new("Probado")})
	if err != nil {
		t.Fatalf("no se puede guardar lo que se abrió: %v", err)
	}
	if !bytes.HasPrefix(salida, original) {
		t.Error("el anexo cambió bytes del original")
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	if d2.EstabaDanado() {
		t.Error("la salida hubo que repararla")
	}
	if h := d2.Huella(); h.Titulo != "Probado" {
		t.Errorf("título %q", h.Titulo)
	}
	if got := textoDeTodo(t, d2); got != "Uno\nDos" {
		t.Errorf("texto %q", got)
	}
}

// Una revisión incremental a la que le falta el startxref. PDFium busca la
// palabra en los últimos 4104 bytes: si la de la revisión anterior está ahí,
// sigue esa cadena y la revisión nueva no cuenta (noStartxref.pdf, de iText); si
// está más lejos, reconstruye y lo último que hay en el fichero gana. Las dos
// cosas, medidas con espacios detrás del %%EOF.
func TestRevisionSinStartxref(t *testing.T) {
	for _, c := range []struct {
		que    string
		largo  int
		quiere string
	}{
		{"cerca: se queda la anterior", 2500, "Uno\nDos"},
		{"lejos: gana la nueva", 6000, "Uno\nTres"},
	} {
		t.Run(c.que, func(t *testing.T) {
			pdf := anexarObjetos(t, docDosHojas(t, "Uno", "Dos"), map[int]string{6: flujoDeTexto("Tres", c.largo)})
			roto := cortarDesde(t, pdf, "startxref")
			d, err := LeerPDF(roto)
			if err != nil {
				t.Fatal(err)
			}
			if got := textoDeTodo(t, d); got != c.quiere {
				t.Errorf("texto %q; quería %q", got, c.quiere)
			}
			if nueva := c.quiere != "Uno\nDos"; d.EstabaDanado() != nueva {
				t.Errorf("EstabaDanado = %v", d.EstabaDanado())
			}
		})
	}
}

// Dos entradas cruzadas en la tabla: el objeto 5 apunta al 6 y el 6 al 5. Cada
// hoja pintaba el texto de la otra. Un objeto con otro número no es el que se
// pidió, y PDFium deja las dos en blanco: lo que no se puede dar por bueno no se
// enseña en el sitio equivocado.
func TestEntradasCruzadas(t *testing.T) {
	pdf := docDosHojas(t, "Uno", "Dos")
	ms := entradaEnUso.FindAllSubmatchIndex(pdf, -1)
	if len(ms) != 7 {
		t.Fatalf("%d entradas", len(ms))
	}
	roto := bytes.Clone(pdf)
	cinco, seis := ms[4], ms[5]
	copy(roto[cinco[2]:cinco[3]], pdf[seis[2]:seis[3]])
	copy(roto[seis[2]:seis[3]], pdf[cinco[2]:cinco[3]])
	d, err := LeerPDF(roto)
	if err != nil {
		t.Fatal(err)
	}
	if got := textoDeTodo(t, d); got != "\n" {
		t.Errorf("texto %q; quería las dos hojas en blanco", got)
	}
}

// Un objeto pegado detrás de un documento firmado, sin tabla ni startxref. Cerca
// del final, PDFium no lo ve y nosotros tampoco; lejos, los dos lo pintan. Pero
// un lector que repare el fichero lo vería siempre, así que la firma lo cuenta
// como cambio en los tres casos. Con un %%EOF detrás, el objeto se colaba: el
// %%EOF era lo que se miraba para saber si lo de detrás era una revisión.
func TestObjetoDetrasDeLaFirmaSinTabla(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(reabrir(t, docDosHojas(t, "Uno", "Dos")),
		OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		que   string
		largo int
		eof   string
		ve    string
	}{
		{"cerca, con %%EOF", 0, "%%EOF\n", "Uno\nDos"},
		{"cerca, sin %%EOF", 0, "", "Uno\nDos"},
		{"a media ventana", 2500, "%%EOF\n", "Uno\nDos"},
		{"lejos", 6000, "%%EOF\n", "Uno\nMalo"},
	} {
		t.Run(c.que, func(t *testing.T) {
			atacado := append(bytes.Clone(firmado), "\n6 0 obj\n"+flujoDeTexto("Malo", c.largo)+"\nendobj\n"+c.eof...)
			d := reabrir(t, atacado)
			if got := textoDeTodo(t, d); got != c.ve {
				t.Errorf("se ve %q; quería %q", got, c.ve)
			}
			fs := d.VerificarFirmas(OpcionesVerificacion{})
			if len(fs) != 1 {
				t.Fatalf("%d firmas", len(fs))
			}
			if fs[0].Cambios.Alcance != AlcanceOtros {
				t.Errorf("alcance %q, veredicto %q; el objeto pegado no cuenta como cambio", fs[0].Cambios.Alcance, fs[0].Veredicto)
			}
		})
	}
}

// Basura delante de «%PDF-», dentro del primer kilobyte: el lector la salta y la
// firma cuadra con lo que queda, pero /ByteRange cuenta desde el principio del
// fichero y esos bytes no los firmó nadie. pyHanko no lo abre; nosotros
// decíamos que la firma cubría el fichero entero y que no había cambios.
func TestBasuraDelanteDeUnaFirma(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(reabrir(t, docDosHojas(t, "Uno", "Dos")),
		OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	delante := append(bytes.Repeat([]byte("\x00GARBAGE"), 60), '\n')
	d := reabrir(t, append(delante, firmado...))
	if got := textoDeTodo(t, d); got != "Uno\nDos" {
		t.Errorf("se ve %q", got)
	}
	fs := d.VerificarFirmas(OpcionesVerificacion{})
	if len(fs) != 1 {
		t.Fatalf("%d firmas", len(fs))
	}
	if !fs[0].Integra {
		t.Error("lo firmado sigue intacto")
	}
	if fs[0].CubreTodo || fs[0].Cambios.Alcance != AlcanceOtros {
		t.Errorf("cubre todo %v, alcance %q: la basura de delante no cuenta", fs[0].CubreTodo, fs[0].Cambios.Alcance)
	}
	if fs[0].Cambios.BytesTotales != len(delante)+len(firmado) {
		t.Errorf("%d bytes totales; el fichero tiene %d", fs[0].Cambios.BytesTotales, len(delante)+len(firmado))
	}
}
