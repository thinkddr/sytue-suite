// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Ensamblador de PDF: toma páginas de uno o varios documentos ya abiertos por
// `pdfread.go` y escribe un PDF nuevo con ellas. Es la base de la ola P4 del
// roadmap —combinar, dividir, reordenar, rotar, borrar y extraer páginas— y de
// todo lo que después necesite reescribir el fichero.
//
// Lo caro aquí no es cortar páginas: es COPIAR EL GRAFO que cada página arrastra.
// Una página no se basta a sí misma —sus fuentes, imágenes, XObjects y espacios
// de color son referencias indirectas a otros objetos, que a su vez referencian
// más— así que copiar una página es recorrer su grafo entero, traer cada objeto
// alcanzable y renumerarlo en el documento destino. Copiar solo el diccionario
// de la página produce un PDF que abre y sale en blanco.
//
// Dos cortes deliberados en ese recorrido:
//
//   - **/Parent**, que apunta hacia ARRIBA. Seguirlo arrastraría el árbol de
//     páginas del origen entero —incluidas las páginas que no se querían— y
//     además cerraría un ciclo. Se sustituye por el /Pages del destino.
//   - **/Annots** se conserva, porque ahí viven las anotaciones y los campos de
//     formulario: perderlos al reordenar páginas sería destruir trabajo.
//
// Sin dependencias nuevas, como el resto del motor: los flujos se copian tal
// cual, sin descomprimir ni recomprimir, que además de barato evita degradar
// imágenes en cada guardado.
package pdf

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// objetoSalida es un objeto del documento en construcción SIN serializar. Se
// guarda el valor y no sus bytes porque la serialización es lo último que puede
// pasar: al cifrar, cada cadena y cada flujo se transforman con una clave que
// depende del número de objeto, y sobre bytes ya escritos no hay forma de
// distinguir una cadena de un nombre.
type objetoSalida struct {
	valor pdfObj
	// flujo son los datos del stream ya en CLARO. nil = el objeto no es un stream.
	flujo []byte
	// esFlujo distingue un stream de cuerpo vacío de un objeto que no lo es.
	esFlujo bool
}

// PDFEnsamblador construye un PDF nuevo a partir de páginas de otros.
//
//nolint:revive // Preserve the existing public PDF model used by backend compatibility aliases.
type PDFEnsamblador struct {
	// cuerpos[i] es el objeto número i+1.
	cuerpos []objetoSalida
	// cifrado, si no es nil, protege el documento resultante. Ver pdfprotect.go.
	cifrado *cifradorPDF
	// paginas son los números de objeto de las páginas añadidas, en orden.
	paginas []int
	// deFichero es el marcador con el que entra cada documento al unirlos (CombinarPDFConNombres).
	deFichero map[*PDFDoc]nodoDeIndice
	// copiados evita duplicar un objeto compartido entre páginas (la fuente que
	// usan las veinte páginas de un documento se copia UNA vez).
	copiados map[origenObj]int
	// pendientes conserva el diccionario de cada página para poder modificarlo
	// después de copiarla (superponer una capa).
	pendientes []paginaPendiente
	// extrasCatalogo son entradas que se añaden al /Catalog al cerrar: /AcroForm
	// de los formularios, /OCProperties de las capas, /MarkInfo del etiquetado.
	extrasCatalogo pdfDict
	// parches modifican objetos concretos al copiarlos. Ver Parchear.
	parches map[origenObj]parcheObjeto
	// sinSusFuentes: se ha pedido sacar alguna fuente del fichero (pdfoptimizarfuente.go).
	sinSusFuentes bool
	// ocultaCampos: un botón ha ocultado alguno, y un PDF/A no los admite (pdfform.go).
	ocultaCampos bool
	// sobran son claves que no se copian de ningún diccionario (pdfoptimizar.go).
	sobran map[pdfName]bool
	// proteccionDe es de quién hereda la protección, si no es de sus páginas.
	proteccionDe *PDFDoc
	// comprimir, si no es nil, pasa cada flujo copiado por el optimizador, y
	// el resultado se escribe compacto (pdfcompactar.go).
	comprimir *ajustesCompresion
	// capas, si no es nil, cambia las capas del documento (pdfcapascambiar.go).
	capas *cambioDeCapas
	// otros son los diccionarios del origen que viajan cambiados, por el que había.
	otros map[uintptr]pdfDict
	// lineal lo escribe para verse antes en una web (pdflineal.go).
	lineal bool
	// reemplazos sustituye el CUERPO de un flujo del origen por otros bytes
	// (número de objeto en el origen → datos nuevos). Lo usa la sustitución de
	// imágenes: cambiar el diccionario con un parche y dejar el cuerpo viejo
	// produciría un objeto que se contradice a sí mismo.
	reemplazos map[int][]byte
	// paginaReservada son los números apartados para una página del origen que
	// alguien referencia (un enlace, un marcador, el /P de un widget) antes de
	// que se añada, o aunque no se añada nunca. Ver copiarObjeto.
	paginaReservada map[int]bool
	// sinCatalogo impide conservar el catálogo de origen. Lo piden censurar y
	// sanear, que existen para que NO viaje nada que no se haya pedido.
	sinCatalogo bool
	// sinMarcasDeCapa deja sin su marca las capas puestas (copiarMarcaDeCapa). Lo piden
	// censurar y limpiar los metadatos.
	sinMarcasDeCapa bool
	// excluidos son objetos del origen que NO viajan aunque algo los enlace: un
	// campo que censurar quita, y que su hermano conservado nombraría por /Kids.
	// La referencia queda a null, y en un array desaparece.
	excluidos map[origenObj]bool
	// soloCatalogo, si no es nil, deja conservar del catálogo SOLO lo que
	// acepta. Lo pide censurar (catalogoSinTexto).
	soloCatalogo func(doc *PDFDoc, k pdfName, v pdfObj) bool
	// fallo es el primer error al copiar algo que no se debe escribir mal: Bytes
	// lo devuelve en vez de un fichero.
	fallo error
	// origenAnexo es el documento sobre el que se anexa (pdfanexo.go): lo que no
	// está entre los objetos nuevos se lee de él.
	origenAnexo *PDFDoc
	// sinLetra es que algún campo se ha quedado sin su texto dibujado porque ninguna letra
	// sabe escribirlo: el formulario tiene que pedir al lector que lo dibuje (aplicarApariencia).
	sinLetra bool
	// aplanarLoQueSePueda deja sin dibujar, en vez de negarse, el comentario que ninguna letra
	// nuestra sabe escribir: lo pide quien lo cuenta de otra manera (pdfresumen.go).
	aplanarLoQueSePueda bool
	// ver son las anotaciones que se funden al aplanar; las demás se quitan.
	ver QueSeImprime
	// filtrosDeArchivo pasa a FlateDecode los flujos con un filtro que PDF/A no
	// admite (filtrosParaArchivo, pdfarchivo.go).
	filtrosDeArchivo bool
	// letras, si no es nil, completa las fuentes que no van en el fichero (pdfincrustar.go).
	letras *letrasQueFaltan
	// archivo prepara la copia como PDF/A (pdfarchivar.go).
	archivo *archivador
	// grises, si no es nil, pasa a escala de grises lo que se copia (pdfgrises.go).
	grises *aGrises
	// tamano, si no es nil, lleva los destinos a donde queda lo que señalan (pdftamano.go).
	tamano *cambioDeTamano
	// guardar y restaurar son los flujos «q» y «Q» con los que anadirAlContenido
	// envuelve lo que había en una página; uno de cada para todo el documento.
	guardar, restaurar int
	// enClaro: el resultado va sin protección aunque la tuviera el documento de
	// sus páginas. Sin él, la HEREDA (pdfprotegido.go). Lo piden quitar la
	// protección, archivar y la reescritura con que se firma.
	enClaro bool
	// parteArchivo es la parte de PDF/A que declara el resultado, si declara
	// alguna: la 1 no admite flujos de objetos (pdfcompactar.go).
	parteArchivo string
	// propiedades son las que lleva una copia que no conserva el catálogo (PrepararArchivoPDF).
	propiedades huellaDelDocumento
	// version es la que dice la cabecera; vacía, la 1.7.
	version string
	// imagenes son las imágenes ya escritas, por la huella de su fichero: la
	// firma escaneada que se pone en las cincuenta páginas de un contrato viaja
	// una vez, y cada página la nombra.
	imagenes map[[sha256.Size]byte]imagenEscrita
	// reparto es la operación que cambia las páginas, y union, lo que hay que
	// ajustar en lo copiado de cada documento que se une (pdfreparto.go).
	reparto reparto
	union   map[*PDFDoc]ajusteDeUnion
	// base es el documento al que se le insertan páginas: el resultado sigue
	// siendo él, aunque la primera página sea otra. repetidas es él mismo leído
	// otra vez, para las páginas suyas que se duplican.
	base, repetidas *PDFDoc
	// sustituidas son las páginas de `base` que ocupan otras (pdfreemplazar.go): lo que
	// lleva a ellas sigue valiendo.
	sustituidas map[int]bool
	// deArticulos son los objetos de los artículos de cada documento (pdfarticulos.go).
	deArticulos map[*PDFDoc]map[int]bool
}

// imagenEscrita es el XObject de una imagen ya escrita y su tamaño en píxeles.
type imagenEscrita struct {
	num         int
	ancho, alto float64
}

// parcheObjeto modifica un objeto ya copiado, justo antes de escribirlo. Recibe
// el ensamblador para poder crear objetos nuevos (una apariencia, por ejemplo).
type parcheObjeto func(e *PDFEnsamblador, dict pdfDict)

// origenObj identifica un objeto por documento de origen y número, para que
// combinar dos PDF distintos no confunda su objeto 5 con el objeto 5 del otro.
type origenObj struct {
	doc *PDFDoc
	num int
}

// NuevoEnsambladorPDF crea un ensamblador vacío.
func NuevoEnsambladorPDF() *PDFEnsamblador {
	return &PDFEnsamblador{copiados: map[origenObj]int{}}
}

// NumPaginas indica cuántas páginas se han añadido.
func (e *PDFEnsamblador) NumPaginas() int { return len(e.paginas) }

// reservar aparta un número de objeto y devuelve su índice (1-based). El cuerpo
// se rellena después: hace falta reservar ANTES de recorrer el grafo para que un
// objeto que se referencia a sí mismo por un ciclo no se copie sin fin.
func (e *PDFEnsamblador) reservar() int {
	e.cuerpos = append(e.cuerpos, objetoSalida{valor: pdfNull{}})
	return len(e.cuerpos)
}

// opcionesPagina ajusta cómo se copia una página. El valor cero es «cópiala tal
// cual», que es lo que quiere todo el mundo menos la censura.
type opcionesPagina struct {
	// num es el número de objeto ya apartado para la página; 0, el que le toque.
	num int
	// contenido, si no es nil, SUSTITUYE el flujo de contenido de la página y el
	// original no se copia. Ese «no se copia» es la mitad de la garantía de
	// RedactarPDF: un objeto que se copia y luego se deja sin apuntar se escribe
	// igual en el fichero, así que el texto censurado seguiría dentro y a un
	// editor hexadecimal de distancia.
	contenido []byte
	// contents, si no es nil, sustituye la lista de flujos de /Contents (en objetos
	// del documento ORIGEN): lo que no está en ella no se copia.
	contents pdfArray
	// annots, si no es nil, sustituye la lista de anotaciones (en objetos del
	// documento ORIGEN, todavía sin copiar). Vacía deja la página sin ninguna.
	annots pdfArray
	// recursos, si no es nil, SUSTITUYE los /Resources de la página y los de origen
	// no se copian (en el destino ya, con sus referencias resueltas). Los originales
	// pueden ser compartidos entre páginas y llevar una imagen que se ha rehecho.
	recursos pdfDict
}

// AnadirPagina copia la página `indice` de `doc` al documento en construcción.
// La rotación se aplica sobre la que ya tuviera la página (0, 90, 180 o 270).
func (e *PDFEnsamblador) AnadirPagina(doc *PDFDoc, indice, rotacionExtra int) error {
	return e.anadirPagina(doc, indice, rotacionExtra, opcionesPagina{})
}

// sustituye dice si esa entrada de la página la ponen las opciones, y la original NO se copia. La
// miniatura es una foto de la página ANTERIOR al cambio.
func (o opcionesPagina) sustituye(clave pdfName) bool {
	switch clave {
	case "Contents", "Thumb":
		return o.contenido != nil
	case "Resources":
		return o.recursos != nil
	}
	return false
}

func (e *PDFEnsamblador) anadirPagina(doc *PDFDoc, indice, rotacionExtra int, opts opcionesPagina) error {
	p, err := doc.Pagina(indice)
	if err != nil {
		return err
	}

	num := opts.num
	if num == 0 {
		num = e.numeroDePagina(doc, p)
	}
	e.paginas = append(e.paginas, num)

	// El diccionario de la página se copia entrada por entrada, saltando lo que
	// no debe viajar y resolviendo el resto del grafo.
	dst := pdfDict{}
	for _, k := range clavesOrdenadas(p.dict) {
		switch {
		case claveQueNoViaja(k), e.sobran[k], e.archivo.sobra(doc, k, p.dict), opts.sustituye(k):
			continue
		case k == "Rotate", k == "B":
			continue // se recalcula abajo, y /B la pone articulosQueQuedan
		case k == "Contents" && opts.contents != nil:
			dst[k] = e.copiarValor(doc, opts.contents)
			continue
		case k == "Annots" && opts.annots != nil:
			if len(opts.annots) > 0 {
				dst[k] = e.copiarValor(doc, opts.annots)
			}
			continue
		}
		dst[k] = e.copiarValor(doc, p.dict[k])
	}
	e.ajustarCopia(doc, p.dict, dst)
	e.copiarMarcaDeIndice(doc, p.dict, dst)
	dst["Type"] = pdfName("Page")
	if opts.contenido != nil {
		numFlujo := e.reservar()
		e.cuerpos[numFlujo-1] = objetoSalida{valor: pdfDict{}, flujo: opts.contenido, esFlujo: true}
		dst["Contents"] = pdfRef{Num: numFlujo}
	}

	if opts.recursos != nil {
		dst["Resources"] = opts.recursos
	}

	// MediaBox explícito: en el origen podía venir heredado del nodo /Pages, y
	// ese nodo no viaja. Sin esto la página saldría con el tamaño por defecto.
	if _, hay := dst["MediaBox"]; !hay {
		// La de origen, SIN rotar, y no lo que se ve: una /CropBox no es el papel.
		dst["MediaBox"] = pdfArray{p.media[0], p.media[1], p.media[2], p.media[3]}
	}
	if r := ((p.Rotacion+rotacionExtra)%360 + 360) % 360; r != 0 {
		dst["Rotate"] = int64(r)
	}

	e.pendientes = append(e.pendientes, paginaPendiente{num: num, dict: dst, origen: doc, p: p, indice: indice})
	e.cuerpos[num-1] = objetoSalida{valor: dst}
	return nil
}

// anadirPaginaEnBlanco añade una página vacía que se ve del tamaño de `modelo`.
func (e *PDFEnsamblador) anadirPaginaEnBlanco(doc *PDFDoc, modelo PDFPagina) {
	num := e.reservar()
	c := modelo.Caja
	dict := pdfDict{
		"Type":      pdfName("Page"),
		"MediaBox":  pdfArray{c[0], c[1], c[2], c[3]},
		"Resources": pdfDict{},
	}
	if modelo.Rotacion != 0 {
		dict["Rotate"] = int64(modelo.Rotacion)
	}
	if u, hay := modelo.dict["UserUnit"]; hay {
		dict["UserUnit"] = e.copiarValor(doc, u)
	}
	e.paginas = append(e.paginas, num)
	e.pendientes = append(e.pendientes, paginaPendiente{num: num, dict: dict})
	e.cuerpos[num-1] = objetoSalida{valor: dict}
}

// numeroDePagina da el número de objeto de la página en el documento nuevo.
//
// La página se registra como cualquier otro objeto copiado: así un enlace, un
// marcador o el /P de un widget que la nombran apuntan a ESTA página y no a una
// copia suelta fuera del árbol, que es lo que pasaba —el enlace del índice
// llevaba a una página que ningún lector enseña—. Si alguien la nombró antes de
// añadirla, se usa el número que copiarObjeto le reservó.
func (e *PDFEnsamblador) numeroDePagina(doc *PDFDoc, p PDFPagina) int {
	llave := origenObj{doc: doc, num: p.num}
	num, yaReservada := e.copiados[llave]
	if p.num == 0 || !yaReservada || !e.paginaReservada[num] {
		// Sin número de origen, la primera vez, o la misma página añadida dos
		// veces (la segunda es una copia más y no se registra).
		num = e.reservar()
		if p.num != 0 && !yaReservada {
			e.copiados[llave] = num
		}
	}
	delete(e.paginaReservada, num)
	return num
}

// paginaPendiente guarda la página copiada SIN serializar del todo, para que una
// capa posterior pueda tocar su diccionario en vez de parchear bytes. Editar el
// texto ya serializado parecía más simple y no lo era: cuando /Resources es una
// referencia indirecta, inyectar otra entrada produce la clave DUPLICADA y el
// recurso nuevo se pierde sin dar ningún error.
type paginaPendiente struct {
	num    int
	dict   pdfDict
	origen *PDFDoc
	p      PDFPagina
	// indice es el lugar de la página en su documento, desde 0.
	indice int
	// sustituye es la página del documento base que ocupa esta, desde 1; 0, ninguna.
	sustituye int
	// envuelta: su contenido ya va cerrado (cerrarContenido).
	envuelta bool
}

// enBase es el lugar que tiene la página en el documento base, o tenía la que ocupa.
func (pp *paginaPendiente) enBase(base *PDFDoc) (int, bool) {
	if pp.sustituye > 0 {
		return pp.sustituye - 1, true
	}
	return pp.indice, pp.origen == base
}

// anadirAlContenido pone el flujo `ref` detrás del contenido de la página, que
// es dibujarlo encima, o delante si va `debajo`. El /Contents puede ser un flujo,
// una matriz o una referencia a una matriz (§7.3.10, §7.7.3.3): en el último
// caso se toman sus elementos, porque una matriz dentro de otra no es contenido
// que lea nadie, y la página se quedaba sin su dibujo o en blanco.
//
// Lo que va primero queda entre «q» y «Q», como hacen qpdf y Acrobat al
// superponer: un contenido que acaba con un recorte, un `cm` o un color sin
// restaurar —es frecuente— recortaba o movía lo que se le añade detrás, y lo
// añadido delante no debe cambiar cómo se dibuja la página.
func (e *PDFEnsamblador) anadirAlContenido(pp *paginaPendiente, ref pdfRef, debajo bool) {
	restaurar := pdfRef{Num: e.flujoDeEstado(&e.restaurar, "\nQ\n")}
	if !debajo && !pp.envuelta && pp.origen != nil {
		restaurar = e.cerrarContenido(pp, restaurar)
	}
	ya := e.flujosDe(pp)
	contenido := make(pdfArray, 0, len(ya)+3)
	contenido = append(contenido, pdfRef{Num: e.flujoDeEstado(&e.guardar, "q\n")})
	if debajo {
		contenido = append(contenido, ref, restaurar)
		pp.dict["Contents"] = append(contenido, ya...)
		return
	}
	contenido = append(contenido, ya...)
	pp.dict["Contents"] = append(contenido, restaurar, ref)
	pp.envuelta = true
}

// flujosDe son los de /Contents, de uno en uno.
func (e *PDFEnsamblador) flujosDe(pp *paginaPendiente) pdfArray {
	actual := pp.dict["Contents"]
	if arr, ok := e.deSalida(actual).(pdfArray); ok {
		return arr
	}
	if actual == nil {
		return nil
	}
	return pdfArray{actual}
}

// prepararContenido pone esos operadores delante de lo que ya se dibuja, y mandan sobre todo
// ello: un «cm» mueve la página entera.
func (e *PDFEnsamblador) prepararContenido(pp *paginaPendiente, delante string) {
	restaurar := e.cerrarContenido(pp, pdfRef{Num: e.flujoDeEstado(&e.restaurar, "\nQ\n")})
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: pdfDict{}, flujo: []byte("q\n" + delante), esFlujo: true}
	pp.dict["Contents"] = append(append(pdfArray{pdfRef{Num: num}}, e.flujosDe(pp)...), restaurar)
	pp.envuelta = true
}

// flujoDeEstado es el flujo con solo ese operador, uno para todo el documento.
func (e *PDFEnsamblador) flujoDeEstado(num *int, operador string) int {
	if *num == 0 {
		*num = e.reservar()
		e.cuerpos[*num-1] = objetoSalida{valor: pdfDict{}, flujo: []byte(operador), esFlujo: true}
	}
	return *num
}

// cerrarContenido prepara lo que ya había en la página para escribir detrás, y devuelve el
// flujo que lo cierra. Con un q sin su Q, el Q del envoltorio cerraba ese y no el nuestro, y
// la numeración salía donde la dejara el último «cm»; con una cadena o una imagen sin
// cerrar, se la tragaba entera y no salía. Lo primero se arregla cerrando los que falten; lo
// segundo, metiendo el contenido en un formulario, de donde no puede salir.
func (e *PDFEnsamblador) cerrarContenido(pp *paginaPendiente, normal pdfRef) pdfRef {
	contenido := e.contenidoCopiado(pp, pp.dict["Contents"])
	abiertos, ok := pp.origen.contenidoSeCierra(contenido)
	switch {
	case !ok:
		num := e.reservar()
		m := pp.p.media
		e.cuerpos[num-1] = objetoSalida{valor: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "BBox": pdfArray{m[0], m[1], m[2], m[3]},
			"Resources": e.copiaDeSalida(pp.dict["Resources"]), "Filter": pdfName("FlateDecode"),
		}, flujo: comprimirFlate(contenido), esFlujo: true}
		llamada := e.reservar()
		e.cuerpos[llamada-1] = objetoSalida{valor: pdfDict{}, flujo: []byte("/" + nombreContenidoEnvuelto + " Do\n"), esFlujo: true}
		pp.dict["Contents"] = pdfRef{Num: llamada}
		pp.dict["Resources"] = pdfDict{"XObject": pdfDict{nombreContenidoEnvuelto: pdfRef{Num: num}}}
	case abiertos > 0:
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: pdfDict{}, flujo: []byte("\n" + strings.Repeat("Q\n", abiertos+1)), esFlujo: true}
		return pdfRef{Num: num}
	}
	return normal
}

// contenidoCopiado junta los flujos de contenido de una página ya copiada. El que no se
// puede leer se salta, como al pintarla.
func (e *PDFEnsamblador) contenidoCopiado(pp *paginaPendiente, v pdfObj) []byte {
	lista, ok := e.deSalida(v).(pdfArray)
	if !ok {
		lista = pdfArray{v}
	}
	var b bytes.Buffer
	for _, x := range lista {
		r, _ := x.(pdfRef)
		if r.Num < 1 || r.Num > len(e.cuerpos) || !e.cuerpos[r.Num-1].esFlujo {
			continue
		}
		o := e.cuerpos[r.Num-1]
		dict, _ := o.valor.(pdfDict)
		st := &pdfStream{Raw: o.flujo, sinCifrar: true, Dict: pdfDict{
			"Filter": e.directo(dict["Filter"], 4), "DecodeParms": e.directo(dict["DecodeParms"], 4),
		}}
		if datos, err := pp.origen.datosDeFlujo(st); err == nil {
			b.Write(datos)
			b.WriteByte('\n')
		}
	}
	return b.Bytes()
}

// directo es el valor `v` del documento que se escribe sin referencias, hasta esa
// profundidad.
func (e *PDFEnsamblador) directo(v pdfObj, prof int) pdfObj {
	v = e.deSalida(v)
	if prof == 0 {
		return nil
	}
	switch t := v.(type) {
	case pdfArray:
		out := make(pdfArray, len(t))
		for i, x := range t {
			out[i] = e.directo(x, prof-1)
		}
		return out
	case pdfDict:
		out := pdfDict{}
		for k, x := range t {
			out[k] = e.directo(x, prof-1)
		}
		return out
	}
	return v
}

// recursosCon devuelve el /Resources de la página con `anadidos` en sus
// subdiccionarios (/Font, /XObject, /ExtGState…), sin perder lo que ya tenía.
// Lo de la página ya está copiado y numerado en el DESTINO, así que una
// referencia —a los recursos o a uno de sus subdiccionarios— se lee de lo
// copiado (deSalida). Leerla en el documento de origen leía OTRO objeto con
// ese número, y la página perdía sus fuentes o sus imágenes: aplanar dejaba sin
// logotipos un impreso con /XObject indirecto. Aplanar, la capa de OCR,
// superponer y editar texto tenían cada uno su copia de este código, y solo la
// del OCR lo hacía bien.
func (e *PDFEnsamblador) recursosCon(pp *paginaPendiente, anadidos map[pdfName]pdfDict) pdfDict {
	rec := e.copiaDeSalida(pp.dict["Resources"])
	for _, clave := range slices.Sorted(maps.Keys(anadidos)) {
		sub := e.copiaDeSalida(rec[clave])
		maps.Copy(sub, anadidos[clave])
		rec[clave] = sub
	}
	return rec
}

// deSalida resuelve una referencia del documento que se escribe a lo que ya se
// copió en ella; un flujo, o lo que no es una referencia, vuelve tal cual.
func (e *PDFEnsamblador) deSalida(v pdfObj) pdfObj {
	if r, ok := v.(pdfRef); ok && r.Num >= 1 && r.Num <= len(e.cuerpos) && !e.cuerpos[r.Num-1].esFlujo {
		return e.cuerpos[r.Num-1].valor
	}
	return v
}

// arrayDeSalida es una copia de la matriz `v` del documento que se escribe,
// directa o por referencia, para añadirle elementos; vacía si no es una matriz.
func (e *PDFEnsamblador) arrayDeSalida(v pdfObj) pdfArray {
	arr, _ := e.deSalida(v).(pdfArray)
	return append(pdfArray{}, arr...)
}

// copiaDeSalida es una copia del diccionario `v` del documento que se escribe,
// directo o por referencia, para añadirle entradas sin tocar el original; vacía
// si no es un diccionario.
func (e *PDFEnsamblador) copiaDeSalida(v pdfObj) pdfDict {
	out := pdfDict{}
	if d, ok := e.deSalida(v).(pdfDict); ok {
		maps.Copy(out, d)
	}
	return out
}

// ultimaPendiente devuelve la última página añadida, para modificarla.
func (e *PDFEnsamblador) ultimaPendiente() *paginaPendiente {
	if len(e.pendientes) == 0 {
		return nil
	}
	return &e.pendientes[len(e.pendientes)-1]
}

// reserializarPendiente vuelve a escribir el cuerpo de una página tras tocarla.
func (e *PDFEnsamblador) reserializarPendiente(pp *paginaPendiente) {
	e.cuerpos[pp.num-1] = objetoSalida{valor: pp.dict}
}

// copiarValor copia un objeto del origen al destino, siguiendo las referencias.
func (e *PDFEnsamblador) copiarValor(doc *PDFDoc, v pdfObj) pdfObj {
	switch t := v.(type) {
	case pdfRef:
		if e.excluidos[origenObj{doc: doc, num: t.Num}] {
			return pdfNull{}
		}
		return pdfRef{Num: e.copiarObjeto(doc, e.capas.ref(t.Num)), Gen: 0}
	case pdfArray:
		out := make(pdfArray, 0, len(t))
		for _, x := range t {
			if r, ok := x.(pdfRef); ok && e.excluidos[origenObj{doc: doc, num: r.Num}] {
				continue
			}
			copia := e.copiarValor(doc, x)
			if !e.capas.repetida(numDeRef(x), out, numDeRef(copia)) {
				out = append(out, copia)
			}
		}
		e.archivo.recordar(t, out)
		if e.tamano != nil {
			e.tamano.destino(doc, t, out)
		}
		return out
	case pdfDict:
		if otra := e.letras.rehacer(e, doc, t); otra != nil {
			return otra
		}
		t = e.queViaja(t)
		out := pdfDict{}
		// Por clave ordenada, no por el orden del mapa: este recorrido decide en
		// qué ORDEN se reservan los números de objeto, así que iterar al azar da
		// un fichero distinto en cada ejecución con la misma entrada.
		for _, k := range clavesOrdenadas(t) {
			if claveQueNoViajaEn(k, t) || e.sobran[k] || e.archivo.sobra(doc, k, t) || e.capas.sobra(k, t) {
				continue
			}
			out[k] = e.copiarValor(doc, t[k])
		}
		e.ajustarCopia(doc, t, out)
		return out
	case *pdfStream:
		// Un stream inline dentro de otro objeto no es legal en PDF (siempre es
		// indirecto), pero si apareciera se copia su diccionario y se pierde el
		// cuerpo, que es preferible a escribir un fichero inválido.
		return e.copiarValor(doc, t.Dict)
	}
	return v
}

// queViaja es el diccionario que se copia en el sitio de ese: él mismo, o el que lo cambia.
func (e *PDFEnsamblador) queViaja(t pdfDict) pdfDict {
	if otro, hay := e.otros[identidadDe(t)]; hay {
		return otro
	}
	return t
}

// copiarObjeto trae el objeto `num` de `doc` y devuelve su número en el destino.
func (e *PDFEnsamblador) copiarObjeto(doc *PDFDoc, num int) int {
	llave := origenObj{doc: doc, num: num}
	if ya, existe := e.copiados[llave]; existe {
		return ya
	}
	destino := e.reservar()
	// Se registra ANTES de recorrer: un objeto que vuelve a sí mismo por un
	// ciclo encuentra su número ya asignado y no recursa para siempre.
	e.copiados[llave] = destino

	orig, err := doc.objeto(num)
	if err != nil || e.esDeArticulo(doc, num) {
		e.cuerpos[destino-1] = objetoSalida{valor: pdfNull{}}
		return destino
	}
	// Una PÁGINA no se copia por el grafo: o la añade AnadirPagina —que reutiliza
	// este número— o no está en el documento nuevo y la referencia queda a null.
	if dict, ok := orig.(pdfDict); ok {
		if tipo, _ := dict["Type"].(pdfName); tipo == "Page" {
			if e.paginaReservada == nil {
				e.paginaReservada = map[int]bool{}
			}
			e.paginaReservada[destino] = true
			return destino
		}
	}

	if st, ok := orig.(*pdfStream); ok {
		e.copiarFlujo(doc, st, llave, destino)
		return destino
	}

	copiado := e.copiarValor(doc, orig)
	if parche, hay := e.parches[llave]; hay {
		if dict, ok := copiado.(pdfDict); ok {
			parche(e, dict)
		}
	}
	e.cuerpos[destino-1] = objetoSalida{valor: copiado}
	return destino
}

// copiarFlujo escribe en `destino` el flujo `st` del origen: su diccionario copiado y su
// cuerpo, descifrado y pasado por lo que pida el ensamblador.
func (e *PDFEnsamblador) copiarFlujo(doc *PDFDoc, st *pdfStream, llave origenObj, destino int) {
	dict := pdfDict{}
	for _, k := range clavesOrdenadas(st.Dict) {
		if claveQueNoViajaEn(k, st.Dict) || k == "Length" || e.sobran[k] || e.archivo.sobra(doc, k, st.Dict) || e.capas.sobra(k, st.Dict) {
			continue // /Length lo recalcula la serialización, que es quien cifra
		}
		dict[k] = e.copiarValor(doc, st.Dict[k])
	}
	e.copiarMarcaDeCapa(doc, st.Dict, dict)
	e.ajustarCopia(doc, st.Dict, dict)
	e.sinFiltroCrypt(doc, st, dict)
	// El cuerpo viaja SIN descomprimir: recomprimir aquí no aporta nada y
	// degradaría las imágenes con pérdida en cada guardado. Lo que sí hay que
	// deshacer es el CIFRADO del origen: sus bytes están cifrados con la clave
	// de aquel documento, y copiarlos tal cual a un fichero sin proteger
	// produce un PDF que abre y no se ve, sin ningún error.
	datos := st.Raw
	if doc.cripto != nil && !st.sinCifrar {
		var err error
		if datos, err = doc.cripto.descifrarFlujo(doc, st); err != nil && e.fallo == nil {
			// Un adjunto que no se puede descifrar saldría como basura en un
			// fichero sin cifrar: se dice, y la interfaz pide la contraseña.
			e.fallo = err
		}
	}
	// El parche se aplica TAMBIÉN a los flujos. Saltárselo aquí dejaba el
	// diccionario viejo con el cuerpo nuevo: un objeto que se contradice a sí
	// mismo, que abre sin error y se dibuja como un hueco gris.
	if parche, hay := e.parches[llave]; hay {
		parche(e, dict)
	}
	nuevos, hay := e.reemplazos[llave.num]
	switch {
	case hay:
		datos = nuevos
	case e.grises != nil:
		datos = e.grises.flujo(e, st, dict, datos)
	case e.comprimir != nil:
		datos = e.comprimir.tratarFlujo(e, doc, st, dict, datos)
	case e.filtrosDeArchivo:
		datos = e.filtrosParaArchivo(doc, st, dict, datos)
	}
	e.cuerpos[destino-1] = objetoSalida{valor: dict, flujo: datos, esFlujo: true}
}

// sinFiltroCrypt quita del flujo copiado su filtro /Crypt, que siempre va el
// primero (§7.4.10), con sus parámetros. Dice con qué filtro del /Encrypt de SU
// documento va cifrado, y el cuerpo se copia ya descifrado: en la copia lo cifra
// lo que pida el /Encrypt de la copia, igual que a todos. Si se quedara, un
// /Crypt /Identity («va en claro») en una copia protegida haría leer en claro un
// flujo cifrado, y se perdía su contenido.
func (e *PDFEnsamblador) sinFiltroCrypt(doc *PDFDoc, st *pdfStream, dict pdfDict) {
	filtros := nombresDeFiltro(doc.resolver(st.Dict["Filter"]), doc.resolver)
	if len(filtros) == 0 || filtros[0] != "Crypt" {
		return
	}
	resto := make(pdfArray, 0, len(filtros)-1)
	for _, f := range filtros[1:] {
		resto = append(resto, f)
	}
	parms, _ := doc.resolver(st.Dict["DecodeParms"]).(pdfArray)
	delete(dict, "Filter")
	delete(dict, "DecodeParms")
	if len(resto) == 0 {
		return
	}
	dict["Filter"] = resto
	if len(parms) == len(filtros) {
		dict["DecodeParms"] = e.copiarValor(doc, parms[1:])
	}
}

// Parchear registra una modificación sobre el objeto `num` de `doc`, que se
// aplica cuando el recorrido lo copie. Es la vía para tocar algo que NO está en
// el diccionario de la página —un campo de formulario cuelga de su widget, que
// cuelga de /Annots— sin volver a recorrer el grafo por fuera.
func (e *PDFEnsamblador) Parchear(doc *PDFDoc, num int, parche parcheObjeto) {
	if e.parches == nil {
		e.parches = map[origenObj]parcheObjeto{}
	}
	e.parches[origenObj{doc: doc, num: num}] = parche
}

// ConservarFormulario copia el /AcroForm del catálogo de origen. Sin esto,
// combinar o reordenar un PDF con formulario deja los campos dibujados pero el
// documento deja de SER un formulario: no se puede rellenar ni enviar, y no hay
// ningún error que lo diga.
func (e *PDFEnsamblador) ConservarFormulario(doc *PDFDoc) {
	e.conservarFormulario(doc)
}

// conservarFormulario es ConservarFormulario sin las entradas de `quitar`.
func (e *PDFEnsamblador) conservarFormulario(doc *PDFDoc, quitar ...pdfName) {
	forma := doc.formulario()
	if forma == nil {
		return
	}
	copia := pdfDict{}
	for _, k := range clavesOrdenadas(forma) {
		if slices.Contains(quitar, k) {
			continue
		}
		copia[k] = e.copiarValor(doc, forma[k])
	}
	e.ajustarCopia(doc, forma, copia)
	e.ponerEnCatalogo("AcroForm", copia)
}

func (e *PDFEnsamblador) ponerEnCatalogo(clave pdfName, valor pdfObj) {
	if e.extrasCatalogo == nil {
		e.extrasCatalogo = pdfDict{}
	}
	e.extrasCatalogo[clave] = valor
}

// Bytes cierra el documento: añade el catálogo y el nodo de páginas, escribe la
// tabla de referencias cruzadas y devuelve el PDF completo.
func (e *PDFEnsamblador) Bytes() ([]byte, error) {
	if len(e.paginas) == 0 {
		return nil, fmt.Errorf("pdf: no se puede escribir un documento sin páginas")
	}
	numPages := e.reservar()
	numCatalogo := e.reservar()

	kids := make(pdfArray, 0, len(e.paginas))
	for _, n := range e.paginas {
		kids = append(kids, pdfRef{Num: n})
		// Cada página apunta a su padre ya con el número definitivo. Se pone en el
		// diccionario, no parcheando los bytes: con /Resources indirecto, inyectar
		// una entrada en el texto ya escrito produce la clave DUPLICADA.
		if dict, ok := e.cuerpos[n-1].valor.(pdfDict); ok {
			dict["Parent"] = pdfRef{Num: numPages}
		}
	}
	e.cuerpos[numPages-1] = objetoSalida{valor: pdfDict{
		"Type":  pdfName("Pages"),
		"Kids":  kids,
		"Count": int64(len(kids)),
	}}
	catalogo := pdfDict{"Type": pdfName("Catalog"), "Pages": pdfRef{Num: numPages}}
	quedan := e.propiedadesQueViajan()
	version20 := e.catalogoDeOrigen(catalogo, quedan)
	for k, v := range e.extrasCatalogo {
		catalogo[k] = v
		if _, quitar := v.(pdfNull); quitar {
			// Un extra a null QUITA la entrada del catálogo conservado: así dice
			// aplanar que el documento deja de ser un formulario.
			delete(catalogo, k)
		}
	}
	e.cuerpos[numCatalogo-1] = objetoSalida{valor: catalogo}
	if e.fallo != nil {
		return nil, e.fallo
	}

	version := cmp.Or(e.version, "1.7")
	if version20 {
		version = "2.0"
	}
	cabecera := "%PDF-" + version + "\n%\xe2\xe3\xcf\xd3\n"
	trailer := pdfDict{"Root": pdfRef{Num: numCatalogo}}
	// PDF/A-4 no admite /Info: sus propiedades van solo en el XMP.
	if info := quedan.info(); len(info) > 0 && e.parteArchivo != "4" {
		numInfo := e.reservar()
		e.cuerpos[numInfo-1] = objetoSalida{valor: info}
		trailer["Info"] = pdfRef{Num: numInfo}
	}
	e.heredarProteccion(catalogo)
	enFlujos := e.comprimir != nil && e.cifrado == nil && e.parteArchivo != "1"
	if enFlujos && !e.lineal {
		return e.escribirCompacto(cabecera, trailer), nil
	}
	// Si el original llevaba código de integridad, la copia lleva el suyo
	// (pdfmac.go): un /KDFSalt sin /AuthCode es un documento manipulado.
	kek := e.cifrado.codigoDeIntegridad(trailer)
	if e.cifrado != nil {
		numEnc := e.reservar()
		e.cuerpos[numEnc-1] = objetoSalida{valor: e.cifrado.diccionario()}
		// El propio /Encrypt va en claro: sus cadenas (/U, /O, /UE, /OE) son lo que
		// se necesita para DERIVAR la clave, así que cifrarlas con esa clave dejaría
		// el documento imposible de abrir.
		e.cifrado.sinCifrar[numEnc] = true
		trailer["Encrypt"] = pdfRef{Num: numEnc}
		// El /ID entra en la derivación de la clave, así que va SIEMPRE con el
		// /Encrypt y sin cifrar: es la semilla, no un secreto.
		trailer["ID"] = pdfArray{pdfString(e.cifrado.id), pdfString(e.cifrado.id)}
	}
	escribir := e.escribirClasico
	if e.lineal {
		escribir = func(cabecera string, trailer pdfDict) []byte { return e.escribirLineal(cabecera, trailer, enFlujos) }
	}
	datos := escribir(cabecera, trailer)
	if err := sellarMAC(datos, kek); err != nil {
		return nil, err
	}
	return datos, nil
}

// escribirClasico escribe los objetos uno detrás de otro y, al final, su tabla (§7.5.4).
func (e *PDFEnsamblador) escribirClasico(cabecera string, trailer pdfDict) []byte {
	// /Size cuando ya están TODOS los objetos, el /Encrypt incluido: contado antes,
	// un documento protegido declaraba uno menos de los que tiene, y un lector
	// estricto (pyHanko) no lo abre.
	trailer["Size"] = int64(len(e.cuerpos) + 1)

	var buf bytes.Buffer
	buf.WriteString(cabecera)
	offsets := make([]int, len(e.cuerpos)+1)
	for i, obj := range e.cuerpos {
		offsets[i+1] = buf.Len()
		buf.WriteString(strconv.Itoa(i+1) + " 0 obj\n")
		buf.Write(e.serializar(i+1, obj))
		buf.WriteString("\nendobj\n")
	}
	if e.cifrado == nil || e.cifrado.heredado != nil {
		// /ID SIEMPRE (§14.4): PDF 2.0 y PDF/A lo exigen, y sin él un lector no
		// distingue dos versiones del mismo fichero. Sale del contenido y no del
		// azar para que la misma entrada dé siempre los mismos bytes.
		huella := sha256.Sum256(buf.Bytes())
		primero := huella[:16]
		if e.cifrado != nil {
			// La protección heredada conserva el PRIMERO, del que sale su clave
			// en las revisiones 2 a 4; el segundo es el de esta versión (§14.4).
			primero = e.cifrado.id
		}
		trailer["ID"] = pdfArray{pdfString(primero), pdfString(huella[:16])}
	}
	inicioXref := buf.Len()
	buf.WriteString("xref\n0 " + strconv.Itoa(len(e.cuerpos)+1) + "\n")
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(e.cuerpos); i++ {
		buf.WriteString(pad10(offsets[i]) + " 00000 n \n")
	}
	// El tráiler NUNCA se cifra: hay que poder leerlo para llegar al /Encrypt.
	buf.WriteString("trailer\n" + string(serializarObjetoPDF(trailer)) + "\n")
	buf.WriteString("startxref\n" + strconv.Itoa(inicioXref) + "\n%%EOF")
	return buf.Bytes()
}

// propiedadesQueViajan son las del documento que se quedan (quedan), si el resultado sigue siendo
// él. Al censurar no viaja ninguna: pueden decir justo lo que se tapa.
func (e *PDFEnsamblador) propiedadesQueViajan() huellaDelDocumento {
	if e.sinCatalogo || e.soloCatalogo != nil {
		return e.propiedades
	}
	doc := e.documentoEntero()
	if doc == nil && e.reparto.mismoDocumento() {
		doc = e.origenPrincipal()
	}
	if doc == nil {
		return huellaDelDocumento{}
	}
	return doc.quedan()
}

// catalogoDeOrigen pone en el catálogo nuevo lo que viaja del de origen: el
// catálogo entero si el documento viaja entero, o lo que sus páginas necesitan si
// son páginas de varios (combinarCatalogos). Dice si la cabecera tiene que ser
// la de PDF 2.0, que PDF/A-4 exige.
func (e *PDFEnsamblador) catalogoDeOrigen(catalogo pdfDict, quedan huellaDelDocumento) bool {
	if e.sinCatalogo {
		return false
	}
	origen := e.documentoEntero()
	if origen == nil {
		if e.soloCatalogo == nil {
			e.combinarCatalogos(catalogo)
		}
		if e.reparto == repartoNinguno {
			return false
		}
		e.catalogoDelReparto(catalogo)
		if e.reparto.deVarios() && (e.reparto != repartoInsertar || len(e.union) > 1) {
			return false // con páginas de otro, nadie ha comprobado que cumplan
		}
		origen = e.origenPrincipal()
	} else {
		e.conservarCatalogo(origen, catalogo)
		if e.soloCatalogo == nil {
			e.ponerArticulos(catalogo, origen)
		}
		// Reordenar: cada página se lleva su rótulo.
		if r := e.rotulosDelReparto(); e.reparto == repartoExtraer && r != nil {
			catalogo["PageLabels"] = r
		}
	}
	// El XMP no viaja (es historial), pero la declaración PDF/A del original
	// sí: sin ella un documento de archivo deja de serlo al girar una página.
	// Se escriben solo el identificador y las propiedades que se quedan, sin fechas.
	if dec, ok := origen.declaraPDFA(); ok {
		if dec, motivo := e.incumplePDFA(origen, dec, catalogo); motivo == "" {
			xmp, err := quedan.enXMP(xmpPDFA(dec, OpcionesArchivo{Titulo: quedan.Titulo}))
			if err != nil {
				e.fallo = err
				return false
			}
			catalogo["Metadata"] = e.flujoXMP(xmp)
			e.parteArchivo = dec.parte
			return dec.parte == "4"
		}
	}
	return false
}

// heredarProteccion: si el documento de la primera página iba protegido, el
// resultado lleva su misma protección (pdfprotegido.go), salvo que se haya
// pedido en claro o que ya lleve una propia (ProtegerPDF).
func (e *PDFEnsamblador) heredarProteccion(catalogo pdfDict) {
	origen := cmp.Or(e.proteccionDe, e.origenPrincipal())
	if e.cifrado != nil || e.enClaro || origen == nil {
		return
	}
	e.cifrado = origen.cifradorHeredado()
	if e.cifrado == nil {
		return
	}
	if r, ok := catalogo["Metadata"].(pdfRef); ok && e.cifrado.heredado.metadatosEnClaro(r.Num, r.Num) {
		e.cifrado.sinCifrar[r.Num] = true
	}
}

// origenPrincipal es el documento del que el resultado hereda la protección y la
// declaración PDF/A: el que recibe las páginas que se insertan o, si no, el de la
// primera página.
func (e *PDFEnsamblador) origenPrincipal() *PDFDoc {
	switch {
	case e.base != nil:
		return e.base
	case len(e.pendientes) == 0:
		return nil
	}
	return e.pendientes[0].origen
}

// documentoEntero devuelve el documento de origen si el nuevo tiene TODAS sus
// páginas y ninguna más —rellenar, anotar, girar, proteger…—, o nil si es otro
// documento —combinar, extraer, borrar páginas—.
func (e *PDFEnsamblador) documentoEntero() *PDFDoc {
	if len(e.pendientes) == 0 {
		return nil
	}
	doc := e.pendientes[0].origen
	if doc == nil || len(e.pendientes) != doc.NumPaginas() || (e.base != nil && doc != e.base) {
		return nil
	}
	// Por su lugar y no por su número: puede haber una puesta dos veces, y una escrita dentro del
	// árbol de páginas no lo tiene.
	vistas := make([]bool, len(e.pendientes))
	for _, pp := range e.pendientes {
		if pp.origen != doc || vistas[pp.indice] {
			return nil
		}
		vistas[pp.indice] = true
	}
	return doc
}

// conservarCatalogo copia al catálogo nuevo lo que el documento ES y no está en
// sus páginas: el índice (/Outlines), el árbol de estructura del etiquetado, el
// idioma, las etiquetas de página, los destinos con nombre y los adjuntos
// (/Names), el formulario, las capas, la intención de salida de PDF/A y las
// preferencias del visor. Sin esto, anotar un documento le quitaba el índice, la
// accesibilidad y el formulario, sin decir nada (medido con
// scripts/certipdf-compat). Lo que es HISTORIAL sigue sin viajar.
func (e *PDFEnsamblador) conservarCatalogo(doc *PDFDoc, catalogo pdfDict) {
	raiz, _ := doc.resolver(doc.trailer["Root"]).(pdfDict)
	for _, k := range clavesOrdenadas(raiz) {
		if _, propia := e.extrasCatalogo[k]; propia || catalogoQueNoViaja(k) {
			continue
		}
		if e.soloCatalogo != nil && !e.soloCatalogo(doc, k, raiz[k]) {
			continue
		}
		catalogo[k] = e.copiarValor(doc, raiz[k])
	}
}

// catalogoQueNoViaja son las entradas del catálogo que no se conservan:
//   - /Type y /Pages las escribe Bytes;
//   - /Metadata, /PieceInfo y /LastModified son historial (claveQueNoViaja);
//   - /Perms (DocMDP), /DSS y /Legal hablan de FIRMAS, y reescribir el fichero
//     invalida las que hubiera: conservar su certificación o sus datos de
//     validación diría algo falso del documento nuevo;
//   - /Version la fija la cabecera que escribe Bytes;
//   - /Threads, con las páginas que haya, la pone articulosQueQuedan.
func catalogoQueNoViaja(k pdfName) bool {
	switch k {
	case "Type", "Pages", "Perms", "DSS", "Legal", "Version", "Threads":
		return true
	}
	return claveQueNoViaja(k)
}

// serializar escribe un objeto, cifrando sus cadenas y su flujo si toca. El
// número de objeto llega aquí porque la clave de cifrado depende de él.
func (e *PDFEnsamblador) serializar(num int, obj objetoSalida) []byte {
	return serializarCon(e.cifrado, num, obj)
}

// serializarCon es serializar con el cifrador dado (nil: en claro). El anexo de
// un documento protegido lo usa con el del documento.
func serializarCon(cifrado *cifradorPDF, num int, obj objetoSalida) []byte {
	var cif cifradorObjeto
	if cifrado != nil && !cifrado.sinCifrar[num] {
		cif = cifrado.paraObjeto(num)
	}
	if !obj.esFlujo {
		var buf bytes.Buffer
		escribirObjetoPDF(&buf, obj.valor, cif)
		return buf.Bytes()
	}

	dict, ok := obj.valor.(pdfDict)
	if !ok {
		dict = pdfDict{}
	}
	datos := obj.flujo
	if cif != nil {
		datos = cifrado.cifrarFlujo(num, dict, datos)
	}
	// /Length se escribe con la longitud FINAL: AES añade el vector de
	// inicialización y el relleno, así que la del texto en claro no vale.
	dict["Length"] = int64(len(datos))

	var buf bytes.Buffer
	escribirObjetoPDF(&buf, dict, cif)
	buf.WriteString("\nstream\n")
	buf.Write(datos)
	buf.WriteString("\nendstream")
	return buf.Bytes()
}

// claveQueNoViaja son las entradas que NUNCA se copian al documento nuevo.
//
//   - **/Parent** apunta hacia ARRIBA: seguirlo arrastraría el árbol de páginas
//     del origen entero —incluidas las páginas que no se querían— y cerraría un
//     ciclo. Se sustituye por el /Pages del destino.
//
// OJO con /Parent: solo sobra en el árbol de PÁGINAS. En un campo de formulario
// apunta al campo padre y es lo que sostiene la jerarquía de nombres, así que
// cortarlo ahí convierte un formulario en un montón de casillas sueltas. Por eso
// existe `claveQueNoViajaEn`, que mira el diccionario y no solo la clave.
//   - **/Metadata** (el XMP), **/PieceInfo** (datos privados de la aplicación que
//     generó el fichero: ahí es donde algunos programas guardan el documento
//     ORIGINAL entero) y **/LastModified** son HISTORIAL. No hacen falta para
//     dibujar nada y arrastran autor, fechas, aplicación de origen e
//     identificadores que siguen a una copia de mano en mano.
//   - **/CreatorInfo** es lo mismo para una capa (§8.11.4.4): la aplicación que
//     la creó y sus datos privados. Ningún lector la usa para pintar.
//
// El historial se va SIEMPRE, no solo al «sanear»: en una suite que promete
// privacidad, lo que hay que justificar es conservarlo, no quitarlo. El /Info del
// tráiler, el XMP del catálogo y los /ID desaparecen por su cuenta, porque
// `Bytes` escribe un catálogo y un tráiler nuevos en vez de copiar los de origen.
// Del /Info solo se queda el título (propiedadesQueViajan).
func claveQueNoViaja(k pdfName) bool {
	switch k {
	case "Parent", "Metadata", "PieceInfo", "LastModified", "CreatorInfo":
		return true
	}
	return false
}

// claveQueNoViajaEn decide con el diccionario delante. Es la que hay que usar
// dentro del grafo; `claveQueNoViaja` queda para el diccionario de la página,
// donde /Parent siempre sobra.
func claveQueNoViajaEn(k pdfName, dict pdfDict) bool {
	if k != "Parent" {
		return claveQueNoViaja(k)
	}
	tipo, _ := dict["Type"].(pdfName)
	// El /Parent de una página o de un nodo del árbol de páginas sobra; el de
	// cualquier otra cosa —un campo de formulario, un elemento del árbol de
	// estructura— es parte del dato.
	return tipo == "Page" || tipo == "Pages"
}

// clavesOrdenadas devuelve las claves de un diccionario en orden estable. Se usa
// en TODO recorrido que tenga efectos —reservar números de objeto, escribir
// bytes—: el orden de un mapa de Go es aleatorio por diseño, y sin fijarlo dos
// ejecuciones con la misma entrada producen ficheros distintos.
func clavesOrdenadas(d pdfDict) []pdfName {
	out := make([]pdfName, 0, len(d))
	for k := range d {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// --- Serialización -----------------------------------------------------------

// cifradorObjeto transforma los datos de UN objeto al escribirlo. nil = sin
// cifrar, que es el caso de todo documento no protegido.
type cifradorObjeto func(datos []byte, esCadena bool) []byte

// serializarObjetoPDF vuelca un objeto a su sintaxis de fichero, sin cifrar.
func serializarObjetoPDF(o pdfObj) []byte {
	var buf bytes.Buffer
	escribirObjetoPDF(&buf, o, nil)
	return buf.Bytes()
}

func escribirObjetoPDF(buf *bytes.Buffer, o pdfObj, cif cifradorObjeto) {
	switch v := o.(type) {
	case nil, pdfNull:
		buf.WriteString("null")
	case bool:
		if v {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case int64:
		buf.WriteString(strconv.FormatInt(v, 10))
	case int:
		buf.WriteString(strconv.Itoa(v))
	case float64:
		// 'f' sin exponente: la notación científica no es válida en PDF, y un
		// número de página escrito como «1e+06» rompe el fichero entero.
		buf.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
	case pdfName:
		buf.WriteByte('/')
		buf.WriteString(escaparNombrePDF(string(v)))
	case pdfString:
		if cif != nil {
			v = pdfString(cif([]byte(v), true))
		}
		escribirCadenaPDF(buf, v)
	case pdfRef:
		buf.WriteString(strconv.Itoa(v.Num) + " 0 R")
	case pdfArray:
		buf.WriteByte('[')
		for i, x := range v {
			if i > 0 {
				buf.WriteByte(' ')
			}
			escribirObjetoPDF(buf, x, cif)
		}
		buf.WriteByte(']')
	case pdfDict:
		buf.WriteString("<<")
		// Orden estable de claves: sin él, dos ejecuciones con la misma entrada
		// producen ficheros distintos byte a byte y no hay forma de comparar ni
		// de reproducir un build.
		claves := make([]string, 0, len(v))
		for k := range v {
			claves = append(claves, string(k))
		}
		sort.Strings(claves)
		firma := cif != nil && esDiccionarioDeFirma(v)
		for _, k := range claves {
			buf.WriteString(" /" + escaparNombrePDF(k) + " ")
			if firma && k == "Contents" {
				// §7.6.2: el /Contents de una firma va en claro. Es el hueco que
				// se rellena después, con la firma de los bytes ya cifrados.
				escribirObjetoPDF(buf, v[pdfName(k)], nil)
				continue
			}
			escribirObjetoPDF(buf, v[pdfName(k)], cif)
		}
		buf.WriteString(" >>")
	default:
		buf.WriteString("null")
	}
}

// escaparNombrePDF codifica como «#xx» lo que no puede ir literal en un nombre.
func escaparNombrePDF(s string) string {
	var buf bytes.Buffer
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '!' || c > '~' || c == '#' || esDelimitadorPDF(c) {
			fmt.Fprintf(&buf, "#%02X", c)
			continue
		}
		buf.WriteByte(c)
	}
	return buf.String()
}

// escribirCadenaPDF vuelca una cadena. Se elige hexadecimal cuando hay bytes no
// imprimibles: es más largo pero no depende de escapes, y una cadena binaria
// (una fecha cifrada, un identificador) escrita como literal se corrompe.
func escribirCadenaPDF(buf *bytes.Buffer, s pdfString) {
	imprimible := true
	for _, b := range s {
		if b < 32 || b > 126 {
			imprimible = false
			break
		}
	}
	if !imprimible {
		buf.WriteByte('<')
		for _, b := range s {
			fmt.Fprintf(buf, "%02X", b)
		}
		buf.WriteByte('>')
		return
	}
	buf.WriteByte('(')
	for _, b := range s {
		switch b {
		case '(', ')', '\\':
			buf.WriteByte('\\')
		}
		buf.WriteByte(b)
	}
	buf.WriteByte(')')
}

// --- Operaciones de alto nivel (ola P4) --------------------------------------

// CombinarPDF une varios documentos en uno, en el orden dado.
func CombinarPDF(docs ...*PDFDoc) ([]byte, error) { return CombinarPDFConNombres(nil, docs...) }

// CombinarPDFConNombres es CombinarPDF, y pone por cada documento un marcador con su nombre: lleva
// a su primera página y tiene dentro los que ya traía. El que no tenga nombre entra como sin ellos.
func CombinarPDFConNombres(nombres []string, docs ...*PDFDoc) ([]byte, error) {
	if len(docs) == 0 {
		return nil, fmt.Errorf("pdf: combinar necesita al menos un documento")
	}
	e := NuevoEnsambladorPDF()
	e.prepararUnion(docs)
	e.deFichero = map[*PDFDoc]nodoDeIndice{}
	for k, d := range docs {
		primera := len(e.paginas)
		for i := 0; i < d.NumPaginas(); i++ {
			if err := e.AnadirPagina(d, i, 0); err != nil {
				return nil, err
			}
		}
		if _, ya := e.deFichero[d]; !ya && k < len(nombres) && len(e.paginas) > primera {
			e.deFichero[d] = nodoDeIndice{titulo: recortarMetadato(nombres[k]), pagina: e.paginas[primera]}
		}
	}
	return e.Bytes()
}

// ExtraerPaginasPDF construye un PDF con las páginas indicadas (0-based) y en el
// orden en que se den: vale para extraer, reordenar y dividir. Del documento se
// lleva lo que habla de esas páginas (pdfreparto.go).
func ExtraerPaginasPDF(doc *PDFDoc, indices []int) ([]byte, error) {
	return repartirPaginas(doc, indices, repartoExtraer)
}

// repartirPaginas hace un documento con esas páginas de `doc`, en ese orden. `giros`, si se
// dan, son los grados que se suman a cada una.
func repartirPaginas(doc *PDFDoc, indices []int, op reparto, giros ...int) ([]byte, error) {
	if len(indices) == 0 {
		return nil, fmt.Errorf("pdf: no se ha indicado ninguna página")
	}
	e := NuevoEnsambladorPDF()
	e.reparto = op
	e.excluirAnotacionesDeOtras(doc, indices)
	for k, i := range indices {
		giro := 0
		if k < len(giros) {
			giro = giros[k]
		}
		if err := e.AnadirPagina(doc, i, giro); err != nil {
			return nil, err
		}
	}
	return e.Bytes()
}

// RotarPaginasPDF gira las páginas de `giros` (índice 0-based → grados, que se
// SUMAN a la rotación que ya tuviera) y deja el resto como estaban.
func RotarPaginasPDF(doc *PDFDoc, giros map[int]int) ([]byte, error) {
	e := NuevoEnsambladorPDF()
	for i := 0; i < doc.NumPaginas(); i++ {
		if err := e.AnadirPagina(doc, i, giros[i]); err != nil {
			return nil, err
		}
	}
	return e.Bytes()
}

// BorrarPaginasPDF devuelve el documento sin las páginas indicadas.
func BorrarPaginasPDF(doc *PDFDoc, borrar []int) ([]byte, error) {
	fuera := make(map[int]bool, len(borrar))
	for _, i := range borrar {
		fuera[i] = true
	}
	var quedan []int
	for i := 0; i < doc.NumPaginas(); i++ {
		if !fuera[i] {
			quedan = append(quedan, i)
		}
	}
	if len(quedan) == 0 {
		return nil, fmt.Errorf("pdf: no se pueden borrar todas las páginas del documento")
	}
	return repartirPaginas(doc, quedan, repartoBorrar)
}
