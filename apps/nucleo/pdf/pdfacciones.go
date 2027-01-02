// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las acciones de un documento: lo que hace solo, al abrirse o al imprimirse, y lo que hace al
// pulsar un botón, entrar en un campo o abrir un marcador (§12.6).
//
// El visor no ejecuta ninguna que salga del documento ni un solo guion: aquí se ENSEÑAN, con su
// código y con lo que piden, para que quien recibe un PDF sepa qué haría en otro lector, y se
// pueden quitar (pdfaccionesquitar.go). Los saltos dentro del propio documento solo se cuentan:
// son su índice y sus enlaces, no algo que vigilar.
package pdf

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

const (
	// maxAcciones acota las que se listan: un documento hecho a mala idea trae las que quiera.
	maxAcciones = 5000
	// maxCadenaDeAcciones acota las que lanza una detrás de otra (/Next).
	maxCadenaDeAcciones = 200
	// maxLetrasDeGuion es lo que se enseña de un guion, y maxLetrasDeGuiones, de todos.
	maxLetrasDeGuion   = 20_000
	maxLetrasDeGuiones = 1 << 20
	maxLetrasDeAdonde  = 300
	// maxNodosDeCampos acota los campos que se miran fuera de las páginas.
	maxNodosDeCampos = 100_000
)

// Dónde está una acción.
const (
	accionDelDocumento  = "documento"
	accionDePagina      = "pagina"
	accionDeCampo       = "campo"
	accionDeEnlace      = "enlace"
	accionDeComentario  = "comentario"
	accionDeMarcador    = "marcador"
	accionDeFormularioX = "xfa"
)

// Lo que pide una acción, para avisar y para agruparlas.
const (
	hacePedirFuera = "fuera"     // abre una dirección o manda algo
	haceFicheros   = "ficheros"  // abre, lee o escribe ficheros
	hacePrograma   = "programa"  // pone en marcha un programa o una orden del lector
	haceCambios    = "cambia"    // cambia lo que se ve o lo que hay en el documento
	haceImprimir   = "imprime"   // imprime
	haceAvisos     = "avisa"     // enseña ventanas o pregunta
	haceCodigo     = "escondido" // fabrica código al ejecutarse: lo que hace no se lee
)

// AccionDelDocumento es una acción y dónde está.
type AccionDelDocumento struct {
	// ID la nombra para quitarla; deja de valer si el documento cambia ahí.
	ID string `json:"id"`
	// Tipo es el de la norma (JavaScript, URI, Launch, SubmitForm…), o FormCalc.
	Tipo string `json:"tipo"`
	// Donde es documento, pagina, campo, enlace, comentario, marcador o xfa, y Nombre, cómo se
	// llama ese guion, ese campo o ese marcador.
	Donde  string `json:"donde"`
	Nombre string `json:"nombre,omitempty"`
	// Evento es cuándo ocurre (eventosDe…), y Sola, si ocurre sin que nadie pulse nada.
	Evento string `json:"evento"`
	Sola   bool   `json:"sola,omitempty"`
	// Pagina es la suya, desde 0, o -1, y Rect, su sitio en ella.
	Pagina int         `json:"pagina"`
	Rect   *[4]float64 `json:"rect,omitempty"`
	// Adonde es la dirección, el fichero, la orden o los campos a los que se refiere.
	Adonde string `json:"adonde,omitempty"`
	Codigo string `json:"codigo,omitempty"`
	// Recortado: el código es más largo que lo que se enseña.
	Recortado bool     `json:"recortado,omitempty"`
	Hace      []string `json:"hace,omitempty"`
	// Entendida: es un formato, una comprobación o un total que se aplica al rellenar sin
	// ejecutar su guion; quitarla se nota en el formulario.
	Entendida bool `json:"entendida,omitempty"`
}

// AccionesDelDocumento es la lista entera.
type AccionesDelDocumento struct {
	Acciones []AccionDelDocumento `json:"acciones"`
	// Total son todas, aunque no quepan en la lista, y Saltos, las que solo mueven por el
	// propio documento, que no van en ella.
	Total  int `json:"total"`
	Saltos int `json:"saltos"`
}

// sitioDeAccion es un sitio donde cabe una acción: una clave de un diccionario.
type sitioDeAccion struct {
	id    string
	donde AccionDelDocumento
	// dict[clave] es la acción; si dict es un /AA, dueno es quien lo tiene.
	dict, dueno pdfDict
	clave       pdfName
	valor       pdfObj
}

// eventosDelDocumento, de página, de anotación y de campo son las claves de sus /AA (§12.6.3).
var (
	eventosDelDocumento = map[pdfName]string{
		"WC": "antes-de-cerrar", "WS": "antes-de-guardar", "DS": "despues-de-guardar",
		"WP": "antes-de-imprimir", "DP": "despues-de-imprimir",
	}
	eventosDePagina    = map[pdfName]string{"O": "abrir-pagina", "C": "cerrar-pagina"}
	eventosDeAnotacion = map[pdfName]string{
		"E": "entrar", "X": "salir", "D": "apretar", "U": "soltar", "Fo": "foco", "Bl": "sin-foco",
		"PO": "abrir-pagina", "PC": "cerrar-pagina", "PV": "ver-pagina", "PI": "dejar-de-ver",
	}
	eventosDeCampo = map[pdfName]string{"K": "escribir", "F": "mostrar", "V": "validar", "C": "calcular"}
)

// sinPulsar son los que ocurren sin que nadie toque nada.
var sinPulsar = map[string]bool{
	"abrir": true, "antes-de-cerrar": true, "antes-de-guardar": true, "despues-de-guardar": true,
	"antes-de-imprimir": true, "despues-de-imprimir": true, "abrir-pagina": true, "cerrar-pagina": true,
	"ver-pagina": true, "dejar-de-ver": true,
}

// AccionesPDF lista las acciones del documento, sin ejecutar ninguna.
func (d *PDFDoc) AccionesPDF() AccionesDelDocumento {
	out := AccionesDelDocumento{Acciones: []AccionDelDocumento{}}
	letras := maxLetrasDeGuiones
	d.recorrerAcciones(func(_ sitioDeAccion, a AccionDelDocumento, _ pdfDict) {
		if esSalto(a) {
			out.Saltos++
			return
		}
		out.Total++
		if len(out.Acciones) == maxAcciones {
			return
		}
		codigo := []rune(a.Codigo)
		if n := min(maxLetrasDeGuion, letras); len(codigo) > n {
			a.Codigo, a.Recortado = string(codigo[:n]), true
		}
		letras -= min(len(codigo), maxLetrasDeGuion, letras)
		out.Acciones = append(out.Acciones, a)
	})
	return out
}

// esSalto: solo mueve por el propio documento.
func esSalto(a AccionDelDocumento) bool {
	switch a.Tipo {
	case "GoTo", "GoToDp":
		return true
	case "Named":
		return slices.Contains([]string{"NextPage", "PrevPage", "FirstPage", "LastPage"}, a.Adonde)
	case "Thread":
		return a.Adonde == ""
	}
	return false
}

// recorrerAcciones llama a f con cada acción, y con el sitio y el diccionario de cada una. Los
// guiones de una plantilla XFA no tienen diccionario.
func (d *PDFDoc) recorrerAcciones(f func(s sitioDeAccion, a AccionDelDocumento, accion pdfDict)) {
	r := lectorDeAcciones{d: d, vistos: map[string]bool{}, nombres: map[int]string{}}
	r.sitios(func(s sitioDeAccion) {
		for i, accion := range d.cadenaDeAcciones(s.valor) {
			f(s, d.describirAccion(s, i, accion), accion)
		}
	})
	_, guiones := d.guionesXFA()
	for i, g := range guiones {
		a := g.accion
		a.ID = marcarAccion(fmt.Sprintf("x%d", i), a)
		f(sitioDeAccion{}, a, nil)
	}
}

// cadenaDeAcciones da una acción y las que lanza detrás (/Next), en el orden en que ocurren.
func (d *PDFDoc) cadenaDeAcciones(o pdfObj) []pdfDict {
	var out []pdfDict
	var anadir func(o pdfObj, encima []uintptr)
	anadir = func(o pdfObj, encima []uintptr) {
		if len(out) >= maxCadenaDeAcciones || len(encima) > maxCadenaDeAcciones {
			return
		}
		switch v := d.resolver(o).(type) {
		case pdfDict:
			yo := identidadDe(v)
			if slices.Contains(encima, yo) {
				return // se llama a sí misma
			}
			out = append(out, v)
			anadir(v["Next"], append(slices.Clip(encima), yo))
		case pdfArray:
			for _, e := range v {
				if _, matriz := d.resolver(e).(pdfArray); !matriz {
					anadir(e, encima)
				}
			}
		}
	}
	anadir(o, nil)
	return out
}

func (d *PDFDoc) describirAccion(s sitioDeAccion, i int, accion pdfDict) AccionDelDocumento {
	a := s.donde
	tipo, _ := d.resolver(accion["S"]).(pdfName)
	a.Tipo = recortarMetadato(string(tipo))
	a.Adonde = adondeParaLeer(d.adondeDeAccion(a.Tipo, accion))
	crudo := d.textoDeGuion(accion["JS"])
	a.Codigo = guionParaLeer(crudo)
	a.Hace = loQuePide(a, crudo)
	a.Sola = sinPulsar[a.Evento]
	a.Entendida = a.Tipo == "JavaScript" && a.Donde == accionDeCampo && guionEntendido(a.Evento, crudo)
	id := s.id
	if i > 0 {
		id += "/" + strconv.Itoa(i)
	}
	a.ID = marcarAccion(id, a)
	return a
}

// marcarAccion añade al sitio una huella de lo que hay en él: si el documento ha cambiado entre
// que se listó y se pide quitarla, no se quita otra.
func marcarAccion(id string, a AccionDelDocumento) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(a.Tipo + "\x00" + a.Adonde + "\x00" + a.Codigo))
	return fmt.Sprintf("%s-%08x", id, h.Sum32())
}

func recortarLetras(s string, n int) string {
	if l := []rune(s); len(l) > n {
		return string(l[:n]) + "…"
	}
	return s
}

// adondeParaLeer: con una marca que le da la vuelta, «gpj.exe» se leería «exe.jpg».
func adondeParaLeer(s string) string {
	return recortarLetras(guionParaLeer(recortarMetadato(s)), maxLetrasDeAdonde)
}

// adondeDeAccion dice a qué se refiere: la dirección, el fichero, la orden, los campos.
func (d *PDFDoc) adondeDeAccion(tipo string, a pdfDict) string {
	switch tipo {
	case "URI":
		return d.direccionDe(a["URI"])
	case "Launch":
		return d.loQueLanza(a)
	case "SubmitForm", "ImportData", "GoToR", "Thread":
		return d.ficheroDe(a["F"])
	case "GoToE":
		destino, _ := d.resolver(a["T"]).(pdfDict)
		return enLista(d.ficheroDe(a["F"]), textoDeObjeto(d, destino["N"]))
	case "GoTo3DView", "GoToDp", "Sound":
		return ""
	case "Named":
		n, _ := d.resolver(a["N"]).(pdfName)
		return string(n)
	case "Hide":
		return d.camposNombrados(a["T"])
	case "ResetForm":
		return d.camposNombrados(a["Fields"])
	case "SetOCGState":
		return d.capasQueCambia(a["State"])
	case "Rendition":
		r, _ := d.resolver(a["R"]).(pdfDict)
		return textoDeObjeto(d, r["N"])
	case "Movie":
		return textoDeObjeto(d, a["T"])
	case "RichMediaExecute":
		orden, _ := d.resolver(a["CMD"]).(pdfDict)
		return textoDeObjeto(d, orden["C"])
	case "Trans":
		t, _ := d.resolver(a["Trans"]).(pdfDict)
		s, _ := d.resolver(t["S"]).(pdfName)
		return string(s)
	}
	return ""
}

// direccionDe es una URI tal cual va escrita: ASCII, o UTF-8 sin decirlo, que es como la ponen
// muchos programas.
func (d *PDFDoc) direccionDe(o pdfObj) string {
	if s, _ := d.resolver(o).(pdfString); utf8.Valid(s) {
		return string(s)
	}
	return textoDeObjeto(d, o)
}

// ficheroDe es el nombre o la dirección de una especificación de fichero, que puede ser solo
// su texto.
func (d *PDFDoc) ficheroDe(o pdfObj) string {
	switch v := d.resolver(o).(type) {
	case pdfString:
		return decodificarTextoPDF(v)
	case pdfDict:
		if n := d.nombreDelFilespec(v); n != "" {
			return n
		}
		for _, k := range []pdfName{"DOS", "Mac", "Unix"} {
			if n := textoDeObjeto(d, v[k]); n != "" {
				return n
			}
		}
	}
	return ""
}

// loQueLanza es el programa o el fichero de un /Launch con sus parámetros, que en Windows van
// aparte.
func (d *PDFDoc) loQueLanza(a pdfDict) string {
	partes := []string{d.ficheroDe(a["F"])}
	for _, k := range []pdfName{"Win", "Mac", "Unix"} {
		if v, ok := d.resolver(a[k]).(pdfDict); ok {
			partes = append(partes, strings.TrimSpace(d.ficheroDe(v["F"])+" "+textoDeObjeto(d, v["P"])))
			continue
		}
		partes = append(partes, d.ficheroDe(a[k]))
	}
	return enLista(partes...)
}

// enLista junta los que dicen algo, sin repetir.
func enLista(partes ...string) string {
	var out []string
	for _, p := range partes {
		if p != "" && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}

// camposNombrados son los de /Hide y /ResetForm, por su nombre o por su objeto.
func (d *PDFDoc) camposNombrados(o pdfObj) string {
	lista, ok := d.resolver(o).(pdfArray)
	if !ok {
		lista = pdfArray{o}
	}
	var out []string
	for _, x := range lista[:min(len(lista), maxLetrasDeAdonde)] {
		switch v := d.resolver(x).(type) {
		case pdfString:
			out = append(out, decodificarTextoPDF(v))
		case pdfDict:
			nombre := d.nombreHaciaArriba(v)
			out = append(out, nombre)
		}
	}
	return enLista(out...)
}

// nombreHaciaArriba es el nombre completo de un campo a partir de uno de sus widgets.
func (d *PDFDoc) nombreHaciaArriba(dict pdfDict) string {
	var partes []string
	for i := 0; dict != nil && i < maxProfundidadCampos; i++ {
		if t, ok := d.resolver(dict["T"]).(pdfString); ok {
			partes = append(partes, decodificarTextoPDF(t))
		}
		dict, _ = d.resolver(dict["Parent"]).(pdfDict)
	}
	slices.Reverse(partes)
	return strings.Join(partes, ".")
}

func (d *PDFDoc) capasQueCambia(o pdfObj) string {
	lista, _ := d.resolver(o).(pdfArray)
	var out []string
	for _, x := range lista[:min(len(lista), maxLetrasDeAdonde)] {
		if capa, ok := d.resolver(x).(pdfDict); ok {
			out = append(out, textoDeObjeto(d, capa["Name"]))
		}
	}
	return enLista(out...)
}

// --- Los sitios ---------------------------------------------------------------------

type lectorDeAcciones struct {
	d *PDFDoc
	// vistos son los sitios ya dados: un /AA o un widget pueden estar en dos partes.
	vistos  map[string]bool
	nombres map[int]string
	// widgets dice dónde está cada anotación, por su objeto.
	widgets map[int]sitioDeWidget
	f       func(sitioDeAccion)
}

type sitioDeWidget struct {
	pagina int
	rect   *[4]float64
}

func (r *lectorDeAcciones) sitios(f func(sitioDeAccion)) {
	r.f, r.widgets = f, map[int]sitioDeWidget{}
	r.delCatalogo()
	for i, p := range r.d.paginas {
		r.deEventos(fmt.Sprintf("p%d.aa", i), AccionDelDocumento{Donde: accionDePagina, Pagina: i}, p.dict, eventosDePagina)
		anots, _ := r.d.resolver(p.dict["Annots"]).(pdfArray)
		for k, a := range anots {
			if ad, ok := r.d.resolver(a).(pdfDict); ok {
				r.deAnotacion(fmt.Sprintf("p%d.a%d", i, k), ad, i, numDeRef(a))
			}
		}
	}
	r.deLosCampos()
	r.deLosMarcadores()
}

// dar entrega un sitio si hay algo en él y no se ha dado ya.
func (r *lectorDeAcciones) dar(s sitioDeAccion) {
	s.valor = s.dict[s.clave]
	if s.valor == nil {
		return
	}
	llave := strconv.FormatUint(uint64(identidadDe(s.dict)), 16) + string(s.clave)
	if r.vistos[llave] {
		return
	}
	r.vistos[llave] = true
	r.f(s)
}

// deEventos da los de un /AA. Una clave que no está en la tabla se da igual, sin decir cuándo.
func (r *lectorDeAcciones) deEventos(id string, donde AccionDelDocumento, dueno pdfDict, tablas ...map[pdfName]string) {
	aa, _ := r.d.resolver(dueno["AA"]).(pdfDict)
	for _, k := range clavesOrdenadas(aa) {
		donde.Evento = "otro"
		for _, t := range tablas {
			if e, hay := t[k]; hay {
				donde.Evento = e
			}
		}
		r.dar(sitioDeAccion{id: id + "." + string(k), donde: donde, dict: aa, dueno: dueno, clave: k})
	}
}

func (r *lectorDeAcciones) delCatalogo() {
	d := r.d
	raiz := d.catalogo()
	donde := AccionDelDocumento{Donde: accionDelDocumento, Pagina: -1, Evento: "abrir"}
	if _, accion := d.resolver(raiz["OpenAction"]).(pdfDict); accion {
		r.dar(sitioDeAccion{id: "abrir", donde: donde, dict: raiz, clave: "OpenAction"})
	}
	r.deEventos("aa", donde, raiz, eventosDelDocumento)
	nombres, _ := d.resolver(raiz["Names"]).(pdfDict)
	n := 0
	d.recorrerArbol(nombres["JavaScript"], "Names", func(clave, valor pdfObj) {
		donde.Nombre = recortarMetadato(textoDelTitulo(clave))
		r.f(sitioDeAccion{id: "js" + strconv.Itoa(n), donde: donde, clave: "JavaScript", dict: nombres, valor: valor})
		n++
	})
}

func (r *lectorDeAcciones) deAnotacion(id string, ad pdfDict, pagina, num int) {
	donde := AccionDelDocumento{Donde: accionDeComentario, Pagina: pagina, Evento: "pulsar"}
	if rect, ok := r.d.rectDeAnotacion(ad); ok {
		donde.Rect = &rect
	}
	if num > 0 {
		r.widgets[num] = sitioDeWidget{pagina: pagina, rect: donde.Rect}
	}
	eventos := []map[pdfName]string{eventosDeAnotacion}
	switch sub, _ := r.d.resolver(ad["Subtype"]).(pdfName); sub {
	case "Link":
		donde.Donde = accionDeEnlace
	case "Widget":
		donde.Donde = accionDeCampo
		donde.Nombre = r.d.nombreHaciaArriba(ad)
		eventos = append(eventos, eventosDeCampo)
	case "3D":
		r.del3D(id, donde, ad)
	case "Movie":
		// Su /A no es una acción: dice cómo se ve el vídeo.
		r.deEventos(id+".aa", donde, ad, eventos...)
		return
	}
	for _, k := range []pdfName{"A", "PA"} {
		r.dar(sitioDeAccion{id: id + "." + string(k), donde: donde, dict: ad, clave: k})
	}
	r.deEventos(id+".aa", donde, ad, eventos...)
}

// del3D da el guion que una escena 3D ejecuta al ponerse en marcha (§13.6.3): no es una acción,
// es un flujo con el código.
func (r *lectorDeAcciones) del3D(id string, donde AccionDelDocumento, ad pdfDict) {
	escena, ok := r.d.resolver(ad["3DD"]).(*pdfStream)
	if !ok {
		ref, _ := r.d.resolver(ad["3DD"]).(pdfDict)
		escena, ok = r.d.resolver(ref["3DD"]).(*pdfStream)
	}
	if !ok || escena.Dict["OnInstantiate"] == nil {
		return
	}
	donde.Evento = "activar"
	llave := strconv.FormatUint(uint64(identidadDe(escena.Dict)), 16)
	if r.vistos[llave] {
		return
	}
	r.vistos[llave] = true
	r.f(sitioDeAccion{
		id: id + ".3d", donde: donde, dict: escena.Dict, clave: "OnInstantiate",
		valor: pdfDict{"S": pdfName("JavaScript"), "JS": escena.Dict["OnInstantiate"]},
	})
}

// deLosCampos da los que no están en una página: los de un campo con varios widgets, o con
// ninguno.
func (r *lectorDeAcciones) deLosCampos() {
	n, vistos := 0, map[int]bool{}
	var bajar func(o pdfObj, prefijo string, prof int)
	bajar = func(o pdfObj, prefijo string, prof int) {
		num := numDeRef(o)
		campo, ok := r.d.resolver(o).(pdfDict)
		if !ok || prof > maxProfundidadCampos || n >= maxNodosDeCampos || (num > 0 && vistos[num]) {
			return
		}
		vistos[num] = true
		id := fmt.Sprintf("c%d", n)
		n++
		nombre := r.d.nombreCompleto(prefijo, campo)
		donde := AccionDelDocumento{Donde: accionDeCampo, Nombre: nombre, Evento: "pulsar", Pagina: -1}
		if s, hay := r.primerWidget(o, 0); hay {
			donde.Pagina, donde.Rect = s.pagina, s.rect
		}
		r.dar(sitioDeAccion{id: id + ".A", donde: donde, dict: campo, clave: "A"})
		r.deEventos(id+".aa", donde, campo, eventosDeAnotacion, eventosDeCampo)
		hijos, _ := r.d.resolver(campo["Kids"]).(pdfArray)
		for _, h := range hijos {
			bajar(h, nombre, prof+1)
		}
	}
	for _, c := range r.d.raicesDeCampos() {
		bajar(c, "", 0)
	}
}

// primerWidget es el sitio del primero que se ve de un campo.
func (r *lectorDeAcciones) primerWidget(o pdfObj, prof int) (sitioDeWidget, bool) {
	if s, hay := r.widgets[numDeRef(o)]; hay {
		return s, true
	}
	campo, _ := r.d.resolver(o).(pdfDict)
	hijos, _ := r.d.resolver(campo["Kids"]).(pdfArray)
	if prof > maxProfundidadCampos || len(hijos) == 0 {
		return sitioDeWidget{}, false
	}
	return r.primerWidget(hijos[0], prof+1)
}

func (r *lectorDeAcciones) deLosMarcadores() {
	indice, _ := r.d.resolver(r.d.catalogo()["Outlines"]).(pdfDict)
	vistos, n := map[int]bool{}, 0
	var bajar func(ref pdfObj, prof int)
	bajar = func(ref pdfObj, prof int) {
		for ref != nil && prof <= 32 && n < maxNodosDeIndice {
			num := numDeRef(ref)
			m, ok := r.d.resolver(ref).(pdfDict)
			if !ok || (num > 0 && vistos[num]) {
				return
			}
			vistos[num] = true
			donde := AccionDelDocumento{Donde: accionDeMarcador, Nombre: recortarMetadato(textoDelTitulo(r.d.resolver(m["Title"]))), Evento: "pulsar", Pagina: -1}
			r.dar(sitioDeAccion{id: fmt.Sprintf("m%d.A", n), donde: donde, dict: m, clave: "A"})
			n++
			bajar(m["First"], prof+1)
			ref = m["Next"]
		}
	}
	bajar(indice["First"], 0)
}

// --- Lo que hace --------------------------------------------------------------------

// llamadasDeGuion son las del modelo de objetos de Acrobat que piden algo fuera de calcular. Se
// busca el nombre, no se interpreta el guion: avisar de más es mejor que callar.
var llamadasDeGuion = []struct {
	hace string
	re   *expresion.Regexp
}{
	{hacePedirFuera, expresion.Perezosa(`\b(launchURL|getURL|submitForm|mailDoc|mailForm|mailMsg|mailGetAddrs|XMLHttpRequest)\b|\b(Net|SOAP|ADBC|Collab|RSS)\s*\.\s*[A-Za-z]`)},
	{haceFicheros, expresion.Perezosa(`\b(exportDataObject|importDataObject|openDataObject|getDataObjectContents|saveAs|extractPages|importAnX?FDF|importTextData|importXFAData|exportAs\w+|exportXFAData|readFileIntoStream|importIcon|buttonImportIcon|openDoc|newDoc|browseForDoc|insertPages|replacePages)\b`)},
	{hacePrograma, expresion.Perezosa(`\b(execMenuItem|trustedFunction|trustPropagatorFunction|beginPriv|addMenuItem|addToolButton)\b`)},
	{haceCambios, expresion.Perezosa(`\b(addAnnot|addField|removeField|addWatermark\w*|deletePages|insertPages|replacePages|movePage|newPage|setPage(?:Boxes|Rotations|Labels|Action)|flattenPages|addLink|removeLinks|addWeblinks|removeWeblinks|addScript|removeScript|setAction|resetForm|removeDataObject|setOCGOrder|destroy|setFocus|embedDocAsDataObject)\b|\.\s*(display|hidden|readonly|state|rect|fillColor|textColor|strokeColor)\s*=[^=]`)},
	{haceImprimir, expresion.Perezosa(`\b(print|getPrintParams)\s*\(`)},
	{haceAvisos, expresion.Perezosa(`\bapp\s*\.\s*(alert|response|popUpMenu|popUpMenuEx|execDialog|beep)\b`)},
	{haceCodigo, expresion.Perezosa(`\b(eval|unescape|fromCharCode|Function|setTimeOut|setInterval|atob)\s*\(|\\x[0-9a-fA-F]{2}\\x|\\u00[0-7][0-9a-fA-F]\\u`)},
}

// reValorDeOtro es una asignación al valor de algo; la de `event` es la del propio campo.
var reValorDeOtro = expresion.Perezosa(`(\w*)\s*\.\s*value\s*[-+*/]?=[^=]`)

func loQuePide(a AccionDelDocumento, codigo string) []string {
	var out []string
	switch a.Tipo {
	case "URI", "SubmitForm":
		out = append(out, hacePedirFuera)
	case "Launch":
		out = append(out, hacePrograma)
	case "ImportData", "GoToR", "GoToE", "Thread":
		if a.Adonde != "" {
			out = append(out, haceFicheros)
		}
	case "Hide", "SetOCGState", "ResetForm":
		out = append(out, haceCambios)
	case "Named":
		switch {
		case strings.HasPrefix(a.Adonde, "Print"):
			out = append(out, haceImprimir)
		case !esSalto(a):
			out = append(out, hacePrograma)
		}
	}
	if codigo == "" {
		return out
	}
	for _, l := range llamadasDeGuion {
		if !slices.Contains(out, l.hace) && l.re.MatchString(codigo) {
			out = append(out, l.hace)
		}
	}
	deOtro := func(m []string) bool { return m[1] != "event" }
	if !slices.Contains(out, haceCambios) && slices.ContainsFunc(reValorDeOtro.FindAllStringSubmatch(codigo, maxOperandosCalculo), deOtro) {
		out = append(out, haceCambios)
	}
	return out
}

// guionEntendido: es de los que se aplican al rellenar sin ejecutarlos (pdfformreglas.go).
func guionEntendido(evento, codigo string) bool {
	entero := func(uso usoDeGuion) bool {
		_, err := analizarGuion(codigo, uso)
		return err == nil && strings.Contains(codigo, "event")
	}
	switch evento {
	case "pulsar", "soltar", "apretar":
		return esGuionDeImagen(codigo)
	case "calcular":
		return esCalculoConocido(codigo)
	case "mostrar":
		clase, _, _ := descripcionDeFormato(codigo)
		return clase != "" || entero(usoFormato)
	case "escribir":
		_, ok := pulsacionDeAcrobat(codigo)
		return ok || entero(usoValidacion)
	case "validar":
		_, _, ok := rangoDeAcrobat(codigo)
		return ok || entero(usoValidacion)
	}
	return false
}

// guionParaLeer deja el código como se va a enseñar. Los controles fuera, y las marcas que
// cambian el sentido de la escritura o no ocupan sitio, a la vista: sirven para que se lea un
// código distinto del que hay.
func guionParaLeer(s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
		case r == 0xfeff, r >= 0x200b && r <= 0x200f, r >= 0x2028 && r <= 0x202e, r >= 0x2060 && r <= 0x2069:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimRight(b.String(), "\n\t ")
}
