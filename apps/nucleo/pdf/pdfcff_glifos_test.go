package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"testing"
)

// Un CFF suelto que no es CID-keyed, dentro de una CIDFontType0, se lee por
// índice de glifo: el CID 34 es el glifo 34 (el cuadrado), no el código 0x22
// de la codificación estándar (comillas, vacío). Es bug898853.pdf, que pintaba
// los signos ASCII de los CID en vez de «Canadian».
func TestCFFNoCIDEnCompuestaVaPorGlifo(t *testing.T) {
	cff := cffDePrueba()
	if tinta := tintaDeCIDEnCFF(t, cff, "0022"); tinta == 0 {
		t.Error("el CID 34 no pinta el glifo 34")
	}
	if n := tintaDeCIDEnCFF(t, cff, "0041"); n != 0 {
		t.Errorf("el CID 0x41 pinta %d píxeles: se ha leído por la codificación, no por glifo", n)
	}
}

// Y si hay que aplanarlo (aquí por la FontBBox invertida), el aplanado no
// reordena los glifos: el 1 es la «A» del cuadrado y el 2 el espacio, al revés
// que en la codificación estándar, que pondría el espacio delante.
func TestCFFNoCIDAplanadoConservaElOrden(t *testing.T) {
	cuadrado := []byte{239, 239, 21, 248, 136, 6, 248, 136, 7, 252, 136, 6, 14}
	caja := []byte{189, 139, 139, 189, 5} // FontBBox [50 0 0 50]
	cff := cffConCharset([][]byte{{14}, cuadrado, {14}}, []uint16{34, 1}, caja)
	if info, err := leerCFF(cff); err != nil || info.numGlifos != 3 || info.nombres[1] != "A" {
		t.Fatalf("CFF de prueba mal armado: %+v, %v", info, err)
	}
	if prog, err := leerProgramasCFF(cff); err != nil || !necesitaAplanarCFF(cff, mustLeerCFF(t, cff), prog, false) {
		t.Fatalf("el CFF de prueba no obliga a aplanar: %v", err)
	}
	if tintaDeCIDEnCFF(t, cff, "0001") == 0 {
		t.Error("el CID 1 no pinta el glifo 1 tras aplanar")
	}
}

func mustLeerCFF(t *testing.T, cff []byte) *infoCFF {
	t.Helper()
	info, err := leerCFF(cff)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// cffConCharset arma un CFF simple con un charset propio (formato 0: un SID
// por glifo desde el 1) y lo que se le pase delante en el Top DICT.
func cffConCharset(glifos [][]byte, sids []uint16, extraTop []byte) []byte {
	cabecera := []byte{1, 0, 4, 2}
	nombres := indiceDePrueba([]byte("Prueba"))
	sinCadenas, sinSubrs := indiceDePrueba(), indiceDePrueba()
	charset := []byte{0}
	for _, s := range sids {
		charset = binary.BigEndian.AppendUint16(charset, s)
	}
	tamTop := len(indiceDePrueba(make([]byte, len(extraTop)+12)))
	offCharset := len(cabecera) + len(nombres) + tamTop + len(sinCadenas) + len(sinSubrs)
	offCS := offCharset + len(charset)
	top := append([]byte{}, extraTop...)
	top = append(append(top, 29), binary.BigEndian.AppendUint32(nil, uint32(offCharset))...) //nolint:gosec // G115: pequeño
	top = append(top, 15)
	top = append(append(top, 29), binary.BigEndian.AppendUint32(nil, uint32(offCS))...) //nolint:gosec // G115: pequeño
	top = append(top, 17)
	var b bytes.Buffer
	for _, parte := range [][]byte{cabecera, nombres, indiceDePrueba(top), sinCadenas, sinSubrs, charset, indiceDePrueba(glifos...)} {
		b.Write(parte)
	}
	return b.Bytes()
}

func tintaDeCIDEnCFF(t *testing.T, cff []byte, codigo string) int {
	t.Helper()
	f0 := `<< /Type /Font /Subtype /Type0 /BaseFont /ABCDEF+Prueba /Encoding /Identity-H /DescendantFonts [6 0 R] >>`
	dd := `<< /Type /Font /Subtype /CIDFontType0 /BaseFont /ABCDEF+Prueba /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW 700 /FontDescriptor 7 0 R >>`
	desc := `<< /Type /FontDescriptor /FontName /ABCDEF+Prueba /Flags 4 /FontBBox [0 0 700 700] /ItalicAngle 0 /Ascent 700 /Descent 0 /CapHeight 700 /StemV 80 /FontFile3 8 0 R >>`
	flujo := fmt.Sprintf("<< /Subtype /CIDFontType0C /Length %d >>\nstream\n%s\nendstream", len(cff), cff)
	pdf := pdfConContenido(t, `BT /F1 60 Tf 10 20 Td <`+codigo+`> Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, f0, dd, desc, flujo)
	img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: 1})))
	if err != nil {
		t.Fatal(err)
	}
	return pixelesOscuros(img)
}

// En una Type 1 simbólica, un nombre de /Differences que la fuente tiene
// manda sobre su codificación propia: la modifica. bug1157493.pdf (Courier con
// /Flags 5) pintaba las mayúsculas de la codificación estándar.
func TestDiferenciasMandanEnSimbolica(t *testing.T) {
	cuadrado := []byte{239, 239, 21, 248, 136, 6, 248, 136, 7, 252, 136, 6, 14}
	cff := cffConCharset([][]byte{{14}, {14}, cuadrado}, []uint16{34, 35}, nil) // 1 = A (vacío), 2 = B
	for _, caso := range []struct {
		flags int
		que   string
	}{{4, "simbólica"}, {32, "no simbólica"}} {
		fuente := `<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Prueba /FirstChar 65 /LastChar 65 /Widths [700] ` +
			`/Encoding << /Type /Encoding /Differences [65 /B] >> /FontDescriptor 6 0 R >>`
		desc := fmt.Sprintf(`<< /Type /FontDescriptor /FontName /ABCDEF+Prueba /Flags %d /FontBBox [0 0 700 700] /ItalicAngle 0 /Ascent 700 /Descent 0 /CapHeight 700 /StemV 80 /FontFile3 7 0 R >>`, caso.flags)
		flujo := fmt.Sprintf("<< /Subtype /Type1C /Length %d >>\nstream\n%s\nendstream", len(cff), cff)
		pdf := pdfConContenido(t, `BT /F1 60 Tf 10 20 Td (A) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, fuente, desc, flujo)
		img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: 1})))
		if err != nil {
			t.Fatal(err)
		}
		if pixelesOscuros(img) == 0 {
			t.Errorf("%s: el código 65 no pinta la «B» que dice /Differences", caso.que)
		}
	}
}

// Un CFF de más de 8192 glifos con charstrings vacíos (issue5377.pdf: 65 535,
// casi todos vacíos) lo rechaza `sfnt` entero y se pintaba con la de reserva.
// Rellenos con `endchar`, se lee y el CID 1 pinta su cuadrado.
func TestCFFConGlifosVaciosSeLee(t *testing.T) {
	const n = 9000
	cuadrado := []byte{239, 239, 21, 248, 136, 6, 248, 136, 7, 252, 136, 6, 14}
	cs := make([][]byte, n)
	cids := make([]int, n)
	for i := range cids {
		cids[i] = i
	}
	cs[0], cs[1] = []byte{14}, cuadrado
	cff := armarCFFCid("Vacios", cids, cs)
	relleno := rellenarGlifosVaciosCFF(cff)
	glifos, _, err := indiceCFF(relleno, int(dictCFF(mustTopCFF(t, relleno))[17][0]))
	if err != nil || len(glifos) != n || !bytes.Equal(glifos[2], []byte{14}) || !bytes.Equal(glifos[1], cuadrado) {
		t.Fatalf("la CharStrings rellena no es la esperada: %d glifos, %v", len(glifos), err)
	}
	if tintaDeCIDEnCFF(t, cff, "0001") == 0 {
		t.Error("el CID 1 no pinta su glifo: la fuente no se ha leído")
	}
}

func mustTopCFF(t *testing.T, cff []byte) []byte {
	t.Helper()
	_, pos, err := indiceCFF(cff, int(cff[2]))
	if err != nil {
		t.Fatal(err)
	}
	ini, fin, ok := primerElementoIndiceCFF(cff, pos)
	if !ok {
		t.Fatal("sin Top DICT")
	}
	return cff[ini:fin]
}
