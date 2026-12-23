// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Añadir y quitar ficheros adjuntos (§7.11.4).
//
// Leerlos y sacarlos ya se hacía (`pdfadjuntos.go`); esto es la otra mitad, la que
// trae cualquier lector de escritorio: adjuntar la hoja de cálculo de la que sale
// una tabla, o quitar el borrador que se quedó dentro antes de mandar el
// documento.
//
// Añadir va por ANEXO, como los metadatos y el índice: no se toca un byte de lo
// que había. Quitar, no: con un anexo el fichero seguiría en la revisión
// anterior, y quien quita un adjunto antes de mandar un documento quiere que no
// vaya. Por eso quitar reescribe el documento entero y el fichero no se copia,
// lo nombre quien lo nombre.
package pdf

import (
	"bytes"
	"fmt"
	"math"
	"mime"
	"path"
	"slices"
	"strings"
	"time"
)

// MaxAttachmentBytes acota el fichero que se adjunta. El documento entero sigue
// teniendo su propio tope (MaxPDFBytes), que es el que de verdad manda.
const MaxAttachmentBytes = 25 << 20

// errAdjuntosCifrado: el documento solo cifra sus adjuntos, con una contraseña
// propia que no se ha dado (se abrió sin ella). Un adjunto nuevo tendría que ir
// cifrado con esa clave, y quitar uno obliga a reescribir los demás, que no se
// pueden leer. Un documento protegido ENTERO sí admite cambiar sus adjuntos: lo
// nuevo va con su misma protección (pdfprotegido.go).
var errAdjuntosCifrado = &OperationFailure{
	Status:  422,
	Code:    "pdf_attachments_encrypted",
	Message: "This document's attachments are protected with their own password, so they can't be changed.",
}

// adjuntosSinClave: los adjuntos van cifrados con una clave que no se tiene.
func (d *PDFDoc) adjuntosSinClave() bool { return d.cripto != nil && d.cripto.sinClave }

// AdjuntarFicheroPDF devuelve el documento con `datos` incrustado como `nombre`
// en el árbol /EmbeddedFiles del catálogo, que es donde lo enseñan todos los
// lectores en su panel de adjuntos.
//
// En un PDF/A-3 o A-4 se escribe como esas partes piden (/AFRelationship, el
// MIME, la fecha y la lista /AF del catálogo) y sigue siéndolo. A-1 no admite
// adjuntos y A-2 solo otros PDF/A: si no cumple, deja de declararlo, que es lo
// que hace cualquier guardado que no cumple (ver ArchivalChange).
func AdjuntarFicheroPDF(doc *PDFDoc, nombre string, datos []byte, descripcion string) ([]byte, error) {
	nombre, err := comprobarAdjuntar(doc, nombre, datos)
	if err != nil {
		return nil, err
	}
	if doc, err = doc.paraAnexar(); err != nil {
		return nil, err
	}
	if doc.conservaFirmas() {
		if err := admiteAnexo(doc, anexoOtro); err != nil {
			return nil, err
		}
	}
	raizRef, ok := doc.trailer["Root"].(pdfRef)
	raiz, esDict := doc.resolver(raizRef).(pdfDict)
	if !ok || !esDict {
		return nil, fmt.Errorf("%w: el /Root no es una referencia", ErrNoIncremental)
	}
	nombres, _ := doc.resolver(raiz["Names"]).(pdfDict)
	// Sin árbol todavía, `arbol` es nil y no hay hojas.
	arbol, _ := doc.resolver(nombres["EmbeddedFiles"]).(pdfDict)
	hojas, completo := doc.hojasDelArbolDeNombres(arbol, 0)
	if !completo || len(hojas) >= maxAdjuntos {
		return nil, inputError(fmt.Sprintf("This document already has %d attachments; no more can be added.", maxAdjuntos))
	}

	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	fichaRef := escribirAdjunto(e, nombre, datos, descripcion)
	clave := claveLibre(hojas, nombre)
	hojas = append(hojas, hojaDeNombres{clave: clave, cruda: cadenaDeNombre(clave), valor: fichaRef})

	nuevosNombres := pdfDict{}
	if nombres != nil {
		nuevosNombres = copiaLlana(nombres)
	}
	nuevosNombres["EmbeddedFiles"] = arbolPlano(e, hojas)
	catalogo := copiaLlana(raiz)
	cambiados := map[int]objetoSalida{}
	doc.ponerEnSuObjeto(catalogo, "Names", nuevosNombres, cambiados)
	if doc.pdfaConAdjunto(datos, cambiados) {
		catalogo["AF"] = append(slices.Clone(arrayResuelto(doc, raiz["AF"])), fichaRef)
	}
	cambiados[raizRef.Num] = objetoSalida{valor: catalogo}
	return anexar(doc, e, cambiados)
}

// pdfaConAdjunto pone en `cambiados` lo que pide la declaración PDF/A del
// documento al llevar un fichero más, y dice si hay que asociarlo al documento
// en la /AF del catálogo, que es lo que piden A-3 y A-4. A-1, que no admite
// ninguno, y A-2, que solo admite otros PDF/A, dejan de declararse.
func (d *PDFDoc) pdfaConAdjunto(datos []byte, cambiados map[int]objetoSalida) (asociar bool) {
	dec, ok := d.declaraPDFA()
	if !ok {
		return false
	}
	if dec.parte == "1" || dec.parte == "2" && !esPDFA(datos) {
		if num, xmp, ok := d.xmpSinDeclaracionPDFA(); ok {
			cambiados[num] = xmp
		}
		return false
	}
	return dec.parte != "2"
}

// AdjuntoEnPagina dice dónde va el clip de un fichero adjunto a una página: la
// página (desde 0) y la esquina superior izquierda del clip, en puntos de la
// página. Autor, si lo hay, firma la anotación como cualquier comentario.
type AdjuntoEnPagina struct {
	Pagina int
	X, Y   float64
	Autor  string
}

// ladoDelClip es el lado del icono de un adjunto en la página, en puntos: el de
// la nota, para que los dos se vean del mismo tamaño.
const ladoDelClip = 20

// AdjuntarFicheroEnPaginaPDF adjunta `datos` a una página: una anotación
// /FileAttachment (§12.5.6.15) con el clip en el sitio, que es la herramienta
// «Adjuntar fichero» de Foxit y Acrobat. El fichero se lee, se guarda y se
// quita desde la lista de adjuntos, como los del documento, y el clip sale en
// los comentarios.
//
// Va ANEXADO y es una anotación: sobre una firma, lo que una certificación /P 3
// permite y la /P 1 y la 2 no. En un PDF/A se escribe y se declara como
// AdjuntarFicheroPDF.
func AdjuntarFicheroEnPaginaPDF(doc *PDFDoc, nombre string, datos []byte, descripcion string, donde AdjuntoEnPagina) ([]byte, error) {
	nombre, err := comprobarAdjuntar(doc, nombre, datos)
	if err != nil {
		return nil, err
	}
	if err := comprobarAdjuntarEnPagina(doc, donde); err != nil {
		return nil, err
	}
	if doc, err = doc.paraAnexar(); err != nil {
		return nil, err
	}
	num := doc.paginas[donde.Pagina].num
	nodo, ok := doc.resolver(pdfRef{Num: num}).(pdfDict)
	if num == 0 || !ok {
		return nil, fmt.Errorf("%w: no se sabe qué objeto es la página %d", ErrNoIncremental, donde.Pagina+1)
	}
	raizRef, ok := doc.trailer["Root"].(pdfRef)
	raiz, esDict := doc.resolver(raizRef).(pdfDict)
	if !ok || !esDict {
		return nil, fmt.Errorf("%w: el /Root no es una referencia", ErrNoIncremental)
	}

	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	fichaRef := escribirAdjunto(e, nombre, datos, descripcion)
	pagina := copiaLlana(nodo)
	pagina["Annots"] = append(arrayResuelto(doc, nodo["Annots"]), e.escribirClip(fichaRef, nombre, descripcion, donde))
	cambiados := map[int]objetoSalida{num: {valor: pagina}}
	if doc.pdfaConAdjunto(datos, cambiados) {
		catalogo := copiaLlana(raiz)
		catalogo["AF"] = append(slices.Clone(arrayResuelto(doc, raiz["AF"])), fichaRef)
		cambiados[raizRef.Num] = objetoSalida{valor: catalogo}
	}
	return anexar(doc, e, cambiados)
}

// comprobarAdjuntarEnPagina mira lo que es solo de adjuntar a una página: que la
// página exista, que la posición sea un número, lo que permita la certificación
// de una firma que se conserva (§12.8.2.2; con permiso para invalidarla, se
// anexa igual) y que no se pase del tope de adjuntos.
func comprobarAdjuntarEnPagina(doc *PDFDoc, donde AdjuntoEnPagina) error {
	if donde.Pagina < 0 || donde.Pagina >= doc.NumPaginas() {
		return inputError(fmt.Sprintf("Page %d does not exist; the document has %d.", donde.Pagina+1, doc.NumPaginas()))
	}
	if math.IsNaN(donde.X) || math.IsInf(donde.X, 0) || math.IsNaN(donde.Y) || math.IsInf(donde.Y, 0) {
		return inputError("The position of the attachment is not a number.")
	}
	if doc.conservaFirmas() {
		if err := admiteAnexo(doc, anexoAnotaciones); err != nil {
			return err
		}
	}
	if len(doc.AdjuntosDelDocumento()) >= maxAdjuntos {
		return inputError(fmt.Sprintf("This document already has %d attachments; no more can be added.", maxAdjuntos))
	}
	return nil
}

// escribirClip pone en el anexo la anotación de un fichero adjunto a la página,
// con su apariencia, y devuelve su referencia. La apariencia es la de la nota
// —un cuadro del color de los comentarios— con un clip blanco: un lector que
// pinte su propio icono por /Name pondrá el suyo, el de /Paperclip.
func (e *PDFEnsamblador) escribirClip(ficha pdfRef, nombre, descripcion string, donde AdjuntoEnPagina) pdfRef {
	r := [4]float64{donde.X, donde.Y - ladoDelClip, donde.X + ladoDelClip, donde.Y}
	color := [3]float64{0.231, 0.510, 0.965} // el azul de los colores de anotar
	texto := recortarMetadato(descripcion)
	if texto == "" {
		texto = nombre
	}
	anot := pdfDict{
		"Type":    pdfName("Annot"),
		"Subtype": pdfName("FileAttachment"),
		"Rect":    rectPDF(r),
		// Imprimir (4), como las notas: un clip que desaparece en papel dice que
		// el documento no lleva nada adjunto.
		"F":        int64(4),
		"FS":       ficha,
		"Name":     pdfName("Paperclip"),
		"Contents": cadenaUTF16(texto),
		"M":        pdfString(fechaPDF(time.Now())),
		"C":        colorPDF(color),
	}
	if a := recortarMetadato(donde.Autor); a != "" {
		anot["T"] = cadenaUTF16(a)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s %s rg\n", numPDF(color[0]), numPDF(color[1]), numPDF(color[2]))
	fmt.Fprintf(&b, "%s %s %s %s re f\n", numPDF(r[0]+1), numPDF(r[1]+1), numPDF(ladoDelClip-2), numPDF(ladoDelClip-2))
	dibujarClip(&b, r[0], r[1], "1 1 1")
	ap := e.reservar()
	e.cuerpos[ap-1] = objetoSalida{
		valor: pdfDict{
			"Type":     pdfName("XObject"),
			"Subtype":  pdfName("Form"),
			"BBox":     rectPDF(r),
			"FormType": int64(1),
		},
		flujo: []byte(b.String()), esFlujo: true,
	}
	anot["AP"] = pdfDict{"N": pdfRef{Num: ap}}
	ref := pdfRef{Num: e.reservar()}
	e.cuerpos[ref.Num-1] = objetoSalida{valor: anot}
	return ref
}

// dibujarClip traza un clip de papelería del color dado («r g b») dentro del
// cuadro de 20 puntos cuya esquina inferior izquierda es (x, y): tres tramos
// rectos unidos por dos curvas arriba y una abajo, como el alambre doblado.
func dibujarClip(b *strings.Builder, x, y float64, color string) {
	p := func(px, py float64) string { return numPDF(x+px) + " " + numPDF(y+py) }
	// Medio círculo de (x0, yc) a (x1, yc) por arriba (arriba=true) o por abajo,
	// con dos cuartos de Bézier. h lleva el sentido; v, hacia dónde se curva.
	arco := func(x0, x1, yc float64, arriba bool) {
		const k = 0.5523
		h := (x1 - x0) / 2
		v := math.Abs(h)
		if !arriba {
			v = -v
		}
		fmt.Fprintf(b, "%s %s %s c\n", p(x0, yc+v*k), p(x0+h-h*k, yc+v), p(x0+h, yc+v))
		fmt.Fprintf(b, "%s %s %s c\n", p(x0+h+h*k, yc+v), p(x1, yc+v*k), p(x1, yc))
	}
	b.WriteString(color + " RG 1.3 w 1 J 1 j\n")
	fmt.Fprintf(b, "%s m %s l\n", p(7.5, 6), p(7.5, 13.5))
	arco(7.5, 12.5, 13.5, true)
	fmt.Fprintf(b, "%s l\n", p(12.5, 5.5))
	arco(12.5, 5.5, 5.5, false)
	fmt.Fprintf(b, "%s l\n", p(5.5, 14))
	arco(5.5, 14.5, 14, true)
	fmt.Fprintf(b, "%s l S\n", p(14.5, 8))
}

// comprobarAdjuntar dice si se puede adjuntar a `doc` y devuelve el nombre ya
// saneado: un anexo pide el fichero de partida y la clave de sus adjuntos si
// los cifra.
func comprobarAdjuntar(doc *PDFDoc, nombre string, datos []byte) (string, error) {
	if doc == nil || len(doc.buf) == 0 {
		return "", fmt.Errorf("%w: no hay fichero de partida", ErrNoIncremental)
	}
	if doc.adjuntosSinClave() {
		return "", errAdjuntosCifrado
	}
	nombre = nombreDeAdjuntoSeguro(nombre)
	if nombre == "" {
		return "", inputError("Say the name of the file to attach.")
	}
	if len(datos) > MaxAttachmentBytes {
		return "", &OperationFailure{Status: 413, Code: "payload_too_large", Message: "The file to attach is too large."}
	}
	return nombre, nil
}

// escribirAdjunto pone en el anexo el fichero y su ficha, y devuelve la ficha.
func escribirAdjunto(e *PDFEnsamblador, nombre string, datos []byte, descripcion string) pdfRef {
	fecha := pdfString(fechaPDF(time.Now()))
	flujo := pdfRef{Num: e.reservar()}
	e.cuerpos[flujo.Num-1] = objetoSalida{
		valor: pdfDict{
			"Type":    pdfName("EmbeddedFile"),
			"Subtype": pdfName(tipoDeAdjunto(nombre)),
			"Filter":  pdfName("FlateDecode"),
			"Params":  pdfDict{"Size": int64(len(datos)), "CreationDate": fecha, "ModDate": fecha},
		},
		flujo: comprimirFlate(datos), esFlujo: true,
	}
	ficha := pdfDict{
		"Type": pdfName("Filespec"),
		"F":    cadenaDeNombre(nombre),
		"UF":   cadenaUTF16(nombre),
		"EF":   pdfDict{"F": flujo, "UF": flujo},
		// PDF/A-3 lo exige y a cualquier otro lector le da igual: «sin especificar».
		"AFRelationship": pdfName("Unspecified"),
	}
	if d := recortarMetadato(descripcion); d != "" {
		ficha["Desc"] = cadenaUTF16(d)
	}
	fichaRef := pdfRef{Num: e.reservar()}
	e.cuerpos[fichaRef.Num-1] = objetoSalida{valor: ficha}
	return fichaRef
}

// arbolPlano escribe el árbol de nombres (§7.9.6): en un nodo si son pocos, y si no en hojas.
// Las claves van ordenadas por sus bytes, como pide la norma. PDFium mira los /Limits por orden
// alfabético, que con un nombre en UTF-16 es otro: cada hoja sigue los dos (medido, 2026-12-23).
func arbolPlano(e *PDFEnsamblador, hojas []hojaDeNombres) pdfRef {
	slices.SortStableFunc(hojas, func(a, b hojaDeNombres) int { return bytes.Compare(a.cruda, b.cruda) })
	nuevo := func(nodo pdfDict) pdfRef {
		ref := pdfRef{Num: e.reservar()}
		e.cuerpos[ref.Num-1] = objetoSalida{valor: nodo}
		return ref
	}
	pares := make(pdfArray, 0, 2*len(hojas))
	for _, h := range hojas {
		pares = append(pares, h.cruda, h.valor)
	}
	if len(hojas) <= hojasDelArbol {
		return nuevo(pdfDict{"Names": pares}) // la raíz no lleva /Limits
	}
	var kids pdfArray
	desde, anterior := 0, ""
	for i, h := range hojas {
		texto := decodificarTextoPDF(h.cruda)
		if i-desde == hojasDelArbol || i > desde && texto < anterior {
			kids = append(kids, nuevo(pdfDict{"Names": pares[2*desde : 2*i], "Limits": pdfArray{hojas[desde].cruda, hojas[i-1].cruda}}))
			desde = i
		}
		anterior = texto
	}
	kids = append(kids, nuevo(pdfDict{"Names": pares[2*desde:], "Limits": pdfArray{hojas[desde].cruda, hojas[len(hojas)-1].cruda}}))
	return nuevo(pdfDict{"Kids": kids})
}

// QuitarAdjuntoPDF devuelve el documento sin el adjunto que la lista enseña con
// ese nombre y ese `cual` (AdjuntosDelDocumento). Vale para los del catálogo y
// para los clips de una página, que desaparecen con su anotación.
//
// Reescribe el documento, y si está firmado se pregunta antes: el fichero no se copia, ni su ficha, lo nombre quien lo
// nombre (la lista /AF de un PDF/A-3, otro clip que compartía el mismo fichero),
// y de la cartera se quita también como documento inicial si lo era.
func QuitarAdjuntoPDF(doc *PDFDoc, nombre string, cual int) ([]byte, error) {
	if doc == nil {
		return nil, inputError("The PDF is missing.")
	}
	if doc.adjuntosSinClave() {
		return nil, errAdjuntosCifrado
	}
	quitar, ok := doc.adjuntoListado(nombreDeAdjuntoSeguro(nombre), cual)
	if !ok {
		return nil, &OperationFailure{Status: 404, Code: "not_found", Message: "This document has no such attachment."}
	}
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: quitar un adjunto reescribe el documento", ErrInvalidaFirmas)
	}

	e := NuevoEnsambladorPDF()
	e.excluidos = map[origenObj]bool{}
	for _, num := range []int{quitar.flujo, quitar.ficha, quitar.anotacion} {
		if num > 0 {
			e.excluidos[origenObj{doc: doc, num: num}] = true
		}
	}
	for i := range doc.NumPaginas() {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
	}
	e.ConservarFormulario(doc)
	if e.extrasCatalogo == nil {
		e.extrasCatalogo = pdfDict{}
	}
	raiz, _ := doc.resolver(doc.trailer["Root"]).(pdfDict)
	quitadas, err := e.nombresSinAdjunto(doc, raiz, quitar.flujo)
	if err != nil {
		return nil, err
	}
	e.carteraSinInicial(doc, raiz, quitadas)
	return e.Bytes()
}

// adjuntoListado es el adjunto que la lista enseña con ese nombre y ese `cual`.
func (d *PDFDoc) adjuntoListado(nombre string, cual int) (filespec, bool) {
	var quitar filespec
	encontrado := false
	d.recorrerAdjuntos(func(e filespec, a Adjunto, _ *pdfStream) bool {
		if a.Nombre == nombre && a.Cual == cual {
			quitar, encontrado = e, true
		}
		return !encontrado
	})
	return quitar, encontrado && quitar.flujo > 0
}

// nombresSinAdjunto copia el /Names del catálogo sin las hojas de /EmbeddedFiles
// que apuntan al fichero `flujo`, y devuelve sus claves. Sin nada dentro, /Names
// se quita.
func (e *PDFEnsamblador) nombresSinAdjunto(doc *PDFDoc, raiz pdfDict, flujo int) ([]pdfString, error) {
	nombres, ok := doc.resolver(raiz["Names"]).(pdfDict)
	if !ok {
		return nil, nil
	}
	copia := pdfDict{}
	for _, k := range clavesOrdenadas(nombres) {
		if k != "EmbeddedFiles" {
			copia[k] = e.copiarValor(doc, nombres[k])
		}
	}
	var quitadas []pdfString
	if arbol, ok := doc.resolver(nombres["EmbeddedFiles"]).(pdfDict); ok {
		hojas, completo := doc.hojasDelArbolDeNombres(arbol, 0)
		if !completo {
			return nil, inputError(fmt.Sprintf("This document has more than %d attachments; they cannot be changed here.", maxAdjuntos))
		}
		pares := make(pdfArray, 0, 2*len(hojas))
		for _, h := range hojas {
			if doc.flujoDeLaFicha(h.valor) == flujo {
				quitadas = append(quitadas, h.cruda)
				continue
			}
			pares = append(pares, h.cruda, e.copiarValor(doc, h.valor))
		}
		if len(pares) > 0 {
			copia["EmbeddedFiles"] = pdfDict{"Names": pares}
		}
	}
	if len(copia) > 0 {
		e.extrasCatalogo["Names"] = copia
	} else {
		e.extrasCatalogo["Names"] = pdfNull{}
	}
	return quitadas, nil
}

// carteraSinInicial: el documento inicial de una cartera (/Collection /D) se
// nombra por su clave en el árbol, y si es uno de los que se quitan, la cartera se
// abre sin uno marcado.
func (e *PDFEnsamblador) carteraSinInicial(doc *PDFDoc, raiz pdfDict, quitadas []pdfString) {
	col, ok := doc.resolver(raiz["Collection"]).(pdfDict)
	if !ok {
		return
	}
	inicial, _ := doc.resolver(col["D"]).(pdfString)
	if !slices.ContainsFunc(quitadas, func(c pdfString) bool { return bytes.Equal(c, inicial) }) {
		return
	}
	copia := pdfDict{}
	for _, k := range clavesOrdenadas(col) {
		if k != "D" {
			copia[k] = e.copiarValor(doc, col[k])
		}
	}
	e.extrasCatalogo["Collection"] = copia
}

// flujoDeLaFicha es el número del objeto del fichero de un /Filespec, o -1.
func (d *PDFDoc) flujoDeLaFicha(ficha pdfObj) int {
	spec, _ := d.resolver(ficha).(pdfDict)
	ef, _ := d.resolver(spec["EF"]).(pdfDict)
	_, num := d.flujoDelAdjunto(ef)
	return num
}

// claveLibre es la clave con que el fichero entra en el árbol: su nombre, o el
// nombre con « (2)», « (3)»… si ya hay otro que se llama así. La clave no es el
// nombre del fichero —ese va en /UF—, pero un árbol con dos claves iguales no se
// puede consultar.
func claveLibre(hojas []hojaDeNombres, nombre string) string {
	usada := func(c string) bool {
		return slices.ContainsFunc(hojas, func(h hojaDeNombres) bool { return h.clave == c })
	}
	clave := nombre
	for n := 2; usada(clave); n++ {
		clave = fmt.Sprintf("%s (%d)", nombre, n)
	}
	return clave
}

// cadenaDeNombre escribe un nombre en ASCII tal cual y, si no lo es, en UTF-16:
// /F es la forma heredada, que los lectores viejos leen byte a byte.
func cadenaDeNombre(s string) pdfString {
	for _, r := range s {
		if r < 0x20 || r > 0x7e {
			return cadenaUTF16(s)
		}
	}
	return pdfString(s)
}

// tipoDeAdjunto es el MIME que se declara, por la extensión. PDF/A-3 exige uno, y
// si no se sabe cuál es, el genérico.
func tipoDeAdjunto(nombre string) string {
	tipo := mime.TypeByExtension(strings.ToLower(path.Ext(nombre)))
	if t, _, err := mime.ParseMediaType(tipo); err == nil && t != "" {
		return t
	}
	return "application/octet-stream"
}

// esPDFA dice si un fichero es un PDF que declara PDF/A: lo único que un PDF/A-2
// admite dentro (6.8).
func esPDFA(datos []byte) bool {
	doc, err := LeerPDF(datos)
	return err == nil && doc.DeclaraPDFA() != ""
}
