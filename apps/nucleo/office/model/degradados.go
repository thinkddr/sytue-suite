// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// El relleno degradado de una forma en los ficheros: `a:gradFill` en los de Office y `draw:gradient`
// en los de LibreOffice, que se define aparte, con nombre, y cuyas paradas de en medio son de su
// extensión.
//
// ponytail: la transparencia de una parada se mezcla con el fondo, como la de cualquier relleno, y
// el centro de uno radial es siempre el de la forma.

// --- Office ---

// rellenoFormaDML es el relleno de una forma, con esa opacidad.
func rellenoFormaDML(relleno string, o float64) string {
	d, ok := escena.LeerDegradado(relleno)
	if !ok {
		if c := shapeColor(relleno, shapeFillDefault); c != "" {
			return `<a:solidFill>` + colorHexDML(c, o) + `</a:solidFill>`
		}
		return `<a:noFill/>`
	}
	var b strings.Builder
	b.WriteString(`<a:gradFill rotWithShape="1"><a:gsLst>`)
	for _, p := range d.Paradas {
		b.WriteString(`<a:gs pos="` + strconv.Itoa(p.En*1000) + `">` + colorHexDML(p.Color[1:], o) + `</a:gs>`)
	}
	b.WriteString(`</a:gsLst>`)
	if d.Radial {
		b.WriteString(`<a:path path="circle"><a:fillToRect l="50000" t="50000" r="50000" b="50000"/></a:path>`)
	} else {
		b.WriteString(`<a:lin ang="` + strconv.Itoa(d.Giro*60000) + `" scaled="1"/>`)
	}
	return b.String() + `</a:gradFill>`
}

// degradadoDML es lo que dice de sí un `a:gradFill` además de su color medio.
type degradadoDML struct {
	radial  bool
	giro    float64
	paradas []paradaDML
	en      float64 // la posición de la parada que se está leyendo
}

// orientar recoge dónde cae una parada (`a:gs`) o hacia dónde va, de un `a:lin`, un `a:path` o el `a:fillToRect` de este; false si no
// es ninguno. El que sale de una esquina es, para el editor, uno en diagonal.
func (d *degradadoDML) orientar(t xml.StartElement) bool {
	mil := func(a string) float64 { return float64(atoiDefault(attrLocal(t, a), 0)) / 100000 }
	switch t.Name.Local {
	case "gs":
		d.en = mil("pos")
	case "lin":
		d.giro = float64(atoiDefault(attrLocal(t, "ang"), 0)) / 60000
	case "path":
		d.radial = true
	case "fillToRect":
		x, y := 0.5-(mil("l")+1-mil("r"))/2, 0.5-(mil("t")+1-mil("b"))/2 // de su foco al centro
		if math.Hypot(x, y) > 0.25 {
			d.radial, d.giro = false, math.Atan2(y, x)*180/math.Pi
		}
	default:
		return false
	}
	return true
}

// texto es como lo guarda el editor, sobre ese fondo; "" si es liso o no cabe.
func (d degradadoDML) texto(fondo rgbDML) string {
	g := escena.Degradado{Radial: d.radial}
	if !d.radial {
		g.Giro = giroEntero(d.giro)
	}
	liso := true
	for _, p := range d.paradas {
		c := "#" + p.c.sobre(fondo).hex()
		g.Paradas = append(g.Paradas, escena.Parada{Color: c, En: int(math.Round(acotar(p.pos, 0, 1) * 100))})
		liso = liso && c == g.Paradas[0].Color
	}
	if liso {
		return ""
	}
	return escena.SanearDegradado(g.String())
}

// giroEntero son unos grados de 0 a 359.
func giroEntero(g float64) int {
	return ((int(math.Round(math.Mod(g, 360))) % 360) + 360) % 360
}

// --- LibreOffice ---

// nombreDegradadoODF es el de su definición.
func nombreDegradadoODF(d escena.Degradado) string {
	return "Sytue_20_" + strings.Trim(escena.PinturaDe(d.String()), "url(#)")
}

// rellenoFormaODF son los atributos del relleno de una forma; apunta en `usados` el degradado.
func rellenoFormaODF(relleno string, usados map[string]bool) string {
	c := shapeColor(relleno, shapeFillDefault)
	if c == "" {
		return `draw:fill="none" `
	}
	if d, ok := escena.LeerDegradado(relleno); ok {
		usados[d.String()] = true
		return `draw:fill="gradient" draw:fill-color="#` + c + `" draw:fill-gradient-name="` + nombreDegradadoODF(d) + `" `
	}
	return `draw:fill="solid" draw:fill-color="#` + c + `" `
}

// degradadosODF son las definiciones de los usados, para los estilos comunes. El giro de ODF va al
// revés que el reloj y el 0 es de arriba abajo; uno radial empieza por fuera.
func degradadosODF(usados map[string]bool) string {
	var b strings.Builder
	for _, t := range slices.Sorted(maps.Keys(usados)) {
		d, _ := escena.LeerDegradado(t)
		tipo, ps := `draw:style="linear" draw:angle="`+strconv.Itoa(giroEntero(float64(90-d.Giro)))+`deg"`, slices.Clone(d.Paradas)
		if d.Radial {
			tipo = `draw:style="radial" draw:cx="50%" draw:cy="50%"`
			slices.Reverse(ps)
			for i := range ps {
				ps[i].En = 100 - ps[i].En
			}
		}
		n := len(ps) - 1
		b.WriteString(`<draw:gradient draw:name="` + nombreDegradadoODF(d) + `" ` + tipo + ` draw:border="0%" draw:start-color="` + ps[0].Color +
			`" draw:end-color="` + ps[n].Color + `" draw:start-intensity="100%" draw:end-intensity="100%"`)
		if n == 1 && ps[0].En == 0 && ps[1].En == 100 {
			b.WriteString(`/>`)
			continue
		}
		b.WriteString(` xmlns:loext="urn:org:documentfoundation:names:experimental:office:xmlns:loext:1.0">`)
		for _, p := range ps {
			b.WriteString(`<loext:gradient-stop svg:offset="` + numeroXML(float64(p.En)/100) + `" loext:color-type="rgb" loext:color-value="` + p.Color + `"/>`)
		}
		b.WriteString(`</draw:gradient>`)
	}
	return b.String()
}

// conDegradadosODF los pone en un styles.xml ya escrito.
func conDegradadosODF(estilos string, usados map[string]bool) string {
	defs := degradadosODF(usados)
	if defs == "" {
		return estilos
	}
	if strings.Contains(estilos, `</office:styles>`) {
		return strings.Replace(estilos, `</office:styles>`, defs+`</office:styles>`, 1)
	}
	return strings.Replace(estilos, `<office:automatic-styles>`, `<office:styles>`+defs+`</office:styles><office:automatic-styles>`, 1)
}

// prefijoDegradado es con el que se guarda una definición entre los estilos de su parte.
const prefijoDegradado = "draw:gradient "

// degradadoODF lee un `draw:gradient` ya abierto, hasta su cierre, como lo guarda el editor; "" si
// no se sabe leer.
func degradadoODF(dec *xml.Decoder, se xml.StartElement) string {
	var n xnode
	if dec.DecodeElement(&n, &se) != nil {
		return ""
	}
	type parada struct {
		en    float64
		color string
	}
	ps := []parada{{0, normalizeColor(n.attr("start-color"))}, {1, normalizeColor(n.attr("end-color"))}}
	var propias []parada
	for i := range n.Kids {
		if k := &n.Kids[i]; k.XMLName.Local == "gradient-stop" {
			propias = append(propias, parada{acotar(atof(k.attr("offset")), 0, 1), normalizeColor(k.attr("color-value"))})
		}
	}
	if len(propias) > 1 && !slices.ContainsFunc(propias, func(p parada) bool { return p.color == "" }) {
		ps = propias
	}
	borde := acotar(atof(strings.TrimSuffix(n.attr("border"), "%"))/100, 0, 1)
	estilo := cmp.Or(n.attr("style"), "linear")
	d := escena.Degradado{Radial: estilo != "linear" && estilo != "axial"}
	poner := func(en float64, color string) {
		d.Paradas = append(d.Paradas, escena.Parada{Color: "#" + color, En: int(math.Round(en * 100))})
	}
	for _, p := range ps {
		en := borde + (1-borde)*p.en
		switch {
		case d.Radial:
			poner(1-en, p.color)
		case estilo == "axial": // de los dos lados al medio
			poner(en/2, p.color)
			if en < 1 {
				poner(1-en/2, p.color)
			}
		default:
			poner(en, p.color)
		}
	}
	if !d.Radial {
		d.Giro = giroEntero(90 - gradosODF(n.attr("angle")))
	}
	return escena.SanearDegradado(d.String())
}

// gradosODF es un ángulo en grados: sin unidad son décimas, que es como lo escribe LibreOffice.
func gradosODF(v string) float64 {
	for _, u := range []struct {
		sufijo string
		k      float64
	}{{"deg", 1}, {"grad", 0.9}, {"rad", 180 / math.Pi}, {"", 0.1}} {
		if n, ok := strings.CutSuffix(strings.TrimSpace(v), u.sufijo); ok {
			return atof(n) * u.k
		}
	}
	return 0
}

// rellenoLeido es el relleno de una caja para una figura de Docus: su degradado o su color.
func rellenoLeido(relleno string) string {
	return cmp.Or(escena.SanearDegradado(relleno), enHex(normalizeColor(relleno)))
}
