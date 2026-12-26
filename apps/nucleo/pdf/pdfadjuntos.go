// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Ficheros adjuntos dentro del PDF (§7.11.4).
//
// Un PDF puede llevar otros ficheros dentro: el XML de una factura electrónica
// —que es como funcionan Factur-X y ZUGFeRD—, la hoja de cálculo de la que sale
// una tabla, o el original de un informe convertido. Sin panel de adjuntos esos
// ficheros son invisibles: están en el documento, ocupan su tamaño y nadie
// puede sacarlos.
//
// Viven en dos sitios y hay que mirar los dos: el árbol de nombres
// `/Root /Names /EmbeddedFiles` (lo normal) y las anotaciones `/FileAttachment`
// de cada página, que es como los pega Acrobat cuando se arrastra un fichero
// sobre una página.
package pdf

import (
	"fmt"
	"strconv"
	"strings"
)

// Adjunto describe un fichero incrustado, sin su contenido.
type Adjunto struct {
	// Nombre es el del fichero tal y como lo declara el documento, ya saneado:
	// puede traer rutas y es de donde saldría un «../» al guardarlo.
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion,omitempty"`
	TamanoBytes int    `json:"tamano_bytes"`
	// Tipo es el MIME que DECLARA el documento. Es informativo y no se usa para
	// servir el fichero: ver ExtraerAdjunto.
	Tipo string `json:"tipo,omitempty"`
	// Pagina es donde está pegado si vino de una anotación; -1 si cuelga del
	// documento entero, que es lo normal en una factura electrónica.
	Pagina int `json:"pagina"`
	// Carpeta y Valores solo los tiene un Portfolio (pdfportfolio.go): la ruta de
	// la carpeta donde va, «» en la raíz, y lo que dice de él cada columna, por su
	// clave en Portfolio.Columnas.
	Carpeta string            `json:"carpeta,omitempty"`
	Valores map[string]string `json:"valores,omitempty"`
	// Cual dice cuál de los que se llaman igual es: 0 el primero. Dos ficheros
	// distintos pueden llamarse igual —en una cartera, un «informe.pdf» en cada
	// carpeta— y con (Nombre, Cual) se pide cada uno a ExtraerAdjunto.
	Cual int `json:"cual,omitempty"`
}

// maxAdjuntos acota un documento con cientos de ficheros dentro.
const maxAdjuntos = 200

// AdjuntosDelDocumento lista los ficheros incrustados. En un Portfolio van en
// el orden que pide su /Sort, con su carpeta y sus columnas.
func (d *PDFDoc) AdjuntosDelDocumento() []Adjunto {
	var out []Adjunto
	col := d.coleccion()
	var valores []map[string]valorDeCampo

	d.recorrerAdjuntos(func(e filespec, a Adjunto, _ *pdfStream) bool {
		if len(out) >= maxAdjuntos {
			return false // parar: ya hay de sobra
		}
		if col != nil && e.pagina < 0 {
			a.Carpeta = col.carpetaDe(e.clave)
			v := col.valoresDe(d, e.dict, a)
			valores = append(valores, v)
			a.Valores = textosDeValores(v)
		}
		out = append(out, a)
		return true
	})
	if col != nil {
		// Los del catálogo van delante (recorrerFilespecs los visita primero), y son
		// los únicos del Portfolio: los clips de las páginas se quedan detrás.
		col.ordenar(out[:len(valores)], valores)
	}
	return out
}

// recorrerAdjuntos visita cada fichero incrustado UNA vez, con su ficha y su flujo,
// y numera los que se llaman igual (Adjunto.Cual). Lo que identifica un fichero es
// el objeto de su flujo y no su nombre: el mismo puede colgar del catálogo y de un
// clip de una página, y dos distintos pueden llamarse igual. La lista y
// ExtraerAdjunto cuentan con este mismo recorrido, y por eso (nombre, cual) pide
// el fichero que la lista enseñó.
func (d *PDFDoc) recorrerAdjuntos(f func(e filespec, a Adjunto, st *pdfStream) bool) {
	vistos := map[int]bool{}
	porNombre := map[string]int{}
	d.recorrerFilespecs(func(e filespec) bool {
		a, st, num, ok := d.adjuntoDe(e.dict, e.pagina)
		if !ok {
			return true
		}
		if num > 0 {
			if vistos[num] {
				return true
			}
			vistos[num] = true
		}
		e.flujo = num
		a.Cual = porNombre[a.Nombre]
		porNombre[a.Nombre]++
		return f(e, a, st)
	})
}

// recorrerFilespecs visita cada /Filespec del documento y para si `f` devuelve
// falso. `pagina` es -1 cuando el adjunto cuelga del documento entero.
//
// Los adjuntos viven en DOS sitios y hay que mirar los dos: el árbol de nombres
// del catálogo —por donde viaja el XML de una factura electrónica— y las
// anotaciones /FileAttachment, que es el clip que se ve en una página. Mirar
// solo uno deja fuera la mitad de los documentos, y por eso el recorrido está
// aquí una vez y no copiado en cada función que lo necesita.
func (d *PDFDoc) recorrerFilespecs(f func(e filespec) bool) {
	if !d.filespecsDelCatalogo(f) {
		return
	}
	d.filespecsDeLasPaginas(f)
}

// filespec es un /Filespec y de dónde cuelga: `pagina` es -1 en el catálogo, y
// `clave` es su nombre en el árbol /EmbeddedFiles, que en un Portfolio dice en
// qué carpeta va y es como lo nombra su documento inicial.
//
// `ficha`, `anotacion` y `flujo` son los objetos de los que sale, -1 si no hay
// (una ficha escrita dentro del árbol, un adjunto del catálogo): quitar el
// adjunto es no copiar ninguno de ellos (pdfadjuntosescribir.go). `flujo` solo lo
// rellena recorrerAdjuntos.
type filespec struct {
	dict                    pdfDict
	pagina                  int
	clave                   string
	ficha, anotacion, flujo int
}

// filespecsDelCatalogo recorre el árbol de nombres /EmbeddedFiles, que es por
// donde viaja el XML de una factura electrónica. Devuelve falso si `f` pidió
// parar.
func (d *PDFDoc) filespecsDelCatalogo(f func(e filespec) bool) bool {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if raiz == nil {
		return true
	}
	nombres, _ := d.resolver(raiz["Names"]).(pdfDict)
	if nombres == nil {
		return true
	}
	arbol, _ := d.resolver(nombres["EmbeddedFiles"]).(pdfDict)
	if arbol == nil {
		return true
	}
	hojas, _ := d.hojasDelArbolDeNombres(arbol, 0)
	for _, h := range hojas {
		spec, ok := d.resolver(h.valor).(pdfDict)
		if !ok {
			continue
		}
		// -1: cuelga del documento entero, no de una página.
		if !f(filespec{dict: spec, pagina: -1, clave: h.clave, ficha: numDeRef(h.valor), anotacion: -1}) {
			return false
		}
	}
	return true
}

// filespecsDeLasPaginas recorre las anotaciones /FileAttachment, que es el clip
// que se ve sobre una página.
func (d *PDFDoc) filespecsDeLasPaginas(f func(e filespec) bool) {
	for i := range d.paginas {
		anots, _ := d.resolver(d.paginas[i].dict["Annots"]).(pdfArray)
		for _, a := range anots {
			ad, ok := d.resolver(a).(pdfDict)
			if !ok {
				continue
			}
			if sub, _ := d.resolver(ad["Subtype"]).(pdfName); sub != "FileAttachment" {
				continue
			}
			spec, ok := d.resolver(ad["FS"]).(pdfDict)
			if !ok {
				continue
			}
			if !f(filespec{dict: spec, pagina: i, ficha: numDeRef(ad["FS"]), anotacion: numDeRef(a)}) {
				return
			}
		}
	}
}

// adjuntoDe lee un /Filespec (§7.11.3).
func (d *PDFDoc) adjuntoDe(spec pdfDict, pagina int) (a Adjunto, st *pdfStream, num int, ok bool) {
	ef, _ := d.resolver(spec["EF"]).(pdfDict)
	if ef == nil {
		return Adjunto{}, nil, 0, false
	}
	st, num = d.flujoDelAdjunto(ef)
	if st == nil {
		return Adjunto{}, nil, 0, false
	}

	nombre := nombreDeAdjuntoSeguro(d.nombreDelFilespec(spec))
	if nombre == "" {
		return Adjunto{}, nil, 0, false
	}

	a = Adjunto{
		Nombre:      nombre,
		Descripcion: textoDelTitulo(d.resolver(spec["Desc"])),
		Pagina:      pagina,
	}
	if sub, _ := d.resolver(st.Dict["Subtype"]).(pdfName); sub != "" {
		// El /Subtype de un fichero incrustado es el MIME con las barras
		// escapadas como #2F, y el lexer ya las ha decodificado.
		a.Tipo = string(sub)
	}
	// El tamaño declarado (/Params /Size) es orientativo; el real solo se sabe
	// descomprimiendo, y eso no se hace para pintar una lista.
	if params, _ := d.resolver(st.Dict["Params"]).(pdfDict); params != nil {
		if n, ok := comoEntero(d.resolver(params["Size"])); ok && n > 0 {
			a.TamanoBytes = int(n)
		}
	}
	if a.TamanoBytes == 0 {
		a.TamanoBytes = len(st.Raw)
	}
	return a, st, num, true
}

// nombreDelFilespec es el nombre tal y como lo escribe el documento, sin sanear:
// /UF es la versión en Unicode y manda sobre /F, que es la heredada.
func (d *PDFDoc) nombreDelFilespec(spec pdfDict) string {
	if n := textoDelTitulo(d.resolver(spec["UF"])); n != "" {
		return n
	}
	return textoDelTitulo(d.resolver(spec["F"]))
}

// flujoDelAdjunto saca el flujo del /EF, que puede venir en /F o en /UF, y el
// número de su objeto (-1 si no va por referencia).
func (d *PDFDoc) flujoDelAdjunto(ef pdfDict) (*pdfStream, int) {
	for _, k := range []pdfName{"F", "UF", "DOS", "Mac", "Unix"} {
		if st, ok := d.resolver(ef[k]).(*pdfStream); ok {
			return st, numDeRef(ef[k])
		}
	}
	return nil, -1
}

// ExtraerAdjunto devuelve el contenido de un fichero incrustado: el que la lista
// enseña con ese nombre y ese `cual` (0 si no hay otro que se llame igual).
//
// El nombre se compara ya saneado, que es como se entrega en la lista: aceptar
// el nombre crudo del documento permitiría pedir uno con «../» que la lista
// nunca enseñó.
func (d *PDFDoc) ExtraerAdjunto(nombre string, cual int) ([]byte, error) {
	// Se busca por el nombre YA saneado, en los dos lados de la comparación: si
	// se buscara por el crudo, un adjunto llamado `../../etc/passwd` se podría
	// pedir escribiendo esa misma ruta.
	nombre = nombreDeAdjuntoSeguro(nombre)
	if nombre == "" {
		return nil, fmt.Errorf("pdf: no se indicó qué adjunto extraer")
	}

	var encontrado *pdfStream
	d.recorrerAdjuntos(func(_ filespec, a Adjunto, st *pdfStream) bool {
		if a.Nombre == nombre && a.Cual == cual {
			encontrado = st
		}
		return encontrado == nil // en cuanto se tiene, no hay más que mirar
	})
	if encontrado == nil {
		return nil, fmt.Errorf("pdf: el documento no lleva un adjunto llamado %q", nombre)
	}
	return d.datosDeFlujo(encontrado)
}

var errSinAdjunto = &OperationFailure{Status: 404, Code: "not_found", Message: "This document has no such attachment."}

// ExtractAttachment es `/pdf/attachment` en el servicio, la edición local y el motor
// del dispositivo: el adjunto de los campos `nombre` y `cual` (opcional, 0 si no
// hay otro que se llame igual), o con `multimedia`, el de ese recuadro de una página.
// Devuelve también el nombre ya saneado, que es con el que se sirve.
func ExtractAttachment(doc *PDFDoc, fields map[string]string) ([]byte, string, error) {
	if id := fields["multimedia"]; id != "" {
		datos, nombre, err := doc.ExtraerMultimedia(id)
		if err != nil {
			return nil, "", errSinAdjunto
		}
		return datos, nombre, nil
	}
	nombre, cual, err := attachmentChoice(fields)
	if err != nil {
		return nil, "", err
	}
	datos, err := doc.ExtraerAdjunto(nombre, cual)
	if err != nil {
		return nil, "", errSinAdjunto
	}
	return datos, nombre, nil
}

// attachmentChoice lee qué adjunto se pide: los campos `nombre` y `cual`
// (opcional, 0 si no hay otro que se llame igual), como los enseña la lista.
func attachmentChoice(fields map[string]string) (string, int, error) {
	nombre := nombreDeAdjuntoSeguro(strings.TrimSpace(fields["nombre"]))
	if nombre == "" {
		return "", 0, inputError("Say which attachment.")
	}
	cual := 0
	if s := strings.TrimSpace(fields["cual"]); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return "", 0, inputError(fmt.Sprintf("%q is not valid: a number from 0 up is expected.", s))
		}
		cual = n
	}
	return nombre, cual, nil
}

// hojaDeNombres es una entrada del árbol: su clave, ya como texto y tal cual
// está escrita (el árbol se ordena por esos bytes), y su valor.
type hojaDeNombres struct {
	clave string
	cruda pdfString
	valor pdfObj
}

// hojasDelArbolDeNombres devuelve todas las hojas. Es el recorrido completo del
// árbol de §7.9.6, hermano de `buscarEnArbolDeNombres`: aquel busca una clave y
// puede podar por /Limits, este las quiere todas. `completo` es falso si el
// árbol se cortó por hondo o por largo (más de maxAdjuntos hojas): para
// enseñarlo da igual, pero reescribirlo así perdería las que no se leyeron.
func (d *PDFDoc) hojasDelArbolDeNombres(nodo pdfDict, prof int) (out []hojaDeNombres, completo bool) {
	if prof > maxProfundidadIndice {
		return nil, false
	}
	completo = true
	if pares, ok := d.resolver(nodo["Names"]).(pdfArray); ok {
		for i := 1; i < len(pares); i += 2 {
			clave := d.resolver(pares[i-1])
			cruda, _ := clave.(pdfString)
			out = append(out, hojaDeNombres{clave: textoDelTitulo(clave), cruda: cruda, valor: pares[i]})
		}
	}
	hijos, _ := d.resolver(nodo["Kids"]).(pdfArray)
	for _, k := range hijos {
		if hijo, ok := d.resolver(k).(pdfDict); ok {
			mas, entero := d.hojasDelArbolDeNombres(hijo, prof+1)
			out = append(out, mas...)
			completo = completo && entero
		}
		if len(out) > maxAdjuntos {
			break
		}
	}
	return out, completo && len(out) <= maxAdjuntos
}

// nombreDeAdjuntoSeguro deja el nombre en algo que se pueda guardar.
//
// El nombre lo escribe el documento y puede traer lo que sea: `../../.ssh/id_rsa`
// para escribir fuera del sitio previsto, separadores de Windows, o caracteres
// de control para partir una cabecera HTTP donde se ponga. Se queda con el
// último tramo y se limpia; si no queda nada utilizable, el adjunto no se
// entrega, porque un fichero que no se puede nombrar tampoco se puede guardar.
func nombreDeAdjuntoSeguro(n string) string {
	n = strings.TrimSpace(n)
	// Los dos separadores: un PDF hecho en Windows escribe `\` y uno de Unix `/`.
	if i := strings.LastIndexAny(n, `/\`); i >= 0 {
		n = n[i+1:]
	}
	var b strings.Builder
	for _, r := range n {
		switch {
		case r < 0x20 || r == 0x7f: // controles: fuera
		case r == '"' || r == ':' || r == '*' || r == '?' || r == '<' || r == '>' || r == '|':
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	n = strings.Trim(b.String(), " .")
	if len(n) > 200 {
		n = strings.ToValidUTF8(n[:200], "")
	}
	return n
}
