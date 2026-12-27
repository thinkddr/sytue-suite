// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

/*
Cambiar un comentario que ya está: moverlo, estirarlo, darle otro texto, otro color u otro
grosor. Antes había que borrarlo y ponerlo de nuevo, y se perdían su autor y sus
respuestas.

Moverlo no toca su dibujo, que la norma coloca en /Rect: un sello de otro programa sigue
siendo el mismo. Lo demás lo redibuja a partir de su diccionario (dibujarComentario), menos
los sellos, que se estiran.
*/

// ComentarioCambiado es lo que cambia de un comentario; lo que no se dice se queda como
// estaba.
type ComentarioCambiado struct {
	// Indice es el de AnotacionesDelDocumento, desde 0.
	Indice int         `json:"indice"`
	Rect   *[4]float64 `json:"rect,omitempty"`
	// Puntos son los de una línea, una polilínea o un polígono.
	Puntos [][2]float64 `json:"puntos,omitempty"`
	Texto  *string      `json:"texto,omitempty"`
	Color  *[3]float64  `json:"color,omitempty"`
	Grosor float64      `json:"grosor,omitempty"`
	// Grupo es el principal del grupo en el que entra; con uno negativo, sale del suyo.
	Grupo *int `json:"grupo,omitempty"`
	PropiedadesDeComentario
	// trazos son los que quedan de uno del lápiz (pdfgoma.go).
	trazos [][][2]float64
}

// ErrComentarioBloqueado: quien lo puso no deja cambiarlo (/F, bits 7, 8 y 10).
var ErrComentarioBloqueado = &OperationFailure{Status: 422, Code: "pdf_comment_locked", Message: "This comment is locked: it cannot be changed."}

const (
	anotSoloLectura      = 1 << 6
	anotBloqueada        = 1 << 7
	anotTextoBloqueado   = 1 << 9
	maxTextoDeComentario = 1 << 16
)

// CambiarComentariosPDF devuelve el documento con esos comentarios cambiados. Va anexado;
// cambiar uno que ya estaba firmado se pregunta.
func CambiarComentariosPDF(doc *PDFDoc, cambios []ComentarioCambiado) ([]byte, error) {
	if len(cambios) == 0 {
		return nil, inputError("No change was given.")
	}
	if len(cambios) > maxAnotacionesPorDocumento {
		return nil, inputError("Too many changes in a single request.")
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return anexarComentariosCambiados(d, cambios) })
}

func anexarComentariosCambiados(doc *PDFDoc, cambios []ComentarioCambiado) ([]byte, error) {
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	todos := doc.comentariosEnumerados()
	l := &lienzo{d: doc}
	cambiados := map[int]objetoSalida{}
	listas := listasDeAnotaciones{doc: doc, cambian: map[int]pdfArray{}}
	var tocados []comentarioPropio
	transparentes := map[int]bool{} // las páginas de los que dejan ver lo de debajo
	for _, x := range cambios {
		if x.Indice < 0 || x.Indice >= len(todos) {
			return nil, inputError(fmt.Sprintf("There is no comment number %d.", x.Indice+1))
		}
		c := &todos[x.Indice]
		dict := copiaLlana(c.dict)
		redibujar, err := l.cambiarComentario(dict, x)
		if err != nil {
			return nil, err
		}
		if err := e.dibujarCambiado(doc, dict, x, doc.paginas[c.pagina].Rotacion, redibujar); err != nil {
			return nil, err
		}
		if x.Opacidad != nil && *x.Opacidad < 1 {
			transparentes[c.pagina] = true
		}
		dict["M"] = pdfString(fechaPDF(time.Now().UTC()))
		c.dict = dict // para el siguiente cambio del mismo
		tocados = append(tocados, *c)
		if c.num != 0 {
			cambiados[c.num] = objetoSalida{valor: dict}
			continue
		}
		lista := listas.de(c.pagina)
		lista[c.lugar] = dict
		listas.poner(c.pagina, lista)
	}
	sacados, err := e.agrupar(doc, todos, cambios, listas)
	if err != nil {
		return nil, err
	}
	if err := doc.admiteTocarComentarios(append(tocados, sacados...), true); err != nil {
		return nil, err
	}
	if err := listas.escribirEn(cambiados); err != nil {
		return nil, err
	}
	doc.admitirTransparencia(transparentes, cambiados)
	return anexar(doc, e, cambiados)
}

// dibujarCambiado deja el dibujo como dice el diccionario.
func (e *PDFEnsamblador) dibujarCambiado(doc *PDFDoc, dict pdfDict, x ComentarioCambiado, giro int, redibujar bool) error {
	if x.Opacidad != nil && dict["Subtype"] == pdfName("Stamp") {
		return e.opacarSello(doc, dict, *x.Opacidad)
	}
	if !redibujar {
		return nil
	}
	if x.Rect == nil && dict["Subtype"] == pdfName("FreeText") && (x.Texto != nil || x.Tamano != nil) {
		(&lienzo{d: doc}).crecerParaElTexto(dict, giro)
	}
	return e.redibujarComentario(doc, dict, x, giro)
}

// agrupar pone en su grupo a los que lo piden, y saca del suyo a los que lo dejan (ISO 32000-2
// §12.5.6.2). Todos los de un grupo apuntan a su principal, que no apunta a ninguno. Devuelve los
// que estaban escritos dentro de /Annots y ha sacado a un objeto: a los otros no se les apunta.
func (e *PDFEnsamblador) agrupar(doc *PDFDoc, todos []comentarioPropio, cambios []ComentarioCambiado, listas listasDeAnotaciones) (sacados []comentarioPropio, err error) {
	va := func(c comentarioPropio) (pdfName, bool) {
		rt, _ := doc.resolver(c.dict["RT"]).(pdfName)
		return rt, doc.resolver(c.dict["IRT"]) != nil
	}
	for _, x := range cambios {
		if x.Grupo == nil {
			continue
		}
		c := &todos[x.Indice]
		rt, conOtro := va(*c)
		switch k := *x.Grupo; {
		case conOtro && rt != "Group":
			return nil, inputError("A reply cannot be in a group.")
		case k < 0:
			delete(c.dict, "IRT")
			delete(c.dict, "RT")
		case k >= len(todos) || todos[k].pagina != c.pagina:
			return nil, inputError("A group is made of comments on the same page.")
		default:
			if todos[k].num == 0 {
				sacados = append(sacados, todos[k])
				todos[k].num = e.reservar()
				e.cuerpos[todos[k].num-1] = objetoSalida{valor: todos[k].dict}
				lista := listas.de(c.pagina)
				lista[todos[k].lugar] = pdfRef{Num: todos[k].num}
				listas.poner(c.pagina, lista)
			}
			c.dict["IRT"], c.dict["RT"] = pdfRef{Num: todos[k].num}, pdfName("Group")
		}
	}
	for _, x := range cambios {
		if x.Grupo == nil || *x.Grupo < 0 {
			continue
		}
		if _, conOtro := va(todos[*x.Grupo]); conOtro {
			return nil, inputError("The main comment of a group cannot be in another one or be a reply.")
		}
	}
	return sacados, nil
}

// comentariosEnumerados son los comentarios del documento en el orden de
// AnotacionesDelDocumento.
func (d *PDFDoc) comentariosEnumerados() []comentarioPropio {
	var out []comentarioPropio
	for i := range d.paginas {
		anots, _ := d.resolver(d.paginas[i].dict["Annots"]).(pdfArray)
		for k, a := range anots {
			if ad, ok := d.resolver(a).(pdfDict); ok && esAnotacionDeComentario(d, ad) {
				r, _ := a.(pdfRef)
				out = append(out, comentarioPropio{pagina: i, num: r.Num, lugar: k, dict: ad})
			}
		}
	}
	return out
}

// admiteTocarComentarios dice si esos comentarios se pueden cambiar o quitar anexando, sin
// romper las firmas que haya que conservar. Cambiar uno que ya estaba firmado se pregunta;
// quitarlo lo permite la norma.
func (d *PDFDoc) admiteTocarComentarios(cs []comentarioPropio, cambian bool) error {
	if !d.conservaFirmas() {
		return nil
	}
	if err := admiteAnexo(d, anexoAnotaciones); err != nil || !cambian {
		return err
	}
	antes := d.ultimaRevisionFirmada()
	for _, c := range cs {
		if c.num == 0 || antes == nil {
			return fmt.Errorf("%w: el comentario ya estaba firmado", ErrInvalidaFirmas)
		}
		if _, estaba := antes.resolver(pdfRef{Num: c.num}).(pdfDict); estaba {
			return fmt.Errorf("%w: el comentario ya estaba firmado", ErrInvalidaFirmas)
		}
	}
	return nil
}

// ultimaRevisionFirmada es el documento como estaba al ponerle la última firma; nil si no
// se sabe.
func (d *PDFDoc) ultimaRevisionFirmada() *PDFDoc {
	fin := 0
	for _, c := range d.camposDeFirma() {
		r, err := d.rangoDeFirma(c)
		if err != nil {
			return nil
		}
		fin = max(fin, r.fin)
	}
	if fin <= 0 || fin > len(d.buf) {
		return nil
	}
	antes, err := d.releer(d.buf[:fin])
	if err != nil {
		return nil
	}
	return antes
}

// bloqueado dice si el cambio es de los que no deja hacer quien lo puso.
func (x ComentarioCambiado) bloqueado(f int64) bool {
	if x.Texto != nil && f&(anotSoloLectura|anotTextoBloqueado) != 0 {
		return true
	}
	return (x.Rect != nil || x.Puntos != nil || x.trazos != nil || x.Color != nil || x.Grosor != 0 || x.Grupo != nil || x.redibuja()) && f&(anotSoloLectura|anotBloqueada) != 0
}

// cambiarComentario aplica el cambio al diccionario y dice si hay que redibujarlo.
func (l *lienzo) cambiarComentario(dict pdfDict, x ComentarioCambiado) (redibujar bool, err error) {
	if err := l.candadoEn(dict, x); err != nil {
		return false, err
	}
	sub, _ := l.d.resolver(dict["Subtype"]).(pdfName)
	l.geometriaEnSuCaja(dict)
	if sub == "FreeText" {
		eran := copiaLlana(dict)
		l.cuadroComoSeVe(dict)
		if dict["RC"] == nil {
			if texto := l.d.loQueDice(dict); texto != "" {
				dict["Contents"] = cadenaDeTexto(texto) // el que solo está en su dibujo, que se va a rehacer
			}
			l.estiloEnDA(dict, nil, 0)
		}
		defer func() {
			if redibujar || err != nil {
				return
			}
			for _, k := range []pdfName{"DA", "BS", "C", "Contents"} {
				delete(dict, k)
				if eran[k] != nil {
					dict[k] = eran[k]
				}
			}
		}()
	}
	if redibujar, err = l.cambiarSitio(dict, sub, x); err != nil {
		return false, err
	}
	if x.Texto != nil {
		texto := strings.TrimSpace(sinRetornos.Replace(*x.Texto))
		if len(texto) > maxTextoDeComentario {
			return false, inputError("The text is too long.")
		}
		if sub == "FreeText" && texto == "" {
			return false, inputError("A text box needs a text; delete it instead.")
		}
		l.ponerTexto(dict, texto)
		rotulada, _ := l.d.resolver(dict["Cap"]).(bool)
		redibujar = redibujar || sub == "FreeText" || rotulada
	}
	return l.cambiarAspecto(dict, sub, x, redibujar)
}

func (l *lienzo) cambiarAspecto(dict pdfDict, sub pdfName, x ComentarioCambiado, redibujar bool) (bool, error) {
	if x.Color != nil {
		if err := l.ponerColor(dict, sub, *x.Color); err != nil {
			return false, err
		}
		redibujar = true
	}
	if x.Grosor != 0 {
		if err := l.ponerGrosor(dict, sub, x.Grosor); err != nil {
			return false, err
		}
		redibujar = true
	}
	if err := l.ponerPropiedades(dict, sub, x.PropiedadesDeComentario); err != nil {
		return false, err
	}
	return redibujar || x.redibuja() && sub != "Stamp", nil
}

// cambiarSitio lo lleva a su caja o a sus puntos nuevos.
func (l *lienzo) cambiarSitio(dict pdfDict, sub pdfName, x ComentarioCambiado) (redibujar bool, err error) {
	antes := l.loMedido(dict)
	if x.Rect != nil {
		if redibujar, err = l.moverComentario(dict, sub, *x.Rect); err != nil {
			return false, err
		}
	}
	if x.Puntos != nil {
		if err := ponerPuntos(dict, sub, x.Puntos); err != nil {
			return false, err
		}
		redibujar = true
	}
	if x.trazos != nil {
		dict["InkList"] = trazosPDF(x.trazos)
		delete(dict, "Rect") // la da el dibujo
		redibujar = true
	}
	if x.Texto == nil && antes > 0 {
		// Una medición dice lo que mide: al estirarla, dice lo nuevo.
		if escala := l.loMedido(dict) / antes; math.Abs(escala-1) > 1e-6 {
			l.ponerTexto(dict, medidaPorEscala(l.d.loQueDice(dict), escala))
		}
	}
	return redibujar, nil
}

// moverComentario lleva el comentario a esa caja con toda su geometría.
func (l *lienzo) moverComentario(dict pdfDict, sub pdfName, a [4]float64) (cambiaDeTamano bool, err error) {
	if !finitos(a[:]...) || a[2]-a[0] < 1 || a[3]-a[1] < 1 {
		return false, inputError("A comment needs a place on the page.")
	}
	de, ok := l.rectangulo(dict["Rect"])
	if !ok {
		de = a
	}
	w, h := de[2]-de[0], de[3]-de[1]
	switch sub {
	case "Highlight", "Underline", "StrikeOut", "Squiggly":
		return false, inputError("Text markup goes with its text: it cannot be moved.")
	case "Text", "FileAttachment", "Sound":
		// Un icono no se estira: va con su esquina de arriba a la izquierda.
		a = [4]float64{a[0], a[3] - h, a[0] + w, a[3]}
	}
	sx, sy := 1.0, 1.0
	if w > 0 && h > 0 {
		sx, sy = (a[2]-a[0])/w, (a[3]-a[1])/h
	}
	if math.Abs(a[2]-a[0]-w) < 0.01 && math.Abs(a[3]-a[1]-h) < 0.01 {
		sx, sy = 1, 1
	}
	l.llevarGeometria(dict, de, a[0], a[1], sx, sy)
	if rd := l.reales(dict["RD"]); len(rd) == 4 {
		dict["RD"] = pdfArray{rd[0] * sx, rd[1] * sy, rd[2] * sx, rd[3] * sy}
	}
	dict["Rect"] = rectPDF(a)
	return (sx != 1 || sy != 1) && sub != "Stamp", nil
}

// llevarGeometria mueve y estira los puntos de un comentario desde la esquina de `de`.
func (l *lienzo) llevarGeometria(dict pdfDict, de [4]float64, x, y, sx, sy float64) {
	lleva := func(o pdfObj) pdfArray {
		out := pdfArray{}
		for i, v := range l.reales(o) {
			if i%2 == 0 {
				out = append(out, x+(v-de[0])*sx)
			} else {
				out = append(out, y+(v-de[1])*sy)
			}
		}
		return out
	}
	for _, k := range []pdfName{"L", "Vertices", "CL", "QuadPoints"} {
		if dict[k] != nil {
			dict[k] = lleva(dict[k])
		}
	}
	if trazos, ok := l.d.resolver(dict["InkList"]).(pdfArray); ok {
		lista := make(pdfArray, len(trazos))
		for i, t := range trazos {
			lista[i] = lleva(t)
		}
		dict["InkList"] = lista
	}
}

// geometriaEnSuCaja lleva a /Rect los puntos que caen fuera de ella: quien pega una página
// en otra transforma la caja y su dibujo, que es lo que se ve, y no siempre los puntos
// (PyMuPDF). Redibujado con ellos, el comentario saltaría a otro sitio.
func (l *lienzo) geometriaEnSuCaja(dict pdfDict) {
	caja, ok := l.rectangulo(dict["Rect"])
	ap, _ := l.d.resolver(dict["AP"]).(pdfDict)
	if !ok || l.d.resolver(ap["N"]) == nil {
		return // sin dibujo, lo que se ve son los puntos
	}
	sin := copiaLlana(dict)
	delete(sin, "Rect")
	conCaja(l.d, sin)
	de, ok := l.rectangulo(sin["Rect"])
	g, _, _ := l.bordeDeAnotacion(dict)
	holgura := 2*g + 10
	if !ok || de[0] > caja[0]-holgura && de[1] > caja[1]-holgura && de[2] < caja[2]+holgura && de[3] < caja[3]+holgura {
		return
	}
	escala := func(de, a float64) float64 {
		if de <= 0 || a <= 0 {
			return 1
		}
		return a / de
	}
	g = min(g, (caja[2]-caja[0])/4, (caja[3]-caja[1])/4)
	l.llevarGeometria(dict, de, caja[0]+g, caja[1]+g, escala(de[2]-de[0], caja[2]-caja[0]-2*g), escala(de[3]-de[1], caja[3]-caja[1]-2*g))
}

func ponerPuntos(dict pdfDict, sub pdfName, puntos [][2]float64) error {
	clave, bien := pdfName("Vertices"), false
	switch sub {
	case "Line":
		clave, bien = "L", len(puntos) == 2
	case "PolyLine":
		it, _ := dict["IT"].(pdfName)
		bien = len(puntos) >= 2 && (it != intencionAngulo && it != intencionArco || len(puntos) == 3)
	case "Polygon":
		bien = len(puntos) >= 3
	}
	lista := make(pdfArray, 0, 2*len(puntos))
	for _, p := range puntos {
		bien = bien && finitos(p[:]...)
		lista = append(lista, p[0], p[1])
	}
	if !bien {
		return inputError("Those points do not belong to this comment.")
	}
	dict[clave] = lista
	delete(dict, "Rect") // la da el dibujo
	return nil
}

var cifraDeMedida = expresion.Perezosa(`\d(?:[\d.,]*\d)?`)

// medidaPorEscala es la misma medida con su número multiplicado: «72.4 mm» al doble,
// «144.8 mm». Conserva las unidades, los decimales y si van con punto o con coma.
func medidaPorEscala(texto string, escala float64) string {
	sitio := cifraDeMedida.FindStringIndex(texto)
	if sitio == nil {
		return texto
	}
	cifra := texto[sitio[0]:sitio[1]]
	coma := strings.LastIndexAny(cifra, ".,")
	entera, decimales, separador := cifra, "", ""
	if coma >= 0 {
		entera, separador, decimales = cifra[:coma], cifra[coma:coma+1], cifra[coma+1:]
	}
	v, err := strconv.ParseFloat(strings.NewReplacer(".", "", ",", "").Replace(entera)+"."+decimales+"0", 64)
	if err != nil {
		return texto
	}
	nueva := strconv.FormatFloat(v*escala, 'f', len(decimales), 64)
	return texto[:sitio[0]] + strings.Replace(nueva, ".", separador, 1) + texto[sitio[1]:]
}

// ponerTexto cambia lo que dice, y quita el texto con formato que diría lo de antes: su
// tamaño y su color pasan al /DA.
func (l *lienzo) ponerTexto(dict pdfDict, texto string) {
	l.estiloEnDA(dict, nil, 0)
	dict["Contents"] = cadenaDeTexto(texto)
}

var letraDeDA = expresion.Perezosa(`/([^\s/]+)\s+[-+.\d]+\s+Tf`)

// estiloEnDA deja en el /DA el tamaño y el color con los que se ve el texto, o los dados, y
// quita el texto con formato. Solo en los que lo llevan escrito en la página.
func (l *lienzo) estiloEnDA(dict pdfDict, color *[3]float64, tamano float64) {
	sub, _ := l.d.resolver(dict["Subtype"]).(pdfName)
	da, _ := l.d.resolver(dict["DA"]).(pdfString)
	if sub == "FreeText" || len(da) > 0 {
		tam, de := l.estiloDelTexto(dict)
		if color != nil {
			de = *color
		}
		if tamano > 0 {
			tam = tamano
		}
		letra := "Helv"
		if m := letraDeDA.FindStringSubmatch(string(da)); m != nil {
			letra = m[1]
		}
		dict["DA"] = pdfString(fmt.Sprintf("%s %s %s rg /%s %s Tf", numPDF(de[0]), numPDF(de[1]), numPDF(de[2]), letra, numPDF(tam)))
	}
	delete(dict, "RC")
	delete(dict, "DS")
}

// cuadroComoSeVe completa lo que un texto libre no dice de su cuadro, para que al
// redibujarlo no le salga un borde o un fondo que no tenía.
func (l *lienzo) cuadroComoSeVe(dict pdfDict) {
	if dict["BS"] != nil || dict["Border"] != nil {
		return
	}
	da, _ := l.d.resolver(dict["DA"]).(pdfString)
	propio := esTextoLibrePropio(string(da))
	if propio {
		// Los de antes llevaban en /C el color de la letra, que es el del fondo.
		delete(dict, "C")
	}
	if ap := l.aparienciaNormal(dict); propio || ap != nil && !l.trazaAlgo(ap) {
		dict["BS"] = pdfDict{"W": int64(0), "S": pdfName("S")}
	}
}

// trazaAlgo dice si el flujo dibuja alguna línea.
func (l *lienzo) trazaAlgo(ap *pdfStream) bool {
	datos, err := l.d.datosDeFlujo(ap)
	if err != nil {
		return false
	}
	lx := &pdfLexer{buf: datos}
	for lx.saltarEspacios(); lx.pos < len(lx.buf); lx.saltarEspacios() {
		antes := lx.pos
		if empiezaOperando(lx.buf[lx.pos]) {
			if _, err := l.d.parsearObjeto(lx); err != nil || lx.pos == antes {
				lx.pos = antes + 1
			}
			continue
		}
		switch lx.operador() {
		case "S", "s", "B", "B*", "b", "b*":
			return true
		case "":
			lx.pos++
		}
	}
	return false
}

// estiloDelTexto es el tamaño y el color con los que se ve un texto libre o el rótulo de
// una línea. El /DA de otros programas no siempre lo dice: el de Vista Previa pone 12
// puntos en negro de un texto de 24 en morado, y ese solo está en su dibujo.
func (l *lienzo) estiloDelTexto(dict pdfDict) (tam float64, color [3]float64) {
	da, _ := l.d.resolver(dict["DA"]).(pdfString)
	tam, color = interpretarDA(string(da))
	if tam <= 0 {
		tam = 12
	}
	if dict["RC"] != nil {
		return l.estiloDelTextoRico(dict, tam, color)
	}
	ap := l.aparienciaNormal(dict)
	if ap == nil || esTextoLibrePropio(string(da)) {
		return tam, color
	}
	datos, err := l.d.datosDeFlujo(ap)
	if err != nil {
		return tam, color
	}
	pinta := &lienzo{d: l.d, fuentes: map[string]*fuentePDF{}}
	recursos, _ := l.d.resolver(ap.Dict["Resources"]).(pdfDict)
	for _, op := range pinta.operadoresDeTexto(datos, recursos, 0) {
		var rgb [3]uint8
		if _, err := fmt.Sscanf(op.relleno, "#%02x%02x%02x", &rgb[0], &rgb[1], &rgb[2]); err != nil || !op.hay {
			continue
		}
		m := op.antes.por(op.ctm)
		if rect, ok := l.rectangulo(dict["Rect"]); ok {
			m = m.por(matrizDeApariencia(pinta, ap, rect))
		}
		if v := op.tamano * math.Hypot(m[2], m[3]); v > 1 && v < 1000 {
			tam = math.Round(v*100) / 100
		}
		for i, v := range rgb {
			if math.Abs(color[i]*255-float64(v)) > 1 {
				color[i] = math.Round(float64(v)/255*1000) / 1000
			}
		}
		break
	}
	return tam, color
}

func (l *lienzo) ponerColor(dict pdfDict, sub pdfName, c [3]float64) error {
	for _, v := range c {
		if !(v >= 0 && v <= 1) {
			return inputError("That is not a color.")
		}
	}
	if sub == "Stamp" {
		return inputError("A stamp keeps its own colours.")
	}
	if dict["DA"] != nil || sub == "FreeText" {
		texto := l.d.loQueDice(dict)
		l.estiloEnDA(dict, &c, 0)
		dict["Contents"] = cadenaDeTexto(texto)
	}
	if sub == "FreeText" {
		return nil // su /C es el fondo
	}
	// La punta de una flecha se rellena con /IC, del color de la línea.
	if linea, _ := rgbDeMK(l.d.resolver(dict["C"])); dict["IC"] != nil {
		if relleno, ok := rgbDeMK(l.d.resolver(dict["IC"])); ok && relleno == linea {
			dict["IC"] = colorPDF(c)
		}
	}
	dict["C"] = colorPDF(c)
	return nil
}

func (l *lienzo) ponerGrosor(dict pdfDict, sub pdfName, g float64) error {
	if !slices.Contains(tiposConTrazo, sub) || !(g > 0 && g <= maxGrosorDeLinea) {
		return inputError("This comment cannot have that line width.")
	}
	l.grosorEn(dict, g)
	return nil
}

// tiposConTrazo son los que se dibujan con una línea de un grosor que se elige.
var tiposConTrazo = []pdfName{"Square", "Circle", "Line", "Ink", "Polygon", "PolyLine"}

// redibujarComentario le pone la apariencia que sale de su diccionario. Uno que no se sabe
// dibujar se queda con la que tenía, estirada.
func (e *PDFEnsamblador) redibujarComentario(doc *PDFDoc, dict pdfDict, x ComentarioCambiado, giro int) error {
	de := copiaLlana(dict)
	delete(de, "AP")
	if e.dibujarComentario(doc, de, dict, giro) {
		delete(dict, "AS")
		return nil
	}
	if dict["Subtype"] == pdfName("FreeText") && doc.loQueDice(dict) != "" && (x.Texto != nil || x.Color != nil || x.redibuja()) {
		// En chino o en árabe: sin dibujo no lo enseñaría ni PDFium, y el de antes diría lo
		// de antes.
		return ErrLetraSinSustituto
	}
	conCaja(doc, dict)
	return nil
}
