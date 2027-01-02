// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"image"
	"image/draw"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// Correccion son las de una imagen: brillo, contraste —de −100 a 100— y recolorear: «gray», «sepia»,
// «mono» o "". Se guardan en una cadena, «20 -10» o «0 0 gray», y la imagen se queda como está.
//
// Primero va el color y luego la luz, que es una recta por canal, la de `a:lum`: (v − 0,5)·k + 0,5 +
// brillo. Es el mismo código que `correccion.ts`, con los vectores de testdata/correcciones.json.
type Correccion struct {
	Brillo, Contraste int
	Color             string
}

var correccionRe = expresion.Perezosa(`^(-?\d{1,3}) (-?\d{1,3})(?: (gray|sepia|mono))?$`)

// LeerCorreccion las lee; false si no lleva o no se entienden.
func LeerCorreccion(s string) (Correccion, bool) {
	m := correccionRe.FindStringSubmatch(s)
	if m == nil {
		return Correccion{}, false
	}
	b, _ := strconv.Atoi(m[1]) // son cifras: lo dice la expresión
	k, _ := strconv.Atoi(m[2])
	c := Correccion{Brillo: b, Contraste: k, Color: m[3]}
	return c, c != Correccion{} && max(b, -b) <= 100 && max(k, -k) <= 100
}

// String es como se guarda; "" si no corrige nada.
func (c Correccion) String() string {
	c.Brillo, c.Contraste = min(max(c.Brillo, -100), 100), min(max(c.Contraste, -100), 100)
	if c == (Correccion{}) {
		return ""
	}
	return strings.TrimSpace(strconv.Itoa(c.Brillo) + " " + strconv.Itoa(c.Contraste) + " " + c.Color)
}

// SanearCorreccion es su texto tal como se guarda; "" si no corrige nada.
func SanearCorreccion(s string) string {
	if c, ok := LeerCorreccion(s); ok {
		return c.String()
	}
	return ""
}

// pendiente es la de su contraste: a 100 no llega a ser un escalón.
func (c Correccion) pendiente() float64 {
	if c.Contraste >= 0 {
		return 100 / math.Max(1, float64(100-c.Contraste))
	}
	return float64(100+c.Contraste) / 100
}

// FiltroDe es su `filter` de CSS, que en Docus se guarda con la imagen; "" si no corrige nada.
// `brightness` multiplica y `contrast` gira alrededor del medio: las dos juntas dan cualquier recta.
// Para aclarar se hace del revés, entre dos `invert`, y así ningún paso recorta antes de tiempo.
func FiltroDe(s string) string {
	c, ok := LeerCorreccion(s)
	if !ok {
		return ""
	}
	n4 := func(v float64) string {
		return strconv.FormatFloat(numfmt.RedondearJS(float64(v*10000))/10000, 'f', -1, 64)
	}
	var pasos []string
	if c.Color != "" {
		pasos = append(pasos, map[string]string{"gray": "grayscale(1)", "sepia": "sepia(1)", "mono": "grayscale(1) contrast(1000)"}[c.Color])
	}
	k := c.pendiente()
	n := k + math.Abs(float64(c.Brillo))/50
	recta := "brightness(" + n4(k/n) + ") contrast(" + n4(n) + ")"
	switch {
	case c.Brillo > 0:
		pasos = append(pasos, "invert(1) "+recta+" invert(1)")
	case c.Brillo < 0:
		pasos = append(pasos, recta)
	case c.Contraste != 0:
		pasos = append(pasos, "contrast("+n4(k)+")")
	}
	return strings.Join(pasos, " ")
}

func enByte(v float64) uint8 { return uint8(min(255, max(0, numfmt.RedondearJS(v)))) }

// Pixel es un color corregido.
func (c Correccion) Pixel(r, g, b uint8) (r1, g1, b1 uint8) { return c.pintor()(r, g, b) }

// pintor es la corrección preparada para muchos píxeles: la luz va en una tabla.
func (c Correccion) pintor() func(r, g, b uint8) (r1, g1, b1 uint8) {
	var luz [256]uint8
	k := c.pendiente()
	for v := range luz {
		luz[v] = enByte(float64((float64(v)-127.5)*k) + 127.5 + float64(float64(c.Brillo)*2.55))
	}
	suma := func(r, g, b uint8, x, y, z float64) uint8 {
		return enByte(float64(x*float64(r)) + float64(y*float64(g)) + float64(z*float64(b)))
	}
	return func(r, g, b uint8) (r1, g1, b1 uint8) {
		switch c.Color {
		case "sepia":
			r, g, b = suma(r, g, b, 0.393, 0.769, 0.189), suma(r, g, b, 0.349, 0.686, 0.168), suma(r, g, b, 0.272, 0.534, 0.131)
		case "gray", "mono":
			gris := suma(r, g, b, 0.2126, 0.7152, 0.0722)
			if c.Color == "mono" {
				gris = map[bool]uint8{true: 255}[gris >= 128]
			}
			r, g, b = gris, gris, gris
		}
		return luz[r], luz[g], luz[b]
	}
}

// Corregir es la imagen corregida, en un mapa suyo.
func (c Correccion) Corregir(img image.Image) *image.NRGBA {
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	pinta := c.pintor()
	for i := 0; i+3 < len(out.Pix); i += 4 {
		p := out.Pix[i : i+3 : i+3]
		p[0], p[1], p[2] = pinta(p[0], p[1], p[2])
	}
	return out
}
