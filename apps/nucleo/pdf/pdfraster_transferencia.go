// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Funciones de transferencia del estado gráfico en la salida PNG (§10.5).
//
// Un `gs` con /TR (o /TR2, que manda si están los dos) cambia cada componente
// del color YA en el espacio del dispositivo, justo antes de pintarlo: una
// función para todos o un array de cuatro, una por componente (rojo, verde,
// azul y gris). PDF 2.0 las da por desaconsejadas, pero Foxit, Poppler y pdf.js
// las aplican, y sin ellas salía el original de un negativo o de una corrección
// de gamma (`transfer_maps.pdf` y `perf_structure_transfer_functions.pdf` de
// pdf.js).
//
// Cómo: cada función se convierte una vez en una tabla de 256 valores, y la
// operación se pinta en una capa transparente (`pdfraster_mezcla.go`) cuyos
// píxeles pasan por la tabla antes de componerse. Así vale lo mismo para un
// relleno que para un degradado o un patrón, sin tocar ninguno.
//
// Una imagen se transforma antes, muestra a muestra: hay quien guarda en ella el número de cada
// color y pone los colores en la función (issue6931_reduced.pdf de pdf.js), y la media de dos
// números, al reducirla, es otro color cualquiera.
//
// Solo en PNG, como las máscaras suaves: en SVG pediría un filtro por
// operación, y ahí se sigue ignorando.
package pdf

import (
	"image"
	"image/draw"
)

// tablaTransferencia es la función de transferencia de cada canal (R, G, B)
// convertida en tabla.
type tablaTransferencia [3][256]byte

// maxTransferenciasGuardadas acota la caché de tablas de una página.
const maxTransferenciasGuardadas = 32

// transferencia lee /TR o /TR2. Devuelve nil si no cambia nada: /Identity,
// /Default (la del dispositivo, que es la identidad) o una función que da lo
// mismo que recibe; así un documento que pone `/TR2 /Default` en todos sus
// estados, como hace Distiller, no paga ninguna capa.
func (l *lienzo) transferencia(v pdfObj) *tablaTransferencia {
	clave := refClave(v)
	if t, ok := l.transferencias[clave]; ok && clave != "" {
		return t
	}
	t := l.construirTransferencia(l.d.resolver(v))
	if clave != "" && len(l.transferencias) < maxTransferenciasGuardadas {
		if l.transferencias == nil {
			l.transferencias = map[string]*tablaTransferencia{}
		}
		l.transferencias[clave] = t
	}
	return t
}

func (l *lienzo) construirTransferencia(v pdfObj) *tablaTransferencia {
	var t tablaTransferencia
	switch x := v.(type) {
	case pdfArray:
		// Una por componente: las tres primeras son las del rojo, el verde y el
		// azul de un dispositivo RGB. La cuarta (gris) no tiene canal propio.
		if len(x) < 3 {
			return nil
		}
		for k := range 3 {
			// En tintas, cada plancha tiene la suya; las directas se quedan como están.
			cual := k
			if l.tintas != nil {
				cual = l.tintas.canal[k]
			}
			if cual >= 0 && cual < min(len(x), primeraDirecta) {
				t[k] = l.canalDeTransferencia(x[cual])
			} else {
				t[k] = l.canalDeTransferencia(nil)
			}
		}
	default:
		t[0] = l.canalDeTransferencia(x)
		t[1], t[2] = t[0], t[0]
	}
	for k := range 3 {
		for i, b := range t[k] {
			if int(b) != i {
				return &t
			}
		}
	}
	return nil
}

// canalDeTransferencia convierte una función en tabla. Un nombre (/Identity) o
// algo que no es una función deja el canal como está.
func (l *lienzo) canalDeTransferencia(o pdfObj) [256]byte {
	if tabla := l.transferenciaDeMascara(o); tabla != nil {
		return *tabla
	}
	var t [256]byte
	for i := range t {
		t[i] = byte(i)
	}
	return t
}

// transferirCapa pasa por la tabla lo pintado en la capa abierta. La capa está
// premultiplicada: el color se divide por el alfa, se transforma y se vuelve a
// multiplicar, para que los bordes suavizados no cambien de tono.
func (r *rasterizador) transferirCapa(t *tablaTransferencia) {
	if t == nil || len(r.niveles) == 0 {
		return
	}
	n := r.niveles[len(r.niveles)-1]
	zona := n.sucio.Intersect(n.capa.Rect)
	if zona.Empty() {
		return
	}
	transferirPixeles(n.capa, zona, t)
}

func transferirPixeles(capa *image.RGBA, zona image.Rectangle, t *tablaTransferencia) {
	w := zona.Dx()
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		i := capa.PixOffset(zona.Min.X, y)
		fila := capa.Pix[i : i+4*w]
		for o := 0; o < len(fila); o += 4 {
			a := uint32(fila[o+3])
			switch a {
			case 0:
			case 255:
				fila[o], fila[o+1], fila[o+2] = t[0][fila[o]], t[1][fila[o+1]], t[2][fila[o+2]]
			default:
				for k := range 3 {
					c := min(255, (uint32(fila[o+k])*255+a/2)/a)
					fila[o+k] = byte((uint32(t[k][c])*a + 127) / 255) //nolint:gosec // G115: t ≤ 255 y a ≤ 255, el cociente no pasa de 255
				}
			}
		}
	}
}

// enImagen es la imagen con cada muestra pasada por la tabla.
func (t *tablaTransferencia) enImagen(img image.Image) image.Image {
	out := image.NewNRGBA(img.Bounds())
	draw.Draw(out, out.Rect, img, out.Rect.Min, draw.Src)
	for i := 0; i+3 < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2] = t[0][out.Pix[i]], t[1][out.Pix[i+1]], t[2][out.Pix[i+2]]
	}
	return out
}

// reparte dice si la tabla no sube ni baja de seguido: no corrige un tono, reparte colores a
// números sueltos.
func (t *tablaTransferencia) reparte() bool {
	if t == nil {
		return false
	}
	for k := range t {
		sube, baja := false, false
		for i := 1; i < 256; i++ {
			sube = sube || t[k][i] > t[k][i-1]
			baja = baja || t[k][i] < t[k][i-1]
		}
		if sube && baja {
			return true
		}
	}
	return false
}
