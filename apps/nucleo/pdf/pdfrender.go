// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Render de una página de PDF a SVG. Es la ola P1 de Sytue PDF —el visor— y la
// pieza sobre la que se apoyan todas las demás: anotar, rellenar y firmar
// necesitan un lienzo donde el usuario vea dónde está pinchando.
//
// POR QUÉ SVG Y NO UNA IMAGEN. Rasterizar un PDF es escribir un motor de
// gráficos entero: curvas, tramas, antialiasing, composición y, sobre todo,
// interpretar cada formato de fuente incrustada para dibujar sus contornos. Eso
// ya lo hace, y muy bien, el motor del navegador. Traducir los operadores del
// flujo de contenido a SVG es casi una correspondencia uno a uno —`m/l/c/re` son
// un `<path>`, `cm` es un `transform`, `Do` sobre una imagen es un `<image>`— y
// deja tres cosas gratis que una imagen no da:
//
//   - el texto es TEXTO: se selecciona, se copia y lo lee un lector de pantalla;
//   - el zoom no pierde calidad y no obliga a volver a pedir la página;
//   - una sola implementación vale para las seis plataformas, porque el
//     escritorio (Wails) y el móvil (Capacitor) son webviews.
//
// Y encaja con el invariante de la casa: cero dependencias nuevas, nada de
// PDF.js (AGPL) ni binarios externos.
//
// LO QUE ESTE RENDER NO HACE, dicho aquí para que no se descubra tarde: los
// espacios de color Lab e ICC exactos (se usa el alternativo por número de
// componentes) y los modos de fusión que SVG no tiene. Cada uno degrada a algo
// visible y razonable, nunca a una página en blanco sin aviso.
//
// Y lo que SÍ hace aunque parezca que no: las fuentes de tipo 3, cuyos glifos son
// flujos de contenido que se ejecutan con este mismo intérprete (`pdftype3.go`);
// los patrones de mosaico, que se emiten como `<pattern>` renderizando la celda; y
// los sombreados de MALLA (tipos 4-7), que SVG no sabe expresar y se traducen a
// triángulos subdivididos (`pdfmesh.go`).
package pdf

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// maxSVGBytes acota el SVG resultante. Un PDF puede describir un millón de
// caminos en pocos kilobytes comprimidos; sin tope, una sola página maliciosa
// llena la memoria del servidor y la del navegador que la reciba.
const maxSVGBytes = 24 << 20

// maxProfundidadXObject corta la recursión de patrones de mosaico y glifos
// Type 3, que pueden incluirse entre sí aunque la especificación lo prohíba.
const maxProfundidadXObject = 12

// maxProfundidadFormulario es hasta dónde se siguen formularios metidos unos en
// otros: 100, lo mismo que Poppler (medido con su binario: 100 niveles se
// pintan, 101 no). Con 12, los 33 de `6-1-12-t08-pass-c.pdf` de veraPDF, una
// prueba de los límites de PDF/A que sí se tiene que ver, salían en blanco. Un
// formulario que se incluye a sí mismo se corta antes, en `formulario`.
const maxProfundidadFormulario = 100

// maxFormulariosPorPagina acota cuántos formularios se pintan en una página.
// Sin él, cien niveles en los que cada uno pinta dos veces el siguiente son
// 2¹⁰⁰ formularios: el tope de profundidad no frena un abanico.
const maxFormulariosPorPagina = 1 << 17

// OpcionesRender ajusta la salida del render.
type OpcionesRender struct {
	// Escala multiplica el tamaño declarado del `<svg>`; el `viewBox` no cambia,
	// así que el documento se sigue midiendo en puntos y solo cambia a cuántos
	// píxeles se pinta. 1 = 72 ppp.
	Escala float64
	// SinTexto omite el texto. Lo usa la comparación de documentos, que pinta el
	// texto por su cuenta con los colores de la diferencia.
	SinTexto bool
	// SinAnotaciones omite las apariencias de /Annots. El editor las pinta él
	// mismo en una capa aparte para poder moverlas.
	SinAnotaciones bool
	// Ver deja solo las que salen en el papel.
	Ver QueSeImprime
	// Pintada da el SVG como una sola imagen, sin texto encima: para «Imprimir como imagen».
	Pintada bool
	// LineasFinas pinta los trazos de la página a un píxel, midan lo que midan: en un plano
	// apretado, las gruesas tapan lo de al lado. Ni las letras ni las anotaciones.
	LineasFinas bool
	// Sobreimpresion simula la sobreimpresión CMYK y de tintas directas (SepararTintasPDF).
	Sobreimpresion bool
	// SinPapel deja transparente lo que la página no pinta (RenderizarPaginaRGBA), en vez del blanco
	// del papel: para quien quiere la silueta de lo pintado.
	SinPapel bool

	// trozo, si no está vacío, son los píxeles de la página que se quieren (RenderizarPaginaRGBA):
	// los que saldrían pintándola entera —en un borde puede cambiar el redondeo—, sin pagar el resto.
	trozo image.Rectangle

	// fuentes, si no es nil, son las ya preparadas, para quien pinta varias veces el documento.
	fuentes map[string]*fuentePDF
	// tintas, si no es nil, pinta esa tanda de planchas (SepararTintasPDF), y mascaras es lo que
	// las tandas comparten.
	tintas   *pasadaDeTintas
	mascaras map[claveMascara]mascaraGuardada
}

func (o OpcionesRender) escala() float64 {
	if o.Escala <= 0 {
		return 1
	}
	if o.Escala > 16 {
		return 16 // más allá no se distingue y el `width` se vuelve absurdo
	}
	return o.Escala
}

// escalaQueCabe baja la escala lo justo para que la página quepa en el tope de
// píxeles, en vez de negarse a pintarla: un plano de 5 m de lado (los hay, y
// PDF admite hasta 14 400 pt por /UserUnit) se ve igual que en Foxit o pdf.js, a
// menos resolución. El tope de memoria sigue siendo el mismo.
func escalaQueCabe(ancho, alto, escala float64) float64 {
	if ancho <= 0 || alto <= 0 {
		return escala
	}
	if tope := math.Sqrt(float64(maxPixelesRaster) / (ancho * alto)); escala > tope {
		// Un poco por debajo: el redondeo hacia arriba de cada lado no puede
		// devolverla al otro lado del tope.
		return tope * 0.999
	}
	return escala
}

// contenidoParaPintar es el contenido de la página para DIBUJARLA o sacar su
// texto: un flujo que no se puede decodificar (dañado, con un filtro que no
// existe) se salta y se pinta el resto, que es lo que hacen Foxit y pdf.js, y
// PDFium también con el texto. En bomb_giant.pdf de pdf.js, tras el flujo del
// texto vienen tres en /JBIG2Decode, y la página daba un error en vez de
// «GIANT JBIG2 BOMB». Solo para leer: censurar o editar sobre un contenido a
// medias sí sería peligroso, y siguen con contenidoDePagina, que falla. Una
// bomba de descompresión sigue fallando.
func (d *PDFDoc) contenidoParaPintar(p PDFPagina) ([]byte, error) {
	flujos := d.flujosDeContenido(p)
	partes := make([][]byte, 0, len(flujos))
	for _, st := range flujos {
		b, err := d.datosParaPintar(st)
		switch {
		case errors.Is(err, errFlujoDemasiadoGrande):
			return nil, err
		case err != nil:
			// Un trozo ilegible podría cortar un q/Q o un BT/ET a medias, pero el
			// intérprete ya tolera un contenido desequilibrado.
			continue
		}
		partes = append(partes, b)
	}
	if _, ok := d.resolver(p.dict["Contents"]).(pdfArray); ok {
		// Con un array, PDFium pone el separador DETRÁS de cada flujo, también
		// del último. Solo se nota tras una imagen en línea JPEG, que le hace
		// perder los dos últimos bytes (bytesPerdidosTrasDCT): con el separador
		// final, el último operador conserva uno de ellos.
		var b bytes.Buffer
		for _, parte := range partes {
			b.Write(parte)
			b.WriteByte('\n')
		}
		return b.Bytes(), nil
	}
	return bytes.Join(partes, []byte("\n")), nil
}

// flujosDeContenido son los que forman lo que pinta una página.
func (d *PDFDoc) flujosDeContenido(p PDFPagina) (flujos []*pdfStream) {
	switch v := d.resolver(p.dict["Contents"]).(type) {
	case *pdfStream:
		return []*pdfStream{v}
	case pdfArray:
		for _, e := range v {
			if st, ok := d.resolver(e).(*pdfStream); ok {
				flujos = append(flujos, st)
			}
		}
	}
	return flujos
}

// datosParaPintar es datosDeFlujo para un flujo de contenido que se va a
// pintar (la página, un formulario, un glifo de tipo 3, un patrón). Si sus
// filtros no lo decodifican pero los bytes ya son operadores en claro —un
// /FlateDecode sobre un contenido sin comprimir, que dejan las herramientas
// que descomprimen un PDF sin quitar el filtro—, se pinta con ellos, como
// PDFium y Foxit: la página salía en blanco. Lo comprimido no pasa por texto:
// casi dos tercios de sus bytes no son imprimibles.
func (d *PDFDoc) datosParaPintar(st *pdfStream) ([]byte, error) {
	datos, err := d.datosDeFlujo(st)
	if err == nil || errors.Is(err, errFlujoDemasiadoGrande) {
		return datos, err
	}
	crudo := st.Raw
	if d.cripto != nil && !st.sinCifrar {
		var errCifrado error
		if crudo, errCifrado = d.cripto.descifrarFlujo(d, st); errCifrado != nil {
			return nil, err
		}
	}
	if !pareceContenidoEnClaro(crudo) {
		return nil, err
	}
	return crudo, nil
}

// pareceContenidoEnClaro dice si al menos nueve de cada diez de los primeros
// 4 KB son caracteres imprimibles o espacios.
func pareceContenidoEnClaro(b []byte) bool {
	b = b[:min(len(b), 4096)]
	imprimibles := 0
	for _, c := range b {
		if c == '\t' || c == '\n' || c == '\r' || c == '\f' || c >= 0x20 && c < 0x7F {
			imprimibles++
		}
	}
	return len(b) > 0 && imprimibles*10 >= len(b)*9
}

// --- Matrices ----------------------------------------------------------------

// matriz es la matriz de transformación de PDF [a b c d e f], que representa
//
//	| a b 0 |
//	| c d 0 |
//	| e f 1 |
//
// y coincide EXACTAMENTE con `matrix(a b c d e f)` de SVG: los dos mapean
// (x,y) → (a·x + c·y + e, b·x + d·y + f). Esa coincidencia es la que hace que
// este render sea una traducción y no una conversión.
type matriz [6]float64

var identidad = matriz{1, 0, 0, 1, 0, 0}

// por compone: primero m, después n. Es el orden de PDF, donde `cm` premultiplica.
func (m matriz) por(n matriz) matriz {
	return matriz{
		m[0]*n[0] + m[1]*n[2],
		m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2],
		m[2]*n[1] + m[3]*n[3],
		m[4]*n[0] + m[5]*n[2] + n[4],
		m[4]*n[1] + m[5]*n[3] + n[5],
	}
}

func (m matriz) svg() string {
	// Los cuatro primeros escalan todo lo que va dentro: con tres decimales, una página
	// que dibuja a 0,0123 se iba un 2 % de sitio.
	return "matrix(" + numDecimales(m[0], 7) + " " + numDecimales(m[1], 7) + " " + numDecimales(m[2], 7) + " " +
		numDecimales(m[3], 7) + " " + num(m[4]) + " " + num(m[5]) + ")"
}

// esIdentidad evita ensuciar la salida con transformaciones que no hacen nada,
// que en un PDF corriente son la mayoría.
func (m matriz) esIdentidad() bool { return m == identidad }

// num formatea un número para SVG: sin notación exponencial, sin ceros de más y
// con tres decimales, que a 72 ppp es una milésima de punto —muy por debajo de
// lo que cualquier pantalla distingue— y recorta el SVG a la mitad.
func num(v float64) string { return numDecimales(v, 3) }

func numDecimales(v float64, decimales int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	s := strconv.FormatFloat(v, 'f', decimales, 64)
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	// «-0» es válido en SVG pero ensucia la salida y hace que dos matrices
	// idénticas se escriban distinto, que es un incordio al comparar y al cachear.
	if s == "" || s == "-" || s == "-0" {
		return "0"
	}
	return s
}

// --- Estado gráfico ----------------------------------------------------------

// estadoG es el estado gráfico de PDF (§8.4) recortado a lo que SVG sabe
// expresar. Lo que no cabe (retícula de semitonos, corrección gamma, perfiles
// ICC) no se guarda: no se puede pintar y guardarlo solo confunde.
type estadoG struct {
	ctm matriz

	// recorte solo lo usa la salida PNG (`pdfraster.go`). Vive en el estado
	// gráfico —y no en el lienzo— porque el recorte de PDF se deshace con `Q`:
	// copiarlo con la pila es lo que hace que el anidamiento salga gratis.
	recorte *recorteRaster

	csRelleno, csTrazo   *espacioColor
	relleno, trazo       string // ya en forma CSS: «#rrggbb» o «none»
	patRelleno, patTrazo *patronPDF
	alfaRelleno          float64
	alfaTrazo            float64

	// Si lo que se rellena o se traza deja ver las planchas que no toca (/op, /OP y /OPM).
	// Solo cuenta al separar tintas.
	sobreRelleno, sobreTrazo bool
	modoOPM                  int64

	grosor    float64
	tapa      int
	union     int
	limite    float64
	guiones   string
	faseGuion float64
	mezcla    string
	// mascara es la máscara suave vigente (/SMask del estado gráfico), ya
	// calculada en píxeles de la página; solo en PNG (`pdfraster_mascara.go`).
	mascara *image.Alpha
	// enmascarado dice que hay una, se haya calculado o no.
	enmascarado bool
	// transferencia es /TR o /TR2 ya en tablas; nil es la identidad. Solo en
	// PNG (`pdfraster_transferencia.go`).
	transferencia *tablaTransferencia

	fuente       *fuentePDF
	tamano       float64
	espCar       float64
	espPal       float64
	escalaH      float64
	interlineado float64
	subida       float64
	modoRender   int
}

func estadoInicial(ctm matriz) estadoG {
	return estadoG{
		ctm:         ctm,
		relleno:     "#000000",
		trazo:       "#000000",
		alfaRelleno: 1,
		alfaTrazo:   1,
		grosor:      1,
		limite:      10,
		escalaH:     1,
		tamano:      0,
	}
}

// --- Lienzo ------------------------------------------------------------------

// lienzo acumula el SVG mientras se recorre el flujo de contenido.
type lienzo struct {
	d    *PDFDoc
	opts OpcionesRender
	sb   strings.Builder
	defs strings.Builder

	seq         int
	prefijoIDs  string // documento+página: los recursos SVG inline tienen ámbito global
	fuentes     map[string]*fuentePDF
	letra       *letraDeSVG  // la de la página, si se pinta en SVG
	grupos      []grupoSVG   // los <g> abiertos
	mezclado    bool         // hay modos de fusión: la página va en su grupo
	mapa        *bool        // hay algo que SVG no pinta igual (pedirMapa)
	ocgApagados map[int]bool // objetos OCG en /OCProperties /D /OFF
	prof        int
	truncado    bool
	// enCurso son los formularios que se están pintando ahora, para no volver a
	// entrar en uno que se incluye a sí mismo; formularios cuenta los pintados
	// en la página, compartido con los lienzos de los patrones.
	enCurso     map[*pdfStream]bool
	formularios *int

	// r, si no es nil, es el mapa de bits de la salida `formato=png`. El SVG y el
	// PNG salen del MISMO recorrido del flujo de contenido: aquí no hay un segundo
	// intérprete, solo un destino más (ver `pdfraster.go`).
	r *rasterizador
	// mascaras guarda las máscaras suaves ya calculadas: un documento suele
	// poner la misma muchas veces (`pdfraster_mascara.go`).
	mascaras map[claveMascara]mascaraGuardada
	// tintas es la tanda de planchas que se pinta, o nil (`pdftintas.go`).
	tintas *pasadaDeTintas
	// transferencias guarda las tablas de /TR ya construidas, por objeto.
	transferencias map[string]*tablaTransferencia
	// degradados guarda los sombreados de `sh` ya preparados, por objeto
	// (`degradadoDeRecurso`).
	degradados map[pdfRef]*degradadoRaster
	// soloRaster ahorra el SVG cuando nadie lo va a leer: la cadena, la base64 de
	// las tipografías y la de las imágenes no se usan en PNG, y construirlas
	// sería trabajo tirado.
	soloRaster bool

	// imagenesHechas guarda las imágenes ya decodificadas de la página, por
	// objeto, y pixelesGuardados cuánto ocupan (`imagenDecodificada`).
	imagenesHechas   map[pdfRef]imagenGuardada
	pixelesGuardados int

	// recursosPagina son los del primer contenido que se ejecuta, el de la
	// página: de ahí saca un formulario las categorías que no declara y una
	// apariencia de anotación sus recursos si no trae /Resources
	// (`recursosConHerencia`). Los lienzos de patrones y máscaras los copian.
	recursosPagina pdfDict
	// paginaVista: ya se han fijado, aunque fueran nil (una página sin
	// /Resources). Así no los fija luego otro contenido de nivel 0.
	paginaVista bool
	// herencias guarda los recursos de un formulario ya completados con los de
	// la página, por formulario.
	herencias map[*pdfStream]pdfDict

	// incrustadas, si no es nil, es que se está aplanando: lo que el lector
	// dibuja por su cuenta con letras que WinAnsi no tiene se escribe con la
	// Liberation incrustada, y aquí queda la letra de cada apariencia para que
	// quien aplana escriba su subconjunto (letraParaRedibujar).
	incrustadas map[*pdfStream]*letraAnot
	// incrustadasVarias es como incrustadas para un comentario con varios formatos
	// (/RC) que usa más de una variante de letra en la misma apariencia.
	incrustadasVarias map[*pdfStream]map[string]*letraAnot
	// aplanarSinIncrustar es aplanar cuando no se ha podido escribir el
	// subconjunto: todo va con la Helvetica sin incrustar, como antes de la
	// Liberation, y nada con un nombre que el documento no declara.
	aplanarSinIncrustar bool
	// sinLetra es que al aplanar ha salido un texto que ni la Liberation sabe escribir.
	sinLetra bool

	// ultimaImagen es el mapa de bits que acaba de construir el camino de
	// muestras, para que el rasterizador no tenga que codificar y volver a
	// decodificar el PNG que el SVG necesita y él no.
	ultimaImagen image.Image
	// ultimaConMascara dice si la última imagen decodificada trae su propia
	// máscara suave (p. ej. un JPEG 2000 con /SMaskInData), que sustituye a la
	// del estado gráfico (§11.6.5.3).
	ultimaConMascara bool
	// ultimaOmitida dice que la última imagen no se debe pintar (sin recuadro
	// gris), p. ej. un JPEG cuyo tamaño no cuadra con el PDF.
	ultimaOmitida bool

	// recolectando cambia lo que hace `Do` sobre una imagen: en vez de dibujarla,
	// la apunta con su colocación. Lo usa el OCR, que necesita saber DÓNDE está
	// la imagen escaneada para traducir lo que reconozca a coordenadas del PDF.
	recolectando bool
	// conImagenes, al recolectar, descodifica cada imagen para mandarla al
	// OCR. Solo lo pide ImagenesColocadas: el texto, la detección de campos y
	// la edición no las miran, y descodificar la hoja escaneada de una página
	// costaba lo mismo que pintarla.
	conImagenes bool
	imagenes    []ImagenColocada
	// texto, si no es nil, recoge el texto que se muestra en vez de pintarlo. Es
	// como extrae el texto `TextoDePagina`: con este intérprete y no con otro.
	texto *recolectorTexto
	// letras, si no es nil, anota dónde cae cada una (BuscarZonasPDF).
	letras *[]letraColocada
	// usos, las letras que se escriben con cada fuente (pdfrehacerfuente.go).
	usos usosDeFuentes
	// formas, si no es nil (y texto tampoco), aprende de lo que se pinta qué glifo
	// lleva cada letra árabe en cada forma: es con lo que se escribe el árabe al
	// editar (pdfeditarabe.go).
	formas *aprendizArabe
	// rects son los rectángulos y las líneas horizontales del contenido, en
	// coordenadas de la página. De ahí salen los campos que se proponen sobre un
	// impreso: en papel, «donde se escribe» es una caja o una raya.
	rects []rectPagina
}

// rectPagina es una caja del contenido ya transformada por la CTM.
type rectPagina struct{ x0, y0, x1, y1 float64 }

func (l *lienzo) id(prefijo string) string {
	l.seq++
	return l.prefijoIDs + prefijo + strconv.Itoa(l.seq)
}

func (d *PDFDoc) prefijoRecursosSVG(pagina int) string {
	d.huellaSVGOnce.Do(func() {
		huella := sha256.Sum256(d.buf)
		d.huellaSVG = hex.EncodeToString(huella[:])
	})
	return "sypdf-" + d.huellaSVG[:16] + "-p" + strconv.Itoa(pagina+1) + "-"
}

// esc escapa lo que va a texto o atributo XML.
var esc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

func escaparXML(s string) string { return esc.Replace(s) }

// escribir corta cuando el SVG se pasa del tope. No devuelve error: una página
// gigante se sirve recortada con un aviso, que es mejor que no servir nada, y
// `truncado` lo cuenta hacia arriba para que la UI lo diga.
func (l *lienzo) escribir(s string) {
	if l.truncado || l.soloRaster {
		return
	}
	if l.sb.Len()+l.defs.Len()+len(s) > maxSVGBytes {
		l.truncado = true
		return
	}
	l.sb.WriteString(s)
}

// defsEscribir es lo mismo para el bloque `<defs>`, donde acaban las tipografías
// en base64 y los recortes. En PNG no se lee ninguno, y una página de texto trae
// cientos de `<clipPath>` y varios megas de tipografía.
func (l *lienzo) defsEscribir(s string) {
	if l.soloRaster {
		return
	}
	l.defs.WriteString(s)
}

// --- Punto de entrada --------------------------------------------------------

// RenderizarPaginaSVG dibuja la página i (0-based) como un documento SVG
// completo, listo para incrustar en un `<img>`, un `srcdoc` o el DOM.
func (d *PDFDoc) RenderizarPaginaSVG(i int, opts OpcionesRender) (string, error) {
	var out strings.Builder
	if opts.Pintada {
		p, err := d.Pagina(i)
		if err != nil {
			return "", err
		}
		imagen, err := d.paginaPintada(i, p, opts)
		if err != nil {
			return "", err
		}
		abrirSVG(&out, p, opts.escala())
		return out.String() + imagen + "</svg>", nil
	}
	l, p, err := d.recorrerPagina(i, opts, nil)
	if err != nil {
		return "", err
	}

	abrirSVG(&out, p, opts.escala())
	dibujo := l.sb.String()
	if l.mezclado {
		// Se funde con lo pintado, no con el papel, como en el PNG.
		dibujo = `<g style="isolation:isolate">` + dibujo + "</g>"
	}
	pintada := false
	if *l.quiereMapa() || l.truncado || len(dibujo) > maxSVGEnElDOM {
		if mapa, err := d.paginaPintada(i, p, opts); err == nil {
			dibujo, pintada = mapa, true
			l.defs.Reset()
		}
	}
	out.WriteString("<defs>" + l.letra.reglas(pintada) + l.defs.String() + "</defs>\n" + dibujo + d.capaDeSeleccion(p, l) + "</svg>")
	return out.String(), nil
}

func abrirSVG(out *strings.Builder, p PDFPagina, escala float64) {
	fmt.Fprintf(out,
		`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" `+
			`width="%s" height="%s" viewBox="0 0 %s %s" stroke-miterlimit="10" `+
			// El fondo blanco es del PAPEL, no del visor: un PDF no declara fondo
			// y sin esto una página se vería transparente sobre el tema oscuro.
			// white-space:pre conserva secuencias de espacios dentro de HTML5 inline.
			`style="background:#fff;white-space:pre">`+"\n",
		num(p.Ancho*escala), num(p.Alto*escala), num(p.Ancho), num(p.Alto))
}

// recorrerPagina ejecuta el contenido de la página y sus anotaciones. Es el
// recorrido ÚNICO: el SVG y el PNG salen de aquí, y por eso no hay dos
// intérpretes que puedan divergir. `r` distinto de nil pinta también el mapa de
// bits.
func (d *PDFDoc) recorrerPagina(i int, opts OpcionesRender, r *rasterizador) (*lienzo, PDFPagina, error) {
	p, err := d.Pagina(i)
	if err != nil {
		return nil, PDFPagina{}, err
	}
	contenido, err := d.contenidoParaPintar(p)
	if err != nil {
		return nil, PDFPagina{}, err
	}

	l := &lienzo{
		d: d, opts: opts, fuentes: map[string]*fuentePDF{},
		ocgApagados: d.ocgApagados(), r: r, soloRaster: r != nil,
	}
	if opts.tintas != nil {
		l.tintas, l.mascaras, r.tintas = opts.tintas, opts.mascaras, opts.tintas
	}
	if opts.fuentes != nil {
		l.fuentes = opts.fuentes
	}
	if !l.soloRaster {
		// clipPath, patrones y gradientes se resuelven por ID en TODO el DOM,
		// también si cada página llega como un SVG independiente. El índice
		// local rec1/grad1 no puede referenciar un recurso de otra página.
		l.prefijoIDs = d.prefijoRecursosSVG(i)
		l.letra = nuevaLetraDeSVG(l.prefijoIDs)
	}
	base := matrizBase(p)
	if r != nil {
		base = r.estirarAlMapa(base)
	}
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)

	l.ejecutar(contenido, recursos, l.estadoNuevo(base))
	l.opts.LineasFinas = false
	if !opts.SinAnotaciones {
		l.anotacionesDePagina(p, base)
	}
	return l, p, nil
}

// RenderizarPaginaPNG dibuja la página i (0-based) como PNG.
//
// Es la SEGUNDA salida del mismo motor, para el cliente que no tiene detrás un
// motor de SVG con texto —hoy el escritorio Fyne, cuyo `oksvg` no implementa
// `<text>`—. La primera, el SVG, no cambia ni una coma: ver la cabecera de
// `pdfraster.go` y el ADR-0033.
func (d *PDFDoc) RenderizarPaginaPNG(i int, opts OpcionesRender) ([]byte, error) {
	img, err := d.RenderizarPaginaRGBA(i, opts)
	if err != nil {
		return nil, err
	}
	// Compresión RÁPIDA y no la de `bytesPNG`: con la de siempre, codificar era
	// entre el 40 y el 85 % de la CPU de una página. Medido en el frontal (ARM64,
	// A4 a ×2), `BestSpeed` la baja de ~100 a ~70 ms en un contrato y de ~140 a ~95 en
	// una portada, a cambio de hasta un 3 % más de bytes. Las imágenes que van
	// DENTRO del SVG siguen con la de siempre.
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, img); err != nil {
		return nil, errors.New("no se pudo codificar el PNG de la página")
	}
	return buf.Bytes(), nil
}

// RenderizarPaginaRGBA dibuja la página i (0-based) y entrega el mapa de bits SIN
// codificar. Es lo que necesita quien va a leer los píxeles —la comparación visual—:
// pasar por un PNG para volver a decodificarlo sería codificar y decodificar a cambio
// de nada. Mismo motor, mismos topes (`maxPixelesRaster`), y la imagen es de quien llama.
func (d *PDFDoc) RenderizarPaginaRGBA(i int, opts OpcionesRender) (*image.RGBA, error) {
	if opts.Sobreimpresion && opts.tintas == nil {
		ver := opts.Ver
		if opts.SinAnotaciones && ver == "" {
			ver = SoloPagina
		}
		sep, err := SepararTintasPDF(d, i, OpcionesDeTintas{Escala: opts.escala(), Ver: ver})
		if err != nil {
			return nil, err
		}
		return sep.Componer(VistaDeTintas{}), nil
	}
	p, err := d.Pagina(i)
	if err != nil {
		return nil, err
	}
	return d.pintarPagina(i, p, escalaQueCabe(p.Ancho, p.Alto, opts.escala()), opts)
}

// pintarPagina la pinta a esa escala; lo que tiene que caber en memoria es el trozo que se pida.
func (d *PDFDoc) pintarPagina(i int, p PDFPagina, escala float64, opts OpcionesRender) (*image.RGBA, error) {
	r, err := rasterizadorDeTrozo(p.Ancho, p.Alto, escala, opts.trozo)
	if err != nil {
		return nil, err
	}
	if _, _, err := d.recorrerPagina(i, opts, r); err != nil {
		return nil, err
	}
	if r.sinSitio {
		return d.pintarEnDos(i, p, escala, opts, r.dst.Rect)
	}
	if !opts.SinPapel {
		r.sobrePapel()
	}
	return r.dst, nil
}

// pintarEnDos pinta esa zona por mitades, que necesitan la mitad de sitio para sus capas.
func (d *PDFDoc) pintarEnDos(i int, p PDFPagina, escala float64, opts OpcionesRender, zona image.Rectangle) (*image.RGBA, error) {
	out := image.NewRGBA(zona)
	arriba, abajo := zona, zona
	arriba.Max.Y = (zona.Min.Y + zona.Max.Y) / 2
	abajo.Min.Y = arriba.Max.Y
	for _, opts.trozo = range []image.Rectangle{arriba, abajo} {
		mitad, err := d.pintarPagina(i, p, escala, opts)
		if err != nil {
			return nil, err
		}
		copy(out.Pix[out.PixOffset(zona.Min.X, opts.trozo.Min.Y):], mitad.Pix)
	}
	return out, nil
}

// matrizBase lleva del espacio de usuario del PDF (origen abajo-izquierda, Y
// hacia arriba, desplazado por la esquina de la caja) al del SVG (origen
// arriba-izquierda, Y hacia abajo), aplicando de paso /Rotate.
//
// Sin la rotación aquí, una página escaneada en horizontal se vería tumbada: el
// visor de un PDF respeta /Rotate y el usuario no sabe que existe.
func matrizBase(p PDFPagina) matriz {
	x0, y0, x1, y1 := p.Caja[0], p.Caja[1], p.Caja[2], p.Caja[3]
	switch p.Rotacion {
	case 90:
		return matriz{0, 1, 1, 0, -y0, -x0}
	case 180:
		return matriz{-1, 0, 0, 1, x1, -y0}
	case 270:
		return matriz{0, -1, -1, 0, y1, x1}
	default:
		return matriz{1, 0, 0, -1, -x0, y1}
	}
}

// --- Intérprete --------------------------------------------------------------

// ejecutar recorre un flujo de contenido. La notación de PDF es postfija: se
// apilan operandos hasta dar con la palabra del operador, que los consume.
// nuevaEjecucion prepara la lectura de un flujo de contenido con ese estado
// gráfico de partida. La matriz de texto empieza en la identidad, como tras
// BT: un texto que el flujo muestra sin BT lo pintan y lo extraen PDFium y
// pdf.js (`issue18768_narrow_space_font.pdf`), y con la matriz a cero ni se
// veía, ni salía en el texto, ni se podía editar.
func (l *lienzo) nuevaEjecucion(recursos pdfDict, inicial estadoG) *ejecucion {
	e := &ejecucion{l: l, recursos: recursos, estado: inicial, abiertosN: []int{0}, tm: identidad, tlm: identidad}
	e.pila = append(e.pila, inicial)
	return e
}

func (l *lienzo) ejecutar(contenido []byte, recursos pdfDict, inicial estadoG) {
	l.ejecutarModo(contenido, recursos, inicial, false)
}

func (l *lienzo) ejecutarModo(contenido []byte, recursos pdfDict, inicial estadoG, ignorarColor bool) {
	if l.prof > maxProfundidadFormulario || l.truncado {
		return
	}
	if l.prof == 0 && !l.paginaVista {
		l.recursosPagina, l.paginaVista = recursos, true
	}
	e := l.nuevaEjecucion(recursos, inicial)
	e.ignorarColor = ignorarColor

	lx := &pdfLexer{buf: contenido}
	var operandos []pdfObj
	for !l.truncado {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			break
		}
		if empiezaOperando(lx.buf[lx.pos]) {
			antes := lx.pos
			o, err := l.d.parsearObjeto(lx)
			if err != nil || lx.pos == antes {
				lx.pos = antes + 1
				continue
			}
			operandos = append(operandos, o)
			if len(operandos) > 512 {
				operandos = operandos[len(operandos)-512:]
			}
			continue
		}
		op := lx.operador()
		if op == "" {
			lx.pos++
			continue
		}
		if op == "BI" {
			// Imagen en línea: sus datos crudos no son tokens y hay que saltarlos
			// con el lexer en la mano, no dejando que los parsee.
			e.imagenEnLinea(lx)
			operandos = operandos[:0]
			continue
		}
		e.aplicar(op, operandos)
		operandos = operandos[:0]
	}
	e.cerrarTodo()
}

// Una propiedad ActualText puede apuntar al mismo objeto desde muchos grupos.
// Acotarla ANTES de decodificar evita multiplicar una cadena enorme por la pila.
const maxTextoMarcadoBytes = 64 << 10

type marcaTexto struct {
	actual                    string
	presente, emitida, oculta bool
	// n numera desde 1 las marcas con /ActualText de un flujo, en el orden en que
	// se abren: la edición junta en un fragmento lo que pinta cada una
	// (pdfeditmarcas.go).
	n int
}

// ejecucion es el intérprete de UN flujo de contenido: su pila de estados, el
// camino en construcción y los grupos SVG que ha dejado abiertos.
type ejecucion struct {
	l              *lienzo
	recursos       pdfDict
	estado         estadoG
	pila           []estadoG
	marcas         []marcaTexto
	marcasOmitidas int
	marcasConTexto int
	ocgOculto      int
	// recortadoPorDCT: ya se han quitado los bytes del final que PDFium deja
	// de ver tras una imagen en línea JPEG (bytesPerdidosTrasDCT).
	recortadoPorDCT bool

	// abiertosN[i] cuenta los <g> abiertos en el nivel i de la pila `q`. El
	// recorte de PDF es parte del estado gráfico y se deshace con `Q`, mientras
	// que en SVG es un elemento que envuelve: llevar la cuenta es la traducción.
	abiertosN []int

	camino strings.Builder
	// cam es el MISMO camino que `camino`, en forma de operadores y no de cadena.
	// Solo se llena cuando hay rasterizador: volver a parsear el `d` que acabamos
	// de escribir sería trabajo tirado (y un segundo sitio donde equivocarse).
	cam       []segCam
	hayCamino bool
	// decimales son los que llevan las coordenadas de un camino con esa matriz (num).
	decimales      int
	topeCoordenada float64
	ctmDeDecimales matriz
	curX           float64
	curY           float64
	iniX           float64
	iniY           float64
	recortePe      int // 0 ninguno, 1 nonzero (W), 2 evenodd (W*)

	// Estado de texto entre BT y ET.
	tm, tlm      matriz
	enTJ         bool // pintando las cadenas de un TJ: el aprendiz del árabe ya lo vio entero
	enTexto      bool
	textoAbi     bool
	ignorarColor bool // tras d1 en un CharProc de Type 3 (§9.6.5) o PaintType 2
	hayClipTexto bool
	clipTextoSVG strings.Builder
	clipTextoPts [][]punto
}

// tabla de la especificación (§8-9). Partirlo escondería esa correspondencia
// uno a uno, que es lo que hace este fichero legible frente al PDF abierto al lado.
//
//nolint:gocognit,gocyclo // El switch de operadores del flujo de contenido es la
func (e *ejecucion) aplicar(op string, ops []pdfObj) {
	n := func(i int) float64 {
		// Los operandos se leen desde el FINAL: un flujo mal formado puede dejar
		// operandos huérfanos delante, y el operador siempre consume los últimos.
		idx := len(ops) - i
		if idx < 0 || idx >= len(ops) {
			return 0
		}
		return comoReal(e.l.d.resolver(ops[idx]))
	}
	nombre := func(i int) pdfName {
		idx := len(ops) - i
		if idx < 0 || idx >= len(ops) {
			return ""
		}
		v, _ := e.l.d.resolver(ops[idx]).(pdfName)
		return v
	}

	switch op {
	// --- Estado gráfico ---
	case "q":
		e.pila = append(e.pila, e.estado)
		e.abiertosN = append(e.abiertosN, 0)
	case "Q":
		// `Q` restaura el estado que guardó SU `q`, que es el que está en la cima.
		// Se restauraba el de DEBAJO —el del `q` anterior—, y eso daba igual
		// mientras el `q` abría con el estado inicial, que es lo corriente. Con
		// una matriz puesta antes del `q` (Google Slides abre con `1 0 0 -1 0 405
		// cm`), todo lo que venía tras el primer `Q` se pintaba fuera de la hoja.
		if len(e.pila) > 1 {
			e.cerrarNivel()
			e.estado = e.pila[len(e.pila)-1]
			e.pila = e.pila[:len(e.pila)-1]
		}
	case "cm":
		if len(ops) >= 6 {
			m := matriz{n(6), n(5), n(4), n(3), n(2), n(1)}
			e.estado.ctm = m.por(e.estado.ctm)
		}
	case "w":
		e.estado.grosor = n(1)
	case "J":
		e.estado.tapa = int(n(1))
	case "j":
		e.estado.union = int(n(1))
	case "M":
		e.estado.limite = n(1)
	case "d":
		e.estado.guiones, e.estado.faseGuion = e.guionesCSS(ops)
	case "gs":
		e.aplicarExtGState(nombre(1))
	case "i", "ri":
		// Aplanado de curvas e intención de color: el navegador decide mejor.

	// --- Construcción de caminos ---
	case "m":
		e.mover(n(2), n(1))
	case "l":
		e.linea(n(2), n(1))
	case "c":
		e.curva(n(6), n(5), n(4), n(3), n(2), n(1))
	case "v":
		// Primer punto de control = punto actual.
		e.curva(e.curX, e.curY, n(4), n(3), n(2), n(1))
	case "y":
		// Segundo punto de control = punto final.
		e.curva(n(4), n(3), n(2), n(1), n(2), n(1))
	case "h":
		e.cerrarSubcamino()
	case "re":
		e.rectangulo(n(4), n(3), n(2), n(1))

	// --- Pintado de caminos ---
	case "S":
		e.pintar(false, true, false)
	case "s":
		e.cerrarSubcamino()
		e.pintar(false, true, false)
	case "f", "F":
		e.pintar(true, false, false)
	case "f*":
		e.pintar(true, false, true)
	case "B":
		e.pintar(true, true, false)
	case "B*":
		e.pintar(true, true, true)
	case "b":
		e.cerrarSubcamino()
		e.pintar(true, true, false)
	case "b*":
		e.cerrarSubcamino()
		e.pintar(true, true, true)
	case "n":
		e.pintar(false, false, false)
	case "W":
		e.recortePe = 1
	case "W*":
		e.recortePe = 2

	// --- Color ---
	case "CS":
		if ec, ok := e.l.espacioDeCS(nombre(1), e.recursos); ok && !e.ignorarColor {
			e.estado.trazo, e.estado.patTrazo = colorTrasCS(ec, e.estado.trazo, e.estado.patTrazo), nil
			e.estado.csTrazo = ec
		}
	case "cs":
		if ec, ok := e.l.espacioDeCS(nombre(1), e.recursos); ok && !e.ignorarColor {
			e.estado.relleno, e.estado.patRelleno = colorTrasCS(ec, e.estado.relleno, e.estado.patRelleno), nil
			e.estado.csRelleno = ec
		}
	case "SC", "SCN":
		if !e.ignorarColor {
			e.color(ops, true)
		}
	case "sc", "scn":
		if !e.ignorarColor {
			e.color(ops, false)
		}
	case "G":
		if !e.ignorarColor {
			e.colorDirecto(true, espacioGris, n(1))
		}
	case "g":
		if !e.ignorarColor {
			e.colorDirecto(false, espacioGris, n(1))
		}
	case "RG":
		if !e.ignorarColor && len(ops) == 3 {
			e.colorDirecto(true, espacioRGB, n(3), n(2), n(1))
		}
	case "rg":
		if !e.ignorarColor && len(ops) == 3 {
			e.colorDirecto(false, espacioRGB, n(3), n(2), n(1))
		}
	case "K":
		if !e.ignorarColor && len(ops) == 4 {
			e.colorDirecto(true, espacioCMYK, n(4), n(3), n(2), n(1))
		}
	case "k":
		if !e.ignorarColor && len(ops) == 4 {
			e.colorDirecto(false, espacioCMYK, n(4), n(3), n(2), n(1))
		}

	// --- Sombreado ---
	case "sh":
		e.sombrear(nombre(1))

	// --- Texto ---
	case "BT":
		e.enTexto = true
		e.tm, e.tlm = identidad, identidad
		e.reiniciarRecorteTexto()
	case "ET":
		e.cerrarTexto()
		e.enTexto = false
		e.aplicarRecorteTexto()
	case "Tc":
		e.estado.espCar = n(1)
	case "Tw":
		e.estado.espPal = n(1)
	case "Tz":
		e.estado.escalaH = n(1) / 100
	case "TL":
		e.estado.interlineado = n(1)
	case "Ts":
		e.estado.subida = n(1)
	case "Tr":
		e.estado.modoRender = int(n(1))
	case "Tf":
		// Como PDFium: el cuerpo es el último operando (0 si no es un número)
		// y la fuente, el penúltimo; sin él, o con un nombre que los recursos
		// no tienen, la de reserva. «11 Tf» pinta con la de reserva a cuerpo 11
		// (`appearances-a-more3.pdf` de qpdf), y «/F1 Tf», a cuerpo 0, nada.
		e.estado.tamano = n(1)
		e.estado.fuente = e.l.fuente(nombre(2), e.recursos)
	case "Td":
		e.tlm = matriz{1, 0, 0, 1, n(2), n(1)}.por(e.tlm)
		e.tm = e.tlm
	case "TD":
		e.estado.interlineado = -n(1)
		e.tlm = matriz{1, 0, 0, 1, n(2), n(1)}.por(e.tlm)
		e.tm = e.tlm
	case "Tm":
		if len(ops) >= 6 {
			e.tlm = matriz{n(6), n(5), n(4), n(3), n(2), n(1)}
			e.tm = e.tlm
		}
	case "T*":
		e.nuevaLinea()
	case "Tj":
		e.mostrar(ultimaCadena(ops))
	case "'":
		e.nuevaLinea()
		e.mostrar(ultimaCadena(ops))
	case `"`:
		e.estado.espPal = n(3)
		e.estado.espCar = n(2)
		e.nuevaLinea()
		e.mostrar(ultimaCadena(ops))
	case "TJ":
		if len(ops) > 0 {
			if arr, ok := e.l.d.resolver(ops[len(ops)-1]).(pdfArray); ok {
				e.mostrarArray(arr)
			}
		}

	// --- XObjects ---
	case "Do":
		e.hacer(nombre(1))

	// --- Contenido marcado y compatibilidad: sin efecto visual ---
	case "BMC", "BDC":
		e.abrirMarcaTexto(op, ops)
	case "EMC":
		if e.marcasOmitidas > 0 {
			e.marcasOmitidas--
		} else if len(e.marcas) > 0 {
			if e.marcas[len(e.marcas)-1].oculta {
				e.ocgOculto--
			}
			e.marcas = e.marcas[:len(e.marcas)-1]
		}
	case "d1":
		e.ignorarColor = true
		e.fijarColorMascaraType3()
	case "MP", "DP", "BX", "EX", "d0":
	}
}

func (e *ejecucion) fijarColorMascaraType3() {
	aplicar := func(st *estadoG) {
		if st.modoRender == 1 || st.modoRender == 5 {
			st.relleno = st.trazo
			st.alfaRelleno = st.alfaTrazo
			st.patRelleno = st.patTrazo
			return
		}
		st.trazo = st.relleno
		st.alfaTrazo = st.alfaRelleno
		st.patTrazo = st.patRelleno
	}
	aplicar(&e.estado)
	for i := range e.pila {
		aplicar(&e.pila[i])
	}
}

// abrirMarcaTexto recoge el texto lógico de las ligaduras, detecta capas
// opcionales apagadas (/OC) y acota la pila de contenido marcado.
func (e *ejecucion) abrirMarcaTexto(op string, ops []pdfObj) {
	if e.marcasOmitidas > 0 || len(e.marcas) >= 256 {
		e.marcasOmitidas++
		return
	}
	m := marcaTexto{}
	if op == "BDC" && len(ops) >= 2 {
		raw, dict := e.l.d.propiedadesDeMarca(e.recursos, ops)
		if e.l.ocOculto(raw) {
			m.oculta = true
			e.ocgOculto++
		}
		if dict != nil {
			if s := e.l.d.textoActual(dict); s != "" {
				e.marcasConTexto++
				m.actual, m.presente, m.n = s, true, e.marcasConTexto
			}
		}
	}
	e.marcas = append(e.marcas, m)
}

// textoActual es lo que dice el /ActualText de una marca. Uno vacío no quita el texto que se
// ve: se lee como si no estuviera, igual que PDFium.
func (d *PDFDoc) textoActual(props pdfDict) string {
	s, ok := d.resolver(props["ActualText"]).(pdfString)
	if !ok || len(s) > maxTextoMarcadoBytes {
		return ""
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, decodificarTextoPDF(s))
}

func (d *PDFDoc) ocgApagados() map[int]bool {
	apagados, def := d.ocgApagadosDeBase()
	if def == nil {
		return nil
	}
	d.aplicarEstadoAutomatico(def, apagados)
	return apagados
}

// ocgApagadosDeBase son los grupos que la configuración por defecto apaga con
// /BaseState, /ON y /OFF, sin aplicar todavía su /AS; y esa configuración, o nil.
func (d *PDFDoc) ocgApagadosDeBase() (map[int]bool, pdfDict) {
	ocp := d.capas()
	def, _ := d.resolver(ocp["D"]).(pdfDict)
	if def == nil {
		return nil, nil
	}
	apagados := map[int]bool{}
	if base, _ := d.resolver(def["BaseState"]).(pdfName); base == "OFF" {
		if todos, ok := d.resolver(ocp["OCGs"]).(pdfArray); ok {
			for _, o := range todos {
				if ref, ok := o.(pdfRef); ok {
					apagados[ref.Num] = true
				}
			}
		}
		if encendidos, ok := d.resolver(def["ON"]).(pdfArray); ok {
			for _, o := range encendidos {
				if ref, ok := o.(pdfRef); ok {
					delete(apagados, ref.Num)
				}
			}
		}
	}
	if off, ok := d.resolver(def["OFF"]).(pdfArray); ok {
		for _, o := range off {
			if ref, ok := o.(pdfRef); ok {
				apagados[ref.Num] = true
			}
		}
	}
	return apagados, def
}

// aplicarEstadoAutomatico aplica el /AS de la configuración (§8.11.4.4): para
// el evento /View con la categoría /View, cada grupo de su lista toma el
// /ViewState de su /Usage, si lo declara. Así se abren los PDF de InDesign con
// una capa «solo para imprimir» (marcas de corte, troqueles): Acrobat la
// esconde en pantalla y aquí se veía. Sin /AS no se aplica nada, como dice la
// norma y como hace Poppler; PDFium aplica /ViewState siempre.
func (d *PDFDoc) aplicarEstadoAutomatico(def pdfDict, apagados map[int]bool) {
	usos, _ := d.resolver(def["AS"]).(pdfArray)
	for _, u := range usos {
		uso, _ := d.resolver(u).(pdfDict)
		if ev, _ := d.resolver(uso["Event"]).(pdfName); ev != "View" {
			continue
		}
		categorias, _ := d.resolver(uso["Category"]).(pdfArray)
		if !contieneNombre(d, categorias, "View") {
			continue
		}
		grupos, _ := d.resolver(uso["OCGs"]).(pdfArray)
		for _, g := range grupos {
			ref, ok := g.(pdfRef)
			if !ok {
				continue
			}
			ocg, _ := d.resolver(ref).(pdfDict)
			usage, _ := d.resolver(ocg["Usage"]).(pdfDict)
			vista, _ := d.resolver(usage["View"]).(pdfDict)
			switch estado, _ := d.resolver(vista["ViewState"]).(pdfName); estado {
			case "OFF":
				apagados[ref.Num] = true
			case "ON":
				delete(apagados, ref.Num)
			}
		}
	}
}

func contieneNombre(d *PDFDoc, a pdfArray, nombre pdfName) bool {
	for _, o := range a {
		if n, _ := d.resolver(o).(pdfName); n == nombre {
			return true
		}
	}
	return false
}

// ocOculto dice si lo marcado con /OC está apagado en la configuración por
// defecto (§8.11.2). /OC es un grupo (OCG) o un diccionario de pertenencia
// (OCMD), que decide con /VE si lo trae y si no con /OCGs y su política /P. Vale
// igual para un `BDC`, un XObject y una anotación. Sin /OCProperties en el
// catálogo no hay contenido opcional y todo se ve.
func (l *lienzo) ocOculto(oc pdfObj) bool {
	if l.ocgApagados == nil || oc == nil {
		return false
	}
	if ref, ok := oc.(pdfRef); ok && l.ocgApagados[ref.Num] {
		return true
	}
	d, ok := l.d.resolver(oc).(pdfDict)
	if !ok {
		return false
	}
	if t, _ := l.d.resolver(d["Type"]).(pdfName); t != "OCMD" && d["OCGs"] == nil && d["VE"] == nil {
		return false // un OCG encendido, o algo que no es contenido opcional
	}
	if ve, ok := l.d.resolver(d["VE"]).(pdfArray); ok {
		if visible, valida := l.expresionDeVisibilidad(ve, 0); valida {
			return !visible
		}
	}
	grupos := l.gruposDeOCMD(d)
	if len(grupos) == 0 {
		return false // un OCMD sin grupos no oculta nada
	}
	encendidos := 0
	for _, g := range grupos {
		if !l.ocgApagados[g.Num] {
			encendidos++
		}
	}
	switch p, _ := l.d.resolver(d["P"]).(pdfName); p {
	case "AllOn":
		return encendidos < len(grupos)
	case "AnyOff":
		return encendidos == len(grupos)
	case "AllOff":
		return encendidos > 0
	default: // AnyOn
		return encendidos == 0
	}
}

// gruposDeOCMD son los grupos de /OCGs, que puede ser uno solo o un array.
func (l *lienzo) gruposDeOCMD(d pdfDict) []pdfRef {
	var grupos []pdfRef
	switch v := l.d.resolver(d["OCGs"]).(type) {
	case pdfArray:
		for _, g := range v {
			if ref, ok := g.(pdfRef); ok {
				grupos = append(grupos, ref)
			}
		}
	case pdfDict:
		if ref, ok := d["OCGs"].(pdfRef); ok {
			grupos = append(grupos, ref)
		}
	}
	return grupos
}

// expresionDeVisibilidad evalúa un /VE: [/And|/Or|/Not operando…], con grupos
// o expresiones anidadas como operandos. El segundo valor dice si la expresión
// es válida; si no lo es, el OCMD decide con /OCGs y /P.
func (l *lienzo) expresionDeVisibilidad(ve pdfArray, prof int) (visible, valida bool) {
	if prof > 16 || len(ve) < 2 {
		return false, false
	}
	op, _ := l.d.resolver(ve[0]).(pdfName)
	valores := make([]bool, 0, len(ve)-1)
	for _, o := range ve[1:] {
		switch v := l.d.resolver(o).(type) {
		case pdfArray:
			x, ok := l.expresionDeVisibilidad(v, prof+1)
			if !ok {
				return false, false
			}
			valores = append(valores, x)
		case pdfDict:
			ref, ok := o.(pdfRef)
			if !ok {
				return false, false
			}
			valores = append(valores, !l.ocgApagados[ref.Num])
		default:
			return false, false
		}
	}
	switch op {
	case "Not":
		if len(valores) != 1 {
			return false, false
		}
		return !valores[0], true
	case "And":
		for _, v := range valores {
			if !v {
				return false, true
			}
		}
		return true, true
	case "Or":
		for _, v := range valores {
			if v {
				return true, true
			}
		}
		return false, true
	}
	return false, false
}

func (e *ejecucion) textoDeLaMarca(texto string) string {
	m := e.marcaConTexto()
	if m == nil {
		return texto
	}
	if m.emitida {
		return ""
	}
	m.emitida = true
	return m.actual
}

// marcaYaEmitida dice si el texto que se muestra va dentro de un /ActualText
// cuyo texto ya salió con una cadena anterior. Pasa con cada sílaba de un PDF
// de LibreOffice en devanagari: una marca por grupo y varias cadenas dentro.
func (e *ejecucion) marcaYaEmitida() bool {
	m := e.marcaConTexto()
	return m != nil && m.emitida
}

// marcaConTexto es la marca con /ActualText más interior, la que manda en el
// texto (textoDeLaMarca), o nil.
func (e *ejecucion) marcaConTexto() *marcaTexto {
	for i := len(e.marcas) - 1; i >= 0; i-- {
		if e.marcas[i].presente {
			return &e.marcas[i]
		}
	}
	return nil
}

// empiezaOperando: con ese byte empieza un operando del flujo de contenido (un
// nombre, una cadena, un array, un diccionario o un número), no un operador.
func empiezaOperando(c byte) bool {
	return c == '/' || c == '(' || c == '<' || c == '[' || c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9')
}

// ultimaCadena devuelve el último operando si es una cadena. Los operadores que
// muestran texto la llevan siempre ahí, detrás de sus operandos numéricos.
func ultimaCadena(ops []pdfObj) pdfString {
	if len(ops) == 0 {
		return nil
	}
	s, _ := ops[len(ops)-1].(pdfString)
	return s
}

// --- Caminos -----------------------------------------------------------------

// num escribe una coordenada de un camino con milésimas de punto en la PÁGINA: en un dibujo
// hecho en el cuadrado unidad, tres decimales eran medio punto.
func (e *ejecucion) num(v float64) string {
	if e.ctmDeDecimales != e.estado.ctm || e.decimales == 0 {
		m := e.estado.ctm
		e.ctmDeDecimales = m
		escala := max(math.Hypot(m[0], m[1]), math.Hypot(m[2], m[3]))
		e.decimales, e.topeCoordenada = 3, limiteCoordenada
		if escala > 0 && !math.IsInf(escala, 0) {
			e.decimales = min(max(3+int(math.Ceil(math.Log10(escala))), 1), 7)
			e.topeCoordenada = limiteCoordenada / escala
		}
	}
	// Una coordenada de 3,4e38 —la mayor que cabe en un real— va al borde, como en el
	// PNG: el navegador deja de pintar la figura entera.
	return numDecimales(min(max(v, -e.topeCoordenada), e.topeCoordenada), e.decimales)
}

// apuntar guarda el operador para el rasterizador y para reconocer en el SVG los
// rectángulos finos.
func (e *ejecucion) apuntar(op byte, v ...float64) {
	if e.l.r == nil && e.l.letra == nil {
		return
	}
	var s segCam
	s.op = op
	copy(s.p[:], v)
	e.cam = append(e.cam, s)
}

func (e *ejecucion) mover(x, y float64) {
	e.camino.WriteString("M" + e.num(x) + " " + e.num(y))
	e.apuntar('M', x, y)
	e.curX, e.curY, e.iniX, e.iniY = x, y, x, y
	e.hayCamino = true
}

func (e *ejecucion) linea(x, y float64) {
	if !e.hayCamino {
		e.mover(x, y)
		return
	}
	if e.l.recolectando {
		// Una raya de impreso se dibuja con m/l tanto o más que con `re`, y sin
		// esto la mitad de los formularios en papel no tendrían dónde escribir.
		// Se guarda como una caja de altura cero: quien la interpreta ya decide.
		e.l.apuntarRect(e, e.curX, e.curY, x-e.curX, y-e.curY)
	}
	e.camino.WriteString("L" + e.num(x) + " " + e.num(y))
	e.apuntar('L', x, y)
	e.curX, e.curY = x, y
}

func (e *ejecucion) curva(x1, y1, x2, y2, x3, y3 float64) {
	if !e.hayCamino {
		e.mover(x1, y1)
	}
	e.camino.WriteString("C" + e.num(x1) + " " + e.num(y1) + " " + e.num(x2) + " " + e.num(y2) +
		" " + e.num(x3) + " " + e.num(y3))
	e.apuntar('C', x1, y1, x2, y2, x3, y3)
	e.curX, e.curY = x3, y3
}

func (e *ejecucion) cerrarSubcamino() {
	if e.hayCamino {
		e.camino.WriteString("Z")
		e.apuntar('Z')
		e.curX, e.curY = e.iniX, e.iniY
	}
}

func (e *ejecucion) rectangulo(x, y, w, h float64) {
	e.camino.WriteString("M" + e.num(x) + " " + e.num(y) +
		"h" + e.num(w) + "v" + e.num(h) + "h" + e.num(-w) + "Z")
	e.apuntar('M', x, y)
	e.apuntar('L', x+w, y)
	e.apuntar('L', x+w, y+h)
	e.apuntar('L', x, y+h)
	e.apuntar('Z')
	e.curX, e.curY, e.iniX, e.iniY = x, y, x, y
	e.hayCamino = true
	if e.l.recolectando {
		e.l.apuntarRect(e, x, y, w, h)
	}
}

// apuntarRect guarda la caja en coordenadas de PÁGINA. Se transforman las
// CUATRO esquinas y no dos: con una CTM que rote, el envolvente no sale de la
// diagonal.
func (l *lienzo) apuntarRect(e *ejecucion, x, y, w, h float64) {
	if len(l.rects) > 4000 {
		return // una página con miles de trazos no es un impreso
	}
	m := e.estado.ctm
	esquinas := [4][2]float64{{x, y}, {x + w, y}, {x, y + h}, {x + w, y + h}}
	var r rectPagina
	for i, p := range esquinas {
		px := m[0]*p[0] + m[2]*p[1] + m[4]
		py := m[1]*p[0] + m[3]*p[1] + m[5]
		if i == 0 {
			r = rectPagina{px, py, px, py}
			continue
		}
		r.x0, r.y0 = math.Min(r.x0, px), math.Min(r.y0, py)
		r.x1, r.y1 = math.Max(r.x1, px), math.Max(r.y1, py)
	}
	l.rects = append(l.rects, r)
}

// pintar cierra el camino en curso: lo dibuja si toca y lo convierte en recorte
// si venía marcado con W/W*.
func (e *ejecucion) pintar(relleno, trazo, parImpar bool) {
	if e.ocgOculto > 0 {
		relleno, trazo = false, false
	}
	dAttr := e.camino.String()
	e.camino.Reset()
	hab := e.hayCamino
	e.hayCamino = false
	pend := e.recortePe
	e.recortePe = 0
	if trazo && e.l.opts.LineasFinas {
		defer func(g float64) { e.estado.grosor = g }(e.estado.grosor)
		e.estado.grosor = 0 // la más fina que se sepa pintar, a cualquier ampliación (§8.4.3.2)
	}
	if e.l.r != nil {
		libres, rellena, traza := e.dejaVerTrazado(relleno, trazo)
		e.conMezcla(libres, func() { e.pintarRaster(hab, rellena, traza, parImpar, pend) })
	}
	cam := e.cam
	e.cam = e.cam[:0]

	if hab && (relleno || trazo) && !e.l.soloRaster && (relleno || !e.trazoSinPintar(cam)) {
		var b strings.Builder
		if d, grosor, ok := e.rectanguloFino(cam, relleno && !trazo); ok {
			b.WriteString(`<path d="` + d + `" fill="none" stroke="` + e.estado.relleno + `" stroke-width="` + numDecimales(grosor, 4) +
				`" class="` + e.l.claseDeTrazo(grosor, 1) + `" shape-rendering="crispEdges"`)
			if e.estado.alfaRelleno < 1 {
				b.WriteString(` stroke-opacity="` + num(e.estado.alfaRelleno) + `"`)
			}
		} else {
			b.WriteString(`<path d="` + dAttr + `"`)
			if !e.estado.ctm.esIdentidad() {
				b.WriteString(` transform="` + e.estado.ctm.svg() + `"`)
			}
			e.escribirRellenoYTrazo(&b, relleno, trazo, parImpar)
		}
		b.WriteString("/>\n")
		e.l.conModo(e.estado.mezcla, func() { e.l.escribir(b.String()) })
	}

	if hab && pend != 0 {
		e.aplicarRecorte(dAttr, pend == 2)
	}
}

// escribirRellenoYTrazo pone el relleno y el trazo de un <path>. Si los dos son
// translúcidos, el trazo no deja ver el relleno, sino lo de antes (§11.7.4.4;
// rellenarYTrazar en el PNG). En SVG, `opacity` compone la figura entera de una
// vez: con el trazo opaco dentro y el relleno a la proporción que le falta, sale
// igual siempre que el relleno no sea más opaco que el trazo. Si lo es, la página va
// pintada (pedirMapa).
func (e *ejecucion) escribirRellenoYTrazo(b *strings.Builder, relleno, trazo, parImpar bool) {
	aR, aT := e.estado.alfaRelleno, e.estado.alfaTrazo
	if relleno && trazo && aT > 0 && aT < 1 && aR > aT {
		e.l.pedirMapa()
	}
	if !relleno || !trazo || aT <= 0 || aT >= 1 || aR > aT {
		e.escribirRelleno(b, relleno, parImpar)
		e.escribirTrazo(b, trazo)
		return
	}
	e.estado.alfaRelleno, e.estado.alfaTrazo = aR/aT, 1
	e.escribirRelleno(b, relleno, parImpar)
	e.escribirTrazo(b, trazo)
	e.estado.alfaRelleno, e.estado.alfaTrazo = aR, aT
	b.WriteString(` opacity="` + num(aT) + `"`)
}

func (e *ejecucion) escribirRelleno(b *strings.Builder, relleno, parImpar bool) {
	if !relleno {
		b.WriteString(` fill="none"`)
		return
	}
	b.WriteString(` fill="` + e.colorRellenoSVG(e.estado.ctm) + `"`)
	if parImpar {
		b.WriteString(` fill-rule="evenodd"`)
	}
	if e.estado.alfaRelleno < 1 {
		b.WriteString(` fill-opacity="` + num(e.estado.alfaRelleno) + `"`)
	}
}

func (e *ejecucion) escribirTrazo(b *strings.Builder, trazo bool) {
	if !trazo {
		return
	}
	b.WriteString(` stroke="` + e.colorTrazoSVG(e.estado.ctm) + `"`)
	// Grosor 0 en PDF es «la línea más fina que el dispositivo sepa pintar» (§8.4.3.2),
	// y una de menos de un píxel tampoco baja de él: la tabla se quedaría sin bordes.
	if clase := e.l.claseDeTrazo(e.estado.grosor, math.Sqrt(math.Abs(e.estado.ctm[0]*e.estado.ctm[3]-e.estado.ctm[1]*e.estado.ctm[2]))); clase != "" {
		b.WriteString(` class="` + clase + `"`)
	}
	b.WriteString(` stroke-width="` + numDecimales(max(e.estado.grosor, 0), 5) + `"`)
	switch e.estado.tapa {
	case 1:
		b.WriteString(` stroke-linecap="round"`)
	case 2:
		b.WriteString(` stroke-linecap="square"`)
	}
	switch e.estado.union {
	case 1:
		b.WriteString(` stroke-linejoin="round"`)
	case 2:
		b.WriteString(` stroke-linejoin="bevel"`)
	}
	if e.estado.limite != 10 && e.estado.limite > 0 {
		b.WriteString(` stroke-miterlimit="` + num(e.estado.limite) + `"`)
	}
	if e.estado.guiones != "" {
		b.WriteString(` stroke-dasharray="` + e.estado.guiones + `"`)
		if e.estado.faseGuion != 0 {
			b.WriteString(` stroke-dashoffset="` + num(e.estado.faseGuion) + `"`)
		}
	}
	if e.estado.alfaTrazo < 1 {
		b.WriteString(` stroke-opacity="` + num(e.estado.alfaTrazo) + `"`)
	}
}

func (e *ejecucion) colorRellenoSVG(elemM matriz) string {
	if id := e.estado.patRelleno.idPara(e.l, elemM); id != "" {
		return "url(#" + id + ")"
	}
	return e.estado.relleno
}

func (e *ejecucion) colorTrazoSVG(elemM matriz) string {
	if id := e.estado.patTrazo.idPara(e.l, elemM); id != "" {
		return "url(#" + id + ")"
	}
	return e.estado.trazo
}

// aplicarRecorte abre un <g clip-path=...> que se cerrará con el `Q` de este
// nivel. El recorte de PDF es acumulativo: cada W lo INTERSECA con el vigente, y
// anidar grupos da esa intersección sin calcularla.
func (e *ejecucion) aplicarRecorte(dAttr string, parImpar bool) {
	id := e.l.id("rec")
	var b strings.Builder
	b.WriteString(`<clipPath id="` + id + `"`)
	if parImpar {
		b.WriteString(` clip-rule="evenodd"`)
	}
	b.WriteString(`><path d="` + dAttr + `"`)
	if !e.estado.ctm.esIdentidad() {
		b.WriteString(` transform="` + e.estado.ctm.svg() + `"`)
	}
	if parImpar {
		b.WriteString(` clip-rule="evenodd"`)
	}
	b.WriteString("/></clipPath>")
	e.l.defsEscribir(b.String())
	e.abrirGrupo(`<g clip-path="url(#` + id + `)">`)
}

func (e *ejecucion) abrirGrupo(etiqueta string) {
	// El texto abierto tiene que cerrarse antes: un <g> dentro de <text> no vale.
	e.cerrarTexto()
	e.l.abrirG(grupoSVG{etiqueta: etiqueta})
	e.abiertosN[len(e.abiertosN)-1]++
}

func (e *ejecucion) cerrarNivel() {
	e.cerrarTexto()
	for range e.abiertosN[len(e.abiertosN)-1] {
		e.l.cerrarG()
	}
	e.abiertosN = e.abiertosN[:len(e.abiertosN)-1]
}

// cerrarTodo cierra lo que el flujo dejó abierto. Un PDF con más `q` que `Q` es
// corriente; sin esto el SVG saldría con etiquetas sin cerrar y el navegador
// pintaría media página.
func (e *ejecucion) cerrarTodo() {
	e.cerrarTexto()
	for len(e.abiertosN) > 0 {
		e.cerrarNivel()
	}
}

// guionesCSS traduce `[a b] fase d` a stroke-dasharray y stroke-dashoffset. Un
// array vacío es línea continua, que en SVG se escribe omitiendo el atributo.
func (e *ejecucion) guionesCSS(ops []pdfObj) (string, float64) {
	if len(ops) < 2 {
		return "", 0
	}
	arr, ok := e.l.d.resolver(ops[len(ops)-2]).(pdfArray)
	if !ok || len(arr) == 0 {
		return "", 0
	}
	partes := make([]string, 0, len(arr))
	todoCero := true
	for _, v := range arr {
		x := comoReal(e.l.d.resolver(v))
		if x > 0 {
			todoCero = false
		}
		partes = append(partes, num(x))
	}
	if todoCero {
		return "", 0 // [0 0] es continua, y en SVG haría desaparecer la línea
	}
	fase := comoReal(e.l.d.resolver(ops[len(ops)-1]))
	return strings.Join(partes, ","), fase
}

// aplicarExtGState aplica /ExtGState, donde vive lo que no tiene operador
// propio: sobre todo la opacidad, que en PDF NO forma parte del color.
func (e *ejecucion) aplicarExtGState(nombre pdfName) {
	egs, _ := e.l.d.resolver(e.recursoDe("ExtGState", nombre)).(pdfDict)
	if egs == nil {
		return
	}
	if v, ok := egs["ca"]; ok {
		e.estado.alfaRelleno = acotar01(comoReal(e.l.d.resolver(v)))
	}
	if v, ok := egs["CA"]; ok {
		e.estado.alfaTrazo = acotar01(comoReal(e.l.d.resolver(v)))
	}
	e.trazoDeExtGState(egs)
	e.aplicarSobreimpresion(egs)
	if v, ok := egs["BM"]; ok {
		e.estado.mezcla = mezclaCSS(e.l.d.listaDeNombres(v))
	}
	if v, ok := egs["SMask"]; ok {
		e.estado.mascara = e.mascaraSuave(v)
		_, hay := e.l.d.resolver(v).(pdfDict)
		if e.estado.enmascarado = hay; hay {
			e.l.pedirMapa()
		}
	}
	// /TR2 manda sobre /TR si están los dos (§8.4.5).
	if v, ok := egs["TR2"]; ok {
		e.estado.transferencia = e.l.transferencia(v)
	} else if v, ok := egs["TR"]; ok {
		e.estado.transferencia = e.l.transferencia(v)
	}
	if e.estado.transferencia != nil {
		e.l.pedirMapa()
	}
	if v, ok := egs["Font"]; ok {
		if arr, ok := e.l.d.resolver(v).(pdfArray); ok && len(arr) >= 2 {
			e.estado.tamano = comoReal(e.l.d.resolver(arr[1]))
			if fd, ok := e.l.d.resolver(arr[0]).(pdfDict); ok {
				e.estado.fuente = e.l.fuenteDeDict(fd, refClave(arr[0]))
			}
		}
	}
}

// trazoDeExtGState aplica lo que un /ExtGState dice del trazo.
func (e *ejecucion) trazoDeExtGState(egs pdfDict) {
	if v, ok := egs["LW"]; ok {
		e.estado.grosor = comoReal(e.l.d.resolver(v))
	}
	if v, ok := egs["LC"]; ok {
		e.estado.tapa = int(comoReal(e.l.d.resolver(v)))
	}
	if v, ok := egs["LJ"]; ok {
		e.estado.union = int(comoReal(e.l.d.resolver(v)))
	}
	if v, ok := egs["ML"]; ok {
		e.estado.limite = comoReal(e.l.d.resolver(v))
	}
	if v, ok := egs["D"]; ok {
		if arr, ok := e.l.d.resolver(v).(pdfArray); ok && len(arr) >= 1 {
			fase := pdfObj(int64(0))
			if len(arr) >= 2 {
				fase = arr[1]
			}
			e.estado.guiones, e.estado.faseGuion = e.guionesCSS(pdfArray{arr[0], fase})
		}
	}
}

// mezclaCSS traduce el modo de fusión de PDF al de CSS. Los nombres coinciden
// salvo en las mayúsculas y en los dos que CSS no tiene.
func mezclaCSS(nombres []pdfName) string {
	if len(nombres) == 0 {
		return ""
	}
	switch nombres[0] {
	case "Normal", "Compatible":
		return ""
	case "Multiply":
		return "multiply"
	case "Screen":
		return "screen"
	case "Overlay":
		return "overlay"
	case "Darken":
		return "darken"
	case "Lighten":
		return "lighten"
	case "ColorDodge":
		return "color-dodge"
	case "ColorBurn":
		return "color-burn"
	case "HardLight":
		return "hard-light"
	case "SoftLight":
		return "soft-light"
	case "Difference":
		return "difference"
	case "Exclusion":
		return "exclusion"
	case "Hue":
		return "hue"
	case "Saturation":
		return "saturation"
	case "Color":
		return "color"
	case "Luminosity":
		return "luminosity"
	}
	return ""
}

func acotar01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// recursosConHerencia completa los recursos propios de un formulario con los
// de la página, por categorías enteras: la que el formulario no declara
// (/Font, /XObject, /ExtGState…) se busca en la página, y la que declara manda
// entera aunque le falte el nombre, que entonces no se pinta. Es lo que hace
// PDFium, medido en caja negra: form-xobjects-some-resources1 y 2 de qpdf
// pintan su texto con la /F1 de la página, que el formulario no declara, y no
// pintan las imágenes que el formulario usa sin poner en su /XObject. Aquí se
// buscaba cada nombre fuera, como Poppler, y salían imágenes que PDFium no
// pinta. Es la página y no quien llama: un formulario dentro de otro no ve
// los recursos del de fuera (salvo si no trae /Resources, que hereda los suyos).
func (l *lienzo) recursosConHerencia(st *pdfStream, propios pdfDict) pdfDict {
	pagina := l.recursosPagina
	if pagina == nil {
		return propios
	}
	if r, ok := l.herencias[st]; ok {
		return r
	}
	out, copiado := propios, false
	for cat, v := range pagina {
		if _, ok := l.d.resolver(propios[cat]).(pdfDict); ok {
			continue
		}
		if !copiado {
			out, copiado = make(pdfDict, len(propios)+len(pagina)), true
			for k, w := range propios {
				out[k] = w
			}
		}
		out[cat] = v
	}
	if l.herencias == nil {
		l.herencias = map[*pdfStream]pdfDict{}
	}
	l.herencias[st] = out
	return out
}

// recursoDe busca un recurso por categoría y nombre en el diccionario vigente.
func (e *ejecucion) recursoDe(categoria, nombre pdfName) pdfObj {
	if e.recursos == nil {
		return nil
	}
	cat, _ := e.l.d.resolver(e.recursos[categoria]).(pdfDict)
	if cat == nil {
		return nil
	}
	return cat[nombre]
}

// --- Texto -------------------------------------------------------------------

func (e *ejecucion) nuevaLinea() {
	e.tlm = matriz{1, 0, 0, 1, 0, -e.estado.interlineado}.por(e.tlm)
	e.tm = e.tlm
}

// mostrarArray ejecuta TJ: cadenas alternadas con ajustes de posición en
// milésimas de em, que es como la mayoría de los PDF separan las palabras.
func (e *ejecucion) mostrarArray(arr pdfArray) {
	if e.l.formas != nil && e.l.texto != nil {
		e.aprenderDeTJ(arr)
		e.enTJ = true
		defer func() { e.enTJ = false }()
	}
	for _, el := range arr {
		switch v := el.(type) {
		case pdfString:
			e.mostrar(v)
		case int64, float64:
			if f := e.estado.fuente; f != nil && f.vertical {
				// En vertical el ajuste baja la línea y no lleva la escala
				// horizontal (§9.4.4).
				e.tm = matriz{1, 0, 0, 1, 0, -comoReal(v) / 1000 * e.estado.tamano}.por(e.tm)
				continue
			}
			avance := -comoReal(v) / 1000 * e.estado.tamano * e.estado.escalaH
			e.tm = matriz{1, 0, 0, 1, avance, 0}.por(e.tm)
		}
	}
}

// loQueAvanzan esas letras en la línea y, en vertical, hacia abajo. Es el avance del PDF, sea cual
// sea la tipografía con que se pinte: dice dónde empieza lo que venga detrás.
func (e *ejecucion) loQueAvanzan(f *fuentePDF, glifos []glifo) (avance, bajada float64) {
	for _, g := range glifos {
		a := g.ancho/1000*e.estado.tamano + e.estado.espCar
		if g.esEspacioSimple {
			a += e.estado.espPal
		}
		avance += a * e.estado.escalaH
		if f.vertical {
			b := g.alto/1000*e.estado.tamano + e.estado.espCar
			if g.esEspacioSimple {
				b += e.estado.espPal
			}
			bajada += b
		}
	}
	return avance, bajada
}

// mostrar pinta una cadena y adelanta la matriz de texto.
func (e *ejecucion) mostrar(s pdfString) {
	if len(s) == 0 || e.l.opts.SinTexto {
		return
	}
	f := e.estado.fuente
	if f == nil {
		f = fuenteDeReserva()
	}
	glifos := f.decodificar(s)
	avance, bajada := e.loQueAvanzan(f, glifos)

	if e.ocgOculto > 0 {
		// Lo de una capa apagada no se ve, pero lo que sigue en la línea no se corre.
		if f.vertical {
			avance = 0
		}
		e.tm = matriz{1, 0, 0, 1, avance, bajada}.por(e.tm)
		return
	}

	if e.l.texto != nil {
		e.l.usos.sumar(f, glifos)
		if e.l.letras != nil {
			e.apuntarLetras(f, glifos)
		}
		if f.vertical {
			e.l.texto.anadir(e, glifos, 0, bajada)
			e.tm = matriz{1, 0, 0, 1, 0, bajada}.por(e.tm)
			return
		}
		e.l.texto.anadir(e, glifos, avance, 0)
		e.aprenderDeCadena(f, glifos, avance)
		e.tm = matriz{1, 0, 0, 1, avance, 0}.por(e.tm)
		return
	}

	// Tipo 3 va por otro camino: cada glifo es un flujo que hay que ejecutar, y
	// el bucle adelanta la matriz de texto por su cuenta glifo a glifo. Si pinta,
	// aquí no queda nada por hacer.
	if f.type3 != nil && e.estado.tamano != 0 {
		if e.dibujarGlifosType3(f, s) {
			return
		}
	}

	if e.estado.tamano != 0 {
		if e.estado.modoRender >= 4 && e.estado.modoRender <= 7 {
			e.acumularRecorteTexto(f, glifos)
		}
		e.emitirTexto(f, glifos)
		if e.estado.modoRender != 7 {
			// El PNG dibuja los CONTORNOS de los mismos glifos: es lo que un motor de
			// SVG sin `<text>` no puede hacer y por lo que existe esta salida.
			e.conMezcla(e.dejaVerTexto(), func() { e.dibujarTexto(f, glifos) })
		}
	}
	if f.vertical {
		e.tm = matriz{1, 0, 0, 1, 0, bajada}.por(e.tm)
		return
	}
	e.tm = matriz{1, 0, 0, 1, avance, 0}.por(e.tm)
}

func (e *ejecucion) emitirTexto(f *fuentePDF, glifos []glifo) {
	// Fuera del SVG de una página, el `<text>` no lo lee nadie, y montarlo, números
	// incluidos, era la sexta parte de pintar una página de texto en PNG. Sus efectos
	// (la marca /ActualText ya emitida, los patrones del SVG) solo cuentan en él.
	if e.l.soloRaster || e.l.letra == nil {
		return
	}
	trm := matriz{e.estado.escalaH, 0, 0, 1, 0, e.estado.subida}.por(e.tm).por(e.estado.ctm)
	e.emitirGlifos(f, glifos, trm)
}

func (e *ejecucion) cerrarTexto() {
	if e.textoAbi {
		e.l.escribir("</text>")
		e.textoAbi = false
	}
}

// --- XObjects ----------------------------------------------------------------

func (e *ejecucion) hacer(nombre pdfName) {
	if e.ocgOculto > 0 {
		return
	}
	obj := e.recursoDe("XObject", nombre)
	st, ok := e.l.d.resolver(obj).(*pdfStream)
	if !ok {
		return
	}
	// Una imagen o un formulario con /OC de un grupo apagado no se pinta
	// (§8.11.3.3): es como Illustrator guarda las capas ocultas.
	if e.l.ocOculto(st.Dict["OC"]) {
		return
	}
	sub, _ := e.l.d.resolver(st.Dict["Subtype"]).(pdfName)
	switch sub {
	case "Image":
		if e.l.recolectando {
			if e.l.conImagenes {
				e.l.apuntarImagen(e, st, string(nombre))
			}
			return
		}
		e.l.dibujarImagen(e, st)
	case "Form":
		e.formulario(st)
	}
}

// cuentaDeFormularios es el contador de formularios de la página, que los
// lienzos de patrón heredan para que pintar una celda no lo ponga a cero.
func (l *lienzo) cuentaDeFormularios() *int {
	if l.formularios == nil {
		l.formularios = new(int)
	}
	return l.formularios
}

// contarFormulario apunta un formulario más y dice si aún cabe en la página.
func (l *lienzo) contarFormulario() bool {
	n := l.cuentaDeFormularios()
	*n++
	return *n <= maxFormulariosPorPagina
}

// formulario ejecuta un XObject de formulario: su propio flujo de contenido con
// su /Matrix, su /BBox de recorte y sus recursos. Es lo que usan las apariencias
// de anotación, los sellos y casi todo lo que se repite en un documento.
func (e *ejecucion) formulario(st *pdfStream) {
	if e.l.enCurso[st] || !e.l.contarFormulario() {
		return
	}
	contenido, err := e.l.d.datosParaPintar(st)
	if err != nil {
		return
	}
	sub := e.estado
	if arr, ok := e.l.d.resolver(st.Dict["Matrix"]).(pdfArray); ok && len(arr) >= 6 {
		var m matriz
		for i := range 6 {
			m[i] = comoReal(e.l.d.resolver(arr[i]))
		}
		sub.ctm = m.por(sub.ctm)
	}

	recursos, _ := e.l.d.resolver(st.Dict["Resources"]).(pdfDict)
	if recursos == nil {
		recursos = e.recursos // heredar: un formulario sin /Resources usa los de fuera
	} else {
		recursos = e.l.recursosConHerencia(st, recursos)
	}

	grupo, _ := e.l.d.resolver(st.Dict["Group"]).(pdfDict)
	tipoDeGrupo, _ := e.l.d.resolver(grupo["S"]).(pdfName)
	cierres := 0
	if caja, ok := e.l.d.resolver(st.Dict["BBox"]).(pdfArray); ok && len(caja) >= 4 {
		var v [4]float64
		for i := range 4 {
			v[i] = comoReal(e.l.d.resolver(caja[i]))
		}
		if e.l.r != nil {
			sub.recorte = e.l.r.recorteDeCaja(v, sub.ctm, sub.recorte)
		}
		if tipoDeGrupo == "Transparency" && e.tapadoEntero(sub.recorte) {
			return
		}
		id := e.l.id("rec")
		e.l.defsEscribir(`<clipPath id="` + id + `"><path d="M` +
			num(math.Min(v[0], v[2])) + " " + num(math.Min(v[1], v[3])) +
			"h" + num(math.Abs(v[2]-v[0])) + "v" + num(math.Abs(v[3]-v[1])) +
			"h" + num(-math.Abs(v[2]-v[0])) + `Z" transform="` + sub.ctm.svg() + `"/></clipPath>`)
		e.cerrarTexto()
		e.l.abrirG(grupoSVG{etiqueta: `<g clip-path="url(#` + id + `)">`})
		cierres++
	}

	// Un grupo de transparencia se compone entero (`pdfraster_mezcla.go`). El
	// cierre va en un defer porque deja el pintado donde estaba: si el
	// contenido entrara en pánico, la página seguiría pintándose en la capa.
	var cerrarGrupo func()
	if tipoDeGrupo == "Transparency" {
		aislado, _ := e.l.d.resolver(grupo["I"]).(bool)
		exclusion, _ := e.l.d.resolver(grupo["K"]).(bool)
		cerrarGrupo = e.abrirGrupoTransparencia(&sub, aislado, exclusion)
	}

	func() {
		if cerrarGrupo != nil {
			defer cerrarGrupo()
		}
		if e.l.enCurso == nil {
			e.l.enCurso = map[*pdfStream]bool{}
		}
		e.l.prof++
		e.l.enCurso[st] = true
		defer func() {
			e.l.prof--
			delete(e.l.enCurso, st)
		}()
		e.l.ejecutar(contenido, recursos, sub)
	}()

	for range cierres {
		e.l.cerrarG()
	}
}

// --- Anotaciones -------------------------------------------------------------

// anotacionesDePagina pinta las apariencias de /Annots. Sin esto, un PDF con
// resaltados, sellos, campos de formulario rellenos o una firma se vería VACÍO
// en esas zonas: su dibujo no está en el flujo de la página, sino en el flujo de
// apariencia de cada anotación.
func (l *lienzo) anotacionesDePagina(p PDFPagina, base matriz) {
	anots, _ := l.d.resolver(p.dict["Annots"]).(pdfArray)
	redibujar := len(anots) > 0 && l.d.necesitaApariencias()
	for _, a := range anots {
		ad, ok := l.d.resolver(a).(pdfDict)
		if !ok {
			continue
		}
		if tipo, _ := l.d.resolver(ad["Subtype"]).(pdfName); l.anotacionOculta(ad) || !l.opts.Ver.sale(tipo) {
			continue
		}
		if ap, rect, ok := l.aparienciaVisible(ad, redibujar, true); ok {
			l.dibujarApariencia(ap, rect, l.giroSinRotar(ad, rect, p.Rotacion).por(base))
		}
	}
}

// aparienciaVisible es lo que el lector enseña de una anotación y dónde: su /AP,
// la que se redibuja desde el valor del campo (con /NeedAppearances, que llega
// como `redibujar`, o porque no trae), la de un enlace o la que se sintetiza.
// Las casillas y los botones de opción de un formulario van aparte
// (aparienciaDeCasilla), y solo ellas miran enPantalla: el aviso de PDFium
// cuando no tienen ninguna se pinta, pero no se aplana.
// La usan el pintado y el aplanado: lo que queda fundido en la página tiene que
// ser lo que se estaba viendo.
func (l *lienzo) aparienciaVisible(ad pdfDict, redibujar, enPantalla bool) (*pdfStream, [4]float64, bool) {
	if radio, ok := l.casillaDeFormulario(ad); ok {
		return l.aparienciaDeCasilla(ad, radio, enPantalla)
	}
	ap := l.aparienciaNormal(ad)
	if redibujar || ap == nil {
		if nueva := l.aparienciaRegenerada(ad); nueva != nil {
			ap = nueva
		}
	}
	if ap == nil {
		ap = l.aparienciaDeEnlace(ad)
	}
	if ap == nil {
		return l.aparienciaSintetica(ad)
	}
	rect, ok := l.rectangulo(ad["Rect"])
	return ap, rect, ok
}

// giroSinRotar mantiene derecha una anotación con la marca NoRotate (bit 5 de
// /F) en una página con /Rotate. El §12.5.3 la quiere derecha gire como gire la
// página, con la esquina superior izquierda de /Rect fija en su sitio: es
// girarla al revés que la página alrededor de esa esquina. Sin esto, la nota de
// una página apaisada salía tumbada y fuera de donde la dejó su autor
// (bug2082236.pdf de pdf.js). En una página sin girar, o sin la marca, no hace
// nada.
func (l *lienzo) giroSinRotar(ad pdfDict, rect [4]float64, rotacion int) matriz {
	const noRotate = 1 << 4
	f, _ := comoEntero(l.d.resolver(ad["F"]))
	var cos, sen float64
	switch rotacion {
	case 90:
		sen = 1
	case 180:
		cos = -1
	case 270:
		sen = -1
	default:
		return identidad
	}
	if f&noRotate == 0 {
		return identidad
	}
	// Giro de «rotacion» grados en sentido antihorario (el de /Rotate es el
	// horario) alrededor de la esquina superior izquierda.
	px, py := rect[0], rect[3]
	return matriz{cos, sen, -sen, cos, px - (cos*px - sen*py), py - (sen*px + cos*py)}
}

// aparienciaSintetica dibuja lo que una anotación sin /AP enseña igualmente en
// cualquier lector: el texto de un /FreeText, el sello de un /Stamp y el marcado
// (formas, líneas, tinta, resaltados, notas). Devuelve también dónde colocarla, que para el marcado es
// su propia caja y no /Rect: muchos ficheros traen un /Rect que no cubre lo que
// dibuja la anotación. La usan el pintado y el aplanado, para que lo que queda
// fundido en la página sea lo mismo que se veía.
func (l *lienzo) aparienciaSintetica(ad pdfDict) (*pdfStream, [4]float64, bool) {
	if ad["IRT"] != nil && l.d.resolver(ad["RT"]) != pdfName("Group") {
		// Una respuesta se lee en su hilo y no se enseña por su cuenta (tabla 170): cada una
		// ponía el icono de una nota encima de lo comentado.
		return nil, [4]float64{}, false
	}
	for _, sintetizar := range []func(pdfDict) *pdfStream{l.aparienciaDeTextoLibre, l.aparienciaDeSello} {
		if ap := sintetizar(ad); ap != nil {
			rect, ok := l.rectangulo(ad["Rect"])
			return ap, rect, ok
		}
	}
	return l.aparienciaDeMarcado(ad)
}

// dibujarComentario le pone a `dict` la apariencia que sale de `ad`, su diccionario en
// `fuente`: la misma con la que se pinta una anotación sin /AP, escrita en el fichero para
// que la vea cualquier lector.
func (e *PDFEnsamblador) dibujarComentario(fuente *PDFDoc, ad, dict pdfDict, giro int) bool {
	l := &lienzo{d: fuente}
	letra := nuevaLetraAnot()
	if ad["Subtype"] == pdfName("FreeText") && !letra.escribe(fuente.loQueDice(ad)) {
		return false // en chino o en árabe saldrían cuadros: que lo dibuje el lector
	}
	conLetra := func(string) *letraAnot { return letra }
	for _, dibujo := range []func(pdfDict, func(string) *letraAnot, int) (dibujoAnot, bool){l.dibujoDeTextoLibre, l.dibujoDeSello, l.dibujoDeMarcado} {
		dib, ok := dibujo(ad, conLetra, giro)
		if !ok {
			continue
		}
		if dib.recursos == nil {
			dib.recursos = pdfDict{}
		}
		if len(dib.letras) > 0 {
			if !e.escribirLetrasRicas(dib.letras, dib.recursos) {
				return false
			}
		} else if !letra.sub.Vacio() && !e.escribirLetra(letra, dib.recursos) {
			return false // sin letra no hay dibujo: que lo dibuje el lector
		}
		dib.recursos["ColorSpace"] = pdfDict{"DefaultRGB": calRGBDefecto()}
		if r, ok := l.rectangulo(ad["Rect"]); dib.matriz == nil {
			// La apariencia se estira hasta /Rect: los dos tienen que ser la misma caja.
			if ok && r[2] > r[0] && r[3] > r[1] {
				dib.caja = unirCajas(dib.caja, r)
			}
			dict["Rect"] = rectPDF(dib.caja)
		}
		e.escribirApariencia(Anotacion{Rect: dib.caja, matriz: dib.matriz}, dict, dib.datos, dib.recursos)
		return true
	}
	return false
}

// aparienciaDeTextoLibre dibuja un /FreeText que no trae /AP: el texto de
// /Contents con el tamaño y el color de su /DA, que es lo que hace un lector
// (Poppler incluido). pypdf y otros generadores las escriben así, y antes no se
// veían ni salían en el texto de la página. Como en Poppler y PDFium, el cuadro
// lleva de fondo el color de /C y el borde de /BS o /Border —1 pt si no dicen
// nada— en el color del texto de /DA, que es donde Acrobat guarda el del borde;
// y todo, con la opacidad de /CA. Uno sin texto es solo su cuadro, como en PDFium.
//
// Uno con línea de llamada (/CL) la dibuja con su punta (/LE), y el cuadro es lo que
// deja /RD.
func (l *lienzo) aparienciaDeTextoLibre(ad pdfDict) *pdfStream {
	return l.aparienciaDeDibujo(l.dibujoDeTextoLibre(ad, l.letraParaRedibujar, 0))
}

// dibujoAnot es lo que dibuja el lector de una anotación con texto y su caja.
type dibujoAnot struct {
	datos    []byte
	recursos pdfDict
	caja     [4]float64
	matriz   pdfArray // la que endereza la caja en una página girada; nil sin giro
	letra    *letraAnot
	letras   map[string]*letraAnot // varias variantes para un comentario con /RC
}

func (l *lienzo) aparienciaDeDibujo(d dibujoAnot, ok bool) *pdfStream {
	if !ok {
		return nil
	}
	dict := pdfDict{"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "BBox": rectPDF(d.caja)}
	if d.recursos != nil {
		dict["Resources"] = d.recursos
	}
	st := &pdfStream{Dict: dict, Raw: d.datos, sinCifrar: true}
	if l.incrustadas != nil && len(d.letras) > 0 {
		if l.incrustadasVarias == nil {
			l.incrustadasVarias = map[*pdfStream]map[string]*letraAnot{}
		}
		l.incrustadasVarias[st] = d.letras
		return st
	}
	return l.conLetra(st, d.letra)
}

func (l *lienzo) dibujoDeTextoLibre(ad pdfDict, letra func(string) *letraAnot, giro int) (dibujoAnot, bool) {
	if sub, _ := l.d.resolver(ad["Subtype"]).(pdfName); sub != "FreeText" {
		return dibujoAnot{}, false
	}
	contenido, _ := l.d.resolver(ad["Contents"]).(pdfString)
	rect, ok := l.rectangulo(ad["Rect"])
	if !ok {
		return dibujoAnot{}, false
	}
	da, _ := l.d.resolver(ad["DA"]).(pdfString)
	tamDA, colorDA := interpretarDA(string(da))
	if tamDA <= 0 {
		tamDA = 12
	}
	texto := decodificarTextoPDF(contenido)
	tinta := numPDF(colorDA[0]) + " " + numPDF(colorDA[1]) + " " + numPDF(colorDA[2])
	tam, color := l.estiloDelTextoRico(ad, tamDA, colorDA)
	textoParaLetra := texto
	if textoParaLetra == "" {
		textoParaLetra = l.d.loQueDice(ad)
	}
	dib := dibujoAnot{caja: rect, letra: letra(textoParaLetra)}
	cuadro, llamada, enderezar := rect, "", ""
	if cl := l.reales(ad["CL"]); len(cl) >= 4 {
		cuadro, llamada = l.lineaDeLlamada(ad, cl, rect, tinta)
		if giro != 0 {
			// La línea va donde señala; el cuadro, derecho como se ve.
			derecha, giros := cajaDerecha(cuadro, giro)
			var m matriz
			for i := range m {
				m[i], _ = giros[i].(float64)
			}
			m[4], m[5] = m[4]+cuadro[0], m[5]+cuadro[1]
			cuadro, enderezar = derecha, "q "+matrizCM(m)+"\n"
			llamada = "\nQ\n" + llamada
		}
	} else if giro != 0 {
		dib.caja, dib.matriz = cajaDerecha(rect, giro)
		cuadro = dib.caja
	}
	a := Anotacion{
		Tipo: AnotTextoLibre, Rect: cuadro, Texto: texto, Color: color,
		Opacidad: l.opacidadDeAnotacion(ad), Tamano: tam, letra: dib.letra, ajena: !esTextoLibrePropio(string(da)),
	}
	if !a.ajena && ad["BS"] == nil {
		// Los de antes llevaban en /C el color de la letra y no decían que van sin borde.
		ad = copiaLlana(ad)
		delete(ad, "C")
		ad["BS"] = pdfDict{"W": int64(0)}
	}
	if q, ok := comoEntero(l.d.resolver(ad["Q"])); ok && q >= 0 && q <= 2 {
		a.alineacion = int(q)
	}
	if fondo, ok := rgbDeMK(l.d.resolver(ad["C"])); ok {
		a.ColorInterior = &fondo
	}
	if parrafos, ok := l.d.leerTextoRicoAnot(ad, tamDA, colorDA, a.alineacion); ok && (tieneVariosFormatos(parrafos, a.alineacion) || texto == "") {
		dib.datos, dib.recursos, dib.letras = l.dibujarTextoRicoAnot(a, parrafos, dib.letra)
	} else if dib.datos, dib.recursos = a.apariencia(); dib.datos == nil {
		return dib, false
	}
	dib.datos = append([]byte(enderezar), append(append(dib.datos, l.recuadroDeBorde(ad, cuadro, tinta)...), llamada...)...)
	return dib, true
}

// esTextoLibrePropio dice si lo escribió la casa, por la letra de su /DA.
func esTextoLibrePropio(da string) bool { return strings.Contains(da, "/SytueAnotF ") }

// estiloDelTextoRico es el tamaño y el color con el que empieza el texto con formato (/RC,
// sobre los de /DS), o los que se le dan si no lo trae. Acrobat y Foxit escriben ahí los
// de verdad, y en el /DA, otros: «Hello World» en marrón de 20 puntos lleva un /DA negro.
func (l *lienzo) estiloDelTextoRico(ad pdfDict, tam float64, color [3]float64) (float64, [3]float64) {
	rc := l.d.textoDe(ad["RC"])
	if rc == "" {
		return tam, color
	}
	raiz, err := leerXML([]byte(rc))
	if err != nil {
		return tam, color
	}
	estilos := []string{l.d.textoDe(ad["DS"])}
	for n := raiz.primero("body"); n != nil; {
		estilos = append(estilos, n.attr("style"))
		dentro := n.elementos("")
		if len(dentro) == 0 || strings.TrimSpace(n.contenido()) != "" {
			break
		}
		n = dentro[0]
	}
	for _, declaracion := range strings.Split(strings.Join(estilos, ";"), ";") {
		propiedad, valor, _ := strings.Cut(declaracion, ":")
		valor = strings.TrimSpace(valor)
		switch strings.TrimSpace(propiedad) {
		case "color":
			if c, ok := valorDeXFDF(valor, colorXFDF).(pdfArray); ok {
				color, _ = rgbDeMK(c)
			}
		case "font-size", "font":
			for _, palabra := range strings.Fields(valor) {
				if n, ok := strings.CutSuffix(palabra, "pt"); ok {
					if v, err := strconv.ParseFloat(n, 64); err == nil && v > 0 && v < 1000 {
						tam = v
					}
				}
			}
		}
	}
	return tam, color
}

// lineaDeLlamada es la línea /CL de un texto libre, del cuadro a lo que señala, y el
// cuadro, que es /Rect menos /RD.
func (l *lienzo) lineaDeLlamada(ad pdfDict, cl []float64, rect [4]float64, tinta string) ([4]float64, string) {
	m := &marcado{l: l, ad: ad}
	grosor, _, _ := l.bordeDeAnotacion(ad)
	if grosor <= 0 {
		return rect, ""
	}
	pts := make([][2]float64, 0, len(cl)/2)
	for i := 0; i+1 < len(cl); i += 2 {
		pts = append(pts, [2]float64{cl[i], cl[i+1]})
	}
	m.b.WriteString("q " + tinta + " RG " + tinta + " rg " + numPDF(grosor) + " w 1 J 1 j ")
	dibujarPolilinea(&m.b, pts, false)
	m.b.WriteString("S\n")
	punta, _ := l.d.resolver(ad["LE"]).(pdfName)
	m.terminacion(punta, pts[0], pts[1], grosor, tinta)
	m.b.WriteString("Q\n")
	if rd := l.reales(ad["RD"]); len(rd) == 4 {
		if c := [4]float64{rect[0] + rd[0], rect[1] + rd[1], rect[2] - rd[2], rect[3] - rd[3]}; c[2] > c[0] && c[3] > c[1] {
			rect = c
		}
	}
	return rect, m.b.String()
}

// anotacionOculta respeta /F (tabla 167): el bit 2 es Hidden, que es como un
// campo condicional se apaga, y el 6 NoView, «no se ve en pantalla, se imprime
// si lleva Print». Lo que se pinta y lo que se aplana es lo que se ve, así que
// las dos se saltan. NoView se pintaba: el campo «World» de
// annotation_hidden_noview.pdf, que PDFium y Poppler esconden.
func (l *lienzo) anotacionOculta(ad pdfDict) bool {
	const oculta, noView = 1 << 1, 1 << 5
	if f, ok := comoEntero(l.d.resolver(ad["F"])); ok && f&(oculta|noView) != 0 {
		return true
	}
	if l.ocOculto(ad["OC"]) {
		return true
	}
	sub, _ := l.d.resolver(ad["Subtype"]).(pdfName)
	// Popup es la ventanita de un comentario: se dibuja solo cuando está abierta,
	// y en un visor la abre el usuario, no el documento.
	return sub == "Popup"
}

// aparienciaDeEnlace dibuja el recuadro de un /Link que no trae /AP y lo pide
// con /Border o /BS: el rojo o cian de cualquier documento de LaTeX (hyperref
// escribe /Border [0 0 1] /C [1 0 0]), en negro si no dice color. Sin ninguno
// de los dos no hay recuadro, aunque la norma ponga /Border [0 0 1] por omisión
// (§12.5.2): así lo pintan pdf.js, que lo prueba con issue6179_reduced.pdf
// («should not have a border»), y PDFium; Poppler sí lo traza. Quien no quiere
// recuadro escribe /Border [0 0 0] o /C [], y entonces tampoco se pinta. Un
// enlace con /F (casi todos llevan /F 4) se saltaba aunque trajera apariencia.
func (l *lienzo) aparienciaDeEnlace(ad pdfDict) *pdfStream {
	if sub, _ := l.d.resolver(ad["Subtype"]).(pdfName); sub != "Link" {
		return nil
	}
	if l.d.resolver(ad["Border"]) == nil && l.d.resolver(ad["BS"]) == nil {
		return nil
	}
	rect, ok := l.rectangulo(ad["Rect"])
	if !ok {
		return nil
	}
	color := "0 0 0"
	if c, hay := ad["C"]; hay {
		if color = colorDeMK(l.d.resolver(c)); color == "" {
			return nil
		}
	}
	borde := l.recuadroDeBorde(ad, rect, color)
	if borde == "" {
		return nil
	}
	dict := pdfDict{"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "BBox": rectPDF(rect)}
	return &pdfStream{Dict: dict, Raw: []byte(borde), sinCifrar: true}
}

// recuadroDeBorde traza, del color dado, el borde que /BS o /Border piden por
// dentro de rect: su grosor, sus guiones y, si es /U, solo el lado de abajo.
// Vacío si el borde es nulo o rect no tiene área. Un grosor de más de medio
// rect se queda en 1 punto, como en pdf.js: el borde de 112 puntos del enlace
// de 20 de alto de bug1552113.pdf lo rellenaría entero y taparía el texto que
// enlaza.
func (l *lienzo) recuadroDeBorde(ad pdfDict, rect [4]float64, color string) string {
	grosor, estilo, guiones := l.bordeDeAnotacion(ad)
	ancho, alto := rect[2]-rect[0], rect[3]-rect[1]
	if grosor <= 0 || ancho <= 0 || alto <= 0 {
		return ""
	}
	if grosor > ancho/2 || grosor > alto/2 {
		grosor = 1
	}
	var b strings.Builder
	b.WriteString("q " + color + " RG " + numPDF(grosor) + " w")
	if len(guiones) > 0 {
		b.WriteString(" [")
		for i, g := range guiones {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(numPDF(g))
		}
		b.WriteString("] 0 d")
	}
	m := grosor / 2
	if estilo == "U" {
		// Subrayado: solo el lado de abajo.
		b.WriteString(" " + numPDF(rect[0]) + " " + numPDF(rect[1]+m) + " m " +
			numPDF(rect[2]) + " " + numPDF(rect[1]+m) + " l S Q")
	} else {
		b.WriteString(" " + numPDF(rect[0]+m) + " " + numPDF(rect[1]+m) + " " +
			numPDF(ancho-grosor) + " " + numPDF(alto-grosor) + " re S Q")
	}
	return b.String()
}

// bordeDeAnotacion lee el borde de una anotación (§12.5.4): /BS manda sobre
// /Border. Sin ninguno de los dos, 1 punto sólido. Unos guiones que no se
// pueden dibujar (negativos o todos cero) se dejan en línea continua.
func (l *lienzo) bordeDeAnotacion(ad pdfDict) (grosor float64, estilo pdfName, guiones []float64) {
	grosor, estilo = 1, "S"
	if bs, ok := l.d.resolver(ad["BS"]).(pdfDict); ok {
		if w, hay := bs["W"]; hay {
			grosor = comoReal(l.d.resolver(w))
		}
		if s, ok := l.d.resolver(bs["S"]).(pdfName); ok {
			estilo = s
		}
		if estilo == "D" {
			guiones = []float64{3}
			if _, hay := bs["D"]; hay {
				guiones = l.reales(bs["D"])
			}
		}
	} else if b, ok := l.d.resolver(ad["Border"]).(pdfArray); ok && len(b) >= 3 {
		grosor = comoReal(l.d.resolver(b[2]))
		if len(b) >= 4 {
			guiones = l.reales(b[3])
		}
	}
	return grosor, estilo, guionesDibujables(guiones)
}

// guionesDibujables deja fuera unos guiones que no se pueden dibujar (alguno
// negativo, o todos cero): con ellos, la línea es continua.
func guionesDibujables(guiones []float64) []float64 {
	suma := 0.0
	for _, g := range guiones {
		if g < 0 || math.IsNaN(g) || math.IsInf(g, 0) {
			return nil
		}
		suma += g
	}
	if suma <= 0 {
		return nil
	}
	return guiones
}

// aparienciaNormal saca /AP /N. Puede ser un flujo directo o un diccionario de
// estados (una casilla tiene /Off y /Yes); en ese caso manda /AS.
func (l *lienzo) aparienciaNormal(ad pdfDict) *pdfStream {
	ap, _ := l.d.resolver(ad["AP"]).(pdfDict)
	if ap == nil {
		return nil
	}
	switch v := l.d.resolver(ap["N"]).(type) {
	case *pdfStream:
		return v
	case pdfDict:
		if as, ok := l.d.resolver(ad["AS"]).(pdfName); ok {
			if st, ok := l.d.resolver(v[as]).(*pdfStream); ok {
				return st
			}
			return nil
		}
		// Sin /AS, un diccionario con un solo estado es inequívoco.
		if len(v) == 1 {
			for _, only := range v {
				if st, ok := l.d.resolver(only).(*pdfStream); ok {
					return st
				}
			}
		}
		// Con varios, el apagado, como PDFium y Poppler.
		st, _ := l.d.resolver(v["Off"]).(*pdfStream)
		return st
	}
	return nil
}

func (l *lienzo) rectangulo(o pdfObj) ([4]float64, bool) {
	arr, ok := l.d.resolver(o).(pdfArray)
	if !ok || len(arr) < 4 {
		return [4]float64{}, false
	}
	var v [4]float64
	for i := range 4 {
		v[i] = comoReal(l.d.resolver(arr[i]))
	}
	return [4]float64{
		math.Min(v[0], v[2]), math.Min(v[1], v[3]),
		math.Max(v[0], v[2]), math.Max(v[1], v[3]),
	}, true
}

// dibujarApariencia coloca el flujo de apariencia dentro de /Rect. El algoritmo
// es el del §12.5.5: se transforma la /BBox por la /Matrix, y el rectángulo que
// la envuelve se estira hasta encajar en /Rect. Saltarse este paso es el fallo
// clásico —el sello sale del tamaño equivocado o desplazado— porque casi
// siempre BBox y Rect miden distinto.
//
// Lo demás —la /Matrix, el recorte a la /BBox y el grupo de transparencia— es
// lo de cualquier formulario, y va por el mismo sitio. Sin el recorte, una
// apariencia de Scribus que pinta su fondo con «x y w h re f» en coordenadas de
// la página, fuera de su propia caja, tapaba de negro medio formulario
// (bug1669099.pdf de pdf.js).
func (l *lienzo) dibujarApariencia(ap *pdfStream, rect [4]float64, base matriz) {
	ajuste := matrizDeApariencia(l, ap, rect)
	// Una apariencia sin /Resources usa los de la página, como en PDFium.
	e := l.nuevaEjecucion(l.recursosPagina, l.estadoNuevo(ajuste.por(base)))
	e.formulario(ap)
	e.cerrarTexto()
}

func minimo(v []float64) float64 {
	m := v[0]
	for _, x := range v[1:] {
		if x < m {
			m = x
		}
	}
	return m
}

func maximo(v []float64) float64 {
	m := v[0]
	for _, x := range v[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

// refClave da una clave estable para cachear una fuente. Con referencia
// indirecta es el número de objeto; sin ella, no se cachea (devuelve "").
func refClave(o pdfObj) string {
	if r, ok := o.(pdfRef); ok {
		return strconv.Itoa(r.Num) + "_" + strconv.Itoa(r.Gen)
	}
	return ""
}
