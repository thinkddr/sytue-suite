// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/tiff"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// deTresTamanos es un documento con una hoja de 200×100 puntos con la izquierda en rojo, otra de
// 100×50 en azul y otra de 50×100, que se ve girada, en verde por arriba.
func deTresTamanos(t *testing.T) *PDFDoc {
	t.Helper()
	return reabrir(t, pdfMinimo(t, "<< /Size 9 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Contents 6 0 R >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 50] /Contents 7 0 R >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 50 100] /Rotate 90 /Contents 8 0 R >>",
		flujoPDF("", []byte("1 0 0 rg 0 0 100 100 re f")),
		flujoPDF("", []byte("0 0 1 rg 0 0 100 50 re f")),
		flujoPDF("", []byte("0 1 0 rg 0 0 25 100 re f")),
	}))
}

func aImagenes(d *PDFDoc, paginas, opciones string) ([]byte, string, error) {
	r, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "exportar", "paginas": paginas, "exportar": opciones}})
	return r.Data, r.ContentType, err
}

// hojasDelTIFF son las imágenes de un TIFF, leídas por quien no lo escribe, y sus campos.
func hojasDelTIFF(t *testing.T, datos []byte) (imagenes []image.Image, campos []map[uint16]uint32) {
	t.Helper()
	orden, hojas := hojasTIFF(datos)
	for _, h := range hojas {
		una := bytes.Clone(datos)
		orden.PutUint32(una[4:], h)
		im, err := tiff.Decode(bytes.NewReader(una))
		if err != nil {
			t.Fatal(err)
		}
		c := map[uint16]uint32{}
		cuantos := int(orden.Uint16(datos[h:]))
		if siguiente := orden.Uint32(datos[int(h)+2+12*cuantos:]); h%2 != 0 || (siguiente == 0) != (len(imagenes) == len(hojas)-1) {
			t.Errorf("la hoja %d está en %d, y la siguiente en %d", len(imagenes), h, siguiente)
		}
		for i := range cuantos {
			e := datos[int(h)+2+12*i:]
			c[orden.Uint16(e)] = orden.Uint32(e[8:])
			// Lo que va fuera del directorio, y cada tira, empieza en un byte par.
			if n := int(orden.Uint32(e[4:])); orden.Uint16(e) == 273 && n > 1 {
				fuera := int(orden.Uint32(e[8:]))
				for k := range n {
					if donde := orden.Uint32(datos[fuera+4*k:]); donde%2 != 0 || fuera%2 != 0 {
						t.Errorf("la tira %d está en %d, y su sitio en %d", k, donde, fuera)
					}
				}
			}
			if n := orden.Uint32(e[4:]); orden.Uint16(e[2:]) == 5 && n == 1 {
				c[orden.Uint16(e)] = orden.Uint32(datos[orden.Uint32(e[8:]):]) / orden.Uint32(datos[orden.Uint32(e[8:])+4:])
			}
		}
		imagenes, campos = append(imagenes, im), append(campos, c)
	}
	return imagenes, campos
}

// colorEn es el color de un píxel, redondeado: lo que se pierde en un JPEG no cuenta.
func colorEn(im image.Image, x, y int) string {
	r, g, b, _ := im.At(x, y).RGBA()
	return fmt.Sprintf("%X%X%X", (r>>8+8)/17, (g>>8+8)/17, (b>>8+8)/17)
}

func TestUnaPaginaEnImagen(t *testing.T) {
	d := deTresTamanos(t)
	for _, c := range []struct {
		opciones, tipo string
		modelo         color.Model
		rojo           string // cómo queda
	}{
		{`{"formato":"png","ppp":144}`, "image/png", color.RGBAModel, "F00"},
		{`{"formato":"png","ppp":144,"color":"gris"}`, "image/png", color.GrayModel, "444"},
		{`{"formato":"png","ppp":144,"color":"bn"}`, "image/png", nil, ""},
		{`{"formato":"jpg","ppp":144}`, "image/jpeg", color.YCbCrModel, "F00"},
		{`{"formato":"jpg","ppp":144,"color":"gris"}`, "image/jpeg", color.GrayModel, "444"},
		{`{"formato":"tiff","ppp":144}`, "image/tiff", color.RGBAModel, "F00"},
		{`{"formato":"tiff","ppp":144,"color":"gris"}`, "image/tiff", color.GrayModel, "444"},
		{`{"formato":"tiff","ppp":144,"color":"bn"}`, "image/tiff", color.GrayModel, ""},
	} {
		datos, tipo, err := aImagenes(d, "1", c.opciones)
		if err != nil || tipo != c.tipo {
			t.Errorf("%s: %s, %v", c.opciones, tipo, err)
			continue
		}
		im, _, err := image.Decode(bytes.NewReader(datos))
		if err != nil || im.Bounds() != image.Rect(0, 0, 400, 200) {
			t.Errorf("%s: %v, %v", c.opciones, im.Bounds(), err)
			continue
		}
		if c.modelo != nil && im.ColorModel() != c.modelo {
			t.Errorf("%s sale como %T", c.opciones, im)
		}
		if papel := colorEn(im, 300, 100); papel != "FFF" {
			t.Errorf("%s: el papel sale %s", c.opciones, papel)
		}
		if c.rojo != "" {
			if hay := colorEn(im, 100, 100); hay != c.rojo {
				t.Errorf("%s: el rojo sale %s", c.opciones, hay)
			}
			continue
		}
		// A un bit, el rojo son puntos: de negro, tres de cada cuatro.
		negros := 0
		for y := range 200 {
			for x := range 200 {
				switch colorEn(im, x, y) {
				case "000":
					negros++
				case "FFF":
				default:
					t.Fatalf("%s: en %d,%d hay %s", c.opciones, x, y, colorEn(im, x, y))
				}
			}
		}
		if parte := float64(negros) / (200 * 200); math.Abs(parte-(1-76.0/255)) > 0.02 {
			t.Errorf("%s: de negro, %.3f", c.opciones, parte)
		}
	}
	if p, ok := mustPNG(t, d, `{"formato":"png","color":"bn"}`).(*image.Paletted); !ok || len(p.Palette) != 2 {
		t.Error("el PNG en blanco y negro no va a un bit")
	}
}

func mustPNG(t *testing.T, d *PDFDoc, opciones string) image.Image {
	t.Helper()
	datos, _, err := aImagenes(d, "1", opciones)
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	return im
}

// La imagen dice su resolución: al imprimirla o ponerla en un documento mide lo que la hoja.
func TestLaImagenDiceSuResolucion(t *testing.T) {
	d := deTresTamanos(t)
	datos, _, err := aImagenes(d, "1", `{"formato":"png","ppp":300}`)
	if err != nil {
		t.Fatal(err)
	}
	if i := bytes.Index(datos, []byte("pHYs")); i != 37 || !bytes.Equal(datos[i+4:i+13], []byte{0, 0, 0x2E, 0x23, 0, 0, 0x2E, 0x23, 1}) {
		t.Errorf("el PNG no dice 300 ppp: % x", datos[:60])
	}
	datos, _, err = aImagenes(d, "1", `{"formato":"jpg","ppp":300}`)
	if err != nil || !bytes.HasPrefix(datos, []byte("\xFF\xD8\xFF\xE0\x00\x10JFIF\x00\x01\x02\x01\x01\x2C\x01\x2C\x00\x00\xFF")) {
		t.Errorf("el JPEG no dice 300 ppp: % x, %v", datos[:24], err)
	}
	datos, _, err = aImagenes(d, "1", `{"formato":"tiff","ppp":300}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, campos := hojasDelTIFF(t, datos); campos[0][282] != 300 || campos[0][283] != 300 || campos[0][296] != 2 {
		t.Errorf("el TIFF dice %v", campos)
	}
	// Sin decirla, 150.
	if im := mustPNG(t, d, `{"formato":"png"}`); im.Bounds() != image.Rect(0, 0, 417, 209) {
		t.Errorf("sin resolución mide %v", im.Bounds())
	}
	// Carta a 300 son 3300 filas, no 3301.
	if n := pixelesDe(792, 300.0/72); n != 3300 {
		t.Errorf("792 puntos son %d", n)
	}
}

func TestVariasPaginasVanEnUnZIP(t *testing.T) {
	d := deTresTamanos(t)
	datos, tipo, err := aImagenes(d, "2-3,2", `{"formato":"jpg","ppp":72,"nombres":{"documento":" ../Acta: 3/4\u0007"}}`)
	if err != nil || tipo != "application/zip" {
		t.Fatal(tipo, err)
	}
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatal(err)
	}
	quiero := []struct{ nombre, medida string }{{"-Acta- 3-4--2.jpg", "100x50"}, {"-Acta- 3-4--3.jpg", "100x50"}}
	if len(z.File) != len(quiero) {
		t.Fatalf("lleva %d", len(z.File))
	}
	for i, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		dentro, err := io.ReadAll(r) // comprueba el CRC
		if err != nil {
			t.Fatal(err)
		}
		im, err := jpeg.Decode(bytes.NewReader(dentro))
		if err != nil {
			t.Fatal(err)
		}
		if medida := fmt.Sprintf("%dx%d", im.Bounds().Dx(), im.Bounds().Dy()); f.Name != quiero[i].nombre || medida != quiero[i].medida {
			t.Errorf("la %d es %q, de %s", i, f.Name, medida)
		}
		if f.Method != zip.Store || f.Flags&8 != 0 || time.Since(f.Modified).Abs() > 26*time.Hour {
			t.Errorf("la %d va con %d, %#x, de %v", i, f.Method, f.Flags, f.Modified)
		}
	}
	// Sin nombre de documento, el número; y con cuantas cifras tiene la última página.
	doce := variasHojas(t, strings.Split(strings.Repeat("0 0 9 9 re f,", 12), ",")[:12]...)
	datos, _, err = aImagenes(doce, "3,12", `{"formato":"png","ppp":20}`)
	if err != nil {
		t.Fatal(err)
	}
	z, err = zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil || z.File[0].Name != "03.png" || z.File[1].Name != "12.png" {
		t.Errorf("%v, %v", z.File, err)
	}
}

// Todas en la misma: una debajo de otra, centradas en la más ancha.
func TestTodasEnUnaImagen(t *testing.T) {
	d := deTresTamanos(t)
	for _, formato := range []string{"png", "jpg"} {
		for _, tono := range []string{"", "gris"} {
			datos, tipo, err := aImagenes(d, "", `{"formato":"`+formato+`","ppp":72,"una":true,"color":"`+tono+`"}`)
			if err != nil || tipo == "application/zip" {
				t.Fatal(tipo, err)
			}
			im, _, err := image.Decode(bytes.NewReader(datos))
			if err != nil || im.Bounds() != image.Rect(0, 0, 200, 200) {
				t.Fatalf("%s: %v, %v", formato, im.Bounds(), err)
			}
			rojo, azul, verde := "F00", "00F", "0F0"
			if tono != "" {
				rojo, azul, verde = "444", "222", "999"
			}
			for _, c := range []struct {
				x, y   int
				quiero string
			}{
				{50, 50, rojo},
				{150, 50, "FFF"},
				{20, 125, "FFF"},
				{56, 125, azul},
				{143, 125, azul},
				{180, 125, "FFF"},
				{56, 162, verde},
				{143, 162, verde},
				{100, 188, "FFF"},
				{20, 162, "FFF"},
			} {
				if hay := colorEn(im, c.x, c.y); hay != c.quiero {
					t.Errorf("%s %s, %d,%d: %s y es %s", formato, tono, c.x, c.y, hay, c.quiero)
				}
			}
		}
	}
	// Un TIFF ya las lleva todas: cada una en la suya.
	datos, _, err := aImagenes(d, "", `{"formato":"tiff","ppp":72,"una":true}`)
	if err != nil {
		t.Fatal(err)
	}
	imagenes, campos := hojasDelTIFF(t, datos)
	if len(imagenes) != 3 || imagenes[0].Bounds().Dx() != 200 || colorEn(imagenes[2], 50, 10) != "0F0" || campos[1][254] != 2 {
		t.Errorf("el TIFF lleva %d: %v", len(imagenes), campos)
	}
}

// Las partes de un TIFF, puestas en fila, son el fichero.
func TestUnTIFFPorPartes(t *testing.T) {
	d := deTresTamanos(t)
	for _, tono := range []string{"", "gris", "bn"} {
		entero, _, err := aImagenes(d, "", `{"formato":"tiff","color":"`+tono+`"}`)
		if err != nil {
			t.Fatal(err)
		}
		var partes []byte
		for i, paginas := range []string{"1-2", "3"} {
			parte, _, err := aImagenes(d, paginas, fmt.Sprintf(`{"formato":"tiff","color":%q,"desde":%d,"sigue":%v}`, tono, len(partes), i == 0))
			if err != nil {
				t.Fatal(err)
			}
			partes = append(partes, parte...)
		}
		if !bytes.Equal(partes, entero) {
			t.Errorf("%q: %d bytes por partes y %d entero", tono, len(partes), len(entero))
		}
		if imagenes, _ := hojasDelTIFF(t, partes); len(imagenes) != 3 {
			t.Errorf("%q: %d hojas", tono, len(imagenes))
		}
	}
}

// Lo que se pinta por bandas es lo mismo que de una vez, quitando el redondeo de un borde suavizado.
func TestLaTiraPorBandas(t *testing.T) {
	d := hojaVariada(t)
	for _, tono := range []string{"", "gris"} {
		saca := func(banda int, formato pdfoficina.Formato) image.Image {
			s := salidaDeImagenes{d: d, op: pdfoficina.Opciones{Formato: formato, PPP: 90, Calidad: 95, Color: tono}, fuentes: map[string]*fuentePDF{}}
			if err := s.medir([][]int{{0}}); err != nil {
				t.Fatal(err)
			}
			s.tiras[0].banda = banda
			datos, err := s.codificar(s.tiras[0])
			if err != nil {
				t.Fatal(err)
			}
			im, _, err := image.Decode(bytes.NewReader(datos))
			if err != nil {
				t.Fatal(err)
			}
			return im
		}
		for _, formato := range []pdfoficina.Formato{pdfoficina.PNG, pdfoficina.JPEG} {
			entera := saca(maxPixelesDeBanda, formato)
			for _, banda := range []int{1, 750 * 37, 750 * 400} {
				hay, distintos := saca(banda, formato), 0
				b := entera.Bounds()
				for y := range b.Dy() {
					for x := range b.Dx() {
						r, g, a, _ := hay.At(x, y).RGBA()
						r1, g1, a1, _ := entera.At(x, y).RGBA()
						if max(r, r1)-min(r, r1) > 16*257 || max(g, g1)-min(g, g1) > 16*257 || max(a, a1)-min(a, a1) > 16*257 {
							distintos++
						}
					}
				}
				if hay.Bounds() != b || distintos > 0 {
					t.Errorf("%s %q por bandas de %d: %d píxeles distintos", formato, tono, banda, distintos)
				}
			}
		}
	}
}

// Una letra en blanco y negro queda limpia, sin puntos alrededor, y una sombra clara no se pierde.
func TestElBlancoYNegro(t *testing.T) {
	d := hojaDeTexto(t, "0.85 g 0 0 600 300 re f 0 g BT /F1 60 Tf 60 500 Td (Hola) Tj ET", "", "")
	im := mustPNG(t, d, `{"formato":"png","ppp":150,"color":"bn"}`)
	sueltos, alto := 0, im.Bounds().Dy()
	negro := func(x, y int) bool { return colorEn(im, x, y) == "000" }
	for y := 1; y < alto/2; y++ {
		for x := 1; x < im.Bounds().Dx()-1; x++ {
			if !negro(x-1, y) && !negro(x+1, y) && !negro(x, y-1) && !negro(x, y+1) && negro(x, y) {
				sueltos++
			}
		}
	}
	if sueltos > 0 || !negro(138, 600) {
		t.Errorf("alrededor de las letras hay %d puntos sueltos; la hache es negra: %v", sueltos, negro(138, 600))
	}
	// El borde recto de una letra es recto, aunque caiga a mitad de un píxel.
	im = mustPNG(t, hojaDeTexto(t, "BT /F1 400 Tf 60.3 300 Td (l) Tj ET", "", ""), `{"formato":"png","ppp":150,"color":"bn"}`)
	bordes := map[[2]int]int{}
	for y := 700; y < 1000; y++ {
		primero, ultimo := -1, 0
		for x := range im.Bounds().Dx() {
			if negro(x, y) {
				if ultimo = x; primero < 0 {
					primero = x
				}
			}
		}
		bordes[[2]int{primero, ultimo}]++
	}
	if len(bordes) != 1 {
		t.Errorf("la letra empieza y acaba en %v", bordes)
	}
	im = mustPNG(t, d, `{"formato":"png","ppp":150,"color":"bn"}`)
	negros := 0
	for y := alto - 400; y < alto-100; y++ {
		for x := 200; x < 500; x++ {
			if negro(x, y) {
				negros++
			}
		}
	}
	if parte := float64(negros) / (300 * 300); math.Abs(parte-0.15) > 0.01 {
		t.Errorf("una sombra del 15 %% sale del %.1f %%", 100*parte)
	}
}

// Lo que no cabe sale a menos resolución, y lo que así no se leería se dice.
func TestLoQueNoCabeEnUnaImagen(t *testing.T) {
	medir := func(d *PDFDoc, op pdfoficina.Opciones, paginas ...int) (*tira, error) {
		s := salidaDeImagenes{d: d, op: op}
		err := s.medir([][]int{paginas})
		if err != nil {
			return nil, err
		}
		return s.tiras[0], nil
	}
	plano := hojaDeTexto(t, "", "", "/MediaBox [0 0 14400 7200]")
	r, err := medir(plano, pdfoficina.Opciones{PPP: 1200}, 0)
	if err != nil || r.ancho*r.alto > maxPixelesDeImagen*101/100 || r.ancho*r.alto < maxPixelesDeImagen*99/100 || r.ancho/2 > r.alto {
		t.Errorf("el plano sale de %d×%d, %v", r.ancho, r.alto, err)
	}
	tirilla := hojaDeTexto(t, "", "", "/MediaBox [0 0 14 14400]")
	if r, err = medir(tirilla, pdfoficina.Opciones{PPP: 600}, 0); err != nil || r.alto > maxLadoDeImagen || r.alto < maxLadoDeImagen-2 {
		t.Errorf("la tirilla sale de %d×%d, %v", r.ancho, r.alto, err)
	}
	// Una sola página sale siempre, aunque sea a pocos.
	if r, err = medir(hojaDeTexto(t, "", "", "/MediaBox [0 0 150000 100]"), pdfoficina.Opciones{PPP: 150}, 0); err != nil || r.ppp > 32 {
		t.Errorf("la pancarta sale a %v, %v", r, err)
	}
	todas := make([]int, 120)
	muchas := variasHojas(t, make([]string, len(todas))...)
	for i := range todas {
		todas[i] = i
	}
	if r, err = medir(muchas, pdfoficina.Opciones{PPP: 300}, todas[:100]...); err != nil || r.ppp < pppMinimos || r.alto > 65535 {
		t.Errorf("cien hojas: %+v, %v", r, err)
	}
	if _, err = medir(muchas, pdfoficina.Opciones{PPP: 300}, todas...); !errors.Is(err, ErrImagenesDeMas) {
		t.Errorf("ciento veinte hojas en una imagen: %v", err)
	}
	if r, err = medir(muchas, pdfoficina.Opciones{PPP: 40}, todas...); err != nil || math.Abs(r.ppp-40) > 1e-9 {
		t.Errorf("a 40 ppp sí caben: %+v, %v", r, err)
	}
	// Sueltas tampoco se hacen todas de una vez a cualquier resolución.
	if _, _, err := aImagenes(muchas, "", `{"formato":"png","ppp":600}`); !errors.Is(err, ErrImagenesDeMas) {
		t.Errorf("ciento veinte hojas a 600 ppp: %v", err)
	}
}

// Lo que se escribe de una imagen se acota mientras se escribe.
func TestUnaImagenConTope(t *testing.T) {
	w := escritorDeImagen{donde: 3, algo: []byte("--")}
	for _, trozo := range []string{"ab", "cdef", "g"} {
		if n, err := w.Write([]byte(trozo)); err != nil || n != len(trozo) {
			t.Fatal(n, err)
		}
	}
	if w.b.String() != "abc--defg" {
		t.Errorf("queda %q", w.b.String())
	}
	resto := make([]byte, maxBytesDeImagenes-w.b.Len()+1)
	if _, err := w.Write(resto); !errors.Is(err, ErrImagenesDeMas) {
		t.Errorf("pasado el tope: %v", err)
	}
	if _, err := w.Write(resto[1:]); err != nil {
		t.Errorf("justo en el tope: %v", err)
	}
}

// Donde cambia de golpe se corta por la mitad; en un fondo liso se reparte.
func TestLoQueSeCortaYLoQueSeTrama(t *testing.T) {
	var tinta tramadoDeTinta
	fila := []byte{255, 200, 100, 30, 0, 0}
	tinta.fila(fila)
	if !bytes.Equal(fila, []byte{255, 255, 0, 0, 0, 0}) {
		t.Errorf("el borde queda %v", fila)
	}
	tinta = tramadoDeTinta{}
	papel := 0
	for range 64 {
		fila = bytes.Repeat([]byte{191}, 64)
		tinta.fila(fila)
		papel += bytes.Count(fila, []byte{255})
	}
	if papel < 64*64*70/100 || papel > 64*64*80/100 {
		t.Errorf("de un gris al 75 %% quedan %d píxeles de papel", papel)
	}
}

// Si una página no se puede dibujar no sale una hoja en blanco: se dice.
func TestUnaPaginaQueNoSeDibuja(t *testing.T) {
	d := deTresTamanos(t)
	for _, formato := range []pdfoficina.Formato{pdfoficina.PNG, pdfoficina.JPEG, pdfoficina.TIFF} {
		s := salidaDeImagenes{d: d, op: pdfoficina.Opciones{Formato: formato, PPP: 72, Calidad: 80}}
		if err := s.medir([][]int{{0}, {1}}); err != nil {
			t.Fatal(err)
		}
		s.tiras[1].hojas[0].pagina = 99
		sacar := s.zip
		if formato == pdfoficina.TIFF {
			sacar = s.tiff
		}
		if datos, err := sacar(); err == nil {
			t.Errorf("%s: %d bytes sin la segunda página", formato, len(datos))
		}
	}
	if err := (&salidaDeImagenes{d: d, op: pdfoficina.Opciones{PPP: 72}}).medir([][]int{{99}}); err == nil {
		t.Error("mide una página que no hay")
	}
}

func TestLasOpcionesDeUnaImagen(t *testing.T) {
	d := deTresTamanos(t)
	for _, mal := range []string{`"ppp":9`, `"ppp":1201`, `"ppp":-1`, `"calidad":101`, `"calidad":-1`, `"color":"sepia"`} {
		var e *InputError
		if datos, _, err := aImagenes(d, "1", `{"formato":"tiff",`+mal+`}`); !errors.As(err, &e) || datos != nil {
			t.Errorf("%s: %v, %d bytes", mal, err, len(datos))
		}
	}
	for _, bien := range []string{`"ppp":10`, `"calidad":1`, `"calidad":100`} {
		if _, _, err := aImagenes(d, "1", `{"formato":"jpg",`+bien+`}`); err != nil {
			t.Errorf("%s: %v", bien, err)
		}
	}
	for _, lejos := range []string{"-1", "4294967296"} {
		if _, _, err := aImagenes(d, "1", `{"formato":"tiff","desde":`+lejos+`}`); !errors.Is(err, ErrImagenesDeMas) {
			t.Errorf("desde %s: %v", lejos, err)
		}
	}
	// Al final de los 4 GiB ya no cabe otra página.
	if _, _, err := aImagenes(d, "1", `{"formato":"tiff","desde":4294967200}`); !errors.Is(err, ErrImagenesDeMas) {
		t.Errorf("pasados los 4 GiB: %v", err)
	}
	// Con más calidad pesa más.
	poca, _, err := aImagenes(hojaVariada(t), "1", `{"formato":"jpg","calidad":30}`)
	mucha, _, err2 := aImagenes(hojaVariada(t), "1", `{"formato":"jpg","calidad":95}`)
	normal, _, err3 := aImagenes(hojaVariada(t), "1", `{"formato":"jpg"}`)
	if err != nil || err2 != nil || err3 != nil || len(poca) >= len(normal) || len(normal) >= len(mucha) {
		t.Errorf("%d, %d y %d bytes; %v, %v, %v", len(poca), len(normal), len(mucha), err, err2, err3)
	}
}

func TestPNGEntrelazadoAdam7(t *testing.T) {
	t.Parallel()
	d := hojaVariada(t)

	// Color, grises y blanco y negro a 1 bit: byte 28 (IHDR interlace method) == 1, pHYs intacto
	// e igualdad píxel a píxel contra el PNG sin entrelazar.
	for _, tono := range []string{"", "gris", "bn"} {
		colorOpt := ""
		if tono != "" {
			colorOpt = `,"color":"` + tono + `"`
		}
		normal, tipoN, errN := aImagenes(d, "1", `{"formato":"png","ppp":144`+colorOpt+`}`)
		entrel, tipoE, errE := aImagenes(d, "1", `{"formato":"png","ppp":144,"entrelazado":true`+colorOpt+`}`)
		if errN != nil || errE != nil || tipoN != "image/png" || tipoE != "image/png" {
			t.Fatalf("tono %q: normal=(%s,%v) entrel=(%s,%v)", tono, tipoN, errN, tipoE, errE)
		}
		if len(normal) < 33 || len(entrel) < 33 {
			t.Fatalf("tono %q: PNG demasiado corto (%d / %d)", tono, len(normal), len(entrel))
		}
		if normal[28] != 0 || entrel[28] != 1 {
			t.Errorf("tono %q: IHDR interlace normal=%d entrelazado=%d (esperaba 0 y 1)", tono, normal[28], entrel[28])
		}
		imN, err := png.Decode(bytes.NewReader(normal))
		if err != nil {
			t.Fatalf("decodificar normal (%q): %v", tono, err)
		}
		imE, err := png.Decode(bytes.NewReader(entrel))
		if err != nil {
			t.Fatalf("decodificar entrelazado (%q): %v", tono, err)
		}
		if imN.Bounds() != imE.Bounds() {
			t.Fatalf("tono %q: medidas %v vs %v", tono, imN.Bounds(), imE.Bounds())
		}
		if tono == "bn" {
			if p, ok := imE.(*image.Paletted); !ok || len(p.Palette) != 2 {
				t.Errorf("bn entrelazado no va en paleta de 2 colores: %T", imE)
			}
		} else if imN.ColorModel() != imE.ColorModel() {
			t.Errorf("tono %q: modelo %T vs %T", tono, imN, imE)
		}
		b := imN.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r1, g1, b1, a1 := imN.At(x, y).RGBA()
				r2, g2, b2, a2 := imE.At(x, y).RGBA()
				if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
					t.Fatalf("tono %q: píxel distinto en (%d,%d): (%d,%d,%d,%d) vs (%d,%d,%d,%d)",
						tono, x, y, r1, g1, b1, a1, r2, g2, b2, a2)
				}
			}
		}
	}

	// Trozo pHYs a 300 ppp igual que sin entrelazar.
	datos300, _, err := aImagenes(deTresTamanos(t), "1", `{"formato":"png","ppp":300,"entrelazado":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if datos300[28] != 1 {
		t.Errorf("byte 28 = %d; quería 1", datos300[28])
	}
	if i := bytes.Index(datos300, []byte("pHYs")); i != 37 || !bytes.Equal(datos300[i+4:i+13], []byte{0, 0, 0x2E, 0x23, 0, 0, 0x2E, 0x23, 1}) {
		t.Errorf("el PNG entrelazado no dice 300 ppp: % x", datos300[:60])
	}

	// Dimensiones pequeñas e impares donde varias pasadas Adam7 quedan vacías (0 filas o 0 columnas).
	for _, dim := range [][2]int{{1, 1}, {1, 9}, {7, 1}, {2, 3}, {5, 7}, {8, 8}, {9, 9}} {
		hoja := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
			"<< /Type /Catalog /Pages 2 0 R >>",
			"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Contents 4 0 R >>", dim[0], dim[1]),
			flujoPDF("", []byte(fmt.Sprintf("0.2 0.6 0.9 rg 0 0 %d %d re f", max(1, dim[0]/2), max(1, dim[1]/2)))),
		}))
		for _, tono := range []string{"", "gris", "bn"} {
			cOpt := ""
			if tono != "" {
				cOpt = `,"color":"` + tono + `"`
			}
			nRaw, _, err1 := aImagenes(hoja, "1", `{"formato":"png","ppp":72`+cOpt+`}`)
			eRaw, _, err2 := aImagenes(hoja, "1", `{"formato":"png","ppp":72,"entrelazado":true`+cOpt+`}`)
			if err1 != nil || err2 != nil || eRaw[28] != 1 {
				t.Fatalf("%v %q: err=(%v,%v)", dim, tono, err1, err2)
			}
			im1, err1 := png.Decode(bytes.NewReader(nRaw))
			im2, err2 := png.Decode(bytes.NewReader(eRaw))
			if err1 != nil || err2 != nil || im1.Bounds() != im2.Bounds() {
				t.Fatalf("%v %q decode: (%v,%v)", dim, tono, err1, err2)
			}
			for y := range im1.Bounds().Dy() {
				for x := range im1.Bounds().Dx() {
					if im1.At(x, y) != im2.At(x, y) {
						t.Fatalf("%v %q (%d,%d): %v vs %v", dim, tono, x, y, im1.At(x, y), im2.At(x, y))
					}
				}
			}
		}
	}

	// Varias páginas en ZIP y apiladas en una imagen (una:true), todas entrelazadas.
	tres := deTresTamanos(t)
	zipRaw, tipo, err := aImagenes(tres, "1-3", `{"formato":"png","ppp":72,"entrelazado":true}`)
	if err != nil || tipo != "application/zip" {
		t.Fatalf("ZIP entrelazado: %s, %v", tipo, err)
	}
	zr, err := zip.NewReader(bytes.NewReader(zipRaw), int64(len(zipRaw)))
	if err != nil || len(zr.File) != 3 {
		t.Fatalf("ZIP entradas: %d, %v", len(zr.File), err)
	}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil || len(b) < 33 || b[28] != 1 {
			t.Errorf("%s: no es PNG entrelazado (%d bytes, %v)", f.Name, len(b), err)
			continue
		}
		if _, err := png.Decode(bytes.NewReader(b)); err != nil {
			t.Errorf("%s: png.Decode: %v", f.Name, err)
		}
	}

	unaRaw, tipo, err := aImagenes(tres, "1-2", `{"formato":"png","ppp":72,"una":true,"entrelazado":true}`)
	if err != nil || tipo != "image/png" || unaRaw[28] != 1 {
		t.Fatalf("una entrelazada: %s, %v", tipo, err)
	}
	if im, err := png.Decode(bytes.NewReader(unaRaw)); err != nil || im.Bounds() != image.Rect(0, 0, 200, 150) {
		t.Errorf("una entrelazada decode: %v, %v", im, err)
	}
}
