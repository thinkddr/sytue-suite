// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image"
	"strings"
	"testing"
)

var tonosDePrueba = []string{"20 -10", "0 0 gray", "0 40 sepia", "-35 0 mono"}

// TestLasCorreccionesVanYVuelven: en los seis formatos, con el recorte, y la imagen del fichero es la de
// antes de corregirla.
func TestLasCorreccionesVanYVuelven(t *testing.T) {
	t.Parallel()
	foto := pngDePrueba(t)
	cajas, figs := make([]slideBox, 0, len(tonosDePrueba)), make([]sheetFigure, 0, len(tonosDePrueba))
	var html strings.Builder
	for i, tono := range tonosDePrueba {
		x := float64(i * 24)
		cajas = append(cajas, slideBox{ID: tono, X: x, Y: 10, W: 20, H: 20, Kind: "image", Src: foto, Tone: tono})
		figs = append(figs, sheetFigure{ID: tono, Kind: "image", X: 60 + x*9, Y: 40, W: 90, H: 70, Src: foto, Tone: tono})
		html.WriteString("<p>" + imagenDocus(foto, 40, 20, "Foto", tono, nil) + "</p>")
	}
	recortada := imagenDocus(foto, 100, 60, "Un trozo", "10 0", &slideCrop{T: 0.25, L: 0.5})
	if !strings.Contains(recortada, `data-w="200" data-h="80"`) || !strings.Contains(recortada, `data-crop="0.25,0,0,0.5"`) ||
		!strings.Contains(recortada, `;clip-path:inset(20px 0px 0px 100px);margin-top:-20px;margin-left:-100px;filter:invert(1) `) {
		t.Fatalf("la recortada sale %s", recortada)
	}
	html.WriteString("<p>" + recortada + "</p>")

	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: cajas}}})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)
	for nombre, f := range map[string][]byte{"f.pptx": pptx, "f.odp": odp} {
		for i, b := range reimportar(t, nombre, f).Slides[0].Boxes {
			if b.Tone != tonosDePrueba[i] || b.Src != foto {
				t.Errorf("%s: %s vuelve %q (la misma imagen: %v)", nombre, tonosDePrueba[i], b.Tone, b.Src == foto)
			}
		}
	}
	mustContain(t, "el blip", zipParts(t, pptx)["ppt/slides/slide1.xml"], `<a:lum bright="20000" contrast="-10000"/></a:blip>`)
	mustContain(t, "el estilo", zipParts(t, odp)["content.xml"], `draw:luminance="20%" draw:contrast="-10%" sytue:tone="20 -10"`)

	libro, err := json.Marshal(sheetModel{Sheets: []sheetData{{Name: "H", Cells: map[string]string{"A1": "x"}, Figures: figs}}})
	if err != nil {
		t.Fatal(err)
	}
	hoja := stateWithContent(t, "doc:sheet", string(libro))
	xlsx, err := buildXlsx(hoja)
	if err != nil {
		t.Fatal(err)
	}
	ods, _, _, err := exportODF(KindSpreadsheet, "H", hoja, nil)
	if err != nil {
		t.Fatal(err)
	}
	for nombre, f := range map[string][]byte{"f.xlsx": xlsx, "f.ods": ods} {
		res, err := Import(nombre, f)
		if err != nil {
			t.Fatal(err)
		}
		for i, f := range figurasDe(t, res.Content) {
			if f.Tone != tonosDePrueba[i] {
				t.Errorf("%s: %s vuelve %q", nombre, tonosDePrueba[i], f.Tone)
			}
		}
	}
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html.String()), formato)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(r.Content, html.String()) {
			t.Errorf("%s:\n%s\ny era\n%s", ext, r.Content, html.String())
		}
	}
	pdfDeDiapos(t, "correcciones", m, "")
	if _, _, inf := pdfDocus(t, html.String()); inf.ImagenesPerdidas != 0 {
		t.Errorf("el PDF pierde %d imágenes", inf.ImagenesPerdidas)
	}
}

// TestHornearUnaImagen: el PDF la lleva ya corregida y recortada.
func TestHornearUnaImagen(t *testing.T) {
	t.Parallel()
	_, datos, _ := decodeDataURL(pngDePrueba(t))
	if !bytes.Equal(hornear(datos, "", slideCrop{}), datos) || !bytes.Equal(hornear([]byte("nada"), "20 0", slideCrop{}), []byte("nada")) {
		t.Error("sin nada que hacerle, o sin saber leerla, tenía que quedarse como estaba")
	}
	img, _, err := image.Decode(bytes.NewReader(hornear(datos, "0 0 gray", slideCrop{L: 0.5, B: 0.5})))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 20 || b.Dy() != 10 {
		t.Errorf("mide %v", b)
	}
	if r, g, b, _ := img.At(3, 3).RGBA(); r != g || g != b {
		t.Errorf("no es gris: %x %x %x", r, g, b)
	}
}

// TestLasCorreccionesDeOtrosProgramas: el sepia de PowerPoint, la marca de agua de LibreOffice y lo que
// no se sabe pintar.
func TestLasCorreccionesDeOtrosProgramas(t *testing.T) {
	t.Parallel()
	for x, quiero := range map[string]string{
		`<blip><lum bright="-20%" contrast="40%"/></blip>`:                                                               "-20 40",
		`<blip><duotone><prstClr val="black"/><srgbClr val="D9C3A5"/></duotone></blip>`:                                  "0 0 sepia",
		`<blip><duotone><schemeClr val="accent1"/><srgbClr val="FFFFFF"/></duotone></blip>`:                              "",
		`<blip><biLevel thresh="25000"/><lum/></blip>`:                                                                   "0 0 mono",
		`<blip><extLst><ext><imgEffect><brightnessContrast bright="20000"/></imgEffect></ext></extLst><grayscl/></blip>`: "0 0 gray",
	} {
		var l lectorTono
		for dec := xml.NewDecoder(strings.NewReader(x)); ; {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			if t, ok := tok.(xml.StartElement); ok {
				l.elemento(t)
			}
		}
		if s := l.texto(); s != quiero {
			t.Errorf("%s entra como %q y quería %q", x, s, quiero)
		}
	}
	for _, c := range []struct {
		de     map[string]string
		quiero string
	}{
		{map[string]string{"color-mode": "watermark"}, "50 -70"},
		{map[string]string{"color-mode": "greyscale", "luminance": "15%"}, "15 0 gray"},
		{map[string]string{"color-mode": "standard", "contrast": "0%"}, ""},
	} {
		if s := tonoDeODF(func(a string) string { return c.de[a] }); s != c.quiero {
			t.Errorf("%v entra como %q y quería %q", c.de, s, c.quiero)
		}
	}
}
