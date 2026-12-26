// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Ola P7 «Proteger»: CENSURA REAL y saneado de metadatos.
//
// Es la única operación del motor que reescribe el fichero DESTRUYENDO
// contenido, y lo es a propósito. Pintar un rectángulo negro encima deja debajo
// el texto entero —seleccionable, copiable y recuperable con cualquier extractor—
// así que eso no es censurar: es un incidente de protección de datos con retraso.
// Aquí se QUITAN del flujo de contenido los operadores de texto que caen en la
// zona marcada, y lo que queda ya no contiene esos bytes.
//
// Tres decisiones que sostienen la garantía:
//
//   - **El flujo original no se copia.** Se genera uno nuevo y el viejo no viaja
//     al documento de salida. Copiarlo y luego dejar de apuntarlo NO valdría: un
//     objeto huérfano se escribe igual en el fichero y el texto seguiría dentro,
//     a un editor hexadecimal de distancia.
//   - **Se sigue la matriz de verdad.** El CTM (`cm`, `q`, `Q`) y la matriz de
//     texto se llevan completas. Dar por hecho que las coordenadas del texto son
//     las de la página es la forma silenciosa de censurar el sitio equivocado.
//   - **Lo que no se puede garantizar, falla.** Un flujo que no se puede leer, una
//     imagen en línea sin cerrar o formularios anidados sin fin devuelven un error
//     claro. Una imagen de la zona que no se puede censurar píxel a píxel (un
//     códec que no se decodifica, datos rotos, un tamaño fuera de los topes) se
//     niega con ErrRedaccionImagenIlegible, y solo si quien censura lo confirma
//     (OpcionesRedaccion) se sustituye ENTERA por un recuadro negro, con el motivo
//     en el informe. Una censura que parece hecha y no lo está es peor que no
//     tenerla.
//
// LO QUE SE GARANTIZA, dicho sin adornos, en la zona marcada:
//
//   - **Texto**: se quitan los operadores de texto que caen dentro.
//   - **Imágenes** (XObject o en línea): se REESCRIBEN los píxeles de la zona a
//     negro, con su máscara suave, y se emite una imagen NUEVA solo para esta
//     página; la original no viaja al fichero de salida (si otra página la usa, la
//     conserva esa página, intacta). Un escaneo con el texto dentro queda censurado
//     de verdad, también uno que no cabe como RGBA: se censura sobre sus muestras
//     crudas (pdfredactmuestras.go) o, si es JPEG, sobre sus planos de luma y croma
//     (pdfredactjpeg.go).
//   - **Vectores** (trazos y rellenos): se eliminan los operadores de dibujo que
//     tocan la zona. Un rectángulo relleno se recorta (queda lo de fuera), una
//     línea recta se corta en la zona y se conserva el resto; cualquier otra forma
//     que la toque se quita ENTERA, que es lo conservador. Un trazado de recorte
//     (`W`) no pinta y se conserva: no puede esconder texto, pero conserva su forma.
//   - **Objetos de formulario** (membretes, logotipos, sellos): se aplica lo mismo
//     a su contenido en una COPIA propia de la página; la original no viaja si
//     ninguna otra página la dibuja. Uno sin /Resources pinta con los de quien lo
//     dibuja (§7.8.3) y su copia los lleva explícitos.
//   - **Degradados de malla o de función** que pinta `sh`: se rasterizan en su
//     recorte, la zona queda en negro en esa imagen y el degradado no viaja
//     (pdfredactsombra.go).
//   - La miniatura de la página (`/Thumb`) no viaja: es una foto de la página sin
//     censurar.
//
// Fuera de alcance, y dicho: los patrones (de mosaico o de degradado) con los que
// se rellena un trazado —el trazado se recorta, pero el patrón viaja, y ningún
// generador corriente esconde contenido en uno— y el texto o la imagen que una
// fuente tipo 3 dibuje con su propio programa.
//
// La UNIDAD de borrado del texto es el operador, no el glifo: si el generador
// pintó la línea entera con un solo `Tj`, se va la línea entera. Se peca de más,
// nunca de menos, porque el error en la otra dirección no se ve.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strings"
)

// ErrRedaccionNoGarantizada se devuelve cuando en la zona marcada hay algo que
// no se puede eliminar con garantías. Es un error de PRODUCTO, no un fallo: la
// interfaz debe contarlo y ofrecer una salida (rasterizar la página, recortar),
// nunca reintentar por su cuenta ni ignorarlo.
var ErrRedaccionNoGarantizada = errors.New("pdf: no se puede censurar la zona con garantías")

// maxAreasRedaccion acota las zonas de una petición, y maxAreasPorPagina las de una
// página: cada una se cruza con cada imagen y cada trazado de la suya. Un nombre
// buscado en un expediente entero son miles.
const maxAreasRedaccion, maxAreasPorPagina = 20000, 1000

// AreaRedaccion es un rectángulo que censurar.
//
// Las coordenadas van en PUNTOS y en el espacio de usuario de la página, las
// mismas de su /MediaBox y de las anotaciones: si la caja empieza en (100, 100),
// su esquina inferior izquierda es (100, 100) y no (0, 0). Eje Y hacia arriba,
// que es como piensa el PDF y al revés que un lienzo de navegador. Sin rotar: si la
// página lleva /Rotate, el visor gira lo dibujado DESPUÉS, así que quien recoge
// el rectángulo en pantalla tiene que deshacer ese giro antes de mandarlo.
type AreaRedaccion struct {
	// Pagina es 0-based.
	Pagina         int
	X1, Y1, X2, Y2 float64
	// Encima es lo que se ve en la zona ya censurada; nil, un recuadro negro.
	Encima *EncimaRedaccion
}

// finitos dice si ningún número es NaN ni infinito.
func finitos(v ...float64) bool {
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}

// normalizar deja las esquinas en orden para que un rectángulo dibujado de
// derecha a izquierda —que es la mitad de las veces— no tenga superficie
// negativa y se descarte sin censurar nada.
func (a AreaRedaccion) normalizar() AreaRedaccion {
	if a.X1 > a.X2 {
		a.X1, a.X2 = a.X2, a.X1
	}
	if a.Y1 > a.Y2 {
		a.Y1, a.Y2 = a.Y2, a.Y1
	}
	return a
}

// catalogoSinTexto es lo que censurar conserva del catálogo porque no puede
// repetir lo tapado: el idioma, cómo se abre (diseño, modo, preferencias y una
// apertura que solo lleva a una página), las intenciones de salida de PDF/A, la
// numeración de las páginas y las capas. Se quedan fuera la estructura, el
// índice, /Names, el formulario y las firmas.
//
// Las capas (/OCProperties) se quedan porque quitarlas ENSEÑA: sin ellas, lo que
// estaba en una capa apagada —una variante en otro idioma, un sello que solo se
// imprime— se pinta encima de lo demás. Solo llevan los nombres de las capas,
// que ya viajan con los recursos de cada página (/Properties); y lo que cae en la
// zona se borra igual esté en la capa que esté, encendida o no.
func catalogoSinTexto(doc *PDFDoc, k pdfName, v pdfObj) bool {
	switch k {
	case "Lang", "ViewerPreferences", "PageLayout", "PageMode", "OutputIntents", "PageLabels":
		return true
	case "OCProperties":
		_, ok := doc.resolver(v).(pdfDict)
		return ok
	case "OpenAction":
		destino := doc.resolver(v)
		if a, ok := destino.(pdfDict); ok {
			if s, _ := doc.resolver(a["S"]).(pdfName); s != "GoTo" || a["Next"] != nil {
				return false
			}
			destino = doc.resolver(a["D"])
		}
		_, esPagina := destino.(pdfArray)
		return esPagina
	}
	return false
}

// OpcionesRedaccion son las decisiones que solo puede tomar quien censura.
type OpcionesRedaccion struct {
	// QuitarImagenesIlegibles sustituye por un recuadro negro de su tamaño cada
	// imagen de la zona que no se puede censurar píxel a píxel: un códec que el
	// motor no decodifica, datos rotos o una imagen que no cabe en memoria. Se va
	// ENTERA, también lo que tenía fuera de la zona, y queda anotada en el
	// informe con el motivo. Sin esta opción la censura se niega con
	// ErrRedaccionImagenIlegible: quitar más de lo marcado lo decide una persona.
	QuitarImagenesIlegibles bool
}

// InformeRedaccion cuenta lo que la censura ha hecho más allá de borrar lo que
// caía en la zona: lo que se ha quitado entero o convertido en imagen.
type InformeRedaccion struct {
	// ImagenesQuitadas son las imágenes sustituidas por un recuadro negro
	// (OpcionesRedaccion.QuitarImagenesIlegibles).
	ImagenesQuitadas []ObjetoCensurado
	// DegradadosRasterizados son los degradados de malla o de función que tocaban
	// la zona y se han sustituido por una imagen suya ya censurada: sus datos de
	// vértice no viajan.
	DegradadosRasterizados []ObjetoCensurado
}

// ObjetoCensurado es una entrada del informe.
type ObjetoCensurado struct {
	// Pagina es 0-based, como en AreaRedaccion.
	Pagina int
	// Nombre es el del recurso en su página o formulario, o «en línea».
	Nombre string
	Motivo string
}

// RedactarPDF devuelve el documento con las zonas marcadas censuradas de verdad:
// el texto que caía dentro deja de existir en el fichero y encima queda un
// recuadro negro, que es lo que hace visible que ahí había algo.
//
// Las páginas sin zonas marcadas se copian tal cual.
func RedactarPDF(doc *PDFDoc, areas []AreaRedaccion) ([]byte, error) {
	out, _, err := RedactarPDFConOpciones(doc, areas, OpcionesRedaccion{})
	return out, err
}

// RedactarPDFConOpciones es RedactarPDF con las decisiones de quien censura, y
// devuelve además el informe de lo que se ha quitado entero o rasterizado.
func RedactarPDFConOpciones(doc *PDFDoc, areas []AreaRedaccion, opts OpcionesRedaccion,
) ([]byte, InformeRedaccion, error) {
	var informe InformeRedaccion
	out, err := redactar(doc, areas, &sesionCensura{
		pres: nuevoPresupuestoCensura(), opts: opts, informe: &informe,
	})
	if err != nil {
		return nil, InformeRedaccion{}, err
	}
	return out, informe, nil
}

// sesionCensura es lo que comparten todas las páginas y formularios de una
// censura.
type sesionCensura struct {
	// enCurso son los formularios en los que se está: uno que se incluye a sí mismo
	// no se pinta (formulario, pdfrender.go), y al censurar se quita.
	enCurso map[*pdfStream]bool
	// Un solo presupuesto para TODO el documento: un PDF hostil puede apuntar mil
	// veces a una imagen enorme, y cada página censurada la decodificaría de nuevo.
	pres    *presupuestoCensura
	opts    OpcionesRedaccion
	informe *InformeRedaccion
	// fuentes guarda las fuentes ya cargadas para medir, de todo el documento;
	// cajasTipo3, la caja de cada una de tipo 3 (cajaDeTipo3), y tinta, las de
	// los glifos ya leídos (medirLetra).
	fuentes    *lienzo
	cajasTipo3 map[*fuentePDF][4]float64
	tinta      *rasterizador
}

func redactar(doc *PDFDoc, areas []AreaRedaccion, sesion *sesionCensura) ([]byte, error) {
	porPagina, err := zonasRedaccionPorPagina(doc, areas)
	if err != nil {
		return nil, err
	}

	e := NuevoEnsambladorPDF()
	encima, err := e.nuevoEscritorEncima(areas)
	if err != nil {
		return nil, err
	}
	// El «0 g» de los recuadros lo cubre en un PDF/A sin intención de salida un
	// /DefaultGray calibrado (§6.2.4.3). Solo ahí: /DefaultGray reinterpreta TODO
	// el gris de dispositivo de la página, y en un documento cualquiera aclaraba
	// cada gris intermedio (el 25 % pasaba de 64 a 137) al censurar una palabra.
	// Un PDF/A conforme sin intención de salida no tiene gris de dispositivo que
	// cambiar.
	_, esPDFA := doc.declaraPDFA()
	grisCalibrado := esPDFA && componentesIntencion(doc) == 0
	// Censurar no conserva del catálogo nada que pueda llevar texto: el árbol de
	// estructura lleva /ActualText y /Alt, el índice títulos y /Names adjuntos, y
	// cualquiera de ellos puede repetir lo que se acaba de tapar.
	e.soloCatalogo = catalogoSinTexto
	e.sinMarcasDeCapa = true
	// Las zonas van en el espacio de usuario de la página, como las anotaciones
	// y la firma visible: es lo que mandan la web y el escritorio (aPDF ya suma
	// la esquina de la caja). Antes se les volvía a sumar la esquina del
	// MediaBox, y en una página que no empieza en (0, 0) la censura caía
	// desplazada y dejaba el texto que se quería tapar.
	absolutasPorPagina := porPagina
	// Los campos del formulario: viajan los de fuera; el que toca una zona, o
	// depende de uno que la toca, no viaja ni por los /Kids de su padre.
	formulario := doc.formularioAlCensurar(absolutasPorPagina)
	e.excluidos = make(map[origenObj]bool, len(formulario.excluidos))
	for n := range formulario.excluidos {
		e.excluidos[origenObj{doc: doc, num: n}] = true
	}
	for i := 0; i < doc.NumPaginas(); i++ {
		absolutas := absolutasPorPagina[i]
		if len(absolutas) == 0 {
			if err := e.AnadirPagina(doc, i, 0); err != nil {
				return nil, err
			}
			continue
		}
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		if err := e.anadirCensurada(doc, p, i, absolutas, sesion); err != nil {
			return nil, err
		}
		if err := encima.ponerEnUltima(p, absolutas); err != nil {
			return nil, err
		}
		if grisCalibrado {
			e.asegurarDefaultGray(e.ultimaPendiente())
		}
	}
	if forma := e.formularioCensurado(doc, formulario); forma != nil {
		e.ponerEnCatalogo("AcroForm", forma)
	}
	return e.Bytes()
}

// anadirCensurada añade la página i sin lo que hay en las zonas, con un recuadro en cada una.
func (e *PDFEnsamblador) anadirCensurada(doc *PDFDoc, p PDFPagina, i int, zonas []AreaRedaccion, sesion *sesionCensura) error {
	contenido, err := doc.contenidoDePagina(p)
	if err != nil {
		return fmt.Errorf("pdf: página %d: %w", i+1, err)
	}
	limpio, nivel, err := doc.censurarPagina(p, i, contenido, zonas, sesion)
	if err != nil {
		return fmt.Errorf("pdf: página %d: %w", i+1, err)
	}
	recursos, cambian, err := e.recursosCensurados(doc, nivel)
	if err != nil {
		return fmt.Errorf("pdf: página %d: %w", i+1, err)
	}
	if !cambian {
		recursos = nil // la página copia los suyos
	}
	pagina := opcionesPagina{annots: doc.annotsFueraDeZonas(p, zonas), recursos: recursos}
	if abiertos, ok := doc.contenidoSeCierra(limpio); ok {
		// El original va envuelto en q/Q para que lo que cambie no mueva los
		// recuadros, y con un Q más por cada q que deje sin cerrar —pasa—,
		// que el del envoltorio cerraría el suyo y no el nuestro.
		cierre := "\n" + strings.Repeat("Q\n", abiertos+1)
		pagina.contenido = append(append(append([]byte("q\n"), limpio...), cierre...), recuadrosNegros(zonas)...)
	} else {
		pagina.contenido, pagina.recursos = e.envolverContenido(doc, p, limpio, nivel, recursos, zonas)
	}
	return e.anadirPagina(doc, i, 0, pagina)
}

// zonasRedaccionPorPagina valida las áreas antes de modificar el documento.
func zonasRedaccionPorPagina(doc *PDFDoc, areas []AreaRedaccion) (map[int][]AreaRedaccion, error) {
	if len(areas) == 0 {
		return nil, fmt.Errorf("pdf: no se ha marcado ninguna zona que censurar")
	}
	if len(areas) > maxAreasRedaccion {
		return nil, fmt.Errorf("pdf: demasiadas zonas marcadas de una vez (máximo %d)", maxAreasRedaccion)
	}
	porPagina := map[int][]AreaRedaccion{}
	for _, a := range areas {
		if a.Pagina < 0 || a.Pagina >= doc.NumPaginas() {
			return nil, fmt.Errorf("pdf: la página %d no existe (el documento tiene %d)",
				a.Pagina+1, doc.NumPaginas())
		}
		if !finitos(a.X1, a.Y1, a.X2, a.Y2) {
			return nil, fmt.Errorf("pdf: la zona marcada en la página %d no tiene coordenadas válidas", a.Pagina+1)
		}
		n := a.normalizar()
		if n.X2-n.X1 <= 0 || n.Y2-n.Y1 <= 0 {
			// Un rectángulo sin superficie no censura nada y dejaría el recuadro
			// negro igual: exactamente la falsa sensación que hay que evitar.
			return nil, fmt.Errorf("pdf: la zona marcada en la página %d no tiene superficie", a.Pagina+1)
		}
		if porPagina[a.Pagina] = append(porPagina[a.Pagina], n); len(porPagina[a.Pagina]) > maxAreasPorPagina {
			return nil, fmt.Errorf("pdf: demasiadas zonas marcadas en la página %d (máximo %d)", a.Pagina+1, maxAreasPorPagina)
		}
	}

	return porPagina, nil
}

// SanearMetadatosPDF devuelve el documento sin nada que no haga falta para verlo.
//
// Se va TODO lo que arrastra procedencia, y se va porque el ensamblador escribe
// un catálogo y un tráiler nuevos en vez de copiar los de origen: el diccionario
// /Info (título, autor, asunto, palabras clave, aplicación de origen, fechas de
// creación y modificación), el XMP de /Root/Metadata, los identificadores /ID
// del tráiler —que siguen a un fichero entre copias— y el historial de
// actualizaciones incrementales, que desaparece al reescribir desde cero.
//
// Y lo que sí viajaba porque cuelga de las páginas: /Metadata por página,
// /PieceInfo —los datos privados de la aplicación que lo generó, donde algunos
// programas guardan el documento ORIGINAL entero— y /LastModified. Esos los
// descarta el propio ensamblador en cualquier operación (ver claveQueNoViaja),
// no solo aquí.
//
// Lo que NO toca: el texto y las imágenes del documento. Sanear no es censurar;
// para eso está RedactarPDF.
//
// Del catálogo solo viaja lo que hace falta para VER las páginas como eran: las
// capas, porque sin ellas las ocultas se enseñan, y el formulario, porque sin él
// los campos con /NeedAppearances no se redibujan y el documento deja de poder
// rellenarse. Del formulario no viaja el /XFA: lleva en su cabecera la fecha y
// un identificador de la plantilla, y a veces su propio XMP.
func SanearMetadatosPDF(doc *PDFDoc) ([]byte, error) {
	e := NuevoEnsambladorPDF()
	e.sinCatalogo = true
	e.sinMarcasDeCapa = true
	for i := 0; i < doc.NumPaginas(); i++ {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
	}
	if capas := doc.capas(); capas != nil {
		e.extrasCatalogo = pdfDict{"OCProperties": e.copiarValor(doc, capas)}
	}
	e.conservarFormulario(doc, "XFA")
	return e.Bytes()
}

// annotsFueraDeZonas devuelve las anotaciones de la página que NO tocan ninguna
// zona censurada, o nil si la página no tiene ninguna.
//
// Hay que filtrarlas ANTES de copiarlas, no después: una nota, un campo de
// formulario relleno o un comentario emergente sobre la zona censurada llevan el
// texto dentro (en /Contents, en /V o en su apariencia), y copiarlos para luego
// no apuntarlos dejaría el dato en el fichero igual que el flujo huérfano.
func (d *PDFDoc) annotsFueraDeZonas(p PDFPagina, zonas []AreaRedaccion) pdfArray {
	lista, ok := d.resolver(p.dict["Annots"]).(pdfArray)
	if !ok {
		return nil
	}
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	fuera := make(pdfArray, 0, len(lista))
	for _, a := range lista {
		an, ok := d.resolver(a).(pdfDict)
		if !ok {
			continue // una anotación ilegible no se copia: no se puede comprobar
		}
		if !l.anotacionEnZona(an, p.Rotacion, zonas) {
			fuera = append(fuera, a)
		}
	}
	return fuera
}

// anotacionEnZona dice si una anotación toca alguna zona: por su /Rect o por
// donde se dibuja, que no siempre es lo mismo. La de marcado sin /AP se dibuja
// con su geometría (/InkList, /L, /Vertices, /QuadPoints), y muchos ficheros
// traen un /Rect que no la cubre; la que lleva la marca NoRotate en una página
// con /Rotate gira alrededor de su esquina. Lo que se mira es lo que dibuja el
// pintado (aparienciaVisible y giroSinRotar), así que lo que se ve encima del
// recuadro es lo que se quita. Sin /Rect no se sabe dónde está: toca.
func (l *lienzo) anotacionEnZona(ad pdfDict, rotacion int, zonas []AreaRedaccion) bool {
	rect, ok := l.rectangulo(ad["Rect"])
	if !ok {
		return true
	}
	if (cajaPDF{x1: rect[0], y1: rect[1], x2: rect[2], y2: rect[3]}).tocaAlguna(zonas) {
		return true
	}
	_, donde, ok := l.aparienciaVisible(ad, false, false)
	if !ok {
		return false
	}
	giro := matrizPDF(l.giroSinRotar(ad, donde, rotacion))
	return cajaDeRectangulo(giro, donde[0], donde[1], donde[2], donde[3]).tocaAlguna(zonas)
}

// --- Geometría ---------------------------------------------------------------

// matrizPDF es la matriz afín de PDF [a b c d e f] (§8.3.3): la fila que falta
// es siempre [0 0 1], así que con seis números basta.
type matrizPDF [6]float64

var matrizIdentidad = matrizPDF{1, 0, 0, 1, 0, 0}

// por devuelve m×n: primero se aplica m y después n, que es el orden en el que
// PDF compone («cm» premultiplica sobre el CTM en curso).
func (m matrizPDF) por(n matrizPDF) matrizPDF {
	return matrizPDF{
		m[0]*n[0] + m[1]*n[2],
		m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2],
		m[2]*n[1] + m[3]*n[3],
		m[4]*n[0] + m[5]*n[2] + n[4],
		m[4]*n[1] + m[5]*n[3] + n[5],
	}
}

func (m matrizPDF) punto(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

// cajaPDF es un rectángulo alineado con los ejes en espacio de usuario.
type cajaPDF struct{ x1, y1, x2, y2 float64 }

// cajaDeRectangulo transforma las cuatro esquinas de un rectángulo por m y
// devuelve la caja que las envuelve. Envolver es lo correcto aquí: con texto
// girado la caja sobra por las esquinas, y sobrar censura de más —que se ve— en
// vez de quedarse corta —que no se ve.
func cajaDeRectangulo(m matrizPDF, x1, y1, x2, y2 float64) cajaPDF {
	xa, ya := m.punto(x1, y1)
	xb, yb := m.punto(x2, y1)
	xc, yc := m.punto(x2, y2)
	xd, yd := m.punto(x1, y2)
	return cajaPDF{
		x1: math.Min(math.Min(xa, xb), math.Min(xc, xd)),
		y1: math.Min(math.Min(ya, yb), math.Min(yc, yd)),
		x2: math.Max(math.Max(xa, xb), math.Max(xc, xd)),
		y2: math.Max(math.Max(ya, yb), math.Max(yc, yd)),
	}
}

// tocaAlguna dice si la caja se solapa con alguna zona marcada.
func (c cajaPDF) tocaAlguna(zonas []AreaRedaccion) bool {
	for _, z := range zonas {
		if c.x2 >= z.X1 && c.x1 <= z.X2 && c.y2 >= z.Y1 && c.y1 <= z.Y2 {
			return true
		}
	}
	return false
}

// interseccion es lo que tienen en común dos cajas. Si no se solapan queda una
// caja vacía (x1 > x2 o y1 > y2), que no toca ninguna zona.
func (c cajaPDF) interseccion(o cajaPDF) cajaPDF {
	return cajaPDF{
		x1: math.Max(c.x1, o.x1), y1: math.Max(c.y1, o.y1),
		x2: math.Min(c.x2, o.x2), y2: math.Min(c.y2, o.y2),
	}
}

// vacia dice si la caja no tiene superficie.
func (c cajaPDF) vacia() bool { return !(c.x1 < c.x2 && c.y1 < c.y2) }

// --- Censura del flujo de contenido ------------------------------------------

// Extensión vertical de la tinta respecto de la línea base, en fracción del
// cuerpo: los glifos suben hasta las tildes de las mayúsculas y bajan hasta el
// rabo de la «p». Generoso por arriba y por abajo, pero por debajo del
// interlineado normal (1,2) para no arrastrar la línea de al lado.
const (
	subeElTexto = 0.90
	bajaElTexto = 0.25
)

// censor lleva el estado gráfico necesario para saber DÓNDE cae cada cosa.
type censor struct {
	*sesionCensura
	doc      *PDFDoc
	recursos pdfDict
	nivel    *nivelCensura // recursos de este flujo y lo que se les cambia
	zonas    []AreaRedaccion
	diagonal float64 // de la página: cota superior de lo que puede avanzar una línea
	pagina   int     // 0-based, para el informe
	prof     int     // profundidad de recursión en XObjects de formulario
	cambios  int     // cuánto se ha quitado o reescrito: 0 = el flujo queda como estaba

	ctm matrizPDF
	lw  float64 // grosor de línea vigente, que ensancha lo que toca un trazo
	// recorte es una caja que envuelve la región de recorte vigente, en espacio
	// de página: el MediaBox, la /BBox de cada formulario y cada trazado `W`. Es lo
	// que acota lo que pinta un `sh`, que no tiene más extensión que esa.
	recorte cajaPDF
	papel   cajaPDF // el MediaBox de la página: lo más grande que puede ser el recorte
	pila    []estadoGrafico
	cam     *caminoCensura // trazado en construcción

	tm, tlm matrizPDF
	estadoTexto
	// recorteTexto cuenta, en el objeto de texto en curso, las letras en modo
	// recorte (Tr 4 a 7) que se quedan y las que se quitan (ver «ET»).
	recorteTexto struct{ quedan, quitadas int }
}

// estadoTexto son los parámetros de texto (§9.3): forman parte del estado
// gráfico, y un «Q» devuelve la fuente que había antes del «q».
type estadoTexto struct {
	tfs, tc, tw, th, tl, ts float64
	tr                      int
	fuente                  *fuentePDF // nil: no declarada
	medible                 bool       // ver fuenteMedible
}

// --- Fuentes ----------------------------------------------------------------

// fuenteMedible carga la fuente con la que se pinta, la misma de
// RenderizarPagina: lo que dice dónde cae cada letra es lo que la pone ahí al
// pintarla. Antes se medía con una tabla propia que solo entendía las fuentes
// simples con /Widths, y con las demás —una compuesta, que es lo que sale de
// casi cualquier procesador de textos, una de las 14 estándar sin anchos, una de
// tipo 3 o una vertical— se daba la cadena por larga hasta el borde del papel, y
// con ella todo lo que la seguía en la línea.
//
// `medible` es falso si no se puede medir con garantías, y entonces se hace eso
// mismo (pintarEntero): una fuente que los recursos no declaran (cada lector
// pinta con la suya, y vuelve nil), una compuesta cuya CMap da los CID con
// `bfchar` (PDFium la mide de otra forma) o una de tipo 3 sin /FontBBox, que no
// dice hasta dónde pintan sus glifos.
func (c *censor) fuenteMedible(ref pdfObj) (f *fuentePDF, medible bool) {
	fd, ok := c.doc.resolver(ref).(pdfDict)
	if !ok {
		return nil, false
	}
	if c.fuentes == nil {
		c.fuentes = &lienzo{d: c.doc, fuentes: map[string]*fuentePDF{}}
		c.cajasTipo3 = map[*fuentePDF][4]float64{}
	}
	f = c.fuentes.fuenteDeDict(fd, refClave(ref))
	if f.cmap != nil && f.cmap.conBF {
		return f, false
	}
	if f.type3 != nil {
		caja, ok := cajaDeTipo3(c.doc, fd, f.type3.matriz)
		if !ok {
			return f, false
		}
		c.cajasTipo3[f] = caja
	}
	return f, true
}

// cajaDeTipo3 es la /FontBBox de una fuente de tipo 3 llevada por su /FontMatrix
// al espacio de texto de un cuerpo 1: hasta dónde pinta cualquiera de sus
// glifos. Una caja de ceros dice que no se sabe (§9.6.5).
func cajaDeTipo3(d *PDFDoc, fd pdfDict, m matriz) ([4]float64, bool) {
	arr, ok := d.resolver(fd["FontBBox"]).(pdfArray)
	if !ok || len(arr) != 4 {
		return [4]float64{}, false
	}
	var v [4]float64
	for i := range v {
		v[i] = comoReal(d.resolver(arr[i]))
	}
	if v[0] == v[2] || v[1] == v[3] || !finitos(v[:]...) {
		return [4]float64{}, false
	}
	c := cajaDeRectangulo(matrizPDF(m), v[0], v[1], v[2], v[3])
	if !finitos(c.x1, c.y1, c.x2, c.y2) {
		return [4]float64{}, false
	}
	return [4]float64{c.x1, c.y1, c.x2, c.y2}, true
}

// censurarPagina reescribe el contenido de una página quitando lo que pinta en
// las zonas. Los recuadros negros los pone quien la escribe (redactar).
func (d *PDFDoc) censurarPagina(p PDFPagina, i int, contenido []byte, zonas []AreaRedaccion,
	sesion *sesionCensura,
) ([]byte, *nivelCensura, error) {
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	nivel := nuevoNivelCensura(recursos)
	c := nuevoCensor(d, nivel, sesion, zonas, math.Hypot(p.Ancho, p.Alto))
	c.pagina = i
	// Lo que se pinta fuera del MediaBox no se ve: es el recorte de partida. El
	// papel entero, no lo que enseña la /CropBox: lo que esta esconde sigue en
	// el fichero, y basta cambiar la caja para verlo.
	c.papel = cajaPDF{p.media[0], p.media[1], p.media[2], p.media[3]}
	c.recorte = c.papel
	limpio, err := c.reescribir(contenido)
	if err != nil {
		return nil, nil, err
	}
	return limpio, nivel, nil
}

// recuadrosNegros pinta las zonas. En gris de dispositivo (0 g) y no en RGB: es
// el mismo negro, y un PDF/A con intención de salida CMYK admite el gris pero no
// el RGB (6.2.4.3), así que censurar ya no le quita la marca. Los de otro color o
// con texto son de escritorEncima.
func recuadrosNegros(zonas []AreaRedaccion) []byte {
	var out bytes.Buffer
	for _, z := range zonas {
		if z.Encima != nil {
			continue
		}
		fmt.Fprintf(&out, "q 0 g %s %s %s %s re f Q\n",
			ftoa(z.X1), ftoa(z.Y1), ftoa(z.X2-z.X1), ftoa(z.Y2-z.Y1))
	}
	return out.Bytes()
}

func nuevoCensor(d *PDFDoc, nivel *nivelCensura, sesion *sesionCensura,
	zonas []AreaRedaccion, diagonal float64,
) *censor {
	return &censor{
		sesionCensura: sesion,
		doc:           d, recursos: nivel.recursos, nivel: nivel, zonas: zonas, diagonal: diagonal,
		ctm: matrizIdentidad, tm: matrizIdentidad, tlm: matrizIdentidad,
		estadoTexto: estadoTexto{tfs: 12, th: 1}, lw: 1,
	}
}

// hijo es el censor de un formulario que se dibuja desde este flujo con la
// matriz `ctm`: comparte zonas, presupuesto y página, y empieza en el recorte
// vigente y con el resto del estado gráfico limpio, como manda §8.10.1.
func (c *censor) hijo(nivel *nivelCensura, ctm matrizPDF) *censor {
	h := nuevoCensor(c.doc, nivel, c.sesionCensura, c.zonas, c.diagonal)
	h.ctm, h.prof, h.pagina, h.recorte, h.papel = ctm, c.prof+1, c.pagina, c.recorte, c.papel
	return h
}

// reescribir recorre el flujo copiando los bytes tal cual y saltándose, o
// sustituyendo, lo que cae en una zona: operadores de texto, trazados, imágenes
// en línea y objetos incrustados (`Do`).
//
// Se copia por RANGOS del original en vez de volver a serializar lo leído: un
// flujo de contenido lleva imágenes incrustadas y operadores que este código no
// interpreta, y reconstruirlo entero sería reescribir el documento del usuario
// para quitarle una línea.
func (c *censor) reescribir(contenido []byte) ([]byte, error) {
	var s salidaCensura
	var pila []pdfObj
	c.cam = nil

	lx := &pdfLexer{buf: contenido}
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			break
		}
		if empiezaObjeto(lx.buf[lx.pos]) {
			pila = c.apilarOperando(lx, pila)
			continue
		}
		inicioOp := lx.pos
		op := lx.operador()
		if op == "" {
			lx.pos++
			continue
		}

		hecho, err := c.tratarEspecial(&s, contenido, lx, op, inicioOp, pila)
		if err == nil && !hecho {
			err = c.copiarOperador(&s, contenido, lx, op, pila)
		}
		if err != nil {
			return nil, err
		}
		pila = pila[:0]
	}
	s.out.Write(contenido[s.corte:])
	return c.conMarcasLimpias(&s), nil
}

// salidaCensura es lo que se va escribiendo y hasta dónde del original está ya
// copiado.
type salidaCensura struct {
	out   bytes.Buffer
	corte int
	// marcas son las de contenido abiertas; limpiar, las que se cierran con algo
	// censurado dentro y texto que hay que quitarles (pdfredactmarcas.go).
	marcas, limpiar []marcaCensura
}

// tratarEspecial atiende lo que sustituye o quita más que un operador: las
// imágenes en línea y el pintado de un trazado. Dice si lo ha consumido.
func (c *censor) tratarEspecial(s *salidaCensura, contenido []byte, lx *pdfLexer,
	op string, inicioOp int, pila []pdfObj,
) (bool, error) {
	if op == "BI" {
		reemplazo, cambiado, fin, err := c.imagenEnLinea(contenido, lx.pos)
		if err != nil {
			return true, err
		}
		s.out.Write(contenido[s.corte:inicioOp])
		if cambiado {
			s.out.WriteString(reemplazo)
		} else {
			s.out.Write(contenido[inicioOp:fin])
		}
		s.corte, lx.pos = fin, fin
		return true, nil
	}

	// Un operador de trazado se anota ANTES de copiar su rango: `desdeSalida` es
	// donde empieza el trazado en lo ya escrito, y es lo que se trunca si después
	// resulta que toca la zona.
	if esOperadorDeTrazado(op) {
		c.sumarAlTrazado(op, pila, s.out.Len())
	}
	if op == "W" || op == "W*" {
		if c.cam == nil {
			c.cam = nuevoCaminoCensura(s.out.Len())
		}
		c.cam.recorte = true
	}
	if esPintadoDeTrazado(op) && c.cam != nil && c.cam.recorte {
		c.recortarCon(c.cam)
	}
	if !esPintadoDeTrazado(op) || c.cam == nil {
		return false, nil
	}
	accion := c.resolverTrazado(op)
	switch accion.tipo {
	case trazadoSustituir:
		s.out.Truncate(c.cam.desdeSalida)
		// El rango truncado traía el blanco que separaba al operador anterior: sin
		// uno nuevo, `g` y el número siguiente se pegan.
		s.out.WriteByte('\n')
		// Y lo mismo detrás de lo intermedio, que acaba en su operador: «255 0 0
		// rg» pegado al trazado recortado era «rg0», un operador que no existe,
		// y la página roja salía negra (pdf.js, filled-background.pdf).
		if len(c.cam.intermedios) > 0 {
			s.out.Write(c.cam.intermedios)
			s.out.WriteByte('\n')
		}
		s.out.WriteString(accion.texto)
	case trazadoSoloPintado:
		// El recorte se conserva y el pintado se anula: `n` cierra el trazado sin
		// dibujar nada.
		s.out.Write(contenido[s.corte:inicioOp])
		s.out.WriteString("n\n")
	case trazadoNada:
		return false, nil
	}
	s.corte = lx.pos
	c.cam = nil
	return true, nil
}

// recortarCon estrecha el recorte vigente con un trazado `W` que se acaba de
// pintar. Se usa la caja que lo envuelve, puntos de control incluidos: el
// recorte real es igual o más pequeño, así que se peca de grande. Un trazado sin
// puntos o con coordenadas que no son números no estrecha nada.
func (c *censor) recortarCon(k *caminoCensura) {
	if !k.hayCaja || !finitos(k.caja.x1, k.caja.y1, k.caja.x2, k.caja.y2) {
		return
	}
	c.recorte = c.recorte.interseccion(k.caja)
}

// copiarOperador copia el rango del operador tal cual o escribe su sustituto.
func (c *censor) copiarOperador(s *salidaCensura, contenido []byte, lx *pdfLexer,
	op string, pila []pdfObj,
) error {
	reemplazo, quitar, err := c.aplicar(op, pila)
	if err != nil {
		return err
	}
	antes := s.out.Len()
	if quitar {
		c.cambios++
		// Con blancos a los dos lados: lo quitado empezaba justo detrás del
		// operador anterior, y en un flujo compacto el sustituto se le pegaba
		// («TdT*»): un operador desconocido que se comía también el anterior.
		// Medido con Poppler sobre lo censurado (131 salidas así).
		s.out.WriteByte('\n')
		s.out.WriteString(reemplazo)
		s.out.WriteByte('\n')
	} else {
		s.out.Write(contenido[s.corte:lx.pos])
	}
	switch op {
	case "BMC", "BDC":
		c.abrirMarca(s, op, pila, antes)
	case "EMC":
		c.cerrarMarca(s)
	}
	// Lo que se escribe en mitad de un trazado sin ser del trazado (un color, un
	// grosor) se guarda aparte: si el trazado se quita, eso tiene que seguir.
	if c.cam != nil && !esOperadorDeTrazado(op) && !esPintadoDeTrazado(op) && op != "W" && op != "W*" {
		c.cam.intermedios = append(c.cam.intermedios, s.out.Bytes()[antes:]...)
	}
	if esPintadoDeTrazado(op) {
		c.cam = nil
	}
	s.corte = lx.pos
	return nil
}

// aplicar ejecuta un operador sobre el estado. Devuelve, para los operadores que
// pintan texto en una zona, con qué hay que sustituirlos y que hay que quitarlos.
func (c *censor) aplicar(op string, pila []pdfObj) (string, bool, error) {
	n := len(pila)
	// num(1) es el último operando, num(2) el anterior… Contar desde el final y
	// no desde el principio es lo que hace que un operando huérfano de un
	// operador anterior no desplace la lectura de todos los demás.
	num := func(desdeElFinal int) float64 {
		i := n - desdeElFinal
		if i < 0 || i >= n {
			return 0
		}
		v := comoReal(pila[i])
		return v
	}

	// Los operadores que SOLO mueven el estado van aparte, agrupados como los
	// agrupa el estándar: estado gráfico (§8.4), estado de texto (§9.3) y
	// posición de texto (§9.4.2). Abajo queda únicamente lo que puede acabar
	// censurando algo, que es lo que hay que poder leer de un vistazo.
	if c.mueveEstado(op, n, num, pila) {
		return "", false, nil
	}

	switch op {
	case "Tj", "'", "\"", "TJ":
		return c.textoQuePinta(op, pila, num)
	case "ET":
		return c.finDeTexto()

	case "Do":
		if n >= 1 {
			if nombre, ok := pila[n-1].(pdfName); ok {
				return c.tratarXObject(nombre)
			}
		}
	case "sh":
		if n >= 1 {
			if nombre, ok := pila[n-1].(pdfName); ok {
				return c.tratarDegradado(nombre)
			}
		}
	}
	return "", false, nil
}

// textoQuePinta atiende los cuatro operadores que pintan texto.
func (c *censor) textoQuePinta(op string, pila []pdfObj, num func(int) float64) (string, bool, error) {
	n := len(pila)
	switch op {
	case "'":
		// Salta de línea y pinta. Al quitarlo hay que dejar el salto: sin él, todo
		// lo que venga detrás se sube una línea.
		c.nuevaLinea(0, -c.tl)
	case "\"":
		// aw ac (cadena) " — fija espaciado de palabra y de carácter, salta de
		// línea y pinta; los tres efectos hay que conservarlos.
		if n >= 3 {
			c.tw, c.tc = num(3), num(2)
		}
		c.nuevaLinea(0, -c.tl)
	}
	if n == 0 {
		return "", false, nil
	}
	switch op {
	case "'":
		s, _ := pila[n-1].(pdfString)
		return c.pintarTexto(pdfArray{s}, "T* ")
	case "\"":
		s, _ := pila[n-1].(pdfString)
		return c.pintarTexto(pdfArray{s}, fmt.Sprintf("%s Tw %s Tc T* ", ftoa(c.tw), ftoa(c.tc)))
	case "TJ":
		if arr, ok := pila[n-1].(pdfArray); ok {
			return c.pintarTexto(arr, "")
		}
		return "", false, nil
	}
	s, _ := pila[n-1].(pdfString)
	return c.pintarTexto(pdfArray{s}, "")
}

// finDeTexto cierra un objeto de texto. Uno en modo recorte que se queda sin
// letras deja de recortar: sin glifos no hay trazado que cortar, y PDFium y
// Poppler pintan entonces TODO lo que el recorte tapaba (pdf.js,
// recursiveCompositGlyf.pdf: una página en blanco salía roja). Lo que
// recortaban eran las letras que se han quitado, así que el recorte que toca es
// el vacío.
func (c *censor) finDeTexto() (string, bool, error) {
	if r := c.recorteTexto; r.quitadas > 0 && r.quedan == 0 {
		return "ET 0 0 0 0 re W n", true, nil
	}
	return "", false, nil
}

// empiezaObjeto dice si un byte abre un operando —nombre, cadena, hexadecimal,
// array o número— en vez de un operador.
func empiezaObjeto(ch byte) bool {
	return ch == '/' || ch == '(' || ch == '<' || ch == '[' || ch == '+' || ch == '-' || ch == '.' ||
		(ch >= '0' && ch <= '9')
}

// apilarOperando lee un operando y lo apila. Lo que no se deja parsear no tumba
// el flujo: se avanza un byte y se sigue, porque un operando ilegible en mitad
// del contenido no justifica dejar de censurar el resto de la página.
//
// La pila se recorta a 64: los operadores se leen desde el FINAL, así que lo
// viejo no se usa y sin tope un flujo mal formado la haría crecer sin fin.
func (c *censor) apilarOperando(lx *pdfLexer, pila []pdfObj) []pdfObj {
	antes := lx.pos
	o, err := c.doc.parsearObjeto(lx)
	if err != nil || lx.pos == antes {
		lx.pos = antes + 1
		return pila
	}
	pila = append(pila, o)
	if len(pila) > 64 {
		pila = pila[len(pila)-64:]
	}
	return pila
}

// mueveEstado aplica los operadores que solo tocan el estado y dice si el
// operador era de alguno de esos tres grupos.
func (c *censor) mueveEstado(op string, n int, num func(int) float64, pila []pdfObj) bool {
	return c.estadoGrafico(op, n, num, pila) ||
		c.estadoDeTexto(op, n, num, pila) ||
		c.posicionDeTexto(op, n, num)
}

// estadoGrafico aplica los operadores de estado gráfico (§8.4) y dice si el
// operador era suyo. La matriz actual importa aquí porque es la que convierte
// las coordenadas del texto a las de la página, que son las de las zonas.
func (c *censor) estadoGrafico(op string, n int, num func(int) float64, pila []pdfObj) bool {
	switch op {
	case "q":
		// Tope: un flujo con millones de `q` sin cerrar no puede crecer sin fin.
		if len(c.pila) < maxPilaGrafica {
			c.pila = append(c.pila, estadoGrafico{c.ctm, c.lw, c.recorte, c.estadoTexto})
		}
	case "Q":
		if k := len(c.pila); k > 0 {
			e := c.pila[k-1]
			c.ctm, c.lw, c.recorte, c.estadoTexto = e.ctm, e.lw, e.recorte, e.texto
			c.pila = c.pila[:k-1]
		} else {
			// Un `Q` de más puede devolver, según el lector, el recorte de quien
			// dibuja este flujo: se da por perdido todo recorte salvo el papel.
			c.recorte = c.papel
		}
	case "w":
		c.lw = math.Abs(num(1))
	case "gs":
		// El grosor también puede venir de un estado gráfico con nombre.
		c.grosorDeEstado(pila)
	case "cm":
		if n >= 6 {
			c.ctm = matrizPDF{num(6), num(5), num(4), num(3), num(2), num(1)}.por(c.ctm)
		}
	default:
		return false
	}
	return true
}

// estadoDeTexto aplica los operadores de estado de texto (§9.3) y dice si el
// operador era suyo. Todos ellos entran en el cálculo de lo que ocupa una
// cadena, y por tanto en si cae dentro de una zona o no.
func (c *censor) estadoDeTexto(op string, n int, num func(int) float64, pila []pdfObj) bool {
	switch op {
	case "BT":
		c.tm, c.tlm = matrizIdentidad, matrizIdentidad
		c.recorteTexto.quedan, c.recorteTexto.quitadas = 0, 0
	case "Tf":
		// Como al pintar: el cuerpo es el último operando y la fuente, el
		// penúltimo. «11 Tf» se pinta con la de reserva a cuerpo 11, y aquí
		// se quedaba el cuerpo de antes, quizá 0, y la cadena no tocaba nada.
		c.tfs = num(1)
		var nombre pdfName
		if n >= 2 {
			nombre, _ = pila[n-2].(pdfName)
		}
		fuentes, _ := c.doc.resolver(c.recursos["Font"]).(pdfDict)
		c.fuente, c.medible = c.fuenteMedible(fuentes[nombre])
	case "Tr":
		c.tr = int(num(1))
	case "Tc":
		c.tc = num(1)
	case "Tw":
		c.tw = num(1)
	case "Tz":
		c.th = num(1) / 100
	case "TL":
		c.tl = num(1)
	case "Ts":
		c.ts = num(1)
	default:
		return false
	}
	return true
}

// posicionDeTexto aplica los operadores que mueven el lápiz (§9.4.2) y dice si
// el operador era suyo. Los que ADEMÁS pintan —«'» y «"»— no están aquí: se
// quedan con el pintado, porque de ellos puede salir una censura.
func (c *censor) posicionDeTexto(op string, n int, num func(int) float64) bool {
	switch op {
	case "Td":
		c.nuevaLinea(num(2), num(1))
	case "TD":
		c.tl = -num(1)
		c.nuevaLinea(num(2), num(1))
	case "Tm":
		if n >= 6 {
			c.tlm = matrizPDF{num(6), num(5), num(4), num(3), num(2), num(1)}
			c.tm = c.tlm
		}
	case "T*":
		c.nuevaLinea(0, -c.tl)
	default:
		return false
	}
	return true
}

// nuevaLinea mueve el origen de línea y sitúa ahí la matriz de texto.
func (c *censor) nuevaLinea(tx, ty float64) {
	c.tlm = matrizPDF{1, 0, 0, 1, tx, ty}.por(c.tlm)
	c.tm = c.tlm
}

// pintarTexto quita de lo que pinta un operador de texto las letras que caen en
// una zona, y de paso adelanta la matriz de texto lo que ocupa. Devuelve con qué
// sustituirlo y si hay que hacerlo.
//
// `elems` son las cadenas y los ajustes del operador en orden (un Tj es una
// sola cadena). `prefijo` es lo que el operador hacía ADEMÁS de pintar (saltar
// de línea, fijar espaciados) y que hay que conservar aunque el texto se vaya.
//
// Se quitan las letras y no la cadena entera, como Acrobat y Foxit: censurar un
// nombre en «Nombre: Juan Pérez, DNI 123» se llevaba la línea entera cuando iba
// en un solo Tj, que es como la escriben la mayoría de generadores. Cada letra
// quitada deja en el TJ un ajuste de su mismo avance, y lo que sigue se queda
// donde estaba.
func (c *censor) pintarTexto(elems pdfArray, prefijo string) (string, bool, error) {
	f := c.fuente
	if !c.medible || c.tfs == 0 || (!f.vertical && c.th == 0) {
		return c.pintarEntero(elems, prefijo)
	}
	// En vertical el ajuste de un TJ baja la línea y no lleva la escala
	// horizontal (§9.4.4); en horizontal la lleva.
	t := tjCensurado{porMil: c.tfs * c.th}
	if f.vertical {
		t.porMil = c.tfs
	}
	for _, el := range elems {
		switch v := el.(type) {
		case int64, float64:
			t.ajuste(comoReal(v))
			// Un ajuste positivo tira del lápiz hacia atrás (§9.4.3).
			c.moverLapiz(-comoReal(v) / 1000 * t.porMil)
		case pdfString:
			c.censurarCadena(&t, v)
		}
	}
	if t.quitadas == 0 {
		return "", false, nil
	}
	return t.texto(prefijo), true, nil
}

// censurarCadena mide cada letra de `v` y la deja o la quita según toque una
// zona, moviendo el lápiz como lo movería al pintarla.
func (c *censor) censurarCadena(t *tjCensurado, v pdfString) {
	enRecorte := c.tr >= 4 && c.tr <= 7
	desde := 0
	for _, g := range c.fuente.decodificar(v) {
		hasta := min(desde+g.largo, len(v))
		avance, caja := c.medirLetra(g)
		toca := cajaDeRectangulo(c.tm.por(c.ctm), caja[0], caja[1], caja[2], caja[3]).tocaAlguna(c.zonas)
		if toca {
			t.quitar(avance)
		} else {
			t.quedar(v[desde:hasta])
		}
		if enRecorte {
			c.contarEnRecorte(!toca)
		}
		c.moverLapiz(avance)
		desde = hasta
	}
}

// moverLapiz avanza la matriz de texto `d` en el sentido de la escritura.
func (c *censor) moverLapiz(d float64) {
	if c.fuente.vertical {
		c.tm = matrizPDF{1, 0, 0, 1, 0, d}.por(c.tm)
	} else {
		c.tm = matrizPDF{1, 0, 0, 1, d, 0}.por(c.tm)
	}
}

// tjCensurado escribe el TJ que sustituye a una cadena de la que se quitan
// letras: las que se quedan, juntas, y el avance de las quitadas como un
// ajuste, para que lo que va detrás no se mueva.
type tjCensurado struct {
	b        strings.Builder
	trozo    pdfString // letras que se quedan, sin escribir aún
	hueco    float64   // avance de las letras quitadas, sin escribir aún
	porMil   float64   // lo que mueve un ajuste de 1000
	quitadas int
}

func (t *tjCensurado) volcar() {
	if len(t.trozo) > 0 {
		var buf bytes.Buffer
		escribirCadenaPDF(&buf, t.trozo)
		t.b.Write(buf.Bytes())
		t.b.WriteByte(' ')
		t.trozo = t.trozo[:0]
	}
	if t.hueco != 0 {
		t.b.WriteString(ajusteTJ(-t.hueco*1000/t.porMil) + " ")
		t.hueco = 0
	}
}

func (t *tjCensurado) quedar(letra pdfString) {
	if t.hueco != 0 {
		t.volcar()
	}
	t.trozo = append(t.trozo, letra...)
}

func (t *tjCensurado) quitar(avance float64) {
	if len(t.trozo) > 0 {
		t.volcar()
	}
	t.hueco += avance
	t.quitadas++
}

// ajuste copia un número del TJ original.
func (t *tjCensurado) ajuste(v float64) {
	t.volcar()
	t.b.WriteString(ftoa(v) + " ")
}

func (t *tjCensurado) texto(prefijo string) string {
	t.volcar()
	return prefijo + "[" + strings.TrimSuffix(t.b.String(), " ") + "] TJ"
}

// medirLetra dice cuánto adelanta una letra el lápiz y dónde puede pintar, en
// el espacio de texto con la escala horizontal y la subida ya aplicadas: lo que
// la matriz de texto lleva a la página.
//
// La caja junta lo que ocupa su avance —con la altura de un texto normal, de
// las tildes de las mayúsculas al rabo de la «p»— y la tinta del glifo, que
// puede salirse de él: la «W» de una fuente sin incrustar que declara 0,4 em
// de avance y que la sustituta pinta de casi uno, o un tipo 3 con su propia
// /FontMatrix, cuyos glifos no miden un em (pdf.js, issue5896.pdf). Sin la
// tinta, una letra cuyo avance quedaba fuera de la zona y cuyo dibujo caía
// dentro se quedaba en el fichero debajo del recuadro.
func (c *censor) medirLetra(g glifo) (avance float64, caja [4]float64) {
	f := c.fuente
	tam := math.Abs(c.tfs)
	abajo, arriba := c.ts-bajaElTexto*tam, c.ts+subeElTexto*tam
	// (ox, oy) es dónde se dibuja el glifo desde el origen: en vertical, centrado
	// y por debajo (§9.7.4.3).
	ox, oy := 0.0, 0.0
	if f.vertical {
		avance = g.alto/1000*c.tfs + c.tc
		if g.esEspacioSimple {
			avance += c.tw
		}
		ox, oy = -g.vx/1000*c.tfs*c.th, -g.vy/1000*c.tfs
		w := g.ancho / 1000 * c.tfs * c.th
		caja = [4]float64{ox + math.Min(0, w), math.Min(oy+abajo, avance), ox + math.Max(0, w), math.Max(oy+arriba, 0)}
	} else {
		avance = g.ancho/1000*c.tfs + c.tc
		if g.esEspacioSimple {
			avance += c.tw // el espaciado de palabra solo va al código 32 de un byte
		}
		avance *= c.th
		caja = [4]float64{math.Min(0, avance), abajo, math.Max(0, avance), arriba}
		if avance == 0 {
			// Un acento de avance cero se monta sobre la letra anterior.
			caja[0], caja[2] = -tam/2, tam/2
		}
	}
	if t3, ok := c.cajasTipo3[f]; ok && f.type3 != nil {
		if d1, ok := c.cajaD1(f.type3, g); ok {
			t3 = unirCajas(t3, d1)
		}
		return avance, unirCajas(caja, c.cajaEnTexto(t3, c.tfs, ox, oy))
	}
	// La tinta solo se lee cerca de una zona: leer el contorno de cada glifo de
	// la página sería pintarla. Dos em de margen cubren lo que una letra se sale
	// de su avance.
	cerca := [4]float64{caja[0] - 2*tam, caja[1] - 2*tam, caja[2] + 2*tam, caja[3] + 2*tam}
	if !cajaDeRectangulo(c.tm.por(c.ctm), cerca[0], cerca[1], cerca[2], cerca[3]).tocaAlguna(c.zonas) {
		return avance, caja
	}
	if t, ok := c.tintaDeGlifo(g); ok {
		caja = unirCajas(caja, c.cajaEnTexto(t, c.tfs, ox, oy))
	}
	return avance, caja
}

// tintaDeGlifo es la caja del contorno del glifo en el espacio de texto de un
// cuerpo 1, sin escala horizontal: la misma cara y el mismo glifo que pinta
// RenderizarPagina, sin el estrechado que se le aplica a una sustituta.
func (c *censor) tintaDeGlifo(g glifo) ([4]float64, bool) {
	cara, upem := c.fuente.caraSfnt()
	if cara == nil || upem <= 0 {
		return [4]float64{}, false
	}
	if c.tinta == nil {
		c.tinta = &rasterizador{}
	}
	gid, ok := c.fuente.indiceDeGlifoRecordado(cara, &c.tinta.buf, g)
	if !ok {
		return [4]float64{}, false
	}
	t := c.tinta.cajaDeGlifo(cara, gid, upem)
	if t.ilegible || t.vacio {
		return [4]float64{}, false
	}
	// Las coordenadas de sfnt van en 26.6 y con la y hacia abajo.
	k := 1 / upem / 64
	d := c.fuente.desplazamientoGlifo(gid) / upem
	return [4]float64{t.x0*k + d, -t.y1 * k, t.x1*k + d, -t.y0 * k}, true
}

// cajaD1 es la caja que declara con «d1» el glifo de tipo 3 que pinta `g`
// (§9.6.5), llevada por la /FontMatrix al espacio de texto de un cuerpo 1. Es la
// que mide PDFium, y la /FontBBox puede no servir: en issue14999_reduced.pdf
// (pdf.js) es [0 0 1 -1] para glifos de cien unidades, y la «p» cuyo rabo
// entraba en la zona se quedaba. Se junta con ella, no la sustituye.
func (c *censor) cajaD1(t *type3, g glifo) ([4]float64, bool) {
	if g.bruto > 0xff {
		return [4]float64{}, false
	}
	nombre, hay := t.codificacion[byte(g.bruto)] //nolint:gosec // G115: la condición deja el código por debajo de 0x100
	if !hay {
		return [4]float64{}, false
	}
	flujo, ok := c.doc.resolver(t.procs[nombre]).(*pdfStream)
	if !ok {
		return [4]float64{}, false
	}
	datos, err := t.contenido(c.doc, nombre, flujo)
	if err != nil {
		return [4]float64{}, false
	}
	// «wx wy llx lly urx ury d1» es lo primero del glifo, o el glifo no tiene caja.
	var v []float64
	lx := &pdfLexer{buf: datos}
	for len(v) <= 6 {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) || !empiezaObjeto(lx.buf[lx.pos]) {
			break
		}
		o, err := c.doc.parsearObjeto(lx)
		if err != nil {
			return [4]float64{}, false
		}
		v = append(v, comoReal(o))
	}
	if len(v) != 6 || lx.operador() != "d1" || !finitos(v...) {
		return [4]float64{}, false
	}
	b := cajaDeRectangulo(matrizPDF(t.matriz), v[2], v[3], v[4], v[5])
	if !finitos(b.x1, b.y1, b.x2, b.y2) {
		return [4]float64{}, false
	}
	return [4]float64{b.x1, b.y1, b.x2, b.y2}, true
}

// cajaEnTexto lleva una caja de un cuerpo 1 al cuerpo `tfs`, con la escala
// horizontal y la subida, desde el punto donde se dibuja el glifo.
func (c *censor) cajaEnTexto(t [4]float64, tfs, ox, oy float64) [4]float64 {
	x1, x2 := t[0]*tfs*c.th, t[2]*tfs*c.th
	y1, y2 := t[1]*tfs, t[3]*tfs
	return [4]float64{
		ox + math.Min(x1, x2), c.ts + oy + math.Min(y1, y2),
		ox + math.Max(x1, x2), c.ts + oy + math.Max(y1, y2),
	}
}

func unirCajas(a, b [4]float64) [4]float64 {
	return [4]float64{math.Min(a[0], b[0]), math.Min(a[1], b[1]), math.Max(a[2], b[2]), math.Max(a[3], b[3])}
}

// contarEnRecorte apunta una letra pintada en modo recorte (ver «ET»).
func (c *censor) contarEnRecorte(queda bool) {
	if queda {
		c.recorteTexto.quedan++
	} else {
		c.recorteTexto.quitadas++
	}
}

// pintarEntero es la censura de un operador entero, para cuando sus letras no
// se pueden medir una a una: se quita si lo que ocupa toca una zona.
//
// Sin fuente medible no se sabe dónde acaba la cadena. Se le da de margen la
// diagonal de la página —ninguna línea visible avanza más—, hacia abajo si la
// fuente es vertical y hacia arriba y abajo si es de tipo 3 sin caja, y NO se
// adelanta la matriz: así todo lo que venga detrás en la misma línea sigue
// midiéndose desde este punto y tampoco se escapa. Con fuente medible solo se
// llega aquí con cuerpo o escala horizontal cero, que no se pueden compensar
// con un ajuste de TJ.
func (c *censor) pintarEntero(elems pdfArray, prefijo string) (string, bool, error) {
	f, exacto := c.fuente, c.medible
	tam := math.Abs(c.tfs)
	m := c.tm.por(c.ctm)
	lejos := 0.0
	if escala := math.Hypot(m[0], m[1]); escala > 1e-9 {
		lejos = c.diagonal / escala
	}
	x1, y1, x2, y2 := 0.0, c.ts-bajaElTexto*tam, lejos, c.ts+subeElTexto*tam
	switch {
	case exacto:
		avance := 0.0
		for _, el := range elems {
			switch v := el.(type) {
			case int64, float64:
				avance -= comoReal(v) / 1000 * c.tfs * c.th
			case pdfString:
				for _, g := range f.decodificar(v) {
					a, _ := c.medirLetra(g)
					avance += a
				}
			}
		}
		x1, x2 = math.Min(0, avance), math.Max(0, avance)
		if f.vertical {
			c.tm = matrizPDF{1, 0, 0, 1, 0, avance}.por(c.tm)
			x1, y1, x2, y2 = -tam, math.Min(0, avance)-tam, tam, math.Max(0, avance)+tam
		} else {
			c.tm = matrizPDF{1, 0, 0, 1, avance, 0}.por(c.tm)
		}
	case f != nil && f.vertical:
		x1, y1, x2, y2 = -tam, -lejos, tam, tam
	case f != nil && f.type3 != nil:
		y1, y2 = -lejos, lejos
	}
	toca := cajaDeRectangulo(m, x1, y1, x2, y2).tocaAlguna(c.zonas)
	if c.tr >= 4 && c.tr <= 7 {
		c.contarEnRecorte(!toca)
	}
	if !toca {
		return "", false, nil
	}
	return prefijo, true, nil
}

// ajusteTJ escribe un desplazamiento de TJ en números de valor absoluto menor
// que 32767, el tope de un real en PDF/A-1 (anexo C de ISO 32000-1): los
// números seguidos de un TJ se suman. Una línea larga censurada de una vez
// dejaba un -39990 y el PDF/A-1 dejaba de cumplir lo que declaraba (cinco BOE
// del corpus).
func ajusteTJ(v float64) string {
	const tope = 32000.0
	var b strings.Builder
	// ponytail: 64 trozos cubren dos millones de milésimas de em; más allá el
	// resto va en un número, que es lo que se hacía antes.
	for n := 0; n < 64 && math.Abs(v) > tope; n++ {
		b.WriteString(ftoa(math.Copysign(tope, v)) + " ")
		v -= math.Copysign(tope, v)
	}
	b.WriteString(ftoa(v))
	return b.String()
}

// finDeImagenIncrustada localiza el final de un «BI … ID <bytes> EI» y devuelve
// la posición justo detrás.
//
// Si no se encuentra hay que fallar y no seguir adivinando: los datos crudos de
// una imagen contienen cualquier secuencia de bytes, así que un análisis
// desalineado se traga el resto del flujo sin quejarse y con él el texto que
// había que censurar.
func finDeImagenIncrustada(buf []byte, desde int) (int, error) {
	i := desde
	for {
		if i+1 >= len(buf) {
			return 0, fmt.Errorf("%w: hay una imagen incrustada sin datos (falta ID)",
				ErrRedaccionNoGarantizada)
		}
		// El operador ID va aislado y le sigue UN solo byte blanco (§8.9.7).
		if buf[i] == 'I' && buf[i+1] == 'D' && (i == 0 || esEspacioPDF(buf[i-1])) &&
			(i+2 >= len(buf) || esEspacioPDF(buf[i+2])) {
			i += 3
			break
		}
		i++
	}
	for ; i+1 < len(buf); i++ {
		if buf[i] != 'E' || buf[i+1] != 'I' || !esEspacioPDF(buf[i-1]) {
			continue
		}
		fin := i + 2
		if fin >= len(buf) || esEspacioPDF(buf[fin]) || esDelimitadorPDF(buf[fin]) {
			return fin, nil
		}
	}
	return 0, fmt.Errorf("%w: hay una imagen incrustada sin cerrar (falta EI)",
		ErrRedaccionNoGarantizada)
}
