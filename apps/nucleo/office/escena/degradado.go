// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/camino"
)

// El relleno degradado de una forma, que se guarda donde iría su color:
// «linear:45:#2563EB@0,#7C3AED@100» o «radial:#FFFFFF@0,#2563EB@100». El giro es el de Office
// (0 = de izquierda a derecha, 90 = de arriba abajo, en el sentido del reloj) y el de un radial
// empieza en el centro. Va relativo a la caja de la forma: a 45°, de esquina a esquina, que es
// además lo único que `oksvg` escala bien.
//
// Es el mismo código que `degradado.ts`, con los vectores de testdata/degradados.json.

// Parada es un color «#RRGGBB» y dónde cae, de 0 a 100.
type Parada struct {
	Color string
	En    int
}

// Degradado son de 2 a 10 paradas, en orden; Giro, de 0 a 359, no cuenta en uno radial.
type Degradado struct {
	Radial  bool
	Giro    int
	Paradas []Parada
}

// MaxParadas son las que admite Office.
const MaxParadas = 10

// radioDegradado es lo que va del centro a la esquina.
const radioDegradado = "0.7071"

// LeerDegradado lo lee; false si no lo es.
func LeerDegradado(s string) (Degradado, bool) {
	var d Degradado
	resto, lineal := strings.CutPrefix(s, "linear:")
	if lineal {
		giro, tras, ok := strings.Cut(resto, ":")
		if d.Giro, ok = enteroCorto(giro, ok); !ok || d.Giro > 359 {
			return Degradado{}, false
		}
		resto = tras
	} else if resto, d.Radial = strings.CutPrefix(s, "radial:"); !d.Radial {
		return Degradado{}, false
	}
	for trozo := range strings.SplitSeq(resto, ",") {
		color, en, ok := strings.Cut(trozo, "@")
		n, ok := enteroCorto(en, ok)
		if !ok || n > 100 || !EsColor(color) || len(d.Paradas) == MaxParadas {
			return Degradado{}, false
		}
		d.Paradas = append(d.Paradas, Parada{Color: strings.ToUpper(color), En: n})
	}
	if len(d.Paradas) < 2 {
		return Degradado{}, false
	}
	slices.SortStableFunc(d.Paradas, func(a, b Parada) int { return cmp.Compare(a.En, b.En) })
	return d, true
}

// enteroCorto lee de una a tres cifras, sin signo.
func enteroCorto(s string, ok bool) (int, bool) {
	if !ok || s == "" || len(s) > 3 || strings.Trim(s, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// String es como se guarda.
func (d Degradado) String() string {
	ps := make([]string, len(d.Paradas))
	for i, p := range d.Paradas {
		ps[i] = p.Color + "@" + strconv.Itoa(p.En)
	}
	tipo := "radial:"
	if !d.Radial {
		tipo = "linear:" + strconv.Itoa(d.Giro) + ":"
	}
	return tipo + strings.Join(ps, ",")
}

// SanearDegradado es su texto tal como se guarda; "" si no lo es.
func SanearDegradado(s string) string {
	if d, ok := LeerDegradado(s); ok {
		return d.String()
	}
	return ""
}

// enteras son las paradas con el tramo liso de antes de la primera y el de después de la última.
func (d Degradado) enteras() []Parada {
	ultima := d.Paradas[len(d.Paradas)-1]
	return slices.Concat([]Parada{{d.Paradas[0].Color, 0}}, d.Paradas, []Parada{{ultima.Color, 100}})
}

func canales(hex string) [3]int {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32) // ya se ha mirado que es un color
	return [3]int{int(n >> 16 & 255), int(n >> 8 & 255), int(n & 255)}
}

// ColorMedio es el color de siempre que hace de un relleno: el suyo, o el medio si es un
// degradado. Con él se mide el contraste y se pinta donde no cabe un degradado.
func ColorMedio(relleno string) string {
	d, ok := LeerDegradado(relleno)
	if !ok {
		return relleno
	}
	ps := d.enteras()
	var suma [3]int
	for i, p := range ps[1:] {
		a, b := canales(ps[i].Color), canales(p.Color)
		for k := range suma {
			suma[k] += (a[k] + b[k]) * (p.En - ps[i].En)
		}
	}
	// Enteros hasta aquí: 200 es dos veces el ancho entero.
	return fmt.Sprintf("#%02X%02X%02X", (suma[0]+100)/200, (suma[1]+100)/200, (suma[2]+100)/200)
}

// OrientarDegradado es el degradado que sale de un relleno al decirle hacia dónde va: el mismo,
// girado, o de su color a uno más claro (más oscuro, si ya es claro). De lo que no es un color, desde
// el gris de serie.
func OrientarDegradado(relleno string, radial bool, giro int) string {
	if radial {
		giro = 0
	}
	giro = (giro%360 + 360) % 360
	if d, ok := LeerDegradado(relleno); ok {
		return Degradado{Radial: radial, Giro: giro, Paradas: d.Paradas}.String()
	}
	color := "#475569"
	if EsColor(relleno) {
		color = strings.ToUpper(relleno)
	}
	c := canales(color)
	claro := c[0]+c[1]+c[2] > 510
	for k, v := range c {
		if claro {
			c[k] = (v*6 + 5) / 10
		} else {
			c[k] = (v*4 + 1535) / 10
		}
	}
	otro := fmt.Sprintf("#%02X%02X%02X", c[0], c[1], c[2])
	return Degradado{Radial: radial, Giro: giro, Paradas: []Parada{{color, 0}, {otro, 100}}}.String()
}

// ConExtremo es el mismo con otro color en su primera parada o en la última.
func ConExtremo(relleno string, ultima bool, color string) string {
	d, ok := LeerDegradado(relleno)
	if !ok {
		return relleno
	}
	i := 0
	if ultima {
		i = len(d.Paradas) - 1
	}
	d.Paradas[i].Color = strings.ToUpper(color)
	return d.String()
}

// extremosDegradado son los de uno lineal en la caja de 1×1: de borde a borde.
func extremosDegradado(giro int) [4]string {
	a := float64(giro) * math.Pi / 180
	c, s := math.Cos(a), math.Sin(a)
	l := (math.Abs(c) + math.Abs(s)) / 2
	n4 := func(v float64) string {
		v = numfmt.RedondearJS(float64(v*10000)) / 10000
		if v == 0 {
			return "0" // sin el −0
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	x, y := float64(c*l), float64(s*l)
	return [4]string{n4(0.5 - x), n4(0.5 - y), n4(0.5 + x), n4(0.5 + y)}
}

// idDegradado es siempre el mismo para el mismo degradado: dos dibujos de una página que lo
// repiten se definen igual y da lo mismo cuál coja el navegador.
func idDegradado(relleno string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(relleno)))
	return fmt.Sprintf("dg%08x", h.Sum32())
}

// PinturaDe es lo que se pone en `fill`: el color, o la referencia a su `<defs>`.
func PinturaDe(relleno string) string {
	if _, ok := LeerDegradado(relleno); ok {
		return "url(#" + idDegradado(relleno) + ")"
	}
	return relleno
}

// DefsDegradado es su `<defs>`; "" si no es un degradado.
func DefsDegradado(relleno string) string {
	d, ok := LeerDegradado(relleno)
	if !ok {
		return ""
	}
	var ps strings.Builder
	for _, p := range d.Paradas {
		fmt.Fprintf(&ps, `<stop offset="%d%%" stop-color="%s"/>`, p.En, p.Color)
	}
	id := idDegradado(relleno)
	if d.Radial {
		return `<defs><radialGradient id="` + id + `" cx="0.5" cy="0.5" r="` + radioDegradado + `">` + ps.String() + `</radialGradient></defs>`
	}
	e := extremosDegradado(d.Giro)
	return `<defs><linearGradient id="` + id + `" x1="` + e[0] + `" y1="` + e[1] + `" x2="` + e[2] + `" y2="` + e[3] + `">` +
		ps.String() + `</linearGradient></defs>`
}

// SombreadoPDF es el mismo como diccionario de sombreado de PDF, para una caja de 1×1.
func (d Degradado) SombreadoPDF() string {
	var tramos, cortes, codificados []string
	ps := d.enteras()
	for i, b := range ps[1:] {
		a := ps[i]
		if a.En == b.En {
			continue
		}
		if len(tramos) > 0 {
			cortes = append(cortes, camino.Num(float64(a.En)/100))
		}
		tramos = append(tramos, "<< /FunctionType 2 /Domain [0 1] /C0 ["+rgbPDF(a.Color)+"] /C1 ["+rgbPDF(b.Color)+"] /N 1 >>")
		codificados = append(codificados, "0 1")
	}
	e := extremosDegradado(d.Giro)
	forma := "/ShadingType 2 /Coords [" + strings.Join(e[:], " ") + "]"
	if d.Radial {
		forma = "/ShadingType 3 /Coords [0.5 0.5 0 0.5 0.5 " + radioDegradado + "]"
	}
	return "<< " + forma + " /ColorSpace /DeviceRGB /Extend [true true] /Function " +
		"<< /FunctionType 3 /Domain [0 1] /Functions [" + strings.Join(tramos, " ") + "] /Bounds [" + strings.Join(cortes, " ") +
		"] /Encode [" + strings.Join(codificados, " ") + "] >> >>"
}
