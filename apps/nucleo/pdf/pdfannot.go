// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Anotaciones de PDF (ola P2 de Sytue PDF): resaltar, subrayar, tachar,
// comentar, dibujar a mano alzada, formas, flechas, texto libre, sellos y
// medición sobre planos.
//
// LAS ANOTACIONES NO REESCRIBEN EL DOCUMENTO. Van como objetos aparte en el
// /Annots de la página y el contenido original no se toca. Eso es lo que permite
// borrar un resaltado sin dejar marca, comparar con el original y no degradar el
// fichero en cada guardado. La única excepción deliberada de todo el producto es
// la redacción, que sí destruye —o no sería redacción—.
//
// CADA ANOTACIÓN LLEVA SU APARIENCIA. Se podría escribir solo el tipo y las
// coordenadas y dejar que el lector la dibuje, y así lo hacen muchas
// herramientas; el problema es que entonces cada lector la pinta a su manera y
// algunos —los de los móviles, y los navegadores— no la pintan en absoluto. Con
// el flujo de apariencia (/AP /N) escrito, lo que se ve aquí es lo que se ve en
// cualquier sitio, incluido al imprimir.
package pdf

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// TipoAnotacion es la clase de anotación, con los nombres del producto y no los
// de la especificación: quien llama piensa en «resaltar», no en «/Highlight».
type TipoAnotacion string

const (
	AnotResaltado  TipoAnotacion = "resaltado"
	AnotSubrayado  TipoAnotacion = "subrayado"
	AnotTachado    TipoAnotacion = "tachado"
	AnotOndulado   TipoAnotacion = "ondulado"
	AnotNota       TipoAnotacion = "nota"
	AnotTinta      TipoAnotacion = "tinta"
	AnotRectangulo TipoAnotacion = "rectangulo"
	AnotElipse     TipoAnotacion = "elipse"
	AnotLinea      TipoAnotacion = "linea"
	AnotFlecha     TipoAnotacion = "flecha"
	AnotPoligono   TipoAnotacion = "poligono"
	AnotTextoLibre TipoAnotacion = "texto"
	AnotSello      TipoAnotacion = "sello"
	AnotMedida     TipoAnotacion = "medida"
)

// Anotacion describe una marca sobre una página. Las coordenadas van en puntos
// y en el sistema del PDF (origen abajo-izquierda), que es el mismo que devuelve
// el render, así que la interfaz no tiene que convertir nada.
type Anotacion struct {
	Pagina int           `json:"pagina"` // 0-based
	Tipo   TipoAnotacion `json:"tipo"`
	// Rect es la caja de la anotación [x0 y0 x1 y1]. Para las de texto se calcula
	// sola a partir de los cuadros si no se da.
	Rect [4]float64 `json:"rect"`
	// Cuadros son las cajas de cada línea de texto marcada. Un resaltado que cruza
	// tres líneas son tres cuadros, no un rectángulo grande que taparía el margen.
	Cuadros [][4]float64 `json:"cuadros,omitempty"`
	// Trazos son los trazos del lápiz: cada uno una polilínea de puntos.
	Trazos [][][2]float64 `json:"trazos,omitempty"`
	// Puntos es la geometría de línea, flecha, polígono y medición.
	Puntos [][2]float64 `json:"puntos,omitempty"`

	Color         [3]float64  `json:"color"`
	ColorInterior *[3]float64 `json:"color_interior,omitempty"`
	Opacidad      float64     `json:"opacidad"`
	Grosor        float64     `json:"grosor"`

	Texto  string  `json:"texto,omitempty"`
	Autor  string  `json:"autor,omitempty"`
	Tamano float64 `json:"tamano,omitempty"`
	// Etiqueta es lo que se escribe sobre una medición («12,4 m») o en un sello
	// («APROBADO»), que puede tener varios renglones: el primero es el grande.
	Etiqueta string `json:"etiqueta,omitempty"`
	// Imagen es el fichero (PNG o JPEG) de un sello que no se escribe, se dibuja: un logotipo,
	// un cuño o la firma escaneada. Entra entero en su caja, sin deformarse.
	Imagen []byte `json:"imagen,omitempty"`
	// Escala es la del plano que se mide, 1:Escala; cero usa la de la página (/VP) o 1:1.
	Escala float64 `json:"escala,omitempty"`
	// Decimal es el separador decimal del rótulo de una medición («.» o «,»); vacío usa «.».
	Decimal string `json:"decimal,omitempty"`
	// Altura es la de un volumen, de verdad y en metros.
	Altura float64 `json:"altura,omitempty"`
	AspectoDeComentario
	// Fecha, si es cero, la pone quien escribe.
	Fecha time.Time `json:"fecha,omitzero"`
	// letra, si no es nil, es la letra incrustada con la que se escribe el texto.
	letra *letraAnot
	// giro es el /Rotate de su página: lo que lleva texto o una imagen se dibuja
	// derecho como se ve (pdfgiro.go).
	giro   int
	matriz pdfArray
	// ajena es un texto libre de otro lector que viene sin dibujo, y alineacion, su /Q.
	ajena      bool
	alineacion int
}

// maxAnotacionesPorDocumento acota lo que una sola llamada puede añadir. Sin
// tope, una petición con un millón de anotaciones ata el servidor con un cuerpo
// de pocos megas.
const maxAnotacionesPorDocumento = 20000

// AnadirAnotacionesPDF escribe una copia del documento con las anotaciones
// puestas. Las que ya tuviera se conservan.
func AnadirAnotacionesPDF(doc *PDFDoc, anots []Anotacion) ([]byte, error) {
	porPagina, err := repartirAnotaciones(doc, anots)
	if err != nil {
		return nil, err
	}

	if cambio := cambioDeAnotar(anots); doc.conservaFirmas() || doc.anexaPorAdjuntos(cambio) {
		return anexarAnotaciones(doc, porPagina, cambio)
	}

	e := NuevoEnsambladorPDF()
	for i := 0; i < doc.NumPaginas(); i++ {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
		if len(porPagina[i]) == 0 {
			continue
		}
		pp := e.ultimaPendiente()
		refs := make(pdfArray, 0, len(porPagina[i]))
		hayTransp := false
		for _, a := range porPagina[i] {
			hayTransp = hayTransp || a.normalizada().transparente()
			a.giro = doc.paginas[i].Rotacion
			refs = append(refs, e.escribirAnotaciones(a)...)
		}
		if hayTransp && pp.dict["Group"] == nil {
			if grupo := doc.grupoDePDFA(); grupo != nil {
				pp.dict["Group"] = grupo
			}
		}
		// Se AÑADEN a las que ya había: perder las anteriores al comentar sería
		// destruir el trabajo de otra persona sin decirlo. También cuando el
		// /Annots es una referencia a la matriz, que es como lo escriben muchos
		// productores: tomarlo solo si venía directo borraba las anotaciones y los
		// campos de la página al poner un comentario.
		pp.dict["Annots"] = append(e.arrayDeSalida(pp.dict["Annots"]), refs...)
		e.reserializarPendiente(pp)
	}
	return e.Bytes()
}

// repartirAnotaciones comprueba las que se quieren poner y las reparte por páginas.
func repartirAnotaciones(doc *PDFDoc, anots []Anotacion) (map[int][]Anotacion, error) {
	if len(anots) == 0 {
		return nil, fmt.Errorf("pdf: no se ha indicado ninguna anotación")
	}
	if len(anots) > maxAnotacionesPorDocumento {
		return nil, fmt.Errorf("pdf: demasiadas anotaciones de una vez (máximo %d)", maxAnotacionesPorDocumento)
	}

	porPagina := map[int][]Anotacion{}
	for _, a := range anots {
		if a.Pagina < 0 || a.Pagina >= doc.NumPaginas() {
			return nil, fmt.Errorf("pdf: la anotación apunta a la página %d y el documento tiene %d",
				a.Pagina+1, doc.NumPaginas())
		}
		if a.Tipo.mide() && a.Escala == 0 {
			if e := doc.escalaDeMedidaPara(a.Pagina, a.Puntos); e > 0 {
				a.Escala = e
			}
		}
		if err := a.comprobarPuntos(); err != nil {
			return nil, err
		}
		if _, err := a.normalizada().diccionario(); err != nil {
			return nil, err
		}
		if err := a.comprobarImagen(); err != nil {
			return nil, err
		}
		if a.enTexto() && !nuevaLetraAnot().escribe(a.Texto) {
			// Saldrían cuadros en lugar de letras, y sin dibujo no lo enseña ni PDFium.
			return nil, ErrLetraSinSustituto
		}
		porPagina[a.Pagina] = append(porPagina[a.Pagina], a)
	}
	return porPagina, nil
}

// cambioDeAnotar es lo que anotar pide a la certificación del documento: texto
// libre o un sello tapan la página, y /P 3 no los admite (comentarioAdmitido).
func cambioDeAnotar(anots []Anotacion) cambioAnexo {
	for _, a := range anots {
		if !comentarioAdmitido(pdfDict{"Subtype": pdfName(subtipoPDF(a.Tipo))}) {
			return anexoAnotacionesQueTapan
		}
	}
	return anexoAnotaciones
}

// anexarAnotaciones pone las anotaciones en una actualización incremental: el
// documento firmado no se reescribe y sus firmas siguen validando (pdfanexo.go).
// Por página cambia solo su diccionario, con el /Annots ampliado.
func anexarAnotaciones(doc *PDFDoc, porPagina map[int][]Anotacion, cambio cambioAnexo) ([]byte, error) {
	if err := admiteAnexo(doc, cambio); err != nil {
		return nil, err
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	cambiados := map[int]objetoSalida{}
	for i := 0; i < doc.NumPaginas(); i++ {
		if len(porPagina[i]) == 0 {
			continue
		}
		num := doc.paginas[i].num
		nodo, ok := doc.resolver(pdfRef{Num: num}).(pdfDict)
		if num == 0 || !ok {
			return nil, fmt.Errorf("%w: no se sabe qué objeto es la página %d", ErrInvalidaFirmas, i+1)
		}
		pagina := copiaLlana(nodo)
		annots := arrayResuelto(doc, nodo["Annots"])
		hayTransp := false
		for _, a := range porPagina[i] {
			hayTransp = hayTransp || a.normalizada().transparente()
			a.giro = doc.paginas[i].Rotacion
			annots = append(annots, e.escribirAnotaciones(a)...)
		}
		if hayTransp && pagina["Group"] == nil {
			if grupo := doc.grupoDePDFA(); grupo != nil {
				pagina["Group"] = grupo
			}
		}
		pagina["Annots"] = annots
		cambiados[num] = objetoSalida{valor: pagina}
	}
	return anexar(doc, e, cambiados)
}

// escribirAnotacion crea el objeto de la anotación y el de su apariencia, y
// devuelve el número del primero.
func (e *PDFEnsamblador) escribirAnotacion(a Anotacion) int {
	a = a.normalizada()
	a.cenirALaImagen()
	num := e.reservar()
	dict, _ := a.diccionario() // comprobado en repartirAnotaciones
	dict["NM"] = nombreNuevo(num, dict)
	if a.Imagen == nil && a.Tipo != AnotSello {
		l := &lienzo{d: &PDFDoc{}}
		if a.enTexto() {
			l.crecerParaElTexto(dict, a.giro)
		}
		// El dibujo sale del diccionario, que es de donde lo sacará el lector que la edite.
		e.dibujarComentario(l.d, dict, dict, a.giro)
		e.cuerpos[num-1] = objetoSalida{valor: dict}
		return num
	}
	if a.giro != 0 {
		a.Rect, a.matriz = cajaDerecha(a.Rect, a.giro)
	}

	if a.Imagen != nil {
		contenido, recursos := e.aparienciaDeImagen(a)
		if contenido != nil {
			e.escribirApariencia(a, dict, contenido, recursos)
		}
		e.cuerpos[num-1] = objetoSalida{valor: dict}
		return num
	}

	a.letra = nuevaLetraAnot()
	contenido, recursos := a.apariencia()
	if !e.escribirLetra(a.letra, recursos) {
		a.letra = nil // sin la Liberation, la Helvetica de siempre
		contenido, recursos = a.apariencia()
	}
	e.escribirApariencia(a, dict, contenido, recursos)
	e.cuerpos[num-1] = objetoSalida{valor: dict}
	return num
}

// enTexto: lleva el texto escrito en la página.
func (a Anotacion) enTexto() bool { return a.Tipo == AnotTextoLibre || a.Tipo == AnotLlamada }

// diccionario es todo lo suyo menos el dibujo.
func (a Anotacion) diccionario() (pdfDict, error) {
	dict := pdfDict{
		"Type":    pdfName("Annot"),
		"Subtype": pdfName(subtipoPDF(a.Tipo)),
		"Rect":    rectPDF(a.Rect),
		// Bit 3 (valor 4) = imprimir. Sin él, la anotación se ve en pantalla y
		// DESAPARECE al imprimir, que es la queja clásica de quien revisa en papel.
		"F": int64(4),
		"M": pdfString(fechaPDF(a.Fecha)),
	}
	// El /C de un texto libre es su fondo: con el color de la letra, el lector que lo
	// redibuja al editarlo lo deja en un bloque liso.
	if !a.enTexto() && a.Imagen == nil {
		dict["C"] = colorPDF(a.Color)
	}
	if a.Opacidad > 0 && a.Opacidad < 1 {
		dict["CA"] = a.Opacidad
	}
	if a.Texto != "" {
		dict["Contents"] = cadenaUTF16(a.Texto)
	}
	if a.Autor != "" {
		dict["T"] = cadenaUTF16(a.Autor)
	}
	if a.ColorInterior != nil && a.enTexto() {
		dict["C"] = colorPDF(*a.ColorInterior)
	} else if a.ColorInterior != nil {
		dict["IC"] = colorPDF(*a.ColorInterior)
	}
	a.completarDiccionario(dict)
	return dict, (&lienzo{d: &PDFDoc{}}).ponerAspecto(dict, pdfName(subtipoPDF(a.Tipo)), a.AspectoDeComentario)
}

// escribirLetra incrusta los glifos usados y los pone en los recursos.
func (e *PDFEnsamblador) escribirLetra(letra *letraAnot, recursos pdfDict) bool {
	if letra.sub.Vacio() {
		return false
	}
	num, err := letra.sub.Escribir(escritorDeFuente{e})
	if err != nil {
		return false
	}
	recursos["Font"] = pdfDict{"SytueAnotF": pdfRef{Num: num}}
	return true
}

// escribirApariencia escribe el XObject de la apariencia normal y lo pone en el
// /AP de la anotación.
func (e *PDFEnsamblador) escribirApariencia(a Anotacion, dict pdfDict, contenido []byte, recursos pdfDict) {
	numAP := e.reservar()
	apDict := pdfDict{
		"Type":     pdfName("XObject"),
		"Subtype":  pdfName("Form"),
		"BBox":     rectPDF(a.Rect),
		"FormType": int64(1),
	}
	if a.matriz != nil {
		apDict["Matrix"] = a.matriz
	}
	if recursos != nil {
		apDict["Resources"] = recursos
	}
	e.cuerpos[numAP-1] = objetoSalida{valor: apDict, flujo: contenido, esFlujo: true}
	dict["AP"] = pdfDict{"N": pdfRef{Num: numAP}}
}

// transparente: lo suyo se mezcla con lo que tiene debajo. Una imagen puede llevar
// partes que no tapan.
func (a Anotacion) transparente() bool {
	return a.Opacidad < 1 || a.Tipo == AnotResaltado || a.Imagen != nil
}

// comprobarImagen: solo un sello es una imagen, y ha de poder leerse. Sin mirarlo antes
// quedaría puesto un sello sin dibujo.
func (a Anotacion) comprobarImagen() error {
	if a.Imagen == nil {
		return nil
	}
	if a.Tipo != AnotSello {
		return inputError("Only a stamp can be an image.")
	}
	_, _, _, err := NuevoEnsambladorPDF().escribirImagen(a.Imagen, "imagen")
	return err
}

// cenirALaImagen deja la caja en lo que ocupa la imagen, lo más grande que cabe en la que se
// marcó, sin deformarla y centrada: una firma escaneada estirada al rectángulo ya no es la
// rúbrica de nadie, y en lo que sobrase se pulsaría un sello que ahí no está.
func (a *Anotacion) cenirALaImagen() {
	if a.Imagen == nil {
		return
	}
	cfg, _, err := decodificarCabeceraImagen(a.Imagen)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return
	}
	// Derecha según su EXIF, como la página de una foto: la rúbrica fotografiada con el móvil
	// también viene tumbada. Y en una hoja girada, como se ve.
	_, ancho, alto := matrizDeOrientacion(a.Imagen, float64(cfg.Width), float64(cfg.Height))
	if a.giro%180 != 0 {
		ancho, alto = alto, ancho
	}
	w, h := a.Rect[2]-a.Rect[0], a.Rect[3]-a.Rect[1]
	esc := math.Min(w/ancho, h/alto)
	dx, dy := (w-ancho*esc)/2, (h-alto*esc)/2
	a.Rect = [4]float64{a.Rect[0] + dx, a.Rect[1] + dy, a.Rect[2] - dx, a.Rect[3] - dy}
}

// aparienciaDeImagen dibuja la imagen en su caja, que ya tiene su proporción
// (cenirALaImagen). Da nil si la imagen no se escribe.
func (e *PDFEnsamblador) aparienciaDeImagen(a Anotacion) ([]byte, pdfDict) {
	num, _, _, err := e.escribirImagen(a.Imagen, "imagen")
	if err != nil {
		return nil, nil
	}
	w, h := a.Rect[2]-a.Rect[0], a.Rect[3]-a.Rect[1]
	m, _, _ := matrizDeOrientacion(a.Imagen, 1, 1)
	m = m.por(matriz{w, 0, 0, h, a.Rect[0], a.Rect[1]})
	recursos := pdfDict{
		"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto()},
		"XObject":    pdfDict{"SytueImg": pdfRef{Num: num}},
	}
	return []byte("q " + a.opaca(recursos) + matrizCM(m) + " /SytueImg Do Q\n"), recursos
}

// opaca pone en los recursos la opacidad de la marca y da el operador que la usa: en el color
// de un PDF no existe, hace falta un /ExtGState.
func (a Anotacion) opaca(recursos pdfDict) string {
	if a.Opacidad >= 1 {
		return ""
	}
	recursos["ExtGState"] = pdfDict{"SytueAnotGS": pdfDict{"Type": pdfName("ExtGState"), "ca": a.Opacidad, "CA": a.Opacidad}}
	return "/SytueAnotGS gs\n"
}

// normalizada rellena los huecos: color por defecto y grosor mínimo.
func (a Anotacion) normalizada() Anotacion {
	if a.Grosor <= 0 {
		a.Grosor = 2
	}
	if a.Opacidad <= 0 || a.Opacidad > 1 {
		a.Opacidad = 1
	}
	if a.Tamano <= 0 {
		a.Tamano = 11
	}
	if !(a.Escala > 0) || math.IsInf(a.Escala, 1) {
		a.Escala = 1
	}
	if a.Tipo.mide() && a.Etiqueta == "" {
		a.Etiqueta = a.loQueMide()
	}
	if a.Tipo == AnotCirculo && len(a.Puntos) == 2 {
		c, r := a.Puntos[0], largoDe(a.Puntos)+a.Grosor/2 // el borde va por dentro de la caja
		a.Rect = [4]float64{c[0] - r, c[1] - r, c[0] + r, c[1] + r}
	}
	if a.Fecha.IsZero() {
		a.Fecha = time.Now().UTC()
	}
	return a
}

// completarDiccionario añade las entradas propias de cada tipo.
func (a Anotacion) completarDiccionario(dict pdfDict) {
	switch a.Tipo {
	case AnotResaltado, AnotSubrayado, AnotTachado, AnotOndulado:
		dict["QuadPoints"] = cuadrosVistos(a.cuadrosEfectivos(), a.giro)
	case AnotNota:
		dict["Name"] = pdfName("Comment")
		dict["Open"] = false
	case AnotTinta:
		dict["InkList"] = trazosPDF(a.Trazos)
		dict["BS"] = pdfDict{"W": a.Grosor, "S": pdfName("S")}
	case AnotLinea, AnotFlecha, AnotMedida, AnotDiametro, AnotRadio:
		if len(a.Puntos) >= 2 {
			p0, p1 := a.Puntos[0], a.Puntos[len(a.Puntos)-1]
			dict["L"] = pdfArray{p0[0], p0[1], p1[0], p1[1]}
		}
		dict["BS"] = pdfDict{"W": a.Grosor, "S": pdfName("S")}
		a.conExtremos(dict)
	case AnotPoligono, AnotNube, AnotArea, AnotPolilinea, AnotPerimetro, AnotAngulo, AnotArco, AnotVolumen:
		a.conVertices(dict)
	case AnotInsercion:
		dict["Rect"] = rectPDF(cajaDeInsercion(a.giro, a.Puntos[0]))
	case AnotLlamada:
		dict["DA"], dict["Q"] = a.letraYColor(), int64(0)
		a.conLlamada(dict)
	case AnotRectangulo, AnotElipse, AnotCirculo:
		dict["BS"] = pdfDict{"W": a.Grosor, "S": pdfName("S")}
		if a.Tipo == AnotCirculo {
			dict["IT"] = pdfName(intencionCirculo)
		}
	case AnotTextoLibre:
		dict["DA"] = a.letraYColor()
		dict["Q"] = int64(0) // alineado a la izquierda
		// Sin borde: si no se dice nada, el lector que lo redibuja le pone uno de un punto.
		dict["BS"] = pdfDict{"W": int64(0), "S": pdfName("S")}
	case AnotSello:
		dict["Name"] = pdfName("Draft")
		if a.Imagen != nil {
			dict["Name"] = pdfName("SytueImage")
		} else if dict["Contents"] == nil {
			dict["Contents"] = cadenaUTF16(a.textoDeSello())
		}
	case AnotSustitucion: // son dos: escribirAnotaciones
	}
	if a.Tipo.mide() {
		// /Cap: lo medido va escrito en la página, no solo en su ventana.
		dict["Cap"], dict["DA"], dict["Contents"] = true, a.letraYColor(), cadenaUTF16(a.Etiqueta)
		dict["Measure"] = medidaConUnidadPDF(a.Escala, "", a.Decimal)
	}
}

func (a Anotacion) textoDeSello() string {
	if a.Etiqueta != "" {
		return a.Etiqueta
	}
	if a.Texto != "" {
		return a.Texto
	}
	return "APROBADO"
}

// conExtremos remata los de una línea. /IT marca la que mide: un lector que lo entienda ofrece
// medir con ella en vez de tratarla como una raya cualquiera.
func (a Anotacion) conExtremos(dict pdfDict) {
	izquierdo, derecho := pdfName("None"), pdfName("ClosedArrow")
	switch a.Tipo {
	case AnotFlecha, AnotRadio:
	case AnotMedida:
		// Sin topes, una cota parece una raya y no se sabe dónde empieza y acaba lo medido.
		izquierdo, derecho = "Butt", "Butt"
	case AnotDiametro:
		izquierdo = "ClosedArrow" // como en un plano: una a cada borde
	default:
		return
	}
	dict["LE"] = pdfArray{izquierdo, derecho}
	if derecho == "ClosedArrow" {
		dict["IC"] = colorPDF(a.Color) // es lo que rellena la punta
	}
	if a.Tipo.mide() {
		dict["IT"] = pdfName("LineDimension")
	}
}

// letraYColor es el /DA. Con el nombre de esta letra se reconocen los textos de la casa
// al redibujarlos (dibujoDeTextoLibre).
func (a Anotacion) letraYColor() pdfString {
	return pdfString(fmt.Sprintf("%s %s %s rg /SytueAnotF %s Tf",
		numPDF(a.Color[0]), numPDF(a.Color[1]), numPDF(a.Color[2]), numPDF(a.Tamano)))
}

// subtipoPDF traduce al nombre de la especificación.
func subtipoPDF(t TipoAnotacion) string {
	switch t {
	case AnotResaltado:
		return "Highlight"
	case AnotSubrayado:
		return "Underline"
	case AnotTachado:
		return "StrikeOut"
	case AnotOndulado:
		return "Squiggly"
	case AnotNota:
		return "Text"
	case AnotTinta:
		return "Ink"
	case AnotRectangulo:
		return "Square"
	case AnotElipse, AnotCirculo:
		return "Circle"
	case AnotLinea, AnotFlecha, AnotMedida, AnotDiametro, AnotRadio:
		return "Line"
	case AnotPoligono, AnotNube, AnotArea, AnotVolumen:
		return "Polygon"
	case AnotPolilinea, AnotPerimetro, AnotAngulo, AnotArco:
		return "PolyLine"
	case AnotInsercion:
		return "Caret"
	case AnotTextoLibre, AnotLlamada:
		return "FreeText"
	case AnotSello:
		return "Stamp"
	default:
		return "Square"
	}
}

func (a Anotacion) cuadrosEfectivos() [][4]float64 {
	if len(a.Cuadros) > 0 {
		return a.Cuadros
	}
	return [][4]float64{a.Rect}
}

// --- Apariencias -------------------------------------------------------------

// apariencia devuelve el flujo de contenido que dibuja un sello o un texto libre y los
// recursos que necesita. Lo demás lo dibuja su diccionario (dibujoDeMarcado).
func (a Anotacion) apariencia() ([]byte, pdfDict) {
	var b strings.Builder
	recursos := pdfDict{"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto()}}
	b.WriteString(a.opaca(recursos))
	r, g, bl := a.Color[0], a.Color[1], a.Color[2]
	fmt.Fprintf(&b, "%s %s %s RG %s %s %s rg %s w 1 J 1 j\n",
		numPDF(r), numPDF(g), numPDF(bl), numPDF(r), numPDF(g), numPDF(bl), numPDF(a.Grosor))
	if a.Tipo == AnotSello {
		a.dibujarSello(&b, recursos)
	} else {
		a.dibujarTextoLibre(&b, recursos)
	}
	return []byte(b.String()), recursos
}

func dibujarPolilinea(b *strings.Builder, pts [][2]float64, cerrar bool) {
	if len(pts) == 0 {
		return
	}
	fmt.Fprintf(b, "%s %s m", numPDF(pts[0][0]), numPDF(pts[0][1]))
	for _, p := range pts[1:] {
		fmt.Fprintf(b, " %s %s l", numPDF(p[0]), numPDF(p[1]))
	}
	if cerrar {
		b.WriteString(" h")
	}
	b.WriteString("\n")
}

// dibujarElipse aproxima el círculo con cuatro Bézier. La constante 0,5523 es la
// que hace que el error máximo frente al arco real quede por debajo de una
// diezmilésima del radio: a ojo, y también con lupa, es un círculo.
func dibujarElipse(b *strings.Builder, r [4]float64, margen float64) {
	x0, y0, x1, y1 := r[0]+margen, r[1]+margen, r[2]-margen, r[3]-margen
	cx, cy := (x0+x1)/2, (y0+y1)/2
	rx, ry := (x1-x0)/2, (y1-y0)/2
	if rx <= 0 || ry <= 0 {
		return
	}
	const k = 0.5523
	fmt.Fprintf(b, "%s %s m\n", numPDF(cx+rx), numPDF(cy))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", numPDF(cx+rx), numPDF(cy+ry*k), numPDF(cx+rx*k), numPDF(cy+ry), numPDF(cx), numPDF(cy+ry))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", numPDF(cx-rx*k), numPDF(cy+ry), numPDF(cx-rx), numPDF(cy+ry*k), numPDF(cx-rx), numPDF(cy))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", numPDF(cx-rx), numPDF(cy-ry*k), numPDF(cx-rx*k), numPDF(cy-ry), numPDF(cx), numPDF(cy-ry))
	fmt.Fprintf(b, "%s %s %s %s %s %s c\n", numPDF(cx+rx*k), numPDF(cy-ry), numPDF(cx+rx), numPDF(cy-ry*k), numPDF(cx+rx), numPDF(cy))
}

func (a Anotacion) dibujarSello(b *strings.Builder, recursos pdfDict) {
	texto := a.textoDeSello()
	lado := math.Min(a.Rect[2]-a.Rect[0], a.Rect[3]-a.Rect[1])
	if lado <= 0 {
		return
	}
	margen := math.Min(2, lado*0.1)
	grosor := math.Max(a.Grosor, 2)
	if lado < 20 {
		grosor = math.Min(grosor, math.Max(0.5, lado*0.1))
	}
	x0, y0, x1, y1 := a.Rect[0]+margen, a.Rect[1]+margen, a.Rect[2]-margen, a.Rect[3]-margen
	fmt.Fprintf(b, "%s w %s %s %s %s re S\n", numPDF(grosor),
		numPDF(x0), numPDF(y0), numPDF(x1-x0), numPDF(y1-y0))

	// El tamaño se ajusta al ancho disponible: un sello con el texto saliéndose de
	// su marco es peor que uno pequeño. Se mide con las métricas de la letra, no
	// con un ancho medio: las mayúsculas de Helvetica pasan de 0,62 em, y
	// «DRAFT» se salía del recuadro.
	lineas := slices.DeleteFunc(strings.Split(texto, "\n"), func(s string) bool { return a.anchoEnEm(s) <= 0 })
	if len(lineas) == 0 {
		return
	}
	cabe := func(s string) float64 { return (x1 - x0) * 0.9 / a.anchoEnEm(s) }
	alto := 1 + pasoDeSello*restoDeSello*float64(len(lineas)-1) // en letras del primero
	tam := math.Min(math.Min((y1-y0)*0.55, (y1-y0)*0.9/alto), cabe(lineas[0]))
	if tam <= 0.25 {
		return
	}
	y := (y0+y1)/2 - tam*0.35 + tam*(alto-1)/2
	for i, linea := range lineas {
		suyo := tam
		if i > 0 {
			suyo = math.Min(tam*restoDeSello, cabe(linea))
			y -= tam * restoDeSello * pasoDeSello
		}
		fmt.Fprintf(b, "BT /SytueAnotF %s Tf %s %s Td %s Tj ET\n",
			numPDF(suyo), numPDF((x0+x1)/2-a.anchoEnEm(linea)*suyo/2), numPDF(y), a.tj(linea))
	}
	recursos["Font"] = pdfDict{"SytueAnotF": a.letra.fuente()}
}

// Los renglones de un sello después del primero: su letra, contra la de él, y lo que bajan.
const (
	restoDeSello = 0.6
	pasoDeSello  = 1.25
)

// anchoEnEm mide el texto en em con la letra con la que se va a escribir: la
// Liberation incrustada o, sin ella, la Helvetica del visor, que mide lo mismo.
func (a Anotacion) anchoEnEm(texto string) float64 {
	if a.letra != nil {
		return a.letra.ancho(texto, 1)
	}
	return anchoHelveticaEnEm(texto)
}

// anchoHelveticaEnEm mide el texto con las métricas de la Helvetica estándar.
func anchoHelveticaEnEm(texto string) float64 {
	milesimas := 0.0
	for _, r := range texto {
		w, ok := anchoEstandar(&anchosHelvetica, string(r))
		if !ok {
			w = 556
		}
		milesimas += w
	}
	return milesimas / 1000
}

func (a Anotacion) dibujarTextoLibre(b *strings.Builder, recursos pdfDict) {
	if a.ColorInterior != nil {
		c := *a.ColorInterior
		fmt.Fprintf(b, "%s %s %s rg %s %s %s %s re f\n",
			numPDF(c[0]), numPDF(c[1]), numPDF(c[2]),
			numPDF(a.Rect[0]), numPDF(a.Rect[1]),
			numPDF(a.Rect[2]-a.Rect[0]), numPDF(a.Rect[3]-a.Rect[1]))
		fmt.Fprintf(b, "%s %s %s rg\n", numPDF(a.Color[0]), numPDF(a.Color[1]), numPDF(a.Color[2]))
	}
	if a.Texto == "" {
		return
	}
	lineas, margen, base := a.renglonesDeTexto()
	ancho := a.Rect[2] - a.Rect[0] - 2*margen
	mide := func(s string) float64 { return a.anchoEnEm(s) * a.Tamano }
	masLarga := 0.0
	for _, l := range lineas {
		masLarga = max(masLarga, mide(l))
	}
	b.WriteString("BT /SytueAnotF " + numPDF(a.Tamano) + " Tf\n")
	estrecha := 1.0
	if ancho > 0 && masLarga > ancho {
		estrecha = ancho / masLarga
		b.WriteString(numPDF(100*estrecha) + " Tz\n")
	}
	x, dy := 0.0, a.Rect[3]-margen-base
	for _, linea := range lineas {
		donde := a.Rect[0] + margen + float64(a.alineacion)/2*(ancho-estrecha*mide(linea))
		fmt.Fprintf(b, "%s %s Td %s Tj\n", numPDF(donde-x), numPDF(dy), a.tj(linea))
		x, dy = donde, -saltoDeRenglon*a.Tamano
	}
	b.WriteString("ET\n")
	recursos["Font"] = pdfDict{"SytueAnotF": a.letra.fuente()}
}

// saltoDeRenglon es lo que separa los de un texto libre, en cuerpos.
const saltoDeRenglon = 1.25

// renglonesDeTexto son los de un texto libre en su cuadro, el margen que dejan y lo que baja del
// margen el primero.
func (a Anotacion) renglonesDeTexto() (lineas []string, margen, base float64) {
	margen, base = 4, a.Tamano
	if a.ajena {
		margen, base = 2, 0.8*a.Tamano // más pegado al borde, como lo dibuja Acrobat
	}
	corte := a.Rect[2] - a.Rect[0] - 2*margen
	if a.ajena {
		corte *= 1.1 // su lector lo midió con otra letra: mejor apretarlo que partirlo
	}
	return partirEnLineas(a.Texto, corte, func(s string) float64 { return a.anchoEnEm(s) * a.Tamano }), margen, base
}

// altoDelTexto es lo que ocupa un texto libre, con sus márgenes.
func (a Anotacion) altoDelTexto() float64 {
	lineas, margen, base := a.renglonesDeTexto()
	return margen + base + (saltoDeRenglon*float64(len(lineas)-1)+0.25)*a.Tamano
}

// letraAnot es la Liberation Sans incrustada (SIL OFL 1.1) con la que se escribe
// el texto de un texto libre o un sello. Con la Helvetica sin incrustar de antes
// un PDF/A anotado perdía siempre la marca —la norma exige incrustar— y el texto
// en griego o cirílico no se podía escribir (WinAnsi).
type letraAnot struct {
	f   *pdffuente.Fuente
	sub *pdffuente.Subconjunto
	// cod, en vez de f y sub: la Helvetica sin incrustar (nuevaLetraSinIncrustar).
	cod *codificacionAnot
	// visor, con f: la de lo que el visor dibuja con letras que WinAnsi no tiene.
	visor *letraDelVisor
	// doc, en vez de todo lo anterior: la letra del formulario que nombra el
	// /DA de un campo que se redibuja al pintar (letraDelDA).
	doc *letraDelDA
	// parecida es la fuente del impreso a la que f sustituye (letraParaRellenar).
	parecida *fuentePDF
	// base, cuando cod != nil, elige la fuente estándar Type1 (p. ej. Helvetica-Bold,
	// Times-Italic, Courier); vacía es Helvetica.
	base string
}

// verticales son el ascendente y el descendente, en milésimas de em y el
// segundo negativo, con los que se centra e interlinea el texto de un campo.
// Sin letra del formulario, los que PDFium da a la Helvetica: 945 y −225.
func (l *letraAnot) verticales() (asc, desc float64) {
	if l != nil && l.doc != nil {
		return l.doc.asc, l.doc.desc
	}
	if l != nil && l.parecida != nil {
		nombre := "Helvetica"
		if l.parecida.conRemate {
			nombre = "Times"
		}
		if l.parecida.negrita {
			nombre += "-Bold"
		}
		if l.parecida.italica {
			nombre += "-Italic"
		}
		return metricasVerticalesEstandar(nombre)
	}
	return metricasVerticalesEstandar("Helvetica")
}

func nuevaLetraAnot() *letraAnot {
	f := pdffuente.Pila(false, false)[1]
	return &letraAnot{f: f, sub: f.NuevoSubconjunto()}
}

// letraParecida es la Liberation incrustada del estilo de una fuente del impreso, o la Sans
// si no hay ninguna.
func letraParecida(a *fuentePDF) *letraAnot {
	if a == nil {
		return nuevaLetraAnot()
	}
	f := caraParecida(a)
	return &letraAnot{f: f, sub: f.NuevoSubconjunto(), parecida: a}
}

// escribe dice si la letra tiene todos los caracteres del texto que se ven.
func (l *letraAnot) escribe(texto string) bool {
	for _, r := range texto {
		if !unicode.IsSpace(r) && !noSeEscribe(r) && l.f.Glifo(r) == 0 {
			return false
		}
	}
	return true
}

// noSeEscribe: un carácter que no se ve ni ocupa —una marca de dirección, un espacio de
// ancho cero, un control—. Escrito con una letra que no lo tiene salía como un cuadro.
func noSeEscribe(r rune) bool {
	return r != '\u00ad' && unicode.In(r, unicode.Cc, unicode.Cf)
}

// nuevaLetraSinIncrustar es la Helvetica del visor con WinAnsi y, para lo que
// WinAnsi no tiene, códigos libres con su nombre de glifo en /Differences
// (codificacionAnot). Es la de lo que el lector dibuja por su cuenta al pintar
// —un /FreeText sin /AP, un campo con /NeedAppearances—, que no tiene dónde
// escribir un subconjunto incrustado: su /Resources va entero en un
// diccionario.
func nuevaLetraSinIncrustar() *letraAnot {
	return &letraAnot{cod: &codificacionAnot{}}
}

// letraParaRedibujar es la letra de lo que el lector dibuja por su cuenta: la
// Helvetica sin incrustar, salvo en un texto con letras que WinAnsi no tiene.
// Al aplanarlo va la Liberation incrustada: la Helvetica de PDFium solo tiene
// las letras de su juego estándar, y en un aplanado la «ą», la «π» o la «Ж» se
// perdían aunque se vieran antes de aplanar. Y al pintarlo, la misma Liberation
// sin incrustar y por su nombre (letraDelVisor), para que aplanar no cambie la
// letra: la Helvetica se pinta con TeX Gyre Heros (caraDeReserva).
func (l *lienzo) letraParaRedibujar(texto string) *letraAnot {
	return l.letraParaRedibujarComo(texto, nil)
}

// letraParaRedibujarComo es letraParaRedibujar con la Liberation que se parece a la fuente
// que pide el impreso, la misma con la que se rellena (letraParaRellenar).
func (l *lienzo) letraParaRedibujarComo(texto string, parecida *fuentePDF) *letraAnot {
	if !strings.ContainsFunc(texto, fueraDeWinAnsi) || l.aplanarSinIncrustar {
		return nuevaLetraSinIncrustar()
	}
	letra := letraParecida(parecida)
	if l.incrustadas == nil {
		letra.visor = nuevaLetraDelVisor(letra.f, parecida)
		return letra
	}
	l.sinLetra = l.sinLetra || !letra.escribe(texto)
	return letra
}

// fueraDeWinAnsi: un carácter que se ve y que WinAnsi no tiene.
func fueraDeWinAnsi(r rune) bool {
	_, ok := winAnsiInverso[r]
	return !ok && r >= 0x20
}

// conLetra apunta, al aplanar, la letra incrustada con la que se dibujó st.
func (l *lienzo) conLetra(st *pdfStream, letra *letraAnot) *pdfStream {
	if l.incrustadas != nil && letra != nil && letra.sub != nil {
		l.incrustadas[st] = letra
	}
	return st
}

// tj es el operando de Tj para el texto: la cadena WinAnsi de la Helvetica, o
// los glifos de la Liberation incrustada.
func (a Anotacion) tj(texto string) string {
	return a.letra.tj(texto)
}

// El texto llega en orden de lectura y se escribe en el que se ve, que es el que
// siguen los glifos: el hebreo de un campo o de un comentario salía al revés.
func (l *letraAnot) tj(texto string) string {
	if l == nil {
		return "(" + escaparCadenaContenido(texto) + ")"
	}
	if l.doc != nil {
		return l.doc.tj(texto)
	}
	if l.visor != nil {
		return l.visor.tj(texto)
	}
	texto = ordenLogico(texto) // es su propia inversa
	if l.cod != nil {
		return "(" + l.cod.cadena(texto) + ")"
	}
	return l.glifos(texto)
}

// glifos es la cadena de glifos de la Liberation incrustada para un texto que ya está en el
// orden en que se ve.
func (l *letraAnot) glifos(texto string) string {
	var b strings.Builder
	b.WriteByte('<')
	for _, r := range texto {
		g := l.f.Glifo(r)
		if g == 0 && noSeEscribe(r) {
			continue
		}
		l.sub.Usar(g, r)
		fmt.Fprintf(&b, "%04X", g)
	}
	b.WriteByte('>')
	return b.String()
}

// ancho mide una cadena al tamaño dado con los avances que irán en /W. Sin la
// Liberation, a 0,5 em por carácter, la media de la Helvetica.
func (l *letraAnot) ancho(s string, tam float64) float64 {
	if l == nil {
		return anchoHelveticaEnEm(s) * tam
	}
	if l.cod != nil {
		return anchoBaseEnEm(l.base, s) * tam
	}
	if l.doc != nil {
		return l.doc.ancho(s) * tam / 1000
	}
	if l.visor != nil {
		return l.visor.ancho(s) * tam
	}
	milesimas := 0
	for _, r := range s {
		if g := l.f.Glifo(r); g != 0 || !noSeEscribe(r) {
			milesimas += l.f.Avance(g)
		}
	}
	return float64(milesimas) * tam / 1000
}

func anchoBaseEnEm(base, texto string) float64 {
	if base == "" || base == "Helvetica" {
		return anchoHelveticaEnEm(texto)
	}
	tabla, def := tablaEstandar(base)
	milesimas := 0.0
	for _, r := range texto {
		if tabla != nil {
			if w, ok := anchoEstandar(tabla, string(r)); ok {
				milesimas += w
				continue
			}
		}
		milesimas += def
	}
	return milesimas / 1000
}

// escritorDeFuente deja que pdffuente escriba su subconjunto en el ensamblador.
type escritorDeFuente struct{ e *PDFEnsamblador }

func (w escritorDeFuente) Objeto(cuerpo string) int {
	n := w.e.reservar()
	w.e.cuerpos[n-1] = objetoSalida{valor: objetoDeTexto(cuerpo)}
	return n
}

func (w escritorDeFuente) Flujo(dict string, datos []byte) int {
	n := w.e.reservar()
	w.e.cuerpos[n-1] = objetoSalida{valor: objetoDeTexto("<<" + dict + ">>"), flujo: datos, esFlujo: true}
	return n
}

func objetoDeTexto(s string) pdfObj {
	o, err := (&PDFDoc{}).parsearObjeto(&pdfLexer{buf: []byte(s)})
	if err != nil {
		return pdfNull{}
	}
	return o
}

// fuente es la Helvetica del visor con la codificación de l: WinAnsi y, si se
// usaron, los códigos libres de codificacionAnot. Se declara con un nombre
// propio (/SytueAnotF, /SytueCampoF) para no pisar el /F1 del documento. Con
// la letra del formulario, la de su /DR tal cual.
func (l *letraAnot) fuente() pdfObj {
	if l == nil {
		return fuenteTipo1Anot("", nil)
	}
	if l.doc != nil {
		return l.doc.recurso
	}
	if l.visor != nil {
		return l.visor.fuente()
	}
	return fuenteTipo1Anot(l.base, l.cod)
}

func fuenteHelveticaAnot(cod *codificacionAnot) pdfDict {
	return fuenteTipo1Anot("", cod)
}

func fuenteTipo1Anot(base string, cod *codificacionAnot) pdfDict {
	if base == "" {
		base = "Helvetica"
	}
	f := pdfDict{
		"Type":     pdfName("Font"),
		"Subtype":  pdfName("Type1"),
		"BaseFont": pdfName(base),
		"Encoding": pdfName("WinAnsiEncoding"),
	}
	if cod != nil && len(cod.nombres) > 0 {
		difs := pdfArray{int64(codigosLibresWinAnsi[0])}
		for i, n := range cod.nombres {
			if i > 0 && codigosLibresWinAnsi[i] != codigosLibresWinAnsi[i-1]+1 {
				difs = append(difs, int64(codigosLibresWinAnsi[i]))
			}
			difs = append(difs, pdfName(n))
		}
		f["Encoding"] = pdfDict{
			"Type": pdfName("Encoding"), "BaseEncoding": pdfName("WinAnsiEncoding"), "Differences": difs,
		}
	}
	return f
}

// codigosLibresWinAnsi son los códigos que el texto de una apariencia no usa en
// WinAnsi: los de control y los cinco huecos de 0x80-0x9F. Ahí van, por orden
// de aparición, las letras que WinAnsi no tiene.
var codigosLibresWinAnsi = func() []byte {
	var c []byte
	for b := byte(1); b < 0x20; b++ {
		c = append(c, b)
	}
	return append(c, 0x7F, 0x81, 0x8D, 0x8F, 0x90, 0x9D)
}()

// winAnsiInverso da el código WinAnsi de cada carácter que tiene uno.
var winAnsiInverso = func() map[rune]byte {
	libre := map[byte]bool{}
	for _, c := range codigosLibresWinAnsi {
		libre[c] = true
	}
	m := map[rune]byte{}
	for c := 0x20; c <= 0xFF; c++ {
		if !libre[byte(c)] {
			m[primeraRuna(textoWinAnsi(byte(c)))] = byte(c)
		}
	}
	return m
}()

// codificacionAnot reparte los códigos libres de WinAnsi entre las letras que
// no tiene (la «ł» de «Załącznik»), cada una con su nombre de glifo de Adobe,
// o uniXXXX si no lo tiene, que es como las encuentra el propio lector. Antes
// salían como «?». Pasados los 37 códigos libres, lo que sobra sigue siendo
// «?». Fuera de aquí no vale tanto: PDFium solo pinta las del juego estándar
// de su Helvetica (la «ł» sí, la «ą» no) y Poppler las amontona, sin anchura;
// por eso al aplanar va la Liberation incrustada (letraParaRedibujar).
type codificacionAnot struct {
	codigo  map[rune]byte
	nombres []string
}

func (c *codificacionAnot) cadena(texto string) string {
	var b strings.Builder
	for _, r := range texto {
		if r < 0x20 {
			// Los códigos de control son los libres: un tabulador es un
			// espacio y el resto no se pinta.
			if r != '\t' {
				continue
			}
			r = ' '
		}
		k, ok := winAnsiInverso[r]
		if !ok {
			k, ok = c.libre(r)
		}
		if !ok {
			k = '?'
		}
		switch k {
		case '(', ')', '\\':
			b.WriteByte('\\')
		}
		b.WriteByte(k)
	}
	return b.String()
}

func (c *codificacionAnot) libre(r rune) (byte, bool) {
	if k, ok := c.codigo[r]; ok {
		return k, true
	}
	if len(c.nombres) == len(codigosLibresWinAnsi) {
		return 0, false
	}
	if c.codigo == nil {
		c.codigo = map[rune]byte{}
	}
	k := codigosLibresWinAnsi[len(c.nombres)]
	c.codigo[r] = k
	c.nombres = append(c.nombres, nombreDeGlifoParaRuna(r))
	return k, true
}

// nombreDeGlifoParaRuna es el nombre de Adobe de un carácter, el más corto y
// el primero por orden si tiene varios, para que la misma letra dé siempre el
// mismo; o uniXXXX (uXXXXXX fuera del plano básico).
func nombreDeGlifoParaRuna(r rune) string {
	unaVezNombresPorRuna.Do(func() {
		nombresPorRuna = map[rune]string{}
		for _, tabla := range []map[string]rune{nombresAcentuados, nombresDeGlifo, nombresLatinos} {
			for n, gr := range tabla {
				if v, ya := nombresPorRuna[gr]; !ya || len(n) < len(v) || (len(n) == len(v) && n < v) {
					nombresPorRuna[gr] = n
				}
			}
		}
	})
	if n, ok := nombresPorRuna[r]; ok {
		return n
	}
	if 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' {
		return string(r)
	}
	if r > 0xFFFF {
		return fmt.Sprintf("u%06X", r)
	}
	return fmt.Sprintf("uni%04X", r)
}

var (
	unaVezNombresPorRuna sync.Once
	nombresPorRuna       map[rune]string
)

// palabraApretada es hasta dónde se estrecha una palabra que no cabe antes de partirla.
const palabraApretada = 0.8

// partirEnLineas ajusta el texto al ancho disponible con el ancho de verdad de cada letra.
// Una palabra que no cabe ni apretándola —una dirección de internet— se parte.
func partirEnLineas(texto string, ancho float64, mide func(string) float64) []string {
	var out []string
	texto = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(texto)
	for parrafo := range strings.SplitSeq(texto, "\n") {
		linea := ""
		for palabra := range strings.FieldsSeq(parrafo) {
			for _, trozo := range partirPalabra(palabra, ancho/palabraApretada, mide) {
				switch {
				case linea == "":
					linea = trozo
				case mide(linea+" "+trozo) <= ancho:
					linea += " " + trozo
				default:
					out = append(out, linea)
					linea = trozo
				}
			}
		}
		if out = append(out, linea); len(out) > 200 {
			return out[:200] // una nota no es un documento
		}
	}
	return out
}

func partirPalabra(palabra string, ancho float64, mide func(string) float64) []string {
	if ancho <= 0 || mide(palabra) <= ancho {
		return []string{palabra}
	}
	var out []string
	rs, ocupa := []rune(palabra), 0.0
	desde := 0
	for i, r := range rs {
		w := mide(string(r))
		if ocupa += w; ocupa > ancho && i > desde {
			out = append(out, string(rs[desde:i]))
			desde, ocupa = i, w
		}
	}
	return append(out, string(rs[desde:]))
}

// --- Ayudas de serialización -------------------------------------------------

func rectPDF(r [4]float64) pdfArray {
	return pdfArray{r[0], r[1], r[2], r[3]}
}

func trazosPDF(trazos [][][2]float64) pdfArray {
	lista := make(pdfArray, 0, len(trazos))
	for _, t := range trazos {
		pts := make(pdfArray, 0, 2*len(t))
		for _, p := range t {
			pts = append(pts, p[0], p[1])
		}
		lista = append(lista, pts)
	}
	return lista
}

func colorPDF(c [3]float64) pdfArray {
	return pdfArray{c[0], c[1], c[2]}
}

// cuadrosPDF traduce a /QuadPoints, cuyo orden es el que despista: NO es el de
// las esquinas de un rectángulo, sino arriba-izquierda, arriba-derecha,
// abajo-izquierda y abajo-derecha (§12.5.6.10).
func cuadrosPDF(cs [][4]float64) pdfArray {
	out := make(pdfArray, 0, 8*len(cs))
	for _, c := range cs {
		out = append(out, c[0], c[3], c[2], c[3], c[0], c[1], c[2], c[1])
	}
	return out
}

// cuadrosVistos son los mismos con sus esquinas en el orden en que se ve el texto: arriba a
// la izquierda, arriba a la derecha, abajo a la izquierda y abajo a la derecha. Con la página
// girada, por ese orden se sabe por dónde va la raya de un tachado.
func cuadrosVistos(cs [][4]float64, giro int) pdfArray {
	if giro == 0 {
		return cuadrosPDF(cs)
	}
	d, a := ejesVistos(giro)
	out := make(pdfArray, 0, 8*len(cs))
	for _, c := range cs {
		for _, q := range [4][2]float64{{-1, 1}, {1, 1}, {-1, -1}, {1, -1}} { // derecha y arriba
			for i := range 2 {
				lo, hi := c[i], c[i+2]
				if d[i]*q[0]+a[i]*q[1] > 0 {
					lo = hi
				}
				out = append(out, lo)
			}
		}
	}
	return out
}

// fechaPDF escribe una fecha en el formato del formato: «D:20260813142530Z».
func fechaPDF(t time.Time) string {
	return t.UTC().Format("D:20060102150405Z")
}

// cadenaUTF16 escribe una cadena con la marca de orden UTF-16BE, que es la única
// forma de que una tilde o un carácter cirílico sobrevivan en un PDF.
func cadenaUTF16(s string) pdfString {
	out := []byte{0xFE, 0xFF}
	for _, r := range s {
		if r > 0xFFFF {
			r1, r2 := utf16Par(r)
			out = append(out, byte(r1>>8&0xFF), byte(r1&0xFF), byte(r2>>8&0xFF), byte(r2&0xFF))
			continue
		}
		out = append(out, byte(r>>8&0xFF), byte(r&0xFF))
	}
	return out
}

func utf16Par(r rune) (uint16, uint16) {
	r -= 0x10000
	return uint16(0xD800 + (r>>10)&0x3FF), uint16(0xDC00 + r&0x3FF)
}

// numPDF formatea un número para un flujo de contenido: sin exponente, que no es
// válido en PDF, y con tres decimales, que a 72 ppp sobra.
func numPDF(v float64) string {
	return numPDFDecimales(v, 3)
}

// numPDFDecimales es numPDF con otra precisión. La pide lo que luego se multiplica
// mucho: el `Tc` de una edición se aplica a cada letra y lo escala la matriz de
// texto, y con tres decimales y un `Tm` de 48 la línea acababa un tercio de punto
// más allá de su sitio.
func numPDFDecimales(v float64, decimales int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	s := strings.TrimRight(fmt.Sprintf("%.*f", decimales, v), "0")
	s = strings.TrimSuffix(s, ".")
	if s == "" || s == "-" || s == "-0" {
		return "0"
	}
	return s
}

// escaparCadenaContenido escapa lo que rompe una cadena literal dentro de un
// flujo de contenido, y pasa el texto a WinAnsi, que es lo que entiende la
// Helvetica estándar.
func escaparCadenaContenido(s string) string {
	var b strings.Builder
	for _, r := range s {
		k, ok := winAnsiInverso[r]
		switch {
		case r < 0x20:
			k = byte(r & 0x1F)
		case !ok:
			k = '?' // fuera de WinAnsi: se marca en vez de escribir basura
		}
		switch k {
		case '(', ')', '\\':
			b.WriteByte('\\')
		}
		b.WriteByte(k)
	}
	return b.String()
}

// --- Lectura de anotaciones --------------------------------------------------

// AnotacionLeida es una anotación tal y como está en el documento, para
// enseñarla en el panel de comentarios.
type AnotacionLeida struct {
	Pagina int        `json:"pagina"`
	Tipo   string     `json:"tipo"`
	Rect   [4]float64 `json:"rect"`
	Texto  string     `json:"texto,omitempty"`
	Autor  string     `json:"autor,omitempty"`
	Fecha  string     `json:"fecha,omitempty"`
	// Cuando es Fecha en ISO 8601; vacía si no se entiende.
	Cuando string      `json:"cuando,omitempty"`
	Color  *[3]float64 `json:"color,omitempty"`
	// Puntos son los de una línea, una polilínea o un polígono, y Grosor, el de su trazo:
	// lo que hace falta para cambiarlos en la página.
	Puntos [][2]float64 `json:"puntos,omitempty"`
	Grosor float64      `json:"grosor,omitempty"`
	// Bloqueado: quien lo puso no deja moverlo ni cambiarle el aspecto (/F).
	Bloqueado bool `json:"bloqueado,omitempty"`
	// SoloLectura: ni siquiera se puede soltar.
	SoloLectura bool `json:"solo_lectura,omitempty"`
	// Lo demás que se le puede cambiar (PropiedadesDeComentario). Sin Opacidad, se ve entero.
	Opacidad   float64     `json:"opacidad,omitempty"`
	Relleno    *[3]float64 `json:"relleno,omitempty"`
	Guiones    []float64   `json:"guiones,omitempty"`
	Nube       float64     `json:"nube,omitempty"`
	Puntas     *[2]string  `json:"puntas,omitempty"`
	Tamano     float64     `json:"tamano,omitempty"`
	Alineacion int         `json:"alineacion,omitempty"`
	// RespuestaA es el índice, en esta misma lista, del comentario al que
	// contesta (/IRT). Nulo si no contesta a ninguno. Con esto el panel pinta el
	// hilo en vez de una fila suelta que no dice a qué responde.
	RespuestaA *int `json:"respuesta_a,omitempty"`
	// Grupo: no contesta a RespuestaA, va con él. Son los que alguien ha agrupado, o el tachado de
	// un texto que se reemplaza.
	Grupo bool `json:"grupo,omitempty"`
	// Estado de revisión (/State): «Accepted», «Rejected», «Completed»… Va en
	// inglés porque es lo que lee Acrobat; traducirlo lo rompería fuera de aquí.
	// Vacío mientras nadie lo haya revisado.
	Estado string `json:"estado,omitempty"`
	// VistoPor son los que le han puesto la marca de visto: es de cada uno, y no una decisión.
	VistoPor []string `json:"visto_por,omitempty"`
}

// AnotacionesDelDocumento lista las anotaciones de todas las páginas. Es lo que
// alimenta el panel lateral de comentarios, que es donde se revisa un documento
// de verdad: leyendo la lista, no cazando globitos por las páginas.
// leerAnotacion pasa el diccionario de UNA anotación a la forma que consume la
// interfaz. Sale del recorrido porque son seis campos opcionales seguidos —cada
// uno con su comprobación de tipo— y dentro del doble bucle dejaban la función
// por encima del techo de complejidad que vigila el linter, que aquí acierta: lo
// que cuesta seguir en `AnotacionesDelDocumento` es el hilo de /IRT, no leer un
// /Rect.
func (d *PDFDoc) leerAnotacion(ad pdfDict, pagina int, tipo string) AnotacionLeida {
	leida := AnotacionLeida{Pagina: pagina, Tipo: tipo}
	if r, ok := (&lienzo{d: d}).rectangulo(ad["Rect"]); ok {
		leida.Rect = r
	}
	leida.Texto = d.loQueDice(ad)
	if s, ok := d.resolver(ad["T"]).(pdfString); ok {
		leida.Autor = decodificarTextoPDF(s)
	}
	if s, ok := d.resolver(ad["M"]).(pdfString); ok {
		leida.Fecha = decodificarTextoPDF(s)
		if cuando, ok := leerFechaPDF(leida.Fecha); ok {
			leida.Cuando = cuando.Format(time.RFC3339)
		}
	}
	if c, ok := rgbDeMK(d.resolver(ad["C"])); ok {
		leida.Color = &c
	}
	l := &lienzo{d: d}
	if tipo == "FreeText" {
		// Su /C es el fondo: el suyo es el de la letra.
		tam, c := l.estiloDelTexto(ad)
		leida.Tamano, leida.Color = tam, &c
	}
	geometria := l.reales(ad["Vertices"])
	if tipo == "Line" {
		geometria = l.reales(ad["L"])
	}
	for i := 0; i+1 < len(geometria); i += 2 {
		leida.Puntos = append(leida.Puntos, [2]float64{geometria[i], geometria[i+1]})
	}
	l.propiedadesLeidas(ad, &leida)
	rt, _ := d.resolver(ad["RT"]).(pdfName)
	leida.Grupo = rt == "Group" && ad["IRT"] != nil
	f, _ := comoEntero(d.resolver(ad["F"]))
	leida.Bloqueado = f&(anotSoloLectura|anotBloqueada) != 0
	return leida
}

func (d *PDFDoc) AnotacionesDelDocumento() []AnotacionLeida {
	var out []AnotacionLeida
	// Número de objeto → posición en `out`, y quién responde a quién. El /IRT es
	// una referencia y lo que la interfaz necesita es un índice de esta lista.
	posicion := map[int]int{}
	apuntaA := map[int]int{}
	estados := estadosDeRevision{padre: map[int]int{}}
	for i := 0; i < d.NumPaginas(); i++ {
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		anots, _ := d.resolver(p.dict["Annots"]).(pdfArray)
		for _, a := range anots {
			ad, ok := d.resolver(a).(pdfDict)
			if !ok {
				continue
			}
			// Una marca de estado no se enumera pero SÍ se lee: es lo que dice si
			// un comentario está resuelto. Se apunta a quién señala y se resuelve
			// al final, cuando ya se sabe dónde cayó cada uno.
			if estados.anotar(d, a, ad) {
				continue
			}
			// El criterio de qué cuenta vive en un solo sitio: el índice de esta
			// lista es lo que usan borrar y responder, y si cada uno contara a su
			// manera se borraría —o se respondería a— la anotación de al lado.
			if !esAnotacionDeComentario(d, ad) {
				continue
			}
			sub, _ := d.resolver(ad["Subtype"]).(pdfName)
			// Dónde vive cada anotación, para resolver los /IRT al terminar: el
			// padre puede estar en una página posterior y aún no haberse visto.
			if r, ok := a.(pdfRef); ok {
				posicion[r.Num] = len(out)
			}
			if r, ok := ad["IRT"].(pdfRef); ok {
				apuntaA[len(out)] = r.Num
			}
			out = append(out, d.leerAnotacion(ad, i, string(sub)))
		}
	}
	// Al final, cuando ya se sabe dónde cayó cada una. Un /IRT que apunte a algo
	// que no se enumeró —una emergente, o un objeto que ya no está— se deja sin
	// resolver: la respuesta se enseña suelta, que es peor que en hilo pero mejor
	// que esconderla.
	for i, num := range apuntaA {
		if p, ok := posicion[num]; ok && p != i {
			out[i].RespuestaA = &p
		}
	}
	cortarVueltas(out)
	for i := range out {
		out[i].Grupo = out[i].Grupo && out[i].RespuestaA != nil
	}
	estados.decir(out, posicion)
	return out
}

// cortarVueltas: si se contestan en redondo, uno abre el hilo. Sin él no colgarían de ninguno y no
// se verían.
func cortarVueltas(leidas []AnotacionLeida) {
	vuelta := make([]int, len(leidas)) // en cuál se ha pasado por cada uno
	for i := range leidas {
		for j := i; vuelta[j] == 0 && leidas[j].RespuestaA != nil; j = *leidas[j].RespuestaA {
			vuelta[j] = i + 1
			if de := *leidas[j].RespuestaA; vuelta[de] == i+1 {
				leidas[de].RespuestaA = nil
			}
		}
	}
}

// estadosDeRevision son las marcas de estado del documento. Revisar dos veces deja dos y
// la buena es la de después: la de fecha posterior, la que responde a la otra o, si no lo
// dicen, la última. Solo el orden no basta, que Acrobat las escribe al revés.
type estadosDeRevision struct {
	marcas []marcaDeEstado
	vistos map[string][]marcaDeEstado // las de visto, de cada persona
	padre  map[int]int                // objeto de la marca → aquel al que responde
	// sabidos son los comentarios ya buscados: sin ellos, una cadena de veinte mil
	// marcas se recorría entera por cada una.
	sabidos map[int][2]int
}

// decir le pone a cada comentario su estado y quién lo ha visto; posicion es dónde está el de cada
// objeto.
func (e *estadosDeRevision) decir(leidas []AnotacionLeida, posicion map[int]int) {
	for num, estado := range e.ultimos(e.marcas) {
		if p, ok := posicion[num]; ok {
			leidas[p].Estado = estado
		}
	}
	for _, quien := range slices.Sorted(maps.Keys(e.vistos)) {
		for num, visto := range e.ultimos(e.vistos[quien]) {
			if p, ok := posicion[num]; ok && visto == estadoVisto {
				leidas[p].VistoPor = append(leidas[p].VistoPor, quien)
			}
		}
	}
}

type marcaDeEstado struct {
	de     int // el objeto al que responde
	estado string
	fecha  string // hasta los segundos
}

// anotar apunta la marca que lleve esta anotación y dice si lo era —y entonces no se
// enumera— o es un comentario de verdad. Las del modelo «Marked» son la señal de leído
// que cada uno se pone en Acrobat, no una decisión: van aparte.
func (e *estadosDeRevision) anotar(d *PDFDoc, a pdfObj, ad pdfDict) bool {
	st, ok := d.resolver(ad["State"]).(pdfString)
	if !ok {
		return false
	}
	r, ok := ad["IRT"].(pdfRef)
	if !ok {
		return true
	}
	if suya, ok := a.(pdfRef); ok {
		e.padre[suya.Num] = r.Num
	}
	m := marcaDeEstado{de: r.Num, estado: decodificarTextoPDF(st), fecha: fmt.Sprintf("%.16s", d.textoDe(ad["M"]))}
	switch {
	case d.textoDe(ad["StateModel"]) == modeloDeVisto:
		if e.vistos == nil {
			e.vistos = map[string][]marcaDeEstado{}
		}
		quien := d.textoDe(ad["T"])
		e.vistos[quien] = append(e.vistos[quien], m)
	case EstadosDeRevision[m.estado]:
		e.marcas = append(e.marcas, m)
	}
	return true
}

// ultimos es el estado que vale de cada comentario, de esas marcas.
func (e *estadosDeRevision) ultimos(marcas []marcaDeEstado) map[int]string {
	type vale struct {
		marcaDeEstado
		hondo int
	}
	mejor := map[int]vale{}
	for _, m := range marcas {
		num, hondo := e.comentarioDe(m.de)
		ya, hay := mejor[num]
		orden := cmp.Compare(hondo, ya.hondo)
		if m.fecha != "" && ya.fecha != "" && m.fecha != ya.fecha {
			orden = strings.Compare(m.fecha, ya.fecha)
		}
		if !hay || orden >= 0 {
			mejor[num] = vale{marcaDeEstado: m, hondo: hondo}
		}
	}
	out := make(map[int]string, len(mejor))
	for num, m := range mejor {
		out[num] = m.estado
	}
	return out
}

// comentarioDe sigue la cadena de marcas hasta el comentario: la segunda decisión de una
// persona responde a la primera, no a él (§12.5.6.3). Dice también cuántas había.
func (e *estadosDeRevision) comentarioDe(num int) (comentario, marcas int) {
	var camino []int
	for {
		if ya, ok := e.sabidos[num]; ok {
			comentario, marcas = ya[0], ya[1]
			break
		}
		sube, ok := e.padre[num]
		if !ok || len(camino) > len(e.padre) { // hay cadenas que vuelven a empezar
			comentario = num
			break
		}
		camino = append(camino, num)
		num = sube
	}
	if e.sabidos == nil {
		e.sabidos = map[int][2]int{}
	}
	for _, n := range slices.Backward(camino) {
		marcas++
		e.sabidos[n] = [2]int{comentario, marcas}
	}
	return comentario, marcas
}

// BorrarAnotacionesPDF quita las anotaciones indicadas por su índice dentro de
// la lista que devuelve AnotacionesDelDocumento, con lo que cuelga de ellas: su ventana
// emergente y las marcas de su revisión. Una respuesta a una borrada se queda, suelta.
//
// Uno sin firmar se reescribe, y lo que decían desaparece del fichero. En uno firmado va
// anexado, que es lo que deja la firma como estaba.
func BorrarAnotacionesPDF(doc *PDFDoc, indices []int) ([]byte, error) {
	if doc.conservaFirmas() {
		return anexarSinComentarios(doc, indices)
	}
	fuera := make(map[int]bool, len(indices))
	for _, i := range indices {
		fuera[i] = true
	}
	e := NuevoEnsambladorPDF()
	// Las borradas no se copian ni aunque otra apunte a ellas (/IRT, /Parent): lo que
	// decían seguiría en el fichero.
	e.excluidos = map[origenObj]bool{}
	estados := estadosDeRevision{padre: map[int]int{}}
	global := 0
	quedan := make([]pdfArray, doc.NumPaginas())
	for i := range quedan {
		anots, _ := doc.resolver(doc.paginas[i].dict["Annots"]).(pdfArray)
		quedan[i] = pdfArray{}
		for _, a := range anots {
			ad, ok := doc.resolver(a).(pdfDict)
			if !ok {
				continue
			}
			estados.anotar(doc, a, ad)
			// El MISMO criterio que al enumerarlas: el índice que llega aquí sale
			// de esa lista, y contar distinto borraría el comentario de al lado.
			if !esAnotacionDeComentario(doc, ad) {
				quedan[i] = append(quedan[i], a)
				continue
			}
			if !fuera[global] {
				quedan[i] = append(quedan[i], a)
			} else if r, ok := a.(pdfRef); ok {
				e.excluidos[origenObj{doc: doc, num: r.Num}] = true
			}
			global++
		}
	}
	for i := range quedan {
		quedan[i] = slices.DeleteFunc(quedan[i], func(a pdfObj) bool {
			return estados.cuelgaDe(doc, a, func(num int) bool { return e.excluidos[origenObj{doc: doc, num: num}] })
		})
		if err := e.anadirPagina(doc, i, 0, opcionesPagina{annots: quedan[i]}); err != nil {
			return nil, err
		}
	}
	return e.Bytes()
}

// cuelgaDe dice si `a` es la ventana emergente, la otra mitad o una marca de revisión de un
// comentario borrado.
func (e *estadosDeRevision) cuelgaDe(d *PDFDoc, a pdfObj, borrado func(num int) bool) bool {
	ad, _ := d.resolver(a).(pdfDict)
	if sub, _ := d.resolver(ad["Subtype"]).(pdfName); sub == "Popup" {
		de, ok := ad["Parent"].(pdfRef)
		return ok && borrado(de.Num)
	}
	irt, ok := ad["IRT"].(pdfRef)
	if rt, _ := d.resolver(ad["RT"]).(pdfName); ok && rt == "Group" {
		return borrado(irt.Num) // la otra mitad de un reemplazo
	}
	if !ok || esAnotacionDeComentario(d, ad) {
		return false
	}
	num, _ := e.comentarioDe(irt.Num)
	return borrado(num)
}

// quitar saca esos comentarios de la lista de su página, con lo que cuelga de ellos.
func (l listasDeAnotaciones) quitar(quitados []comentarioPropio) {
	fuera := map[int]map[int]bool{} // página → lugares
	borrados := map[int]bool{}
	for _, c := range quitados {
		if fuera[c.pagina] == nil {
			fuera[c.pagina] = map[int]bool{}
		}
		fuera[c.pagina][c.lugar] = true
		if c.num != 0 {
			borrados[c.num] = true
		}
	}
	estados := estadosDeRevision{padre: map[int]int{}}
	for i := range l.doc.paginas {
		for _, a := range arrayResuelto(l.doc, l.doc.paginas[i].dict["Annots"]) {
			if ad, ok := l.doc.resolver(a).(pdfDict); ok {
				estados.anotar(l.doc, a, ad)
			}
		}
	}
	for i := range l.doc.paginas {
		de := arrayResuelto(l.doc, l.doc.paginas[i].dict["Annots"])
		var quedan pdfArray
		for k, a := range de {
			if !fuera[i][k] && !estados.cuelgaDe(l.doc, a, func(num int) bool { return borrados[num] }) {
				quedan = append(quedan, a)
			}
		}
		if len(quedan) < len(de) {
			l.poner(i, quedan)
		}
	}
}

// anexarSinComentarios quita los comentarios de la lista de su página, con lo que cuelga
// de ellos.
func anexarSinComentarios(doc *PDFDoc, indices []int) ([]byte, error) {
	if doc.seReescribeAlAnexar() {
		return nil, fmt.Errorf("%w: la tabla de referencias estaba rota", ErrInvalidaFirmas)
	}
	todos := doc.comentariosEnumerados()
	var quitados []comentarioPropio
	for _, i := range indices {
		if i < 0 || i >= len(todos) {
			return nil, inputError(fmt.Sprintf("There is no comment number %d.", i+1))
		}
		quitados = append(quitados, todos[i])
	}
	if err := doc.admiteTocarComentarios(quitados, false); err != nil {
		return nil, err
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	listas := listasDeAnotaciones{doc: doc, cambian: map[int]pdfArray{}}
	listas.quitar(quitados)
	cambiados := map[int]objetoSalida{}
	if err := listas.escribirEn(cambiados); err != nil {
		return nil, err
	}
	return anexar(doc, e, cambiados)
}
