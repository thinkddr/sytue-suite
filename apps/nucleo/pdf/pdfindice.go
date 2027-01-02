// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// El índice del documento: los marcadores de `/Outlines` (§12.3.3).
//
// Es lo primero que tiene cualquier lector de PDF y lo que hace utilizable un
// informe de doscientas páginas o una norma con cien artículos. Sin él solo
// queda la barra de miniaturas, que sirve para hojear pero no para ir a «el
// anexo III».
//
// Lo que cuesta de verdad no es recorrer el árbol —es una lista doblemente
// enlazada por /First, /Next— sino AVERIGUAR A QUÉ PÁGINA VA cada entrada: el
// destino puede estar escrito de cuatro formas distintas y las tres indirectas
// pasan por tablas que viven en otra parte del documento.
package pdf

import (
	"fmt"
	"slices"
)

// Marcador es una entrada del índice, ya aplanada con su nivel.
//
// Se entrega en una lista plana y no en un árbol porque es lo que la interfaz
// pinta —una fila con sangría por nivel— y porque un árbol en JSON obliga a
// quien lo consume a recorrerlo para lo mismo.
type Marcador struct {
	Titulo string `json:"titulo"`
	// Pagina es 0-based; -1 si el destino no se pudo resolver. La entrada se
	// entrega IGUAL: un marcador que no navega sigue diciendo qué hay en el
	// documento, y esconderlo dejaría un índice con huecos sin explicación.
	Pagina int `json:"pagina"`
	// Nivel de sangría, 0 para los de primer nivel.
	Nivel int `json:"nivel"`
	// Abierto es lo que el documento pide: si sus hijos se ven al abrir.
	Abierto bool `json:"abierto,omitempty"`
	// Altura es a cuántos puntos del borde de arriba de la página lleva, con la página como
	// se ve; nil si no lo dice.
	Altura *float64 `json:"altura,omitempty"`
	// Nombrado es el ID del destino con nombre por el que lleva, si lo hace por uno.
	Nombrado IDDeDestino `json:"nombrado,omitempty"`
	// Color es el de su título, «#rrggbb»; vacío es el de siempre, el negro.
	Color   string `json:"color,omitempty"`
	Negrita bool   `json:"negrita,omitempty"`
	Cursiva bool   `json:"cursiva,omitempty"`
	// Web es la dirección a la que lleva, si es a una y se puede abrir sin riesgo.
	Web string `json:"web,omitempty"`
	// Hace es la acción que lleva cuando no es ir a un sitio del documento ni a una de esas
	// direcciones: «Launch», «GoToR», «JavaScript»…
	Hace string `json:"hace,omitempty"`
	// Era es cuál es de los que tiene el documento, desde 1; 0 si es nuevo. Al guardar, lo que
	// no se le ha cambiado se queda como estaba: el encaje de la página, la acción o lo que
	// señala de las etiquetas.
	Era int `json:"era,omitempty"`
}

// maxMarcadores corta un índice absurdo. Los de los códigos legales pasan de dos mil.
const (
	maxMarcadores      = 10_000
	maxNivelDeMarcador = 32
	marcadorEnCursiva  = 1 // los bits de /F (§12.3.3, tabla 152)
	marcadorEnNegrita  = 2
)

// maxProfundidadIndice acota el anidamiento. Ocho niveles son «Parte > Título >
// Capítulo > Sección > Artículo > Apartado > Párrafo > inciso»: más que
// cualquier norma real.
const maxProfundidadIndice = 8

// IndiceDelDocumento devuelve los marcadores en el orden en que se leen.
//
// Vacío si el documento no tiene índice, que es lo normal en un escaneo o en un
// PDF generado por una impresora virtual.
func (d *PDFDoc) IndiceDelDocumento() []Marcador {
	var out []Marcador
	// El índice de páginas se construye UNA vez: resolver el destino de cada
	// marcador por su cuenta obligaría a recorrer el árbol de páginas por
	// entrada, que en un documento con índice largo es cuadrático.
	var porObjeto map[int]int
	d.recorrerMarcadores(func(nodo pdfDict, nivel int) {
		if porObjeto == nil {
			porObjeto = d.paginaPorObjeto()
		}
		m := d.marcadorDe(nodo, porObjeto)
		m.Nivel, m.Era = nivel, len(out)+1
		out = append(out, m)
	})
	return out
}

// PaginasDeMarcadores devuelve las páginas (0-based, ordenadas y sin duplicados) cubiertas por
// los marcadores elegidos por su índice (0-based en preorden, el mismo orden de IndiceDelDocumento).
// Cada marcador abarca desde su página (o la del primer descendiente con destino) hasta la página
// anterior al siguiente marcador hermano o de nivel superior (o el final del documento).
func PaginasDeMarcadores(doc *PDFDoc, indices []int) ([]int, error) {
	if doc == nil {
		return nil, inputError("The PDF is missing.")
	}
	return PaginasDeMarcadoresEnIndice(doc.IndiceDelDocumento(), doc.Vista().NumPaginas(), indices)
}

// PaginasDeMarcadoresEnIndice calcula las páginas (0-based, ordenadas y sin duplicados) cubiertas
// por los marcadores de `indices` sobre un índice plano en preorden y un total de páginas dados.
func PaginasDeMarcadoresEnIndice(marcadores []Marcador, totalPaginas int, indices []int) ([]int, error) {
	if len(indices) == 0 {
		return nil, inputError("Choose at least one bookmark.")
	}
	if len(marcadores) == 0 {
		return nil, inputError("This document has no bookmarks.")
	}
	if totalPaginas <= 0 {
		return nil, inputError("This document has no pages.")
	}
	elegidas := map[int]bool{}
	for _, idx := range indices {
		if idx < 0 || idx >= len(marcadores) {
			return nil, inputError(fmt.Sprintf("Bookmark %d does not exist.", idx+1))
		}
		inicio, fin, ok := rangoDeMarcador(marcadores, totalPaginas, idx)
		if !ok {
			continue
		}
		for p := inicio; p <= fin; p++ {
			elegidas[p] = true
		}
	}
	if len(elegidas) == 0 {
		return nil, inputError("The selected bookmarks do not point to any page.")
	}
	out := make([]int, 0, len(elegidas))
	for p := range elegidas {
		out = append(out, p)
	}
	slices.Sort(out)
	return out, nil
}

// rangoDeMarcador devuelve el tramo [inicio, fin] (0-based, ambos incluidos) del marcador idx.
func rangoDeMarcador(marcadores []Marcador, totalPaginas, idx int) (inicio, fin int, ok bool) {
	valido := func(p int) bool { return p >= 0 && p < totalPaginas }
	nivel := marcadores[idx].Nivel
	// Donde acaba el subárbol del marcador idx (primer hermano o ancestro siguiente).
	trasSubarbol := idx + 1
	for trasSubarbol < len(marcadores) && marcadores[trasSubarbol].Nivel > nivel {
		trasSubarbol++
	}
	inicio = -1
	maxDesc := -1
	if valido(marcadores[idx].Pagina) {
		inicio = marcadores[idx].Pagina
		maxDesc = inicio
	}
	for d := idx + 1; d < trasSubarbol; d++ {
		if p := marcadores[d].Pagina; valido(p) {
			if inicio < 0 {
				inicio = p
			}
			if p > maxDesc {
				maxDesc = p
			}
		}
	}
	if inicio < 0 {
		return 0, 0, false
	}
	// Primer marcador posterior al subárbol con destino válido: fija el corte.
	fin = totalPaginas - 1
	for k := trasSubarbol; k < len(marcadores); k++ {
		if p := marcadores[k].Pagina; valido(p) {
			fin = max(inicio, p-1)
			break
		}
	}
	if maxDesc > fin {
		fin = maxDesc
	}
	return inicio, fin, true
}

// marcadorDe lee uno, sin decir en qué nivel está.
func (d *PDFDoc) marcadorDe(nodo pdfDict, porObjeto map[int]int) Marcador {
	m := Marcador{Titulo: textoDelTitulo(d.resolver(nodo["Title"])), Color: d.colorDelMarcador(nodo)}
	dest := d.destinoDelNodo(nodo)
	m.Pagina, m.Altura = d.sitioDeDestino(dest, porObjeto)
	m.Nombrado = d.nombreDelDestino(dest)
	if dest == nil {
		m.Web, m.Hace = d.accionDelMarcador(nodo)
	}
	// /Count positivo = el documento quiere sus hijos a la vista.
	if n, ok := comoEntero(d.resolver(nodo["Count"])); ok && n > 0 {
		m.Abierto = true
	}
	if f, ok := comoEntero(d.resolver(nodo["F"])); ok {
		m.Cursiva, m.Negrita = f&marcadorEnCursiva != 0, f&marcadorEnNegrita != 0
	}
	return m
}

func (d *PDFDoc) colorDelMarcador(nodo pdfDict) string {
	c, _ := d.resolver(nodo["C"]).(pdfArray)
	if len(c) != 3 {
		return ""
	}
	color := colorHex([3]float64{comoReal(d.resolver(c[0])), comoReal(d.resolver(c[1])), comoReal(d.resolver(c[2]))})
	if color == "#000000" {
		return ""
	}
	return color
}

// accionDelMarcador es la dirección a la que lleva o, si no es una que se pueda abrir, qué
// clase de acción es.
func (d *PDFDoc) accionDelMarcador(nodo pdfDict) (web, hace string) {
	accion, _ := d.resolver(nodo["A"]).(pdfDict)
	s, _ := d.resolver(accion["S"]).(pdfName)
	if s == "URI" {
		if u, ok := d.resolver(accion["URI"]).(pdfString); ok {
			if segura, ok := urlSegura(string(u)); ok {
				return segura, ""
			}
		}
	}
	return "", string(s)
}

// recorrerMarcadores da los marcadores y su nivel, en el orden en que se leen.
// Dice si los ha dado todos.
//
// Recorre REFERENCIAS y no diccionarios ya resueltos: `vistos` guarda números de
// objeto, que es lo único con lo que se puede cortar un ciclo —un `pdfDict` es
// un map de Go y los maps no son comparables, así que no valen como clave—. Un
// /Next que apunta hacia atrás es un documento roto que existe, y sin esto
// cuelga el servicio en vez de dar un índice raro.
func (d *PDFDoc) recorrerMarcadores(dar func(nodo pdfDict, nivel int)) bool {
	arbol, _ := d.resolver(d.catalogo()["Outlines"]).(pdfDict)
	vistos, dados, todos := map[int]bool{}, 0, true
	var bajar func(ref pdfObj, nivel int)
	bajar = func(ref pdfObj, nivel int) {
		for ref != nil {
			num := numDeRef(ref)
			nodo, ok := d.resolver(ref).(pdfDict)
			if !ok || num > 0 && vistos[num] {
				return
			}
			if nivel >= maxNivelDeMarcador || dados >= maxMarcadores {
				todos = false
				return
			}
			vistos[num] = true
			dar(nodo, nivel)
			dados++
			bajar(nodo["First"], nivel+1)
			ref = nodo["Next"]
		}
	}
	bajar(arbol["First"], 0)
	return todos
}

// textoDelTitulo decodifica el /Title, que viaja como cadena de texto del PDF
// (UTF-16 con BOM o PDFDocEncoding).
func textoDelTitulo(o pdfObj) string {
	s, ok := o.(pdfString)
	if !ok {
		return ""
	}
	return decodificarTextoPDF(s)
}

// destinoDelNodo es adónde lleva un marcador o un enlace dentro del documento; nil si a
// ninguna parte. Las cuatro formas que permite la especificación, y las tres últimas pasan
// por tablas de otra parte del documento:
//
//	/Dest [3 0 R /Fit]     el array directo — la fácil
//	/Dest (nombre)         cadena, se busca en /Dests del catálogo (PDF 1.1)
//	/Dest /nombre          nombre, misma tabla
//	/A << /S /GoTo /D … >> una ACCIÓN, y su /D es cualquiera de las tres de arriba
//
// Un lector que solo entienda la primera deja sin navegar la mitad de los
// índices que genera Word, que usa nombres.
func (d *PDFDoc) destinoDelNodo(nodo pdfDict) pdfObj {
	if dest := nodo["Dest"]; dest != nil {
		return dest
	}
	accion, _ := d.resolver(nodo["A"]).(pdfDict)
	if s, _ := d.resolver(accion["S"]).(pdfName); s == "GoTo" {
		return accion["D"]
	}
	return nil
}

// maxSaltosDestino corta una cadena de nombres que se apuntan entre sí.
const maxSaltosDestino = 4

func (d *PDFDoc) paginaDeDestino(dest pdfObj, porObjeto map[int]int) int {
	pagina, _ := d.sitioDeDestino(dest, porObjeto)
	return pagina
}

func (d *PDFDoc) sitioDeDestino(dest pdfObj, porObjeto map[int]int) (pagina int, altura *float64) {
	v := d.destinoResuelto(dest, 0)
	if len(v) == 0 {
		return -1, nil
	}
	// El primer elemento es la página: una referencia normalmente, o un
	// ÍNDICE de página en los destinos remotos (que aquí no aplican, pero un
	// generador despistado los escribe igual).
	pagina = -1
	switch p := v[0].(type) {
	case pdfRef:
		if n, ok := porObjeto[p.Num]; ok {
			pagina = n
		}
	default:
		if n, ok := comoInt(v[0]); ok && n >= 0 && n < d.NumPaginas() {
			pagina = n
		}
	}
	if pagina < 0 {
		return -1, nil
	}
	return pagina, d.alturaDeDestino(d.paginas[pagina], v)
}

// destinoResuelto es el array de un destino, esté escrito como esté; nil si no lleva a
// ninguna parte.
func (d *PDFDoc) destinoResuelto(dest pdfObj, salto int) pdfArray {
	if salto > maxSaltosDestino {
		return nil
	}
	switch v := dest.(type) {
	case pdfRef:
		return d.destinoResuelto(d.resolver(v), salto+1)
	case pdfArray:
		return v
	case pdfName:
		return d.destinoResuelto(d.destinoConNombre(string(v)), salto+1)
	case pdfString:
		return d.destinoResuelto(d.destinoConNombre(string(v)), salto+1)
	}
	return nil
}

// alturaDeDestino es a cuánto del borde de arriba de la página, como se ve, lleva.
func (d *PDFDoc) alturaDeDestino(p PDFPagina, dest pdfArray) *float64 {
	if len(dest) < 2 {
		return nil
	}
	deLado := p.Rotacion%180 != 0
	cual := 0
	switch modo, _ := d.resolver(dest[1]).(pdfName); {
	case modo == "XYZ" && deLado: // la que se ve de arriba abajo es la X
		cual = 2
	case modo == "XYZ":
		cual = 3
	case (modo == "FitH" || modo == "FitBH") && !deLado:
		cual = 2
	case modo == "FitR" && !deLado:
		cual = 5
	}
	if cual == 0 || cual >= len(dest) {
		return nil
	}
	v := d.resolver(dest[cual])
	if _, sinDecir := v.(pdfNull); v == nil || sinDecir {
		return nil
	}
	// Cada coordenada de la vista sale de una sola de la página: la otra da igual.
	_, y := puntoEn(matrizBase(p), comoReal(v), comoReal(v))
	y = min(max(y, 0), p.Alto)
	return &y
}

// destinoConNombre busca en las DOS tablas donde puede estar: el `/Dests` del
// catálogo (PDF 1.1, un diccionario llano) y el árbol de nombres
// `/Names /Dests` (PDF 1.2+, ordenado y por tramos). Un documento puede traer
// las dos, y Word escribe la segunda.
func (d *PDFDoc) destinoConNombre(nombre string) pdfObj {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if raiz == nil {
		return nil
	}
	if tabla, ok := d.resolver(raiz["Dests"]).(pdfDict); ok {
		if v, hay := tabla[pdfName(nombre)]; hay {
			return d.desenvolverDestino(v)
		}
	}
	nombres, _ := d.resolver(raiz["Names"]).(pdfDict)
	if nombres == nil {
		return nil
	}
	arbol, _ := d.resolver(nombres["Dests"]).(pdfDict)
	if arbol == nil {
		return nil
	}
	return d.desenvolverDestino(d.buscarEnArbolDeNombres(arbol, nombre, 0))
}

// desenvolverDestino acepta el destino tal cual o dentro de un diccionario con
// /D, que es como lo envuelve el árbol de nombres.
func (d *PDFDoc) desenvolverDestino(v pdfObj) pdfObj {
	if dict, ok := d.resolver(v).(pdfDict); ok {
		return dict["D"]
	}
	return v
}

// buscarEnArbolDeNombres recorre el árbol de §7.9.6: cada nodo tiene hojas
// (/Names, pares nombre-valor ORDENADOS) o hijos (/Kids con su rango /Limits).
//
// Se respeta el /Limits para no bajar por ramas que no pueden contenerlo: en un
// documento con miles de destinos, ignorarlo convierte cada búsqueda en un
// recorrido completo.
func (d *PDFDoc) buscarEnArbolDeNombres(nodo pdfDict, nombre string, prof int) pdfObj {
	if prof > maxProfundidadIndice {
		return nil
	}
	if lim, ok := d.resolver(nodo["Limits"]).(pdfArray); ok && len(lim) >= 2 {
		bajo := comoCadena(d.resolver(lim[0]))
		alto := comoCadena(d.resolver(lim[1]))
		if bajo != "" && nombre < bajo {
			return nil
		}
		if alto != "" && nombre > alto {
			return nil
		}
	}
	if pares, ok := d.resolver(nodo["Names"]).(pdfArray); ok {
		for i := 0; i+1 < len(pares); i += 2 {
			if comoCadena(d.resolver(pares[i])) == nombre {
				return pares[i+1]
			}
		}
	}
	hijos, _ := d.resolver(nodo["Kids"]).(pdfArray)
	for _, k := range hijos {
		hijo, ok := d.resolver(k).(pdfDict)
		if !ok {
			continue
		}
		if v := d.buscarEnArbolDeNombres(hijo, nombre, prof+1); v != nil {
			return v
		}
	}
	return nil
}

// paginaPorObjeto mapea el número de objeto de cada página a su índice.
func (d *PDFDoc) paginaPorObjeto() map[int]int {
	out := make(map[int]int, len(d.paginas))
	for i, p := range d.paginas {
		if p.num != 0 {
			out[p.num] = i
		}
	}
	return out
}

// comoCadena saca el texto de un valor que puede venir como cadena o como
// nombre. Los destinos con nombre usan las dos formas según la versión del PDF.
func comoCadena(o pdfObj) string {
	switch v := o.(type) {
	case pdfString:
		return string(v)
	case pdfName:
		return string(v)
	default:
		return ""
	}
}
