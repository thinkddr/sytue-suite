// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Censura de IMÁGENES y de OBJETOS INCRUSTADOS.
//
// Quitar texto no toca una imagen: un escaneo lleva el texto DENTRO de los
// píxeles. Aquí se hace lo único que garantiza que ese contenido no queda: se
// DECODIFICA la imagen, se ponen a negro los píxeles que caen en la zona (y su
// máscara suave, que también puede llevar una silueta) y se emite una imagen
// NUEVA, con un nombre nuevo, solo para la página que se censura. El `Do` del
// flujo apunta a ella y el objeto original deja de estar en los recursos de la
// página, así que no viaja al fichero de salida. Si otra página sigue dibujando
// la original, la conserva esa página, que no se ha censurado.
//
// Un formulario (membrete, logotipo, sello) que toca la zona se trata igual: su
// contenido se censura en una COPIA propia, con los mismos pasos, y la original
// deja de apuntarse.
//
// Todo esto es entrada no confiable: una imagen declara su tamaño en pocos bytes
// y un formulario puede llamarse a sí mismo. Hay topes —píxeles por imagen y por
// documento, número de formularios, profundidad— y al pasarlos se falla con
// ErrRedaccionNoGarantizada en vez de gastar memoria o tiempo sin fin.
package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"maps"
	"math"
	"sort"
	"strconv"
)

const (
	// maxPixelesRedaccion acota una sola imagen: 24 Mpx son 96 MB en memoria como
	// RGBA, y cubre una foto de 6000×4000.
	maxPixelesRedaccion = 24 << 20
	// maxPixelesPresupuesto acota todo el documento: un PDF hostil puede dibujar
	// mil veces la misma imagen enorme.
	maxPixelesPresupuesto = 96 << 20
	// maxFormulariosCensurados acota los objetos de formulario que se reescriben,
	// que con llamadas recursivas crecen exponencialmente aunque la profundidad
	// esté limitada.
	maxFormulariosCensurados = 2048
	// maxBytesFormularios acota el contenido de formularios que se recorre: uno de
	// 100 MiB llamado doscientas veces sería 20 GiB de trabajo.
	maxBytesFormularios = 128 << 20
	// maxObjetosCensura acota las imágenes y formularios nuevos de un documento.
	maxObjetosCensura = 5000
	// maxVisitasPresupuesto acota los píxeles que se recorren para marcar zonas en
	// todo el documento (cada zona recorre lo que cubre: mil zonas sobre una imagen
	// de 24 Mpx serían 24 000 Mpx).
	maxVisitasPresupuesto = 400 << 20
	// maxProfundidadCensura es la profundidad de formularios dentro de formularios.
	maxProfundidadCensura = 8
	// calidadJPEGCensura es la de las fotos que se vuelven a codificar con
	// pérdida, que es como llegaron.
	calidadJPEGCensura = 92
	// maxBytesMuestrasRedaccion acota las muestras crudas de UNA imagen que se
	// censura sin pasar a RGBA: es el mismo tope que el de un flujo descomprimido
	// (maxFlujoInflado), y un escaneo A4 de un bit a 600 ppp son 4 MiB.
	maxBytesMuestrasRedaccion = 128 << 20
	// maxBytesMuestrasPresupuesto acota las de todo el documento.
	maxBytesMuestrasPresupuesto = 384 << 20
)

// presupuestoCensura reparte lo que un documento puede gastar al censurarse.
type presupuestoCensura struct {
	pixeles     int
	formularios int
	visitas     int // píxeles recorridos al marcar zonas: zonas × imagen puede multiplicar
	bytes       int // contenido de formularios que se vuelve a recorrer
	objetos     int // objetos nuevos que se pueden crear
	nombres     int // contador de nombres nuevos de XObject
	muestras    int // bytes de muestras crudas de imágenes censuradas en su espacio
}

func nuevoPresupuestoCensura() *presupuestoCensura {
	return &presupuestoCensura{
		pixeles: maxPixelesPresupuesto, formularios: maxFormulariosCensurados,
		visitas: maxVisitasPresupuesto, bytes: maxBytesFormularios, objetos: maxObjetosCensura,
		muestras: maxBytesMuestrasPresupuesto,
	}
}

// nivelCensura son los recursos de UN flujo de contenido (la página o un
// formulario) y lo que la censura les cambia.
type nivelCensura struct {
	recursos pdfDict
	// nuevos son los XObject que se añaden, por nombre.
	nuevos map[pdfName]*xobjNuevo
	// usos cuenta los `Do` de cada nombre original; sustituidos, cuántos de ellos
	// se han cambiado por un objeto nuevo. Un original solo sale de los recursos
	// si TODOS sus usos se sustituyeron. usosSh y sustSh son lo mismo para los
	// degradados que pinta `sh`.
	usos, sustituidos, usosSh, sustSh map[pdfName]int
	// heredados son los formularios SIN recursos propios que se dibujan desde
	// este nivel y viajan tal cual: pintan con los recursos de este nivel sin que
	// sus `Do` y sus `sh` se hayan contado, así que antes de quitar un original
	// se mira si alguno de ellos lo usa (usadosPorHeredados).
	heredados []*pdfStream
	// padre es el nivel cuyos recursos comparte, en la copia de un formulario sin
	// recursos propios: lo que el padre quita, la copia tampoco lo lleva.
	padre *nivelCensura
	// quitar y quitarSh guardan lo que calcula quitables, que puede pedirse una
	// vez por cada copia que comparte estos recursos.
	quitar, quitarSh map[pdfName]bool
	// marcasLimpias son los nombres de /Properties que envuelven algo censurado
	// y se escriben sin su texto (pdfredactmarcas.go).
	marcasLimpias map[pdfName]bool
}

// compartir suma a este nivel lo que la copia de un formulario sin recursos
// propios ha contado en los suyos, que son estos: sus `Do` y sus `sh` son usos
// de estos originales, y sus formularios heredados pintan con estos recursos.
func (n *nivelCensura) compartir(hijo *nivelCensura) {
	hijo.padre = n
	for _, par := range []struct{ de, a map[pdfName]int }{
		{hijo.usos, n.usos},
		{hijo.sustituidos, n.sustituidos},
		{hijo.usosSh, n.usosSh},
		{hijo.sustSh, n.sustSh},
	} {
		for k, v := range par.de {
			par.a[k] += v
		}
	}
	for _, st := range hijo.heredados {
		n.heredar(st)
	}
	for k := range hijo.marcasLimpias {
		n.limpiarMarca(k)
	}
}

func nuevoNivelCensura(recursos pdfDict) *nivelCensura {
	return &nivelCensura{
		recursos: recursos, nuevos: map[pdfName]*xobjNuevo{},
		usos: map[pdfName]int{}, sustituidos: map[pdfName]int{},
		usosSh: map[pdfName]int{}, sustSh: map[pdfName]int{},
	}
}

// heredar anota un formulario sin recursos propios que viaja sin reescribir.
func (n *nivelCensura) heredar(st *pdfStream) {
	for _, ya := range n.heredados {
		if ya == st || (st.Num > 0 && ya.Num == st.Num) {
			return
		}
	}
	n.heredados = append(n.heredados, st)
}

// xobjNuevo es un objeto que la censura crea. Su diccionario puede llevar
// referencias al documento de ORIGEN (un formulario conserva su /Group, por
// ejemplo): se copian al materializarlo.
type xobjNuevo struct {
	dict  pdfDict
	datos []byte // el cuerpo ya codificado según dict["Filter"]
	smask *xobjNuevo
	// mask es el /Mask de estarcido de una imagen, censurado igual que ella.
	mask  *xobjNuevo
	nivel *nivelCensura // formularios: sus recursos y lo que se les cambia
}

// sobran son los nombres cuyos usos se han sustituido todos.
func sobran(usos, sustituidos map[pdfName]int) map[pdfName]bool {
	out := map[pdfName]bool{}
	for nombre, hechos := range sustituidos {
		if hechos > 0 && hechos == usos[nombre] {
			out[nombre] = true
		}
	}
	return out
}

// originalesQueSobran son los XObject cuyos usos se han sustituido todos.
func (n *nivelCensura) originalesQueSobran() map[pdfName]bool {
	return sobran(n.usos, n.sustituidos)
}

func (c *censor) nombreNuevo() pdfName {
	xobjs, _ := c.doc.resolver(c.recursos["XObject"]).(pdfDict)
	for {
		c.pres.nombres++
		nombre := pdfName("SyRed" + strconv.Itoa(c.pres.nombres))
		if _, hay := xobjs[nombre]; hay {
			continue
		}
		if _, hay := c.nivel.nuevos[nombre]; hay {
			continue
		}
		return nombre
	}
}

// registrar anota un objeto nuevo y devuelve el `Do` que lo dibuja. `original`
// es el nombre al que sustituye, o vacío en una imagen en línea (que no tenía).
func (c *censor) registrar(original pdfName, nuevo *xobjNuevo) string {
	c.pres.objetos--
	if original != "" {
		c.nivel.sustituidos[original]++
	}
	nombre := c.nombreNuevo()
	c.nivel.nuevos[nombre] = nuevo
	c.cambios++
	return "/" + string(nombre) + " Do\n"
}

// hayObjetos dice si aún se pueden crear objetos nuevos.
func (c *censor) hayObjetos() error {
	if c.pres.objetos <= 0 {
		return fmt.Errorf("%w: la zona toca demasiados objetos (imágenes o formularios)",
			ErrRedaccionNoGarantizada)
	}
	return nil
}

// tratarXObject decide qué hacer con un `Do`.
//
// Si el objeto no toca la zona, ni se mira. Si la toca: una imagen se rehace sin
// los píxeles de la zona, y un formulario se reescribe en una copia. Lo que no se
// puede leer, se dice: nada de dar por buena una censura que no se ha hecho.
func (c *censor) tratarXObject(nombre pdfName) (string, bool, error) {
	c.nivel.usos[nombre]++
	if !c.ctm.finita() {
		// Con una matriz que no es un número no se dibuja nada, y los datos
		// seguirían en el fichero sin que ninguna zona los alcance: se quita.
		return c.quitarDo(nombre)
	}
	xobjs, _ := c.doc.resolver(c.recursos["XObject"]).(pdfDict)
	st, _ := c.doc.resolver(xobjs[nombre]).(*pdfStream)
	unidad := cajaDeRectangulo(c.ctm, 0, 0, 1, 1)
	if st == nil {
		// El nombre no existe en los recursos, o no es un flujo: aquí no se dibuja
		// nada y el objeto, si lo hay, no viaja legible. Pero un lector que buscara
		// el nombre en OTROS recursos (pdfium mira en los de la página cuando al
		// formulario le falta la categoría) dibujaría algo en la zona sin que se
		// haya censurado: el `Do` se quita, que aquí no cambia lo que se ve.
		if unidad.tocaAlguna(c.zonas) {
			c.cambios++
			return "", true, nil
		}
		return "", false, nil
	}
	if sub, _ := c.doc.resolver(st.Dict["Subtype"]).(pdfName); sub == "Form" {
		return c.formularioXObject(nombre, st)
	}
	if !unidad.tocaAlguna(c.zonas) {
		return "", false, nil
	}
	if _, ok := c.ctm.inversa(); !ok {
		return c.quitarDo(nombre) // matriz degenerada: no se dibuja nada
	}
	if err := c.hayObjetos(); err != nil {
		return "", false, err
	}
	nuevo, err := c.imagenCensurada(st, c.ctm, nombre)
	if errors.Is(err, errNadaQueCensurar) {
		return "", false, nil
	}
	if err != nil {
		if tapa, ok := c.quitarImagenEntera(nombre, err); ok {
			c.nivel.sustituidos[nombre]++
			return tapa, true, nil
		}
		return "", false, err
	}
	return c.registrar(nombre, nuevo), true, nil
}

// quitarImagenEntera sustituye por un recuadro negro de su tamaño una imagen que
// no se puede censurar píxel a píxel, si quien censura lo ha pedido
// (OpcionesRedaccion.QuitarImagenesIlegibles). El recuadro cubre el cuadrado
// unidad, que es exactamente donde se pintaba la imagen, y es OPACO a propósito:
// dejar el hueco descubriría lo que la imagen tapaba fuera de la zona, que nadie
// ha pedido censurar pero tampoco enseñar.
func (c *censor) quitarImagenEntera(nombre pdfName, err error) (string, bool) {
	var ilegible *errImagenNoCensurable
	if !c.opts.QuitarImagenesIlegibles || !errors.As(err, &ilegible) {
		return "", false
	}
	c.cambios++
	if c.informe != nil {
		c.informe.ImagenesQuitadas = append(c.informe.ImagenesQuitadas,
			ObjetoCensurado{Pagina: c.pagina, Nombre: string(nombre), Motivo: ilegible.motivo})
	}
	return "q 0 g 0 0 1 1 re f Q\n", true
}

// quitarDo elimina un `Do` que no dibuja nada (matriz degenerada).
func (c *censor) quitarDo(nombre pdfName) (string, bool, error) {
	c.nivel.sustituidos[nombre]++
	c.cambios++
	return "", true, nil
}

// formularioXObject trata un `Do` de formulario: si toca la zona, su contenido se
// reescribe en una copia.
//
// Un formulario SIN /Resources pinta con los recursos de quien lo dibuja: es lo
// que dice §7.8.3 para los antiguos y lo que hace el propio motor al pintarlo. Se
// censura igual que uno con recursos propios, con un nivel aparte, y su copia
// los lleva EXPLÍCITOS (los de quien lo dibuja, con lo que la censura les cambia
// dentro). Así la copia no depende de dónde busque cada lector los recursos que
// le faltan. Si viaja sin reescribir, sus usos se miran antes de quitar un
// original del nivel que lo dibuja (heredar).
func (c *censor) formularioXObject(nombre pdfName, st *pdfStream) (string, bool, error) {
	if c.enCurso[st] {
		// PDFium sí lo pinta, cada vez más pequeño: dejarlo sería censurar un
		// nombre y que siga escrito veinte veces en la misma zona.
		return c.quitarDo(nombre)
	}
	compuesta, bbox, conCaja := c.cajaDeFormulario(st)
	recursos, propios := c.doc.resolver(st.Dict["Resources"]).(pdfDict)
	// Sin /BBox no se sabe hasta dónde llega lo que dibuja (el motor no lo
	// recorta): no se da por fuera de la zona, se mira por dentro.
	var caja cajaPDF
	if conCaja {
		caja = cajaDeRectangulo(compuesta, bbox[0], bbox[1], bbox[2], bbox[3])
		if !caja.tocaAlguna(c.zonas) {
			if !propios {
				c.nivel.heredar(st)
			}
			return "", false, nil
		}
	}
	if _, ok := compuesta.inversa(); !ok {
		return c.quitarDo(nombre)
	}
	datos, err := c.reservarFormulario(nombre, st)
	if err != nil {
		return "", false, err
	}
	if !propios {
		recursos = c.recursos
	}
	nivel := nuevoNivelCensura(recursos)
	if c.enCurso == nil {
		c.enCurso = map[*pdfStream]bool{}
	}
	c.enCurso[st] = true
	defer delete(c.enCurso, st)
	dentro := c.hijo(nivel, compuesta)
	if conCaja {
		dentro.recorte = dentro.recorte.interseccion(caja)
	}
	limpio, err := dentro.reescribir(datos)
	if err != nil {
		return "", false, err
	}
	if dentro.cambios == 0 {
		if !propios {
			c.nivel.heredar(st)
		}
		return "", false, nil // nada que quitar: se queda la original
	}
	if !propios {
		c.nivel.compartir(nivel)
	}
	dict := pdfDict{}
	for k, v := range st.Dict {
		switch k {
		case "Length", "Filter", "DecodeParms", "DP", "F", "Resources":
			continue // el cuerpo nuevo va comprimido por nosotros y los recursos se reconstruyen
		}
		dict[k] = v
	}
	dict["Filter"] = pdfName("FlateDecode")
	hijo := &xobjNuevo{dict: dict, datos: comprimirFlate(limpio), nivel: nivel}
	return c.registrar(nombre, hijo), true, nil
}

// cajaDeFormulario devuelve la matriz del formulario compuesta con la actual, su
// /BBox y si la tiene (válida): sin ella no hay recorte que acote lo que dibuja.
func (c *censor) cajaDeFormulario(st *pdfStream) (matrizPDF, [4]float64, bool) {
	propia := matrizIdentidad
	if mm, ok := c.doc.resolver(st.Dict["Matrix"]).(pdfArray); ok && len(mm) >= 6 {
		for i := range 6 {
			propia[i] = comoReal(c.doc.resolver(mm[i]))
		}
	}
	bbox := [4]float64{0, 0, 1, 1}
	bb, conCaja := c.doc.resolver(st.Dict["BBox"]).(pdfArray)
	conCaja = conCaja && len(bb) >= 4
	if conCaja {
		for i := range 4 {
			bbox[i] = comoReal(c.doc.resolver(bb[i]))
		}
		conCaja = finitos(bbox[:]...)
	}
	return propia.por(c.ctm), bbox, conCaja
}

// reservarFormulario gasta del presupuesto lo que cuesta recorrer un formulario y
// devuelve su contenido.
func (c *censor) reservarFormulario(nombre pdfName, st *pdfStream) ([]byte, error) {
	if c.prof >= maxProfundidadCensura {
		return nil, fmt.Errorf("%w: los objetos incrustados de la zona se anidan demasiado",
			ErrRedaccionNoGarantizada)
	}
	if err := c.hayObjetos(); err != nil {
		return nil, err
	}
	c.pres.formularios--
	if c.pres.formularios < 0 {
		return nil, fmt.Errorf("%w: la zona toca demasiados objetos incrustados",
			ErrRedaccionNoGarantizada)
	}
	datos, err := c.doc.datosDeFlujo(st)
	if err != nil {
		return nil, fmt.Errorf("%w: no se puede leer el objeto /%s que hay en la zona: %w",
			ErrRedaccionNoGarantizada, nombre, err)
	}
	if c.pres.bytes -= len(datos); c.pres.bytes < 0 {
		return nil, fmt.Errorf("%w: los objetos incrustados de la zona son demasiado grandes",
			ErrRedaccionNoGarantizada)
	}
	return datos, nil
}

// imagenEnLinea trata `BI … ID … EI`. Devuelve el texto que sustituye a la imagen
// si se ha cambiado, y dónde acaba (justo detrás de EI).
func (c *censor) imagenEnLinea(contenido []byte, pos int) (string, bool, int, error) {
	fin, err := finDeImagenIncrustada(contenido, pos)
	if err != nil {
		return "", false, 0, err
	}
	if !c.ctm.finita() {
		c.cambios++
		return "", true, fin, nil
	}
	if !cajaDeRectangulo(c.ctm, 0, 0, 1, 1).tocaAlguna(c.zonas) {
		return "", false, fin, nil
	}
	if _, ok := c.ctm.inversa(); !ok {
		c.cambios++
		return "", true, fin, nil // degenerada: no se dibuja, se quita
	}
	if err := c.hayObjetos(); err != nil {
		return "", false, 0, err
	}
	st, err := imagenEnLineaComoFlujo(c.doc, contenido[pos:fin])
	if err != nil {
		return "", false, 0, err
	}
	nuevo, err := c.imagenCensurada(st, c.ctm, "en línea")
	if errors.Is(err, errNadaQueCensurar) {
		return "", false, fin, nil
	}
	if err != nil {
		if tapa, ok := c.quitarImagenEntera("en línea", err); ok {
			return tapa, true, fin, nil
		}
		return "", false, 0, err
	}
	return c.registrar("", nuevo), true, fin, nil
}

// imagenEnLineaComoFlujo arma un flujo de imagen con el diccionario y los datos
// crudos de una imagen en línea. `trozo` va de justo después de BI hasta detrás de EI.
func imagenEnLineaComoFlujo(doc *PDFDoc, trozo []byte) (*pdfStream, error) {
	lx := &pdfLexer{buf: trozo}
	dict := pdfDict{}
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			return nil, fmt.Errorf("%w: una imagen en línea no tiene datos", ErrRedaccionNoGarantizada)
		}
		if lx.aceptaPalabra("ID") {
			break
		}
		if lx.byteActual() != '/' {
			lx.pos++
			continue
		}
		clave := lx.nombre()
		antes := lx.pos
		valor, err := doc.parsearObjeto(lx)
		if err != nil || lx.pos == antes {
			lx.pos = antes + 1
			continue
		}
		dict[clave] = valor
	}
	if lx.pos < len(lx.buf) && esEspacioPDF(lx.buf[lx.pos]) {
		lx.pos++
	}
	if lx.pos > len(trozo)-2 {
		return nil, fmt.Errorf("%w: una imagen en línea no tiene datos", ErrRedaccionNoGarantizada)
	}
	datos := trozo[lx.pos : len(trozo)-2] // sin el EI
	if n := len(datos); n > 0 && esEspacioPDF(datos[n-1]) {
		datos = datos[:n-1]
	}
	// «ID\r\n» con un JPEG detrás deja un blanco delante del SOI: la norma dice UN
	// blanco, pero un CRLF es un fin de línea y así lo escriben algunos
	// generadores. Lo quita jpegDesdeSOI, como en cualquier otro JPEG.
	completarClavesEnLinea(dict)
	// Los datos ya salieron en claro del flujo de contenido: descifrarlos otra vez
	// los destrozaría.
	return &pdfStream{Dict: dict, Raw: datos, sinCifrar: true}, nil
}

// --- Píxeles de la zona ---------------------------------------------------------

// rangoPixeles devuelve los índices de pixel [lo, hi] de un eje cuyo borde i está
// en esc*i+off y que se solapan con el intervalo (a, b), recortados a [0, n).
// Con un hueco de 1e-6 puntos en cada extremo: una zona que coincide con el borde
// de un pixel no ennegrece también el siguiente.
func rangoPixeles(a, b, esc, off float64, n int) (int, int) {
	const eps = 1e-6
	a, b = a+eps, b-eps
	if esc == 0 || a >= b {
		return 0, -1
	}
	var lo, hi float64
	if esc > 0 {
		lo, hi = math.Floor((a-off)/esc), math.Ceil((b-off)/esc)-1
	} else {
		lo, hi = math.Floor((b-off)/esc), math.Ceil((a-off)/esc)-1
	}
	// Se acota ANTES de pasar a entero: convertir un float fuera de rango (una zona
	// de 1e308 puntos) es un valor sin definir.
	ilo := int(math.Min(math.Max(lo, 0), float64(n)))
	ihi := int(math.Max(math.Min(hi, float64(n-1)), -1))
	return ilo, ihi
}

// marcadorTramo marca los píxeles [ilo, ihi] de la fila j (j hacia abajo) y dice
// cuántos de ellos no lo estaban ya. Es lo que cambia entre censurar sobre una
// máscara de bytes y hacerlo directamente sobre las muestras de la imagen.
type marcadorTramo func(j, ilo, ihi int) int

// mascaraDeZona marca, en una imagen de w×h colocada con `ctm`, los píxeles que se
// solapan con alguna zona. Devuelve la máscara (1 = dentro), cuántos son y false
// si se ha pasado del presupuesto de píxeles recorridos.
func mascaraDeZona(ctm matrizPDF, w, h int, zonas []AreaRedaccion, visitas *int) ([]byte, int, bool) {
	// Reservar todo el trabajo antes de crear la máscara o recorrer píxeles.
	// Rechazar después de 400 Mpx ya consumidos no protege frente a una entrada hostil.
	restantes := *visitas
	if _, ok := recorrerZonas(nil, ctm, w, h, zonas, &restantes); !ok {
		return nil, 0, false
	}
	mask := make([]byte, w*h)
	n, ok := recorrerZonas(func(j, ilo, ihi int) int {
		fila, nuevos := mask[j*w:(j+1)*w], 0
		for i := ilo; i <= ihi; i++ {
			if fila[i] == 0 {
				fila[i] = 1
				nuevos++
			}
		}
		return nuevos
	}, ctm, w, h, zonas, visitas)
	return mask, n, ok
}

// Con marcar nil, recorrerZonas solo calcula el presupuesto usando los mismos rangos
// que la censura. Así no divergen la comprobación y los píxeles que se recorren.
func recorrerZonas(marcar marcadorTramo, ctm matrizPDF, w, h int, zonas []AreaRedaccion, visitas *int) (int, bool) {
	// Del pixel (i, j) —con j hacia abajo— a la página.
	mp := matrizPDF{1 / float64(w), 0, 0, -1 / float64(h), 0, 1}.por(ctm)
	cuenta := 0
	tol := 1e-9 * (math.Abs(mp[0]) + math.Abs(mp[1]) + math.Abs(mp[2]) + math.Abs(mp[3]))
	ejes := math.Abs(mp[1]) <= tol && math.Abs(mp[2]) <= tol
	inv, hayInv := mp.inversa()
	for _, z := range zonas {
		var n int
		var ok bool
		switch {
		case ejes:
			n, ok = marcarAlineada(marcar, mp, w, h, z, visitas)
		case hayInv:
			n, ok = marcarGirada(marcar, mp, inv, w, h, z, visitas)
		default:
			continue
		}
		if !ok {
			return 0, false
		}
		cuenta += n
	}
	return cuenta, true
}

// marcarAlineada marca los píxeles de una zona cuando la imagen conserva los ejes:
// el rango sale de despejar, sin probar píxel a píxel.
func marcarAlineada(marcar marcadorTramo, mp matrizPDF, w, h int, z AreaRedaccion, visitas *int) (int, bool) {
	ilo, ihi := rangoPixeles(z.X1, z.X2, mp[0], mp[4], w)
	jlo, jhi := rangoPixeles(z.Y1, z.Y2, mp[3], mp[5], h)
	if ihi < ilo || jhi < jlo {
		return 0, true
	}
	if *visitas -= (ihi - ilo + 1) * (jhi - jlo + 1); *visitas < 0 {
		return 0, false
	}
	if marcar == nil {
		return 0, true
	}
	cuenta := 0
	for j := jlo; j <= jhi; j++ {
		cuenta += marcar(j, ilo, ihi)
	}
	return cuenta, true
}

// marcarGirada marca los píxeles de una zona sobre una imagen girada o sesgada: se
// recorre la caja de la zona en espacio de pixel y se prueba cada uno. Conservador:
// usa la caja del pixel girado.
func marcarGirada(marcar marcadorTramo, mp, inv matrizPDF, w, h int, z AreaRedaccion, visitas *int) (int, bool) {
	const eps = 1e-6
	cp := cajaDeRectangulo(inv, z.X1, z.Y1, z.X2, z.Y2)
	acota := func(v float64, n int) int { return int(math.Min(math.Max(v, 0), float64(n-1))) }
	ilo, ihi := acota(math.Floor(cp.x1)-1, w), acota(math.Ceil(cp.x2)+1, w)
	jlo, jhi := acota(math.Floor(cp.y1)-1, h), acota(math.Ceil(cp.y2)+1, h)
	if ihi < ilo || jhi < jlo {
		return 0, true
	}
	if *visitas -= (ihi - ilo + 1) * (jhi - jlo + 1); *visitas < 0 {
		return 0, false
	}
	if marcar == nil {
		return 0, true
	}
	cuenta := 0
	for j := jlo; j <= jhi; j++ {
		for i := ilo; i <= ihi; i++ {
			px := cajaDeRectangulo(mp, float64(i), float64(j), float64(i+1), float64(j+1))
			if px.x2 > z.X1+eps && px.x1 < z.X2-eps && px.y2 > z.Y1+eps && px.y1 < z.Y2-eps {
				cuenta += marcar(j, i, i)
			}
		}
	}
	return cuenta, true
}

// --- Rehacer una imagen -------------------------------------------------------

// errNadaQueCensurar avisa, sin ser un fallo, de que ningún píxel de la imagen
// cae en la zona: se queda la original.
var errNadaQueCensurar = errors.New("pdf: ningún píxel de la imagen cae en la zona")

// ErrRedaccionImagenIlegible es la negativa por una imagen de la zona que no se
// puede censurar píxel a píxel: un formato que el motor no decodifica, datos
// dañados o un tamaño fuera de los topes. Va envuelto en
// ErrRedaccionNoGarantizada, y además tiene salida: quien censura puede pedir
// que la imagen se sustituya ENTERA por un recuadro negro
// (OpcionesRedaccion.QuitarImagenesIlegibles), como se confirma la pérdida de
// las firmas con ErrInvalidaFirmas.
var ErrRedaccionImagenIlegible = errors.New("pdf: en la zona hay una imagen que no se puede censurar píxel a píxel")

// errImagenNoCensurable es la negativa concreta: qué imagen y por qué.
type errImagenNoCensurable struct {
	nombre pdfName
	motivo string
}

func (e *errImagenNoCensurable) Error() string {
	return fmt.Sprintf("%v: la imagen /%s de la zona %s", ErrRedaccionNoGarantizada, e.nombre, e.motivo)
}

func (e *errImagenNoCensurable) Is(objetivo error) bool {
	return objetivo == ErrRedaccionNoGarantizada || objetivo == ErrRedaccionImagenIlegible
}

func (c *censor) imagenDemasiado(nombre pdfName, w, h int) error {
	return &errImagenNoCensurable{
		nombre: nombre,
		motivo: fmt.Sprintf("es demasiado grande para censurarla (%d×%d)", w, h),
	}
}

func (c *censor) imagenIlegible(nombre pdfName, motivo string) error {
	return &errImagenNoCensurable{nombre: nombre, motivo: motivo}
}

// imagenCensurada devuelve la imagen sin los píxeles de la zona, o
// errNadaQueCensurar si ninguno cae dentro. `ctm` es donde se dibuja: el cuadrado
// unidad por esa matriz.
//
// Tres caminos. El de siempre lleva la imagen a RGBA, la censura y la vuelve a
// codificar (JPEG si llegó como JPEG). El de las MUESTRAS (imagenPorMuestras) la
// censura sin salir de su espacio de color ni de sus bits por componente, fila a
// fila sobre los datos crudos: es el que admite un escaneo de 600 ppp, que como
// RGBA no cabe, y una máscara por color, que compara valores ANTES de pasar a RGB.
// Y un JPEG que no cabe como RGBA se censura sobre los planos de luma y croma que
// da su decodificador (jpegPorPlanos).
func (c *censor) imagenCensurada(st *pdfStream, ctm matrizPDF, nombre pdfName) (*xobjNuevo, error) {
	l := &lienzo{d: c.doc, soloRaster: true}
	base, w, h, err := c.baseDeImagen(l, st, ctm, nombre)
	if err != nil {
		return nil, err
	}
	if esMascara(l, st.Dict) {
		return c.mascaraCensurada(l, st, ctm, nombre, base, w, h)
	}
	_, porColor := c.doc.resolver(st.Dict["Mask"]).(pdfArray)
	if grande := w*h > maxPixelesRedaccion || w*h > c.pres.pixeles; grande || porColor {
		nuevo, err := c.imagenPorMuestras(l, st, ctm, nombre, base, w, h)
		if errors.Is(err, errSinMuestras) && grande && !porColor {
			nuevo, err = c.jpegPorPlanos(l, st, ctm, nombre, base)
		}
		switch {
		case !errors.Is(err, errSinMuestras):
			return nuevo, err
		case grande:
			return nil, c.imagenDemasiado(nombre, w, h)
		default:
			return nil, c.imagenIlegible(nombre, "usa una máscara por color y no se puede leer en su espacio de color")
		}
	}
	c.pres.pixeles -= w * h

	_, conMascara := c.doc.resolver(st.Dict["Mask"]).(*pdfStream)
	_, conSuave := c.doc.resolver(st.Dict["SMask"]).(*pdfStream)
	// Un JPEG 2000 con /SMaskInData trae la opacidad en sus propios canales.
	enDatos, _ := comoEntero(c.doc.resolver(st.Dict["SMaskInData"]))
	conAlfa := conMascara || conSuave || enDatos != 0

	rgba, gris, esJPEG, err := c.decodificarImagen(l, st, nombre)
	if err != nil {
		return nil, err
	}
	w2, h2 := rgba.Bounds().Dx(), rgba.Bounds().Dy()
	mask, n, ok := mascaraDeZona(ctm, w2, h2, c.zonas, &c.pres.visitas)
	if !ok {
		return nil, c.imagenDemasiado(nombre, w2, h2)
	}
	if n == 0 {
		return nil, errNadaQueCensurar
	}
	alfa := ennegrecerZona(rgba, mask, conAlfa)

	nuevo, err := codificarImagenCensurada(rgba, base, gris, esJPEG, c.espacioCalibrado(st, gris))
	if err != nil {
		return nil, c.imagenIlegible(nombre, "no se pudo volver a codificar")
	}
	if alfa != nil {
		nuevo.smask = &xobjNuevo{
			dict: pdfDict{
				"Type": pdfName("XObject"), "Subtype": pdfName("Image"),
				"Width": int64(w2), "Height": int64(h2), "ColorSpace": pdfName("DeviceGray"),
				"BitsPerComponent": int64(8), "Filter": pdfName("FlateDecode"),
			},
			datos: comprimirFlate(alfa),
		}
	}
	return nuevo, nil
}

// baseDeImagen comprueba el tamaño que declara la imagen contra los topes y arma
// lo que su sustituta hereda de ella.
func (c *censor) baseDeImagen(l *lienzo, st *pdfStream, ctm matrizPDF, nombre pdfName) (pdfDict, int, int, error) {
	w, h := l.tamanoImagen(st.Dict)
	if w <= 0 || h <= 0 {
		return nil, 0, 0, c.imagenIlegible(nombre, "no declara su tamaño")
	}
	if w > 1<<16 || h > 1<<16 {
		return nil, 0, 0, c.imagenDemasiado(nombre, w, h)
	}
	// El tamaño declarado también permite rechazar el exceso de zonas antes de
	// decodificar una imagen grande. La máscara vuelve a comprobar el tamaño real,
	// que puede ser distinto en un JPEG.
	visitas := c.pres.visitas
	if _, ok := recorrerZonas(nil, ctm, w, h, c.zonas, &visitas); !ok {
		return nil, 0, 0, c.imagenDemasiado(nombre, w, h)
	}
	base := pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Image"),
		"Width": int64(w), "Height": int64(h),
	}
	for _, k := range []pdfName{"Interpolate", "OC"} {
		if v, ok := st.Dict[k]; ok {
			base[k] = v
		}
	}
	return base, w, h, nil
}

// espacioCalibrado devuelve el espacio de color del original si es calibrado y de
// los mismos canales que la imagen nueva (ICCBased de 3 o 1 componentes, CalRGB,
// CalGray): sus muestras ya son las que se decodificaron, así que se conservan
// el color y, en un PDF/A, la conformidad. Pasarla a DeviceRGB sin una
// intención de salida RGB la incumplía (6.2.3.3 de PDF/A-1). nil = de dispositivo.
func (c *censor) espacioCalibrado(st *pdfStream, gris bool) pdfObj {
	cs := st.Dict["ColorSpace"]
	arr, ok := c.doc.resolver(cs).(pdfArray)
	if !ok || len(arr) < 2 {
		return nil
	}
	familia, _ := c.doc.resolver(arr[0]).(pdfName)
	switch familia {
	case "CalRGB":
		if !gris {
			return cs
		}
	case "CalGray":
		if gris {
			return cs
		}
	case "ICCBased":
		perfil, _ := c.doc.resolver(arr[1]).(*pdfStream)
		if perfil == nil {
			return nil
		}
		n, _ := comoEntero(c.doc.resolver(perfil.Dict["N"]))
		if (n == 3 && !gris) || (n == 1 && gris) {
			return cs
		}
	}
	return nil
}

// codificarImagenCensurada escribe el mapa de bits como imagen nueva: JPEG si
// llegó como JPEG, y Flate sin pérdida en el resto.
func codificarImagenCensurada(rgba *image.NRGBA, base pdfDict, gris, esJPEG bool, calibrado pdfObj) (*xobjNuevo, error) {
	dict := pdfDict{}
	maps.Copy(dict, base)
	dict["Width"], dict["Height"] = int64(rgba.Bounds().Dx()), int64(rgba.Bounds().Dy())
	dict["BitsPerComponent"] = int64(8)
	dict["ColorSpace"] = pdfName("DeviceRGB")
	if calibrado != nil && !gris {
		dict["ColorSpace"] = calibrado
	}
	if esJPEG {
		// Una foto llegó con pérdida y se devuelve con pérdida: pasarla a Flate la
		// multiplicaría por diez. El alfa va aparte, así que se opaca el RGB.
		opacar(rgba)
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, rgba, &jpeg.Options{Quality: calidadJPEGCensura}); err != nil {
			return nil, err
		}
		dict["Filter"] = pdfName("DCTDecode")
		return &xobjNuevo{dict: dict, datos: buf.Bytes()}, nil
	}
	if gris {
		dict["ColorSpace"] = pdfName("DeviceGray")
	}
	if calibrado != nil {
		dict["ColorSpace"] = calibrado
	}
	dict["Filter"] = pdfName("FlateDecode")
	return &xobjNuevo{dict: dict, datos: muestrasFlate(rgba, gris)}, nil
}

// decodificarImagen lleva la imagen a un mapa de bits RGBA no premultiplicado y
// dice si es gris (se vuelve a escribir en un canal) y si venía como JPEG.
func (c *censor) decodificarImagen(l *lienzo, st *pdfStream, nombre pdfName) (*image.NRGBA, bool, bool, error) {
	datos, terminal, err := c.doc.datosDeFlujoHasta(st)
	if err != nil {
		return nil, false, false, c.imagenIlegible(nombre, "no se puede leer: "+err.Error())
	}
	esJPEG := terminal == "DCTDecode" || terminal == "DCT"
	if esJPEG {
		st, datos = jpegDesdeSOI(st, datos)
		// El tamaño REAL de un JPEG va dentro y puede no coincidir con el declarado.
		cfg, err := configJPEG(datos)
		if err != nil {
			return nil, false, false, c.imagenIlegible(nombre, "no se puede decodificar")
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixelesRedaccion {
			return nil, false, false, c.imagenDemasiado(nombre, cfg.Width, cfg.Height)
		}
	}
	// El espacio de color se mira en lo decodificado: un JPEG 2000 lo puede
	// llevar dentro del JP2 y no en el diccionario, y sin esto salía en gris.
	dictColor := st.Dict
	var href string
	var ok bool
	if terminal == "JPXDecode" {
		if href, dictColor, ok, err = c.jpxACensurar(l, st, datos, nombre); err != nil {
			return nil, false, false, err
		}
	} else {
		href, ok = l.datosImagen(st, c.recursos)
	}
	if !ok {
		return nil, false, false, c.imagenIlegible(nombre, "no se puede decodificar (formato no "+
			"soportado) y el texto podría estar en sus píxeles")
	}
	img := l.imagenParaRaster(href)
	if img == nil {
		return nil, false, false, c.imagenIlegible(nombre, "no se puede decodificar")
	}
	gris := false
	if !esJPEG {
		ec := l.espacioDeImagen(dictColor, c.recursos)
		gris = ec.clase != "Indexed" && ec.componentes() == 1
	}
	if u, esU := img.(*imagenDeUnBit); esU {
		img = u.expandida()
	}
	rgba, ok := img.(*image.NRGBA)
	if m, esColor := img.(*image.YCbCr); esColor {
		// Como se pinta: con la croma suavizada. Opaca, RGBA y NRGBA son los
		// mismos bytes.
		t := trozoRGBA(m, m.Rect)
		rgba, ok = &image.NRGBA{Pix: t.Pix, Stride: t.Stride, Rect: t.Rect}, true
	}
	if !ok {
		b := img.Bounds()
		rgba = image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	}
	if w, h := rgba.Bounds().Dx(), rgba.Bounds().Dy(); w <= 0 || h <= 0 || w*h > maxPixelesRedaccion {
		return nil, false, false, c.imagenDemasiado(nombre, w, h)
	}
	return rgba, gris, esJPEG, nil
}

// jpxACensurar decodifica un JPEG 2000 a su resolución completa y devuelve la
// imagen y el diccionario de lo decodificado, con su espacio de color.
func (c *censor) jpxACensurar(l *lienzo, st *pdfStream, datos []byte, nombre pdfName) (string, pdfDict, bool, error) {
	// Una imagen enorme se decodifica a menor resolución para pintarla;
	// censurada así perdería detalle también fuera de la zona.
	if cab, err := LeerCabecerasJPX(datos); err == nil {
		if red, err := cab.reduccionNecesaria(maxJPXPixeles); err != nil || red > 0 {
			return "", nil, false, c.imagenDemasiado(nombre, cab.ancho, cab.alto)
		}
	}
	crudo, muestras, ok := l.jpxComoCrudo(st, datos, c.recursos)
	if !ok {
		return "", nil, false, nil
	}
	href, ok := l.muestrasComoPNG(crudo, muestras, c.recursos)
	return href, crudo.Dict, ok, nil
}

// jpegDesdeSOI quita lo que haya delante del marcador SOI (FF D8) de un JPEG:
// blancos de más tras «ID» o basura del generador. Los lectores lo saltan
// buscando el marcador, y el decodificador de Go no. Solo se busca en los
// primeros bytes: más lejos ya no es un JPEG con prefijo, es otra cosa.
func jpegDesdeSOI(st *pdfStream, datos []byte) (*pdfStream, []byte) {
	if len(datos) < 2 || (datos[0] == 0xFF && datos[1] == 0xD8) {
		return st, datos
	}
	k := bytes.Index(datos[:min(len(datos), 64)], []byte{0xFF, 0xD8})
	if k <= 0 {
		return st, datos
	}
	dict := pdfDict{}
	for clave, v := range st.Dict {
		switch clave {
		case "Filter", "F", "DecodeParms", "DP", "Length":
			continue
		}
		dict[clave] = v
	}
	dict["Filter"] = pdfName("DCTDecode")
	return &pdfStream{Dict: dict, Raw: datos[k:], sinCifrar: true}, datos[k:]
}

// ennegrecerZona pone a negro opaco los píxeles marcados. Si la imagen lleva
// máscara suave, devuelve su canal alfa con la zona también opaca: una silueta
// recortada en la máscara es información, igual que el color.
func ennegrecerZona(img *image.NRGBA, mask []byte, conAlfa bool) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	var alfa []byte
	if conAlfa {
		alfa = make([]byte, w*h)
	}
	for y := range h {
		for x := range w {
			o := y*img.Stride + x*4
			if alfa != nil {
				alfa[y*w+x] = img.Pix[o+3]
			}
			if mask[y*w+x] == 0 {
				continue
			}
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = 0, 0, 0, 255
			if alfa != nil {
				alfa[y*w+x] = 255
			}
		}
	}
	return alfa
}

// opacar deja el alfa a 255 en todo el mapa de bits.
func opacar(img *image.NRGBA) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			img.Pix[y*img.Stride+x*4+3] = 255
		}
	}
}

// mascaraCensurada rehace una imagen-máscara (estarcido): la zona queda sin pintar.
//
// Se escribe directamente sobre los bits, sin una máscara de un byte por píxel:
// una máscara es un escaneo de un bit, y a 600 ppp no cabe de otra manera.
func (c *censor) mascaraCensurada(l *lienzo, st *pdfStream, ctm matrizPDF, nombre pdfName,
	base pdfDict, w, h int,
) (*xobjNuevo, error) {
	porFila := (w + 7) / 8
	if err := c.reservarMuestras(nombre, w, h, porFila*h); err != nil {
		return nil, err
	}
	bits, ok := l.muestrasDe(st)
	if !ok {
		return nil, c.imagenIlegible(nombre, "(una máscara) no se puede decodificar")
	}
	datos := make([]byte, porFila*h)
	copy(datos, bits)
	// En una máscara la muestra 0 PINTA salvo que /Decode diga lo contrario.
	sinPintar := uint32(1)
	decode := l.reales(primeroDe(st.Dict, "Decode", "D"))
	if len(decode) >= 1 && decode[0] == 1 {
		sinPintar = 0
	}
	n, ok := c.pintarZonaEnMuestras(datos, porFila, ctm, w, h, 1, 1, []uint32{sinPintar})
	if !ok {
		return nil, c.imagenDemasiado(nombre, w, h)
	}
	if n == 0 {
		return nil, errNadaQueCensurar
	}
	dict := pdfDict{}
	maps.Copy(dict, base)
	dict["ImageMask"] = true
	dict["BitsPerComponent"] = int64(1)
	if len(decode) >= 2 {
		dict["Decode"] = pdfArray{int64(decode[0]), int64(decode[1])}
	}
	dict["Filter"] = pdfName("FlateDecode")
	return &xobjNuevo{dict: dict, datos: comprimirFlate(datos)}, nil
}

// muestrasFlate empaqueta el mapa de bits como RGB (o gris) de 8 bits y lo comprime.
func muestrasFlate(img *image.NRGBA, gris bool) []byte {
	var buf bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&buf, zlib.BestSpeed)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	n := 3
	if gris {
		n = 1
	}
	fila := make([]byte, w*n)
	for y := range h {
		for x := range w {
			o := y*img.Stride + x*4
			if gris {
				fila[x] = img.Pix[o]
			} else {
				fila[x*3], fila[x*3+1], fila[x*3+2] = img.Pix[o], img.Pix[o+1], img.Pix[o+2]
			}
		}
		_, _ = zw.Write(fila)
	}
	_ = zw.Close()
	return buf.Bytes()
}

func comprimirFlate(datos []byte) []byte {
	return comprimirFlateA(datos, zlib.BestSpeed)
}

// comprimirFlateAlMaximo es comprimirFlate cuando lo que importa es el tamaño
// y no el tiempo: comprimir, archivar.
func comprimirFlateAlMaximo(datos []byte) []byte {
	return comprimirFlateA(datos, zlib.BestCompression)
}

func comprimirFlateA(datos []byte, nivel int) []byte {
	var buf bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&buf, nivel)
	_, _ = zw.Write(datos)
	_ = zw.Close()
	return buf.Bytes()
}

// --- Escribir los objetos nuevos ---------------------------------------------

// recursosCensurados construye los /Resources de la página censurada: los de
// origen, sin los XObject que se han sustituido del todo y con los nuevos. Si la
// censura no ha cambiado ningún recurso, `cambian` es false y la página copia los suyos.
func (e *PDFEnsamblador) recursosCensurados(doc *PDFDoc, n *nivelCensura) (recursos pdfDict, cambian bool, err error) {
	quitar, quitarSh, err := n.quitables(doc)
	if err != nil {
		return nil, false, err
	}
	limpias := n.marcasConTextoQuitado()
	if len(n.nuevos) == 0 && len(quitar) == 0 && len(quitarSh) == 0 && len(limpias) == 0 {
		return nil, false, nil
	}
	out := pdfDict{}
	for _, k := range clavesOrdenadas(n.recursos) {
		switch {
		case k == "XObject":
		case k == "Shading" && len(quitarSh) > 0:
			out[k] = e.copiarSinNombres(doc, n.recursos[k], quitarSh)
		case k == "Properties" && len(limpias) > 0:
			out[k] = e.propiedadesSinTexto(doc, n.recursos[k], limpias)
		default:
			out[k] = e.copiarValor(doc, n.recursos[k])
		}
	}
	xo := pdfDict{}
	if orig, ok := doc.resolver(n.recursos["XObject"]).(pdfDict); ok {
		for _, nombre := range clavesOrdenadas(orig) {
			if !quitar[nombre] {
				xo[nombre] = e.copiarValor(doc, orig[nombre])
			}
		}
	}
	nombres := make([]string, 0, len(n.nuevos))
	for nombre := range n.nuevos {
		nombres = append(nombres, string(nombre))
	}
	sort.Strings(nombres)
	for _, nombre := range nombres {
		num, err := e.materializarCensura(doc, n.nuevos[pdfName(nombre)])
		if err != nil {
			return nil, false, err
		}
		xo[pdfName(nombre)] = pdfRef{Num: num}
	}
	out["XObject"] = xo
	return out, true, nil
}

// quitables devuelve los XObject y los degradados que salen de los recursos de
// este nivel: los que tienen todos sus usos sustituidos, salvo los que dibuja un
// formulario sin recursos propios que viaja tal cual (pinta con estos, y lo que
// dibuja se ve fuera de la zona, igual que un original que la página dibuja dos
// veces y solo una cae dentro). En la copia de un formulario que comparte los
// recursos de su padre se quita además lo que quita el padre: la copia no lo usa
// —sus usos ya se sumaron a los del padre— y llevarlo sería llevar el original.
func (n *nivelCensura) quitables(doc *PDFDoc) (quitar, quitarSh map[pdfName]bool, err error) {
	if n.quitar != nil {
		return n.quitar, n.quitarSh, nil
	}
	quitar, quitarSh = n.originalesQueSobran(), sobran(n.usosSh, n.sustSh)
	if len(n.heredados) > 0 && (len(quitar) > 0 || len(quitarSh) > 0) {
		xo, sh, ok := n.usadosPorHeredados(doc)
		if !ok {
			return nil, nil, fmt.Errorf("%w: un objeto incrustado sin recursos propios comparte los de la "+
				"página y no se puede quitar el original sin romperlo", ErrRedaccionNoGarantizada)
		}
		for k := range xo {
			delete(quitar, k)
		}
		for k := range sh {
			delete(quitarSh, k)
		}
	}
	if n.padre != nil {
		pq, pqs, err := n.padre.quitables(doc)
		if err != nil {
			return nil, nil, err
		}
		for k := range pq {
			quitar[k] = true
		}
		for k := range pqs {
			quitarSh[k] = true
		}
	}
	n.quitar, n.quitarSh = quitar, quitarSh
	return quitar, quitarSh, nil
}

// copiarSinNombres copia un diccionario de recursos sin las entradas `quitar`.
func (e *PDFEnsamblador) copiarSinNombres(doc *PDFDoc, v pdfObj, quitar map[pdfName]bool) pdfDict {
	out := pdfDict{}
	if orig, ok := doc.resolver(v).(pdfDict); ok {
		for _, nombre := range clavesOrdenadas(orig) {
			if !quitar[nombre] {
				out[nombre] = e.copiarValor(doc, orig[nombre])
			}
		}
	}
	return out
}

// usadosPorHeredados devuelve los XObject y degradados que dibujan los
// formularios sin recursos propios que viajan sin reescribir desde este nivel, y
// los de los formularios sin recursos que ellos dibujan a su vez, que también
// pintan con estos. Solo se recorre cuando hace falta (hay un original que
// quitar), con su propio tope, y false si alguno no se puede leer entero.
func (n *nivelCensura) usadosPorHeredados(doc *PDFDoc) (xo, sh map[pdfName]bool, ok bool) {
	xo, sh = map[pdfName]bool{}, map[pdfName]bool{}
	xobjs, _ := doc.resolver(n.recursos["XObject"]).(pdfDict)
	pendientes := append([]*pdfStream(nil), n.heredados...)
	vistos := map[*pdfStream]bool{}
	numeros := map[int]bool{}
	bytesLeidos := 0
	for len(pendientes) > 0 {
		st := pendientes[len(pendientes)-1]
		pendientes = pendientes[:len(pendientes)-1]
		if vistos[st] || (st.Num > 0 && numeros[st.Num]) {
			continue
		}
		vistos[st], numeros[st.Num] = true, true
		if len(vistos) > maxFormulariosCensurados {
			return nil, nil, false
		}
		datos, err := doc.datosDeFlujo(st)
		if bytesLeidos += len(datos); err != nil || bytesLeidos > maxBytesFormularios {
			return nil, nil, false
		}
		dos, shs, ok := nombresQueDibuja(doc, datos)
		if !ok {
			return nil, nil, false
		}
		for _, nombre := range dos {
			xo[nombre] = true
			hijo, _ := doc.resolver(xobjs[nombre]).(*pdfStream)
			if hijo == nil {
				continue
			}
			if _, propios := doc.resolver(hijo.Dict["Resources"]).(pdfDict); !propios {
				pendientes = append(pendientes, hijo)
			}
		}
		for _, nombre := range shs {
			sh[nombre] = true
		}
	}
	return xo, sh, true
}

// nombresQueDibuja recorre un flujo de contenido y devuelve los nombres que
// dibuja con `Do` y con `sh`. Salta las imágenes en línea como la censura, y
// false si una no se cierra: a partir de ahí no se sabe qué es operador.
func nombresQueDibuja(doc *PDFDoc, contenido []byte) (dos, shs []pdfName, ok bool) {
	lx := &pdfLexer{buf: contenido}
	var ultimo pdfObj
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			return dos, shs, true
		}
		if empiezaObjeto(lx.buf[lx.pos]) {
			antes := lx.pos
			o, err := doc.parsearObjeto(lx)
			if err != nil || lx.pos == antes {
				lx.pos, ultimo = antes+1, nil
				continue
			}
			ultimo = o
			continue
		}
		nombre, _ := ultimo.(pdfName)
		ultimo = nil
		switch lx.operador() {
		case "":
			lx.pos++
		case "BI":
			fin, err := finDeImagenIncrustada(contenido, lx.pos)
			if err != nil {
				return nil, nil, false
			}
			lx.pos = fin
		case "Do":
			if nombre != "" {
				dos = append(dos, nombre)
			}
		case "sh":
			if nombre != "" {
				shs = append(shs, nombre)
			}
		}
	}
}

// materializarCensura escribe un objeto nuevo en el documento de salida.
func (e *PDFEnsamblador) materializarCensura(doc *PDFDoc, x *xobjNuevo) (int, error) {
	num := e.reservar()
	dict := pdfDict{}
	for _, k := range clavesOrdenadas(x.dict) {
		if claveQueNoViaja(k) {
			continue // procedencia: /Metadata, /PieceInfo… como en cualquier otra copia
		}
		dict[k] = e.copiarValor(doc, x.dict[k])
	}
	// En orden fijo: el orden decide los números de objeto, y un fichero de salida
	// distinto en cada ejecución con la misma entrada no se puede comparar.
	for _, a := range []struct {
		clave pdfName
		x     *xobjNuevo
	}{{"SMask", x.smask}, {"Mask", x.mask}} {
		if a.x == nil {
			continue
		}
		sn, err := e.materializarCensura(doc, a.x)
		if err != nil {
			return 0, err
		}
		dict[a.clave] = pdfRef{Num: sn}
	}
	if x.nivel != nil {
		r, cambian, err := e.recursosCensurados(doc, x.nivel)
		if err != nil {
			return 0, err
		}
		if !cambian {
			// Sin cambios de recursos, pero la copia de un formulario los sigue
			// necesitando: los suyos o los que heredaba de quien lo dibuja.
			r, _ = e.copiarValor(doc, x.nivel.recursos).(pdfDict)
		}
		if r == nil {
			r = pdfDict{}
		}
		dict["Resources"] = r
	}
	e.cuerpos[num-1] = objetoSalida{valor: dict, flujo: x.datos, esFlujo: true}
	return num, nil
}
