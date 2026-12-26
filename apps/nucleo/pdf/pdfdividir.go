// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"sort"
)

// En qué trozos se divide un documento: los que caben en un tamaño, para mandarlos por correo, y
// los que separan las hojas en blanco, que es como se escanea un montón de papeles de una vez.
// Aquí solo se dice cuáles; cada trozo se saca después con «extraer».

// TopeDePartes es en cuántos ficheros se divide como mucho.
const TopeDePartes = 50

// minimoDeParte: por debajo no cabe ni la estructura de una página.
const minimoDeParte = 10_000

// DivisionPedida es cómo dividir.
type DivisionPedida struct {
	// Por es «tamano» o «blancas».
	Por string `json:"por"`
	// Maximo son los bytes que no debe pasar ningún fichero.
	Maximo int `json:"maximo"`
}

// ParteDeDivision es un trozo: de la página `Desde` a la `Hasta`, contadas desde cero.
type ParteDeDivision struct {
	Desde int `json:"desde"`
	Hasta int `json:"hasta"`
	// Bytes es lo que pesa, si se ha dividido por tamaño.
	Bytes int `json:"bytes,omitempty"`
}

// DivisionPropuesta son los trozos que saldrían.
type DivisionPropuesta struct {
	Partes []ParteDeDivision `json:"partes"`
	// Blancas son las páginas que no van en ninguno, contadas desde cero.
	Blancas []int `json:"blancas,omitempty"`
	// HayMas: saldrían más de TopeDePartes, y solo están los primeros.
	HayMas bool `json:"hay_mas,omitempty"`
}

// ProponerDivision dice en qué trozos se divide el documento.
func (d *PDFDoc) ProponerDivision(p DivisionPedida) (DivisionPropuesta, error) {
	switch p.Por {
	case "tamano":
		if p.Maximo < minimoDeParte {
			return DivisionPropuesta{}, inputError(fmt.Sprintf("The maximum size of each file is at least %d bytes.", minimoDeParte))
		}
		return d.partesPorTamano(p.Maximo)
	case "blancas":
		return d.partesEntreBlancas(), nil
	}
	return DivisionPropuesta{}, inputError("A document is divided by “tamano” or “blancas”.")
}

// partesPorTamano mete en cada trozo todas las páginas que caben. La que sola ya no cabe va sola.
func (d *PDFDoc) partesPorTamano(maximo int) (DivisionPropuesta, error) {
	out := DivisionPropuesta{Partes: []ParteDeDivision{}}
	for desde := 0; desde < d.NumPaginas(); {
		if len(out.Partes) == TopeDePartes {
			out.HayMas = true
			break
		}
		parte, err := d.parteQueCabe(desde, maximo)
		if err != nil {
			return out, err
		}
		out.Partes = append(out.Partes, parte)
		desde = parte.Hasta + 1
	}
	return out, nil
}

// parteQueCabe es el trozo más largo que empieza en `desde` y no pasa de `maximo`. Lo que pesa cada
// página se calcula copiándolas una detrás de otra, que es como cuenta una vez lo que comparten; lo
// que es de todo el documento —el índice, las etiquetas— no se sabe hasta escribirlo, así que el
// trozo se escribe y, si no era el que tocaba, se corrige con lo que ha pesado.
func (d *PDFDoc) parteQueCabe(desde, maximo int) (ParteDeDivision, error) {
	pesos, err := d.pesosDesde(desde, maximo)
	if err != nil {
		return ParteDeDivision{}, err
	}
	cabe, noCabe := ParteDeDivision{Desde: desde, Hasta: desde - 1}, desde+len(pesos)
	for aparte := 0; ; {
		// Cuántas caben según lo que se sabe, entre las que ya caben y las que ya no.
		n := sort.Search(len(pesos), func(i int) bool { return pesos[i]+aparte > maximo })
		hasta := min(max(desde+n-1, cabe.Hasta+1), noCabe-1)
		if hasta <= cabe.Hasta {
			return cabe, nil
		}
		datos, err := ExtraerPaginasPDF(d, tramoDePaginas(desde, hasta))
		if err != nil {
			return ParteDeDivision{}, err
		}
		aparte = len(datos) - pesos[hasta-desde]
		if len(datos) <= maximo {
			cabe.Hasta, cabe.Bytes = hasta, len(datos)
			// Lo que falta hasta la siguiente es menos de lo que pesa: no hace falta escribirla.
			if sig := hasta - desde + 1; sig == len(pesos) || pesos[sig]+aparte > maximo {
				return cabe, nil
			}
			continue
		}
		if hasta == desde {
			return ParteDeDivision{Desde: desde, Hasta: desde, Bytes: len(datos)}, nil
		}
		noCabe = hasta
	}
}

func tramoDePaginas(desde, hasta int) []int {
	out := make([]int, 0, hasta-desde+1)
	for i := desde; i <= hasta; i++ {
		out = append(out, i)
	}
	return out
}

// pesosDesde es lo que ocupan las páginas desde `desde` hasta cada una de las siguientes, y para
// en la primera que pasa de `maximo`.
func (d *PDFDoc) pesosDesde(desde, maximo int) ([]int, error) {
	e := NuevoEnsambladorPDF()
	e.reparto = repartoExtraer
	e.excluirAnotacionesDeOtras(d, tramoDePaginas(desde, d.NumPaginas()-1))
	var pesos []int
	total, pesados := 0, map[int]bool{}
	for i := desde; i < d.NumPaginas() && total <= maximo; i++ {
		if err := e.AnadirPagina(d, i, 0); err != nil {
			return nil, err
		}
		for n, x := range e.cuerpos {
			if x.valor == nil && !x.esFlujo || pesados[n] {
				continue
			}
			pesados[n] = true
			total += pesoDeSalida(x)
		}
		pesos = append(pesos, total)
	}
	if len(pesos) == 0 {
		return nil, errors.New("pdf: no quedan páginas que dividir")
	}
	return pesos, nil
}

// pesoDeSalida es lo que ocupa un objeto en el fichero, con su línea en la tabla del final.
func pesoDeSalida(x objetoSalida) int {
	const suTabla, suCabecera, suFlujo = 20, 18, 38
	var b bytes.Buffer
	escribirObjetoPDF(&b, x.valor, nil)
	n := b.Len() + suTabla + suCabecera
	if x.esFlujo {
		n += len(x.flujo) + suFlujo
	}
	return n
}

// partesEntreBlancas parte por las hojas en blanco, que no van en ningún trozo.
func (d *PDFDoc) partesEntreBlancas() DivisionPropuesta {
	out := DivisionPropuesta{Partes: []ParteDeDivision{}}
	seguida := false
	for i := range d.NumPaginas() {
		if d.enBlanco(i) {
			out.Blancas = append(out.Blancas, i)
			seguida = false
			continue
		}
		if !seguida {
			if len(out.Partes) == TopeDePartes {
				out.HayMas = true
				break
			}
			out.Partes, seguida = append(out.Partes, ParteDeDivision{Desde: i}), true
		}
		out.Partes[len(out.Partes)-1].Hasta = i
	}
	return out
}

// ladoParaVerSiEstaEnBlanco es a cuántos píxeles se dibuja el lado largo de la hoja.
const ladoParaVerSiEstaEnBlanco = 700

// enBlanco dice si en la hoja no hay nada. Un escaneo nunca está limpio del todo: se perdonan sus
// motas y la sombra de sus bordes. Con la menor duda no está en blanco, que es dejarla fuera.
func (d *PDFDoc) enBlanco(i int) bool {
	p, err := d.Pagina(i)
	if err != nil || len(arrayResuelto(d, p.dict["Annots"])) > 0 || p.Ancho <= 0 || p.Alto <= 0 {
		return false
	}
	pintada, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: ladoParaVerSiEstaEnBlanco / max(p.Ancho, p.Alto)})
	if err != nil {
		return false
	}
	gris, limpia := aGris(pintada)
	return limpia || d.esEscaneo(i) && soloMotas(gris)
}

// soloMotas: lo que se distingue del papel es menos que una palabra.
func soloMotas(gris *image.Gray) bool {
	const (
		borde    = 0.04   // de cada lado: donde el escáner deja su sombra
		contra   = 40     // cuánto más oscuro que el papel es tinta
		deTinta  = 0.0001 // hasta cuánta es suciedad
		masClaro = 128    // un papel más oscuro no es una hoja en blanco
	)
	r := gris.Rect
	dx, dy := int(borde*float64(r.Dx())), int(borde*float64(r.Dy()))
	r = image.Rect(r.Min.X+dx, r.Min.Y+dy, r.Max.X-dx, r.Max.Y-dy)
	if r.Empty() {
		return false
	}
	var cuantos [256]int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for _, v := range gris.Pix[gris.PixOffset(r.Min.X, y):gris.PixOffset(r.Max.X, y)] {
			cuantos[v]++
		}
	}
	papel := 0
	for v, n := range &cuantos {
		if n > cuantos[papel] {
			papel = v
		}
	}
	tinta := 0
	for _, n := range cuantos[:max(papel-contra, 0)] {
		tinta += n
	}
	return papel >= masClaro && float64(tinta) <= deTinta*float64(r.Dx()*r.Dy())
}
