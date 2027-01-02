// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"math"
	"strconv"
	"strings"
)

// Una caja de texto que es una tabla sale al .pptx como tabla de PowerPoint (`a:tbl`, ECMA-376
// §21.1.3.13), con sus celdas combinadas, su relleno, sus bordes y su alineación vertical.
// pptx_tabla.go la lee de vuelta.

// tablaDeCaja es la tabla de una caja de texto que no lleva nada más (los párrafos vacíos que
// el editor deja alrededor no cuentan); nil si no es eso.
func tablaDeCaja(b slideBox) *xtable {
	if (b.Kind != "" && b.Kind != "text") || !strings.Contains(b.HTML, "<table") {
		return nil
	}
	var t *xtable
	for _, bl := range bloquesHTML(b.HTML) {
		switch {
		case bl.table != nil && t == nil:
			t = bl.table
		case bl.table != nil, bl.para != nil && strings.TrimSpace(bl.para.plain()) != "":
			return nil
		}
	}
	if t == nil || t.cols == 0 {
		return nil
	}
	return t
}

// altoFilaTabla es el alto mínimo de una fila de una línea en el editor, en px: PowerPoint
// agranda la fila que lo necesite.
const altoFilaTabla = 34

// tabla escribe una caja que es una tabla como `p:graphicFrame`.
func (pb *pptxBuild) tabla(id int, box slideBox, t *xtable, rels *relSet) string {
	pb.alfa = alfaDML(opacidadCaja(box))
	defer func() { pb.alfa = "" }()
	w, h := emu(box.W, pb.w), emu(box.H, pb.h)
	var b strings.Builder
	b.WriteString(pb.marcoDML(id, "Table", box, rels))
	b.WriteString(`<a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table"><a:tbl>`)
	conCabecera := true
	for _, c := range t.rows[0] {
		conCabecera = conCabecera && (c.header || c.covered)
	}
	switch {
	case t.estilo.Hay():
		if pb.estilosTabla == nil {
			pb.estilosTabla = map[string]bool{}
		}
		pb.estilosTabla[t.estilo.ID()] = true
		b.WriteString(tblPrPptx(t.estilo))
		if pb.alfa == "" { // la transparencia de la caja no cabe en un estilo: va en cada celda
			t = t.sinLoDelEstilo()
		}
	case conCabecera:
		b.WriteString(`<a:tblPr firstRow="1"/>`)
	default:
		b.WriteString(`<a:tblPr/>`)
	}
	b.WriteString(`<a:tblGrid>`)
	for _, a := range anchosDeTabla(t, w, float64(w)/emuPorPunto) {
		b.WriteString(`<a:gridCol w="` + strconv.Itoa(a) + `"/>`)
	}
	b.WriteString(`</a:tblGrid>`)
	alto := strconv.Itoa(min(h/len(t.rows), altoFilaTabla*emuPorPunto))
	for r, fila := range t.rows {
		b.WriteString(`<a:tr h="` + alto + `">`)
		for k, c := range fila {
			b.WriteString(pb.celda(c, r, k, rels, t.estilo.Hay()))
		}
		b.WriteString(`</a:tr>`)
	}
	b.WriteString(`</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`)
	return b.String()
}

// marcoDML abre un `p:graphicFrame` hasta su `a:graphic`, que se cierra fuera.
func (pb *pptxBuild) marcoDML(id int, nombre string, box slideBox, rels *relSet) string {
	return `<p:graphicFrame><p:nvGraphicFramePr>` + cNvPr(id, nombre, box, rels) +
		`<p:cNvGraphicFramePr><a:graphicFrameLocks noGrp="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr>` +
		`<p:xfrm><a:off x="` + strconv.Itoa(emu(box.X, pb.w)) + `" y="` + strconv.Itoa(emu(box.Y, pb.h)) +
		`"/><a:ext cx="` + strconv.Itoa(emu(box.W, pb.w)) + `" cy="` + strconv.Itoa(emu(box.H, pb.h)) + `"/></p:xfrm><a:graphic>`
}

// anchosDeTabla reparte el ancho de la tabla (`total`, en EMU; `px`, en px del escenario) entre
// sus columnas como el editor: las que dicen el suyo se lo quedan y las demás se reparten lo que
// sobra.
func anchosDeTabla(t *xtable, total int, px float64) []int {
	pesos := make([]float64, t.cols)
	suma, sinDecir := 0.0, 0
	for k := range pesos {
		for _, fila := range t.rows {
			if c := fila[k]; !c.covered && max(c.colspan, 1) == 1 {
				if pesos[k] = anchoCSS(c.css, px); pesos[k] > 0 {
					break
				}
			}
		}
		suma += pesos[k]
		if pesos[k] == 0 {
			sinDecir++
		}
	}
	if sinDecir > 0 {
		cada := max(1-suma, 0.05*float64(sinDecir)) / float64(sinDecir)
		for k, p := range pesos {
			if p == 0 {
				pesos[k] = cada
				suma += cada
			}
		}
	}
	out := make([]int, t.cols)
	resto := total
	for k, p := range pesos {
		out[k] = max(1, int(math.Round(p/suma*float64(total))))
		resto -= out[k]
	}
	out[len(out)-1] = max(1, out[len(out)-1]+resto)
	return out
}

// anchoCSS es el `width` de una celda en fracción de la tabla, que mide `px`; 0 si no lo dice.
func anchoCSS(css string, px float64) float64 {
	for _, d := range declaracionesCSS(css) {
		if d[0] != "width" {
			continue
		}
		if p, ok := strings.CutSuffix(d[1], "%"); ok {
			v, _ := strconv.ParseFloat(p, 64)
			return acotar(v/100, 0, 1)
		}
		p, _ := strings.CutSuffix(d[1], "px")
		if v, err := strconv.ParseFloat(p, 64); err == nil && px > 0 {
			return acotar(v/px, 0, 1)
		}
	}
	return 0
}

// estiloCSS son las declaraciones de un `style` por su nombre.
func estiloCSS(css string) map[string]string {
	estilo := map[string]string{}
	for _, d := range declaracionesCSS(css) {
		estilo[d[0]] = d[1]
	}
	return estilo
}

// ladosDML son los bordes de una celda en el orden que pide el esquema.
var ladosDML = [4][2]string{{"lnL", "left"}, {"lnR", "right"}, {"lnT", "top"}, {"lnB", "bottom"}}

// celda escribe una `a:tc`. Las que quedan debajo de una combinada van vacías y marcadas. conEstilo es que
// los bordes que no dice son los del estilo de su tabla.
func (pb *pptxBuild) celda(c xcell, r, k int, rels *relSet, conEstilo bool) string {
	if c.covered {
		m := ""
		if c.ocol < k {
			m += ` hMerge="1"`
		}
		if c.orow < r {
			m += ` vMerge="1"`
		}
		return `<a:tc` + m + `><a:txBody><a:bodyPr/><a:lstStyle/><a:p/></a:txBody><a:tcPr/></a:tc>`
	}
	attrs := ""
	cs, rs := c.span()
	if rs > 1 {
		attrs += ` rowSpan="` + strconv.Itoa(rs) + `"`
	}
	if cs > 1 {
		attrs += ` gridSpan="` + strconv.Itoa(cs) + `"`
	}
	blocks := make([]xblock, len(c.paras))
	for i := range c.paras {
		p := c.paras[i]
		if c.header {
			p.runs = append([]xrun(nil), p.runs...)
			for j := range p.runs {
				p.runs[j].b = true // un <th> va en negrita
			}
		}
		blocks[i] = xblock{para: &p}
	}
	var pr, lineas, relleno strings.Builder
	estilo := estiloCSS(c.css)
	if a := map[string]string{"middle": "ctr", "bottom": "b"}[estilo["vertical-align"]]; a != "" {
		pr.WriteString(` anchor="` + a + `"`)
	}
	for _, l := range ladosDML {
		if conEstilo && estilo["border-"+l[1]] == "" && estilo["border"] == "" {
			continue
		}
		lineas.WriteString(pb.bordeDeCelda(l[0], estilo, l[1]))
	}
	if hex := normalizeColor(cmp.Or(estilo["background-color"], estilo["background"])); hex != "" {
		relleno.WriteString(`<a:solidFill><a:srgbClr val="` + hex + `">` + pb.alfa + `</a:srgbClr></a:solidFill>`)
	}
	return `<a:tc` + attrs + `><a:txBody><a:bodyPr/><a:lstStyle/>` + pb.parrafos(blocks, rels, false) + `</a:txBody>` +
		`<a:tcPr marL="101600" marR="101600" marT="50800" marB="50800"` + pr.String() + `>` + lineas.String() + relleno.String() + `</a:tcPr></a:tc>`
}

// bordeDeCelda es el borde de un lado de la celda: el que dice su CSS o, si no dice ninguno en
// todo el contorno, el fino de las tablas del editor.
func (pb *pptxBuild) bordeDeCelda(tag string, estilo map[string]string, lado string) string {
	grosor, color, dicho := bordeCSS(estilo, lado)
	if !dicho {
		return `<a:` + tag + ` w="12700"><a:solidFill><a:schemeClr val="tx1"><a:alpha val="35000"/></a:schemeClr></a:solidFill></a:` + tag + `>`
	}
	if grosor <= 0 {
		return `<a:` + tag + ` w="12700"><a:noFill/></a:` + tag + `>`
	}
	pinta := `<a:schemeClr val="tx1">` + pb.alfa + `</a:schemeClr>`
	if color != "" {
		pinta = `<a:srgbClr val="` + color + `">` + pb.alfa + `</a:srgbClr>`
	}
	return `<a:` + tag + ` w="` + emuPx(acotar(grosor, 0.25, grosorMax)) + `"><a:solidFill>` + pinta + `</a:solidFill></a:` + tag + `>`
}

// bordeCSS es el grosor (px) y el color («RRGGBB»; "" es la tinta) del borde de un lado de una celda
// según su CSS. dicho es false si la celda no dice ninguno en todo el contorno; si solo dice los de
// otros lados, este no lleva.
func bordeCSS(estilo map[string]string, lado string) (grosor float64, color string, dicho bool) {
	v, dicho := estilo["border-"+lado]
	if !dicho {
		v, dicho = estilo["border"]
	}
	if !dicho {
		for _, l := range ladosDML {
			if _, ok := estilo["border-"+l[1]]; ok {
				return 0, "", true
			}
		}
		return 0, "", false
	}
	grosor = 1
	for _, p := range camposCSS(v) {
		if n, ok := strings.CutSuffix(p, "px"); ok {
			if x, err := strconv.ParseFloat(n, 64); err == nil {
				grosor = x
			}
		} else if hex := normalizeColor(p); hex != "" {
			color = hex
		} else if p == "none" || p == "transparent" {
			grosor = 0
		}
	}
	return grosor, color, true
}

// camposCSS parte un valor compuesto por espacios sin romper un `rgb(1, 2, 3)`.
func camposCSS(v string) []string {
	hondo := 0
	return strings.FieldsFunc(strings.TrimSpace(v), func(r rune) bool {
		switch r {
		case '(':
			hondo++
		case ')':
			hondo--
		}
		return r == ' ' && hondo == 0
	})
}
