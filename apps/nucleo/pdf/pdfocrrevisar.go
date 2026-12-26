// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Repasar lo que reconoció el OCR, palabra a palabra.
//
// La capa de texto de un escaneo no se ve, así que sus erratas tampoco: aparecen el día que
// se busca un nombre y no está. El reconocedor sabe cuáles son las palabras dudosas, y se
// apunta en el propio documento —una marca alrededor de la palabra, que ningún lector
// enseña—, de modo que se pueden repasar otro día y en otro equipo.
//
// Corregir cambia SOLO lo que dice la palabra: sigue ocupando la misma caja, también en una
// hoja que se enderezó después de reconocerla o que ya lleva etiquetas de accesibilidad, y
// el fichero se guarda anexando unos kilobytes, no reescribiendo el escaneo.
package pdf

import (
	"bytes"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

const (
	letraDeOCR = "SytueOCR"
	// marcaDeDuda envuelve una palabra dudosa; /C es lo seguro que estaba el reconocedor.
	marcaDeDuda = "SytueDuda"
	// confianzaDudosa es por debajo de cuánto se pide que alguien mire la palabra. Medido con
	// Tesseract sobre 1.700 palabras de hojas emborronadas a propósito: por debajo quedan 88 de
	// cada 100 erratas y una de cada diez palabras bien leídas.
	confianzaDudosa = 85
	// maxPaginasDeRepaso y maxCorrecciones acotan una petición.
	maxPaginasDeRepaso = 50
	maxCorrecciones    = 5000
	// maxLargoDeCorreccion, en letras: es una palabra.
	maxLargoDeCorreccion = 200
)

// PalabraReconocida es una palabra de una capa de texto puesta aquí.
type PalabraReconocida struct {
	// N es su lugar en la página, y lo que la nombra al corregirla.
	N     int    `json:"n"`
	Texto string `json:"texto"`
	// Confianza (1–100) solo la llevan las dudosas.
	Confianza int `json:"confianza,omitempty"`
	// Rect es su caja derecha, en puntos del PDF.
	Rect [4]float64 `json:"rect"`
}

// PaginaDeRepaso son las palabras de una página que hay que mirar.
type PaginaDeRepaso struct {
	Pagina   int                 `json:"pagina"`
	Palabras []PalabraReconocida `json:"palabras"`
}

// RepasoDeOCR es lo que se repasa de una vez.
type RepasoDeOCR struct {
	Paginas []PaginaDeRepaso `json:"paginas"`
	// Siguiente es la primera página reconocida que no ha cabido, o -1.
	Siguiente int `json:"siguiente"`
}

// CorreccionDeOCR es lo que dice de verdad una palabra. Con el mismo texto se da por buena;
// sin texto se quita, que es lo que se hace con una mancha leída como letra.
type CorreccionDeOCR struct {
	Pagina int `json:"pagina"`
	N      int `json:"n"`
	// Era es lo que decía al leerla: si ya no lo dice, el documento es otro.
	Era   string `json:"era"`
	Texto string `json:"texto"`
}

// errCapaCambiada: lo que se quiere corregir ya no es lo que se leyó.
var errCapaCambiada = &OperationFailure{Status: http.StatusConflict, Code: "pdf_ocr_changed", Message: "The recognised text has changed. Read it again before correcting it."}

var errNadaQueCorregir = inputError("There is nothing to correct.")

// RepasarOCR da las palabras dudosas de las páginas pedidas (todas, si no se piden), o con
// `todas` cada palabra.
func (d *PDFDoc) RepasarOCR(paginas []int, todas bool) (*RepasoDeOCR, error) {
	if paginas == nil {
		paginas = make([]int, d.NumPaginas())
		for i := range paginas {
			paginas[i] = i
		}
	}
	out := &RepasoDeOCR{Paginas: []PaginaDeRepaso{}, Siguiente: -1}
	for _, i := range paginas {
		if i < 0 || i >= d.NumPaginas() {
			return nil, inputError(fmt.Sprintf("Page %d does not exist.", i+1))
		}
		h, err := d.hojaReconocida(i)
		if err != nil || len(h.palabras) == 0 {
			continue // sin capa nuestra, o con un contenido que no se puede leer
		}
		hoja := PaginaDeRepaso{Pagina: i}
		for n, w := range h.palabras {
			if todas || w.confianza > 0 {
				hoja.Palabras = append(hoja.Palabras, PalabraReconocida{N: n, Texto: w.texto, Confianza: w.confianza, Rect: w.rect()})
			}
		}
		if len(hoja.Palabras) == 0 {
			continue
		}
		if len(out.Paginas) == maxPaginasDeRepaso {
			out.Siguiente = i
			break
		}
		out.Paginas = append(out.Paginas, hoja)
	}
	return out, nil
}

// CorregirOCR cambia lo que dicen algunas palabras y da por buenas las dudosas de las
// páginas de `buenas`. Va anexado.
func CorregirOCR(doc *PDFDoc, cambios []CorreccionDeOCR, buenas []int) ([]byte, error) {
	if len(cambios) == 0 && len(buenas) == 0 {
		return nil, errNadaQueCorregir
	}
	if len(cambios) > maxCorrecciones {
		return nil, inputError(fmt.Sprintf("At most %d words can be corrected at once.", maxCorrecciones))
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: el texto reconocido es contenido firmado", ErrInvalidaFirmas)
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return anexarCorrecciones(d, cambios, buenas) })
}

func anexarCorrecciones(doc *PDFDoc, cambios []CorreccionDeOCR, buenas []int) ([]byte, error) {
	if err := admiteAnexo(doc, anexoOtro); err != nil {
		return nil, err
	}
	porPagina := map[int][]CorreccionDeOCR{}
	for _, i := range buenas {
		porPagina[i] = nil
	}
	for _, c := range cambios {
		porPagina[c.Pagina] = append(porPagina[c.Pagina], c)
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	var letra pdffuente.SinDibujo
	sitio := e.reservar()
	cambiados := map[int]objetoSalida{}
	for _, i := range slices.Sorted(maps.Keys(porPagina)) {
		if i < 0 || i >= doc.NumPaginas() {
			return nil, inputError(fmt.Sprintf("Page %d does not exist.", i+1))
		}
		h, err := doc.hojaReconocida(i)
		if err != nil {
			return nil, err
		}
		if hay, err := h.corregir(porPagina[i], slices.Contains(buenas, i)); err != nil {
			return nil, err
		} else if !hay {
			continue
		}
		num := doc.paginas[i].num
		nodo, ok := doc.resolver(pdfRef{Num: num}).(pdfDict)
		if num == 0 || !ok {
			return nil, fmt.Errorf("%w: no se sabe qué objeto es la página %d", ErrInvalidaFirmas, i+1)
		}
		pagina := copiaLlana(nodo)
		pagina["Contents"] = h.escribir(e, &letra)
		pagina["Resources"] = doc.conLetraDeOCR(doc.paginas[i], pdfRef{Num: sitio})
		cambiados[num] = objetoSalida{valor: pagina}
	}
	if len(cambiados) == 0 {
		return nil, errNadaQueCorregir
	}
	// La letra va en el objeto que ya nombran las páginas, y no en el suyo.
	ultimo := letra.Escribir(escritorDeFuente{e})
	e.cuerpos[sitio-1] = e.cuerpos[ultimo-1]
	e.cuerpos = e.cuerpos[:ultimo-1]
	return anexar(doc, e, cambiados)
}

// conLetraDeOCR son los recursos de la página con esa letra para su capa.
func (d *PDFDoc) conLetraDeOCR(p PDFPagina, ref pdfRef) pdfDict {
	viejos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	recursos := copiaLlana(viejos)
	letras, _ := d.resolver(viejos["Font"]).(pdfDict)
	letras = copiaLlana(letras)
	letras[letraDeOCR] = ref
	recursos["Font"] = letras
	return recursos
}

// OperacionDeRepaso es `op` de /pdf/ocr sobre una capa ya puesta: «repasar» da las palabras
// dudosas de `paginas` (o todas las palabras, con `todas`=1) y «corregir» escribe `cambios`
// y da por buenas las páginas de `buenas`. Lo llaman igual el servicio y el dispositivo.
func OperacionDeRepaso(doc *PDFDoc, fields map[string]string) (*RepasoDeOCR, []byte, error) {
	elegidas := func(campo string) ([]int, error) {
		if strings.TrimSpace(fields[campo]) == "" {
			return nil, nil
		}
		return ParsePageSelection(fields[campo], doc.NumPaginas())
	}
	if fields["op"] == "repasar" {
		paginas, err := elegidas("paginas")
		if err != nil {
			return nil, nil, err
		}
		r, err := doc.RepasarOCR(paginas, fields["todas"] == "1")
		return r, nil, err
	}
	buenas, err := elegidas("buenas")
	if err != nil {
		return nil, nil, err
	}
	var cambios []CorreccionDeOCR
	if buenas == nil || fields["cambios"] != "" {
		if err := DecodeOperationJSON(fields["cambios"], "cambios", &cambios); err != nil {
			return nil, nil, err
		}
	}
	out, err := CorregirOCR(doc, cambios, buenas)
	return nil, out, err
}

// --- La capa, palabra a palabra ----------------------------------------------------

// palabraDeCapa es una palabra como está escrita, y dónde.
type palabraDeCapa struct {
	texto string
	// conBlanco: lleva detrás el espacio que la separa de la siguiente.
	conBlanco bool
	confianza int
	alto, tz  float64
	m         matriz // de la palabra a la página
	// Sus operadores: el Tz, el Tj y, si está en duda, la marca que lo envuelve.
	escala, dice, duda, finDeDuda opDeContenido
	quitada                       bool
}

// rect es su caja: la de sus letras, sin el espacio de detrás.
func (w *palabraDeCapa) rect() [4]float64 {
	ancho := float64(utf8.RuneCountInString(w.texto)) * w.alto * pdffuente.AvanceSinDibujo * w.tz / 100
	return cajaGirada(w.m, [4]float64{0, 0, ancho, w.alto})
}

// hojaConCapa es una página con lo que se reconoció en ella.
type hojaConCapa struct {
	contenido []byte
	flujos    []flujoDeContenido
	palabras  []palabraDeCapa
}

// hojaReconocida lee la capa de una página. Se mira operador a operador, y no flujo a flujo,
// porque la capa puede haber acabado dentro de otro: al etiquetar el documento se junta todo.
func (d *PDFDoc) hojaReconocida(i int) (*hojaConCapa, error) {
	p := d.paginas[i]
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	letras, _ := d.resolver(recursos["Font"]).(pdfDict)
	h := &hojaConCapa{}
	if letras[letraDeOCR] == nil {
		return h, nil
	}
	contenido, flujos, err := d.contenidoPorFlujos(p)
	if err != nil {
		return nil, err
	}
	h.contenido, h.flujos = contenido, flujos
	l := &lectorDeCapa{d: d, hoja: h, ctm: identidad, letra: (&lienzo{d: d, fuentes: map[string]*fuentePDF{}}).fuente(letraDeOCR, recursos)}
	for _, o := range d.opsDeContenido(contenido) {
		l.leer(o)
	}
	return h, nil
}

// lectorDeCapa sigue lo justo del estado para saber dónde cae cada palabra.
type lectorDeCapa struct {
	d     *PDFDoc
	hoja  *hojaConCapa
	letra *fuentePDF

	ctm     matriz
	pila    []matriz
	nuestra bool
	alto    float64
	tz      float64
	tm      matriz
	escala  opDeContenido
	// marcas son los BMC y BDC abiertos, cada uno con la palabra que hay dentro o -1.
	marcas []dudaAbierta
}

type dudaAbierta struct {
	op        opDeContenido
	confianza int
	palabra   int
}

// numeros son los operandos numéricos de un operador, o nil si no son `n`.
func (l *lectorDeCapa) numeros(o opDeContenido, n int) []float64 {
	lx := &pdfLexer{buf: l.hoja.contenido[o.ini:o.fin]}
	out := make([]float64, 0, n)
	for range n {
		v, err := l.d.parsearObjeto(lx)
		if err != nil {
			return nil
		}
		switch v.(type) {
		case int64, float64:
			out = append(out, comoReal(v))
		default:
			return nil
		}
	}
	return out
}

func (l *lectorDeCapa) leer(o opDeContenido) {
	switch o.op {
	case "q":
		l.pila = append(l.pila, l.ctm)
	case "Q":
		if n := len(l.pila); n > 0 {
			l.ctm, l.pila = l.pila[n-1], l.pila[:n-1]
		}
	case "cm":
		if v := l.numeros(o, 6); v != nil {
			l.ctm = matriz(v).por(l.ctm)
		}
	case "Tf":
		l.nuestra = o.nombre(0) == letraDeOCR && len(o.operandos) == 2
		if l.nuestra {
			l.alto = comoReal(o.operandos[1])
		}
	case "BT":
		l.tm = identidad
	case "Tz":
		if v := l.numeros(o, 1); v != nil {
			l.tz, l.escala = v[0], o
		}
	case "Tm":
		if v := l.numeros(o, 6); v != nil {
			l.tm = matriz(v)
		}
	case "BMC", "BDC":
		m := dudaAbierta{op: o, palabra: -1}
		if o.nombre(0) == marcaDeDuda && len(o.operandos) == 2 {
			props, _ := o.operandos[1].(pdfDict)
			m.confianza = min(max(int(comoReal(props["C"])), 1), 100)
		}
		l.marcas = append(l.marcas, m)
	case "EMC":
		l.cerrarMarca(o)
	case "Tj":
		l.palabra(o)
	}
}

func (l *lectorDeCapa) cerrarMarca(o opDeContenido) {
	n := len(l.marcas)
	if n == 0 {
		return
	}
	if m := l.marcas[n-1]; m.confianza > 0 && m.palabra >= 0 {
		w := &l.hoja.palabras[m.palabra]
		w.confianza, w.duda, w.finDeDuda = m.confianza, m.op, o
	}
	l.marcas = l.marcas[:n-1]
}

func (l *lectorDeCapa) palabra(o opDeContenido) {
	if !l.nuestra || l.escala.op == "" || len(l.hoja.palabras) >= maxTextosPorPagina {
		return
	}
	dicho, err := l.d.parsearObjeto(&pdfLexer{buf: l.hoja.contenido[o.ini:o.fin]})
	s, ok := dicho.(pdfString)
	if err != nil || !ok {
		return
	}
	var b strings.Builder
	for _, g := range l.letra.decodificar(s) {
		b.WriteString(g.texto)
	}
	w := palabraDeCapa{texto: b.String(), alto: l.alto, tz: l.tz, m: l.tm.por(l.ctm), escala: l.escala, dice: o}
	w.texto, w.conBlanco = strings.CutSuffix(w.texto, " ")
	r := w.rect()
	if w.texto == "" || !finitos(r[0], r[1], r[2], r[3]) {
		return
	}
	if n := len(l.marcas); n > 0 {
		l.marcas[n-1].palabra = len(l.hoja.palabras)
	}
	l.hoja.palabras = append(l.hoja.palabras, w)
	l.escala = opDeContenido{} // el siguiente trae el suyo
}

// corregir apunta los cambios; con `buenas`, ninguna palabra de la página queda en duda. Dice
// si hay algo que escribir.
func (h *hojaConCapa) corregir(cambios []CorreccionDeOCR, buenas bool) (bool, error) {
	hay := len(cambios) > 0
	for _, c := range cambios {
		if c.N < 0 || c.N >= len(h.palabras) || h.palabras[c.N].texto != c.Era || h.palabras[c.N].quitada {
			return false, errCapaCambiada
		}
		texto := comoSeBusca(strings.Join(strings.FieldsFunc(c.Texto, func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r)
		}), " "))
		if utf8.RuneCountInString(texto) > maxLargoDeCorreccion {
			return false, inputError(fmt.Sprintf("A corrected word cannot be longer than %d characters.", maxLargoDeCorreccion))
		}
		w := &h.palabras[c.N]
		w.confianza = 0
		if texto == "" {
			w.quitada = true
			continue
		}
		// Ocupa lo mismo que ocupaba, tenga las letras que tenga.
		w.tz *= float64(utf8.RuneCountInString(w.texto)) / float64(utf8.RuneCountInString(texto))
		w.texto = texto
	}
	if buenas {
		for k := range h.palabras {
			hay = hay || h.palabras[k].confianza > 0
			h.palabras[k].confianza = 0
		}
	}
	return hay, nil
}

// trozoNuevo es lo que va en el lugar de contenido[ini:fin].
type trozoNuevo struct {
	ini, fin int
	con      string
}

// escribir deja la capa con lo que dicen ahora sus palabras, todas con la letra nueva, y
// devuelve el /Contents. Los flujos en los que no hay ninguna se quedan como estaban: el
// escaneo no se vuelve a escribir.
func (h *hojaConCapa) escribir(e *PDFEnsamblador, letra *pdffuente.SinDibujo) pdfArray {
	var trozos []trozoNuevo
	for _, w := range h.palabras {
		if w.duda.op != "" && w.confianza == 0 {
			trozos = append(trozos, trozoNuevo{ini: w.duda.ini, fin: w.duda.fin}, trozoNuevo{ini: w.finDeDuda.ini, fin: w.finDeDuda.fin})
		}
		if w.quitada {
			trozos = append(trozos, trozoNuevo{ini: w.dice.ini, fin: w.dice.fin})
			continue
		}
		txt := w.texto
		if w.conBlanco {
			txt += " "
		}
		trozos = append(trozos, trozoNuevo{w.escala.ini, w.escala.fin, numPDF(w.tz) + " Tz"},
			trozoNuevo{w.dice.ini, w.dice.fin, "<" + letra.Hex(txt) + "> Tj"})
	}
	slices.SortFunc(trozos, func(a, b trozoNuevo) int { return a.ini - b.ini })
	out := make(pdfArray, 0, len(h.flujos))
	k := 0
	for _, f := range h.flujos {
		var b bytes.Buffer
		sigue := f.ini
		for ; k < len(trozos) && trozos[k].ini < f.fin; k++ {
			b.Write(h.contenido[sigue:trozos[k].ini])
			b.WriteString(trozos[k].con)
			sigue = trozos[k].fin
		}
		if sigue == f.ini {
			out = append(out, f.obj)
			continue
		}
		b.Write(h.contenido[sigue:f.fin])
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: pdfDict{"Filter": pdfName("FlateDecode")}, flujo: comprimirFlate(b.Bytes()), esFlujo: true}
		out = append(out, pdfRef{Num: num})
	}
	return out
}
