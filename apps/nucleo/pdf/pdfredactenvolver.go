// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "slices"

// Recuadros que se pintan aunque el contenido esté roto.
//
// Los recuadros negros van detrás del contenido de la página, y un contenido
// roto puede tragárselos: un «[» o un «<<» sin cerrar se come todo lo que
// viene detrás como si fueran sus elementos, y un «Q» de más deshace el «q» que
// envuelve el original, así que lo que el contenido cambie después —un «cm»—
// mueve los recuadros. La zona se quedaba sin negro, con lo de dentro ya
// quitado pero en blanco: en PDFium y en Poppler con un array, una cadena o un
// Q de más, y en Poppler también con un diccionario (qpdf,
// content-stream-errors.pdf y terminate-parsing.pdf; cinco páginas del corpus).
//
// Un formulario es un flujo aparte y un estado gráfico aparte: lo que no se
// cierra dentro no sale de él. Así que, solo cuando el contenido no se cierra,
// el original va en un formulario y la página es «dibújalo y pon los recuadros».

// contenidoSeCierra dice si lo que se escriba detrás de `contenido` se lee como
// operadores: sin un array, un diccionario, una cadena o una imagen en línea
// abiertos que se lo tragarían, y sin un Q de más que deshaga el q que lo
// envuelve. Devuelve también cuántos q deja sin cerrar, que hay que cerrar
// antes que el del envoltorio: si no, su Q cierra el último del original y lo
// que este cambió antes —un «cm»— sigue puesto para los recuadros. Un BT sin su
// ET no estorba: PDFium y Poppler pintan el recuadro igual.
//
// Lo abierto se ve como se vería en la página: se escribe un operador detrás
// y se mira si llega a leerse como operador. Preguntárselo al lector de
// objetos no sirve, que es tolerante y da por bueno un «[» que se acaba el
// flujo sin cerrarse.
func (d *PDFDoc) contenidoSeCierra(contenido []byte) (abiertos int, ok bool) {
	const centinela = "SyRedFin"
	buf := append(append(slices.Clip(contenido), '\n'), centinela...)
	lx := &pdfLexer{buf: buf}
	q := 0
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			return 0, false // el centinela se lo ha tragado algo
		}
		if empiezaObjeto(lx.buf[lx.pos]) {
			antes := lx.pos
			if _, err := d.parsearObjeto(lx); err != nil || lx.pos == antes {
				return 0, false
			}
			continue
		}
		switch lx.operador() {
		case "":
			lx.pos++
		case centinela:
			return q, true
		case "q":
			q++
		case "Q":
			if q == 0 {
				return 0, false
			}
			q--
		case "BI":
			fin, err := finDeImagenIncrustada(buf, lx.pos)
			if err != nil {
				return 0, false
			}
			lx.pos = fin
		}
	}
}

// nombreContenidoEnvuelto es el del formulario que lleva el contenido original.
// La página no tiene más recurso que él: los recuadros no usan ninguno.
const nombreContenidoEnvuelto = "SyRedPagina"

// envolverContenido escribe el contenido censurado de la página en un
// formulario del tamaño del papel, con los recursos de la página, y devuelve el
// contenido y los recursos de la página que lo dibujan y pintan los recuadros
// encima.
func (e *PDFEnsamblador) envolverContenido(doc *PDFDoc, p PDFPagina, limpio []byte, nivel *nivelCensura,
	recursos pdfDict, zonas []AreaRedaccion,
) (contenido []byte, recursosPagina pdfDict) {
	if recursos == nil {
		recursos, _ = e.copiarValor(doc, nivel.recursos).(pdfDict)
	}
	if recursos == nil {
		recursos = pdfDict{}
	}
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{
		valor: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Form"),
			"BBox":      pdfArray{p.media[0], p.media[1], p.media[2], p.media[3]},
			"Resources": recursos,
			"Filter":    pdfName("FlateDecode"),
		},
		flujo: comprimirFlate(limpio), esFlujo: true,
	}
	contenido = append([]byte("q /"+nombreContenidoEnvuelto+" Do Q\n"), recuadrosNegros(zonas)...)
	return contenido, pdfDict{"XObject": pdfDict{pdfName(nombreContenidoEnvuelto): pdfRef{Num: num}}}
}
