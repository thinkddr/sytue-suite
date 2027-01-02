// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Llevar y traer comentarios entre lectores, sin mandar el documento.
//
// Es como se revisa un documento entre varios: cada uno comenta su copia y manda
// solo sus comentarios, en XFDF (ISO 19444-1) o en FDF (ISO 32000-1, §12.7.7), y
// quien junta las revisiones los trae todos al original. Los dos formatos dicen lo
// mismo que el diccionario de la anotación, así que aquí se trabaja con ese
// diccionario y cada formato solo lo escribe y lo lee (pdfcomentariosxfdf.go,
// pdffdf.go).
//
// Cada comentario tiene un nombre (/NM) que no cambia de un fichero a otro. Traer
// dos veces los de la misma persona no los repite: el que ya está se queda, y el que
// cambió se pone al día.
package pdf

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// maxBytesComentarios acota el fichero que se trae. Es más que el de los datos de
// un formulario porque un sello viaja con su dibujo y un adjunto con su contenido.
const maxBytesComentarios = 16 << 20

// tiposDeComentario son las anotaciones que viajan. Un enlace, un campo o un vídeo no
// son comentarios de nadie, y de un fichero ajeno no se traen.
var tiposDeComentario = map[pdfName]bool{
	"Text": true, "FreeText": true, "Line": true, "Square": true, "Circle": true, "Polygon": true,
	"PolyLine": true, "Highlight": true, "Underline": true, "Squiggly": true, "StrikeOut": true,
	"Stamp": true, "Caret": true, "Ink": true, "FileAttachment": true, "Redact": true,
}

// clavesDeComentario es todo lo que se lleva y se trae de una anotación. Las
// acciones (/A, /AA) no están: un comentario ajeno no hace nada al pulsarlo.
var clavesDeComentario = []pdfName{
	"Subtype", "Rect", "Contents", "RC", "DA", "DS", "Q", "T", "Subj", "NM", "M", "CreationDate", "F", "C", "IC",
	"CA", "BS", "Border", "BE", "RD", "LE", "L", "LL", "LLE", "LLO", "Cap", "CP", "CO", "CL", "QuadPoints",
	"Vertices", "InkList", "Name", "Sy", "State", "StateModel", "RT", "IT", "AP", "AS", "FS", "Open", "Rotate",
	"OverlayText", "Repeat", "Measure",
}

// ComentariosImportados cuenta lo que se ha hecho con cada uno.
type ComentariosImportados struct {
	Nuevos       int `json:"nuevos"`
	Actualizados int `json:"actualizados"`
	// Iguales ya estaban en el documento.
	Iguales int `json:"iguales"`
	// Omitidos no son comentarios, están rotos o son de una página que no existe.
	Omitidos int `json:"omitidos"`
}

// comentarioPropio es una anotación del documento que viaja.
type comentarioPropio struct {
	pagina, num int // num es su objeto; 0 si está escrita dentro de /Annots
	lugar       int // en el /Annots de su página
	dict        pdfDict
	nombre      string
}

// comentariosQueViajan son los del documento, con las marcas de estado.
func (d *PDFDoc) comentariosQueViajan() []comentarioPropio {
	var out []comentarioPropio
	usados := nombresPorPagina{}
	for i := range d.paginas {
		anots, _ := d.resolver(d.paginas[i].dict["Annots"]).(pdfArray)
		for k, a := range anots {
			ad, ok := d.resolver(a).(pdfDict)
			if !ok {
				continue
			}
			if sub, _ := d.resolver(ad["Subtype"]).(pdfName); !tiposDeComentario[sub] {
				continue
			}
			r, _ := a.(pdfRef)
			out = append(out, comentarioPropio{pagina: i, num: r.Num, lugar: k, dict: ad, nombre: usados.unico(i, d.nombreDeComentario(i, ad))})
		}
	}
	return out
}

// claveDeComentario: el /NM es único en su página (§12.5.2), no en el documento. Uno con
// páginas duplicadas los trae repetidos.
type claveDeComentario struct {
	pagina int
	nombre string
}

// nombresPorPagina cuenta cuántas veces ha salido cada nombre en su página.
type nombresPorPagina map[claveDeComentario]int

// unico devuelve el nombre, u otro que sale de él si en su página ya lo hay.
func (u nombresPorPagina) unico(pagina int, nombre string) string {
	clave := claveDeComentario{pagina, nombre}
	veces := u[clave]
	u[clave]++
	if veces == 0 {
		return nombre
	}
	h := sha256.Sum256(fmt.Appendf(nil, "%s %d", nombre, veces))
	return u.unico(pagina, nombreDeResumen(h[:]))
}

// nombreDeComentario es su /NM, o uno que sale de lo que dice: siempre el mismo, para
// que al volver se sepa que es él.
func (d *PDFDoc) nombreDeComentario(pagina int, ad pdfDict) string {
	if n := strings.TrimSpace(d.textoDe(ad["NM"])); n != "" {
		return n
	}
	h := sha256.New()
	fmt.Fprintln(h, pagina)
	for _, k := range []pdfName{"Subtype", "Contents", "T", "M", "State"} {
		fmt.Fprintf(h, "%s=%v\n", k, d.resolver(ad[k]))
	}
	for _, n := range (&lienzo{d: d}).reales(ad["Rect"]) {
		fmt.Fprintf(h, "%.2f ", n)
	}
	return nombreDeResumen(h.Sum(nil))
}

// nombreNuevo es el /NM de una anotación que se crea: con él, un comentario que se lleva
// a otro lector y vuelve es el mismo y no otro igual.
func nombreNuevo(num int, dict pdfDict) pdfString {
	h := sha256.Sum256(fmt.Appendf(serializarObjetoPDF(dict), " %d", num))
	return pdfString(nombreDeResumen(h[:]))
}

// nombreDeResumen le da a un resumen la forma de los nombres que escriben Acrobat y
// Foxit.
func nombreDeResumen(b []byte) string {
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// textoDe lee una cadena, venga como cadena, nombre o flujo (/RC puede serlo).
func (d *PDFDoc) textoDe(v pdfObj) string {
	switch x := d.resolver(v).(type) {
	case pdfString:
		return decodificarTextoPDF(x)
	case pdfName:
		return string(x)
	case *pdfStream:
		if datos, err := d.datosDeFlujo(x); err == nil {
			return decodificarTextoPDF(pdfString(datos))
		}
	}
	return ""
}

// cadenaDeTexto es la cadena más sencilla que lo dice.
func cadenaDeTexto(s string) pdfString {
	for i := range len(s) {
		if s[i] >= 0x7F || s[i] < 0x20 && s[i] != '\n' && s[i] != '\r' && s[i] != '\t' {
			return cadenaUTF16(s)
		}
	}
	return pdfString(s)
}

// --- Traer ------------------------------------------------------------------------

// comentarioAjeno es uno que viene en un fichero. Su diccionario puede apuntar a
// objetos de lecturaDeComentarios.fuente.
type comentarioAjeno struct {
	pagina        int
	dict          pdfDict
	nombre, padre string // padre es el nombre de aquel al que responde
}

type lecturaDeComentarios struct {
	fuente   *PDFDoc
	lista    []comentarioAjeno
	omitidos int
}

// ImportarComentariosPDF pone en el documento los comentarios de un fichero XFDF o
// FDF. Van anexados, así que las firmas del documento siguen valiendo si lo admiten.
func ImportarComentariosPDF(doc *PDFDoc, datos []byte) ([]byte, ComentariosImportados, error) {
	var hecho ComentariosImportados
	if len(datos) == 0 {
		return nil, hecho, inputError("The comments file is empty.")
	}
	if len(datos) > maxBytesComentarios {
		return nil, hecho, inputError("The comments file is too large.")
	}
	leer := leerComentariosXFDF
	if EsFDF(datos) {
		leer = leerComentariosFDF
	}
	leido, err := leer(datos)
	if err != nil {
		return nil, hecho, err
	}
	if len(leido.lista) == 0 {
		return nil, hecho, inputError("The file has no comments.")
	}
	if len(leido.lista) > maxAnotacionesPorDocumento {
		return nil, hecho, inputError(fmt.Sprintf("Too many comments (maximum %d).", maxAnotacionesPorDocumento))
	}
	desdeCero(leido.lista, len(doc.paginas))
	return traerComentarios(doc, leido, false)
}

func traerComentarios(doc *PDFDoc, leido lecturaDeComentarios, reescrito bool) ([]byte, ComentariosImportados, error) {
	hecho := ComentariosImportados{Omitidos: leido.omitidos}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, hecho, err
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, hecho, err
	}
	t := traida{doc: doc, e: e, fuente: leido.fuente, numDe: map[claveDeComentario]int{}, hecho: &hecho, cambio: anexoAnotaciones}
	t.repartir(leido.lista)
	if len(t.pone) == 0 {
		// Todo estaba ya: el documento se queda como está.
		return slices.Clone(doc.buf), hecho, nil
	}
	if doc.conservaFirmas() && t.cambiaAlguno {
		return nil, hecho, fmt.Errorf("%w: hay comentarios que ya estaban y han cambiado", ErrInvalidaFirmas)
	}
	if err := admiteAnexo(doc, t.cambio); err != nil && doc.conservaFirmas() {
		return nil, hecho, err
	}
	cambiados, err := t.escribir()
	if err != nil {
		return nil, hecho, err
	}
	out, err := anexar(doc, e, cambiados)
	if err != nil && !doc.conservaFirmas() && !reescrito {
		// Una página que no se deja anexar (su objeto es de otra generación) no es una
		// firma que se pierda: se escribe el documento entero y se le anexa a la copia.
		if doc, err = doc.reescrito(); err != nil {
			return nil, hecho, err
		}
		return traerComentarios(doc, leido, true)
	}
	return out, hecho, err
}

// desdeCero corrige un fichero que cuenta las páginas desde 1, como los de iText: ninguno
// es de la 0 y alguno sería de la siguiente a la última.
func desdeCero(lista []comentarioAjeno, paginas int) {
	menor, mayor := paginas, -1
	for _, c := range lista {
		menor, mayor = min(menor, c.pagina), max(mayor, c.pagina)
	}
	if menor < 1 || mayor != paginas {
		return
	}
	for i := range lista {
		lista[i].pagina--
	}
}

// traida es una importación en curso.
type traida struct {
	doc, fuente *PDFDoc
	e           *PDFEnsamblador
	numDe       map[claveDeComentario]int // su objeto en el documento
	pone        []puesto
	hecho       *ComentariosImportados
	cambio      cambioAnexo
	// cambiaAlguno: se cambia un comentario que ya estaba, y no solo se añaden.
	cambiaAlguno bool
}

// puesto es un comentario que se escribe y dónde: num es su objeto, y sustituye, si
// no es nil, el que ya estaba.
type puesto struct {
	comentarioAjeno
	num       int
	sustituye *comentarioPropio
}

// repartir decide qué se hace con cada uno: nuevo, puesto al día, igual o fuera.
func (t *traida) repartir(lista []comentarioAjeno) {
	propios := t.doc.comentariosQueViajan()
	porNombre := make(map[claveDeComentario]*comentarioPropio, len(propios))
	for i := range propios {
		p := &propios[i]
		clave := claveDeComentario{p.pagina, p.nombre}
		porNombre[clave] = p
		if p.num != 0 {
			t.numDe[clave] = p.num
		}
	}
	deAlguien := estadosDeAlguien(lista, porNombre)
	usados, sinNombre := nombresPorPagina{}, t.sinNombrePropio(propios)
	for _, c := range lista {
		c.nombre = usados.unico(c.pagina, c.nombre)
		clave := claveDeComentario{c.pagina, c.nombre}
		_, esEstado := c.dict["State"]
		if esEstado && !deAlguien[clave] {
			continue
		}
		if c.pagina < 0 || c.pagina >= len(t.doc.paginas) {
			t.hecho.Omitidos++
			continue
		}
		propio := porNombre[clave]
		if propio == nil {
			propio = t.elMismo(sinNombre, c)
		}
		switch {
		case propio == nil:
			num := t.e.reservar()
			t.numDe[clave] = num
			t.pone = append(t.pone, puesto{comentarioAjeno: c, num: num})
			if esEstado {
				t.hecho.Actualizados++ // no es otro comentario: es lo que se decidió de uno
			} else {
				t.hecho.Nuevos++
			}
		case t.dicenLoMismo(propio.dict, c.dict):
			t.numDe[clave] = propio.num
			if !esEstado {
				t.hecho.Iguales++
			}
			continue
		default:
			num := propio.num
			if num == 0 {
				num = t.e.reservar()
			}
			t.numDe[clave] = num
			t.pone = append(t.pone, puesto{comentarioAjeno: c, num: num, sustituye: propio})
			t.cambiaAlguno = true
			t.hecho.Actualizados++
		}
		if !comentarioAdmitido(c.dict) {
			t.cambio = anexoAnotacionesQueTapan
		}
	}
}

// estadosDeAlguien son las marcas de estado que hablan de un comentario que está o que
// viene. Se encadenan —la segunda decisión de una persona responde a la primera
// (§12.5.6.3)—, así que se siguen hasta que no sale ninguna más.
func estadosDeAlguien(lista []comentarioAjeno, propios map[claveDeComentario]*comentarioPropio) map[claveDeComentario]bool {
	hay := map[claveDeComentario]bool{}
	for clave := range propios {
		hay[clave] = true
	}
	responden := map[claveDeComentario][]string{} // a quién → las marcas que le responden
	for _, c := range lista {
		if _, esEstado := c.dict["State"]; esEstado {
			de := claveDeComentario{c.pagina, c.padre}
			responden[de] = append(responden[de], c.nombre)
		} else {
			hay[claveDeComentario{c.pagina, c.nombre}] = true
		}
	}
	for cola := slices.Collect(maps.Keys(hay)); len(cola) > 0; cola = cola[1:] {
		for _, nombre := range responden[cola[0]] {
			if marca := (claveDeComentario{cola[0].pagina, nombre}); !hay[marca] {
				hay[marca] = true
				cola = append(cola, marca)
			}
		}
	}
	return hay
}

// sinNombrePropio son los comentarios del documento sin /NM, por lo que dicen.
func (t *traida) sinNombrePropio(propios []comentarioPropio) map[claveDeComentario][]*comentarioPropio {
	out := map[claveDeComentario][]*comentarioPropio{}
	for i := range propios {
		if p := &propios[i]; t.doc.textoDe(p.dict["NM"]) == "" {
			clave := claveDeComentario{p.pagina, sinRetornos.Replace(t.doc.loQueDice(p.dict))}
			out[clave] = append(out[clave], p)
		}
	}
	return out
}

// maxParecidos es con cuántos que dicen lo mismo se compara uno.
const maxParecidos = 50

// elMismo busca un comentario del documento sin /NM que diga lo mismo: el lector que
// lo sacó le puso el nombre que quiso.
func (t *traida) elMismo(sinNombre map[claveDeComentario][]*comentarioPropio, c comentarioAjeno) *comentarioPropio {
	iguales := sinNombre[claveDeComentario{c.pagina, sinRetornos.Replace(t.fuente.loQueDice(c.dict))}]
	for _, p := range iguales[:min(len(iguales), maxParecidos)] {
		if t.dicenLoMismo(p.dict, c.dict) {
			return p
		}
	}
	return nil
}

// dicenLoMismo compara lo que se ve y se lee de un comentario del documento y de otro
// del fichero. La caja de lo que trae su propia geometría no cuenta: la pone quien
// dibuja.
func (t *traida) dicenLoMismo(propio, ajeno pdfDict) bool {
	claves := []pdfName{"Subtype", "Contents", "T", "Subj", "State", "C", "IC", "CA", "Name", "QuadPoints", "L", "Vertices", "InkList", "LE", "M"}
	if ajeno["QuadPoints"] == nil && ajeno["L"] == nil && ajeno["Vertices"] == nil && ajeno["InkList"] == nil {
		claves = append(claves, "Rect")
	}
	for _, k := range claves {
		a, b := t.doc.resolver(propio[k]), t.fuente.resolver(ajeno[k])
		if k == "C" || k == "IC" {
			ca, oka := rgbDeMK(a)
			cb, okb := rgbDeMK(b)
			if oka != okb || oka && math.Abs(ca[0]-cb[0])+math.Abs(ca[1]-cb[1])+math.Abs(ca[2]-cb[2]) > 0.02 {
				return false
			}
			continue
		}
		if k == "CA" && a == nil {
			a = 1.0
		}
		if k == "CA" && b == nil {
			b = 1.0
		}
		if k == "Contents" {
			if sinRetornos.Replace(t.doc.loQueDice(propio)) != sinRetornos.Replace(t.fuente.loQueDice(ajeno)) {
				return false
			}
			continue
		}
		if !t.parecidos(a, b, 0) {
			return false
		}
	}
	return true
}

var sinRetornos = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// loQueDice es el texto de un comentario: su /Contents; si solo trae el texto con formato
// (/RC), lo que dice, y si un cuadro de texto o un sello no trae ninguno, lo que pinta.
func (d *PDFDoc) loQueDice(ad pdfDict) string {
	if s := d.textoDe(ad["Contents"]); s != "" {
		return s
	}
	if rc := d.textoDe(ad["RC"]); rc != "" {
		if raiz, err := leerXML([]byte(rc)); err == nil && raiz.primero("body") != nil {
			return textoSinFormato(raiz.primero("body"))
		}
	}
	if ad["Subtype"] == pdfName("FreeText") || ad["Subtype"] == pdfName("Stamp") {
		return d.loQuePinta(ad)
	}
	return ""
}

func (d *PDFDoc) loQuePinta(ad pdfDict) string {
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	ap := l.aparienciaNormal(ad)
	if ap == nil {
		return ""
	}
	datos, err := d.datosDeFlujo(ap)
	if err != nil {
		return ""
	}
	recursos, _ := d.resolver(ap.Dict["Resources"]).(pdfDict)
	var renglones []string
	for _, f := range l.fragmentosEditables(datos, recursos, 0) {
		renglones = append(renglones, strings.TrimSpace(f.Texto))
	}
	return strings.TrimSpace(strings.Join(renglones, "\n"))
}

func (t *traida) parecidos(a, b pdfObj, prof int) bool {
	a, b = t.doc.resolver(a), t.fuente.resolver(b)
	va, esA := a.(pdfArray)
	vb, esB := b.(pdfArray)
	if len(va) > 0 || len(vb) > 0 {
		if !esA || !esB || len(va) != len(vb) || prof > 3 {
			return false
		}
		for i := range va {
			if !t.parecidos(va[i], vb[i], prof+1) {
				return false
			}
		}
		return true
	}
	if esNumeroPDF(a) || esNumeroPDF(b) {
		return esNumeroPDF(a) && esNumeroPDF(b) && math.Abs(comoReal(a)-comoReal(b)) <= 0.01
	}
	return sinRetornos.Replace(t.doc.textoDe(a)) == sinRetornos.Replace(t.fuente.textoDe(b))
}

func esNumeroPDF(o pdfObj) bool {
	switch o.(type) {
	case int64, float64:
		return true
	}
	return false
}

// conCaja completa el /Rect de uno que no lo trae con el sitio que ocupa lo que dibuja.
func conCaja(d *PDFDoc, ad pdfDict) {
	l := &lienzo{d: d}
	if _, ok := l.rectangulo(ad["Rect"]); ok {
		return
	}
	var pts []float64
	for _, k := range []pdfName{"QuadPoints", "L", "Vertices"} {
		pts = append(pts, l.reales(ad[k])...)
	}
	trazos, _ := d.resolver(ad["InkList"]).(pdfArray)
	for _, t := range trazos {
		pts = append(pts, l.reales(t)...)
	}
	if len(pts) < 4 {
		return
	}
	caja := [4]float64{pts[0], pts[1], pts[0], pts[1]}
	for i := 0; i+1 < len(pts); i += 2 {
		caja = unirCajas(caja, [4]float64{pts[i], pts[i+1], pts[i], pts[i+1]})
	}
	ad["Rect"] = rectPDF(caja)
}

// escribir deja cada comentario en su objeto y en el /Annots de su página, y
// devuelve los objetos del documento que cambian.
func (t *traida) escribir() (map[int]objetoSalida, error) {
	cambiados := map[int]objetoSalida{}
	porPagina := map[int][]puesto{}
	for _, p := range t.pone {
		porPagina[p.pagina] = append(porPagina[p.pagina], p)
	}
	for i := range t.doc.paginas {
		if len(porPagina[i]) == 0 {
			continue
		}
		num := t.doc.paginas[i].num
		nodo, ok := t.doc.resolver(pdfRef{Num: num}).(pdfDict)
		if num == 0 || !ok {
			return nil, fmt.Errorf("%w: no se sabe qué objeto es la página %d", ErrInvalidaFirmas, i+1)
		}
		annots, enPagina, transparente := arrayResuelto(t.doc, nodo["Annots"]), false, false
		for _, p := range porPagina[i] {
			dict := t.anotacion(p)
			transparente = transparente || dict["Subtype"] == pdfName("Highlight") || dict["CA"] != nil
			switch {
			case p.sustituye == nil:
				annots, enPagina = append(annots, pdfRef{Num: p.num}), true
			case p.sustituye.num == 0 && p.sustituye.lugar < len(annots):
				annots[p.sustituye.lugar], enPagina = pdfRef{Num: p.num}, true
			case p.sustituye.num != 0:
				cambiados[p.num] = objetoSalida{valor: dict}
				continue
			}
			t.e.cuerpos[p.num-1] = objetoSalida{valor: dict}
		}
		if !enPagina {
			continue
		}
		pagina := copiaLlana(nodo)
		pagina["Annots"] = annots
		if grupo := t.doc.grupoDePDFA(); grupo != nil && transparente && pagina["Group"] == nil {
			pagina["Group"] = grupo
		}
		cambiados[num] = objetoSalida{valor: pagina}
	}
	return cambiados, nil
}

// anotacion es el diccionario que se escribe.
func (t *traida) anotacion(p puesto) pdfDict {
	limpio := pdfDict{}
	for _, k := range clavesDeComentario {
		if v, hay := p.dict[k]; hay && t.fuente.resolver(v) != nil {
			limpio[k] = v
		}
	}
	dict, _ := t.e.copiarValor(t.fuente, limpio).(pdfDict)
	dict["Type"] = pdfName("Annot")
	dict["NM"] = cadenaDeTexto(p.nombre)
	dict["P"] = pdfRef{Num: t.doc.paginas[p.pagina].num}
	delete(dict, "RT")
	if num := t.numDe[claveDeComentario{p.pagina, p.padre}]; p.padre != "" && num != 0 && num != p.num {
		dict["IRT"] = pdfRef{Num: num}
		dict["RT"] = pdfName("R")
		if rt, _ := t.fuente.resolver(p.dict["RT"]).(pdfName); rt == "Group" {
			dict["RT"] = rt
		}
	}
	if dict["State"] == nil && dict["RT"] != pdfName("R") && (&lienzo{d: t.fuente}).aparienciaNormal(limpio) == nil {
		// Vienen sin ella casi todos: Acrobat y Foxit solo mandan la de los sellos. Una
		// respuesta o un estado no se dibujan (aparienciaSintetica).
		delete(dict, "AP")
		t.e.dibujarComentario(t.fuente, limpio, dict, t.doc.paginas[p.pagina].Rotacion)
	}
	if p.sustituye != nil {
		// Lo que el fichero no dice se queda como estaba: el dibujo de un sello propio
		// que no se sabe rehacer, su ventana, su capa y su sitio en la estructura.
		for _, k := range []pdfName{"AP", "Popup", "OC", "StructParent"} {
			if v, hay := p.sustituye.dict[k]; hay && dict[k] == nil {
				dict[k] = v
			}
		}
	}
	return dict
}
