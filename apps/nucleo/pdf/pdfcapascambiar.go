// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Cambiar las capas (OCG) de un documento: cómo se llaman y en qué orden salen, juntar varias
// en una, borrar una con lo que lleva dentro y dejar el documento sin capas.
//
// Las tres últimas son la misma cuenta. Lo que pertenece a una capa lo dice un /OC, que puede
// ser la capa o una condición sobre varias («si se ve alguna de estas»), y cada capa que
// desaparece pasa a valer siempre lo mismo: nunca si se borra con su contenido, y lo que
// valiera al aplanar. Se resuelve cada condición con lo que ya es fijo (§8.11.2) y salen tres
// casos: lo que ya no se verá nunca se quita del fichero, lo que se verá siempre pasa a ser
// contenido normal, y lo que sigue dependiendo de otra capa se queda con lo que le falta.
package pdf

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

var errCapasIlegibles = &OperationFailure{
	Status: 422, Code: "pdf_layers_unreadable",
	Message: "Part of the document's content cannot be read, so its layers cannot be removed.",
}

// cambioDeCapas viaja con el ensamblador y decide qué se copia de cada cosa.
type cambioDeCapas struct {
	d *PDFDoc
	l *lienzo
	// fijas son las que dejan de ser capas: true, lo suyo se ve siempre; false, nunca.
	fijas map[int]bool
	// todas: se fijan todas como están (aplanar).
	todas bool
	// por es, de cada capa juntada, la capa en la que queda.
	por map[int]int

	// otros son los diccionarios que cambian, por el de origen.
	otros map[uintptr]pdfDict
	// flujos y paginas son los contenidos nuevos.
	flujos  map[int][]byte
	paginas map[int][]byte
	// marcas son, de cada página o flujo, los MCID que se quedan sin contenido.
	marcas map[int]map[int64]bool
	// nombres dice, de cada catálogo de recursos, cuáles usaba solo lo quitado.
	nombres map[uintptr]*nombresDeRecursos
	vistos  map[visitaDeCapas]bool
}

// BorrarCapasPDF quita esas capas con lo que llevan dentro, que sale del fichero.
func BorrarCapasPDF(doc *PDFDoc, ids []int) ([]byte, error) {
	if err := doc.sonCapas(ids); err != nil {
		return nil, err
	}
	c := nuevoCambioDeCapas(doc)
	for _, id := range ids {
		c.fijas[id] = false
	}
	return c.escribir()
}

// JuntarCapasPDF pasa a la capa `con` lo que llevan las otras, que desaparecen. Se ve lo que
// diga la que queda, que conserva su nombre y su sitio.
func JuntarCapasPDF(doc *PDFDoc, ids []int, con int) ([]byte, error) {
	if err := doc.sonCapas(append(slices.Clone(ids), con)); err != nil {
		return nil, err
	}
	c := nuevoCambioDeCapas(doc)
	for _, id := range ids {
		if id != con {
			c.por[id] = con
		}
	}
	if len(c.por) == 0 {
		return nil, inputError("Choose at least two layers to merge.")
	}
	return c.escribir()
}

// AplanarCapasPDF deja el documento sin capas: lo que se ve pasa a ser contenido normal y lo
// que está apagado se quita.
func AplanarCapasPDF(doc *PDFDoc) ([]byte, error) {
	if len(doc.CapasDelDocumento()) == 0 {
		return nil, inputError("The document has no layers.")
	}
	c := nuevoCambioDeCapas(doc)
	c.todas = true
	return c.escribir()
}

func (d *PDFDoc) sonCapas(ids []int) error {
	if len(ids) == 0 {
		return inputError("Say which layers to change.")
	}
	capas := d.CapasDelDocumento()
	for _, id := range ids {
		if !slices.ContainsFunc(capas, func(c CapaDocumento) bool { return c.ID == id }) {
			return inputError(fmt.Sprintf("There is no layer %d in the document.", id))
		}
	}
	return nil
}

func nuevoCambioDeCapas(d *PDFDoc) *cambioDeCapas {
	return &cambioDeCapas{
		d: d, l: &lienzo{d: d, ocgApagados: d.ocgApagados(), fuentes: map[string]*fuentePDF{}},
		fijas: map[int]bool{}, por: map[int]int{}, otros: map[uintptr]pdfDict{},
		flujos: map[int][]byte{}, paginas: map[int][]byte{}, marcas: map[int]map[int64]bool{},
		nombres: map[uintptr]*nombresDeRecursos{}, vistos: map[visitaDeCapas]bool{},
	}
}

func (c *cambioDeCapas) escribir() ([]byte, error) {
	d := c.d
	if d.conservaFirmas() {
		return nil, fmt.Errorf("%w: changing the layers rewrites the document", ErrInvalidaFirmas)
	}
	e := NuevoEnsambladorPDF()
	e.capas, e.otros = c, c.otros
	e.excluidos = map[origenObj]bool{}
	annots := c.sinAnotacionesOcultas(e.excluidos)
	if c.todas || len(c.fijas) > 0 {
		if err := c.repasarContenidos(annots); err != nil {
			return nil, err
		}
	}
	fuera := map[int]bool{}
	for _, x := range d.CapasDelDocumento() {
		_, fija := c.fija(x.ID)
		_, junta := c.por[x.ID]
		if fija || junta {
			fuera[x.ID] = true
		}
		if fija {
			e.excluidos[origenObj{doc: d, num: x.ID}] = true
		}
	}
	if props := d.capas(); props != nil {
		if nuevas := sinGrupos(d, props, fuera); nuevas != nil && !c.todas {
			c.otros[identidadDe(props)] = nuevas
		} else {
			e.extrasCatalogo = pdfDict{"OCProperties": pdfNull{}}
		}
	}
	c.podarEtiquetas(e)
	e.reemplazos = map[int][]byte{}
	for num, datos := range c.flujos {
		e.reemplazos[num] = comprimirFlateAlMaximo(datos)
		e.Parchear(d, num, func(_ *PDFEnsamblador, dict pdfDict) {
			delete(dict, "DecodeParms")
			dict["Filter"] = pdfName("FlateDecode")
		})
	}
	for i := range d.paginas {
		o := opcionesPagina{annots: annots[i]}
		if nuevo, cambia := c.paginas[i]; cambia {
			o.contenido = comprimirFlateAlMaximo(nuevo)
		}
		if err := e.anadirPagina(d, i, 0, o); err != nil {
			return nil, err
		}
		if ref, _ := e.ultimaPendiente().dict["Contents"].(pdfRef); o.contenido != nil {
			e.cuerpos[ref.Num-1].valor = pdfDict{"Filter": pdfName("FlateDecode")}
		}
	}
	return e.Bytes()
}

// podarEtiquetas quita del árbol de accesibilidad lo que hablaba de lo quitado: lleva su texto.
func (c *cambioDeCapas) podarEtiquetas(e *PDFEnsamblador) {
	d := c.d
	arbol := d.arbolDeEtiquetas()
	if arbol == nil {
		return
	}
	parte := parteCopiada{doc: d, nums: map[int]bool{}}
	for _, p := range d.paginas {
		parte.nums[p.num] = true
	}
	poda := &podaDeEtiquetas{e: e, parte: parte, estados: map[int]estadoEtiqueta{}, vacias: c.marcas}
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
	c.otros[identidadDe(arbol)] = nuevo
}

// sinAnotacionesOcultas da las anotaciones de cada página sin las que ya no se verán nunca, que
// se apuntan en `fuera` con lo que cuelga de ellas. nil, la página se queda con las suyas.
func (c *cambioDeCapas) sinAnotacionesOcultas(fuera map[origenObj]bool) []pdfArray {
	quedan := make([]pdfArray, len(c.d.paginas))
	estados := estadosDeRevision{padre: map[int]int{}}
	for i, p := range c.d.paginas {
		anots, _ := c.d.resolver(p.dict["Annots"]).(pdfArray)
		for _, a := range anots {
			ad, _ := c.d.resolver(a).(pdfDict)
			if ad == nil {
				continue
			}
			estados.anotar(c.d, a, ad)
			if c.suerte(ad["OC"]) == capaNunca {
				if r, ok := a.(pdfRef); ok {
					fuera[origenObj{doc: c.d, num: r.Num}] = true
				}
				if quedan[i] == nil {
					quedan[i] = pdfArray{}
				}
			}
		}
	}
	for i, p := range c.d.paginas {
		if quedan[i] == nil {
			continue
		}
		anots, _ := c.d.resolver(p.dict["Annots"]).(pdfArray)
		quedan[i] = slices.DeleteFunc(slices.Clone(anots), func(a pdfObj) bool {
			ad, _ := c.d.resolver(a).(pdfDict)
			return c.suerte(ad["OC"]) == capaNunca ||
				estados.cuelgaDe(c.d, a, func(num int) bool { return fuera[origenObj{doc: c.d, num: num}] })
		})
	}
	return quedan
}

// --- Qué pasa con lo que lleva cada /OC -------------------------------------------

type suerteDeCapa int

const (
	capaComoEstaba suerteDeCapa = iota // o sigue dependiendo de alguna
	capaSiempre
	capaNunca
)

func (c *cambioDeCapas) fija(num int) (visible, fija bool) {
	if c.todas {
		return !c.l.ocgApagados[num], true
	}
	visible, fija = c.fijas[num]
	return visible, fija
}

// suerte dice qué pasa con lo marcado con ese /OC. Si sigue dependiendo de otra capa, apunta la
// condición que queda.
func (c *cambioDeCapas) suerte(oc pdfObj) suerteDeCapa {
	if c == nil || oc == nil {
		return capaComoEstaba
	}
	if c.todas {
		if c.l.ocOculto(oc) {
			return capaNunca
		}
		return capaSiempre
	}
	dict, _ := c.d.resolver(oc).(pdfDict)
	if dict == nil {
		return capaComoEstaba
	}
	if ref, ok := oc.(pdfRef); ok {
		if visible, fija := c.fija(ref.Num); fija {
			return segunSeVea(visible)
		}
	}
	grupos := c.l.gruposDeOCMD(dict)
	expr, conExpr := c.d.resolver(dict["VE"]).(pdfArray)
	if conExpr {
		_, conExpr = c.l.expresionDeVisibilidad(expr, 0)
	}
	if dict["VE"] == nil && !slices.ContainsFunc(grupos, func(g pdfRef) bool { _, fija := c.fija(g.Num); return fija }) {
		return capaComoEstaba
	}
	politica, _ := c.d.resolver(dict["P"]).(pdfName)
	quedan, suerte := c.segunPolitica(grupos, politica)
	nueva := copiaLlana(dict)
	if conExpr {
		var resto pdfObj
		if resto, suerte = c.expresion(expr); suerte == capaComoEstaba {
			nueva["VE"] = resto
		}
	}
	if suerte == capaComoEstaba {
		nueva["OCGs"] = quedan
		if !conExpr {
			delete(nueva, "VE") // no era válida, y sin la capa que se va podría serlo
		}
		c.otros[identidadDe(dict)] = nueva
	}
	return suerte
}

func segunSeVea(visible bool) suerteDeCapa {
	if visible {
		return capaSiempre
	}
	return capaNunca
}

// segunPolitica resuelve la lista de una condición (/OCGs con su /P) y da los grupos que
// siguen contando.
func (c *cambioDeCapas) segunPolitica(grupos []pdfRef, politica pdfName) (quedan pdfArray, suerte suerteDeCapa) {
	// Cada política busca un caso que la decida; si no aparece en ninguno, es lo contrario.
	busca, si := true, capaSiempre // AnyOn: uno encendido basta
	switch politica {
	case "AllOn":
		busca, si = false, capaNunca
	case "AnyOff":
		busca, si = false, capaSiempre
	case "AllOff":
		busca, si = true, capaNunca
	}
	if len(grupos) == 0 {
		return nil, capaSiempre
	}
	for _, g := range grupos {
		visible, fija := c.fija(g.Num)
		if fija && visible == busca {
			return nil, si
		}
		if !fija {
			quedan = append(quedan, g)
		}
	}
	if len(quedan) == 0 {
		return nil, segunSeVea(si == capaNunca)
	}
	return quedan, capaComoEstaba
}

// expresion resuelve un /VE que se sabe válido y da lo que queda de él.
func (c *cambioDeCapas) expresion(ve pdfArray) (pdfObj, suerteDeCapa) {
	op, _ := c.d.resolver(ve[0]).(pdfName)
	quedan := pdfArray{op}
	decide := capaNunca // And: uno que no se ve basta
	if op == "Or" {
		decide = capaSiempre
	}
	for _, o := range ve[1:] {
		suerte := capaComoEstaba
		if sub, ok := c.d.resolver(o).(pdfArray); ok {
			o, suerte = c.expresion(sub)
		} else if ref, ok := o.(pdfRef); ok {
			if visible, fija := c.fija(ref.Num); fija {
				suerte = segunSeVea(visible)
			}
		}
		switch {
		case suerte == capaComoEstaba:
			quedan = append(quedan, o)
		case op == "Not":
			return nil, segunSeVea(suerte == capaNunca)
		case suerte == decide:
			return nil, decide
		}
	}
	if len(quedan) == 1 {
		return nil, segunSeVea(decide == capaNunca)
	}
	return quedan, capaComoEstaba
}

// --- Al copiar ---------------------------------------------------------------------

// ref cambia una capa juntada por la capa en la que queda.
func (c *cambioDeCapas) ref(num int) int {
	if c == nil {
		return num
	}
	return cmp.Or(c.por[num], num)
}

// repetida dice si esa referencia ya está en la lista que se copia: al juntar capas, la que
// queda no puede salir dos veces en una condición ni en una acción que las enciende y apaga.
func (c *cambioDeCapas) repetida(num int, copiados pdfArray, copia int) bool {
	if c == nil || len(c.por) == 0 || !c.enJuego(num) {
		return false
	}
	for _, x := range slices.Backward(copiados) {
		switch x := x.(type) {
		case pdfName:
			return false // empieza otra parte de la lista: /ON … /OFF …
		case pdfRef:
			if x.Num == copia {
				return true
			}
		}
	}
	return false
}

func (c *cambioDeCapas) enJuego(num int) bool {
	if _, va := c.por[num]; va {
		return true
	}
	for _, con := range c.por {
		if con == num {
			return true
		}
	}
	return false
}

// sobra dice si esa entrada no viaja: el /OC de lo que ya se ve siempre, y el recurso que solo
// usaba lo quitado.
func (c *cambioDeCapas) sobra(k pdfName, t pdfDict) bool {
	if c == nil {
		return false
	}
	if k == "OC" {
		return c.suerte(t[k]) == capaSiempre
	}
	n := c.nombres[identidadDe(t)]
	return n != nil && n.sueltos[k] && !n.usados[k]
}

// --- Las listas del catálogo -------------------------------------------------------

// sinGrupos es /OCProperties sin esas capas, o nil si no queda ninguna.
func sinGrupos(d *PDFDoc, props pdfDict, fuera map[int]bool) pdfDict {
	l := listasDeCapas{d: d, fuera: fuera}
	quedan := l.sinNombrar(props["OCGs"])
	if len(quedan) == 0 {
		return nil
	}
	nuevas := copiaLlana(props)
	nuevas["OCGs"] = quedan
	if def, ok := d.resolver(props["D"]).(pdfDict); ok {
		nuevas["D"] = l.configuracion(def)
	}
	if otras := arrayResuelto(d, props["Configs"]); len(otras) > 0 {
		configs := make(pdfArray, 0, len(otras))
		for _, x := range otras {
			if conf, ok := d.resolver(x).(pdfDict); ok {
				configs = append(configs, l.configuracion(conf))
			}
		}
		nuevas["Configs"] = configs
	}
	return nuevas
}

type listasDeCapas struct {
	d     *PDFDoc
	fuera map[int]bool
}

func (l listasDeCapas) configuracion(conf pdfDict) pdfDict {
	nueva := copiaLlana(conf)
	for _, k := range []pdfName{"ON", "OFF", "Locked"} {
		if conf[k] != nil {
			nueva[k] = l.sinNombrar(conf[k])
		}
	}
	if conf["Order"] != nil {
		nueva["Order"] = l.orden(arrayResuelto(l.d, conf["Order"]), 0)
	}
	if conf["RBGroups"] != nil {
		var radios pdfArray
		for _, x := range arrayResuelto(l.d, conf["RBGroups"]) {
			if suyos := l.sinNombrar(x); len(suyos) > 0 {
				radios = append(radios, suyos)
			}
		}
		nueva["RBGroups"] = radios
	}
	if conf["AS"] != nil {
		lista := arrayResuelto(l.d, conf["AS"])
		usos := make(pdfArray, 0, len(lista))
		for _, x := range lista {
			uso, _ := l.d.resolver(x).(pdfDict)
			uso = copiaLlana(uso)
			uso["OCGs"] = l.sinNombrar(uso["OCGs"])
			usos = append(usos, uso)
		}
		nueva["AS"] = usos
	}
	return nueva
}

func (l listasDeCapas) sinNombrar(v pdfObj) pdfArray {
	return slices.DeleteFunc(slices.Clone(arrayResuelto(l.d, v)), func(o pdfObj) bool { return l.fuera[numDeRef(o)] })
}

// orden es la lista del panel sin las capas que se van. Lo que colgaba de una se queda en su
// sitio: detrás de otra capa, una lista es lo que cuelga de ella.
func (l listasDeCapas) orden(lista pdfArray, nivel int) pdfArray {
	out := pdfArray{}
	if nivel > maxNivelDeCapas {
		return out
	}
	huerfana := false // la capa de delante se va
	for i, x := range lista {
		sub, esLista := l.d.resolver(x).(pdfArray)
		if !esLista {
			if huerfana = l.fuera[numDeRef(x)]; !huerfana {
				out = append(out, x)
			}
			continue
		}
		suya := l.orden(sub, nivel+1)
		_, conTitulo := l.titulo(suya)
		if n := len(out); i > 0 && n > 0 && !l.esCapa(lista[i-1]) && l.esCapa(out[n-1]) {
			huerfana = true // no colgaba de la que ahora tiene delante
		}
		switch {
		case len(suya) == 0 || conTitulo && len(suya) == 1:
		case huerfana && !conTitulo:
			out = append(out, suya...)
		default:
			out = append(out, suya)
		}
		huerfana = false
	}
	return out
}

// titulo es el de un grupo de la lista, que va delante de sus capas y no es ninguna.
func (l listasDeCapas) titulo(lista pdfArray) (string, bool) {
	if len(lista) == 0 {
		return "", false
	}
	s, ok := l.d.resolver(lista[0]).(pdfString)
	return decodificarTextoPDF(s), ok
}

// --- Nombre y orden ----------------------------------------------------------------

// maxNivelDeCapas acota lo anidadas que se leen.
const maxNivelDeCapas = 16

// lugarDeCapa es una capa en la lista del panel.
type lugarDeCapa struct {
	num, nivel int
	grupo      string // el título que la abarca
	sube, baja bool   // si se puede mover entre las de su altura
}

// panelDeCapas es la lista del panel (/Order), con las que no salen en ella detrás.
func (d *PDFDoc) panelDeCapas(def pdfDict) pdfArray {
	lista := slices.Clone(arrayResuelto(d, def["Order"]))
	estan := map[int]bool{}
	for _, x := range d.ordenDeCapas(lista) {
		estan[x.num] = true
	}
	for _, o := range arrayResuelto(d, d.capas()["OCGs"]) {
		if num := numDeRef(o); num > 0 && !estan[num] {
			estan[num] = true
			lista = append(lista, o)
		}
	}
	return lista
}

// ordenDeCapas recorre una lista de capas como se lee.
func (d *PDFDoc) ordenDeCapas(lista pdfArray) []lugarDeCapa {
	l := listasDeCapas{d: d}
	var out []lugarDeCapa
	vistas := map[int]bool{}
	var bajar func(lista pdfArray, nivel int, grupo string)
	bajar = func(lista pdfArray, nivel int, grupo string) {
		if nivel > maxNivelDeCapas {
			return
		}
		if suyo, hay := l.titulo(lista); hay {
			grupo = suyo
		}
		piezas, primera := l.piezas(lista)
		for i, pieza := range piezas {
			for j, x := range pieza {
				if sub, ok := d.resolver(x).(pdfArray); ok {
					bajar(sub, nivel+min(j, 1), grupo)
				} else if num := numDeRef(x); num > 0 && !vistas[num] {
					vistas[num] = true
					out = append(out, lugarDeCapa{num: num, nivel: nivel, grupo: grupo, sube: i > primera, baja: i < len(piezas)-1})
				}
			}
		}
	}
	bajar(lista, 0, "")
	return out
}

// RenombrarCapaPDF le cambia el nombre a una capa. Va anexado.
func RenombrarCapaPDF(doc *PDFDoc, id int, nombre string) ([]byte, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return nil, inputError("The name is missing.")
	}
	return doc.cambiarUnaCapa(id, func(d *PDFDoc, num int) (map[int]objetoSalida, error) {
		dict, _ := d.resolver(pdfRef{Num: num}).(pdfDict)
		dict = copiaLlana(dict)
		dict["Name"] = cadenaUTF16(nombre)
		return map[int]objetoSalida{num: {valor: dict}}, nil
	})
}

// MoverCapaPDF la cambia de sitio en la lista: `pasos` puestos hacia abajo entre las que tiene
// a su altura, o hacia arriba si es negativo, con lo que cuelga de ella. No cambia qué tapa a
// qué en la página. Va anexado.
func MoverCapaPDF(doc *PDFDoc, id, pasos int) ([]byte, error) {
	return doc.cambiarUnaCapa(id, func(d *PDFDoc, num int) (map[int]objetoSalida, error) {
		return d.cambiarConfiguracionDeCapas(func(def pdfDict) error {
			nueva, ok := listasDeCapas{d: d}.mover(d.panelDeCapas(def), num, pasos, 0)
			if !ok {
				return inputError("The layer is already there.")
			}
			def["Order"] = nueva
			return nil
		})
	})
}

// mover busca la capa en la lista y la lleva `pasos` puestos más allá. false si ya está en un
// extremo.
func (l listasDeCapas) mover(lista pdfArray, num, pasos, nivel int) (pdfArray, bool) {
	if nivel > maxNivelDeCapas {
		return nil, false
	}
	piezas, primera := l.piezas(lista)
	cual := slices.IndexFunc(piezas, func(p pdfArray) bool { return numDeRef(p[0]) == num })
	if cual < 0 {
		for i, x := range lista {
			if sub, ok := l.d.resolver(x).(pdfArray); ok {
				if nueva, ok := l.mover(sub, num, pasos, nivel+1); ok {
					lista = slices.Clone(lista)
					lista[i] = nueva
					return lista, true
				}
			}
		}
		return nil, false
	}
	a := min(max(cual+pasos, primera), len(piezas)-1)
	if a == cual {
		return nil, false
	}
	pieza := piezas[cual]
	piezas = slices.Insert(slices.Delete(piezas, cual, cual+1), a, pieza)
	return slices.Concat(piezas...), true
}

// piezas parte una lista en lo que se mueve entero: cada una es una capa con la lista que cuelga
// de ella, un grupo con título o, delante de todas, el título de esta. `primera` es la primera
// que no es el título.
func (l listasDeCapas) piezas(lista pdfArray) (piezas []pdfArray, primera int) {
	if _, conTitulo := l.titulo(lista); conTitulo {
		primera = 1
	}
	for _, x := range lista {
		sub, esLista := l.d.resolver(x).(pdfArray)
		_, conTitulo := l.titulo(sub)
		if n := len(piezas); esLista && !conTitulo && n > 0 && len(piezas[n-1]) == 1 && l.esCapa(piezas[n-1][0]) {
			piezas[n-1] = append(piezas[n-1], x)
			continue
		}
		piezas = append(piezas, pdfArray{x})
	}
	return piezas, primera
}

// esCapa dice si algo de la lista es una capa, y no otra lista escrita aparte.
func (l listasDeCapas) esCapa(x pdfObj) bool {
	_, lista := l.d.resolver(x).(pdfArray)
	return numDeRef(x) > 0 && !lista
}

// cambiarUnaCapa anexa un cambio que toca una capa. El documento puede tener que escribirse
// entero antes, y entonces la capa tiene otro número: se la busca por su puesto.
func (d *PDFDoc) cambiarUnaCapa(id int, cambio func(d *PDFDoc, num int) (map[int]objetoSalida, error)) ([]byte, error) {
	if err := d.sonCapas([]int{id}); err != nil {
		return nil, err
	}
	puesto := slices.IndexFunc(d.CapasDelDocumento(), func(c CapaDocumento) bool { return c.ID == id })
	sano, err := d.paraAnexar()
	if err != nil {
		return nil, err
	}
	return sano.anexarOReescribir(func(d *PDFDoc) ([]byte, error) {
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
		if puesto >= len(capas) {
			return nil, fmt.Errorf("%w: no se encuentran las capas", ErrInvalidaFirmas)
		}
		cambiados, err := cambio(d, capas[puesto].ID)
		if err != nil {
			return nil, err
		}
		return anexar(d, e, cambiados)
	})
}

// cambiarConfiguracionDeCapas da el objeto que hay que escribir para cambiar la configuración
// por defecto, que puede ir suelta, en /OCProperties o en el propio catálogo.
func (d *PDFDoc) cambiarConfiguracionDeCapas(cambio func(def pdfDict) error) (map[int]objetoSalida, error) {
	raizRef, ok := d.trailer["Root"].(pdfRef)
	raiz, esDict := d.resolver(raizRef).(pdfDict)
	if !ok || !esDict {
		return nil, fmt.Errorf("%w: no se encuentra el catálogo", ErrInvalidaFirmas)
	}
	props, _ := d.resolver(raiz["OCProperties"]).(pdfDict)
	def, _ := d.resolver(props["D"]).(pdfDict)
	def = copiaLlana(def)
	if err := cambio(def); err != nil {
		return nil, err
	}
	if ref, ok := props["D"].(pdfRef); ok {
		return map[int]objetoSalida{ref.Num: {valor: def}}, nil
	}
	props = copiaLlana(props)
	props["D"] = def
	if ref, ok := raiz["OCProperties"].(pdfRef); ok {
		return map[int]objetoSalida{ref.Num: {valor: props}}, nil
	}
	catalogo := copiaLlana(raiz)
	catalogo["OCProperties"] = props
	return map[int]objetoSalida{raizRef.Num: {valor: catalogo}}, nil
}
