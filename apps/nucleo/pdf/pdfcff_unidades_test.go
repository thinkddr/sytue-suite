package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"
)

// Un OpenType de 2048 unidades por em cuyo CFF dice FontMatrix 1/2048 está
// bien: sus contornos ya van en las unidades de `head`. Al sanearlo se
// llevaban a 1/1000 sin tocar `head`, y la letra salía a la mitad
// (issue5084.pdf).
func TestOpenTypeCFFDe2048ConservaElTamano(t *testing.T) {
	// 0 0 rmoveto 1200 hlineto 1200 vlineto -1200 hlineto endchar: 1200/2048 de em.
	cuadrado := slices.Concat([]byte{139, 139, 21},
		numeroT2(nil, 1200), []byte{6}, numeroT2(nil, 1200), []byte{7}, numeroT2(nil, -1200), []byte{6, 14})
	esc := []byte{30, 0x0a, 0x00, 0x04, 0x88, 0x28, 0x12, 0x5f} // 0.00048828125
	matriz := append(append(append(append([]byte{}, esc...), 139, 139), esc...), 139, 139, 12, 7)
	cff := cffConCharset([][]byte{{14}, cuadrado}, []uint16{34}, matriz) // el glifo 1 es la «A»
	otf, ok := (&fuentePDF{}).envolverCFF(cff)
	if !ok {
		t.Fatal("envolverCFF")
	}
	fuente := `<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Prueba /FirstChar 65 /LastChar 65 /Widths [700] /FontDescriptor 6 0 R >>`
	desc := `<< /Type /FontDescriptor /FontName /ABCDEF+Prueba /Flags 32 /FontBBox [0 0 700 700] /ItalicAngle 0 /Ascent 700 /Descent 0 /CapHeight 700 /StemV 80 /FontFile3 7 0 R >>`
	flujo := fmt.Sprintf("<< /Subtype /OpenType /Length %d >>\nstream\n%s\nendstream", len(otf), otf)
	pdf := pdfConContenido(t, `BT /F1 100 Tf 10 10 Td (A) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, fuente, desc, flujo)
	img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: 1})))
	if err != nil {
		t.Fatal(err)
	}
	// 1200/2048 de 100 pt son 58,6 px; a la mitad serían 28,6.
	if alto := altoDeLaTinta(img); alto < 55 || alto > 62 {
		t.Errorf("el cuadrado mide %d px de alto; se esperaban unos 59", alto)
	}
}

func altoDeLaTinta(img image.Image) int {
	b := img.Bounds()
	arriba, abajo := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
				if arriba < 0 {
					arriba = y
				}
				abajo = y
				break
			}
		}
	}
	if arriba < 0 {
		return 0
	}
	return abajo - arriba + 1
}

// Un OpenType con CFF cuya `maxp` no es la de seis bytes de las CFF, o dice
// menos glifos de los que trae el CFF, se rechazaba en `sfnt` y la fuente se
// cambiaba por la de reserva, estirada a sus anchos: la «GE Inspira Sans» de
// issue8480.pdf lleva una de 32 bytes con 121 glifos para un CFF de 405. Ahora
// se reescribe la `maxp` y se pinta con su propio contorno, como en PDFium.
func TestOpenTypeCFFConMaxpDeTrueType(t *testing.T) {
	otf, ok := (&fuentePDF{}).envolverCFF(cffDePrueba())
	if !ok {
		t.Fatal("envolverCFF")
	}
	mala := make([]byte, 32)
	binary.BigEndian.PutUint32(mala, 0x00005000)
	binary.BigEndian.PutUint16(mala[4:], 3)
	otf, ok = reemplazarTablaSfnt(otf, "maxp", mala)
	if !ok {
		t.Fatal("reemplazarTablaSfnt")
	}
	limpia, ok := normalizarSfnt(otf, "Prueba")
	if !ok {
		t.Fatal("normalizarSfnt")
	}
	if got := datosTablaSfnt(limpia, "maxp"); !bytes.Equal(got, []byte{0, 0, 0x50, 0, 0, 35}) {
		t.Errorf("maxp % x, se esperaba la 0.5 con los 35 glifos del CFF", got)
	}
	if _, ok := maxpDeCFF(datosTablaSfnt(limpia, "maxp"), datosTablaSfnt(limpia, "CFF ")); ok {
		t.Error("una maxp ya buena se vuelve a escribir")
	}

	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Prueba /FirstChar 65 /LastChar 65 /Widths [700] ` +
		`/Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`
	desc := `<< /Type /FontDescriptor /FontName /ABCDEF+Prueba /Flags 32 /FontBBox [0 0 700 700] /ItalicAngle 0 ` +
		`/Ascent 700 /Descent 0 /CapHeight 700 /StemV 80 /FontFile2 7 0 R >>`
	flujo := fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(otf), otf)
	pdf := pdfConContenido(t, `BT /F1 100 Tf 10 20 Td (A) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, fuente, desc, flujo)
	img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: 1})))
	if err != nil {
		t.Fatal(err)
	}
	// La esquina de arriba a la izquierda del cuadrado: una «A» de reserva no
	// tiene tinta ahí.
	if c := color.GrayModel.Convert(img.At(22, 100-78)).(color.Gray); c.Y > 80 {
		t.Errorf("la esquina del cuadrado no está pintada (gris %d): se usó la letra de reserva", c.Y)
	}
}
