// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Etiquetar un documento que no lo está: poner en su contenido las marcas que dicen a qué
// parte pertenece cada cosa, y el árbol que dice qué es cada parte y en qué orden se lee
// (§14.6 a 14.8). Lo que se pinta no cambia: solo se añaden marcas. Lo que es de cada parte
// lo decide pdflectura.go.
//
// Va anexado (pdfanexo.go): el título, los adjuntos y lo demás se quedan como están.

// OpcionesDeEtiquetado es lo que se dice al etiquetar.
type OpcionesDeEtiquetado struct {
	// Idioma es el del texto («es», «pt-BR»). Vacío deja el que tenga.
	Idioma string
	// Rehacer cambia por otras las etiquetas que ya tiene.
	Rehacer bool
}

// errYaEtiquetado: tiene un árbol de etiquetas y no se ha pedido rehacerlo.
var errYaEtiquetado = &OperationFailure{Status: 409, Code: "pdf_already_tagged", Message: "The document is already tagged."}

// EtiquetarPDF devuelve el documento con sus etiquetas.
func EtiquetarPDF(doc *PDFDoc, o OpcionesDeEtiquetado) ([]byte, error) {
	if doc.arbolDeEtiquetas() != nil && !o.Rehacer {
		return nil, errYaEtiquetado
	}
	if o.Idioma != "" && !esIdioma(o.Idioma) {
		return nil, inputError("The document language is not valid.")
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: las etiquetas cambian el contenido firmado", ErrInvalidaFirmas)
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return anexarEtiquetas(d, o) })
}

func anexarEtiquetas(doc *PDFDoc, o OpcionesDeEtiquetado) ([]byte, error) {
	if err := admiteAnexo(doc, anexoOtro); err != nil {
		return nil, err
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	leido := doc.leerDocumento()
	t := &escritorDeEtiquetas{doc: doc, e: e, cambiados: map[int]objetoSalida{}, claveDe: map[int]int{}}
	if viejo := doc.arbolDeEtiquetas(); viejo != nil {
		t.primera = int(min(max(doc.siguienteClaveDeEtiquetas(viejo), 0), 1<<30))
	}
	t.raiz, t.documento = e.reservar(), e.reservar()
	var hijos pdfArray
	for _, l := range leido {
		suyos, err := t.pagina(l)
		if err != nil {
			return nil, err
		}
		hijos = append(hijos, suyos...)
	}
	t.catalogo(hijos, o)
	return anexar(doc, e, t.cambiados)
}

// escritorDeEtiquetas escribe las marcas y el árbol.
type escritorDeEtiquetas struct {
	doc             *PDFDoc
	e               *PDFEnsamblador
	cambiados       map[int]objetoSalida
	raiz, documento int
	// claveDe es el índice en el /ParentTree de cada flujo con marcas: el objeto de la página
	// o el del formulario.
	claveDe map[int]int
	// primera es la primera clave libre: las de antes quedan para lo que no se toca.
	primera int
	// padres es el /ParentTree: de quién es cada marca de un flujo, o una anotación.
	padres []pdfObj

	// De la página que se está escribiendo.
	lectura  *lecturaDePagina
	num      int
	duenos   map[string]duenoDeOperador
	prefijos map[string]bool
	marcas   map[*piezaDePagina][]marcaEscrita
	conAlgo  map[*piezaDePagina]bool
}

type duenoDeOperador struct {
	pieza *piezaDePagina
	// n es su lugar entre los de la pieza.
	n int
}

// marcaEscrita es un trozo de contenido marcado para una pieza.
type marcaEscrita struct {
	marcaDeContenido
	n int
}

// clave aparta un índice del /ParentTree.
func (t *escritorDeEtiquetas) clave(de pdfObj) int {
	t.padres = append(t.padres, de)
	return t.primera + len(t.padres) - 1
}

// pagina escribe una y devuelve sus elementos.
func (t *escritorDeEtiquetas) pagina(l *lecturaDePagina) (pdfArray, error) {
	nodo, ok := t.doc.resolver(pdfRef{Num: l.pagina.num}).(pdfDict)
	if l.pagina.num == 0 || !ok {
		return nil, fmt.Errorf("%w: no se sabe qué objeto es la página %d", ErrInvalidaFirmas, l.indice+1)
	}
	contenido, err := t.doc.contenidoDePagina(l.pagina)
	if err != nil {
		return nil, err
	}
	t.lectura, t.num = l, l.pagina.num
	t.duenos, t.prefijos = map[string]duenoDeOperador{}, map[string]bool{}
	t.marcas, t.conAlgo = map[*piezaDePagina][]marcaEscrita{}, map[*piezaDePagina]bool{}
	for _, z := range l.piezas {
		t.apuntarDuenos(z)
	}
	lz := &lienzo{d: t.doc, ocgApagados: t.doc.ocgApagados()}
	m := t.marcar(lz.nivelDePagina(l.pagina, contenido), nil, nil, 0)

	pagina := copiaLlana(nodo)
	flujo := t.e.reservar()
	t.e.cuerpos[flujo-1] = objetoSalida{valor: pdfDict{"Filter": pdfName("FlateDecode")}, flujo: comprimirFlate(m.contenido), esFlujo: true}
	pagina["Contents"] = pdfRef{Num: flujo}
	if len(m.nuevos) > 0 {
		recursos, _ := t.doc.resolver(l.pagina.dict["Resources"]).(pdfDict)
		pagina["Resources"] = t.conXObjects(recursos, m.nuevos)
	}
	if m.clave >= 0 {
		pagina["StructParents"] = int64(m.clave)
	} else {
		delete(pagina, "StructParents")
	}
	pagina["Tabs"] = pdfName("S")

	var hijos pdfArray
	for _, z := range l.piezas {
		if ref, ok := t.elemento(z, pdfRef{Num: t.documento}); ok {
			hijos = append(hijos, ref)
		}
	}
	t.anotaciones(l)
	t.cambiados[t.num] = objetoSalida{valor: pagina}
	return hijos, nil
}

// apuntarDuenos dice de quién es cada operador. Los de un enlace son también del párrafo en
// el que va: son suyos.
func (t *escritorDeEtiquetas) apuntarDuenos(z *piezaDePagina) {
	for _, h := range z.hijos {
		t.apuntarDuenos(h)
	}
	for n, op := range z.ops {
		if _, ya := t.duenos[op]; !ya {
			t.duenos[op] = duenoDeOperador{pieza: z, n: n}
			for i := 0; i < len(op); i++ {
				if op[i] == '.' {
					t.prefijos[op[:i+1]] = true
				}
			}
		}
	}
}

func (t *escritorDeEtiquetas) conXObjects(recursos, nuevos pdfDict) pdfDict {
	out := copiaLlana(recursos)
	cat, _ := t.doc.resolver(recursos["XObject"]).(pdfDict)
	suyo := copiaLlana(cat)
	maps.Copy(suyo, nuevos)
	out["XObject"] = suyo
	return out
}

// --- Marcar el contenido ------------------------------------------------------------

// contenidoMarcado es un nivel con sus marcas. clave es su índice en el /ParentTree, o −1 si
// ninguna es de un elemento.
type contenidoMarcado struct {
	contenido []byte
	nuevos    pdfDict
	clave     int
}

// tramoMarcado son los operadores seguidos que pintan algo de la misma pieza; sin ella, un
// adorno.
type tramoMarcado struct {
	desde, hasta int
	pieza        *piezaDePagina
	n, ultimo    int // el lugar del primero y del último en la pieza
}

// marcar escribe las marcas de un nivel, y las de los formularios que dibuja.
func (t *escritorDeEtiquetas) marcar(n *nivelDeContenido, camino []int, abiertos []*pdfStream, flujo int) contenidoMarcado {
	out := contenidoMarcado{nuevos: pdfDict{}, clave: -1}
	var tramos []tramoMarcado
	cambia := map[int]string{} // los Do de un formulario con marcas dentro
	quitar := make([]bool, len(n.ops))
	var abren []int // los BMC y BDC, para casarlos con su EMC
	mirar := func(k int, r *lecturaDeNivel) {
		switch op := n.ops[k].op; {
		case op == "BMC" || op == "BDC":
			abren = append(abren, k)
			if s, vieja := n.marcaVieja(k); vieja {
				cambia[k], quitar[k] = s, s == ""
			}
		case op == "EMC" && len(abren) > 0:
			m := abren[len(abren)-1]
			abren, quitar[k] = abren[:len(abren)-1], quitar[m]
		case !pinta[op] || slices.ContainsFunc(r.marcas, func(m int) bool { return n.ops[m].nombre(0) == etArtefacto }):
		default:
			suyo := append(slices.Clip(camino), k)
			if op == "Do" {
				if nombre, ok := t.formulario(n, k, r, suyo, abiertos, &out); ok {
					cambia[k] = "/" + string(nombre) + " Do"
					return
				}
			}
			z := tramoMarcado{desde: k, hasta: k}
			if r.trazado >= 0 && acabaTrazado[op] {
				z.desde = n.desdeElTrazado(r.trazado, k)
			}
			if d, ok := t.duenos[textoDeCamino(suyo)]; ok {
				z.pieza, z.n, z.ultimo = d.pieza, d.n, d.n
			}
			tramos = append(tramos, z)
		}
	}
	n.recorrerTodo(mirar, func(int, *lecturaDeNivel) {})
	tramos = n.juntarTramos(n.porGrupos(tramos, quitar, cambia), quitar)
	out.contenido = t.escribirMarcas(n, tramos, cambia, quitar, flujo, &out.clave)
	return out
}

// desdeElTrazado es dónde empieza el trazado que pinta el operador k. La norma no deja meter
// nada en medio, pero hay quien pinta un texto antes de acabar: entonces, detrás.
func (n *nivelDeContenido) desdeElTrazado(empieza, k int) int {
	for i := k - 1; i >= empieza; i-- {
		switch n.ops[i].op {
		case "BT", "ET", "BMC", "BDC", "EMC", "Do", "sh", "BI":
			return i + 1
		}
	}
	return empieza
}

// marcaVieja dice qué se escribe en lugar de una marca de las etiquetas de antes: nada, o lo
// que decía además del número (el texto que va de verdad en su sitio, el idioma).
func (n *nivelDeContenido) marcaVieja(k int) (string, bool) {
	if n.ops[k].op != "BDC" {
		return "", false
	}
	_, props := n.d.propiedadesDeMarca(n.recursos, n.ops[k].operandos)
	if props["MCID"] == nil {
		return "", false
	}
	if n.ops[k].nombre(0) == etArtefacto {
		return strings.TrimSpace(marcaEnLinea(etArtefacto, propiedadesEnLinea(props, "MCID"))), true
	}
	quedan := pdfDict{}
	for _, c := range []pdfName{"ActualText", "Lang", "E"} {
		if v := n.d.resolver(props[c]); v != nil {
			quedan[c] = v
		}
	}
	if len(quedan) == 0 {
		return "", true
	}
	return strings.TrimSpace(marcaEnLinea("Span", quedan)), true
}

// formulario marca lo de dentro del que dibuja el operador k, si algo de él es de una pieza,
// en una copia: un formulario con marcas solo se puede dibujar una vez.
func (t *escritorDeEtiquetas) formulario(n *nivelDeContenido, k int, r *lecturaDeNivel, camino []int, abiertos []*pdfStream, out *contenidoMarcado) (pdfName, bool) {
	if !t.prefijos[textoDeCamino(camino)+"."] || len(abiertos) >= maxFormulariosDentro {
		return "", false
	}
	f := n.nivelDeFormulario(k, r.estado())
	if f == nil || slices.Contains(abiertos, f.st) {
		return "", false
	}
	num := t.e.reservar()
	dentro := t.marcar(f, camino, append(slices.Clip(abiertos), f.st), num)
	dict := pdfDict{}
	for _, c := range clavesOrdenadas(f.st.Dict) {
		switch c {
		case "Length", "Filter", "DecodeParms", "DL", "StructParent", "StructParents":
		default:
			dict[c] = f.st.Dict[c]
		}
	}
	if len(dentro.nuevos) > 0 {
		dict["Resources"] = t.conXObjects(f.recursos, dentro.nuevos)
	}
	if dentro.clave >= 0 {
		dict["StructParents"] = int64(dentro.clave)
	}
	dict["Filter"] = pdfName("FlateDecode")
	t.e.cuerpos[num-1] = objetoSalida{valor: dict, flujo: comprimirFlate(dentro.contenido), esFlujo: true}
	cat, _ := t.doc.resolver(n.recursos["XObject"]).(pdfDict)
	return nombrarEn(cat, out.nuevos, "SytueEt", pdfRef{Num: num}), true
}

// grupoAbierto es un BT, o una marca de las que ya estaban, sin cerrar aún.
type grupoAbierto struct {
	abre, desde int // el operador, y los tramos que había
	texto, bien bool
	// entero: dice el texto de todo lo que abarca (/ActualText), que no se puede partir.
	entero bool
}

// porGrupos saca fuera las marcas de lo que cae entero en un BT … ET o en otra marca, si todo
// es de la misma pieza. Así se juntan con las de al lado; y si la otra dice el texto de verdad
// (/ActualText), hay lectores que solo lo miran en la de más adentro.
func (n *nivelDeContenido) porGrupos(tramos []tramoMarcado, quitar []bool, cambia map[int]string) []tramoMarcado {
	var out []tramoMarcado
	var pila []grupoAbierto
	estropear := func() {
		for i := range pila {
			pila[i].bien = false
		}
	}
	for k, o := range n.ops {
		switch {
		case quitar[k]:
		case o.op == "BT" || o.op == "BMC" || o.op == "BDC":
			_, props := n.d.propiedadesDeMarca(n.recursos, o.operandos)
			pila = append(pila, grupoAbierto{abre: k, desde: len(out), texto: o.op == "BT", bien: true, entero: props["ActualText"] != nil})
			if o.op != "BT" && o.nombre(0) == etArtefacto {
				estropear()
			}
		case o.op == "Do" && cambia[k] != "":
			estropear() // lleva sus marcas dentro
		case (o.op == "ET" || o.op == "EMC") && len(pila) > 0:
			g := pila[len(pila)-1]
			pila = pila[:len(pila)-1]
			if g.texto != (o.op == "ET") {
				estropear()
				continue
			}
			out = g.cerrar(out, k)
		}
		for len(tramos) > 0 && tramos[0].hasta == k {
			out, tramos = append(out, tramos[0]), tramos[1:]
		}
	}
	return out
}

// cerrar junta los tramos que han caído dentro, si se puede, en uno que abarca el grupo.
func (g grupoAbierto) cerrar(out []tramoMarcado, k int) []tramoMarcado {
	suyos := out[g.desde:]
	if !g.bien || len(suyos) == 0 || !g.entero && !deLaMisma(suyos) || suyos[0].desde <= g.abre {
		return out
	}
	junto := suyos[max(0, slices.IndexFunc(suyos, func(z tramoMarcado) bool { return z.pieza != nil }))]
	junto.desde, junto.hasta, junto.ultimo = g.abre, k, max(junto.ultimo, suyos[len(suyos)-1].ultimo)
	return append(out[:g.desde], junto)
}

// deLaMisma dice si son de una pieza y van en su orden.
func deLaMisma(ts []tramoMarcado) bool {
	for i, a := range ts[1:] {
		if !ts[i].sigue(a) {
			return false
		}
	}
	return true
}

func (a tramoMarcado) sigue(b tramoMarcado) bool {
	return a.pieza == b.pieza && (a.pieza == nil || a.ultimo <= b.n)
}

// juntarTramos une los seguidos de la misma pieza si entre ellos no se abre ni se cierra a
// medias un texto u otra marca (§14.6.1).
func (n *nivelDeContenido) juntarTramos(tramos []tramoMarcado, quitar []bool) []tramoMarcado {
	var out []tramoMarcado
	for _, z := range tramos {
		if m := len(out); m > 0 && out[m-1].sigue(z) && n.enteroEntre(out[m-1].hasta+1, z.desde, quitar) {
			out[m-1].hasta, out[m-1].ultimo = z.hasta, z.ultimo
			continue
		}
		out = append(out, z)
	}
	return out
}

func (n *nivelDeContenido) enteroEntre(a, b int, quitar []bool) bool {
	textos, marcas := 0, 0
	for k := a; k < b; k++ {
		if quitar[k] {
			continue
		}
		switch op := n.ops[k].op; op {
		case "BT":
			textos++
		case "ET":
			textos--
		case "BMC", "BDC":
			marcas++
			if n.ops[k].nombre(0) == etArtefacto {
				return false
			}
		case "EMC":
			marcas--
		case "Do":
			return false // un formulario con sus marcas dentro
		}
		if textos < 0 || marcas < 0 {
			return false
		}
	}
	return textos == 0 && marcas == 0
}

// escribirMarcas copia el contenido con las marcas de cada tramo.
func (t *escritorDeEtiquetas) escribirMarcas(n *nivelDeContenido, tramos []tramoMarcado, cambia map[int]string, quitar []bool, flujo int, clave *int) []byte {
	var b bytes.Buffer
	var suyos pdfArray
	desde, i := 0, 0
	for k, o := range n.ops {
		if i < len(tramos) && tramos[i].desde == k {
			b.Write(n.contenido[desde:o.ini])
			desde = o.ini
			z := tramos[i]
			if z.pieza == nil || z.pieza.tipo == etArtefacto {
				b.WriteString("\n" + z.pieza.marcaDeArtefacto() + "\n")
			} else {
				id := len(suyos)
				t.marcas[z.pieza] = append(t.marcas[z.pieza], marcaEscrita{marcaDeContenido{t.num, flujo, id}, z.n})
				suyos = append(suyos, pdfNull{})
				b.WriteString(marcaEnLinea(z.pieza.nombreDeMarca(), pdfDict{"MCID": int64(id)}))
			}
		}
		if s, hay := cambia[k]; hay {
			b.Write(n.contenido[desde:o.ini])
			b.WriteString("\n" + s + "\n")
			desde = o.fin
		} else if quitar[k] {
			b.Write(n.contenido[desde:o.ini])
			b.WriteByte('\n')
			desde = o.fin
		}
		if i < len(tramos) && tramos[i].hasta == k {
			b.Write(n.contenido[desde:o.fin])
			b.WriteString("\nEMC\n")
			desde = o.fin
			i++
		}
	}
	b.Write(n.contenido[desde:])
	if len(suyos) > 0 {
		dueno := t.num
		if flujo != 0 {
			dueno = flujo
		}
		*clave = t.clave(suyos)
		t.claveDe[dueno] = *clave
	}
	return b.Bytes()
}

// marcaDeArtefacto abre lo que no se lee: un adorno, o la cabecera de todas las páginas.
func (z *piezaDePagina) marcaDeArtefacto() string {
	if z == nil || z.texto == "" {
		return "/Artifact BMC"
	}
	lado := "Header"
	if z.alPie {
		lado = "Footer"
	}
	return "/Artifact << /Type /Pagination /Subtype /" + lado + " >> BDC"
}

func (z *piezaDePagina) nombreDeMarca() pdfName {
	if z.tipo == "" {
		return "Span"
	}
	return z.tipo
}

// --- El árbol -----------------------------------------------------------------------

// elemento escribe el de una pieza y los de sus hijos. Falso si no le queda nada que leer.
func (t *escritorDeEtiquetas) elemento(z *piezaDePagina, padre pdfRef) (pdfRef, bool) {
	if z.tipo == etArtefacto || !t.tieneAlgo(z) {
		return pdfRef{}, false
	}
	yo := pdfRef{Num: t.e.reservar()}
	dict := pdfDict{"Type": pdfName("StructElem"), "S": z.tipo, "P": padre, "Pg": pdfRef{Num: t.num}}
	switch hijos := t.contenidoDe(z, yo); len(hijos) {
	case 0:
	case 1:
		dict["K"] = hijos[0]
	default:
		dict["K"] = hijos
	}
	switch z.tipo {
	case etFigura:
		dict["A"] = pdfDict{"O": pdfName("Layout"), "Placement": pdfName("Block"), "BBox": rectPDF(t.lectura.enPagina(z.caja))}
	case etCabecera, etCelda:
		if a := z.atributosDeCelda(); len(a) > 0 {
			a["O"] = pdfName(etTabla)
			dict["A"] = a
		}
	}
	t.e.cuerpos[yo.Num-1] = objetoSalida{valor: dict}
	return yo, true
}

func (z *piezaDePagina) atributosDeCelda() pdfDict {
	a := pdfDict{}
	if z.tipo == etCabecera {
		a["Scope"] = pdfName("Column")
	}
	if z.filas > 1 {
		a["RowSpan"] = int64(z.filas)
	}
	if z.columnas > 1 {
		a["ColSpan"] = int64(z.columnas)
	}
	return a
}

// contenidoDe son los hijos de una pieza: sus marcas, sus anotaciones y sus elementos.
func (t *escritorDeEtiquetas) contenidoDe(z *piezaDePagina, yo pdfRef) pdfArray {
	var out pdfArray
	marcas := t.marcas[z]
	slices.SortStableFunc(marcas, func(a, b marcaEscrita) int { return cmp.Compare(a.n, b.n) })
	hijos := slices.Clone(z.hijos)
	slices.SortStableFunc(hijos, func(a, b *piezaDePagina) int { return cmp.Compare(a.lugar, b.lugar) })
	for _, m := range marcas {
		for len(hijos) > 0 && hijos[0].lugar <= m.n {
			out, hijos = t.conHijo(out, hijos[0], yo), hijos[1:]
		}
		if m.flujo == 0 {
			out = append(out, int64(m.mcid))
		} else {
			out = append(out, pdfDict{"Type": pdfName("MCR"), "Pg": pdfRef{Num: t.num}, "Stm": pdfRef{Num: m.flujo}, "MCID": int64(m.mcid)})
		}
		t.apuntarPadre(m, yo)
	}
	for _, h := range hijos {
		out = t.conHijo(out, h, yo)
	}
	for _, a := range z.annots {
		out = append(out, pdfDict{"Type": pdfName("OBJR"), "Pg": pdfRef{Num: t.num}, "Obj": a})
		t.anotacionDe(a, z, yo)
	}
	return out
}

func (t *escritorDeEtiquetas) conHijo(out pdfArray, h *piezaDePagina, yo pdfRef) pdfArray {
	if ref, ok := t.elemento(h, yo); ok {
		return append(out, ref)
	}
	return out
}

// anotacionDe dice en una anotación de qué elemento es. Un enlace dice además a dónde va, que
// es lo que oye quien no lo ve (ISO 14289-1, 7.18.5).
func (t *escritorDeEtiquetas) anotacionDe(a pdfRef, z *piezaDePagina, yo pdfRef) {
	ad, ok := t.doc.resolver(a).(pdfDict)
	if _, ya := t.cambiados[a.Num]; ya || !ok {
		return
	}
	suya := copiaLlana(ad)
	suya["StructParent"] = int64(t.clave(yo))
	if z.tipo == etEnlace && textoDeObjeto(t.doc, ad["Contents"]) == "" {
		if s := t.queEnlaza(ad, z); s != "" {
			suya["Contents"] = cadenaUTF16(s)
		}
	}
	t.cambiados[a.Num] = objetoSalida{valor: suya}
}

func textoDeObjeto(d *PDFDoc, o pdfObj) string {
	s, _ := d.resolver(o).(pdfString)
	return strings.TrimSpace(decodificarTextoPDF(s))
}

// queEnlaza es lo que dice un enlace: el texto que lleva, o su dirección.
func (t *escritorDeEtiquetas) queEnlaza(ad pdfDict, z *piezaDePagina) string {
	var b strings.Builder
	for _, op := range z.ops {
		b.WriteString(t.lectura.textos[op])
	}
	if s := strings.Join(strings.Fields(b.String()), " "); s != "" {
		return s
	}
	accion, _ := t.doc.resolver(ad["A"]).(pdfDict)
	return textoDeObjeto(t.doc, accion["URI"])
}

func (t *escritorDeEtiquetas) tieneAlgo(z *piezaDePagina) bool {
	if si, ya := t.conAlgo[z]; ya {
		return si
	}
	si := z.vacia || len(t.marcas[z])+len(z.annots) > 0 || slices.ContainsFunc(z.hijos, t.tieneAlgo)
	t.conAlgo[z] = si
	return si
}

// apuntarPadre dice en el /ParentTree de quién es una marca.
func (t *escritorDeEtiquetas) apuntarPadre(m marcaEscrita, yo pdfRef) {
	dueno := t.num
	if m.flujo != 0 {
		dueno = m.flujo
	}
	clave, hay := t.claveDe[dueno]
	if !hay {
		return
	}
	if suyos, ok := t.padres[clave-t.primera].(pdfArray); ok {
		suyos[m.mcid] = yo
	}
}

// --- El catálogo --------------------------------------------------------------------

// hojasDelArbol es cuántas claves lleva cada hoja de un árbol de números o de nombres.
const hojasDelArbol = 256

// arbolDePadres escribe el /ParentTree.
func (t *escritorDeEtiquetas) arbolDePadres() pdfRef {
	var hojas pdfArray
	for desde := 0; desde < len(t.padres); desde += hojasDelArbol {
		hasta := min(desde+hojasDelArbol, len(t.padres))
		nums := make(pdfArray, 0, 2*(hasta-desde))
		for i := desde; i < hasta; i++ {
			v := t.padres[i]
			if suyos, ok := v.(pdfArray); ok {
				v = t.nuevo(suyos)
			}
			nums = append(nums, int64(t.primera+i), v)
		}
		hojas = append(hojas, t.nuevo(pdfDict{"Nums": nums, "Limits": pdfArray{int64(t.primera + desde), int64(t.primera + hasta - 1)}}))
	}
	if len(hojas) == 0 {
		return t.nuevo(pdfDict{"Nums": pdfArray{}})
	}
	return t.nuevo(pdfDict{"Kids": hojas})
}

func (t *escritorDeEtiquetas) nuevo(v pdfObj) pdfRef {
	num := t.e.reservar()
	t.e.cuerpos[num-1] = objetoSalida{valor: v}
	return pdfRef{Num: num}
}

// catalogo escribe el árbol y lo dice en el catálogo.
func (t *escritorDeEtiquetas) catalogo(hijos pdfArray, o OpcionesDeEtiquetado) {
	raizDoc, _ := t.doc.trailer["Root"].(pdfRef)
	catalogo := copiaLlana(t.doc.catalogo())
	t.e.cuerpos[t.documento-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("StructElem"), "S": pdfName(etDocumento), "P": pdfRef{Num: t.raiz}, "K": hijos,
	}}
	t.e.cuerpos[t.raiz-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("StructTreeRoot"), "K": pdfArray{pdfRef{Num: t.documento}},
		"ParentTree": t.arbolDePadres(), "ParentTreeNextKey": int64(t.primera + len(t.padres)),
	}}
	catalogo["StructTreeRoot"] = pdfRef{Num: t.raiz}
	catalogo["MarkInfo"] = pdfDict{"Marked": true}
	if o.Idioma != "" {
		catalogo["Lang"] = cadenaUTF16(o.Idioma)
	}
	if info, _ := t.doc.resolver(t.doc.trailer["Info"]).(pdfDict); textoDeObjeto(t.doc, info["Title"]) != "" {
		vista, _ := t.doc.resolver(catalogo["ViewerPreferences"]).(pdfDict)
		vista = copiaLlana(vista)
		vista["DisplayDocTitle"] = true
		catalogo["ViewerPreferences"] = vista
	}
	t.cambiados[raizDoc.Num] = objetoSalida{valor: catalogo}
}

// anotaciones quita su sitio en el árbol de antes a las que no están en el nuevo.
func (t *escritorDeEtiquetas) anotaciones(l *lecturaDePagina) {
	lista, _ := t.doc.resolver(l.pagina.dict["Annots"]).(pdfArray)
	for _, x := range lista {
		ref, _ := x.(pdfRef)
		ad, ok := t.doc.resolver(x).(pdfDict)
		if _, ya := t.cambiados[ref.Num]; ya || !ok || ref.Num == 0 || ad["StructParent"] == nil {
			continue
		}
		suya := copiaLlana(ad)
		delete(suya, "StructParent")
		t.cambiados[ref.Num] = objetoSalida{valor: suya}
	}
}

// esIdioma dice si es una etiqueta de idioma como las de BCP 47: «es», «pt-BR», «zh-Hant».
func esIdioma(s string) bool {
	partes := strings.Split(s, "-")
	if len(partes[0]) < 2 || len(partes[0]) > 3 || len(s) > 35 {
		return false
	}
	for i, p := range partes {
		if p == "" || len(p) > 8 || strings.ContainsFunc(p, func(r rune) bool {
			letra := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
			return !letra && (i == 0 || r < '0' || r > '9')
		}) {
			return false
		}
	}
	return true
}
