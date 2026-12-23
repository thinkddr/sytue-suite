// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Recompresión de las imágenes al comprimir un PDF.
//
// Se recomprimen las MUESTRAS, no los colores: lo que el JPEG nuevo guarda es lo
// mismo que guardaba la imagen, y su /ColorSpace y su /Decode se quedan como
// estaban. Así una hoja escaneada en gris sigue en gris, una tinta plana sigue
// siendo esa tinta y un perfil ICC sigue valiendo. Hasta 2026-12-21 se escribía
// siempre /DeviceRGB, y el JPEG en gris de un escáner no se veía en PDFium, que
// no pinta uno cuyas componentes no cuadran con su espacio.
package pdf

import (
	"bytes"
	"image"
	"image/jpeg"

	"golang.org/x/image/math/f64"
)

// ahorroMinimoImagen es lo que tiene que quedar de una imagen, en décimas, para
// cambiarla: recodificar pierde calidad, y por menos de un 10 % no compensa.
const ahorroMinimoImagen = 9

// minimoPixelesJPEG es el tamaño desde el que una imagen se pasa a JPEG: 100 ×
// 100. En un icono el JPEG se ve, y lo que ahorra es un kilobyte.
const minimoPixelesJPEG = 100 * 100

// recodificarImagen baja la resolución y recomprime una imagen a JPEG. Devuelve
// lo que cambia en su diccionario. false si se queda como está: porque no
// baja, o porque un JPEG la estropearía (ver muestrasParaJPEG).
func (a *ajustesCompresion) recodificarImagen(doc *PDFDoc, st *pdfStream) ([]byte, pdfDict, bool) {
	if a.mascaras[st.Num] {
		return nil, nil, false
	}
	l := &lienzo{d: doc, fuentes: map[string]*fuentePDF{}}
	img, espacio, ok := l.muestrasParaJPEG(st)
	if !ok {
		return nil, nil, false
	}
	calidad := calidadEquilibrada
	if a.nivel == CompresionFuerte {
		calidad = calidadFuerte
		// Una imagen no puede dibujarse más ancha que la página, así que todo lo
		// que pase de ese ancho a 150 ppp está sobremuestreado con seguridad.
		if maxPx := int(a.anchoMaxPuntos * resolucionObjetivo / 72); maxPx > 16 {
			img = reducir(img, maxPx)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: calidad}); err != nil {
		return nil, nil, false
	}
	if buf.Len()*10 >= len(st.Raw)*ahorroMinimoImagen {
		return nil, nil, false
	}
	b := img.Bounds()
	cambios := pdfDict{
		"Filter":           pdfName("DCTDecode"),
		"BitsPerComponent": int64(8),
		"Width":            int64(b.Dx()),
		"Height":           int64(b.Dy()),
	}
	if espacio != "" {
		cambios["ColorSpace"] = espacio
	}
	return buf.Bytes(), cambios, true
}

// muestrasParaJPEG da las muestras de una imagen como están guardadas, sin
// /Decode ni pasar por su espacio de color: *image.Gray si es de una
// componente, y en color si es de tres. `espacio` es el que hay que escribir
// cuando el diccionario no lo dice, en un JPEG 2000.
//
// false si no es para un JPEG:
//   - un estarcido o una imagen de menos de 8 bits por componente, que son
//     líneas y letra, y con un JPEG salen con halos y ocupan más;
//   - una paleta, cuyos índices no se pueden aproximar, o una clave de color en
//     /Mask, que compara valores exactos;
//   - tintas que no son gris ni RGB: el JPEG mezcla las tres componentes y
//     guarda la mitad de dos de ellas, y la función que las pasa a color puede
//     amplificar cualquier error. Una tinta sola que ya venía en JPEG sí;
//   - un CMYK, que el codificador de Go no escribe, y pasarlo a RGB cambiaría
//     las tintas de un documento de imprenta;
//   - una máscara suave dentro del JPEG 2000, o una con /Matte, que tiene que
//     medir lo mismo que la imagen;
//   - una dañada, que otro lector puede leer mejor.
func (l *lienzo) muestrasParaJPEG(st *pdfStream) (img image.Image, espacio pdfName, ok bool) {
	if esMascara(l, st.Dict) || !l.mascarasAdmitenJPEG(st.Dict) {
		return nil, "", false
	}
	datos, terminal, err := l.d.datosDeFlujoHasta(st)
	if err != nil || l.espacioDeImagenDesconocido(st.Dict, nil) {
		return nil, "", false
	}
	conEspacio := primeroDe(st.Dict, "ColorSpace", "CS") != nil
	if !conEspacio && terminal != "JPXDecode" {
		return nil, "", false
	}
	deJPEG := terminal == "DCTDecode" || terminal == "DCT"
	switch {
	case deJPEG:
		img, err = decodificarJPEGEstricto(datos)
		ancho, alto := l.tamanoImagen(st.Dict)
		ok = err == nil && img.Bounds() == image.Rect(0, 0, ancho, alto)
	case terminal == "JPXDecode":
		if st, datos, ok = l.jpxParaJPEG(st, datos); !ok {
			return nil, "", false
		}
		if !conEspacio {
			espacio, _ = st.Dict["ColorSpace"].(pdfName)
		}
		img, ok = l.muestrasSueltas(st, datos)
	case terminal == "":
		img, ok = l.muestrasSueltas(st, datos)
	}
	if !ok || img.Bounds().Dx()*img.Bounds().Dy() < minimoPixelesJPEG ||
		!l.espacioDeImagen(st.Dict, nil).admiteJPEG(componentesDe(img), deJPEG) {
		return nil, "", false
	}
	return img, espacio, true
}

// jpxParaJPEG decodifica un JPEG 2000 con jpxComoCrudo. false si su diccionario
// trae un /Decode, que en un JPEG 2000 no cuenta y en el JPEG contaría, o dice
// otro número de componentes que el fichero.
func (l *lienzo) jpxParaJPEG(st *pdfStream, datos []byte) (*pdfStream, []byte, bool) {
	if st.Dict["Decode"] != nil {
		return nil, nil, false
	}
	crudo, muestras, ok := l.jpxComoCrudo(st, datos, nil)
	if !ok || (primeroDe(st.Dict, "ColorSpace", "CS") != nil &&
		l.espacioDeImagen(st.Dict, nil).componentes() != l.espacioDeImagen(crudo.Dict, nil).componentes()) {
		return nil, nil, false
	}
	return crudo, muestras, true
}

// admiteJPEG dice si unas muestras de nc componentes en este espacio se pueden
// aproximar con un JPEG. deJPEG es que ya venían de uno.
func (e *espacioColor) admiteJPEG(nc int, deJPEG bool) bool {
	if e == nil || e.componentes() != nc {
		return false
	}
	switch e.clase {
	case "Gray", "RGB", "Cal":
		return true
	case "Sep":
		return nc == 1 && deJPEG
	}
	return false
}

// mascarasAdmitenJPEG dice si la transparencia de la imagen no depende de sus
// muestras ni de su tamaño.
func (l *lienzo) mascarasAdmitenJPEG(dict pdfDict) bool {
	if n, _ := comoEntero(l.d.resolver(dict["SMaskInData"])); n != 0 {
		return false
	}
	if _, clave := l.d.resolver(dict["Mask"]).(pdfArray); clave {
		return false
	}
	if m, hay := l.d.resolver(dict["SMask"]).(*pdfStream); hay {
		return l.d.resolver(m.Dict["Matte"]) == nil
	}
	return true
}

// componentesDe es cuántas componentes escribirá el JPEG de img. 0 en un CMYK.
func componentesDe(img image.Image) int {
	switch img.(type) {
	case *image.Gray:
		return 1
	case *image.YCbCr, *image.RGBA:
		return 3
	}
	return 0
}

// muestrasSueltas arma la imagen con muestras de 8 bits, o de 16 con su byte
// alto, de una o tres componentes. false si son de otra forma o faltan.
func (l *lienzo) muestrasSueltas(st *pdfStream, datos []byte) (image.Image, bool) {
	ancho, alto := l.tamanoImagen(st.Dict)
	bpc, _ := comoEntero(l.d.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC")))
	ec := l.espacioDeImagen(st.Dict, nil)
	if ec == nil || (bpc != 8 && bpc != 16) || !imagenDentroDelLimite(ancho, alto) {
		return nil, false
	}
	nc, paso := ec.componentes(), int(bpc/8)
	if (nc != 1 && nc != 3) || len(datos) < ancho*alto*nc*paso {
		return nil, false
	}
	if nc == 1 {
		g := image.NewGray(image.Rect(0, 0, ancho, alto))
		for i := range g.Pix {
			g.Pix[i] = datos[i*paso]
		}
		return g, true
	}
	c := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for i := range ancho * alto {
		p, m := c.Pix[4*i:][:4], datos[3*paso*i:]
		p[0], p[1], p[2], p[3] = m[0], m[paso], m[2*paso], 255
	}
	return c, true
}

// reducir escala la imagen a `maxAncho` si pasa de ahí, con el mismo filtro que
// la reduce al pintarla. Tomar una muestra de cada tantas, como se hacía, deja
// la letra de un escaneo a escalones.
func reducir(src image.Image, maxAncho int) image.Image {
	b := src.Bounds()
	if b.Dx() <= maxAncho {
		return src
	}
	alto := max(b.Dy()*maxAncho/b.Dx(), 1)
	dst := image.NewRGBA(image.Rect(0, 0, maxAncho, alto))
	s2d := f64.Aff3{float64(maxAncho) / float64(b.Dx()), 0, 0, 0, float64(alto) / float64(b.Dy()), 0}
	if !catmullRomAlineado(dst, s2d, src, b, nil) {
		return src
	}
	if _, gris := src.(*image.Gray); !gris {
		return dst
	}
	g := image.NewGray(dst.Rect)
	for i := range g.Pix {
		g.Pix[i] = dst.Pix[4*i]
	}
	return g
}

// imagenesDeMascara son los objetos que otra imagen usa como /SMask o /Mask. El
// borde de una silueta con las ondas de un JPEG se ve.
func imagenesDeMascara(doc *PDFDoc) map[int]bool {
	m := map[int]bool{}
	for num := range doc.xref {
		o, err := doc.objeto(num)
		if err != nil {
			continue
		}
		st, ok := o.(*pdfStream)
		if !ok {
			continue
		}
		for _, k := range []pdfName{"SMask", "Mask"} {
			if ref, ok := st.Dict[k].(pdfRef); ok {
				m[ref.Num] = true
			}
		}
	}
	return m
}
