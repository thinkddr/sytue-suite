// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// Cómo son las rayas de un subrayado y de un tachado (`efectos.Raya`) en Word, en PowerPoint y en ODF.
// Los tres tienen las seis del editor y su color; de un tachado, Office solo tiene la simple y la doble.

// esDoble dice si el `style` de un `<s>` es el del tachado doble.
func esDoble(css string) bool { return efectos.LeerRaya(css).Clase == efectos.RayaDoble }

var (
	rayasWord = map[string]string{
		"": "single", efectos.RayaDoble: "double", efectos.RayaGruesa: "thick", efectos.RayaPuntos: "dotted",
		efectos.RayaGuiones: "dash", efectos.RayaOndulada: "wave",
	}
	rayasDML = map[string]string{
		"": "sng", efectos.RayaDoble: "dbl", efectos.RayaGruesa: "heavy", efectos.RayaPuntos: "dotted",
		efectos.RayaGuiones: "dash", efectos.RayaOndulada: "wavy",
	}
)

func subrayadoDocx(r efectos.Raya) string {
	color := ""
	if r.Color != "" {
		color = `" w:color="` + r.Color
	}
	return `<w:u w:val="` + rayasWord[r.Clase] + color + `"/>`
}

// claseDeRayaOOXML es la que más se parece a una de Word (ST_Underline, §17.18.99) o de PowerPoint
// (ST_TextUnderlineType, §20.1.10.82).
func claseDeRayaOOXML(v string) string {
	switch {
	case strings.HasPrefix(v, "wav"):
		return efectos.RayaOndulada
	case v == "double", v == "dbl":
		return efectos.RayaDoble
	case v == "thick", v == "heavy":
		return efectos.RayaGruesa
	case strings.HasPrefix(v, "dotted"):
		return efectos.RayaPuntos
	case strings.HasPrefix(v, "d"): // de guiones, largos o con puntos
		return efectos.RayaGuiones
	}
	return ""
}

// colorDeRaya le pone al tramo el del `a:uFill` o el `a:uLn` de su `a:rPr`.
func (p *pptxDec) colorDeRaya(r *xrun, se xml.StartElement) {
	l := lectorDeEfectos{dec: p.dec}
	l.hijos(se, func(t xml.StartElement) bool {
		if !strings.HasSuffix(t.Name.Local, "Fill") {
			return false
		}
		r.raya.Color = p.hexRelleno(p.relleno(t))
		return true
	})
}

// rayasODF son los atributos de las rayas que lleva un tramo.
func (r xrun) rayasODF() string {
	out := ""
	if r.u {
		estilo, ancho, color := "solid", "auto", "font-color"
		switch r.raya.Clase {
		case efectos.RayaDoble:
			out = `style:text-underline-type="double" `
		case efectos.RayaGruesa:
			ancho = "bold"
		case efectos.RayaPuntos:
			estilo = "dotted"
		case efectos.RayaGuiones:
			estilo = "dash"
		case efectos.RayaOndulada:
			estilo = "wave"
		}
		if r.raya.Color != "" {
			color = "#" + r.raya.Color
		}
		out = `style:text-underline-style="` + estilo + `" ` + out + `style:text-underline-width="` + ancho + `" style:text-underline-color="` + color + `" `
	}
	if r.strike {
		out += `style:text-line-through-style="solid" `
		if r.tachadoDoble {
			out += `style:text-line-through-type="double" `
		}
	}
	return out
}

// conRayasODF le pone al tramo cómo son las que dicen esos atributos. Que las lleve lo dicen sus campos.
func (r xrun) conRayasODF(atributos []xml.Attr) xrun {
	if v := atributoODF(atributos, "text-line-through-style"); v != "" {
		r.tachadoDoble = r.strike && atributoODF(atributos, "text-line-through-type") == "double"
	}
	estilo := atributoODF(atributos, "text-underline-style")
	if estilo == "" {
		return r
	}
	r.raya = efectos.Raya{}
	if !r.u {
		return r
	}
	switch {
	case estilo == "wave":
		r.raya.Clase = efectos.RayaOndulada
	case atributoODF(atributos, "text-underline-type") == "double":
		r.raya.Clase = efectos.RayaDoble
	case estilo == "dotted":
		r.raya.Clase = efectos.RayaPuntos
	case strings.Contains(estilo, "dash"):
		r.raya.Clase = efectos.RayaGuiones
	case slices.Contains([]string{"bold", "thick"}, atributoODF(atributos, "text-underline-width")):
		r.raya.Clase = efectos.RayaGruesa
	}
	r.raya.Color = normalizeColor(atributoODF(atributos, "text-underline-color"))
	return r
}

// bajarRayas pasa a los tramos de un párrafo las rayas que le da el estilo que lleva, si no son las
// corrientes: en el editor cada una es de su `<u>` o de su `<s>`. LibreOffice se las pone al párrafo cuando
// son de todo su texto.
func (p odfPropios) bajarRayas(nombre string, par *xpara) {
	ds := leerCSS(par.css)
	raya, _ := valorCSS(ds, "text-decoration")
	todo := xrun{u: strings.Contains(raya, "underline"), strike: strings.Contains(raya, "line-through")}
	for _, s := range slices.Backward(p.cadena(nombre)) {
		todo = todo.conRayasODF(s.Texto.Atributos)
	}
	if todo.raya == (efectos.Raya{}) && !todo.tachadoDoble {
		return
	}
	par.css = cssJunto(slices.DeleteFunc(ds, func(q DeclaracionCSS) bool { return q[0] == "text-decoration" }))
	for i := range par.runs {
		r := &par.runs[i]
		if todo.u && !r.u {
			r.u, r.raya = true, todo.raya
		}
		if todo.strike && !r.strike {
			r.strike, r.tachadoDoble = true, todo.tachadoDoble
		}
	}
}
