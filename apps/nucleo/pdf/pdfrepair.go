// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Recuperación de un PDF con la estructura rota.
//
// LA TABLA DE REFERENCIAS CRUZADAS ES UN ÍNDICE, Y UN ÍNDICE ES PRESCINDIBLE.
// Dice en qué byte empieza cada objeto, pero los objetos siguen ahí, con su
// cabecera «N G obj» delante. Si el índice miente —una descarga cortada, un
// programa que escribió mal los desplazamientos, un fichero recompuesto a
// mano—, se puede RECONSTRUIR barriendo el fichero entero y anotando dónde está
// cada cabecera. Es lo que hace cualquier visor serio, y por eso abre ficheros
// que otros rechazan.
//
// NO ES UNA HERRAMIENTA, ES UN COMPORTAMIENTO. No hay botón de «reparar»: si el
// índice falla, se reconstruye y el documento se abre. Pedirle al usuario que
// encuentre una herramienta para poder ver su documento es trasladarle un
// problema que no ha causado y que no puede diagnosticar — lo único que él sabe
// es que el fichero «no se abre».
//
// Lo que sí se le dice: que el documento estaba dañado y que la copia que
// guarde saldrá reparada. Eso es información útil; el resto es ruido.
package pdf

import (
	"bytes"
	"cmp"
	"slices"
	"strconv"
)

// maxObjetosAlBarrer acota la reconstrucción. Un fichero manipulado puede
// declarar millones de cabeceras falsas; a partir de aquí no es un PDF roto, es
// otra cosa.
const maxObjetosAlBarrer = 500_000

// reconstruirXref barre el fichero buscando cabeceras «N G obj» y rehace el
// índice desde cero.
//
// GANA LA ÚLTIMA APARICIÓN de cada objeto, al revés que al seguir la cadena de
// tablas. Es la regla correcta aquí: sin índice fiable no se sabe qué
// actualización incremental es la buena, y la más reciente está FÍSICAMENTE más
// abajo en el fichero porque las actualizaciones se anexan al final.
func (d *PDFDoc) reconstruirXref() bool {
	nuevo := map[int]xrefEntrada{}
	d.barrerCabeceras(0, nuevo)
	if len(nuevo) == 0 {
		return false
	}
	d.xref = nuevo
	d.objs, d.flujosAbiertos = map[int]pdfObj{}, nil
	d.reparado, d.barrido = true, true
	d.indexarFlujosDeObjetos(0)

	// El tráiler también puede estar roto o no existir. Se busca el último que
	// haya y, si no hay ninguno utilizable, se deduce el catálogo mirando los
	// objetos: /Type /Catalog es inequívoco.
	if _, ok := d.resolver(d.trailer["Root"]).(pdfDict); !ok {
		d.recuperarTrailer()
	}
	return true
}

// barrerCabeceras anota en xref dónde está cada cabecera «N G obj» del fichero
// a partir de desde. Si un número se repite, gana el último.
func (d *PDFDoc) barrerCabeceras(desde int, xref map[int]xrefEntrada) {
	buf := d.buf
	for i := desde; i+3 < len(buf) && len(xref) < maxObjetosAlBarrer; {
		j := bytes.Index(buf[i:], []byte("obj"))
		if j < 0 {
			break
		}
		pos := i + j
		i = pos + 3

		// Detrás de «obj» tiene que venir un delimitador o un espacio: sin esto,
		// la palabra «object» dentro de un comentario o de una cadena se tomaría
		// por una cabecera.
		if pos+3 < len(buf) && !esEspacioPDF(buf[pos+3]) && !esDelimitadorPDF(buf[pos+3]) {
			continue
		}
		num, inicio, ok := cabeceraDeObjeto(buf, pos)
		if !ok || inicio < desde {
			continue
		}
		xref[num] = xrefEntrada{offset: int64(inicio)}
	}
}

// revisionSinIndice añade al índice leído los objetos que hay en el fichero
// después de su último «startxref»: los de una revisión cuya tabla se perdió,
// porque el fichero se cortó al final o se cortó la cola al copiarlo. En un
// fichero sano ahí solo queda «%%EOF» y no se encuentra nada.
//
// La cadena de tablas manda en lo de antes (sabe qué revisión borró qué) y lo
// de después tapa lo anterior, como al barrer. Es como lo enseña PDFium: la
// última revisión, aunque no tenga tabla. Leer solo la cadena enseñaba la
// revisión anterior.
func (d *PDFDoc) revisionSinIndice(desde int) {
	nuevos := map[int]xrefEntrada{}
	d.barrerCabeceras(desde, nuevos)
	if len(nuevos) == 0 {
		return
	}
	for num, e := range nuevos {
		d.xref[num] = e
	}
	d.objs, d.flujosAbiertos = map[int]pdfObj{}, nil
	d.reparado = true
	d.indexarFlujosDeObjetos(int64(desde))
	// El tráiler de esa revisión, si llegó a escribirse, es el bueno.
	if i := bytes.LastIndex(d.buf[desde:], []byte("trailer")); i >= 0 {
		lx := &pdfLexer{buf: d.buf, pos: desde + i + len("trailer")}
		lx.saltarEspacios()
		if dict, err := d.parsearDiccionario(lx); err == nil {
			if td, ok := dict.(pdfDict); ok {
				d.tomarTrailer(td)
			}
		}
	}
}

// cabeceraDeObjeto lee hacia ATRÁS desde la palabra «obj» los dos enteros que la
// preceden y devuelve el número del objeto y dónde empieza su cabecera. Se hace
// al revés porque el barrido encuentra primero la palabra, y buscar «número
// número obj» hacia delante obligaría a probar en cada byte.
//
// La GENERACIÓN se lee para validar la forma, pero no se devuelve: al
// reconstruir gana la última definición del fichero, así que la generación no
// desempata nada.
func cabeceraDeObjeto(buf []byte, posObj int) (num, inicio int, ok bool) {
	p := posObj
	saltarEspaciosAtras := func() {
		for p > 0 && esEspacioPDF(buf[p-1]) {
			p--
		}
	}
	leerEnteroAtras := func() (int, bool) {
		fin := p
		for p > 0 && buf[p-1] >= '0' && buf[p-1] <= '9' {
			p--
		}
		if p == fin || fin-p > 10 {
			return 0, false
		}
		v, err := strconv.Atoi(string(buf[p:fin]))
		if err != nil {
			return 0, false
		}
		return v, true
	}

	saltarEspaciosAtras()
	if _, ok := leerEnteroAtras(); !ok { // generación
		return 0, 0, false
	}
	saltarEspaciosAtras()
	n, ok := leerEnteroAtras()
	if !ok || n <= 0 {
		return 0, 0, false
	}
	return n, p, true
}

// indexarFlujosDeObjetos añade al índice reconstruido los objetos que van
// comprimidos dentro de un /ObjStm (PDF 1.5+). No tienen cabecera «N G obj» que
// encontrar al barrer, y en un fichero que los usa suelen estar ahí el catálogo y
// el árbol de páginas: sin esto, el barrido salía con «el catálogo no tiene
// /Pages» en ficheros que PDFium abre.
//
// Vale la misma regla que al barrer: gana lo que está más abajo. Un objeto de un
// flujo cuenta como si estuviera donde está el flujo, así que una definición
// directa posterior lo tapa, y él tapa a las anteriores.
//
// En un documento cifrado los flujos no se abren hasta tener la clave: se llama
// otra vez después (LeerPDFConClave), y lo que ya estaba se queda igual. Solo
// cuentan los flujos a partir de desde (revisionSinIndice).
func (d *PDFDoc) indexarFlujosDeObjetos(desde int64) {
	flujos := d.objetosConNombre("ObjStm")
	esFlujo := make(map[int]bool, len(flujos))
	for _, f := range flujos {
		esFlujo[f.num] = true
	}
	for _, f := range flujos {
		if f.pos < desde {
			continue
		}
		st, ok := d.resolver(pdfRef{Num: f.num}).(*pdfStream)
		if !ok {
			continue
		}
		if t, _ := d.resolver(st.Dict["Type"]).(pdfName); t != "ObjStm" {
			continue
		}
		fl, err := d.flujoDeObjetos(f.num)
		if err != nil {
			continue
		}
		for num := range fl.offsets {
			// Un flujo no puede ir dentro de otro (§7.5.7): si lo dice, miente.
			if num <= 0 || esFlujo[num] || len(d.xref) >= maxObjetosAlBarrer {
				continue
			}
			if e, ya := d.xref[num]; ya && !e.enFlujo && e.offset > f.pos {
				continue
			}
			d.xref[num] = xrefEntrada{enFlujo: true, flujoNum: f.num}
		}
	}
}

// objetoHallado es un objeto con cabecera en el fichero: dónde y cuál.
type objetoHallado struct {
	pos int64
	num int
}

// objetosConNombre devuelve, en el orden del fichero, los objetos con cabecera
// en cuyo cuerpo aparece el nombre /nombre: el objeto de cada aparición es el
// de la última cabecera anterior. Es una criba, no una lectura: quien la usa
// comprueba el /Type del objeto, porque el nombre puede estar dentro de los
// datos de otro flujo.
func (d *PDFDoc) objetosConNombre(nombre string) []objetoHallado {
	var cabeceras []objetoHallado
	for num, e := range d.xref {
		if !e.enFlujo {
			cabeceras = append(cabeceras, objetoHallado{pos: e.offset, num: num})
		}
	}
	slices.SortFunc(cabeceras, func(a, b objetoHallado) int { return cmp.Compare(a.pos, b.pos) })
	marca := []byte("/" + nombre)
	var hallados []objetoHallado
	for i := 0; i < len(d.buf); {
		j := bytes.Index(d.buf[i:], marca)
		if j < 0 {
			break
		}
		pos := i + j
		i = pos + len(marca)
		// «/XRef» no es «/XRefStm»: detrás del nombre tiene que acabar el nombre.
		if i < len(d.buf) && !esEspacioPDF(d.buf[i]) && !esDelimitadorPDF(d.buf[i]) {
			continue
		}
		k, _ := slices.BinarySearchFunc(cabeceras, int64(pos), func(c objetoHallado, p int64) int { return cmp.Compare(c.pos, p) })
		if k == 0 {
			continue
		}
		if c := cabeceras[k-1]; len(hallados) == 0 || hallados[len(hallados)-1] != c {
			hallados = append(hallados, c)
		}
	}
	return hallados
}

// recuperarTrailer busca el catálogo cuando el tráiler no sirve.
//
// Primero se intenta el último «trailer» del fichero, que suele estar intacto
// aunque los desplazamientos no lo estén. Un fichero con flujos de referencias
// no tiene esa palabra: su tráiler es el diccionario del flujo /XRef, y se
// intenta el último. Si tampoco, se recorren los objetos ya localizados en busca
// de /Type /Catalog: es el único que puede serlo.
func (d *PDFDoc) recuperarTrailer() {
	if i := bytes.LastIndex(d.buf, []byte("trailer")); i >= 0 {
		lx := &pdfLexer{buf: d.buf, pos: i + len("trailer")}
		lx.saltarEspacios()
		if dict, err := d.parsearDiccionario(lx); err == nil {
			if td, ok := dict.(pdfDict); ok {
				if _, hay := td["Root"]; hay {
					d.fusionarTrailer(td)
					if _, ok := d.resolver(d.trailer["Root"]).(pdfDict); ok {
						return
					}
				}
			}
		}
	}

	if d.trailerDeFlujoXref() {
		return
	}

	// Último recurso: el objeto que se declara catálogo. Se recorre en orden de
	// número para que el resultado no dependa del recorrido de un mapa.
	nums := make([]int, 0, len(d.xref))
	for n := range d.xref {
		nums = append(nums, n)
	}
	// Orden ascendente sin `sort`: el catálogo suele ser de los primeros y basta
	// con quedarse con el menor que cumpla.
	mejor := -1
	for _, n := range nums {
		o, err := d.objeto(n)
		if err != nil {
			continue
		}
		dict, ok := o.(pdfDict)
		if !ok {
			continue
		}
		if t, _ := d.resolver(dict["Type"]).(pdfName); t != "Catalog" {
			continue
		}
		if mejor < 0 || n < mejor {
			mejor = n
		}
	}
	if mejor >= 0 {
		if d.trailer == nil {
			d.trailer = pdfDict{}
		}
		d.trailer["Root"] = pdfRef{Num: mejor}
	}
}

// trailerDeFlujoXref toma del último flujo /XRef cuyo /Root se lee lo que es del
// tráiler: el catálogo, la información, el /ID y el /Encrypt. El resto de su
// diccionario (/W, /Index, /Length) es del flujo, no del documento.
//
// En un documento cifrado el catálogo puede ir en un /ObjStm que aún no se
// puede abrir: si ningún /Root se lee, se toma el último flujo que tenga
// /Encrypt, que es lo que hace falta para llegar a la clave, pero se dice que
// no, para que se siga buscando el catálogo entre los objetos.
func (d *PDFDoc) trailerDeFlujoXref() bool {
	flujos := d.objetosConNombre("XRef")
	var cifrado pdfDict
	for i := len(flujos) - 1; i >= 0; i-- {
		st, ok := d.resolver(pdfRef{Num: flujos[i].num}).(*pdfStream)
		if !ok {
			continue
		}
		if t, _ := d.resolver(st.Dict["Type"]).(pdfName); t != "XRef" {
			continue
		}
		if _, ok := d.resolver(st.Dict["Root"]).(pdfDict); ok {
			d.tomarTrailer(st.Dict)
			return true
		}
		if _, hay := st.Dict["Encrypt"]; hay && cifrado == nil {
			cifrado = st.Dict
		}
	}
	if cifrado != nil {
		d.tomarTrailer(cifrado)
	}
	return false
}

func (d *PDFDoc) tomarTrailer(dict pdfDict) {
	if d.trailer == nil {
		d.trailer = pdfDict{}
	}
	for _, k := range []pdfName{"Root", "Info", "ID", "Encrypt"} {
		if v, hay := dict[k]; hay {
			d.trailer[k] = v
		}
	}
}

// EstabaDanado dice si el documento hubo que reconstruirlo para poder abrirlo.
// La interfaz lo usa para avisar de que la copia guardada saldrá reparada, que
// es lo único que le interesa a quien tiene delante un fichero que «no se abría».
func (d *PDFDoc) EstabaDanado() bool { return d.reparado }
