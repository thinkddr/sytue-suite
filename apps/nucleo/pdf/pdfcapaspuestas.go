// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las capas que el documento ya lleva: verlas, quitarlas y cambiarlas.
//
// Se reconocen por la marca de su XObject (pdfcapasmarca.go), sea nuestra o del programa
// que las puso, y las nuestras de antes de que hubiera marca, por el nombre de su letra. Lo
// que NO se reconoce es un encabezado que ya venía escrito en el documento —el de Word—:
// ese es contenido suyo, y para quitarlo está editar o censurar.
//
// Quitar una es quitar los operadores que la dibujan, con lo que solo estaba para ellos —su
// q…Q, su marca de artefacto—, y soltar el XObject para que no viaje. El resto del
// contenido se queda byte a byte, y los flujos que no se tocan, ni se copian de nuevo.
package pdf

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// CapaPuesta es una marca de agua, un encabezado, un pie, una numeración o un fondo que el
// documento ya lleva, con todas las páginas en que está.
type CapaPuesta struct {
	// ID la nombra en este fichero: tras guardar, es otra.
	ID string `json:"id"`
	// Clase es la operación que la pondría —las de layerOperations— o «encabezado-y-pie»,
	// que en otros programas se ponen de una vez.
	Clase string `json:"clase"`
	// Texto es lo que se lee en la primera página que la lleva, o el nombre del fichero con que
	// se hizo. Vacío en un color o una imagen de otro programa.
	Texto string `json:"texto"`
	// Paginas en la forma del campo `paginas` («1-3,7»); vacío, todas.
	Paginas string `json:"paginas"`
	Cuantas int    `json:"cuantas"`
	// Campos son aquellos con que se pidió. Solo los llevan las nuestras, y sin ellos se
	// puede quitar pero no cambiar.
	Campos map[string]string `json:"campos,omitempty"`
}

const claseEncabezadoYPie = "encabezado-y-pie"

// CapasPuestas son las capas que lleva el documento, en el orden en que aparecen.
func (d *PDFDoc) CapasPuestas() []CapaPuesta {
	series := newLectorDeCapas(d).series(func(string) bool { return true })
	out := make([]CapaPuesta, 0, len(series))
	for _, s := range series {
		c := CapaPuesta{ID: s.id, Clase: s.clase, Texto: s.texto, Cuantas: len(s.paginas), Campos: s.campos}
		if len(s.paginas) < d.NumPaginas() {
			c.Paginas = tramosDePaginas(s.paginas)
		}
		out = append(out, c)
	}
	return out
}

// QuitarCapasPDF devuelve el documento sin las capas nombradas por su ID.
func QuitarCapasPDF(doc *PDFDoc, ids []string) ([]byte, error) {
	fuera, err := doc.capasQueSobran(ids)
	if err != nil {
		return nil, err
	}
	e := NuevoEnsambladorPDF()
	fuera.excluirDe(e, doc)
	for i := range doc.NumPaginas() {
		if err := e.anadirPaginaSinCapas(doc, i, fuera); err != nil {
			return nil, err
		}
	}
	return e.Bytes()
}

// --- Encontrarlas -------------------------------------------------------------

// serieDeCapa es la misma capa en todas sus páginas (0-based).
type serieDeCapa struct {
	id, clase, texto string
	paginas          []int
	numeros          map[int]int
	campos           map[string]string
	contenido        pdfObj // de una hecha con un fichero, lo que dibuja
	grupo            int    // la capa del documento en que está; 0, ninguna
}

// capaDeForma es lo que un XObject dice de la capa que dibuja.
type capaDeForma struct {
	clave, clase string
	campos       map[string]string
	numero       int
	contenido    pdfObj
	grupo        int // la capa del documento en que está; 0, ninguna
}

// capaEnPagina es una capa en una página: sus operadores que pintan.
type capaEnPagina struct {
	capaDeForma
	ops    []int
	nombre pdfName // su XObject; vacío, está escrita en el contenido
	texto  string  // el que declara su artefacto
}

// paginaConCapas es el contenido de una página leído operador a operador.
type paginaConCapas struct {
	contenido []byte
	flujos    []flujoDeContenido
	ops       []opDeContenido
	recursos  pdfDict
	capas     []capaEnPagina
	quitados  []bool
}

type lectorDeCapas struct {
	d     *PDFDoc
	forma map[int]*capaDeForma // por número de objeto; nil, no es una capa
}

func newLectorDeCapas(d *PDFDoc) *lectorDeCapas {
	return &lectorDeCapas{d: d, forma: map[int]*capaDeForma{}}
}

// idDeSerie es el identificador que sale de la clave de una serie.
func idDeSerie(clave string) string {
	h := sha256.Sum256([]byte(clave))
	return hex.EncodeToString(h[:6])
}

// series recorre el documento y junta por capa lo que `quiere` acepte.
func (lc *lectorDeCapas) series(quiere func(id string) bool) []*serieDeCapa {
	var out []*serieDeCapa
	porID := map[string]*serieDeCapa{}
	for i := range lc.d.NumPaginas() {
		pag := lc.pagina(i)
		if pag == nil {
			continue
		}
		textos := map[*serieDeCapa][]string{}
		var nuevas []*serieDeCapa
		for _, c := range pag.capas {
			id := idDeSerie(c.clave)
			if !quiere(id) {
				continue
			}
			s := porID[id]
			if s == nil {
				s = &serieDeCapa{id: id, clase: c.clase, campos: c.campos, contenido: c.contenido, grupo: c.grupo, numeros: map[int]int{}}
				porID[id] = s
				out, nuevas = append(out, s), append(nuevas, s)
			}
			if len(s.paginas) == 0 || s.paginas[len(s.paginas)-1] != i {
				s.paginas = append(s.paginas, i)
			}
			s.numeros[i] = c.numero
			if s.paginas[0] == i {
				if t := lc.textoDe(i, pag, c); t != "" && !slices.Contains(textos[s], t) {
					textos[s] = append(textos[s], t)
				}
			}
		}
		for _, s := range nuevas {
			s.texto = recortarTexto(strings.Join(textos[s], " · "), maxTextoDeCapaPuesta)
		}
	}
	for _, s := range out {
		s.empezarPorSuNumero()
	}
	return out
}

// maxTextoDeCapaPuesta acota el texto que se enseña en la lista.
const maxTextoDeCapaPuesta = 200

func recortarTexto(s string, tope int) string {
	if r := []rune(s); len(r) > tope {
		return string(r[:tope]) + "…"
	}
	return s
}

// empezarPorSuNumero: una numeración Bates sigue siendo la de cada página aunque se hayan
// quitado o movido hojas, así que «desde» es el número de la primera que queda.
func (s *serieDeCapa) empezarPorSuNumero() {
	if n := s.numeros[s.paginas[0]]; n > 0 && s.clase == "bates" && s.campos != nil {
		s.campos["desde"] = strconv.Itoa(n)
	}
}

// pagina lee las capas de una página, o nil si no tiene ninguna. El contenido solo se
// recorre si los recursos traen algo que lo parezca: casi ningún documento lo trae.
func (lc *lectorDeCapas) pagina(i int) *paginaConCapas {
	d := lc.d
	p, err := d.Pagina(i)
	if err != nil {
		return nil
	}
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	xobjetos, _ := d.resolver(recursos["XObject"]).(pdfDict)
	formas := map[pdfName]*capaDeForma{}
	for _, nombre := range clavesOrdenadas(xobjetos) {
		if f := lc.formaDe(xobjetos[nombre]); f != nil {
			formas[nombre] = f
		}
	}
	letras, _ := d.resolver(recursos["Font"]).(pdfDict)
	_, antigua := letras[letraDeCapa]
	if len(formas) == 0 && !antigua {
		return nil
	}
	pag := &paginaConCapas{recursos: recursos}
	if pag.contenido, pag.flujos, err = d.contenidoPorFlujos(p); err != nil {
		return nil
	}
	pag.ops = d.opsDeContenido(pag.contenido)
	pag.quitados = make([]bool, len(pag.ops))
	pag.buscar(d, formas, numDeRef(letras[letraDeCapa]))
	if len(pag.capas) == 0 {
		return nil
	}
	return pag
}

// formaDe dice qué capa dibuja un XObject, o nil.
func (lc *lectorDeCapas) formaDe(o pdfObj) *capaDeForma {
	num := numDeRef(o)
	if f, vista := lc.forma[num]; vista && num > 0 {
		return f
	}
	st, _ := lc.d.resolver(o).(*pdfStream)
	if st == nil {
		return nil
	}
	var f *capaDeForma
	if sub, _ := lc.d.resolver(st.Dict["Subtype"]).(pdfName); sub == "Form" {
		if f = lc.d.capaDeForma(st); f != nil {
			f.contenido = lc.d.recursoDe(st, "XObject", contenidoDeCapa)
			f.enSuGrupo(lc.d, st.Dict["OC"])
		}
	}
	lc.forma[num] = f
	return f
}

func (d *PDFDoc) capaDeForma(st *pdfStream) *capaDeForma {
	piezas, _ := d.resolver(st.Dict["PieceInfo"]).(pdfDict)
	if dato, _ := d.resolver(piezas[marcaPropia]).(pdfDict); dato != nil {
		suyo, _ := d.resolver(dato["Private"]).(pdfDict)
		if f := d.capaPropia(suyo); f != nil {
			return f
		}
	}
	if dato, _ := d.resolver(piezas[marcaCompuesta]).(pdfDict); dato != nil {
		if clase := d.claseCompuesta(dato); clase != "" {
			var ajustes []byte
			if flujo, ok := d.resolver(dato["DocSettings"]).(*pdfStream); ok {
				ajustes, _ = d.datosDeFlujo(flujo)
			}
			// Un encabezado de Acrobat son hasta seis XObjects por página, cada uno con su
			// copia de los mismos ajustes: por ellos se sabe que se pusieron a la vez.
			h := sha256.Sum256(ajustes)
			return &capaDeForma{clave: "c" + string(clase) + string(h[:]), clase: claseDeAjustes(clase, ajustes)}
		}
	}
	// Las nuestras a las que se limpiaron los metadatos.
	for _, propio := range []struct{ clase, nombre pdfName }{{"Font", letraDeCapa}, {"XObject", contenidoDeCapa}} {
		if x := d.recursoDe(st, propio.clase, propio.nombre); x != nil {
			return &capaDeForma{clave: "f" + strconv.Itoa(numDeRef(x))}
		}
	}
	return nil
}

// recursoDe es lo que un formulario llama así en sus recursos, o nil.
func (d *PDFDoc) recursoDe(st *pdfStream, clase, nombre pdfName) pdfObj {
	propios, _ := d.resolver(st.Dict["Resources"]).(pdfDict)
	catalogo, _ := d.resolver(propios[clase]).(pdfDict)
	return catalogo[nombre]
}

// enSuGrupo apunta la capa del documento en que está. Se lee de ella y no de los ajustes: se le
// puede haber cambiado el nombre en el panel, o haberse aplanado.
func (f *capaDeForma) enSuGrupo(d *PDFDoc, oc pdfObj) {
	dict, _ := d.resolver(oc).(pdfDict)
	nombre, ok := d.resolver(dict["Name"]).(pdfString)
	if !ok || d.resolver(dict["Type"]) != pdfName("OCG") {
		return
	}
	f.grupo = numDeRef(oc)
	if f.campos != nil {
		f.campos["capa"] = decodificarTextoPDF(nombre)
	}
}

// capaPropia lee los campos con que se pidió una capa nuestra.
func (d *PDFDoc) capaPropia(dato pdfDict) *capaDeForma {
	ajustes, _ := d.resolver(dato["Ajustes"]).(pdfDict)
	if ajustes == nil {
		return nil
	}
	f := &capaDeForma{campos: map[string]string{}}
	for _, k := range layerSettings {
		if s, ok := d.resolver(ajustes[pdfName(k)]).(pdfString); ok {
			f.campos[k] = decodificarTextoPDF(s)
		}
	}
	op, _ := d.resolver(ajustes["op"]).(pdfString)
	if f.clase = decodificarTextoPDF(op); !slices.Contains(layerOperations, f.clase) {
		return nil
	}
	f.numero, _ = comoInt(d.resolver(dato["Numero"]))
	f.clave = "s" + strconv.Itoa(numDeRef(dato["Ajustes"]))
	if numDeRef(dato["Ajustes"]) == 0 {
		f.clave = "s" + string(serializarObjetoPDF(ajustes))
	}
	return f
}

// claseDeAjustes traduce la clase de otro programa a las nuestras. Un encabezado y un pie se
// ponen allí de una vez y los dos dicen ser /Header: cuál es lo dice dónde hay texto.
func claseDeAjustes(clase pdfName, ajustes []byte) string {
	switch clase {
	case "Watermark":
		return "marca-agua"
	case "Background":
		return "fondo"
	}
	lleno := func(banda string) bool {
		_, resto, hay := bytes.Cut(ajustes, []byte("<"+banda+">"))
		dentro, _, cerrado := bytes.Cut(resto, []byte("</"+banda+">"))
		for _, sitio := range []string{"Left", "Center", "Right"} {
			dentro = bytes.ReplaceAll(dentro, []byte("<"+sitio+"></"+sitio+">"), nil)
		}
		return hay && cerrado && len(bytes.TrimSpace(dentro)) > 0
	}
	switch arriba, abajo := lleno("Header"), lleno("Footer"); {
	case arriba && !abajo:
		return "encabezado"
	case abajo && !arriba:
		return "pie"
	}
	return claseEncabezadoYPie
}

// textoDe es lo que se lee de una capa: lo que declara su artefacto o, si no, lo que pinta.
// De una hecha con un fichero, cómo se llamaba.
func (lc *lectorDeCapas) textoDe(i int, pag *paginaConCapas, c capaEnPagina) string {
	if nombre := c.campos["nombre"]; nombre != "" {
		return nombre
	}
	if t := strings.TrimSpace(c.texto); t != "" {
		return t
	}
	p, err := lc.d.Pagina(i)
	if err != nil {
		return ""
	}
	trazo := []byte("/" + escaparNombrePDF(string(c.nombre)) + " Do\n")
	if c.nombre == "" {
		ini, fin := pag.tramoDe(c.ops[0])
		trazo = pag.contenido[pag.ops[ini].ini:pag.ops[fin].fin]
	}
	p.dict = copiaLlana(p.dict)
	p.dict["Contents"] = &pdfStream{Dict: pdfDict{}, Raw: trazo, sinCifrar: true}
	l := &lienzo{fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}}
	if err := lc.d.recorrerTexto(p, l, false); err != nil {
		return ""
	}
	return strings.Join(strings.Fields(juntarFragmentos(l.texto.frags)), " ")
}

// tramosDePaginas escribe unas páginas 0-based y en orden como «1-3,7».
func tramosDePaginas(paginas []int) string {
	var b strings.Builder
	for k := 0; k < len(paginas); {
		hasta := k
		for hasta+1 < len(paginas) && paginas[hasta+1] == paginas[hasta]+1 {
			hasta++
		}
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(paginas[k] + 1))
		if hasta > k {
			b.WriteString("-" + strconv.Itoa(paginas[hasta]+1))
		}
		k = hasta + 1
	}
	return b.String()
}

// --- El contenido, operador a operador ------------------------------------------

// flujoDeContenido es un flujo de /Contents y el tramo que ocupa en el contenido junto.
type flujoDeContenido struct {
	obj      pdfObj
	ini, fin int
}

// contenidoPorFlujos junta los flujos de la página, como contenidoParaPintar, y dice cuál es
// cada tramo. El que no se puede leer queda vacío: se conserva tal cual.
func (d *PDFDoc) contenidoPorFlujos(p PDFPagina) ([]byte, []flujoDeContenido, error) {
	lista, esLista := d.resolver(p.dict["Contents"]).(pdfArray)
	if !esLista {
		lista = pdfArray{p.dict["Contents"]}
	}
	var b bytes.Buffer
	var flujos []flujoDeContenido
	for _, o := range lista {
		st, ok := d.resolver(o).(*pdfStream)
		if !ok {
			continue
		}
		f := flujoDeContenido{obj: o, ini: b.Len()}
		if datos, err := d.datosParaPintar(st); err == nil {
			b.Write(datos)
		}
		f.fin = b.Len()
		b.WriteByte('\n')
		if b.Len() > maxContenidoConCapas {
			return nil, nil, errFlujoDemasiadoGrande
		}
		flujos = append(flujos, f)
	}
	return b.Bytes(), flujos, nil
}

// maxContenidoConCapas acota lo que se lee de una página para buscar sus capas.
const maxContenidoConCapas = 256 << 20

// opDeContenido es un operador con sus operandos: de `ini` a `fin` en el contenido.
type opDeContenido struct {
	op       string
	ini, fin int
	// operandos, solo de los operadores que nombran un recurso o abren una marca.
	operandos []pdfObj
}

func (o opDeContenido) nombre(k int) pdfName {
	if k < 0 || k >= len(o.operandos) {
		return ""
	}
	n, _ := o.operandos[k].(pdfName)
	return n
}

// opsDeContenido lee un contenido hasta donde se deja.
func (d *PDFDoc) opsDeContenido(contenido []byte) []opDeContenido {
	var out []opDeContenido
	lx := &pdfLexer{buf: contenido}
	var operandos []pdfObj
	ini := -1
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			return out
		}
		antes := lx.pos
		if ini < 0 {
			ini = antes
		}
		if empiezaOperando(lx.buf[lx.pos]) {
			o, err := d.parsearObjeto(lx)
			if err != nil || lx.pos == antes {
				lx.pos = antes + 1
				continue
			}
			operandos = append(operandos, o)
			continue
		}
		op := lx.operador()
		switch op {
		case "":
			lx.pos++
			continue
		case "BI":
			fin, err := finDeImagenIncrustada(lx.buf, lx.pos)
			if err != nil {
				return out
			}
			lx.pos = fin
		}
		uno := opDeContenido{op: op, ini: ini, fin: lx.pos}
		if claseDeRecurso[op] != "" || op == "BMC" {
			uno.operandos = slices.Clone(operandos)
		}
		out = append(out, uno)
		operandos, ini = operandos[:0], -1
	}
}

// buscar anota las capas de la página: cada Do de un XObject marcado, y lo escrito con la
// letra de las capas de antes, que es el objeto `letra`.
func (pag *paginaConCapas) buscar(d *PDFDoc, formas map[pdfName]*capaDeForma, letra int) {
	var marcas []int // los BMC y BDC abiertos
	conLaNuestra := false
	for k, o := range pag.ops {
		switch o.op {
		case "BMC", "BDC":
			marcas = append(marcas, k)
		case "EMC":
			if len(marcas) > 0 {
				marcas = marcas[:len(marcas)-1]
			}
		case "Tf":
			conLaNuestra = o.nombre(0) == letraDeCapa
		case "Do":
			f := formas[o.nombre(len(o.operandos)-1)]
			if f == nil {
				continue
			}
			c := capaEnPagina{capaDeForma: *f, ops: []int{k}, nombre: o.nombre(len(o.operandos) - 1)}
			pag.apuntar(d, c, marcas)
		case "Tj":
			if conLaNuestra && letra > 0 {
				pag.apuntar(d, capaEnPagina{capaDeForma: capaDeForma{clave: "v" + strconv.Itoa(letra)}, ops: []int{k}}, marcas)
			}
		}
	}
}

// apuntar completa la capa con lo que dice la marca de artefacto que la envuelve.
func (pag *paginaConCapas) apuntar(d *PDFDoc, c capaEnPagina, marcas []int) {
	var props pdfDict
	for _, k := range slices.Backward(marcas) {
		if o := pag.ops[k]; o.nombre(0) == "Artifact" && len(o.operandos) > 1 {
			props = pag.propiedades(d, o.operandos[1])
			break
		}
	}
	if s, ok := d.resolver(props["Contents"]).(pdfString); ok {
		c.texto = decodificarTextoPDF(s)
	}
	if c.clase == "" {
		// Una de las nuestras sin sus campos: de la marca se sabe dónde va.
		sub, _ := d.resolver(props["Subtype"]).(pdfName)
		c.clase = map[pdfName]string{"Watermark": "marca-agua", "Header": "encabezado"}[sub]
		if c.clase == "" {
			c.clase = "pie"
		}
		c.clave += c.clase
	}
	pag.capas = append(pag.capas, c)
}

// propiedades de una marca: en línea, o por su nombre en /Properties.
func (pag *paginaConCapas) propiedades(d *PDFDoc, o pdfObj) pdfDict {
	if n, ok := o.(pdfName); ok {
		catalogo, _ := d.resolver(pag.recursos["Properties"]).(pdfDict)
		o = d.resolver(catalogo[n])
	}
	props, _ := o.(pdfDict)
	return props
}

// --- Quitarlas ------------------------------------------------------------------

// soloDeEstado son los operadores que no pintan: dentro de un q…Q sin nada pintado, sobran.
var soloDeEstado = map[string]bool{
	"cm": true, "gs": true, "w": true, "J": true, "j": true, "M": true, "d": true, "ri": true, "i": true,
	"g": true, "G": true, "rg": true, "RG": true, "k": true, "K": true,
	"cs": true, "CS": true, "sc": true, "SC": true, "scn": true, "SCN": true,
	"Tc": true, "Tw": true, "Tz": true, "TL": true, "Tr": true, "Ts": true, "Tf": true,
	"Td": true, "TD": true, "Tm": true, "T*": true,
	"m": true, "l": true, "c": true, "v": true, "y": true, "h": true, "re": true, "n": true, "W": true, "W*": true,
}

// tramoDe es lo que sobra de la página si no se pinta el operador k: él, y mientras no
// envuelvan nada más, el q…Q, el BT…ET y la marca de artefacto o de capa que tiene
// alrededor. Un q que se cierra fuera de su marca —pasa— corta ahí: se quita solo el
// dibujo, y lo demás queda equilibrado como estaba.
func (pag *paginaConCapas) tramoDe(k int) (int, int) {
	a, b := k, k
	for {
		i, limpio := a-1, true
		for ; i >= 0 && (pag.quitados[i] || soloDeEstado[pag.ops[i].op]); i-- {
			limpio = limpio && pag.quitados[i]
		}
		j := b + 1
		for ; j < len(pag.ops) && (pag.quitados[j] || soloDeEstado[pag.ops[j].op]); j++ {
			limpio = limpio && pag.quitados[j]
		}
		if i < 0 || j >= len(pag.ops) || !seCierran(pag.ops[i], pag.ops[j], limpio) {
			return a, b
		}
		a, b = i, j
	}
}

// seCierran dice si `abre` y `cierra` son pareja y se pueden quitar los dos. limpio: entre
// ellos y lo que se quita no hay nada; dentro de una marca, un cambio de estado sigue
// valiendo detrás, así que ella se queda.
func seCierran(abre, cierra opDeContenido, limpio bool) bool {
	switch cierra.op {
	case "Q":
		return abre.op == "q"
	case "ET":
		return abre.op == "BT"
	case "EMC":
		etiqueta := abre.nombre(0)
		return limpio && (abre.op == "BDC" || abre.op == "BMC") && (etiqueta == "Artifact" || etiqueta == "OC")
	}
	return false
}

// parteDeContenido es un flujo que queda: el que había, o uno nuevo con lo que resta de él.
type parteDeContenido struct {
	obj   pdfObj
	datos []byte
}

// paginaSinCapas es una página tras quitarle capas.
type paginaSinCapas struct {
	partes   []parteDeContenido
	recursos pdfDict // en objetos del documento de origen
}

// capasFuera son las páginas que cambian al quitar unas capas, y los grupos de contenido
// opcional que solo servían para ellas.
type capasFuera struct {
	paginas map[int]paginaSinCapas
	grupos  []int
	series  []*serieDeCapa
}

// capasQueSobran prepara cada página sin las capas nombradas.
func (d *PDFDoc) capasQueSobran(ids []string) (*capasFuera, error) {
	pedidas := map[string]bool{}
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			pedidas[id] = true
		}
	}
	if len(pedidas) == 0 {
		return nil, inputError("Say which layers to remove.")
	}
	lc := newLectorDeCapas(d)
	fuera := &capasFuera{paginas: map[int]paginaSinCapas{}}
	fuera.series = lc.series(func(id string) bool { return pedidas[id] })
	if len(fuera.series) < len(pedidas) {
		return nil, inputError("That watermark, header, footer or background is no longer in the document.")
	}
	grupos := map[int]bool{}
	for i := range d.NumPaginas() {
		pag := lc.pagina(i)
		if pag == nil {
			continue
		}
		tocada := false
		for _, c := range pag.capas {
			if !pedidas[idDeSerie(c.clave)] {
				continue
			}
			for _, k := range c.ops {
				a, b := pag.tramoDe(k)
				for ; a <= b; a++ {
					pag.quitados[a] = true
				}
			}
			tocada = true
		}
		if tocada {
			fuera.paginas[i] = paginaSinCapas{partes: pag.partesQueQuedan(d), recursos: pag.recursosQueQuedan(d, grupos)}
		}
	}
	fuera.grupos = d.gruposSinUso(fuera.paginas, grupos)
	return fuera, nil
}

// partesQueQuedan son los flujos de la página sin lo quitado. El que no perdía nada es el
// mismo objeto; el que se queda en blanco desaparece.
func (pag *paginaConCapas) partesQueQuedan(d *PDFDoc) []parteDeContenido {
	var partes []parteDeContenido
	k := 0
	for _, f := range pag.flujos {
		var datos []byte
		desde, tocado := f.ini, false
		for ; k < len(pag.ops) && pag.ops[k].ini < f.fin; k++ {
			o := pag.ops[k]
			if !pag.quitados[k] {
				continue
			}
			tocado = true
			if datos = append(datos, pag.contenido[desde:max(o.ini, desde)]...); !bytes.HasSuffix(datos, []byte("\n")) {
				datos = append(datos, '\n')
			}
			if desde = min(o.fin, f.fin); o.fin > f.fin {
				break // sigue en el flujo siguiente
			}
		}
		if !tocado {
			partes = append(partes, parteDeContenido{obj: f.obj, datos: pag.contenido[f.ini:f.fin]})
			continue
		}
		datos = append(datos, pag.contenido[desde:f.fin]...)
		if len(bytes.TrimSpace(datos)) > 0 {
			partes = append(partes, parteDeContenido{datos: datos})
		}
	}
	return d.sinEnvoltorios(partes)
}

// sinEnvoltorios quita los flujos «q» y «Q» que anadirAlContenido puso para la capa, si ya
// no separan nada: cambiar diez veces una marca de agua dejaba diez q anidados, y un lector
// puede admitir solo 28 (ISO 32000-1, anexo C).
func (d *PDFDoc) sinEnvoltorios(partes []parteDeContenido) []parteDeContenido {
	for {
		a, b, hay := d.envoltorioQueSobra(partes)
		if !hay {
			return partes
		}
		partes = slices.Concat(partes[:a], partes[a+1:b], partes[b+1:])
	}
}

// envoltorioQueSobra busca un «q» y su «Q» que no hagan falta: porque abarcan la página entera
// o porque otros los envuelven justo por fuera. Lo de dentro tiene que ir cerrado: un Q de más
// cerraría el que se queda.
func (d *PDFDoc) envoltorioQueSobra(partes []parteDeContenido) (int, int, bool) {
	var abiertos []int
	cierre := map[int]int{} // de cada «q» emparejado, su «Q»
	for k, x := range partes {
		if string(x.datos) == "q\n" {
			abiertos = append(abiertos, k)
		} else if len(abiertos) > 0 && len(x.datos) > 1 && string(x.datos) == "\n"+strings.Repeat("Q\n", len(x.datos)/2) {
			// Con más de un Q, cierra también los que la página dejó abiertos (cerrarContenido).
			cierre[abiertos[len(abiertos)-1]] = k
			abiertos = abiertos[:len(abiertos)-1]
		}
	}
	for a := range partes {
		fin, hay := cierre[a]
		if !hay {
			continue
		}
		fuera, envuelto := cierre[a-1]
		if a == 0 && fin == len(partes)-1 || envuelto && fuera == fin+1 && string(partes[fin].datos) == "\nQ\n" {
			var dentro []byte
			for _, x := range partes[a+1 : fin] {
				dentro = append(append(dentro, x.datos...), '\n')
			}
			if _, ok := d.contenidoSeCierra(dentro); ok {
				return a, fin, true
			}
		}
	}
	return 0, 0, false
}

// recursosQueQuedan son los de la página sin los nombres que solo usaba lo quitado: lo que
// no se nombra no viaja. Apunta en `grupos` los de contenido opcional de lo que suelta.
func (pag *paginaConCapas) recursosQueQuedan(d *PDFDoc, grupos map[int]bool) pdfDict {
	usados := map[string]map[pdfName]bool{"Do": {}, "Tf": {}, "gs": {}}
	sueltos := map[string]map[pdfName]bool{"Do": {}, "Tf": {}, "gs": {}}
	for k, o := range pag.ops {
		donde := usados
		if pag.quitados[k] {
			donde = sueltos
		}
		if donde[o.op] == nil {
			continue
		}
		for _, x := range o.operandos {
			if n, ok := x.(pdfName); ok {
				donde[o.op][n] = true
			}
		}
	}
	l := &lienzo{d: d}
	recursos := copiaLlana(pag.recursos)
	for op, clase := range map[string]pdfName{"Do": "XObject", "Tf": "Font", "gs": "ExtGState"} {
		catalogo, _ := d.resolver(recursos[clase]).(pdfDict)
		if catalogo == nil {
			continue
		}
		catalogo = copiaLlana(catalogo)
		for n := range sueltos[op] {
			if usados[op][n] || op != "Do" && n != letraDeCapa && n != estadoDeCapa {
				continue
			}
			if st, ok := d.resolver(catalogo[n]).(*pdfStream); ok {
				for _, g := range l.gruposDe(st.Dict["OC"]) {
					grupos[g] = true
				}
			}
			delete(catalogo, n)
		}
		recursos[clase] = catalogo
	}
	return recursos
}

// gruposDe son los grupos de contenido opcional que nombra un /OC, sea uno o una condición.
func (l *lienzo) gruposDe(oc pdfObj) []int {
	dict, _ := l.d.resolver(oc).(pdfDict)
	if tipo, _ := l.d.resolver(dict["Type"]).(pdfName); tipo != "OCMD" {
		if n := numDeRef(oc); n > 0 && dict != nil {
			return []int{n}
		}
		return nil
	}
	var out []int
	for _, g := range l.gruposDeOCMD(dict) {
		out = append(out, g.Num)
	}
	return out
}

// gruposSinUso son, de los que usaban las capas quitadas, los que se pueden quitar también
// del panel de capas: los que su programa hizo para esto (/Usage /PageElement) y ya no
// nombra ninguna página.
func (d *PDFDoc) gruposSinUso(quitadas map[int]paginaSinCapas, grupos map[int]bool) []int {
	for g := range grupos {
		dict, _ := d.resolver(pdfRef{Num: g}).(pdfDict)
		uso, _ := d.resolver(dict["Usage"]).(pdfDict)
		if d.resolver(uso["PageElement"]) == nil {
			delete(grupos, g)
		}
	}
	l := &lienzo{d: d}
	for i := 0; i < d.NumPaginas() && len(grupos) > 0; i++ {
		p, _ := d.Pagina(i)
		recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
		if q, hay := quitadas[i]; hay {
			recursos = q.recursos
		}
		xobjetos, _ := d.resolver(recursos["XObject"]).(pdfDict)
		for _, x := range xobjetos {
			if st, ok := d.resolver(x).(*pdfStream); ok {
				for _, g := range l.gruposDe(st.Dict["OC"]) {
					delete(grupos, g)
				}
			}
		}
		propiedades, _ := d.resolver(recursos["Properties"]).(pdfDict)
		for _, x := range propiedades {
			for _, g := range l.gruposDe(x) {
				delete(grupos, g)
			}
		}
	}
	out := make([]int, 0, len(grupos))
	for g := range grupos {
		out = append(out, g)
	}
	slices.Sort(out)
	return out
}

// excluirDe hace que los grupos sin uso no viajen: desaparecen de las listas de
// /OCProperties. Con nil no hay nada que quitar.
func (f *capasFuera) excluirDe(e *PDFEnsamblador, doc *PDFDoc) {
	if f == nil || len(f.grupos) == 0 {
		return
	}
	if e.excluidos == nil {
		e.excluidos = map[origenObj]bool{}
	}
	for _, g := range f.grupos {
		e.excluidos[origenObj{doc: doc, num: g}] = true
	}
}

// anadirPaginaSinCapas es AnadirPagina con lo que queda de ella si pierde alguna.
func (e *PDFEnsamblador) anadirPaginaSinCapas(doc *PDFDoc, i int, fuera *capasFuera) error {
	var cambio paginaSinCapas
	cambia := false
	if fuera != nil {
		cambio, cambia = fuera.paginas[i]
	}
	if !cambia {
		return e.AnadirPagina(doc, i, 0)
	}
	opts := opcionesPagina{contents: pdfArray{}}
	opts.recursos, _ = e.copiarValor(doc, cambio.recursos).(pdfDict)
	for _, x := range cambio.partes {
		if x.obj != nil {
			opts.contents = append(opts.contents, x.obj)
		}
	}
	if err := e.anadirPagina(doc, i, 0, opts); err != nil {
		return err
	}
	pp := e.ultimaPendiente()
	copiados, _ := pp.dict["Contents"].(pdfArray)
	if len(copiados) != len(opts.contents) {
		return fmt.Errorf("pdf: página %d: su contenido no se puede copiar", i+1)
	}
	contenido := make(pdfArray, 0, len(cambio.partes))
	for _, x := range cambio.partes {
		if x.obj != nil {
			contenido, copiados = append(contenido, copiados[0]), copiados[1:]
			continue
		}
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: pdfDict{"Filter": pdfName("FlateDecode")}, flujo: comprimirFlate(x.datos), esFlujo: true}
		contenido = append(contenido, pdfRef{Num: num})
	}
	pp.dict["Contents"] = contenido
	if len(contenido) == 1 {
		// Uno solo va suelto, como estaba: en una lista, el separador que los visores ponen
		// detrás cambia el último byte de una imagen en línea.
		pp.dict["Contents"] = contenido[0]
	}
	e.reserializarPendiente(pp)
	return nil
}
