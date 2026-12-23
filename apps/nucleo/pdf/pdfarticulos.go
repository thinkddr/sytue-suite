// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
)

/*
Los artículos (ISO 32000-2, §12.4.3): cajas que se leen una detrás de otra aunque estén en
columnas o páginas distintas, como la noticia de un periódico que sigue en la página seis.

Cada artículo es un hilo de /Threads con la primera caja (/F); las cajas forman un círculo
(/N y /V), y cada página lista las suyas en /B.

Al borrar, extraer o unir páginas las cajas no se copian: se vuelven a enlazar las que viajan
(articulosQueQuedan). Copiarlas arrastraba el hilo entero, con su título y su autor, de unas
páginas que ya no estaban.
*/

// maxCajasDeArticulos acota las de todo el documento.
const maxCajasDeArticulos = 100_000

// ErrSinArticulo: el documento no tiene ese artículo.
var ErrSinArticulo = &OperationFailure{Status: 404, Code: "pdf_article_missing", Message: "The document has no such article."}

// Articulo es uno con sus cajas en el orden en que se lee. Sin cajas, está roto.
type Articulo struct {
	Titulo string           `json:"titulo"`
	Cajas  []CajaDeArticulo `json:"cajas"`
}

// CajaDeArticulo es un trozo de una página, en sus coordenadas.
type CajaDeArticulo struct {
	Pagina int        `json:"pagina"`
	Rect   [4]float64 `json:"rect"`
}

// CambioDeArticulo pone uno nuevo (sin Cual) con su título y sus cajas, le cambia al número
// Cual de ArticulosDelDocumento lo que se diga, o lo quita.
type CambioDeArticulo struct {
	Cual   *int             `json:"cual,omitempty"`
	Titulo string           `json:"titulo,omitempty"`
	Cajas  []CajaDeArticulo `json:"cajas,omitempty"`
	Quitar bool             `json:"quitar,omitempty"`
}

// ArticulosDelDocumento los lista en el orden en que están.
func (d *PDFDoc) ArticulosDelDocumento() []Articulo {
	hilos := d.hilos()
	out := make([]Articulo, 0, len(hilos))
	for _, h := range hilos {
		info, _ := d.resolver(h.dict["I"]).(pdfDict)
		a := Articulo{Titulo: recortarMetadato(textoDeObjeto(d, info["Title"])), Cajas: make([]CajaDeArticulo, len(h.cajas))}
		for i, c := range h.cajas {
			a.Cajas[i] = c.CajaDeArticulo
		}
		out = append(out, a)
	}
	return out
}

type hiloDeLectura struct {
	// num es su objeto, 0 si va escrito dentro de /Threads, y lugar, su puesto allí.
	num, lugar int
	dict       pdfDict
	cajas      []cajaDeHilo
	// sueltas son las que no se pueden ver: sin área o en ninguna página.
	sueltas []int
}

type cajaDeHilo struct {
	CajaDeArticulo
	num  int
	dict pdfDict
}

// hilos lee los de /Threads. Una caja es de un solo hilo, así que un círculo mal cerrado se
// corta donde vuelve a una ya vista.
func (d *PDFDoc) hilos() []hiloDeLectura {
	lista := arrayResuelto(d, d.catalogo()["Threads"])
	if len(lista) == 0 {
		return nil
	}
	porObjeto := d.paginaPorObjeto()
	vistos := map[int]bool{}
	var out []hiloDeLectura
	for i, v := range lista {
		h := hiloDeLectura{num: max(numDeRef(v), 0), lugar: i}
		var ok bool
		if h.dict, ok = d.resolver(v).(pdfDict); !ok || h.num != 0 && vistos[h.num] {
			continue
		}
		vistos[h.num] = true
		for sigue := h.dict["F"]; len(vistos) < maxCajasDeArticulos; {
			num := numDeRef(sigue)
			caja, ok := d.resolver(sigue).(pdfDict)
			if num <= 0 || vistos[num] || !ok {
				break
			}
			vistos[num] = true
			c := cajaDeHilo{num: num, dict: caja}
			pagina, esta := porObjeto[numDeRef(caja["P"])]
			c.Pagina = pagina
			if c.Rect, ok = d.rectConArea(caja["R"]); ok && esta {
				h.cajas = append(h.cajas, c)
			} else {
				h.sueltas = append(h.sueltas, num)
			}
			sigue = caja["N"]
		}
		out = append(out, h)
	}
	return out
}

// --- Cambiarlos -----------------------------------------------------------------------

// CambiarArticuloPDF lo hace anexado.
func CambiarArticuloPDF(doc *PDFDoc, c CambioDeArticulo) ([]byte, error) {
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return d.anexarArticulo(c) })
}

func (d *PDFDoc) anexarArticulo(c CambioDeArticulo) ([]byte, error) {
	catalogo, raiz, err := d.catalogoAnexable()
	if err != nil {
		return nil, err
	}
	h, err := d.hiloQueCambia(c)
	if err != nil {
		return nil, err
	}
	e, err := nuevoAnexo(d)
	if err != nil {
		return nil, err
	}
	x := cambioDeHilo{doc: d, e: e, viejos: len(e.cuerpos), cambiados: map[int]objetoSalida{}, hilo: h}
	lista := arrayResuelto(d, catalogo["Threads"])
	if c.Quitar {
		x.ponerCajas(0, nil)
		lista = slices.Delete(lista, h.lugar, h.lugar+1)
		if h.num != 0 {
			x.escribir(h.num, pdfNull{})
		}
	} else {
		hilo := pdfRef{Num: x.poner(recortarMetadato(c.Titulo), c.Cajas)}
		if h.lugar < 0 {
			lista = append(lista, hilo)
		} else {
			lista[h.lugar] = hilo
		}
	}
	// La norma pide que la lista sea un objeto suyo.
	switch ref, ok := catalogo["Threads"].(pdfRef); {
	case len(lista) == 0:
		delete(catalogo, "Threads")
	case ok:
		x.escribir(ref.Num, lista)
	default:
		num := e.reservar()
		x.escribir(num, lista)
		catalogo["Threads"] = pdfRef{Num: num}
	}
	x.escribir(raiz, catalogo)
	return anexar(d, e, x.cambiados)
}

// hiloQueCambia es el que dice c, o uno nuevo, si lo que se pide vale.
func (d *PDFDoc) hiloQueCambia(c CambioDeArticulo) (hiloDeLectura, error) {
	h := hiloDeLectura{lugar: -1, dict: pdfDict{"Type": pdfName("Thread")}}
	if c.Cual != nil {
		hilos := d.hilos()
		if *c.Cual < 0 || *c.Cual >= len(hilos) {
			return h, ErrSinArticulo
		}
		h = hilos[*c.Cual]
	} else if recortarMetadato(c.Titulo) == "" || len(c.Cajas) == 0 {
		return h, inputError("A new article needs a title and an area.")
	}
	if len(c.Cajas) > maxCajasDeArticulos {
		return h, inputError(fmt.Sprintf("Too many areas (maximum %d).", maxCajasDeArticulos))
	}
	for _, x := range c.Cajas {
		if x.Pagina < 0 || x.Pagina >= len(d.paginas) || d.paginas[x.Pagina].num == 0 || !sePuedePulsar(x.Rect) {
			return h, inputError("An article needs areas in the pages of the document.")
		}
	}
	return h, nil
}

type cambioDeHilo struct {
	doc       *PDFDoc
	e         *PDFEnsamblador
	hilo      hiloDeLectura
	viejos    int // los objetos que ya había
	cambiados map[int]objetoSalida
}

func (x *cambioDeHilo) escribir(num int, v pdfObj) {
	if num > x.viejos {
		x.e.cuerpos[num-1] = objetoSalida{valor: v}
	} else {
		x.cambiados[num] = objetoSalida{valor: v}
	}
}

// poner le cambia el título o las cajas, si los hay, y devuelve su objeto.
func (x *cambioDeHilo) poner(titulo string, cajas []CajaDeArticulo) int {
	num := x.hilo.num
	if num == 0 {
		num = x.e.reservar()
		// Las que tenía también dicen de qué hilo son.
		if len(cajas) == 0 {
			for _, c := range x.hilo.cajas {
				cajas = append(cajas, c.CajaDeArticulo)
			}
		}
	}
	dict := copiaLlana(x.hilo.dict)
	if titulo != "" {
		info, _ := x.doc.resolver(dict["I"]).(pdfDict)
		info = copiaLlana(info)
		info["Title"] = cadenaDeTexto(titulo)
		x.doc.ponerEnSuObjeto(dict, "I", info, x.cambiados)
	}
	if len(cajas) > 0 {
		dict["F"] = x.ponerCajas(num, cajas)
	}
	x.escribir(num, dict)
	return num
}

// ponerCajas cambia todas las del hilo por esas y devuelve la primera. Se escriben en los
// objetos de las que había: una acción puede llevar a una caja.
func (x *cambioDeHilo) ponerCajas(hilo int, cajas []CajaDeArticulo) pdfObj {
	libres := make([]int, 0, len(x.hilo.cajas)+len(x.hilo.sueltas))
	for _, c := range x.hilo.cajas {
		libres = append(libres, c.num)
	}
	libres = append(libres, x.hilo.sueltas...)
	nums := make([]int, len(cajas))
	enPagina := map[int]pdfArray{}
	for i, c := range cajas {
		if i < len(libres) {
			nums[i] = libres[i]
		} else {
			nums[i] = x.e.reservar()
		}
		p := x.doc.paginas[c.Pagina].num
		enPagina[p] = append(enPagina[p], pdfRef{Num: nums[i]})
	}
	for i, c := range cajas {
		x.escribir(nums[i], enlazarCaja(pdfDict{"Type": pdfName("Bead"), "R": rectPDF(c.Rect)}, hilo, x.doc.paginas[c.Pagina].num, nums, i))
	}
	for _, num := range libres[min(len(cajas), len(libres)):] {
		x.escribir(num, pdfNull{})
	}
	for num := range x.doc.paginaPorObjeto() {
		// La suya, sin lo que hereda.
		dict, _ := x.doc.resolver(pdfRef{Num: num}).(pdfDict)
		habia := arrayResuelto(x.doc, dict["B"])
		quedan := slices.DeleteFunc(slices.Clone(habia), func(v pdfObj) bool { return slices.Contains(libres, numDeRef(v)) })
		if len(quedan) == len(habia) && len(enPagina[num]) == 0 {
			continue
		}
		dict = copiaLlana(dict)
		quedan = append(quedan, enPagina[num]...)
		dict["B"] = quedan
		if len(quedan) == 0 {
			delete(dict, "B")
		}
		x.escribir(num, dict)
	}
	if len(nums) == 0 {
		return nil
	}
	return pdfRef{Num: nums[0]}
}

// enlazarCaja pone a la caja i del círculo su hilo, su página y sus vecinas.
func enlazarCaja(dict pdfDict, hilo, pagina int, nums []int, i int) pdfDict {
	dict["T"], dict["P"] = pdfRef{Num: hilo}, pdfRef{Num: pagina}
	dict["N"], dict["V"] = pdfRef{Num: nums[(i+1)%len(nums)]}, pdfRef{Num: nums[(i+len(nums)-1)%len(nums)]}
	return dict
}

// --- Cuando cambian las páginas ---------------------------------------------------------

// esDeArticulo: los hilos y sus cajas no se copian por donde se nombran; los escribe
// articulosQueQuedan.
func (e *PDFEnsamblador) esDeArticulo(doc *PDFDoc, num int) bool {
	suyos, hecho := e.deArticulos[doc]
	if !hecho {
		for _, h := range doc.hilos() {
			if suyos == nil {
				suyos = map[int]bool{}
			}
			suyos[h.num] = true
			for _, c := range h.cajas {
				suyos[c.num] = true
			}
		}
		if e.deArticulos == nil {
			e.deArticulos = map[*PDFDoc]map[int]bool{}
		}
		e.deArticulos[doc] = suyos
	}
	return suyos[num]
}

// articulosQueQuedan escribe los artículos de esos documentos con las cajas de las páginas que
// han viajado, cada una en la /B de la suya. El que se queda sin ninguna no va, ni su título.
func (e *PDFEnsamblador) articulosQueQuedan(docs ...*PDFDoc) pdfArray {
	var lista pdfArray
	paginas := map[origenObj]int{} // las del documento nuevo; de una repetida, la primera
	for _, pp := range slices.Backward(e.pendientes) {
		paginas[origenObj{doc: pp.origen, num: pp.p.num}] = pp.num
	}
	puestas := map[origenObj]int{} // la página de cada caja
	for _, doc := range docs {
		for _, h := range doc.hilos() {
			if hilo := e.articuloQueQueda(doc, h, paginas, puestas); hilo != 0 {
				lista = append(lista, pdfRef{Num: hilo})
			}
		}
	}
	for i := range e.pendientes {
		pp := &e.pendientes[i]
		if len(puestas) == 0 || pp.origen == nil {
			continue
		}
		var suyas pdfArray
		for _, v := range arrayResuelto(pp.origen, pp.p.dict["B"]) {
			llave := origenObj{doc: pp.origen, num: numDeRef(v)}
			if puestas[llave] == pp.num {
				suyas = append(suyas, pdfRef{Num: e.copiados[llave]})
			}
		}
		if len(suyas) > 0 {
			pp.dict["B"] = suyas
			e.reserializarPendiente(pp)
		}
	}
	return lista
}

// articulosDelReparto pone los de los documentos que se reparten, menos los de uno con páginas
// repetidas y los de las páginas que entran al reemplazar.
func (e *PDFEnsamblador) articulosDelReparto(catalogo pdfDict, partes []parteCopiada) {
	var docs []*PDFDoc
	for i, p := range partes {
		if p.doc != e.repetidas && (i == 0 || e.reparto != repartoReemplazar) {
			docs = append(docs, p.doc)
		}
	}
	e.ponerArticulos(catalogo, docs...)
}

// ponerArticulos los pone en el catálogo, si queda alguno.
func (e *PDFEnsamblador) ponerArticulos(catalogo pdfDict, docs ...*PDFDoc) {
	if lista := e.articulosQueQuedan(docs...); len(lista) > 0 {
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: lista}
		catalogo["Threads"] = pdfRef{Num: num}
	}
}

func (e *PDFEnsamblador) articuloQueQueda(doc *PDFDoc, h hiloDeLectura, paginas, puestas map[origenObj]int) int {
	var nums, suyas []int
	var cajas []cajaDeHilo
	for _, c := range h.cajas {
		if pagina, va := paginas[origenObj{doc: doc, num: doc.paginas[c.Pagina].num}]; va {
			puestas[origenObj{doc: doc, num: c.num}] = pagina
			nums, suyas, cajas = append(nums, e.copiarObjeto(doc, c.num)), append(suyas, pagina), append(cajas, c)
		}
	}
	if len(cajas) == 0 {
		return 0
	}
	var hilo int
	if h.num != 0 {
		hilo = e.copiarObjeto(doc, h.num)
	} else {
		hilo = e.reservar()
	}
	for i, c := range cajas {
		dict := e.copiaSin(doc, c.dict, "N", "V", "T", "P")
		dict["R"] = rectPDF(e.tamano.caja(doc.paginas[c.Pagina].num, c.Rect))
		e.cuerpos[nums[i]-1] = objetoSalida{valor: enlazarCaja(dict, hilo, suyas[i], nums, i)}
	}
	dict := e.copiaSin(doc, h.dict, "F")
	dict["F"] = pdfRef{Num: nums[0]}
	e.cuerpos[hilo-1] = objetoSalida{valor: dict}
	return hilo
}

// copiaSin copia un diccionario del origen sin esas claves.
func (e *PDFEnsamblador) copiaSin(doc *PDFDoc, dict pdfDict, claves ...pdfName) pdfDict {
	quedan := copiaLlana(dict)
	for _, k := range claves {
		delete(quedan, k)
	}
	copia, _ := e.copiarValor(doc, quedan).(pdfDict)
	return copia
}
