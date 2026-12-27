// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/jpeg"
	"math"
)

// «Imprimir como imagen»: para la impresora que cambia una letra o se deja un dibujo.
const (
	// densidadEnPapel son 300 píxeles por pulgada; si con ellos no caben todas las páginas, van a
	// menos, y por debajo de la mitad ya no se hace.
	densidadEnPapel       = 300.0 / 72
	densidadMinimaEnPapel = densidadEnPapel / 2
)

// ComoImagenParaImprimirPDF es ParaImprimirPDF con cada página pintada por el motor: una imagen de
// su mismo tamaño.
func ComoImagenParaImprimirPDF(doc *PDFDoc, elegidas []int, ver QueSeImprime) ([]byte, error) {
	return ComoImagenParaImprimirConOpcionesPDF(doc, elegidas, OpcionesImprimir{Ver: ver})
}

// ComoImagenParaImprimirConOpcionesPDF pinta cada página elegida como imagen de su mismo tamaño,
// aplicando opcionalmente marcas de corte y sangrado y simulación de sobreimpresión CMYK/tintas.
func ComoImagenParaImprimirConOpcionesPDF(doc *PDFDoc, elegidas []int, op OpcionesImprimir) ([]byte, error) {
	if !finitos(op.Sangrado) || op.Sangrado < 0 || op.Sangrado > maxSangre {
		return nil, inputError(fmt.Sprintf("%q must be a number from 0 to %g.", "sangrado", float64(maxSangre)))
	}
	doc = doc.Vista()
	elegidas = todasSiNada(doc, elegidas)
	fuente, paginas, ver := doc, elegidas, op.Ver
	if op.Marcas || op.Sangrado > 0 {
		marcadas, err := ParaImprimirConOpcionesPDF(doc, elegidas, OpcionesImprimir{
			Ver: op.Ver, Marcas: op.Marcas, Sangrado: op.Sangrado,
		})
		if err != nil {
			return nil, err
		}
		fuente, err = doc.releer(marcadas)
		if err != nil {
			return nil, err
		}
		paginas = make([]int, fuente.NumPaginas())
		for i := range paginas {
			paginas[i] = i
		}
		ver = ""
	}
	area := 0.0
	for _, i := range paginas {
		p, err := fuente.Pagina(i)
		if err != nil {
			return nil, err
		}
		area += p.Ancho * p.Alto
	}
	densidad, err := densidadPara(area)
	if err != nil {
		return nil, err
	}
	e := NuevoEnsambladorPDF()
	bytesEscritos := 0
	for _, i := range paginas {
		p, err := fuente.Pagina(i)
		if err != nil {
			return nil, err
		}
		img, err := fuente.RenderizarPaginaRGBA(i, OpcionesRender{
			Escala: densidad, Ver: ver, Sobreimpresion: op.Sobreimpresion,
		})
		if err != nil {
			return nil, err
		}
		imagen := imagenDeHoja(img)
		if bytesEscritos += len(imagen.flujo); bytesEscritos > maxBytesDeImagenes {
			return nil, ErrImagenesDeMas
		}
		num := e.reservar()
		e.cuerpos[num-1] = imagen
		e.paginaConImagen(num, matriz{p.Ancho, 0, 0, p.Alto, 0, 0}, p.Ancho, p.Alto)
		if op.Marcas || op.Sangrado > 0 {
			copiarCajasDeCorteEnImagen(e, fuente, p)
		}
	}
	return e.Bytes()
}

// copiarCajasDeCorteEnImagen traslada /TrimBox y /BleedBox de la página origen al espacio
// [0, 0, p.Ancho, p.Alto] de la hoja rasterizada.
func copiarCajasDeCorteEnImagen(e *PDFEnsamblador, fuente *PDFDoc, p PDFPagina) {
	if len(e.paginas) == 0 {
		return
	}
	numPag := e.paginas[len(e.paginas)-1]
	dict, ok := e.cuerpos[numPag-1].valor.(pdfDict)
	if !ok {
		return
	}
	m := matrizBase(p)
	for _, k := range []pdfName{"TrimBox", "BleedBox"} {
		if c, ok := fuente.cajaDe(p.dict[k]); ok {
			v := rectEn(m, c)
			dict[k] = arrayDeCaja([4]float64{v[0], p.Alto - v[3], v[2], p.Alto - v[1]})
		}
	}
}

// densidadPara son los píxeles por punto a que se pinta esa superficie, en puntos cuadrados.
func densidadPara(area float64) (float64, error) {
	densidad := min(densidadEnPapel, math.Sqrt(maxPixelesDeExportar/area))
	if densidad < densidadMinimaEnPapel {
		return 0, ErrImagenesDeMas
	}
	return densidad, nil
}

// imagenDeHoja es una página pintada, que es opaca, como imagen de un PDF: en gris si no lleva
// color, y en JPEG si pesa mucho y le compensa —la que lleva fotos—.
func imagenDeHoja(img *image.RGBA) objetoSalida {
	b := img.Bounds()
	dict := pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Image"),
		"Width": int64(b.Dx()), "Height": int64(b.Dy()),
		"BitsPerComponent": int64(8), "ColorSpace": pdfName("DeviceRGB"), "Filter": pdfName("FlateDecode"),
	}
	muestras, enColor := muestrasDeHoja(img)
	if !enColor {
		dict["ColorSpace"] = pdfName("DeviceGray")
	}
	var buf bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&buf, zlib.BestSpeed)
	_, _ = zw.Write(muestras)
	_ = zw.Close()
	if buf.Len() >= maxPNGDelMapa {
		var foto image.Image = img
		if !enColor {
			foto = &image.Gray{Pix: muestras, Stride: b.Dx(), Rect: image.Rect(0, 0, b.Dx(), b.Dy())}
		}
		var j bytes.Buffer
		if err := jpeg.Encode(&j, foto, &jpeg.Options{Quality: 92}); err == nil && j.Len() <= buf.Len()/2 {
			dict["Filter"], buf = pdfName("DCTDecode"), j
		}
	}
	return objetoSalida{valor: dict, flujo: buf.Bytes(), esFlujo: true}
}

// muestrasDeHoja son sus muestras, una por píxel si es gris y tres si no.
func muestrasDeHoja(img *image.RGBA) (muestras []byte, enColor bool) {
	b := img.Bounds()
	fila := func(y int) []byte { return img.Pix[img.PixOffset(b.Min.X, y):][:4*b.Dx()] }
	for y := b.Min.Y; y < b.Max.Y && !enColor; y++ {
		for f := fila(y); len(f) > 0; f = f[4:] {
			if f[0] != f[1] || f[1] != f[2] {
				enColor = true
				break
			}
		}
	}
	por := 1
	if enColor {
		por = 3
	}
	muestras = make([]byte, 0, por*b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for f := fila(y); len(f) > 0; f = f[4:] {
			muestras = append(muestras, f[:por]...)
		}
	}
	return muestras, enColor
}
