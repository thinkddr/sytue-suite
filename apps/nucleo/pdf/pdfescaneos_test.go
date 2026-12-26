// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
)

var (
	unaHoja      sync.Once
	hojaDePrueba *image.Gray
)

// hojaEscrita es la imagen en gris de una hoja con sus párrafos, a unos 100 ppp.
func hojaEscrita(t *testing.T) *image.Gray {
	t.Helper()
	unaHoja.Do(func() {
		var b strings.Builder
		b.WriteString("BT /F1 11 Tf 14 TL 60 740 Td\n")
		palabras := strings.Fields("La hoja que entra torcida en el escaner deja los renglones cuesta arriba, y con el lomo en sombra se lee peor.")
		k := 0
		for i := range 44 {
			var renglon []string
			for n := 0; n < 70 && i%9 != 8; n += len(renglon[len(renglon)-1]) + 1 { // cada nueve, un hueco
				k = (k*17 + 5*i + 3) % len(palabras)
				renglon = append(renglon, palabras[k])
			}
			fmt.Fprintf(&b, "(%s) Tj T*\n", strings.Join(renglon, " "))
		}
		b.WriteString("ET")
		d := reabrir(t, pdfMinimo(t, `<< /Size 5 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R
				/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> >>`,
			flujoDePrueba("", b.String()),
		}))
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1.4})
		if err != nil {
			t.Fatal(err)
		}
		hojaDePrueba, _ = aGris(img)
	})
	return hojaDePrueba
}

// torcida gira la hoja a la derecha esos grados; lo que queda al aire es de ese tono.
func torcida(g *image.Gray, grados float64, aire uint8) *image.Gray {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	o := image.NewGray(g.Rect)
	sen, cos := math.Sincos(grados * math.Pi / 180)
	for y := range h {
		for x := range w {
			dx, dy := float64(x)-float64(w)/2, float64(y)-float64(h)/2
			sx, sy := dx*cos+dy*sen+float64(w)/2, -dx*sen+dy*cos+float64(h)/2
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			if x0 < 0 || y0 < 0 || x0 >= w-1 || y0 >= h-1 {
				o.Pix[y*o.Stride+x] = aire
				continue
			}
			fx, fy := sx-float64(x0), sy-float64(y0)
			p := func(a, b int) float64 { return float64(g.Pix[b*g.Stride+a]) }
			o.Pix[y*o.Stride+x] = uint8((p(x0, y0)*(1-fx)+p(x0+1, y0)*fx)*(1-fy) + (p(x0, y0+1)*(1-fx)+p(x0+1, y0+1)*fx)*fy)
		}
	}
	return o
}

// deLado pone la hoja apoyada en su derecha.
func deLado(g *image.Gray) *image.Gray {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	o := image.NewGray(image.Rect(0, 0, h, w))
	for y := range h {
		for x := range w {
			o.Pix[x*o.Stride+h-1-y] = g.Pix[y*g.Stride+x]
		}
	}
	return o
}

// sobre cambia cada punto de una hoja por lo que diga la función.
func sobre(g *image.Gray, f func(x, y int, v uint8) uint8) *image.Gray {
	o := image.NewGray(g.Rect)
	for y := range g.Rect.Dy() {
		for x := range g.Rect.Dx() {
			o.Pix[y*o.Stride+x] = f(x, y, g.Pix[y*g.Stride+x])
		}
	}
	return o
}

func TestCuantoEstaTorcidaUnaHoja(t *testing.T) {
	t.Parallel()
	hoja := hojaEscrita(t)
	// Sombra en el lomo, y el borde negro del escáner, que está derecho aunque la hoja no.
	enElEscaner := func(g *image.Gray) *image.Gray {
		return sobre(g, func(x, y int, v uint8) uint8 {
			if x < 40 || y < 25 {
				return 10
			}
			return uint8(float64(v) * min(1, 0.45+float64(x)/900))
		})
	}
	for _, grados := range []float64{-10.4, -3, -0.4, 0, 0.1, 0.31, 1.23, 7.77} {
		quiere := grados
		if math.Abs(grados) < minInclinacion {
			quiere = 0
		}
		for nombre, g := range map[string]*image.Gray{
			"limpia": torcida(hoja, grados, 255), "de lado": torcida(deLado(hoja), grados, 255),
			"en el escáner": enElEscaner(torcida(hoja, grados, 255)),
		} {
			if hay := inclinacion(g); math.Abs(hay-quiere) > 0.08 || quiere == 0 && hay != 0 {
				t.Errorf("%s, torcida %.2f°: mide %.2f°", nombre, grados, hay)
			}
		}
	}
	// Con lo que no son renglones no se mueve nada.
	for nombre, g := range map[string]*image.Gray{
		"en blanco": sobre(hoja, func(int, int, uint8) uint8 { return 255 }),
		"una foto": sobre(hoja, func(x, y int, _ uint8) uint8 {
			return uint8(128 + 60*math.Sin(float64(x)/23) + 60*math.Sin(float64(y)/31+float64(x)/57))
		}),
		"ruido":            sobre(hoja, func(x, y int, _ uint8) uint8 { return uint8((x*7919 ^ y*104729) >> 3) }),
		"girada a mano":    torcida(hoja, 15, 255),
		"más estrecha que": image.NewGray(image.Rect(0, 0, 9, 900)),
	} {
		if hay := inclinacion(g); hay != 0 {
			t.Errorf("%s: mide %.2f°", nombre, hay)
		}
	}
}

// escaneada es un documento con esas imágenes en gris, una por página de 600×800. A la primera
// página se le añaden esos dibujos y esas entradas; los objetos sueltos van desde el 10.
func escaneada(t *testing.T, imagenes []*image.Gray, dibujos, entradas string, otros ...string) *PDFDoc {
	t.Helper()
	if len(imagenes) > 2 {
		t.Fatal("la prueba solo tiene sitio para dos hojas")
	}
	objs := make([]string, 9, 9+len(otros))
	objs[0] = `<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [10 0 R] >> >>`
	objs[1] = `<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 600 800] >>`
	for i := range 2 {
		if i >= len(imagenes) {
			objs[2+i], objs[4+i], objs[6+i] = `<< /Type /Page /Parent 2 0 R >>`, `null`, `null`
			continue
		}
		g := imagenes[i]
		pagina, contenido := "", "q 600 0 0 800 0 0 cm /Im0 Do Q"
		if i == 0 {
			pagina, contenido = entradas, contenido+" "+dibujos
		}
		objs[2+i] = fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /Contents %d 0 R /Resources << /XObject << /Im0 %d 0 R >>
			/Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> %s >>`, 5+i, 7+i, pagina)
		objs[4+i] = flujoDePrueba("", contenido)
		objs[6+i] = flujoDePrueba(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode",
			g.Rect.Dx(), g.Rect.Dy()), jpegDe(t, g, 90))
	}
	objs[8] = `null`
	objs = append(objs, otros...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

func mejorado(t *testing.T, d *PDFDoc, m MejoraDeEscaneos) (*PDFDoc, EscaneosMejorados) {
	t.Helper()
	out, err := MejorarEscaneosPDF(d, m)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out.Datos), out
}

// Enderezar gira la página y no la imagen: los bytes del escaneo son los mismos, el texto
// reconocido gira con él, y los comentarios, los enlaces y los campos van con su papel.
func TestEnderezarUnEscaneo(t *testing.T) {
	t.Parallel()
	const grados = 2.4
	papel := sobre(hojaEscrita(t), func(_, _ int, v uint8) uint8 { return uint8(int(v) * 225 / 255) })
	nota := `<< /Type /Annot /Subtype /Square /Rect [500 700 560 730] /C [1 0 0] /P 3 0 R >>`
	resalte := `<< /Type /Annot /Subtype /Highlight /Rect [100 600 200 620] /QuadPoints [100 620 200 620 100 600 200 600] /C [1 1 0] >>`
	campo := `<< /Type /Annot /Subtype /Widget /FT /Tx /T (nif) /V (1) /Rect [40 40 140 60] /P 3 0 R >>`
	d := escaneada(t, []*image.Gray{torcida(papel, grados, 225), papel}, "BT 3 Tr /F1 11 Tf 60 740 Td (Reconocido) Tj ET q BT 3 Tr /F1 9 Tf 1 0 0 1 60 60 Tm (Abajo) Tj ET",
		`/Annots [10 0 R 11 0 R 12 0 R 11 0 R]`, campo, nota, resalte)
	doc, out := mejorado(t, d, MejoraDeEscaneos{Enderezar: true})
	if !slices.Equal(out.Escaneadas, []int{0, 1}) || len(out.Giradas) != 1 || math.Abs(out.Giradas[0]-grados) > 0.05 || out.Limpias != nil {
		t.Fatalf("escaneadas %v, giradas %v, limpias %v", out.Escaneadas, out.Giradas, out.Limpias)
	}
	img := pintada(t, doc, 0)
	if g, _ := aGris(img); inclinacion(g) != 0 {
		t.Errorf("sigue torcida %.2f°", inclinacion(g))
	}
	// Las esquinas, del color del papel.
	b := img.Bounds()
	for _, p := range []image.Point{{X: 1, Y: 1}, {X: b.Dx() - 2, Y: 1}, {X: 1, Y: b.Dy() - 2}, {X: b.Dx() - 2, Y: b.Dy() - 2}} {
		if v := img.RGBAAt(p.X, p.Y); v.R < 220 || v.R > 230 || v.G != v.R {
			t.Errorf("la esquina %v es de color %v", p, v)
		}
	}
	antes, _ := d.ImagenesColocadas(0)
	despues, _ := doc.ImagenesColocadas(0)
	if len(antes) != 1 || len(despues) != 1 || !bytes.Equal(antes[0].flujo.Raw, despues[0].flujo.Raw) {
		t.Error("la imagen se ha vuelto a comprimir")
	}
	// Todo lo que estaba en un punto del papel sigue en él.
	giro := giroDePagina(d.paginas[0], out.Giradas[0])
	donde := func(x, y float64) (float64, float64) {
		return giro[0]*x + giro[2]*y + giro[4], giro[1]*x + giro[3]*y + giro[5]
	}
	letras := func(d *PDFDoc) map[string][2]float64 {
		ls, err := d.letrasDe(0, false)
		if err != nil {
			t.Fatal(err)
		}
		sitios := map[string][2]float64{}
		for _, l := range ls {
			if _, ya := sitios[l.texto]; !ya {
				sitios[l.texto] = [2]float64{l.x0, l.y0}
			}
		}
		return sitios
	}
	de, a := letras(d), letras(doc)
	for _, c := range []string{"R", "A"} {
		x, y := donde(de[c][0], de[c][1])
		if math.Hypot(a[c][0]-x, a[c][1]-y) > 0.01 {
			t.Errorf("la %s reconocida va a %v y no a %.2f %.2f", c, a[c], x, y)
		}
	}
	l := &lienzo{d: doc}
	for i, r := range [][4]float64{{40, 40, 140, 60}, {500, 700, 560, 730}, {100, 600, 200, 620}} {
		x, y := donde((r[0]+r[2])/2, (r[1]+r[3])/2)
		an, _ := doc.resolver(doc.paginas[0].dict["Annots"]).(pdfArray)
		dict, _ := doc.resolver(an[i]).(pdfDict)
		hay, _ := l.rectangulo(dict["Rect"])
		quiere := [4]float64{x - (r[2]-r[0])/2, y - (r[3]-r[1])/2, x + (r[2]-r[0])/2, y + (r[3]-r[1])/2}
		for k := range hay {
			if math.Abs(hay[k]-quiere[k]) > 0.02 {
				t.Errorf("la anotación %d va a %.2f y no a %.2f", i, hay, quiere)
				break
			}
		}
		if q, _ := doc.resolver(dict["QuadPoints"]).(pdfArray); i == 2 {
			if v := comoReal(q[0]); math.Abs(v-hay[0]) > 0.02 {
				t.Errorf("el resalte se queda en %v con el recuadro en %.2f", q, hay)
			}
		}
	}
	if campos := doc.CamposDelFormulario(); len(campos) != 1 || campos[0].Nombre != "nif" || campos[0].Valor != "1" {
		t.Errorf("los campos quedan en %+v", campos)
	}
	if !bytes.Equal(d.paginas[1].contenidoDePrueba(t, d), doc.paginas[1].contenidoDePrueba(t, doc)) {
		t.Error("la hoja derecha también ha cambiado")
	}
}

func (p PDFPagina) contenidoDePrueba(t *testing.T, d *PDFDoc) []byte {
	t.Helper()
	c, err := d.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.TrimSpace(c)
}

func TestQuePaginasSeMejoran(t *testing.T) {
	t.Parallel()
	hoja := torcida(hojaEscrita(t), 3, 255)
	d := escaneada(t, []*image.Gray{hoja, hoja}, "", "")
	if _, out := mejorado(t, d, MejoraDeEscaneos{Paginas: []int{1}, Enderezar: true}); !slices.Equal(out.Escaneadas, []int{1}) || out.Giradas[1] == 0 || len(out.Giradas) != 1 {
		t.Errorf("solo la segunda: %v %v", out.Escaneadas, out.Giradas)
	}
	// Una hoja escrita con su foto de fondo no es un escaneo; un escaneo numerado, sí.
	texto := "BT /F1 10 Tf 60 700 Td (" + strings.Repeat("letras y mas ", 40) + ") Tj ET"
	if _, out := mejorado(t, escaneada(t, []*image.Gray{hoja}, texto, ""), MejoraDeEscaneos{Enderezar: true}); len(out.Escaneadas) != 0 || len(out.Giradas) != 0 {
		t.Errorf("escrita encima: %v %v", out.Escaneadas, out.Giradas)
	}
	if _, out := mejorado(t, escaneada(t, []*image.Gray{hoja}, "BT /F1 10 Tf 300 20 Td (12) Tj ET", ""), MejoraDeEscaneos{Enderezar: true}); !slices.Equal(out.Escaneadas, []int{0}) {
		t.Errorf("numerada: %v", out.Escaneadas)
	}
	if _, err := MejorarEscaneosPDF(d, MejoraDeEscaneos{}); err == nil {
		t.Error("sin elegir nada tenía que decirlo")
	}
	if _, err := MejorarEscaneosPDF(reabrir(t, firmadoConFormulario(t)), MejoraDeEscaneos{Motas: 1}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("un documento firmado: %v", err)
	}
}

// La capa de texto gira con la hoja, y sigue siendo la nuestra: volver a reconocer la cambia.
func TestEnderezarUnaHojaReconocida(t *testing.T) {
	t.Parallel()
	d := escaneada(t, []*image.Gray{torcida(hojaEscrita(t), -4, 255)}, "", "")
	reconocer := func(d *PDFDoc, palabra string) *PDFDoc {
		datos, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{0: {{Texto: palabra, Rect: [4]float64{60, 700, 120, 715}}}})
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	doc, out := mejorado(t, reconocer(d, "Primera"), MejoraDeEscaneos{Enderezar: true})
	if math.Abs(out.Giradas[0]+4) > 0.05 || !slices.Equal(doc.PaginasReconocidas(), []int{0}) {
		t.Fatalf("giradas %v, reconocidas %v", out.Giradas, doc.PaginasReconocidas())
	}
	ls, err := doc.letrasDe(0, false)
	if err != nil || len(ls) == 0 || math.Abs(math.Atan2(ls[0].dirY, ls[0].dirX)*180/math.Pi-out.Giradas[0]) > 0.01 {
		t.Errorf("la capa no gira con la hoja: %+v, %v", ls, err)
	}
	if texto, _ := reconocer(doc, "Segunda").TextoPlano(0); strings.TrimSpace(texto) != "Segunda" {
		t.Errorf("al volver a reconocer se lee %q", texto)
	}
}

// Lo que se pide desde fuera: qué niveles valen, y qué se dice cuando no hay nada que mejorar.
func TestMejorarEscaneosDesdeCampos(t *testing.T) {
	t.Parallel()
	hoja := hojaEscrita(t)
	torcidas := escaneada(t, []*image.Gray{torcida(hoja, 3, 255), torcida(hoja, 3, 255)}, "", "")
	derecha := escaneada(t, []*image.Gray{hoja}, "", "")
	for _, c := range []struct {
		doc    *PDFDoc
		campos map[string]string
		codigo string // «1-2», esas quedan enderezadas; «mal», está mal pedido
	}{
		{torcidas, map[string]string{"enderezar": "1"}, "1-2"},
		{torcidas, map[string]string{"enderezar": "1", "papel": " 0 ", "motas": "0", "paginas": "1-2"}, "1-2"},
		{torcidas, map[string]string{"enderezar": "0"}, "mal"},
		{torcidas, map[string]string{"enderezar": "1", "papel": "4"}, "mal"},
		{torcidas, map[string]string{"enderezar": "1", "motas": "-1"}, "mal"},
		{torcidas, map[string]string{"enderezar": "1", "papel": "mucho"}, "mal"},
		{torcidas, map[string]string{"enderezar": "1", "paginas": "9"}, "mal"},
		{derecha, map[string]string{"enderezar": "1"}, "pdf_scans_fine"},
		{derecha, map[string]string{"enderezar": "1", "paginas": "2"}, "pdf_scans_none"},
	} {
		datos, hecho, err := mejorarEscaneosDesdeCampos(c.doc, c.campos)
		if c.codigo == "1-2" {
			if err != nil || len(datos) == 0 || hecho == nil || *hecho != (ImprovedScans{Scanned: "1-2", Straightened: "1-2"}) {
				t.Errorf("%v: %+v, %v", c.campos, hecho, err)
			}
			continue
		}
		var fallo *OperationFailure
		var mal *InputError
		if !errors.As(err, &fallo) && !errors.As(err, &mal) || hecho != nil || (mal != nil) != (c.codigo == "mal") || fallo != nil && fallo.Code != c.codigo {
			t.Errorf("%v: %v, y es %s", c.campos, err, c.codigo)
		}
	}
	if _, hecho, err := mejorarEscaneosDesdeCampos(torcidas, map[string]string{"papel": "3", "paginas": "2"}); err != nil || *hecho != (ImprovedScans{Scanned: "2", Cleaned: "2"}) {
		t.Errorf("solo el papel de la segunda: %+v, %v", hecho, err)
	}
}

func TestCuantasPaginasSeMejoranDeUnaVez(t *testing.T) {
	t.Parallel()
	objs := []string{`<< /Type /Catalog /Pages 2 0 R >>`, "", `<< /Type /Page /Parent 2 0 R >>`}
	objs[1] = fmt.Sprintf(`<< /Type /Pages /Kids [%s] /Count %d /MediaBox [0 0 9 9] >>`, strings.Repeat("3 0 R ", MaxPaginasDeEscaneos+1), MaxPaginasDeEscaneos+1)
	d := reabrir(t, pdfMinimo(t, `<< /Size 4 /Root 1 0 R >>`, objs))
	if d.NumPaginas() != MaxPaginasDeEscaneos+1 {
		t.Fatalf("la prueba tiene %d páginas", d.NumPaginas())
	}
	if _, err := MejorarEscaneosPDF(d, MejoraDeEscaneos{Motas: 1}); err == nil {
		t.Error("todas a la vez tenía que decir que son muchas")
	}
	if _, err := MejorarEscaneosPDF(d, MejoraDeEscaneos{Motas: 1, Paginas: []int{MaxPaginasDeEscaneos}}); err != nil {
		t.Errorf("solo la última: %v", err)
	}
}

func TestColorDelPapel(t *testing.T) {
	t.Parallel()
	caja := [4]float64{10, 20, 110, 220}
	// El margen mide seis píxeles; dentro hay otra cosa.
	hoja := func(margen, dentro color.RGBA) *image.RGBA {
		o := image.NewRGBA(image.Rect(0, 0, 150, 300))
		for y := range 300 {
			for x := range 150 {
				o.SetRGBA(x, y, margen)
				if x >= 6 && x < 144 && y >= 6 && y < 294 {
					o.SetRGBA(x, y, dentro)
				}
			}
		}
		return o
	}
	oscuro := color.RGBA{R: 20, G: 20, B: 20, A: 255}
	for nombre, c := range map[string]struct {
		img    *image.RGBA
		quiere string
	}{
		"amarillento":   {hoja(color.RGBA{R: 230, G: 220, B: 180, A: 255}, oscuro), "0.902 0.863 0.706 rg"},
		"gris":          {hoja(color.RGBA{R: 201, G: 204, B: 202, A: 255}, oscuro), "0.800 g"},
		"blanco":        {hoja(color.RGBA{R: 252, G: 255, B: 251, A: 255}, oscuro), ""},
		"azulado claro": {hoja(color.RGBA{R: 240, G: 250, B: 255, A: 255}, oscuro), "0.941 0.980 1.000 rg"},
		"borde negro":   {hoja(oscuro, color.RGBA{R: 230, G: 220, B: 180, A: 255}), ""},
		"diminuta":      {image.NewRGBA(image.Rect(0, 0, 3, 3)), ""},
	} {
		if c.quiere != "" {
			c.quiere = "/Artifact BMC q " + c.quiere + " 10 20 100 200 re f Q EMC\n"
		}
		if hay := colorDelPapel(c.img, caja); hay != c.quiere {
			t.Errorf("%s: %q, y era %q", nombre, hay, c.quiere)
		}
	}
}

// Una anotación que guarda sus puntos en objetos aparte va con su papel, y una compartida por
// dos páginas se mueve una vez.
func TestEnderezarConAnotacionesPorPartes(t *testing.T) {
	t.Parallel()
	d := escaneada(t, []*image.Gray{torcida(hojaEscrita(t), 3, 255)}, "", `/Annots [11 0 R << /Type /Annot /Subtype /Square /Rect [500 80 520 100] >> << /Type /Annot /Subtype /Text >>]`, "null",
		`<< /Type /Annot /Subtype /Ink /Rect [90 590 210 630] /InkList 12 0 R >>`, `[13 0 R]`, `[100 600 14 0 R 620]`, `200`)
	doc, out := mejorado(t, d, MejoraDeEscaneos{Enderezar: true})
	giro := giroDePagina(d.paginas[0], out.Giradas[0])
	donde := func(x, y float64) (float64, float64) {
		return giro[0]*x + giro[2]*y + giro[4], giro[1]*x + giro[3]*y + giro[5]
	}
	lista, _ := doc.resolver(doc.paginas[0].dict["Annots"]).(pdfArray)
	annots := make([]pdfDict, len(lista))
	for i := range lista {
		annots[i], _ = doc.resolver(lista[i]).(pdfDict)
	}
	if len(annots) != 3 {
		t.Fatalf("quedan %d", len(annots))
	}
	l := &lienzo{d: doc}
	dx, dy := donde(150, 610)
	dx, dy = dx-150, dy-610
	trazos, _ := doc.resolver(annots[0]["InkList"]).(pdfArray)
	if len(trazos) != 1 {
		t.Fatalf("los trazos quedan %v", trazos)
	}
	for i, v := range l.reales(trazos[0]) {
		if quiere := []float64{100 + dx, 600 + dy, 200 + dx, 620 + dy}[i]; math.Abs(v-quiere) > 0.01 {
			t.Errorf("el trazo queda en %v", l.reales(trazos[0]))
			break
		}
	}
	x, y := donde(510, 90)
	if r, _ := l.rectangulo(annots[1]["Rect"]); math.Abs(r[0]+10-x) > 0.02 || math.Abs(r[1]+10-y) > 0.02 {
		t.Errorf("la escrita en la página queda en %v", r)
	}
}

// En la hoja escaneada solo se limpia el escaneo: un sello pequeño y una foto se quedan como
// están, y una hoja sin nada que limpiar no estropea la de al lado.
func TestQueImagenesSeLimpian(t *testing.T) {
	t.Parallel()
	const w, h = 600, 400
	sucia, limpia := string(conPuntos(2, image.Pt(300, 200))), string(conPuntos(2))
	imagen := func(datos string) string {
		return flujoDePrueba(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 1", w, h), datos)
	}
	const pagina = "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 216 144] /Contents %d 0 R /Resources << /XObject << /A %d 0 R /B %d 0 R >> >> >>"
	d := reabrir(t, pdfMinimo(t, `<< /Size 11 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		fmt.Sprintf(pagina, 5, 7, 8), fmt.Sprintf(pagina, 6, 9, 9),
		flujoDePrueba("", "q 216 0 0 144 0 0 cm /A Do Q q 22 0 0 14 9 9 cm /B Do Q"), flujoDePrueba("", "q 216 0 0 144 0 0 cm /A Do Q"),
		imagen(sucia), imagen(sucia), imagen(limpia), "null",
	}))
	doc, out := mejorado(t, d, MejoraDeEscaneos{Motas: 3})
	if !slices.Equal(out.Escaneadas, []int{0, 1}) || !slices.Equal(out.Limpias, []int{0}) {
		t.Fatalf("limpias %v de %v", out.Limpias, out.Escaneadas)
	}
	im, err := doc.ImagenesColocadas(0)
	if err != nil || len(im) != 2 {
		t.Fatalf("quedan %d imágenes, %v", len(im), err)
	}
	if im[0].flujo.Dict["Filter"] != pdfName("CCITTFaxDecode") || im[1].flujo.Dict["Filter"] != nil {
		t.Errorf("la hoja queda %v y el sello %v", im[0].flujo.Dict, im[1].flujo.Dict)
	}
}
