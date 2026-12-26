// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// indicesDanados son documentos que se abren sin reparar, con su texto, pero
// cuyo índice solo se recorre tolerándolo.
func indicesDanados(t *testing.T) map[string][]byte {
	t.Helper()
	sano := docDosHojas(t, "Uno", "Dos")
	comprimido := comprimidoDe(t, sano)
	cambiar := func(pdf []byte, viejo, nuevo string) []byte {
		t.Helper()
		if n := bytes.Count(pdf, []byte(viejo)); n != 1 {
			t.Fatalf("%q aparece %d veces", viejo, n)
		}
		return bytes.Replace(pdf, []byte(viejo), []byte(nuevo), 1)
	}
	// El /Length del flujo de objetos, a la mitad y con la misma anchura.
	m := regexp.MustCompile(`/Length (\d+)( /N \d+ /Type /ObjStm)`).FindSubmatchIndex(comprimido)
	if m == nil {
		t.Fatal("la copia comprimida no lleva flujo de objetos")
	}
	largo, _ := strconv.Atoi(string(comprimido[m[2]:m[3]]))
	conLargo := func(n int) []byte {
		t.Helper()
		txt := strconv.Itoa(n)
		if len(txt) > m[3]-m[2] {
			t.Fatalf("/Length %d no cabe donde %d", n, largo)
		}
		b := bytes.Clone(comprimido)
		copy(b[m[2]:m[3]], txt+strings.Repeat(" ", m[3]-m[2]-len(txt)))
		return b
	}
	// El flujo de referencias, comprimido con zlib y con la suma Adler-32 (los
	// cuatro últimos bytes) estropeada. Va el último, así que nada se mueve.
	i := bytes.Index(comprimido, []byte("/Type /XRef"))
	if i < 0 {
		t.Fatal("la copia comprimida no lleva flujo de referencias")
	}
	ini := bytes.LastIndex(comprimido[:i], []byte("<<"))
	datosIni := i + bytes.Index(comprimido[i:], []byte(">>\nstream\n")) + len(">>\nstream\n")
	datosFin := datosIni + bytes.Index(comprimido[datosIni:], []byte("\nendstream"))
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	_, _ = w.Write(comprimido[datosIni:datosFin])
	_ = w.Close()
	datos := z.Bytes()
	datos[len(datos)-1] ^= 0xFF
	dict := regexp.MustCompile(`/Length \d+`).ReplaceAllString(string(comprimido[ini:datosIni]), "/Length "+strconv.Itoa(len(datos)))
	dict = "<< /Filter /FlateDecode" + dict[len("<<"):]
	suma := append(append(append(bytes.Clone(comprimido[:ini]), dict...), datos...), comprimido[datosFin:]...)
	return map[string][]byte{
		"tráiler sin cerrar":     cambiar(sano, "/Root 1 0 R >>\nstartxref", "/Root 1 0 R   \nstartxref"),
		"tráiler sin /Size":      cambiar(sano, "<< /Size 8 /Root", "<<         /Root"),
		"flujo de objetos corto": conLargo(largo / 2),
		// Más largo, zlib lo descomprime igual (lo que sobra detrás lo ignora),
		// pero no acaba en «endstream».
		"flujo de objetos largo": conLargo(largo + 5),
		// Un byte suelto en el catálogo: el lector lo salta.
		"catálogo con un byte suelto":    cambiar(sano, "/Type /Catalog /Pages", "/Type /Catalog}/Pages"),
		"flujo de referencias sin /Size": cambiar(comprimido, "/Size 10 /Type /XRef", "         /Type /XRef"),
		"flujo de referencias sin suma":  suma,
	}
}

func comprimidoDe(t *testing.T, pdf []byte) []byte {
	t.Helper()
	d, err := LeerPDF(pdf)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := ComprimirPDF(d, CompresionSinPerdida)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Lo que el lector tolera en el índice, un validador estricto no lo recorre.
// Cada caso se abre sin reparar y con su texto: la diferencia solo la ve
// estructuraSana.
func TestEstructuraSana(t *testing.T) {
	sano := docDosHojas(t, "Uno", "Dos")
	casos := map[string]struct {
		pdf  []byte
		sana bool
	}{
		"sano":       {sano, true},
		"comprimido": {comprimidoDe(t, sano), true},
	}
	for nombre, pdf := range indicesDanados(t) {
		casos[nombre] = struct {
			pdf  []byte
			sana bool
		}{pdf, false}
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			d, err := LeerPDF(c.pdf)
			if err != nil {
				t.Fatal(err)
			}
			if d.EstabaDanado() {
				t.Fatal("hubo que repararlo: el caso no prueba lo que dice")
			}
			if got := textoDeTodo(t, d); got != "Uno\nDos" {
				t.Errorf("texto %q", got)
			}
			if got := d.estructuraSana(); got != c.sana {
				t.Errorf("estructuraSana = %v; quería %v", got, c.sana)
			}
		})
	}
}

// Firmar anexando a un índice dañado deja una firma a la que un validador
// estricto no llega: pyHanko no validaba ninguna así. Sin firmas que conservar,
// se firma reescribiendo, como un fichero reparado, y la copia está sana.
func TestFirmarConElIndiceDanadoReescribe(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	opts := OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"}
	for nombre, pdf := range indicesDanados(t) {
		t.Run(nombre, func(t *testing.T) {
			d, err := LeerPDF(pdf)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := FirmarIncrementalPDF(d, opts); !errors.Is(err, ErrNoIncremental) {
				t.Fatalf("anexar: %v; quería ErrNoIncremental", err)
			}
			firmado, err := FirmarConCertificadoPDF(d, opts)
			if err != nil {
				t.Fatal(err)
			}
			d2, err := LeerPDF(firmado)
			if err != nil {
				t.Fatal(err)
			}
			if !d2.estructuraSana() {
				t.Error("la copia firmada no está sana")
			}
			if got := textoDeTodo(t, d2); got != "Uno\nDos" {
				t.Errorf("texto %q", got)
			}
			if err := validarFirma(firmado); err != nil {
				t.Errorf("la firma no valida: %v", err)
			}
		})
	}
}

// Con firmas que conservar no hay copia posible: se anexa aunque el índice esté
// dañado, como antes.
func TestFirmarUnFirmadoConElIndiceDanadoAnexa(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	opts := OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"}
	d, err := LeerPDF(docDosHojas(t, "Uno", "Dos"))
	if err != nil {
		t.Fatal(err)
	}
	firmado, err := FirmarIncrementalPDF(d, opts)
	if err != nil {
		t.Fatal(err)
	}
	danado := bytes.Replace(firmado, []byte("<< /Size 8 /Root"), []byte("<<         /Root"), 1)
	if bytes.Equal(danado, firmado) {
		t.Fatal("no se encontró el tráiler de la primera revisión")
	}
	d2, err := LeerPDF(danado)
	if err != nil {
		t.Fatal(err)
	}
	if d2.estructuraSana() {
		t.Fatal("el caso no prueba lo que dice: el índice está sano")
	}
	otra, err := FirmarIncrementalPDF(d2, opts)
	if err != nil {
		t.Fatalf("anexar: %v", err)
	}
	if !bytes.HasPrefix(otra, danado) {
		t.Error("se reescribió un documento firmado")
	}
}

// Guardar un cambio pequeño (el título) en un índice dañado: lo mismo que al
// firmar, el anexo va a una copia sana y el /Info conserva lo que tenía.
func TestGuardarConElIndiceDanadoReescribe(t *testing.T) {
	for nombre, pdf := range indicesDanados(t) {
		t.Run(nombre, func(t *testing.T) {
			d, err := LeerPDF(pdf)
			if err != nil {
				t.Fatal(err)
			}
			salida, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: new("Probado")})
			if err != nil {
				t.Fatal(err)
			}
			if bytes.HasPrefix(salida, pdf) {
				t.Error("se anexó al índice dañado")
			}
			d2, err := LeerPDF(salida)
			if err != nil {
				t.Fatal(err)
			}
			if !d2.estructuraSana() {
				t.Error("la copia no está sana")
			}
			if h := d2.Huella(); h.Titulo != "Probado" {
				t.Errorf("título %q", h.Titulo)
			}
			if got := textoDeTodo(t, d2); got != "Uno\nDos" {
				t.Errorf("texto %q", got)
			}
		})
	}
}

// Si al reescribir se perdiera un objeto que aquí no se lee, se anexa: los
// bytes originales siguen ahí para quien sí lo lea.
func TestFirmarConUnObjetoIlegibleAnexa(t *testing.T) {
	t.Parallel()
	contenido := "BT /F1 12 Tf 10 10 Td (Uno) Tj ET"
	casos := map[string][]byte{
		// La fuente: se llega por /Kids y /Resources.
		"fuente": bytes.Replace(docDosHojas(t, "Uno", "Dos"), []byte("<< /Size 8 /Root"), []byte("<<         /Root"), 1),
		// Solo se llega desde el diccionario de un flujo.
		"desde un flujo": pdfMinimo(t, "<< /Root 1 0 R >>", []string{
			"<< /Type /Catalog /Pages 2 0 R >>",
			"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
			"<< /Length " + strconv.Itoa(len(contenido)) + " /Metadata 6 0 R >>\nstream\n" + contenido + "\nendstream",
			"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
			"<< /Type /Metadata >>",
		}),
	}
	ilegible := map[string]string{"fuente": "7 0 obj", "desde un flujo": "6 0 obj"}
	certPEM, clavePEM := identidadDePrueba(t)
	for nombre, pdf := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			pdf = bytes.Replace(pdf, []byte(ilegible[nombre]), []byte(ilegible[nombre][:4]+"xbj"), 1)
			d, err := LeerPDF(pdf)
			if err != nil {
				t.Fatal(err)
			}
			if d.EstabaDanado() || d.estructuraSana() {
				t.Fatal("el documento debía abrirse sin reparar y con el índice dañado")
			}
			// Dos vueltas: la segunda encuentra el null que dejó la primera.
			for vuelta := range 2 {
				if d.todoSeLee() || d.indiceQueReescribir() {
					t.Fatalf("vuelta %d: el objeto no se lee y aun así se reescribiría", vuelta+1)
				}
			}
			firmado, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
			if err != nil {
				t.Fatalf("firmar: %v", err)
			}
			if !bytes.HasPrefix(firmado, pdf) {
				t.Error("la firma no se anexó al original")
			}
		})
	}
}
