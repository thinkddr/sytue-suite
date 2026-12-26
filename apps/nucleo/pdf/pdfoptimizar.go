// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
)

/*
OPTIMIZAR UN PDF, eligiendo. «Comprimir» son tres niveles y sirve casi siempre; aquí se dice por
separado a qué resolución y con qué calidad se quedan las fotos en color, las grises y los
escaneos en blanco y negro, si las fuentes se quedan solo con las letras que se usan, y qué se
descarta de lo que no se ve al leerlo: comentarios, adjuntos, marcadores, etiquetas… Los tres
niveles son también unas opciones de estas.

Lo que no quita nada se hace siempre: lo que va sin comprimir se comprime, lo repetido se
escribe una vez (pdfcompactar.go) y lo que una página declara y nadie dibuja no viaja.
*/

// OpcionesDeOptimizar es lo que se hace con cada cosa. Vacías, no se pierde nada.
type OpcionesDeOptimizar struct {
	Color AjusteDeImagenes `json:"color"`
	Gris  AjusteDeImagenes `json:"gris"`
	// Lineas son las imágenes en blanco y negro, de un bit: faxes, planos, escaneos de texto.
	Lineas AjusteDeImagenes `json:"lineas"`
	// SoloLetrasUsadas deja las fuentes que van enteras con las letras que usa el documento.
	SoloLetrasUsadas bool `json:"solo_letras_usadas,omitempty"`
	// SinFuente son las fuentes a las que se les quita su fichero, por su nombre: quien lo abra
	// pone la suya.
	SinFuente []string `json:"sin_fuente,omitempty"`
	// Quitar es lo que se descarta (ver QueSeDescarta).
	Quitar []string `json:"quitar,omitempty"`
	// Web ordena el fichero para que se vea la primera página sin bajarlo entero.
	Web bool `json:"-"`
}

// Lo que se puede descartar.
const (
	descarteFormulario  = "formulario"  // los campos pasan a ser dibujo de la página
	descarteComentarios = "comentarios" //
	descarteMultimedia  = "multimedia"  // vídeo, sonido y 3D
	descarteAdjuntos    = "adjuntos"    // los ficheros de dentro, también los de una página
	descarteEnlaces     = "enlaces"     //
	descarteAcciones    = "acciones"    // el JavaScript y las demás, como en su panel
	descarteCapas       = "capas"       // lo apagado se quita y lo que se ve deja de ir en capas
	descarteMarcadores  = "marcadores"  //
	descarteMiniaturas  = "miniaturas"  // las de las páginas, y las versiones de otra resolución de una imagen
	descarteEtiquetas   = "etiquetas"   // las de accesibilidad
	descarteDestinos    = "destinos"    // los que tienen nombre y nadie usa
)

// QueSeDescarta son los valores de OpcionesDeOptimizar.Quitar, en el orden en que se enseñan.
var QueSeDescarta = []string{
	descarteMiniaturas, descarteDestinos, descarteComentarios, descarteFormulario, descarteAcciones, descarteEnlaces,
	descarteMarcadores, descarteAdjuntos, descarteMultimedia, descarteCapas, descarteEtiquetas,
}

func (o *OpcionesDeOptimizar) comprobar() error {
	for _, a := range []*AjusteDeImagenes{&o.Color, &o.Gris, &o.Lineas} {
		if !finitos(a.PPP, a.Desde) || a.PPP < 0 || a.Desde < 0 || a.PPP > maxPPP || a.PPP > 0 && a.PPP < minPPP {
			return inputError(fmt.Sprintf("The image resolution must be between %d and %d dots per inch.", minPPP, maxPPP))
		}
		if a.Calidad < 0 || a.Calidad > 100 {
			return inputError("The image quality must be between 1 and 100.")
		}
	}
	for _, q := range o.Quitar {
		if !slices.Contains(QueSeDescarta, q) {
			return inputError(fmt.Sprintf("%q cannot be discarded.", q))
		}
	}
	return nil
}

// Los límites de la resolución que se puede pedir.
const (
	minPPP = 9
	maxPPP = 2400
)

// OptimizarPDF devuelve una copia que ocupa menos.
func OptimizarPDF(doc *PDFDoc, o OpcionesDeOptimizar) ([]byte, ResultadoCompresion, error) {
	res := ResultadoCompresion{Antes: len(doc.buf)}
	if err := o.comprobar(); err != nil {
		return nil, res, err
	}
	origen := doc
	doc, err := sinLoQueReescribe(doc, o.Quitar)
	if err != nil {
		return nil, res, err
	}

	e := NuevoEnsambladorPDF()
	e.lineal, e.proteccionDe = o.Web, origen
	var letras *letrasEscritas
	if o.SoloLetrasUsadas || len(o.SinFuente) > 0 {
		letras = doc.nuevasLetrasEscritas()
	}
	usos := doc.usosDeLasImagenes(letras)
	e.comprimir = &ajustesCompresion{
		opciones: o, res: &res, ladoMaxPuntos: doc.ladoMayor(), mascaras: imagenesDeMascara(doc), usos: usos,
	}
	e.otros = usos.recursosQueSobran()
	if letras != nil {
		res.FuentesAligeradas = doc.fuentesDeOptimizar(usos).aligerar(e)
	}
	d := &descarte{d: doc, e: e, que: o.Quitar}
	if err := d.escribir(); err != nil {
		return nil, res, err
	}
	salida, err := e.Bytes()
	if err != nil {
		return nil, res, err
	}
	res.Despues = len(salida)

	// Si el resultado es MAYOR se devuelve el original: comprimir y entregar algo
	// más gordo es exactamente lo contrario de lo que pidió el usuario, y que la
	// herramienta lo detecte vale más que un porcentaje negativo en la pantalla.
	// Salvo si hubo que repararlo al abrirlo: el original es el fichero roto, y
	// de 56 dañados que se devolvían así PDFium no abría ninguno. La copia es lo
	// que se ve, como cuando se guarda (paraAnexar). Y salvo si se ha quitado algo, que
	// es lo que se pedía, pese lo que pese.
	if res.Despues >= res.Antes && !doc.reparado && !o.Web && !d.hecho && doc == origen {
		res.Despues = res.Antes
		res.ImagenesTocadas, res.FlujosRecomprimidos, res.FuentesAligeradas = 0, 0, 0
		return append([]byte(nil), doc.buf...), res, nil
	}
	return salida, res, nil
}

// ladoMayor es el más largo de las páginas, en puntos: lo más ancha que puede verse una imagen
// de la que no se sabe dónde se pinta.
func (d *PDFDoc) ladoMayor() float64 {
	lado := 0.0
	for _, p := range d.paginas {
		u := comoReal(d.resolver(p.dict["UserUnit"]))
		if u <= 0 {
			u = 1
		}
		lado = max(lado, p.Ancho*u, p.Alto*u)
	}
	return lado
}

// ajustesCompresion viaja con el ensamblador para que cada flujo copiado pase
// por aquí.
type ajustesCompresion struct {
	opciones OpcionesDeOptimizar
	res      *ResultadoCompresion
	// ladoMaxPuntos es lo más ANCHA que puede llegar a verse una imagen que no se sabe dónde se
	// pinta; de las demás lo dice usos.
	ladoMaxPuntos float64
	usos          *usosDeImagenes
	// mascaras son las imágenes que otra usa de máscara, que no van a JPEG.
	mascaras map[int]bool
	// programas son los ficheros de fuente que se escriben con menos letras.
	programas map[int][]byte
}

// tratarFlujo decide qué hacer con un flujo al copiarlo: recomprimirlo,
// recodificar su imagen o dejarlo como está.
//
// Devuelve los datos que hay que escribir y las claves de filtro resultantes.
func (a *ajustesCompresion) tratarFlujo(e *PDFEnsamblador, doc *PDFDoc, st *pdfStream, dict pdfDict, datos []byte) []byte {
	if programa := a.programas[st.Num]; programa != nil {
		return ponerPrograma(dict, programa)
	}
	// 1. Imágenes: es donde está el peso de un PDF real.
	if sub, _ := doc.resolver(st.Dict["Subtype"]).(pdfName); sub == "Image" {
		if x, ok := a.aMedida(doc, st); ok {
			a.res.ImagenesTocadas++
			for k, v := range x.dict {
				if v == nil {
					delete(dict, k)
				} else {
					dict[k] = v
				}
			}
			return x.datos
		}
	}
	// 2. Lo que va sin comprimir, o comprimido peor de lo que se puede.
	return a.masApretado(e, doc, st, dict, datos)
}

// masApretado comprime con Flate un flujo que no iba comprimido, o que iba con otro filtro de
// los que no pierden, y rehace uno mal comprimido. Lo que lleva dentro no cambia.
func (a *ajustesCompresion) masApretado(e *PDFEnsamblador, doc *PDFDoc, st *pdfStream, dict pdfDict, datos []byte) []byte {
	filtros := doc.listaDeNombres(st.Dict["Filter"])
	switch {
	case len(filtros) == 0:
		return a.enFlate(datos, datos, dict, 64)
	case len(filtros) == 1 && filtroCanonico(filtros[0]) == "FlateDecode":
		// Con su predicción puesta: es lo que hace que ocupe poco.
		claro, entero := inflarEntero(datos)
		if !entero {
			return datos
		}
		z := comprimirFlateAlMaximo(claro)
		if len(z)*100 > len(datos)*(100-ahorroMinimoFlate) {
			return datos
		}
		a.res.FlujosRecomprimidos++
		return z
	case !slices.ContainsFunc(filtros, filtroQueSobra):
		return datos
	}
	claro, terminal, err := doc.datosDeFlujoHasta(st)
	if err != nil || len(claro) == 0 {
		return datos
	}
	if terminal == "" {
		delete(dict, "DecodeParms")
		return a.enFlate(claro, datos, dict, 0)
	}
	// Un JPEG escrito en letras: se quedan sus bytes y su filtro, que será el último.
	i := len(filtros) - 1
	if filtroCanonico(filtros[i]) != terminal || len(claro) >= len(datos) {
		return datos
	}
	a.res.FlujosRecomprimidos++
	dict["Filter"] = terminal
	delete(dict, "DecodeParms")
	if p := doc.parmsDeFiltro(st, i); p != nil {
		dict["DecodeParms"] = e.copiarValor(doc, p)
	}
	return claro
}

// ahorroMinimoFlate es lo que tiene que ganar, en tantos por ciento, un flujo que ya iba en Flate
// para volver a escribirlo.
const ahorroMinimoFlate = 3

// enFlate da `claro` comprimido y lo dice en el diccionario, o lo que había si no ocupa menos.
func (a *ajustesCompresion) enFlate(claro, habia []byte, dict pdfDict, minimo int) []byte {
	if len(claro) <= minimo {
		return habia
	}
	z := comprimirFlateAlMaximo(claro)
	if len(z) >= len(habia) {
		return habia
	}
	a.res.FlujosRecomprimidos++
	dict["Filter"] = pdfName("FlateDecode")
	return z
}

// filtroQueSobra son los que ocupan más que Flate, o están para que quepa en un correo.
func filtroQueSobra(f pdfName) bool {
	switch filtroCanonico(f) {
	case "LZWDecode", "ASCII85Decode", "ASCIIHexDecode", "RunLengthDecode":
		return true
	}
	return false
}

// inflarEntero deshace un Flate que está bien hasta el final, con su suma. Uno dañado se queda
// como está: cada lector saca de él lo que puede, y rehacerlo fijaría lo que saca el nuestro.
func inflarEntero(datos []byte) ([]byte, bool) {
	z, err := zlib.NewReader(bytes.NewReader(datos))
	if err != nil {
		return nil, false
	}
	claro, err := io.ReadAll(io.LimitReader(z, maxFlujoInflado+1))
	return claro, err == nil && len(claro) <= maxFlujoInflado
}

// --- Lo que se descarta ---------------------------------------------------------------------

// sinLoQueReescribe quita lo que obliga a rehacer el contenido o a repasar todo el documento, y
// da el que queda. El mismo, si no hay nada de eso.
func sinLoQueReescribe(doc *PDFDoc, quitar []string) (*PDFDoc, error) {
	if slices.Contains(quitar, descarteAcciones) {
		datos, err := quitarAcciones(doc, CambioDeAcciones{Tipos: []string{"*"}}, true)
		if err != nil && !errors.Is(err, errSinAcciones) {
			return nil, err
		}
		if err == nil {
			if doc, err = LeerPDF(datos); err != nil {
				return nil, err
			}
		}
	}
	if slices.Contains(quitar, descarteCapas) && len(doc.CapasDelDocumento()) > 0 {
		c := nuevoCambioDeCapas(doc)
		c.todas, c.enClaro = true, true
		datos, err := c.escribir()
		if err != nil {
			return nil, err
		}
		return LeerPDF(datos)
	}
	return doc, nil
}

// descarte escribe las páginas sin lo que se ha pedido quitar.
type descarte struct {
	d   *PDFDoc
	e   *PDFEnsamblador
	que []string
	// hecho: se ha quitado algo que el documento tenía.
	hecho bool
	// sobran son las anotaciones que no se quedan.
	sobran map[uintptr]bool
}

func (x *descarte) quita(que string) bool { return slices.Contains(x.que, que) }

func (x *descarte) escribir() error {
	x.e.sobran = x.claves()
	paginas := x.anotaciones()
	x.delCatalogo()
	if len(x.e.excluidos) > 0 && !x.quita(descarteEtiquetas) {
		x.e.podarEtiquetas(x.d, nil, x.e.otros)
	}
	for i, p := range paginas {
		if err := x.e.anadirPagina(x.d, i, 0, opcionesPagina{annots: p.quedan}); err != nil {
			return err
		}
		if len(p.campos) > 0 {
			if err := x.e.fundirWidgets(x.d, p.campos); err != nil {
				return err
			}
		}
	}
	if !x.quita(descarteFormulario) {
		x.e.ConservarFormulario(x.d)
	}
	return nil
}

// anotacionesDePagina son las que se quedan —nil, las mismas que tenía— y los campos que hay que
// dibujar en ella.
type anotacionesDePagina struct {
	quedan pdfArray
	campos []pdfDict
}

func (x *descarte) anotaciones() []anotacionesDePagina {
	x.e.excluidos = map[origenObj]bool{}
	fuera := func(num int) bool { return x.e.excluidos[origenObj{doc: x.d, num: num}] }
	out := make([]anotacionesDePagina, len(x.d.paginas))
	estados := estadosDeRevision{padre: map[int]int{}}
	x.sobran = map[uintptr]bool{}
	for i, p := range x.d.paginas {
		for _, a := range arrayResuelto(x.d, p.dict["Annots"]) {
			dict, _ := x.d.resolver(a).(pdfDict)
			if dict == nil {
				continue
			}
			estados.anotar(x.d, a, dict)
			sub, _ := x.d.resolver(dict["Subtype"]).(pdfName)
			campo := sub == "Widget" && x.quita(descarteFormulario)
			if campo {
				out[i].campos = append(out[i].campos, dict)
			}
			if campo || x.sobraAnotacion(sub) {
				x.sobran[identidadDe(dict)] = true
				if n := numDeRef(a); n > 0 {
					x.e.excluidos[origenObj{doc: x.d, num: n}] = true
				}
			}
		}
	}
	if len(x.sobran) == 0 {
		return out
	}
	x.hecho = true
	for i, p := range x.d.paginas {
		todas := arrayResuelto(x.d, p.dict["Annots"])
		quedan := slices.DeleteFunc(slices.Clone(todas), func(a pdfObj) bool {
			dict, _ := x.d.resolver(a).(pdfDict)
			if x.sobran[identidadDe(dict)] {
				return true
			}
			n := numDeRef(a)
			cuelga := estados.cuelgaDe(x.d, a, fuera)
			if cuelga && n > 0 {
				x.e.excluidos[origenObj{doc: x.d, num: n}] = true
			}
			return cuelga
		})
		if len(quedan) < len(todas) {
			out[i].quedan = append(pdfArray{}, quedan...)
		}
	}
	return out
}

func (x *descarte) sobraAnotacion(sub pdfName) bool {
	switch sub {
	case "Link":
		return x.quita(descarteEnlaces)
	case "Popup":
		return x.quita(descarteComentarios)
	case "FileAttachment":
		return x.quita(descarteAdjuntos) || x.quita(descarteComentarios)
	case "Screen", "RichMedia", "Movie", "Sound", "3D":
		return x.quita(descarteMultimedia)
	}
	return tiposDeComentario[sub] && x.quita(descarteComentarios)
}

// claves son las que no se copian de ningún diccionario.
func (x *descarte) claves() map[pdfName]bool {
	out := map[pdfName]bool{}
	if x.quita(descarteMiniaturas) {
		out["Thumb"], out["Alternates"] = true, true
	}
	if x.quita(descarteEtiquetas) && x.d.arbolDeEtiquetas() != nil {
		maps.Copy(out, map[pdfName]bool{"StructParent": true, "StructParents": true})
	}
	if x.quita(descarteAdjuntos) {
		out["AF"] = true
	}
	return out
}

// delCatalogo aparta lo que es del documento entero.
func (x *descarte) delCatalogo() {
	raiz, fuera := x.d.catalogo(), pdfDict{}
	sin := func(que string, claves ...pdfName) {
		for _, k := range claves {
			if x.quita(que) && raiz[k] != nil {
				fuera[k] = pdfNull{}
				x.hecho = true
			}
		}
	}
	sin(descarteFormulario, "AcroForm")
	sin(descarteMarcadores, "Outlines")
	sin(descarteEtiquetas, "StructTreeRoot", "MarkInfo")
	sin(descarteAdjuntos, "Collection", "AF")
	modo, _ := x.d.resolver(raiz["PageMode"]).(pdfName)
	if fuera["Outlines"] != nil && modo == "UseOutlines" || x.quita(descarteAdjuntos) && modo == "UseAttachments" {
		fuera["PageMode"] = pdfNull{}
	}
	if len(fuera) > 0 {
		x.e.extrasCatalogo = fuera
	}
	x.nombres(raiz)
}

// nombres rehace el /Names del catálogo sin los adjuntos, o sin los destinos que nadie usa.
func (x *descarte) nombres(raiz pdfDict) {
	nombres, _ := x.d.resolver(raiz["Names"]).(pdfDict)
	nuevos := maps.Clone(nombres)
	if x.quita(descarteAdjuntos) {
		delete(nuevos, "EmbeddedFiles")
	}
	if x.quita(descarteMultimedia) {
		delete(nuevos, "Renditions")
	}
	sinUso := x.quita(descarteDestinos) && x.destinos(nuevos)
	if sinUso || len(nuevos) != len(nombres) {
		x.hecho = true
		x.e.otros[identidadDe(nombres)] = nuevos
	}
}

// destinos deja de los que tienen nombre los que alguien nombra. Uno sin usar puede ser adonde
// lleva un enlace de OTRO documento: por eso se quitan solo si se pide.
func (x *descarte) destinos(nuevos pdfDict) (cambia bool) {
	t := x.d.tablasDeDestinos()
	if t.cortado {
		return false
	}
	usados := x.destinosNombrados()
	if len(t.arbol) > 0 {
		pares := pdfArray{}
		for _, id := range slices.Sorted(maps.Keys(t.arbol)) {
			if usados[id] {
				pares = append(pares, pdfString(id), t.arbol[id])
			}
		}
		if cambia = len(pares) < 2*len(t.arbol); cambia {
			nuevos["Dests"] = pdfDict{"Names": pares}
			if len(pares) == 0 {
				delete(nuevos, "Dests")
			}
		}
	}
	llana := maps.Clone(t.llana)
	maps.DeleteFunc(llana, func(k pdfName, _ pdfObj) bool { return !usados[string(k)] })
	if len(llana) < len(t.llana) {
		x.hecho = true
		x.e.otros[identidadDe(t.llana)] = llana
	}
	return cambia
}

// destinosDeSobra cuenta los que quitaría.
func (x *descarte) destinosDeSobra() (n int) {
	t := x.d.tablasDeDestinos()
	if t.cortado || len(t.arbol)+len(t.llana) == 0 {
		return 0
	}
	usados := x.destinosNombrados()
	for id := range t.arbol {
		if !usados[id] {
			n++
		}
	}
	for id := range t.llana {
		if !usados[string(id)] {
			n++
		}
	}
	return n
}

// destinosNombrados son los nombres que aparecen donde puede ir un destino, en cualquier objeto:
// un enlace, un marcador, una acción, un elemento de las etiquetas. Lo que se quita no cuenta.
func (x *descarte) destinosNombrados() map[string]bool {
	d, out := x.d, map[string]bool{}
	if x.quita(descarteMarcadores) {
		d.nodosDelIndice(func(_ pdfRef, nodo pdfDict) { x.sobran[identidadDe(nodo)] = true })
	}
	var mirar func(o pdfObj, prof int)
	mirar = func(o pdfObj, prof int) {
		if prof > maxProfundidadEtiquetas {
			return
		}
		switch v := o.(type) {
		case pdfArray:
			for _, o := range v {
				mirar(o, prof+1)
			}
		case *pdfStream:
			mirar(v.Dict, prof+1)
		case pdfDict:
			if x.sobran[identidadDe(v)] {
				return
			}
			for k, o := range v {
				if k == "D" || k == "Dest" || k == "SD" {
					out[comoCadena(d.resolver(o))] = true
				}
				mirar(o, prof+1)
			}
		}
	}
	for num := range d.xref {
		if o, err := d.objeto(num); err == nil {
			mirar(o, 0)
		}
	}
	mirar(d.catalogo(), 0)
	return out
}
