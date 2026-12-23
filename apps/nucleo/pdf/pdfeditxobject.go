package pdf

import (
	"fmt"
	"maps"
	"slices"
)

// Texto dentro de un XObject de formulario.
//
// Hay páginas cuyo texto no está en su contenido sino en un XObject de
// formulario que el contenido dibuja con `Do`: es lo que deja qpdf al superponer
// una página sobre otra, lo que escribe PDFBox al maquetar y lo que llevan
// muchos sellos y membretes. AnalizarEdicion solo miraba el contenido de la
// página, y ese texto, que se ve y se busca, no se podía editar: en el corpus,
// 42 de las 45 primeras páginas con menos de la mitad de su texto editable eran
// esto. Y a veces va un nivel más abajo: un XObject que dibuja otros, como el
// que deja Kami al aplanar sus anotaciones.
//
// Se ofrecen los XObjects que se dibujan una sola vez en todo el árbol de la
// página, igual que todos los que los dibujan, porque cambiar uno que se dibuja
// dos veces cambiaría los dos sitios. Sus fragmentos llevan un ID propio
// (idEnXObject) y, al editar, se escribe una copia del XObject con el texto
// nuevo, y una de cada XObject por encima cuyo catálogo tiene que apuntar a
// ella: los originales no se copian, y siguen sirviendo a las demás páginas
// que los usen.

// idEnXObject separa los fragmentos de un XObject de los del contenido de la
// página: el k-ésimo XObject editable numera los suyos desde (k+1)·idEnXObject.
const idEnXObject = 1 << 20

// maxXObjectsEditables acota cuántos XObjects de una página se ofrecen: una
// página que dibuja mil formularios distintos existe (un mapa por teselas) y
// abrirlos todos no ayuda a nadie.
const maxXObjectsEditables = 64

// maxXObjectsRecorridos acota cuántos XObjects distintos se abren para contar
// sus dibujos. Pasado el tope no se ofrece ninguno: sin el árbol entero no se
// sabe si uno se dibuja también desde otro sitio.
const maxXObjectsRecorridos = 1024

// xobjetoEditable es un XObject de formulario que la página dibuja una vez.
type xobjetoEditable struct {
	nombre pdfName
	st     *pdfStream
	// recursos son los suyos o, si no los trae, los de quien lo dibuja, que hereda.
	recursos pdfDict
	propios  bool
	// matriz lleva de su espacio al de la página: su /Matrix por la CTM del `Do`
	// y por la matriz del que lo dibuja.
	matriz matriz
	// padre es el índice del XObject que lo dibuja, o -1 si es la página.
	padre int
}

// xobjetosEditables devuelve, en el orden en que se dibujan (cada uno antes que
// los que dibuja), los XObjects de formulario que el árbol de la página dibuja
// una sola vez.
func (l *lienzo) xobjetosEditables(contenido []byte, recursos pdfDict) []xobjetoEditable {
	a := arbolDeXObjects{l: l, veces: map[string]int{}}
	if !a.recorrer(contenido, recursos, -1, identidad) {
		return nil
	}
	// Los padres van antes que sus hijos: basta una pasada para descartar los que
	// cuelgan de uno descartado, y para renumerar los padres de los que quedan.
	nuevo := make([]int, len(a.nodos))
	var out []xobjetoEditable
	for j, x := range a.nodos {
		nuevo[j] = -1
		if a.veces[a.claves[j]] != 1 || (x.padre >= 0 && nuevo[x.padre] < 0) || len(out) >= maxXObjectsEditables {
			continue
		}
		if x.padre >= 0 {
			x.padre = nuevo[x.padre]
		}
		nuevo[j] = len(out)
		out = append(out, x)
	}
	return out
}

// arbolDeXObjects recorre los `Do` de una página y de los XObjects que dibuja.
type arbolDeXObjects struct {
	l        *lienzo
	nodos    []xobjetoEditable
	claves   []string
	veces    map[string]int
	abiertos int
}

// recorrer cuenta los dibujos de un contenido y baja a cada XObject de
// formulario la primera vez que lo ve: así un XObject que se dibuja a sí mismo
// termina, y cada uno se abre una sola vez. Devuelve false si pasa del tope.
func (a *arbolDeXObjects) recorrer(contenido []byte, recursos pdfDict, padre int, base matriz) bool {
	cat, _ := a.l.d.resolver(recursos["XObject"]).(pdfDict)
	if len(cat) == 0 {
		return true
	}
	for _, d := range a.l.dibujosDeXObjects(contenido, recursos, cat) {
		clave := claveDeXObject(cat, d.nombre)
		a.veces[clave]++
		if a.veces[clave] > 1 {
			continue
		}
		x, ok := a.l.xobjetoDe(cat, d, recursos, base)
		if !ok {
			continue
		}
		x.padre = padre
		a.nodos = append(a.nodos, x)
		a.claves = append(a.claves, clave)
		a.abiertos++
		if a.abiertos > maxXObjectsRecorridos {
			return false
		}
		datos, err := a.l.d.datosDeFlujo(x.st)
		if err != nil {
			continue
		}
		if !a.recorrer(datos, x.recursos, len(a.nodos)-1, x.matriz) {
			return false
		}
	}
	return true
}

// dibujoDeXObject es un `Do` del contenido con la CTM vigente.
type dibujoDeXObject struct {
	nombre pdfName
	ctm    matriz
}

// dibujosDeXObjects recorre el contenido y anota cada `Do` de un nombre del
// catálogo de XObjects, con la matriz que lleva puesta.
func (l *lienzo) dibujosDeXObjects(contenido []byte, recursos, cat pdfDict) []dibujoDeXObject {
	var out []dibujoDeXObject
	e := l.nuevaEjecucion(recursos, estadoInicial(identidad))
	lx := &pdfLexer{buf: contenido}
	var operandos []pdfObj
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			return out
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
		switch op := lx.operador(); op {
		case "":
			lx.pos++
			continue
		case "BI":
			e.saltarImagenEnLinea(lx)
		case "q", "Q", "cm":
			e.aplicar(op, operandos)
		case "Do":
			if n := len(operandos); n > 0 {
				if nombre, ok := operandos[n-1].(pdfName); ok && cat[nombre] != nil {
					out = append(out, dibujoDeXObject{nombre, e.estado.ctm})
				}
			}
		}
		operandos = operandos[:0]
	}
}

// claveDeXObject identifica el objeto al que lleva un nombre del catálogo, sea
// cual sea el catálogo: dos nombres para el mismo objeto son el mismo dibujo.
func claveDeXObject(cat pdfDict, n pdfName) string {
	if r, ok := cat[n].(pdfRef); ok {
		return refClave(r)
	}
	return fmt.Sprintf("%p", cat[n])
}

// xobjetoDe es el XObject de un dibujo, si es de formulario.
func (l *lienzo) xobjetoDe(cat pdfDict, d dibujoDeXObject, recursos pdfDict, base matriz) (xobjetoEditable, bool) {
	st, ok := l.d.resolver(cat[d.nombre]).(*pdfStream)
	if !ok {
		return xobjetoEditable{}, false
	}
	if sub, _ := l.d.resolver(st.Dict["Subtype"]).(pdfName); sub != "Form" {
		return xobjetoEditable{}, false
	}
	x := xobjetoEditable{nombre: d.nombre, st: st, recursos: recursos, matriz: d.ctm.por(base)}
	if propios, ok := l.d.resolver(st.Dict["Resources"]).(pdfDict); ok {
		x.recursos, x.propios = propios, true
	}
	if arr, ok := l.d.resolver(st.Dict["Matrix"]).(pdfArray); ok && len(arr) >= 6 {
		var m matriz
		for i := range 6 {
			m[i] = comoReal(l.d.resolver(arr[i]))
		}
		x.matriz = m.por(x.matriz)
	}
	return x, true
}

// duenoDeRecursos es el índice del XObject cuyos /Resources usa el `i`-ésimo:
// él mismo si los trae y, si no, el más cercano por encima que los traiga, o -1
// si son los de la página.
func duenoDeRecursos(xs []xobjetoEditable, i int) int {
	for i >= 0 && !xs[i].propios {
		i = xs[i].padre
	}
	return i
}

// fragmentosDeXObjects son los fragmentos editables de los XObjects que la
// página dibuja una vez, con su ID propio y su posición en la página. Se para
// al llegar a `cupo` fragmentos.
func (l *lienzo) fragmentosDeXObjects(contenido []byte, recursos pdfDict, pagina, cupo int) []FragmentoEditable {
	var out []FragmentoEditable
	for k, x := range l.xobjetosEditables(contenido, recursos) {
		if len(out) >= cupo {
			break
		}
		datos, err := l.d.datosDeFlujo(x.st)
		if err != nil {
			continue
		}
		for _, f := range l.fragmentosEditables(datos, x.recursos, pagina) {
			if len(out) >= cupo {
				break
			}
			f.ID += (k + 1) * idEnXObject
			m := x.matriz
			f.X, f.Y = f.X*m[0]+f.Y*m[2]+m[4], f.X*m[1]+f.Y*m[3]+m[5]
			out = append(out, f)
		}
	}
	return out
}

// repartirPorXObject separa los cambios del contenido de la página de los de
// cada XObject, ya con el número que el fragmento tiene dentro del suyo.
func repartirPorXObject(nuevos map[int]string) (map[int]string, map[int]map[int]string) {
	propios := map[int]string{}
	var deXObjects map[int]map[int]string
	for id, texto := range nuevos {
		if id < idEnXObject {
			propios[id] = texto
			continue
		}
		if deXObjects == nil {
			deXObjects = map[int]map[int]string{}
		}
		k := id/idEnXObject - 1
		if deXObjects[k] == nil {
			deXObjects[k] = map[int]string{}
		}
		deXObjects[k][id%idEnXObject] = texto
	}
	return propios, deXObjects
}

// xobjetoReescrito es el contenido de la copia de un XObject: el texto
// cambiado y las fuentes nuevas que nombra, o el de siempre si solo se copia
// para que su catálogo apunte a otra copia.
type xobjetoReescrito struct {
	contenido []byte
	usos      map[pdfName]destinoFuente
}

// xobjetosDePagina son los XObjects editables de una página y, por su índice,
// los que se escriben de nuevo.
type xobjetosDePagina struct {
	xs         []xobjetoEditable
	reescritos map[int]xobjetoReescrito
}

// reescribirXObjects cambia el texto de los XObjects de la página `i`.
func reescribirXObjects(doc *PDFDoc, i int, contenido []byte, recursos pdfDict, cambios map[int]map[int]string, ed *editorFuentes) (xobjetosDePagina, error) {
	xs := (&lienzo{d: doc, fuentes: map[string]*fuentePDF{}}).xobjetosEditables(contenido, recursos)
	out := xobjetosDePagina{xs: xs, reescritos: make(map[int]xobjetoReescrito, len(cambios))}
	for _, k := range slices.Sorted(maps.Keys(cambios)) {
		if k >= len(xs) {
			return xobjetosDePagina{}, fmt.Errorf("pdf: en la página %d no se encontró el texto a cambiar", i+1)
		}
		x := xs[k]
		datos, err := doc.datosDeFlujo(x.st)
		if err != nil {
			return xobjetosDePagina{}, fmt.Errorf("pdf: página %d: %w", i+1, err)
		}
		ctx := &contextoFuente{ed: ed, pagina: i}
		reescrito, tocados, err := reescribirTexto(doc, datos, x.recursos, cambios[k], ctx)
		if err != nil {
			return xobjetosDePagina{}, fmt.Errorf("pdf: página %d: %w", i+1, err)
		}
		if tocados == 0 {
			return xobjetosDePagina{}, fmt.Errorf("pdf: en la página %d no se encontró el texto a cambiar", i+1)
		}
		out.reescritos[k] = xobjetoReescrito{contenido: reescrito, usos: ctx.usos}
	}
	// El catálogo que nombra una copia, y que cuelga sus fuentes nuevas si no
	// trae recursos, es el del dueño de los recursos de quien la dibuja: si es
	// un XObject, también se copia, y así hasta la página. Los dueños van antes
	// que los suyos, así que basta recorrerlos de abajo arriba.
	for j := len(xs) - 1; j >= 0; j-- {
		if _, ok := out.reescritos[j]; !ok {
			continue
		}
		o := duenoDeRecursos(xs, xs[j].padre)
		if _, ya := out.reescritos[o]; o < 0 || ya {
			continue
		}
		datos, err := doc.datosDeFlujo(xs[o].st)
		if err != nil {
			return xobjetosDePagina{}, fmt.Errorf("pdf: página %d: %w", i+1, err)
		}
		out.reescritos[o] = xobjetoReescrito{contenido: datos}
	}
	return out, nil
}

// recursosConXObjects son los /Resources de la página, ya en el documento que
// se escribe, con cada XObject reescrito en lugar del suyo. Los originales no
// se copian: si solo los usaba esta página, el texto viejo no queda en el
// fichero. Las fuentes nuevas de un XObject van en sus recursos o, si los
// hereda, en los de su dueño; las que acaban en la página, en `usosDePagina`.
func (e *PDFEnsamblador) recursosConXObjects(doc *PDFDoc, recursos pdfDict, xp xobjetosDePagina, ed *editorFuentes, nums numerosFuentes, usosDePagina map[pdfName]destinoFuente) pdfDict {
	xs := xp.xs
	// Por dueño (-1 es la página): los nombres que pasan a una copia y las
	// fuentes que se añaden.
	copias := map[int]pdfDict{}
	fuentes := map[int]pdfDict{}
	for j := len(xs) - 1; j >= 0; j-- {
		r, ok := xp.reescritos[j]
		if !ok {
			continue
		}
		x := xs[j]
		o := duenoDeRecursos(xs, x.padre)
		if refs := ed.referencias(r.usos, nums); len(refs) > 0 {
			switch {
			case x.propios:
				fuentes[j] = conEntradas(fuentes[j], refs)
			case o >= 0:
				fuentes[o] = conEntradas(fuentes[o], refs)
			default:
				// Los nombres son los de la fuente que ponen (SytueEditR…, SytueEditA…),
				// así que dos usos con el mismo nombre son la misma fuente.
				maps.Copy(usosDePagina, r.usos)
			}
		}
		dict := pdfDict{}
		for _, k := range clavesOrdenadas(x.st.Dict) {
			switch {
			case k == "Length", k == "Filter", k == "DecodeParms", k == "DL", claveQueNoViaja(k):
				continue
			case k == "Resources" && x.propios:
				// Copiar los suyos tal cual copiaría los XObjects que se sustituyen.
				dict[k] = e.recursosConCopias(doc, x.recursos, copias[j], fuentes[j])
				continue
			}
			dict[k] = e.copiarValor(doc, x.st.Dict[k])
		}
		e.copiarMarcaDeCapa(doc, x.st.Dict, dict)
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: dict, flujo: r.contenido, esFlujo: true}
		copias[o] = conEntradas(copias[o], pdfDict{x.nombre: pdfRef{Num: num}})
	}
	return e.recursosConCopias(doc, recursos, copias[-1], nil)
}

// conEntradas añade a `d` las entradas de `mas`, creándolo si hace falta.
func conEntradas(d, mas pdfDict) pdfDict {
	if d == nil {
		d = make(pdfDict, len(mas))
	}
	maps.Copy(d, mas)
	return d
}

// recursosConCopias copia unos /Resources al documento que se escribe con los
// XObjects de `xobjs` en lugar de los suyos y las fuentes de `fuentes` añadidas
// a su /Font, que existe: la fuente nueva sustituye letras de un texto cuya
// fuente se leyó de aquí. Lo sustituido no se copia.
func (e *PDFEnsamblador) recursosConCopias(doc *PDFDoc, recursos, xobjs, fuentes pdfDict) pdfDict {
	out := pdfDict{}
	for _, k := range clavesOrdenadas(recursos) {
		switch {
		case k == "XObject" && len(xobjs) > 0:
			out[k] = e.catalogoCon(doc, recursos[k], xobjs)
		case k == "Font" && len(fuentes) > 0:
			out[k] = e.catalogoCon(doc, recursos[k], fuentes)
		default:
			out[k] = e.copiarValor(doc, recursos[k])
		}
	}
	return out
}

// catalogoCon copia un diccionario de nombres (/XObject, /Font) con las
// entradas de `nuevos` en lugar de las suyas, o añadidas.
func (e *PDFEnsamblador) catalogoCon(doc *PDFDoc, v pdfObj, nuevos pdfDict) pdfDict {
	cat, _ := doc.resolver(v).(pdfDict)
	out := make(pdfDict, len(cat)+len(nuevos))
	for _, n := range clavesOrdenadas(cat) {
		if _, ok := nuevos[n]; !ok {
			out[n] = e.copiarValor(doc, cat[n])
		}
	}
	maps.Copy(out, nuevos)
	return out
}
