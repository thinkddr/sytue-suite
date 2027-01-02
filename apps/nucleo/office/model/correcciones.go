// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// Las correcciones de una imagen —brillo, contraste y recolorear (escena.Correccion)— en los
// ficheros: dentro de su `a:blip` en los de Office y en los atributos del marco en los de
// LibreOffice. La imagen va siempre como es. El PDF no tiene con qué decirlas: ahí van hechas.

// colorSepia es el del sepia de PowerPoint, que es un `a:duotone`.
const colorSepia = "D9C3A5"

// tonoDML son los hijos del `a:blip` que dicen las correcciones.
func tonoDML(tono string) string {
	c, ok := escena.LeerCorreccion(tono)
	if !ok {
		return ""
	}
	s := map[string]string{
		"gray": `<a:grayscl/>`, "mono": `<a:biLevel thresh="50000"/>`,
		"sepia": `<a:duotone><a:prstClr val="black"/><a:srgbClr val="` + colorSepia + `"><a:tint val="50000"/><a:satMod val="180000"/></a:srgbClr></a:duotone>`,
	}[c.Color]
	if c.Brillo == 0 && c.Contraste == 0 {
		return s
	}
	s += `<a:lum`
	if c.Brillo != 0 {
		s += ` bright="` + strconv.Itoa(c.Brillo*1000) + `"`
	}
	if c.Contraste != 0 {
		s += ` contrast="` + strconv.Itoa(c.Contraste*1000) + `"`
	}
	return s + `/>`
}

// lectorTono junta las que dice un `a:blip`, elemento a elemento, y el recorte que va con él.
type lectorTono struct {
	c       escena.Correccion
	recorte *slideCrop
}

func (l *lectorTono) elemento(t xml.StartElement) {
	pct := func(a string) int { return int(math.Round(milesimas(cmp.Or(attrLocal(t, a), "0")) * 100)) }
	switch t.Name.Local {
	case "srcRect":
		l.recorte = recorteDeDML(t)
	case "lum":
		l.c.Brillo, l.c.Contraste = pct("bright"), pct("contrast")
	case "grayscl":
		l.c.Color = "gray"
	case "biLevel":
		l.c.Color = "mono"
	case "srgbClr":
		if attrLocal(t, "val") == colorSepia {
			l.c.Color = "sepia"
		}
	}
}

func (l *lectorTono) texto() string { return l.c.String() }

// --- LibreOffice ---

// tonoODF son los atributos del estilo de un marco. El sepia no lo tiene: va en gris, y lo que era en
// el atributo propio.
func tonoODF(tono string) string {
	c, ok := escena.LeerCorreccion(tono)
	if !ok {
		return ""
	}
	s := ""
	if c.Brillo != 0 {
		s += `draw:luminance="` + strconv.Itoa(c.Brillo) + `%" `
	}
	if c.Contraste != 0 {
		s += `draw:contrast="` + strconv.Itoa(c.Contraste) + `%" `
	}
	if m := map[string]string{"gray": "greyscale", "sepia": "greyscale", "mono": "mono"}[c.Color]; m != "" {
		s += `draw:color-mode="` + m + `" `
	}
	return s + `sytue:tone="` + c.String() + `" `
}

// tonoDeODF es lo contrario; `de` da un atributo por su nombre. La marca de agua de LibreOffice es una
// luz fija.
func tonoDeODF(de func(string) string) string {
	if s := escena.SanearCorreccion(de("tone")); s != "" {
		return s
	}
	pct := func(a string) int { return int(math.Round(atof(strings.TrimSuffix(de(a), "%")))) }
	c := escena.Correccion{Brillo: pct("luminance"), Contraste: pct("contrast")}
	switch de("color-mode") {
	case "greyscale":
		c.Color = "gray"
	case "mono":
		c.Color = "mono"
	case "watermark":
		c.Brillo, c.Contraste = c.Brillo+50, c.Contraste-70
	}
	return c.String()
}

// --- Hechas ---

// hornear es la imagen ya corregida y recortada; tal cual, si no hay nada que hacerle o no se sabe
// leer.
func hornear(datos []byte, tono string, r slideCrop) []byte {
	c, corrige := escena.LeerCorreccion(tono)
	if !corrige && r == (slideCrop{}) {
		return datos
	}
	cfg, formato, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil || int64(cfg.Width)*int64(cfg.Height) > maxImagenConversionPixeles {
		return datos
	}
	img, _, err := image.Decode(bytes.NewReader(datos))
	if err != nil {
		return datos
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	x0, y0 := int(math.Round(r.L*w)), int(math.Round(r.T*h))
	x1, y1 := max(x0+1, int(math.Round((1-r.R)*w))), max(y0+1, int(math.Round((1-r.B)*h)))
	trozo := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	draw.Draw(trozo, trozo.Bounds(), img, b.Min.Add(image.Pt(x0, y0)), draw.Src)
	if corrige {
		trozo = c.Corregir(trozo)
	}
	var out bytes.Buffer
	if formato == "jpeg" {
		err = jpeg.Encode(&out, trozo, &jpeg.Options{Quality: 90})
	} else {
		err = png.Encode(&out, trozo)
	}
	if err != nil {
		return datos
	}
	return out.Bytes()
}

// --- Las imágenes de Docus ---

// recorteDeDatos es el de `data-crop`: «arriba,derecha,abajo,izquierda», en partes de uno.
func recorteDeDatos(v string) slideCrop {
	p := strings.Split(v, ",")
	if len(p) != 4 {
		return slideCrop{}
	}
	c, _ := recorteCaja(slideBox{Crop: &slideCrop{T: atof(p[0]), R: atof(p[1]), B: atof(p[2]), L: atof(p[3])}})
	return c
}

// aLaVista son las medidas de lo que deja ver un recorte.
func (c slideCrop) aLaVista(w, h int) (vw, vh int) {
	return max(1, int(math.Round(float64(w)*(1-c.L-c.R)))), max(1, int(math.Round(float64(h)*(1-c.T-c.B))))
}

// imagenDocus es el `<img>` de una imagen con lo que se le ha hecho; w y h son lo que se ve de ella.
// El estilo es el de la web (`computeImageStyle`): el recorte tapa las bandas y unos márgenes
// negativos recuperan su sitio.
func imagenDocus(src string, w, h int, alt, tono string, recorte *slideCrop) string {
	tono = escena.SanearCorreccion(tono)
	var c slideCrop
	if recorte != nil && w > 0 && h > 0 {
		c = *recorte
		w, h = int(math.Round(float64(w)/(1-c.L-c.R))), int(math.Round(float64(h)/(1-c.T-c.B)))
	}
	tag := imgTag(src, w, h)
	if tag == "" {
		return ""
	}
	datos, estilo := "", ""
	if alt = strings.TrimSpace(alt); alt != "" {
		datos += ` alt="` + xmlEscape(alt) + `"`
	}
	if c != (slideCrop{}) {
		datos += ` data-crop="` + numeroXML(c.T) + "," + numeroXML(c.R) + "," + numeroXML(c.B) + "," + numeroXML(c.L) + `"`
		px := func(v float64) string { return numeroXML(redondeo(v, 2)) + "px" }
		t, r, b, l := c.T*float64(h), c.R*float64(w), c.B*float64(h), c.L*float64(w)
		estilo += ";clip-path:inset(" + px(t) + " " + px(r) + " " + px(b) + " " + px(l) + ")"
		for i, v := range []float64{t, r, b, l} {
			if v > 0 {
				estilo += ";margin-" + [4]string{"top", "right", "bottom", "left"}[i] + ":" + px(-v)
			}
		}
	}
	if tono != "" {
		datos += ` data-tone="` + tono + `"`
		estilo += ";filter:" + escena.FiltroDe(tono)
	}
	if estilo != "" && strings.HasSuffix(tag, `">`) && strings.Contains(tag, ` style="`) {
		tag = strings.TrimSuffix(tag, `">`) + estilo + `">`
	} else if estilo != "" {
		datos += ` style="` + estilo[1:] + `"`
	}
	return strings.TrimSuffix(tag, ">") + datos + ">"
}
