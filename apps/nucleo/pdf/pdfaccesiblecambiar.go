// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Corregir a mano las etiquetas de un documento: lo que dice una imagen, qué es cada parte,
// en qué orden se lee y qué es un adorno que no hay que leer. Se escribe anexado y solo
// cambian los elementos tocados: el resto del árbol, con lo que no se entienda, se queda.

// CambiosDeEtiquetas es lo que se cambia de una vez. Los ID son los de AccesibilidadPDF.
type CambiosDeEtiquetas struct {
	Idioma    *string            `json:"idioma,omitempty"`
	Titulo    *string            `json:"titulo,omitempty"`
	Elementos []CambioDeElemento `json:"elementos,omitempty"`
}

// CambioDeElemento es lo de uno. Lo que no se dice se queda como está.
type CambioDeElemento struct {
	ID     string  `json:"id"`
	Tipo   string  `json:"tipo,omitempty"`
	Alt    *string `json:"alt,omitempty"`
	Idioma *string `json:"idioma,omitempty"`
	// Adorno lo saca del árbol: deja de leerse.
	Adorno bool `json:"adorno,omitempty"`
	// Junto es el elemento al lado del cual se pone, y Donde, dónde: «delante», «detras» o
	// «dentro», al final de lo que lleva.
	Junto string `json:"junto,omitempty"`
	Donde string `json:"donde,omitempty"`
}

// maxLargoAlternativo va en letras, sea cual sea su alfabeto.
const maxLargoAlternativo = 4000

var (
	errSinEtiquetas     = &OperationFailure{Status: 422, Code: "pdf_not_tagged", Message: "The document is not tagged."}
	errElementoPerdido  = &OperationFailure{Status: 422, Code: "pdf_tag_missing", Message: "The tagged element does not exist."}
	errTipoDeElemento   = &OperationFailure{Status: 422, Code: "pdf_tag_type", Message: "The element cannot be of that type."}
	errSitioDeElemento  = &OperationFailure{Status: 422, Code: "pdf_tag_place", Message: "The element cannot go there."}
	errAdornoConCampos  = &OperationFailure{Status: 422, Code: "pdf_tag_interactive", Message: "An element with links or form fields cannot be hidden from screen readers."}
	errAlternativoLargo = &OperationFailure{Status: 422, Code: "pdf_alt_too_long", Message: "The alternative text is too long."}
)

// tiposDeBloque son los que puede ser un trozo suelto de la página.
var tiposDeBloque = []pdfName{etParrafo, "H1", "H2", "H3", "H4", "H5", "H6", "H", "BlockQuote", "Caption", "Code", etFigura, "Formula", "Note", "Div"}

// seCambia dice si a uno de ese tipo se le puede poner otro.
func seCambia(t pdfName) bool {
	return slices.Contains(tiposDeBloque, t) || t == etCabecera || t == etCelda
}

func sePuedeCambiar(de, a pdfName) bool {
	if de == etCabecera || de == etCelda {
		return a == etCabecera || a == etCelda
	}
	return slices.Contains(tiposDeBloque, de) && slices.Contains(tiposDeBloque, a)
}

// cabeEn dice si un elemento de ese tipo puede colgar del otro (ISO 32000-2, 14.8.4).
func cabeEn(hijo, padre pdfName) bool {
	switch hijo {
	case etFila:
		return padre == etTabla || padre == "THead" || padre == "TBody" || padre == "TFoot"
	case "THead", "TBody", "TFoot":
		return padre == etTabla
	case etCabecera, etCelda:
		return padre == etFila
	case etElemento:
		return padre == etLista
	case etRotulo, etCuerpo:
		return padre == etElemento
	case etEntrada:
		return padre == etIndice
	}
	switch {
	case padre == etTabla, padre == etLista, padre == etIndice:
		return hijo == "Caption"
	case padre == etFila, padre == "THead", padre == "TBody", padre == "TFoot", padre == "StructTreeRoot":
		return false
	case nivelDeTitulo(padre) > 0, slices.Contains(soloConLetras, padre):
		return hijo == etFigura || hijo == "Formula" || slices.Contains(soloConLetras[1:], hijo)
	}
	return true
}

// soloConLetras son los que llevan un renglón o varios, y no otros párrafos.
var soloConLetras = []pdfName{etParrafo, "H", "Code", etRotulo, "Span", "Quote", "Reference", etEnlace, etCampo, etAnotacion}

// CambiarEtiquetasPDF devuelve el documento con esos cambios.
func CambiarEtiquetasPDF(doc *PDFDoc, c CambiosDeEtiquetas) ([]byte, error) {
	if c.Idioma != nil && *c.Idioma != "" && !esIdioma(*c.Idioma) {
		return nil, inputError("The document language is not valid.")
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: las etiquetas cambian el contenido firmado", ErrInvalidaFirmas)
	}
	out, err := doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return anexarCambiosDeEtiquetas(d, c) })
	if err != nil || c.Titulo == nil {
		return out, err
	}
	doc, err = LeerPDF(out)
	if err != nil {
		return nil, err
	}
	out, _, err = EditarMetadatosPDF(doc, Metadatos{Titulo: c.Titulo})
	return out, err
}

func anexarCambiosDeEtiquetas(doc *PDFDoc, c CambiosDeEtiquetas) ([]byte, error) {
	if err := admiteAnexo(doc, anexoOtro); err != nil {
		return nil, err
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	t := &correctorDeEtiquetas{
		doc: doc, e: e, cambiados: map[int]objetoSalida{}, raiz: doc.estructura(),
		dicts: map[*elementoLeido]pdfDict{}, hijos: map[*elementoLeido]bool{}, adornos: map[marcaDeContenido]bool{},
	}
	if len(c.Elementos) > 0 {
		if err := t.elementos(c.Elementos); err != nil {
			return nil, err
		}
	}
	t.catalogo(c)
	if err := t.escribir(); err != nil {
		return nil, err
	}
	return anexar(doc, e, t.cambiados)
}

type correctorDeEtiquetas struct {
	doc       *PDFDoc
	e         *PDFEnsamblador
	cambiados map[int]objetoSalida
	raiz      *elementoLeido
	// dicts son los elementos con algo cambiado, ya como quedan, y hijos, los que además
	// tienen otros hijos u otro orden. vaciados son padres de los que se sacó algo y que
	// quizá quedaron vacíos al acabar la tanda.
	dicts    map[*elementoLeido]pdfDict
	hijos    map[*elementoLeido]bool
	adornos  map[marcaDeContenido]bool
	vaciados []*elementoLeido
}

// elementos hace los cambios en el árbol leído.
func (t *correctorDeEtiquetas) elementos(cambios []CambioDeElemento) error {
	if t.raiz == nil {
		return errSinEtiquetas
	}
	// Los ID son los de antes de empezar: se buscan todos primero.
	suyos, juntos := make([]*elementoLeido, len(cambios)), make([]*elementoLeido, len(cambios))
	for i, c := range cambios {
		if suyos[i] = t.raiz.porID(c.ID); suyos[i] == nil {
			return errElementoPerdido
		}
		if c.Junto != "" {
			if juntos[i] = t.raiz.porID(c.Junto); juntos[i] == nil {
				return errElementoPerdido
			}
		}
	}
	for i, c := range cambios {
		if err := t.elemento(suyos[i], juntos[i], c); err != nil {
			return err
		}
	}
	t.podarVacios()
	return nil
}

// porID busca el elemento de ese camino.
func (e *elementoLeido) porID(id string) *elementoLeido {
	for paso := range strings.SplitSeq(id, ".") {
		n, err := strconv.Atoi(paso)
		if err != nil || n < 0 {
			return nil
		}
		i := slices.IndexFunc(e.hijos, func(h hijoLeido) bool {
			if h.elemento != nil {
				n--
			}
			return n < 0
		})
		if i < 0 {
			return nil
		}
		e = e.hijos[i].elemento
	}
	return e
}

func (t *correctorDeEtiquetas) elemento(e, junto *elementoLeido, c CambioDeElemento) error {
	if c.Tipo != "" && pdfName(c.Tipo) != e.tipo {
		if !sePuedeCambiar(e.tipo, pdfName(c.Tipo)) {
			return errTipoDeElemento
		}
		t.cambiarTipo(e, pdfName(c.Tipo))
	}
	if c.Alt != nil {
		if utf8.RuneCountInString(*c.Alt) > maxLargoAlternativo {
			return errAlternativoLargo
		}
		t.poner(e, "Alt", strings.TrimSpace(*c.Alt))
	}
	if c.Idioma != nil {
		if *c.Idioma != "" && !esIdioma(*c.Idioma) {
			return inputError("The document language is not valid.")
		}
		t.poner(e, "Lang", *c.Idioma)
	}
	if junto != nil {
		if err := t.mover(e, junto, c.Donde); err != nil {
			return err
		}
	}
	if c.Adorno {
		return t.adorno(e)
	}
	return nil
}

// dict es el diccionario del elemento que se puede cambiar.
func (t *correctorDeEtiquetas) dict(e *elementoLeido) pdfDict {
	d, ya := t.dicts[e]
	if !ya {
		d = copiaLlana(e.dict)
		t.dicts[e] = d
	}
	return d
}

func (t *correctorDeEtiquetas) poner(e *elementoLeido, clave pdfName, texto string) {
	if texto == "" {
		delete(t.dict(e), clave)
		return
	}
	t.dict(e)[clave] = cadenaUTF16(texto)
}

// cambiarTipo pone otro. Una celda que pasa a ser cabecera dice de qué: de su columna si está
// en la primera fila, y si no, de su fila.
func (t *correctorDeEtiquetas) cambiarTipo(e *elementoLeido, a pdfName) {
	d := t.dict(e)
	d["S"] = a
	if e.tipo == etCelda {
		alcance := pdfName("Column")
		if fila := e.padre; fila != nil && fila.padre != nil && slices.IndexFunc(fila.padre.hijos, func(h hijoLeido) bool { return h.elemento == fila }) > 0 {
			alcance = "Row"
		}
		suyos := pdfDict{"O": pdfName(etTabla), "Scope": alcance}
		switch ya := t.doc.resolver(d["A"]).(type) {
		case pdfDict:
			if t.doc.resolver(ya["O"]) == pdfName(etTabla) {
				ya = copiaLlana(ya)
				ya["Scope"] = alcance
				d["A"] = ya
			} else {
				d["A"] = pdfArray{d["A"], suyos}
			}
		case pdfArray:
			d["A"] = append(slices.Clone(ya), suyos)
		default:
			d["A"] = suyos
		}
	}
	e.tipo = a
}

// mover lo pone al lado de otro, o dentro de él.
func (t *correctorDeEtiquetas) mover(e, junto *elementoLeido, donde string) error {
	padre := junto.padre
	if donde == "dentro" {
		padre = junto
	}
	for a := padre; a != nil; a = a.padre {
		if a == e {
			return errSitioDeElemento
		}
	}
	// Una celda solo cambia de sitio en su fila: en otra, las dos dejarían de cuadrar.
	celda := e.tipo == etCelda || e.tipo == etCabecera
	if padre == nil || e == junto || padre != e.padre && (celda || !cabeEn(e.tipo, padre.tipo)) {
		return errSitioDeElemento
	}
	// Lo que no dice en qué página está lo sabía por el que lo llevaba.
	e.recorrer(func(x *elementoLeido) {
		i := slices.IndexFunc(x.hijos, func(h hijoLeido) bool { return h.elemento == nil && h.pagina != 0 })
		if i >= 0 && x.dict["Pg"] == nil {
			t.dict(x)["Pg"] = pdfRef{Num: x.hijos[i].pagina}
		}
	})
	anterior := e.padre
	h := t.sacar(e)
	en := len(padre.hijos)
	if donde != "dentro" {
		en = slices.IndexFunc(padre.hijos, func(x hijoLeido) bool { return x.elemento == junto })
		switch donde {
		case "delante":
		case "detras":
			en++
		default:
			return errSitioDeElemento
		}
	}
	padre.hijos = slices.Insert(padre.hijos, en, h)
	e.padre = padre
	t.hijos[padre] = true
	t.dict(e) // cambia de padre
	if anterior != padre && len(anterior.hijos) == 0 {
		t.vaciados = append(t.vaciados, anterior)
	}
	return nil
}

// sacar lo quita de donde está.
func (t *correctorDeEtiquetas) sacar(e *elementoLeido) hijoLeido {
	i := slices.IndexFunc(e.padre.hijos, func(x hijoLeido) bool { return x.elemento == e })
	h := e.padre.hijos[i]
	e.padre.hijos = slices.Delete(slices.Clone(e.padre.hijos), i, i+1)
	t.hijos[e.padre] = true
	return h
}

// podable dice si un elemento que quedó sin hijos se puede quitar del árbol: ni la
// raíz ni el /Document que cuelga de ella, ni una celda de tabla (sin ella las demás
// columnas se corren).
func (t *correctorDeEtiquetas) podable(e *elementoLeido) bool {
	if e == nil || e.padre == nil || e.padre == t.raiz && e.tipo == etDocumento {
		return false
	}
	return e.tipo != etCelda && e.tipo != etCabecera
}

// podarVacios sube quitando los padres que quedaron sin hijos al final de la tanda.
func (t *correctorDeEtiquetas) podarVacios() {
	for _, p := range t.vaciados {
		for e := p; len(e.hijos) == 0 && t.podable(e); {
			padre := e.padre
			if slices.IndexFunc(padre.hijos, func(x hijoLeido) bool { return x.elemento == e }) < 0 {
				break
			}
			t.sacar(e)
			delete(t.dicts, e)
			delete(t.hijos, e)
			e = padre
		}
	}
}

// adorno lo saca del árbol, y a lo que lo llevaba si se queda sin nada.
func (t *correctorDeEtiquetas) adorno(e *elementoLeido) error {
	if e.tipo == etCelda || e.tipo == etCabecera || e.padre == nil || e.padre == t.raiz && e.tipo == etDocumento {
		return errTipoDeElemento
	}
	var marcas []marcaDeContenido
	conCampos := false
	e.recorrer(func(x *elementoLeido) {
		for _, h := range x.hijos {
			switch {
			case h.objeto != 0:
				conCampos = true
			case h.elemento == nil:
				marcas = append(marcas, h.marca())
			}
		}
	})
	if conCampos {
		return errAdornoConCampos
	}
	for _, m := range marcas {
		t.adornos[m] = true
	}
	padre := e.padre
	t.sacar(e)
	if len(padre.hijos) == 0 {
		t.vaciados = append(t.vaciados, padre)
	}
	return nil
}

// --- Escribirlo ---------------------------------------------------------------------

func (t *correctorDeEtiquetas) catalogo(c CambiosDeEtiquetas) {
	if c.Idioma == nil && c.Titulo == nil {
		return
	}
	raiz, _ := t.doc.trailer["Root"].(pdfRef)
	catalogo := copiaLlana(t.doc.catalogo())
	if c.Idioma != nil {
		if catalogo["Lang"] = cadenaUTF16(*c.Idioma); *c.Idioma == "" {
			delete(catalogo, "Lang")
		}
	}
	if c.Titulo != nil && strings.TrimSpace(*c.Titulo) != "" {
		vista, _ := t.doc.resolver(catalogo["ViewerPreferences"]).(pdfDict)
		vista = copiaLlana(vista)
		vista["DisplayDocTitle"] = true
		catalogo["ViewerPreferences"] = vista
	}
	t.cambiados[raiz.Num] = objetoSalida{valor: catalogo}
}

func (t *correctorDeEtiquetas) escribir() error {
	if t.raiz == nil {
		return nil
	}
	if err := t.quitarMarcas(); err != nil {
		return err
	}
	for _, e := range t.numerar() {
		d := t.dict(e)
		if t.hijos[e] {
			d["K"] = t.losHijos(e)
		}
		if e.padre.num != 0 {
			d["P"] = pdfRef{Num: e.padre.num}
		}
		if suyo := (objetoSalida{valor: d}); e.num <= t.doc.maxObjeto() {
			t.cambiados[e.num] = suyo
		} else {
			t.e.cuerpos[e.num-1] = suyo
		}
	}
	if t.hijos[t.raiz] || len(t.adornos) > 0 {
		t.escribirRaiz()
	}
	return nil
}

// numerar devuelve los elementos que hay que escribir. Los que iban dentro de su padre, sin
// objeto propio, reciben uno, y entonces también cambia el padre, y así hasta uno que lo tenga.
func (t *correctorDeEtiquetas) numerar() []*elementoLeido {
	var out []*elementoLeido
	var mirar func(e *elementoLeido) bool
	mirar = func(e *elementoLeido) bool {
		for _, h := range e.hijos {
			if h.elemento != nil && mirar(h.elemento) {
				t.hijos[e] = true
			}
		}
		if _, cambia := t.dicts[e]; e == t.raiz || !cambia && !t.hijos[e] {
			return false
		}
		out = append(out, e)
		if e.num != 0 {
			return false
		}
		e.num = t.e.reservar()
		return true
	}
	mirar(t.raiz)
	return out
}

// losHijos vuelve a escribir su /K.
func (t *correctorDeEtiquetas) losHijos(e *elementoLeido) pdfObj {
	suya, _ := t.dict(e)["Pg"].(pdfRef)
	out := make(pdfArray, 0, len(e.hijos))
	for _, h := range e.hijos {
		switch {
		case h.elemento != nil && h.elemento.num != 0:
			out = append(out, pdfRef{Num: h.elemento.num})
		case h.elemento != nil:
			out = append(out, h.elemento.dict)
		case h.objeto != 0:
			out = append(out, conPagina(pdfDict{"Type": pdfName("OBJR"), "Obj": pdfRef{Num: h.objeto}}, h.pagina))
		case h.flujo != 0:
			out = append(out, conPagina(pdfDict{"Type": pdfName("MCR"), "Stm": pdfRef{Num: h.flujo}, "MCID": int64(h.mcid)}, h.pagina))
		case h.pagina == suya.Num:
			out = append(out, int64(h.mcid))
		default:
			out = append(out, conPagina(pdfDict{"Type": pdfName("MCR"), "MCID": int64(h.mcid)}, h.pagina))
		}
	}
	if len(out) == 1 {
		return out[0]
	}
	return out
}

func conPagina(d pdfDict, pagina int) pdfDict {
	if pagina != 0 {
		d["Pg"] = pdfRef{Num: pagina}
	}
	return d
}

func (t *correctorDeEtiquetas) escribirRaiz() {
	raiz := copiaLlana(t.raiz.dict)
	if t.hijos[t.raiz] {
		raiz["K"] = t.losHijos(t.raiz)
	}
	if len(t.adornos) > 0 {
		raiz["ParentTree"], _ = t.sinDuenos(raiz["ParentTree"], t.clavesConAdornos(), 0)
	}
	ref, ok := t.doc.catalogo()["StructTreeRoot"].(pdfRef)
	if !ok {
		catalogo := t.doc.catalogo()
		num, _ := t.doc.trailer["Root"].(pdfRef)
		if ya, hay := t.cambiados[num.Num]; hay {
			catalogo, _ = ya.valor.(pdfDict)
		}
		catalogo = copiaLlana(catalogo)
		catalogo["StructTreeRoot"] = raiz
		t.cambiados[num.Num] = objetoSalida{valor: catalogo}
		return
	}
	t.cambiados[ref.Num] = objetoSalida{valor: raiz}
}

// --- Adornos ------------------------------------------------------------------------

// quitarMarcas cambia en el contenido la marca de lo que ya no se lee por la de un adorno.
func (t *correctorDeEtiquetas) quitarMarcas() error {
	de := map[marcaDeContenido]map[int]bool{} // por contenido: los números
	for m := range t.adornos {
		donde := marcaDeContenido{pagina: m.pagina, flujo: m.flujo}
		if m.flujo != 0 {
			donde.pagina = 0 // el mismo formulario, lo diga la página que lo diga
		}
		if de[donde] == nil {
			de[donde] = map[int]bool{}
		}
		de[donde][m.mcid] = true
	}
	paginas := map[int]int{}
	for i := range t.doc.NumPaginas() {
		if p, err := t.doc.Pagina(i); err == nil {
			paginas[p.num] = i
		}
	}
	for donde, numeros := range de {
		if donde.flujo != 0 {
			t.adornosDelFormulario(donde.flujo, numeros)
			continue
		}
		i, ok := paginas[donde.pagina]
		if !ok {
			continue // de una página que ya no está
		}
		if err := t.adornosDeLaPagina(i, numeros); err != nil {
			return err
		}
	}
	return nil
}

func (t *correctorDeEtiquetas) adornosDeLaPagina(i int, numeros map[int]bool) error {
	p, err := t.doc.Pagina(i)
	if err != nil {
		return err
	}
	contenido, err := t.doc.contenidoDePagina(p)
	if err != nil {
		return err
	}
	recursos, _ := t.doc.resolver(p.dict["Resources"]).(pdfDict)
	nodo, ok := t.doc.resolver(pdfRef{Num: p.num}).(pdfDict)
	if !ok {
		return errElementoPerdido
	}
	flujo := t.e.reservar()
	t.e.cuerpos[flujo-1] = objetoSalida{
		valor: pdfDict{"Filter": pdfName("FlateDecode")}, flujo: comprimirFlate(t.doc.conAdornos(contenido, recursos, numeros)), esFlujo: true,
	}
	pagina := copiaLlana(nodo)
	pagina["Contents"] = pdfRef{Num: flujo}
	t.cambiados[p.num] = objetoSalida{valor: pagina}
	return nil
}

func (t *correctorDeEtiquetas) adornosDelFormulario(num int, numeros map[int]bool) {
	st, ok := t.doc.resolver(pdfRef{Num: num}).(*pdfStream)
	if !ok {
		return
	}
	contenido, err := t.doc.datosDeFlujo(st)
	if err != nil {
		return
	}
	recursos, _ := t.doc.resolver(st.Dict["Resources"]).(pdfDict)
	dict := copiaLlana(st.Dict)
	for _, c := range []pdfName{"Length", "DecodeParms", "DL"} {
		delete(dict, c)
	}
	dict["Filter"] = pdfName("FlateDecode")
	t.cambiados[num] = objetoSalida{valor: dict, flujo: comprimirFlate(t.doc.conAdornos(contenido, recursos, numeros)), esFlujo: true}
}

// conAdornos es el contenido con esas marcas cambiadas.
func (d *PDFDoc) conAdornos(contenido []byte, recursos pdfDict, numeros map[int]bool) []byte {
	var b bytes.Buffer
	desde := 0
	for _, o := range d.opsDeContenido(contenido) {
		if o.op != "BDC" {
			continue
		}
		_, props := d.propiedadesDeMarca(recursos, o.operandos)
		if n, ok := comoEntero(d.resolver(props["MCID"])); !ok || n < 0 || n >= maxElementosDeEstructura || !numeros[int(n)] {
			continue
		}
		b.Write(contenido[desde:o.ini])
		b.WriteString("/Artifact BMC")
		desde = o.fin
	}
	b.Write(contenido[desde:])
	return b.Bytes()
}

// clavesConAdornos son, en cada clave del /ParentTree, las marcas que se quedan sin elemento.
func (t *correctorDeEtiquetas) clavesConAdornos() map[int]map[int]bool {
	out := map[int]map[int]bool{}
	for m := range t.adornos {
		var dueno pdfDict
		switch x := t.doc.resolver(pdfRef{Num: max(m.flujo, 0)}).(type) {
		case *pdfStream:
			dueno = x.Dict
		default:
			dueno, _ = t.doc.resolver(pdfRef{Num: m.pagina}).(pdfDict)
		}
		if n, ok := comoEntero(t.doc.resolver(dueno["StructParents"])); ok && n >= 0 && n < maxObjetosAnexo {
			if out[int(n)] == nil {
				out[int(n)] = map[int]bool{}
			}
			out[int(n)][m.mcid] = true
		}
	}
	return out
}

// sinDuenos quita del /ParentTree el dueño de esas marcas. Lo que es un objeto aparte se
// reescribe en su sitio; dice si lo que hay que cambiar es el propio valor.
func (t *correctorDeEtiquetas) sinDuenos(o pdfObj, claves map[int]map[int]bool, prof int) (pdfObj, bool) {
	nodo, ok := t.doc.resolver(o).(pdfDict)
	if !ok || prof > maxProfundidadDeEt {
		return o, false
	}
	nuevo, cambia := copiaLlana(nodo), false
	if hijos, ok := t.doc.resolver(nodo["Kids"]).(pdfArray); ok {
		hijos = slices.Clone(hijos)
		for i, h := range hijos {
			if x, c := t.sinDuenos(h, claves, prof+1); c {
				hijos[i], cambia = x, true
			}
		}
		nuevo["Kids"] = hijos
	}
	if nums, ok := t.doc.resolver(nodo["Nums"]).(pdfArray); ok {
		nums = slices.Clone(nums)
		for i := 0; i+1 < len(nums); i += 2 {
			clave, _ := comoEntero(t.doc.resolver(nums[i]))
			suyos, ok := t.doc.resolver(nums[i+1]).(pdfArray)
			quitar := claves[int(clave)]
			if len(quitar) == 0 || !ok {
				continue
			}
			suyos = slices.Clone(suyos)
			for n := range quitar {
				if n < len(suyos) {
					suyos[n] = pdfNull{}
				}
			}
			if ref, aparte := nums[i+1].(pdfRef); aparte {
				t.cambiados[ref.Num] = objetoSalida{valor: suyos}
				continue
			}
			nums[i+1], cambia = suyos, true
		}
		nuevo["Nums"] = nums
	}
	if ref, aparte := o.(pdfRef); aparte {
		if cambia {
			t.cambiados[ref.Num] = objetoSalida{valor: nuevo}
		}
		return o, false
	}
	return nuevo, cambia
}
