// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
)

func comprimirBrotli(t *testing.T, datos []byte, nivel int) []byte {
	t.Helper()
	var b bytes.Buffer
	w := brotli.NewWriterLevel(&b, nivel)
	if _, err := w.Write(datos); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Una página con el contenido en /BrotliDecode (issue22487 de pdf.js) salía en blanco:
// el filtro no se conocía. Ahora se lee su texto, y un flujo de PNG con predictor, como
// los de FlateDecode.
func TestBrotliDecode(t *testing.T) {
	contenido := comprimirBrotli(t, []byte("BT /F1 12 Tf 10 50 Td (Hola Brotli) Tj ET"), brotli.DefaultCompression)
	// Dos filas de cuatro columnas con el predictor PNG «Up» (2): la segunda suma la primera.
	filas := comprimirBrotli(t, []byte{2, 1, 2, 3, 4, 2, 1, 1, 1, 1}, brotli.DefaultCompression)
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Filter /BrotliDecode /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
		fmt.Sprintf("<< /Filter /BrotliDecode /DecodeParms << /Predictor 12 /Columns 4 >> /Length %d >>\nstream\n%s\nendstream", len(filas), filas),
	}
	d, err := LeerPDF(pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	frags, err := d.TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	var texto strings.Builder
	for _, f := range frags {
		texto.WriteString(f.Texto)
	}
	if !strings.Contains(texto.String(), "Hola Brotli") {
		t.Errorf("el texto de la página no sale: %q", texto.String())
	}
	st, _ := d.resolver(pdfRef{Num: 6}).(*pdfStream)
	if st == nil {
		t.Fatal("no se lee el flujo con predictor")
	}
	got, err := d.datosDeFlujo(st)
	if err != nil || !bytes.Equal(got, []byte{1, 2, 3, 4, 2, 3, 4, 5}) {
		t.Errorf("con predictor: %v, %v", got, err)
	}
}

// bitsLSB escribe bits como los lee Brotli: del menos significativo al más.
type bitsLSB struct {
	out []byte
	n   int
}

func (b *bitsLSB) poner(valor uint32, bits int) {
	for i := 0; i < bits; i++ {
		if b.n%8 == 0 {
			b.out = append(b.out, 0)
		}
		b.out[len(b.out)-1] |= byte(valor>>i&1) << (b.n % 8)
		b.n++
	}
}

func (b *bitsLSB) alinear() { b.n = (b.n + 7) / 8 * 8 }

// brotliVentanaGrande arma a mano un flujo con la cabecera de ventana grande (RFC 9841)
// y los datos en un metabloque sin comprimir: el codificador de la biblioteca no la emite.
func brotliVentanaGrande(datos []byte, wbits uint32) []byte {
	var b bitsLSB
	b.poner(1, 1) // WBITS: no es 16…
	b.poner(0, 3) // …ni 17-24…
	b.poner(1, 3) // …es la marca de ventana grande
	b.poner(0, 1)
	b.poner(wbits, 6)
	b.poner(0, 1)                     // ISLAST
	b.poner(0, 2)                     // MNIBBLES = 4
	b.poner(uint32(len(datos)-1), 16) // MLEN-1
	b.poner(1, 1)                     // ISUNCOMPRESSED
	b.alinear()
	b.out = append(b.out, datos...)
	b.n += 8 * len(datos)
	b.poner(1, 1) // ISLAST
	b.poner(1, 1) // ISLASTEMPTY
	return b.out
}

// La extensión de la PDF Association admite la ventana grande de Brotli, y su fichero de
// prueba la usa: sin ella, «brotli: WINDOW_BITS» y la página en blanco.
func TestBrotliDecodeVentanaGrande(t *testing.T) {
	quiero := []byte("BT /F1 12 Tf 10 50 Td (Ventana grande) Tj ET")
	got, err := descomprimirBrotli(brotliVentanaGrande(quiero, 25))
	if err != nil || !bytes.Equal(got, quiero) {
		t.Fatalf("ventana grande: %q, %v", got, err)
	}
	// Fuera de 10..30 la cabecera no vale, se use o no la ventana grande.
	if _, err := descomprimirBrotli(brotliVentanaGrande(quiero, 31)); err == nil {
		t.Error("una ventana de 2^31 se aceptó")
	}
}

// Una bomba de Brotli se rechaza con el mismo tope que una de FlateDecode, y lo que no
// es Brotli falla con su nombre en vez de devolver basura.
func TestBrotliDecodeSeNiegaAHincharseSinFin(t *testing.T) {
	if testing.Short() {
		t.Skip("comprime más de 128 MiB")
	}
	var b bytes.Buffer
	w := brotli.NewWriterLevel(&b, brotli.BestSpeed)
	bloque := make([]byte, 1<<20)
	for i := 0; i < maxFlujoInflado>>20+8; i++ {
		_, _ = w.Write(bloque)
	}
	_ = w.Close()
	if out, err := descomprimirBrotli(b.Bytes()); !errors.Is(err, errFlujoDemasiadoGrande) || out != nil {
		t.Fatalf("debería negarse con errFlujoDemasiadoGrande: len=%d err=%v", len(out), err)
	}
	if _, err := descomprimirBrotli([]byte("esto no es brotli")); err == nil || !strings.Contains(err.Error(), "BrotliDecode") {
		t.Errorf("basura: %v", err)
	}
}
