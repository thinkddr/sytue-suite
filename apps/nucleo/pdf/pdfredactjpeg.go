// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Censura de un JPEG que no cabe como RGBA, sobre los PLANOS que deja el
// decodificador.
//
// Un escaneo A4 en color a 600 ppp son 35 Mpx: 139 MiB como RGBA, por encima del
// tope de una imagen, y 52 MiB como lo que da el decodificador de un JPEG 4:2:0
// —un plano de luma a resolución completa y dos de croma a un cuarto—. Se censura
// ahí, sin pasar nunca por RGBA: la luma de los píxeles de la zona se pone al
// valor del negro, y la croma de TODA muestra que cubra algún píxel de la zona, al
// neutro. Una muestra de croma a caballo del borde se lleva consigo el color de
// uno o dos píxeles de fuera, que se quedan en su gris: es lo que cuesta que no
// sobreviva el color de dentro.
//
// La imagen se vuelve a codificar ENTERA como JPEG, igual que el camino de
// siempre devuelve con pérdida lo que llegó con pérdida, y sustituye a la
// original: de la zona no queda nada que no sea el negro que se escribió.
//
// Solo pasan los JPEG que este decodificador da como planos: de 8 bits, en gris o
// en YCbCr con un submuestreo de los corrientes. RGB a pelo, CMYK, aritméticos o
// sin pérdida siguen negándose por tamaño, como antes.
package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
)

// cabeceraJPEG es lo que hace falta saber de un JPEG para reservar su memoria
// antes de decodificarlo.
type cabeceraJPEG struct {
	ancho, alto int
	comps       int
	progresivo  bool
	h, v        [3]int // muestreo de cada componente
	rgb         bool   // tres componentes guardadas como RGB y no como YCbCr
}

// lecturaJPEG es lo que se va sabiendo al recorrer los marcadores.
type lecturaJPEG struct {
	cab          cabeceraJPEG
	jfif, adobe  bool
	transformada byte // la del segmento de Adobe
	ids          [3]byte
}

// leerCabeceraJPEG recorre los marcadores hasta el primer SOS. false si el JPEG
// no es de los que se censuran por planos.
func leerCabeceraJPEG(d []byte) (cabeceraJPEG, bool) {
	var l lecturaJPEG
	if len(d) < 4 || d[0] != 0xFF || d[1] != 0xD8 {
		return l.cab, false
	}
	for i := 2; i+4 <= len(d); {
		if d[i] != 0xFF {
			return l.cab, false
		}
		m := d[i+1]
		if m == 0xFF {
			i++ // relleno entre marcadores
			continue
		}
		n := int(d[i+2])<<8 | int(d[i+3])
		if n < 2 || i+2+n > len(d) {
			return l.cab, false
		}
		if fin, ok := l.segmento(m, d[i+4:i+2+n]); fin || !ok {
			return l.cab, fin && ok
		}
		i += 2 + n
	}
	return l.cab, false
}

// segmento interpreta el segmento del marcador `m`. fin = era el SOS.
func (l *lecturaJPEG) segmento(m byte, seg []byte) (fin, ok bool) {
	switch {
	case m == 0xE0 && bytes.HasPrefix(seg, []byte("JFIF\x00")):
		l.jfif = true
	case m == 0xEE && len(seg) >= 12 && bytes.HasPrefix(seg, []byte("Adobe")):
		l.adobe, l.transformada = true, seg[11]
	case m == 0xC0 || m == 0xC1 || m == 0xC2:
		return false, l.cab.leerSOF(seg, m == 0xC2, &l.ids)
	case sofNoLeido(m):
		return false, false
	case m == 0xDA:
		l.cab.rgb = l.cab.comps == 3 && l.esRGB()
		return true, l.cab.comps > 0
	}
	return false, true
}

// sofNoLeido dice si `m` es un SOF que el decodificador no lee: sin pérdida,
// jerárquico o aritmético (los C4, C8 y CC son otros marcadores).
func sofNoLeido(m byte) bool {
	return m >= 0xC3 && m <= 0xCF && m != 0xC4 && m != 0xC8 && m != 0xCC
}

// esRGB dice si tres componentes van en RGB, como lo decide el decodificador:
// JFIF es YCbCr; si no, Adobe con transformación 0 o componentes llamadas R, G y
// B son RGB.
func (l *lecturaJPEG) esRGB() bool {
	if l.jfif {
		return false
	}
	return (l.adobe && l.transformada == 0) || (l.ids[0] == 'R' && l.ids[1] == 'G' && l.ids[2] == 'B')
}

// leerSOF lee el tamaño y las componentes de un SOF de 8 bits.
func (c *cabeceraJPEG) leerSOF(seg []byte, progresivo bool, ids *[3]byte) bool {
	if len(seg) < 6 || seg[0] != 8 {
		return false
	}
	c.alto, c.ancho = int(seg[1])<<8|int(seg[2]), int(seg[3])<<8|int(seg[4])
	c.comps, c.progresivo = int(seg[5]), progresivo
	if c.ancho == 0 || c.alto == 0 || (c.comps != 1 && c.comps != 3) || len(seg) < 6+3*c.comps {
		return false
	}
	for k := 0; k < c.comps; k++ {
		ids[k] = seg[6+3*k]
		c.h[k], c.v[k] = int(seg[7+3*k]>>4), int(seg[7+3*k]&15)
		if c.h[k] < 1 || c.h[k] > 4 || c.v[k] < 1 || c.v[k] > 4 {
			return false
		}
	}
	return true
}

// bytesAlDecodificar es lo que reserva el decodificador para los planos —con el
// relleno hasta el bloque entero— y, en un progresivo, para los coeficientes, que
// guarda a cuatro bytes por muestra entre pasadas. false si el submuestreo no es
// de los que el decodificador da como planos.
func (c cabeceraJPEG) bytesAlDecodificar() (int, bool) {
	if c.comps == 1 {
		luma := (c.ancho + 7) / 8 * 8 * ((c.alto + 7) / 8 * 8)
		if c.progresivo {
			return 5 * luma, true
		}
		return luma, true
	}
	hmax, vmax := max(c.h[0], c.h[1], c.h[2]), max(c.v[0], c.v[1], c.v[2])
	if c.h[1] != c.h[2] || c.v[1] != c.v[2] || c.h[0] != hmax || c.v[0] != vmax ||
		hmax%c.h[1] != 0 || vmax%c.v[1] != 0 {
		return 0, false
	}
	if _, _, ok := factoresDeCroma(submuestreoDe(hmax/c.h[1], vmax/c.v[1])); !ok {
		return 0, false
	}
	mxx, myy := (c.ancho+8*hmax-1)/(8*hmax), (c.alto+8*vmax-1)/(8*vmax)
	luma := 8 * hmax * mxx * 8 * vmax * myy
	total := luma + 2*luma/(hmax/c.h[1]*(vmax/c.v[1]))
	if c.progresivo {
		total *= 5
	}
	return total, true
}

// submuestreoDe da la proporción de croma de unos factores, o una que
// factoresDeCroma no admite.
func submuestreoDe(fx, fy int) image.YCbCrSubsampleRatio {
	for _, r := range []image.YCbCrSubsampleRatio{
		image.YCbCrSubsampleRatio444, image.YCbCrSubsampleRatio422, image.YCbCrSubsampleRatio420,
		image.YCbCrSubsampleRatio440, image.YCbCrSubsampleRatio411, image.YCbCrSubsampleRatio410,
	} {
		if x, y, _ := factoresDeCroma(r); x == fx && y == fy {
			return r
		}
	}
	return -1
}

// factoresDeCroma dice cuántos píxeles, en horizontal y en vertical, cubre una
// muestra de croma.
func factoresDeCroma(r image.YCbCrSubsampleRatio) (int, int, bool) {
	switch r {
	case image.YCbCrSubsampleRatio444:
		return 1, 1, true
	case image.YCbCrSubsampleRatio422:
		return 2, 1, true
	case image.YCbCrSubsampleRatio420:
		return 2, 2, true
	case image.YCbCrSubsampleRatio440:
		return 1, 2, true
	case image.YCbCrSubsampleRatio411:
		return 4, 1, true
	case image.YCbCrSubsampleRatio410:
		return 4, 2, true
	}
	return 0, 0, false
}

// jpegPorPlanos censura un JPEG grande sobre sus planos. errSinMuestras si no es
// un JPEG de los que pasan por aquí; quien llama vuelve a su negativa.
func (c *censor) jpegPorPlanos(l *lienzo, st *pdfStream, ctm matrizPDF, nombre pdfName, base pdfDict,
) (*xobjNuevo, error) {
	datos, terminal, err := c.doc.datosDeFlujoHasta(st)
	if err != nil {
		return nil, c.imagenIlegible(nombre, "no se puede leer: "+err.Error())
	}
	if terminal != "DCTDecode" && terminal != "DCT" {
		return nil, errSinMuestras
	}
	_, datos = jpegDesdeSOI(st, datos)
	cab, ok := leerCabeceraJPEG(datos)
	if !ok || cab.rgb {
		return nil, errSinMuestras
	}
	f, ok := c.formatoDeEspacio(l, st, 8)
	if !ok || f.nc != cab.comps || f.ec.clase == "Indexed" {
		return nil, errSinMuestras
	}
	ocupa, ok := cab.bytesAlDecodificar()
	if !ok {
		return nil, errSinMuestras
	}
	// La memoria se reserva con lo que dice la cabecera, ANTES de decodificar.
	if err := c.reservarMuestras(nombre, cab.ancho, cab.alto, ocupa); err != nil {
		return nil, err
	}
	img, err := jpeg.Decode(bytes.NewReader(datos))
	if err != nil || img.Bounds() != image.Rect(0, 0, cab.ancho, cab.alto) {
		return nil, c.imagenIlegible(nombre, "no se puede decodificar")
	}
	n, err := c.pintarZonaEnPlanos(img, ctm, muestraExtrema(f, false), nombre)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errNadaQueCensurar
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: calidadJPEGCensura}); err != nil {
		return nil, c.imagenIlegible(nombre, "no se pudo volver a codificar")
	}
	base["Width"], base["Height"] = int64(cab.ancho), int64(cab.alto)
	return c.sustitutaEnSuEspacio(l, st, ctm, nombre, base, f, "DCTDecode", buf.Bytes(), nil)
}

// pintarZonaEnPlanos escribe el negro en los planos de la imagen decodificada y
// devuelve cuántos píxeles de la zona ha pintado.
func (c *censor) pintarZonaEnPlanos(img image.Image, ctm matrizPDF, negro []uint32, nombre pdfName) (int, error) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	switch m := img.(type) {
	case *image.Gray:
		n, ok := c.pintarZonaEnMuestras(m.Pix, m.Stride, ctm, w, h, 1, 8, negro[:1])
		if !ok {
			return 0, c.imagenDemasiado(nombre, w, h)
		}
		return n, nil
	case *image.YCbCr:
		fx, fy, ok := factoresDeCroma(m.SubsampleRatio)
		if !ok || len(negro) < 3 {
			return 0, c.imagenIlegible(nombre, "no se puede decodificar")
		}
		y, cb, cr := color.RGBToYCbCr(uint8(negro[0]), uint8(negro[1]), uint8(negro[2])) //nolint:gosec // G115: muestras de 8 bits
		n, ok := c.pintarZonaEnMuestras(m.Y, m.YStride, ctm, w, h, 1, 8, []uint32{uint32(y)})
		if !ok {
			return 0, c.imagenDemasiado(nombre, w, h)
		}
		if n == 0 {
			return 0, nil
		}
		// La croma es una imagen de cw×ch muestras, cada una de fx×fy píxeles: la
		// misma colocación, estirada a lo que cubren (la última fila y columna
		// pueden salirse de la imagen). Una muestra se pinta si toca la zona, y lo
		// hace siempre que la toque alguno de sus píxeles.
		cw, ch := (w+fx-1)/fx, (h+fy-1)/fy
		sx, sy := float64(fx*cw)/float64(w), float64(fy*ch)/float64(h)
		croma := matrizPDF{sx, 0, 0, sy, 0, 1 - sy}.por(ctm)
		for _, p := range []struct {
			plano []byte
			v     uint8
		}{{m.Cb, cb}, {m.Cr, cr}} {
			if _, ok := c.pintarZonaEnMuestras(p.plano, m.CStride, croma, cw, ch, 1, 8, []uint32{uint32(p.v)}); !ok {
				return 0, c.imagenDemasiado(nombre, w, h)
			}
		}
		return n, nil
	}
	return 0, c.imagenIlegible(nombre, "no se puede decodificar")
}
