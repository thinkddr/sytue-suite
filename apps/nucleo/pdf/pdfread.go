// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Lector de PDF clean-room, solo con la biblioteca estándar. Es la otra mitad de
// `export_pdf.go`: aquel ESCRIBE un PDF y este LEE uno ajeno, que es la parte
// cara — un fichero de fuera usa todo lo que la especificación permite y no solo
// lo que uno decidió emitir.
//
// Sirve de base a Sytue PDF (antiguo §5 del roadmap). Aquí está la CAPA ESTRUCTURAL: el
// árbol de objetos, las dos formas de tabla de referencias cruzadas, los flujos
// comprimidos y el árbol de páginas. El render fiel se apoya en esto y vive en
// `pdfrender.go`; el descifrado, en `pdfcrypt.go`; la recuperación de un fichero
// con el índice roto, en `pdfrepair.go`.
//
// Sin dependencias nuevas: la biblioteca estándar cubre todos los filtros de
// propósito general (`compress/zlib` para FlateDecode, y LZW, ASCII85, ASCIIHex y
// RunLength escritos aquí). Nada de PDF.js (AGPL) ni binarios externos, por el
// invariante clean-room de la casa.
//
// LO QUE NO HACE, dicho aquí para que nadie lo descubra tarde: los filtros de
// imagen **JBIG2 y JPEG 2000** —CCITT sí, en `pdfccitt.go`—. Y de las
// actualizaciones incrementales solo se lee la xref más reciente, salvo cuando
// hay que reconstruirla: ahí gana la definición que esté más abajo en el fichero.
//
// Esta lista se queda obsoleta en cuanto alguien entrega una de esas piezas, y un
// comentario que MIENTE es peor que ninguno porque se cree. Ya pasó: durante unas
// horas este bloque siguió diciendo que el cifrado y el CCITT no estaban.
package pdf

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/andybalholm/brotli"
)

// MaxPDFBytes es el tamaño máximo de un PDF que procesa CertiPDF. Se mantiene
// separado de MaxImportBytes: un PDF grande se abre sin descomprimir todo su
// contenido, mientras que un documento ofimático se convierte entero en
// memoria. Cien MiB cubren manuales y expedientes escaneados habituales sin
// aceptar cargas sin cota.
const MaxPDFBytes = 100 << 20

// Errores del lector, para que quien llame distinga «no es un PDF» de «es un PDF
// que aún no sabemos leer», que llevan a mensajes de UI distintos.
var (
	ErrPDFNoEsPDF     = errors.New("pdf: el fichero no empieza por %PDF-")
	ErrPDFCifrado     = errors.New("pdf: el documento está cifrado (/Encrypt) y no se puede leer")
	ErrPDFCorrupto    = errors.New("pdf: estructura ilegible")
	ErrPDFNoSoportado = errors.New("pdf: función de la especificación aún no soportada")
)

// --- Modelo de objetos -------------------------------------------------------

// Los ocho tipos del modelo de datos de PDF (§7.3). Se representan con tipos de
// Go corrientes para que el código que los consuma no necesite envoltorios.
type (
	pdfNull   struct{}
	pdfName   string   // /Nombre
	pdfString []byte   // (literal) o <hex>; ya decodificado
	pdfArray  []pdfObj // [ ... ]
	pdfDict   map[pdfName]pdfObj
	pdfObj    any // null | bool | int64 | float64 | pdfString | pdfName | pdfArray | pdfDict | pdfRef | *pdfStream
)

// pdfRef es una referencia indirecta «n g R». Se resuelve contra la xref.
type pdfRef struct{ Num, Gen int }

// pdfStream es un diccionario con datos crudos detrás. Los datos se descomprimen
// bajo demanda, no al parsear: un PDF de mil páginas no debe descomprimirlas
// todas para responder «¿cuántas páginas tiene?».
type pdfStream struct {
	Dict pdfDict
	Raw  []byte
	// Num y Gen identifican el objeto que contiene el flujo. Hacen falta para
	// descifrarlo: en PDF cada objeto se cifra con una clave derivada de SU
	// número, así que un flujo desligado de su número no se puede abrir.
	Num, Gen int
	// sinCifrar marca los flujos que nunca van cifrados aunque el documento lo
	// esté: la propia tabla de referencias cruzadas es el caso.
	sinCifrar bool
}

// --- Documento ---------------------------------------------------------------

// PDFDoc es un PDF abierto: el índice de objetos ya resuelto y el árbol de
// páginas aplanado.
//
//nolint:revive // Preserve the existing public PDF model used by backend compatibility aliases.
type PDFDoc struct {
	buf     []byte
	objs    map[int]pdfObj // número de objeto → objeto (perezoso: se llena al resolver)
	xref    map[int]xrefEntrada
	trailer pdfDict
	paginas []PDFPagina
	cripto  *criptoPDF // nil si el documento no está cifrado; ver pdfcrypt.go
	// La huella de los recursos SVG se calcula una vez sobre el fichero original,
	// inmutable: repetirla por página volvería a recorrer hasta 100 MiB cada vez.
	huellaSVG     string
	huellaSVGOnce sync.Once
	// reparado marca que la tabla de referencias estaba rota y hubo que
	// reconstruirla barriendo el fichero. Ver pdfrepair.go.
	reparado bool
	// barrido marca que el índice ya se rehízo barriendo el fichero entero: no
	// tiene sentido volver a hacerlo. reparado puede estar sin barrido, cuando
	// solo se añadió una revisión sin tabla (revisionSinIndice).
	barrido bool
	// ramasPerdidas cuenta las ramas del árbol de páginas que no llevan a ningún
	// diccionario: un /Kids, o el propio /Pages del catálogo. Ver
	// LeerPDFConClave.
	ramasPerdidas int
	// nodosDePaginas cuenta los nodos /Pages abiertos (maxNodosArbol).
	nodosDePaginas int
	// delante son los bytes que había antes de «%PDF-» y que no están en buf. Ver
	// cambiosTras.
	delante int
	// colaSinIndice marca que detrás del último startxref hay objetos que no
	// alcanza ninguna tabla. Ver cargarXref.
	colaSinIndice bool
	// mayorFlujoXref es el número de objeto más alto de sus flujos de xref, que la propia
	// tabla puede no contar. Ver maxObjeto.
	mayorFlujoXref int
	// indiceTolerado: algún tráiler no se cerraba o no traía /Size, y se leyó
	// igual. Ver estructuraSana.
	indiceTolerado bool
	// flujosXref son los offsets de las secciones que son flujos de referencias.
	flujosXref []int
	// invalidarFirmas autoriza a reescribir aunque haya firmas. Ver pdfanexo.go.
	invalidarFirmas bool
	// flujosAbiertos son los últimos ObjStm descomprimidos. Ver flujoDeObjetos.
	flujosAbiertos []*flujoDeObjetosAbierto
	// espaciosICC son los /ICCBased ya leídos, por su flujo: el perfil de un
	// CMYK de imprenta pesa medio mega y se pinta en todas las páginas.
	espaciosICC map[*pdfStream]*espacioColor
	// macStyles es lo que dice de su estilo cada TrueType incrustada: para dos bits hay que
	// descomprimirla entera, y se usa en todas las páginas. Ver estiloDelPrograma.
	macStyles map[*pdfStream]byte
	// La vista de un XFA dinámico, con sus páginas maquetadas. Ver Vista.
	vistaPDF
}

// xrefEntrada localiza un objeto: o está suelto en un offset del fichero, o vive
// dentro de un «object stream» (PDF 1.5+), que es un flujo con varios objetos
// pequeños comprimidos juntos.
type xrefEntrada struct {
	enFlujo  bool
	offset   int64 // si enFlujo == false
	flujoNum int   // si enFlujo == true: objeto del ObjStm que lo contiene
	flujoIdx int   // índice dentro de ese ObjStm
}

// PDFPagina es una página con lo mínimo para pintarla o medirla.
//
//nolint:revive // Preserve the existing public PDF model used by backend compatibility aliases.
type PDFPagina struct {
	// Ancho y Alto en puntos (1/72 de pulgada): los de Caja, ya con /Rotate.
	Ancho, Alto float64
	// Rotacion en grados (0, 90, 180, 270), tal cual la declara /Rotate.
	Rotacion int
	// Caja es lo que se ve de la página, ordenado [x0 y0 x1 y1]: la /CropBox
	// recortada a la /MediaBox, o la /MediaBox si no hay. El ORIGEN importa:
	// una página con caja [10 10 622 802] mide lo mismo que una [0 0 612 792]
	// pero su contenido está desplazado, y sin restar la esquina el render sale
	// corrido.
	Caja [4]float64
	// media es la /MediaBox ordenada: el papel entero, que es lo que hay que
	// limpiar al censurar aunque la /CropBox esconda una parte.
	media [4]float64
	dict  pdfDict
	// num es el objeto que ES esta página en el fichero de origen (0 si no se
	// supo). Lo necesita la actualización incremental para reescribir SOLO ese
	// objeto —añadirle el widget de la firma— sin tocar el resto del fichero.
	num int
}

// NumPaginas devuelve cuántas páginas tiene el documento.
func (d *PDFDoc) NumPaginas() int { return len(d.paginas) }

// Pagina devuelve la página i (0-based).
func (d *PDFDoc) Pagina(i int) (PDFPagina, error) {
	if i < 0 || i >= len(d.paginas) {
		return PDFPagina{}, fmt.Errorf("pdf: página %d fuera de rango (hay %d)", i, len(d.paginas))
	}
	return d.paginas[i], nil
}

// --- Apertura ----------------------------------------------------------------

// LeerPDF abre un PDF desde memoria: valida la cabecera, localiza la tabla de
// referencias cruzadas y aplana el árbol de páginas.
//
// Un documento cifrado se abre con la contraseña VACÍA, que es lo que llevan los
// PDF que solo declaran permisos —la mayoría de los «protegidos» que circulan—.
// Si de verdad hace falta una contraseña, devuelve ErrPDFClaveIncorrecta para
// que la interfaz la pida; ver LeerPDFConClave.
func LeerPDF(datos []byte) (*PDFDoc, error) { return LeerPDFConClave(datos, "") }

// LeerPDFConClave abre un PDF protegido. Sirve tanto la contraseña de usuario
// como la de dueño; con esta última no aplican los permisos del documento.
func LeerPDFConClave(datos []byte, contrasena string) (*PDFDoc, error) {
	d, err := abrirPDF(datos, contrasena, false)
	if err != nil {
		return nil, err
	}
	// La tabla se leyó y salen páginas, pero alguna rama del árbol lleva a nada: un
	// flujo de referencias con /Size de menos o con los datos dañados deja fuera
	// objetos que siguen en el fichero. PDFium reconstruye y enseña todas; aquí
	// se reconstruye también y se queda lo que dé más páginas. Un hijo que no
	// existe en ningún sitio no gana nada, y se queda lo leído por la tabla.
	if d.ramasPerdidas > 0 && !d.barrido {
		if r, err := abrirPDF(datos, contrasena, true); err == nil && len(r.paginas) > len(d.paginas) {
			return r, nil
		}
	}
	return d, nil
}

// abrirPDF hace LeerPDFConClave una vez: con la tabla del fichero o, con
// barrer, reconstruida.
func abrirPDF(datos []byte, contrasena string, barrer bool) (doc *PDFDoc, err error) {
	// Un PDF mal formado de una forma que el lector no previó es un fichero ilegible,
	// no un pánico que tumbe la app que lo abre.
	defer func() {
		if e := recover(); e != nil {
			doc, err = nil, fmt.Errorf("%w: %v", ErrPDFCorrupto, e)
		}
	}()
	d, sinCabecera, err := leerEstructura(datos)
	if err != nil {
		return nil, err
	}
	if barrer && !d.barrido && !d.reconstruirXref() {
		return nil, fmt.Errorf("%w: no hay objetos que reconstruir", ErrPDFCorrupto)
	}
	// Un /Encrypt que no se lee es un índice que miente, no un cifrado que no se
	// sabe abrir: con la tabla a ceros o corrida unos bytes, la referencia no
	// llega a su objeto. Se reconstruye antes de pedir la contraseña, como hace
	// PDFium, que sí abre esos ficheros.
	if ref, ok := d.trailer["Encrypt"].(pdfRef); ok && !d.barrido {
		if _, ok := d.resolver(ref).(pdfDict); !ok {
			d.reconstruirXref()
		}
	}
	if err := d.prepararCripto(contrasena); err != nil {
		return nil, err
	}
	// Lo resuelto ANTES de tener la clave se leyó sin descifrar; se olvida para
	// que se vuelva a leer ya en claro. Sin esto, un /Root cacheado en crudo deja
	// el catálogo ilegible y el documento «no tiene páginas».
	if d.cripto != nil {
		d.objs, d.flujosAbiertos = map[int]pdfObj{}, nil
		// Los /ObjStm de un fichero reconstruido no se pudieron abrir sin la clave.
		if d.reparado {
			d.indexarFlujosDeObjetos(0)
		}
	}
	if err := d.cargarPaginas(); err != nil {
		// El índice se leyó, pero el árbol de páginas no sale. Pasa cuando los
		// desplazamientos apuntan a sitios plausibles pero equivocados —una
		// descarga cortada y recompuesta—, y ahí el barrido sí acierta porque no
		// se fía de ningún número del fichero.
		if d.barrido || !d.reconstruirXref() {
			return nil, err
		}
		if err := d.cargarPaginas(); err != nil {
			if sinCabecera {
				return nil, ErrPDFNoEsPDF
			}
			return nil, err
		}
	}
	return d, nil
}

// maxBytesPDF es lo más que puede medir un PDF: la tabla de referencias escribe cada
// posición con diez cifras (ISO 32000-2, §7.5.4). Donde un entero no llega, lo que quepa.
const maxBytesPDF = min(9_999_999_999, math.MaxInt)

// leerEstructura localiza el índice del fichero (o lo reconstruye) sin descifrar
// nada todavía: lo justo para leer el /Encrypt y saber cómo se abre.
func leerEstructura(datos []byte) (*PDFDoc, bool, error) {
	if len(datos) > maxBytesPDF {
		return nil, false, fmt.Errorf("%w: pasa de los 10 GB del formato", ErrPDFCorrupto)
	}
	return leerEstructuraAcotada(datos)
}

func leerEstructuraAcotada(datos []byte) (*PDFDoc, bool, error) {
	sinCabecera, delante := false, 0
	if len(datos) < 8 || !bytes.HasPrefix(datos, []byte("%PDF-")) {
		// Algunos ficheros traen basura delante de la cabecera; la especificación
		// pide que el lector la tolere si aparece dentro del primer kilobyte.
		i := bytes.Index(datos, []byte("%PDF-"))
		switch {
		case i >= 0 && i <= 1024:
			datos, delante = datos[i:], i
		case len(datos) >= 8 && bytes.Contains(datos, []byte(" obj")) && bytes.Contains(datos, []byte("startxref")):
			// Y otros no la traen: el resto está y se lee, pero si no sale un
			// documento, lo que se dice es que no es un PDF.
			sinCabecera = true
		default:
			return nil, false, ErrPDFNoEsPDF
		}
	}
	d := &PDFDoc{buf: datos, objs: map[int]pdfObj{}, xref: map[int]xrefEntrada{}, delante: delante}
	if err := d.cargarXref(); err != nil {
		// El índice está roto. Los objetos siguen en el fichero con su cabecera
		// delante, así que se barre y se reconstruye en vez de rendirse: es la
		// diferencia entre «este PDF no se abre» y abrirlo. Ver pdfrepair.go.
		if !d.reconstruirXref() {
			if sinCabecera {
				return nil, false, ErrPDFNoEsPDF
			}
			return nil, false, err
		}
	}
	return d, sinCabecera, nil
}

// cargarXref localiza `startxref` al final del fichero y sigue la cadena de
// tablas (/Prev) hasta agotarla. La PRIMERA definición de cada objeto gana: se
// recorre de la más reciente a la más antigua, que es como se resuelven las
// actualizaciones incrementales. Y gana también si es una entrada libre: una
// revisión que marca libre un objeto lo borra (ISO 32000-1, §7.5.4), como lo leen
// Acrobat, PDFium y pdf.js. Si no, se pintaría lo que los demás ya no pintan, y
// la verificación no vería ese borrado como un cambio.
func (d *PDFDoc) cargarXref() error {
	// La ventana es la de PDFium, medida añadiendo espacios detrás del %%EOF:
	// encuentra la palabra mientras empiece en los últimos 4104 bytes, y con
	// uno más reconstruye. Dentro de ella, lo que haya después del startxref no
	// cuenta: una revisión con tabla pero sin startxref (noStartxref.pdf de
	// iText) se ignora, y PDFium pinta la anterior.
	cola := d.buf
	if len(cola) > ventanaStartxref {
		cola = cola[len(cola)-ventanaStartxref:]
	}
	i := bytes.LastIndex(cola, []byte("startxref"))
	lejos := false
	if i < 0 {
		// Lo normal es que esté al final, pero hay ficheros con basura detrás del
		// %%EOF: el relleno de una descarga, un adjunto de correo mal cortado.
		// PDFium reconstruye; aquí se sigue la tabla, porque una reconstrucción
		// no sabe qué revisión borró qué, y lo que venga después se superpone
		// (revisionSinIndice), que es lo que PDFium acaba pintando.
		cola = d.buf
		i = bytes.LastIndex(cola, []byte("startxref"))
		lejos = true
	}
	if i < 0 {
		return fmt.Errorf("%w: falta startxref", ErrPDFCorrupto)
	}
	lx := &pdfLexer{buf: cola, pos: i + len("startxref")}
	off, ok := lx.entero()
	if !ok {
		return fmt.Errorf("%w: startxref sin offset", ErrPDFCorrupto)
	}

	vistos := map[int64]bool{}
	libres := map[int]bool{}
	for off > 0 && off < int64(len(d.buf)) {
		if vistos[off] {
			break // /Prev circular: un PDF malformado no debe colgar el proceso
		}
		vistos[off] = true
		siguiente, err := d.cargarSeccionXref(off, libres)
		if err != nil {
			return err
		}
		off = siguiente
	}
	if len(d.xref) == 0 {
		return fmt.Errorf("%w: tabla de referencias vacía", ErrPDFCorrupto)
	}
	pos := len(d.buf) - len(cola) + i + len("startxref")
	if lejos {
		d.revisionSinIndice(pos)
		return nil
	}
	// Dentro de la ventana, los objetos que vengan detrás no se pintan, como en
	// PDFium; pero un lector que repare el fichero sí los vería, y la
	// verificación los cuenta como cambio (cambiosTras).
	ocultos := map[int]xrefEntrada{}
	d.barrerCabeceras(pos, ocultos)
	d.colaSinIndice = len(ocultos) > 0
	return nil
}

// ventanaStartxref son los bytes del final en los que se busca `startxref`. Ver
// cargarXref.
const ventanaStartxref = 4104

// cargarSeccionXref lee una sección en `off`, sea tabla clásica («xref») o flujo
// de referencias («/Type /XRef», PDF 1.5+). Devuelve el offset de la anterior
// (/Prev) o 0 si es la última. `libres` son los objetos que una sección más
// reciente marcó libres: los que ya no se definen.
func (d *PDFDoc) cargarSeccionXref(off int64, libres map[int]bool) (int64, error) {
	pos, ok := intDesdeInt64(off)
	if !ok || pos < 0 || pos >= len(d.buf) {
		return 0, fmt.Errorf("%w: offset xref fuera del fichero", ErrPDFCorrupto)
	}
	lx := &pdfLexer{buf: d.buf, pos: pos}
	lx.saltarEspacios()

	if lx.aceptaPalabra("xref") {
		return d.cargarTablaClasica(lx, libres)
	}
	// Flujo de referencias: «n g obj << ... >> stream».
	d.flujosXref = append(d.flujosXref, pos)
	obj, err := d.parsearObjetoIndirectoEn(pos, 0)
	if err != nil {
		return 0, err
	}
	st, ok := obj.(*pdfStream)
	if !ok {
		return 0, fmt.Errorf("%w: en %d no hay ni tabla xref ni flujo xref", ErrPDFCorrupto, off)
	}
	return d.cargarFlujoXref(st, libres)
}

// cargarTablaClasica lee las subsecciones «inicio cantidad» seguidas de entradas
// de 20 bytes, y después el trailer.
func (d *PDFDoc) cargarTablaClasica(lx *pdfLexer, libres map[int]bool) (int64, error) {
	var pendientes []int
	for {
		lx.saltarEspacios()
		if lx.aceptaPalabra("trailer") {
			break
		}
		inicio, ok := lx.entero()
		if !ok {
			break
		}
		cantidad, ok := lx.entero()
		if !ok {
			return 0, fmt.Errorf("%w: subsección xref sin cantidad", ErrPDFCorrupto)
		}
		var err error
		if pendientes, err = d.leerSubseccionXref(lx, inicio, cantidad, libres, pendientes); err != nil {
			return 0, err
		}
	}
	antes := lx.anomalias
	tr, err := d.parsearObjeto(lx)
	if err != nil {
		return 0, err
	}
	dict, ok := tr.(pdfDict)
	if !ok {
		return 0, fmt.Errorf("%w: trailer no es un diccionario", ErrPDFCorrupto)
	}
	if _, conSize := comoEntero(dict["Size"]); lx.anomalias > antes || !conSize {
		d.indiceTolerado = true
	}
	d.fusionarTrailer(dict)

	// Un fichero híbrido apunta con /XRefStm a un flujo con los objetos que la
	// tabla clásica no lista; sin leerlo faltarían objetos en PDF 1.5+ generados
	// para ser compatibles con lectores viejos.
	if x, ok := dict["XRefStm"]; ok {
		if pos, ok := comoEntero(x); ok {
			_, _ = d.cargarSeccionXref(pos, libres)
		}
	}
	// Las libres de esta tabla borran lo de las secciones anteriores, pero no lo
	// que define su /XRefStm: un fichero híbrido marca libres en la tabla justo
	// los objetos que van en el flujo, para que un lector viejo no los busque.
	for _, num := range pendientes {
		libres[num] = true
	}
	if p, ok := dict["Prev"]; ok {
		if prev, ok := comoEntero(p); ok {
			return prev, nil
		}
	}
	return 0, nil
}

// leerSubseccionXref lee las `cantidad` entradas de una subsección que empieza
// en el objeto `inicio`, y devuelve `pendientes` con las libres añadidas.
func (d *PDFDoc) leerSubseccionXref(lx *pdfLexer, inicio, cantidad int64, libres map[int]bool, pendientes []int) ([]int, error) {
	for k := int64(0); k < cantidad; k++ {
		lx.saltarEspacios()
		offset, ok1 := lx.entero()
		gen, ok2 := lx.entero() // la generación solo sirve para lo de abajo: vale la más reciente
		lx.saltarEspacios()
		tipo := lx.byteActual()
		if lx.pos < len(lx.buf) { // en una tabla cortada no hay tipo que saltar
			lx.pos++
		}
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("%w: entrada xref ilegible", ErrPDFCorrupto)
		}
		// «1 7» seguido de la entrada del objeto 0 («0000000000 65535 f»): el
		// escritor contó desde 1 lo que empieza en 0, y cada objeto apuntaría al
		// anterior. Es lo que corrigen pdf.js y Poppler; sin corregirlo,
		// issue7229.pdf perdía su primera página y en la otra pintaba la foto
		// equivocada.
		if k == 0 && inicio == 1 && offset == 0 && gen == 65535 && tipo == 'f' {
			inicio = 0
		}
		num := int(inicio + k)
		// 'n' = en uso, 'f' = libre. La primera definición gana (la más reciente).
		if _, ya := d.xref[num]; ya || libres[num] {
			continue
		}
		switch tipo {
		case 'n':
			d.xref[num] = xrefEntrada{offset: offset}
		case 'f':
			pendientes = append(pendientes, num)
		}
	}
	return pendientes, nil
}

// cargarFlujoXref decodifica un /Type /XRef: una matriz binaria de campos cuyos
// anchos declara /W, opcionalmente troceada por /Index.
func (d *PDFDoc) cargarFlujoXref(st *pdfStream, libres map[int]bool) (int64, error) {
	if st.Num < maxObjetosAnexo {
		d.mayorFlujoXref = max(d.mayorFlujoXref, st.Num)
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil {
		return 0, err
	}
	anchos, err := anchosDeXref(st.Dict)
	if err != nil {
		return 0, err
	}
	ancho := anchos[0] + anchos[1] + anchos[2]
	if ancho == 0 {
		return 0, fmt.Errorf("%w: /W suma cero", ErrPDFCorrupto)
	}
	rangos := rangosDeXref(st.Dict)

	pos := 0
	for r := 0; r+1 < len(rangos); r += 2 {
		inicio, cantidad := rangos[r], rangos[r+1]
		for k := int64(0); k < cantidad && pos+ancho <= len(datos); k++ {
			tipo := campoDeXref(datos, pos, anchos, 0)
			f2 := campoDeXref(datos, pos, anchos, 1)
			f3 := campoDeXref(datos, pos, anchos, 2)
			pos += ancho

			num := int(inicio + k)
			if _, ya := d.xref[num]; ya || libres[num] {
				continue // la definición más reciente ya ganó, en uso o libre
			}
			switch tipo {
			case 0: // libre
				libres[num] = true
			case 1: // suelto en el fichero
				d.xref[num] = xrefEntrada{offset: f2}
			case 2: // dentro de un object stream
				d.xref[num] = xrefEntrada{enFlujo: true, flujoNum: int(f2), flujoIdx: int(f3)}
			}
		}
	}
	d.fusionarTrailer(st.Dict)
	if p, ok := st.Dict["Prev"]; ok {
		if prev, ok := comoEntero(p); ok {
			return prev, nil
		}
	}
	return 0, nil
}

// anchosDeXref lee /W: cuántos bytes ocupa cada uno de los tres campos de una
// fila del flujo xref (tipo, y dos valores cuyo significado depende del tipo).
func anchosDeXref(dict pdfDict) ([3]int, error) {
	arr, _ := dict["W"].(pdfArray)
	if len(arr) < 3 {
		return [3]int{}, fmt.Errorf("%w: flujo xref sin /W", ErrPDFCorrupto)
	}
	var anchos [3]int
	for i := range anchos {
		n, ok := comoEntero(arr[i])
		if !ok || n < 0 || n > 8 {
			return [3]int{}, fmt.Errorf("%w: ancho /W inválido", ErrPDFCorrupto)
		}
		anchos[i] = int(n)
	}
	return anchos, nil
}

// rangosDeXref lee /Index —pares «primer objeto, cuántos»— que dice qué rangos de
// números de objeto describe el flujo. Sin él, el rango es [0, /Size).
func rangosDeXref(dict pdfDict) []int64 {
	idx, ok := dict["Index"].(pdfArray)
	if !ok {
		tam, _ := comoEntero(dict["Size"])
		return []int64{0, tam}
	}
	rangos := make([]int64, 0, len(idx))
	for _, v := range idx {
		n, _ := comoEntero(v)
		rangos = append(rangos, n)
	}
	return rangos
}

// campoDeXref lee el campo `i` (0, 1 o 2) de la fila que empieza en `pos`. Un
// ancho declarado de 0 significa «valor por defecto» (§7.5.8.2): 1 para el tipo,
// que es «objeto en uso», y 0 para los otros dos.
func campoDeXref(datos []byte, pos int, anchos [3]int, i int) int64 {
	if anchos[i] == 0 {
		if i == 0 {
			return 1
		}
		return 0
	}
	desplazamiento := 0
	for j := range i {
		desplazamiento += anchos[j]
	}
	var v int64
	for b := range anchos[i] {
		v = v<<8 | int64(datos[pos+desplazamiento+b])
	}
	return v
}

// fusionarTrailer conserva la primera aparición de cada clave, que viene de la
// sección más reciente.
func (d *PDFDoc) fusionarTrailer(dict pdfDict) {
	if d.trailer == nil {
		d.trailer = pdfDict{}
	}
	for k, v := range dict {
		if _, ya := d.trailer[k]; !ya {
			d.trailer[k] = v
		}
	}
}

// --- Resolución de objetos ---------------------------------------------------

// resolver sigue las referencias indirectas hasta dar con un objeto directo.
func (d *PDFDoc) resolver(o pdfObj) pdfObj {
	for range 32 { // tope: una cadena de referencias circular no cuelga
		ref, ok := o.(pdfRef)
		if !ok {
			return o
		}
		v, err := d.objeto(ref.Num)
		if err != nil {
			return pdfNull{}
		}
		o = v
	}
	return pdfNull{}
}

// objeto devuelve el objeto `num`, parseándolo la primera vez que se pide.
func (d *PDFDoc) objeto(num int) (pdfObj, error) {
	if o, ok := d.objs[num]; ok {
		return o, nil
	}
	e, ok := d.xref[num]
	if !ok {
		return pdfNull{}, nil // referencia a objeto inexistente = null (§7.3.9)
	}
	// Marca de ciclo: un objeto que se resuelve a sí mismo no debe recursar.
	d.objs[num] = pdfNull{}

	var o pdfObj
	var err error
	if e.enFlujo {
		// e.flujoIdx no se pasa a propósito: la búsqueda dentro del ObjStm va por
		// número de objeto, no por índice. Ver objetoDeFlujo.
		o, err = d.objetoDeFlujo(e.flujoNum, num)
	} else {
		o, err = d.parsearObjetoIndirectoEn(int(e.offset), num)
	}
	if err != nil {
		return pdfNull{}, err
	}
	d.objs[num] = o
	return o, nil
}

// objetoDeFlujo extrae el objeto `num` de un ObjStm. La cabecera del flujo son
// pares «número offset» y /First dice dónde empiezan los datos.
//
// No recibe el índice que anota la xref (/flujoIdx) porque no se usa: se busca
// por número, ver el comentario del bucle.
func (d *PDFDoc) objetoDeFlujo(flujoNum, num int) (pdfObj, error) {
	fl, err := d.flujoDeObjetos(flujoNum)
	if err != nil {
		return nil, err
	}
	// Se busca por número y no por índice: /Index y el orden del flujo pueden
	// no coincidir, y fiarse del índice devolvería OTRO objeto sin error.
	desplazamiento, ok := fl.offsets[num]
	if !ok {
		return nil, fmt.Errorf("%w: objeto %d no está en el ObjStm %d", ErrPDFCorrupto, num, flujoNum)
	}
	inicio := int(fl.primero + desplazamiento)
	if inicio < 0 || inicio > len(fl.datos) {
		return nil, fmt.Errorf("%w: offset fuera del ObjStm", ErrPDFCorrupto)
	}
	lx2 := &pdfLexer{buf: fl.datos, pos: inicio}
	return d.parsearObjeto(lx2)
}

// flujoDeObjetosAbierto es un ObjStm ya descomprimido, con su cabecera leída.
type flujoDeObjetosAbierto struct {
	num     int
	datos   []byte
	primero int64
	offsets map[int]int64 // número de objeto → desplazamiento desde /First
}

// maxFlujosDeObjetosAbiertos acota cuántos ObjStm descomprimidos se guardan.
const maxFlujosDeObjetosAbiertos = 4

// flujoDeObjetos descomprime un ObjStm y lee su cabecera UNA vez. Sin guardarlo,
// cada objeto que se resolvía volvía a descomprimir el flujo entero: un PDF con
// veinte mil objetos en un flujo de varios megas tardaba minutos en listar sus
// anotaciones (pdf.js bug1978317.pdf: más de tres minutos; ahora, un segundo). Se
// guardan los últimos, no todos: los objetos ya resueltos quedan en d.objs, y un
// fichero de 100 MiB no tiene por qué quedarse descomprimido en memoria.
func (d *PDFDoc) flujoDeObjetos(flujoNum int) (*flujoDeObjetosAbierto, error) {
	for i, f := range d.flujosAbiertos {
		if f.num == flujoNum {
			if i != len(d.flujosAbiertos)-1 { // el usado va al final: se desaloja el más viejo
				d.flujosAbiertos = append(append(d.flujosAbiertos[:i:i], d.flujosAbiertos[i+1:]...), f)
			}
			return f, nil
		}
	}
	cont, err := d.objeto(flujoNum)
	if err != nil {
		return nil, err
	}
	st, ok := cont.(*pdfStream)
	if !ok {
		return nil, fmt.Errorf("%w: el objeto %d no es un ObjStm", ErrPDFCorrupto, flujoNum)
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil {
		return nil, err
	}
	n, _ := comoEntero(d.resolver(st.Dict["N"]))
	primero, _ := comoEntero(d.resolver(st.Dict["First"]))
	fl := &flujoDeObjetosAbierto{num: flujoNum, datos: datos, primero: primero, offsets: map[int]int64{}}
	lx := &pdfLexer{buf: datos}
	for range n {
		objNum, ok1 := lx.entero()
		off, ok2 := lx.entero()
		if !ok1 || !ok2 {
			break
		}
		// Si un número se repite manda el primero, como cuando se buscaba en orden.
		if _, ya := fl.offsets[int(objNum)]; !ya {
			fl.offsets[int(objNum)] = off
		}
	}
	if len(d.flujosAbiertos) >= maxFlujosDeObjetosAbiertos {
		d.flujosAbiertos = append(d.flujosAbiertos[:0:0], d.flujosAbiertos[1:]...)
	}
	d.flujosAbiertos = append(d.flujosAbiertos, fl)
	return fl, nil
}

// parsearObjetoIndirectoEn lee «n g obj … endobj» en un offset del fichero.
//
// Con esperado > 0, el objeto que haya ahí tiene que ser ese. Una tabla con los
// desplazamientos mal apunta a OTRO objeto, que se leía sin error: con la tabla a
// ceros, todos eran el primero del fichero, y el /Encrypt de un documento cifrado
// salía «contraseña incorrecta». Ahora no resuelve: si eso deja sin /Encrypt o
// sin árbol de páginas, se reconstruye (abrirPDF, LeerPDFConClave); si solo
// falta un contenido, la hoja sale en blanco, como en PDFium.
func (d *PDFDoc) parsearObjetoIndirectoEn(off, esperado int) (pdfObj, error) {
	if off < 0 || off >= len(d.buf) {
		return nil, fmt.Errorf("%w: offset %d fuera del fichero", ErrPDFCorrupto, off)
	}
	lx := &pdfLexer{buf: d.buf, pos: off}
	num, ok := lx.entero() // número de objeto
	if !ok {
		return nil, fmt.Errorf("%w: se esperaba un número de objeto en %d", ErrPDFCorrupto, off)
	}
	if esperado > 0 && num != int64(esperado) {
		return nil, fmt.Errorf("%w: en %d está el objeto %d y no el %d", ErrPDFCorrupto, off, num, esperado)
	}
	gen, ok := lx.entero() // generación
	if !ok {
		return nil, fmt.Errorf("%w: se esperaba la generación en %d", ErrPDFCorrupto, off)
	}
	lx.saltarEspacios()
	if !lx.aceptaPalabra("obj") {
		return nil, fmt.Errorf("%w: falta 'obj' en %d", ErrPDFCorrupto, off)
	}
	o, err := d.parsearObjeto(lx)
	if err != nil {
		return nil, err
	}
	// ¿Va seguido de un stream?
	lx.saltarEspacios()
	if lx.aceptaPalabra("stream") {
		dict, ok := o.(pdfDict)
		if !ok {
			return nil, fmt.Errorf("%w: 'stream' sin diccionario delante", ErrPDFCorrupto)
		}
		// Tras «stream» va CRLF o LF, nunca CR solo (§7.3.8.1). Hay generadores
		// que dejan espacios antes del salto («stream \r\n», with_invalid_stream_EOL
		// de pdf-lib): se saltan si detrás viene el salto, y si no, ya son datos.
		// Sin saltarlos iban al principio del flujo, Flate no lo abría y PDFium
		// pinta la página.
		blancos := lx.pos
		for blancos < len(lx.buf) && (lx.buf[blancos] == ' ' || lx.buf[blancos] == '\t') {
			blancos++
		}
		if blancos < len(lx.buf) && (lx.buf[blancos] == '\r' || lx.buf[blancos] == '\n') {
			lx.pos = blancos
		}
		if lx.byteActual() == '\r' {
			lx.pos++
		}
		if lx.byteActual() == '\n' {
			lx.pos++
		}
		inicio := lx.pos
		fin, err := d.finDeFlujo(dict, inicio)
		if err != nil {
			return nil, err
		}
		tipo, _ := d.resolver(dict["Type"]).(pdfName)
		st := &pdfStream{
			Dict: dict, Raw: d.buf[inicio:fin], Num: int(num), Gen: int(gen),
			// La tabla de referencias cruzadas NO va cifrada aunque el documento lo
			// esté: hay que poder leerla para llegar al propio /Encrypt.
			sinCifrar: tipo == "XRef",
		}
		return d.descifrarObjeto(st, int(num), int(gen), 0), nil
	}
	return d.descifrarObjeto(o, int(num), int(gen), 0), nil
}

// finDeFlujo devuelve dónde acaban los datos de un flujo que empiezan en
// inicio. /Length puede mentir o ser una referencia rota; en ese caso se busca
// «endstream», que es lo que hacen los lectores reales.
//
// Pero solo dentro de su objeto: si antes del primer «endstream» viene un
// «endobj», ese «endstream» es del objeto siguiente y el flujo acaba en el
// «endobj». Es lo que hace PDFium, medido con un /Length exacto, corto, largo y
// a cero, y con la palabra mal escrita («endstre\xa7m», xref-compressed-in-
// compressed de qpdf): la página tenía su texto y el de la siguiente.
//
// Si lo único que hay entre el /Length y ese «endobj» es una palabra —la de
// cierre mal escrita, como en bad24 de qpdf («enxstream»)—, vale el /Length, que
// es exacto; sin él la página salía en blanco y PDFium la pinta.
func (d *PDFDoc) finDeFlujo(dict pdfDict, inicio int) (int, error) {
	long, tieneLong := comoEntero(d.resolver(dict["Length"]))
	fin := inicio + int(long)
	longValida := tieneLong && fin <= len(d.buf) && fin >= inicio
	if longValida && d.pareceEndstream(fin) {
		return fin, nil
	}
	resto := d.buf[inicio:]
	rel := bytes.Index(resto, []byte("endstream"))
	obj := bytes.Index(resto, []byte("endobj"))
	if obj >= 0 && (rel < 0 || obj < rel) {
		corte := inicio + obj
		if longValida && fin <= corte && esUnaPalabra(d.buf[fin:corte]) {
			return fin, nil
		}
		rel = obj
	}
	if rel < 0 {
		if !longValida {
			return 0, fmt.Errorf("%w: stream sin endstream", ErrPDFCorrupto)
		}
		return fin, nil
	}
	fin = inicio + rel
	// Quitar el salto de línea que precede a «endstream» o «endobj».
	for fin > inicio && (d.buf[fin-1] == '\n' || d.buf[fin-1] == '\r') {
		fin--
	}
	return fin, nil
}

// esUnaPalabra dice si b, sin los espacios de los extremos, es una sola palabra
// corta: lo que deja un «endstream» mal escrito.
func esUnaPalabra(b []byte) bool {
	ini, fin := 0, len(b)
	for ini < fin && esEspacioPDF(b[ini]) {
		ini++
	}
	for fin > ini && esEspacioPDF(b[fin-1]) {
		fin--
	}
	if fin-ini > len("endstream")+4 {
		return false
	}
	for _, c := range b[ini:fin] {
		if esEspacioPDF(c) {
			return false
		}
	}
	return true
}

// pareceEndstream comprueba que en `pos` (saltando espacios) viene «endstream»,
// que es como se valida que el /Length declarado era de fiar.
func (d *PDFDoc) pareceEndstream(pos int) bool {
	for pos < len(d.buf) && esEspacioPDF(d.buf[pos]) {
		pos++
	}
	return bytes.HasPrefix(d.buf[pos:], []byte("endstream"))
}

// datosDeFlujo devuelve el contenido descomprimido de un stream.
func (d *PDFDoc) datosDeFlujo(st *pdfStream) ([]byte, error) {
	datos, terminal, err := d.datosDeFlujoHasta(st)
	if err != nil {
		return nil, err
	}
	if terminal != "" {
		return nil, fmt.Errorf("%w: filtro %s", ErrPDFNoSoportado, terminal)
	}
	return datos, nil
}

// filtrosDeImagen son los que NO se decodifican aquí: producen píxeles, no
// bytes de objeto. El render los pasa tal cual al navegador (DCT es un JPEG que
// entiende de serie) o los decodifica él mismo, así que este lector se para
// antes y dice cuál quedó pendiente en vez de fallar.
func esFiltroDeImagen(f pdfName) bool {
	switch f {
	case "DCTDecode", "DCT", "JPXDecode", "CCITTFaxDecode", "CCF", "JBIG2Decode":
		return true
	}
	return false
}

// datosDeFlujoHasta descomprime aplicando los filtros de propósito general y se
// detiene al llegar a uno de imagen, que devuelve como `terminal`.
func (d *PDFDoc) datosDeFlujoHasta(st *pdfStream) (datos []byte, terminal pdfName, err error) {
	filtros := d.listaDeNombres(st.Dict["Filter"])
	datos = st.Raw
	// El descifrado va ANTES que los filtros: lo que se comprimió es el texto en
	// claro, así que inflar primero solo produce basura.
	if d.cripto != nil && !st.sinCifrar {
		if datos, err = d.cripto.descifrarFlujo(d, st); err != nil {
			return nil, "", err
		}
	}
	for i, f := range filtros {
		f = filtroCanonico(f)
		if esFiltroDeImagen(f) {
			return datos, f, nil
		}
		switch f {
		case "FlateDecode", "Fl":
			previsto := 0
			if i == len(filtros)-1 {
				previsto = d.bytesDeMuestras(st, i)
			}
			datos, err = inflarPrevisto(datos, previsto)
			if err != nil {
				return nil, "", err
			}
			predictor, columnas, colores, bpc := d.parametrosPredictor(st, i)
			datos = aplicarPredictor(datos, predictor, columnas, colores, bpc)
		case "LZWDecode", "LZW":
			predictor, columnas, colores, bpc := d.parametrosPredictor(st, i)
			// /EarlyChange 0 desplaza el momento de subir de código en uno; es
			// raro pero existe, y equivocarse desalinea TODO el resto del flujo.
			temprano := true
			if parms := d.parmsDeFiltro(st, i); parms != nil {
				if v, ok := comoEntero(d.resolver(parms["EarlyChange"])); ok {
					temprano = v != 0
				}
			}
			datos = descomprimirLZW(datos, temprano)
			datos = aplicarPredictor(datos, predictor, columnas, colores, bpc)
		case "ASCIIHexDecode", "AHx":
			datos = decodificarHexASCII(datos)
		case "ASCII85Decode", "A85":
			datos = decodificarASCII85(datos)
		case "RunLengthDecode", "RL":
			datos = decodificarRunLength(datos)
		case "BrotliDecode":
			// El filtro que la PDF Association añadió a PDF 2.0 (2025) y que pdf.js ya lee:
			// los mismos /DecodeParms que FlateDecode, predictor incluido.
			datos, err = descomprimirBrotli(datos)
			if err != nil {
				return nil, "", err
			}
			predictor, columnas, colores, bpc := d.parametrosPredictor(st, i)
			datos = aplicarPredictor(datos, predictor, columnas, colores, bpc)
		case "Crypt", "":
			// /Crypt con /Identity es un no-op; el descifrado real ya ocurrió en
			// `pdfcrypt.go` antes de llegar aquí.
		default:
			return nil, "", fmt.Errorf("%w: filtro %s", ErrPDFNoSoportado, f)
		}
	}
	return datos, "", nil
}

// filtrosConocidos son los nombres de filtro de la norma (Tabla 6), largos y
// abreviados.
var filtrosConocidos = func() map[string]pdfName {
	m := map[string]pdfName{}
	for _, f := range []pdfName{
		"ASCIIHexDecode", "ASCII85Decode", "LZWDecode", "FlateDecode", "RunLengthDecode", "CCITTFaxDecode",
		"JBIG2Decode", "DCTDecode", "JPXDecode", "Crypt", "AHx", "A85", "LZW", "Fl", "RL", "CCF", "DCT",
		"BrotliDecode",
	} {
		m[strings.ToLower(string(f))] = f
	}
	return m
}()

// filtroCanonico corrige la mayúscula de un nombre de filtro: «/Flatedecode» lo
// escriben algunos generadores, y Acrobat y Foxit lo leen. Lo que no se parece a
// ninguno se deja como está (y falla donde tenga que fallar).
func filtroCanonico(f pdfName) pdfName {
	if c, ok := filtrosConocidos[strings.ToLower(string(f))]; ok {
		return c
	}
	return f
}

// listaDeNombres normaliza /Filter, que puede ser un nombre o un array de ellos.
func (d *PDFDoc) listaDeNombres(o pdfObj) []pdfName {
	switch v := d.resolver(o).(type) {
	case pdfName:
		return []pdfName{v}
	case pdfArray:
		var out []pdfName
		for _, e := range v {
			if n, ok := d.resolver(e).(pdfName); ok {
				out = append(out, n)
			}
		}
		return out
	}
	return nil
}

// parmsDeFiltro devuelve el /DecodeParms que corresponde al filtro número `i`.
// Cuando hay varios filtros, /DecodeParms es un array PARALELO a /Filter: coger
// siempre el primero desalinea los parámetros en cuanto el flujo lleva dos.
func (d *PDFDoc) parmsDeFiltro(st *pdfStream, i int) pdfDict {
	switch v := d.resolver(st.Dict["DecodeParms"]).(type) {
	case pdfDict:
		if i == 0 {
			return v
		}
	case pdfArray:
		if i < len(v) {
			p, _ := d.resolver(v[i]).(pdfDict)
			return p
		}
	}
	return nil
}

// bytesDeMuestras es lo que ocupan sin comprimir las muestras de una imagen,
// con el byte de cada fila si el filtro número `filtro` lleva un predictor PNG,
// o 0 si no es una imagen o no se sabe cuántos componentes tiene. Solo sirve de
// previsión: lo que salga del flujo no depende de ella.
func (d *PDFDoc) bytesDeMuestras(st *pdfStream, filtro int) int {
	ancho, okA := comoInt(d.resolver(primeroDe(st.Dict, "Width", "W")))
	alto, okH := comoInt(d.resolver(primeroDe(st.Dict, "Height", "H")))
	if !okA || !okH || !imagenDentroDelLimite(ancho, alto) {
		return 0
	}
	bpc := 8
	if v, ok := comoInt(d.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC"))); ok && v > 0 && v <= 16 {
		bpc = v
	}
	nc := 1
	if m, _ := d.resolver(primeroDe(st.Dict, "ImageMask", "IM")).(bool); m {
		bpc = 1
	} else {
		nc = d.componentesDeEspacio(primeroDe(st.Dict, "ColorSpace", "CS"))
	}
	if nc == 0 {
		return 0
	}
	fila := (ancho*nc*bpc + 7) / 8
	if predictor, _, _, _ := d.parametrosPredictor(st, filtro); predictor >= 10 {
		fila++
	}
	return fila * alto
}

// componentesDeEspacio cuenta los componentes de un espacio de color sin
// recursos a mano: 0 si es un nombre de recurso o no se sabe.
func (d *PDFDoc) componentesDeEspacio(o pdfObj) int {
	o = d.resolver(o)
	if a, ok := o.(pdfArray); ok && len(a) > 0 {
		switch nombre, _ := d.resolver(a[0]).(pdfName); nombre {
		case "ICCBased":
			if len(a) > 1 {
				if st, ok := d.resolver(a[1]).(*pdfStream); ok {
					if n, ok := comoInt(d.resolver(st.Dict["N"])); ok && n > 0 && n <= 4 {
						return n
					}
				}
			}
			return 0
		case "Indexed", "I", "Separation", "CalGray":
			return 1
		case "CalRGB", "Lab":
			return 3
		case "DeviceN":
			if len(a) > 1 {
				if tintas, ok := d.resolver(a[1]).(pdfArray); ok {
					return len(tintas)
				}
			}
			return 0
		}
		o = d.resolver(a[0])
	}
	switch o {
	case pdfName("DeviceGray"), pdfName("G"):
		return 1
	case pdfName("DeviceRGB"), pdfName("RGB"):
		return 3
	case pdfName("DeviceCMYK"), pdfName("CMYK"):
		return 4
	}
	return 0
}

// parametrosPredictor extrae /DecodeParms para el predictor PNG, que usan casi
// todos los flujos xref comprimidos.
func (d *PDFDoc) parametrosPredictor(st *pdfStream, i int) (predictor, columnas, colores, bpc int) {
	predictor, columnas, colores, bpc = 1, 1, 1, 8
	parms := d.parmsDeFiltro(st, i)
	if parms == nil {
		return predictor, columnas, colores, bpc
	}
	if v, ok := comoInt(d.resolver(parms["Predictor"])); ok {
		predictor = v
	}
	if v, ok := comoInt(d.resolver(parms["Columns"])); ok {
		columnas = v
	}
	if v, ok := comoInt(d.resolver(parms["Colors"])); ok {
		colores = v
	}
	if v, ok := comoInt(d.resolver(parms["BitsPerComponent"])); ok {
		bpc = v
	}
	return predictor, columnas, colores, bpc
}

const (
	// maxAnidadoObjeto acota los arrays y diccionarios abiertos a la vez. El
	// análisis es recursivo y un fichero de pocos megabytes de «[[[[…» agota la
	// pila de Go, que no es un error recuperable: es `fatal error` y se lleva el
	// proceso entero por delante. Un PDF real no pasa de una docena de niveles.
	maxAnidadoObjeto = 128
	// maxFlujoInflado acota lo que un flujo puede ocupar ya descomprimido. Un
	// «ladrillo» de dos megabytes de Flate se hincha a un gigabyte (medido: 8,6 s
	// y 2,6 GiB asignados), y quien sube el fichero no es de fiar. 128 MiB cubren
	// un escaneo en color a 600 ppp (104 MiB), que es lo más grande que existe.
	maxFlujoInflado = 128 << 20
)

// errAnidadoDemasiado marca un límite de seguridad, no un fichero truncado.
// Se propaga antes de la recuperación de ErrPDFCorrupto: seguir leyendo tras
// este límite reintentaría millones de objetos con la misma profundidad.
var errAnidadoDemasiado = fmt.Errorf("%w: objetos anidados a más de %d niveles",
	ErrPDFCorrupto, maxAnidadoObjeto)

// errFlujoDemasiadoGrande es el aviso de una bomba de descompresión.
var errFlujoDemasiadoGrande = fmt.Errorf("%w: un flujo se descomprime a más de %d MiB",
	ErrPDFNoSoportado, maxFlujoInflado>>20)

// leerAcotado lee todo, pero no más de maxFlujoInflado.
func leerAcotado(r io.Reader) ([]byte, error) {
	return leerAcotadoPrevisto(r, 0)
}

// leerAcotadoPrevisto es leerAcotado empezando con sitio para `previsto` bytes:
// las muestras de una foto de 12 Mpx son 36 MiB, y llegar a ellas duplicando
// desde 32 KiB copiaba otro tanto y reservaba 64.
func leerAcotadoPrevisto(r io.Reader, previsto int) ([]byte, error) {
	// ReadAll crece geométricamente sin acotar la capacidad: para rechazar 128 MiB
	// llegó a asignar 537 MiB. Duplicar hasta el tope consume menos del doble del
	// límite en asignaciones.
	//
	// Sabiendo lo que sale, se empieza por ahí y no por 32 KiB: el glifo de una
	// fuente Type 3 de mapa de bits son unas decenas de bytes, y hay miles.
	inicial := 32 << 10
	if previsto > 0 {
		inicial = previsto
	}
	out := make([]byte, 0, min(inicial, maxFlujoInflado))
	for {
		if len(out) == cap(out) {
			// Lleno: antes de crecer se mira si queda algo. Leído justo lo
			// previsto, el final llega aquí sin reservar el doble para verlo; y en
			// el tope, un byte más es un flujo demasiado grande.
			var extra [1]byte
			n, err := r.Read(extra[:])
			if n > 0 {
				if len(out) == maxFlujoInflado {
					return nil, errFlujoDemasiadoGrande
				}
				nuevo := make([]byte, len(out), min(2*cap(out), maxFlujoInflado))
				copy(nuevo, out)
				nuevo = append(nuevo, extra[0])
				out = nuevo
			}
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			if err != nil {
				return out, err
			}
			continue
		}
		n, err := r.Read(out[len(out):cap(out)])
		out = out[:len(out)+n]
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
	}
}

// inflar descomprime FlateDecode. Se intenta primero con cabecera zlib, que es lo
// normal, y si no cuadra como deflate crudo: hay generadores que omiten la
// cabecera y un lector estricto los rechazaría sin motivo.
func inflar(datos []byte) ([]byte, error) {
	return inflarPrevisto(datos, 0)
}

// inflarPrevisto es inflar sabiendo cuánto suele salir (bytesDeMuestras). Lo
// previsto se acota a lo más que puede dar deflate, 1032 veces lo comprimido:
// una imagen que se declara enorme con cuatro bytes no reserva nada por ello.
func inflarPrevisto(datos []byte, previsto int) ([]byte, error) {
	if len(datos) == 0 {
		return nil, nil
	}
	if len(datos) < maxFlujoInflado/1032 {
		previsto = min(previsto, 1032*len(datos))
	}
	var parcial []byte
	if l, err := abrirZlib(datos); err == nil {
		out, err := leerAcotadoPrevisto(l.z, previsto)
		l.cerrar()
		if errors.Is(err, errFlujoDemasiadoGrande) {
			return nil, err // no se reintenta: sería gastar lo mismo otra vez
		}
		// Un stream truncado devuelve ErrUnexpectedEOF con datos válidos delante;
		// se aprovecha lo leído en vez de perder la página entera. Igual con la
		// suma Adler-32 equivocada: los datos ya salieron enteros (medido: una
		// /ToUnicode así dejaba sin texto una factura china del corpus de pdf.js).
		if err == nil || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, zlib.ErrChecksum) {
			return out, nil
		}
		parcial = out
	}
	out, err := inflarCrudo(datos)
	if err != nil {
		// Dañado a mitad (una distancia que apunta antes del principio): vale lo
		// que salió antes del daño, como en PDFium, que pinta esas filas de la
		// imagen y deja el resto en negro. Sin esto la imagen entera se perdía
		// (damaged-inline-image.pdf de qpdf, tres filas y media de cincuenta y seis).
		if len(parcial) > 0 {
			return parcial, nil
		}
		return nil, fmt.Errorf("pdf: FlateDecode: %w", err)
	}
	return out, nil
}

// descomprimirBrotli deshace /BrotliDecode (RFC 7932) con el mismo tope que inflar: una
// bomba de compresión se rechaza en vez de llenar la memoria. Un flujo truncado deja lo
// que se leyó, como con FlateDecode.
//
// Admite la ventana grande (RFC 9841), que la extensión de la PDF Association permite y
// que emplean sus propios ficheros de prueba (el issue22487 de pdf.js declara 2^25). La
// memoria no la fija la ventana declarada: el búfer circular crece con lo que de verdad
// sale, y eso lo corta el tope.
func descomprimirBrotli(datos []byte) ([]byte, error) {
	if len(datos) == 0 {
		return nil, nil
	}
	r := brotli.NewReaderOptions(bytes.NewReader(datos), brotli.ReaderOptions{LargeWindow: true})
	out, err := leerAcotado(r)
	if err == nil || errors.Is(err, io.ErrUnexpectedEOF) && len(out) > 0 {
		return out, nil
	}
	if errors.Is(err, errFlujoDemasiadoGrande) {
		return nil, err
	}
	return nil, fmt.Errorf("pdf: BrotliDecode: %w", err)
}

// lectorZlib es un lector de zlib con el bytes.Reader que lee. Se guardan para
// volver a usarlos (lectoresZlib): cada uno lleva una ventana de 32 KiB y sus
// tablas, y una página con miles de imágenes en línea pequeñas —los glifos de
// una fuente Type 3 de mapa de bits— reservaba uno por imagen.
type lectorZlib struct {
	datos *bytes.Reader
	z     io.ReadCloser
}

var lectoresZlib sync.Pool

// abrirZlib es zlib.NewReader sobre datos, con un lector ya usado si lo hay.
// Hay que devolverlo con cerrar.
func abrirZlib(datos []byte) (*lectorZlib, error) {
	if l, _ := lectoresZlib.Get().(*lectorZlib); l != nil {
		if r, ok := l.z.(zlib.Resetter); ok {
			l.datos.Reset(datos)
			if err := r.Reset(l.datos, nil); err != nil {
				l.cerrar()
				return nil, err
			}
			return l, nil
		}
	}
	br := bytes.NewReader(datos)
	z, err := zlib.NewReader(br)
	if err != nil {
		return nil, err
	}
	return &lectorZlib{datos: br, z: z}, nil
}

// cerrar devuelve el lector para el siguiente, sin los datos: guardado no los
// retiene.
func (l *lectorZlib) cerrar() {
	_ = l.z.Close()
	l.datos.Reset(nil)
	lectoresZlib.Put(l)
}

// inflarCrudo descomprime deflate SIN cabecera zlib. Es el plan B de `inflar`.
func inflarCrudo(datos []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(datos))
	defer func() { _ = r.Close() }()
	out, err := leerAcotado(r)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	return out, nil
}

// aplicarPredictor deshace el filtrado PNG por filas (predictor ≥ 10), que es el
// que usan los flujos xref. Sin esto los bytes salen desplazados y la tabla de
// referencias apunta a cualquier parte.
func aplicarPredictor(datos []byte, predictor, columnas, colores, bpc int) []byte {
	if predictor == 2 && len(datos) > 0 {
		return predictorTIFF(datos, columnas, colores, bpc)
	}
	if predictor < 10 || len(datos) == 0 {
		return datos
	}
	muestra := max(
		// bytes por píxel, mínimo 1
		(colores*bpc+7)/8, 1)
	fila := (columnas*colores*bpc + 7) / 8 // una fila acaba en un byte entero
	if fila < 1 {
		return datos
	}
	// Una fila no puede ser más larga que los datos. Sin este tope, un fichero de
	// medio kilobyte que declara /Columns 1431655765 reservaba cuatro gigas para la
	// «fila anterior» (qpdf issue-1688c.pdf).
	if fila > len(datos) {
		fila = len(datos)
	}
	var out []byte
	anterior := make([]byte, fila)
	for pos := 0; pos+1 <= len(datos); pos += fila + 1 {
		tipo := datos[pos]
		fin := min(pos+1+fila, len(datos))
		actual := make([]byte, fin-pos-1)
		copy(actual, datos[pos+1:fin])
		for i := range actual {
			var izq, arr, arrIzq byte
			if i >= muestra {
				izq = actual[i-muestra]
				arrIzq = anterior[i-muestra]
			}
			if i < len(anterior) {
				arr = anterior[i]
			}
			switch tipo {
			case 1: // Sub
				actual[i] += izq
			case 2: // Up
				actual[i] += arr
			case 3: // Average
				actual[i] += byte((int(izq) + int(arr)) / 2)
			case 4: // Paeth
				actual[i] += paeth(izq, arr, arrIzq)
			}
		}
		out = append(out, actual...)
		anterior = actual
	}
	return out
}

// paeth es el predictor homónimo de PNG (RFC 2083 §6.6).
func paeth(a, b, c byte) byte {
	p := int(a) + int(b) - int(c)
	pa, pb, pc := abs(p-int(a)), abs(p-int(b)), abs(p-int(c))
	if pa <= pb && pa <= pc {
		return a
	}
	if pb <= pc {
		return b
	}
	return c
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// decodificarHexASCII deshace ASCIIHexDecode: pares hexadecimales hasta '>'.
func decodificarHexASCII(datos []byte) []byte {
	var out []byte
	var alto byte
	tieneAlto := false
	for _, c := range datos {
		if c == '>' {
			break
		}
		v, ok := valorHex(c)
		if !ok {
			continue
		}
		if tieneAlto {
			out = append(out, alto<<4|v)
			tieneAlto = false
		} else {
			alto, tieneAlto = v, true
		}
	}
	if tieneAlto {
		out = append(out, alto<<4) // dígito impar final: se completa con 0 (§7.4.2)
	}
	return out
}

func valorHex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// decodificarASCII85 deshace ASCII85Decode (§7.4.3): grupos de cinco caracteres
// base-85 que valen cuatro bytes, con 'z' como atajo de cuatro ceros y '~>' de
// terminador. Un grupo final incompleto codifica menos de cuatro bytes.
func decodificarASCII85(datos []byte) []byte {
	out := make([]byte, 0, capacidadASCII85(len(datos)))
	var grupo [5]byte
	n := 0
	// Algunos generadores emiten el prefijo «<~» que la especificación no pide.
	if i := bytes.Index(datos, []byte("<~")); i >= 0 && i < 8 {
		datos = datos[i+2:]
	}
	emitir := func(cuantos int) {
		v := uint32(0)
		for i := range 5 {
			c := grupo[i]
			if i >= cuantos {
				c = 84 // relleno con 'u': el máximo, para que el redondeo no reste
			}
			v = v*85 + uint32(c)
		}
		b := [4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
		out = append(out, b[:cuantos-1]...)
	}
	for i := 0; i < len(datos); i++ {
		c := datos[i]
		switch {
		case esEspacioPDF(c):
			continue
		case c == '~':
			if n > 1 {
				emitir(n)
			}
			return out
		case c == 'z' && n == 0:
			if len(out) >= maxFlujoInflado {
				return out[:maxFlujoInflado] // ponytail: «z» multiplica por cuatro; es una bomba, no un documento
			}
			out = append(out, 0, 0, 0, 0)
			continue
		case c < '!' || c > 'u':
			continue // basura: se ignora en vez de corromper el resto
		}
		grupo[n] = c - '!'
		n++
		if n == 5 {
			emitir(5)
			n = 0
		}
	}
	if n > 1 {
		emitir(n)
	}
	return out
}

// capacidadASCII85 es la reserva inicial de la salida: cuatro bytes por cada
// cinco de entrada. Se divide ANTES de multiplicar y se acota a maxFlujoInflado,
// de modo que una longitud hostil no puede desbordar int ni pedir más memoria de
// la que un flujo puede llegar a ocupar. Es solo una pista: append crece si hace
// falta (los «z» expanden más).
func capacidadASCII85(n int) int {
	if n <= 0 {
		return 0
	}
	return min(n, maxFlujoInflado) / 5 * 4
}

// decodificarRunLength deshace RunLengthDecode (§7.4.5): un byte de longitud
// manda. 0-127 significa «copia los n+1 siguientes»; 129-255 «repite el
// siguiente 257-n veces»; 128 es el fin de datos.
func decodificarRunLength(datos []byte) []byte {
	var out []byte
	for i := 0; i < len(datos); {
		if len(out) > maxFlujoInflado {
			return out[:maxFlujoInflado] // ponytail: se trunca; es una bomba, no un documento
		}
		n := int(datos[i])
		i++
		switch {
		case n == 128:
			return out
		case n < 128:
			fin := min(i+n+1, len(datos))
			out = append(out, datos[i:fin]...)
			i = fin
		default:
			resto := datos[i:]
			if len(resto) == 0 {
				return out
			}
			repetido := resto[0]
			for j := 0; j < 257-n; j++ {
				out = append(out, repetido)
			}
			i++
		}
	}
	return out
}

// descomprimirLZW deshace LZWDecode (§7.4.4). Es el LZW de TIFF: códigos de
// ancho variable de 9 a 12 bits, 256 = reiniciar el diccionario y 257 = fin.
//
// No se usa `compress/lzw` de la stdlib porque su lector MSB reinicia el
// diccionario de otra manera y `EarlyChange`, que aquí es obligatorio y allí no
// existe, adelanta el salto de ancho en un código: con la variante de la stdlib
// la salida se desalinea a mitad de flujo y sale basura sin error.
func descomprimirLZW(datos []byte, temprano bool) []byte {
	const (
		reiniciar = 256
		fin       = 257
		primero   = 258
		maxCodigo = 4096
	)
	tabla := make([][]byte, primero, maxCodigo)
	reset := func() {
		tabla = tabla[:primero]
		for i := range 256 {
			tabla[i] = []byte{byte(i)}
		}
	}
	reset()

	var out []byte
	ancho := 9
	var anterior []byte
	acumulado, bits := uint32(0), 0
	ajuste := 0
	if temprano {
		ajuste = 1
	}
	for _, b := range datos {
		acumulado = acumulado<<8 | uint32(b)
		bits += 8
		for bits >= ancho {
			codigo := int(acumulado>>uint(bits-ancho)) & ((1 << uint(ancho)) - 1)
			bits -= ancho
			switch codigo {
			case fin:
				return out
			case reiniciar:
				reset()
				ancho, anterior = 9, nil
				continue
			}
			var entrada []byte
			switch {
			case codigo < len(tabla):
				entrada = tabla[codigo]
			case anterior != nil:
				// Caso KwKwK: el código aún no está en la tabla y se deduce.
				entrada = append(append([]byte{}, anterior...), anterior[0])
			default:
				return out // flujo roto: no hay de dónde deducir
			}
			out = append(out, entrada...)
			if len(out) > maxFlujoInflado {
				return out[:maxFlujoInflado] // ponytail: se trunca; es una bomba, no un documento
			}
			if anterior != nil && len(tabla) < maxCodigo {
				tabla = append(tabla, append(append([]byte{}, anterior...), entrada[0]))
			}
			anterior = entrada
			if n := len(tabla) + ajuste; n >= 1<<uint(ancho) && ancho < 12 {
				ancho++
			}
		}
	}
	return out
}

// predictorTIFF deshace el predictor 2 (TIFF, §7.4.4.4): cada muestra se guarda
// como diferencia con la de su izquierda en la misma fila y componente. Sin
// byte de tipo por fila, a diferencia de los de PNG.
func predictorTIFF(datos []byte, columnas, colores, bpc int) []byte {
	fila := (columnas*colores*bpc + 7) / 8
	if fila < 1 || colores < 1 || (bpc != 1 && bpc != 2 && bpc != 4 && bpc != 8 && bpc != 16) {
		return datos
	}
	out := append([]byte(nil), datos...)
	for ini := 0; ini < len(out); ini += fila {
		f := out[ini:min(ini+fila, len(out))]
		switch bpc {
		case 8:
			for i := colores; i < len(f); i++ {
				f[i] += f[i-colores]
			}
		case 16:
			for i := 2 * colores; i+1 < len(f); i += 2 {
				v := uint16(f[i])<<8 | uint16(f[i+1])
				v += uint16(f[i-2*colores])<<8 | uint16(f[i-2*colores+1])
				f[i], f[i+1] = byte(v>>8), byte(v) //nolint:gosec // G115: los dos bytes de una muestra de 16 bits
			}
		default: // 1, 2 o 4 bits: se suma muestra a muestra, módulo 2^bpc
			mascara := byte(1<<bpc - 1)
			muestra := func(k int) byte { return f[k*bpc/8] >> (8 - bpc - k*bpc%8) & mascara }
			for k := colores; k < columnas*colores && (k*bpc)/8 < len(f); k++ {
				v := (muestra(k) + muestra(k-colores)) & mascara
				desp := 8 - bpc - k*bpc%8
				f[k*bpc/8] = f[k*bpc/8]&^(mascara<<desp) | v<<desp
			}
		}
	}
	return out
}

// --- Árbol de páginas --------------------------------------------------------

// cargarPaginas recorre /Root → /Pages y aplana los nodos hoja en orden.
func (d *PDFDoc) cargarPaginas() error {
	raiz, ok := d.resolver(d.trailer["Root"]).(pdfDict)
	if !ok {
		return fmt.Errorf("%w: el trailer no tiene /Root", ErrPDFCorrupto)
	}
	d.ramasPerdidas, d.nodosDePaginas = 0, 0
	nodo, ok := d.resolver(raiz["Pages"]).(pdfDict)
	if ok {
		numRaiz := 0
		if r, ok := raiz["Pages"].(pdfRef); ok {
			numRaiz = r.Num
		}
		d.recorrerPaginas(nodo, pdfDict{}, 0, numRaiz, map[int]bool{})
	} else {
		d.ramasPerdidas++
	}
	if len(d.paginas) == 0 && !d.barrido && d.reconstruirXref() {
		// Un árbol que no lleva a ninguna página es un índice que miente: se rehace,
		// como PDFium. Buscar las páginas con él encontraba la hoja y no su contenido.
		return d.cargarPaginas()
	}
	if len(d.paginas) == 0 {
		// El árbol falta o no lleva a ninguna página, pero las páginas pueden
		// estar en el fichero: se buscan por su /Type, como haría quien lo abre a
		// mano, antes de decir que el documento no tiene ninguna.
		d.paginasPorBarrido()
	}
	if len(d.paginas) == 0 {
		if !ok {
			return fmt.Errorf("%w: el catálogo no tiene /Pages", ErrPDFCorrupto)
		}
		return fmt.Errorf("%w: el documento no declara ninguna página", ErrPDFCorrupto)
	}
	return nil
}

// paginasPorBarrido junta, por orden de número de objeto, los diccionarios con
// /Type /Page, con lo que hereden de sus /Parent.
func (d *PDFDoc) paginasPorBarrido() {
	nums := make([]int, 0, len(d.xref))
	for n := range d.xref {
		nums = append(nums, n)
	}
	slices.Sort(nums)
	for _, n := range nums {
		if len(d.paginas) >= maxPaginasArbol {
			return
		}
		nodo, ok := d.resolver(pdfRef{Num: n}).(pdfDict)
		if !ok {
			continue
		}
		if t, _ := d.resolver(nodo["Type"]).(pdfName); t != "Page" {
			continue
		}
		heredado := pdfDict{}
		padre := nodo
		for range maxProfArbolPaginas {
			padre, ok = d.resolver(padre["Parent"]).(pdfDict)
			if !ok {
				break
			}
			for _, k := range atributosHeredables {
				if _, ya := heredado[k]; !ya && padre[k] != nil {
					heredado[k] = padre[k]
				}
			}
		}
		p := d.construirPagina(nodo, heredado)
		p.num = n
		d.paginas = append(d.paginas, p)
	}
}

const (
	maxPaginasArbol     = 20000
	maxProfArbolPaginas = 1024
	// maxNodosArbol acota los nodos /Pages que se abren: uno repetido vale por dos, y veinte
	// niveles de nodos con el mismo hijo dos veces son un millón.
	maxNodosArbol = 100000
)

// atributosHeredables son los que un nodo /Pages pasa a sus hijos (§7.7.3.4). Un
// PDF real declara el MediaBox una vez en la raíz y las páginas no lo repiten.
var atributosHeredables = []pdfName{"MediaBox", "CropBox", "Resources", "Rotate"}

func (d *PDFDoc) recorrerPaginas(nodo, heredado pdfDict, prof, num int, abiertos map[int]bool) {
	// Un árbol circular se corta por los nodos que ya están abiertos; uno absurdamente hondo,
	// por la profundidad. 64 se quedaba corto: hay generadores que encadenan un
	// /Pages por página (deep-pages de qpdf, más de cien niveles).
	if prof > maxProfArbolPaginas || len(d.paginas) > maxPaginasArbol {
		return
	}
	efectivo := pdfDict{}
	maps.Copy(efectivo, heredado)
	for _, k := range atributosHeredables {
		if v, ok := nodo[k]; ok {
			efectivo[k] = v
		}
	}

	tipo, _ := d.resolver(nodo["Type"]).(pdfName)
	hijos, tieneHijos := d.resolver(nodo["Kids"]).(pdfArray)
	if tipo == "Page" || (!tieneHijos && tipo != "Pages") {
		p := d.construirPagina(nodo, efectivo)
		p.num = num
		d.paginas = append(d.paginas, p)
		return
	}
	// Una página o una rama repetida en /Kids se enseña dos veces, como hacen los
	// lectores (no_page_count.pdf de PDFium); lo que no se abre es la que lleva hasta aquí.
	d.nodosDePaginas++
	if abiertos[num] || d.nodosDePaginas > maxNodosArbol {
		return
	}
	if num > 0 {
		abiertos[num] = true
		defer delete(abiertos, num)
	}
	for _, h := range hijos {
		hd, ok := d.resolver(h).(pdfDict)
		if !ok {
			d.ramasPerdidas++
			continue
		}
		hijo := 0
		if r, ok := h.(pdfRef); ok {
			hijo = r.Num
		}
		d.recorrerPaginas(hd, efectivo, prof+1, hijo, abiertos)
	}
}

// construirPagina calcula el tamaño de lo que se ve, aplicando la rotación: una
// página apaisada por /Rotate 90 mide al revés de lo que dice su caja.
func (d *PDFDoc) construirPagina(nodo, heredado pdfDict) PDFPagina {
	completo := pdfDict{}
	maps.Copy(completo, heredado)
	maps.Copy(completo, nodo)

	p := PDFPagina{dict: completo}
	p.media = [4]float64{0, 0, 612, 792} // Letter, por defecto
	if caja, ok := d.cajaOrdenada(completo["MediaBox"]); ok {
		p.media = caja
	}
	// Lo que se enseña es la /CropBox, recortada al papel: es lo que pintan
	// Acrobat, Foxit y PDFium, y pintar la /MediaBox entera sacaba a la vista
	// las marcas de imprenta y el margen que el documento esconde. Una que no
	// toca el papel no recorta nada, como en PDFium.
	p.Caja = p.media
	if caja, ok := d.cajaOrdenada(completo["CropBox"]); ok {
		x0, y0 := max(caja[0], p.media[0]), max(caja[1], p.media[1])
		x1, y1 := min(caja[2], p.media[2]), min(caja[3], p.media[3])
		if x1 > x0 && y1 > y0 {
			p.Caja = [4]float64{x0, y0, x1, y1}
		}
	}
	p.Ancho, p.Alto = p.Caja[2]-p.Caja[0], p.Caja[3]-p.Caja[1]
	if r, ok := comoEntero(d.resolver(completo["Rotate"])); ok {
		// En cuartos de vuelta: uno que no lo es (/Rotate 100) se queda en el
		// anterior, como en PDFium.
		p.Rotacion = ((int(r)/90)%4 + 4) % 4 * 90
		if p.Rotacion == 90 || p.Rotacion == 270 {
			p.Ancho, p.Alto = p.Alto, p.Ancho
		}
	}
	return p
}

// cajaOrdenada lee un rectángulo de página (/MediaBox, /CropBox) con las
// esquinas en cualquier orden, como [x0 y0 x1 y1]. Uno sin superficie no vale.
func (d *PDFDoc) cajaOrdenada(o pdfObj) ([4]float64, bool) {
	caja, ok := d.resolver(o).(pdfArray)
	if !ok || len(caja) < 4 {
		return [4]float64{}, false
	}
	var v [4]float64
	for i := range v {
		v[i] = comoReal(d.resolver(caja[i]))
		if math.Abs(v[i]) > math.MaxUint32 {
			v[i] = 0 // como PDFium: no hay papel de ese tamaño
		}
	}
	r := [4]float64{min(v[0], v[2]), min(v[1], v[3]), max(v[0], v[2]), max(v[1], v[3])}
	return r, r[2] > r[0] && r[3] > r[1]
}

// contenidoDePagina concatena los flujos de contenido de una página. /Contents
// puede ser un flujo o un array de flujos que se leen como uno solo, y un
// operador puede quedar partido entre dos, así que se separan con un espacio.
func (d *PDFDoc) contenidoDePagina(p PDFPagina) ([]byte, error) {
	var partes [][]byte
	switch v := d.resolver(p.dict["Contents"]).(type) {
	case *pdfStream:
		b, err := d.datosDeFlujo(v)
		if err != nil {
			return nil, err
		}
		partes = append(partes, b)
	case pdfArray:
		for _, e := range v {
			st, ok := d.resolver(e).(*pdfStream)
			if !ok {
				continue
			}
			b, err := d.datosDeFlujo(st)
			if err != nil {
				return nil, err
			}
			partes = append(partes, b)
		}
	}
	return bytes.Join(partes, []byte("\n")), nil
}

// --- Conversiones ------------------------------------------------------------

func comoEntero(o pdfObj) (int64, bool) {
	switch v := o.(type) {
	case int64:
		return v, true
	case float64:
		// Uno que no cabe no se convierte: lo que saldría depende de la máquina.
		if math.Abs(v) < math.MaxInt64 {
			return int64(v), true
		}
	}
	return 0, false
}

func comoInt(o pdfObj) (int, bool) {
	v, ok := comoEntero(o)
	if !ok {
		return 0, false
	}
	return intDesdeInt64(v)
}

func intDesdeInt64(v int64) (int, bool) {
	if v < math.MinInt || v > math.MaxInt {
		return 0, false
	}
	return int(v), true
}

// comoReal convierte un número del PDF a float64. Lo que no es un número vale 0:
// no devuelve un «se pudo» porque ningún sitio lo miraba —en un flujo de
// contenido un operando que no es número es un fichero roto y el 0 es la
// degradación que ya se quería—, y un resultado que nadie usa solo obliga a
// escribir `, _` en cada llamada.
func comoReal(o pdfObj) float64 {
	switch v := o.(type) {
	case int64:
		return float64(v)
	case float64:
		return v
	}
	return 0
}

// --- Léxico ------------------------------------------------------------------

// pdfLexer recorre bytes de PDF. Trabaja sobre el buffer sin copiarlo.
type pdfLexer struct {
	buf []byte
	pos int
	// prof es cuántos arrays y diccionarios hay abiertos ahora mismo.
	prof int
	// anomalias cuenta lo que se toleró: un delimitador suelto, un byte que no
	// es nada, una clave que no es un nombre, un diccionario o un array sin
	// cerrar. Leer sigue igual; lo mira quien necesita saber si el fichero lo
	// leería también un lector estricto (estructuraSana).
	anomalias int
}

func esEspacioPDF(c byte) bool {
	return c == 0 || c == '\t' || c == '\n' || c == '\f' || c == '\r' || c == ' '
}

// esDelimitadorPDF: los caracteres que cortan un token (§7.2.2).
func esDelimitadorPDF(c byte) bool {
	switch c {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

func (lx *pdfLexer) byteActual() byte {
	if lx.pos < len(lx.buf) {
		return lx.buf[lx.pos]
	}
	return 0
}

// saltarEspacios avanza sobre blancos y comentarios («% hasta fin de línea»).
func (lx *pdfLexer) saltarEspacios() {
	for lx.pos < len(lx.buf) {
		c := lx.buf[lx.pos]
		if esEspacioPDF(c) {
			lx.pos++
			continue
		}
		if c == '%' {
			for lx.pos < len(lx.buf) && lx.buf[lx.pos] != '\n' && lx.buf[lx.pos] != '\r' {
				lx.pos++
			}
			continue
		}
		return
	}
}

// aceptaPalabra consume la palabra clave si viene ahora mismo.
func (lx *pdfLexer) aceptaPalabra(p string) bool {
	lx.saltarEspacios()
	if !bytes.HasPrefix(lx.buf[lx.pos:], []byte(p)) {
		return false
	}
	fin := lx.pos + len(p)
	// Debe terminar en delimitador o espacio: «endstream» no es «end».
	if fin < len(lx.buf) && !esEspacioPDF(lx.buf[fin]) && !esDelimitadorPDF(lx.buf[fin]) {
		return false
	}
	lx.pos = fin
	return true
}

// entero lee el siguiente número entero, saltando lo que haya antes.
func (lx *pdfLexer) entero() (int64, bool) {
	lx.saltarEspacios()
	inicio := lx.pos
	if lx.byteActual() == '+' || lx.byteActual() == '-' {
		lx.pos++
	}
	digitos := lx.pos
	for lx.pos < len(lx.buf) && lx.buf[lx.pos] >= '0' && lx.buf[lx.pos] <= '9' {
		lx.pos++
	}
	if lx.pos == digitos {
		lx.pos = inicio
		return 0, false
	}
	return enteroEscrito(lx.buf[inicio:lx.pos])
}

// enteroEscrito es el valor de un signo opcional seguido de cifras; falso si no cabe en un int.
//
// Un PDF es casi todo números, y así no se copia cada uno a un texto para leerlo. Además CodeQL
// no distingue los números de una lista de los bytes de un texto, y con strconv.ParseInt seguía
// los del fichero hasta cualquier conversión de un byte: cincuenta avisos falsos.
func enteroEscrito(b []byte) (int64, bool) {
	negativo := b[0] == '-'
	if negativo || b[0] == '+' {
		b = b[1:]
	}
	var v int64 // en negativo, que llega uno más lejos
	for _, c := range b {
		cifra := int64(c - '0')
		if v < (math.MinInt+cifra)/10 {
			return 0, false
		}
		v = v*10 - cifra
	}
	if negativo {
		return v, true
	}
	return -v, v != math.MinInt
}

// --- Análisis sintáctico -----------------------------------------------------

// parsearObjeto lee un objeto PDF completo en la posición actual.
func (d *PDFDoc) parsearObjeto(lx *pdfLexer) (pdfObj, error) {
	lx.saltarEspacios()
	if lx.pos >= len(lx.buf) {
		return nil, fmt.Errorf("%w: fin de fichero inesperado", ErrPDFCorrupto)
	}
	switch c := lx.buf[lx.pos]; {
	case c == '<' && lx.pos+1 < len(lx.buf) && lx.buf[lx.pos+1] == '<':
		return d.parsearDiccionario(lx)
	case c == '<':
		return lx.cadenaHex(), nil
	case c == '(':
		return lx.cadenaLiteral(), nil
	case c == '/':
		return lx.nombre(), nil
	case c == '[':
		return d.parsearArray(lx)
	case c == ']' || c == '>' || c == '}':
		lx.pos++ // delimitador suelto: se consume para no atascar el bucle
		lx.anomalias++
		return pdfNull{}, nil
	case lx.aceptaPalabra("true"):
		return true, nil
	case lx.aceptaPalabra("false"):
		return false, nil
	case lx.aceptaPalabra("null"):
		return pdfNull{}, nil
	default:
		return d.parsearNumeroOReferencia(lx)
	}
}

// parsearNumeroOReferencia distingue «12» de «12 0 R» mirando hacia delante: sin
// ese salto atrás, una referencia se leería como dos enteros sueltos.
func (d *PDFDoc) parsearNumeroOReferencia(lx *pdfLexer) (pdfObj, error) {
	inicio := lx.pos
	// `esReal` y no `real`: llamarlo `real` tapa el builtin homónimo.
	num, esReal, ok := lx.numero()
	if !ok {
		lx.pos = inicio + 1 // byte no reconocido: avanzar para no colgarse
		lx.anomalias++
		return pdfNull{}, nil
	}
	// Solo un ENTERO puede ser el principio de «12 0 R». La aserción se comprueba
	// en vez de darse por hecha: hoy `numero` devuelve int64 siempre que esReal sea
	// falso, pero eso es un acuerdo entre dos funciones, no algo que el tipo diga,
	// y una aserción a ciegas se convierte en pánico el día que deje de cumplirse.
	entero, esEntero := num.(int64)
	if esReal || !esEntero {
		return num, nil
	}
	guardado := lx.pos
	if gen, ok := lx.entero(); ok {
		if lx.aceptaPalabra("R") {
			return pdfRef{Num: int(entero), Gen: int(gen)}, nil
		}
	}
	lx.pos = guardado
	return num, nil
}

// numero lee un entero o un real. Devuelve además si tenía parte decimal.
func (lx *pdfLexer) numero() (pdfObj, bool, bool) {
	lx.saltarEspacios()
	inicio := lx.pos
	if lx.byteActual() == '+' || lx.byteActual() == '-' {
		lx.pos++
	}
	hayDigitos, hayPunto := false, false
	for lx.pos < len(lx.buf) {
		c := lx.buf[lx.pos]
		if c >= '0' && c <= '9' {
			hayDigitos = true
			lx.pos++
			continue
		}
		if c == '.' && !hayPunto {
			hayPunto = true
			lx.pos++
			continue
		}
		break
	}
	if !hayDigitos && !hayPunto {
		lx.pos = inicio
		return nil, false, false
	}
	if !hayPunto {
		if v, cabe := enteroEscrito(lx.buf[inicio:lx.pos]); cabe {
			return v, false, true
		}
	}
	// Un entero que no cabe (el alto de una /BBox de veinticuatro cifras) es un real enorme.
	// Sin él se leían sus cifras una a una, y lo que iba detrás en la lista se corría.
	v, err := strconv.ParseFloat(string(lx.buf[inicio:lx.pos]), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return nil, false, false
	}
	// El mayor real que pide la norma (ISO 32000-1, anexo C).
	return min(max(v, -math.MaxFloat32), math.MaxFloat32), true, true
}

// nombre lee /Nombre, deshaciendo los escapes «#xx».
func (lx *pdfLexer) nombre() pdfName {
	lx.pos++ // '/'
	var out []byte
	for lx.pos < len(lx.buf) {
		c := lx.buf[lx.pos]
		if esEspacioPDF(c) || esDelimitadorPDF(c) {
			break
		}
		if c == '#' && lx.pos+2 < len(lx.buf) {
			alto, ok1 := valorHex(lx.buf[lx.pos+1])
			bajo, ok2 := valorHex(lx.buf[lx.pos+2])
			if ok1 && ok2 {
				out = append(out, alto<<4|bajo)
				lx.pos += 3
				continue
			}
		}
		out = append(out, c)
		lx.pos++
	}
	return pdfName(out)
}

// cadenaLiteral lee «(texto)» con paréntesis anidados y escapes de barra.
func (lx *pdfLexer) cadenaLiteral() pdfString {
	lx.pos++ // '('
	var out []byte
	nivel := 1
	for lx.pos < len(lx.buf) {
		c := lx.buf[lx.pos]
		lx.pos++
		switch c {
		case '\\':
			if b, hay := lx.escapeLiteral(); hay {
				out = append(out, b)
			}
		case '(':
			nivel++
			out = append(out, c)
		case ')':
			nivel--
			if nivel == 0 {
				return out
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}

// escapeLiteral resuelve lo que viene detrás de una barra invertida dentro de
// «(...)» y devuelve el byte que aporta a la cadena. El segundo resultado es
// falso cuando NO aporta ninguno: la continuación de línea («\» seguido de salto)
// y la barra final de un fichero truncado.
func (lx *pdfLexer) escapeLiteral() (byte, bool) {
	if lx.pos >= len(lx.buf) {
		return 0, false
	}
	e := lx.buf[lx.pos]
	lx.pos++
	switch e {
	case 'n':
		return '\n', true
	case 'r':
		return '\r', true
	case 't':
		return '\t', true
	case 'b':
		return '\b', true
	case 'f':
		return '\f', true
	case '\n': // continuación de línea: no aporta carácter
		return 0, false
	case '\r':
		if lx.byteActual() == '\n' {
			lx.pos++ // CRLF cuenta como UN salto
		}
		return 0, false
	}
	if e < '0' || e > '7' {
		return e, true // \( \) \\ y cualquier otro: el carácter, literal
	}
	// Octal de hasta tres dígitos. Tres dígitos llegan hasta \777 = 511, que no
	// cabe en un byte: la especificación (§7.3.4.2) dice que el desbordamiento por
	// arriba se IGNORA, así que se enmascaran los 8 bits bajos. La máscara está
	// escrita a propósito en vez de dejarla implícita en la conversión: así se ve
	// que el recorte es la regla de la norma y no un descuido.
	v := int(e - '0')
	for k := 0; k < 2 && lx.pos < len(lx.buf); k++ {
		o := lx.buf[lx.pos]
		if o < '0' || o > '7' {
			break
		}
		v = v*8 + int(o-'0')
		lx.pos++
	}
	return byte(v & 0xFF), true
}

// cadenaHex lee «<48656C6C6F>».
func (lx *pdfLexer) cadenaHex() pdfString {
	lx.pos++ // '<'
	inicio := lx.pos
	for lx.pos < len(lx.buf) && lx.buf[lx.pos] != '>' {
		lx.pos++
	}
	datos := lx.buf[inicio:lx.pos]
	if lx.pos < len(lx.buf) {
		lx.pos++ // '>'
	}
	return decodificarHexASCII(datos)
}

func (d *PDFDoc) parsearArray(lx *pdfLexer) (pdfObj, error) {
	lx.pos++ // '['
	if lx.prof >= maxAnidadoObjeto {
		return nil, errAnidadoDemasiado
	}
	lx.prof++
	defer func() { lx.prof-- }()
	out := pdfArray{}
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			lx.anomalias++
			return out, nil // array sin cerrar: se devuelve lo leído
		}
		if lx.buf[lx.pos] == ']' {
			lx.pos++
			return out, nil
		}
		antes := lx.pos
		o, err := d.parsearObjeto(lx)
		if errors.Is(err, errAnidadoDemasiado) {
			return nil, err
		}
		if errors.Is(err, ErrPDFCorrupto) {
			// Fichero truncado dentro del array: se entrega lo leído, igual que en
			// el corte de arriba. La condición mira el error CONCRETO en vez de
			// «err != nil» para que cualquier fallo nuevo que aparezca aquí salga
			// hacia arriba en lugar de perderse en silencio.
			lx.anomalias++
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if lx.pos == antes { // sin avance: cortar para no girar en vacío
			lx.pos++
			lx.anomalias++
			continue
		}
		out = append(out, o)
	}
}

func (d *PDFDoc) parsearDiccionario(lx *pdfLexer) (pdfObj, error) {
	lx.pos += 2 // '<<'
	if lx.prof >= maxAnidadoObjeto {
		return nil, errAnidadoDemasiado
	}
	lx.prof++
	defer func() { lx.prof-- }()
	out := pdfDict{}
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			lx.anomalias++
			return out, nil
		}
		if lx.buf[lx.pos] == '>' {
			lx.pos++
			if lx.byteActual() == '>' {
				lx.pos++
			} else {
				lx.anomalias++
			}
			return out, nil
		}
		if bytes.HasPrefix(lx.buf[lx.pos:], []byte("<<")) {
			// Un `<<` de más (`<< << /Type …`): sobra el signo, no lo que trae dentro.
			// PDFium y Poppler lo leen así.
			lx.anomalias++
			lx.pos += 2
			continue
		}
		if lx.buf[lx.pos] != '/' {
			// Clave que no es un nombre: el diccionario está mal formado. Se salta
			// el valor y se sigue, que es preferible a perder el objeto entero.
			lx.anomalias++
			antes := lx.pos
			_, err := d.parsearObjeto(lx)
			if errors.Is(err, errAnidadoDemasiado) {
				return nil, err
			}
			if err != nil || lx.pos == antes {
				lx.pos++
			}
			continue
		}
		clave := lx.nombre()
		valor, err := d.parsearObjeto(lx)
		if errors.Is(err, errAnidadoDemasiado) {
			return nil, err
		}
		if errors.Is(err, ErrPDFCorrupto) {
			// Mismo criterio que en parsearArray: el fichero se acabó a mitad del
			// diccionario y se devuelven las claves que sí se leyeron. Cualquier
			// otro error se propaga en vez de tragarse.
			lx.anomalias++
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out[clave] = valor
	}
}
