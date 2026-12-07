// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Cómo se COLOCA el texto dentro de un campo de formulario. Rellenar bien el dato
// no basta: un NIF escrito de corrido encima de nueve casillas, un importe pegado
// a la izquierda de una columna de importes o un nombre largo cortado por el borde
// son un formulario mal rellenado para quien lo recibe, aunque /V esté perfecto.
//
// Se sigue lo que el campo declara (ISO 32000 §12.7.4.3) y lo que hace cualquier
// lector al redibujarlo:
//
//   - /Q alinea a la izquierda, al centro o a la derecha.
//   - Comb reparte las letras en /MaxLen casillas iguales, cada una centrada.
//   - Tamaño 0 en /DA es «ajústalo»: se encoge hasta que el texto cabe.
//   - Una lista enseña sus opciones con la elegida resaltada.
//
// Las medidas son las de la Liberation Sans incrustada con la que se escribe; si
// no hay letra incrustada (Helvetica del lector), medio em por carácter.
package pdf

import (
	"fmt"
	"math"
	"strings"
)

const (
	// margenCampo es el aire entre el borde del campo y el texto.
	margenCampo = 2.0
	// tamMinimoCampo es lo más que se encoge un texto para que quepa: por debajo
	// no se lee, y es mejor que se corte.
	tamMinimoCampo = 4.0
)

// dibujoDeCampo lleva lo que hace falta para colocar el texto de un campo.
type dibujoDeCampo struct {
	campo       CampoFormulario
	ancho, alto float64
	tam         float64
	auto        bool // /DA con tamaño 0: se elige aquí
	letra       *letraAnot
}

// anchoDe mide una cadena al tamaño dado.
func (d dibujoDeCampo) anchoDe(s string, tam float64) float64 {
	if d.letra == nil {
		return float64(len([]rune(s))) * tam * 0.5
	}
	milesimas := 0
	for _, r := range s {
		milesimas += d.letra.f.Avance(d.letra.f.Glifo(r))
	}
	return float64(milesimas) * tam / 1000
}

// equis es dónde empieza una línea de `w` de ancho según /Q.
func (d dibujoDeCampo) equis(w float64) float64 {
	switch d.campo.alineacion {
	case 1:
		return math.Max(margenCampo, (d.ancho-w)/2)
	case 2:
		return math.Max(margenCampo, d.ancho-margenCampo-w)
	}
	return margenCampo
}

func (d dibujoDeCampo) escribir(b *strings.Builder, texto string, color [3]float64) {
	fmt.Fprintf(b, "BT %s %s %s rg\n", numPDF(color[0]), numPDF(color[1]), numPDF(color[2]))
	switch {
	case d.campo.Tipo == CampoLista:
		d.lista(b, texto)
	case d.campo.peine:
		d.peine(b, texto)
	case d.campo.VariasLineas:
		d.parrafo(b, texto)
	default:
		d.linea(b, texto)
	}
	b.WriteString("ET\n")
}

// en coloca una cadena en (x, y), en coordenadas del campo.
func (d dibujoDeCampo) en(b *strings.Builder, x, y float64, s string) {
	fmt.Fprintf(b, "1 0 0 1 %s %s Tm %s Tj\n", numPDF(x), numPDF(y), d.letra.tj(s))
}

// linea es el campo de una línea: centrado en vertical y, con tamaño automático,
// encogido hasta que cabe a lo ancho.
func (d dibujoDeCampo) linea(b *strings.Builder, texto string) {
	tam := d.tam
	if d.auto {
		tam = math.Min(d.alto*0.66, 14)
		if w := d.anchoDe(texto, tam); w > d.ancho-2*margenCampo && w > 0 {
			tam = math.Max(tamMinimoCampo, tam*(d.ancho-2*margenCampo)/w)
		}
	}
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	// La línea base va donde cae el texto de un campo de una línea en cualquier
	// formulario: centrada contando solo la altura de las mayúsculas.
	d.en(b, d.equis(d.anchoDe(texto, tam)), (d.alto-tam*0.72)/2, texto)
}

// peine reparte las letras en MaxLongitud casillas iguales.
func (d dibujoDeCampo) peine(b *strings.Builder, texto string) {
	letras := []rune(texto)
	n := d.campo.MaxLongitud
	if len(letras) > n {
		letras = letras[:n]
	}
	casilla := d.ancho / float64(n)
	tam := d.tam
	if d.auto {
		tam = math.Max(tamMinimoCampo, math.Min(math.Min(d.alto*0.66, 14), casilla*1.2))
	}
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	// /Q también vale aquí: con menos letras que casillas, las vacías quedan a la
	// derecha (izquierda), repartidas (centro) o a la izquierda (derecha).
	primera := 0
	switch d.campo.alineacion {
	case 1:
		primera = (n - len(letras)) / 2
	case 2:
		primera = n - len(letras)
	}
	y := (d.alto - tam*0.72) / 2
	for i, r := range letras {
		s := string(r)
		d.en(b, casilla*float64(primera+i)+(casilla-d.anchoDe(s, tam))/2, y, s)
	}
}

// parrafo es el campo de varias líneas: se parte por palabras al ancho real y,
// con tamaño automático, se encoge hasta que caben todas las líneas.
func (d dibujoDeCampo) parrafo(b *strings.Builder, texto string) {
	tam := d.tam
	var lineas []string
	if d.auto {
		for tam = 12; ; tam-- {
			lineas = d.partir(texto, tam)
			if float64(len(lineas))*tam*1.2 <= d.alto-2*margenCampo || tam <= 6 {
				break
			}
		}
	} else {
		lineas = d.partir(texto, tam)
	}
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	y := d.alto - margenCampo - tam
	for _, l := range lineas {
		if y < -tam {
			break // lo que no cabe queda fuera del recorte: no hace falta escribirlo
		}
		d.en(b, d.equis(d.anchoDe(l, tam)), y, l)
		y -= tam * 1.2
	}
}

// partir ajusta el texto al ancho del campo midiendo cada palabra. Una palabra
// más ancha que el campo se parte por letras: un IBAN sin espacios no puede
// salirse de su casilla.
func (d dibujoDeCampo) partir(texto string, tam float64) []string {
	disponible := d.ancho - 2*margenCampo
	var out []string
	for _, parrafo := range strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n") {
		linea := ""
		for _, palabra := range strings.Fields(parrafo) {
			for d.anchoDe(palabra, tam) > disponible && len([]rune(palabra)) > 1 {
				if linea != "" {
					out, linea = append(out, linea), ""
				}
				letras := []rune(palabra)
				corte := 1
				for corte < len(letras) && d.anchoDe(string(letras[:corte+1]), tam) <= disponible {
					corte++
				}
				out, palabra = append(out, string(letras[:corte])), string(letras[corte:])
			}
			switch {
			case linea == "":
				linea = palabra
			case d.anchoDe(linea+" "+palabra, tam) <= disponible:
				linea += " " + palabra
			default:
				out, linea = append(out, linea), palabra
			}
		}
		out = append(out, linea)
		if len(out) > 500 {
			break // un campo no es un documento
		}
	}
	return out
}

// lista dibuja las opciones de una lista con las elegidas resaltadas, empezando
// por la primera elegida si no cabe todo: lo que se ve es lo que hay marcado.
// `texto` son las elegidas, una por línea.
func (d dibujoDeCampo) lista(b *strings.Builder, texto string) {
	tam := d.tam
	if d.auto {
		tam = math.Min(11, math.Max(tamMinimoCampo, d.alto-2*margenCampo))
	}
	// Cada línea de `texto` es una elegida, dicha con la palabra que se ve o con
	// su valor exportado.
	elegida := map[string]bool{}
	deUna := d.campo
	deUna.Multiple = false
	for _, parte := range strings.Split(texto, "\n") {
		for _, v := range deUna.elegidas(parte) {
			elegida[v] = true
		}
	}
	opciones := d.campo.Opciones
	if len(opciones) == 0 {
		opciones = strings.Split(texto, "\n")
	}
	paso := tam * 1.2
	caben := int((d.alto - 2*margenCampo) / paso)
	primera := 0
	for i, o := range opciones {
		if elegida[o] {
			if i >= caben {
				primera = i
			}
			break
		}
	}
	b.WriteString("ET\n")
	y := d.alto - margenCampo - paso
	for _, o := range opciones[primera:] {
		if y < -paso {
			break
		}
		if elegida[o] {
			fmt.Fprintf(b, "q 0.6 0.76 0.9 rg 1 %s %s %s re f Q\n", numPDF(y), numPDF(d.ancho-2), numPDF(paso))
		}
		y -= paso
	}
	b.WriteString("BT\n")
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	y = d.alto - margenCampo - paso + (paso-tam*0.72)/2
	for _, o := range opciones[primera:] {
		if y < -paso {
			break
		}
		d.en(b, d.equis(d.anchoDe(o, tam)), y, o)
		y -= paso
	}
}

// giroDeWidget es el /R de /MK (§12.5.6.19): cuánto está girado el widget respecto
// a la página, en múltiplos de 90 grados.
func giroDeWidget(w pdfDict) int {
	mk, _ := w["MK"].(pdfDict)
	r, ok := comoInt(mk["R"])
	if !ok {
		return 0
	}
	return ((r % 360) + 360) % 360 / 90 * 90
}
