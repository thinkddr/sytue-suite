// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las herramientas de PDF que la gente busca por su nombre: comprimir, pasar
// imágenes a PDF y al revés, y recortar márgenes.
//
// Son las que uno acaba resolviendo en una web cualquiera, y por eso están aquí:
// «comprimir PDF» es la búsqueda con la que más contratos, nóminas y DNI acaban
// subidos a un servidor de un tercero. Que la suite lo haga en casa no es una
// funcionalidad más, es el motivo de que exista la suite.
package pdf

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"slices"

	_ "golang.org/x/image/bmp"  // «imágenes a PDF» acepta lo que Drive deja combinar
	_ "golang.org/x/image/tiff" // y un TIFF de escáner, hoja a hoja (hojasTIFF)
	_ "golang.org/x/image/webp" // lo que se guarda de una página web

	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
)

// --- Comprimir ---------------------------------------------------------------

// NivelCompresion elige el equilibrio entre tamaño y fidelidad.
type NivelCompresion string

const (
	// CompresionSinPerdida solo recomprime lo que estaba sin comprimir y quita lo
	// que sobra. El documento sale IDÉNTICO píxel a píxel.
	CompresionSinPerdida NivelCompresion = "sin-perdida"
	// CompresionEquilibrada además recodifica las imágenes grandes a JPEG de
	// calidad alta. Es la que quiere casi todo el mundo cuando dice «comprimir».
	CompresionEquilibrada NivelCompresion = "equilibrada"
	// CompresionFuerte reduce también la resolución de las imágenes a 150 ppp,
	// que sigue imprimiéndose bien y suele partir el tamaño por cinco.
	CompresionFuerte NivelCompresion = "fuerte"
)

// ResultadoCompresion cuenta qué pasó, para poder enseñarlo en vez de un
// «listo» que no dice si mereció la pena.
type ResultadoCompresion struct {
	Antes               int `json:"antes"`
	Despues             int `json:"despues"`
	ImagenesTocadas     int `json:"imagenes_tocadas"`
	FlujosRecomprimidos int `json:"flujos_recomprimidos"`
}

// Ahorro es el porcentaje que se quitó, redondeado. Negativo si engordó, que
// pasa con documentos ya optimizados y hay que decirlo en vez de esconderlo.
func (r ResultadoCompresion) Ahorro() int {
	if r.Antes == 0 {
		return 0
	}
	return int(math.Round(float64(r.Antes-r.Despues) * 100 / float64(r.Antes)))
}

// resolucionObjetivo son los puntos por pulgada a los que se reduce cada nivel.
// 150 ppp es el umbral clásico: por debajo se nota al imprimir.
const resolucionObjetivo = 150.0

// calidadJPEG por nivel. 82 es donde la pérdida deja de verse en una foto y el
// fichero ya ha bajado de verdad.
const (
	calidadEquilibrada = 82
	calidadFuerte      = 70
)

// ComprimirPDF devuelve una copia más pequeña del documento.
func ComprimirPDF(doc *PDFDoc, nivel NivelCompresion) ([]byte, ResultadoCompresion, error) {
	return comprimirPDF(doc, nivel, false)
}

// ComprimirParaLaWebPDF es ComprimirPDF con el fichero ordenado para que un lector que lo baja
// a trozos enseñe la primera página sin esperar al resto (pdflineal.go). Es lo que se pide, así
// que se devuelve aunque pese algo más que el original.
func ComprimirParaLaWebPDF(doc *PDFDoc, nivel NivelCompresion) ([]byte, ResultadoCompresion, error) {
	return comprimirPDF(doc, nivel, true)
}

func comprimirPDF(doc *PDFDoc, nivel NivelCompresion, paraLaWeb bool) ([]byte, ResultadoCompresion, error) {
	res := ResultadoCompresion{Antes: len(doc.buf)}

	ancho := 0.0
	for i := 0; i < doc.NumPaginas(); i++ {
		if p, err := doc.Pagina(i); err == nil && p.Ancho > ancho {
			ancho = p.Ancho
		}
	}

	e := NuevoEnsambladorPDF()
	e.lineal = paraLaWeb
	e.comprimir = &ajustesCompresion{nivel: nivel, res: &res, anchoMaxPuntos: ancho}
	if nivel != CompresionSinPerdida {
		e.comprimir.mascaras = imagenesDeMascara(doc)
	}
	for i := 0; i < doc.NumPaginas(); i++ {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, res, err
		}
	}
	e.ConservarFormulario(doc)
	salida, err := e.Bytes()
	if err != nil {
		return nil, res, err
	}
	res.Despues = len(salida)

	// Si el resultado es MAYOR se devuelve el original: comprimir y entregar algo
	// más gordo es exactamente lo contrario de lo que pidió el usuario, y que la
	// herramienta lo detecte vale más que un porcentaje negativo en la pantalla.
	// Salvo si hubo que repararlo al abrirlo: el original es el fichero roto, y
	// de 56 dañados que se devolvían así PDFium no abría ninguno. La copia es lo
	// que se ve, como cuando se guarda (paraAnexar).
	if res.Despues >= res.Antes && !doc.reparado && !paraLaWeb {
		res.Despues = res.Antes
		res.ImagenesTocadas, res.FlujosRecomprimidos = 0, 0
		return append([]byte(nil), doc.buf...), res, nil
	}
	return salida, res, nil
}

// ajustesCompresion viaja con el ensamblador para que cada flujo copiado pase
// por aquí.
type ajustesCompresion struct {
	nivel NivelCompresion
	res   *ResultadoCompresion
	// anchoMaxPuntos es lo ANCHO que puede llegar a dibujarse una imagen: el de
	// la página más grande del documento.
	//
	// Es una cota deliberadamente generosa y no la medida exacta de cada imagen.
	// Saber cuánto mide dibujada exigiría interpretar el flujo de contenido de
	// cada página para leer la `cm` que la coloca, y equivocarse ahí reduciría
	// una imagen que sí necesitaba su resolución. Con el ancho de página se
	// recorta solo lo que está sobremuestreado SEGURO.
	anchoMaxPuntos float64
	// mascaras son las imágenes que otra usa de máscara, que no van a JPEG.
	mascaras map[int]bool
}

// tratarFlujo decide qué hacer con un flujo al copiarlo: recomprimirlo,
// recodificar su imagen o dejarlo como está.
//
// Devuelve los datos que hay que escribir y las claves de filtro resultantes.
func (a *ajustesCompresion) tratarFlujo(doc *PDFDoc, st *pdfStream, dict pdfDict, datos []byte) []byte {
	filtros := doc.listaDeNombres(st.Dict["Filter"])

	// 1. Imágenes: es donde está el peso de un PDF real.
	if sub, _ := doc.resolver(st.Dict["Subtype"]).(pdfName); sub == "Image" && a.nivel != CompresionSinPerdida {
		if nuevos, nuevoDict, ok := a.recodificarImagen(doc, st); ok {
			a.res.ImagenesTocadas++
			maps.Copy(dict, nuevoDict)
			for _, k := range []pdfName{"DecodeParms", "DP", "F"} {
				delete(dict, k)
			}
			return nuevos
		}
	}

	// 2. Flujos sin comprimir: se comprimen. Es gratis y es lo que más aparece en
	// los PDF que genera un programa a mano.
	if len(filtros) == 0 && len(datos) > 64 {
		if z := comprimirFlateAlMaximo(datos); len(z) < len(datos) {
			a.res.FlujosRecomprimidos++
			dict["Filter"] = pdfName("FlateDecode")
			return z
		}
	}
	return datos
}

// --- Imágenes a PDF ----------------------------------------------------------

// maxImagenesPorPDF acota cuántas imágenes se convierten de una vez.
const maxImagenesPorPDF = 500

// ImagenAPagina describe una imagen que va a ser una página.
type ImagenAPagina struct {
	// Datos son los bytes del fichero: JPEG, PNG, GIF, WebP, BMP o TIFF.
	Datos []byte
	// Nombre solo se usa en los mensajes de error.
	Nombre string
}

// ImagenesAPDF construye un PDF con una página por imagen, del tamaño de la
// imagen a 72 ppp. Es «JPG a PDF», la herramienta más usada del mundo después de
// «comprimir».
func ImagenesAPDF(imagenes []ImagenAPagina) ([]byte, error) {
	if len(imagenes) == 0 {
		return nil, fmt.Errorf("pdf: no se ha enviado ninguna imagen")
	}
	if len(imagenes) > maxImagenesPorPDF {
		return nil, fmt.Errorf("pdf: demasiadas imágenes de una vez (máximo %d)", maxImagenesPorPDF)
	}

	e := NuevoEnsambladorPDF()
	paginas := 0
	for _, im := range imagenes {
		// Un TIFF de escáner trae todas las hojas en un fichero; el decodificador
		// solo lee la primera. Cada una va en su página, y se copia el fichero de
		// una en una: todas a la vez serían su tamaño por el número de hojas.
		orden, hojas := hojasTIFF(im.Datos)
		for i := range max(1, len(hojas)) {
			paginas++
			if paginas > maxImagenesPorPDF {
				return nil, fmt.Errorf("pdf: demasiadas imágenes de una vez (máximo %d)", maxImagenesPorPDF)
			}
			hoja := im.Datos
			if len(hojas) > 1 {
				hoja = bytes.Clone(im.Datos)
				orden.PutUint32(hoja[4:8], hojas[i])
			}
			if err := e.anadirPaginaDeImagen(ImagenAPagina{Datos: hoja, Nombre: im.Nombre}); err != nil {
				return nil, err
			}
		}
	}
	return e.Bytes()
}

// hojasTIFF devuelve dónde empieza cada hoja de un TIFF: el desplazamiento de
// su IFD. Como los desplazamientos son absolutos, un TIFF cuya cabecera apunta
// a la IFD de una hoja es ese TIFF con esa hoja delante, que es lo que lee el
// decodificador. Lo que no es un TIFF no devuelve ninguna. Una cadena rota o
// circular se corta ahí, y nunca pasa de maxImagenesPorPDF+1 hojas, que ya es
// un error para quien llama.
func hojasTIFF(datos []byte) (binary.ByteOrder, []uint32) {
	var orden binary.ByteOrder
	switch {
	case len(datos) >= 8 && string(datos[:4]) == "II*\x00":
		orden = binary.LittleEndian
	case len(datos) >= 8 && string(datos[:4]) == "MM\x00*":
		orden = binary.BigEndian
	default:
		return nil, nil
	}
	var ifds []uint32
	vistas := map[uint32]bool{}
	for off := orden.Uint32(datos[4:8]); off != 0 && len(ifds) <= maxImagenesPorPDF; {
		if vistas[off] || uint64(off)+2 > uint64(len(datos)) {
			break
		}
		vistas[off] = true
		ifds = append(ifds, off)
		fin := uint64(off) + 2 + 12*uint64(orden.Uint16(datos[off:])) + 4
		if fin > uint64(len(datos)) {
			break
		}
		off = orden.Uint32(datos[fin-4 : fin])
	}
	return orden, ifds
}

// decodificarCabeceraImagen lee el tamaño y el formato de una imagen sin decodificarla
// entera, que es lo que hace falta para rechazar una absurda antes de gastar
// memoria en ella.
func decodificarCabeceraImagen(datos []byte) (image.Config, string, error) {
	return image.DecodeConfig(bytes.NewReader(datos))
}

// jpegConMarcaAdobe dice si un JPEG trae la marca APP14 de Adobe antes de sus
// datos. Se recorren solo las cabeceras, de segmento en segmento.
func jpegConMarcaAdobe(datos []byte) bool {
	if len(datos) < 4 || datos[0] != 0xFF || datos[1] != 0xD8 {
		return false
	}
	for i := 2; i+4 <= len(datos); {
		if datos[i] != 0xFF {
			return false
		}
		marca := datos[i+1]
		switch {
		case marca == 0xFF: // relleno entre segmentos
			i++
			continue
		case marca == 0xDA || marca == 0xD9: // empiezan los datos, o se acaba
			return false
		case marca == 0x01 || (marca >= 0xD0 && marca <= 0xD7): // sin largo
			i += 2
			continue
		}
		largo := int(datos[i+2])<<8 | int(datos[i+3])
		if largo < 2 {
			return false
		}
		if marca == 0xEE && largo >= 7 && i+9 <= len(datos) && string(datos[i+4:i+9]) == "Adobe" {
			return true
		}
		i += 2 + largo
	}
	return false
}

// tiffFaxNegroEsCero dice si la primera hoja de un TIFF va comprimida como fax
// (CCITT G3 o G4, /Compression 3 o 4) con /PhotometricInterpretation
// BlackIsZero. La 2, CCITT de una dimensión, x/image/tiff no la lee.
func tiffFaxNegroEsCero(datos []byte) bool {
	orden, hojas := hojasTIFF(datos)
	if len(hojas) == 0 {
		return false
	}
	off := uint64(hojas[0])
	n := uint64(orden.Uint16(datos[off:]))
	var compresion, fotometria uint16
	for i := range n {
		e := off + 2 + 12*i
		if e+12 > uint64(len(datos)) {
			break
		}
		// Las dos son SHORT de un solo valor: van dentro de la entrada.
		if orden.Uint16(datos[e+2:]) != 3 {
			continue
		}
		switch orden.Uint16(datos[e:]) {
		case 259:
			compresion = orden.Uint16(datos[e+8:])
		case 262:
			fotometria = orden.Uint16(datos[e+8:])
		}
	}
	return (compresion == 3 || compresion == 4) && fotometria == 1
}

// imagenComoXObject convierte un fichero de imagen en el cuerpo y el diccionario
// de un XObject. Sin /SMask: la transparencia la añade quien llama, porque
// necesita reservar un objeto aparte.
func imagenComoXObject(datos []byte, cfg image.Config, formato string) ([]byte, pdfDict, error) {
	dict := pdfDict{
		"Type":             pdfName("XObject"),
		"Subtype":          pdfName("Image"),
		"Width":            int64(cfg.Width),
		"Height":           int64(cfg.Height),
		"BitsPerComponent": int64(8),
		"ColorSpace":       pdfName("DeviceRGB"),
	}
	if formato == "jpeg" {
		// Un JPEG entra SIN recomprimir: pasarlo por PNG lo engordaría y pasarlo
		// otra vez por JPEG lo degradaría. El PDF lleva DCTDecode justamente para
		// poder guardarlo tal cual.
		dict["Filter"] = pdfName("DCTDecode")
		// Y con su número de componentes: un JPEG en gris declarado RGB sale en
		// blanco en PDFium, y es justo lo que trae un escáner.
		switch cfg.ColorModel {
		case color.GrayModel:
			dict["ColorSpace"] = pdfName("DeviceGray")
		case color.CMYKModel:
			dict["ColorSpace"] = pdfName("DeviceCMYK")
			if jpegConMarcaAdobe(datos) {
				// Photoshop guarda el CMYK invertido y lo avisa con su marca APP14.
				// Un lector de PDF no lo deshace por su cuenta (§8.9.5.2): sin
				// /Decode, PDFium y Poppler lo pintan casi negro.
				dict["Decode"] = pdfArray{1.0, 0.0, 1.0, 0.0, 1.0, 0.0, 1.0, 0.0}
			}
		}
		return datos, dict, nil
	}
	img, _, err := image.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, nil, fmt.Errorf("pdf: la imagen no se pudo leer")
	}
	if g, ok := img.(*image.Gray); ok && formato == "tiff" && tiffFaxNegroEsCero(datos) {
		// golang.org/x/image/tiff decodifica el fax (CCITT G3/G4) como si el
		// cero fuera siempre blanco, y no mira /PhotometricInterpretation: con
		// BlackIsZero, que es lo que escribe Pillow, la hoja salía en negativo.
		// libtiff e ImageMagick lo leen al derecho; aquí se le da la vuelta.
		for i := range g.Pix {
			g.Pix[i] = 255 - g.Pix[i]
		}
	}
	var crudo []byte
	if g, ok := img.(*image.Gray); ok {
		// Una imagen en gris va en gris, y la de solo blanco y negro —la hoja de
		// un escáner, un fax— a un bit por píxel. En RGB de 8 bits, una hoja A4 a
		// 300 ppp que en PNG ocupa 17 KB pasaba de 380 KB dentro del PDF.
		dict["ColorSpace"] = pdfName("DeviceGray")
		if bits, ok := unBitPorPixel(g); ok {
			dict["BitsPerComponent"] = int64(1)
			crudo = bits
		} else {
			crudo = muestrasGrises(g)
		}
	} else {
		crudo, _ = muestrasRGBDe(img)
	}
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	_, _ = zw.Write(crudo)
	_ = zw.Close()
	dict["Filter"] = pdfName("FlateDecode")
	return buf.Bytes(), dict, nil
}

// muestrasGrises saca las muestras de una imagen en gris fila a fila, sin el
// relleno que pueda llevar su Stride.
func muestrasGrises(g *image.Gray) []byte {
	b := g.Bounds()
	out := make([]byte, 0, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := g.PixOffset(b.Min.X, y)
		out = append(out, g.Pix[i:i+b.Dx()]...)
	}
	return out
}

// unBitPorPixel empaqueta una imagen en gris de solo negro y blanco a un bit
// por píxel, cada fila completada hasta el byte (§8.9.3): 0 es negro y 1 blanco
// en DeviceGray. Si hay un solo gris intermedio, no.
func unBitPorPixel(g *image.Gray) ([]byte, bool) {
	b := g.Bounds()
	porFila := (b.Dx() + 7) / 8
	out := make([]byte, porFila*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		fila := g.Pix[g.PixOffset(b.Min.X, y):][:b.Dx()]
		dst := out[(y-b.Min.Y)*porFila:]
		for x, v := range fila {
			switch v {
			case 0:
			case 0xFF:
				dst[x>>3] |= 0x80 >> (x & 7)
			default:
				return nil, false
			}
		}
	}
	return out, true
}

func (e *PDFEnsamblador) anadirPaginaDeImagen(im ImagenAPagina) error {
	nombre := im.Nombre
	if nombre == "" {
		nombre = "imagen"
	}
	numImg, ancho, alto, err := e.escribirImagen(im.Datos, nombre)
	if err != nil {
		return err
	}
	// La foto de un móvil se guarda como salió del sensor y dice en su EXIF
	// cómo hay que girarla para verla derecha. La página la enseña así, girada
	// con la matriz: el JPEG sigue viajando intacto.
	m, ancho, alto := matrizDeOrientacion(im.Datos, ancho, alto)
	contenido := "q " + matrizCM(m) + " /Im0 Do Q"
	numContenido := e.reservar()
	e.cuerpos[numContenido-1] = objetoSalida{valor: pdfDict{}, flujo: []byte(contenido), esFlujo: true}

	numPagina := e.reservar()
	e.paginas = append(e.paginas, numPagina)
	e.cuerpos[numPagina-1] = objetoSalida{valor: pdfDict{
		"Type":      pdfName("Page"),
		"MediaBox":  pdfArray{0.0, 0.0, ancho, alto},
		"Contents":  pdfRef{Num: numContenido},
		"Resources": pdfDict{"XObject": pdfDict{"Im0": pdfRef{Num: numImg}}},
	}}
	return nil
}

// matrizDeOrientacion devuelve la matriz que pone una imagen de ancho×alto
// píxeles derecha según su orientación EXIF, y el tamaño con el que se ve. Las
// ocho de TIFF 6.0 (0x0112), como las define photos/model: un valor que no está
// en la tabla, o un fichero sin EXIF, deja la imagen como está guardada.
func matrizDeOrientacion(fichero []byte, ancho, alto float64) (m matriz, anchoVisto, altoVisto float64) {
	md, _ := exif.Leer(fichero)
	switch md.Orientacion {
	case 2: // espejo horizontal
		return matriz{-ancho, 0, 0, alto, ancho, 0}, ancho, alto
	case 3: // media vuelta
		return matriz{-ancho, 0, 0, -alto, ancho, alto}, ancho, alto
	case 4: // espejo vertical
		return matriz{ancho, 0, 0, -alto, 0, alto}, ancho, alto
	case 5: // transpuesta: la fila de arriba pasa a ser la columna izquierda
		return matriz{0, -ancho, -alto, 0, alto, ancho}, alto, ancho
	case 6: // un cuarto en el sentido del reloj
		return matriz{0, -ancho, alto, 0, 0, ancho}, alto, ancho
	case 7: // transversa: la fila de arriba pasa a ser la columna derecha
		return matriz{0, ancho, alto, 0, 0, 0}, alto, ancho
	case 8: // un cuarto en contra del reloj
		return matriz{0, ancho, -alto, 0, alto, 0}, alto, ancho
	}
	return matriz{ancho, 0, 0, alto, 0, 0}, ancho, alto
}

// escribirImagen añade un fichero de imagen como XObject, con su transparencia
// en un /SMask, y devuelve su número y su tamaño en píxeles. Rechaza lo que no
// se sabe leer y lo que pasa del tope de píxeles antes de decodificarlo entero.
// La usan la página de una imagen y la firma escaneada. Una imagen que ya se
// escribió no se escribe otra vez.
func (e *PDFEnsamblador) escribirImagen(fichero []byte, nombre string) (num int, ancho, alto float64, err error) {
	huella := sha256.Sum256(fichero)
	if ya, ok := e.imagenes[huella]; ok {
		return ya.num, ya.ancho, ya.alto, nil
	}
	cfg, formato, err := decodificarCabeceraImagen(fichero)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, 0, fmt.Errorf("pdf: «%s» no es una imagen que sepamos leer", nombre)
	}
	if cfg.Width*cfg.Height > maxPixelesImagen {
		return 0, 0, 0, fmt.Errorf("pdf: «%s» es demasiado grande", nombre)
	}

	datos, dict, err := imagenComoXObject(fichero, cfg, formato)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("pdf: «%s» no se pudo leer", nombre)
	}
	if formato != "jpeg" {
		img, _, errD := image.Decode(bytes.NewReader(fichero))
		if _, gris := img.(*image.Gray); errD == nil && !gris {
			if _, alfa := muestrasRGBDe(img); alfa != nil {
				// La transparencia de un PNG se conserva como /SMask; sin ella, un
				// logotipo con fondo recortado saldría sobre un rectángulo negro.
				var bufA bytes.Buffer
				zwA := zlib.NewWriter(&bufA)
				_, _ = zwA.Write(alfa)
				_ = zwA.Close()
				numSM := e.reservar()
				e.cuerpos[numSM-1] = objetoSalida{
					valor: pdfDict{
						"Type": pdfName("XObject"), "Subtype": pdfName("Image"),
						"Width": int64(cfg.Width), "Height": int64(cfg.Height),
						"BitsPerComponent": int64(8), "ColorSpace": pdfName("DeviceGray"),
						"Filter": pdfName("FlateDecode"),
					},
					flujo: bufA.Bytes(), esFlujo: true,
				}
				dict["SMask"] = pdfRef{Num: numSM}
			}
		}
	}

	num = e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: dict, flujo: datos, esFlujo: true}
	if e.imagenes == nil {
		e.imagenes = map[[sha256.Size]byte]imagenEscrita{}
	}
	e.imagenes[huella] = imagenEscrita{num: num, ancho: float64(cfg.Width), alto: float64(cfg.Height)}
	return num, float64(cfg.Width), float64(cfg.Height), nil
}

// muestrasRGBDe saca los píxeles en RGB de 8 bits y, si la imagen tiene
// transparencia real, el canal alfa aparte.
func muestrasRGBDe(img image.Image) (rgb, alfa []byte) {
	b := img.Bounds()
	rgb = make([]byte, 0, b.Dx()*b.Dy()*3)
	posibleAlfa := make([]byte, 0, b.Dx()*b.Dy())
	transparente := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a == 0 {
				// Totalmente transparente: el color no significa nada y multiplicado
				// por alfa daría negro. Se escribe blanco, que es lo que se ve si el
				// lector ignorara la máscara.
				rgb = append(rgb, 0xFF, 0xFF, 0xFF)
			} else {
				// Los valores vienen premultiplicados por alfa: hay que deshacerlo o
				// las zonas semitransparentes salen oscurecidas.
				rgb = append(rgb,
					byte(r*0xFFFF/a>>8&0xFF), byte(g*0xFFFF/a>>8&0xFF), byte(bl*0xFFFF/a>>8&0xFF))
			}
			posibleAlfa = append(posibleAlfa, byte(a>>8&0xFF))
			if a>>8 != 0xFF {
				transparente = true
			}
		}
	}
	if transparente {
		return rgb, posibleAlfa
	}
	return rgb, nil
}

// --- Recortar ----------------------------------------------------------------

// RecortarPDF fija la caja visible de cada página. Los márgenes de un escaneo o
// las marcas de imprenta desaparecen sin tocar el contenido: /CropBox dice qué
// se enseña, y lo de fuera sigue ahí por si alguien se arrepiente.
//
// `margenes` son los puntos que se quitan por cada lado [izq, abajo, der, arriba]
// de lo que ya se ve: recortar una página recortada recorta más, como en el
// visor, y no vuelve a enseñar lo que su /CropBox escondía. Sin `paginas` (desde 0) se
// recortan todas.
func RecortarPDF(doc *PDFDoc, margenes [4]float64, paginas ...int) ([]byte, error) {
	for _, m := range margenes {
		if m < 0 {
			return nil, fmt.Errorf("pdf: un margen no puede ser negativo")
		}
	}
	return recortarPaginas(doc, func(i int, p PDFPagina) ([4]float64, bool) {
		return [4]float64{
			p.Caja[0] + margenes[0], p.Caja[1] + margenes[1],
			p.Caja[2] - margenes[2], p.Caja[3] - margenes[3],
		}, len(paginas) == 0 || slices.Contains(paginas, i)
	})
}

// --- Imagen desde muestras (compartido) --------------------------------------

// imagenDeMuestras convierte muestras crudas en `image.Image`, con el mismo
// criterio de espacios de color y /Decode que usa el render.
func (l *lienzo) imagenDeMuestras(st *pdfStream, datos []byte) (image.Image, bool) {
	ancho, alto := l.tamanoImagen(st.Dict)
	if !imagenDentroDelLimite(ancho, alto) {
		return nil, false
	}
	bpc := 8
	if v, ok := comoEntero(l.d.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC"))); ok {
		if v <= 0 || v > 16 {
			return nil, false
		}
		bpc = int(v)
	}
	ec := l.espacioDeImagen(st.Dict, nil)
	nc := ec.componentes()
	if ec.clase == "Indexed" {
		nc = 1
	}
	if nc <= 0 || bpc <= 0 || bpc > 16 {
		return nil, false
	}
	decode := l.reales(primeroDe(st.Dict, "Decode", "D"))

	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	bytesPorFila := (ancho*nc*bpc + 7) / 8
	px := nuevosPixelesDeMuestras(ec, decode, nc, bpc, ancho*alto)
	for y := 0; y < alto; y++ {
		base := y * bytesPorFila * 8
		for x := 0; x < ancho; x++ {
			o := y*img.Stride + x*4
			img.Pix[o], img.Pix[o+1], img.Pix[o+2] = px.color(datos, base+x*nc*bpc)
			img.Pix[o+3] = 255
		}
	}
	return img, true
}
