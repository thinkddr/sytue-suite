// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Escribir el índice del documento.
//
// Leerlo ya se hacía (`pdfindice.go`); esto es la otra mitad y es lo que
// convierte un PDF ajeno en algo navegable: un escaneo de doscientas páginas o
// un informe exportado de una impresora virtual no traen marcadores, y ponerlos
// es la diferencia entre hojear y consultar.
//
// La lista entra PLANA, con el nivel de cada entrada —es como la enseña la
// interfaz—, y aquí se reconstruye el árbol doblemente enlazado que pide la
// especificación: /First, /Last, /Next, /Prev, /Parent y /Count en cada nodo.
// Equivocarse en uno solo de esos enlaces da un índice que un lector recorre a
// medias, sin ningún error.
package pdf

import (
	"fmt"
	"maps"
	"math"
)

// ErrIndiceDemasiadoLargo: no se han leído todos los marcadores que tiene.
var ErrIndiceDemasiadoLargo = &OperationFailure{Status: 422, Code: "pdf_outline_too_long", Message: "The document has more bookmarks than can be changed here."}

// EscribirIndicePDF sustituye el índice del documento por el que se le pase.
//
// Una lista vacía QUITA el índice: es la forma de deshacerse del que trae un
// documento mal generado, y no tiene otra vía.
//
// Va por anexo, como el resto: poner un índice no puede tirar una firma.
func EscribirIndicePDF(doc *PDFDoc, marcadores []Marcador) ([]byte, error) {
	if doc == nil || len(doc.buf) == 0 {
		return nil, fmt.Errorf("%w: no hay fichero de partida", ErrNoIncremental)
	}
	if !doc.anexoCifrable() {
		return nil, fmt.Errorf("%w: está cifrado y no se tiene su clave", ErrNoIncremental)
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	if len(marcadores) > maxMarcadores {
		return nil, fmt.Errorf("pdf: demasiados marcadores (máximo %d)", maxMarcadores)
	}
	raizRef, ok := doc.trailer["Root"].(pdfRef)
	if !ok {
		return nil, fmt.Errorf("%w: el /Root no es una referencia", ErrNoIncremental)
	}
	raiz, ok := doc.resolver(raizRef).(pdfDict)
	if !ok {
		return nil, fmt.Errorf("%w: el catálogo no se pudo leer", ErrNoIncremental)
	}
	xrefAnterior, err := offsetDelUltimoXref(doc.buf)
	if err != nil {
		return nil, err
	}
	x := escritorDeIndice{d: doc, tablas: doc.tablasDeDestinos(), porObjeto: doc.paginaPorObjeto()}
	if !doc.recorrerMarcadores(func(nodo pdfDict, _ int) { x.tenia = append(x.tenia, nodo) }) {
		return nil, ErrIndiceDemasiadoLargo // guardar solo los que se dieron perdería los demás
	}
	limpios := x.validos(marcadores)

	siguiente := doc.maxObjeto() + 1
	reservar := func() int { n := siguiente; siguiente++; return n }
	nuevos := map[int]objetoSalida{}

	catalogo := copiaLlana(raiz)
	if len(limpios) == 0 {
		// Sin marcadores no se escribe un árbol vacío: se quita la clave, que es
		// lo que distingue «no tiene índice» de «tiene uno sin entradas» —un
		// lector enseña el panel vacío en el segundo caso—.
		delete(catalogo, "Outlines")
	} else {
		arbol, nodos, err := x.arbol(limpios, reservar)
		if err != nil {
			return nil, err
		}
		maps.Copy(nuevos, nodos)
		catalogo["Outlines"] = arbol
	}
	nuevos[raizRef.Num] = objetoSalida{valor: catalogo}

	return escribirAnexo(doc, nuevos, siguiente, raizRef, xrefAnterior, nil)
}

// escritorDeIndice lleva lo que hay que mirar del documento por cada marcador.
type escritorDeIndice struct {
	d         *PDFDoc
	tablas    tablasDeDestinos
	porObjeto map[int]int
	tenia     []pdfDict // los del documento, en el orden en que se leen
}

// elQueEra es el del documento, como está escrito y como se lee; nil si es nuevo.
func (x *escritorDeIndice) elQueEra(m Marcador) (pdfDict, Marcador) {
	if m.Era <= 0 || m.Era > len(x.tenia) {
		return nil, Marcador{}
	}
	suyo := x.tenia[m.Era-1]
	antes := x.d.marcadorDe(suyo, x.porObjeto)
	antes.Era = m.Era
	return suyo, antes
}

// validos limpia la lista de entrada.
func (x *escritorDeIndice) validos(ms []Marcador) []Marcador {
	out := make([]Marcador, 0, len(ms))
	for _, m := range ms {
		if _, antes := x.elQueEra(m); recortarMetadato(m.Titulo) == "" && (antes.Era == 0 || m.Titulo != antes.Titulo) {
			// Un marcador sin título es una fila en blanco en el panel: no se
			// escribe, pero tampoco tumba los demás. El que ya venía así se queda, que
			// puede llevar otros dentro.
			continue
		}
		nivel := min(max(m.Nivel, 0), maxNivelDeMarcador-1)
		// El primero no puede empezar sangrado: un hijo sin padre no tiene dónde
		// colgar, y la especificación no lo admite.
		if len(out) == 0 {
			nivel = 0
		} else if anterior := out[len(out)-1].Nivel; nivel > anterior+1 {
			// Saltarse un nivel («0 luego 2») deja un hueco imposible; se baja al
			// que sí existe en vez de rechazar la lista entera.
			nivel = anterior + 1
		}
		m.Nivel = nivel
		out = append(out, m)
	}
	return out
}

// ramaDeIndice es de quién cuelga un marcador y quién cuelga de él; -1, nadie.
type ramaDeIndice struct {
	padre, antes, despues, primero, ultimo int
	// seVen son los que quedan a la vista por debajo con él desplegado.
	seVen int
}

// ramasDeIndice pone los enlaces de una lista ya válida. La última rama es la raíz.
func ramasDeIndice(ms []Marcador) []ramaDeIndice {
	raiz := len(ms)
	ramas := make([]ramaDeIndice, raiz+1)
	ramas[raiz] = ramaDeIndice{padre: -1, antes: -1, despues: -1, primero: -1, ultimo: -1}
	camino := []int{raiz} // el último de cada nivel, que es de quien cuelga el siguiente
	for i, m := range ms {
		padre := camino[m.Nivel]
		camino = append(camino[:m.Nivel+1], i)
		ramas[i] = ramaDeIndice{padre: padre, antes: ramas[padre].ultimo, despues: -1, primero: -1, ultimo: -1}
		if antes := ramas[padre].ultimo; antes >= 0 {
			ramas[antes].despues = i
		} else {
			ramas[padre].primero = i
		}
		ramas[padre].ultimo = i
	}
	for i := raiz - 1; i >= 0; i-- { // los hijos van siempre detrás
		suma := 1
		if ms[i].Abierto {
			suma += ramas[i].seVen
		}
		ramas[ramas[i].padre].seVen += suma
	}
	return ramas
}

// arbol escribe un objeto por marcador y, el último, la raíz.
//
// /Count dice cuántos se ven por debajo; negativo, que están plegados.
func (x *escritorDeIndice) arbol(ms []Marcador, reservar func() int) (pdfRef, map[int]objetoSalida, error) {
	ramas := ramasDeIndice(ms)
	refs := make([]pdfRef, len(ramas))
	for i := range refs {
		refs[i] = pdfRef{Num: reservar()}
	}
	out := make(map[int]objetoSalida, len(ramas))
	for i, r := range ramas {
		dict := pdfDict{"Type": pdfName("Outlines"), "Count": int64(r.seVen)}
		if i < len(ms) {
			var err error
			if dict, err = x.nodo(ms[i]); err != nil {
				return pdfRef{}, nil, err
			}
			if r.seVen > 0 && ms[i].Abierto {
				dict["Count"] = int64(r.seVen)
			} else if r.seVen > 0 {
				dict["Count"] = int64(-r.seVen)
			}
		}
		for k, j := range map[pdfName]int{"Parent": r.padre, "Prev": r.antes, "Next": r.despues, "First": r.primero, "Last": r.ultimo} {
			if j >= 0 {
				dict[k] = refs[j]
			}
		}
		out[refs[i].Num] = objetoSalida{valor: dict}
	}
	return refs[len(ms)], out, nil
}

// nodo escribe uno, sin sus enlaces con los demás.
func (x *escritorDeIndice) nodo(m Marcador) (pdfDict, error) {
	suyo, antes := x.elQueEra(m)
	dict, err := comoSeEscribe(m, antes, suyo)
	if err != nil {
		return nil, err
	}
	if suyo != nil && m.Web == antes.Web && m.Pagina == antes.Pagina && mismaAltura(m.Altura, antes.Altura) {
		// Lleva adonde llevaba: se queda como estaba escrito, con su encaje, su acción y lo
		// que señala de las etiquetas.
		for _, k := range []pdfName{"Dest", "A", "SE"} {
			if v := suyo[k]; v != nil {
				dict[k] = v
			}
		}
		return dict, nil
	}
	if m.Web != "" {
		url, ok := direccionDeEnlace(m.Web)
		if !ok {
			return nil, ErrEnlaceImposible
		}
		dict["A"] = pdfDict{"S": pdfName("URI"), "URI": pdfString(url)}
		return dict, nil
	}
	if m.Pagina < 0 || m.Pagina >= x.d.NumPaginas() {
		return nil, fmt.Errorf("pdf: el marcador %q apunta a la página %d, que no existe", m.Titulo, m.Pagina+1)
	}
	dict["Dest"] = x.destino(m)
	return dict, nil
}

// comoSeEscribe es su título y cómo se ve. `suyo` es el que era, nil si es nuevo.
func comoSeEscribe(m, antes Marcador, suyo pdfDict) (pdfDict, error) {
	dict := pdfDict{}
	if t := suyo["Title"]; t != nil && m.Titulo == antes.Titulo {
		dict["Title"] = t // por largo que sea
	} else {
		dict["Title"] = cadenaUTF16(recortarMetadato(m.Titulo))
	}
	if m.Color == antes.Color {
		if c := suyo["C"]; c != nil {
			dict["C"] = c
		}
	} else if m.Color != "" {
		c, ok := colorDeHex(m.Color)
		if !ok {
			return nil, inputError(fmt.Sprintf("%q is not a color: use #rrggbb.", m.Color))
		}
		dict["C"] = pdfArray{c[0], c[1], c[2]}
	}
	var letra int64
	if m.Cursiva {
		letra |= marcadorEnCursiva
	}
	if m.Negrita {
		letra |= marcadorEnNegrita
	}
	if letra != 0 {
		dict["F"] = letra
	}
	return dict, nil
}

// destino va por su nombre si tenía uno que sigue llevando ahí, y si no, a su página.
func (x *escritorDeIndice) destino(m Marcador) pdfObj {
	if m.Nombrado != "" {
		dest := x.tablas.escrito(string(m.Nombrado))
		if pagina, altura := x.d.sitioDeDestino(dest, x.porObjeto); pagina == m.Pagina && mismaAltura(altura, m.Altura) {
			return dest
		}
	}
	return destinoA(x.d.paginas[m.Pagina], m.Altura)
}

func mismaAltura(a, b *float64) bool {
	return a == nil && b == nil || a != nil && b != nil && math.Abs(*a-*b) < 0.5
}

// destinoA lleva a la página, y a esa altura si se dice. /XYZ sin zoom deja el que haya: /Fit
// encajaría la página entera, un efecto que nadie pidió al pulsar un marcador.
func destinoA(p PDFPagina, altura *float64) pdfArray {
	var x, y pdfObj
	if altura != nil {
		vuelta, _ := matrizBase(p).inversa()
		izquierda, arriba := puntoEn(vuelta, 0, min(max(*altura, 0), p.Alto))
		y = arriba
		if p.Rotacion%180 != 0 { // de lado, la altura es la X
			x = izquierda
		}
	}
	return pdfArray{pdfRef{Num: p.num}, pdfName("XYZ"), x, y, nil}
}
