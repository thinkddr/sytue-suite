// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"maps"
	"math"
	"slices"
	"unicode/utf8"
)

// Lo que PDF/A-2 pide dentro del contenido, de las tintas planas y de las fuentes de dos bytes
// (ISO 19005-2, §6.1.6 a §6.2.11). Lo que tiene arreglo sin cambiar lo que se ve se arregla; lo
// que no, se apunta y la copia se niega.

const (
	maxNombreDeArchivo   = 127
	maxCadenaDeArchivo   = 32767
	maxEstadosDeArchivo  = 28
	maxTintasDeArchivo   = 32
	muestrasDeTintaPlana = 65
)

// operadoresDePDF son los de ISO 32000-1, tabla 51. Otro cualquiera lo salta todo lector.
var operadoresDePDF = map[string]bool{
	"b": true, "B": true, "b*": true, "B*": true, "BDC": true, "BI": true, "BMC": true, "BT": true, "BX": true,
	"c": true, "cm": true, "CS": true, "cs": true, "d": true, "d0": true, "d1": true, "Do": true, "DP": true,
	"EI": true, "EMC": true, "ET": true, "EX": true, "f": true, "F": true, "f*": true, "G": true, "g": true,
	"gs": true, "h": true, "i": true, "ID": true, "j": true, "J": true, "K": true, "k": true, "l": true, "m": true,
	"M": true, "MP": true, "n": true, "q": true, "Q": true, "re": true, "RG": true, "rg": true, "ri": true,
	"s": true, "S": true, "SC": true, "sc": true, "SCN": true, "scn": true, "sh": true, "T*": true, "Tc": true,
	"Td": true, "TD": true, "Tf": true, "Tj": true, "TJ": true, "TL": true, "Tm": true, "Tr": true, "Ts": true,
	"Tw": true, "Tz": true, "v": true, "w": true, "W": true, "W*": true, "y": true, "'": true, "\"": true,
}

// impide apunta un motivo por el que la copia no puede ser PDF/A.
func (a *archivador) impide(motivo string) {
	if !slices.Contains(a.impedimentos, motivo) {
		a.impedimentos = append(a.impedimentos, motivo)
	}
}

// contenidos repasa los flujos de contenido de la copia y dice si alguno pinta con tintas.
func (a *archivador) contenidos() (enTintas bool) {
	for i := range a.e.cuerpos {
		o := &a.e.cuerpos[i]
		if nombraTintas(o.valor, 0) {
			enTintas = true
		}
		dict, _ := o.valor.(pdfDict)
		de, esContenido := a.recursos[i+1]
		if !o.esFlujo || !esContenido && dict["Subtype"] != pdfName("Form") {
			continue
		}
		claro := maps.Clone(dict)
		for _, k := range []pdfName{"Filter", "DecodeParms"} {
			if claro[k] != nil {
				claro[k] = a.e.directo(claro[k], 4)
			}
		}
		datos, err := a.l.d.datosDeFlujo(&pdfStream{Dict: claro, Raw: o.flujo, sinCifrar: true})
		if err != nil {
			continue
		}
		r := repasoDeContenido{a: a, lx: &pdfLexer{buf: datos}, de: de}
		r.recorrer()
		enTintas = enTintas || r.enTintas
		if len(r.parches) == 0 {
			continue
		}
		var out bytes.Buffer
		desde := 0
		for _, p := range r.parches {
			out.Write(datos[desde:p.ini])
			out.WriteString(p.texto)
			desde = p.fin
		}
		out.Write(datos[desde:])
		o.flujo = comprimirFlateAlMaximo(out.Bytes())
		dict["Filter"] = pdfName("FlateDecode")
		delete(dict, "DecodeParms")
	}
	return enTintas
}

func nombraTintas(v pdfObj, nivel int) bool {
	if nivel > 32 {
		return false
	}
	switch t := v.(type) {
	case pdfName:
		return t == "DeviceCMYK"
	case pdfArray:
		return slices.ContainsFunc(t, func(x pdfObj) bool { return nombraTintas(x, nivel+1) })
	case pdfDict:
		for k, x := range t {
			if k != "Alternate" && nombraTintas(x, nivel+1) { // el de un perfil es para quien no lo entienda
				return true
			}
		}
	}
	return false
}

// repasoDeContenido recorre un flujo y apunta lo que hay que cambiar en él.
type repasoDeContenido struct {
	a        *archivador
	lx       *pdfLexer
	parches  []parcheDeTexto
	enTintas bool
	abiertos int
	de       []recursosDeFlujo
	// nombre es el último operando que era un nombre, y dónde está.
	nombre parcheDeTexto
}

type parcheDeTexto struct {
	ini, fin int
	texto    string
}

func (r *repasoDeContenido) recorrer() {
	ini := -1
	var ultimo pdfObj
	for {
		r.lx.saltarEspacios()
		if r.lx.pos >= len(r.lx.buf) {
			return
		}
		antes := r.lx.pos
		if ini < 0 {
			ini = antes
		}
		if empiezaOperando(r.lx.buf[antes]) {
			o, err := r.a.l.d.parsearObjeto(r.lx)
			if err != nil || r.lx.pos == antes {
				r.lx.pos = antes + 1
				continue
			}
			ultimo = o
			if n, ok := o.(pdfName); ok {
				r.nombre = parcheDeTexto{antes, r.lx.pos, string(n)}
			}
			r.operando(o, antes, r.lx.pos)
			continue
		}
		op := r.lx.operador()
		if op == "" {
			r.lx.pos++
			continue
		}
		if !r.operador(op, ultimo, ini) {
			return
		}
		ini, ultimo, r.nombre = -1, nil, parcheDeTexto{}
	}
}

// claseDeRecurso es de qué catálogo de /Resources toma su nombre cada operador.
var claseDeRecurso = map[string]pdfName{
	"Do": "XObject", "gs": "ExtGState", "sh": "Shading", "cs": "ColorSpace", "CS": "ColorSpace", "Tf": "Font",
	"scn": "Pattern", "SCN": "Pattern", "BDC": "Properties", "DP": "Properties",
}

// recurso quita el operador que nombra algo que no está definido: ningún lector hace nada con él.
func (r *repasoDeContenido) recurso(op string, ultimo pdfObj, ini int) {
	clase, n := claseDeRecurso[op], pdfName(r.nombre.texto)
	if clase == "" || r.nombre.fin == 0 || len(r.de) == 0 {
		return
	}
	if clase == "ColorSpace" && (n == "DeviceGray" || n == "DeviceRGB" || n == "DeviceCMYK" || n == "Pattern") {
		return
	}
	if _, esNombre := ultimo.(pdfName); clase != "Font" && !esNombre || r.a.estaDefinido(r.de, clase, n) {
		return
	}
	if clase == "Properties" {
		r.cambiar(r.nombre.ini, r.nombre.fin, "<<>>")
		return
	}
	r.quitarDesde(ini, r.lx.pos)
}

// operador devuelve false si no se puede seguir leyendo.
func (r *repasoDeContenido) operador(op string, ultimo pdfObj, ini int) bool {
	r.recurso(op, ultimo, ini)
	switch op {
	case "k", "K":
		r.enTintas = true
	case "q":
		r.abiertos++
		if r.abiertos > maxEstadosDeArchivo {
			r.a.impide("anida demasiados estados gráficos")
		}
	case "Q":
		r.abiertos = max(0, r.abiertos-1)
	case "ri":
		if n, ok := ultimo.(pdfName); ok && !intencionesDeColor[n] {
			r.cambiar(ini, r.lx.pos, "/RelativeColorimetric ri")
		}
	case "BI":
		fin, err := finDeImagenIncrustada(r.lx.buf, r.lx.pos)
		if err != nil {
			return false
		}
		r.imagen(r.lx.pos, fin)
		r.lx.pos = fin
	default:
		if !operadoresDePDF[op] {
			r.quitarDesde(ini, r.lx.pos)
		}
	}
	return true
}

func (r *repasoDeContenido) cambiar(ini, fin int, texto string) {
	r.parches = append(r.parches, parcheDeTexto{ini, fin, texto})
}

// quitarDesde quita un operador que no existe con sus operandos, y lo que se fuera a cambiar en ellos.
func (r *repasoDeContenido) quitarDesde(ini, fin int) {
	r.parches = slices.DeleteFunc(r.parches, func(p parcheDeTexto) bool { return p.ini >= ini })
	r.cambiar(ini, fin, " ")
}

// imagen repasa el diccionario de una imagen en línea.
func (r *repasoDeContenido) imagen(ini, fin int) {
	lx := &pdfLexer{buf: r.lx.buf[:fin], pos: ini}
	var clave pdfName
	for esClave := true; ; esClave = !esClave {
		lx.saltarEspacios()
		antes := lx.pos
		if antes >= fin || lx.aceptaPalabra("ID") {
			return
		}
		o, err := r.a.l.d.parsearObjeto(lx)
		if err != nil || lx.pos == antes {
			return
		}
		if esClave {
			clave, _ = o.(pdfName)
			continue
		}
		switch {
		case (clave == "I" || clave == "Interpolate") && o == true:
			r.cambiar(antes, lx.pos, "false")
		case (clave == "CS" || clave == "ColorSpace") && (o == pdfName("CMYK") || o == pdfName("DeviceCMYK")):
			r.enTintas = true
		}
		r.operando(o, antes, lx.pos)
	}
}

// operando corrige las cadenas en hexadecimal con un dígito de menos y los números que no caben.
func (r *repasoDeContenido) operando(o pdfObj, ini, fin int) {
	b := r.lx.buf
	switch t := o.(type) {
	case int64:
		if t != int64(int32(t)) { //nolint:gosec // G115: se compara con lo que queda al recortarlo
			r.cambiar(ini, fin, enteroQueCabe(t > 0))
		}
	case float64:
		if math.Abs(t) > math.MaxInt32 && !bytes.ContainsRune(b[ini:fin], '.') { // ni en 64 bits cabía
			r.cambiar(ini, fin, enteroQueCabe(t > 0))
		}
	case pdfName:
		r.a.nombre(t)
	case pdfString:
		if len(t) > maxCadenaDeArchivo {
			r.a.impide("lleva un texto de más de 32 767 letras seguidas")
		}
		if b[ini] == '<' && b[fin-1] == '>' && digitosHex(b[ini:fin])%2 == 1 {
			r.cambiar(fin-1, fin, "0>")
		}
	case pdfArray:
		lx := &pdfLexer{buf: b[:fin], pos: ini + 1}
		for {
			lx.saltarEspacios()
			antes := lx.pos
			if antes >= fin-1 {
				return
			}
			x, err := r.a.l.d.parsearObjeto(lx)
			if err != nil || lx.pos == antes {
				return
			}
			r.operando(x, antes, lx.pos)
		}
	}
}

func digitosHex(b []byte) (n int) {
	for _, c := range b {
		if _, ok := valorHex(c); ok {
			n++
		}
	}
	return n
}

func enteroQueCabe(positivo bool) string {
	if positivo {
		return "2147483647"
	}
	return "-2147483648"
}

func (a *archivador) nombre(n pdfName) {
	if len(n) > maxNombreDeArchivo {
		a.impide("lleva un nombre de más de 127 letras")
	}
}

// enUTF8 da un nombre de fuente, de tinta o de etiqueta como lo pide §6.1.8. El que no lo era
// venía en la página de códigos de su equipo: se lee byte a byte, que no pierde nada.
func enUTF8(n pdfName) pdfName {
	if utf8.ValidString(string(n)) {
		return n
	}
	out := make([]rune, 0, len(n))
	for _, b := range []byte(n) {
		out = append(out, rune(b))
	}
	return pdfName(out)
}

// --- Las tintas planas ---------------------------------------------------------------

// tintasPlanas son las de la copia: cómo se definió cada una la primera vez, que es como tiene que
// estar definida siempre (§6.2.4.4).
type tintasPlanas struct {
	primera map[pdfName]pdfArray
	huellas map[pdfName]string
	// origen es el DeviceN del que se copió cada uno, para poder calcular sus colores.
	origen map[*pdfObj]pdfArray
}

func nuevasTintasPlanas() tintasPlanas {
	return tintasPlanas{primera: map[pdfName]pdfArray{}, huellas: map[pdfName]string{}, origen: map[*pdfObj]pdfArray{}}
}

// recordar guarda de dónde sale un DeviceN copiado.
func (a *archivador) recordar(origen, copia pdfArray) {
	if a != nil && len(copia) > 3 && len(copia) == len(origen) && copia[0] == pdfName("DeviceN") {
		a.planas.origen[&copia[0]] = origen
	}
}

// buscarPlanas apunta la primera definición de cada tinta.
func (a *archivador) buscarPlanas(v pdfObj, nivel int) {
	if nivel > 64 {
		return
	}
	switch t := v.(type) {
	case pdfArray:
		if n, ok := a.esPlana(t); ok {
			if a.planas.primera[n] == nil {
				a.planas.primera[n] = pdfArray{pdfName("Separation"), n, t[2], t[3]}
				a.planas.huellas[n] = a.e.huella(t[2:4])
			}
			return
		}
		for _, x := range t {
			a.buscarPlanas(x, nivel+1)
		}
	case pdfDict:
		for _, k := range clavesOrdenadas(t) {
			a.buscarPlanas(t[k], nivel+1)
		}
	}
}

func (a *archivador) esPlana(t pdfArray) (pdfName, bool) {
	if len(t) < 4 || t[0] != pdfName("Separation") {
		return "", false
	}
	n, ok := a.e.deSalida(t[1]).(pdfName)
	return enUTF8(n), ok
}

// huella resume un objeto de la copia con todo lo que cuelga de él: dos iguales dan lo mismo.
func (e *PDFEnsamblador) huella(v pdfObj) string {
	var buf bytes.Buffer
	var bajar func(v pdfObj, nivel int)
	bajar = func(v pdfObj, nivel int) {
		switch t := v.(type) {
		case pdfRef:
			if nivel > 16 || t.Num < 1 || t.Num > len(e.cuerpos) {
				return
			}
			bajar(e.cuerpos[t.Num-1].valor, nivel+1)
			buf.Write(e.cuerpos[t.Num-1].flujo)
		case pdfArray:
			buf.WriteByte('[')
			for _, x := range t {
				bajar(x, nivel+1)
			}
			buf.WriteByte(']')
		case pdfDict:
			for _, k := range clavesOrdenadas(t) {
				buf.WriteString(string(k) + "=")
				bajar(t[k], nivel+1)
			}
		default:
			escribirObjetoPDF(&buf, t, nil)
			buf.WriteByte(' ')
		}
	}
	bajar(v, 0)
	return buf.String()
}

// plana deja una tinta con su definición de siempre. La que se definió de otra manera pasa a ser
// un DeviceN de una sola tinta, que se pinta con la suya.
func (a *archivador) plana(t pdfArray) pdfArray {
	n, ok := a.esPlana(t)
	if !ok {
		return t
	}
	t[1] = n
	if a.e.huella(t[2:4]) == a.planas.huellas[n] {
		return t
	}
	if n == "All" || n == "None" {
		return a.planas.primera[n]
	}
	return pdfArray{pdfName("DeviceN"), pdfArray{n}, t[2], t[3], pdfDict{"Colorants": pdfDict{n: a.planas.primera[n]}}}
}

// variasTintas completa un DeviceN con lo que es cada una de sus tintas planas.
func (a *archivador) variasTintas(t pdfArray) pdfArray {
	nombres := a.e.arrayDeSalida(t[1])
	if len(nombres) > maxTintasDeArchivo {
		a.impide("mezcla más de 32 tintas en un color")
		return t
	}
	origen := a.planas.origen[&t[0]]
	out := append(pdfArray{}, t...)
	if len(out) < 5 {
		out = append(out, pdfDict{})
	}
	atributos := a.e.copiaDeSalida(out[4])
	colorantes := pdfDict{}
	for k, v := range a.e.copiaDeSalida(atributos["Colorants"]) {
		colorantes[enUTF8(k)] = v
	}
	proceso, _ := a.e.deSalida(atributos["Process"]).(pdfDict)
	delProceso := a.e.arrayDeSalida(proceso["Components"])
	for i, x := range nombres {
		n, _ := a.e.deSalida(x).(pdfName)
		n = enUTF8(n)
		nombres[i] = n
		switch n {
		case "Cyan", "Magenta", "Yellow", "Black", "None":
			continue
		}
		if slices.Contains(delProceso, pdfObj(n)) {
			continue
		}
		if a.planas.primera[n] == nil {
			suya := a.unaDeVarias(origen, i, len(nombres))
			if suya == nil {
				a.impide("no dice qué color es la tinta «" + string(n) + "»")
				continue
			}
			a.planas.primera[n] = pdfArray{pdfName("Separation"), n, t[2], suya}
			a.planas.huellas[n] = a.e.huella(a.planas.primera[n][2:4])
		}
		colorantes[n] = a.planas.primera[n]
	}
	out[1] = nombres
	if len(colorantes) > 0 {
		atributos["Colorants"] = colorantes
		out[4] = atributos
	} else if len(t) < 5 {
		return t
	}
	return out
}

// unaDeVarias es el color de una tinta sola: lo que da la mezcla con las demás a cero.
func (a *archivador) unaDeVarias(origen pdfArray, cual, cuantas int) pdfObj {
	if len(origen) < 4 {
		return nil
	}
	f := a.l.funcion(origen[3], 0)
	if f == nil {
		return nil
	}
	var filas [][]float64
	for i := range muestrasDeTintaPlana {
		entradas := make([]float64, cuantas)
		entradas[cual] = float64(i) / (muestrasDeTintaPlana - 1)
		filas = append(filas, f.evaluarVarias(entradas))
	}
	n := len(filas[0])
	if n == 0 {
		return nil
	}
	rango, decodifica := pdfArray{}, [][2]float64{}
	for c := range n {
		lo, hi := 0.0, 1.0
		if len(f.rango) >= 2*n {
			lo, hi = f.rango[2*c], f.rango[2*c+1]
		}
		rango, decodifica = append(rango, lo, hi), append(decodifica, [2]float64{lo, hi})
	}
	var datos []byte
	for _, fila := range filas {
		for c, d := range decodifica {
			v := 0.0
			if c < len(fila) && d[1] > d[0] {
				v = max(0, min((fila[c]-d[0])/(d[1]-d[0]), 1))
			}
			datos = binary.BigEndian.AppendUint16(datos, uint16(math.Round(v*math.MaxUint16)))
		}
	}
	num := a.e.reservar()
	a.e.cuerpos[num-1] = objetoSalida{valor: pdfDict{
		"FunctionType": int64(0), "Domain": pdfArray{int64(0), int64(1)}, "Range": rango, "Size": pdfArray{int64(muestrasDeTintaPlana)},
		"BitsPerSample": int64(16), "Filter": pdfName("FlateDecode"),
	}, flujo: comprimirFlateAlMaximo(datos), esFlujo: true}
	return pdfRef{Num: num}
}

// --- Las fuentes de dos bytes --------------------------------------------------------

// tablasDeCodigos comprueba la de cada fuente compuesta: que vaya dentro o sea de las conocidas, y
// que su colección de letras sea la de la fuente (§6.2.11.3).
func (a *archivador) tablasDeCodigos(v pdfObj, nivel int) {
	if nivel > 64 {
		return
	}
	switch t := v.(type) {
	case pdfArray:
		for _, x := range t {
			a.tablasDeCodigos(x, nivel+1)
		}
	case pdfDict:
		if t["Subtype"] == pdfName("Type0") {
			a.tablaDe(t)
			return
		}
		for _, k := range clavesOrdenadas(t) {
			a.tablasDeCodigos(t[k], nivel+1)
		}
	}
}

func (a *archivador) tablaDe(fuente pdfDict) {
	hijas := a.e.arrayDeSalida(fuente["DescendantFonts"])
	if len(hijas) == 0 {
		return
	}
	hija, _ := a.e.deSalida(hijas[0]).(pdfDict)
	if hija == nil {
		return
	}
	var coleccion pdfDict
	switch t := a.e.deSalida(fuente["Encoding"]).(type) {
	case pdfName:
		if t == "Identity-H" || t == "Identity-V" {
			return
		}
		tabla := tablaAdobe(string(t))
		if tabla == nil {
			a.impide("usa una tabla de letras que no va dentro: " + string(t))
			return
		}
		registro, orden, _ := bytes.Cut([]byte(tabla.coleccion), []byte("-"))
		coleccion = pdfDict{"Registry": pdfString(registro), "Ordering": pdfString(orden), "Supplement": int64(9)}
	case pdfRef:
		st, _ := a.e.cuerpos[t.Num-1].valor.(pdfDict)
		coleccion, _ = a.e.deSalida(st["CIDSystemInfo"]).(pdfDict)
	}
	suya, _ := a.e.deSalida(hija["CIDSystemInfo"]).(pdfDict)
	if coleccion != nil && !a.e.mismaColeccion(coleccion, suya) {
		hija["CIDSystemInfo"] = coleccion
	}
}

func (e *PDFEnsamblador) mismaColeccion(a, b pdfDict) bool {
	return e.huella(pdfArray{a["Registry"], a["Ordering"]}) == e.huella(pdfArray{b["Registry"], b["Ordering"]})
}
