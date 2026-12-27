// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La capa de texto de un PDF escaneado (ola P8). Ver [ADR-0034].
//
// «OCR» son dos cosas que se confunden porque llegan juntas: RECONOCER —de
// píxeles a caracteres, que es un modelo— y ESCRIBIR LA CAPA —meter ese texto en
// el PDF de forma que se pueda buscar y copiar sin cambiar ni un píxel de lo que
// se ve—. Aquí se hace la segunda, que es formato y no visión, y por eso no
// necesita ninguna dependencia.
//
// EL TRUCO, que es viejo y muy elegante: el texto se escribe con el modo de
// render 3 —invisible— justo encima de donde está dibujado en la imagen. El
// documento se ve EXACTAMENTE igual, y sin embargo se busca, se selecciona y lo
// lee un lector de pantalla. Un escaneo pasa de ser una foto de un papel a ser un
// documento.
package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// TextoReconocido es una palabra o línea localizada sobre la página, en
// coordenadas del PDF (origen abajo-izquierda) y en puntos.
type TextoReconocido struct {
	Texto string `json:"texto"`
	// Rect es la caja que ocupa [x0 y0 x1 y1]. De ahí sale el tamaño de letra y
	// cuánto hay que estirar el texto para que la selección caiga encima.
	Rect [4]float64 `json:"rect"`
	// Confianza (0–100) es lo seguro que está el reconocedor; 0, si no lo dice. Las
	// palabras dudosas se apuntan en la capa para repasarlas (pdfocrrevisar.go).
	Confianza float64 `json:"confianza,omitempty"`
}

// maxTextosPorPagina acota la capa. Una página de periódico tiene miles de
// palabras; cien mil es un fichero manipulado.
const maxTextosPorPagina = 20000

// CapaDeTextoPDF añade texto invisible sobre las páginas indicadas y devuelve el
// documento resultante.
//
// La clave del mapa es el índice de página (0-based). Las páginas que no
// aparezcan se copian sin tocar. Una que ya lleva una capa nuestra la cambia por
// la nueva: con el idioma equivocado sale un texto plausible y mal, y lo que hace
// falta es volver a reconocer, no dos capas.
func CapaDeTextoPDF(doc *PDFDoc, porPagina map[int][]TextoReconocido) ([]byte, error) {
	if len(porPagina) == 0 {
		return nil, fmt.Errorf("pdf: no se ha indicado ningún texto")
	}
	for pagina, textos := range porPagina {
		if pagina < 0 || pagina >= doc.NumPaginas() {
			return nil, fmt.Errorf("pdf: la página %d no existe", pagina+1)
		}
		if len(textos) > maxTextosPorPagina {
			return nil, fmt.Errorf("pdf: demasiado texto en la página %d (máximo %d fragmentos)",
				pagina+1, maxTextosPorPagina)
		}
	}

	e := NuevoEnsambladorPDF()
	capa := &capaOCR{fuente: e.reservar()}
	for i := 0; i < doc.NumPaginas(); i++ {
		textos := porPagina[i]
		var opts opcionesPagina
		if len(textos) > 0 {
			opts.contents, _ = doc.sinCapaDeTexto(doc.paginas[i])
		}
		if err := e.anadirPagina(doc, i, 0, opts); err != nil {
			return nil, err
		}
		if len(textos) == 0 {
			continue
		}
		if err := e.anadirCapaDeTexto(capa, doc.paginas[i], textos); err != nil {
			return nil, err
		}
	}
	// La fuente va en el objeto que ya nombran las páginas, y no en el suyo.
	ultimo := capa.letra.Escribir(escritorDeFuente{e})
	e.cuerpos[capa.fuente-1] = e.cuerpos[ultimo-1]
	e.cuerpos = e.cuerpos[:ultimo-1]
	e.ConservarFormulario(doc)
	return e.Bytes()
}

// comienzoDeCapa es como empieza el flujo de una capa de texto nuestra.
const comienzoDeCapa = "q BT 3 Tr\n/SytueOCR "

// sinCapaDeTexto devuelve los flujos de /Contents que no son una capa de texto
// nuestra, y si había alguna.
func (d *PDFDoc) sinCapaDeTexto(p PDFPagina) (quedan pdfArray, habia bool) {
	flujos, ok := d.resolver(p.dict["Contents"]).(pdfArray)
	if !ok {
		return nil, false
	}
	quedan = make(pdfArray, 0, len(flujos))
	for _, f := range flujos {
		if st, ok := d.resolver(f).(*pdfStream); ok {
			if datos, err := d.datosDeFlujo(st); err == nil && bytes.HasPrefix(datos, []byte(comienzoDeCapa)) {
				habia = true
				continue
			}
		}
		quedan = append(quedan, f)
	}
	return quedan, habia
}

// PaginasReconocidas dice qué páginas llevan una capa de texto puesta aquí, que son
// las que se pueden volver a reconocer.
func (d *PDFDoc) PaginasReconocidas() []int {
	var out []int
	for i, p := range d.paginas {
		if _, habia := d.sinCapaDeTexto(p); habia {
			out = append(out, i)
		}
	}
	return out
}

// capaOCR es lo que comparten las capas de todas las páginas: la letra sin dibujo
// y el objeto donde se escribe al final, cuando ya se sabe qué se usó de ella.
type capaOCR struct {
	letra  pdffuente.SinDibujo
	fuente int
}

// anadirCapaDeTexto cuelga el flujo invisible de la última página añadida.
//
// Se escribe por LÍNEAS, derechas como se ve la hoja: con las palabras sueltas,
// cada una con su alto y su base, «Umowa najmu» se leía «Umowanajmu», y en una
// página girada la capa iba atravesada. Cada palabra ocupa exactamente su caja.
func (e *PDFEnsamblador) anadirCapaDeTexto(capa *capaOCR, p PDFPagina, textos []TextoReconocido) error {
	pp := e.ultimaPendiente()
	if pp == nil {
		return fmt.Errorf("pdf: no hay página donde poner la capa de texto")
	}
	vista := aSuVista(p)
	vista = vista.por(enderezado(vista, textos))
	papel, ok := vista.inversa()
	if !ok {
		return fmt.Errorf("pdf: la caja de la página no es válida")
	}

	var b strings.Builder
	// 3 Tr = invisible. Es lo que hace que el documento no cambie de aspecto.
	b.WriteString("q BT 3 Tr\n") // y lo que sigue, comienzoDeCapa
	for _, linea := range lineasReconocidas(vista, textos) {
		y, alto := bandaDeLinea(linea)
		for i, w := range linea {
			x, base := puntoEn(papel, w.caja[0], y)
			natural := float64(utf8.RuneCountInString(w.texto)) * alto * pdffuente.AvanceSinDibujo
			txt := ordenLogico(w.texto)
			if i+1 < len(linea) {
				// El espacio va con su palabra: suelto, o sin él, PDFium parte el
				// renglón en una hoja girada 270 grados.
				txt += " "
			}
			dice := "<" + capa.letra.Hex(txt) + "> Tj"
			if w.confianza > 0 && w.confianza < confianzaDudosa {
				dice = fmt.Sprintf("/%s << /C %d >> BDC %s EMC", marcaDeDuda, max(int(w.confianza), 1), dice)
			}
			fmt.Fprintf(&b, "/SytueOCR %s Tf %s Tz %s %s %s %s %s %s Tm %s\n",
				numPDF(alto), numPDF(100*(w.caja[2]-w.caja[0])/natural),
				numPDF(papel[0]), numPDF(papel[1]), numPDF(papel[2]), numPDF(papel[3]), numPDF(x), numPDF(base), dice)
		}
	}
	b.WriteString("ET Q\n")

	numFlujo := e.reservar()
	e.cuerpos[numFlujo-1] = objetoSalida{valor: pdfDict{}, flujo: []byte(b.String()), esFlujo: true}

	// La capa va DETRÁS del contenido: se dibuja encima de la imagen escaneada,
	// que es lo que hace que la selección caiga sobre las letras que se ven.
	e.anadirAlContenido(pp, pdfRef{Num: numFlujo}, false)
	pp.dict["Resources"] = e.recursosConFuente(pp, "SytueOCR", pdfRef{Num: capa.fuente})
	e.reserializarPendiente(pp)
	return nil
}

// palabraOCR es una palabra con su caja en la hoja como se ve.
type palabraOCR struct {
	texto     string
	caja      [4]float64
	confianza float64
}

// enderezado es lo que hay que girar la hoja como se ve para leer sus renglones de
// izquierda a derecha: un papel que entró de lado en el escáner. El reconocedor no
// dice hacia dónde va el texto, pero sí da las palabras en orden de lectura: manda
// hacia dónde queda cada una de la anterior.
func enderezado(vista matriz, textos []TextoReconocido) matriz {
	giros := [4]matriz{identidad, {0, -1, 1, 0, 0, 0}, {-1, 0, 0, -1, 0, 0}, {0, 1, -1, 0, 0, 0}}
	var votos [4]int
	var a [4]float64
	for i, t := range textos {
		b := rectEn(vista, t.Rect)
		if i > 0 {
			for k, g := range giros {
				if sigueEnLaLinea(rectEn(g, a), rectEn(g, b)) {
					votos[k]++
				}
			}
		}
		a = b
	}
	mejor := 0
	for k, n := range votos {
		if n > votos[mejor] {
			mejor = k
		}
	}
	return giros[mejor]
}

// lineasReconocidas junta las palabras seguidas que van en el mismo renglón. El
// reconocedor las da en orden de lectura, así que basta con mirar la anterior.
func lineasReconocidas(vista matriz, textos []TextoReconocido) [][]palabraOCR {
	var lineas [][]palabraOCR
	for _, t := range textos {
		w := palabraOCR{texto: comoSeBusca(strings.TrimSpace(t.Texto)), caja: rectEn(vista, t.Rect), confianza: t.Confianza}
		if w.texto == "" || w.caja[2]-w.caja[0] <= 0 || w.caja[3]-w.caja[1] <= 0 {
			continue
		}
		if n := len(lineas); n > 0 && sigueEnLaLinea(lineas[n-1][len(lineas[n-1])-1].caja, w.caja) {
			lineas[n-1] = append(lineas[n-1], w)
			continue
		}
		lineas = append(lineas, []palabraOCR{w})
	}
	return lineas
}

// comoSeBusca deja la palabra con las letras que teclea quien la busca: sin
// ligaduras («oﬁcina») y con la mu griega, que Tesseract escribe con el signo de
// micro. En «25 µm» se queda como está.
func comoSeBusca(s string) string {
	s = sinFormasDePresentacion(s)
	if !strings.ContainsRune(s, 'µ') || !strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Greek, r) }) {
		return s
	}
	return strings.ReplaceAll(s, "µ", "μ")
}

// sigueEnLaLinea dice si la caja `b` va detrás de `a` en su renglón: a su derecha,
// sin un hueco de columna y con la mitad del alto en común.
func sigueEnLaLinea(a, b [4]float64) bool {
	menor, mayor := min(a[3]-a[1], b[3]-b[1]), max(a[3]-a[1], b[3]-b[1])
	comun := min(a[3], b[3]) - max(a[1], b[1])
	return comun >= menor/2 && b[0] >= a[2]-menor/2 && b[0]-a[2] <= 4*mayor
}

// bandaDeLinea es la base y el alto con que se escribe una línea entera: los de sus
// palabras juntas, sin contar las que son mucho más altas que las demás (una raya
// de la tabla leída como «|»).
func bandaDeLinea(linea []palabraOCR) (base, alto float64) {
	altos := make([]float64, len(linea))
	for i, w := range linea {
		altos[i] = w.caja[3] - w.caja[1]
	}
	slices.Sort(altos)
	tope := 1.6 * altos[len(altos)/2]
	y0, y1 := math.Inf(1), math.Inf(-1)
	for _, w := range linea {
		if w.caja[3]-w.caja[1] <= tope {
			y0, y1 = min(y0, w.caja[1]), max(y1, w.caja[3])
		}
	}
	return y0, max(y1-y0, 1)
}

// recursosConFuente añade una fuente al /Resources de la página sin perder las
// que ya tenía. El nombre es propio para no pisar el /F1 del documento, que
// cambiaría la tipografía del texto ORIGINAL.
func (e *PDFEnsamblador) recursosConFuente(pp *paginaPendiente, nombre pdfName, ref pdfObj) pdfDict {
	return e.recursosCon(pp, map[pdfName]pdfDict{"Font": {nombre: ref}})
}

// PaginasSinTexto dice qué páginas necesitan OCR: las que no tienen ni una
// palabra y los escaneos (imagen a media página o más) cuyo único texto es el
// encabezado, el pie o el número de página en el margen.
//
// Se usa para ofrecer la herramienta solo donde sirve: proponer «reconocer
// texto» sobre un documento que ya lo tiene es hacer trabajar al usuario para
// nada, y peor aún, duplicar la capa.
func (d *PDFDoc) PaginasSinTexto() []int {
	var out []int
	for i := 0; i < d.NumPaginas(); i++ {
		t, err := d.TextoDelContenido(i)
		if err != nil || strings.TrimSpace(t) == "" || len(t) <= 2*letrasDeCabecera && d.soloTextoEnElMargen(i) {
			out = append(out, i)
		}
	}
	return out
}

// soloTextoEnElMargen dice si la página es un escaneo (una imagen que cubre al
// menos media hoja) sin capa de texto oculta y con todo su texto en los márgenes
// superior o inferior (numeración, encabezado o pie).
func (d *PDFDoc) soloTextoEnElMargen(i int) bool {
	p, err := d.Pagina(i)
	if err != nil || p.Alto <= 0 {
		return false
	}
	if _, ya := d.sinCapaDeTexto(p); ya {
		return false
	}
	imagenes, err := d.ImagenesColocadas(i)
	if err != nil || !slices.ContainsFunc(imagenes, func(im ImagenColocada) bool {
		return !tapaPoco(im.RectDePDF(0, 0, im.Ancho, im.Alto), p.Caja)
	}) {
		return false
	}
	letras, err := d.letrasDePagina(i)
	if err != nil {
		return false
	}
	base := matrizBase(p)
	arriba, abajo := margenDePagina*p.Alto, (1-margenDePagina)*p.Alto
	for _, l := range letras {
		if strings.TrimSpace(l.texto) == "" {
			continue
		}
		if l.invisible {
			return false
		}
		c := cajaDeLoGirado(base, l.caja)
		if c[3] > arriba && c[1] < abajo {
			return false
		}
	}
	return true
}

// --- La imagen que se reconoce -----------------------------------------------

// ImagenColocada es una imagen junto con DÓNDE está colocada en la página, que es
// lo que permite traducir lo que reconoce el OCR a coordenadas del PDF.
type ImagenColocada struct {
	// ID es el nombre del recurso XObject dentro de la página.
	ID string
	// Ancho y Alto en píxeles de la propia imagen.
	Ancho, Alto int
	// Datos son los bytes listos para mandar al reconocedor, y Tipo su MIME. Solo
	// los trae PaginaParaOCR.
	Datos []byte
	Tipo  string
	// ctm coloca el cuadrado unidad de la imagen en el espacio del PDF.
	ctm   matriz
	flujo *pdfStream
}

// RectDePDF traduce una caja en PÍXELES de la imagen —origen arriba-izquierda,
// que es como las da un OCR— al rectángulo equivalente en el PDF.
//
// Son dos volteos encadenados y por eso se escribe una sola vez: la imagen se
// recorre de arriba abajo, el cuadrado unidad del PDF va de abajo arriba, y
// encima la CTM puede rotar y escalar. Equivocarse aquí deja la capa de texto
// desplazada media página, que es indistinguible de «el OCR funciona mal».
func (im ImagenColocada) RectDePDF(x, y, ancho, alto int) [4]float64 {
	if im.Ancho <= 0 || im.Alto <= 0 {
		return [4]float64{}
	}
	u := func(px int) float64 { return float64(px) / float64(im.Ancho) }
	v := func(py int) float64 { return 1 - float64(py)/float64(im.Alto) }

	// Las cuatro esquinas, porque con rotación el envolvente no sale de dos.
	esquinas := [4][2]float64{
		{u(x), v(y)},
		{u(x + ancho), v(y)},
		{u(x + ancho), v(y + alto)},
		{u(x), v(y + alto)},
	}
	var xs, ys []float64
	for _, c := range esquinas {
		px, py := puntoEn(im.ctm, c[0], c[1])
		xs, ys = append(xs, px), append(ys, py)
	}
	return [4]float64{minimo(xs), minimo(ys), maximo(xs), maximo(ys)}
}

// ImagenesColocadas devuelve las imágenes de una página con su colocación.
//
// Se ejecuta el MISMO intérprete que dibuja, en modo recolección: reimplementar
// el recorrido del flujo aquí significaría dos intérpretes que se desincronizan
// —y el segundo siempre acaba entendiendo peor el `cm`—.
func (d *PDFDoc) ImagenesColocadas(pagina int) ([]ImagenColocada, error) {
	p, err := d.Pagina(pagina)
	if err != nil {
		return nil, err
	}
	contenido, err := d.contenidoDePagina(p)
	if err != nil {
		return nil, err
	}
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}, recolectando: true, conImagenes: true}
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	// La matriz base NO se aplica: se quieren las coordenadas del PDF, no las del
	// SVG. La capa de texto se escribe en el flujo de contenido, que vive en el
	// espacio del PDF.
	l.ejecutar(contenido, recursos, estadoInicial(identidad))
	return l.imagenes, nil
}

// pppOCR es la resolución a la que se pinta la página que se reconoce: la que
// recomienda Tesseract, y más si el escaneo la trae, hasta pppOCRMaximo. Uno de
// poca resolución se amplía como mucho al doble: con más no mejora (medido de 50 a
// 200 ppp) y las letras de un cartel se salen de lo que reconoce.
const pppOCR, pppOCRMaximo = 300, 400

// PaginaParaOCR devuelve la página como se ve, en una imagen lista para mandar al
// reconocedor, o `false` si no hay nada que reconocer en ella.
//
// Un escaneo corriente —un JPEG derecho que es la hoja— se manda TAL CUAL. Todo lo
// demás se PINTA: antes se mandaba la imagen incrustada, y un escaneo girado por
// /Rotate salía tumbado y se leía basura, uno partido en fondo y texto (MRC) se
// reconocía por el fondo, y un plano con las letras en trazos no se reconocía. Si
// la página ya tiene texto propio, ese no se pinta: solo haría leerlo dos veces.
func (d *PDFDoc) PaginaParaOCR(pagina int) (ImagenColocada, bool) {
	p, err := d.Pagina(pagina)
	if err != nil {
		return ImagenColocada{}, false
	}
	base := matrizBase(p)
	inversa, ok := base.inversa()
	if !ok {
		return ImagenColocada{}, false
	}
	imagenes, err := d.ImagenesColocadas(pagina)
	if err != nil {
		return ImagenColocada{}, false
	}
	if len(imagenes) == 1 {
		if im, ok := d.escaneoTalCual(p, imagenes[0]); ok {
			return im, true
		}
	}
	texto, _ := d.TextoDelContenido(pagina)
	pintada, err := d.RenderizarPaginaRGBA(pagina, OpcionesRender{
		Escala: escalaParaOCR(p, imagenes), SinAnotaciones: true, SinTexto: strings.TrimSpace(texto) != "",
	})
	if err != nil {
		return ImagenColocada{}, false
	}
	gris, enBlanco := aGris(pintada)
	if enBlanco {
		return ImagenColocada{}, false
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, gris, &jpeg.Options{Quality: 92}); err != nil {
		return ImagenColocada{}, false
	}
	return ImagenColocada{
		Ancho: gris.Rect.Dx(), Alto: gris.Rect.Dy(), Datos: buf.Bytes(), Tipo: "image/jpeg",
		ctm: (matriz{p.Ancho, 0, 0, -p.Alto, 0, p.Alto}).por(inversa),
	}, true
}

// escalaParaOCR es a cuánto se pinta la hoja, según la resolución de lo que la
// ocupa. Un logotipo no cuenta.
func escalaParaOCR(p PDFPagina, imagenes []ImagenColocada) float64 {
	traida := 0.0
	for _, im := range imagenes {
		r := im.RectDePDF(0, 0, im.Ancho, im.Alto)
		if area := (r[2] - r[0]) * (r[3] - r[1]); area >= p.Ancho*p.Alto/4 {
			traida = max(traida, 72*math.Sqrt(float64(im.Ancho)*float64(im.Alto)/area))
		}
	}
	if traida == 0 {
		return pppOCR / 72.0
	}
	return min(max(min(2*traida, pppOCR), traida), pppOCRMaximo) / 72
}

// escaneoTalCual devuelve la imagen con sus bytes si es un JPEG corriente que se ve
// derecho y cubre la hoja con resolución bastante: decodificarlo y volver a
// codificarlo no mejora nada.
func (d *PDFDoc) escaneoTalCual(p PDFPagina, im ImagenColocada) (ImagenColocada, bool) {
	m := im.ctm.por(aSuVista(p))
	derecha := m[0] > 0 && m[3] > 0 && math.Abs(m[1]) < m[0]/100 && math.Abs(m[2]) < m[3]/100
	if !derecha || m[0]*m[3] < p.Ancho*p.Alto*0.6 || float64(im.Ancho)*72/m[0] < 100 {
		return ImagenColocada{}, false
	}
	for _, clave := range []pdfName{"Decode", "Mask", "SMask", "OC"} {
		if im.flujo.Dict[clave] != nil {
			return ImagenColocada{}, false
		}
	}
	datos, terminal, err := d.datosDeFlujoHasta(im.flujo)
	if err != nil || (terminal != "DCTDecode" && terminal != "DCT") {
		return ImagenColocada{}, false
	}
	// Uno en CMYK o dañado se ve bien pintado, no en crudo.
	if conf, err := jpeg.DecodeConfig(bytes.NewReader(datos)); err != nil || conf.ColorModel == color.CMYKModel {
		return ImagenColocada{}, false
	}
	im.Datos, im.Tipo = datos, "image/jpeg"
	return im, true
}

// aGris pasa lo pintado a grises y dice si la hoja está en blanco.
func aGris(img *image.RGBA) (gris *image.Gray, enBlanco bool) {
	gris, enBlanco = image.NewGray(img.Rect), true
	for i := range gris.Pix {
		gris.Pix[i] = luz(img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2])
		enBlanco = enBlanco && gris.Pix[i] >= 250
	}
	return gris, enBlanco
}

// luz es el gris de un color (Rec. 601).
func luz(r, g, b byte) byte {
	return byte((299*int(r) + 587*int(g) + 114*int(b)) / 1000) //nolint:gosec // G115: media ponderada de tres bytes.
}

// apuntarImagen registra una imagen con la CTM que la coloca, sin dibujarla.
func (l *lienzo) apuntarImagen(e *ejecucion, st *pdfStream, nombre string) {
	if len(l.imagenes) > 64 {
		return // una página con cientos de imágenes no es un escaneo
	}
	ancho, alto := l.tamanoImagen(st.Dict)
	if !imagenDentroDelLimite(ancho, alto) {
		return
	}
	l.imagenes = append(l.imagenes, ImagenColocada{ID: nombre, Ancho: ancho, Alto: alto, ctm: e.estado.ctm, flujo: st})
}
