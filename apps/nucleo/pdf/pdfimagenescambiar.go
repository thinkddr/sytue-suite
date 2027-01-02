// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Cambiar las imágenes de una página sin tocar lo demás.
//
// Una imagen se ve a través de los recortes de su sitio: el marco de una celda, el borde
// de un formulario. Movida solo ella, se queda a medias o desaparece; aquí se mueve con
// ellos, como en Acrobat. Para eso se dibuja aparte, con el estado de su sitio repetido
// (nivelDeContenido.recorrerTodo apunta cuál es), y en el mismo punto del contenido, así que lo
// que tenía encima sigue encima. Si nada la recorta, ni antes ni después, basta con cambiar
// su matriz.
//
// Lo de dentro de un formulario se cambia en una copia para esa página: el mismo membrete
// puede estar en otras. Si la imagen tiene que salir de él, el formulario se dibuja en dos
// partes, con la imagen en medio.

// CambioDeObjeto es lo que se le hace a una imagen o a una forma, o a varias a la vez como si
// fueran una: un escaneo puede venir en tiras, y un dibujo son muchas.
type CambioDeObjeto struct {
	Pagina int      `json:"pagina"`
	IDs    []string `json:"ids"`
	// Rect es la caja nueva de lo que se ve. Sin ella se queda donde está.
	Rect *[4]float64 `json:"rect,omitempty"`
	// Cajas es la caja nueva de cada una, en el orden de IDs, en vez de una para todas: así se
	// alinean o se reparten.
	Cajas [][4]float64 `json:"cajas,omitempty"`
	// Giro en grados, como el reloj, y Voltear («h» o «v»), tal como se ve la página.
	Giro    float64 `json:"giro,omitempty"`
	Voltear string  `json:"voltear,omitempty"`
	// Orden la pone encima («frente») o debajo («fondo») de todo lo demás.
	Orden  string `json:"orden,omitempty"`
	Quitar bool   `json:"quitar,omitempty"`
	// Relleno y Trazo («#rrggbb», o «no» para quitarlo) y Grosor, en puntos, son de las formas:
	// a una imagen no le hacen nada.
	Relleno string  `json:"relleno,omitempty"`
	Trazo   string  `json:"trazo,omitempty"`
	Grosor  float64 `json:"grosor,omitempty"`
	// Opacidad, mayor que cero y hasta uno, es de lo que sea.
	Opacidad *float64 `json:"opacidad,omitempty"`
	// Recorte es la caja de la página por la que se ve una sola: lo que quede fuera se tapa, y lo
	// que otro recorte tapara dentro se destapa. SinRecorte se los quita a todas.
	Recorte    *[4]float64 `json:"recorte,omitempty"`
	SinRecorte bool        `json:"sin_recorte,omitempty"`
	// EnTodas lo hace también en las páginas donde sale igual, en el mismo sitio.
	EnTodas bool `json:"en_todas,omitempty"`
	// Trazado sustituye los puntos del trazado de una sola forma editable, en puntos de la página.
	Trazado []SegmentoDeTrazado `json:"trazado,omitempty"`
	// Fichero es la imagen que la sustituye, derecha y sin deformar dentro de su caja.
	Fichero []byte `json:"-"`
}

const (
	ordenFrente = "frente"
	ordenFondo  = "fondo"
	// maxEstadoRepetido acota lo que se repite para dibujar una imagen aparte.
	maxEstadoRepetido = 1 << 20
)

// errObjetoPerdido: el documento ya no es el que se leyó.
var errObjetoPerdido = inputError("That object is no longer in the document.")

// CambiarObjetoPDF devuelve el documento con ese cambio y en cuántas páginas se ha hecho.
func CambiarObjetoPDF(doc *PDFDoc, c CambioDeObjeto) ([]byte, int, error) {
	if err := c.validar(doc); err != nil {
		return nil, 0, err
	}
	ed := &editorDeContenido{doc: doc, e: NuevoEnsambladorPDF(), copias: map[string]int{}}
	porPagina, err := ed.repartir(c)
	if err != nil {
		return nil, 0, err
	}
	out, err := ed.documento(porPagina)
	return out, len(porPagina), err
}

// documento lo escribe entero, con esos cambios en sus páginas.
type editorDeContenido struct {
	doc *PDFDoc
	e   *PDFEnsamblador
	// copias son los formularios ya escritos, por su origen y lo que llevan dentro: el
	// membrete de cien páginas se cambia una vez.
	copias map[string]int
	// letras son las fuentes que se añaden al cambiar un texto, nums, sus objetos, y fuentes,
	// las que nombra el contenido de la página (o fuentesPorPagina cuando cambian varias).
	letras           *editorFuentes
	nums             numerosFuentes
	fuentes          map[pdfName]destinoFuente
	fuentesPorPagina map[int]map[pdfName]destinoFuente
	// sinFuentes son las que dejan de nombrar las páginas que cambian.
	sinFuentes map[pdfName]bool
	// motivos son los que se mueven con lo que rellenan, por su origen y a dónde, y repetido,
	// cuánto estado se ha repetido ya para dibujar formas aparte.
	motivos  map[string]int
	repetido int
	// opacos son los estados que ponen cada opacidad.
	opacos map[float64]int
}

func (ed *editorDeContenido) documento(porPagina map[int]cambiosDeNivel) ([]byte, error) {
	for i := range ed.doc.NumPaginas() {
		cambios := porPagina[i]
		var err error
		if cambios == nil {
			err = ed.e.AnadirPagina(ed.doc, i, 0)
		} else {
			err = ed.pagina(i, cambios)
		}
		if err != nil {
			return nil, err
		}
	}
	ed.e.ConservarFormulario(ed.doc)
	return ed.e.Bytes()
}

// PonerImagenPDF dibuja una imagen en esas páginas, contadas desde cero, por encima de lo que
// tengan: derecha, sin deformar y centrada en `rect`, que es de la página `en`.
func PonerImagenPDF(doc *PDFDoc, paginas []int, en int, rect [4]float64, fichero []byte) ([]byte, error) {
	if err := (CambioDeObjeto{Pagina: en, IDs: []string{""}, Rect: &rect}).validar(doc); err != nil {
		return nil, err
	}
	primera, err := doc.Pagina(en)
	if err != nil {
		return nil, err
	}
	e := NuevoEnsambladorPDF()
	num, ancho, alto, err := e.escribirImagen(fichero, "imagen")
	if err != nil {
		return nil, err
	}
	for i := range doc.NumPaginas() {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
		if !slices.Contains(paginas, i) {
			continue
		}
		pp := e.ultimaPendiente()
		r := mismoSitio(primera, pp.p, rect)
		m := sinDeformar(pp.p, esquinasDe(matriz{r[2] - r[0], 0, 0, r[3] - r[1], r[0], r[1]}), fichero, ancho, alto)
		nombre := e.recursoLibre(pp, "SytueImg")
		flujo := e.reservar()
		e.cuerpos[flujo-1] = objetoSalida{valor: pdfDict{}, flujo: []byte("q " + matrizCM(m) + " /" + string(nombre) + " Do Q\n"), esFlujo: true}
		e.anadirAlContenido(pp, pdfRef{Num: flujo}, false)
		pp.dict["Resources"] = e.recursosCon(pp, map[pdfName]pdfDict{"XObject": {nombre: pdfRef{Num: num}}})
		e.reserializarPendiente(pp)
	}
	e.ConservarFormulario(doc)
	return e.Bytes()
}

// sitioValido: ni infinitos ni una caja sin área.
func (c CambioDeObjeto) sitioValido() bool {
	if c.recorta() && (c.mueve() || len(c.Fichero) > 0 || c.SinRecorte == (c.Recorte != nil) || c.Recorte != nil && (len(c.IDs) != 1 || !cajaValida(*c.Recorte))) {
		return false // un recorte se dice de donde está, y solo
	}
	if !c.trazadoValido() || math.IsNaN(c.Giro) || math.IsInf(c.Giro, 0) {
		return false
	}
	if len(c.Cajas) > 0 && (len(c.Cajas) != len(c.IDs) || !c.soloCajas()) {
		return false
	}
	return (c.Rect == nil || cajaValida(*c.Rect)) && !slices.ContainsFunc(c.Cajas, func(r [4]float64) bool { return !cajaValida(r) })
}

func (c CambioDeObjeto) trazadoValido() bool {
	return len(c.Trazado) == 0 || !c.Quitar && !c.mueve() && !c.recorta() && len(c.Fichero) == 0 && len(c.IDs) == 1
}

func cajaValida(r [4]float64) bool {
	for _, v := range r {
		if !(math.Abs(v) < 1e6) { // tampoco NaN
			return false
		}
	}
	return r[2]-r[0] >= 0.1 && r[3]-r[1] >= 0.1
}

// soloCajas: nada de lo que se hace con todas como si fueran una.
func (c CambioDeObjeto) soloCajas() bool {
	return c.Rect == nil && c.Giro == 0 && c.Voltear == "" && !c.Quitar && len(c.Fichero) == 0
}

func (c CambioDeObjeto) tieneCambio() bool {
	return c.Quitar || c.mueve() || c.recorta() || c.Opacidad != nil || len(c.Fichero) > 0 || len(c.Trazado) > 0 || c.aspecto() != (aspectoDeForma{})
}

func (c CambioDeObjeto) validar(doc *PDFDoc) error {
	switch {
	case c.Pagina < 0 || c.Pagina >= doc.NumPaginas():
		return inputError("That page does not exist.")
	case len(c.IDs) == 0:
		return inputError("Say what to change.")
	case !c.sitioValido():
		return inputError("The new position is not valid.")
	case c.Voltear != "" && c.Voltear != "h" && c.Voltear != "v":
		return inputError(`It can be flipped "h" or "v".`)
	case c.Orden != "" && c.Orden != ordenFrente && c.Orden != ordenFondo:
		return inputError(`It can be sent to "frente" or "fondo".`)
	case c.Opacidad != nil && !(*c.Opacidad > 0 && *c.Opacidad <= 1):
		return inputError("The opacity goes from 0 to 1.")
	case !c.tieneCambio():
		return inputError("Say how to change it.")
	}
	if len(c.Trazado) > 0 {
		if err := validarTrazado(c.Trazado); err != nil {
			return err
		}
	}
	return c.aspecto().validar()
}

// mueve dice si lo cambia de sitio, de tamaño o de altura.
func (c CambioDeObjeto) mueve() bool {
	return c.Rect != nil || len(c.Cajas) > 0 || c.Giro != 0 || c.Voltear != "" || c.Orden != ""
}

// recorta dice si le cambia lo que se ve de él.
func (c CambioDeObjeto) recorta() bool { return c.Recorte != nil || c.SinRecorte }

func (c CambioDeObjeto) aspecto() aspectoDeForma {
	return aspectoDeForma{relleno: c.Relleno, trazo: c.Trazo, grosor: c.Grosor}
}

func (c CambioDeObjeto) admiteObjeto(im ObjetoDePagina) error {
	if !c.Quitar && im.Fija && (c.mueve() || c.SinRecorte || len(c.Trazado) > 0) {
		return inputError("That object cannot be moved: it is cut out with the shape of some letters, or its page is damaged.")
	}
	if len(c.Trazado) > 0 && im.Tipo != tipoForma {
		return inputError("Only a shape's path can be edited.")
	}
	if len(c.Fichero) > 0 && im.Tipo != "" {
		return inputError("Only an image can be replaced with another one.")
	}
	return nil
}

// cambioDeOperador es lo que se hace con un Do, una imagen en línea o lo que pinta una forma.
type cambioDeOperador struct {
	quitar  bool
	mascara bool   // es una máscara de imagen (/ImageMask true)
	mover   matriz // en la página
	orden   string
	aspecto aspectoDeForma // de una forma o máscara de imagen
	// opacidad la pone, si no es cero, y recorte, la caja de la página por la que se ve.
	// destapar es sin los recortes de su sitio.
	opacidad float64
	recorte  *[4]float64
	destapar bool
	// trazado sustituye los operadores del trazado de una forma, en puntos de la página.
	trazado []SegmentoDeTrazado
	// nueva es la imagen que se dibuja en su lugar, si no es cero, y colocar dónde, en la
	// página y antes de mover.
	nueva   int
	colocar matriz
	// dentro son los de los operadores del formulario que dibuja, y fuentes, las que añade
	// a sus recursos.
	dentro  cambiosDeNivel
	fuentes map[pdfName]destinoFuente
	// texto es lo que se escribe en lugar de un operador de texto, y marca, en lugar de un
	// BDC (pdftextocambiar.go).
	texto *escrituraDeTexto
	marca string
	// enLugar es lo que se escribe tal cual en lugar del operador, y sinFuentes, las que deja de
	// nombrar el formulario que dibuja (pdftrazar.go).
	enLugar    string
	sinFuentes map[pdfName]bool
}

type cambiosDeNivel map[int]*cambioDeOperador

// repartir dice qué operadores cambian en cada página.
func (ed *editorDeContenido) repartir(c CambioDeObjeto) (map[int]cambiosDeNivel, error) {
	p, ims, err := ed.objetosDe(c.Pagina)
	if err != nil {
		return nil, err
	}
	elegidas := make([]ObjetoDePagina, 0, len(c.IDs))
	junta := ObjetoDePagina{Rect: [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}}
	for _, id := range c.IDs {
		k := slices.IndexFunc(ims, func(im ObjetoDePagina) bool { return im.ID == id })
		if k < 0 {
			return nil, errObjetoPerdido
		}
		im := ims[k]
		if err := c.admiteObjeto(im); err != nil {
			return nil, err
		}
		elegidas = append(elegidas, im)
		junta.Rect = [4]float64{
			min(junta.Rect[0], im.Rect[0]), min(junta.Rect[1], im.Rect[1]),
			max(junta.Rect[2], im.Rect[2]), max(junta.Rect[3], im.Rect[3]),
		}
	}
	// En el orden en que se pintan: la nueva ocupa el sitio de la primera.
	slices.SortStableFunc(elegidas, func(a, b ObjetoDePagina) int { return compararCaminos(a.ID, b.ID) })
	modelo := cambioDeOperador{quitar: c.Quitar, orden: c.Orden, aspecto: c.aspecto(), destapar: c.SinRecorte, trazado: c.Trazado}
	if c.Opacidad != nil {
		modelo.opacidad = *c.Opacidad
	}
	if c.Recorte != nil {
		if err := modelo.recortar(elegidas[0], *c.Recorte); err != nil {
			return nil, err
		}
	}
	mover := c.movimientos(p, elegidas, junta.Rect)
	if len(c.Fichero) > 0 && !c.Quitar {
		if len(elegidas) == 1 && elegidas[0].Torcida {
			junta.esquinas = elegidas[0].esquinas
		} else {
			junta.esquinas = esquinasDe(matriz{junta.Rect[2] - junta.Rect[0], 0, 0, junta.Rect[3] - junta.Rect[1], junta.Rect[0], junta.Rect[1]})
		}
		num, ancho, alto, err := ed.e.escribirImagen(c.Fichero, "imagen")
		if err != nil {
			return nil, err
		}
		modelo.nueva, modelo.colocar = num, sinDeformar(p, junta.esquinas, c.Fichero, ancho, alto)
	}
	return ed.enSusPaginas(c, elegidas, ims, modelo, mover)
}

// recortar apunta el recorte de esa, que no pasa de lo que ella ocupa.
func (c *cambioDeOperador) recortar(o ObjetoDePagina, caja [4]float64) error {
	ocupa := o.Rect
	if o.Entera != nil && !o.Fija { // la que no se puede sacar de donde está sigue con el suyo
		ocupa = *o.Entera
	}
	caja = cajaComun(caja, ocupa)
	if cajaVacia(caja) {
		return inputError("Nothing would be left to see.")
	}
	dentro := recorteDePagina{caja: o.Rect, justo: true}
	c.recorte, c.destapar = &caja, !dentro.deja(puntasDeCaja(caja))
	return nil
}

// enSusPaginas apunta el cambio en la página dicha y, si se pide, en todas las que tienen lo
// mismo en el mismo sitio.
func (ed *editorDeContenido) enSusPaginas(c CambioDeObjeto, elegidas, ims []ObjetoDePagina, modelo cambioDeOperador, mover []matriz) (map[int]cambiosDeNivel, error) {
	out := map[int]cambiosDeNivel{}
	if !ed.apuntar(out, c.Pagina, elegidas, ims, modelo, mover) {
		return nil, errObjetoPerdido
	}
	for i := 0; c.EnTodas && i < ed.doc.NumPaginas(); i++ {
		if i == c.Pagina {
			continue
		}
		// Una página que no se puede leer se queda como está, y no sale en la cuenta.
		if _, suyas, err := ed.objetosDe(i); err == nil {
			ed.apuntar(out, i, elegidas, suyas, modelo, mover)
		}
	}
	return out, nil
}

// objetosDe son los de una página cuyo contenido se puede volver a escribir.
func (ed *editorDeContenido) objetosDe(i int) (PDFPagina, []ObjetoDePagina, error) {
	p, err := ed.doc.Pagina(i)
	if err != nil {
		return p, nil, err
	}
	contenido, err := ed.doc.contenidoDePagina(p)
	if err != nil {
		return p, nil, err
	}
	return p, ed.doc.objetosColocados(p, contenido, i, true), nil
}

// apuntar busca las elegidas entre las de la página i y apunta el cambio, con lo que se mueve
// cada una. Falso si no están todas: media imagen no se cambia.
func (ed *editorDeContenido) apuntar(out map[int]cambiosDeNivel, i int, elegidas, suyas []ObjetoDePagina, modelo cambioDeOperador, mover []matriz) bool {
	caminos := make([]string, 0, len(elegidas))
	for n, im := range elegidas {
		k := slices.IndexFunc(suyas, func(x ObjetoDePagina) bool { return x.igualQue(im) && !slices.Contains(caminos, x.ID) })
		if k < 0 || suyas[k].Fija && (mover[n] != identidad || modelo.orden != "" || modelo.destapar || len(modelo.trazado) > 0) {
			return false
		}
		caminos = append(caminos, suyas[k].ID)
	}
	cambios := cambiosDeNivel{}
	for n, camino := range caminos {
		c := modelo
		c.mover = mover[n]
		c.mascara = elegidas[n].EsMascara
		c.destapar = c.destapar && elegidas[n].Entera != nil
		if n > 0 && modelo.nueva != 0 {
			c = cambioDeOperador{quitar: true} // la nueva ocupa el sitio de todas
		}
		if len(elegidas) > 1 {
			c.aspecto = c.aspecto.paraUnaDe(elegidas, elegidas[n])
		}
		cambios.poner(camino, c)
	}
	out[i] = cambios
	return true
}

// igualQue dice si es la misma imagen en el mismo sitio, sea o no la misma página.
func (im ObjetoDePagina) igualQue(otra ObjetoDePagina) bool {
	if im.Pagina == otra.Pagina {
		return im.ID == otra.ID
	}
	if im.objeto != otra.objeto || im.huella != otra.huella || im.objeto == 0 && im.huella == [sha256.Size]byte{} {
		return false
	}
	for k := range im.esquinas {
		if math.Hypot(im.esquinas[k][0]-otra.esquinas[k][0], im.esquinas[k][1]-otra.esquinas[k][1]) > 0.5 {
			return false
		}
	}
	return true
}

func (cs cambiosDeNivel) poner(camino string, c cambioDeOperador) {
	paso, resto, hay := strings.Cut(camino, ".")
	k, _ := strconv.Atoi(paso)
	if !hay {
		cs[k] = &c
		return
	}
	if cs[k] == nil {
		cs[k] = &cambioDeOperador{dentro: cambiosDeNivel{}}
	}
	cs[k].dentro.poner(resto, c)
}

func compararCaminos(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	return slices.CompareFunc(x, y, func(p, q string) int {
		n, _ := strconv.Atoi(p)
		m, _ := strconv.Atoi(q)
		return n - m
	})
}

// --- Dónde queda ----------------------------------------------------------------

// movimientos es lo que se mueve cada una de las elegidas: todas lo mismo, o cada una a su caja.
func (c CambioDeObjeto) movimientos(p PDFPagina, elegidas []ObjetoDePagina, junta [4]float64) []matriz {
	out := make([]matriz, len(elegidas))
	todas := c.movimiento(p, junta)
	for n, im := range elegidas {
		out[n] = todas
		if len(c.Cajas) == 0 {
			continue
		}
		suya := c.Cajas[slices.Index(c.IDs, im.ID)]
		if !yaEstaAhi(suya, im.Rect) {
			out[n] = CambioDeObjeto{Rect: &suya}.movimiento(p, im.Rect)
		}
	}
	return out
}

// yaEstaAhi: la que ya estaba en su sitio al alinear no se toca.
func yaEstaAhi(a, b [4]float64) bool {
	for k := range a {
		if math.Abs(a[k]-b[k]) > 0.01 {
			return false
		}
	}
	return true
}

// movimiento es lo que lleva en la página lo que se veía en `r` a su sitio nuevo.
func (c CambioDeObjeto) movimiento(p PDFPagina, r [4]float64) matriz {
	if c.Quitar || c.Rect == nil && c.Giro == 0 && c.Voltear == "" {
		return identidad
	}
	vista := aSuVista(p)
	vuelta, ok := vista.inversa()
	if !ok {
		return identidad
	}
	v := rectEn(vista, r)
	m := matriz{1, 0, 0, 1, -(v[0] + v[2]) / 2, -(v[1] + v[3]) / 2}
	switch c.Voltear {
	case "h":
		m = m.por(matriz{-1, 0, 0, 1, 0, 0})
	case "v":
		m = m.por(matriz{1, 0, 0, -1, 0, 0})
	}
	m = m.por(giroDelReloj(c.Giro))
	b := rectEn(m, v) // con el giro a escuadra, su caja
	if c.Rect != nil {
		d := rectEn(vista, *c.Rect)
		if c.Giro != 0 && math.Mod(c.Giro, 90) != 0 {
			b = cajaDeLoGirado(m, v)
		}
		m = m.por(matriz{(d[2] - d[0]) / (b[2] - b[0]), 0, 0, (d[3] - d[1]) / (b[3] - b[1]), (d[0] + d[2]) / 2, (d[1] + d[3]) / 2})
		return vista.por(m).por(vuelta)
	}
	x, y := (v[0]+v[2])/2, (v[1]+v[3])/2
	if math.Mod(c.Giro, 90) == 0 {
		// Una apaisada al pie de la hoja, de pie, se saldría por abajo.
		x = dentroDe(x, b[2]-b[0], p.Ancho, v[0], v[2])
		y = dentroDe(y, b[3]-b[1], p.Alto, v[1], v[3])
	}
	return vista.por(m).por(matriz{1, 0, 0, 1, x, y}).por(vuelta)
}

// dentroDe corre el centro para que algo de ese largo no se salga de la hoja, si cabe y lo
// de antes, de `desde` a `hasta`, tampoco se salía.
func dentroDe(centro, largo, hoja, desde, hasta float64) float64 {
	if largo > hoja || desde < -0.5 || hasta > hoja+0.5 {
		return centro
	}
	return max(largo/2, min(centro, hoja-largo/2))
}

func cajaDeLoGirado(m matriz, r [4]float64) [4]float64 {
	puntos := [][2]float64{{r[0], r[1]}, {r[2], r[1]}, {r[2], r[3]}, {r[0], r[3]}}
	for i, p := range puntos {
		puntos[i][0], puntos[i][1] = puntoEn(m, p[0], p[1])
	}
	return cajaDePuntos(puntos)
}

// giroDelReloj gira esos grados alrededor del origen, exacto en los cuartos de vuelta.
func giroDelReloj(grados float64) matriz {
	seno, coseno := math.Sincos(-grados * math.Pi / 180)
	if math.Mod(grados, 90) == 0 {
		seno, coseno = math.Round(seno), math.Round(coseno)
	}
	return matriz{coseno, seno, -seno, coseno, 0, 0}
}

// sinDeformar coloca una imagen, derecha según se ve la página, lo más grande que cabe en
// esas esquinas y centrada. De las ocho formas de ponerla en ellas, la que menos la tumba.
func sinDeformar(p PDFPagina, esquinas [4][2]float64, fichero []byte, ancho, alto float64) matriz {
	vista := aSuVista(p)
	vuelta, _ := vista.inversa()
	for i, q := range esquinas {
		esquinas[i][0], esquinas[i][1] = puntoEn(vista, q[0], q[1])
	}
	var origen, u, v [2]float64
	mejor := math.Inf(-1)
	for i := range 4 {
		for _, paso := range []int{1, 3} {
			o, a, b := esquinas[i], esquinas[(i+paso)%4], esquinas[(i+4-paso)%4]
			du, dv := [2]float64{a[0] - o[0], a[1] - o[1]}, [2]float64{b[0] - o[0], b[1] - o[1]}
			if d := du[0]/math.Hypot(du[0], du[1]) + dv[1]/math.Hypot(dv[0], dv[1]); d > mejor+1e-9 {
				mejor, origen, u, v = d, o, du, dv
			}
		}
	}
	w, h := math.Hypot(u[0], u[1]), math.Hypot(v[0], v[1])
	girada, ancho, alto := matrizDeOrientacion(fichero, ancho, alto)
	esc := min(w/ancho, h/alto)
	return girada.
		por(matriz{esc, 0, 0, esc, (w - ancho*esc) / 2, (h - alto*esc) / 2}).
		por(matriz{u[0] / w, u[1] / w, v[0] / h, v[1] / h, origen[0], origen[1]}).
		por(vuelta)
}

// --- Escribirlo -----------------------------------------------------------------

// dibujoNuevo es lo que se dibuja en un nivel en lugar de uno de sus operadores.
type dibujoNuevo struct {
	dibujo string
	// aparte: fuera del estado de su sitio, que se repite, y todo movido.
	aparte bool
	mover  matriz
	orden  string
	// libre es la caja de la página en la que pinta un texto que va aparte sin los recortes
	// de su sitio, y estado, con qué estado, si no es el de donde se escribe.
	libre  *[4]float64
	estado *corteDeNivel
	// recorta: no pinta, es el recorte que se queda de una forma que se va.
	recorta bool
}

// trozoDeNivel es un contenido completo: lo que queda de un nivel, o una imagen que sale.
type trozoDeNivel struct {
	contenido   []byte
	dibujoNuevo // cómo dibujarlo un nivel más arriba, aún sin su dibujo
}

// nivelCambiado es un nivel mientras se escribe con sus cambios.
type nivelCambiado struct {
	*nivelDeContenido
	piezas map[int][]dibujoNuevo
	cortes map[int]corteDeNivel
	pag    *paginaConCapas // para quitar un operador con lo que solo lo envolvía a él
	// nuevos, motivos y estados son los XObjects, los motivos y los estados gráficos que nombra, en
	// el documento que se escribe.
	nuevos, motivos, estados pdfDict
	marcas                   map[int]string // los BDC que cambian
	// fuentes son las nuevas que nombra, y pendientes, los textos que salen de su sitio, por
	// el ET detrás del que van.
	fuentes         map[pdfName]destinoFuente
	pendientes      map[int][]dibujoNuevo
	sinFuentes      map[pdfName]bool
	recortesDeFuera []recorteConCTM
}

// recorteConCTM es un recorte (W/W* o el /BBox de un formulario) junto con la
// CTM de página en la que se describieron sus coordenadas.
type recorteConCTM struct {
	ctm matriz
	ops string
}

// corteDeNivel es lo que cierra lo abierto en un operador y lo que lo vuelve a abrir.
type corteDeNivel struct {
	niveles int // los q abiertos
	estado  []byte
	marcas  []int // las abiertas, o las que se lleva una imagen que cambia de orden
}

func (ed *editorDeContenido) pagina(i int, cambios cambiosDeNivel) error {
	p, err := ed.doc.Pagina(i)
	if err != nil {
		return err
	}
	contenido, err := ed.doc.contenidoDePagina(p)
	if err != nil {
		return err
	}
	l := &lienzo{d: ed.doc, ocgApagados: ed.doc.ocgApagados()}
	n, err := ed.cambiar(l.nivelDePagina(p, contenido), cambios, nil)
	if err != nil {
		return err
	}
	if fs := ed.fuentesPorPagina[i]; len(fs) > 0 {
		n.fuentes = fs
	} else {
		n.fuentes = ed.fuentes
	}
	n.sinFuentes = ed.sinFuentes
	nuevo := n.enUno()
	if err := ed.e.anadirPagina(ed.doc, i, 0, opcionesPagina{contenido: nuevo, recursos: ed.recursos(n, nuevo)}); err != nil {
		return err
	}
	if pp, grupo := ed.e.ultimaPendiente(), ed.doc.grupoDePDFA(); grupo != nil && cambios.dejanVer() && pp.dict["Group"] == nil {
		pp.dict["Group"] = grupo
		ed.e.reserializarPendiente(pp)
	}
	return nil
}

// dejanVer dice si algo queda transparente.
func (cs cambiosDeNivel) dejanVer() bool {
	for _, c := range cs {
		if c.opacidad > 0 && c.opacidad < 1 || c.dentro.dejanVer() {
			return true
		}
	}
	return false
}

// cambiar prepara el nivel con sus cambios: qué se dibuja en lugar de cada operador.
func (ed *editorDeContenido) cambiar(nivel *nivelDeContenido, cambios cambiosDeNivel, recortesDeFuera []recorteConCTM) (*nivelCambiado, error) {
	n := &nivelCambiado{
		nivelDeContenido: nivel, piezas: map[int][]dibujoNuevo{}, cortes: map[int]corteDeNivel{}, nuevos: pdfDict{}, motivos: pdfDict{}, estados: pdfDict{},
		marcas: map[int]string{}, pendientes: map[int][]dibujoNuevo{}, recortesDeFuera: recortesDeFuera,
		pag: &paginaConCapas{contenido: nivel.contenido, ops: nivel.ops, quitados: make([]bool, len(nivel.ops))},
	}
	var fallo error
	texto := func(k int, r *lecturaDeNivel) {
		c := cambios[k]
		switch op := n.ops[k].op; {
		case fallo != nil:
		case c != nil && (op == "sh" || acabaTrazado[op]):
			if n.piezas[k], fallo = ed.formaCambiada(n, k, r, c); fallo == nil && n.salen(k) {
				n.cortes[k] = r.corte()
			}
		default:
			fallo = ed.textoCambiado(n, k, r, c)
		}
	}
	r := n.recorrerTodo(texto, func(k int, r *lecturaDeNivel) {
		c := cambios[k]
		if c == nil || fallo != nil {
			return
		}
		var ps []dibujoNuevo
		switch {
		case c.quitar:
		case c.dentro != nil:
			ps, fallo = ed.formulario(n, k, r, c)
		default:
			ps, fallo = ed.imagenCambiada(n, k, r, c)
		}
		if n.piezas[k] = ps; n.salen(k) {
			n.cortes[k] = r.corte()
		}
	})
	if fallo != nil {
		return nil, fallo
	}
	n.quitarLoCambiado(r)
	n.cortes[len(n.ops)] = corteDeNivel{niveles: len(r.pila) - 1, marcas: r.marcas}
	return n, nil
}

// quitarLoCambiado aparta del contenido lo que se dibuja en otro sitio o ya no se dibuja.
func (n *nivelCambiado) quitarLoCambiado(r *lecturaDeNivel) {
	for k, ps := range n.piezas {
		if !slices.ContainsFunc(ps, func(p dibujoNuevo) bool { return p.orden == "" }) {
			a, b := n.pag.tramoDe(k)
			for ; a <= b; a++ {
				n.pag.quitados[a] = true
			}
		}
	}
	if len(n.cortes) > 0 {
		for _, k := range r.sobran { // cerraría lo que abrimos nosotros
			n.pag.quitados[k] = true
		}
	}
	for k, ps := range n.piezas {
		if c, hay := n.cortes[k]; hay && !slices.ContainsFunc(ps, func(p dibujoNuevo) bool { return p.orden == "" && !p.recorta }) {
			c.marcas = n.marcasQueSalen(k, c.marcas)
			n.cortes[k] = c
		}
	}
}

// salen dice si alguna de las piezas del operador k se dibuja fuera de su sitio.
func (n *nivelCambiado) salen(k int) bool {
	return slices.ContainsFunc(n.piezas[k], func(p dibujoNuevo) bool { return p.aparte })
}

// imagenCambiada es lo que se dibuja en lugar de la imagen del operador k.
func (ed *editorDeContenido) imagenCambiada(n *nivelCambiado, k int, r *lecturaDeNivel, c *cambioDeOperador) ([]dibujoNuevo, error) {
	s, o := r.estado(), n.ops[k]
	dibujo := string(n.contenido[o.ini:o.fin])
	esquinas := esquinasDe(s.ctm)
	aqui, _ := s.ctm.inversa()
	nuevas := esquinasDe(s.ctm.por(c.mover))
	propia := identidad
	if c.nueva != 0 {
		nombre := n.nombrar("SytueImg", pdfRef{Num: c.nueva})
		dibujo = "/" + string(nombre) + " Do"
		propia = c.colocar.por(aqui)
		nuevas = esquinasDe(c.colocar.por(c.mover))
	}
	p := dibujoNuevo{mover: c.mover, orden: c.orden}
	p.aparte = c.orden != "" || c.mover != identidad && (!s.recorte.deja(esquinas) || !s.recorte.deja(nuevas))
	if !p.aparte && c.mover != identidad {
		propia = propia.por(s.ctm).por(c.mover).por(aqui)
	}
	estado := ed.velo(n, s, c)
	if c.mascara && c.nueva == 0 {
		switch {
		case c.aspecto.relleno == sinColor:
			return nil, inputError("An image mask needs a colour. Remove it instead.")
		case c.aspecto.relleno != "":
			if col, ok := colorDeHex(c.aspecto.relleno); ok {
				estado += operadorDeColor(col, "rg") + " "
			}
		case c.mover != identidad && (!p.aparte || n.st == nil):
			estado = ed.motivosMovidos(n, r, c) + estado
		}
	}
	if propia != identidad {
		estado += matrizCM(propia) + " "
	}
	if estado != "" {
		dibujo = "q " + estado + dibujo + " Q"
	}
	p.dibujo = dibujo
	p.destapar(r, c, cajaDePuntos(esquinas[:]))
	return []dibujoNuevo{p}, nil
}

// velo son los operadores que le ponen la opacidad y el recorte a lo que se dibuja detrás.
func (ed *editorDeContenido) velo(n *nivelCambiado, s *estadoDeNivel, c *cambioDeOperador) string {
	var b strings.Builder
	if c.opacidad > 0 {
		num, hay := ed.opacos[c.opacidad]
		if !hay {
			num = ed.e.reservar()
			ed.e.cuerpos[num-1] = objetoSalida{valor: pdfDict{"Type": pdfName("ExtGState"), "ca": c.opacidad, "CA": c.opacidad}}
			if ed.opacos == nil {
				ed.opacos = map[float64]int{}
			}
			ed.opacos[c.opacidad] = num
		}
		cat, _ := n.d.resolver(n.recursos["ExtGState"]).(pdfDict)
		b.WriteString("/" + string(nombrarEn(cat, n.estados, "SytueOp", pdfRef{Num: num})) + " gs ")
	}
	if aqui, ok := s.ctm.inversa(); ok && c.recorte != nil {
		op := " m "
		for _, q := range puntasDeCaja(*c.recorte) {
			x, y := puntoEn(aqui, q[0], q[1])
			b.WriteString(numPDFDecimales(x, 6) + " " + numPDFDecimales(y, 6) + op) // la matriz los estira
			op = " l "
		}
		b.WriteString("h W n ")
	}
	return b.String()
}

// destapar dibuja la pieza, que sin recortes ocupa esa caja, fuera de los de su sitio.
func (p *dibujoNuevo) destapar(r *lecturaDeNivel, c *cambioDeOperador, caja [4]float64) {
	if !c.destapar {
		return
	}
	if c.recorte != nil {
		caja = *c.recorte
	}
	p.aparte, p.libre, p.estado = true, &caja, r.corteLibre()
}

// formulario cambia las imágenes de dentro del formulario que dibuja el operador k.
func (ed *editorDeContenido) formulario(n *nivelCambiado, k int, r *lecturaDeNivel, c *cambioDeOperador) ([]dibujoNuevo, error) {
	f := n.nivelDeFormulario(k, r.estado())
	if f == nil {
		return nil, errObjetoPerdido
	}
	clipsDeFuera := append(slices.Clone(n.recortesDeFuera), r.recortesPropios()...)
	dentro, err := ed.cambiar(f, c.dentro, clipsDeFuera)
	if err != nil {
		return nil, err
	}
	dentro.fuentes, dentro.sinFuentes = c.fuentes, c.sinFuentes
	if ps, ok := ed.formularioSinPartir(n, dentro, r, clipsDeFuera); ok {
		return ps, nil
	}
	var ps []dibujoNuevo
	for _, t := range dentro.enTrozos() {
		nombre := n.nombrar("SytueFm", pdfRef{Num: ed.copia(dentro, t.contenido, t.libre)})
		t.dibujo, t.estado = "/"+string(nombre)+" Do", nil
		if t.libre != nil {
			t.estado = r.corteLibre()
		}
		ps = append(ps, t.dibujoNuevo)
	}
	return ps, nil
}

// formularioSinPartir deja el formulario en un solo XObject cuando lo único que
// sale de su recorte se está destapando: así un grupo de transparencia no se parte
// en varios (que cambiarían el tono de lo que se solapa o lleva opacidad).
func (ed *editorDeContenido) formularioSinPartir(n, dentro *nivelCambiado, r *lecturaDeNivel, clipsDeFuera []recorteConCTM) ([]dibujoNuevo, bool) {
	soloLibre, ok := dentro.soloDestapado()
	if !ok {
		return nil, false
	}
	var recorteBBox string
	var cajaCopia *[4]float64
	if bbox, hay := dentro.d.cajaDe(dentro.st.Dict["BBox"]); hay {
		cajaOrig := recorteDeRect(dentro.base, bbox)
		if !cajaOrig.deja(puntasDeCaja(soloLibre)) {
			recorteBBox = fmt.Sprintf("%s %s %s %s re W n\n",
				numPDF(bbox[0]), numPDF(bbox[1]), numPDF(bbox[2]-bbox[0]), numPDF(bbox[3]-bbox[1]))
			total := cajaQueJunta(cajaOrig.caja, soloLibre)
			cajaCopia = &total
		}
	}
	cortaPadre := !r.estado().recorte.deja(puntasDeCaja(soloLibre))
	var recortePadre string
	if cortaPadre {
		recortePadre, ok = recortesEn(clipsDeFuera, dentro.base)
		if !ok {
			return nil, false
		}
	}
	contenido := dentro.enUnoConRecorte(recortePadre + recorteBBox)
	nombre := n.nombrar("SytueFm", pdfRef{Num: ed.copia(dentro, contenido, cajaCopia)})
	p := dibujoNuevo{dibujo: "/" + string(nombre) + " Do", mover: identidad}
	if cortaPadre {
		p.aparte, p.libre, p.estado = true, &soloLibre, r.corteLibre()
	}
	return []dibujoNuevo{p}, true
}

// soloDestapado devuelve la caja en página de todas las piezas aparte del nivel
// si las hay, todas son destapados sin mover ni reordenar, y el nivel cierra bien.
func (n *nivelCambiado) soloDestapado() ([4]float64, bool) {
	if len(n.cortes) <= 1 || !n.cierra() {
		return [4]float64{}, false
	}
	caja := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	hay := false
	for _, ps := range n.piezas {
		for _, p := range ps {
			if !p.aparte {
				continue
			}
			if p.libre == nil || p.orden != "" || p.mover != identidad {
				return [4]float64{}, false
			}
			caja = cajaQueJunta(caja, *p.libre)
			hay = true
		}
	}
	return caja, hay
}

// recortesPropios devuelve los recortes vigentes en este nivel: su /BBox si es
// un formulario, y cada recorte W/W* activo en su pila.
func (r *lecturaDeNivel) recortesPropios() []recorteConCTM {
	var out []recorteConCTM
	if r.n.st != nil {
		if bbox, hay := r.n.d.cajaDe(r.n.st.Dict["BBox"]); hay {
			out = append(out, recorteConCTM{
				ctm: r.n.base,
				ops: fmt.Sprintf("%s %s %s %s re W n", numPDF(bbox[0]), numPDF(bbox[1]), numPDF(bbox[2]-bbox[0]), numPDF(bbox[3]-bbox[1])),
			})
		}
	}
	for _, s := range r.pila {
		for _, t := range s.repetir {
			if !t.recorta || t == (trozoRepetible{}) {
				continue
			}
			out = append(out, recorteConCTM{
				ctm: t.ctm,
				ops: t.texto + string(r.n.contenido[t.ini:t.fin]) + " n",
			})
		}
	}
	return out
}

// recortesEn reescribe esos recortes para aplicarlos cuando la CTM vigente es `destino`.
func recortesEn(clips []recorteConCTM, destino matriz) (string, bool) {
	if len(clips) == 0 {
		return "", true
	}
	invDestino, ok := destino.inversa()
	if !ok {
		return "", false
	}
	var b strings.Builder
	for _, cl := range clips {
		aDestino := cl.ctm.por(invDestino)
		deVuelta, ok := aDestino.inversa()
		if !ok {
			return "", false
		}
		if aDestino != identidad {
			b.WriteString(matrizCM(aDestino) + "\n")
		}
		b.WriteString(cl.ops + "\n")
		if aDestino != identidad {
			b.WriteString(matrizCM(deVuelta) + "\n")
		}
	}
	return b.String(), true
}

// nombrar da a un objeto nuevo un nombre que el nivel no usa.
func (n *nivelCambiado) nombrar(nombre pdfName, ref pdfRef) pdfName {
	cat, _ := n.d.resolver(n.recursos["XObject"]).(pdfDict)
	return nombrarEn(cat, n.nuevos, nombre, ref)
}

// nombrarEn apunta el objeto en `nuevos` con un nombre que no está en el catálogo.
func nombrarEn(cat, nuevos pdfDict, nombre pdfName, ref pdfRef) pdfName {
	for i := 1; ; i++ {
		libre := nombre + pdfName(strconv.Itoa(i))
		if cat[libre] != nil {
			continue
		}
		if ya, hay := nuevos[libre]; hay && ya != ref {
			continue
		}
		nuevos[libre] = ref
		return libre
	}
}

// sePuedeRepetir dice si se puede volver al estado de aquí desde otro sitio.
func (r *lecturaDeNivel) sePuedeRepetir() bool { return !r.enTexto && r.repetible() }

// recortadaConTexto dice si el objeto es fijo específicamente por un recorte con letras
// (Tr 4..7) y sigue admitiendo estrechar el recorte o cambiar la opacidad en su sitio.
func (r *lecturaDeNivel) recortadaConTexto() bool {
	if r.enTexto || !r.n.cierra() {
		return false
	}
	for i := range r.pila {
		if r.pila[i].porLetras {
			return true
		}
	}
	return false
}

// repetible es lo mismo sin mirar si hay un texto abierto.
func (r *lecturaDeNivel) repetible() bool {
	if !r.n.cierra() {
		return false
	}
	tamano := 0
	for i := range r.pila {
		if r.pila[i].porLetras {
			return false
		}
		tamano += r.pila[i].tamano
	}
	return tamano <= maxEstadoRepetido
}

// cierra dice si detrás del contenido se puede escribir otro. Un Q de más no lo impide: se
// quita.
func (n *nivelDeContenido) cierra() bool {
	if n.cerrado == nil {
		contenido, abiertos := n.contenido, 0
		for _, o := range n.ops {
			switch {
			case o.op == "q":
				abiertos++
			case o.op == "Q" && abiertos > 0:
				abiertos--
			case o.op == "Q":
				contenido = slices.Concat(contenido[:o.fin-1], []byte(" "), contenido[o.fin:])
			}
		}
		_, ok := n.d.contenidoSeCierra(contenido)
		n.cerrado = &ok
	}
	return *n.cerrado
}

func (r *lecturaDeNivel) corte() corteDeNivel { return r.corteCon(true) }

// corteLibre es el mismo sin los recortes, para pintar fuera de ellos, y sin más marcas que
// las que encienden y apagan una capa.
func (r *lecturaDeNivel) corteLibre() *corteDeNivel {
	c := r.corteCon(false)
	c.marcas = slices.DeleteFunc(c.marcas, func(m int) bool { return r.n.ops[m].op != "BDC" || r.n.ops[m].nombre(0) != "OC" })
	return &c
}

func (r *lecturaDeNivel) corteCon(recortes bool) corteDeNivel {
	var b bytes.Buffer
	for i, s := range r.pila {
		if i > 0 {
			b.WriteString("q\n")
		}
		for _, t := range s.repetir {
			if t == (trozoRepetible{}) || t.recorta && !recortes {
				continue
			}
			b.WriteString(t.texto)
			b.Write(r.n.contenido[t.ini:t.fin])
			if t.recorta {
				b.WriteString(" n")
			}
			b.WriteByte('\n')
		}
	}
	return corteDeNivel{niveles: len(r.pila) - 1, estado: b.Bytes(), marcas: slices.Clone(r.marcas)}
}

// suelto es el dibujo con el estado y las marcas de su sitio, para ponerlo en cualquier otro.
func (n *nivelCambiado) suelto(c corteDeNivel, marcas []int, p dibujoNuevo) []byte {
	if p.estado != nil {
		c = *p.estado
	}
	var b bytes.Buffer
	n.abrirMarcas(&b, marcas)
	b.Write(c.estado)
	b.WriteString(p.dibujo + "\n" + strings.Repeat("Q\n", c.niveles) + strings.Repeat("EMC\n", len(marcas)))
	return b.Bytes()
}

// marcasPropias son las que se lleva lo que cambia de orden.
func (p dibujoNuevo) marcasPropias(c corteDeNivel) []int {
	if p.estado != nil {
		return p.estado.marcas
	}
	return c.marcas
}

func (n *nivelCambiado) abrirMarcas(b *bytes.Buffer, marcas []int) {
	for _, k := range marcas {
		if marca, cambia := n.marcas[k]; cambia {
			b.WriteString(marca)
		} else {
			b.Write(n.contenido[n.ops[k].ini:n.ops[k].fin])
		}
		b.WriteByte('\n')
	}
}

// marcasQueSalen son las que se lleva la imagen k: las que no marcan otra cosa, que se
// quitan de su sitio, y las que la encienden y la apagan con una capa.
func (n *nivelCambiado) marcasQueSalen(k int, abiertas []int) []int {
	var out []int
	for _, m := range abiertas {
		if fin, sola := n.soloMarca(m, k); sola {
			n.pag.quitados[m], n.pag.quitados[fin] = true, true
			out = append(out, m)
		} else if n.ops[m].op == "BDC" && n.ops[m].nombre(0) == "OC" {
			out = append(out, m)
		}
	}
	return out
}

// soloMarca dice si lo único que pinta la marca que abre m es el operador k, y dónde acaba.
func (n *nivelCambiado) soloMarca(m, k int) (int, bool) {
	dentro := 0
	for j := m + 1; j < len(n.ops); j++ {
		switch op := n.ops[j].op; {
		case op == "BMC" || op == "BDC":
			dentro++
		case op == "EMC" && dentro == 0:
			return j, true
		case op == "EMC":
			dentro--
		case pinta[op] && j != k:
			return 0, false
		}
	}
	return 0, false
}

// pinta son los operadores que dejan algo en la página.
var pinta = map[string]bool{
	"S": true, "s": true, "f": true, "F": true, "f*": true, "B": true, "B*": true, "b": true, "b*": true,
	"sh": true, "Do": true, "BI": true, "Tj": true, "TJ": true, "'": true, "\"": true,
}

// enUno es el contenido de la página, con las imágenes que salen de su sitio dibujadas entre
// lo de antes y lo de después.
func (n *nivelCambiado) enUno() []byte { return n.enUnoConRecorte("") }

// enUnoConRecorte es como enUno aplicando `prefijo` (recortes heredados o /BBox
// original de un formulario) a todo salvo a las piezas que se dibujan aparte.
func (n *nivelCambiado) enUnoConRecorte(prefijo string) []byte {
	var cuerpo, encima, debajo bytes.Buffer
	n.escribir(&cuerpo, func(k int, p dibujoNuevo) {
		c := n.cortes[k]
		movida := func(b *bytes.Buffer, marcas []int) {
			b.WriteString("q\n")
			if p.mover != identidad {
				b.WriteString(matrizCM(p.mover) + "\n")
			}
			b.Write(n.suelto(c, marcas, p))
			b.WriteString("Q\n")
		}
		switch p.orden {
		case ordenFrente:
			movida(&encima, p.marcasPropias(c))
		case ordenFondo:
			movida(&debajo, p.marcasPropias(c))
		default:
			cuerpo.WriteString(strings.Repeat("Q\n", c.niveles+1))
			movida(&cuerpo, nil)
			cuerpo.WriteString("q\n" + prefijo)
			cuerpo.Write(c.estado)
		}
	})
	if len(n.cortes) == 1 { // solo el del final
		return cuerpo.Bytes()
	}
	fin := n.cortes[len(n.ops)]
	return slices.Concat(debajo.Bytes(), []byte("q\n"+prefijo), cuerpo.Bytes(),
		[]byte("\n"+strings.Repeat("Q\n", fin.niveles+1)), encima.Bytes())
}

// enTrozos es el contenido de un formulario repartido entre los que hacen falta: sin
// imágenes que salgan de él, uno.
func (n *nivelCambiado) enTrozos() []trozoDeNivel {
	var out []trozoDeNivel
	var actual bytes.Buffer
	acabar := func() {
		if n.d.pintaAlgo(actual.Bytes()) {
			out = append(out, trozoDeNivel{contenido: bytes.Clone(actual.Bytes())})
		}
		actual.Reset()
	}
	n.escribir(&actual, func(k int, p dibujoNuevo) {
		c := n.cortes[k]
		if p.orden != "" {
			out = append(out, trozoDeNivel{contenido: n.suelto(c, p.marcasPropias(c), p), dibujoNuevo: p})
			return
		}
		actual.WriteString(strings.Repeat("Q\n", c.niveles) + strings.Repeat("EMC\n", len(c.marcas)))
		acabar()
		out = append(out, trozoDeNivel{contenido: n.suelto(c, c.marcas, p), dibujoNuevo: p})
		n.abrirMarcas(&actual, c.marcas)
		actual.Write(c.estado)
	})
	acabar()
	return out
}

// escribir copia el contenido con las piezas en lugar de sus operadores; las que van aparte
// las dibuja quien llama.
func (n *nivelCambiado) escribir(b *bytes.Buffer, aparte func(k int, p dibujoNuevo)) {
	desde := 0
	for k, o := range n.ops {
		ps, cambia := n.piezas[k]
		if !cambia && !n.pag.quitados[k] {
			continue
		}
		b.Write(n.contenido[desde:o.ini])
		if o.ini > desde && !esEspacioPDF(n.contenido[o.ini-1]) { // en «0 Tc(a)Tj», lo de delante es un operador
			b.WriteByte('\n')
		}
		desde = o.fin
		for _, p := range ps {
			if p.aparte {
				b.WriteByte('\n')
				aparte(k, p)
			} else {
				b.WriteString(p.dibujo + "\n")
			}
		}
		b.WriteByte('\n')
	}
	b.Write(n.contenido[desde:])
}

func (d *PDFDoc) pintaAlgo(contenido []byte) bool {
	return slices.ContainsFunc(d.opsDeContenido(contenido), func(o opDeContenido) bool { return pinta[o.op] })
}

// copia escribe el formulario del nivel con otro contenido, y con otra caja si lo que pinta
// se sale de la suya.
func (ed *editorDeContenido) copia(n *nivelCambiado, contenido []byte, libre *[4]float64) int {
	huella := sha256.New()
	fmt.Fprintf(huella, "%p %d", n.st, len(contenido))
	if libre != nil {
		fmt.Fprint(huella, *libre)
	}
	huella.Write(contenido)
	for _, nuevos := range []pdfDict{n.nuevos, n.motivos, n.estados} {
		for _, k := range clavesOrdenadas(nuevos) {
			fmt.Fprintf(huella, " %s %v", k, nuevos[k])
		}
	}
	clave := string(huella.Sum(nil))
	if num, hay := ed.copias[clave]; hay {
		return num
	}
	dict := pdfDict{}
	for _, k := range clavesOrdenadas(n.st.Dict) {
		switch {
		case k == "Length", k == "Filter", k == "DecodeParms", k == "DL", k == "Resources", claveQueNoViaja(k):
		default:
			dict[k] = ed.e.copiarValor(ed.doc, n.st.Dict[k])
		}
	}
	ed.e.copiarMarcaDeCapa(ed.doc, n.st.Dict, dict)
	if aqui, ok := n.base.inversa(); ok && libre != nil {
		dict["BBox"] = rectPDF(cajaDeLoGirado(aqui, *libre))
	}
	dict["Resources"] = ed.recursos(n, contenido)
	dict["Filter"] = pdfName("FlateDecode")
	num := ed.e.reservar()
	ed.e.cuerpos[num-1] = objetoSalida{valor: dict, flujo: comprimirFlate(contenido), esFlujo: true}
	ed.copias[clave] = num
	return num
}

// recursos son los del nivel con los XObjects nuevos y sin los que ya no se dibujan: una
// imagen quitada no se queda dentro del fichero.
func (ed *editorDeContenido) recursos(n *nivelCambiado, contenido []byte) pdfDict {
	usados := map[pdfName]bool{}
	ed.doc.apuntarDibujados(contenido, n.recursos, usados)
	out := pdfDict{}
	for _, k := range clavesOrdenadas(n.recursos) {
		if k != "XObject" {
			out[k] = ed.e.copiarValor(ed.doc, n.recursos[k])
		}
	}
	quitados := map[pdfName]bool{}
	for k := range n.piezas {
		if o := n.ops[k]; o.op == "Do" {
			nombre := o.nombre(len(o.operandos) - 1)
			quitados[nombre] = !usados[nombre]
		}
	}
	cat := ed.e.copiarSinNombres(ed.doc, n.recursos["XObject"], quitados)
	for nombre, ref := range n.nuevos {
		if usados[nombre] {
			cat[nombre] = ref
		}
	}
	if len(cat) > 0 {
		out["XObject"] = cat
	}
	if len(n.motivos) > 0 {
		out["Pattern"] = ed.e.catalogoCon(ed.doc, n.recursos["Pattern"], n.motivos)
	}
	if len(n.estados) > 0 {
		out["ExtGState"] = ed.e.catalogoCon(ed.doc, n.recursos["ExtGState"], n.estados)
	}
	if len(n.sinFuentes) > 0 {
		fs := ed.e.copiarSinNombres(ed.doc, n.recursos["Font"], n.sinFuentes)
		out["Font"] = fs
		if len(fs) == 0 {
			delete(out, "Font")
		}
	}
	if len(n.fuentes) > 0 {
		refs := ed.letras.referencias(n.fuentes, ed.nums)
		for nombre, dest := range n.fuentes {
			if dest.origen != nil {
				refs[nombre] = ed.e.copiarValor(ed.doc, dest.origen)
			}
		}
		out["Font"] = ed.e.catalogoCon(ed.doc, n.recursos["Font"], refs)
	}
	return out
}

// apuntarDibujados apunta los XObjects de esos recursos que dibuja un contenido, y los que
// dibujan los formularios suyos que no traen los propios.
func (d *PDFDoc) apuntarDibujados(contenido []byte, recursos pdfDict, usados map[pdfName]bool) {
	cat, _ := d.resolver(recursos["XObject"]).(pdfDict)
	for _, o := range d.opsDeContenido(contenido) {
		if o.op != "Do" {
			continue
		}
		nombre := o.nombre(len(o.operandos) - 1)
		if usados[nombre] {
			continue
		}
		usados[nombre] = true
		st, ok := d.resolver(cat[nombre]).(*pdfStream)
		if !ok {
			continue
		}
		propios, _ := d.resolver(st.Dict["Resources"]).(pdfDict)
		if sub, _ := d.resolver(st.Dict["Subtype"]).(pdfName); sub != "Form" || propios["XObject"] != nil {
			continue
		}
		if datos, err := d.datosParaPintar(st); err == nil {
			d.apuntarDibujados(datos, recursos, usados)
		}
	}
}
