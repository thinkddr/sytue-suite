// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Imágenes del render de PDF a SVG.
//
// Un PDF guarda las imágenes de dos maneras y cada una pide un camino distinto:
//
//   - COMPRIMIDAS EN UN FORMATO QUE EL NAVEGADOR YA ENTIENDE (DCTDecode es un
//     JPEG tal cual). Se reemiten sin tocar: ni se descomprimen ni se vuelven a
//     comprimir. Es lo más rápido y lo que mejor se ve.
//   - COMO MUESTRAS CRUDAS detrás de un Flate o un LZW. Ahí hay que interpretar
//     el espacio de color, los bits por componente y /Decode, y volver a
//     empaquetar en PNG, que es el formato sin pérdida que el navegador tiene.
//
// La transparencia va aparte: /SMask es un canal alfa en un flujo propio y sin
// aplicarlo un logotipo con fondo recortado sale con un rectángulo blanco
// encima, que es el fallo más visible de un visor a medio hacer.
//
// El tercer camino, que es el caro: **CCITTFaxDecode** (fax G3/G4), el formato de
// casi todo lo escaneado. El navegador no lo trae, así que se decodifica aquí
// —`pdfccitt.go`— a un bit por píxel y sigue el camino de las muestras crudas.
//
// Y el cuarto: **JBIG2** y **JPEG 2000**, el de los escaneos de «alta
// compresión» y el de los de archivo, que también se decodifican aquí
// (`pdfjbig2*.go`, `pdfjpx*.go`) y siguen el mismo camino.
//
// Lo que no se puede leer —un códec que no se conoce, un flujo roto— queda como
// un recuadro gris claro, para que se vea que ahí hay algo en vez de parecer que
// la página está incompleta.
package pdf

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"maps"
	"math"
	"strings"
)

// maxPixelesImagen acota lo que se decodifica. Un PDF puede declarar una imagen
// de 60000×60000 en pocos bytes; sin tope, decodificarla se come la memoria.
const maxPixelesImagen = 40 << 20

func imagenDentroDelLimite(ancho, alto int) bool {
	return ancho > 0 && alto > 0 && !areaExcede(ancho, alto, maxPixelesImagen)
}

// areaExcede dice si un mapa de ancho×alto pasa de tope píxeles o tiene un lado
// negativo; un lado 0 no excede. Divide en vez de multiplicar: los dos lados
// los declara el fichero, y con /Width y /Height de 2³² —o los 32 bits de una
// región JBIG2— el producto desborda, sale pequeño o negativo y pasaba el tope.
// Eso tiraba la app al pintar el estarcido, comprimir o preparar el OCR.
func areaExcede(ancho, alto, tope int) bool {
	return ancho < 0 || alto < 0 || alto > 0 && ancho > tope/alto
}

// dibujarImagen pinta un XObject de imagen en el cuadrado unidad del espacio de
// usuario, que es donde la especificación dice que va (§8.9.5.2).
func (l *lienzo) dibujarImagen(e *ejecucion, st *pdfStream) {
	// El cuadrado unidad se recorre de arriba abajo en la imagen y de abajo
	// arriba en el PDF: sin este volteo, toda foto sale del revés.
	m := matriz{1, 0, 0, -1, 0, 1}.por(e.estado.ctm)

	if esMascara(l, st.Dict) {
		l.dibujarEstarcido(e, st, m)
		return
	}

	libres := e.dejaVerImagen(st)
	if libres == todasLibres {
		return
	}
	href, img, conMascara, omitida, ok := l.imagenDecodificada(st, e.recursos)
	if omitida {
		return
	}
	if !ok {
		l.escribir(`<rect width="1" height="1" transform="` + m.svg() +
			`" fill="#e5e5e5" stroke="#cbcbcb" stroke-width="0.004"/>` + "\n")
		l.recuadroIlegible(e, m)
		return
	}
	switch {
	case l.r != nil && img != nil:
		suavizar := l.pideInterpolar(st.Dict)
		if conMascara {
			// La máscara de una imagen —explícita (/SMask) o dentro de un JPEG 2000
			// (/SMaskInData)— va en lugar de la del estado gráfico (§11.6.5.3), no
			// encima: `issue14200.pdf` es una foto con las dos, y la del estado lo tapa todo.
			defer func(m *image.Alpha) { e.estado.mascara = m }(e.estado.mascara)
			e.estado.mascara = nil
		}
		if t := e.estado.transferencia; t != nil {
			img = t.enImagen(img)
			defer func() { e.estado.transferencia = t }()
			e.estado.transferencia = nil
		}
		e.conMezcla(libres, func() { l.r.imagen(img, m, e.estado.recorte, e.estado.alfaRelleno, suavizar) })
	case l.r != nil:
		// Un JPEG que image/jpeg no lee (aritmético, de 12 bits) va tal cual al
		// SVG, donde el navegador quizá sí; en el PNG no había nada, ni el aviso.
		l.recuadroIlegible(e, m)
	}
	if l.soloRaster {
		return
	}
	var b strings.Builder
	b.WriteString(`<image x="0" y="0" width="1" height="1" preserveAspectRatio="none"`)
	b.WriteString(` transform="` + m.svg() + `"`)
	if e.estado.alfaRelleno < 1 {
		b.WriteString(` opacity="` + num(e.estado.alfaRelleno) + `"`)
	}
	b.WriteString(l.atributoNitida(st.Dict, m) + ` xlink:href="` + href + `"/>` + "\n")
	l.conModo(e.estado.mezcla, func() { l.escribir(b.String()) })
}

// atributoNitida es image-rendering:pixelated en una imagen que se amplía mucho y no pide
// suavizarse (imagenNitida). Un escaneo ampliado se ve mejor interpolado.
func (l *lienzo) atributoNitida(dict pdfDict, m matriz) string {
	if ancho, alto := l.tamanoImagen(dict); l.pideInterpolar(dict) || !imagenNitida(ancho, alto, m) {
		return ""
	}
	return ` style="image-rendering:pixelated"`
}

// recuadroIlegible pinta en el PNG el recuadro gris del SVG donde había una
// imagen que no se pudo leer: que se vea que ahí había algo.
func (l *lienzo) recuadroIlegible(e *ejecucion, m matriz) {
	if l.r == nil {
		return
	}
	l.r.rellenar([][]punto{{
		l.r.punto(m, 0, 0), l.r.punto(m, 1, 0), l.r.punto(m, 1, 1), l.r.punto(m, 0, 1),
	}}, l.grisDeAviso(), e.estado.recorte)
}

// imagenGuardada es una imagen ya decodificada: su href para el SVG y su mapa
// de bits para el PNG.
type imagenGuardada struct {
	href       string
	img        image.Image
	conMascara bool
	omitida    bool
}

// Topes de la caché de imágenes de una página: cuántas y cuánto ocupan entre
// todas (en píxeles del mapa de bits más bytes del href, a cuatro por píxel).
const (
	maxImagenesGuardadas      = 32
	maxPixelesImagenesGuardas = 24 << 20
)

// imagenDecodificada decodifica una imagen, o la toma de la caché de la página
// si ya se dibujó: un logotipo repetido en cada fila de una tabla o una figura
// de PowerPoint puesta cuarenta veces se decodificaba cuarenta veces. Se
// guarda por objeto; una imagen en línea o cuyo /ColorSpace es un nombre de
// los recursos —que pueden ser otros en otro formulario— no se guarda.
func (l *lienzo) imagenDecodificada(st *pdfStream, recursos pdfDict) (href string, img image.Image, conMascara, omitida, ok bool) {
	if l.espacioDeImagenDesconocido(st.Dict, recursos) {
		return "", nil, false, false, false
	}
	clave := pdfRef{Num: st.Num, Gen: st.Gen}
	guardable := st.Num > 0 && !l.colorDeLosRecursos(st.Dict, recursos)
	if guardable {
		if g, hit := l.imagenesHechas[clave]; hit {
			return g.href, g.img, g.conMascara, g.omitida, !g.omitida
		}
	}
	l.ultimaImagen, l.ultimaConMascara, l.ultimaOmitida = nil, false, false
	href, ok = l.datosImagen(st, recursos)
	if l.ultimaOmitida {
		if guardable && len(l.imagenesHechas) < maxImagenesGuardadas {
			if l.imagenesHechas == nil {
				l.imagenesHechas = map[pdfRef]imagenGuardada{}
			}
			l.imagenesHechas[clave] = imagenGuardada{omitida: true}
		}
		return "", nil, false, true, false
	}
	if !ok {
		return "", nil, false, false, false
	}
	_, tieneSMask := l.d.resolver(st.Dict["SMask"]).(*pdfStream)
	conMascara = tieneSMask || l.ultimaConMascara
	if l.r != nil {
		img = l.imagenParaRaster(href)
	}
	if !guardable || len(l.imagenesHechas) >= maxImagenesGuardadas {
		return href, img, conMascara, false, true
	}
	coste := len(href) / 4
	if img != nil {
		coste += img.Bounds().Dx() * img.Bounds().Dy()
	}
	if l.pixelesGuardados+coste <= maxPixelesImagenesGuardas {
		if l.imagenesHechas == nil {
			l.imagenesHechas = map[pdfRef]imagenGuardada{}
		}
		l.imagenesHechas[clave] = imagenGuardada{href: href, img: img, conMascara: conMascara}
		l.pixelesGuardados += coste
	}
	return href, img, conMascara, false, true
}

// colorDeLosRecursos dice si el espacio de color de la imagen depende de los
// recursos de quien la dibuja: un nombre que se busca en ellos, o uno de
// dispositivo que sustituye un /Default… de esos recursos.
func (l *lienzo) colorDeLosRecursos(dict, recursos pdfDict) bool {
	n, ok := l.d.resolver(primeroDe(dict, "ColorSpace", "CS")).(pdfName)
	if !ok {
		return false
	}
	clave := claveDePorDefecto(n)
	if clave == "" {
		return true
	}
	cat, _ := l.d.resolver(recursos["ColorSpace"]).(pdfDict)
	_, hay := cat[clave]
	return hay
}

// espacioDeImagenDesconocido dice si el /ColorSpace de la imagen es un nombre
// que ni es de dispositivo ni está en los recursos, como el `/XeviceGray` de
// qpdf (unsupported-optimization.pdf). Poppler, PDFium y pdf.js no la pintan;
// aquí se leía como gris y salía un cuadro que nadie más ve. Ahora va por el
// camino de la imagen que no se puede decodificar.
func (l *lienzo) espacioDeImagenDesconocido(dict, recursos pdfDict) bool {
	if m, _ := l.d.resolver(primeroDe(dict, "ImageMask", "IM")).(bool); m {
		return false
	}
	cs := l.d.resolver(primeroDe(dict, "ColorSpace", "CS"))
	n, ok := cs.(pdfName)
	if !ok {
		// Tampoco pinta PDFium una imagen en un espacio inválido, como un
		// /ICCBased que perdió su perfil (espacioInvalido).
		return l.espacioInvalido(cs, 0)
	}
	switch n {
	case "G", "DeviceGray", "RGB", "DeviceRGB", "CMYK", "DeviceCMYK", "CalGray", "CalRGB":
		return false
	}
	if cat, ok := l.d.resolver(recursos["ColorSpace"]).(pdfDict); ok {
		if v, ok := cat[n]; ok {
			return l.espacioInvalido(v, 0)
		}
	}
	return true
}

// muestrasDe devuelve las muestras crudas de un flujo de imagen, decodificando
// el fax si lo lleva. Existe para que las TRES puertas que leen píxeles
// —estarcido, máscara suave y máscara de estarcido— no se olviden ninguna del
// CCITT: antes cada una comprobaba «¿queda filtro? pues me rindo», y una imagen
// escaneada usada como máscara desaparecía sin decir nada.
func (l *lienzo) muestrasDe(st *pdfStream) ([]byte, bool) {
	datos, terminal, err := l.d.datosDeFlujoHasta(st)
	if err != nil {
		return nil, false
	}
	switch terminal {
	case "":
		return datos, true
	case "CCITTFaxDecode", "CCF":
		bits, err := descomprimirCCITT(datos, l.parametrosDelFax(st))
		if err != nil {
			return nil, false
		}
		return bits, true
	case "JBIG2Decode":
		bits, err := l.descomprimirJBIG2DeFlujo(st, datos)
		if err != nil {
			return nil, false
		}
		return bits, true
	case "JPXDecode":
		// Una máscara se lee con el tamaño y los bits del diccionario: se pide
		// un solo canal a 8 bits y, si salió reducida, no vale.
		dj, err := decodificarJPX(datos, opcionesJPX{ocho: true, color: 1})
		if err != nil {
			return nil, false
		}
		if ancho, alto := l.tamanoImagen(st.Dict); dj.ancho != ancho || dj.alto != alto {
			return nil, false
		}
		return dj.muestras, true
	case "DCTDecode", "DCT":
		// Una máscara suave también puede ir en JPEG: lo hacen Ghostscript y los
		// planos que salen de AutoCAD. Sin leerla, la imagen salía opaca, negra
		// donde tenía que verse lo de debajo (`22060_A1_01_Plans.pdf` de pdf.js).
		// Una máscara de un bit en JPEG no existe: esa sigue sin leerse.
		if esMascara(l, st.Dict) {
			return nil, false
		}
		ancho, alto := l.tamanoImagen(st.Dict)
		return grisDeJPEG(datos, ancho, alto)
	default:
		return nil, false
	}
}

// finJPEG es el marcador EOI con el que termina un JPEG.
var finJPEG = []byte{0xFF, 0xD9}

// decodificarJPEG decodifica un JPEG con la tolerancia de libjpeg, la que tiene
// PDFium: primero con la biblioteca de Go y, si no lo lee, con el decodificador
// propio (pdfjpegtolerante.go), que pinta lo que llegó de un JPEG cortado o
// dañado en vez de nada. El de cuatro tintas con alguna a menos resolución va
// antes por el propio, que la amplía suavizada.
func decodificarJPEG(datos []byte) (image.Image, error) {
	datos = sinEspaciosAntesDelSOI(datos)
	propio := tintasReducidas(datos)
	if propio {
		if img, err := jpegTolerante(datos); err == nil {
			return img, nil
		}
	}
	img, err := decodificarJPEGEstricto(datos)
	if err == nil || propio {
		return img, err
	}
	if t, errT := jpegTolerante(datos); errT == nil {
		return t, nil
	}
	return nil, err
}

// decodificarJPEGEstricto es la biblioteca de Go con lo único que se le añade:
// un fichero al que le falta el marcador de fin. Las cámaras escriben
// metadatos detrás del último barrido (Samsung, su bloque SEFT), y si el EOI se
// pierde al recortar o al incrustar, Go lee esa cola como datos y acaba en
// «unexpected EOF»; Poppler, Acrobat y los navegadores pintan la foto, y aquí
// la página salía en blanco (issue12841_reduced.pdf de pdf.js).
func decodificarJPEGEstricto(datos []byte) (image.Image, error) {
	datos = sinEspaciosAntesDelSOI(datos)
	img, err := jpeg.Decode(bytes.NewReader(datos))
	if errors.Is(err, io.ErrUnexpectedEOF) && !bytes.HasSuffix(datos, finJPEG) {
		return jpeg.Decode(io.MultiReader(bytes.NewReader(datos), bytes.NewReader(finJPEG)))
	}
	return img, err
}

// jpegParaNavegador deja un JPEG como lo tiene que leer el navegador en el SVG: sin los
// metadatos con los que lo cambiaría y PDF no —el perfil de color incrustado y la orientación
// de la cámara—, y dice si está sano por fuera: empieza por su marca, los tramos caben, en los
// datos no hay marcas que no tocan y acaba en la de fin. Uno dañado se decodifica aquí, con la
// tolerancia de PDFium.
func jpegParaNavegador(b []byte) (limpio []byte, sano bool) {
	if !bytes.HasPrefix(b, []byte{0xFF, 0xD8}) {
		return nil, false
	}
	limpio = append(make([]byte, 0, len(b)), b[:2]...)
	for i := 2; i+1 < len(b); {
		if b[i] != 0xFF {
			return nil, false
		}
		marca := b[i+1]
		switch {
		case marca == 0xFF: // relleno
			i++
			continue
		case marca == 0xD9:
			return append(limpio, 0xFF, 0xD9), true
		case marca < 0xC0 || marca >= 0xD0 && marca <= 0xD8 || i+3 >= len(b):
			return nil, false
		}
		fin := i + 2 + int(b[i+2])<<8 + int(b[i+3])
		if fin > len(b) {
			return nil, false
		}
		// APP1 a APP13 y APP15, y los comentarios. APP0 es JFIF y APP14, el de Adobe, dice
		// cómo se guardó el color.
		if (marca <= 0xE0 || marca > 0xEF || marca == 0xEE) && marca != 0xFE {
			limpio = append(limpio, b[i:fin]...)
		}
		i = fin
		if marca == 0xDA {
			n := largoDelBarrido(b[i:])
			if n < 0 {
				return nil, false
			}
			limpio = append(limpio, b[i:i+n]...)
			i += n
		}
	}
	return nil, false
}

// largoDelBarrido son los datos de un barrido de JPEG: hasta una marca que no sea un reinicio
// ni un FF escapado; -1 si se acaban antes.
func largoDelBarrido(b []byte) int {
	for i := 0; ; i += 2 {
		k := bytes.IndexByte(b[i:], 0xFF)
		if k < 0 || i+k+1 >= len(b) {
			return -1
		}
		i += k
		if m := b[i+1]; m != 0 && (m < 0xD0 || m > 0xD7) {
			return i
		}
	}
}

// sinEspaciosAntesDelSOI quita los espacios que preceden al SOI (FF D8) de un
// JPEG. En una imagen en línea tras `ID\r\n` la norma pide UN byte de
// separación, así que el `\n` del final de línea queda dentro de los datos, y ni
// el navegador ni image/jpeg leen un JPEG que no empieza por su marca: la
// página de bug1065245.pdf salía en blanco. Poppler salta lo que hay delante;
// solo se quitan espacios, que un JPEG no puede llevar ahí.
func sinEspaciosAntesDelSOI(datos []byte) []byte {
	i := 0
	for i < len(datos) && esEspacioPDF(datos[i]) {
		i++
	}
	if i > 0 && bytes.HasPrefix(datos[i:], []byte{0xFF, 0xD8}) {
		return datos[i:]
	}
	return datos
}

// grisDeJPEG decodifica un JPEG a ocho bits por píxel de luminancia, fila a fila
// y sin relleno, que es como el resto del lector espera una máscara suave. Si el
// JPEG no mide lo que dice el diccionario, no se adivina: false.
func grisDeJPEG(datos []byte, ancho, alto int) ([]byte, bool) {
	cfg, err := configJPEG(datos)
	if err != nil || cfg.Width != ancho || cfg.Height != alto || !imagenDentroDelLimite(ancho, alto) {
		return nil, false
	}
	img, err := decodificarJPEG(datos)
	if err != nil {
		return nil, false
	}
	out := make([]byte, ancho*alto)
	b := img.Bounds()
	if g, ok := img.(*image.Gray); ok {
		for y := range alto {
			copy(out[y*ancho:(y+1)*ancho], g.Pix[g.PixOffset(b.Min.X, b.Min.Y+y):])
		}
		return out, true
	}
	for y := range alto {
		for x := range ancho {
			if g, ok := color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.Gray); ok {
				out[y*ancho+x] = g.Y
			}
		}
	}
	return out, true
}

// jpxComoCrudo decodifica un JPEG 2000 y describe las muestras que salen.
//
// Un JPEG 2000 lleva DENTRO su número de componentes, sus bits y su espacio de
// color, y el diccionario del PDF puede no decirlo o decir otra cosa. Manda el
// diccionario cuando lo dice (ISO 32000: si hay /ColorSpace, el del códec se
// ignora): un /Indexed quiere los índices tal cual, sin la paleta del JP2, y un
// DeviceN de cinco tintas quiere cinco canales. Si no lo dice, o no cuadra con
// lo que trae el fichero, manda el fichero.
//
// /SMaskInData pide usar como máscara suave el canal de opacidad del propio
// JPEG 2000; un /SMask explícito pasa por delante. Con 2, el color viene
// premultiplicado por la opacidad (sobre el /Matte, si lo hay) y se deshace
// aquí.
func (l *lienzo) jpxComoCrudo(st *pdfStream, datos []byte, recursos pdfDict) (*pdfStream, []byte, bool) {
	var ec *espacioColor
	if primeroDe(st.Dict, "ColorSpace", "CS") != nil {
		ec = l.espacioDeImagen(st.Dict, recursos)
	}
	enDatos, _ := comoEntero(l.d.resolver(st.Dict["SMaskInData"]))
	_, conMascara := st.Dict["SMask"]
	op := opcionesJPX{alfa: enDatos != 0 && !conMascara}
	if ec != nil {
		if ec.clase == "Indexed" {
			op.indices, op.color = true, 1
		} else {
			op.color = ec.componentes()
		}
	}
	dj, err := decodificarJPX(datos, op)
	if err != nil {
		return nil, nil, false
	}
	d := pdfDict{}
	for k, v := range st.Dict {
		d[k] = v
	}
	for _, k := range []pdfName{"Filter", "DecodeParms", "SMaskInData", "W", "H", "BPC", "F", "DP"} {
		delete(d, k)
	}
	// El tamaño es el decodificado: una imagen enorme sale a menor resolución.
	d["Width"], d["Height"] = int64(dj.ancho), int64(dj.alto)
	d["BitsPerComponent"] = int64(dj.bits)
	if ec == nil || dj.comps != op.color {
		delete(d, "CS")
		switch dj.comps {
		case 1:
			d["ColorSpace"] = pdfName("DeviceGray")
		case 3:
			d["ColorSpace"] = pdfName("DeviceRGB")
		case 4:
			d["ColorSpace"] = pdfName("DeviceCMYK")
		default:
			return nil, nil, false
		}
	}
	if dj.alfa != nil {
		l.ultimaConMascara = true
		if enDatos == 2 {
			despremultiplicar(dj, l.reales(st.Dict["Matte"]))
		}
		d["SMask"] = &pdfStream{Dict: pdfDict{
			"Width": int64(dj.ancho), "Height": int64(dj.alto),
			"BitsPerComponent": int64(8), "ColorSpace": pdfName("DeviceGray"),
		}, Raw: dj.alfa, sinCifrar: true}
	}
	return &pdfStream{Dict: d, Num: st.Num, Gen: st.Gen, sinCifrar: true}, dj.muestras, true
}

// despremultiplicar deshace c' = m + a·(c − m), con m el /Matte (cero si no
// lo hay): sin esto, lo semitransparente sale oscurecido dos veces.
func despremultiplicar(dj *jpxDecodificada, matte []float64) {
	if dj.bits != 8 {
		return
	}
	n := dj.comps
	for p, a := range dj.alfa {
		if a == 0 || a == 255 {
			continue
		}
		fa := float64(a) / 255
		for k := 0; k < n; k++ {
			m := 0.0
			if k < len(matte) {
				m = matte[k] * 255
			}
			i := p*n + k
			v := m + (float64(dj.muestras[i])-m)/fa
			dj.muestras[i] = byte(math.Round(min(max(v, 0), 255)))
		}
	}
}

// descomprimirJBIG2DeFlujo saca el tamaño del DICCIONARIO —el formato embebido no
// lo trae— y los segmentos globales de /DecodeParms, que es donde un PDF pone lo
// que comparten varias páginas.
func (l *lienzo) descomprimirJBIG2DeFlujo(st *pdfStream, datos []byte) ([]byte, error) {
	ancho, alto := l.tamanoImagen(st.Dict)
	var globales []byte
	for i, f := range l.d.listaDeNombres(st.Dict["Filter"]) {
		if f != "JBIG2Decode" {
			continue
		}
		if parms := l.d.parmsDeFiltro(st, i); parms != nil {
			if g, ok := l.d.resolver(parms["JBIG2Globals"]).(*pdfStream); ok {
				if b, err := l.d.datosDeFlujo(g); err == nil {
					globales = b
				}
			}
		}
		break
	}
	return descomprimirJBIG2(datos, globales, ancho, alto)
}

func esMascara(l *lienzo, dict pdfDict) bool {
	if v, ok := l.d.resolver(dict["ImageMask"]).(bool); ok && v {
		return true
	}
	v, ok := l.d.resolver(dict["IM"]).(bool)
	return ok && v
}

// imagenDeEstarcido es la imagen de una máscara de un bit: cada muestra que
// pinta (0, o 1 con invertir) con el color, o con el del degradado en su
// centro si lo hay, y el resto transparente. Las filas se escriben en Pix y
// un byte en el que no pinta nada se salta entero: las tiras de un escaneo
// de bug1815476.pdf (pdf.js) son millones de muestras, la mayoría en blanco.
func imagenDeEstarcido(
	datos []byte, ancho, alto int, invertir bool, c color.NRGBA, deg *degradadoRaster, m matriz,
) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	porFila := (ancho + 7) / 8
	for y := 0; y < alto; y++ {
		fila := img.Pix[y*img.Stride : y*img.Stride+4*ancho]
		for x := 0; x < ancho; x++ {
			idx := y*porFila + x/8
			if idx >= len(datos) {
				break
			}
			v := datos[idx]
			if invertir {
				v = ^v
			}
			if v == 0xff { // se llega a cada byte por su primera muestra
				x += 7
				continue
			}
			if (v>>uint(7-x%8))&1 != 0 {
				continue
			}
			p := c
			if deg != nil {
				ux, uy := (float64(x)+0.5)/float64(ancho), (float64(y)+0.5)/float64(alto)
				p = deg.colorEn(m[0]*ux+m[2]*uy+m[4], m[1]*ux+m[3]*uy+m[5])
			}
			fila[4*x], fila[4*x+1], fila[4*x+2], fila[4*x+3] = p.R, p.G, p.B, p.A
		}
	}
	return img
}

// dibujarEstarcido pinta una imagen-máscara: no tiene color propio, es una
// plantilla que se rellena con el color de relleno vigente. Así se imprimen los
// sellos de goma y los logotipos monocromos.
func (l *lienzo) dibujarEstarcido(e *ejecucion, st *pdfStream, m matriz) {
	ancho, alto := l.tamanoImagen(st.Dict)
	if !imagenDentroDelLimite(ancho, alto) {
		return
	}
	datos, ok := l.muestrasDe(st)
	if !ok {
		return
	}
	// En una máscara, la muestra 0 PINTA salvo que /Decode diga lo contrario.
	invertir := false
	if dec := l.reales(primeroDe(st.Dict, "Decode", "D")); len(dec) >= 1 && dec[0] == 1 {
		invertir = true
	}

	r, g, b := desdeCSS(e.estado.relleno)
	var deg *degradadoRaster
	if e.estado.patRelleno != nil {
		deg = e.estado.patRelleno.deg
	}
	mosaico := l.r != nil && e.estado.patRelleno != nil && e.estado.patRelleno.tipo == 1
	c := color.NRGBA{R: r, G: g, B: b, A: 255}
	var img image.Image
	if deg == nil && l.soloRaster {
		// Sin expandir, como un fax: de un color liso solo hay dos píxeles
		// distintos. Para el SVG, que la codifica en PNG, se expande.
		img = estarcidoDeUnBit(datos, ancho, alto, invertir, c)
	} else {
		img = imagenDeEstarcido(datos, ancho, alto, invertir, c, deg, m)
	}
	switch {
	case mosaico:
		l.r.estarcidoConMosaico(e, img, m, l.pideInterpolar(st.Dict))
	case l.r != nil:
		suavizar := l.pideInterpolar(st.Dict)
		e.conMezcla(e.dejaVer(false), func() { l.r.imagen(img, m, e.estado.recorte, e.estado.alfaRelleno, suavizar) })
	}
	href, ok := l.comoDataPNG(img)
	if !ok || l.soloRaster {
		return
	}
	if e.estado.patRelleno != nil && deg == nil {
		l.pedirMapa() // la plantilla rellena con un mosaico
	}
	alfa := ""
	if e.estado.alfaRelleno < 1 {
		alfa = ` opacity="` + num(e.estado.alfaRelleno) + `"`
	}
	l.conModo(e.estado.mezcla, func() {
		l.escribir(`<image x="0" y="0" width="1" height="1" preserveAspectRatio="none" transform="` +
			m.svg() + `"` + alfa + l.atributoNitida(st.Dict, m) + ` xlink:href="` + href + `"/>` + "\n")
	})
}

func desdeCSS(css string) (byte, byte, byte) {
	if len(css) != 7 || css[0] != '#' {
		return 0, 0, 0
	}
	val := func(i int) byte {
		a, _ := valorHex(css[i])
		b, _ := valorHex(css[i+1])
		return a<<4 | b
	}
	return val(1), val(3), val(5)
}

func (l *lienzo) tamanoImagen(dict pdfDict) (int, int) {
	ancho, okAncho := comoInt(l.d.resolver(primeroDe(dict, "Width", "W")))
	alto, okAlto := comoInt(l.d.resolver(primeroDe(dict, "Height", "H")))
	if !okAncho || !okAlto {
		return 0, 0
	}
	return ancho, alto
}

// pideInterpolar dice si la imagen trae /Interpolate true (/I en línea).
func (l *lienzo) pideInterpolar(dict pdfDict) bool {
	v, _ := l.d.resolver(primeroDe(dict, "Interpolate", "I")).(bool)
	return v
}

// primeroDe devuelve la primera clave presente. Las imágenes en línea usan
// abreviaturas (/W en vez de /Width) y el resto del código no debería enterarse.
func primeroDe(dict pdfDict, claves ...pdfName) pdfObj {
	for _, k := range claves {
		if v, ok := dict[k]; ok {
			return v
		}
	}
	return nil
}

// datosImagen devuelve el `data:` listo para el atributo href.
func (l *lienzo) datosImagen(st *pdfStream, recursos pdfDict) (string, bool) {
	datos, terminal, err := l.d.datosDeFlujoHasta(st)
	if err != nil {
		return "", false
	}
	switch terminal {
	case "DCTDecode", "DCT":
		datos = sinEspaciosAntesDelSOI(datos)
		if l.jpegDescartado(st, datos) {
			l.ultimaOmitida = true
			return "", false
		}
		if s, ok := l.jpegCMYK(st, datos, recursos); ok {
			return s, true
		}
		if s, ok := l.jpegPorElCaminoGeneral(st, datos, recursos); ok {
			return s, true
		}
		// Un JPEG se sirve tal cual. Con /SMask hay que recomponerlo, porque un
		// JPEG no tiene canal alfa.
		if alfa := l.canalAlfa(st, recursos); alfa != nil {
			if s, ok := l.recomponerConAlfa(datos, alfa); ok {
				return s, true
			}
		}
		if l.letra != nil {
			// En el SVG lo lee el navegador, que no perdona lo mismo que PDFium.
			limpio, sano := jpegParaNavegador(datos)
			if !sano {
				img, err := decodificarJPEG(datos)
				if err != nil {
					return "", false
				}
				return l.comoDataPNG(img)
			}
			datos = limpio
		}
		return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(datos), true
	case "CCITTFaxDecode", "CCF":
		// Fax G3/G4: el formato de casi todo lo escaneado. Se decodifica a 1 bit
		// por píxel y sigue el camino normal de muestras crudas.
		bits, err := descomprimirCCITT(datos, l.parametrosDelFax(st))
		if err != nil {
			return "", false
		}
		return l.muestrasComoPNG(l.streamComoBitonal(st, recursos), bits, recursos)
	case "JBIG2Decode":
		// El formato de los escaneos de «alta compresión». Se decodifica a un bit
		// por píxel y sigue el camino normal de muestras crudas.
		bits, err := l.descomprimirJBIG2DeFlujo(st, datos)
		if err != nil {
			return "", false
		}
		return l.muestrasComoPNG(l.streamComoBitonal(st, recursos), bits, recursos)
	case "JPXDecode":
		// JPEG 2000: el formato de los escaneos de archivo. Se decodifica a
		// muestras crudas y sigue el camino normal.
		crudo, muestras, ok := l.jpxComoCrudo(st, datos, recursos)
		if !ok {
			return "", false
		}
		return l.muestrasComoPNG(crudo, muestras, recursos)
	case "":
		return l.muestrasComoPNG(st, datos, recursos)
	default:
		return "", false
	}
}

// parametrosDelFax localiza el /DecodeParms del filtro CCITT dentro de la cadena
// de filtros. Coger el primero desalinearía los parámetros en cuanto el flujo
// lleve dos filtros, que es corriente («ASCII85 + CCITT»).
func (l *lienzo) parametrosDelFax(st *pdfStream) parametrosCCITT {
	for i, f := range l.d.listaDeNombres(st.Dict["Filter"]) {
		if f == "CCITTFaxDecode" || f == "CCF" {
			return l.leerParametrosCCITT(st, i)
		}
	}
	return l.leerParametrosCCITT(st, 0)
}

// streamComoBitonal describe la imagen ya decodificada: un bit por píxel y sin
// filtros. El flujo original decía «CCITT», y si se dejara puesto el
// decodificador volvería a entrar en el mismo camino.
//
// El espacio de color es el de la imagen si tiene UN componente —una paleta
// /Indexed de dos colores, una tinta plana, un ICC de gris— y si no, gris. Es lo
// que dice de qué color es cada bit: con [/Indexed /DeviceRGB 1 <ffffff000000>]
// el 0 es BLANCO, y pasarlo a gris devolvía el escaneo en negativo
// (`ccitt4-cib-test.pdf` de PDFBox).
func (l *lienzo) streamComoBitonal(st *pdfStream, recursos pdfDict) *pdfStream {
	dict := pdfDict{
		"Width":            primeroDe(st.Dict, "Width", "W"),
		"Height":           primeroDe(st.Dict, "Height", "H"),
		"BitsPerComponent": int64(1),
		"ColorSpace":       pdfName("DeviceGray"),
	}
	if cs := primeroDe(st.Dict, "ColorSpace", "CS"); cs != nil && espacioDeUnBit(l.espacioDeImagen(st.Dict, recursos)) {
		dict["ColorSpace"] = cs
	}
	// /Decode se conserva: un fax invertido a propósito lo declara ahí, y
	// perderlo devolvería la página en negativo.
	if d := primeroDe(st.Dict, "Decode", "D"); d != nil {
		dict["Decode"] = d
	}
	if m, ok := st.Dict["SMask"]; ok {
		dict["SMask"] = m
	}
	return &pdfStream{Dict: dict, Num: st.Num, Gen: st.Gen, sinCifrar: true}
}

// espacioDeUnBit dice si una imagen de un bit por píxel se puede leer en ese
// espacio: uno de un componente, o una paleta.
func espacioDeUnBit(ec *espacioColor) bool {
	return ec != nil && ec.clase != "Pattern" && (ec.clase == "Indexed" || ec.componentes() == 1)
}

// muestrasComoPNG interpreta las muestras crudas y las reempaqueta en PNG.
func (l *lienzo) muestrasComoPNG(st *pdfStream, datos []byte, recursos pdfDict) (string, bool) {
	ancho, alto := l.tamanoImagen(st.Dict)
	if !imagenDentroDelLimite(ancho, alto) {
		return "", false
	}
	bpc := 8
	if v, ok := comoEntero(l.d.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC"))); ok {
		var representable bool
		bpc, representable = intDesdeInt64(v)
		if !representable {
			return "", false
		}
	}
	ec := l.espacioDeImagen(st.Dict, recursos)
	nc := ec.componentes()
	if ec.clase == "Indexed" {
		nc = 1
	}
	if nc <= 0 || bpc <= 0 || bpc > 16 {
		return "", false
	}
	if ancho > math.MaxInt/(nc*bpc) {
		return "", false
	}
	decode := l.reales(primeroDe(st.Dict, "Decode", "D"))
	alfa := l.canalAlfa(st, recursos)
	if alfa == nil {
		alfa = l.mascaraDeClaveDeColor(st, datos, ancho, alto, nc, bpc)
	}

	bitsPorFila := ancho * nc * bpc
	bytesPorFila := (bitsPorFila + 7) / 8
	px := nuevosPixelesDeMuestras(ec, decode, nc, bpc, ancho*alto)
	if alfa == nil && nc*bpc == 1 {
		u := nuevaImagenDeUnBit(datos, px, ancho, alto, bytesPorFila)
		if l.soloRaster {
			// Sin expandir: la reducción por bloques la lee fila a fila, y solo
			// se expande entera si se pinta sin reducir.
			return l.comoDataPNG(u)
		}
		return l.comoDataPNG(u.expandida())
	}
	img := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	pintarMuestras(img, datos, px, ec.clase == "CMYK", nc*bpc, bytesPorFila, alfa)
	if alfa != nil && alfa.mayorQue(ancho, alto) {
		return l.comoDataPNG(componerConMascara(img, alfa))
	}
	return l.comoDataPNG(img)
}

// pintarMuestras deja en img el color de cada píxel, leído de sus muestras
// (bitsPorPixel desde el principio de su fila), y el alfa.
func pintarMuestras(img *image.NRGBA, datos []byte, px *pixelesDeMuestras, cmyk bool, bitsPorPixel, bytesPorFila int, alfa *mascaraAlfa) {
	ancho, alto := img.Rect.Dx(), img.Rect.Dy()
	// La opacidad de cada píxel sale de la máscara fila a fila, con las
	// columnas calculadas una vez: es lo que da valor, sin sus dos divisiones
	// por píxel. Una máscara mayor que la imagen no se usa aquí.
	alfas := make([]byte, ancho)
	for x := range alfas {
		alfas[x] = 255
	}
	var cols []int
	if alfa != nil && !alfa.mayorQue(ancho, alto) {
		cols = alfa.columnasDe(ancho)
	}
	for y := 0; y < alto; y++ {
		base := y * bytesPorFila
		desde := 0
		if cols != nil {
			alfa.filaDeValores(y, alto, cols, alfas)
		}
		if px.directo && bitsPorPixel == 24 {
			// RGB de 8 bits sin /Decode: los bytes del flujo son el color, y se
			// copian de tres en tres. Lo que el flujo trae a medias o no trae
			// sigue por color, como siempre.
			// Los píxeles enteros que trae el flujo en esta fila.
			n := 0
			if base < len(datos) {
				n = min(ancho, (len(datos)-base)/3)
			}
			// Una fila que empieza pasado el final no trae nada: datos[base:base]
			// solo vale mientras quepa en la capacidad.
			if n > 0 {
				src, fila, a := datos[base:base+3*n], img.Pix[y*img.Stride:y*img.Stride+4*n], alfas[:n]
				for x := range a {
					s, o := src[3*x:3*x+3:3*x+3], fila[4*x:4*x+4:4*x+4]
					o[0], o[1], o[2], o[3] = s[0], s[1], s[2], a[x]
				}
			}
			desde = n
		}
		for x := desde; x < ancho; x++ {
			// Las muestras que el flujo no trae —un Flate corto o dañado, un fax
			// que acaba antes— cuentan como cero, como en PDFium: pasan por
			// /Decode y por el espacio de color, así que salen negras en gris y
			// RGB, blancas con /Decode [1 0] y del primer color en una paleta. En
			// CMYK, PDFium no las convierte y salen negras, no blancas. Poppler
			// las deja en blanco, y así estaban aquí hasta medirlo con PDFium
			// (nueve páginas de los png-filters-*.pdf de qpdf).
			var r, g, b byte
			if (base*8+x*bitsPorPixel)/8 < len(datos) || !cmyk {
				r, g, b = px.color(datos, base*8+x*bitsPorPixel)
			}
			o := y*img.Stride + x*4
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = r, g, b, alfas[x]
		}
	}
}

// imagenDeUnBit es una imagen de un bit por píxel —un fax, un escaneo en
// blanco y negro, una máscara de imagen— sin expandir. Solo tiene dos colores,
// y cada byte de muestras son ocho píxeles que se copian de una tabla con los
// 256 que puede haber: una hoja a 600 ppp son 33 millones de píxeles, y leerlos
// de uno en uno era lo que más costaba de pintarla. Expandida son 135 MB; casi
// siempre se pinta mucho más pequeña, y la reducción por bloques la lee fila a
// fila (`fila`), así que solo se expande entera si se pinta sin reducir. Da los
// mismos píxeles que pintarMuestras; lo que el flujo no trae cuenta como cero,
// como allí.
//
// Sus colores son opacos o, en una máscara de imagen (estarcidoDeUnBit), uno es
// el transparente de ceros: con esos dos, NRGBA y RGBA son los mismos bytes, y
// las medias y lecturas que la tratan como RGBA dan lo mismo que con ella
// expandida.
type imagenDeUnBit struct {
	datos       []byte
	porFila     int
	ancho, alto int
	tabla       *[256][32]byte
	nrgba       *image.NRGBA
	colores     [2]color.NRGBA
}

func nuevaImagenDeUnBit(datos []byte, px *pixelesDeMuestras, ancho, alto, porFila int) *imagenDeUnBit {
	var colores [2]color.NRGBA
	for v := range colores {
		r, g, b := px.color([]byte{byte(v << 7)}, 0)
		colores[v] = color.NRGBA{R: r, G: g, B: b, A: 255}
	}
	return imagenDeUnBitEnColores(datos, colores, ancho, alto, porFila)
}

// imagenDeUnBitEnColores es la imagen con el color de los ceros y el de los
// unos ya calculados: opacos, o uno de ellos el transparente de ceros.
// La tabla de 8 KiB solo se arma al leer filas de imágenes grandes: un glifo
// Type 3 de 12×16 píxeles no paga 256 entradas en cada letra.
func imagenDeUnBitEnColores(datos []byte, colores [2]color.NRGBA, ancho, alto, porFila int) *imagenDeUnBit {
	return &imagenDeUnBit{
		datos: datos, porFila: porFila, ancho: ancho, alto: alto, colores: colores,
	}
}

func (m *imagenDeUnBit) ColorModel() color.Model { return color.NRGBAModel }

func (m *imagenDeUnBit) Bounds() image.Rectangle { return image.Rect(0, 0, m.ancho, m.alto) }

func (m *imagenDeUnBit) At(x, y int) color.Color {
	if !(image.Point{x, y}).In(m.Bounds()) {
		return color.NRGBA{}
	}
	var v byte
	if i := y*m.porFila + x/8; i < len(m.datos) {
		v = m.datos[i]
	}
	return m.colores[(v>>(7-x%8))&1]
}

// fila deja en dst, de 4·ancho bytes, los píxeles de la fila y: en RGBA o en
// NRGBA, que siendo opaca son los mismos.
func (m *imagenDeUnBit) fila(y int, dst []byte) {
	base := y * m.porFila
	if m.tabla == nil && m.ancho*m.alto < 256 {
		for x := 0; x < m.ancho; x++ {
			var v byte
			if i := base + x/8; i < len(m.datos) {
				v = m.datos[i]
			}
			c := m.colores[(v>>(7-x&7))&1]
			o := 4 * x
			dst[o], dst[o+1], dst[o+2], dst[o+3] = c.R, c.G, c.B, c.A
		}
		return
	}
	if m.tabla == nil {
		m.tabla = new([256][32]byte)
		for v := range m.tabla {
			for k := range 8 {
				c := m.colores[(v>>(7-k))&1]
				o := 4 * k
				m.tabla[v][o], m.tabla[v][o+1], m.tabla[v][o+2], m.tabla[v][o+3] = c.R, c.G, c.B, c.A
			}
		}
	}
	for x := 0; x < m.ancho; x += 8 {
		var v byte
		if i := base + x/8; i < len(m.datos) {
			v = m.datos[i]
		}
		copy(dst[4*x:], m.tabla[v][:])
	}
}

// opaca dice lo que diría Opaque de la imagen expandida: si ninguno de sus
// píxeles es del color transparente, cuando tiene uno. Lo que el flujo no trae
// es un cero.
func (m *imagenDeUnBit) opaca() bool {
	transparente := -1
	for v, c := range m.colores {
		if c.A != 0xff {
			if transparente >= 0 {
				return false
			}
			transparente = v
		}
	}
	if transparente < 0 {
		return true
	}
	for y := range m.alto {
		unos := m.unosEntre(y*m.porFila, 0, m.ancho)
		if transparente == 1 && unos > 0 || transparente == 0 && unos < m.ancho {
			return false
		}
	}
	return true
}

// estarcidoDeUnBit es imagenDeEstarcido de un color liso sin expandir: los
// píxeles que pintan son del color c, y los demás, transparentes. La muestra que
// pinta es el cero, o el uno con /Decode [1 0]. Lo que el flujo no trae no pinta,
// como allí, y un flujo corto cuenta como ceros: si el cero pinta, se completa
// con unos.
func estarcidoDeUnBit(datos []byte, ancho, alto int, invertir bool, c color.NRGBA) *imagenDeUnBit {
	porFila := (ancho + 7) / 8
	colores := [2]color.NRGBA{c, {}}
	if invertir {
		colores = [2]color.NRGBA{{}, c}
	} else if len(datos) < porFila*alto {
		completos := make([]byte, porFila*alto)
		copy(completos, datos)
		for i := len(datos); i < len(completos); i++ {
			completos[i] = 0xff
		}
		datos = completos
	}
	return imagenDeUnBitEnColores(datos, colores, ancho, alto, porFila)
}

// expandida es la imagen entera en NRGBA; se hace una vez.
func (m *imagenDeUnBit) expandida() *image.NRGBA {
	if m.nrgba == nil {
		img := image.NewNRGBA(m.Bounds())
		for y := range m.alto {
			m.fila(y, img.Pix[y*img.Stride:y*img.Stride+4*m.ancho])
		}
		m.nrgba = img
	}
	return m.nrgba
}

// pixelesDeMuestras da el color de cada píxel a partir de sus muestras crudas,
// con el mismo criterio que el resto del pintado (`espacioColor.css`), y
// recuerda el de cada combinación de muestras ya vista. Una hoja escaneada a
// 600 ppp son 33 millones de píxeles de solo dos valores, y pasar cada uno por
// la cadena CSS de su color costaba segundos por página.
type pixelesDeMuestras struct {
	ec      *espacioColor
	decode  []float64
	nc, bpc int
	maxVal  float64
	crudas  []uint32
	comp    []float64
	// tabla sirve a los píxeles de hasta 16 bits (gris, paletas, 1 bit…): el
	// cuarto byte dice si ya está. vistos, a los de hasta 64, con tope.
	tabla  [][4]byte
	vistos map[uint64][3]byte
	// ultimo es el color del píxel anterior, el de crudas, cuando no hay otro recuerdo.
	ultimo    [3]byte
	hayUltimo bool
	// falta es el de un píxel que el flujo no trae: todas sus muestras, cero. Puede
	// faltar casi toda la imagen.
	falta    [3]byte
	hayFalta bool
	// directo: RGB de 8 bits sin /Decode, cuyas muestras ya son el color. En
	// una foto casi cada píxel es distinto y recordarlos no ahorraba nada.
	directo bool
}

// maxColoresRecordados acota lo que se recuerda de una foto, donde casi cada
// píxel es un color distinto y recordar no ahorra nada.
const maxColoresRecordados = 1 << 16

// nuevosPixelesDeMuestras prepara la conversión de una imagen de `pixeles`
// píxeles: la tabla solo si no es mayor que la propia imagen.
func nuevosPixelesDeMuestras(ec *espacioColor, decode []float64, nc, bpc, pixeles int) *pixelesDeMuestras {
	p := &pixelesDeMuestras{
		ec: ec, decode: decode, nc: nc, bpc: bpc,
		maxVal: float64(int(1)<<uint(bpc) - 1),
		crudas: make([]uint32, nc), comp: make([]float64, nc),
		directo: ec != nil && ec.pasada == nil && ec.clase == "RGB" && bpc == 8 && len(decode) == 0,
	}
	if p.directo {
		return p
	}
	switch bits := nc * bpc; {
	case bits <= 8 || bits <= 16 && 1<<bits <= pixeles:
		p.tabla = make([][4]byte, 1<<bits)
	case bits <= 64:
		p.vistos = map[uint64][3]byte{}
	}
	return p
}

// color es el del píxel cuyas muestras empiezan en el bit `bit` de datos.
func (p *pixelesDeMuestras) color(datos []byte, bit int) (byte, byte, byte) {
	if i := bit >> 3; p.directo && i+2 < len(datos) {
		return datos[i], datos[i+1], datos[i+2]
	}
	falta := bit>>3 >= len(datos)
	if falta && p.hayFalta {
		return p.falta[0], p.falta[1], p.falta[2]
	}
	clave, igual := p.leerMuestras(datos, bit)
	if igual { // como el píxel de al lado: una imagen de muchas tintas es casi toda papel
		return p.ultimo[0], p.ultimo[1], p.ultimo[2]
	}
	if p.tabla != nil {
		if t := p.tabla[clave]; t[3] != 0 {
			return t[0], t[1], t[2]
		}
	} else if p.vistos != nil {
		if t, ok := p.vistos[clave]; ok {
			return t[0], t[1], t[2]
		}
	}
	for c, v := range p.crudas {
		p.comp[c] = componenteDeMuestra(p.ec, p.decode, c, float64(v), p.maxVal)
	}
	r, g, b := p.ec.rgb(p.comp)
	if falta {
		p.falta, p.hayFalta = [3]byte{r, g, b}, true
	}
	switch {
	case p.tabla != nil:
		p.tabla[clave] = [4]byte{r, g, b, 1}
	case p.vistos != nil && len(p.vistos) < maxColoresRecordados:
		p.vistos[clave] = [3]byte{r, g, b}
	case p.vistos == nil:
		p.ultimo, p.hayUltimo = [3]byte{r, g, b}, true
	}
	return r, g, b
}

// leerMuestras deja en crudas las del píxel que empieza en el bit `bit`. Devuelve
// las que caben en 64 bits juntas en una clave, y si son las del último color.
func (p *pixelesDeMuestras) leerMuestras(datos []byte, bit int) (clave uint64, igual bool) {
	igual = p.hayUltimo
	if i := bit >> 3; p.bpc == 8 && i+p.nc <= len(datos) {
		for c, v := range datos[i : i+p.nc] {
			igual = igual && p.crudas[c] == uint32(v)
			p.crudas[c] = uint32(v)
			clave = clave<<8 | uint64(v)
		}
		return clave, igual
	}
	for c := range p.crudas {
		v := leerBits(datos, bit+c*p.bpc, p.bpc)
		igual = igual && p.crudas[c] == v
		p.crudas[c] = v
		clave = clave<<uint(p.bpc) | uint64(v)
	}
	return clave, igual
}

// componenteDeMuestra lleva una muestra cruda (0…maxVal) al valor del
// componente c en su espacio, aplicando /Decode si lo hay.
func componenteDeMuestra(ec *espacioColor, decode []float64, c int, v, maxVal float64) float64 {
	switch {
	case ec.clase == "Indexed":
		// El índice NO se normaliza: es una posición en la paleta.
		if len(decode) >= 2 {
			v = decode[0] + v*(decode[1]-decode[0])/maxVal
		}
		return v
	case 2*c+1 < len(decode):
		return decode[2*c] + (v/maxVal)*(decode[2*c+1]-decode[2*c])
	case ec.clase == "Lab":
		return escalaLab(c, v/maxVal)
	default:
		return v / maxVal
	}
}

// maxPixelesComposicion acota la imagen que se rehace a la resolución de su
// máscara, salvo que la imagen ya fuera mayor.
const maxPixelesComposicion = 8 << 20

// componerConMascara rehace la imagen a la resolución de su máscara cuando esta
// tiene más (§11.6.5.3: las dos van al cuadrado unidad, cada una con la suya).
// Muestreada al revés, a la de la imagen, una silueta fina sobre un color plano
// de 2 × 2 —así exporta PowerPoint las flechas de una ecuación— desaparece.
func componerConMascara(img *image.NRGBA, alfa *mascaraAlfa) *image.NRGBA {
	b := img.Bounds()
	ancho, alto := b.Dx(), b.Dy()
	oa, oh := max(ancho, alfa.ancho), max(alto, alfa.alto)
	if tope := max(maxPixelesComposicion, ancho*alto); oa > tope/oh {
		f := math.Sqrt(float64(oa) * float64(oh) / float64(tope))
		oa, oh = max(1, int(float64(oa)/f)), max(1, int(float64(oh)/f))
	}
	out := image.NewNRGBA(image.Rect(0, 0, oa, oh))
	for y := 0; y < oh; y++ {
		fila := img.Pix[(y*alto/oh)*img.Stride:]
		for x := 0; x < oa; x++ {
			o, i := y*out.Stride+x*4, (x*ancho/oa)*4
			copy(out.Pix[o:o+3], fila[i:i+3])
			out.Pix[o+3] = alfa.valor(x, y, oa, oh)
		}
	}
	return out
}

// escalaLab devuelve el componente Lab en su rango real: sin esto, un a* de −128
// se leería como 0 y la imagen saldría lavada.
func escalaLab(c int, v float64) float64 {
	if c == 0 {
		return v * 100
	}
	return v*255 - 128
}

func (l *lienzo) espacioDeImagen(dict, recursos pdfDict) *espacioColor {
	cs := primeroDe(dict, "ColorSpace", "CS")
	if cs == nil {
		return l.enTintas(espacioGris)
	}
	// En una imagen en línea, /CS puede nombrar un recurso del /ColorSpace de la
	// página además de los espacios de dispositivo.
	if n, ok := l.d.resolver(cs).(pdfName); ok {
		switch n {
		case "G", "DeviceGray":
			return l.enTintas(l.espacioPorDefecto(n, espacioGris, recursos))
		case "RGB", "DeviceRGB":
			return l.enTintas(l.espacioPorDefecto(n, espacioRGB, recursos))
		case "CMYK", "DeviceCMYK":
			return l.enTintas(l.espacioPorDefecto(n, espacioCMYK, recursos))
		}
		if recursos != nil {
			if cat, ok := l.d.resolver(recursos["ColorSpace"]).(pdfDict); ok {
				if v, ok := cat[n]; ok {
					return l.espacio(v, 0)
				}
			}
		}
	}
	return l.espacio(cs, 0)
}

// leerBits saca un valor de `n` bits en el desplazamiento dado. Un PDF empaqueta
// 1, 2 y 4 bits por componente para ahorrar, y leerlos como bytes daría basura.
func leerBits(datos []byte, bitOff, n int) uint32 {
	if n == 8 {
		i := bitOff / 8
		if i >= len(datos) {
			return 0
		}
		return uint32(datos[i])
	}
	var v uint32
	for i := range n {
		idx := (bitOff + i) / 8
		if idx >= len(datos) {
			return v << uint(n-i)
		}
		v = v<<1 | uint32((datos[idx]>>uint(7-(bitOff+i)%8))&1)
	}
	return v
}

// --- Transparencia -----------------------------------------------------------

// mascaraAlfa es un canal alfa ya decodificado, con su propio tamaño: /SMask
// puede tener una resolución distinta de la imagen a la que acompaña.
type mascaraAlfa struct {
	datos       []byte // un byte por píxel
	ancho, alto int
}

// mayorQue dice si la máscara tiene más resolución que la imagen en algún eje.
func (m *mascaraAlfa) mayorQue(ancho, alto int) bool {
	return m.ancho > ancho || m.alto > alto
}

// columnasDe da, para una imagen de ancho píxeles, la columna de la máscara
// que muestrea cada uno: la división de valor, hecha una vez por columna.
func (m *mascaraAlfa) columnasDe(ancho int) []int {
	cols := make([]int, ancho)
	for x := range cols {
		cols[x] = x * m.ancho / max(ancho, 1)
	}
	return cols
}

// filaDeValores deja en dst[x] lo que da valor(x, y, len(cols), alto), con las
// columnas de columnasDe: una fila entera con una división.
func (m *mascaraAlfa) filaDeValores(y, alto int, cols []int, dst []byte) {
	if m.ancho <= 0 || m.alto <= 0 {
		for x := range cols {
			dst[x] = 255
		}
		return
	}
	base := y * m.alto / max(alto, 1) * m.ancho
	for x, sx := range cols {
		if i := base + sx; i >= 0 && i < len(m.datos) {
			dst[x] = m.datos[i]
		} else {
			dst[x] = 255
		}
	}
}

// valor muestrea el alfa reescalando por vecino más próximo, que para una
// máscara —que casi siempre es una silueta— no se distingue de interpolar.
func (m *mascaraAlfa) valor(x, y, ancho, alto int) byte {
	if m.ancho <= 0 || m.alto <= 0 {
		return 255
	}
	sx := x * m.ancho / max(ancho, 1)
	sy := y * m.alto / max(alto, 1)
	i := sy*m.ancho + sx
	if i < 0 || i >= len(m.datos) {
		return 255
	}
	return m.datos[i]
}

// canalAlfa decodifica /SMask (máscara suave, con 256 niveles) o el /Mask de
// estarcido (todo o nada).
func (l *lienzo) canalAlfa(st *pdfStream, recursos pdfDict) *mascaraAlfa {
	if sm, ok := l.d.resolver(st.Dict["SMask"]).(*pdfStream); ok {
		return l.mascaraDeGris(sm)
	}
	if mk, ok := l.d.resolver(st.Dict["Mask"]).(*pdfStream); ok {
		return l.mascaraDeEstarcido(mk)
	}
	// /Mask como array, la clave de color, compara las muestras tal cual vienen
	// y la aplica quien las tiene: mascaraDeClaveDeColor.
	_ = recursos
	return nil
}

// mascaraDeClaveDeColor aplica un /Mask en forma de array [min1 max1 … minn
// maxn] (§8.9.6.4): un píxel es transparente si cada componente, tal como viene
// en los datos —antes de /Decode y, en una paleta, el índice—, cae en su rango.
// Es como se recorta el fondo liso de una foto sin otra máscara; sin aplicarlo,
// el fondo tapaba lo que había debajo (perf_images_masks.pdf de pdf.js).
func (l *lienzo) mascaraDeClaveDeColor(st *pdfStream, datos []byte, ancho, alto, nc, bpc int) *mascaraAlfa {
	arr, ok := l.d.resolver(st.Dict["Mask"]).(pdfArray)
	if !ok || len(arr) < 2*nc {
		return nil
	}
	rangos := make([]uint32, 2*nc)
	for i := range rangos {
		v, ok := comoEntero(l.d.resolver(arr[i]))
		if !ok {
			return nil
		}
		switch {
		case v <= 0:
			rangos[i] = 0
		case v >= 1<<16:
			rangos[i] = 1 << 16
		default:
			rangos[i] = uint32(v)
		}
	}
	out := make([]byte, ancho*alto)
	bitsPorFila := (ancho*nc*bpc + 7) / 8 * 8
	for y := range alto {
		for x := range ancho {
			dentro := true
			for c := 0; c < nc && dentro; c++ {
				v := leerBits(datos, y*bitsPorFila+(x*nc+c)*bpc, bpc)
				dentro = v >= rangos[2*c] && v <= rangos[2*c+1]
			}
			if !dentro {
				out[y*ancho+x] = 255
			}
		}
	}
	return &mascaraAlfa{datos: out, ancho: ancho, alto: alto}
}

func (l *lienzo) mascaraDeGris(sm *pdfStream) *mascaraAlfa {
	ancho, alto := l.tamanoImagen(sm.Dict)
	bpc := 8
	if v, ok := comoEntero(l.d.resolver(sm.Dict["BitsPerComponent"])); ok {
		var representable bool
		bpc, representable = intDesdeInt64(v)
		if !representable {
			return nil
		}
	}
	paso := pasoDeReduccion(ancho, alto)
	if paso == 0 || bpc <= 0 || bpc > 16 || !cabeEnUnFlujo(ancho, alto, bpc) {
		return nil
	}
	datos, ok := l.muestrasDe(sm)
	if !ok {
		return nil
	}
	dec := l.reales(sm.Dict["Decode"])
	return reducirMascara(datos, ancho, alto, bpc, paso, func(v float64) byte {
		if len(dec) >= 2 {
			v = dec[0] + v*(dec[1]-dec[0])
		}
		return byteDe(v)
	})
}

func (l *lienzo) mascaraDeEstarcido(mk *pdfStream) *mascaraAlfa {
	if !esMascara(l, mk.Dict) {
		return nil
	}
	ancho, alto := l.tamanoImagen(mk.Dict)
	paso := pasoDeReduccion(ancho, alto)
	if paso == 0 || !cabeEnUnFlujo(ancho, alto, 1) {
		return nil
	}
	datos, ok := l.muestrasDe(mk)
	if !ok {
		return nil
	}
	invertir := false
	if dec := l.reales(mk.Dict["Decode"]); len(dec) >= 1 && dec[0] == 1 {
		invertir = true
	}
	// En /Mask el 1 TAPA (al revés que en una imagen-máscara); reducida, cada
	// píxel deja ver la parte de su bloque que no está tapada.
	return reducirMascara(datos, ancho, alto, 1, paso, func(v float64) byte {
		if invertir {
			return byteDe(v)
		}
		return byteDe(1 - v)
	})
}

// pasoDeReduccion dice de cuántas en cuántas muestras hay que promediar una
// máscara para que quepa en el tope de píxeles: 1 si ya cabe, 0 si es absurda.
// Una máscara enorme no se descarta: sin ella la imagen sale opaca, y una
// silueta de PowerPoint a 1 bit de 34.862 × 4.332 se pintaba como una barra
// negra (issue16263.pdf de pdf.js).
func pasoDeReduccion(ancho, alto int) int {
	if imagenDentroDelLimite(ancho, alto) {
		return 1
	}
	if ancho <= 0 || alto <= 0 || ancho > maxLadoMascara || alto > maxLadoMascara {
		return 0
	}
	// Se reduce hasta lo que cabe al componerla (componerConMascara), no hasta
	// el tope de una imagen: más resolución no se usaría.
	paso := 2
	for ceilDiv(ancho, paso) > maxPixelesComposicion/ceilDiv(alto, paso) {
		paso++
	}
	return paso
}

// cabeEnUnFlujo dice si las muestras de una máscara caben en lo que el lector
// descomprime (maxFlujoInflado). Flate falla al pasarse, pero run-length, LZW y
// ASCII85 truncan, y una máscara de 212 Mpx a 8 bits leída hasta el tope dejaba
// transparente lo que no se leyó: el último tercio de la página (issue19517.pdf
// de pdf.js). Sin saber qué hay ahí se pinta como antes, sin máscara, y sin
// descomprimir 128 MiB para tirarlos.
func cabeEnUnFlujo(ancho, alto, bpc int) bool {
	return alto*((ancho*bpc+7)/8) <= maxFlujoInflado
}

// maxLadoMascara acota el lado de una máscara que se reduce: recorrerla cuesta
// lo que mide, y más allá no hay datos que quepan en un flujo (maxFlujoInflado).
const maxLadoMascara = 1 << 20

// reducirMascara lee una máscara de `bpc` bits por muestra y la deja en
// ceil(ancho/paso) × ceil(alto/paso), con la media de cada bloque llevada a
// [0, 1] y pasada por `valor`. Con paso 1 es la lectura de siempre. Las filas
// que faltan en los datos cuentan como cero, como al leerlas de una en una.
func reducirMascara(datos []byte, ancho, alto, bpc, paso int, valor func(float64) byte) *mascaraAlfa {
	oa, oh := ceilDiv(ancho, paso), ceilDiv(alto, paso)
	maxVal := float64(int(1)<<uint(bpc) - 1)
	bitsPorFila := (ancho*bpc + 7) / 8 * 8
	out := make([]byte, oa*oh)
	if paso == 1 {
		for y := 0; y < alto; y++ {
			for x := 0; x < ancho; x++ {
				out[y*ancho+x] = valor(float64(leerBits(datos, y*bitsPorFila+x*bpc, bpc)) / maxVal)
			}
		}
		return &mascaraAlfa{datos: out, ancho: ancho, alto: alto}
	}
	suma := make([]uint32, oa*oh)
	filas := min(alto, len(datos)*8/bitsPorFila+1)
	for y := 0; y < filas; y++ {
		fila := suma[(y/paso)*oa:]
		for x := 0; x < ancho; x++ {
			fila[x/paso] += leerBits(datos, y*bitsPorFila+x*bpc, bpc)
		}
	}
	for oy := 0; oy < oh; oy++ {
		ch := min(paso, alto-oy*paso)
		for ox := 0; ox < oa; ox++ {
			cw := min(paso, ancho-ox*paso)
			out[oy*oa+ox] = valor(float64(suma[oy*oa+ox]) / (maxVal * float64(cw*ch)))
		}
	}
	return &mascaraAlfa{datos: out, ancho: oa, alto: oh}
}

// jpegDescartado dice si un JPEG válido tiene menos ancho o alto del que pide el
// diccionario de imagen del PDF (`bug_603518`): PDFium no pinta nada (queda
// blanco) en lugar de dejar un recuadro gris. Un JPEG cuya cabecera no se lee
// sigue yendo por el recuadro de lo ilegible; si solo difieren las componentes
// respecto a /ColorSpace, se pinta con los propios colores del JPEG.
func (l *lienzo) jpegDescartado(st *pdfStream, datos []byte) bool {
	cfg, err := configJPEG(datos)
	if err != nil {
		return false
	}
	ancho, alto := l.tamanoImagen(st.Dict)
	return ancho <= 0 || alto <= 0 || ancho > cfg.Width || alto > cfg.Height
}

// jpegCMYK decodifica un JPEG de cuatro componentes con la semántica del PDF:
// lo que sale del DCT son los valores de las tintas tal cual, y si hay que
// invertirlos lo dice /Decode (§8.9.5.2). Es lo que hacen Acrobat y Poppler, y
// por eso un Photoshop que guarda el CMYK invertido escribe /Decode
// [1 0 1 0 1 0 1 0]. Un visor de fotos —y la biblioteca de Go— invierte siempre
// que ve la marca de Adobe, y con eso un JPEG CMYK sin /Decode salía en
// negativo (cmykjpeg.pdf de pdf.js). Va siempre a PNG, también en el SVG: el
// navegador lo invertiría igual, y además no sabe de /Decode.
func (l *lienzo) jpegCMYK(st *pdfStream, datos []byte, recursos pdfDict) (string, bool) {
	cfg, err := configJPEG(datos)
	if err != nil || cfg.ColorModel != color.CMYKModel || !imagenDentroDelLimite(cfg.Width, cfg.Height) {
		return "", false
	}
	src, err := decodificarJPEG(datos)
	if err != nil {
		return "", false
	}
	c, ok := src.(*image.CMYK)
	if !ok {
		return "", false
	}
	// Go entrega 255 − el valor decodificado en los cuatro canales, también en
	// los YCCK. Se deshace y se aplica /Decode de una vez, en una tabla por canal.
	tabla := tablaDeDecode(l.reales(primeroDe(st.Dict, "Decode", "D")))
	// Un espacio de cuatro componentes que no es CMYK (DeviceN, Separation…) se
	// convierte por su camino; lo demás, incluido un diccionario que no dice
	// nada o dice otra cosa, como CMYK, que es lo que trae el JPEG.
	ec := l.espacioDeImagen(st.Dict, recursos)
	general := ec != nil && ec.clase != "CMYK" && ec.componentes() == 4
	if l.tintas != nil && !general {
		ec, general = l.enTintas(espacioCMYK), true
	}
	alfa := l.canalAlfa(st, recursos)
	b := c.Bounds()
	ancho, alto := b.Dx(), b.Dy()
	out := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	comp := make([]float64, 4)
	// El último píxel convertido: en las zonas planas de un gráfico se repite
	// fila tras fila y la conversión es lo que más cuesta.
	var previo [4]byte
	var r, g, bl byte
	hayPrevio := false
	for y := range alto {
		fila := c.Pix[c.PixOffset(b.Min.X, b.Min.Y+y):]
		dst := out.Pix[out.PixOffset(0, y):]
		for x := range ancho {
			if px := [4]byte(fila[4*x : 4*x+4]); !hayPrevio || px != previo {
				previo, hayPrevio = px, true
				for ch := range 4 {
					comp[ch] = tabla[ch][px[ch]]
				}
				if general {
					r, g, bl = ec.rgb(comp)
				} else {
					fr, fg, fb := rgbDeCMYK(comp[0], comp[1], comp[2], comp[3])
					r, g, bl = byteDe(fr), byteDe(fg), byteDe(fb)
				}
			}
			a := byte(255)
			if alfa != nil {
				a = alfa.valor(x, y, ancho, alto)
			}
			dst[4*x], dst[4*x+1], dst[4*x+2], dst[4*x+3] = r, g, bl, a
		}
	}
	return l.comoDataPNG(out)
}

// tablaDeDecode da el valor de cada muestra de un JPEG CMYK como lo entrega Go, al revés.
func tablaDeDecode(decode []float64) (tabla [4][256]float64) {
	for ch := range 4 {
		for v := range 256 {
			x := float64(255-v) / 255
			if 2*ch+1 < len(decode) {
				x = decode[2*ch] + x*(decode[2*ch+1]-decode[2*ch])
			}
			tabla[ch][v] = x
		}
	}
	return tabla
}

// recomponerConAlfa decodifica un JPEG solo para pegarle el canal alfa. Se hace
// únicamente cuando hay /SMask: sin transparencia el JPEG se reemite intacto, y
// recomprimirlo a PNG lo engordaría diez veces sin ganar nada.
func (l *lienzo) recomponerConAlfa(jpegDatos []byte, alfa *mascaraAlfa) (string, bool) {
	src, err := decodificarJPEG(jpegDatos)
	if err != nil {
		return "", false
	}
	b := src.Bounds()
	if b.Dx()*b.Dy() > maxPixelesImagen {
		return "", false
	}
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	// Fila a fila con el lector de CatmullRom, que da de cada píxel lo mismo
	// que At(x, y).RGBA() sin pasar por la interfaz color.Color, que reserva
	// memoria por píxel. Lo que no sabe leer (un JPEG CMYK) va por At.
	leer, _ := lectorDeFilas(src, b.Min.X, b.Max.X)
	var fila []uint32
	if leer != nil {
		fila = make([]uint32, 4*b.Dx())
	}
	cols, alfas := alfa.columnasDe(b.Dx()), make([]byte, b.Dx())
	for y := 0; y < b.Dy(); y++ {
		o := out.Pix[y*out.Stride : y*out.Stride+4*b.Dx()]
		alfa.filaDeValores(y, b.Dy(), cols, alfas)
		if leer == nil {
			for x, a := range alfas {
				r, g, bl, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
				p := o[4*x : 4*x+4 : 4*x+4]
				p[0], p[1], p[2], p[3] = byte(r>>8&0xFF), byte(g>>8&0xFF), byte(bl>>8&0xFF), a
			}
			continue
		}
		leer(b.Min.Y+y, fila)
		for x, a := range alfas {
			f, p := fila[4*x:4*x+3:4*x+3], o[4*x:4*x+4:4*x+4]
			p[0], p[1], p[2], p[3] = byte(f[0]>>8&0xFF), byte(f[1]>>8&0xFF), byte(f[2]>>8&0xFF), a
		}
	}
	return l.comoDataPNG(out)
}

// jpegPorElCaminoGeneral decodifica un JPEG a muestras y lo pasa por el camino
// de las imágenes crudas cuando servirlo tal cual lo pintaría mal: con un
// /Decode que no es la identidad (un JPEG invertido), con una clave de color en
// /Mask o en un espacio que no es gris ni RGB del dispositivo (una tinta plana de
// imprenta, Lab, CalRGB). Ni el navegador ni la biblioteca de Go saben de eso, y
// un /Decode [1 0 1 0 1 0] salía sin invertir (perf_images_masks.pdf de pdf.js).
func (l *lienzo) jpegPorElCaminoGeneral(st *pdfStream, datos []byte, recursos pdfDict) (string, bool) {
	ec := l.espacioDeImagen(st.Dict, recursos)
	_, claveDeColor := l.d.resolver(st.Dict["Mask"]).(pdfArray)
	if !claveDeColor && l.tintas == nil && decodeIdentidad(l.reales(primeroDe(st.Dict, "Decode", "D"))) &&
		(ec.clase == "Gray" || ec.clase == "RGB") {
		return "", false
	}
	cfg, err := configJPEG(datos)
	if err != nil || !imagenDentroDelLimite(cfg.Width, cfg.Height) {
		return "", false
	}
	img, err := decodificarJPEG(datos)
	if err != nil {
		return "", false
	}
	muestras, nc := muestrasDeJPEG(img)
	quiere := ec.componentes()
	if ec.clase == "Indexed" {
		quiere = 1
	}
	if nc == 0 || nc != quiere && l.tintas == nil {
		return "", false
	}
	dict := maps.Clone(st.Dict)
	for _, k := range []pdfName{"Filter", "F", "DecodeParms", "DP"} {
		delete(dict, k)
	}
	if nc != quiere {
		// En pantalla se pinta con los colores del JPEG, diga lo que diga el PDF.
		delete(dict, "CS")
		dict["ColorSpace"] = pdfName("DeviceRGB")
		if nc == 1 {
			dict["ColorSpace"] = pdfName("DeviceGray")
		}
	}
	b := img.Bounds()
	dict["Width"], dict["Height"], dict["BitsPerComponent"] = int64(b.Dx()), int64(b.Dy()), int64(8)
	return l.muestrasComoPNG(&pdfStream{Dict: dict, Num: st.Num, Gen: st.Gen}, muestras, recursos)
}

// decodeIdentidad dice si un /Decode deja las muestras como están: ausente o
// con todos sus pares en [0 1].
func decodeIdentidad(decode []float64) bool {
	for i := 0; i+1 < len(decode); i += 2 {
		if decode[i] != 0 || decode[i+1] != 1 {
			return false
		}
	}
	return true
}

// muestrasDeJPEG deja un JPEG ya decodificado en muestras de 8 bits, fila a fila
// y sin relleno: una por píxel en gris y tres (R, G, B) en color. El CMYK va por
// jpegCMYK, que sabe de su inversión; aquí devuelve 0 componentes.
func muestrasDeJPEG(img image.Image) ([]byte, int) {
	b := img.Bounds()
	ancho, alto := b.Dx(), b.Dy()
	switch m := img.(type) {
	case *image.Gray:
		out := make([]byte, ancho*alto)
		for y := range alto {
			copy(out[y*ancho:(y+1)*ancho], m.Pix[m.PixOffset(b.Min.X, b.Min.Y+y):])
		}
		return out, 1
	case *image.YCbCr:
		out := make([]byte, 3*ancho*alto)
		f := filasDeJPEG(m)
		for y := range alto {
			luma, cb, cr := f.planos(b.Min.X, b.Max.X, b.Min.Y+y)
			for x, v := range luma {
				r, g, bl := rgbDeYCC(v, cb[x], cr[x])
				p := out[3*(y*ancho+x):][:3]
				p[0], p[1], p[2] = r, g, bl
			}
		}
		return out, 3
	case *image.RGBA:
		// Un JPEG de tres componentes con la marca de Adobe sin transformar.
		out := make([]byte, 3*ancho*alto)
		for y := range alto {
			fila := m.Pix[m.PixOffset(b.Min.X, b.Min.Y+y):]
			for x := range ancho {
				copy(out[3*(y*ancho+x):], fila[4*x:4*x+3])
			}
		}
		return out, 3
	}
	return nil, 0
}

func comoDataPNG(img image.Image) (string, bool) {
	datos, ok := bytesPNG(img)
	if !ok {
		return "", false
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(datos), true
}

// comoDataPNG del lienzo guarda la imagen ya decodificada y, si nadie va a leer
// el SVG, SE AHORRA CODIFICARLA: codificar un PNG para volver a decodificarlo
// acto seguido y rasterizarlo sería un viaje de ida y vuelta sin nada dentro,
// y en un escaneo es la parte cara de la página.
func (l *lienzo) comoDataPNG(img image.Image) (string, bool) {
	l.ultimaImagen = img
	if l.soloRaster {
		return "raster", true
	}
	return comoDataPNG(img)
}

// imagenParaRaster devuelve el mapa de bits a pintar: el que acaba de construir
// el camino de muestras, o el JPEG que se reemite sin tocar, decodificado.
func (l *lienzo) imagenParaRaster(href string) image.Image {
	if l.ultimaImagen != nil {
		return l.ultimaImagen
	}
	_, b64, ok := strings.Cut(href, ";base64,")
	if !ok {
		return nil
	}
	datos, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil
	}
	var img image.Image
	if strings.HasPrefix(href, "data:image/jpeg;") {
		img, err = decodificarJPEG(datos)
	} else {
		img, _, err = image.Decode(bytes.NewReader(datos))
	}
	if err != nil {
		return nil
	}
	return img
}

// bytesPNG codifica la imagen. La compresión por defecto ya deja el PNG pequeño;
// la máxima tarda el triple para ahorrar un 3 %, y aquí quien espera es el
// usuario mirando la página.
func bytesPNG(img image.Image) ([]byte, bool) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, false
	}
	return buf.Bytes(), true
}

// --- Imágenes en línea -------------------------------------------------------

// imagenEnLinea atiende `BI … ID <datos crudos> EI`. Los datos NO son tokens, así
// que hay que saltarlos con el lexer en la mano: dejar que el intérprete los
// parsee produciría operadores inventados a partir de bytes de píxel.
func (e *ejecucion) imagenEnLinea(lx *pdfLexer) {
	dict, ok := e.diccionarioEnLinea(lx)
	if !ok {
		return
	}
	if !e.recortadoPorDCT && primerFiltroDCT(e.l.d, dict) {
		e.recortadoPorDCT = true
		lx.buf = lx.buf[:max(lx.pos, len(lx.buf)-bytesPerdidosTrasDCT)]
	}
	datos, cerrada := e.datosEnLinea(lx, dict)
	if e.l.recolectando || !cerrada {
		// Como en `Do`, al recolectar no se pinta. Y una imagen a la que no
		// sigue su EI tampoco: PDFium la descarta aunque sus datos estén
		// completos (lo que venía detrás ya se lo ha tragado la búsqueda).
		return
	}
	// Sus bytes salen del contenido, ya descifrado con el resto del flujo: en
	// un documento protegido, descifrarlos otra vez como si fueran un objeto
	// los dejaba en nada, y la imagen desaparecía.
	e.l.dibujarImagen(e, &pdfStream{Dict: dict, Raw: datos, sinCifrar: true})
}

// saltarImagenEnLinea deja el lexer detrás de la imagen en línea que abre `BI`,
// sin pintarla. Es lo que necesita quien recorre el contenido para leer o
// cambiar su texto: sin saltarla, un `(` entre los bytes de la imagen abría una
// cadena que se tragaba el resto de la página, y editar solo veía el texto que
// iba antes de la primera imagen (survey.pdf de PDFBox, de Ghostscript, que
// escribe en línea las imágenes pequeñas).
func (e *ejecucion) saltarImagenEnLinea(lx *pdfLexer) {
	if dict, ok := e.diccionarioEnLinea(lx); ok {
		e.datosEnLinea(lx, dict)
	}
}

// diccionarioEnLinea lee las claves de una imagen en línea hasta su ID y deja el
// lexer al principio de sus datos. Falso si el flujo se acaba antes.
func (e *ejecucion) diccionarioEnLinea(lx *pdfLexer) (pdfDict, bool) {
	dict := pdfDict{}
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			return nil, false
		}
		if lx.aceptaPalabra("ID") {
			break
		}
		if lx.byteActual() != '/' {
			// Cualquier cosa que no sea una clave antes de ID es un flujo roto.
			lx.pos++
			continue
		}
		clave := lx.nombre()
		antes := lx.pos
		valor, err := e.l.d.parsearObjeto(lx)
		if err != nil || lx.pos == antes {
			lx.pos = antes + 1
			continue
		}
		dict[clave] = valor
	}
	// Exactamente UN byte de separación tras ID (§8.9.7).
	if lx.pos < len(lx.buf) && esEspacioPDF(lx.buf[lx.pos]) {
		lx.pos++
	}
	completarClavesEnLinea(dict)
	return dict, true
}

// datosEnLinea son los bytes de la imagen en línea que empiezan en el lexer, que
// queda detrás de su EI. cerrada es falso si no se encontró el EI.
func (e *ejecucion) datosEnLinea(lx *pdfLexer, dict pdfDict) ([]byte, bool) {
	inicio := lx.pos
	var fin, ei int
	var cerrada bool
	if n, ok := e.longitudSinFiltro(dict); ok {
		fin, ei, cerrada = buscarEITrasDatos(lx.buf, inicio, n)
	} else {
		fin, ei, cerrada = buscarFinDeImagen(lx.buf, inicio)
	}
	lx.pos = ei
	lx.aceptaPalabra("EI")
	return lx.buf[inicio:fin], cerrada
}

// bytesPerdidosTrasDCT: en cuanto PDFium lee una imagen en línea cuyo primer
// filtro es DCT, deja de ver los dos últimos bytes del flujo que la contiene
// (el de la página, ya juntado, o el de un formulario). Medido en caja negra:
// un `f` final necesita dos bytes detrás para ejecutarse, `re f* ` se pinta
// como `re f`, y el EI de una imagen que acaba el flujo con un solo salto de
// línea detrás ya no se encuentra, así que esa imagen no sale. Pasa una vez
// por flujo, haya una imagen JPEG o varias. Es lo que deja sin la tercera
// imagen a damaged-inline-image.pdf de qpdf.
const bytesPerdidosTrasDCT = 2

// primerFiltroDCT dice si los datos de la imagen en línea se decodifican
// primero como JPEG. Con /AHx delante no pasa: PDFium encuentra el final por
// el `>` del hexadecimal.
func primerFiltroDCT(d *PDFDoc, dict pdfDict) bool {
	filtros := nombresDeFiltro(d.resolver(dict["Filter"]), d.resolver)
	return len(filtros) > 0 && (filtros[0] == "DCTDecode" || filtros[0] == "DCT")
}

// clavesAbreviadas son las claves de una imagen en línea (§8.9.7, tabla 92)
// con su nombre completo.
var clavesAbreviadas = [...][2]pdfName{
	{"BPC", "BitsPerComponent"},
	{"CS", "ColorSpace"},
	{"D", "Decode"},
	{"DP", "DecodeParms"},
	{"F", "Filter"},
	{"H", "Height"},
	{"IM", "ImageMask"},
	{"I", "Interpolate"},
	{"W", "Width"},
}

// completarClavesEnLinea copia cada abreviatura de una imagen en línea a su
// nombre completo, para que el resto del código lea una sola clave. Si vienen
// las dos, manda la abreviatura, que es como se escribe una imagen en línea:
// la prueba de la PDF Association (issue14256 de pdf.js) trae las abreviadas
// bien y las completas mal, y PDFium pinta sus ocho imágenes iguales. Aquí
// ganaba la completa, y salían seis con otro tamaño, otro filtro u otros
// colores. Los valores abreviados (/RGB, /AHx…) ya los entiende quien los lee.
func completarClavesEnLinea(dict pdfDict) {
	for _, par := range clavesAbreviadas {
		if v, ok := dict[par[0]]; ok {
			dict[par[1]] = v
		}
	}
}

// longitudSinFiltro es lo que ocupan los datos de una imagen en línea sin
// filtro: filas de ancho×componentes×bits redondeadas al byte, por el alto.
// PDFium lee exactamente eso antes de buscar el EI, así que un `EI` pegado al
// último byte (los glifos de tipo 3 de bug1513120 de pdf.js) cierra la imagen
// y uno que cae por casualidad dentro de los píxeles no la corta. Sin filtro
// conocido, o sin tamaño, profundidad o espacio de color legibles, no se sabe.
func (e *ejecucion) longitudSinFiltro(dict pdfDict) (int, bool) {
	l := e.l
	if f := l.d.resolver(dict["Filter"]); f != nil {
		if a, ok := f.(pdfArray); !ok || len(a) > 0 {
			return 0, false
		}
	}
	ancho, alto := l.tamanoImagen(dict)
	const maxLado = 1 << 20
	if ancho <= 0 || alto <= 0 || ancho > maxLado || alto > maxLado {
		return 0, false
	}
	bits, comps := 1, 1
	if !esMascara(l, dict) {
		b, ok := comoEntero(l.d.resolver(primeroDe(dict, "BitsPerComponent", "BPC")))
		if !ok || (b != 1 && b != 2 && b != 4 && b != 8 && b != 16) ||
			l.espacioDeImagenDesconocido(dict, e.recursos) {
			return 0, false
		}
		bits, comps = int(b), l.espacioDeImagen(dict, e.recursos).componentes()
	}
	fila := (int64(ancho)*int64(comps)*int64(bits) + 7) / 8
	total := fila * int64(alto)
	if total > math.MaxInt32 {
		return 0, false
	}
	return int(total), true
}

// buscarEITrasDatos cierra una imagen de longitud conocida: los datos son los
// n bytes desde `desde`, y el EI es el primero que va como palabra suelta a
// partir de ahí —justo detrás del último byte, o tras un espacio o un
// delimitador, y seguido de otro o del final—. Lo que haya en medio se salta,
// como PDFium; si faltan bytes o no hay EI, la imagen no se cierra.
func buscarEITrasDatos(buf []byte, desde, n int) (fin, ei int, ok bool) {
	fin = desde + n
	if n < 0 || fin > len(buf) {
		return len(buf), len(buf), false
	}
	for i := fin; i+1 < len(buf); i++ {
		if buf[i] != 'E' || buf[i+1] != 'I' {
			continue
		}
		if i > fin && !esEspacioPDF(buf[i-1]) && !esDelimitadorPDF(buf[i-1]) {
			continue
		}
		if i+2 < len(buf) && !esEspacioPDF(buf[i+2]) && !esDelimitadorPDF(buf[i+2]) {
			continue
		}
		return fin, i, true
	}
	return fin, len(buf), false
}

// buscarFinDeImagen localiza el `EI` que cierra los datos. El delimitador puede
// aparecer por casualidad dentro de los píxeles, así que se exige que vaya
// rodeado de espacios y que lo que sigue parezca un operador y no más bytes
// binarios: es la heurística que usan todos los lectores, porque la
// especificación no da longitud. Devuelve dónde acaban los datos, dónde está
// el EI y si lo hay; sin EI, el final del flujo y false.
func buscarFinDeImagen(buf []byte, desde int) (fin, ei int, ok bool) {
	for i := desde; i+1 < len(buf); i++ {
		if buf[i] != 'E' || buf[i+1] != 'I' {
			continue
		}
		if i > desde && !esEspacioPDF(buf[i-1]) {
			continue
		}
		if i+2 < len(buf) && !esEspacioPDF(buf[i+2]) && !esDelimitadorPDF(buf[i+2]) {
			continue
		}
		fin := i
		if fin > desde {
			fin-- // el espacio de delante pertenece al delimitador, no a los datos
		}
		return fin, i, true
	}
	return len(buf), len(buf), false
}
