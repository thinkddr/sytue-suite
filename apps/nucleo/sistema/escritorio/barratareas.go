// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"
	"sync/atomic"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// # Lo que se pinta en el botón de la barra de tareas de Windows
//
// Windows no pone números: pone un icono pequeño encima del de la app, y hay que darlo ya
// dibujado. Aquí está el dibujo y los bytes que entiende, sin etiqueta de sistema para que
// se prueben en cualquiera; quien se los da es barratareas_windows.go.

var (
	// fondoInsignia es el rojo de los avisos: se ve sobre una barra clara y sobre una
	// oscura, y las cifras se leen encima.
	fondoInsignia = color.NRGBA{R: 0xC8, G: 0x1E, B: 0x1E, A: 0xFF}
	tintaInsignia = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
)

// textoInsignia es lo que cabe en dieciséis píxeles; vacío, sin insignia.
func textoInsignia(n int) string {
	switch {
	case n <= 0:
		return ""
	case n > 9:
		return "9+"
	}
	return strconv.Itoa(n)
}

// El archivo tipográfico es inmutable. Cada repintado crea su propia cara
// al tamaño actual del icono y comparte el análisis de la fuente.
var fuenteInsignia = sync.OnceValues(func() (*opentype.Font, error) { return opentype.Parse(gobold.TTF) })

// dibujarInsignia es el círculo con su número, de `lado` píxeles; nil si no hay nada que
// contar.
func dibujarInsignia(n, lado int) image.Image {
	texto := textoInsignia(n)
	if texto == "" || lado <= 0 {
		return nil
	}
	img := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	r := float64(lado) / 2
	for y := range lado {
		for x := range lado {
			// Lo que el borde cubre de cada píxel, para que no salga dentado.
			d := r - math.Hypot(float64(x)+0.5-r, float64(y)+0.5-r)
			c := fondoInsignia
			c.A = uint8(255 * min(max(d+0.5, 0), 1))
			img.SetNRGBA(x, y, c)
		}
	}
	letra, err := fuenteInsignia()
	if err != nil {
		return img
	}
	talla := 0.78
	if len(texto) > 1 {
		talla = 0.6
	}
	cara, err := opentype.NewFace(letra, &opentype.FaceOptions{Size: talla * float64(lado), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return img
	}
	defer func() { _ = cara.Close() }()
	caja, _ := font.BoundString(cara, texto)
	centro := fixed.I(lado) / 2
	(&font.Drawer{Dst: img, Src: image.NewUniform(tintaInsignia), Face: cara, Dot: fixed.Point26_6{
		X: centro - (caja.Min.X+caja.Max.X)/2,
		Y: centro - (caja.Min.Y+caja.Max.Y)/2,
	}}).DrawString(texto)
	return img
}

// iconoRecurso son los bytes de un icono como los guarda un ejecutable (el recurso RT_ICON):
// la cabecera de mapa de bits con el alto DOBLE, los píxeles en BGRA de abajo arriba y la
// máscara de antes, vacía, porque la transparencia ya va en el alfa.
func iconoRecurso(img image.Image) []byte {
	const cabecera = 40 // BITMAPINFOHEADER
	b := img.Bounds()
	ancho, alto := b.Dx(), b.Dy()
	fila := (ancho + 31) / 32 * 4 // la máscara va a un bit por píxel, en filas de 32
	datos := make([]byte, cabecera, cabecera+alto*(ancho*4+fila))
	binary.LittleEndian.PutUint32(datos[0:], cabecera)
	binary.LittleEndian.PutUint32(datos[4:], uint32(ancho))  //nolint:gosec // G115: un icono son decenas de píxeles
	binary.LittleEndian.PutUint32(datos[8:], uint32(2*alto)) //nolint:gosec // G115: lo mismo
	binary.LittleEndian.PutUint16(datos[12:], 1)             // un plano
	binary.LittleEndian.PutUint16(datos[14:], 32)            // bits por píxel
	for y := b.Max.Y - 1; y >= b.Min.Y; y-- {
		for x := b.Min.X; x < b.Max.X; x++ {
			c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			datos = append(datos, c.B, c.G, c.R, c.A)
		}
	}
	return append(datos, make([]byte, alto*fila)...)
}

// describir es cómo se le dice el número a quien no ve el icono ([DescribirInsignia]).
var describir atomic.Pointer[func(n int) string]

// DescribirInsignia dice cómo se LEE el número del icono, ya traducido, para el lector de
// pantalla de Windows, que es el único sistema que lo pide aparte. Sin ella se lee la cifra.
func DescribirInsignia(f func(n int) string) { describir.Store(&f) }

// descripcionInsignia es lo que se lee; vacía, sin insignia.
func descripcionInsignia(n int) string {
	if n <= 0 {
		return ""
	}
	if f := describir.Load(); f != nil && *f != nil {
		return (*f)(n)
	}
	return strconv.Itoa(n)
}
