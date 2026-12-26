// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La croma de un JPEG y su paso a RGB, con las cuentas de libjpeg.
//
// Un JPEG en color suele llevar la croma a la mitad de resolución (4:2:0, 4:2:2
// o, girado, 4:4:0). image/jpeg la entrega así, en planos, y quien pide un color
// repite la muestra más cercana: en el borde de algo rojo sobre blanco queda un
// diente de dos píxeles. libjpeg, la que lleva PDFium, la amplía pesando la
// muestra propia por tres y la vecina por una, y el borde sale liso.
//
// También la conversión a RGB redondea distinto en las dos, en un nivel. Aquí se
// hace como libjpeg, y lo que se pinta de un JPEG en 4:4:4 difiere de PDFium
// solo en lo que redondea la IDCT de Go.
package pdf

import "image"

// planoJPEG es una componente a su resolución: ancho × alto muestras de verdad,
// sin contar el relleno, y cuántos píxeles de la imagen cubre cada una.
type planoJPEG struct {
	pix         []byte
	paso        int
	ancho, alto int
	fx, fy      int
}

// suaviza dice si libjpeg interpola al ampliar: solo a la mitad, y en horizontal
// solo con más de dos muestras de ancho. Lo demás lo repite.
func (p *planoJPEG) suaviza() bool {
	return p.fx <= 2 && p.fy <= 2 && (p.fx == 1 || p.ancho > 2)
}

// fila devuelve las columnas [x0, x1) de la fila y de la imagen, ampliadas. Usa
// buf, que debe tener sitio para x1-x0+2·fx muestras.
func (p *planoJPEG) fila(buf []byte, x0, x1, y int) []byte {
	cy := y / p.fy
	propia := p.pix[cy*p.paso:][:p.ancho]
	if p.fx == 1 && p.fy == 1 {
		return propia[x0:x1]
	}
	if !p.suaviza() {
		buf = buf[:x1-x0]
		for x := x0; x < x1; x++ {
			buf[x-x0] = propia[x/p.fx]
		}
		return buf
	}
	// La fila vecina: la de arriba en la primera de las dos que cubre la
	// muestra y la de abajo en la segunda. En los bordes, ella misma.
	vecina := propia
	abajo := p.fy == 2 && y&1 == 1
	if p.fy == 2 {
		v := cy - 1
		if abajo {
			v = cy + 1
		}
		vecina = p.pix[min(max(v, 0), p.alto-1)*p.paso:][:p.ancho]
	}
	switch {
	case p.fx == 1:
		// h1v2: 3 de la propia y 1 de la vecina.
		medio := 1
		if abajo {
			medio = 2
		}
		buf = buf[:x1-x0]
		for i := range buf {
			buf[i] = byte((3*int(propia[x0+i]) + int(vecina[x0+i]) + medio) >> 2) //nolint:gosec // G115: media de bytes
		}
		return buf
	case p.fy == 1:
		i0, i1 := x0/2, (x1+1)/2
		ant, act := int(propia[max(i0-1, 0)]), int(propia[i0])
		for i := i0; i < i1; i++ {
			sig := int(propia[min(i+1, p.ancho-1)])
			d := buf[2*(i-i0):][:2]
			d[0], d[1] = byte((3*act+ant+1)>>2), byte((3*act+sig+2)>>2) //nolint:gosec // G115: media de bytes
			ant, act = act, sig
		}
		return buf[x0-2*i0 : x1-2*i0]
	default:
		suma := func(i int) int { return 3*int(propia[i]) + int(vecina[i]) }
		i0, i1 := x0/2, (x1+1)/2
		ant, act := suma(max(i0-1, 0)), suma(i0)
		for i := i0; i < i1; i++ {
			sig := suma(min(i+1, p.ancho-1))
			d := buf[2*(i-i0):][:2]
			d[0], d[1] = byte((3*act+ant+8)>>4), byte((3*act+sig+7)>>4) //nolint:gosec // G115: media de bytes
			ant, act = act, sig
		}
		return buf[x0-2*i0 : x1-2*i0]
	}
}

// filasJPEG lee en RGB las filas de un JPEG en color.
type filasJPEG struct {
	m            *image.YCbCr
	cb, cr       planoJPEG
	origen       image.Point // el del primer píxel que cubre la primera muestra de croma
	bufCb, bufCr []byte
}

// filasDeJPEG prepara la lectura de m.
func filasDeJPEG(m *image.YCbCr) *filasJPEG {
	fx, fy, _ := factoresDeCroma(m.SubsampleRatio)
	// Un trozo de una imagen puede empezar a mitad de una muestra de croma.
	o := image.Pt(m.Rect.Min.X/fx*fx, m.Rect.Min.Y/fy*fy)
	ancho, alto := ceilDiv(m.Rect.Max.X-o.X, fx), ceilDiv(m.Rect.Max.Y-o.Y, fy)
	n := m.Rect.Dx() + 2*fx
	return &filasJPEG{
		m: m, origen: o, bufCb: make([]byte, n), bufCr: make([]byte, n),
		cb: planoJPEG{pix: m.Cb, paso: m.CStride, ancho: ancho, alto: alto, fx: fx, fy: fy},
		cr: planoJPEG{pix: m.Cr, paso: m.CStride, ancho: ancho, alto: alto, fx: fx, fy: fy},
	}
}

// planos da la luma y la croma, a la resolución de la imagen, de las columnas
// [x0, x1) de una fila. Valen hasta la siguiente llamada.
func (f *filasJPEG) planos(x0, x1, y int) (luma, cb, cr []byte) {
	luma = f.m.Y[f.m.YOffset(x0, y):][:x1-x0]
	x0, x1, y = x0-f.origen.X, x1-f.origen.X, y-f.origen.Y
	return luma, f.cb.fila(f.bufCb, x0, x1, y), f.cr.fila(f.bufCr, x0, x1, y)
}

// rgbDeYCC pasa un color a RGB como libjpeg (jdcolor), que redondea cada término
// de la croma por su lado.
func rgbDeYCC(y, cb, cr byte) (r, g, b byte) {
	l, u, v := int(y), int(cb)-128, int(cr)-128
	return acotarByte(l + (91881*v+1<<15)>>16),
		acotarByte(l + (-22554*u-46802*v+1<<15)>>16),
		acotarByte(l + (116130*u+1<<15)>>16)
}

func acotarByte(v int) byte { return byte(min(max(v, 0), 255)) }

// rgba deja en dst, en RGBA, las columnas [x0, x1) de una fila.
func (f *filasJPEG) rgba(dst []byte, x0, x1, y int) {
	luma, cb, cr := f.planos(x0, x1, y)
	cb, cr = cb[:len(luma)], cr[:len(luma)]
	for i, v := range luma {
		p := dst[4*i : 4*i+4 : 4*i+4]
		p[0], p[1], p[2] = rgbDeYCC(v, cb[i], cr[i])
		p[3] = 255
	}
}

// trozoRGBA pasa a RGBA el trozo r de un JPEG, en sus coordenadas.
func trozoRGBA(m *image.YCbCr, r image.Rectangle) *image.RGBA {
	r = r.Intersect(m.Rect)
	out := image.NewRGBA(r)
	f := filasDeJPEG(m)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		f.rgba(out.Pix[(y-r.Min.Y)*out.Stride:], r.Min.X, r.Max.X, y)
	}
	return out
}
