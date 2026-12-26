// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// La página de índice: los marcadores del documento escritos en una hoja, cada uno con sus
// puntos y con el número que se ve en la página a la que lleva al pulsarlo.
//
// Son páginas del documento como las demás. Se reconocen por su /PieceInfo (§14.5), y al
// volver a pedir el índice se cambian por las nuevas en su sitio.

const marcaDeIndice = "SytueIndice"

// PaginaDeIndice dice dónde va y cómo se titula.
type PaginaDeIndice struct {
	// Tras es la página (desde 1) detrás de la que va; 0, delante de la primera. No cuenta si
	// el documento ya tiene la suya.
	Tras   int
	Titulo string
}

// PonerPaginaDeIndicePDF la añade, o pone al día la que hay.
func PonerPaginaDeIndicePDF(doc *PDFDoc, o PaginaDeIndice) ([]byte, error) {
	total := doc.NumPaginas()
	if len(doc.marcadoresConTitulo()) == 0 {
		return nil, inputError("The document has no bookmarks to list.")
	}
	if o.Tras < 0 || o.Tras > total {
		return nil, inputError("That page does not exist.")
	}
	o.Titulo = cmp.Or(recortarMetadato(o.Titulo), "Contents")
	suyas := doc.hojasDeIndice()
	primera, modelo := o.Tras, doc.paginas[max(o.Tras-1, 0)]
	if len(suyas) > 0 {
		primera, modelo = suyas[0], doc.paginas[suyas[0]]
	}
	// Con más hojas los números cambian, y con otros números puede hacer falta otra hoja.
	for cuantas := len(nuevoIndiceEnHojas(doc, modelo, o.Titulo).hojas); ; {
		datos, err := doc.conHojas(primera, suyas, modelo, cuantas)
		if err != nil {
			return nil, err
		}
		con, err := doc.releer(datos)
		if err != nil {
			return nil, err
		}
		x := nuevoIndiceEnHojas(con, con.paginas[primera], o.Titulo)
		if len(x.hojas) <= cuantas {
			marcado, _ := doc.resolver(doc.catalogo()["MarkInfo"]).(pdfDict)
			return x.escribir(primera, cuantas, doc.resolver(marcado["Marked"]) == true)
		}
		cuantas = len(x.hojas)
	}
}

// hojasDeIndice son las que pusimos: las primeras, si al juntar documentos hay de varios.
func (d *PDFDoc) hojasDeIndice() []int {
	var out []int
	for i, p := range d.paginas {
		piezas, _ := d.resolver(p.dict["PieceInfo"]).(pdfDict)
		if _, suya := d.resolver(piezas[marcaDeIndice]).(pdfDict); suya {
			out = append(out, i)
		} else if len(out) > 0 {
			break
		}
	}
	return out
}

// conHojas es el documento con `cuantas` hojas en blanco para el índice, en el sitio de las
// que hubiera.
func (d *PDFDoc) conHojas(primera int, suyas []int, modelo PDFPagina, cuantas int) ([]byte, error) {
	if len(suyas) == 0 {
		return InsertarPaginasPDF(d, Insercion{Tras: primera, Blancas: cuantas})
	}
	e := NuevoEnsambladorPDF()
	for range cuantas {
		e.anadirPaginaEnBlanco(d, modelo)
	}
	datos, err := e.Bytes()
	if err != nil {
		return nil, err
	}
	blancas, err := LeerPDF(datos)
	if err != nil {
		return nil, err
	}
	// Con las mismas hojas se queda lo que alguien haya puesto encima de ellas.
	return ReemplazarPaginasPDF(d, Reemplazo{Paginas: suyas, Otros: []*PDFDoc{blancas}, Conservar: cuantas == len(suyas)})
}

// copiarMarcaDeIndice deja viajar la marca al copiar la página, como la de las capas.
func (e *PDFEnsamblador) copiarMarcaDeIndice(doc *PDFDoc, origen, copia pdfDict) {
	piezas, _ := doc.resolver(origen["PieceInfo"]).(pdfDict)
	dato, _ := doc.resolver(piezas[marcaDeIndice]).(pdfDict)
	if dato == nil {
		return
	}
	copia["LastModified"] = e.copiarValor(doc, doc.resolver(dato["LastModified"]))
	copia["PieceInfo"] = pdfDict{marcaDeIndice: pdfDict{"LastModified": copia["LastModified"], "Private": pdfDict{}}}
}

// --- Cómo se reparte ----------------------------------------------------------------

// Las medidas, en una hoja A4: en otra, en proporción.
const (
	margenDeIndice      = 56.0
	tituloDeIndice      = 18.0
	sangriaDeIndice     = 14.0
	huecoDeIndice       = 8.0 // entre el título de una entrada, sus puntos y su número
	entrelineaIndice    = 1.3
	maxSangriaDelNivel  = 6
	maxLineasPorEntrada = 3
)

type entradaDeIndice struct {
	Marcador
	rotulado
	lineas  []string
	sangria float64
	// arriba es a cuánto está del borde de arriba, y alto, lo que ocupa.
	arriba, alto float64
}

// indiceEnHojas son las entradas repartidas en hojas como `p`.
type indiceEnHojas struct {
	d       *PDFDoc
	p       PDFPagina
	letras  *letrero
	titulo  string
	escala  float64
	rtl     bool
	rotulos *RotulosDelDocumento
	// numeros es lo que ocupa el número más ancho.
	numeros float64
	hojas   [][]entradaDeIndice
}

func (d *PDFDoc) marcadoresConTitulo() []Marcador {
	return slices.DeleteFunc(d.IndiceDelDocumento(), func(m Marcador) bool { return strings.TrimSpace(m.Titulo) == "" })
}

func nuevoIndiceEnHojas(d *PDFDoc, p PDFPagina, titulo string) *indiceEnHojas {
	x := &indiceEnHojas{
		d: d, p: p, letras: nuevoLetrero(), titulo: titulo, rotulos: d.Rotulos(),
		escala: max(math.Sqrt(p.Ancho*p.Alto/(anchoPortada*altoPortada)), 0.1),
	}
	marcadores := d.marcadoresConTitulo()
	rtl, ltr := 0, 0
	for _, m := range marcadores {
		a, b := direcciones([]rune(m.Titulo))
		rtl, ltr = rtl+a, ltr+b
		x.numeros = max(x.numeros, x.letras.ancho(x.numero(m), x.deNivel(m)))
	}
	x.rtl = rtl > ltr
	y := (margenDeIndice + 2*tituloDeIndice) * x.escala
	x.hojas = [][]entradaDeIndice{nil}
	for _, m := range marcadores {
		en := entradaDeIndice{Marcador: m, rotulado: x.deNivel(m), sangria: float64(min(m.Nivel, maxSangriaDelNivel)) * sangriaDeIndice * x.escala}
		en.cjk = cjkDe(m.Titulo)
		sitio := p.Ancho - 2*margenDeIndice*x.escala - en.sangria - x.numeros - 2*huecoDeIndice*x.escala
		en.lineas = partirMidiendo(m.Titulo, sitio, maxLineasPorEntrada, func(s string) float64 { return x.letras.ancho(s, en.rotulado) })
		if len(en.lineas) > maxLineasPorEntrada {
			en.lineas = en.lineas[:maxLineasPorEntrada]
			en.lineas[maxLineasPorEntrada-1] += "…"
		}
		en.alto = float64(len(en.lineas)) * entrelineaIndice * en.tam
		salto := 0.25 * en.tam
		if m.Nivel == 0 {
			salto = 0.6 * en.tam
		}
		if y+salto+en.alto > p.Alto-margenDeIndice*x.escala && len(x.hojas[len(x.hojas)-1]) > 0 {
			x.hojas = append(x.hojas, nil)
			y, salto = margenDeIndice*x.escala, 0
		}
		en.arriba = y + salto
		y = en.arriba + en.alto
		ultima := len(x.hojas) - 1
		x.hojas[ultima] = append(x.hojas[ultima], en)
	}
	return x
}

func (x *indiceEnHojas) deNivel(m Marcador) rotulado {
	if m.Nivel == 0 {
		return rotulado{tam: 11 * x.escala, negrita: true}
	}
	return rotulado{tam: 10 * x.escala}
}

// numero es como se llama la página en el documento: «iv», «A-3» o, sin rótulos, su orden.
func (x *indiceEnHojas) numero(m Marcador) string {
	if m.Pagina < 0 {
		return ""
	}
	if x.rotulos != nil && m.Pagina < len(x.rotulos.Paginas) {
		if suyo := strings.TrimSpace(x.rotulos.Paginas[m.Pagina]); suyo != "" {
			return suyo
		}
	}
	return strconv.Itoa(m.Pagina + 1)
}

// --- Escribirlo ---------------------------------------------------------------------

// escribir llena las `cuantas` hojas en blanco que hay desde `primera`.
func (x *indiceEnHojas) escribir(primera, cuantas int, marcado bool) ([]byte, error) {
	e, err := nuevoAnexo(x.d)
	if err != nil {
		return nil, err
	}
	cambiados := map[int]objetoSalida{}
	fuentes := e.reservar()
	fecha := pdfString(fechaPDF(time.Now().UTC()))
	et := x.nuevasEtiquetas(e, primera)
	for n := range cuantas {
		p := x.d.paginas[primera+n]
		hoja := copiaLlana(p.dict)
		var trazo string
		var enlaces pdfArray
		et.pagina(p)
		if n < len(x.hojas) {
			trazo, enlaces = x.dibujar(e, et, n)
		}
		vuelta, _ := aSuVista(p).inversa()
		contenido := pdfRef{Num: e.reservar()}
		e.cuerpos[contenido.Num-1] = objetoSalida{
			valor: pdfDict{"Filter": pdfName("FlateDecode")}, esFlujo: true,
			flujo: comprimirFlate([]byte("q " + matrizCM(vuelta) + "\n" + trazo + "Q\n")),
		}
		for _, a := range arrayResuelto(x.d, p.dict["Annots"]) { // lo que se puso encima de la de antes
			if ad, _ := x.d.resolver(a).(pdfDict); x.d.resolver(ad["Subtype"]) != pdfName("Link") {
				enlaces = append(enlaces, a)
			}
		}
		hoja["Contents"], hoja["Annots"] = contenido, enlaces
		hoja["Resources"] = pdfDict{"Font": pdfRef{Num: fuentes}}
		hoja["LastModified"] = fecha
		hoja["PieceInfo"] = pdfDict{marcaDeIndice: pdfDict{"LastModified": fecha, "Private": pdfDict{}}}
		et.enPagina(hoja)
		cambiados[p.num] = objetoSalida{valor: hoja}
	}
	letras, err := x.letras.fuentes(e)
	if err != nil {
		return nil, err
	}
	e.cuerpos[fuentes-1] = objetoSalida{valor: letras}
	et.acabar(cambiados, marcado)
	return anexar(x.d, e, cambiados)
}

// dibujar son los operadores de la hoja n y sus enlaces.
func (x *indiceEnHojas) dibujar(e *PDFEnsamblador, et *etiquetasDeIndice, n int) (string, pdfArray) {
	var b strings.Builder
	var enlaces pdfArray
	izq, der := margenDeIndice*x.escala, x.p.Ancho-margenDeIndice*x.escala
	hueco := huecoDeIndice * x.escala
	// En un documento de derecha a izquierda, todo en espejo.
	desde := func(a, ancho float64) float64 {
		if x.rtl {
			return x.p.Ancho - a - ancho
		}
		return a
	}
	poner := func(t rotulado, a, arriba float64) string {
		return x.letras.escribir(t, desde(a, x.letras.ancho(t.texto, t)), x.p.Alto-arriba-t.tam, 0.1)
	}
	if n == 0 {
		t := rotulado{texto: x.titulo, tam: tituloDeIndice * x.escala, negrita: true, cjk: cjkDe(x.titulo)}
		t.texto = partirMidiendo(t.texto, der-izq, 1, func(s string) float64 { return x.letras.ancho(s, t) })[0]
		b.WriteString(et.marca("Caption", poner(t, izq, izq)))
		et.cerrar("Caption", 0)
	}
	for _, en := range x.hojas[n] {
		t := en.rotulado
		titulo, fin := "", 0.0
		for i, linea := range en.lineas {
			t.texto = linea
			titulo += poner(t, izq+en.sangria, en.arriba+float64(i)*entrelineaIndice*t.tam)
			fin = izq + en.sangria + x.letras.ancho(linea, t)
		}
		b.WriteString(et.marca(etEntrada, titulo))
		numero := x.numero(en.Marcador)
		if numero == "" {
			et.cerrar(etEntrada, 0)
			continue
		}
		ultima := en.arriba + en.alto - entrelineaIndice*t.tam
		t.texto = " ."
		paso := x.letras.ancho(t.texto, t)
		if puntos := int((der - x.numeros - 2*hueco - fin) / paso); puntos > 0 {
			t.texto = strings.Repeat(" .", puntos)
			b.WriteString(et.adorno(poner(t, der-x.numeros-hueco-float64(puntos)*paso, ultima)))
		}
		t.texto = numero
		b.WriteString(et.marca(etEntrada, poner(t, der-x.letras.ancho(numero, t), ultima)))
		vuelta, _ := aSuVista(x.p).inversa()
		a := desde(izq+en.sangria, der-izq-en.sangria)
		caja := rectEn(vuelta, [4]float64{a, x.p.Alto - en.arriba - en.alto, a + der - izq - en.sangria, x.p.Alto - en.arriba})
		enlace := e.reservar()
		e.cuerpos[enlace-1] = objetoSalida{valor: et.enlazado(pdfDict{
			"Type": pdfName("Annot"), "Subtype": pdfName("Link"), "F": int64(4), "Border": pdfArray{int64(0), int64(0), int64(0)},
			"Rect": pdfArray{caja[0], caja[1], caja[2], caja[3]}, "Contents": cadenaUTF16(en.Titulo + ", " + numero),
			"Dest": destinoA(x.d.paginas[en.Pagina], en.Altura),
		})}
		enlaces = append(enlaces, pdfRef{Num: enlace})
		et.cerrar(etEntrada, enlace)
	}
	return b.String(), enlaces
}

// --- Sus etiquetas ------------------------------------------------------------------

// etiquetasDeIndice dice lo que es cada cosa en un documento etiquetado, para quien lo oye.
// En uno sin etiquetar, no escribe nada.
type etiquetasDeIndice struct {
	d        *PDFDoc
	e        *PDFEnsamblador
	arbol    pdfDict // nil sin etiquetar
	padre    pdfRef
	sitio    int // delante de cuál de los hijos del padre va
	toc      pdfRef
	hijos    pdfArray
	nums     []duenoDeMarcas // lo que se añade al /ParentTree
	clave    int64
	hoja     pdfRef
	claveDe  int64
	duenos   pdfArray // de cada marca de la hoja
	abiertas []int64  // las marcas de la entrada que se está escribiendo
	deEnlace int64
}

// duenoDeMarcas es una entrada del /ParentTree: de quién es un enlace, o cada marca de una
// hoja.
type duenoDeMarcas struct {
	clave int64
	dueno pdfObj
}

func (x *indiceEnHojas) nuevasEtiquetas(e *PDFEnsamblador, primera int) *etiquetasDeIndice {
	et := &etiquetasDeIndice{d: x.d, e: e, arbol: x.d.arbolDeEtiquetas()}
	raiz := x.d.estructura()
	ref, ok := x.d.catalogo()["StructTreeRoot"].(pdfRef)
	if raiz == nil || !ok {
		et.arbol = nil
		return et
	}
	et.padre, et.clave, et.toc = ref, x.d.siguienteClaveDeEtiquetas(et.arbol), pdfRef{Num: e.reservar()}
	if h := raiz.hijos[0].elemento; len(raiz.hijos) == 1 && h != nil && h.tipo == etDocumento && h.num != 0 {
		et.padre, raiz = pdfRef{Num: h.num}, h
	}
	paginas := x.d.paginaPorObjeto()
	for _, h := range raiz.hijos {
		if en, ok := paginas[h.primeraPagina()]; ok && en > primera {
			break
		}
		et.sitio++
	}
	return et
}

// primeraPagina es el objeto de la primera página donde hay algo suyo.
func (h hijoLeido) primeraPagina() int {
	if h.elemento == nil {
		return h.pagina
	}
	for _, x := range h.elemento.hijos {
		if n := x.primeraPagina(); n != 0 {
			return n
		}
	}
	return 0
}

func (et *etiquetasDeIndice) pagina(p PDFPagina) {
	et.hoja, et.duenos, et.claveDe = pdfRef{Num: p.num}, nil, et.clave
	et.clave++
}

// marca envuelve lo que se dibuja en una con número.
func (et *etiquetasDeIndice) marca(tipo pdfName, trazo string) string {
	if et.arbol == nil {
		return trazo
	}
	n := int64(len(et.duenos))
	et.duenos, et.abiertas = append(et.duenos, nil), append(et.abiertas, n)
	return "/" + string(tipo) + " <</MCID " + strconv.FormatInt(n, 10) + ">> BDC\n" + trazo + "EMC\n"
}

func (et *etiquetasDeIndice) adorno(trazo string) string {
	if et.arbol == nil {
		return trazo
	}
	return "/" + etArtefacto + " BMC\n" + trazo + "EMC\n"
}

func (et *etiquetasDeIndice) enlazado(anot pdfDict) pdfDict {
	if et.arbol != nil {
		et.deEnlace = et.clave
		et.clave++
		anot["StructParent"] = et.deEnlace
	}
	return anot
}

// cerrar escribe el elemento de las marcas abiertas y, si enlaza, el del enlace.
func (et *etiquetasDeIndice) cerrar(tipo pdfName, enlace int) {
	if et.arbol == nil {
		return
	}
	yo := pdfRef{Num: et.e.reservar()}
	elemento := pdfDict{"Type": pdfName("StructElem"), "S": tipo, "P": et.toc, "Pg": et.hoja}
	dueno := yo
	hijos := make(pdfArray, 0, len(et.abiertas)+1)
	for _, n := range et.abiertas {
		hijos = append(hijos, n)
	}
	if enlace != 0 {
		dueno = pdfRef{Num: et.e.reservar()}
		et.e.cuerpos[dueno.Num-1] = objetoSalida{valor: pdfDict{
			"Type": pdfName("StructElem"), "S": pdfName(etEnlace), "P": yo, "Pg": et.hoja,
			"K": append(hijos, pdfDict{"Type": pdfName("OBJR"), "Obj": pdfRef{Num: enlace}}),
		}}
		hijos = pdfArray{dueno}
		et.nums = append(et.nums, duenoDeMarcas{et.deEnlace, dueno})
	}
	elemento["K"] = hijos
	et.e.cuerpos[yo.Num-1] = objetoSalida{valor: elemento}
	for _, n := range et.abiertas {
		et.duenos[n] = dueno
	}
	et.hijos, et.abiertas = append(et.hijos, yo), nil
}

func (et *etiquetasDeIndice) enPagina(hoja pdfDict) {
	if et.arbol == nil {
		return
	}
	hoja["StructParents"], hoja["Tabs"] = et.claveDe, pdfName("S")
	et.nums = append(et.nums, duenoDeMarcas{et.claveDe, et.duenos})
}

// acabar cuelga el índice del árbol, delante de lo que hay en las páginas que le siguen.
func (et *etiquetasDeIndice) acabar(cambiados map[int]objetoSalida, marcado bool) {
	if et.arbol == nil {
		return
	}
	et.e.cuerpos[et.toc.Num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("StructElem"), "S": pdfName(etIndice), "P": et.padre, "K": et.hijos,
	}}
	raizRef, _ := et.d.catalogo()["StructTreeRoot"].(pdfRef)
	arbol := copiaLlana(et.arbol)
	var nums pdfArray
	et.d.recorrerArbol(arbol["ParentTree"], "Nums", func(clave, valor pdfObj) { nums = append(nums, clave, valor) })
	slices.SortFunc(et.nums, func(a, b duenoDeMarcas) int { return cmp.Compare(a.clave, b.clave) })
	for _, n := range et.nums {
		nums = append(nums, n.clave, n.dueno)
	}
	arbol["ParentTree"], arbol["ParentTreeNextKey"] = pdfDict{"Nums": nums}, et.clave
	colgar := func(dict pdfDict) {
		ks, esArray := et.d.resolver(dict["K"]).(pdfArray)
		if !esArray {
			ks = pdfArray{dict["K"]}
		}
		dict["K"] = slices.Insert(slices.Clone(ks), min(et.sitio, len(ks)), pdfObj(et.toc))
	}
	if et.padre == raizRef {
		colgar(arbol)
	} else {
		documento, _ := et.d.resolver(et.padre).(pdfDict)
		documento = copiaLlana(documento)
		colgar(documento)
		cambiados[et.padre.Num] = objetoSalida{valor: documento}
	}
	cambiados[raizRef.Num] = objetoSalida{valor: arbol}
	if marcado { // al cambiar unas hojas por otras en blanco deja de decirlo
		raiz, _ := et.d.trailer["Root"].(pdfRef)
		catalogo := copiaLlana(et.d.catalogo())
		catalogo["MarkInfo"] = pdfDict{"Marked": true}
		cambiados[raiz.Num] = objetoSalida{valor: catalogo}
	}
}
