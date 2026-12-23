// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Guardar un documento FIRMADO sin romper sus firmas.
//
// Anotar o rellenar reescriben el fichero entero (pdfwrite.go), y eso deja cada
// /ByteRange apuntando a unos bytes que ya no están donde estaban: la firma deja
// de validar aunque nadie haya tocado lo firmado. Medido con
// scripts/certipdf-compat: de 472 salidas cuya entrada traía firmas, 284 salían
// sin ellas, y ninguna operación lo decía.
//
// Lo correcto es lo mismo que hace la firma en cadena (pdfsignincr.go): no tocar
// ni un byte de lo que hay y AÑADIR detrás una actualización incremental
// (§7.5.6) con los objetos nuevos y los cambiados. Si eso no se puede —cifrado,
// tabla de referencias reconstruida, o una certificación (/DocMDP, §12.8.2.2)
// que no admite el cambio—, la operación NO reescribe en silencio: devuelve
// ErrInvalidaFirmas y quien llama pregunta antes de PermitirInvalidarFirmas.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
)

// ErrInvalidaFirmas: guardar el cambio invalidaría las firmas del documento.
var ErrInvalidaFirmas = errors.New("pdf: guardar este cambio invalidaría las firmas del documento")

// maxObjetosAnexo acota la tabla del anexo: los objetos nuevos se numeran detrás
// del mayor del documento, y la numeración la pone el fichero.
const maxObjetosAnexo = 8 << 20

// PermitirInvalidarFirmas autoriza a reescribir este documento aunque esté
// firmado. Solo después de que el usuario lo haya confirmado.
func (d *PDFDoc) PermitirInvalidarFirmas() { d.invalidarFirmas = true }

// conservaFirmas dice si un guardado tiene que ir anexado: hay firmas y nadie ha
// autorizado a perderlas.
func (d *PDFDoc) conservaFirmas() bool {
	return !d.invalidarFirmas && len(d.camposDeFirma()) > 0
}

// paraAnexar devuelve el documento al que se anexa un cambio. Si hubo que
// reconstruir su tabla de referencias (pdfrepair.go), no hay una a la que
// encadenar el /Prev y lo anexado colgaría de basura: se reescribe entero, como
// guardan Foxit y Acrobat un fichero que repararon al abrirlo, y el cambio se
// anexa a esa copia. Igual si el índice solo se leyó tolerándolo
// (indiceQueReescribir). Con firmas que conservar no hay copia posible:
// reescribirlo las invalidaría.
func (d *PDFDoc) paraAnexar() (*PDFDoc, error) {
	if d == nil || !d.seReescribeAlAnexar() {
		return d, nil
	}
	if d.conservaFirmas() {
		return nil, fmt.Errorf("%w: la tabla de referencias estaba rota", ErrNoIncremental)
	}
	return d.reescrito()
}

// anexarOReescribir anexa un cambio. Hay documentos que no se dejan sin que haya firma que
// perder (el objeto que cambia es de otra generación): se escriben enteros y se le anexa a
// la copia.
func (d *PDFDoc) anexarOReescribir(anexar func(*PDFDoc) ([]byte, error)) ([]byte, error) {
	out, err := anexar(d)
	if err == nil || d.conservaFirmas() || !errors.Is(err, ErrInvalidaFirmas) {
		return out, err
	}
	copia, err := d.reescrito()
	if err != nil {
		return nil, err
	}
	return anexar(copia)
}

// reescrito es el mismo documento escrito entero, con sus objetos renumerados.
func (d *PDFDoc) reescrito() (*PDFDoc, error) {
	e := NuevoEnsambladorPDF()
	for i := range d.NumPaginas() {
		if err := e.AnadirPagina(d, i, 0); err != nil {
			return nil, err
		}
	}
	datos, err := e.Bytes()
	if err != nil {
		return nil, err
	}
	sano, err := d.releer(datos)
	if err != nil {
		return nil, err
	}
	if sano.reparado {
		return nil, fmt.Errorf("%w: la tabla de referencias estaba rota", ErrNoIncremental)
	}
	return sano, nil
}

// soloAdjuntosCifrados: el documento se abrió sin contraseña porque lo único
// cifrado son sus adjuntos (/StmF y /StrF /Identity). Lo que se le añada va en
// claro, que es como lo pide su propio /Encrypt, así que anexar es correcto.
func (d *PDFDoc) soloAdjuntosCifrados() bool { return d.cripto != nil && d.cripto.sinClave }

// anexaPorAdjuntos dice si el cambio tiene que ir anexado AUNQUE no haya firmas:
// reescribir el documento exige descifrar los adjuntos, y no hay con qué. Anexar
// los deja como están, cifrados y con su contraseña.
func (d *PDFDoc) anexaPorAdjuntos(cambio cambioAnexo) bool {
	return d.soloAdjuntosCifrados() && admiteAnexo(d, cambio) == nil
}

// cambioAnexo es lo que un anexo quiere cambiar, para comprobarlo contra la
// certificación del documento.
type cambioAnexo int

const (
	anexoAnotaciones cambioAnexo = iota
	// anexoAnotacionesQueTapan lleva texto libre o un sello: lo que /P 3 no
	// admite (comentarioAdmitido, en pdfverificar.go).
	anexoAnotacionesQueTapan
	anexoFormulario
	// anexoValidacion es un /DSS: las restricciones de DocMDP no le alcanzan
	// (EN 319 142-1 §5.4), así que cabe incluso tras una certificación /P 1.
	anexoValidacion
	// anexoOtro es lo que ninguna certificación admite: un fichero adjunto, las capas, el
	// título.
	anexoOtro
)

// admiteAnexo dice, ANTES de tocar nada, si el cambio puede ir anexado.
func admiteAnexo(doc *PDFDoc, cambio cambioAnexo) error {
	motivo := ""
	switch {
	case !doc.anexoCifrable():
		motivo = "el documento está cifrado y no se tiene su clave"
	case doc.reparado:
		motivo = "la tabla de referencias estaba rota"
	case doc.maxObjeto() >= maxObjetosAnexo:
		motivo = "demasiados objetos"
	}
	if _, ok := doc.trailer["Root"].(pdfRef); !ok && motivo == "" {
		motivo = "el /Root no es una referencia"
	}
	if _, err := offsetDelUltimoXref(doc.buf); err != nil && motivo == "" {
		motivo = "no se encuentra la última tabla de referencias"
	}
	for _, c := range doc.camposDeFirma() {
		if cambio == anexoValidacion {
			break
		}
		// /P 1: ningún cambio; /P 2: rellenar y firmar, pero no anotar (§12.8.2.2);
		// /P 3: anotar, pero no con lo que tapa la página.
		switch p := doc.permisoDocMDP(c); {
		case p == 1:
			motivo = "una firma de certificación no admite ningún cambio"
		case p == 2 && (cambio == anexoAnotaciones || cambio == anexoAnotacionesQueTapan):
			motivo = "una firma de certificación no admite anotaciones"
		case p == 3 && cambio == anexoAnotacionesQueTapan:
			motivo = "una firma de certificación no admite sellos ni texto libre"
		case p != 0 && cambio == anexoOtro:
			motivo = "una firma de certificación no admite este cambio"
		}
	}
	if motivo != "" {
		return fmt.Errorf("%w: %s", ErrInvalidaFirmas, motivo)
	}
	return nil
}

// nuevoAnexo es un ensamblador cuyos objetos NUEVOS se numeran detrás de los del
// documento: lo que se escribe en él se puede anexar tal cual, y las
// referencias a objetos del documento siguen valiendo porque no se renumera nada.
//
// La tabla se reserva con el mayor número de objeto, que lo pone el fichero
// (/Size o la xref): se acota aquí mismo a maxObjetosAnexo, y no solo en
// admiteAnexo, para que ningún camino pueda reservar a ciegas lo que diga un
// documento hostil.
func nuevoAnexo(doc *PDFDoc) (*PDFEnsamblador, error) {
	n := doc.maxObjeto()
	if n < 0 || n >= maxObjetosAnexo {
		return nil, fmt.Errorf("%w: demasiados objetos", ErrInvalidaFirmas)
	}
	e := NuevoEnsambladorPDF()
	e.cuerpos = make([]objetoSalida, n)
	e.origenAnexo = doc
	return e, nil
}

// anexar escribe la actualización: los objetos cambiados del documento (con su
// número de siempre) y los nuevos del ensamblador.
func anexar(doc *PDFDoc, e *PDFEnsamblador, cambiados map[int]objetoSalida) ([]byte, error) {
	base := doc.maxObjeto() + 1
	nuevos := make(map[int]objetoSalida, len(cambiados)+len(e.cuerpos)-base+1)
	for num, obj := range cambiados {
		// El anexo escribe la generación 0; reescribir un objeto de otra
		// generación dejaría colgadas las referencias «N g R» que lo nombran.
		if doc.generacion(num) != 0 {
			return nil, fmt.Errorf("%w: el objeto %d es de otra generación", ErrInvalidaFirmas, num)
		}
		nuevos[num] = obj
	}
	for n := base; n <= len(e.cuerpos); n++ {
		nuevos[n] = e.cuerpos[n-1]
	}
	// Un PDF/A firmado al que se anexa algo que no cumple deja de declararlo
	// (decisión del dueño: la marca solo si cumple).
	if num, xmp, quitar := e.marcaPDFAEnAnexo(doc, nuevos); quitar {
		nuevos[num] = xmp
	}
	raiz, _ := doc.trailer["Root"].(pdfRef)
	xrefAnterior, err := offsetDelUltimoXref(doc.buf)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidaFirmas, err)
	}
	return escribirAnexo(doc, nuevos, len(e.cuerpos)+1, raiz, xrefAnterior, nil)
}

// generacion lee la generación con que está escrito el objeto `num`. Los que
// viven en un flujo de objetos son siempre de la 0.
func (d *PDFDoc) generacion(num int) int {
	x, ok := d.xref[num]
	if !ok || x.enFlujo || x.offset < 0 || x.offset >= int64(len(d.buf)) {
		return 0
	}
	cabeza := d.buf[x.offset:min(int(x.offset)+40, len(d.buf))]
	campos := bytes.Fields(cabeza)
	if len(campos) < 2 {
		return 0
	}
	g, err := strconv.Atoi(string(campos[1]))
	if err != nil {
		return 0
	}
	return g
}
