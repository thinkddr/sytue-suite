// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Pasar un PDF a escala de grises.
//
// Se cambian los COLORES, no se dibuja la página: el texto sigue siendo texto y lo que ya
// estaba en gris se queda byte a byte como estaba. Cada color pasa a /DeviceGray con la
// luminosidad con la que se ve (0,3 R + 0,59 G + 0,11 B, §10.4.2), salvo el negro de
// imprenta: el 100 % de tinta negra se ve en pantalla un poco gris, y pasado tal cual saldría
// tramado de la impresora. Ahí el negro del espacio va al negro y lo demás se estira en
// proporción, como hace un perfil de color.
package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"maps"
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// PasarAGrisesPDF devuelve una copia en escala de grises y las páginas, desde 0, donde queda
// algo que no se ha sabido convertir y sigue como estaba.
func PasarAGrisesPDF(doc *PDFDoc) (datos []byte, quedan []int, err error) {
	if doc.conservaFirmas() {
		return nil, nil, fmt.Errorf("%w: converting to grayscale rewrites the document", ErrInvalidaFirmas)
	}
	a := &aGrises{
		l:      &lienzo{d: doc, fuentes: map[string]*fuentePDF{}},
		flujos: map[int]flujoConColor{}, mates: map[int]*espacioColor{}, quedan: map[int]bool{},
	}
	for i, p := range doc.paginas {
		a.pagina = i
		a.anotarPagina(p)
	}
	e := NuevoEnsambladorPDF()
	e.grises = a
	for i, p := range doc.paginas {
		a.pagina = i
		var o opcionesPagina
		contenido, err := doc.contenidoDePagina(p)
		if err != nil {
			a.quedan[a.pagina] = true
		} else if nuevo, cambia := a.contenido(contenido, a.dict(p.dict["Resources"])); cambia {
			o.contenido = comprimirFlateAlMaximo(nuevo)
		}
		if err := e.anadirPagina(doc, i, 0, o); err != nil {
			return nil, nil, err
		}
		if ref, _ := e.ultimaPendiente().dict["Contents"].(pdfRef); o.contenido != nil {
			e.cuerpos[ref.Num-1].valor = pdfDict{"Filter": pdfName("FlateDecode")}
		}
	}
	if doc.FormularioXFA() == XFADinamico {
		for i := range doc.paginas {
			a.quedan[i] = true // las páginas de verdad salen de su plantilla
		}
		e.ConservarFormulario(doc)
	} else {
		// La plantilla XFA repite los colores de los campos, y hay lectores que dibujan esa.
		e.conservarFormulario(doc, "XFA")
	}
	datos, err = e.Bytes()
	return datos, slices.Sorted(maps.Keys(a.quedan)), err
}

// aGrises viaja con el ensamblador y convierte cada objeto al copiarlo.
type aGrises struct {
	l *lienzo
	// flujos son los que otro dibuja, con los recursos con los que se leen.
	flujos map[int]flujoConColor
	// mates es el espacio de la imagen de cada máscara, que es en el que va su /Matte.
	mates  map[int]*espacioColor
	pagina int
	quedan map[int]bool
}

type flujoConColor struct {
	recursos  pdfDict
	contenido bool // de operadores, no de muestras
	pagina    int
}

func (a *aGrises) dict(o pdfObj) pdfDict {
	switch v := a.l.d.resolver(o).(type) {
	case pdfDict:
		return v
	case *pdfStream:
		return v.Dict
	}
	return nil
}

func (a *aGrises) nombre(o pdfObj) pdfName {
	n, _ := a.l.d.resolver(o).(pdfName)
	return n
}

// --- Qué flujos hay y con qué recursos -----------------------------------------

func (a *aGrises) anotarPagina(p PDFPagina) {
	recursos := a.dict(p.dict["Resources"])
	a.anotarRecursos(recursos)
	anots, _ := a.l.d.resolver(p.dict["Annots"]).(pdfArray)
	for _, x := range anots {
		anot := a.dict(x)
		for _, modo := range a.dict(anot["AP"]) {
			if a.anotar(modo, recursos, true) {
				continue
			}
			for _, estado := range a.dict(modo) {
				a.anotar(estado, recursos, true)
			}
		}
	}
}

func (a *aGrises) anotarRecursos(recursos pdfDict) {
	for _, x := range a.dict(recursos["XObject"]) {
		a.anotar(x, recursos, a.nombre(a.dict(x)["Subtype"]) == "Form")
	}
	for _, x := range a.dict(recursos["Pattern"]) {
		a.anotar(x, recursos, true)
	}
	for _, x := range a.dict(recursos["ExtGState"]) {
		a.anotar(a.dict(a.dict(x)["SMask"])["G"], recursos, true)
	}
	for _, x := range a.dict(recursos["Font"]) {
		fuente := a.dict(x)
		suyos := a.dict(fuente["Resources"])
		if suyos == nil {
			suyos = recursos
		}
		nuevo := false
		for _, glifo := range a.dict(fuente["CharProcs"]) {
			nuevo = a.anotarUno(glifo, suyos, true) || nuevo
		}
		if nuevo {
			a.anotarRecursos(suyos)
		}
	}
}

// anotar apunta un flujo y lo que dibuja. false si no es un flujo.
func (a *aGrises) anotar(o pdfObj, recursos pdfDict, contenido bool) bool {
	st, ok := a.l.d.resolver(o).(*pdfStream)
	if !ok {
		return false
	}
	if suyos := a.dict(st.Dict["Resources"]); suyos != nil {
		recursos = suyos
	}
	if a.anotarUno(o, recursos, contenido) && contenido {
		a.anotarRecursos(recursos)
	}
	return true
}

func (a *aGrises) anotarUno(o pdfObj, recursos pdfDict, contenido bool) bool {
	st, ok := a.l.d.resolver(o).(*pdfStream)
	if !ok {
		return false
	}
	if _, ya := a.flujos[st.Num]; ya {
		return false
	}
	a.flujos[st.Num] = flujoConColor{recursos, contenido, a.pagina}
	if mascara, ok := a.l.d.resolver(st.Dict["SMask"]).(*pdfStream); ok && !contenido {
		a.mates[mascara.Num] = a.l.espacioDeImagen(st.Dict, recursos)
	}
	return true
}

// --- Colores ---------------------------------------------------------------------

func (ec *espacioColor) esGris() bool {
	if ec == nil {
		return true
	}
	switch ec.clase {
	case "Gray":
		return true
	case "Cal":
		return ec.cal.gris
	case "ICC":
		return ec.n == 1
	case "Indexed":
		return ec.base != nil && ec.base.esGris()
	case "Pattern":
		return ec.base.esGris()
	}
	return false
}

// negro es la luminosidad con que se ve la tinta negra del espacio, o 0 si no la tiene.
func (ec *espacioColor) negro() float64 {
	switch {
	case ec == nil:
		return 0
	case ec.clase == "CMYK", ec.clase == "ICC" && ec.n == 4:
		return ec.luz([]float64{0, 0, 0, 1})
	case ec.clase == "Indexed", ec.clase == "Sep" && ec.fn != nil:
		return ec.base.negro()
	}
	return 0
}

func (ec *espacioColor) luz(c []float64) float64 {
	if ec != nil && ec.clase == "RGB" { // sin pasar por los bytes
		return luminosidad([3]float64{acotar01(valorEn(c, 0)), acotar01(valorEn(c, 1)), acotar01(valorEn(c, 2))})
	}
	r, g, b := desdeCSS(ec.css(c))
	return luminosidad([3]float64{float64(r), float64(g), float64(b)}) / 255
}

// gris es el color de los componentes en /DeviceGray.
func (ec *espacioColor) gris(c []float64) float64 {
	negro := ec.negro()
	v := acotar01((ec.luz(c) - negro) / (1 - negro))
	return math.Round(v*1e4) / 1e4
}

func byteGris(v float64) byte { return byte(math.Round(255 * acotar01(v))) }

// espacioPorComponentes es el de un color del que solo se sabe cuántos números lleva: los de
// una anotación (§12.5.2), el fondo de una máscara o un `sc` sin su `cs`.
func espacioPorComponentes(n int) *espacioColor {
	switch n {
	case 3:
		return espacioRGB
	case 4:
		return espacioCMYK
	}
	return nil
}

// arrayGris pasa a gris un array de números, en su espacio o en el que digan ellos.
func (a *aGrises) arrayGris(o pdfObj, ec *espacioColor) (pdfObj, bool) {
	c := a.l.reales(o)
	if ec == nil {
		ec = espacioPorComponentes(len(c))
	}
	if ec.esGris() || len(c) < ec.componentes() {
		return nil, false
	}
	return pdfArray{ec.gris(c)}, true
}

// --- Diccionarios ------------------------------------------------------------------

// colorDeCSS es un color dentro del texto con formato de un comentario o de un campo.
var colorDeCSS = expresion.Perezosa(`(?i)(color\s*[:=]\s*["']?)#([0-9a-f]{6})`)

// ajustar cambia los colores que un diccionario lleva puestos.
func (a *aGrises) ajustar(e *PDFEnsamblador, origen, copia pdfDict) {
	d := a.l.d
	if espacios := a.dict(origen["ColorSpace"]); espacios != nil {
		copia["ColorSpace"] = a.espaciosDeRecursos(e, espacios)
	}
	if tipo, ok := comoInt(d.resolver(origen["ShadingType"])); ok && (tipo < 4 || origen["Function"] != nil) {
		a.sombreado(e, origen, copia, tipo)
	}
	switch a.nombre(origen["S"]) {
	case "Transparency":
		if cs := origen["CS"]; cs != nil && !a.l.espacio(cs, 0).esGris() {
			copia["CS"] = pdfName("DeviceGray")
		}
	case "Luminosity":
		if v, ok := a.arrayGris(origen["BC"], nil); ok {
			copia["BC"] = v
		}
	}
	a.curvasPorTinta(e, origen, copia)
	a.textos(origen, copia)
	if origen["Rect"] != nil && origen["Subtype"] != nil {
		a.anotacion(e, origen, copia)
	}
}

// curvasPorTinta deja en una las curvas de transferencia que van por tintas, que teñirían el
// gris.
func (a *aGrises) curvasPorTinta(e *PDFEnsamblador, origen, copia pdfDict) {
	for _, k := range []pdfName{"TR", "TR2"} {
		if curvas, ok := a.l.d.resolver(origen[k]).(pdfArray); ok {
			f := a.l.funcion(curvas, 0)
			switch {
			case len(f.trozos) == len(curvas) && len(curvas) >= 3:
				copia[k] = a.muestreada(e, []float64{0, 1}, []int{256}, func(x []float64) float64 {
					return espacioRGB.gris(f.evaluar(x[0]))
				})
			case len(f.trozos) > 0:
				a.quedan[a.pagina] = true
			}
		}
	}
}

// textos cambia los colores que van escritos dentro de un texto: la letra de un campo o de un
// comentario y su formato.
func (a *aGrises) textos(origen, copia pdfDict) {
	if da, ok := a.l.d.resolver(origen["DA"]).(pdfString); ok {
		if nuevo, cambia := a.contenido([]byte(da), nil); cambia {
			copia["DA"] = pdfString(nuevo)
		}
	}
	for _, k := range []pdfName{"DS", "RC", "RV"} {
		s, ok := a.l.d.resolver(origen[k]).(pdfString)
		if !ok {
			continue
		}
		texto := decodificarTextoPDF(s)
		if nuevo := colorDeCSS.ReplaceAllStringFunc(texto, func(x string) string {
			i := strings.IndexByte(x, '#')
			r, g, b := desdeCSS(strings.ToLower(x[i:]))
			return x[:i] + cssGris(luminosidad([3]float64{float64(r), float64(g), float64(b)})/255)
		}); nuevo != texto {
			copia[k] = cadenaDeTexto(nuevo)
		}
	}
}

func (a *aGrises) anotacion(e *PDFEnsamblador, origen, copia pdfDict) {
	for _, k := range []pdfName{"C", "IC"} {
		if v, ok := a.arrayGris(origen[k], nil); ok {
			copia[k] = v
		}
	}
	if mk := a.dict(origen["MK"]); mk != nil {
		puesto, _ := e.deSalida(copia["MK"]).(pdfDict)
		for _, k := range []pdfName{"BC", "BG"} {
			if v, ok := a.arrayGris(mk[k], nil); ok && puesto != nil {
				puesto[k] = v
			}
		}
	}
	switch a.nombre(origen["Subtype"]) {
	case "Highlight":
		if origen["C"] == nil { // hay lectores que lo ponen amarillo
			copia["C"] = pdfArray{espacioRGB.gris([]float64{1, 1, 0})}
		}
	case "3D", "RichMedia", "Movie", "Screen":
		a.quedan[a.pagina] = true
	}
}

// espaciosDeRecursos deja los que usan los operadores que se quedan: un motivo sin color
// propio toma el suyo en el espacio de debajo de /Pattern. Un /DefaultGray de color teñiría.
func (a *aGrises) espaciosDeRecursos(e *PDFEnsamblador, espacios pdfDict) pdfDict {
	out := pdfDict{}
	for _, k := range clavesOrdenadas(espacios) {
		switch ec := a.l.espacio(espacios[k], 0); {
		case k == "DefaultGray" && !ec.esGris():
		case ec.clase == "Pattern" && !ec.esGris():
			out[k] = pdfArray{pdfName("Pattern"), pdfName("DeviceGray")}
		default:
			out[k] = e.copiarValor(a.l.d, espacios[k])
		}
	}
	return out
}

// --- Degradados --------------------------------------------------------------------

// sombreado pasa a gris el espacio, el fondo y la función de un degradado.
func (a *aGrises) sombreado(e *PDFEnsamblador, origen, copia pdfDict, tipo int) {
	ec := a.l.espacio(origen["ColorSpace"], 0)
	if ec.esGris() {
		return
	}
	f := a.l.funcion(origen["Function"], 0)
	if !f.entera() || f.nSalida < ec.componentes() || tipo == 1 && len(f.dominio) < 4 {
		a.quedan[a.pagina] = true
		return
	}
	if tipo == 1 {
		copia["Function"] = a.muestreada(e, f.dominio[:4], []int{128, 128}, func(x []float64) float64 { return ec.gris(f.evaluarVarias(x)) })
	} else {
		copia["Function"] = a.funcionGris(e, origen["Function"], f, ec)
	}
	if v, ok := a.arrayGris(origen["Background"], ec); ok {
		copia["Background"] = v
	}
	copia["ColorSpace"] = pdfName("DeviceGray")
}

// entera dice si se han sabido leer la función y las que lleva dentro.
func (f *funcionPDF) entera() bool {
	return f != nil && !slices.ContainsFunc(f.trozos, func(t *funcionPDF) bool { return !t.entera() })
}

// funcionGris es la función de un degradado con la salida en gris. La cosida se cose igual,
// que es lo que deja en su sitio los cambios bruscos de color.
func (a *aGrises) funcionGris(e *PDFEnsamblador, o pdfObj, f *funcionPDF, ec *espacioColor) pdfObj {
	dict := a.dict(o)
	if trozos, _ := a.l.d.resolver(dict["Functions"]).(pdfArray); f.tipo == 3 && len(trozos) == len(f.trozos) && len(f.rango) == 0 {
		cosida := pdfDict{"FunctionType": int64(3)}
		for _, k := range []pdfName{"Domain", "Bounds", "Encode"} {
			cosida[k] = e.copiarValor(a.l.d, dict[k])
		}
		nuevos := make(pdfArray, len(trozos))
		for i, t := range trozos {
			nuevos[i] = a.funcionGris(e, t, f.trozos[i], ec)
		}
		cosida["Functions"] = nuevos
		return cosida
	}
	n := 256
	switch {
	case f.tipo == 0 && len(f.tamano) == 1:
		n = min(max(n, f.tamano[0]), 4096)
	case f.tipo != 2:
		n = 1024
	}
	return a.muestreada(e, f.dominio[:2], []int{n}, func(x []float64) float64 { return ec.gris(f.evaluar(x[0])) })
}

// muestreada escribe una función de tipo 0 de una salida con los valores de f.
func (a *aGrises) muestreada(e *PDFEnsamblador, dominio []float64, tamano []int, f func([]float64) float64) pdfRef {
	total := 1
	dict := pdfDict{
		"FunctionType": int64(0), "BitsPerSample": int64(8), "Range": pdfArray{0.0, 1.0},
		"Filter": pdfName("FlateDecode"),
	}
	size, dom := make(pdfArray, 0, len(tamano)), make(pdfArray, 0, len(dominio))
	for _, n := range tamano {
		total *= n
		size = append(size, int64(n))
	}
	for _, v := range dominio {
		dom = append(dom, v)
	}
	dict["Size"], dict["Domain"] = size, dom
	muestras := make([]byte, total)
	x := make([]float64, len(tamano))
	for i := range muestras {
		resto := i
		for k, n := range tamano { // la primera entrada es la que más corre (§7.10.2)
			x[k] = dominio[2*k] + float64(resto%n)/float64(n-1)*(dominio[2*k+1]-dominio[2*k])
			resto /= n
		}
		muestras[i] = byteGris(f(x))
	}
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: dict, flujo: comprimirFlateAlMaximo(muestras), esFlujo: true}
	return pdfRef{Num: num}
}

// malla reescribe los colores de los vértices de un degradado de malla (tipos 4 a 7).
func (a *aGrises) malla(st *pdfStream, copia pdfDict, tipo int) ([]byte, bool) {
	datos, err := a.l.d.datosDeFlujo(st)
	p, ok := a.l.parametrosDeMalla(st.Dict)
	if err != nil || !ok || tipo > 7 {
		return nil, false
	}
	r := &lectorDeBits{datos: datos}
	w := &escritorDeBits{}
	copiar := func(n int) (uint64, bool) {
		v, ok := r.leer(n)
		w.poner(v, n)
		return v, ok
	}
	for !r.agotado() {
		puntos, colores, ok := 1, 1, true
		if tipo != 5 {
			var bandera uint64
			bandera, ok = copiar(p.bitsBandera)
			if tipo > 5 {
				puntos, colores = 12+4*(tipo-6), 4
				if bandera&3 != 0 {
					puntos, colores = puntos-4, 2
				}
			}
		}
		for i := 0; ok && i < 2*puntos; i++ {
			_, ok = copiar(p.bitsCoord)
		}
		for i := 0; ok && i < colores; i++ {
			var c []float64
			if c, ok = p.leerComponentes(r); ok {
				w.poner(uint64(byteGris(p.ec.gris(c))), 8)
			}
		}
		if !ok {
			break
		}
		if tipo != 5 {
			r.alinearAByte()
		}
		w.alinear()
	}
	decode := pdfArray{p.decode[0], p.decode[1], p.decode[2], p.decode[3], 0.0, 1.0}
	copia["Decode"], copia["BitsPerComponent"], copia["ColorSpace"] = decode, int64(8), pdfName("DeviceGray")
	if v, ok := a.arrayGris(st.Dict["Background"], p.ec); ok {
		copia["Background"] = v
	}
	return a.enFlate(copia, w.bytes), true
}

// --- Flujos ------------------------------------------------------------------------

// flujo pasa a gris el cuerpo de un flujo al copiarlo; copia es su diccionario nuevo.
func (a *aGrises) flujo(e *PDFEnsamblador, st *pdfStream, copia pdfDict, datos []byte) []byte {
	f, visto := a.flujos[st.Num]
	if !visto {
		f = flujoConColor{recursos: a.dict(st.Dict["Resources"]), pagina: a.pagina, contenido: a.nombre(st.Dict["Subtype"]) == "Form"}
	}
	hecho := true
	tipo, esMalla := comoInt(a.l.d.resolver(st.Dict["ShadingType"]))
	switch {
	case esMalla:
		if st.Dict["Function"] == nil && !a.l.espacio(st.Dict["ColorSpace"], 0).esGris() {
			var nuevos []byte
			if nuevos, hecho = a.malla(st, copia, tipo); hecho {
				return nuevos
			}
		}
	case f.contenido:
		claro, err := a.l.d.datosDeFlujo(st)
		if hecho = err == nil; !hecho {
			break
		}
		pagina := a.pagina
		a.pagina = f.pagina
		nuevo, cambia := a.contenido(claro, f.recursos)
		a.pagina = pagina
		if cambia {
			return a.enFlate(copia, nuevo)
		}
	case a.nombre(st.Dict["Subtype"]) == "Image" || st.Dict["Width"] != nil && st.Dict["ColorSpace"] != nil:
		if ec := a.mates[st.Num]; ec != nil {
			if v, ok := a.arrayGris(st.Dict["Matte"], ec); ok {
				copia["Matte"] = v
			}
		}
		var nueva *imagenGris
		if nueva, hecho = a.imagen(st, f.recursos); nueva != nil {
			return nueva.poner(e, copia, datos)
		}
	}
	if !hecho {
		a.quedan[f.pagina] = true
	}
	return datos
}

// enFlate comprime los datos nuevos de un flujo y lo dice en su diccionario.
func (a *aGrises) enFlate(copia pdfDict, datos []byte) []byte {
	for _, k := range []pdfName{"DecodeParms", "DP", "F"} {
		delete(copia, k)
	}
	copia["Filter"] = pdfName("FlateDecode")
	return comprimirFlateA(datos, zlib.DefaultCompression)
}

// --- Contenido ---------------------------------------------------------------------

type espaciosVigentes struct{ relleno, trazo *espacioColor }

// contenido cambia los operadores de color de un flujo y deja lo demás como está.
func (a *aGrises) contenido(datos []byte, recursos pdfDict) ([]byte, bool) {
	var out bytes.Buffer
	var pila []pdfObj
	var guardados []espaciosVigentes
	var vigentes espaciosVigentes // nil: el que traiga quien lo dibuja
	x := &ejecucion{l: a.l, recursos: recursos}
	lx := &pdfLexer{buf: datos}
	corte, inicio := 0, -1
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			break
		}
		antes := lx.pos
		if inicio < 0 {
			inicio = antes
		}
		if empiezaObjeto(lx.buf[lx.pos]) {
			if o, err := a.l.d.parsearObjeto(lx); err == nil && lx.pos > antes {
				pila = append(pila, o)
			} else {
				lx.pos = antes + 1
			}
			continue
		}
		op := lx.operador()
		if op == "" {
			lx.pos++
			continue
		}
		var nuevo string
		cambia := false
		switch op {
		case "q":
			guardados = append(guardados, vigentes)
		case "Q":
			if n := len(guardados); n > 0 {
				vigentes, guardados = guardados[n-1], guardados[:n-1]
			}
		case "BI":
			nuevo, cambia = a.imagenEnLinea(x, lx)
		case "cs", "rg", "k", "g", "sc", "scn":
			nuevo, cambia = a.operador(op, pila, &vigentes.relleno, recursos)
		case "CS", "RG", "K", "G", "SC", "SCN":
			nuevo, cambia = a.operador(op, pila, &vigentes.trazo, recursos)
		}
		if cambia {
			out.Write(datos[corte:inicio])
			out.WriteString(nuevo)
			corte = lx.pos
		}
		pila, inicio = pila[:0], -1
	}
	out.Write(datos[corte:])
	return out.Bytes(), corte > 0
}

var espaciosDeOperador = map[string]*espacioColor{"rg": espacioRGB, "k": espacioCMYK, "g": espacioGris}

// operador traduce uno de color. false si se queda como está.
func (a *aGrises) operador(op string, pila []pdfObj, vigente **espacioColor, recursos pdfDict) (string, bool) {
	enGris, minuscula := "g", strings.ToLower(op)
	if op != minuscula {
		enGris = "G"
	}
	if minuscula == "cs" {
		if len(pila) == 0 {
			return "", false
		}
		n := a.nombre(pila[len(pila)-1])
		ec, ok := a.l.espacioDeCS(n, recursos)
		if !ok {
			return "", false // no cambia de espacio (espacioDeCS)
		}
		*vigente = ec
		if tinta, _ := a.l.d.resolver(a.dict(recursos["ColorSpace"])[n]).(pdfArray); len(tinta) > 1 && a.nombre(tinta[1]) == "None" {
			*vigente = nil // no pinta (§8.6.6.4), y en gris pintaría
			return "", false
		}
		if ec.clase == "Pattern" || ec.esGris() {
			return "", false
		}
		return "/DeviceGray " + op, true
	}
	ec := *vigente
	if disp := espaciosDeOperador[minuscula]; disp != nil {
		ec, *vigente = disp, disp
	}
	c := make([]float64, 0, len(pila))
	for _, o := range pila {
		c = append(c, comoReal(a.l.d.resolver(o)))
	}
	if ec != nil && ec.clase == "Pattern" {
		if n := ec.base.componentes(); !ec.esGris() && len(pila) == n+1 {
			return numPDFDecimales(ec.base.gris(c[:n]), 4) + " " + string(serializarObjetoPDF(pila[n])) + " " + op, true
		}
		return "", false
	}
	if ec == nil {
		ec = espacioPorComponentes(len(c))
	}
	if ec.esGris() {
		return "", false
	}
	if len(c) < ec.componentes() {
		return "", true // no cambia el color (ejecucion.color), y con un solo número ahora sí
	}
	return numPDFDecimales(ec.gris(c), 4) + " " + enGris, true
}

// --- Imágenes ----------------------------------------------------------------------

// imagenGris es lo que cambia de una imagen: claves nuevas de su diccionario (nil, las que se
// quitan), las muestras si se rehacen, y su transparencia si iba en los colores.
type imagenGris struct {
	dict        pdfDict
	datos, alfa []byte
}

// poner escribe los cambios en el diccionario copiado y devuelve el cuerpo.
func (g *imagenGris) poner(e *PDFEnsamblador, copia pdfDict, datos []byte) []byte {
	for k, v := range g.dict {
		if v == nil {
			delete(copia, k)
		} else {
			copia[k] = v
		}
	}
	if g.alfa != nil {
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Image"), "ColorSpace": pdfName("DeviceGray"),
			"Width": g.dict["Width"], "Height": g.dict["Height"], "BitsPerComponent": int64(8), "Filter": pdfName("FlateDecode"),
		}, flujo: comprimirFlate(g.alfa), esFlujo: true}
		copia["SMask"] = pdfRef{Num: num}
	}
	if g.datos != nil {
		return g.datos
	}
	return datos
}

// imagen pasa a gris una imagen. nil si ya lo estaba; false si no se sabe leer.
func (a *aGrises) imagen(st *pdfStream, recursos pdfDict) (*imagenGris, bool) {
	l := a.l
	if esMascara(l, st.Dict) {
		return nil, true
	}
	datos, filtro, err := l.d.datosDeFlujoHasta(st)
	if err != nil || l.espacioDeImagenDesconocido(st.Dict, recursos) && (filtro != "JPXDecode" || st.Dict["ColorSpace"] != nil) {
		return nil, false
	}
	ec := l.espacioDeImagen(st.Dict, recursos)
	esJPEG := filtro == "DCTDecode" || filtro == "DCT"
	nc := 1 // de las muestras guardadas
	switch {
	case esJPEG:
		if cfg, err := configJPEG(sinEspaciosAntesDelSOI(datos)); err != nil {
			return nil, false
		} else if cfg.ColorModel != color.GrayModel {
			nc = 3
		}
	case filtro == "JPXDecode" && st.Dict["ColorSpace"] == nil: // lo dice el fichero
		crudo, _, ok := l.jpxComoCrudo(st, datos, recursos)
		if !ok {
			return nil, false
		}
		ec = l.espacioDeImagen(crudo.Dict, nil)
		nc = ec.componentes()
	case filtro == "" || filtro == "JPXDecode":
		nc = ec.componentes()
	}
	if nc == 1 && ec.esGris() {
		return nil, true
	}
	if nc == 1 {
		if paleta := a.enPaleta(st, ec, filtro, esJPEG); paleta != nil {
			return &imagenGris{dict: paleta}, true
		}
	}
	return a.imagenRehecha(st, recursos, ec, datos, esJPEG)
}

// enPaleta es el espacio que dice en qué gris sale cada muestra de una imagen de una
// componente, y así las muestras se quedan como están. nil si no cabe en una paleta.
func (a *aGrises) enPaleta(st *pdfStream, ec *espacioColor, filtro pdfName, esJPEG bool) pdfDict {
	bits, _ := comoInt(a.l.d.resolver(primeroDe(st.Dict, "BitsPerComponent", "BPC")))
	switch {
	case esJPEG:
		bits = 8
	case filtro == "JPXDecode":
		return nil
	case filtro != "":
		bits = 1
	}
	if bits < 1 || bits > 8 {
		return nil
	}
	decode := a.l.reales(primeroDe(st.Dict, "Decode", "D"))
	paleta := make([]byte, 1<<bits)
	tope := len(paleta) - 1
	for i := range paleta {
		paleta[i] = byteGris(ec.gris([]float64{componenteDeMuestra(ec, decode, 0, float64(i), float64(tope))}))
	}
	return pdfDict{
		"ColorSpace": pdfArray{pdfName("Indexed"), pdfName("DeviceGray"), int64(tope), pdfString(paleta)},
		"Decode":     nil, "D": nil, // ya está en la paleta
	}
}

// imagenSinMascaras son los colores con los que se ve; las máscaras en otro flujo siguen en el
// suyo. nil si no se sabe leer.
func (l *lienzo) imagenSinMascaras(st *pdfStream, recursos pdfDict) image.Image {
	suelta := pdfDict{}
	for k, v := range st.Dict {
		if _, esFlujo := l.d.resolver(v).(*pdfStream); !esFlujo {
			suelta[k] = v
		}
	}
	l.ultimaImagen = nil
	href, ok := l.datosImagen(&pdfStream{Dict: suelta, Raw: st.Raw, Num: st.Num, Gen: st.Gen, sinCifrar: st.sinCifrar}, recursos)
	if !ok {
		return nil
	}
	return l.imagenParaRaster(href)
}

// imagenRehecha decodifica la imagen con sus colores y la vuelve a escribir en gris: en JPEG
// si lo era, y si no, sin pérdida.
func (a *aGrises) imagenRehecha(st *pdfStream, recursos pdfDict, ec *espacioColor, datos []byte, esJPEG bool) (*imagenGris, bool) {
	img := a.l.imagenSinMascaras(st, recursos)
	if img == nil {
		return nil, false
	}
	b := img.Bounds()
	ancho, alto := a.l.tamanoImagen(st.Dict)
	if !esJPEG && (b.Dx() != ancho || b.Dy() != alto) {
		return nil, false // una enorme, leída a menos resolución
	}
	gris, alfa := grisesDe(img, ec.negro())
	out := &imagenGris{alfa: alfa, dict: pdfDict{
		"Width": int64(b.Dx()), "Height": int64(b.Dy()), "BitsPerComponent": int64(8), "ColorSpace": pdfName("DeviceGray"),
		"Filter": pdfName("FlateDecode"), "DecodeParms": nil, "Decode": nil, "SMaskInData": nil,
		"W": nil, "H": nil, "BPC": nil, "CS": nil, "F": nil, "DP": nil, "D": nil,
	}}
	if _, clave := a.l.d.resolver(st.Dict["Mask"]).(pdfArray); clave {
		out.dict["Mask"] = nil // compara los colores de antes: ya está en alfa
	}
	if esJPEG {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, gris, &jpeg.Options{Quality: calidadDeJPEG(datos)}); err != nil {
			return nil, false
		}
		out.dict["Filter"], out.datos = pdfName("DCTDecode"), buf.Bytes()
	} else {
		out.datos = comprimirFlateA(gris.Pix, zlib.DefaultCompression)
	}
	return out, true
}

// grisesDe es la luminosidad de cada píxel, con el negro de su espacio en el negro, y su
// opacidad si no es opaca del todo.
func grisesDe(img image.Image, negro float64) (gris *image.Gray, alfa []byte) {
	b := img.Bounds()
	gris = image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	if u, ok := img.(*imagenDeUnBit); ok {
		img = u.expandida()
	}
	switch m := img.(type) {
	case *image.YCbCr: // la luminosidad es justo su primer plano
		for y := range b.Dy() {
			copy(gris.Pix[y*gris.Stride:][:b.Dx()], m.Y[m.YOffset(b.Min.X, b.Min.Y+y):])
		}
	case *image.Gray:
		draw.Draw(gris, gris.Rect, m, b.Min, draw.Src)
	default:
		n, ok := img.(*image.NRGBA)
		if !ok {
			n = image.NewNRGBA(b)
			draw.Draw(n, b, img, b.Min, draw.Src)
		}
		alfa = make([]byte, len(gris.Pix))
		opaca := true
		for y := range b.Dy() {
			fila := n.Pix[n.PixOffset(b.Min.X, b.Min.Y+y):]
			for x := range b.Dx() {
				p, i := fila[4*x:4*x+4], y*gris.Stride+x
				gris.Pix[i] = byte((30*uint32(p[0]) + 59*uint32(p[1]) + 11*uint32(p[2]) + 50) / 100) //nolint:gosec // G115: es una media de bytes
				alfa[i] = p[3]
				opaca = opaca && p[3] == 255
			}
		}
		if opaca {
			alfa = nil
		}
	}
	if negro > 0 {
		var curva [256]byte
		for i := range curva {
			curva[i] = byteGris((float64(i)/255 - negro) / (1 - negro))
		}
		for i, v := range gris.Pix {
			gris.Pix[i] = curva[v]
		}
	}
	return gris, alfa
}

// calidadDeJPEG es con la que se guardó un JPEG, por lo gruesa que es su tabla de la
// luminosidad: con la misma, sobre los mismos bloques, volver a escribirlo casi no pierde.
func calidadDeJPEG(datos []byte) int {
	const sumaTipica = 3688 // la de la tabla del anexo K, la de calidad 50
	i := bytes.Index(datos, []byte{0xFF, 0xDB})
	if i < 0 || i+69 > len(datos) || datos[i+4] != 0 { // de 8 bits y la número 0
		return 90
	}
	suma := 0
	for _, v := range datos[i+5 : i+69] {
		suma += int(v)
	}
	escala := max(100*suma/sumaTipica, 1)
	if escala > 100 {
		return max(5000/escala, 25)
	}
	return min(100-escala/2, 98)
}

// imagenEnLinea pasa a gris la que empieza en el lexer, que queda detrás de ella.
func (a *aGrises) imagenEnLinea(x *ejecucion, lx *pdfLexer) (string, bool) {
	dict, ok := x.diccionarioEnLinea(lx)
	if !ok {
		return "", false
	}
	datos, cerrada := x.datosEnLinea(lx, dict)
	if !cerrada {
		return "", false // tampoco se pinta
	}
	g, ok := a.imagen(&pdfStream{Dict: dict, Raw: datos, sinCifrar: true}, x.recursos)
	if !ok || g != nil && g.alfa != nil { // una en línea no puede llevar máscara suave
		a.quedan[a.pagina] = true
		return "", false
	}
	if g == nil {
		return "", false
	}
	if g.datos != nil { // en hexadecimal, para que ningún byte parezca su final
		g.dict["Filter"] = pdfArray{pdfName("ASCIIHexDecode"), g.dict["Filter"]}
		datos = []byte(hex.EncodeToString(g.datos) + ">")
	}
	var b strings.Builder
	b.WriteString("BI")
	for _, par := range append(clavesAbreviadas[:], [2]pdfName{"Intent", "Intent"}) {
		k := par[1]
		v, cambia := g.dict[k]
		if !cambia {
			v = dict[k]
		}
		if v != nil {
			b.WriteString(" /" + string(k) + " " + string(serializarObjetoPDF(v)))
		}
	}
	b.WriteString("\nID ")
	b.Write(datos)
	b.WriteString("\nEI")
	return b.String(), true
}
