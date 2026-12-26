// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Censura de una imagen en SU espacio de color, sobre las muestras crudas.
//
// El camino de siempre (imagenCensurada) lleva la imagen a RGBA: cuatro bytes por
// píxel. Un escaneo A4 de un bit a 600 ppp son 35 Mpx: 139 MiB como RGBA y 4 MiB
// como lo que es. Aquí se censura sin salir de lo que es —las muestras tal cual
// las deja el filtro (Flate, LZW, CCITT, JBIG2…), con su espacio de color, sus
// bits por componente y su /Decode— y se recorre fila a fila sin una máscara de un
// byte por píxel. Los píxeles de la zona se SOBRESCRIBEN con un valor fijo (el
// más oscuro que ese espacio sabe pintar) y la imagen sale entera con Flate, sin
// pérdida: fuera de la zona no cambia ni un bit, y una máscara por color (/Mask
// como array), que compara valores ANTES de convertirlos, sigue valiendo.
//
// La garantía es la de siempre: los datos de la zona no viajan. El original deja
// de estar en los recursos de la página y la imagen nueva lleva en esos píxeles
// un valor que no depende de lo que hubiera.
//
// Lo que NO pasa por aquí, y se dice: JPEG (se decodifica entero o nada) y JPEG
// 2000 (su decodificador tiene sus propios topes); y un fax cuyo /Columns no es
// su /Width, que cada lector desenrolla con un ancho distinto y no se puede
// saber qué píxeles caen en la zona.
package pdf

import (
	"errors"
	"maps"
)

// errSinMuestras dice que la imagen no se puede leer como muestras crudas; quien
// llama vuelve a su negativa de siempre.
var errSinMuestras = errors.New("pdf: la imagen no se puede leer como muestras crudas")

// maxCandidatosIndexados acota las entradas de paleta que se prueban para
// elegir el color más oscuro.
const maxCandidatosIndexados = 4096

// formatoMuestras es cómo están empaquetadas las muestras de una imagen.
type formatoMuestras struct {
	nc, bpc int
	ec      *espacioColor
	cs      pdfObj // el /ColorSpace que lleva la imagen nueva; nil en una máscara
	decode  []float64
	// clave es la máscara por color (/Mask como array): un mínimo y un máximo
	// crudos por componente. Lo que cae dentro no se pinta.
	clave []uint32
}

// enClave dice si unas muestras caen en la máscara por color, que las vuelve
// transparentes.
func (f formatoMuestras) enClave(cand []uint32) bool {
	if len(f.clave) < 2*len(cand) {
		return false
	}
	for k, v := range cand {
		if v < f.clave[2*k] || v > f.clave[2*k+1] {
			return false
		}
	}
	return true
}

func (f formatoMuestras) porFila(w int) int { return (w*f.nc*f.bpc + 7) / 8 }

// reservarMuestras gasta del presupuesto lo que ocupan las muestras de una imagen.
func (c *censor) reservarMuestras(nombre pdfName, w, h, n int) error {
	if n <= 0 || n > maxBytesMuestrasRedaccion || n > c.pres.muestras {
		return c.imagenDemasiado(nombre, w, h)
	}
	c.pres.muestras -= n
	return nil
}

// imagenPorMuestras censura la imagen sobre sus muestras. errSinMuestras si no se
// pueden leer así.
func (c *censor) imagenPorMuestras(l *lienzo, st *pdfStream, ctm matrizPDF, nombre pdfName,
	base pdfDict, w, h int,
) (*xobjNuevo, error) {
	f, ok := c.formatoDeMuestras(l, st, w)
	if !ok {
		return nil, errSinMuestras
	}
	clave, _ := c.doc.resolver(st.Dict["Mask"]).(pdfArray)
	for _, v := range clave {
		n, _ := comoInt(c.doc.resolver(v))
		switch {
		case n <= 0:
			f.clave = append(f.clave, 0)
		case n >= 0xFFFF:
			f.clave = append(f.clave, 0xFFFF)
		default:
			f.clave = append(f.clave, uint32(n))
		}
	}
	datos, err := c.leerMuestras(l, st, nombre, w, h, f)
	if err != nil {
		return nil, err
	}
	n, ok := c.pintarZonaEnMuestras(datos, f.porFila(w), ctm, w, h, f.nc, f.bpc, muestraExtrema(f, false))
	if !ok {
		return nil, c.imagenDemasiado(nombre, w, h)
	}
	if n == 0 {
		return nil, errNadaQueCensurar
	}
	// Por color, la clave se compara con estas mismas muestras: sigue valiendo.
	return c.sustitutaEnSuEspacio(l, st, ctm, nombre, base, f, "FlateDecode", comprimirFlate(datos), clave)
}

// sustitutaEnSuEspacio arma la imagen que sustituye a una censurada sin salir de
// su espacio de color —por sus muestras o por los planos de su JPEG—: los mismos
// bits, espacio, /Decode e /Intent, los datos nuevos con su filtro, y la máscara
// suave o de estarcido también censuradas. `clave` es la máscara por color, o nil.
func (c *censor) sustitutaEnSuEspacio(l *lienzo, st *pdfStream, ctm matrizPDF, nombre pdfName,
	base pdfDict, f formatoMuestras, filtro pdfName, datos []byte, clave pdfArray,
) (*xobjNuevo, error) {
	dict := pdfDict{}
	maps.Copy(dict, base)
	dict["BitsPerComponent"] = int64(f.bpc)
	dict["ColorSpace"] = f.cs
	dict["Filter"] = filtro
	if d := primeroDe(st.Dict, "Decode", "D"); d != nil && len(f.decode) > 0 {
		dict["Decode"] = d
	}
	if v, ok := st.Dict["Intent"]; ok {
		dict["Intent"] = v
	}
	if clave != nil {
		dict["Mask"] = clave
	}
	nuevo := &xobjNuevo{dict: dict, datos: datos}
	var err error
	// La máscara suave y la de estarcido son una silueta: también se censuran.
	if sm, ok := c.doc.resolver(st.Dict["SMask"]).(*pdfStream); ok {
		if nuevo.smask, err = c.anexoPorMuestras(l, sm, ctm, nombre, false); err != nil {
			return nil, err
		}
	}
	if mk, ok := c.doc.resolver(st.Dict["Mask"]).(*pdfStream); ok {
		if nuevo.mask, err = c.anexoPorMuestras(l, mk, ctm, nombre, true); err != nil {
			return nil, err
		}
	}
	return nuevo, nil
}

// anexoPorMuestras censura la máscara suave (/SMask) o de estarcido (/Mask) de
// una imagen. En la zona quedan OPACAS: así se ve el negro de la imagen, y la
// silueta que hubiera ahí deja de estar.
func (c *censor) anexoPorMuestras(l *lienzo, st *pdfStream, ctm matrizPDF, nombre pdfName,
	estarcido bool,
) (*xobjNuevo, error) {
	w, h := l.tamanoImagen(st.Dict)
	if w <= 0 || h <= 0 || w > 1<<16 || h > 1<<16 {
		return nil, c.imagenIlegible(nombre, "tiene una máscara sin tamaño válido")
	}
	f, ok := c.formatoDeAnexo(l, st, w, estarcido)
	if !ok {
		return nil, c.imagenIlegible(nombre, "tiene una máscara que no se puede leer")
	}
	datos, err := c.leerMuestras(l, st, nombre, w, h, f)
	if err != nil {
		return nil, err
	}
	if _, ok := c.pintarZonaEnMuestras(datos, f.porFila(w), ctm, w, h, 1, f.bpc, opacoDeAnexo(f, estarcido)); !ok {
		return nil, c.imagenDemasiado(nombre, w, h)
	}
	dict := pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Image"),
		"Width": int64(w), "Height": int64(h), "BitsPerComponent": int64(f.bpc),
		"Filter": pdfName("FlateDecode"),
	}
	if estarcido {
		dict["ImageMask"] = true
	} else {
		dict["ColorSpace"] = pdfName("DeviceGray")
	}
	for _, k := range []pdfName{"Decode", "Matte"} {
		if v, ok := st.Dict[k]; ok {
			dict[k] = v
		}
	}
	return &xobjNuevo{dict: dict, datos: comprimirFlate(datos)}, nil
}

// formatoDeAnexo es cómo vienen las muestras de una máscara: las dos son de un
// solo canal en gris, digan lo que digan de su espacio, y la de estarcido y la
// que va en fax o JBIG2, de un bit.
func (c *censor) formatoDeAnexo(l *lienzo, st *pdfStream, w int, estarcido bool) (formatoMuestras, bool) {
	f := formatoMuestras{nc: 1, bpc: 1, ec: espacioGris, decode: l.reales(st.Dict["Decode"])}
	if bpc, hay := comoInt(c.doc.resolver(st.Dict["BitsPerComponent"])); hay && !estarcido && !esBitonal(c.doc, st) {
		f.bpc = bpc
	}
	ok := c.filtroDeMuestras(l, st, w) && (f.bpc == 1 || f.bpc == 2 || f.bpc == 4 || f.bpc == 8 || f.bpc == 16)
	return f, ok
}

// opacoDeAnexo es el valor que deja opaca una máscara: en /Mask el 1 TAPA, así
// que es 0; en /SMask, el máximo. /Decode los invierte.
func opacoDeAnexo(f formatoMuestras, estarcido bool) []uint32 {
	if !estarcido {
		return muestraExtrema(f, true)
	}
	if len(f.decode) >= 1 && f.decode[0] == 1 {
		return []uint32{1}
	}
	return []uint32{0}
}

// filtroDeMuestras dice si el último filtro de imagen deja muestras crudas que
// este camino sabe leer: ninguno, o un fax/JBIG2 del ancho de la imagen.
func (c *censor) filtroDeMuestras(l *lienzo, st *pdfStream, w int) bool {
	for _, f := range c.doc.listaDeNombres(st.Dict["Filter"]) {
		switch f {
		case "CCITTFaxDecode", "CCF":
			return l.parametrosDelFax(st).Columnas == w
		case "JBIG2Decode":
			return true
		case "DCTDecode", "DCT", "JPXDecode":
			return false
		}
	}
	return true
}

// esBitonal dice si la imagen va en fax o JBIG2, que se decodifican a un bit.
func esBitonal(d *PDFDoc, st *pdfStream) bool {
	for _, f := range d.listaDeNombres(st.Dict["Filter"]) {
		if f == "CCITTFaxDecode" || f == "CCF" || f == "JBIG2Decode" {
			return true
		}
	}
	return false
}

// formatoDeMuestras averigua cómo vienen las muestras: componentes, bits y
// espacio de color. false si el camino no las sabe leer.
func (c *censor) formatoDeMuestras(l *lienzo, st *pdfStream, w int) (formatoMuestras, bool) {
	if !c.filtroDeMuestras(l, st, w) {
		return formatoMuestras{}, false
	}
	if esBitonal(c.doc, st) {
		// El fax y JBIG2 salen a un bit en el espacio de la imagen si es de un
		// componente —una paleta que dice que el 0 es blanco se respeta, como al
		// pintar— y si no, en gris con 0 = negro (streamComoBitonal).
		if f, ok := c.formatoDeEspacio(l, st, 1); ok && espacioDeUnBit(f.ec) {
			return f, true
		}
		return formatoMuestras{
			nc: 1, bpc: 1, ec: espacioGris, cs: pdfName("DeviceGray"),
			decode: l.reales(primeroDe(st.Dict, "Decode", "D")),
		}, true
	}
	bpc, ok := comoInt(c.doc.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC")))
	if !ok || (bpc != 1 && bpc != 2 && bpc != 4 && bpc != 8 && bpc != 16) {
		return formatoMuestras{}, false
	}
	return c.formatoDeEspacio(l, st, bpc)
}

// formatoDeEspacio es el formato de unas muestras de `bpc` bits en el espacio de
// color de la imagen. false si el espacio no se puede escribir en una imagen nueva.
func (c *censor) formatoDeEspacio(l *lienzo, st *pdfStream, bpc int) (formatoMuestras, bool) {
	cs := c.espacioParaEscribir(primeroDe(st.Dict, "ColorSpace", "CS"), 0)
	ec := l.espacioDeImagen(st.Dict, c.recursos)
	if cs == nil || ec == nil || ec.clase == "Pattern" {
		return formatoMuestras{}, false
	}
	nc := ec.componentes()
	if ec.clase == "Indexed" {
		nc = 1
	}
	if nc <= 0 || nc > 32 {
		return formatoMuestras{}, false
	}
	return formatoMuestras{
		nc: nc, bpc: bpc, ec: ec, cs: cs,
		decode: l.reales(primeroDe(st.Dict, "Decode", "D")),
	}, true
}

// espacioParaEscribir devuelve el /ColorSpace que puede llevar una imagen NUEVA
// (un XObject): las abreviaturas de una imagen en línea (/G, /RGB, /I…) pasan a su
// nombre completo y un nombre de recurso, a lo que nombra.
func (c *censor) espacioParaEscribir(cs pdfObj, prof int) pdfObj {
	if prof > 4 {
		return nil
	}
	switch v := cs.(type) {
	case pdfName:
		switch v {
		case "G", "DeviceGray":
			return pdfName("DeviceGray")
		case "RGB", "DeviceRGB":
			return pdfName("DeviceRGB")
		case "CMYK", "DeviceCMYK":
			return pdfName("DeviceCMYK")
		}
		catalogo, _ := c.doc.resolver(c.recursos["ColorSpace"]).(pdfDict)
		if r, ok := catalogo[v]; ok {
			return c.espacioParaEscribir(r, prof+1)
		}
		return nil
	case pdfArray:
		out := append(pdfArray(nil), v...)
		if len(out) >= 2 {
			if f, _ := c.doc.resolver(out[0]).(pdfName); f == "I" || f == "Indexed" {
				out[0] = pdfName("Indexed")
				if out[1] = c.espacioParaEscribir(out[1], prof+1); out[1] == nil {
					return nil
				}
			}
		}
		return out
	case pdfRef:
		return c.espacioParaEscribir(c.doc.resolver(v), prof+1)
	}
	return nil
}

// leerMuestras devuelve exactamente las filas de la imagen: lo que falta al final
// de un flujo corto se rellena con ceros, como lo pinta el motor.
func (c *censor) leerMuestras(l *lienzo, st *pdfStream, nombre pdfName, w, h int, f formatoMuestras) ([]byte, error) {
	hace := f.porFila(w) * h
	if err := c.reservarMuestras(nombre, w, h, hace); err != nil {
		return nil, err
	}
	datos, terminal, err := c.doc.datosDeFlujoHasta(st)
	if err != nil {
		return nil, c.imagenIlegible(nombre, "no se puede leer: "+err.Error())
	}
	switch terminal {
	case "":
	case "CCITTFaxDecode", "CCF":
		datos, err = descomprimirCCITT(datos, l.parametrosDelFax(st))
	case "JBIG2Decode":
		datos, err = l.descomprimirJBIG2DeFlujo(st, datos)
	default:
		return nil, errSinMuestras
	}
	if err != nil {
		return nil, c.imagenIlegible(nombre, "no se puede decodificar")
	}
	if len(datos) >= hace {
		return datos[:hace:hace], nil
	}
	completos := make([]byte, hace)
	copy(completos, datos)
	return completos, nil
}

// pintarZonaEnMuestras escribe `valor` en los píxeles de la zona, componente a
// componente. Devuelve cuántos ha pintado y false si se pasa del presupuesto de
// píxeles recorridos, que se comprueba ENTERO antes de tocar nada.
func (c *censor) pintarZonaEnMuestras(datos []byte, porFila int, ctm matrizPDF, w, h, nc, bpc int,
	valor []uint32,
) (int, bool) {
	restantes := c.pres.visitas
	if _, ok := recorrerZonas(nil, ctm, w, h, c.zonas, &restantes); !ok {
		return 0, false
	}
	return recorrerZonas(func(j, ilo, ihi int) int {
		fila := datos[j*porFila : (j+1)*porFila]
		for i := ilo; i <= ihi; i++ {
			for k := range nc {
				escribirBits(fila, (i*nc+k)*bpc, bpc, valor[k])
			}
		}
		return ihi - ilo + 1
	}, ctm, w, h, c.zonas, &c.pres.visitas)
}

// escribirBits escribe los `n` bits de menor peso de v a partir del bit `off`,
// el primero el más significativo, como se empaquetan las muestras en PDF.
func escribirBits(fila []byte, off, n int, v uint32) {
	// Las conversiones a byte truncan a propósito: se escriben los bits de menor peso.
	switch n {
	case 8:
		fila[off/8] = byte(v) //nolint:gosec // G115: truncado a propósito
	case 16:
		fila[off/8], fila[off/8+1] = byte(v>>8), byte(v) //nolint:gosec // G115: truncado a propósito
	default:
		for b := range n {
			bit := byte(v>>uint(n-1-b)) & 1 //nolint:gosec // G115: truncado a propósito
			idx, desp := (off+b)/8, uint(7-(off+b)%8)
			fila[idx] = fila[idx]&^(1<<desp) | bit<<desp
		}
	}
}

// muestraExtrema elige, en crudo, el valor de cada componente que pinta el color
// más oscuro (o el más claro, si `claro`) que el espacio sabe pintar, pasando por
// /Decode y por la misma conversión con la que el motor dibuja la imagen. Para
// borrar basta cualquier valor fijo —el recuadro negro va encima—, pero el píxel
// que asoma por el borde de la zona se ve, y negro es lo que se espera ver.
//
// Con máscara por color, lo que cae en ella se descarta: la zona se vería
// transparente en vez de negra. Solo si todo cae se elige sin mirarla.
func muestraExtrema(f formatoMuestras, claro bool) []uint32 {
	if v := muestraExtremaFiltrada(f, claro, true); v != nil {
		return v
	}
	return muestraExtremaFiltrada(f, claro, false)
}

func muestraExtremaFiltrada(f formatoMuestras, claro, sinClave bool) []uint32 {
	maxVal := uint32(1)<<uint(f.bpc) - 1
	var mejor []uint32
	mejorLum := -1
	probar := func(cand []uint32) {
		if sinClave && f.enClave(cand) {
			return
		}
		comp := make([]float64, len(cand))
		for k, v := range cand {
			comp[k] = valorDecodificado(f, k, v, maxVal)
		}
		r, g, b := desdeCSS(f.ec.css(comp))
		lum := 299*int(r) + 587*int(g) + 114*int(b)
		if claro {
			lum = -lum
		}
		if mejor == nil || lum < mejorLum {
			mejor, mejorLum = append([]uint32(nil), cand...), lum
		}
	}
	switch {
	case f.ec.clase == "Indexed":
		for v := uint32(0); v <= maxVal && v < maxCandidatosIndexados; v++ {
			probar([]uint32{v})
		}
	case f.nc <= 4:
		cand := make([]uint32, f.nc)
		for combinacion := 0; combinacion < 1<<uint(f.nc); combinacion++ {
			for k := range cand {
				cand[k] = maxVal * uint32(combinacion>>uint(k)&1)
			}
			probar(cand)
		}
	default:
		cand := make([]uint32, f.nc)
		probar(cand)
		for k := range cand {
			cand[k] = maxVal
		}
		probar(cand)
	}
	return mejor
}

// valorDecodificado lleva una muestra cruda al valor del componente, como lo hace
// muestrasComoPNG al pintar la imagen.
func valorDecodificado(f formatoMuestras, k int, v, maxVal uint32) float64 {
	x := float64(v)
	m := float64(maxVal)
	switch {
	case f.ec.clase == "Indexed":
		if len(f.decode) >= 2 {
			return f.decode[0] + x*(f.decode[1]-f.decode[0])/m
		}
		return x
	case 2*k+1 < len(f.decode):
		return f.decode[2*k] + (x/m)*(f.decode[2*k+1]-f.decode[2*k])
	case f.ec.clase == "Lab":
		return escalaLab(k, x/m)
	default:
		return x / m
	}
}
