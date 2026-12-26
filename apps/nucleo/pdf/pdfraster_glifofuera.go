package pdf

import (
	"image"
	"math"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Un campo de texto largo lleva en su apariencia el texto entero y lo recorta a
// su caja: en AcroFormsBasicFields.pdf (PDFBox), 585 KB de «Lorem ipsum» de los
// que se ven unas pocas líneas. Cada glifo de fuera se leía, se aplanaba y solo
// entonces `caja` salía vacía; la página tardaba 350 ms. Ahora se mira antes la
// caja de sus puntos de control, y el glifo que cae entero fuera del área de
// recorte no se lee ni se aplana. No cambia ni un píxel: es lo que
// `rellenarRegla` ya descartaba, solo que antes.

// claveCajaGlifo identifica un glifo de una tipografía ya leída.
type claveCajaGlifo struct {
	cara *sfnt.Font
	gid  sfnt.GlyphIndex
}

// cajaGlifo es la caja de los puntos de control de un glifo en las unidades
// 26.6 en que los da `LoadGlyph` con ppem = upem. vacio es un glifo sin
// contorno (el espacio) e ilegible, uno cuyos datos no se pueden leer.
type cajaGlifo struct {
	x0, y0, x1, y1  float64
	vacio, ilegible bool
}

// cajaDeGlifo lee el glifo una vez por página y guarda su caja: el texto de un
// párrafo repite pocas letras muchas veces.
func (r *rasterizador) cajaDeGlifo(cara *sfnt.Font, gid sfnt.GlyphIndex, upem float64) cajaGlifo {
	k := claveCajaGlifo{cara, gid}
	if c, ok := r.cajasGlifo[k]; ok {
		return c
	}
	segs, err := cara.LoadGlyph(&r.buf, gid, fixed.Int26_6(int32(upem)<<6), nil)
	c := cajaGlifo{ilegible: err != nil, vacio: err == nil && len(segs) == 0}
	c.x0, c.y0, c.x1, c.y1 = cajaDeSegmentos(segs)
	if r.cajasGlifo == nil {
		r.cajasGlifo = map[claveCajaGlifo]cajaGlifo{}
	}
	r.cajasGlifo[k] = c
	return c
}

// glifoFueraDe dice si nada del glifo puede caer dentro de area, con la misma
// cuenta que hace `contornoOError`: tamano/upem/64 por unidad y la y al revés.
// La curva queda dentro de sus puntos de control y estos, dentro de la imagen de
// las cuatro esquinas de su caja, así que lo que esa imagen no toca no lo toca
// el glifo. El margen cubre lo que redondean los float32 del aplanado, que a
// 2²⁴ píxeles son unidades enteras; un glifo ilegible o una cuenta que no da
// un número se pintan como siempre.
func (r *rasterizador) glifoFueraDe(
	area image.Rectangle, c cajaGlifo, trm matriz, dx, dy, tamano, upem float64,
) bool {
	if c.ilegible {
		return false
	}
	if c.vacio {
		return true
	}
	k := tamano / upem / 64
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, fx := range [2]float64{c.x0, c.x1} {
		for _, fy := range [2]float64{c.y0, c.y1} {
			lx, ly := dx+fx*k, dy-fy*k
			x := (trm[0]*lx + trm[2]*ly + trm[4]) * r.escala
			y := (trm[1]*lx + trm[3]*ly + trm[5]) * r.escala
			if math.IsNaN(x) || math.IsNaN(y) {
				return false
			}
			minX, maxX = min(minX, x), max(maxX, x)
			minY, maxY = min(minY, y), max(maxY, y)
		}
	}
	// acotarCoordenada es monótona: lo acotado de un punto de dentro queda
	// entre lo acotado de los extremos.
	x0, x1 := float64(acotarCoordenada(minX)), float64(acotarCoordenada(maxX))
	y0, y1 := float64(acotarCoordenada(minY)), float64(acotarCoordenada(maxY))
	m := 2 + max(math.Abs(x0), math.Abs(x1), math.Abs(y0), math.Abs(y1))/(1<<18)
	caja := image.Rect(
		int(math.Floor(x0-m)), int(math.Floor(y0-m)),
		int(math.Ceil(x1+m)), int(math.Ceil(y1+m)),
	)
	return !caja.Overlaps(area)
}
