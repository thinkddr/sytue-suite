// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Censura de los DEGRADADOS que pinta `sh`.
//
// Los axiales y radiales (tipos 2 y 3) son una función de color sobre una recta o
// un círculo: no pueden esconder una imagen ni un texto, y se quedan. Las mallas
// (4 a 7) y los basados en función (1) sí: son datos de vértice o una función
// arbitraria, y recortar lo que se dibuja no basta, porque los datos seguirían en
// el fichero a un extractor de distancia.
//
// Se tratan como un escaneo. `sh` pinta toda la región de recorte vigente, así
// que su extensión es ese recorte —la caja que lo envuelve, que el censor lleva
// desde el MediaBox, cada /BBox de formulario y cada `W`— y la /BBox del propio
// degradado. Si esa extensión no toca la zona, el degradado se queda. Si la toca,
// se RASTERIZA con el rasterizador del motor en esa extensión, se ponen a negro
// los píxeles de la zona y el `sh` se sustituye por la imagen, que se dibuja bajo
// el mismo recorte. El degradado sale de los recursos si todos sus usos se han
// sustituido y no viaja; lo que queda de él es una imagen que ya no tiene la zona.
package pdf

import (
	"errors"
	"fmt"
	"image"
	"math"
)

const (
	// resolucionDegradado es la de la imagen que sustituye a un degradado, en
	// píxeles por punto: 200 ppp, de sobra para una transición de color suave.
	resolucionDegradado = 200.0 / 72
	// maxPixelesDegradado acota una sola imagen: 8 Mpx son un A4 a 250 ppp. Si la
	// extensión pide más, se baja la resolución, no se niega.
	maxPixelesDegradado = 8 << 20
)

// tratarDegradado decide qué hacer con un `sh`: dejarlo, quitarlo o sustituirlo
// por su imagen censurada. Devuelve el sustituto y si hay que quitar el operador.
func (c *censor) tratarDegradado(nombre pdfName) (string, bool, error) {
	c.nivel.usosSh[nombre]++
	catalogo, _ := c.doc.resolver(c.recursos["Shading"]).(pdfDict)
	obj := catalogo[nombre]
	d := dictDeSombreado(c.doc.resolver(obj))
	if d == nil {
		// El nombre no existe en estos recursos: aquí no pinta nada. Pero un lector
		// que lo buscara en otros (pdfium mira en los de la página cuando a un
		// formulario le falta la categoría) pintaría en la zona algo sin censurar:
		// si el recorte la toca, el `sh` se quita, que aquí no cambia lo que se ve.
		if !c.recorte.vacia() && c.recorte.tocaAlguna(c.zonas) {
			c.cambios++
			return "", true, nil
		}
		return "", false, nil
	}
	if tipo, _ := comoEntero(c.doc.resolver(d["ShadingType"])); tipo == 2 || tipo == 3 {
		return "", false, nil
	}
	if !c.ctm.finita() {
		// Con una matriz que no es un número no se pinta nada, y los datos seguirían
		// en el fichero sin que ninguna zona los alcance: se quita.
		return c.quitarDegradado(nombre)
	}
	ext := c.extensionDeDegradado(d)
	if ext.vacia() || !ext.tocaAlguna(c.zonas) {
		return "", false, nil
	}
	inv, ok := c.ctm.inversa()
	if !ok {
		return c.quitarDegradado(nombre) // matriz degenerada: no se pinta nada
	}
	if err := c.hayObjetos(); err != nil {
		return "", false, err
	}
	nuevo, colocacion, err := c.degradadoComoImagen(nombre, obj, d, ext, inv)
	if errors.Is(err, errNadaQueCensurar) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	c.nivel.sustSh[nombre]++
	if c.informe != nil {
		tipo, _ := comoEntero(c.doc.resolver(d["ShadingType"]))
		c.informe.DegradadosRasterizados = append(c.informe.DegradadosRasterizados, ObjetoCensurado{
			Pagina: c.pagina, Nombre: string(nombre),
			Motivo: fmt.Sprintf("degradado de tipo %d convertido en una imagen de %v×%v píxeles",
				tipo, nuevo.dict["Width"], nuevo.dict["Height"]),
		})
	}
	var b []byte
	b = append(b, "q "...)
	for _, v := range colocacion {
		b = append(b, numFino(v)...)
		b = append(b, ' ')
	}
	b = append(b, "cm\n"...)
	b = append(b, c.registrar("", nuevo)...)
	b = append(b, "Q\n"...)
	return string(b), true, nil
}

// quitarDegradado elimina un `sh` que no pinta nada.
func (c *censor) quitarDegradado(nombre pdfName) (string, bool, error) {
	c.nivel.sustSh[nombre]++
	c.cambios++
	return "", true, nil
}

// extensionDeDegradado es, en espacio de página, la caja de lo que puede pintar
// el `sh`: el recorte vigente y, si la tiene, la /BBox del degradado, que §8.7.4.5
// aplica como un recorte más. Una /BBox que no se puede leer no estrecha nada.
func (c *censor) extensionDeDegradado(d pdfDict) cajaPDF {
	ext := c.recorte
	if bb, ok := c.bboxDeDegradado(d); ok {
		caja := cajaDeRectangulo(c.ctm, bb[0], bb[1], bb[2], bb[3])
		if finitos(caja.x1, caja.y1, caja.x2, caja.y2) {
			ext = ext.interseccion(caja)
		}
	}
	return ext
}

// bboxDeDegradado lee la /BBox de un degradado, ordenada, en su espacio.
func (c *censor) bboxDeDegradado(d pdfDict) ([4]float64, bool) {
	bb, ok := c.doc.resolver(d["BBox"]).(pdfArray)
	if !ok || len(bb) < 4 {
		return [4]float64{}, false
	}
	var v [4]float64
	for i := 0; i < 4; i++ {
		v[i] = comoReal(c.doc.resolver(bb[i]))
	}
	if !finitos(v[:]...) {
		return [4]float64{}, false
	}
	return [4]float64{math.Min(v[0], v[2]), math.Min(v[1], v[3]), math.Max(v[0], v[2]), math.Max(v[1], v[3])}, true
}

// degradadoComoImagen rasteriza el degradado en su extensión, pone a negro la
// zona y devuelve la imagen y la matriz que la coloca en el espacio de usuario
// vigente (el del `sh`: así los números del flujo son del mismo orden que los
// del original).
//
// La imagen se calcula en espacio de USUARIO, en la caja que envuelve la
// extensión: con la matriz girada sobra por las esquinas, y lo que sobra lo
// recorta el mismo recorte que acotaba al `sh`, que sigue vigente al dibujarla.
// Lo que el degradado no cubre queda transparente con una máscara de estarcido
// (/Mask), que PDF/A-1 admite y una máscara suave no.
func (c *censor) degradadoComoImagen(nombre pdfName, obj pdfObj, d pdfDict, ext cajaPDF, inv matrizPDF,
) (*xobjNuevo, matrizPDF, error) {
	u := cajaDeRectangulo(inv, ext.x1, ext.y1, ext.x2, ext.y2)
	if bb, ok := c.bboxDeDegradado(d); ok {
		u = u.interseccion(cajaPDF{bb[0], bb[1], bb[2], bb[3]})
	}
	uw, uh := u.x2-u.x1, u.y2-u.y1
	if !finitos(u.x1, u.y1, uw, uh) || uw <= 0 || uh <= 0 {
		return nil, matrizPDF{}, errNadaQueCensurar
	}
	colocacion := matrizPDF{uw, 0, 0, uh, u.x1, u.y1}
	w, h := pixelesDeDegradado(math.Hypot(c.ctm[0], c.ctm[1])*uw, math.Hypot(c.ctm[2], c.ctm[3])*uh)
	if w*h > c.pres.pixeles {
		return nil, matrizPDF{}, fmt.Errorf("%w: los degradados de la zona no caben en memoria para "+
			"censurarlos (/%s)", ErrRedaccionNoGarantizada, nombre)
	}
	c.pres.pixeles -= w * h

	// El mismo motor que pinta la página, sobre un lienzo transparente: el `sh`
	// pinta todo el lienzo, que es la caja `u` llevada a píxeles.
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	sx, sy := float64(w)/uw, float64(h)/uh
	l := &lienzo{d: c.doc, soloRaster: true, r: &rasterizador{dst: dst, escala: 1, pagina: dst.Bounds()}}
	l.ejecutar([]byte("/SyRedSh sh"), pdfDict{"Shading": pdfDict{"SyRedSh": obj}},
		estadoInicial(matriz{sx, 0, 0, -sy, -u.x1 * sx, u.y2 * sy}))
	img := sinPremultiplicar(dst)

	mask, n, ok := mascaraDeZona(colocacion.por(c.ctm), w, h, c.zonas, &c.pres.visitas)
	if !ok {
		return nil, matrizPDF{}, fmt.Errorf("%w: el degradado /%s cubre demasiado para censurarlo",
			ErrRedaccionNoGarantizada, nombre)
	}
	if n == 0 {
		return nil, matrizPDF{}, errNadaQueCensurar
	}
	alfa := ennegrecerZona(img, mask, true)
	nuevo, err := codificarImagenCensurada(img, pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Image"),
	}, false, false, nil)
	if err != nil {
		return nil, matrizPDF{}, fmt.Errorf("%w: no se pudo codificar el degradado /%s censurado",
			ErrRedaccionNoGarantizada, nombre)
	}
	nuevo.mask = estarcidoDeAlfa(alfa, w, h)
	return nuevo, colocacion, nil
}

// pixelesDeDegradado da el tamaño de la imagen de un degradado que mide `ancho`
// por `alto` puntos en la página: a resolucionDegradado, y por debajo si no cabe
// en maxPixelesDegradado. Nunca menos de un píxel por lado.
func pixelesDeDegradado(ancho, alto float64) (int, int) {
	const tope = float64(maxPixelesDegradado)
	w := math.Max(1, math.Ceil(ancho*resolucionDegradado))
	h := math.Max(1, math.Ceil(alto*resolucionDegradado))
	if w*h > tope {
		f := math.Sqrt(tope / (w * h))
		w, h = math.Max(1, math.Floor(w*f)), math.Max(1, math.Floor(h*f))
	}
	w = math.Min(w, tope)
	h = math.Min(h, math.Max(1, math.Floor(tope/w)))
	return int(w), int(h)
}

// sinPremultiplicar deshace en el sitio el alfa premultiplicado del rasterizador
// y presenta el mismo búfer como NRGBA, que es lo que censura y codifica.
func sinPremultiplicar(img *image.RGBA) *image.NRGBA {
	p := img.Pix
	for i := 0; i+3 < len(p); i += 4 {
		a := uint32(p[i+3])
		if a == 0 || a == 255 {
			continue
		}
		for k := 0; k < 3; k++ {
			p[i+k] = uint8(min(255, (uint32(p[i+k])*255+a/2)/a))
		}
	}
	return &image.NRGBA{Pix: p, Stride: img.Stride, Rect: img.Rect}
}

// estarcidoDeAlfa convierte un canal alfa en una máscara de estarcido de un bit
// para /Mask: en ella el 1 TAPA. Devuelve nil si todo es opaco.
func estarcidoDeAlfa(alfa []byte, w, h int) *xobjNuevo {
	porFila := (w + 7) / 8
	bits := make([]byte, porFila*h)
	tapa := false
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			if alfa[j*w+i] < 128 {
				escribirBits(bits[j*porFila:], i, 1, 1)
				tapa = true
			}
		}
	}
	if !tapa {
		return nil
	}
	return &xobjNuevo{
		dict: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Image"),
			"Width": int64(w), "Height": int64(h), "ImageMask": true,
			"BitsPerComponent": int64(1), "Filter": pdfName("FlateDecode"),
		},
		datos: comprimirFlate(bits),
	}
}
