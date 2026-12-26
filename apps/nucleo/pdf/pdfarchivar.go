// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// Lo que hace que una copia PDF/A-2 cumpla de verdad (ISO 19005-2), además de llevar dentro sus
// letras (pdfincrustar.go): un perfil que diga qué color es cada color, cada comentario y cada
// campo con su dibujo puesto y a la vista, y nada que se ejecute, suene o dependa de otro fichero.
// Lo que la norma no admite como anotación —un vídeo, un sonido, una firma que ya no cubre el
// fichero— se queda dibujado en la página: se ve igual y ya no hace nada.
//
// Está medido con veraPDF sobre documentos corrientes, no solo sobre los que ya eran PDF/A.
type archivador struct {
	e *PDFEnsamblador
	l *lienzo
	// redibujar: el formulario avisa de que los dibujos de sus campos no valen.
	redibujar bool
	// rotos son los perfiles de color que no se pueden leer, por su número en la copia, con el
	// color que se pone en su lugar.
	rotos  map[int]pdfName
	planas tintasPlanas
	// recursos son los de cada flujo de contenido, por su número en la copia. Más de unos, si lo
	// comparten páginas que no los tienen iguales.
	recursos map[int][]recursosDeFlujo
	// impedimentos son los motivos por los que la copia no puede ser PDF/A.
	impedimentos []string
	// sinLetras son las fuentes del documento a las que les faltan letras que se usan.
	sinLetras map[string]bool
}

func nuevoArchivador(e *PDFEnsamblador, doc *PDFDoc) *archivador {
	return &archivador{
		e: e, l: &lienzo{d: doc, fuentes: map[string]*fuentePDF{}, incrustadas: map[*pdfStream]*letraAnot{}},
		redibujar: doc.necesitaApariencias(), planas: nuevasTintasPlanas(), recursos: map[int][]recursosDeFlujo{}, sinLetras: map[string]bool{},
	}
}

// suerteDeAnotacion es qué pasa con una anotación en la copia.
type suerteDeAnotacion int

const (
	anotacionQueda suerteDeAnotacion = iota
	anotacionSeFunde
	anotacionNoVa
)

// ladoMenor es lo menos que puede medir una página, en puntos (§6.1.13).
const ladoMenor = 3

const (
	marcaInvisible = 1 << 0
	marcaOculta    = 1 << 1
	marcaImprime   = 1 << 2
	marcaSinVista  = 1 << 5
	marcaConmuta   = 1 << 8
)

// admitidasEnArchivo son las que PDF/A-2 deja como anotación (§6.3.1). /FileAttachment también,
// pero solo si lo que lleva es a su vez PDF/A.
var admitidasEnArchivo = map[pdfName]bool{
	"Text": true, "Link": true, "FreeText": true, "Line": true, "Square": true, "Circle": true, "Polygon": true,
	"PolyLine": true, "Highlight": true, "Underline": true, "Squiggly": true, "StrikeOut": true, "Stamp": true,
	"Caret": true, "Ink": true, "Popup": true, "Widget": true, "PrinterMark": true, "TrapNet": true,
	"Watermark": true, "Redact": true,
}

// accionesDeArchivo son las que PDF/A-2 deja (§6.5.1): ir a un sitio, y poco más.
var accionesDeArchivo = map[pdfName]bool{
	"GoTo": true, "GoToR": true, "GoToE": true, "Thread": true, "URI": true, "Named": true, "SubmitForm": true,
}

var nombresDeAccion = map[pdfName]bool{"NextPage": true, "PrevPage": true, "FirstPage": true, "LastPage": true}

var modosDeFusion = map[pdfName]bool{
	"Normal": true, "Compatible": true, "Multiply": true, "Screen": true, "Overlay": true, "Darken": true,
	"Lighten": true, "ColorDodge": true, "ColorBurn": true, "HardLight": true, "SoftLight": true,
	"Difference": true, "Exclusion": true, "Hue": true, "Saturation": true, "Color": true, "Luminosity": true,
}

var intencionesDeColor = map[pdfName]bool{
	"RelativeColorimetric": true, "AbsoluteColorimetric": true, "Perceptual": true, "Saturation": true,
}

func esAnotacion(t pdfDict) bool {
	return t["Rect"] != nil && t["Subtype"] != nil && t["Type"] != pdfName("Page")
}

// sobra dice si una entrada no puede ir en la copia. Se decide antes de copiarla, para que no se
// quede dentro lo que colgaba de ella.
func (a *archivador) sobra(doc *PDFDoc, k pdfName, t pdfDict) bool {
	if a == nil {
		return false
	}
	switch k {
	case "AA", "OPI", "Alternates", "Interpolate", "CIDSet", "CharSet", "PresSteps", "EF":
		return true
	case "AP":
		return esAnotacion(t) // se pone la que se ve (anotacion)
	case "A", "PA", "Next":
		return doc.resolver(t["Subtype"]) == pdfName("Widget") || !a.accionAdmitida(doc, t[k], 0)
	case "TR", "TR2", "HT", "HTP":
		return t["S"] == nil // el /TR de una máscara sí es suyo
	case "PS", "Subtype2", "Ref":
		return doc.resolver(t["Subtype"]) == pdfName("Form")
	case "V":
		v, _ := doc.resolver(t[k]).(pdfDict)
		return v["ByteRange"] != nil
	case "RI", "Intent":
		// El /Intent de una capa es otra cosa.
		n, _ := doc.resolver(t[k]).(pdfName)
		return !intencionesDeColor[n] && (k == "RI" || doc.resolver(t["Subtype"]) == pdfName("Image"))
	}
	return false
}

func (a *archivador) accionAdmitida(doc *PDFDoc, v pdfObj, nivel int) bool {
	if nivel > 32 {
		return false
	}
	switch t := doc.resolver(v).(type) {
	case pdfDict:
		s, esAccion := doc.resolver(t["S"]).(pdfName)
		if !esAccion {
			return true // los atributos de una etiqueta también van en /A
		}
		if s == "Named" {
			n, _ := doc.resolver(t["N"]).(pdfName)
			return nombresDeAccion[n]
		}
		return accionesDeArchivo[s] || t["O"] != nil
	case pdfArray:
		return !slices.ContainsFunc(t, func(x pdfObj) bool { return !a.accionAdmitida(doc, x, nivel+1) })
	}
	return true
}

// ajustar corrige lo que sí va, pero no como venía.
func (a *archivador) ajustar(doc *PDFDoc, origen, copia pdfDict) {
	if copia["Subtype"] == pdfName("CIDFontType2") && copia["CIDToGIDMap"] == nil {
		copia["CIDToGIDMap"] = pdfName("Identity") // lo que se entiende sin decirlo
	}
	if origen["BaseFont"] != nil && origen["Subtype"] != nil {
		copia["Type"] = pdfName("Font")
	}
	switch bm := doc.resolver(origen["BM"]).(type) {
	case pdfName:
		if !modosDeFusion[bm] {
			copia["BM"] = pdfName("Normal")
		}
	case pdfArray:
		copia["BM"] = pdfName("Normal")
		for _, x := range bm {
			if n, _ := doc.resolver(x).(pdfName); modosDeFusion[n] {
				copia["BM"] = n
				break
			}
		}
	}
}

func (a *archivador) suerte(ad pdfDict) suerteDeAnotacion {
	d := a.l.d
	sub, _ := d.resolver(ad["Subtype"]).(pdfName)
	f, _ := comoEntero(d.resolver(ad["F"]))
	switch {
	case f&(marcaOculta|marcaSinVista) != 0:
		return anotacionNoVa // PDF/A no admite nada oculto, y enseñarlo sería cambiar el documento
	case !admitidasEnArchivo[sub]:
		return anotacionSeFunde
	case sub == "Widget":
		at := a.l.atributosDeCampo(ad)
		if v, _ := d.resolver(at["V"]).(pdfDict); v["ByteRange"] != nil {
			return anotacionSeFunde
		}
	}
	return anotacionQueda
}

// anotacionDePagina es una que se queda, con lo que decía su documento.
type anotacionDePagina struct {
	obj pdfObj
	ad  pdfDict
}

// paginas copia las páginas con sus anotaciones ya resueltas.
func (a *archivador) paginas(doc *PDFDoc) error {
	quedan, seFunden := make([][]anotacionDePagina, doc.NumPaginas()), make([][]pdfDict, doc.NumPaginas())
	a.e.excluidos = map[origenObj]bool{}
	for _, c := range doc.camposDeFirma() {
		a.e.excluidos[origenObj{doc: doc, num: c.num}] = true
	}
	for i := range quedan {
		p, err := doc.Pagina(i)
		if err != nil {
			return err
		}
		quedan[i], seFunden[i] = a.repartir(doc, p)
	}
	for i := range quedan {
		if err := a.pagina(doc, i, quedan[i]); err != nil {
			return err
		}
		if err := a.e.fundirWidgets(doc, seFunden[i]); err != nil {
			return err
		}
		a.cajas(a.e.ultimaPendiente())
	}
	return nil
}

// repartir separa las anotaciones de una página que se quedan de las que pasan a ser dibujo suyo.
// Ninguna otra viaja, la llame quien la llame.
func (a *archivador) repartir(doc *PDFDoc, p PDFPagina) (quedan []anotacionDePagina, seFunden []pdfDict) {
	lista, _ := doc.resolver(p.dict["Annots"]).(pdfArray)
	for _, o := range lista {
		ad, ok := doc.resolver(o).(pdfDict)
		if !ok {
			continue
		}
		suerte := a.suerte(ad)
		if suerte == anotacionQueda {
			quedan = append(quedan, anotacionDePagina{o, ad})
			continue
		}
		if suerte == anotacionSeFunde {
			seFunden = append(seFunden, ad)
		}
		if r, ok := o.(pdfRef); ok {
			a.e.excluidos[origenObj{doc: doc, num: r.Num}] = true
		}
	}
	return quedan, seFunden
}

// pagina copia una con las anotaciones que se quedan.
func (a *archivador) pagina(doc *PDFDoc, i int, quedan []anotacionDePagina) error {
	annots := make(pdfArray, len(quedan))
	for j, x := range quedan {
		annots[j] = x.obj
	}
	if err := a.e.anadirPagina(doc, i, 0, opcionesPagina{annots: annots}); err != nil {
		return err
	}
	copiadas, _ := a.e.ultimaPendiente().dict["Annots"].(pdfArray)
	for j := range copiadas {
		copia, ok := a.e.deSalida(copiadas[j]).(pdfDict)
		if !ok {
			continue
		}
		if err := a.anotacion(doc, quedan[j].ad, copia); err != nil {
			return err
		}
	}
	return nil
}

// cajas quita las que no llegan al tamaño mínimo: sin ella vale la de fuera, que es la que ya se
// usaba.
func (a *archivador) cajas(pp *paginaPendiente) {
	for _, k := range []pdfName{"CropBox", "BleedBox", "TrimBox", "ArtBox"} {
		if c, ok := a.l.rectangulo(pp.dict[k]); pp.dict[k] != nil && ok && (c[2]-c[0] < ladoMenor || c[3]-c[1] < ladoMenor) {
			delete(pp.dict, k)
		}
	}
}

// anotacion deja una copia impresa, a la vista y con un solo dibujo: el que se veía.
func (a *archivador) anotacion(doc *PDFDoc, ad, copia pdfDict) error {
	f, _ := comoEntero(doc.resolver(ad["F"]))
	copia["F"] = f&^(marcaInvisible|marcaOculta|marcaSinVista|marcaConmuta) | marcaImprime
	sub, _ := doc.resolver(ad["Subtype"]).(pdfName)
	if sub == "Popup" || sub == "Link" && a.l.aparienciaNormal(ad) == nil {
		return nil // ninguna de las dos necesita dibujo
	}
	if sub == "Widget" {
		if ft, _ := doc.resolver(a.l.atributosDeCampo(ad)["FT"]).(pdfName); ft == "Btn" {
			return a.boton(doc, ad, copia)
		}
	}
	num, rect, err := a.dibujo(doc, ad)
	if err != nil {
		return err
	}
	copia["AP"] = pdfDict{"N": pdfRef{Num: num}}
	if rect != nil {
		copia["Rect"] = arrayDeCaja(*rect)
	}
	return nil
}

// boton pone los dibujos de una casilla o un pulsador, que van por estados (§6.3.3).
func (a *archivador) boton(doc *PDFDoc, ad, copia pdfDict) error {
	ap, _ := doc.resolver(ad["AP"]).(pdfDict)
	suyos, _ := doc.resolver(ap["N"]).(pdfDict)
	estados := pdfDict{}
	for _, k := range clavesOrdenadas(suyos) {
		if _, ok := doc.resolver(suyos[k]).(*pdfStream); ok {
			estados[k] = a.e.copiarValor(doc, suyos[k])
		}
	}
	estado, dicho := doc.resolver(ad["AS"]).(pdfName)
	if len(estados) == 0 || a.redibujar && dicho {
		num, _, err := a.dibujo(doc, ad)
		if err != nil {
			return err
		}
		estado = cmp.Or(estado, "Off")
		estados[estado] = pdfRef{Num: num}
		copia["AS"] = estado
	}
	copia["AP"] = pdfDict{"N": estados}
	return nil
}

// dibujo escribe lo que se ve de una anotación, o un dibujo en blanco si no se ve nada, y dónde
// va si no es en su sitio.
func (a *archivador) dibujo(doc *PDFDoc, ad pdfDict) (int, *[4]float64, error) {
	ap, rect, letra, ok := a.e.aparienciaParaFundir(a.l, ad, a.redibujar)
	if a.l.sinLetra {
		a.l.sinLetra = false
		return 0, nil, errAplanarSinLetra
	}
	if ok && ap != nil {
		if num := a.e.copiarApariencia(doc, ap, letra); num != 0 {
			suyo, _ := a.l.rectangulo(ad["Rect"])
			if rect != suyo {
				return num, &rect, nil
			}
			return num, nil, nil
		}
	}
	r, _ := a.l.rectangulo(ad["Rect"])
	num := a.e.reservar()
	a.e.cuerpos[num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "Resources": pdfDict{}, "BBox": arrayDeCaja([4]float64{0, 0, r[2] - r[0], r[3] - r[1]}),
	}, esFlujo: true}
	return num, nil, nil
}

// --- El color y lo que queda ---------------------------------------------------------

// rematar dice qué color es cada color y repasa lo que se ha escrito. Devuelve la intención.
func (a *archivador) rematar(doc *PDFDoc) (pdfRef, error) {
	e := a.e
	a.heredarRecursos()
	a.buscarPerfilesRotos(doc)
	for i := range e.cuerpos {
		a.tablasDeCodigos(e.cuerpos[i].valor, 0)
		a.buscarPlanas(e.cuerpos[i].valor, 0)
	}
	for i := range e.cuerpos {
		e.cuerpos[i].valor = a.repasar(e.cuerpos[i].valor)
	}
	for _, k := range clavesOrdenadas(e.extrasCatalogo) {
		e.extrasCatalogo[k] = a.repasar(e.extrasCatalogo[k])
	}
	enTintas := a.contenidos()
	if len(a.sinLetras) > 0 {
		return pdfRef{}, errFuentesDeArchivo(slices.Sorted(maps.Keys(a.sinLetras)))
	}
	if len(a.impedimentos) > 0 {
		return pdfRef{}, fmt.Errorf("pdf: no se puede declarar PDF/A porque el documento %s", strings.Join(a.impedimentos, "; "))
	}
	perfil, n := doc.perfilDeArchivo()
	if perfil == nil || n == 3 && enTintas && doc.DeclaraPDFA() == "" {
		var err error
		if perfil, n, err = perfilParaArchivar(doc, enTintas); err != nil {
			return pdfRef{}, err
		}
	}
	if n != 3 {
		e.colorPorDefecto("DefaultRGB", 3, perfilDePantalla())
	}
	if n != 4 && enTintas {
		tintas, err := perfilDeCondicion(condicionesDeImprenta[0].clave)
		if err != nil {
			return pdfRef{}, err
		}
		e.colorPorDefecto("DefaultCMYK", 4, tintas)
	}
	nombre := cadenaUTF16(cmp.Or(descripcionICC(perfil), "Custom"))
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("OutputIntent"), "S": pdfName("GTS_PDFA1"), "OutputConditionIdentifier": pdfString("Custom"), "Info": nombre,
		"DestOutputProfile": e.flujoICC(perfil, int64(n)),
	}}
	return pdfRef{Num: num}, nil
}

func perfilDePantalla() []byte {
	b, _ := perfilesDeImprenta.ReadFile("datos/srgb.icc") // va en el binario: siempre está
	return b
}

// perfilDeArchivo es el de la intención de salida con la que el documento ya era PDF/A.
func (d *PDFDoc) perfilDeArchivo() ([]byte, int) {
	lista, _ := d.resolver(d.catalogo()["OutputIntents"]).(pdfArray)
	for _, o := range lista {
		it, _ := d.resolver(o).(pdfDict)
		if d.resolver(it["S"]) != pdfName("GTS_PDFA1") {
			continue
		}
		st, ok := d.resolver(it["DestOutputProfile"]).(*pdfStream)
		if !ok {
			continue
		}
		b, err := d.datosDeFlujo(st)
		if err != nil || len(b) < 132 {
			continue
		}
		if n := componentesDeEspacioICC(string(b[16:20])); n > 0 && leerPerfilICC(b, n) != nil {
			return b, n
		}
	}
	return nil, 0
}

// perfilParaArchivar es el de pantalla o, si el documento usa tintas, el de su imprenta o el de
// una corriente: el color de pantalla se dice aparte, y así ningún visor cambia nada.
func perfilParaArchivar(doc *PDFDoc, enTintas bool) ([]byte, int, error) {
	if !enTintas {
		return perfilDePantalla(), 3, nil
	}
	if st, ok := doc.resolver(doc.intencionDeImprenta()["DestOutputProfile"]).(*pdfStream); ok {
		if b, err := doc.datosDeFlujo(st); err == nil && esPerfilDePrensa(b) {
			return b, 4, nil
		}
	}
	b, err := perfilDeCondicion(condicionesDeImprenta[0].clave)
	return b, 4, err
}

// repasar deja los números que la norma admite (§6.1.13) y cambia un perfil que no se puede leer
// por el color de siempre, que es lo que ya se enseñaba.
func (a *archivador) repasar(v pdfObj) pdfObj {
	switch t := v.(type) {
	case int64:
		return max(math.MinInt32, min(t, math.MaxInt32))
	case float64:
		if math.Abs(t) > math.MaxInt32 { // sin decimales se escribiría como un entero
			return int64(max(math.MinInt32, min(t, math.MaxInt32)))
		}
	case pdfArray:
		if len(t) == 2 && t[0] == pdfName("ICCBased") {
			if r, ok := t[1].(pdfRef); ok && a.rotos[r.Num] != "" {
				return a.rotos[r.Num]
			}
		}
		for i := range t {
			t[i] = a.repasar(t[i])
		}
		if len(t) > 3 && t[0] == pdfName("DeviceN") {
			return a.variasTintas(t)
		}
		return a.plana(t)
	case pdfName:
		a.nombre(t)
	case pdfString:
		if len(t) > maxCadenaDeArchivo {
			a.impide("lleva un texto de más de 32 767 letras seguidas")
		}
	case pdfDict:
		return a.repasarDict(t)
	}
	return v
}

func (a *archivador) repasarDict(t pdfDict) pdfDict {
	for _, k := range clavesOrdenadas(t) {
		a.nombre(k)
		t[k] = a.repasar(t[k])
		switch n, _ := t[k].(pdfName); k {
		case "BaseFont", "FontName", "S":
			if n != "" {
				t[k] = enUTF8(n)
			}
		case "RoleMap":
			papeles := pdfDict{}
			for x, v := range a.e.copiaDeSalida(t[k]) {
				if n, ok := v.(pdfName); ok {
					v = enUTF8(n)
				}
				papeles[enUTF8(x)] = v
			}
			t[k] = papeles
		}
	}
	return t
}

func (a *archivador) buscarPerfilesRotos(doc *PDFDoc) {
	a.rotos = map[int]pdfName{}
	for o, num := range a.e.copiados {
		v, err := doc.objeto(o.num)
		if err != nil {
			continue
		}
		st, ok := v.(*pdfStream)
		if !ok || st.Dict["N"] == nil || doc.resolver(st.Dict["Type"]) != nil {
			continue
		}
		n, _ := comoInt(doc.resolver(st.Dict["N"]))
		if b, err := doc.datosDeFlujo(st); err == nil && leerPerfilICC(b, n) != nil {
			continue
		}
		switch n {
		case 1:
			a.rotos[num] = "DeviceGray"
		case 4:
			a.rotos[num] = "DeviceCMYK"
		default:
			a.rotos[num] = "DeviceRGB"
		}
	}
}

// recursosDeFlujo son los de un flujo de contenido de la copia.
type recursosDeFlujo struct {
	suyos, pagina pdfDict
}

// heredarRecursos da a cada formulario sin /Resources los de quien lo usa, que es de donde los
// toma todo lector, y apunta los que tiene cada contenido.
func (a *archivador) heredarRecursos() {
	for i := range a.e.pendientes {
		dict := a.e.pendientes[i].dict
		if dict["Resources"] == nil {
			dict["Resources"] = pdfDict{}
		}
		h := herenciaDeRecursos{a: a}
		h.pagina, _ = a.e.deSalida(dict["Resources"]).(pdfDict)
		a.apuntarRecursos(dict["Contents"], h.pagina, h.pagina)
		h.bajar(dict["Resources"], 0)
		annots, _ := a.e.deSalida(dict["Annots"]).(pdfArray)
		for _, x := range annots {
			an, _ := a.e.deSalida(x).(pdfDict)
			ap, _ := a.e.deSalida(an["AP"]).(pdfDict)
			if estados, ok := a.e.deSalida(ap["N"]).(pdfDict); ok && estados["BBox"] == nil {
				h.cada(estados, dict["Resources"], h.pagina, 0)
				continue
			}
			h.uno(ap["N"], dict["Resources"], h.pagina, 0)
		}
	}
}

// herenciaDeRecursos baja por lo que usa una página.
type herenciaDeRecursos struct {
	a      *archivador
	pagina pdfDict
}

// uno mira un formulario, un dibujo repetido o una fuente que se usa desde rec, que es dict.
func (h *herenciaDeRecursos) uno(x, rec pdfObj, dict pdfDict, nivel int) {
	a, num := h.a, 0
	if r, ok := x.(pdfRef); ok {
		if _, visto := a.recursos[r.Num]; visto || r.Num < 1 || r.Num > len(a.e.cuerpos) {
			return
		}
		num = r.Num
		a.recursos[num] = nil // antes de bajar, que puede volver a él
		x = a.e.cuerpos[num-1].valor
	}
	suyo, _ := x.(pdfDict)
	if sub := suyo["Subtype"]; suyo == nil || sub == pdfName("Image") || suyo["BaseFont"] != nil {
		delete(a.recursos, num)
		return
	}
	if suyo["Resources"] == nil {
		suyo["Resources"] = a.compartido(dict, rec)
	}
	suyos, _ := a.e.deSalida(suyo["Resources"]).(pdfDict)
	a.recursos[num] = []recursosDeFlujo{{suyos, h.pagina}}
	dibujos, _ := a.e.deSalida(suyo["CharProcs"]).(pdfDict)
	for _, d := range dibujos {
		a.apuntarRecursos(d, suyos, h.pagina)
	}
	h.bajar(suyo["Resources"], nivel+1)
}

func (h *herenciaDeRecursos) cada(cat pdfDict, rec pdfObj, dict pdfDict, nivel int) {
	for _, k := range clavesOrdenadas(cat) {
		h.uno(cat[k], rec, dict, nivel)
	}
}

// bajar mira todo lo que hay en unos recursos.
func (h *herenciaDeRecursos) bajar(rec pdfObj, nivel int) {
	e := h.a.e
	dict, _ := e.deSalida(rec).(pdfDict)
	if dict == nil || nivel > maxProfundidadFormulario {
		return
	}
	for _, clase := range []pdfName{"XObject", "Pattern", "Font"} {
		cat, _ := e.deSalida(dict[clase]).(pdfDict)
		h.cada(cat, rec, dict, nivel)
	}
	estados, _ := e.deSalida(dict["ExtGState"]).(pdfDict)
	for _, k := range clavesOrdenadas(estados) {
		gs, _ := e.deSalida(estados[k]).(pdfDict)
		if mascara, _ := e.deSalida(gs["SMask"]).(pdfDict); mascara["G"] != nil {
			h.uno(mascara["G"], rec, dict, nivel)
		}
	}
}

// apuntarRecursos dice cuáles son los de un contenido, o los de cada uno de su lista.
func (a *archivador) apuntarRecursos(v pdfObj, suyos, pagina pdfDict) {
	if arr, ok := a.e.deSalida(v).(pdfArray); ok {
		for _, x := range arr {
			a.apuntarRecursos(x, suyos, pagina)
		}
		return
	}
	r, ok := v.(pdfRef)
	if !ok || slices.ContainsFunc(a.recursos[r.Num], func(de recursosDeFlujo) bool { return identidadDe(de.suyos) == identidadDe(suyos) }) {
		return
	}
	a.recursos[r.Num] = append(a.recursos[r.Num], recursosDeFlujo{suyos, pagina})
}

// estaDefinido dice si ese nombre es algo para alguno de los que usan el contenido.
func (a *archivador) estaDefinido(usan []recursosDeFlujo, clase, nombre pdfName) bool {
	alguno := false
	for _, de := range usan {
		alguno = a.tieneRecurso(de, clase, nombre) || alguno
	}
	return alguno
}

// tieneRecurso dice si un contenido define ese nombre. La categoría que no declara la toma de la
// página, como al pintar (recursosConHerencia), y aquí se le pone.
func (a *archivador) tieneRecurso(de recursosDeFlujo, clase, nombre pdfName) bool {
	suyos, _ := a.e.deSalida(de.suyos[clase]).(pdfDict)
	v := suyos[nombre]
	if v != nil {
		return true
	}
	if suyos == nil {
		fuera, _ := a.e.deSalida(de.pagina[clase]).(pdfDict)
		v = fuera[nombre]
	}
	if v == nil && clase == "Font" {
		// La letra que no está definida se pinta con Helvetica.
		v = a.e.copiarValor(a.l.d, pdfDict{
			"Type": pdfName("Font"), "Subtype": pdfName("Type1"), "BaseFont": pdfName("Helvetica"), "Encoding": pdfName("WinAnsiEncoding"),
		})
	}
	if v == nil {
		return false
	}
	if suyos == nil {
		suyos = pdfDict{}
		de.suyos[clase] = suyos
	}
	suyos[nombre] = v
	return true
}

// compartido es una referencia a esos recursos: los de una página van dentro de ella.
func (a *archivador) compartido(dict pdfDict, ref pdfObj) pdfObj {
	if _, ya := ref.(pdfRef); ya {
		return ref
	}
	num := a.e.reservar()
	a.e.cuerpos[num-1] = objetoSalida{valor: dict}
	return pdfRef{Num: num}
}
