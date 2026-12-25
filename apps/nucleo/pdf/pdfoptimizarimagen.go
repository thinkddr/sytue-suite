// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"cmp"
	"image"
	"image/color"
	"image/jpeg"
	"math"
)

// AjusteDeImagenes dice qué se hace con las imágenes de una clase.
type AjusteDeImagenes struct {
	// PPP son los puntos por pulgada a los que se dejan las que pasan de Desde, medidos al
	// tamaño al que se ven; 0, ninguna se reduce. Desde vacío es vez y media.
	PPP   float64 `json:"ppp,omitempty"`
	Desde float64 `json:"desde,omitempty"`
	// Calidad es la del JPEG, de 1 a 100; 0, sin pérdida. En las de líneas no cuenta.
	Calidad int `json:"calidad,omitempty"`
}

func (a AjusteDeImagenes) nada() bool { return a.PPP <= 0 && a.Calidad <= 0 }

// Las tres clases de imagen, cada una con su ajuste.
const (
	claseColor = iota
	claseGrises
	claseLineas
)

// claseDeImagen dice de cuál es una, sin leer sus muestras si se puede.
func (l *lienzo) claseDeImagen(st *pdfStream) int {
	bpc, _ := comoEntero(l.d.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC")))
	ec := l.espacioDeImagen(st.Dict, nil)
	dePaleta := ec != nil && ec.clase == "Indexed"
	switch {
	case esMascara(l, st.Dict) || esBitonal(l.d, st) || bpc == 1 && (dePaleta || ec.componentes() == 1):
		return claseLineas
	case dePaleta:
		for i := range ec.maxIdx + 1 {
			if r, g, b := ec.rgb([]float64{float64(i)}); r != g || g != b {
				return claseColor
			}
		}
		return claseGrises
	}
	nc := ec.componentes()
	if datos, terminal, err := l.d.datosDeFlujoHasta(st); err == nil {
		switch terminal { // el fichero manda sobre lo que diga el diccionario
		case "DCTDecode", "DCT":
			if cfg, err := configJPEG(datos); err == nil && cfg.ColorModel != color.GrayModel {
				nc = 3
			}
		case "JPXDecode":
			if primeroDe(st.Dict, "ColorSpace", "CS") == nil {
				if crudo, _, ok := l.jpxComoCrudo(st, datos, nil); ok {
					nc = l.espacioDeImagen(crudo.Dict, nil).componentes()
				}
			}
		}
	}
	if nc == 1 {
		return claseGrises
	}
	return claseColor
}

// tope es desde cuántos puntos por pulgada se reduce una imagen.
func (a AjusteDeImagenes) tope() float64 { return max(cmp.Or(a.Desde, a.PPP*1.5), a.PPP) }

// menosPixeles es el tamaño al que hay que dejar una imagen que se ve a `ppp`. El mismo, si no
// pasa del tope.
func (a AjusteDeImagenes) menosPixeles(ancho, alto int, ppp float64) (w, h int) {
	if a.PPP <= 0 || ppp <= a.tope() || ancho <= 16 || alto <= 0 {
		return ancho, alto
	}
	f := a.PPP / ppp
	return max(int(math.Round(float64(ancho)*f)), 1), max(int(math.Round(float64(alto)*f)), 1)
}

// imagenEscritaDeNuevo es una candidata a sustituir a otra: sus bytes y lo que cambia en su
// diccionario; nil es una clave que se quita.
type imagenEscritaDeNuevo struct {
	datos []byte
	dict  pdfDict
}

// menor se queda con la que menos ocupa.
func (x *imagenEscritaDeNuevo) menor(datos []byte, dict pdfDict) {
	if x.datos == nil || len(datos) < len(x.datos) {
		x.datos, x.dict = datos, dict
	}
}

// aMedida reduce y recomprime una imagen según su clase. false si se queda como está.
//
// Se rehacen las MUESTRAS, no los colores: lo que guarda la nueva es lo mismo que guardaba la
// imagen, y su /ColorSpace y su /Decode se quedan como estaban (ver muestrasParaJPEG).
func (a *ajustesCompresion) aMedida(doc *PDFDoc, st *pdfStream) (imagenEscritaDeNuevo, bool) {
	l := &lienzo{d: doc, fuentes: map[string]*fuentePDF{}}
	if a.usos.intactas[st.Num] || doc.resolver(st.Dict["Matte"]) != nil || !l.mascarasAdmitenJPEG(st.Dict) {
		return imagenEscritaDeNuevo{}, false
	}
	ancho, alto := l.tamanoImagen(st.Dict)
	ppp := a.pppDe(st, ancho)
	x := a.deUnBit(l, st, ppp)
	if x.datos == nil {
		x = a.deTonos(l, st, ancho, alto, ppp)
	}
	if x.datos == nil || len(x.datos)*10 >= len(st.Raw)*ahorroMinimoImagen {
		return imagenEscritaDeNuevo{}, false
	}
	return x, true
}

// pppDe son los puntos por pulgada con los que se ve una imagen.
func (a *ajustesCompresion) pppDe(st *pdfStream, ancho int) float64 {
	if ppp, ok := a.usos.de(st.Num); ok {
		return ppp
	}
	// No se sabe dónde se pinta. No puede ser más ancha que la página, así que con eso se
	// reduce solo lo que está sobremuestreado seguro.
	if a.ladoMaxPuntos <= 0 {
		return 0
	}
	return float64(ancho) * 72 / a.ladoMaxPuntos
}

// ajusteDe es el de las de color o el de las de grises.
func (a *ajustesCompresion) ajusteDe(l *lienzo, st *pdfStream) AjusteDeImagenes {
	if l.claseDeImagen(st) == claseColor {
		return a.opciones.Color
	}
	return a.opciones.Gris
}

// deTonos rehace una de grises o de color.
func (a *ajustesCompresion) deTonos(l *lienzo, st *pdfStream, ancho, alto int, ppp float64) (x imagenEscritaDeNuevo) {
	if a.opciones.Color.nada() && a.opciones.Gris.nada() {
		return x
	}
	img, espacio, ok := l.muestrasParaJPEG(st)
	if !ok {
		return a.porPlanos(l, st, ancho, alto, ppp)
	}
	ajuste := a.ajusteDe(l, st)
	return a.rehecha(l, st, img, espacio, ajuste, ppp)
}

// rehecha reduce y comprime unas muestras de una o tres componentes.
func (a *ajustesCompresion) rehecha(l *lienzo, st *pdfStream, img image.Image, espacio pdfName, ajuste AjusteDeImagenes, ppp float64) (x imagenEscritaDeNuevo) {
	b := img.Bounds()
	w, h := ajuste.menosPixeles(b.Dx(), b.Dy(), ppp)
	reducida := w != b.Dx() || h != b.Dy()
	if reducida {
		img = reducir(img, w, h)
	}
	datos, terminal, err := l.d.datosDeFlujoHasta(st)
	if err != nil {
		return x
	}
	deJPEG := terminal == "DCTDecode" || terminal == "DCT"
	if ajuste.Calidad > 0 && (deJPEG || !a.mascaras[st.Num]) {
		calidad := ajuste.Calidad
		if deJPEG {
			calidad = min(calidad, calidadDeJPEG(datos)) // más no le devuelve lo que ya perdió
		}
		var buf bytes.Buffer
		if jpeg.Encode(&buf, img, &jpeg.Options{Quality: calidad}) == nil {
			x.menor(buf.Bytes(), deImagen("DCTDecode", w, h, espacio))
		}
	}
	if reducida && (ajuste.Calidad == 0 || a.mascaras[st.Num]) {
		x.menor(sinPerdida(entrelazadas(img), w, h, componentesDe(img), espacio))
	}
	return x
}

// deImagen es lo que cambia en el diccionario de una imagen de 8 bits que se vuelve a escribir.
func deImagen(filtro pdfName, ancho, alto int, espacio pdfName) pdfDict {
	d := pdfDict{
		"Filter": filtro, "BitsPerComponent": int64(8), "Width": int64(ancho), "Height": int64(alto),
		"DecodeParms": nil, "DP": nil, "F": nil,
	}
	if espacio != "" {
		d["ColorSpace"] = espacio
	}
	return d
}

// sinPerdida comprime unas muestras de 8 bits con la predicción de PNG.
func sinPerdida(pix []byte, ancho, alto, nc int, espacio pdfName) ([]byte, pdfDict) {
	d := deImagen("FlateDecode", ancho, alto, espacio)
	d["DecodeParms"] = pdfDict{
		"Predictor": int64(15), "Colors": int64(nc), "BitsPerComponent": int64(8), "Columns": int64(ancho),
	}
	return comprimirFlateAlMaximo(predecirMejor(pix, ancho*nc, nc)), d
}

// deUnBit reduce una imagen en blanco y negro y la escribe en fax G4, que no pierde nada.
func (a *ajustesCompresion) deUnBit(l *lienzo, st *pdfStream, ppp float64) (x imagenEscritaDeNuevo) {
	if _, terminal, err := l.d.datosDeFlujoHasta(st); err != nil || terminal != "" && !esBitonal(l.d, st) {
		return x
	}
	ancho, alto, pix, ok := l.imagenDeUnBit(st)
	if !ok {
		return x
	}
	w, h := a.opciones.Lineas.menosPixeles(ancho, alto, ppp)
	if w != ancho || h != alto {
		pix = reducirUnBit(pix, ancho, alto, w, h)
	}
	// En el fax lo corto de escribir es el blanco, el 1: si aquí manda el 0, va del revés.
	delReves := unosDe(pix, w, h) < w*h/2
	if delReves {
		for i := range pix {
			pix[i] = ^pix[i]
		}
	}
	parms := pdfDict{"K": int64(-1), "Columns": int64(w), "Rows": int64(h)}
	if delReves {
		parms["BlackIs1"] = true
	}
	d := deImagen("CCITTFaxDecode", w, h, "")
	d["BitsPerComponent"], d["DecodeParms"] = int64(1), parms
	return imagenEscritaDeNuevo{datos: comprimirCCITT(pix, w, h), dict: d}
}

// unosDe cuenta los bits a uno de una imagen, sin el relleno de sus filas.
func unosDe(pix []byte, ancho, alto int) (n int) {
	porFila := (ancho + 7) / 8
	for y := range alto {
		for x := range ancho {
			n += int(pix[y*porFila+x/8] >> (7 - x%8) & 1)
		}
	}
	return n
}

// reducirUnBit deja cada punto con el color que más hay debajo de él, y si están igualados, con
// el que menos hay en la imagen: es el de las líneas, y una fina no desaparece.
func reducirUnBit(pix []byte, ancho, alto, w, h int) []byte {
	porFila, nueva := (ancho+7)/8, (w+7)/8
	gana := uint32(0)
	if unosDe(pix, ancho, alto) <= ancho*alto/2 {
		gana = 1 // lo que menos hay son unos
	}
	out := make([]byte, nueva*h)
	unos, debajo := make([]uint32, w), make([]uint32, w)
	for y := range h {
		clear(unos)
		clear(debajo)
		for oy := y * alto / h; oy < max((y+1)*alto/h, y*alto/h+1); oy++ {
			fila := pix[oy*porFila:]
			for x := range ancho {
				k := x * w / ancho
				unos[k] += uint32(fila[x/8] >> (7 - x%8) & 1)
				debajo[k]++
			}
		}
		for x := range w {
			if 2*unos[x]+gana > debajo[x] {
				out[y*nueva+x/8] |= 1 << (7 - x%8)
			}
		}
	}
	return out
}

// porPlanos rehace las que no son para un JPEG normal: una paleta, que se reduce con sus
// colores ya puestos, y las que van en tintas, que se reducen tinta a tinta.
func (a *ajustesCompresion) porPlanos(l *lienzo, st *pdfStream, ancho, alto int, ppp float64) (x imagenEscritaDeNuevo) {
	ec := l.espacioDeImagen(st.Dict, nil)
	if ec == nil || l.espacioDeImagenDesconocido(st.Dict, nil) || ancho*alto < minimoPixelesJPEG {
		return x
	}
	if ec.clase == "Indexed" || ec.esGris() {
		return a.dePaleta(l, st, ancho, alto, ppp)
	}
	pix, nc, deJPEG, ok := l.muestrasDeTintas(st)
	if !ok {
		return x
	}
	ajuste := a.ajusteDe(l, st)
	w, h := ajuste.menosPixeles(ancho, alto, ppp)
	reducida := w != ancho || h != alto
	if reducida {
		pix = reducirPlanos(pix, ancho, alto, nc, w, h)
	}
	if nc == 4 && ajuste.Calidad > 0 && (deJPEG || ec.clase == "CMYK") {
		x.menor(codificarTintas(pix, w, h, ajuste.Calidad), deImagen("DCTDecode", w, h, ""))
	} else if reducida {
		x.menor(sinPerdida(pix, w, h, nc, ""))
	}
	return x
}

// dePaleta solo toca una paleta, o una de grises de menos de 8 bits, si hay que reducirla: los
// índices no se promedian, así que pasa a llevar sus colores.
func (a *ajustesCompresion) dePaleta(l *lienzo, st *pdfStream, ancho, alto int, ppp float64) (x imagenEscritaDeNuevo) {
	if a.mascaras[st.Num] {
		return x
	}
	img, espacio := l.imagenDePocosTonos(st)
	if img == nil || img.Bounds() != image.Rect(0, 0, ancho, alto) {
		return x
	}
	ajuste := a.ajusteDe(l, st)
	w, h := ajuste.menosPixeles(ancho, alto, ppp)
	if w == ancho && h == alto {
		return x
	}
	img = reducir(img, w, h)
	x.menor(sinPerdida(entrelazadas(img), w, h, componentesDe(img), espacio))
	if ajuste.Calidad > 0 {
		var buf bytes.Buffer
		if jpeg.Encode(&buf, img, &jpeg.Options{Quality: ajuste.Calidad}) == nil {
			x.menor(buf.Bytes(), deImagen("DCTDecode", w, h, espacio))
		}
	}
	x.dict["Decode"], x.dict["D"] = nil, nil // ya está en los colores
	return x
}

// muestrasDeTintas son las de 8 bits de una imagen, entrelazadas, tal como van guardadas.
func (l *lienzo) muestrasDeTintas(st *pdfStream) (pix []byte, nc int, deJPEG, ok bool) {
	datos, terminal, err := l.d.datosDeFlujoHasta(st)
	if err != nil {
		return nil, 0, false, false
	}
	ancho, alto := l.tamanoImagen(st.Dict)
	ec := l.espacioDeImagen(st.Dict, nil)
	switch terminal {
	case "":
		bpc, _ := comoEntero(l.d.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC")))
		nc = ec.componentes()
		if bpc != 8 || nc < 1 || !imagenDentroDelLimite(ancho, alto) || len(datos) < ancho*alto*nc {
			return nil, 0, false, false
		}
		return datos[:ancho*alto*nc], nc, false, true
	case "DCTDecode", "DCT":
		cfg, err := configJPEG(datos)
		if err != nil || cfg.ColorModel != color.CMYKModel || cfg.Width != ancho || cfg.Height != alto || ec.componentes() != 4 {
			return nil, 0, false, false
		}
		img, err := decodificarJPEGEstricto(datos)
		c, esCMYK := img.(*image.CMYK)
		if err != nil || !esCMYK {
			return nil, 0, false, false
		}
		pix = make([]byte, ancho*alto*4)
		for y := range alto {
			fila := c.Pix[c.PixOffset(0, y):][:4*ancho]
			for i, v := range fila {
				pix[y*4*ancho+i] = 255 - v // Go las da del revés (ver jpegCMYK)
			}
		}
		return pix, 4, true, true
	}
	return nil, 0, false, false
}

// reducirPlanos reduce unas muestras entrelazadas, componente a componente.
func reducirPlanos(pix []byte, ancho, alto, nc, w, h int) []byte {
	out := make([]byte, w*h*nc)
	plano := image.NewGray(image.Rect(0, 0, ancho, alto))
	for c := range nc {
		for i := range plano.Pix {
			plano.Pix[i] = pix[i*nc+c]
		}
		chico := entrelazadas(reducir(plano, w, h))
		for i, v := range chico {
			out[i*nc+c] = v
		}
	}
	return out
}

// entrelazadas son las muestras de una imagen reducida, de grises o de color, fila tras fila.
func entrelazadas(img image.Image) []byte {
	if g, ok := img.(*image.Gray); ok {
		return g.Pix
	}
	m, ok := img.(*image.RGBA)
	if !ok {
		return nil
	}
	out := make([]byte, 0, len(m.Pix)/4*3)
	for i := 0; i < len(m.Pix); i += 4 {
		out = append(out, m.Pix[i:i+3]...)
	}
	return out
}

// predecirMejor aplica a cada fila el filtro de PNG que la deja con los valores más pequeños,
// que es como se elige sin probar a comprimir con todos.
func predecirMejor(datos []byte, porFila, porPixel int) []byte {
	out := make([]byte, 0, len(datos)+len(datos)/porFila+1)
	arriba := make([]byte, porFila)
	var filas [5][]byte
	for k := range filas {
		filas[k] = make([]byte, porFila)
	}
	for i := 0; i+porFila <= len(datos); i += porFila {
		fila := datos[i : i+porFila]
		for x, v := range fila {
			var izq, esquina byte
			if x >= porPixel {
				izq, esquina = fila[x-porPixel], arriba[x-porPixel]
			}
			filas[0][x] = v
			filas[1][x] = v - izq
			filas[2][x] = v - arriba[x]
			filas[3][x] = v - byte((int(izq)+int(arriba[x]))/2) //nolint:gosec // G115: la media de dos bytes es un byte
			filas[4][x] = v - paeth(izq, arriba[x], esquina)
		}
		mejor, menos := 0, math.MaxInt
		for k, f := range filas {
			suma := 0
			for _, v := range f {
				suma += min(int(v), 256-int(v))
			}
			if suma < menos {
				mejor, menos = k, suma
			}
		}
		out = append(append(out, byte(mejor)), filas[mejor]...)
		arriba = fila
	}
	return out
}
