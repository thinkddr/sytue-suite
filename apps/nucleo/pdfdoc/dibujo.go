// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"fmt"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/camino"
)

// Trazo es una pieza de un dibujo, en las unidades del dibujo y con la y hacia abajo, como en un
// SVG: un trazado con su relleno y su filete; si lleva Texto, un rótulo, y si lleva Imagen, esa
// imagen en su caja, recortada al trazado si lo hay.
type Trazo struct {
	D              string  // los datos del trazado: M L H V C Q A Z, absolutos o relativos
	Relleno, Color string  // «RRGGBB»; "" = sin relleno, sin filete
	Sombreado      string  // el /Shading de un degradado para una caja de 1×1, que va por delante de Relleno
	Grosor         float64 // del filete
	Opacidad       float64 // la del relleno; 0 = opaco
	Guion          string  // el patrón de `d` de PDF
	Redondo        bool    // los extremos del filete
	Picudo         bool    // sus esquinas; si no, redondas

	Texto   string
	X, Y    float64 // la línea base, en el lado que diga Ancla
	Tam     float64
	Ancla   Alineacion
	Negrita bool
	Sigue   bool // en otro renglón: acaba con un espacio, para que no se junten al leerlos

	Imagen      []byte // PNG, JPEG o GIF, con su esquina en (X, Y)
	Ancho, Alto float64
}

// Dibujo son unos trazos con su esquina en (X, Y), hacia abajo desde la de quien lo lleva, y a
// Escala puntos por unidad.
type Dibujo struct {
	X, Y, Escala float64
	Matriz       [6]float64 // la de un `matrix()` de SVG, para girarlo o voltearlo; ceros, ninguna
	Opacidad     float64    // la de todo; 0 = opaco
	Trazos       []Trazo
}

// Circulo y Rectangulo son sus trazados.
func Circulo(cx, cy, r float64) string {
	n := camino.Num
	return "M" + n(cx+r) + " " + n(cy) + "A" + n(r) + " " + n(r) + " 0 1 1 " + n(cx-r) + " " + n(cy) +
		"A" + n(r) + " " + n(r) + " 0 1 1 " + n(cx+r) + " " + n(cy) + "Z"
}

func Rectangulo(x, y, w, h float64) string {
	n := camino.Num
	return "M" + n(x) + " " + n(y) + "H" + n(x+w) + "V" + n(y+h) + "H" + n(x) + "Z"
}

// grupo es un dibujo a medias de transparente: se compone aparte y se pinta de una vez, para que
// no se vea a través de él lo que él mismo tapa, como su sombra.
type grupo struct {
	contenido string
	folio     Folio
}

func (g grupo) escribir(s *salida, recursos string) int {
	return s.Flujo("/Type /XObject /Subtype /Form /Group << /S /Transparency /I true >> /BBox [0 0 "+ftoa(g.folio.Ancho)+" "+ftoa(g.folio.Alto)+"] /Resources "+recursos, []byte(g.contenido))
}

// dibujar pinta un dibujo desde el punto (x, y) de la página.
func (d *Doc) dibujar(s *strings.Builder, dib Dibujo, x, y float64) {
	if o := dib.Opacidad; o > 0 && o < 1 {
		dib.Opacidad = 0
		var b strings.Builder
		d.dibujar(&b, dib, x, y)
		d.grupos = append(d.grupos, grupo{b.String(), d.cur.folio})
		fmt.Fprintf(s, "q %s /X%d Do Q\n", d.Estado(o, o), len(d.grupos)-1)
		return
	}
	n := camino.Nums
	fmt.Fprintf(s, "q %s 0 0 %s %s %s cm\n", ftoa4(dib.Escala), ftoa4(-dib.Escala), ftoa(x+dib.X), ftoa(y-dib.Y))
	if dib.Matriz != [6]float64{} {
		for _, v := range dib.Matriz {
			s.WriteString(ftoa4(v) + " ")
		}
		s.WriteString("cm\n")
	}
	for _, t := range dib.Trazos {
		if t.Texto != "" {
			d.rotulo(s, t)
			continue
		}
		if t.Imagen != nil {
			d.imagenEnCaja(s, t)
			continue
		}
		if t.Sombreado != "" {
			s.WriteString("q " + d.opacidadDe(t) + strings.Join(camino.Sombrear(camino.PDF(t.D), d.Sombreado(t.Sombreado)), " ") + " Q\n")
			t.Relleno = ""
		}
		relleno, conRelleno := colorPDF(t.Relleno)
		color, conTrazo := colorPDF(t.Color)
		conTrazo = conTrazo && t.Grosor > 0
		pintar := map[[2]bool]string{{true, true}: "B", {true, false}: "f", {false, true}: "S"}[[2]bool{conRelleno, conTrazo}]
		if pintar == "" {
			continue
		}
		s.WriteString("q " + d.opacidadDe(t))
		if conRelleno {
			s.WriteString(relleno + " rg ")
		}
		if conTrazo {
			s.WriteString(color + " RG " + n(t.Grosor) + " w ")
			if !t.Picudo {
				s.WriteString("1 j ")
			}
			if t.Redondo {
				s.WriteString("1 J ")
			}
			if t.Guion != "" {
				s.WriteString("[" + t.Guion + "] 0 d ")
			}
		}
		s.WriteString(strings.Join(camino.PDF(t.D), " ") + " " + pintar + " Q\n")
	}
	s.WriteString("Q\n")
}

// opacidadDe es el operador de la del relleno de un trazo; vacío si es opaco.
func (d *Doc) opacidadDe(t Trazo) string {
	if t.Opacidad > 0 && t.Opacidad < 1 {
		return d.Estado(t.Opacidad, 1) + " "
	}
	return ""
}

// imagenEnCaja pinta una imagen en su caja; la que no se puede leer no sale.
func (d *Doc) imagenEnCaja(s *strings.Builder, t Trazo) {
	im, err := d.imagen(t.Imagen)
	if err != nil {
		return
	}
	s.WriteString("q ")
	if t.D != "" {
		s.WriteString(strings.Join(camino.PDF(t.D), " ") + " W n ")
	}
	fmt.Fprintf(s, "%s cm /%s Do Q\n", camino.Nums(t.Ancho, 0, 0, -t.Alto, t.X, t.Y+t.Alto), im.nombre)
}

// MedirImagen es lo que mide una imagen en píxeles; falla si no se puede poner.
func (d *Doc) MedirImagen(datos []byte) (w, h float64, err error) {
	im, err := d.imagen(datos)
	if err != nil {
		return 0, 0, err
	}
	return float64(im.w), float64(im.h), nil
}

// rotulo pinta un texto de una línea. La y del dibujo crece hacia abajo: el texto lleva la suya
// invertida.
func (d *Doc) rotulo(s *strings.Builder, t Trazo) {
	col, ok := colorPDF(t.Relleno)
	if !ok {
		col = "0 0 0"
	}
	ps := d.piezas([]Fragmento{{Texto: t.Texto, Negrita: t.Negrita, Idioma: d.op.Idioma}}, t.Tam, nil)
	w := 0.0
	for _, p := range ps {
		w += p.ancho
	}
	if t.Sigue {
		ps = d.conEspacioFinal(linea{piezas: ps}, t.Tam).piezas
	}
	x := t.X
	switch t.Ancla {
	case Izquierda:
	case Centro:
		x -= w / 2
	case Derecha:
		x -= w
	}
	s.WriteString("q " + col + " rg BT\n")
	for _, p := range ps {
		if p.cara == nil {
			continue
		}
		var hex strings.Builder
		for _, g := range p.glifos {
			fmt.Fprintf(&hex, "%04X", g.g)
			p.cara.sub.Usar(g.g, g.r)
		}
		fmt.Fprintf(s, "/%s %s Tf 1 0 0 -1 %s Tm <%s> Tj\n", p.cara.nombre, camino.Num(t.Tam), camino.Nums(x, t.Y), hex.String())
		x += p.ancho
	}
	s.WriteString("ET Q\n")
}

// figura pinta algo que dice `alt`: una Figure dentro de `padre`.
func (d *Doc) figura(padre *Elem, alt string, pintar func(s *strings.Builder)) *Elem {
	return d.elemento("Figure", padre, alt, pintar)
}

// elemento pinta el contenido de un elemento nuevo de `padre`. Si lo que se pinta ya está en un
// artefacto (un título repetido), no se dice otra vez.
func (d *Doc) elemento(tipo string, padre *Elem, alt string, pintar func(s *strings.Builder)) *Elem {
	e := &Elem{}
	if !d.mudo {
		e = d.nuevo(tipo, padre, true)
		e.alt = alt
		d.abrirMC(e)
	}
	var s strings.Builder
	pintar(&s)
	d.cur.contenido.WriteString(s.String())
	d.cerrarMC()
	return e
}

func ftoa4(f float64) string { return strconv.FormatFloat(f, 'f', 5, 64) }
