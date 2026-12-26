// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/sha256"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

// Escritura para verse antes en una web («Fast Web View», PDF linealizado: ISO 32000-1,
// anexo F).
//
// Un lector que baja el fichero a trozos necesita la tabla de referencias, que va al final, y
// luego objetos repartidos por cualquier parte: para ver la primera página acaba bajándolo casi
// entero. Aquí la primera página va al principio con todo lo suyo y con su propia tabla, y unas
// pistas dicen en qué bytes está cada una de las demás.
//
// El fichero queda en este orden:
//
//	cabecera, diccionario de linealización, tabla de la primera parte
//	catálogo (y /Encrypt), pistas, la primera página y todo lo que usa
//	las demás páginas, cada una con lo que solo usa ella
//	lo que usan varias, y el resto del documento
//	tabla de lo que va detrás de la primera página
//
// Los números de objeto siguen ese reparto: los de la primera parte son los últimos, seguidos,
// que es lo que pide su tabla. Lo que no hace falta para ver ninguna página —la estructura de
// accesibilidad, el índice, el árbol de páginas— va en flujos de objetos, como al comprimir,
// salvo en los dos casos de escribirCompacto, que llevan la tabla clásica.

// maxPistasCompartidas acota cuántas veces se apunta en las pistas que una página usa algo que
// usan otras. Con miles de páginas que comparten un catálogo de miles de imágenes, las pistas
// pesarían más que las páginas; sin ellas el lector pide esos objetos cuando los encuentra.
const maxPistasCompartidas = 1 << 22

// partesLineales son los objetos en el orden en que se escriben, por su número.
type partesLineales struct {
	documento   []int   // el catálogo, el /Encrypt y lo que se mira al abrir
	paginas     [][]int // cada página con lo suyo; la primera, con todo lo que usa
	indice      []int   // los marcadores: los últimos de la primera página, si se abre con ellos
	compartidos []int
	resto       []int
	// usa es, de cada página menos la primera, lo que comparte con otras: posiciones en la
	// lista de la primera página seguida de la de compartidos.
	usa [][]int
}

// raicesLineales son los objetos que van delante de la primera página: el catálogo, el /Encrypt
// y lo que el lector mira al abrir (§F.3.4). Del formulario va solo su diccionario.
func raicesLineales(cuerpos []objetoSalida, trailer pdfDict) []int {
	raiz := numeroDe(trailer["Root"])
	catalogo, _ := cuerpos[raiz-1].valor.(pdfDict)
	out := []int{raiz}
	for _, o := range []pdfObj{trailer["Encrypt"], catalogo["ViewerPreferences"], catalogo["OpenAction"], catalogo["Threads"], catalogo["AcroForm"]} {
		if n := numeroDe(o); n > 0 && n <= len(cuerpos) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// recorridoLineal mira qué objetos necesita cada página.
type recorridoLineal struct {
	hijos    [][]int
	frontera []bool // lo que no es de ninguna página aunque se llegue a ello
	usos     []int  // en cuántas páginas se ha encontrado cada uno
	vista    []int  // la última página que ha pasado por él, desde 1
}

func nuevoRecorridoLineal(cuerpos []objetoSalida, paginas, raices []int) *recorridoLineal {
	n := len(cuerpos) + 1
	r := &recorridoLineal{hijos: make([][]int, n), frontera: make([]bool, n), usos: make([]int, n), vista: make([]int, n)}
	for _, p := range slices.Concat(paginas, raices) {
		r.frontera[p] = true
	}
	for i, o := range cuerpos {
		r.hijos[i+1] = hijosDePagina(o.valor)
		// Una página nunca necesita el árbol de páginas ni la estructura, y desde ellos se llega
		// a todo el documento.
		if d, _ := o.valor.(pdfDict); d["Type"] == pdfName("Pages") || d["Type"] == pdfName("StructElem") || d["Type"] == pdfName("StructTreeRoot") {
			r.frontera[i+1] = true
		}
	}
	return r
}

// seguir añade a la cola lo que se alcanza desde n sin pasar otra vez por lo de esa vuelta.
func (r *recorridoLineal) seguir(cola []int, n, vuelta int) []int {
	if n <= 0 || n >= len(r.vista) || r.vista[n] == vuelta {
		return cola
	}
	k := len(cola)
	r.vista[n] = vuelta
	for cola = append(cola, n); k < len(cola); k++ {
		r.usos[cola[k]]++
		for _, h := range r.hijos[cola[k]] {
			if h < len(r.vista) && r.vista[h] != vuelta && !r.frontera[h] {
				r.vista[h] = vuelta
				cola = append(cola, h)
			}
		}
	}
	return cola
}

// repartirLineal reparte los objetos. raices son los que van delante de la primera página, y
// el índice va con ella si el documento se abre enseñándolo.
func repartirLineal(cuerpos []objetoSalida, paginas, raices []int, maximo int) partesLineales {
	rec := nuevoRecorridoLineal(cuerpos, paginas, raices)
	usadoPor := make([][]int, len(paginas))
	for i, p := range paginas {
		usadoPor[i] = rec.seguir(nil, p, i+1)
	}
	var indice []int
	if catalogo, _ := cuerpos[raices[0]-1].valor.(pdfDict); catalogo["PageMode"] == pdfName("UseOutlines") {
		for _, n := range usadoPor[0] {
			rec.vista[n] = 1
		}
		suyo := rec.seguir(usadoPor[0], numeroDe(catalogo["Outlines"]), 1)
		usadoPor[0], indice = suyo, suyo[len(usadoPor[0]):]
	}

	r := partesLineales{documento: raices, indice: indice, paginas: make([][]int, len(paginas)), usa: make([][]int, len(paginas))}
	lugar := make([]int, len(cuerpos)+1) // en la primera página o en los compartidos, desde 1
	puesto := make([]bool, len(cuerpos)+1)
	for _, n := range raices {
		puesto[n] = true
	}
	r.paginas[0] = usadoPor[0]
	for k, n := range r.paginas[0] {
		lugar[n], puesto[n] = k+1, true
	}
	apuntados := 0
	for i := 1; i < len(paginas); i++ {
		for _, n := range usadoPor[i] {
			switch {
			case lugar[n] == 0 && rec.usos[n] == 1:
				r.paginas[i] = append(r.paginas[i], n)
				puesto[n] = true
				continue
			case lugar[n] == 0:
				r.compartidos = append(r.compartidos, n)
				lugar[n], puesto[n] = len(r.paginas[0])+len(r.compartidos), true
			}
			r.usa[i] = append(r.usa[i], lugar[n]-1)
		}
		apuntados += len(r.usa[i])
	}
	if apuntados > maximo {
		r.usa = make([][]int, len(paginas))
	}
	// Los flujos delante: son los que no pueden ir dentro de otro.
	for _, flujos := range []bool{true, false} {
		for i, o := range cuerpos {
			if !puesto[i+1] && o.esFlujo == flujos {
				r.resto = append(r.resto, i+1)
			}
		}
	}
	return r
}

// hijosDePagina son los objetos a los que apunta un valor, en orden. No sigue /Kids: de un
// campo de formulario se llega a su padre, que dice cómo es, y desde él a los de todas las
// páginas. Ni la miniatura, que solo usa el panel.
func hijosDePagina(o pdfObj) []int {
	var out []int
	var seguir func(o pdfObj)
	seguir = func(o pdfObj) {
		switch v := o.(type) {
		case pdfRef:
			if v.Num > 0 {
				out = append(out, v.Num)
			}
		case pdfArray:
			for _, x := range v {
				seguir(x)
			}
		case pdfDict:
			for _, k := range clavesOrdenadas(v) {
				if k != "Kids" && k != "Thumb" {
					seguir(v[k])
				}
			}
		}
	}
	seguir(o)
	return out
}

// escribirLineal escribe el documento para verse antes en una web. `trailer` ya lleva todo menos
// /Size, /ID y /Prev, y con enFlujos lo que no es de ninguna página va en flujos de objetos.
func (e *PDFEnsamblador) escribirLineal(cabecera string, trailer pdfDict, enFlujos bool) []byte {
	if enFlujos {
		var nuevo []int
		e.cuerpos, nuevo = compartirIguales(e.cuerpos)
		reapuntar(trailer, nuevo)
		for i, n := range e.paginas {
			e.paginas[i] = nuevo[n]
		}
	}
	partes := repartirLineal(e.cuerpos, e.paginas, raicesLineales(e.cuerpos, trailer), maxPistasCompartidas)
	w := &escritorLineal{e: e, enFlujos: enFlujos, trailer: trailer}
	w.numerar(partes)
	w.serializar()
	return w.escribir(cabecera)
}

func numeroDe(o pdfObj) int {
	r, _ := o.(pdfRef)
	return r.Num
}

// escritorLineal lleva las partes ya con sus números definitivos.
type escritorLineal struct {
	e        *PDFEnsamblador
	enFlujos bool
	trailer  pdfDict
	partes   partesLineales
	// primero es el número del diccionario de linealización, con el que empieza la tabla de la
	// primera parte; total, el del último objeto.
	primero, total int
	numXref        int // de la tabla de la primera parte, si va en flujo
	numPistas      int
	numXrefFinal   int
	crudos         map[int][]byte // cada objeto suelto, con su «N 0 obj» y su «endobj»
	flujosDeResto  []int          // los flujos de objetos con lo que no es de ninguna página
	enFlujo        map[int][2]int // el flujo y el lugar en él de lo que va dentro de uno
	offsets        map[int]int
}

// numerar da a cada objeto su número y cambia todas las referencias.
func (w *escritorLineal) numerar(p partesLineales) {
	nuevo := make([]int, len(w.e.cuerpos)+1)
	cuerpos := make([]objetoSalida, 1, len(w.e.cuerpos)+8) // desde 1
	poner := func(viejos []int) {
		for k, n := range viejos {
			nuevo[n] = len(cuerpos)
			cuerpos = append(cuerpos, w.e.cuerpos[n-1])
			viejos[k] = nuevo[n]
		}
	}
	reservar := func() int {
		cuerpos = append(cuerpos, objetoSalida{})
		return len(cuerpos) - 1
	}
	for _, pagina := range p.paginas[1:] {
		poner(pagina)
	}
	poner(p.compartidos)
	if w.enFlujos {
		// Lo que va dentro de un flujo de objetos lleva los últimos números de su parte.
		sueltos := slices.IndexFunc(p.resto, func(n int) bool { return !w.e.cuerpos[n-1].esFlujo })
		poner(p.resto[:sueltos])
		for quedan := len(p.resto) - sueltos; quedan > 0; quedan -= objetosPorFlujo {
			w.flujosDeResto = append(w.flujosDeResto, reservar())
		}
		w.numXrefFinal = reservar()
		poner(p.resto[sueltos:])
	} else {
		poner(p.resto)
	}
	w.primero = reservar()
	if w.enFlujos {
		w.numXref = reservar()
	}
	poner(p.documento)
	w.numPistas = reservar()
	poner(p.paginas[0])

	w.partes, w.total = p, len(cuerpos)-1
	w.e.cuerpos = cuerpos[1:]
	for _, o := range w.e.cuerpos {
		reapuntar(o.valor, nuevo)
	}
	reapuntar(w.trailer, nuevo)
	if w.e.cifrado != nil {
		enClaro := map[int]bool{}
		for n, x := range w.e.cifrado.sinCifrar {
			enClaro[nuevo[n]] = x
		}
		w.e.cifrado.sinCifrar = enClaro
	}
}

// serializar deja los bytes de cada objeto y pone en el tráiler /Size y /ID.
func (w *escritorLineal) serializar() {
	w.crudos, w.enFlujo = make(map[int][]byte, w.total), map[int][2]int{}
	var sueltos []int
	huella := sha256.New()
	guardar := func(n int, o objetoSalida) {
		w.crudos[n] = slices.Concat([]byte(strconv.Itoa(n)+" 0 obj\n"), w.e.serializar(n, o), []byte("\nendobj\n"))
		huella.Write(w.crudos[n])
	}
	for _, parte := range append([][]int{w.partes.documento, w.partes.compartidos}, w.partes.paginas...) {
		for _, n := range parte {
			guardar(n, w.e.cuerpos[n-1])
		}
	}
	for _, n := range w.partes.resto {
		if o := w.e.cuerpos[n-1]; o.esFlujo || !w.enFlujos {
			guardar(n, o)
		} else {
			sueltos = append(sueltos, n)
		}
	}
	for _, num := range w.flujosDeResto {
		lote := sueltos[:min(objetosPorFlujo, len(sueltos))]
		sueltos = sueltos[len(lote):]
		guardar(num, flujoDeObjetosDe(lote, w.e.cuerpos, func(pos, n int) { w.enFlujo[n] = [2]int{num, pos} }))
	}
	w.trailer["Size"] = int64(w.total + 1)
	suma := huella.Sum(nil)[:16]
	primero := suma
	if w.e.cifrado != nil {
		primero = w.e.cifrado.id // de él sale la clave, también si está vacío
	}
	w.trailer["ID"] = pdfArray{pdfString(primero), pdfString(suma)}
}

// flujoDeObjetosDe es el flujo de objetos con los de `lote`, y dice en qué lugar queda cada uno.
func flujoDeObjetosDe(lote []int, cuerpos []objetoSalida, lugar func(pos, num int)) objetoSalida {
	var indice, cuerpo bytes.Buffer
	for pos, num := range lote {
		indice.WriteString(strconv.Itoa(num) + " " + strconv.Itoa(cuerpo.Len()) + " ")
		escribirObjetoPDF(&cuerpo, cuerpos[num-1].valor, nil)
		cuerpo.WriteByte('\n')
		lugar(pos, num)
	}
	return objetoSalida{valor: pdfDict{
		"Type":   pdfName("ObjStm"),
		"N":      int64(len(lote)),
		"First":  int64(indice.Len()),
		"Filter": pdfName("FlateDecode"),
	}, flujo: comprimirFlateAlMaximo(append(indice.Bytes(), cuerpo.Bytes()...)), esFlujo: true}
}

// Lo que se escribe antes de saber dónde cae lo demás ocupa siempre lo mismo, relleno con
// espacios: el diccionario de linealización y la tabla de la primera parte.
const (
	anchoLineal  = 200
	offsetMaximo = 9999999999
)

// escribir coloca las partes. Las pistas hablan de los sitios como si ellas no estuvieran
// (§F.3.5), así que primero se coloca todo sin ellas y luego se corre.
func (w *escritorLineal) escribir(cabecera string) []byte {
	w.offsets = map[int]int{}
	inicioXref := len(cabecera) + anchoLineal
	largoTabla := len(w.primeraTabla(offsetMaximo))
	en := inicioXref + largoTabla
	colocar := func(n int) {
		w.offsets[n] = en
		en += len(w.crudos[n])
	}
	w.offsets[w.primero], w.offsets[w.numXref] = len(cabecera), inicioXref
	for _, n := range w.partes.documento {
		colocar(n)
	}
	enPistas := en
	for _, pagina := range w.partes.paginas {
		for _, n := range pagina {
			colocar(n)
		}
	}
	for _, n := range slices.Concat(w.partes.compartidos, w.partes.resto, w.flujosDeResto) {
		if w.crudos[n] != nil {
			colocar(n)
		}
	}
	w.crudos[w.numPistas] = slices.Concat([]byte(strconv.Itoa(w.numPistas)+" 0 obj\n"), w.e.serializar(w.numPistas, w.pistas()), []byte("\nendobj\n"))
	largoPistas := len(w.crudos[w.numPistas])
	for n, x := range w.offsets {
		if x >= enPistas {
			w.offsets[n] = x + largoPistas
		}
	}
	w.offsets[w.numPistas] = enPistas
	fin := en + largoPistas
	primera := w.partes.paginas[0]
	ultimo := primera[len(primera)-1]

	final, entradas := w.tablaFinal(fin)
	var buf bytes.Buffer
	buf.WriteString(cabecera)
	pie := "startxref\n" + strconv.Itoa(inicioXref) + "\n%%EOF"
	buf.WriteString(hastaElAncho(strconv.Itoa(w.primero)+" 0 obj\n"+string(serializarObjetoPDF(pdfDict{
		"Linearized": int64(1),
		"L":          int64(fin + len(final) + len(pie)),
		"H":          pdfArray{int64(enPistas), int64(largoPistas)},
		"O":          int64(primera[0]),
		"E":          int64(w.offsets[ultimo] + len(w.crudos[ultimo])),
		"N":          int64(len(w.partes.paginas)),
		"T":          int64(entradas),
	}))+"\nendobj\n", anchoLineal))
	buf.WriteString(hastaElAncho(w.primeraTabla(fin), largoTabla))
	for _, n := range slices.Concat(w.partes.documento, []int{w.numPistas}, slices.Concat(w.partes.paginas...), w.partes.compartidos, w.partes.resto, w.flujosDeResto) {
		buf.Write(w.crudos[n])
	}
	buf.WriteString(final + pie)
	return buf.Bytes()
}

// hastaElAncho alarga lo escrito hasta `ancho` con espacios, delante del último salto de línea.
func hastaElAncho(s string, ancho int) string {
	return strings.TrimSuffix(s, "\n") + strings.Repeat(" ", max(0, ancho-len(s))) + "\n"
}

// primeraTabla es la de la primera parte. `siguiente` es dónde está la otra.
func (w *escritorLineal) primeraTabla(siguiente int) string {
	trailer := pdfDict{"Prev": int64(siguiente)}
	for k, v := range w.trailer {
		trailer[k] = v
	}
	return w.tabla(w.primero, w.total, w.numXref, trailer) + "startxref\n0\n%%EOF\n"
}

// tablaFinal es la de lo que va detrás de la primera página, y dónde empiezan sus entradas.
func (w *escritorLineal) tablaFinal(en int) (tabla string, entradas int) {
	w.offsets[w.numXrefFinal] = en
	trailer := pdfDict{"Size": int64(w.primero), "ID": w.trailer["ID"]}
	if w.enFlujos {
		trailer["Root"] = w.trailer["Root"] // un flujo de referencias es también un tráiler (§7.5.8.2)
		return w.tabla(0, w.primero-1, w.numXrefFinal, trailer), en
	}
	tabla = w.tabla(0, w.primero-1, 0, trailer)
	return tabla, en + strings.Index(tabla, "\n0000000000 65535 f")
}

// tabla son las referencias de los objetos desde uno hasta otro: en el flujo num, o en una tabla
// clásica si es 0. No se comprime, que su largo dependería de dónde está cada cosa.
func (w *escritorLineal) tabla(desde, hasta, num int, trailer pdfDict) string {
	if num == 0 {
		var b strings.Builder
		b.WriteString("xref\n" + strconv.Itoa(desde) + " " + strconv.Itoa(hasta-desde+1) + "\n")
		for n := desde; n <= hasta; n++ {
			if n == 0 {
				b.WriteString("0000000000 65535 f \n")
				continue
			}
			b.WriteString(pad10(w.offsets[n]) + " 00000 n \n")
		}
		return b.String() + "trailer\n" + string(serializarObjetoPDF(trailer)) + "\n"
	}
	filas := make([]byte, 0, 7*(hasta-desde+1))
	for n := desde; n <= hasta; n++ {
		fila := filaXref(n, w.offsets, w.enFlujo)
		filas = append(filas, fila[:]...)
	}
	trailer["Type"] = pdfName("XRef")
	trailer["W"] = pdfArray{int64(1), int64(4), int64(2)}
	trailer["Index"] = pdfArray{int64(desde), int64(hasta - desde + 1)}
	return strconv.Itoa(num) + " 0 obj\n" + string(serializarSinCifrar(objetoSalida{valor: trailer, flujo: filas, esFlujo: true})) + "\nendobj\n"
}

// pistas es el flujo que dice dónde está cada página y lo que comparten (§F.4).
func (w *escritorLineal) pistas() objetoSalida {
	largo := func(ns []int) (total int) {
		for _, n := range ns {
			total += len(w.crudos[n])
		}
		return total
	}
	paginas := w.partes.paginas
	objetos, largos, usados := make([]int, len(paginas)), make([]int, len(paginas)), make([]int, len(paginas))
	for i, p := range paginas {
		objetos[i], largos[i], usados[i] = len(p), largo(p), len(w.partes.usa[i])
	}
	menosObjetos, bitsObjetos := menorYBits(objetos)
	menosLargo, bitsLargo := menorYBits(largos)
	bitsUsados, bitsLugar := bits.Len(uint(slices.Max(usados))), bits.Len(uint(len(paginas[0])+len(w.partes.compartidos))) //nolint:gosec // son longitudes, nunca negativas

	var b escritorDeBits
	poner := func(x, ancho int) { b.poner(uint64(x), ancho) } //nolint:gosec // son longitudes, sitios y diferencias con el menor
	poner(menosObjetos, 32)
	poner(w.offsets[paginas[0][0]], 32)
	poner(bitsObjetos, 16)
	poner(menosLargo, 32)
	poner(bitsLargo, 16)
	// El contenido se da por la página entera, que es como lo escribe Acrobat.
	poner(0, 32)
	poner(0, 16)
	poner(menosLargo, 32)
	poner(bitsLargo, 16)
	poner(bitsUsados, 16)
	poner(bitsLugar, 16)
	poner(0, 16)
	poner(1, 16)
	columna := func(xs []int, menos, n int) {
		for _, x := range xs {
			poner(x-menos, n)
		}
		b.alinear() // cada columna empieza en un byte
	}
	columna(objetos, menosObjetos, bitsObjetos)
	columna(largos, menosLargo, bitsLargo)
	columna(usados, 0, bitsUsados)
	columna(slices.Concat(w.partes.usa...), 0, bitsLugar)
	columna(largos, menosLargo, bitsLargo)
	compartidosEn := len(b.bytes)

	grupos := slices.Concat(paginas[0], w.partes.compartidos)
	pesos := make([]int, len(grupos))
	for i, n := range grupos {
		pesos[i] = len(w.crudos[n])
	}
	menosPeso, bitsPeso := menorYBits(pesos)
	primero, primeroEn := 0, 0
	if len(w.partes.compartidos) > 0 {
		primero = w.partes.compartidos[0]
		primeroEn = w.offsets[primero]
	}
	poner(primero, 32)
	poner(primeroEn, 32)
	poner(len(paginas[0]), 32)
	poner(len(grupos), 32)
	poner(0, 16) // cada grupo es de un objeto
	poner(menosPeso, 32)
	poner(bitsPeso, 16)
	columna(pesos, menosPeso, bitsPeso)
	columna(make([]int, len(grupos)), 0, 1) // ninguno lleva su resumen
	dict := pdfDict{"S": int64(compartidosEn), "Filter": pdfName("FlateDecode")}
	if indice := w.partes.indice; len(indice) > 0 {
		dict["O"] = int64(len(b.bytes))
		poner(indice[0], 32)
		poner(w.offsets[indice[0]], 32)
		poner(len(indice), 32)
		poner(largo(indice), 32)
	}
	return objetoSalida{valor: dict, flujo: comprimirFlateAlMaximo(b.bytes), esFlujo: true}
}

// menorYBits es el menor y los bits que hacen falta para lo que se pasan los demás.
func menorYBits(xs []int) (menor, ancho int) {
	menor = slices.Min(xs)
	return menor, bits.Len(uint(slices.Max(xs) - menor)) //nolint:gosec // el mayor no es menor que el menor
}

// seVeAntes dice si el documento está escrito así y nadie lo ha cambiado después: con algo
// anexado, la tabla que manda vuelve a estar al final (§F.4.6).
func (d *PDFDoc) seVeAntes() bool {
	principio := d.buf[:min(len(d.buf), 1024)]
	inicio := bytes.LastIndex(principio[:max(0, bytes.Index(principio, []byte("/Linearized")))], []byte("<<"))
	if inicio < 0 {
		return false
	}
	lx := &pdfLexer{buf: principio, pos: inicio}
	o, err := d.parsearObjeto(lx)
	dict, _ := o.(pdfDict)
	largo, ok := dict["L"].(int64)
	return err == nil && ok && largo == int64(len(d.buf))
}
