// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/base64"
	"fmt"
	"slices"
	"unicode/utf8"
)

// Los destinos con nombre (ISO 32000-2 §12.3.2.4): sitios del documento a los que van por su
// nombre los enlaces, los marcadores y la dirección del fichero. Están en el /Dests llano de
// PDF 1.1 y en el árbol /Names /Dests.

// IDDeDestino es su nombre como está escrito, que puede no ser texto: en JSON va en base64.
type IDDeDestino string

func (i IDDeDestino) MarshalText() ([]byte, error) {
	return base64.StdEncoding.AppendEncode(nil, []byte(i)), nil
}

func (i *IDDeDestino) UnmarshalText(texto []byte) error {
	id, err := base64.StdEncoding.AppendDecode(nil, texto)
	*i = IDDeDestino(id)
	return err
}

// DestinoConNombre es uno de ellos.
type DestinoConNombre struct {
	ID     IDDeDestino `json:"id"`
	Nombre string      `json:"nombre"`
	// Pagina se cuenta desde 0; -1 si no lleva a ninguna.
	Pagina int `json:"pagina"`
	// Altura y Zoom, como en Marcador y en VistaInicial.
	Altura *float64 `json:"altura,omitempty"`
	Zoom   string   `json:"zoom,omitempty"`
	// Enlaces y Marcadores son cuántos lo usan; Enlaces cuenta también los botones.
	Enlaces    int `json:"enlaces,omitempty"`
	Marcadores int `json:"marcadores,omitempty"`
	// Apertura: el documento se abre en él.
	Apertura bool `json:"apertura,omitempty"`
}

// maxDestinos son los que se enseñan. Un libro hecho con LaTeX pasa de los cinco mil.
const maxDestinos = 10000

// DestinosDelDocumento son los primeros por orden de nombre, y cuántos hay.
type DestinosDelDocumento struct {
	Destinos []DestinoConNombre `json:"destinos"`
	Total    int                `json:"total"`
}

// CambioDeDestino pone uno nuevo, o cambia el que se dice.
type CambioDeDestino struct {
	// ID es el que cambia; vacío pone uno nuevo.
	ID IDDeDestino `json:"id,omitempty"`
	// Nombre es el que tendrá; vacío deja el suyo.
	Nombre string `json:"nombre,omitempty"`
	// Sitio es adónde llevará; nil lo deja donde está.
	Sitio *SitioDeDestino `json:"sitio,omitempty"`
	// Quitar lo quita. Quien lo use se queda sin ir a ningún sitio.
	Quitar bool `json:"quitar,omitempty"`
}

// SitioDeDestino es una página (desde 0) y a qué altura, como en Marcador.
type SitioDeDestino struct {
	Pagina int      `json:"pagina"`
	Altura *float64 `json:"altura,omitempty"`
}

var (
	// ErrNombreDeDestino: el documento ya tiene uno que se llama así.
	ErrNombreDeDestino = &OperationFailure{Status: 422, Code: "pdf_destination_name_taken", Message: "The document already has a destination with that name."}
	// ErrSinDestino: el que se quería cambiar o usar ya no está.
	ErrSinDestino = &OperationFailure{Status: 404, Code: "pdf_destination_missing", Message: "The document has no such destination."}
)

// DestinosConNombre los lista.
func (d *PDFDoc) DestinosConNombre() DestinosDelDocumento {
	tablas := d.tablasDeDestinos()
	enlaces, marcadores, apertura := d.usosDeDestinos()
	porObjeto := d.paginaPorObjeto()
	ids := tablas.ids()
	out := DestinosDelDocumento{Destinos: []DestinoConNombre{}, Total: len(ids)}
	for _, id := range ids[:min(len(ids), maxDestinos)] {
		dest := tablas.destino(d, id)
		n := DestinoConNombre{
			ID: IDDeDestino(id), Nombre: textoDeDestino(id), Zoom: d.zoomDeDestino(d.destinoResuelto(dest, 0)),
			Enlaces: enlaces[id], Marcadores: marcadores[id], Apertura: id == apertura,
		}
		n.Pagina, n.Altura = d.sitioDeDestino(dest, porObjeto)
		out.Destinos = append(out.Destinos, n)
	}
	return out
}

// textoDeDestino: la norma lo deja en bytes, y hay quien los escribe en UTF-8.
func textoDeDestino(id string) string {
	if !utf8.ValidString(id) {
		id = decodificarTextoPDF(pdfString(id))
	}
	return recortarMetadato(id)
}

// tablasDeDestinos son las dos, con los nombres como están escritos.
type tablasDeDestinos struct {
	llana pdfDict
	arbol map[string]pdfObj
	// cortado: el árbol no se ha podido leer entero, y reescribirlo perdería nombres.
	cortado bool
}

func (d *PDFDoc) tablasDeDestinos() tablasDeDestinos {
	t := tablasDeDestinos{arbol: map[string]pdfObj{}}
	t.llana, _ = d.resolver(d.catalogo()["Dests"]).(pdfDict)
	nombres, _ := d.resolver(d.catalogo()["Names"]).(pdfDict)
	l := lecturaDeDestinos{doc: d, t: &t, vistos: map[int]bool{}, sueltos: map[string]pdfObj{}, quedan: maxHojasDeArbol}
	l.bajar(nombres["Dests"], 0, "", "")
	for id, v := range l.sueltos {
		if _, hay := t.arbol[id]; !hay {
			t.arbol[id] = v
		}
	}
	return t
}

// lecturaDeDestinos recorre el árbol entero. De un nombre repetido se queda con el que
// encuentra buscarEnArbolDeNombres al seguir un enlace: el primero que no cae fuera de los
// /Limits de su rama ni demasiado hondo. Los demás van a sueltos.
type lecturaDeDestinos struct {
	doc     *PDFDoc
	t       *tablasDeDestinos
	sueltos map[string]pdfObj
	vistos  map[int]bool
	quedan  int
}

func (l *lecturaDeDestinos) bajar(v pdfObj, prof int, desde, hasta string) {
	if r, ok := v.(pdfRef); ok {
		if l.vistos[r.Num] {
			return
		}
		l.vistos[r.Num] = true
	}
	nodo, ok := l.doc.resolver(v).(pdfDict)
	if !ok {
		return
	}
	if prof > 4*maxProfundidadIndice {
		l.t.cortado = true
		return
	}
	if lim, _ := l.doc.resolver(nodo["Limits"]).(pdfArray); len(lim) >= 2 {
		desde = max(desde, comoCadena(l.doc.resolver(lim[0])))
		if alto := comoCadena(l.doc.resolver(lim[1])); alto != "" && (hasta == "" || alto < hasta) {
			hasta = alto
		}
	}
	pares, _ := l.doc.resolver(nodo["Names"]).(pdfArray)
	for i := 0; i+1 < len(pares); i += 2 {
		l.quedan--
		if l.quedan < 0 {
			l.t.cortado = true
			return
		}
		id := comoCadena(l.doc.resolver(pares[i]))
		donde := l.t.arbol
		if id < desde || hasta != "" && id > hasta || prof > maxProfundidadIndice {
			donde = l.sueltos
		}
		if _, hay := donde[id]; !hay {
			donde[id] = pares[i+1]
		}
	}
	hijos, _ := l.doc.resolver(nodo["Kids"]).(pdfArray)
	for _, h := range hijos {
		l.bajar(h, prof+1, desde, hasta)
	}
}

// ids son los nombres que se pueden leer, en orden.
func (t tablasDeDestinos) ids() []string {
	var out []string
	for id := range t.arbol {
		if textoDeDestino(id) != "" {
			out = append(out, id)
		}
	}
	for id := range t.llana {
		if _, esta := t.arbol[string(id)]; !esta && textoDeDestino(string(id)) != "" {
			out = append(out, string(id))
		}
	}
	slices.Sort(out)
	return out
}

func (t tablasDeDestinos) tiene(id string) bool {
	_, llano := t.llana[pdfName(id)]
	_, arbol := t.arbol[id]
	return llano || arbol
}

// destino es adónde va, con la misma preferencia que destinoConNombre.
func (t tablasDeDestinos) destino(d *PDFDoc, id string) pdfObj {
	v, ok := t.llana[pdfName(id)]
	if !ok {
		v = t.arbol[id]
	}
	return d.desenvolverDestino(v)
}

// escrito es el nombre como lo dice quien lo usa: el de la tabla llana es un /Nombre, y el del
// árbol, una cadena.
func (t tablasDeDestinos) escrito(id string) pdfObj {
	if _, llano := t.llana[pdfName(id)]; llano {
		return pdfName(id)
	}
	return pdfString(id)
}

// --- Quién los usa ------------------------------------------------------------------

// usosDeDestinos cuenta los enlaces y los marcadores que van a cada uno.
func (d *PDFDoc) usosDeDestinos() (enlaces, marcadores map[string]int, apertura string) {
	enlaces, marcadores = map[string]int{}, map[string]int{}
	contar := func(usos map[string]int, nodo pdfDict) {
		if id := d.nombreDelDestino(d.destinoDelNodo(nodo)); id != "" {
			usos[string(id)]++
		}
	}
	vistas := map[int]bool{}
	for _, p := range d.paginas {
		if p.num != 0 && vistas[p.num] {
			continue
		}
		vistas[p.num] = true
		for _, a := range arrayResuelto(d, p.dict["Annots"]) {
			nodo, _ := d.resolver(a).(pdfDict)
			contar(enlaces, nodo)
		}
	}
	d.nodosDelIndice(func(_ pdfRef, nodo pdfDict) { contar(marcadores, nodo) })
	dest, _ := d.destinoAlAbrir(d.catalogo()["OpenAction"])
	return enlaces, marcadores, string(d.nombreDelDestino(dest))
}

// nombreDelDestino es el ID del destino con nombre que hay escrito ahí, o vacío.
func (d *PDFDoc) nombreDelDestino(v pdfObj) IDDeDestino {
	return IDDeDestino(comoCadena(d.resolver(v)))
}

// nodosDelIndice recorre todos los marcadores, también los que no se enseñan.
func (d *PDFDoc) nodosDelIndice(f func(pdfRef, pdfDict)) {
	arbol, _ := d.resolver(d.catalogo()["Outlines"]).(pdfDict)
	vistos := map[int]bool{}
	for pila := []pdfObj{arbol["First"]}; len(pila) > 0; {
		r, ok := pila[len(pila)-1].(pdfRef)
		pila = pila[:len(pila)-1]
		if !ok || vistos[r.Num] {
			continue
		}
		vistos[r.Num] = true
		if nodo, ok := d.resolver(r).(pdfDict); ok {
			f(r, nodo)
			pila = append(pila, nodo["Next"], nodo["First"])
		}
	}
}

// relevoDeDestino pone un nombre en lugar de otro donde se usa: en los enlaces, los marcadores
// y las acciones que van a un sitio de este documento.
type relevoDeDestino struct {
	doc       *PDFDoc
	viejo     string
	nuevo     pdfObj
	cambiados map[int]objetoSalida
	vistos    map[int]bool
}

func (r *relevoDeDestino) enElDocumento() {
	for _, p := range r.doc.paginas {
		r.en(pdfRef{Num: p.num}, false, 0)
	}
	r.doc.nodosDelIndice(func(ref pdfRef, _ pdfDict) { r.en(ref, false, 0) })
}

func (r *relevoDeDestino) loDice(v pdfObj) bool { return comoCadena(r.doc.resolver(v)) == r.viejo }

// en devuelve v con el nombre cambiado, y si ha cambiado. Lo que está en su propio objeto se
// cambia allí. eventos: es un /AA, que lleva una acción en cada clave.
func (r *relevoDeDestino) en(v pdfObj, eventos bool, prof int) (pdfObj, bool) {
	if prof > 64 {
		return v, false
	}
	switch x := v.(type) {
	case pdfRef:
		if x.Num == 0 || r.vistos[x.Num] {
			return v, false
		}
		r.vistos[x.Num] = true
		if otro, si := r.en(r.doc.resolver(x), eventos, prof+1); si {
			r.cambiados[x.Num] = objetoSalida{valor: otro}
		}
	case pdfArray:
		copia, cambia := slices.Clone(x), false
		for i, y := range x {
			if otro, si := r.en(y, false, prof+1); si {
				copia[i], cambia = otro, true
			}
		}
		return copia, cambia
	case pdfDict:
		return r.enDiccionario(x, eventos, prof)
	}
	return v, false
}

func (r *relevoDeDestino) enDiccionario(x pdfDict, eventos bool, prof int) (pdfDict, bool) {
	copia, cambia := copiaLlana(x), false
	accion, _ := r.doc.resolver(x["S"]).(pdfName)
	claves := []pdfName{"A", "AA", "Annots", "OpenAction"}
	switch {
	case eventos:
		claves = clavesOrdenadas(x)
	case accion != "":
		claves = []pdfName{"Next"}
	}
	for _, k := range claves {
		if otro, si := r.en(x[k], k == "AA" && !eventos, prof+1); si {
			copia[k], cambia = otro, true
		}
	}
	// La /D de otra acción es de otro documento.
	for _, k := range []pdfName{"Dest", "OpenAction", "D"} {
		if v := x[k]; v != nil && !eventos && (k != "D" || accion == "GoTo") && r.loDice(v) {
			copia[k], cambia = r.nuevo, true
		}
	}
	return copia, cambia
}

// --- Cambiarlos -----------------------------------------------------------------------

// CambiarDestinoPDF pone, renombra, mueve o quita uno, anexado. Al renombrarlo, quien lo usaba
// va al nombre nuevo.
func CambiarDestinoPDF(doc *PDFDoc, c CambioDeDestino) ([]byte, error) {
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return d.anexarDestino(c) })
}

// catalogoAnexable es una copia del catálogo, para cambiarla y anexarla con su número.
func (d *PDFDoc) catalogoAnexable() (pdfDict, int, error) {
	if d.conservaFirmas() {
		if err := admiteAnexo(d, anexoOtro); err != nil {
			return nil, 0, err
		}
	}
	raiz, ok := d.trailer["Root"].(pdfRef)
	if !ok || d.catalogo() == nil {
		return nil, 0, fmt.Errorf("%w: el /Root no es una referencia", ErrInvalidaFirmas)
	}
	return copiaLlana(d.catalogo()), raiz.Num, nil
}

func (d *PDFDoc) anexarDestino(c CambioDeDestino) ([]byte, error) {
	catalogo, raiz, err := d.catalogoAnexable()
	if err != nil {
		return nil, err
	}
	t := d.tablasDeDestinos()
	if t.cortado {
		return nil, inputError(fmt.Sprintf("This document has more than %d destinations; they cannot be changed here.", maxHojasDeArbol))
	}
	id := string(c.ID)
	if id != "" && !t.tiene(id) {
		return nil, ErrSinDestino
	}
	nuevo, err := t.nombreNuevo(c)
	if err != nil {
		return nil, err
	}
	var sitio pdfObj
	if c.Sitio != nil {
		if sitio, err = d.destinoEn(*c.Sitio); err != nil {
			return nil, err
		}
	} else if id == "" {
		return nil, inputError("A new destination needs a page.")
	}
	e, err := nuevoAnexo(d)
	if err != nil {
		return nil, err
	}
	cambiados := map[int]objetoSalida{}
	if id != "" && nuevo != id && !c.Quitar {
		r := relevoDeDestino{doc: d, viejo: id, nuevo: t.escrito(id), cambiados: cambiados, vistos: map[int]bool{}}
		if _, llano := r.nuevo.(pdfName); llano {
			r.nuevo = pdfName(nuevo)
		} else {
			r.nuevo = pdfString(nuevo)
		}
		r.enElDocumento()
		catalogo, _ = r.enDiccionario(catalogo, false, 0)
	}
	t.cambiar(id, nuevo, sitio, c.Quitar)
	d.escribirDestinos(e, t, catalogo, cambiados)
	cambiados[raiz] = objetoSalida{valor: catalogo}
	return anexar(d, e, cambiados)
}

// nombreNuevo es como se escribirá: en la tabla llana, en UTF-8, que es lo que pide un
// /Nombre, y en el árbol como las demás cadenas.
func (t tablasDeDestinos) nombreNuevo(c CambioDeDestino) (string, error) {
	id := string(c.ID)
	nombre := recortarMetadato(c.Nombre)
	if id != "" && nombre == "" {
		return id, nil
	}
	if nombre == "" {
		return "", inputError("A destination needs a name.")
	}
	for _, otro := range t.ids() {
		if otro != id && textoDeDestino(otro) == nombre {
			return "", ErrNombreDeDestino
		}
	}
	if _, llano := t.llana[pdfName(id)]; llano && id != "" {
		return nombre, nil
	}
	return string(cadenaDeNombre(nombre)), nil
}

func (d *PDFDoc) destinoEn(s SitioDeDestino) (pdfObj, error) {
	if s.Pagina < 0 || s.Pagina >= len(d.paginas) || d.paginas[s.Pagina].num == 0 {
		return nil, inputError(fmt.Sprintf("Page %d does not exist.", s.Pagina+1))
	}
	return destinoA(d.paginas[s.Pagina], s.Altura), nil
}

// cambiar lo hace en las tablas que lo tienen; uno nuevo va al árbol. Un sitio nil deja el suyo.
func (t *tablasDeDestinos) cambiar(id, nuevo string, sitio pdfObj, quitar bool) {
	valor := func(v pdfObj) pdfObj {
		if sitio != nil {
			return sitio
		}
		return v
	}
	if v, llano := t.llana[pdfName(id)]; llano && id != "" {
		t.llana = copiaLlana(t.llana)
		delete(t.llana, pdfName(id))
		if !quitar {
			t.llana[pdfName(nuevo)] = valor(v)
		}
	}
	if v, hay := t.arbol[id]; hay || id == "" {
		if id != "" {
			delete(t.arbol, id)
		}
		if !quitar {
			t.arbol[nuevo] = valor(v)
		}
	}
}

// escribirDestinos deja las dos tablas en el catálogo sin tocar los demás nombres del
// documento (adjuntos, guiones).
func (d *PDFDoc) escribirDestinos(e *PDFEnsamblador, t tablasDeDestinos, catalogo pdfDict, cambiados map[int]objetoSalida) {
	d.ponerEnSuObjeto(catalogo, "Dests", t.llana, cambiados)
	nombres, _ := d.resolver(catalogo["Names"]).(pdfDict)
	nombres = copiaLlana(nombres)
	delete(nombres, "Dests")
	if len(t.arbol) > 0 {
		hojas := make([]hojaDeNombres, 0, len(t.arbol))
		for id, v := range t.arbol {
			hojas = append(hojas, hojaDeNombres{cruda: pdfString(id), valor: v})
		}
		nombres["Dests"] = arbolPlano(e, hojas)
	}
	d.ponerEnSuObjeto(catalogo, "Names", nombres, cambiados)
}

// ponerEnSuObjeto cambia un diccionario que cuelga de otro: en el objeto que ya tenía, o
// dentro si no tenía ninguno. Vacío, lo quita.
func (d *PDFDoc) ponerEnSuObjeto(padre pdfDict, clave pdfName, v pdfDict, cambiados map[int]objetoSalida) {
	ref, ok := padre[clave].(pdfRef)
	switch {
	case len(v) == 0:
		delete(padre, clave)
	case ok && d.generacion(ref.Num) == 0:
		cambiados[ref.Num] = objetoSalida{valor: v}
	default:
		padre[clave] = v
	}
}
