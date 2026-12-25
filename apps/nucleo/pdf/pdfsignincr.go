// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Firma en cadena por ACTUALIZACIÓN INCREMENTAL (§7.5.6).
//
// El camino de pdfsign.go reescribe el fichero entero, y eso invalida cualquier
// firma anterior: su /ByteRange apunta a unos bytes que ya no están donde
// estaban. Para que dos personas firmen el mismo contrato hace falta lo
// contrario — NO TOCAR NI UN BYTE de lo que ya hay y añadir al final:
//
//	[fichero original tal cual] [objetos nuevos] [xref nueva con /Prev] [%%EOF]
//
// La firma anterior sigue resumiendo exactamente el mismo rango, así que sigue
// verificando; la nueva cubre todo el fichero resultante. Un lector aplica las
// actualizaciones en orden y ve el documento con las dos.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"sort"
	"strconv"
)

// ErrNoIncremental explica por qué un documento concreto no se puede firmar sin
// reescribirlo. Quien llama puede caer a FirmarConCertificadoPDF sabiendo lo que
// eso implica (se pierden las firmas anteriores), pero la decisión es suya.
var ErrNoIncremental = errors.New("pdf: este documento no admite firma incremental")

// ErrCertificarFirmado: certificar (Bloquear) solo vale en la PRIMERA firma. No
// envuelve ErrNoIncremental a propósito: caer a reescribir el fichero borraría las
// firmas que ya tiene, que es justo lo que no se quiere.
var ErrCertificarFirmado = errors.New("pdf: solo la primera firma puede certificar el documento")

// FirmarIncrementalPDF firma anexando, sin tocar los bytes originales.
//
// Es el camino correcto cuando el documento YA lleva una firma. Sobre un
// documento sin firmar hace lo mismo que FirmarConCertificadoPDF, solo que el
// fichero crece en vez de reescribirse.
func FirmarIncrementalPDF(doc *PDFDoc, opts OpcionesFirma) ([]byte, error) {
	opts, err := doc.conCopias(opts)
	if err != nil {
		return nil, err
	}
	if err := admiteIncremental(doc, opts); err != nil {
		return nil, err
	}
	cadena, clave, err := cargarIdentidadDe(opts)
	if err != nil {
		return nil, err
	}
	opts = conValoresPorDefecto(opts, cadena[0])
	if opts, err = conSelloSiLoExige(doc, opts, cadena); err != nil {
		return nil, err
	}
	h, err := huecoIncremental(doc, opts)
	if err != nil {
		return nil, err
	}
	cms, err := construirCMS(h.resumen(), cadena, clave, opts.Sello)
	if err != nil {
		return nil, err
	}
	return h.incrustar(cms)
}

// admiteIncremental dice, ANTES de tocar nada, si el documento se puede firmar
// anexando. Quien llama cae a reescribirlo sabiendo lo que eso implica.
func admiteIncremental(doc *PDFDoc, opts OpcionesFirma) error {
	if doc == nil || len(doc.buf) == 0 {
		return fmt.Errorf("%w: no hay fichero de partida", ErrNoIncremental)
	}
	// Cifrado: los objetos nuevos se cifran con la clave del documento, y el
	// /Contents de la firma no (§7.6.2; escribirObjetoPDF). Sin la clave —un
	// documento que solo cifra sus adjuntos y se abrió sin su contraseña— van en
	// claro, que es como su /Encrypt pide las cadenas y los flujos.
	if !doc.anexoCifrable() {
		return fmt.Errorf("%w: está cifrado", ErrNoIncremental)
	}
	// Un fichero cuya xref hubo que reconstruir barriendo (pdfrepair.go) no tiene
	// una xref anterior a la que encadenar: el /Prev apuntaría a basura.
	if doc.reparado {
		return fmt.Errorf("%w: la tabla de referencias estaba rota", ErrNoIncremental)
	}
	// Uno que se lee tolerando su índice —un tráiler sin cerrar, un flujo de
	// objetos que no mide lo que dice— sí la tiene, pero por ella un validador
	// estricto no llega a la firma (estructuraSana). Sin firmas que conservar, se
	// reescribe.
	if doc.indiceQueReescribir() {
		return fmt.Errorf("%w: el índice del fichero está dañado", ErrNoIncremental)
	}
	raiz, ok := doc.trailer["Root"].(pdfRef)
	if !ok {
		return fmt.Errorf("%w: el /Root no es una referencia", ErrNoIncremental)
	}
	// El anexo reescribe la página y el catálogo con la generación 0. Si alguno
	// es de otra (un fichero ya actualizado que reutilizó números), las
	// referencias «N 1 R» que los nombran quedarían colgando y el resultado no lo
	// abre nadie: medido con el issue-149 de qpdf, que Poppler rechazaba entero.
	if doc.generacion(raiz.Num) != 0 {
		return fmt.Errorf("%w: el catálogo es de una generación distinta de 0", ErrNoIncremental)
	}
	if opts.Bloquear && len(doc.camposDeFirma()) > 0 {
		return ErrCertificarFirmado
	}
	if err := doc.firmaAdmitida(opts); err != nil {
		return err
	}
	// La firma en un campo que ya existe no toca la página: su widget ya está en
	// ella. Lo que reescribe lo comprueba campoParaFirmar.
	if opts.Campo != "" {
		return nil
	}
	if opts.Pagina < 0 || opts.Pagina >= doc.NumPaginas() {
		return fmt.Errorf("pdf: la página %d no existe", opts.Pagina+1)
	}
	for _, l := range append([]lugarDeFirma{{pagina: opts.Pagina}}, opts.copias...) {
		num := doc.paginas[l.pagina].num
		if num == 0 {
			return fmt.Errorf("%w: no se sabe qué objeto es la página", ErrNoIncremental)
		}
		if doc.generacion(num) != 0 {
			return fmt.Errorf("%w: la página es de una generación distinta de 0", ErrNoIncremental)
		}
	}
	return nil
}

// firmaAdmitida: lo que la certificación del documento deja firmar sin romperse.
// Con /P 1, nada. Con /P 2 o /P 3, firmar en un campo que ya estuviera o sin
// recuadro: una firma visible en un campo nuevo puede tapar lo certificado, y el
// verificador la juzga un cambio del documento (firmaQueTapa). Romper la
// certificación se pregunta antes (ErrInvalidaFirmas), como cualquier otro cambio
// que invalida una firma. Con permiso se anexa igual: las firmas siguen ahí, y la
// de certificación dice que se cambió el documento.
//
// Las copias del dibujo en otras páginas no son una firma: quien valide las anteriores
// las verá como un cambio, aunque no certifiquen.
func (d *PDFDoc) firmaAdmitida(opts OpcionesFirma) error {
	if d.invalidarFirmas {
		return nil
	}
	nueva := opts.Campo == "" && opts.visible()
	for _, c := range d.camposDeFirma() {
		switch p := d.permisoDocMDP(c); {
		case p == 1:
			return fmt.Errorf("%w: una firma de certificación no admite más firmas", ErrInvalidaFirmas)
		case p > 1 && nueva:
			return fmt.Errorf("%w: tras una firma de certificación, una firma con recuadro nuevo se juzga un cambio; "+
				"fírmese en un campo de firma del documento o sin recuadro", ErrInvalidaFirmas)
		case len(opts.copias) > 0:
			return fmt.Errorf("%w: repetir el dibujo en otras páginas cambia lo que ya se firmó", ErrInvalidaFirmas)
		}
	}
	return nil
}

// huecoIncremental anexa la firma con su hueco sin tocar un byte de lo que había.
func huecoIncremental(doc *PDFDoc, opts OpcionesFirma) (conHueco, error) {
	// El campo primero: su /SV puede pedir certificar, y eso admiteIncremental lo
	// tiene que ver.
	opts, err := doc.conCampo(opts)
	if err != nil {
		return conHueco{}, err
	}
	if err := admiteIncremental(doc, opts); err != nil {
		return conHueco{}, err
	}
	var pag PDFPagina
	if opts.campo == nil {
		pag = doc.paginas[opts.Pagina]
	}
	raizRef, _ := doc.trailer["Root"].(pdfRef)
	raiz, ok := doc.resolver(raizRef).(pdfDict)
	if !ok {
		return conHueco{}, fmt.Errorf("%w: el catálogo no se pudo leer", ErrNoIncremental)
	}
	xrefAnterior, err := offsetDelUltimoXref(doc.buf)
	if err != nil {
		return conHueco{}, err
	}

	base := len(doc.buf)
	sinFirmar, err := anexarFirma(doc, opts, pag, raizRef, raiz, xrefAnterior)
	if err != nil {
		return conHueco{}, err
	}
	// Se busca SOLO dentro del anexo. Delante hay firmas anteriores con su propio
	// /ByteRange y su propio /Contents, y localizar «el primero del fichero»
	// sobrescribiría la firma del primer firmante con los datos de la segunda:
	// exactamente el estropicio que esta función existe para evitar.
	inicio, fin, err := localizarHueco(sinFirmar[base:])
	if err != nil {
		return conHueco{}, err
	}
	inicio, fin = inicio+base, fin+base
	if err := escribirByteRangeDeRelleno(sinFirmar[base:inicio], [4]int{0, inicio, fin, len(sinFirmar) - fin}); err != nil {
		return conHueco{}, err
	}
	return conHueco{datos: sinFirmar, inicio: inicio, fin: fin, kekMAC: doc.cripto.kekMAC()}, nil
}

// anexarFirma escribe el bloque incremental completo detrás del original.
func anexarFirma(doc *PDFDoc, opts OpcionesFirma, pag PDFPagina,
	raizRef pdfRef, raiz pdfDict, xrefAnterior int,
) ([]byte, error) {
	siguiente := doc.maxObjeto() + 1
	nuevos := map[int]objetoSalida{}
	reservar := func() int { n := siguiente; siguiente++; return n }

	numSig := reservar()
	sig := dictDeFirma(opts)
	if ref := referenciaDeCerrojo(opts, raizRef); ref != nil {
		sig["Reference"] = append(arrayResuelto(doc, sig["Reference"]), ref)
	}
	nuevos[numSig] = objetoSalida{valor: sig}

	// O el campo que ya traía el documento, o uno nuevo en la página.
	numCampo := 0
	if opts.campo != nil {
		firmarEnSuCampo(opts, nuevos, numSig, reservar)
	} else {
		var err error
		if numCampo, err = campoDeFirmaNuevo(doc, opts, pag, nuevos, numSig, reservar); err != nil {
			return nil, err
		}
	}

	// Y el catálogo, con el campo nuevo colgando de su /AcroForm.
	catalogo := copiaLlana(raiz)
	catalogo["AcroForm"] = acroFormAmpliado(doc, raiz, numCampo)
	if opts.Bloquear {
		// Sin /Perms en el catálogo el /DocMDP de la firma no lo mira ningún
		// lector: el documento salía «bloqueado» solo en el nombre de la casilla.
		catalogo["Perms"] = pdfDict{"DocMDP": pdfRef{Num: numSig}}
	}
	nuevos[raizRef.Num] = objetoSalida{valor: catalogo}

	// En un documento con código de integridad, el de esta revisión va dentro de
	// la firma (pdfmac.go): el tráiler lo dice y nombra la firma.
	var extras pdfDict
	if doc.cripto.kekMAC() != nil {
		extras = pdfDict{"AuthCode": authCodeEnFirma(numSig)}
	}
	return escribirAnexo(doc, nuevos, siguiente, raizRef, xrefAnterior, extras)
}

// campoDeFirmaNuevo añade un campo de firma con su widget en la página y la
// página con él en su /Annots. Devuelve el número del campo.
func campoDeFirmaNuevo(doc *PDFDoc, opts OpcionesFirma, pag PDFPagina, nuevos map[int]objetoSalida,
	numSig int, reservar func() int,
) (int, error) {
	numCampo, nombre := reservar(), nombreDeCampoLibre(doc)
	campo := pdfDict{
		"Type":    pdfName("Annot"),
		"Subtype": pdfName("Widget"),
		"FT":      pdfName("Sig"),
		"T":       cadenaUTF16(nombre),
		"V":       pdfRef{Num: numSig},
		"F":       int64(4),
		"P":       pdfRef{Num: pag.num},
		"Rect":    rectPDF(opts.Rect),
	}
	poner := func(num int, o objetoSalida) { nuevos[num] = o }
	dibujos := dibujosDeFirma{reservar: reservar, poner: poner, letra: escritorEnAnexo{nuevos, reservar}}
	if opts.visible() {
		campo["AP"] = pdfDict{"N": dibujos.de(opts, pag.Rotacion)}
		if pag.Rotacion != 0 {
			campo["MK"] = pdfDict{"R": int64(pag.Rotacion)}
		}
	} else {
		campo["Rect"] = pdfArray{0.0, 0.0, 0.0, 0.0}
		numAp := reservar()
		nuevos[numAp] = aparienciaVacia()
		campo["AP"] = pdfDict{"N": pdfRef{Num: numAp}}
	}
	nuevos[numCampo] = objetoSalida{valor: campo}
	porPagina := map[int][]int{pag.num: {numCampo}}
	for _, l := range opts.copias {
		c, p := opts.en(l), doc.paginas[l.pagina]
		if porPagina[p.num] != nil {
			continue // la misma hoja puesta dos veces en el documento: ya lo lleva
		}
		num := reservar()
		poner(num, objetoSalida{valor: copiaDeFirma(c, nombre, dibujos.de(c, p.Rotacion))})
		porPagina[p.num] = []int{num}
	}
	// La página se reescribe ENTERA con su /Annots ampliado. Es el objeto tal
	// cual está en el fichero, no el efectivo con los atributos heredados: copiar
	// esos aquí los congelaría, y si un día cambia el nodo /Pages la página
	// dejaría de seguirle.
	return numCampo, doc.enSusPaginas(porPagina, nuevos)
}

// escribirAnexo serializa los objetos nuevos y la xref que los indexa.
func escribirAnexo(doc *PDFDoc, nuevos map[int]objetoSalida, siguiente int,
	raizRef pdfRef, xrefAnterior int, extrasTrailer pdfDict,
) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write(doc.buf)
	// Un %%EOF sin salto detrás deja el primer «N 0 obj» pegado a él.
	if n := buf.Len(); n > 0 && buf.Bytes()[n-1] != '\n' {
		buf.WriteByte('\n')
	}

	// Lo anexado a un documento protegido va con su misma protección
	// (pdfprotegido.go).
	cif, ok := doc.cifradorDelAnexo()
	if !ok {
		return nil, fmt.Errorf("%w: está cifrado y no se tiene su clave", ErrNoIncremental)
	}
	cif.xmpEnClaroAlAnexar(doc, nuevos[raizRef.Num].valor)

	enTabla := xrefEsTablaClasica(doc.buf, xrefAnterior)
	numXref := 0
	if !enTabla {
		// El propio flujo de xref es un objeto, y se indexa a sí mismo.
		numXref = siguiente
		siguiente++
	}

	nums := make([]int, 0, len(nuevos)+1)
	for n := range nuevos {
		nums = append(nums, n)
	}
	if numXref != 0 {
		nums = append(nums, numXref)
	}
	sort.Ints(nums)

	offsets := make(map[int]int, len(nums))
	for _, n := range nums {
		if n == numXref {
			continue // se escribe al final, cuando ya sabe dónde cae
		}
		offsets[n] = buf.Len()
		buf.WriteString(strconv.Itoa(n) + " 0 obj\n")
		buf.Write(serializarCon(cif, n, nuevos[n]))
		buf.WriteString("\nendobj\n")
	}

	inicioXref := buf.Len()
	trailer := pdfDict{
		"Size": int64(siguiente),
		"Root": raizRef,
		"Prev": int64(xrefAnterior),
	}
	if id, ok := doc.trailer["ID"]; ok {
		trailer["ID"] = id
	}
	// El /Encrypt es el mismo: lo anexado se cifró con su clave.
	if cifrado, ok := doc.trailer["Encrypt"]; ok {
		trailer["Encrypt"] = cifrado
	}
	// El /Info vive en el TRAILER y no en el catálogo, así que un anexo que
	// cambie los metadatos tiene que reescribirlo aquí. Se arrastra el que
	// hubiera para no perderlo cuando el anexo va de otra cosa.
	if info, ok := doc.trailer["Info"]; ok {
		trailer["Info"] = info
	}
	for k, v := range extrasTrailer {
		trailer[k] = v
	}
	kek := cif.codigoDeIntegridad(trailer)
	if enTabla {
		escribirXrefClasica(&buf, nums, offsets, trailer)
	} else {
		offsets[numXref] = inicioXref
		escribirXrefEnFlujo(&buf, numXref, nums, offsets, nil, trailer)
	}
	buf.WriteString("startxref\n" + strconv.Itoa(inicioXref) + "\n%%EOF\n")
	if err := sellarMAC(buf.Bytes(), kek); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// escribirXrefClasica emite la tabla y el trailer, agrupando los números
// consecutivos en subsecciones como manda §7.5.4.
func escribirXrefClasica(buf *bytes.Buffer, nums []int, offsets map[int]int, trailer pdfDict) {
	buf.WriteString("xref\n")
	for i := 0; i < len(nums); {
		j := i + 1
		for j < len(nums) && nums[j] == nums[j-1]+1 {
			j++
		}
		buf.WriteString(strconv.Itoa(nums[i]) + " " + strconv.Itoa(j-i) + "\n")
		for _, n := range nums[i:j] {
			buf.WriteString(pad10(offsets[n]) + " 00000 n \n")
		}
		i = j
	}
	buf.WriteString("trailer\n" + string(serializarObjetoPDF(trailer)) + "\n")
}

// escribirXrefEnFlujo emite la misma información como /Type /XRef (§7.5.8), que
// es lo que toca cuando el fichero original ya usa flujos de referencias: un
// lector que solo entiende ese formato no sabría leer una tabla clásica. Lo usa
// también la escritura compacta (pdfcompactar.go), con los objetos que van en un
// flujo de objetos en enFlujo.
//
// Las filas van sin comprimir mientras son pocas, que es lo que trae un anexo:
// /Filter es opcional y son unas decenas de bytes. Las de un documento entero,
// con el filtro y la predicción PNG «arriba», que deja en ceros casi todo lo que
// se repite de una fila a la siguiente.
func escribirXrefEnFlujo(buf *bytes.Buffer, numXref int, nums []int, offsets map[int]int, enFlujo map[int][2]int, trailer pdfDict) {
	var indice pdfArray
	var filas bytes.Buffer
	for i := 0; i < len(nums); {
		j := i + 1
		for j < len(nums) && nums[j] == nums[j-1]+1 {
			j++
		}
		indice = append(indice, int64(nums[i]), int64(j-i))
		for _, n := range nums[i:j] {
			fila := filaXref(n, offsets, enFlujo)
			filas.Write(fila[:])
		}
		i = j
	}
	dict := pdfDict{
		"Type":  pdfName("XRef"),
		"W":     pdfArray{int64(1), int64(4), int64(2)},
		"Index": indice,
	}
	maps.Copy(dict, trailer)
	datos := filas.Bytes()
	if len(datos) > maxFilasXrefEnClaro {
		ancho := len(filaXref(0, nil, nil))
		datos = comprimirFlateAlMaximo(predecirArriba(datos, ancho))
		dict["Filter"] = pdfName("FlateDecode")
		dict["DecodeParms"] = pdfDict{"Predictor": int64(12), "Columns": int64(ancho)}
	}
	buf.WriteString(strconv.Itoa(numXref) + " 0 obj\n")
	buf.Write(serializarSinCifrar(objetoSalida{valor: dict, flujo: datos, esFlujo: true}))
	buf.WriteString("\nendobj\n")
}

// maxFilasXrefEnClaro son los bytes de filas que se escriben sin comprimir.
const maxFilasXrefEnClaro = 1024

// filaXref es la fila de un objeto con los anchos /W [1 4 2] (§7.5.8.3): de tipo
// 0 el objeto 0, que encabeza la lista de libres; de tipo 2 el que va en un flujo
// de objetos, con el número de ese flujo y su posición en él; de tipo 1 el
// suelto, con su offset.
func filaXref(n int, offsets map[int]int, enFlujo map[int][2]int) [7]byte {
	tipo, a, b := byte(1), offsets[n], 0
	if n == 0 {
		tipo, a, b = 0, 0, 0xFFFF
	} else if f, ok := enFlujo[n]; ok {
		tipo, a, b = 2, f[0], f[1]
	}
	// Máscara explícita: el offset cabe de sobra en 4 bytes (el fichero no llega
	// a 4 GiB), pero sin ella el análisis lee un int truncándose.
	return [7]byte{
		tipo,
		byte((a >> 24) & 0xFF), byte((a >> 16) & 0xFF), byte((a >> 8) & 0xFF), byte(a & 0xFF),
		byte((b >> 8) & 0xFF), byte(b & 0xFF),
	}
}

// predecirArriba aplica la predicción PNG «arriba» (tipo 2) a filas de `ancho`
// bytes: cada byte pasa a ser su diferencia con el de la fila anterior.
func predecirArriba(datos []byte, ancho int) []byte {
	out := make([]byte, 0, len(datos)+len(datos)/ancho)
	anterior := make([]byte, ancho)
	for i := 0; i+ancho <= len(datos); i += ancho {
		out = append(out, 2)
		for k, c := range datos[i : i+ancho] {
			out = append(out, c-anterior[k])
		}
		copy(anterior, datos[i:i+ancho])
	}
	return out
}

// serializarSinCifrar escribe un objeto sin pasar por el cifrador: el flujo de
// referencias cruzadas, que nunca va cifrado (§7.6.2).
func serializarSinCifrar(obj objetoSalida) []byte {
	return serializarCon(nil, 0, obj)
}

// maxObjeto devuelve el número de objeto más alto que usa el fichero. Se mira
// también la xref y no solo /Size porque un /Size corto (lo escriben algunos
// generadores) haría que el anexo pisara objetos existentes. Y los flujos de xref, que
// algunos ni cuentan ni indexan: con su mismo número, pypdf lee el flujo viejo en vez del
// objeto nuevo.
func (d *PDFDoc) maxObjeto() int {
	mayor := d.mayorFlujoXref
	if n, ok := comoEntero(d.resolver(d.trailer["Size"])); ok && int(n) > 0 {
		mayor = max(mayor, int(n)-1)
	}
	for n := range d.xref {
		if n > mayor {
			mayor = n
		}
	}
	for n := range d.objs {
		if n > mayor {
			mayor = n
		}
	}
	return mayor
}

// offsetDelUltimoXref lee el `startxref` final, que es de donde cuelga toda la
// cadena de actualizaciones anteriores. Se busca en la misma ventana que al leer
// (cargarXref): con otra, un fichero con basura detrás del %%EOF se abriría sin
// reparar y luego no se podría guardar, o el anexo encadenaría a una tabla que
// no es la que se ve.
func offsetDelUltimoXref(buf []byte) (int, error) {
	cola := buf
	if len(cola) > ventanaStartxref {
		cola = cola[len(cola)-ventanaStartxref:]
	}
	i := bytes.LastIndex(cola, []byte("startxref"))
	if i < 0 {
		return 0, fmt.Errorf("%w: no hay startxref al final", ErrNoIncremental)
	}
	campo := bytes.TrimLeft(cola[i+len("startxref"):], " \r\n\t")
	fin := 0
	for fin < len(campo) && campo[fin] >= '0' && campo[fin] <= '9' {
		fin++
	}
	off, err := strconv.Atoi(string(campo[:fin]))
	if err != nil || off <= 0 || off >= len(buf) {
		return 0, fmt.Errorf("%w: el startxref final no apunta a ningún sitio", ErrNoIncremental)
	}
	return off, nil
}

// xrefEsTablaClasica mira si en ese offset empieza la palabra `xref` (tabla) o
// un objeto (flujo de referencias).
func xrefEsTablaClasica(buf []byte, off int) bool {
	resto := bytes.TrimLeft(buf[off:], " \r\n\t")
	return bytes.HasPrefix(resto, []byte("xref"))
}

// copiaLlana duplica el primer nivel del diccionario. Basta: lo que hay debajo
// no se toca, y las referencias siguen apuntando a los objetos originales.
func copiaLlana(d pdfDict) pdfDict {
	out := make(pdfDict, len(d)+1)
	maps.Copy(out, d)
	return out
}

// arrayResuelto devuelve el array al que apunta el valor, ya sea directo o por
// referencia. Vacío si no hay ninguno.
func arrayResuelto(doc *PDFDoc, v pdfObj) pdfArray {
	arr, _ := doc.resolver(v).(pdfArray)
	return append(pdfArray{}, arr...)
}

// acroFormAmpliado devuelve el /AcroForm del documento con el campo nuevo
// añadido a /Fields, conservando lo que ya hubiera: un formulario existente con
// sus campos NO se puede sustituir por uno con solo la firma.
//
// Con numCampo a cero la firma va en un campo que ya estaba: solo cambia /SigFlags.
func acroFormAmpliado(doc *PDFDoc, raiz pdfDict, numCampo int) pdfDict {
	var out pdfDict
	if ya, ok := doc.resolver(raiz["AcroForm"]).(pdfDict); ok {
		out = copiaLlana(ya)
	} else {
		out = pdfDict{}
	}
	if numCampo > 0 {
		out["Fields"] = append(arrayResuelto(doc, out["Fields"]), pdfRef{Num: numCampo})
	}
	// /SigFlags 3 = hay firmas y el fichero no se puede guardar de forma que las
	// invalide. Se fuerza a 3 aunque ya trajera otro valor: a partir de aquí el
	// documento SÍ tiene firma.
	out["SigFlags"] = int64(3)
	return out
}

// nombreDeCampoLibre evita chocar con el nombre de una firma anterior: dos
// campos con el mismo /T son el MISMO campo para un lector, así que la segunda
// firma se leería como una versión de la primera.
//
// Sin punto: el punto separa los nombres de una jerarquía de campos, y un nombre
// parcial no puede llevarlo (§12.7.3.2). Con él —«Sytue.Firma1», hasta el
// 2026-12-13— pyHanko daba por no permitido el cambio que añade la firma, y la
// anterior salía como modificada.
func nombreDeCampoLibre(doc *PDFDoc) string {
	usados := map[string]bool{}
	for _, f := range doc.FirmasDelDocumento() {
		usados[f.Campo] = true
	}
	for i := 1; ; i++ {
		n := nombreDeFirma + strconv.Itoa(i)
		if !usados[n] {
			return n
		}
	}
}
