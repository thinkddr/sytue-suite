// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Recomponer las páginas de un documento escaneado o para imprimir: intercalar los reversos,
// partir las dobles y poner varias en cada hoja. Las tres dejan EL MISMO documento
// (pdfreparto.go): sus marcadores, sus destinos y sus adjuntos siguen valiendo.

// IntercalarPDF alterna las páginas de `doc` y las de `otro`: una de cada. Lo que le sobra
// al más largo va detrás. Con `invertir`, `otro` va del final al principio, que es como
// salen los reversos al dar la vuelta al taco en un escáner sin dúplex.
func IntercalarPDF(doc, otro *PDFDoc, invertir bool) ([]byte, error) {
	if doc.NumPaginas() == 0 || otro.NumPaginas() == 0 {
		return nil, inputError("The document has no pages.")
	}
	e := NuevoEnsambladorPDF()
	e.base = doc
	e.prepararUnion([]*PDFDoc{doc, otro})
	e.reparto = repartoInsertar
	for i := range max(doc.NumPaginas(), otro.NumPaginas()) {
		if i < doc.NumPaginas() {
			if err := e.AnadirPagina(doc, i, 0); err != nil {
				return nil, err
			}
		}
		if i < otro.NumPaginas() {
			j := i
			if invertir {
				j = otro.NumPaginas() - 1 - i
			}
			if err := e.AnadirPagina(otro, j, 0); err != nil {
				return nil, err
			}
		}
	}
	return e.Bytes()
}

// CorteDePaginas es cómo se parte una página: en cuántas columnas y en cuántas filas.
type CorteDePaginas struct {
	Columnas, Filas int
	// Corte es por dónde se corta el lado que se parte en dos, de 0 a 1 de lo que mide COMO SE VE;
	// sin decirlo, por la mitad. En tres o más, los trozos son iguales.
	Corte float64
	// Derecha empieza por la derecha, como se lee en hebreo o en árabe.
	Derecha bool
}

const (
	// maxTrozosPorLado: con más, cada trozo de una hoja corriente mide menos de dos dedos.
	maxTrozosPorLado = 10
	// maxTrozosDePagina son las páginas que salen de las partidas, como mucho.
	maxTrozosDePagina = 10_000
)

// PartirPaginasPDF parte las páginas `elegidas`. Sin decirlas son todas, salvo al partir en dos a
// lo ancho, que son las apaisadas: es como salen de un escáner las de un libro. Cada trozo es la
// página entera con otra /CropBox: como al recortar, lo de fuera se esconde y no se borra.
func PartirPaginasPDF(doc *PDFDoc, elegidas []int, corte CorteDePaginas) ([]byte, error) {
	if min(corte.Columnas, corte.Filas) < 1 || max(corte.Columnas, corte.Filas) > maxTrozosPorLado || corte.Columnas*corte.Filas == 1 {
		return nil, inputError(fmt.Sprintf("A page is split into 1 to %d columns and rows, and at least two pieces.", maxTrozosPorLado))
	}
	dobles := corte.Columnas == 2 && corte.Filas == 1
	if len(elegidas) == 0 {
		for i := range doc.NumPaginas() {
			if p, err := doc.Pagina(i); err == nil && (!dobles || p.Ancho > p.Alto) {
				elegidas = append(elegidas, i)
			}
		}
	}
	if len(elegidas) == 0 {
		return nil, inputError("No page is wider than it is tall: give the pages to split.")
	}
	if len(elegidas)*corte.Columnas*corte.Filas > maxTrozosDePagina {
		return nil, inputError(fmt.Sprintf("Splitting these pages would give more than %d.", maxTrozosDePagina))
	}
	e := NuevoEnsambladorPDF()
	e.base = doc
	e.prepararUnion([]*PDFDoc{doc})
	e.reparto = repartoInsertar
	for i := range doc.NumPaginas() {
		if !slices.Contains(elegidas, i) {
			if err := e.AnadirPagina(doc, i, 0); err != nil {
				return nil, err
			}
			continue
		}
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		quedan := arrayResuelto(doc, p.dict["Annots"])
		trozos := corte.trozos(p)
		for k, caja := range trozos {
			suyas := quedan
			// Lo que no cae en ninguno se queda con el último.
			if k < len(trozos)-1 {
				suyas, quedan = doc.repartirAnotaciones(quedan, caja)
			}
			if err := e.anadirTrozo(doc, i, caja, suyas, k == 0); err != nil {
				return nil, err
			}
		}
	}
	return e.Bytes()
}

// trozos son los de una página, de izquierda a derecha y de arriba abajo, en su espacio: en una
// girada, el ancho que se ve es el alto del papel.
func (c CorteDePaginas) trozos(p PDFPagina) [][4]float64 {
	por := func(i, n int) float64 {
		if n == 2 && i == 1 {
			return cmp.Or(c.Corte, 0.5)
		}
		return float64(i) / float64(n)
	}
	out := make([][4]float64, 0, c.Columnas*c.Filas)
	for f := range c.Filas {
		for k := range c.Columnas {
			if c.Derecha {
				k = c.Columnas - 1 - k
			}
			out = append(out, parteQueSeVe(p, por(k, c.Columnas), por(f, c.Filas), por(k+1, c.Columnas), por(f+1, c.Filas)))
		}
	}
	return out
}

// parteQueSeVe pasa al espacio de la página una parte de lo que se ve: de x0 a x1 desde la izquierda
// y de y0 a y1 desde arriba, de 0 a 1.
func parteQueSeVe(p PDFPagina, x0, y0, x1, y1 float64) [4]float64 {
	c := p.Caja
	x := func(f float64) float64 { return c[0] + f*(c[2]-c[0]) }
	y := func(f float64) float64 { return c[1] + f*(c[3]-c[1]) }
	switch p.Rotacion {
	case 90:
		return [4]float64{x(y0), y(x0), x(y1), y(x1)}
	case 180:
		return [4]float64{x(1 - x1), y(y0), x(1 - x0), y(y1)}
	case 270:
		return [4]float64{x(1 - y1), y(1 - x1), x(1 - y0), y(1 - x0)}
	}
	return [4]float64{x(x0), y(1 - y1), x(x1), y(1 - y0)}
}

// anadirTrozo añade la página `i` recortada a `caja`, con sus anotaciones.
func (e *PDFEnsamblador) anadirTrozo(doc *PDFDoc, i int, caja [4]float64, anots pdfArray, primera bool) error {
	if err := e.anadirPagina(doc, i, 0, opcionesPagina{annots: anots}); err != nil {
		return err
	}
	pp := e.ultimaPendiente()
	pp.dict["CropBox"] = pdfArray{caja[0], caja[1], caja[2], caja[3]}
	if !primera {
		// Las etiquetas de accesibilidad hablan de la primera: con las dos, un lector de
		// pantalla leería la página dos veces.
		delete(pp.dict, "StructParents")
		// Y sus notas dicen en qué página están.
		for _, a := range e.arrayDeSalida(pp.dict["Annots"]) {
			if dict, ok := e.deSalida(a).(pdfDict); ok && dict["P"] != nil {
				dict["P"] = pdfRef{Num: pp.num}
			}
		}
	}
	e.reserializarPendiente(pp)
	return nil
}

// repartirAnotaciones separa las de una página según caigan dentro de `caja` o fuera. Una
// respuesta y una ventana de texto van con su nota, estén donde estén dibujadas.
func (d *PDFDoc) repartirAnotaciones(anots pdfArray, caja [4]float64) (dentro, fuera pdfArray) {
	// Vacías y no nil: nil en opcionesPagina es «déjalas como están».
	dentro, fuera = pdfArray{}, pdfArray{}
	for _, a := range anots {
		dict, ok := d.resolver(a).(pdfDict)
		if !ok {
			continue
		}
		for range 32 {
			de, hay := d.resolver(dict["IRT"]).(pdfDict)
			if sub, _ := d.resolver(dict["Subtype"]).(pdfName); !hay && sub == "Popup" {
				de, hay = d.resolver(dict["Parent"]).(pdfDict)
			}
			if !hay {
				break
			}
			dict = de
		}
		r, _ := d.cajaOrdenada(dict["Rect"])
		x, y := (r[0]+r[2])/2, (r[1]+r[3])/2
		if x >= caja[0] && x < caja[2] && y >= caja[1] && y < caja[3] {
			dentro = append(dentro, a)
		} else {
			fuera = append(fuera, a)
		}
	}
	return dentro, fuera
}

// VariasPorHojaPDF pone `porHoja` páginas en cada hoja, de izquierda a derecha y de arriba
// abajo. La hoja es la primera página, tumbada si así salen más grandes.
func VariasPorHojaPDF(doc *PDFDoc, elegidas []int, porHoja int, ver QueSeImprime) ([]byte, error) {
	switch porHoja {
	case 2, 4, 6, 8, 9, 16:
	default:
		return nil, inputError("The pages per sheet must be 2, 4, 6, 8, 9 or 16.")
	}
	var grupos [][]int
	for grupo := range slices.Chunk(todasSiNada(doc, elegidas), porHoja) {
		grupos = append(grupos, grupo)
	}
	return enCuadricula(doc, grupos, porHoja, false, ver)
}

// FolletoPDF ordena las páginas para imprimir a doble cara, doblar por la mitad y grapar por
// el lomo. Un folleto tiene un múltiplo de cuatro páginas: las que faltan van en blanco al
// final.
func FolletoPDF(doc *PDFDoc, elegidas []int, ver QueSeImprime) ([]byte, error) {
	elegidas = slices.Clone(todasSiNada(doc, elegidas))
	for len(elegidas)%4 != 0 {
		elegidas = append(elegidas, -1)
	}
	n := len(elegidas)
	var grupos [][]int
	for k := 0; k < n/2; k += 2 {
		grupos = append(grupos,
			[]int{elegidas[n-1-k], elegidas[k]},
			[]int{elegidas[k+1], elegidas[n-2-k]})
	}
	return enCuadricula(doc, grupos, 2, true, ver)
}

func todasSiNada(doc *PDFDoc, elegidas []int) []int {
	if len(elegidas) > 0 {
		return elegidas
	}
	todas := make([]int, doc.NumPaginas())
	for i := range todas {
		todas[i] = i
	}
	return todas
}

// enCuadricula pone cada grupo de páginas en una hoja, en casillas iguales; -1 es un hueco.
func enCuadricula(doc *PDFDoc, grupos [][]int, porHoja int, folleto bool, ver QueSeImprime) ([]byte, error) {
	if doc.NumPaginas() == 0 {
		return nil, inputError("The document has no pages.")
	}
	papel, columnas, filas := hojaQueMejorCabe(doc.paginas[max(primeraDe(grupos), 0)], porHoja, folleto)
	ancho, alto := papel[0]/float64(columnas), papel[1]/float64(filas)
	hojas := make([]hojaCompuesta, len(grupos))
	for h, grupo := range grupos {
		hojas[h] = hojaCompuesta{papel: papel, rotulo: grupo[0]} // se rotula como su primera página
		if folleto {
			hojas[h].rotulo = -1
		}
		for k, i := range grupo {
			if i < 0 {
				continue
			}
			x, y := float64(k%columnas)*ancho, papel[1]-float64(k/columnas+1)*alto
			hojas[h].piezas = append(hojas[h].piezas, piezaDeHoja{pagina: i, m: encajarPagina(doc.paginas[i], x, y, ancho, alto)})
		}
	}
	return ponerEnHojas(doc, hojas, ver, nil)
}

// hojaCompuesta es una hoja con páginas del documento dibujadas dentro.
type hojaCompuesta struct {
	papel  [2]float64
	piezas []piezaDeHoja
	// rotulo es la página cuyo rótulo lleva la hoja, o -1.
	rotulo int
	// encima son los operadores de lo que se dibuja sobre las páginas.
	encima string
}

type piezaDeHoja struct {
	pagina int
	m      matriz
	// ventana recorta lo que se ve de la página; a cero, se ve entera.
	ventana [4]float64
}

// ponerEnHojas dibuja cada página como un formulario dentro de sus hojas. Los comentarios y
// los campos se funden con el dibujo —en una hoja con cuatro páginas ya no tienen dónde
// editarse— y los enlaces, los marcadores y los destinos siguen llevando a donde está su
// página. Lo que NO viaja son las etiquetas de accesibilidad: la interfaz lo dice antes.
// `letras`, si lo hay, son las de lo que las hojas llevan encima.
func ponerEnHojas(doc *PDFDoc, hojas []hojaCompuesta, ver QueSeImprime, letras *letrero) ([]byte, error) {
	doc, err := aplanarLoQueSeImprime(doc, ver)
	if err != nil {
		return nil, err
	}
	e := NuevoEnsambladorPDF()
	e.base, e.reparto = doc, repartoReemplazar
	e.union = map[*PDFDoc]ajusteDeUnion{doc: {claves: -1}}
	e.extrasCatalogo = pdfDict{"AcroForm": pdfNull{}}
	e.sustituidas = map[int]bool{}
	nums := make([]int, len(hojas))
	for h, hoja := range hojas {
		nums[h] = e.reservar()
		for _, pieza := range hoja.piezas {
			i := pieza.pagina
			if e.sustituidas[i] {
				continue
			}
			e.sustituidas[i] = true
			if num := doc.paginas[i].num; num != 0 {
				e.copiados[origenObj{doc, num}] = nums[h]
			}
		}
	}
	formas, fuentes := map[int]int{}, pdfDict{}
	if letras != nil {
		if fuentes, err = letras.fuentes(e); err != nil {
			return nil, err
		}
	}
	for h, hoja := range hojas {
		dibujos, enlaces := pdfDict{}, pdfArray{}
		var trazo strings.Builder
		for _, pieza := range hoja.piezas {
			i := pieza.pagina
			p := doc.paginas[i]
			if formas[i] == 0 {
				if formas[i], err = e.paginaComoFormulario(doc, p); err != nil {
					return nil, err
				}
			}
			nombre := pdfName(fmt.Sprintf("P%d", i+1))
			dibujos[nombre] = pdfRef{Num: formas[i]}
			trazo.WriteString("q ")
			if v := pieza.ventana; v != [4]float64{} {
				trazo.WriteString(rectanguloPDF(v) + " W n ")
			}
			trazo.WriteString(matrizCM(pieza.m) + " /" + string(nombre) + " Do Q\n")
			enlaces = append(enlaces, e.enlacesEnLaHoja(doc, p, pieza.m, nums[h])...)
		}
		trazo.WriteString(hoja.encima)
		recursos := pdfDict{"XObject": dibujos}
		if len(fuentes) > 0 {
			recursos["Font"] = fuentes
		}
		flujo := e.reservar()
		e.cuerpos[flujo-1] = objetoSalida{valor: pdfDict{}, flujo: []byte(trazo.String()), esFlujo: true}
		dict := pdfDict{
			"Type": pdfName("Page"), "MediaBox": pdfArray{0.0, 0.0, hoja.papel[0], hoja.papel[1]},
			"Resources": recursos, "Contents": pdfRef{Num: flujo},
		}
		if len(enlaces) > 0 {
			dict["Annots"] = enlaces
		}
		pp := paginaPendiente{num: nums[h], dict: dict, sustituye: hoja.rotulo + 1}
		e.paginas = append(e.paginas, nums[h])
		e.pendientes = append(e.pendientes, pp)
		e.cuerpos[nums[h]-1] = objetoSalida{valor: dict}
	}
	return e.Bytes()
}

func primeraDe(grupos [][]int) int {
	primera := -1
	for _, grupo := range grupos {
		for _, i := range grupo {
			if i >= 0 && (primera < 0 || i < primera) {
				primera = i
			}
		}
	}
	return primera
}

// medidaVista es el tamaño de lo que se ve de la página, en el espacio del papel.
func medidaVista(p PDFPagina) (ancho, alto float64) {
	ancho, alto = p.Caja[2]-p.Caja[0], p.Caja[3]-p.Caja[1]
	if p.Rotacion%180 != 0 {
		ancho, alto = alto, ancho
	}
	return max(ancho, 1), max(alto, 1)
}

// hojaQueMejorCabe elige, para `n` páginas como `p`, la hoja —de pie o tumbada— y la
// cuadrícula en que salen más grandes. Un folleto son siempre dos columnas.
func hojaQueMejorCabe(p PDFPagina, n int, folleto bool) (papel [2]float64, columnas, filas int) {
	ancho, alto := medidaVista(p)
	mejor := 0.0
	for _, hoja := range [][2]float64{{ancho, alto}, {alto, ancho}} {
		for c := n; c > 0; c-- {
			if n%c != 0 || (folleto && c != 2) {
				continue
			}
			f := n / c
			if escala := min(hoja[0]/float64(c)/ancho, hoja[1]/float64(f)/alto); escala > mejor {
				mejor, papel, columnas, filas = escala, hoja, c, f
			}
		}
	}
	return papel, columnas, filas
}

// encajarPagina es la matriz que pone lo que se ve de la página, derecho y centrado, en una
// casilla de la hoja con la esquina de abajo en (x, y).
func encajarPagina(p PDFPagina, x, y, ancho, alto float64) matriz {
	w, h := medidaVista(p)
	s := min(ancho/w, alto/h)
	// matrizBase deja la Y hacia abajo, como en pantalla: se le da la vuelta.
	return matrizBase(p).por(matriz{1, 0, 0, -1, 0, h}).
		por(matriz{s, 0, 0, s, x + (ancho-w*s)/2, y + (alto-h*s)/2})
}

// paginaComoFormulario copia el contenido de la página en un XObject y devuelve su número.
func (e *PDFEnsamblador) paginaComoFormulario(doc *PDFDoc, p PDFPagina) (int, error) {
	contenido, err := doc.contenidoParaPintar(p)
	if err != nil {
		return 0, err
	}
	num := e.reservar()
	dict := pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"),
		"BBox":   pdfArray{p.Caja[0], p.Caja[1], p.Caja[2], p.Caja[3]},
		"Filter": pdfName("FlateDecode"),
	}
	for _, k := range []pdfName{"Resources", "Group"} {
		if v, hay := p.dict[k]; hay {
			dict[k] = e.copiarValor(doc, v)
		}
	}
	e.cuerpos[num-1] = objetoSalida{valor: dict, flujo: comprimirFlate(contenido), esFlujo: true}
	return num, nil
}

// enlacesEnLaHoja copia los enlaces de la página llevados al sitio donde se ha dibujado.
//
// ponytail: un enlace que decía a qué ALTURA de la página ir lleva a su hoja, y la altura
// es la de la página suelta. Para afinarla habría que reescribir cada destino.
func (e *PDFEnsamblador) enlacesEnLaHoja(doc *PDFDoc, p PDFPagina, m matriz, hoja int) pdfArray {
	var out pdfArray
	anots, _ := doc.resolver(p.dict["Annots"]).(pdfArray)
	for _, a := range anots {
		dict, _ := doc.resolver(a).(pdfDict)
		if sub, _ := doc.resolver(dict["Subtype"]).(pdfName); sub != "Link" {
			continue
		}
		r, ok := doc.cajaOrdenada(dict["Rect"])
		copia, esDict := e.copiarValor(doc, dict).(pdfDict)
		if !ok || !esDict {
			continue
		}
		x0, y0 := puntoEn(m, r[0], r[1])
		x1, y1 := puntoEn(m, r[2], r[3])
		copia["Rect"] = pdfArray{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)}
		copia["P"] = pdfRef{Num: hoja}
		delete(copia, "QuadPoints")
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: copia}
		out = append(out, pdfRef{Num: num})
	}
	return out
}
