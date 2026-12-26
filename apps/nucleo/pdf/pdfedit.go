// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Ola P5 de Sytue PDF: editar el CONTENIDO de un PDF ajeno — su texto, sus
// imágenes y sus capas.
//
// LO PRIMERO, PORQUE ES LO QUE MÁS DECEPCIONA SI SE DESCUBRE TARDE: un PDF no
// guarda párrafos. Guarda «pon estos glifos en estas coordenadas», y el
// documento que los generó ya no está. Eso significa que **no se puede reflujo**:
// si el texto nuevo es más largo que el viejo, no hay línea siguiente a la que
// empujar palabras, porque no hay «líneas», hay posiciones. Cualquier editor que
// prometa lo contrario está reconstruyendo párrafos por heurística y estropeando
// documentos.
//
// Lo que SÍ se puede hacer, y es lo que se hace aquí:
//
//   - **sustituir un fragmento de texto por otro** en su sitio, avisando de si
//     cabe. `Analizar` lo dice ANTES de tocar nada, que es la mitad del valor;
//   - **borrar** texto, dejando el hueco;
//   - **cambiar o quitar una imagen** por su identificador;
//   - **encender y apagar capas** (OCG), que en un plano es media herramienta.
//
// Y la regla que gobierna todo el fichero: la interfaz tiene que decir qué puede
// y qué no ANTES de que el usuario lo intente, no después de estropear un
// documento. Por eso `AnalizarEdicion` existe y devuelve avisos.
package pdf

import (
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// FragmentoEditable es un trozo de texto del documento con lo que hace falta
// para sustituirlo con criterio.
type FragmentoEditable struct {
	// ID identifica el fragmento dentro de su página: es el número de operador de
	// texto, contando desde 0. Es estable mientras no se edite la página.
	ID     int     `json:"id"`
	Pagina int     `json:"pagina"`
	Texto  string  `json:"texto"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Tamano float64 `json:"tamano"`
	// AnchoDisponible es lo que mide el fragmento en puntos. Es el presupuesto:
	// un texto nuevo más ancho que esto se saldrá sobre lo que haya al lado.
	AnchoDisponible float64 `json:"ancho_disponible"`
	// FuenteIncrustada avisa de que la fuente viene dentro del documento y puede
	// ser un SUBCONJUNTO: si solo trae los glifos que ya se usaban, escribir una
	// letra nueva no dibujará nada.
	FuenteIncrustada bool `json:"fuente_incrustada"`
	// Subconjunto es cierto cuando el nombre de la fuente lleva el prefijo de seis
	// letras y un «+» que marca un subconjunto (por ejemplo «ABCDEF+Arial»).
	Subconjunto bool `json:"subconjunto"`
	// LetrasDesconocidas: la fuente no dice qué carácter es cada código (sin
	// /ToUnicode ni codificación que lo diga). Se puede borrar, no reescribir.
	LetrasDesconocidas bool `json:"letras_desconocidas,omitempty"`
	// ordenVisual: los glifos avanzan hacia la derecha, y Texto se dio vuelto a orden
	// de lectura (fragmentoDe); lo nuevo se vuelve a orden visual al escribirlo.
	ordenVisual bool
	// escalaTm es la componente horizontal de la matriz de texto al empezar:
	// AnchoDisponible va en el espacio de la matriz, y Tc y las anchuras en el del
	// texto (anchoEnTexto).
	escalaTm float64
	// originales son los glifos que pinta, solo si lleva árabe: dicen si su primera
	// y su última letra se unían a las de otro fragmento (bordesDeUnion).
	originales []glifo
	// prefijoTJ es el desplazamiento con que empieza su TJ, antes del primer glifo
	// (`[215 (…)] TJ`), en milésimas como allí: se conserva al reescribir, y el
	// ajuste al hueco es para lo demás. pdfbox-layout coloca así cada trozo.
	prefijoTJ float64
	// fuente es la que lo pinta, la misma que encuentra la reescritura: las dos
	// pasadas comparten las fuentes del lienzo (reescribirTexto).
	fuente *fuentePDF
	// marca es el número de la marca con /ActualText en que va (marcaTexto.n), 0
	// si no va en ninguna, y actual su texto.
	marca  int
	actual string
	// deLaMarca: Texto es el /ActualText de la marca, que pinta este operador y
	// los de companeros (pdfeditmarcas.go). Al reescribirlo cambia también la marca.
	deLaMarca  bool
	companeros []int
	// subidaBase es el `Ts` de la línea cuando el primer operador de la marca va
	// subido o bajado (una marca diacrítica en pdfbox-layout).
	subidaBase     float64
	subidaDistinta bool
	// secuencia son los códigos del operador con los desplazamientos del TJ entre
	// ellos: de ahí se aprenden las sílabas que la página ya dibuja
	// (pdfeditsilabas.go). Solo dentro de una marca con /ActualText.
	secuencia []pasoTJ
	// huecoPalabra es el desplazamiento medio, en milésimas y con su signo como
	// en el TJ, de los huecos de palabra que abre entre sus glifos: pdfTeX no
	// escribe espacios, separa las palabras así (`[(Lorem)-447(ipsum)] TJ`). 0
	// si no tiene ninguno. Texto los da como espacios, y al reescribirlo vuelven
	// a ser huecos (escribirTramosConHuecos). huecosTJ es cuántos son.
	huecoPalabra float64
	huecosTJ     int
}

// anchoEnTexto es el hueco del fragmento en el espacio del texto, donde van las
// anchuras de los glifos y `Tc`: antes de `Tm` y de `Tz`. Con un `Tf 1` escalado
// por un `48 0 0 48 x y Tm` (lo habitual en InDesign), ajustar sin deshacer esa
// escala separaba las letras cuarenta y ocho veces de más.
func (f FragmentoEditable) anchoEnTexto(st estadoG) (float64, bool) {
	escala := math.Abs(f.escalaTm) * st.escalaH
	if f.AnchoDisponible <= 0 || escala <= 1e-9 {
		return 0, false
	}
	// El prefijo del TJ desplaza -prefijo/1000·Tfs antes del texto: no es suyo.
	if objetivo := f.AnchoDisponible/escala + f.prefijoTJ/1000*st.tamano; objetivo > 0 {
		return objetivo, true
	}
	return 0, false
}

// operadorTexto pinta un operando (`<…>`) con el prefijo del TJ original delante,
// o con Tj si no lo había; extra son milésimas más de desplazamiento.
func (f FragmentoEditable) operadorTexto(operando string, extra float64) string {
	if n := f.prefijoTJ + extra; n != 0 {
		return "[" + numPDFDecimales(n, 5) + " " + operando + "] TJ"
	}
	return operando + " Tj"
}

// operadorTJ es operadorTexto con el interior de un TJ (`<0102> 57 <03>`), que
// va siempre entre corchetes.
func (f FragmentoEditable) operadorTJ(contenido string, extra float64) string {
	if n := f.prefijoTJ + extra; n != 0 {
		return "[" + numPDFDecimales(n, 5) + " " + contenido + "] TJ"
	}
	return "[" + contenido + "] TJ"
}

// operadorConCola es operadorTexto con un desplazamiento DETRÁS, en milésimas:
// el hueco que deja un texto más corto, para que lo que siga en la línea empiece
// donde empezaba. Con enTJ, contenido es ya el interior de un TJ.
func (f FragmentoEditable) operadorConCola(contenido string, enTJ bool, cola float64) string {
	switch {
	case cola != 0:
		return f.operadorTJ(contenido+" "+numPDFDecimales(cola, 5), 0)
	case enTJ:
		return f.operadorTJ(contenido, 0)
	}
	return f.operadorTexto(contenido, 0)
}

// holguraDe es cuánto le sobra al texto nuevo (negativo: cuánto le falta) para
// ocupar el hueco del viejo, en el espacio del texto. Se mide como se pinta: con
// Tc detrás de cada glifo y Tw detrás de cada espacio de un byte. Sin contarlos,
// una línea con «1 Tc» empujaba once puntos lo que venía detrás. Dice false si
// el hueco no se puede medir.
func holguraDe(f FragmentoEditable, glifos []glifo, anchoNuevo float64, st estadoG) (float64, bool) {
	objetivo, medible := f.anchoEnTexto(st)
	if !medible {
		return 0, false
	}
	total := anchoNuevo
	for _, g := range glifos {
		total += st.espCar
		if g.esEspacioSimple {
			total += st.espPal
		}
	}
	holgura := objetivo - total
	if math.Abs(holgura) <= 1e-6*objetivo {
		holgura = 0
	}
	return holgura, true
}

// escribirAjustado escribe un texto de letras sueltas en el hueco del viejo.
// Si le falta sitio, se aprieta con Tc entre letras, que es lo único que no
// empuja lo que venga detrás; `AnalizarEdicion` avisa antes de apretar mucho.
// Si le sobra, las letras se quedan con su espaciado y el sobrante va al final
// —al principio en un texto de derecha a izquierda, que empieza a leerse por la
// derecha—: como al borrar, el hueco se queda. Antes también se repartía con Tc,
// y «Hola mundo» cambiado por «Hi» salía con una letra en cada punta.
func escribirAjustado(b *strings.Builder, f FragmentoEditable, operando string, glifos []glifo, anchoNuevo float64, st estadoG, aLaDerecha bool) {
	holgura, ok := holguraDe(f, glifos, anchoNuevo, st)
	n := len(glifos)
	switch {
	case !ok || holgura == 0 || st.tamano == 0:
		b.WriteString(f.operadorTexto(operando, 0))
	case holgura < 0 && n > 1:
		// Se devuelve el espaciado que había, no cero: el texto que sigue lo usa.
		b.WriteString(numPDFDecimales(st.espCar+holgura/float64(n), 5) + " Tc " + f.operadorTexto(operando, 0) +
			" " + numPDF(st.espCar) + " Tc")
	case holgura > 0 && aLaDerecha:
		b.WriteString(f.operadorTexto(operando, -holgura*1000/st.tamano))
	default:
		b.WriteString(f.operadorConCola(operando, false, -holgura*1000/st.tamano))
	}
	b.WriteString("\n")
}

// ErrLetrasDesconocidas es reescribir un texto cuya fuente no dice qué letras
// usa: antes salía «la fuente no tiene la letra «​»», con un carácter invisible
// que nadie entendía (85 casos en el corpus).
var ErrLetrasDesconocidas = errors.New("pdf: la fuente de ese texto no dice qué letras usa, así que no se puede reescribir")

// CapaDocumento es un grupo de contenido opcional (OCG), que es como un PDF
// guarda las capas de un plano o los idiomas de un manual.
type CapaDocumento struct {
	// ID es el número de objeto del OCG, que es lo que se usa para encenderlo.
	ID      int    `json:"id"`
	Nombre  string `json:"nombre"`
	Visible bool   `json:"visible"`
	// Nivel es lo hondo que cuelga de otras en el panel, y Grupo, el título que la abarca.
	Nivel int    `json:"nivel,omitempty"`
	Grupo string `json:"grupo,omitempty"`
	// Bloqueada: quien la hizo no quiere que se encienda ni se apague.
	Bloqueada bool `json:"bloqueada,omitempty"`
	// Sube y Baja dicen si se puede mover en la lista (MoverCapaPDF).
	Sube bool `json:"sube,omitempty"`
	Baja bool `json:"baja,omitempty"`
}

// AnalisisEdicion es lo que se le enseña al usuario ANTES de dejarle editar.
type AnalisisEdicion struct {
	Fragmentos []FragmentoEditable `json:"fragmentos"`
	// Imagenes es cuántas se ven en la página; cuáles, en ImagenesDeLaPagina.
	Imagenes int             `json:"num_imagenes"`
	Capas    []CapaDocumento `json:"capas"`
	// Avisos son los límites que aplican a ESTE documento, en cristiano.
	Avisos []string `json:"avisos"`
}

// maxFragmentosPorPagina acota el análisis: una página con cien mil operadores
// de texto existe (un mapa vectorizado) y listarlos todos no ayuda a nadie.
const maxFragmentosPorPagina = 4000

// AnalizarEdicion mira qué se puede editar de una página y con qué límites.
func (d *PDFDoc) AnalizarEdicion(pagina int) (AnalisisEdicion, error) {
	var out AnalisisEdicion
	p, err := d.Pagina(pagina)
	if err != nil {
		return out, err
	}
	contenido, err := d.contenidoDePagina(p)
	if err != nil {
		return out, err
	}

	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	out.Fragmentos = l.fragmentosEditables(contenido, recursos, pagina)
	out.Fragmentos = append(out.Fragmentos, l.fragmentosDeXObjects(contenido, recursos, pagina, maxFragmentosPorPagina-len(out.Fragmentos))...)
	imagenes := d.objetosColocados(p, contenido, pagina, false)
	out.Imagenes = len(imagenes)
	out.Capas = d.CapasDelDocumento()

	if len(out.Fragmentos) == 0 {
		out.Avisos = append(out.Avisos, "avisoSinTexto")
	}
	for _, f := range out.Fragmentos {
		if f.Subconjunto {
			// Es el aviso que más importa: con una fuente en subconjunto, escribir
			// una letra que el documento no usaba no dibuja NADA.
			out.Avisos = append(out.Avisos, "avisoSubconjunto")
			break
		}
	}
	for _, im := range imagenes {
		if !l.sePuedePintar(im.st) {
			// El render deja un recuadro gris en su sitio —no finge que ahí no hay
			// nada—, pero un gris sin explicación se lee como un defecto del
			// documento. Decir qué formato es convierte «esto está roto» en «esto
			// no lo sé pintar», que es la verdad y además dice qué hacer:
			// convertir la imagen fuera y volver.
			out.Avisos = append(out.Avisos, "avisoImagenSinPintar")
			break
		}
	}
	out.Avisos = append(out.Avisos, "avisoSinReflujo")
	return out, nil
}

/*
sePuedePintar dice si el render sacará algo de esta imagen.

Se comprueba INTENTÁNDOLO y no mirando el nombre del filtro. Antes bastaba el
nombre porque JPEG 2000 no se pintaba nunca; ahora sí se pinta, pero no
cualquiera —hay ficheros con varios tiles o con estilos de code-block que este
decodificador rechaza a propósito en vez de adivinar—. Preguntar por el nombre
diría que sí y dejaría el recuadro gris sin explicación.

Solo se intenta con JPEG 2000: los demás formatos, o los pinta el navegador, o
ya se decodifican enteros.
*/
func (l *lienzo) sePuedePintar(st *pdfStream) bool {
	if !slices.Contains(l.d.listaDeNombres(st.Dict["Filter"]), "JPXDecode") {
		return true
	}
	datos, err := l.d.datosDeFlujo(st)
	if err != nil {
		return false
	}
	_, _, _, err = DecodificarJPX(datos)
	return err == nil
}

// fragmentosEditables recorre el flujo y anota cada operador de texto con su
// posición, su anchura y qué fuente lo pinta.
func (l *lienzo) fragmentosEditables(contenido []byte, recursos pdfDict, pagina int) []FragmentoEditable {
	return fundirOperadores(l.operadoresDeTexto(contenido, recursos, pagina))
}

// operadoresDeTexto son los operadores de texto del flujo, cada uno con su
// fragmento y lo que hace falta para juntarlo con los de al lado.
func (l *lienzo) operadoresDeTexto(contenido []byte, recursos pdfDict, pagina int) []opTexto {
	var ops []opTexto
	e := l.nuevaEjecucion(recursos, estadoInicial(identidad))

	lx := &pdfLexer{buf: contenido}
	var operandos []pdfObj
	indice, n := 0, 0
	posicionado := true
	tramoMarcado := 0
	// Los números desde idEnXObject son de los XObjects (pdfeditxobject.go).
	for n < maxFragmentosPorPagina && indice < idEnXObject {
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
			continue
		}
		op := lx.operador()
		if op == "" {
			lx.pos++
			continue
		}
		if op == "BI" {
			e.saltarImagenEnLinea(lx)
			operandos = operandos[:0]
			continue
		}

		esTexto := op == "Tj" || op == "TJ" || op == "'" || op == `"`
		if esTexto {
			antesDeMostrar := e.dondeEmpiezaAPintar(op)
			e.aplicar(op, operandos)
			f, ok := e.fragmentoDe(operandos, op, antesDeMostrar, indice, pagina)
			ops = append(ops, opTexto{
				f: f, hay: ok, posicionado: posicionado || op == "'" || op == `"`,
				antes: antesDeMostrar, despues: e.tm, tamano: e.estado.tamano, subida: e.estado.subida, escalaH: e.estado.escalaH,
				aprieta: e.estado.aprietaEnEm(),
				ctm:     e.estado.ctm, relleno: e.estado.relleno, trazo: e.estado.trazo, modo: e.estado.modoRender,
				tramoMarcado: tramoMarcado,
			})
			if ok {
				n++
			}
			posicionado = false
			indice++
		} else {
			switch op {
			case "BT", "ET", "Tm", "Td", "TD", "T*":
				posicionado = true
			case "BDC", "BMC", "EMC":
				tramoMarcado++
			}
			e.aplicar(op, operandos)
		}
		operandos = operandos[:0]
	}
	return ops
}

// glifosDelOperador lee lo que pinta un operador de texto: sus glifos, la
// secuencia de códigos con los desplazamientos del TJ entre ellos, y el
// desplazamiento con que empieza, antes del primer glifo.
func (e *ejecucion) glifosDelOperador(f *fuentePDF, operandos []pdfObj, op string) ([]glifo, []pasoTJ, float64) {
	var glifos []glifo
	var secuencia []pasoTJ
	recoger := func(s pdfString) {
		for _, g := range f.decodificar(s) {
			glifos = append(glifos, g)
			secuencia = append(secuencia, pasoTJ{codigo: g.bruto})
		}
	}
	if op != "TJ" {
		recoger(ultimaCadena(operandos))
		return glifos, secuencia, 0
	}
	prefijo := 0.0
	if len(operandos) == 0 {
		return nil, nil, 0
	}
	arr, _ := e.l.d.resolver(operandos[len(operandos)-1]).(pdfArray)
	for _, el := range arr {
		switch v := el.(type) {
		case pdfString:
			recoger(v)
		case int64, float64:
			if len(secuencia) == 0 {
				prefijo += comoReal(v)
			} else {
				secuencia[len(secuencia)-1].tras += comoReal(v)
			}
		}
	}
	return glifos, secuencia, prefijo
}

// dondeEmpiezaAPintar es la matriz de texto con que empieza a pintar el
// operador op, antes de aplicarlo. `'` y `"` saltan antes de línea, así que lo
// que pintan empieza en la siguiente: tomarla de antes del salto ponía cada
// línea detrás de la anterior, con un hueco de un par de puntos, y cambiar una
// palabra apretaba la línea entera hasta montar unas letras sobre otras.
func (e *ejecucion) dondeEmpiezaAPintar(op string) matriz {
	if op == "'" || op == `"` {
		return matriz{1, 0, 0, 1, 0, -e.estado.interlineado}.por(e.tlm)
	}
	return e.tm
}

// fragmentoDe describe el trozo que acaba de pintarse.
func (e *ejecucion) fragmentoDe(operandos []pdfObj, op string, tmAntes matriz, indice, pagina int) (FragmentoEditable, bool) {
	f := e.estado.fuente
	if f == nil {
		f = fuenteDeReserva()
	}
	m := e.marcaConTexto()
	glifos, secuencia, prefijo := e.glifosDelOperador(f, operandos, op)

	// La anchura es cuánto avanzó la matriz de texto al pintarlo.
	ancho := e.tm[4] - tmAntes[4]
	// Lo normal es que avance hacia la derecha, y entonces los glifos van en orden
	// visual: un texto de derecha a izquierda (hebreo, árabe) se da en orden de
	// lectura, que es como se escribe en el cuadro, y sustitucionDeTexto lo vuelve
	// a poner en orden visual. Sin esto el cuadro enseñaba «םולש» por «שלום».
	visual := ancho >= 0
	escrito, huecoPalabra, huecos := textoConHuecosDeTJ(f, glifos, secuencia, e.estado.aprietaEnEm(), visual)
	if necesitaModelado(escrito) || necesitaSilabas(escrito) {
		// El árabe y las escrituras índicas se reescriben letra a letra con sus
		// formas y sus sílabas, que no saben de huecos: siguen como estaban.
		escrito, huecoPalabra, huecos = textoConHuecosDeTJ(f, glifos, nil, 0, visual)
	}
	if visual {
		escrito = ordenLogico(escrito)
	}
	// Las formas de presentación árabes se editan como letras.
	escrito = deLaPresentacion(escrito)
	var originales []glifo
	if necesitaModelado(escrito) || (m != nil && necesitaModelado(m.actual)) {
		originales = glifos // para saber si sus bordes se unían a otro fragmento
	}
	if ancho < 0 {
		ancho = -ancho
		prefijo = 0 // hacia la izquierda: el hueco no se sabe repartir, como antes
	}
	fr := FragmentoEditable{
		ID:                 indice,
		Pagina:             pagina,
		Texto:              escrito,
		ordenVisual:        visual,
		escalaTm:           tmAntes[0],
		originales:         originales,
		prefijoTJ:          prefijo,
		huecoPalabra:       huecoPalabra,
		huecosTJ:           huecos,
		fuente:             f,
		X:                  tmAntes[4],
		Y:                  tmAntes[5],
		Tamano:             e.estado.tamano,
		AnchoDisponible:    ancho,
		FuenteIncrustada:   f.incrustada(),
		Subconjunto:        f.subconjunto,
		LetrasDesconocidas: strings.Contains(escrito, "\u200b"),
	}
	if m != nil {
		fr.marca, fr.actual = m.n, m.actual
	}
	if (m != nil && necesitaSilabas(m.actual)) || (m == nil && necesitaSilabas(escrito)) {
		fr.secuencia = secuencia
	}
	// Uno sin texto propio cuenta igual dentro de una marca: su texto puede ser
	// el de la marca (fragmentosEditables).
	return fr, strings.TrimSpace(escrito) != ""
}

// aprietaEnEm es lo que un espaciado negativo entre letras (Tc) echa atrás a la siguiente: el
// hueco que solo lo deshace no separa palabras.
func (s *estadoG) aprietaEnEm() float64 {
	if s.tamano == 0 {
		return 0
	}
	return min(0, s.espCar) / math.Abs(s.tamano)
}

// textoConHuecosDeTJ junta el texto de los glifos de un operador poniendo un
// espacio en cada hueco de palabra que su TJ abre entre dos de ellos, con el
// umbral con que lo hace el texto de la página (emEspacioFragmento), y devuelve
// el desplazamiento medio de esos huecos y cuántos son. Sin secuencia, solo
// junta.
func textoConHuecosDeTJ(f *fuentePDF, glifos []glifo, secuencia []pasoTJ, aprieta float64, visual bool) (string, float64, int) {
	var texto strings.Builder
	suma, n := 0.0, 0
	for i, g := range glifos {
		texto.WriteString(textoDeGlifo(g.texto, visual))
		if !visual || f.vertical || i+1 >= len(glifos) || i >= len(secuencia) {
			continue
		}
		tras := secuencia[i].tras
		siguiente := glifos[i+1].texto
		if -tras/1000+aprieta > emEspacioFragmento && !strings.HasSuffix(g.texto, " ") && !strings.HasPrefix(siguiente, " ") &&
			!sinEspaciosEntrePalabras(g.texto) && !sinEspaciosEntrePalabras(siguiente) {
			texto.WriteByte(' ')
			suma += tras
			n++
		}
	}
	if n == 0 {
		return texto.String(), 0, 0
	}
	return texto.String(), suma / float64(n), n
}

// --- Sustituir texto ---------------------------------------------------------

// CambioDeTexto pide sustituir un fragmento por otro texto.
type CambioDeTexto struct {
	Pagina int    `json:"pagina"`
	ID     int    `json:"id"`
	Nuevo  string `json:"nuevo"`
}

// EditarTextoPDF sustituye los fragmentos indicados.
//
// Se reescribe el flujo de contenido de la página cambiando SOLO la cadena de
// esos operadores y ajustando su espaciado para que el texto nuevo ocupe lo
// mismo que el viejo. Todo lo demás del flujo se copia byte a byte: es lo que
// evita que editar una palabra mueva una tabla tres páginas más allá.
//
// Una letra que la fuente del texto no tiene se escribe ampliando esa fuente o
// con otra de sustitución (pdfeditfuente.go); editarTexto dice cuántas.
func EditarTextoPDF(doc *PDFDoc, cambios []CambioDeTexto) ([]byte, error) {
	salida, _, err := editarTexto(doc, cambios)
	return salida, err
}

// paginaReescrita es el flujo nuevo de una página y las fuentes que añade, y
// los XObjects suyos que se reescriben. contenido es nil si su texto no cambia.
type paginaReescrita struct {
	contenido []byte
	usos      map[pdfName]destinoFuente
	recursos  pdfDict
	xobjetos  xobjetosDePagina
}

func editarTexto(doc *PDFDoc, cambios []CambioDeTexto) ([]byte, informeEdicion, error) {
	if len(cambios) == 0 {
		return nil, informeEdicion{}, fmt.Errorf("pdf: no se ha indicado ningún cambio")
	}
	porPagina := map[int]map[int]string{}
	for _, c := range cambios {
		if c.Pagina < 0 || c.Pagina >= doc.NumPaginas() {
			return nil, informeEdicion{}, fmt.Errorf("pdf: la página %d no existe", c.Pagina+1)
		}
		if porPagina[c.Pagina] == nil {
			porPagina[c.Pagina] = map[int]string{}
		}
		porPagina[c.Pagina][c.ID] = c.Nuevo
	}

	// Primero se reescriben los flujos, y después se ensambla: las fuentes que la
	// edición añade se escriben una vez para todo el documento y cada página
	// tiene que saber su número antes de copiarse.
	ed := nuevoEditorFuentes(doc)
	reescritas := map[int]paginaReescrita{}
	for i := 0; i < doc.NumPaginas(); i++ {
		if len(porPagina[i]) == 0 {
			continue
		}
		r, err := reescribirPagina(doc, i, porPagina[i], ed)
		if err != nil {
			return nil, informeEdicion{}, err
		}
		reescritas[i] = r
	}

	e := NuevoEnsambladorPDF()
	nums, err := ed.escribir(e)
	if err != nil {
		return nil, informeEdicion{}, err
	}
	for i := 0; i < doc.NumPaginas(); i++ {
		r, ok := reescritas[i]
		if !ok {
			if err := e.AnadirPagina(doc, i, 0); err != nil {
				return nil, informeEdicion{}, err
			}
			continue
		}
		opts := opcionesPagina{contenido: r.contenido}
		if len(r.xobjetos.reescritos) > 0 {
			opts.recursos = e.recursosConXObjects(doc, r.recursos, r.xobjetos, ed, nums, r.usos)
		}
		if err := e.anadirPagina(doc, i, 0, opts); err != nil {
			return nil, informeEdicion{}, err
		}
		ed.colgar(e, r.usos, nums)
	}
	e.ConservarFormulario(doc)
	salida, err := e.Bytes()
	return salida, ed.informe, err
}

func reescribirPagina(doc *PDFDoc, i int, nuevos map[int]string, ed *editorFuentes) (paginaReescrita, error) {
	p, err := doc.Pagina(i)
	if err != nil {
		return paginaReescrita{}, err
	}
	contenido, err := doc.contenidoDePagina(p)
	if err != nil {
		return paginaReescrita{}, err
	}
	recursos, _ := doc.resolver(p.dict["Resources"]).(pdfDict)
	r := paginaReescrita{recursos: recursos, usos: map[pdfName]destinoFuente{}}
	propios, deXObjects := repartirPorXObject(nuevos)
	if len(propios) > 0 {
		ctx := &contextoFuente{ed: ed, pagina: i}
		reescrito, tocados, err := reescribirTexto(doc, contenido, recursos, propios, ctx)
		if err != nil {
			return paginaReescrita{}, fmt.Errorf("pdf: página %d: %w", i+1, err)
		}
		if tocados == 0 {
			return paginaReescrita{}, fmt.Errorf("pdf: en la página %d no se encontró el texto a cambiar", i+1)
		}
		r.contenido = reescrito
		maps.Copy(r.usos, ctx.usos)
	}
	if len(deXObjects) > 0 {
		if r.xobjetos, err = reescribirXObjects(doc, i, contenido, recursos, deXObjects, ed); err != nil {
			return paginaReescrita{}, err
		}
	}
	return r, nil
}

// seguidorDeFuente lleva el NOMBRE con que el flujo seleccionó la fuente vigente
// (`/F1 12 Tf`), que el estado gráfico no guarda: para escribir unas letras con
// otra fuente hay que volver a poner esta detrás. `q`/`Q` lo apilan como el resto
// del estado; un `gs` que trae su propia /Font lo deja en «no se sabe».
type seguidorDeFuente struct {
	nombre pdfName
	pila   []pdfName
}

func (s *seguidorDeFuente) aplicar(doc *PDFDoc, recursos pdfDict, op string, operandos []pdfObj) {
	switch op {
	case "Tf":
		// Sin nombre delante del cuerpo se pinta con la de reserva, que no
		// tiene nombre que volver a poner (ejecucion.operador).
		s.nombre = ""
		if len(operandos) >= 2 {
			s.nombre, _ = operandos[len(operandos)-2].(pdfName)
		}
	case "q":
		s.pila = append(s.pila, s.nombre)
	case "Q":
		if n := len(s.pila); n > 0 {
			s.nombre, s.pila = s.pila[n-1], s.pila[:n-1]
		}
	case "gs":
		if len(operandos) == 0 {
			return
		}
		nombre, _ := operandos[len(operandos)-1].(pdfName)
		cat, _ := doc.resolver(recursos["ExtGState"]).(pdfDict)
		if egs, _ := doc.resolver(cat[nombre]).(pdfDict); egs != nil && egs["Font"] != nil {
			s.nombre = ""
		}
	}
}

// reescribirTexto copia el flujo cambiando las cadenas de los operadores
// indicados. Devuelve cuántos se cambiaron de verdad.
func reescribirTexto(doc *PDFDoc, contenido []byte, recursos pdfDict, nuevos map[int]string, ctx *contextoFuente) ([]byte, int, error) {
	l := &lienzo{d: doc, fuentes: map[string]*fuentePDF{}}
	e := l.nuevaEjecucion(recursos, estadoInicial(identidad))
	ctx.recursos = recursos
	for _, nuevo := range nuevos {
		if necesitaModelado(nuevo) {
			ctx.formas = l.aprenderFormas(contenido, recursos)
			break
		}
	}
	// Los fragmentos como los ve AnalizarEdicion: con las marcas /ActualText
	// juntas (pdfeditmarcas.go). Comparte las fuentes, como aprenderFormas.
	previos := (&lienzo{d: doc, fuentes: l.fuentes}).fragmentosEditables(contenido, recursos, 0)
	for _, nuevo := range nuevos {
		if necesitaSilabas(nuevo) {
			ctx.silabas = aprenderSilabas(previos)
			break
		}
	}
	r := &reescritor{doc: doc, contenido: contenido, recursos: recursos, nuevos: nuevos, plan: planearMarcas(previos, nuevos), ctx: ctx, e: e}

	lx := &pdfLexer{buf: contenido}
	var operandos []pdfObj
	var inicios []int
	indice := 0
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			break
		}
		if empiezaOperando(lx.buf[lx.pos]) {
			antes := lx.pos
			o, err := doc.parsearObjeto(lx)
			if err != nil || lx.pos == antes {
				lx.pos = antes + 1
				continue
			}
			operandos = append(operandos, o)
			inicios = append(inicios, antes)
			continue
		}
		inicioOp := lx.pos
		op := lx.operador()
		if op == "" {
			lx.pos++
			continue
		}
		if op == "BI" {
			// Sus bytes se copian tal cual con lo que va detrás; aquí solo se saltan,
			// igual que en fragmentosEditables, para que los números coincidan.
			e.saltarImagenEnLinea(lx)
			operandos, inicios = operandos[:0], inicios[:0]
			continue
		}
		if op == "Tj" || op == "TJ" || op == "'" || op == `"` {
			if err := r.operadorDeTexto(op, operandos, inicioOperandosTexto(inicios, r.copiadoHasta, inicioOp, op), lx.pos, indice); err != nil {
				return nil, 0, err
			}
			// Se cuenta CADA operador de texto, como fragmentosEditables: si solo
			// se contaran los que dan fragmento, un `() Tj` vacío delante
			// desplazaba los números y se cambiaba otro texto, o ninguno («no se
			// encontró el texto»).
			indice++
		} else {
			r.otroOperador(op, operandos, inicios, lx.pos)
		}
		operandos = operandos[:0]
		inicios = inicios[:0]
	}
	r.out = append(r.out, contenido[r.copiadoHasta:]...)
	return r.out, r.tocados, nil
}

// reescritor es una pasada de reescribirTexto: el intérprete, lo que hay que
// cambiar y el flujo nuevo, que se copia del original hasta copiadoHasta.
type reescritor struct {
	doc          *PDFDoc
	contenido    []byte
	recursos     pdfDict
	nuevos       map[int]string
	plan         planMarcas
	ctx          *contextoFuente
	e            *ejecucion
	fuente       seguidorDeFuente
	out          []byte
	copiadoHasta int
	tocados      int
}

// cambiar copia el original hasta desde y pone texto en lugar de lo que va
// de desde a hasta.
func (r *reescritor) cambiar(desde, hasta int, texto string) {
	r.out = append(r.out, r.contenido[r.copiadoHasta:max(r.copiadoHasta, desde)]...)
	r.out = append(r.out, texto...)
	r.copiadoHasta = hasta
}

func (r *reescritor) otroOperador(op string, operandos []pdfObj, inicios []int, fin int) {
	abiertas := len(r.e.marcas)
	r.e.aplicar(op, operandos)
	r.fuente.aplicar(r.doc, r.recursos, op, operandos)
	if op == "BDC" && len(r.e.marcas) > abiertas && len(inicios) > 0 {
		if marca, ok := r.plan.marcaReescrita(r.e, operandos); ok {
			r.cambiar(inicios[0], fin, marca)
		}
	}
}

// operadorDeTexto pinta el operador y decide qué va en su lugar: él mismo, el
// texto nuevo, o nada si acompañaba a una marca reescrita.
func (r *reescritor) operadorDeTexto(op string, operandos []pdfObj, inicio, fin, indice int) error {
	antesDeMostrar := r.e.dondeEmpiezaAPintar(op)
	r.e.aplicar(op, operandos)
	f, ok := r.e.fragmentoDe(operandos, op, antesDeMostrar, indice, 0)
	if previo, hay := r.plan.porID[indice]; hay {
		f, ok = previo, true
	}
	nuevo, hay := r.nuevos[indice]
	switch {
	case r.plan.vaciar[indice]:
		// Pintaba parte de una marca cuyo texto ya va entero en su primer
		// operador (fragmentoDeMarca).
		vacio, _ := sustitucionDeTexto("", f, r.e.estado, op, r.ctx)
		r.cambiar(inicio, fin, vacio)
	case !ok || !hay:
	case nuevo == f.Texto:
		// Lo que no cambia se queda como estaba, byte a byte: reescribirlo
		// perdería el kerning y los desplazamientos de su TJ.
		r.tocados++
	default:
		r.ctx.nombre = r.fuente.nombre
		sust, err := sustitucionDeTexto(nuevo, f, r.e.estado, op, r.ctx)
		if err != nil {
			return err
		}
		if f.subidaDistinta {
			sust = "\n" + numPDF(f.subidaBase) + " Ts" + sust + numPDF(r.e.estado.subida) + " Ts\n"
		}
		r.cambiar(inicio, fin, sust)
		r.tocados++
	}
	return nil
}

// saltoDelOperador: `'` y `"` saltan de línea antes de pintar; el Tj que los
// sustituye no, así que el salto (y los espaciados de `"`) se escriben aparte.
func saltoDelOperador(op string, st estadoG) string {
	switch op {
	case "'":
		return "T* "
	case `"`:
		return numPDF(st.espPal) + " Tw " + numPDF(st.espCar) + " Tc T* "
	}
	return ""
}

// inicioOperandosTexto devuelve la posición donde empieza el primer operando de
// un operador de texto, tomada del propio lexer al leer cada operando.
// Retroceder byte a byte desde el operador tropezaba con paréntesis escapados
// «\(» dentro de la cadena y dejaba un prefijo sin cerrar (BOE y issue14497).
func inicioOperandosTexto(inicios []int, copiadoHasta, inicioOp int, op string) int {
	inicio := inicioOp
	n := 1
	if op == `"` {
		n = 3 // `aw ac (cadena) "`: los dos números también son suyos.
	}
	if len(inicios) > 0 {
		inicio = inicios[max(0, len(inicios)-n)]
	}
	return max(copiadoHasta, inicio)
}

// sustitucionDeTexto escribe el operador nuevo. El texto se ajusta al ANCHO del
// original con espaciado entre caracteres (`Tc`), que es la única forma de no
// desplazar lo que venga detrás en la misma línea.
//
// La cadena se escribe en la codificación DE LA FUENTE, no en WinAnsi: en una
// fuente compuesta cada letra son dos bytes, y en un subconjunto cada código
// es el que el generador quiso. Escribir WinAnsi ahí pintaba otros glifos, o
// ninguno (medido con scripts/certipdf-compat). Si la fuente no tiene alguna
// letra, se amplía o se sustituye por otra (pdfeditfuente.go), y si ni eso se
// puede, se dice por qué en vez de escribir algo que no se va a ver.
func sustitucionDeTexto(nuevo string, f FragmentoEditable, st estadoG, op string, ctx *contextoFuente) (string, error) {
	// Separador delante: un flujo compacto puede traer el operador anterior
	// pegado a la cadena («/F1 9 Tf(abc)Tj»), y sin él lo nuevo se le uniría.
	var b strings.Builder
	b.WriteString("\n" + saltoDelOperador(op, st))
	logico := nuevo
	if f.ordenVisual {
		// El cuadro da el texto en orden de lectura (fragmentoDe), y la cadena se
		// pinta de izquierda a derecha: lo de derecha a izquierda vuelve a orden
		// visual. ordenLogico es su propia inversa.
		nuevo = ordenLogico(nuevo)
	}
	if nuevo == "" {
		// Borrar: se emite una cadena vacía. El hueco se queda, que es honesto —el
		// contenido de al lado NO se mueve, porque en un PDF no hay reflujo.
		b.WriteString("() Tj\n")
		return b.String(), nil
	}
	fuente := st.fuente
	if fuente == nil {
		fuente = fuenteDeReserva()
	}
	if hecho, err := ctx.escribirPorTramos(&b, nuevo, logico, f, st, fuente); hecho || err != nil {
		return b.String(), err
	}
	var cadena pdfString
	var err error
	if necesitaModelado(logico) {
		// El árabe se modela: cada letra con el glifo de la forma que le toca, y en
		// orden visual. Sin cambiar de fuente (motivoDerechaUnida).
		if cadena, err = ctx.codificarArabe(logico, f, fuente); err != nil {
			return "", err
		}
	} else if cadena, err = fuente.codificar(nuevo); err != nil {
		if errors.Is(err, ErrLetrasDesconocidas) || ctx == nil {
			return "", err
		}
		// Solo aquí cambia algo: una edición con letras que la fuente sí tiene
		// sigue el camino de siempre, byte a byte.
		ts, errTramos := ctx.tramos(nuevo, fuente, st)
		if errTramos != nil {
			return "", errTramos
		}
		escribirTramos(&b, ts, f, st, ctx.nombre, f.ordenVisual && mandaRTL(logico))
		return b.String(), nil
	}

	// Anchura del texto nuevo con las métricas de la fuente vigente.
	anchoNuevo := 0.0
	glifos := fuente.decodificar(cadena)
	for _, g := range glifos {
		anchoNuevo += g.ancho / 1000 * st.tamano
	}
	operando := "<" + hex.EncodeToString(cadena) + ">"
	if necesitaModelado(logico) {
		escribirUnida(&b, f, operando, false, glifos, anchoNuevo, st, f.ordenVisual && mandaRTL(logico))
		return b.String(), nil
	}
	escribirAjustado(&b, f, operando, glifos, anchoNuevo, st, f.ordenVisual && mandaRTL(logico))
	return b.String(), nil
}

// --- Capas (OCG) -------------------------------------------------------------

// CapasDelDocumento lista los grupos de contenido opcional con su estado, en el orden del panel
// de capas (/Order) y detrás las que no están en él.
func (d *PDFDoc) CapasDelDocumento() []CapaDocumento {
	props := d.capas()
	if props == nil {
		return nil
	}
	// Lo mismo que se pinta: /BaseState, /ON, /OFF y /AS.
	apagadas := d.ocgApagados()
	def, _ := d.resolver(props["D"]).(pdfDict)
	bloqueadas := arrayResuelto(d, def["Locked"])
	todas := arrayResuelto(d, props["OCGs"])
	out := make([]CapaDocumento, 0, len(todas))
	for _, l := range d.ordenDeCapas(d.panelDeCapas(def)) {
		g, ok := d.resolver(pdfRef{Num: l.num}).(pdfDict)
		if !ok || !slices.ContainsFunc(todas, func(x pdfObj) bool { return numDeRef(x) == l.num }) {
			continue
		}
		nombre, _ := d.resolver(g["Name"]).(pdfString)
		out = append(out, CapaDocumento{
			ID: l.num, Nombre: decodificarTextoPDF(nombre), Visible: !apagadas[l.num],
			Nivel: l.nivel, Grupo: l.grupo, Sube: l.sube, Baja: l.baja,
			Bloqueada: slices.ContainsFunc(bloqueadas, func(x pdfObj) bool { return numDeRef(x) == l.num }),
		})
	}
	return out
}

// CambiarCapasPDF enciende y apaga capas. `visibles` son los identificadores que
// quedan encendidos; el resto se apagan.
//
// Se cambia la configuración por DEFECTO del documento (/OCProperties /D /OFF),
// que es lo que lee cualquier visor al abrirlo, y nada más: el orden de la lista, los
// grupos y las bloqueadas siguen. El contenido de las capas apagadas SIGUE dentro del
// fichero: apagar una capa no es censurar, y quien necesite lo segundo tiene la redacción.
//
// Va anexado; una certificación no lo admite, y se pregunta.
func CambiarCapasPDF(doc *PDFDoc, visibles []int) ([]byte, error) {
	capas := doc.CapasDelDocumento()
	if len(capas) == 0 {
		return nil, fmt.Errorf("pdf: este documento no tiene capas")
	}
	encendidas := make([]bool, len(capas))
	for i, c := range capas {
		encendidas[i] = slices.Contains(visibles, c.ID)
	}
	sano, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return sano.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return d.anexarCapas(encendidas) })
}

// anexarCapas enciende y apaga las capas por su puesto en CapasDelDocumento.
func (d *PDFDoc) anexarCapas(encendidas []bool) ([]byte, error) {
	if d.conservaFirmas() {
		if err := admiteAnexo(d, anexoOtro); err != nil {
			return nil, err
		}
	}
	e, err := nuevoAnexo(d)
	if err != nil {
		return nil, err
	}
	capas := d.CapasDelDocumento()
	if len(capas) != len(encendidas) {
		return nil, fmt.Errorf("%w: no se encuentran las capas", ErrInvalidaFirmas)
	}
	apagadas := pdfArray{}
	for i, c := range capas {
		if !encendidas[i] {
			apagadas = append(apagadas, pdfRef{Num: c.ID})
		}
	}
	cambiados, err := d.cambiarConfiguracionDeCapas(func(def pdfDict) error {
		def["OFF"] = apagadas
		delete(def, "ON")
		delete(def, "BaseState")
		// Lo que decide al ver el documento se quita: volvería a esconder lo encendido.
		if auto := arrayResuelto(d, def["AS"]); len(auto) > 0 {
			def["AS"] = slices.DeleteFunc(auto, func(o pdfObj) bool {
				uso, _ := d.resolver(o).(pdfDict)
				cuando, _ := d.resolver(uso["Event"]).(pdfName)
				return cuando == "View"
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return anexar(d, e, cambiados)
}
