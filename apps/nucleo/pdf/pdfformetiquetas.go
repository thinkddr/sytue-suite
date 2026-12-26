// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"maps"
	"slices"
)

// widgetSinEtiqueta es uno recién puesto en una página, que aún no está en el árbol.
type widgetSinEtiqueta struct {
	pagina int
	dict   pdfDict
}

// etiquetarWidgets mete en el árbol de un PDF etiquetado esos widgets, por su número: cada uno
// en su /Form, detrás de lo que se lee antes que él (ISO 14289-1, 7.18.4). Sus páginas ya están
// en cambiados.
func (d *PDFDoc) etiquetarWidgets(e *PDFEnsamblador, cambiados map[int]objetoSalida, widgets map[int]widgetSinEtiqueta) error {
	raiz := d.estructura()
	if raiz == nil || len(widgets) == 0 {
		return nil
	}
	t := &correctorDeEtiquetas{doc: d, e: e, cambiados: cambiados, raiz: raiz, dicts: map[*elementoLeido]pdfDict{}, hijos: map[*elementoLeido]bool{}}
	h := &hojaDelArbol{t: t, indices: d.paginaPorObjeto()}
	porPagina := map[int][]widgetEnPagina{}
	for _, num := range slices.Sorted(maps.Keys(widgets)) {
		w := widgets[num]
		rect, _ := d.rectDeAnotacion(w.dict)
		porPagina[w.pagina] = append(porPagina[w.pagina], widgetEnPagina{num: num, rect: rect})
	}
	clave := d.siguienteClaveDeEtiquetas(raiz.dict)
	var nums pdfArray
	for _, i := range slices.Sorted(maps.Keys(porPagina)) {
		if err := h.abrir(i); err != nil {
			return err
		}
		for _, yo := range h.colgar(porPagina[i]) {
			widgets[yo.hijos[0].objeto].dict["StructParent"] = clave
			nums = append(nums, clave, pdfRef{Num: yo.num})
			clave++
		}
		// Si es lo primero que se pulsa en la hoja, el tabulador va por el árbol.
		hoja, _ := cambiados[d.paginas[i].num].valor.(pdfDict)
		if hoja["Tabs"] == nil && len(d.anotacionesQueSeLeen(d.paginas[i])) == 0 {
			hoja["Tabs"] = pdfName("S")
		}
	}
	t.conDuenos(nums, clave)
	return t.escribir()
}

// conDuenos añade al /ParentTree esas claves, que van detrás de las que tiene.
func (t *correctorDeEtiquetas) conDuenos(nums pdfArray, siguiente int64) {
	raiz := copiaLlana(t.raiz.dict)
	arbol, _ := t.doc.resolver(raiz["ParentTree"]).(pdfDict)
	arbol = copiaLlana(arbol)
	if hojas := arrayResuelto(t.doc, arbol["Kids"]); len(hojas) > 0 {
		num := t.e.reservar()
		t.e.cuerpos[num-1] = objetoSalida{valor: pdfDict{"Nums": nums, "Limits": pdfArray{nums[0], nums[len(nums)-2]}}}
		arbol["Kids"] = append(hojas, pdfRef{Num: num})
	} else {
		arbol["Nums"] = append(arrayResuelto(t.doc, arbol["Nums"]), nums...)
	}
	raiz["ParentTree"], raiz["ParentTreeNextKey"] = arbol, siguiente
	t.raiz.dict, t.hijos[t.raiz] = raiz, true
}

// hojaDelArbol es dónde está en una página lo que lleva el árbol.
type hojaDelArbol struct {
	t *correctorDeEtiquetas
	l *lecturaDePagina
	// indices es el de cada página, por su objeto.
	indices map[int]int
	cajas   map[marcaDeContenido][4]float64
}

func (h *hojaDelArbol) abrir(i int) error {
	d := h.t.doc
	l, err := d.leerPagina(i, nil)
	if err != nil {
		return err
	}
	contenido, err := d.contenidoDePagina(l.pagina)
	if err != nil {
		return err
	}
	h.l, h.cajas = l, map[marcaDeContenido][4]float64{}
	de, _ := d.marcasDePagina(l.pagina, contenido)
	apuntar := func(op string, caja [4]float64) {
		if m, ok := de[op]; ok {
			ya, hay := h.cajas[m]
			if !hay {
				ya = cajaDePuntos(nil)
			}
			h.cajas[m] = cajaQueJunta(ya, h.alDerecho(caja))
		}
	}
	for op, caja := range l.cajas {
		apuntar(op, caja)
	}
	for _, z := range l.piezas {
		if z.tipo == etFigura {
			for _, op := range z.ops {
				apuntar(op, z.caja)
			}
		}
	}
	return nil
}

// alDerecho es esa caja, ya en los ejes de lectura, como si se leyera de izquierda a derecha.
func (h *hojaDelArbol) alDerecho(c [4]float64) [4]float64 {
	if h.l.rtl {
		c[0], c[2] = -c[2], -c[0]
	}
	return c
}

// ocupa es lo que ocupa en esta página algo del árbol, y en cuál está si no está en esta; -1,
// si en ninguna.
func (h *hojaDelArbol) ocupa(k hijoLeido) (caja [4]float64, pagina int) {
	caja, pagina = cajaDePuntos(nil), -1
	if k.elemento != nil {
		for _, x := range k.elemento.hijos {
			c, p := h.ocupa(x)
			caja = cajaQueJunta(caja, c)
			if p >= 0 && pagina != h.l.indice {
				pagina = p
			}
		}
		return caja, pagina
	}
	if i, ok := h.indices[k.pagina]; ok {
		pagina = i
	}
	if pagina != h.l.indice {
		return caja, pagina
	}
	if k.objeto != 0 {
		ad, _ := h.t.doc.resolver(pdfRef{Num: k.objeto}).(pdfDict)
		if r, ok := h.t.doc.rectDeAnotacion(ad); ok {
			caja = h.alDerecho(h.l.cajaEnSusEjes(r))
		}
	} else if c, ok := h.cajas[k.marca()]; ok {
		caja = c
	}
	return caja, pagina
}

// sitioEnArbol es detrás de cuál de los hijos de un elemento va algo, o delante.
type sitioEnArbol struct {
	en      *elementoLeido
	hijo    hijoLeido
	delante bool
}

// colgar pone cada widget en un /Form en su sitio, y los devuelve en el orden en que se leen.
func (h *hojaDelArbol) colgar(widgets []widgetEnPagina) []*elementoLeido {
	for i := range widgets {
		widgets[i].rect = h.alDerecho(h.l.cajaEnSusEjes(widgets[i].rect))
	}
	widgets = porBandas(widgets, enFilas)
	sitios := make([]sitioEnArbol, len(widgets))
	for i, w := range widgets {
		sitios[i] = h.sitio(h.t.raiz, w.rect)
	}
	pagina := h.l.pagina.num
	ultimos := map[sitioEnArbol]hijoLeido{} // lo último puesto en cada sitio
	out := make([]*elementoLeido, len(widgets))
	for i, w := range widgets {
		s := sitios[i]
		yo := &elementoLeido{num: h.t.e.reservar(), tipo: etCampo, padre: s.en, hijos: []hijoLeido{{pagina: pagina, objeto: w.num, mcid: -1}}}
		yo.dict = pdfDict{"Type": pdfName("StructElem"), "S": pdfName(etCampo), "P": h.t.doc.catalogo()["StructTreeRoot"], "Pg": pdfRef{Num: pagina}}
		tras, hay := ultimos[s]
		if !hay {
			tras = s.hijo
		}
		en := slices.Index(s.en.hijos, tras) // -1 en una celda vacía
		if hay || !s.delante {
			en++
		}
		ultimos[s] = hijoLeido{elemento: yo, mcid: -1}
		s.en.hijos = slices.Insert(s.en.hijos, en, ultimos[s])
		h.t.dicts[yo], h.t.hijos[yo], h.t.hijos[s.en] = yo.dict, true, true
		out[i] = yo
	}
	return out
}

// trozoDelArbol es algo que se lee de una vez, junto a lo que puede ir un campo.
type trozoDelArbol struct {
	sitioEnArbol
	caja   [4]float64
	pagina int
}

// llevanOtros son los elementos que se miran por dentro. En una lista, un campo solo va en el
// cuerpo de uno de sus elementos.
var llevanOtros = []pdfName{etDocumento, "DocumentFragment", "Part", "Art", "Sect", "Div", "Aside", "BlockQuote", "NonStruct", etLista, etElemento, etCuerpo}

func (h *hojaDelArbol) trozos(en *elementoLeido, out []trozoDelArbol) []trozoDelArbol {
	for _, k := range en.hijos {
		if k.elemento != nil && slices.Contains(llevanOtros, k.elemento.tipo) {
			out = h.trozos(k.elemento, out)
			continue
		}
		if en.tipo == etLista || k.elemento != nil && (k.elemento.tipo == etRotulo || k.elemento.tipo == etArtefacto) {
			continue
		}
		if caja, pagina := h.ocupa(k); pagina >= 0 {
			out = append(out, trozoDelArbol{sitioEnArbol{en: en, hijo: k}, caja, pagina})
		}
	}
	return out
}

// sitio es dónde se lee un campo dentro de un elemento: detrás de lo que tiene a su izquierda
// en el mismo renglón, y si no hay nada, delante de lo que tiene debajo o detrás de lo de encima.
func (h *hojaDelArbol) sitio(en *elementoLeido, z [4]float64) sitioEnArbol {
	trozos := h.trozos(en, nil)
	if len(trozos) == 0 {
		if k := en.hijos; len(k) > 0 && k[0].elemento != nil && k[0].elemento.tipo == etDocumento {
			en = k[0].elemento
		}
		return sitioEnArbol{en: en}
	}
	for _, x := range trozos {
		if e := x.hijo.elemento; x.pagina == h.l.indice && e != nil && e.tipo == etTabla {
			if celda := h.celda(e, z); celda != nil {
				return h.sitio(celda, z)
			}
		}
	}
	c := h.cercanos(trozos, z)
	switch {
	case c.izquierda >= 0:
		return trozos[c.izquierda].sitioEnArbol
	case c.debajo >= 0 && mismoRenglon(trozos[c.debajo].caja, z):
		s := trozos[c.debajo].sitioEnArbol
		s.delante = true
		return s
	case c.debajo > 0 && trozos[c.debajo-1].pagina == h.l.indice:
		return fueraDeSuLista(trozos, c.debajo-1, false)
	case c.debajo < 0 && c.encima >= 0:
		return fueraDeSuLista(trozos, c.encima, false)
	case c.primero < 0 && c.antes >= 0:
		return fueraDeSuLista(trozos, c.antes, false)
	}
	return fueraDeSuLista(trozos, max(c.primero, 0), true)
}

// trozosCercanos son los que un campo tiene alrededor, el primero de su página y el último de
// las de antes; -1 si no hay.
type trozosCercanos struct{ izquierda, debajo, encima, primero, antes int }

func (h *hojaDelArbol) cercanos(trozos []trozoDelArbol, z [4]float64) trozosCercanos {
	c := trozosCercanos{-1, -1, -1, -1, -1}
	for i, x := range trozos {
		if x.pagina != h.l.indice {
			if x.pagina < h.l.indice {
				c.antes = i
			}
			continue
		}
		if c.primero < 0 {
			c.primero = i
		}
		alLado, enSuColumna, masArriba := mismoRenglon(x.caja, z), compartenAncho(x.caja, z), x.caja[1]+x.caja[3] > z[1]+z[3]
		switch {
		case alLado && x.caja[0] < z[0]:
			c.izquierda = i
		case c.debajo < 0 && (alLado || enSuColumna && !masArriba):
			c.debajo = i
		case masArriba && (enSuColumna || c.encima < 0 || !compartenAncho(trozos[c.encima].caja, z)):
			c.encima = i
		}
	}
	return c
}

func mismoRenglon(a, b [4]float64) bool {
	x, y := (a[1]+a[3])/2, (b[1]+b[3])/2
	return x > b[1] && x < b[3] || y > a[1] && y < a[3]
}

// fueraDeSuLista es detrás o delante de ese, o de la lista en la que está si es el último o el
// primero.
func fueraDeSuLista(trozos []trozoDelArbol, i int, delante bool) sitioEnArbol {
	s := trozos[i].sitioEnArbol
	s.delante = delante
	junto := i + 1
	if delante {
		junto = i - 1
	}
	var otro *elementoLeido
	if junto >= 0 && junto < len(trozos) {
		otro = trozos[junto].en
	}
	for e := s.en; e != nil && e.padre != nil; e = e.padre {
		if e.tipo == etLista && !otro.esDe(e) {
			s = sitioEnArbol{en: e.padre, hijo: hijoLeido{elemento: e, mcid: -1}, delante: delante}
		}
	}
	return s
}

func (e *elementoLeido) esDe(otro *elementoLeido) bool {
	for ; e != nil; e = e.padre {
		if e == otro {
			return true
		}
	}
	return false
}

// celda es la de esa tabla en la que cae: la última de su fila que empieza antes de su centro.
// De una columna vacía no se sabe dónde empieza: es la suya si la de delante ya ha acabado.
func (h *hojaDelArbol) celda(tabla *elementoLeido, z [4]float64) *elementoLeido {
	var fila []*elementoLeido
	var columnas [][4]float64
	tabla.recorrer(func(e *elementoLeido) {
		if e.tipo != etFila {
			return
		}
		entera := cajaDePuntos(nil)
		var celdas []*elementoLeido
		for _, k := range e.hijos {
			if k.elemento == nil {
				continue
			}
			c, _ := h.ocupa(k)
			if len(celdas) == len(columnas) {
				columnas = append(columnas, cajaDePuntos(nil))
			}
			columnas[len(celdas)] = cajaQueJunta(columnas[len(celdas)], c)
			celdas, entera = append(celdas, k.elemento), cajaQueJunta(entera, c)
		}
		if mismoRenglon(entera, z) {
			fila = celdas
		}
	})
	medio, en := (z[0]+z[2])/2, -1
	for i := range fila {
		c := columnas[i]
		if !cajaVacia(c) && c[0] < medio || cajaVacia(c) && en == i-1 && (i == 0 || !cajaVacia(columnas[en]) && columnas[en][2] < medio) {
			en = i
		}
	}
	if en < 0 {
		return nil
	}
	return fila[en]
}
