// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// OpcionesPoster dice cómo se reparte una página ampliada en varias hojas, para pegarlas.
type OpcionesPoster struct {
	// Paginas son las que se amplían; vacío, todas.
	Paginas []int
	// Escala es de 1 a 1: 2 es el doble de ancho y el doble de alto.
	Escala float64
	// Papel es la hoja en puntos, de pie o tumbada como salgan menos; a cero, la de la página.
	Papel [2]float64
	// Solape, en puntos, es lo que se repite en dos hojas vecinas.
	Solape float64
	// Marcas pone las de corte: por ellas, las hojas casan sin que sobre ni falte nada.
	Marcas bool
	// Rotulo se escribe al pie de cada hoja, con {pagina}, {fila} y {columna}.
	Rotulo string
	// Ver es lo que sale además de la página.
	Ver QueSeImprime
}

const (
	// margenPoster es el de cada hoja: casi ninguna impresora llega al borde, y ahí van las
	// marcas y el rótulo.
	margenPoster = 18.0
	topePoster   = 1000 // hojas
)

// CuadriculaDePoster es cuántas columnas y filas hacen falta y si la hoja va tumbada, para una
// página que mide eso como se ve.
func CuadriculaDePoster(ancho, alto float64, o OpcionesPoster) (columnas, filas int, papel [2]float64) {
	if papel = o.Papel; papel[0] == 0 {
		papel = [2]float64{ancho, alto}
	}
	cuantas := func(mide, hoja float64) int {
		avanza := hoja - 2*margenPoster - o.Solape
		if avanza <= 0 {
			return topePoster + 1 // no queda sitio para la página
		}
		// Con una pizca de menos: lo que cabe justo no pide otra hoja.
		return max(1, int(math.Ceil((mide*o.Escala-o.Solape)/avanza-1e-6)))
	}
	columnas, filas = cuantas(ancho, papel[0]), cuantas(alto, papel[1])
	if c, f := cuantas(ancho, papel[1]), cuantas(alto, papel[0]); c*f < columnas*filas {
		columnas, filas, papel = c, f, [2]float64{papel[1], papel[0]}
	}
	return columnas, filas, papel
}

// PosterPDF reparte cada página elegida en las hojas que haga falta, de izquierda a derecha y
// de arriba abajo, y la primera empieza en la esquina.
func PosterPDF(doc *PDFDoc, o OpcionesPoster) ([]byte, error) {
	var hojas []hojaCompuesta
	letras := nuevoLetrero()
	rotulos := doc.Rotulos()
	for _, i := range todasSiNada(doc, o.Paginas) {
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		ancho, alto := medidaVista(p)
		columnas, filas, papel := CuadriculaDePoster(ancho, alto, o)
		if len(hojas)+columnas*filas > topePoster {
			return nil, &OperationFailure{Status: 400, Code: "pdf_poster_too_big", Message: fmt.Sprintf("The poster would take more than %d sheets.", topePoster)}
		}
		ancho, alto = ancho*o.Escala, alto*o.Escala
		util := [2]float64{papel[0] - 2*margenPoster, papel[1] - 2*margenPoster}
		for f := range filas {
			for c := range columnas {
				// Dónde cae en esta hoja la esquina de arriba a la izquierda del póster.
				x := margenPoster - float64(c)*(util[0]-o.Solape)
				y := papel[1] - margenPoster + float64(f)*(util[1]-o.Solape)
				h := hojaCompuesta{papel: papel, piezas: []piezaDeHoja{{
					pagina: i, m: encajarPagina(p, x, y-alto, ancho, alto),
					ventana: [4]float64{margenPoster, margenPoster, papel[0] - margenPoster, papel[1] - margenPoster},
				}}, rotulo: -1}
				// Se corta por la mitad de lo repetido, y en los bordes del póster, por ellos.
				corte := [4]float64{x, max(y-alto, margenPoster+o.Solape/2), min(x+ancho, papel[0]-margenPoster-o.Solape/2), y}
				if c > 0 {
					corte[0] = margenPoster + o.Solape/2
				}
				if f > 0 {
					corte[3] = papel[1] - margenPoster - o.Solape/2
				}
				if o.Marcas {
					h.encima = marcasDeCorte(corte, papel)
				}
				if o.Rotulo != "" {
					h.encima += letras.escribir(rotulado{texto: strings.NewReplacer(
						"{pagina}", rotulos.conNumero(i), "{fila}", strconv.Itoa(f+1), "{columna}", strconv.Itoa(c+1),
					).Replace(o.Rotulo), tam: 7, cjk: cjkDe(o.Rotulo)}, corte[0]+6, 6, 0.3)
				}
				hojas = append(hojas, h)
			}
		}
	}
	return ponerEnHojas(doc, hojas, o.Ver, letras)
}

// marcasDeCorte son las cuatro líneas por donde se corta, solo en el margen.
func marcasDeCorte(corte [4]float64, papel [2]float64) string {
	b := "0 G 0.4 w"
	for _, x := range []float64{corte[0], corte[2]} {
		for _, y := range []float64{3, papel[1] - margenPoster + 3} {
			b += " " + numPDF(x) + " " + numPDF(y) + " m " + numPDF(x) + " " + numPDF(y+margenPoster-6) + " l"
		}
	}
	for _, y := range []float64{corte[1], corte[3]} {
		for _, x := range []float64{3, papel[0] - margenPoster + 3} {
			b += " " + numPDF(x) + " " + numPDF(y) + " m " + numPDF(x+margenPoster-6) + " " + numPDF(y) + " l"
		}
	}
	return b + " S\n"
}

// QueSeImprime es lo que sale en el papel además de la página; sin decirlo, todo.
type QueSeImprime string

const (
	// SinComentarios deja los campos del formulario y lo demás que lleve la página puesto.
	SinComentarios QueSeImprime = "sin-comentarios"
	// SoloPagina quita también los campos.
	SoloPagina QueSeImprime = "solo-pagina"
	// ComentariosOcultos es para la pantalla: deja además lo marcado para censurar, que se
	// aplicaría sin verlo.
	ComentariosOcultos QueSeImprime = "comentarios-ocultos"
)

// comentariosDeRevision son las anotaciones que la tabla 171 llama «markup», y su ventana.
var comentariosDeRevision = map[pdfName]bool{
	"Text": true, "FreeText": true, "Line": true, "Square": true, "Circle": true, "Polygon": true, "PolyLine": true,
	"Highlight": true, "Underline": true, "Squiggly": true, "StrikeOut": true, "Stamp": true, "Caret": true,
	"Ink": true, "FileAttachment": true, "Sound": true, "Redact": true, "Projection": true, "Popup": true,
}

// sale dice si las anotaciones de ese tipo van al papel.
func (q QueSeImprime) sale(tipo pdfName) bool {
	switch q {
	case SinComentarios:
		return !comentariosDeRevision[tipo]
	case ComentariosOcultos:
		return !comentariosDeRevision[tipo] || tipo == "Redact"
	case SoloPagina:
		return false
	}
	return true
}

// leerQueSeImprime lee el campo «anotaciones» de una petición.
func leerQueSeImprime(s string) (QueSeImprime, error) {
	switch q := QueSeImprime(s); q {
	case "", SinComentarios, SoloPagina, ComentariosOcultos:
		return q, nil
	}
	return "", inputError(fmt.Sprintf("%q is not valid: use sin-comentarios, solo-pagina, comentarios-ocultos or nothing.", s))
}

// OpcionesImprimir dice qué lleva y cómo sale una copia para imprimir.
type OpcionesImprimir struct {
	// Ver son las anotaciones que salen en el papel; vacío, todas.
	Ver QueSeImprime
	// Marcas dibuja marcas de corte, sangrado, registro y color fuera de la sangre.
	Marcas bool
	// Sangrado es el sangrado en milímetros más allá del corte (0 usa el /BleedBox del
	// documento, o 0 si no declara ninguno).
	Sangrado float64
	// Sobreimpresion simula la sobreimpresión CMYK y de tintas directas al imprimir.
	Sobreimpresion bool
}

// ParaImprimirPDF son las páginas elegidas —sin decirlas, todas— con lo que sale en el papel.
func ParaImprimirPDF(doc *PDFDoc, elegidas []int, ver QueSeImprime) ([]byte, error) {
	return ParaImprimirConOpcionesPDF(doc, elegidas, OpcionesImprimir{Ver: ver})
}

// ParaImprimirConOpcionesPDF prepara las páginas elegidas para el papel con marcas de corte y
// sangrado y/o simulación de sobreimpresión.
//
// Cuando Sobreimpresion está activa, cada página se compone en tintas (SepararTintasPDF + Componer)
// y se incrusta a resolución de impresión para que la sobreimpresión CMYK y de tintas planas se
// reproduzca fielmente en cualquier impresora o visor.
func ParaImprimirConOpcionesPDF(doc *PDFDoc, elegidas []int, op OpcionesImprimir) ([]byte, error) {
	if !finitos(op.Sangrado) || op.Sangrado < 0 || op.Sangrado > maxSangre {
		return nil, inputError(fmt.Sprintf("%q must be a number from 0 to %g.", "sangrado", float64(maxSangre)))
	}
	if op.Sobreimpresion {
		return ComoImagenParaImprimirConOpcionesPDF(doc, elegidas, op)
	}
	elegidas = todasSiNada(doc, elegidas)
	if op.Ver == "" && !op.Marcas && op.Sangrado == 0 {
		return ExtraerPaginasPDF(doc, elegidas)
	}
	e := NuevoEnsambladorPDF()
	e.reparto = repartoExtraer
	e.excluirAnotacionesDeOtras(doc, elegidas)
	for _, i := range elegidas {
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		var opts opcionesPagina
		if op.Ver != "" {
			anots, _ := doc.resolver(p.dict["Annots"]).(pdfArray)
			quedan := pdfArray{}
			for _, a := range anots {
				if ad, ok := doc.resolver(a).(pdfDict); ok {
					if tipo, _ := doc.resolver(ad["Subtype"]).(pdfName); op.Ver.sale(tipo) {
						quedan = append(quedan, a)
					}
				}
			}
			opts.annots = quedan
		}
		if err := e.anadirPagina(doc, i, 0, opts); err != nil {
			return nil, err
		}
		if op.Marcas || op.Sangrado > 0 {
			e.aplicarCajasYMarcas(e.ultimaPendiente(), op.Marcas, op.Sangrado)
		}
	}
	return e.Bytes()
}

// aplanarLoQueSeImprime es el documento con lo que sale en el papel ya fundido en sus páginas.
func aplanarLoQueSeImprime(doc *PDFDoc, ver QueSeImprime) (*PDFDoc, error) {
	e := NuevoEnsambladorPDF()
	e.ver = ver
	plano, err := e.aplanarAnotaciones(doc)
	if err != nil {
		return nil, err
	}
	return doc.releer(plano)
}
