// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Los dos árboles del catálogo que hablan de páginas —los marcadores y las
// etiquetas de accesibilidad— al borrar, extraer y unir páginas (pdfreparto.go).
package pdf

import (
	"maps"
	"slices"
)

// --- Marcadores -------------------------------------------------------------------

// nodoDeIndice es un marcador que viaja, o uno nuevo: con su título, a la página de ese objeto.
type nodoDeIndice struct {
	titulo     string
	pagina     int
	doc        *PDFDoc
	dict       pdfDict
	sinDestino bool // su página no va, pero la de algún hijo sí
	abierto    bool
	hijos      []nodoDeIndice
}

// maxNodosDeIndice corta un índice absurdo al copiarlo.
const maxNodosDeIndice = 1 << 17

// marcadoresDelReparto escribe el /Outlines con los marcadores de cada documento,
// uno detrás de otro. false si no queda ninguno.
func (e *PDFEnsamblador) marcadoresDelReparto(partes []parteCopiada) (pdfRef, bool) {
	var nodos []nodoDeIndice
	for _, p := range partes {
		arbol, _ := p.doc.resolver(p.doc.catalogo()["Outlines"]).(pdfDict)
		if p.doc == e.repetidas || (e.reparto == repartoReemplazar && p.doc != e.base) {
			continue
		}
		l := lectorDeIndice{
			parte: p, porObjeto: p.doc.paginaPorObjeto(), vistos: map[int]bool{},
			// De un documento del que solo entran unas páginas, los de esas páginas.
			vacios: e.reparto == repartoBorrar || p.doc == e.base || (e.reparto != repartoExtraer && p.entera()),
		}
		suyos := l.leer(arbol["First"], 0)
		if n := e.deFichero[p.doc]; n.titulo != "" {
			n.hijos = suyos
			suyos = []nodoDeIndice{n}
		}
		nodos = append(nodos, suyos...)
	}
	if len(nodos) == 0 {
		return pdfRef{}, false
	}
	raiz := pdfRef{Num: e.reservar()}
	dict := pdfDict{"Type": pdfName("Outlines")}
	e.escribirMarcadores(nodos, raiz, dict)
	dict["Count"] = int64(visiblesDelIndice(nodos))
	e.cuerpos[raiz.Num-1] = objetoSalida{valor: dict}
	return raiz, true
}

type lectorDeIndice struct {
	parte     parteCopiada
	porObjeto map[int]int
	vistos    map[int]bool
	// vacios: se quedan los marcadores que no llevan a ningún sitio, que son
	// títulos de grupo. Al extraer hablarían de lo que no va.
	vacios bool
}

func (l *lectorDeIndice) leer(ref pdfObj, prof int) []nodoDeIndice {
	d := l.parte.doc
	var out []nodoDeIndice
	for ref != nil && prof <= 32 {
		if r, ok := ref.(pdfRef); ok {
			if l.vistos[r.Num] || len(l.vistos) > maxNodosDeIndice {
				break
			}
			l.vistos[r.Num] = true
		}
		dict, ok := d.resolver(ref).(pdfDict)
		if !ok {
			break
		}
		n := nodoDeIndice{doc: d, dict: dict, hijos: l.leer(dict["First"], prof+1)}
		if c, ok := comoEntero(d.resolver(dict["Count"])); ok && c > 0 {
			n.abierto = true
		}
		tiene, va := l.destino(dict)
		n.sinDestino = tiene && !va
		if va || len(n.hijos) > 0 || (!tiene && l.vacios) {
			out = append(out, n)
		}
		ref = dict["Next"]
	}
	return out
}

// destino dice si el marcador lleva a una página o a otra parte, y si eso viaja.
// Un salto que no se puede resolver solo se conserva con el documento completo.
func (l *lectorDeIndice) destino(dict pdfDict) (tiene, va bool) {
	d := l.parte.doc
	dest := dict["Dest"]
	if dest == nil {
		accion, ok := d.resolver(dict["A"]).(pdfDict)
		if !ok {
			return false, false
		}
		if s, _ := d.resolver(accion["S"]).(pdfName); s != "GoTo" {
			return true, true
		}
		dest = accion["D"]
	}
	return true, l.parte.completa() || l.parte.destinoQueda(dest, l.porObjeto)
}

// escribirMarcadores escribe los nodos como hijos de `padre`, cuyo diccionario es
// `en`.
func (e *PDFEnsamblador) escribirMarcadores(nodos []nodoDeIndice, padre pdfRef, en pdfDict) {
	refs := make([]pdfRef, len(nodos))
	for i := range nodos {
		refs[i] = pdfRef{Num: e.reservar()}
	}
	en["First"], en["Last"] = refs[0], refs[len(refs)-1]
	for i, n := range nodos {
		dict := pdfDict{"Parent": padre}
		if n.titulo != "" {
			dict["Title"] = cadenaUTF16(n.titulo)
			dict["Dest"] = destinoA(PDFPagina{num: n.pagina}, nil)
		}
		siguen := []pdfName{"Title", "C", "F"}
		if !n.sinDestino {
			siguen = append(siguen, "Dest", "A")
		}
		origen := e.queViaja(n.dict)
		for _, k := range siguen {
			if v, hay := origen[k]; hay {
				dict[k] = e.copiarValor(n.doc, v)
			}
		}
		if _, hay := dict["Dest"]; hay && e.union[n.doc].explicitos {
			if d, ok := e.destinoExplicito(n.doc, n.dict["Dest"]); ok {
				dict["Dest"] = d
			}
		}
		if i > 0 {
			dict["Prev"] = refs[i-1]
		}
		if i+1 < len(refs) {
			dict["Next"] = refs[i+1]
		}
		if len(n.hijos) > 0 {
			e.escribirMarcadores(n.hijos, refs[i], dict)
			cuenta := int64(visiblesDelIndice(n.hijos))
			if !n.abierto {
				cuenta = -cuenta
			}
			dict["Count"] = cuenta
		}
		e.cuerpos[refs[i].Num-1] = objetoSalida{valor: dict}
	}
}

// visiblesDelIndice cuenta los marcadores que se ven: los de este nivel y los de
// los que están abiertos (§12.3.3).
func visiblesDelIndice(nodos []nodoDeIndice) int {
	n := len(nodos)
	for _, x := range nodos {
		if x.abierto {
			n += visiblesDelIndice(x.hijos)
		}
	}
	return n
}

// --- Etiquetas de accesibilidad -----------------------------------------------------

// arbolDeEtiquetas es el /StructTreeRoot del documento, o nil.
func (d *PDFDoc) arbolDeEtiquetas() pdfDict {
	arbol, _ := d.resolver(d.catalogo()["StructTreeRoot"]).(pdfDict)
	return arbol
}

// siguienteClaveDeEtiquetas es la primera clave libre del /ParentTree.
func (d *PDFDoc) siguienteClaveDeEtiquetas(arbol pdfDict) int64 {
	siguiente, _ := comoEntero(d.resolver(arbol["ParentTreeNextKey"]))
	d.recorrerArbol(arbol["ParentTree"], "Nums", func(clave, _ pdfObj) {
		if n, ok := comoEntero(clave); ok {
			siguiente = max(siguiente, n+1)
		}
	})
	return siguiente
}

// etiquetasDelReparto junta los árboles de etiquetas en uno y pone /MarkInfo si
// todo lo que va estaba marcado.
func (e *PDFEnsamblador) etiquetasDelReparto(catalogo pdfDict, partes []parteCopiada) {
	raiz := pdfDict{"Type": pdfName("StructTreeRoot")}
	num := e.reservar()
	var hijos, nums pdfArray
	marcados, conPaginas, siguiente := 0, 0, int64(0)
	for _, p := range partes {
		if len(p.indices) == 0 {
			continue
		}
		conPaginas++
		arbol := p.doc.arbolDeEtiquetas()
		if arbol == nil {
			continue
		}
		// El /P de los elementos de arriba apunta a la raíz de su documento: que
		// apunte a esta, y no arrastre la vieja entera.
		if ref, ok := p.doc.catalogo()["StructTreeRoot"].(pdfRef); ok {
			e.copiados[origenObj{doc: p.doc, num: ref.Num}] = num
		}
		poda := &podaDeEtiquetas{e: e, parte: p, estados: map[int]estadoEtiqueta{}}
		k, estado := arbol["K"], etiquetaVa
		if !p.entera() {
			k, estado = poda.podar(arbol["K"], 0, 0)
		}
		if estado == etiquetaNoVa || k == nil {
			continue
		}
		suyos := e.hijosDeRaiz(p.doc, k)
		if len(suyos) == 0 {
			continue
		}
		e.ponerIdioma(p.doc, suyos, catalogo["Lang"])
		hijos = append(hijos, suyos...)
		desfase := max(e.union[p.doc].claves, 0)
		p.doc.recorrerArbol(arbol["ParentTree"], "Nums", func(clave, valor pdfObj) {
			n, ok := comoEntero(clave)
			if v := poda.padres(valor); ok && v != nil {
				nums = append(nums, n+desfase, v)
				siguiente = max(siguiente, n+desfase+1)
			}
		})
		e.unirMapasDeEtiquetas(raiz, p.doc, arbol)
		if m, _ := p.doc.resolver(p.doc.catalogo()["MarkInfo"]).(pdfDict); m != nil {
			if si, _ := p.doc.resolver(m["Marked"]).(bool); si {
				marcados++
			}
		}
	}
	if len(hijos) == 0 {
		return // num queda a null, que nadie nombra
	}
	raiz["K"] = hijos
	raiz["ParentTree"] = pdfDict{"Nums": nums}
	raiz["ParentTreeNextKey"] = siguiente
	e.cuerpos[num-1] = objetoSalida{valor: raiz}
	catalogo["StructTreeRoot"] = pdfRef{Num: num}
	if marcados == conPaginas {
		catalogo["MarkInfo"] = pdfDict{"Marked": true}
	}
}

// hijosDeRaiz copia los elementos de arriba, vengan sueltos o en un array.
func (e *PDFEnsamblador) hijosDeRaiz(doc *PDFDoc, k pdfObj) pdfArray {
	lista, esArray := doc.resolver(k).(pdfArray)
	if !esArray {
		lista = pdfArray{k}
	}
	copia, _ := e.copiarValor(doc, lista).(pdfArray)
	return copia
}

// ponerIdioma baja el idioma del documento a sus elementos de arriba si no es el
// del nuevo: al unir uno en francés a otro en español, cada parte se lee en el
// suyo.
func (e *PDFEnsamblador) ponerIdioma(doc *PDFDoc, hijos pdfArray, comun pdfObj) {
	suyo, _ := doc.resolver(doc.catalogo()["Lang"]).(pdfString)
	if c, _ := comun.(pdfString); len(suyo) == 0 || string(c) == string(suyo) {
		return
	}
	for _, h := range hijos {
		if elem, ok := e.deSalida(h).(pdfDict); ok && elem["Lang"] == nil {
			elem["Lang"] = suyo
		}
	}
}

// unirMapasDeEtiquetas une /RoleMap, /ClassMap y /Namespaces. Si dos documentos
// dan otro papel al mismo nombre, manda el primero.
func (e *PDFEnsamblador) unirMapasDeEtiquetas(raiz pdfDict, doc *PDFDoc, arbol pdfDict) {
	for _, k := range []pdfName{"RoleMap", "ClassMap"} {
		suyo, _ := doc.resolver(arbol[k]).(pdfDict)
		if len(suyo) == 0 {
			continue
		}
		mapa, _ := raiz[k].(pdfDict)
		if mapa == nil {
			mapa = pdfDict{}
			raiz[k] = mapa
		}
		for _, nombre := range slices.Sorted(maps.Keys(suyo)) {
			if _, ya := mapa[nombre]; !ya {
				mapa[nombre] = e.copiarValor(doc, suyo[nombre])
			}
		}
	}
	if ns, _ := doc.resolver(arbol["Namespaces"]).(pdfArray); len(ns) > 0 {
		copia, _ := e.copiarValor(doc, ns).(pdfArray)
		ya, _ := raiz["Namespaces"].(pdfArray)
		raiz["Namespaces"] = append(ya, copia...)
	}
}

// estadoEtiqueta dice si un elemento viaja.
type estadoEtiqueta int

const (
	etiquetaVacia estadoEtiqueta = iota // sin contenido: una celda vacía
	etiquetaVa                          // tiene algo en una página que viaja
	etiquetaNoVa                        // todo lo suyo está en páginas que no
)

// podaDeEtiquetas quita del árbol lo que solo habla de páginas que no viajan. Un
// elemento lleva texto por su cuenta (/ActualText, /Alt, /E, /T): dejarlo sería
// dejar el texto de la página borrada.
type podaDeEtiquetas struct {
	e       *PDFEnsamblador
	parte   parteCopiada
	estados map[int]estadoEtiqueta
	// vacias son, de cada página o formulario, los MCID que ya no tienen contenido.
	vacias map[int]map[int64]bool
}

const maxProfundidadEtiquetas = 200

// podar devuelve lo que queda de `v`, el /K de un elemento o uno de sus valores,
// en objetos del origen. `pag` es la página de la que cuelga si él no dice otra.
func (p *podaDeEtiquetas) podar(v pdfObj, pag, prof int) (pdfObj, estadoEtiqueta) {
	d := p.parte.doc
	if prof > maxProfundidadEtiquetas {
		return nil, etiquetaNoVa
	}
	ref, esRef := v.(pdfRef)
	if esRef {
		if est, visto := p.estados[ref.Num]; visto {
			if est == etiquetaNoVa {
				return nil, est
			}
			return v, est
		}
	}
	switch t := d.resolver(v).(type) {
	case pdfArray:
		return p.podarLista(t, pag, prof)
	case pdfDict:
		if esRef {
			p.estados[ref.Num] = etiquetaVacia // corta un ciclo
		}
		queda, est := p.podarDiccionario(t, ref, esRef, pag, prof)
		if esRef {
			p.estados[ref.Num] = est
			if est == etiquetaNoVa {
				p.excluir(ref.Num)
				return nil, est
			}
			return v, est
		}
		if est == etiquetaNoVa {
			return nil, est
		}
		return queda, est
	case nil, pdfNull:
		return nil, etiquetaVacia
	}
	// Un MCID: contenido marcado de la página.
	if mcid, _ := comoEntero(d.resolver(v)); p.paginaVa(pag) && !p.vacias[pag][mcid] {
		return v, etiquetaVa
	}
	return nil, etiquetaNoVa
}

// paginaVa: una página que no se dice cuál es se da por que va.
func (p *podaDeEtiquetas) paginaVa(num int) bool { return num == 0 || p.parte.nums[num] }

func (p *podaDeEtiquetas) excluir(num int) {
	if p.e.excluidos == nil {
		p.e.excluidos = map[origenObj]bool{}
	}
	p.e.excluidos[origenObj{doc: p.parte.doc, num: num}] = true
}

func (p *podaDeEtiquetas) podarLista(lista pdfArray, pag, prof int) (pdfObj, estadoEtiqueta) {
	out, total := pdfArray{}, etiquetaVacia
	for _, x := range lista {
		queda, est := p.podar(x, pag, prof+1)
		switch {
		case est == etiquetaVa:
			total = etiquetaVa
		case est == etiquetaNoVa && total == etiquetaVacia:
			total = etiquetaNoVa
		}
		if queda != nil {
			out = append(out, queda)
		}
	}
	return out, total
}

// podarDiccionario trata un elemento de estructura o una referencia a contenido
// (/MCR) o a un objeto (/OBJR). En uno indirecto, lo que cambia va en un parche.
func (p *podaDeEtiquetas) podarDiccionario(t pdfDict, ref pdfRef, esRef bool, pag, prof int) (pdfObj, estadoEtiqueta) {
	d := p.parte.doc
	if pg, ok := t["Pg"].(pdfRef); ok {
		pag = pg.Num
	}
	tipo, _ := d.resolver(t["Type"]).(pdfName)
	if tipo == "MCR" || tipo == "OBJR" {
		obj, _ := t["Obj"].(pdfRef)
		de := pag
		if st, ok := t["Stm"].(pdfRef); ok {
			de = st.Num
		}
		mcid, marca := comoEntero(d.resolver(t["MCID"]))
		if !p.paginaVa(pag) || p.e.excluidos[origenObj{doc: d, num: obj.Num}] || marca && p.vacias[de][mcid] {
			return nil, etiquetaNoVa
		}
		return t, etiquetaVa
	}
	hijos, est := p.podar(t["K"], pag, prof+1)
	if est == etiquetaVacia && !p.paginaVa(pag) {
		est = etiquetaNoVa
	}
	if est == etiquetaNoVa {
		return nil, est
	}
	antes, despues := p.cuantos(t["K"]), p.cuantos(hijos)
	pgVa := true
	if pg, ok := t["Pg"].(pdfRef); ok {
		pgVa = p.paginaVa(pg.Num)
	}
	if antes == despues && pgVa {
		return t, est
	}
	// Un elemento a caballo entre una página que va y otra que no: se quedan sus
	// hijos de la que va, y fuera el texto que repite el conjunto.
	recortar := func(copia pdfDict, k pdfObj) {
		for _, clave := range []pdfName{"ActualText", "Alt", "E"} {
			delete(copia, clave)
		}
		if !pgVa {
			delete(copia, "Pg")
		}
		if k == nil {
			delete(copia, "K")
		} else {
			copia["K"] = k
		}
	}
	if esRef {
		p.e.Parchear(d, ref.Num, func(e *PDFEnsamblador, dict pdfDict) {
			recortar(dict, e.copiarValor(d, hijos))
		})
		return t, est
	}
	copia := copiaLlana(t)
	recortar(copia, hijos)
	return copia, est
}

// cuantos valores tiene un /K.
func (p *podaDeEtiquetas) cuantos(k pdfObj) int {
	if k == nil {
		return 0
	}
	if lista, ok := p.parte.doc.resolver(k).(pdfArray); ok {
		return len(lista)
	}
	return 1
}

// padres copia el valor de una entrada del /ParentTree: el elemento de un objeto,
// o los de cada contenido marcado de una página, en su sitio: el hueco del que no
// va queda a null, porque el MCID es la posición. nil si no queda ninguno.
func (p *podaDeEtiquetas) padres(v pdfObj) pdfObj {
	d := p.parte.doc
	va := func(x pdfObj) bool {
		r, ok := x.(pdfRef)
		if !ok || p.e.excluidos[origenObj{doc: d, num: r.Num}] {
			return false
		}
		_, esDict := d.resolver(x).(pdfDict)
		// Con páginas de menos, solo los elementos a los que se llega desde la
		// raíz: otro suelto arrastraría lo suyo sin podar.
		_, visto := p.estados[r.Num]
		return esDict && (visto || p.parte.entera())
	}
	lista, ok := d.resolver(v).(pdfArray)
	if !ok {
		if va(v) {
			return p.e.copiarValor(d, v)
		}
		return nil
	}
	out, alguno := make(pdfArray, len(lista)), false
	for i, x := range lista {
		out[i] = pdfNull{}
		if va(x) {
			out[i], alguno = p.e.copiarValor(d, x), true
		}
	}
	if !alguno {
		return nil
	}
	return out
}

// podarEtiquetas quita del árbol de accesibilidad lo que hablaba de los objetos excluidos y del
// contenido marcado que se ha vaciado: lleva su texto. El árbol nuevo va a `otros`.
func (e *PDFEnsamblador) podarEtiquetas(d *PDFDoc, vacias map[int]map[int64]bool, otros map[uintptr]pdfDict) {
	arbol := d.arbolDeEtiquetas()
	if arbol == nil {
		return
	}
	parte := parteCopiada{doc: d, nums: map[int]bool{}}
	for _, p := range d.paginas {
		parte.nums[p.num] = true
	}
	poda := &podaDeEtiquetas{e: e, parte: parte, estados: map[int]estadoEtiqueta{}, vacias: vacias}
	nuevo := copiaLlana(arbol)
	if nuevo["K"], _ = poda.podar(arbol["K"], 0, 0); nuevo["K"] == nil {
		delete(nuevo, "K")
	}
	// En la lista de una página el puesto es el MCID: el hueco se queda.
	nums := pdfArray{}
	d.recorrerArbol(arbol["ParentTree"], "Nums", func(clave, valor pdfObj) {
		if lista, ok := d.resolver(valor).(pdfArray); ok {
			lista = slices.Clone(lista)
			for i, x := range lista {
				if e.excluidos[origenObj{doc: d, num: numDeRef(x)}] {
					lista[i] = pdfNull{}
				}
			}
			valor = lista
		}
		nums = append(nums, clave, valor)
	})
	nuevo["ParentTree"] = pdfDict{"Nums": nums}
	otros[identidadDe(arbol)] = nuevo
}
