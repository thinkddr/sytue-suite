// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Lo que el documento ES cuando cambian sus páginas: borrar, extraer y unir.
//
// Girar o anotar conserva el catálogo entero (conservarCatalogo). Con páginas de
// menos, o de varios documentos, no se podía copiar tal cual, y hasta el
// 2026-12-21 solo viajaban el formulario y las capas: borrar una página dejaba
// el documento sin marcadores, sin rótulos de página, sin idioma, sin las
// etiquetas que lee un lector de pantalla y sin sus adjuntos, y al unir dos, los
// enlaces internos por nombre dejaban de ir a ningún sitio.
//
//   - BORRAR es el mismo documento con menos páginas: conserva todo menos lo que
//     habla de las borradas.
//   - EXTRAER es una parte que se manda a otro: lo mismo, sin los ficheros
//     adjuntos ni los marcadores de lo que no va.
//   - UNIR junta los marcadores, los rótulos, las etiquetas y los adjuntos de
//     cada uno, con los destinos por nombre resueltos: «section.1» está en
//     todos los que salen de LaTeX.
//   - INSERTAR es el mismo documento con más páginas: conserva todo lo suyo y
//     junta lo de las páginas que vienen de otro, como al unir.
//   - REEMPLAZAR es el mismo documento con otras páginas en el sitio de algunas: lo que
//     llevaba a las viejas lleva a las nuevas, y de sus documentos no viaja nada más.
//
// De una página que no va no puede quedar nada: ni el título de su marcador, ni
// el /ActualText de sus etiquetas, ni su destino con nombre. El XMP y el /Info
// tampoco viajan, como en el resto de operaciones (claveQueNoViaja); el título,
// si sigue siendo el mismo documento (propiedadesQueViajan).
package pdf

import (
	"slices"
)

// reparto es la operación que cambia las páginas.
type reparto int

const (
	repartoNinguno reparto = iota
	repartoBorrar
	repartoExtraer
	repartoUnir
	repartoInsertar
	repartoReemplazar
)

// mismoDocumento dice si el resultado sigue siendo el documento, con más páginas, con
// menos o con otras.
func (r reparto) mismoDocumento() bool {
	return r == repartoBorrar || r == repartoInsertar || r == repartoReemplazar
}

// deVarios dice si puede llevar páginas de más de un documento.
func (r reparto) deVarios() bool {
	return r == repartoUnir || r == repartoInsertar || r == repartoReemplazar
}

// ajusteDeUnion es lo que hay que cambiar en lo que se copia de un documento que
// se une a otros.
type ajusteDeUnion struct {
	// explicitos: los destinos por nombre se escriben resueltos.
	explicitos bool
	// claves se suma a los /StructParents y /StructParent, que son índices en el
	// árbol de etiquetas de SU documento. -1 los quita: no tiene árbol.
	claves int64
}

// prepararUnion decide los ajustes de cada documento, antes de copiar nada.
func (e *PDFEnsamblador) prepararUnion(docs []*PDFDoc) {
	e.reparto = repartoUnir
	e.union = map[*PDFDoc]ajusteDeUnion{}
	siguiente := int64(0)
	for i, d := range docs {
		if _, ya := e.union[d]; ya {
			continue // el mismo documento dos veces comparte lo suyo
		}
		a := ajusteDeUnion{explicitos: i > 0, claves: -1}
		if arbol := d.arbolDeEtiquetas(); arbol != nil {
			a.claves = siguiente
			siguiente += d.siguienteClaveDeEtiquetas(arbol)
		}
		e.union[d] = a
	}
}

// ajustarCopia aplica los ajustes de la unión a un diccionario ya copiado.
func (e *PDFEnsamblador) ajustarCopia(doc *PDFDoc, origen, copia pdfDict) {
	if e.grises != nil {
		e.grises.ajustar(e, origen, copia)
	}
	if e.letras != nil {
		e.letras.ajustar(e, doc, origen, copia)
	}
	if e.archivo != nil {
		e.archivo.ajustar(doc, origen, copia)
	}
	if e.tamano != nil {
		e.tamano.elemento(e, doc, origen, copia)
	}
	a, hay := e.union[doc]
	if !hay {
		return
	}
	for _, k := range []pdfName{"StructParents", "StructParent"} {
		n, ok := comoEntero(doc.resolver(origen[k]))
		switch {
		case !ok:
		case a.claves < 0:
			delete(copia, k)
		default:
			copia[k] = n + a.claves
		}
	}
	if !a.explicitos {
		return
	}
	if d, ok := e.destinoExplicito(doc, origen["Dest"]); ok {
		copia["Dest"] = d
	}
	if s, _ := doc.resolver(origen["S"]).(pdfName); s == "GoTo" {
		if d, ok := e.destinoExplicito(doc, origen["D"]); ok {
			copia["D"] = d
		}
	}
}

// destinoExplicito resuelve un destino por nombre y lo copia. false si no lo es o
// su documento no lo define.
func (e *PDFEnsamblador) destinoExplicito(doc *PDFDoc, v pdfObj) (pdfObj, bool) {
	nombre := comoCadena(doc.resolver(v))
	if nombre == "" {
		return nil, false
	}
	d, ok := doc.resolver(doc.destinoConNombre(nombre)).(pdfArray)
	if !ok {
		return nil, false
	}
	return e.copiarValor(doc, d), true
}

// parteCopiada son las páginas de un documento que van en el nuevo.
type parteCopiada struct {
	doc     *PDFDoc
	indices map[int]bool // por su orden en el documento
	nums    map[int]bool // por su número de objeto
	// sustituidas son las que no van pero tienen otra en su sitio.
	sustituidas map[int]bool
}

func (p parteCopiada) entera() bool { return len(p.indices) == p.doc.NumPaginas() }

// completa: cada página va o tiene otra en su sitio, así que ningún destino se pierde.
func (p parteCopiada) completa() bool {
	return len(p.indices)+len(p.sustituidas) == p.doc.NumPaginas()
}

// partesCopiadas agrupa las páginas añadidas por documento, en el orden en que
// aparece cada uno.
func (e *PDFEnsamblador) partesCopiadas() []parteCopiada {
	var partes []parteCopiada
	donde := map[*PDFDoc]int{}
	if e.base != nil {
		// Está aunque no le quede ninguna página suya: el documento sigue siendo él.
		donde[e.base] = 0
		partes = append(partes, parteCopiada{
			doc: e.base, indices: map[int]bool{}, nums: map[int]bool{}, sustituidas: e.sustituidas,
		})
	}
	for _, pp := range e.pendientes {
		if pp.origen == nil {
			continue
		}
		i, ya := donde[pp.origen]
		if !ya {
			i = len(partes)
			donde[pp.origen] = i
			partes = append(partes, parteCopiada{doc: pp.origen, indices: map[int]bool{}, nums: map[int]bool{}})
		}
		partes[i].indices[pp.indice] = true
		if pp.p.num != 0 {
			partes[i].nums[pp.p.num] = true
		}
	}
	return partes
}

// catalogoDelReparto pone en el catálogo lo que queda del de cada documento. Va
// detrás de combinarCatalogos, que ya puso el formulario y las capas.
func (e *PDFEnsamblador) catalogoDelReparto(catalogo pdfDict) {
	partes := e.partesCopiadas()
	if len(partes) == 0 {
		return
	}
	primero := partes[0].doc.catalogo()
	propias := []pdfName{"PageLayout", "PageMode", "ViewerPreferences", "Extensions"}
	if e.reparto != repartoUnir {
		propias = append(propias, "Lang", "OutputIntents", "URI")
	}
	if e.reparto.mismoDocumento() {
		propias = append(propias, "AA", "AF", "Collection", "Requirements")
	}
	for _, k := range propias {
		if v, hay := primero[k]; hay && catalogo[k] == nil {
			catalogo[k] = e.copiarValor(partes[0].doc, v)
		}
	}
	if e.reparto == repartoUnir {
		if v, mismo := idiomaComun(partes); mismo {
			catalogo["Lang"] = v
		}
	} else if a := e.aperturaQueQueda(partes[0], primero["OpenAction"]); a != nil {
		catalogo["OpenAction"] = a
	}
	if n := e.nombresDelReparto(partes); len(n) > 0 {
		catalogo["Names"] = n
	}
	if tabla, ok := partes[0].doc.resolver(primero["Dests"]).(pdfDict); ok {
		if d := e.destinosQueQuedan(partes[0], tabla); len(d) > 0 {
			catalogo["Dests"] = d
		}
	}
	if r := e.rotulosDelReparto(); r != nil {
		catalogo["PageLabels"] = r
	}
	e.etiquetasDelReparto(catalogo, partes)
	if ref, ok := e.marcadoresDelReparto(partes); ok {
		catalogo["Outlines"] = ref
	}
	e.articulosDelReparto(catalogo, partes)
	// Abrir enseñando un panel que ya no tiene nada.
	nombres, _ := e.deSalida(catalogo["Names"]).(pdfDict)
	switch modo, _ := catalogo["PageMode"].(pdfName); {
	case modo == "UseOutlines" && catalogo["Outlines"] == nil,
		modo == "UseAttachments" && nombres["EmbeddedFiles"] == nil,
		modo == "UseOC" && catalogo["OCProperties"] == nil:
		delete(catalogo, "PageMode")
	}
}

// catalogo es el /Root del documento.
func (d *PDFDoc) catalogo() pdfDict {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	return raiz
}

// idiomaComun es el /Lang de los documentos unidos si todos dicen el mismo.
func idiomaComun(partes []parteCopiada) (pdfObj, bool) {
	var comun pdfString
	for i, p := range partes {
		s, _ := p.doc.resolver(p.doc.catalogo()["Lang"]).(pdfString)
		if len(s) == 0 || (i > 0 && string(s) != string(comun)) {
			return nil, false
		}
		comun = s
	}
	return comun, true
}

// --- Destinos -------------------------------------------------------------------

// destinoQueda dice si un destino va a una página que viaja.
func (p parteCopiada) destinoQueda(dest pdfObj, porObjeto map[int]int) bool {
	n := p.doc.paginaDeDestino(dest, porObjeto)
	return n >= 0 && (p.indices[n] || p.sustituidas[n] || p.nums[p.doc.paginas[n].num])
}

// aperturaQueQueda copia el /OpenAction: un destino o un salto si su página
// viaja, y cualquier otra acción solo si es el mismo documento.
func (e *PDFEnsamblador) aperturaQueQueda(p parteCopiada, v pdfObj) pdfObj {
	if v == nil {
		return nil
	}
	dest := v
	if accion, ok := p.doc.resolver(v).(pdfDict); ok {
		s, _ := p.doc.resolver(accion["S"]).(pdfName)
		if s != "GoTo" {
			if e.reparto.mismoDocumento() {
				return e.copiarValor(p.doc, v)
			}
			return nil
		}
		dest = accion["D"]
	}
	if !p.destinoQueda(dest, p.doc.paginaPorObjeto()) {
		return nil
	}
	return e.copiarValor(p.doc, v)
}

// destinosQueQuedan es el /Dests llano de PDF 1.1 sin los de páginas que no van.
func (e *PDFEnsamblador) destinosQueQuedan(p parteCopiada, tabla pdfDict) pdfDict {
	porObjeto := p.doc.paginaPorObjeto()
	out := pdfDict{}
	for _, k := range clavesOrdenadas(tabla) {
		if p.destinoQueda(p.doc.desenvolverDestino(tabla[k]), porObjeto) {
			out[k] = e.copiarValor(p.doc, tabla[k])
		}
	}
	return out
}

// nombresDelReparto es el /Names nuevo: los destinos que quedan, los adjuntos y
// lo demás que pueda viajar.
func (e *PDFEnsamblador) nombresDelReparto(partes []parteCopiada) pdfDict {
	p := partes[0]
	nombres, _ := p.doc.resolver(p.doc.catalogo()["Names"]).(pdfDict)
	nombres = e.queViaja(nombres)
	out := pdfDict{}
	// Los destinos del primero siguen llamándose igual: un enlace de fuera a
	// «informe.pdf#anexo» sigue valiendo.
	if d := e.arbolDeDestinos(p, nombres); d != nil {
		out["Dests"] = d
	}
	if e.reparto.deVarios() {
		if hojas := e.adjuntosDeTodos(partes); len(hojas) > 0 {
			out["EmbeddedFiles"] = arbolPlano(e, hojas)
		}
	}
	if e.reparto == repartoUnir {
		return out
	}
	siguen := []pdfName{"JavaScript"}
	if e.reparto.mismoDocumento() {
		siguen = append(siguen, "AlternatePresentations", "Renditions")
	}
	if e.reparto == repartoBorrar {
		siguen = append(siguen, "EmbeddedFiles")
	}
	for _, k := range siguen {
		if v, hay := nombres[k]; hay {
			out[k] = e.copiarValor(p.doc, v)
		}
	}
	return out
}

// adjuntosDeTodos junta los adjuntos de los documentos, cada uno con una clave que
// no se repita.
func (e *PDFEnsamblador) adjuntosDeTodos(partes []parteCopiada) []hojaDeNombres {
	var hojas []hojaDeNombres
	for i, p := range partes {
		if p.doc == e.repetidas || (p.doc != e.base && !p.entera()) || (i > 0 && e.reparto == repartoReemplazar) {
			// Los suyos ya van, o de él solo se han pedido unas páginas.
			continue
		}
		nombres, _ := p.doc.resolver(p.doc.catalogo()["Names"]).(pdfDict)
		arbol, _ := p.doc.resolver(nombres["EmbeddedFiles"]).(pdfDict)
		suyas, _ := p.doc.hojasDelArbolDeNombres(arbol, 0)
		for _, h := range suyas {
			if i > 0 {
				h.clave = claveLibre(hojas, h.clave)
				h.cruda = cadenaDeNombre(h.clave)
			}
			hojas = append(hojas, hojaDeNombres{clave: h.clave, cruda: h.cruda, valor: e.copiarValor(p.doc, h.valor)})
		}
	}
	return hojas
}

// arbolDeDestinos es el árbol de destinos con nombre sin los de páginas que no
// van, o nil si no queda ninguno.
func (e *PDFEnsamblador) arbolDeDestinos(p parteCopiada, nombres pdfDict) pdfObj {
	porObjeto := p.doc.paginaPorObjeto()
	var hojas []hojaDeNombres
	p.doc.recorrerArbol(nombres["Dests"], "Names", func(clave, valor pdfObj) {
		cruda, ok := clave.(pdfString)
		if ok && p.destinoQueda(p.doc.desenvolverDestino(valor), porObjeto) {
			hojas = append(hojas, hojaDeNombres{cruda: cruda, valor: e.copiarValor(p.doc, valor)})
		}
	})
	if len(hojas) == 0 {
		return nil
	}
	return arbolPlano(e, hojas)
}

// maxHojasDeArbol corta un árbol de nombres o de números absurdo.
const maxHojasDeArbol = 1 << 20

// recorrerArbol llama a f con cada par de un árbol de nombres (`tabla` es
// /Names) o de números (/Nums), en su orden (§7.9.6 y §7.9.7).
func (d *PDFDoc) recorrerArbol(raiz pdfObj, tabla pdfName, f func(clave, valor pdfObj)) {
	vistos, quedan := map[int]bool{}, maxHojasDeArbol
	var bajar func(v pdfObj, prof int)
	bajar = func(v pdfObj, prof int) {
		if r, ok := v.(pdfRef); ok {
			if vistos[r.Num] {
				return
			}
			vistos[r.Num] = true
		}
		nodo, ok := d.resolver(v).(pdfDict)
		if !ok || prof > 32 {
			return
		}
		pares, _ := d.resolver(nodo[tabla]).(pdfArray)
		for i := 0; i+1 < len(pares) && quedan > 0; i += 2 {
			quedan--
			f(d.resolver(pares[i]), pares[i+1])
		}
		hijos, _ := d.resolver(nodo["Kids"]).(pdfArray)
		for _, h := range hijos {
			bajar(h, prof+1)
		}
	}
	bajar(raiz, 0)
}

// --- Rótulos de página ------------------------------------------------------------

// tramoDeRotulos es un tramo de /PageLabels: desde qué página y cómo se numera.
type tramoDeRotulos struct {
	desde int
	dict  pdfDict
}

// tramosDeRotulos lee /PageLabels, en orden. nil si el documento no lo trae.
func (d *PDFDoc) tramosDeRotulos() []tramoDeRotulos {
	var tramos []tramoDeRotulos
	d.recorrerArbol(d.catalogo()["PageLabels"], "Nums", func(clave, valor pdfObj) {
		n, ok := comoInt(clave)
		dict, esDict := d.resolver(valor).(pdfDict)
		if ok && esDict && n >= 0 {
			tramos = append(tramos, tramoDeRotulos{n, dict})
		}
	})
	slices.SortStableFunc(tramos, func(a, b tramoDeRotulos) int { return a.desde - b.desde })
	return tramos
}

// rotulosDelReparto numera las páginas nuevas. Al borrar, cada tramo sigue
// empezando donde empezaba y las páginas se corren: el prólogo va de la i a la
// iii y el cuerpo desde el 1. Al insertar es igual, y las nuevas siguen la cuenta de
// las que tienen delante. Al extraer y al unir, cada página lleva el rótulo que
// tenía. nil si ningún documento los trae.
func (e *PDFEnsamblador) rotulosDelReparto() pdfObj {
	if e.base != nil {
		return e.rotulosDelBase()
	}
	tramos := map[*PDFDoc][]tramoDeRotulos{}
	hay := false
	for _, pp := range e.pendientes {
		if _, ya := tramos[pp.origen]; ya || pp.origen == nil {
			continue
		}
		tramos[pp.origen] = pp.origen.tramosDeRotulos()
		hay = hay || len(tramos[pp.origen]) > 0
	}
	if !hay {
		return nil
	}
	var nums pdfArray
	var antes struct {
		doc   *PDFDoc
		tramo int
		n     int
	}
	for i, pp := range e.pendientes {
		n := pp.indice
		t := -1 // sin tramo: 1, 2, 3…
		for j, x := range tramos[pp.origen] {
			if x.desde <= n {
				t = j
			}
		}
		sigue := i > 0 && antes.doc == pp.origen && antes.tramo == t && n > antes.n &&
			(n == antes.n+1 || e.reparto == repartoBorrar)
		antes.doc, antes.tramo, antes.n = pp.origen, t, n
		if sigue {
			continue
		}
		tramo := tramoDeRotulos{0, pdfDict{"S": pdfName("D")}}
		if t >= 0 {
			tramo = tramos[pp.origen][t]
		}
		avance := n - tramo.desde
		if e.reparto == repartoBorrar {
			avance = 0
		}
		nums = append(nums, int64(i), e.rotuloDesde(pp.origen, tramo, avance))
	}
	return pdfDict{"Nums": nums}
}

// rotulosDelBase corre los tramos del documento que recibe las páginas: cada uno
// empieza donde quedó su primera página, o la que la reemplaza, y el primero, en la
// primera del resultado.
func (e *PDFEnsamblador) rotulosDelBase() pdfObj {
	var nums pdfArray
	tramos := e.base.tramosDeRotulos()
	for i := range e.pendientes {
		indice, suya := e.pendientes[i].enBase(e.base)
		if !suya {
			continue
		}
		n := 0
		for n < len(tramos) && tramos[n].desde <= indice {
			n++
		}
		if n == 0 {
			continue
		}
		desde := int64(i)
		if len(nums) == 0 {
			desde = 0
		}
		nums = append(nums, desde, e.rotuloDesde(e.base, tramos[n-1], 0))
		tramos = tramos[n:]
	}
	if len(nums) == 0 {
		return nil
	}
	return pdfDict{"Nums": nums}
}

// rotuloDesde es el rótulo de un tramo que empieza `avance` páginas después.
func (e *PDFEnsamblador) rotuloDesde(doc *PDFDoc, t tramoDeRotulos, avance int) pdfDict {
	rotulo := pdfDict{}
	for _, k := range []pdfName{"S", "P"} {
		if v, hay := t.dict[k]; hay {
			rotulo[k] = e.copiarValor(doc, doc.resolver(v))
		}
	}
	primero, ok := comoEntero(doc.resolver(t.dict["St"]))
	if !ok || primero < 1 {
		primero = 1
	}
	if primero += int64(avance); primero != 1 {
		rotulo["St"] = primero
	}
	return rotulo
}
