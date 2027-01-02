// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// El texto de una caja en el PDF, con la hoja de estilo de las cajas del editor (BOX_CSS de
// SlidesCanvas.tsx, que la app nativa repite en `hojaCaja`).

const (
	tamCuerpoCaja  = 20.0
	interlineaCaja = 1.25
	margenBloque   = 0.3 // en partes del cuerpo, debajo de un párrafo o de una lista
	sangriaCaja    = 3.5 // a los lados de una caja sin margen propio
	sangriaNivel   = 24.0
)

// tamTitular son los tres niveles que la hoja agranda; los demás van como el texto.
var tamTitular = map[string]float64{"Heading1": 44, "Heading2": 30, "Heading3": 24}

// texto pinta el de una caja con esa tinta («RRGGBB»); lo que no cabe se corta por su borde.
func (p *pintorDiapos) texto(b slideBox, mc marcoCaja, tinta string) {
	blocks := parseHTMLDocDe(b.HTML, &rtBuilder{caja: true, vista: true}).blocks
	if len(blocks) == 0 {
		return
	}
	c := pdfdoc.Cuadro{X: mc.x + sangriaCaja, Arriba: mc.arriba, Ancho: max(mc.w-2*sangriaCaja, 1), Alto: mc.h, Vertical: pdfdoc.Centro}
	if b.Kind != "shape" {
		c.Vertical = map[string]pdfdoc.Alineacion{"middle": pdfdoc.Centro, "bottom": pdfdoc.Derecha}[b.VAlign]
		if b.Pad != nil {
			m := acotar(*b.Pad, 0, margenCajaMax)
			c.X, c.Arriba, c.Ancho, c.Alto = mc.x+m, mc.arriba-m, max(mc.w-2*m, 1), max(mc.h-2*m, 1)
		}
	}
	for _, blk := range blocks {
		switch {
		case blk.para != nil:
			c.Bloques = append(c.Bloques, p.parrafo(*blk.para, tinta, "", false))
		case blk.table != nil && blk.table.cols > 0:
			c.Bloques = append(c.Bloques, pdfdoc.BloqueCuadro{
				Parrafo: pdfdoc.Parrafo{Despues: margenBloque * tamCuerpoCaja}, Tabla: p.tabla(blk.table, c.Ancho, tinta),
			})
		}
	}
	p.d.Cuadro(c, pdfdoc.RectPDF(mc.x, mc.arriba, mc.w, mc.h))
}

// parrafo es un bloque del texto con el aspecto que le da la hoja. alinear es la alineación del que
// no dice la suya y negrita, la de una celda de cabecera.
func (p *pintorDiapos) parrafo(x xpara, tinta, alinear string, negrita bool) pdfdoc.BloqueCuadro {
	tam, titular := tamTitular[x.style], strings.HasPrefix(x.style, "Heading")
	negrita = negrita || tam > 0
	tam = tamanoDeCSS(x.css, cmp.Or(tam, tamCuerpoCaja))
	alinear = cmp.Or(x.align, alinear)
	b := pdfdoc.BloqueCuadro{
		Parrafo:    pdfdoc.Parrafo{Tam: tam, Alinear: uaAlineacion(alinear), Sangria: x.sangria},
		Familia:    p.familia("", ""),
		Interlinea: interlineaDe(x.css, tam, 1, interlineaCaja),
		Justificar: alinear == "justify",
		Tinta:      tinta,
	}
	if titular {
		b.Rol = "H" + strings.TrimPrefix(x.style, "Heading")
	}
	if x.margen {
		b.Despues = margenBloque * tam
	}
	if x.list != "" {
		b.Nivel, b.Ordenada, b.Marca = x.level+1, x.list == "number", x.rotulo()
		b.Sangria += float64(b.Nivel) * sangriaNivel
		if !b.Ordenada {
			b.Marca = [...]string{"•", "◦", "▪"}[min(x.level, 2)]
		}
	}
	for _, r := range x.runs {
		if r.eq != "" { // dibujada, del tamaño y del color del texto: aquí el «punto» es el px del escenario
			r.tamPt = cmp.Or(r.tam, tam)
			r.color = cmp.Or(r.color, tinta)
			datos, ancho, alto, baja := imagenEcuacion(r)
			b.Fragmentos = append(b.Fragmentos, pdfdoc.Fragmento{Imagen: &pdfdoc.Imagen{Datos: datos, Ancho: ancho, Alto: alto, Baja: baja, Alt: r.text}})
			continue
		}
		if fr, ok := p.tramo(r, tinta, negrita); ok {
			b.Fragmentos = append(b.Fragmentos, fr)
		}
	}
	return b
}

func (p *pintorDiapos) tramo(r xrun, tinta string, negrita bool) (pdfdoc.Fragmento, bool) {
	if r.brk {
		return pdfdoc.Fragmento{Texto: "\n"}, true
	}
	if r.text == "" || r.oculto {
		return pdfdoc.Fragmento{}, false
	}
	texto := r.text
	if r.mayus {
		texto = strings.ToUpper(texto)
	}
	return pdfdoc.Fragmento{
		Texto: texto, Negrita: r.b || negrita && !r.sinB, Cursiva: r.i, Subrayado: r.u, Tachado: r.strike, Raya: r.raya, TachadoDoble: r.tachadoDoble,
		Color: cmp.Or(r.color, tinta), Fondo: r.fondo, Enlace: r.link, Liso: true, Idioma: r.lang,
		Tam: r.tam, Familia: p.familia(r.fuente, r.generica), Indice: map[string]int{"sup": 1, "sub": -1}[r.vert],
		Espaciado: r.espaciado / ptPorPx, Versalitas: r.versalitas, Contorno: r.contorno, Sombra: r.sombra,
	}, true
}

// interlineaDe es el `line-height` de un bloque de ese cuerpo, en partes de él: el que dice su CSS o
// el de serie. px es lo que mide uno en las unidades del cuerpo.
func interlineaDe(css string, tam, px, serie float64) float64 {
	for _, d := range declaracionesCSS(css) {
		if d[0] != "line-height" {
			continue
		}
		v, escala := d[1], 1.0
		if s, ok := strings.CutSuffix(v, "%"); ok {
			v, escala = s, 0.01
		} else if s, ok := strings.CutSuffix(v, "px"); ok {
			v, escala = s, px/tam
		} else if s, ok := strings.CutSuffix(v, "pt"); ok {
			v, escala = s, px/ptPorPx/tam
		}
		if n, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && n > 0 {
			return acotar(n*escala, 0.1, 10)
		}
	}
	return serie
}

// letrasRemate, letrasPalo y letrasFijas son las familias que ofrece el editor, o que traen los
// ficheros, que salen con Liberation Serif, con Liberation Sans y con JetBrains Mono; las demás, con
// la de los documentos.
var letrasRemate = map[string]bool{
	"georgia": true, "times new roman": true, "times": true, "garamond": true, "cambria": true, "palatino": true,
	"palatino linotype": true, "book antiqua": true, "liberation serif": true, "baskerville": true, "didot": true,
}

var letrasPalo = map[string]bool{
	"arial": true, "helvetica": true, "helvetica neue": true, "liberation sans": true, "verdana": true, "tahoma": true,
	"trebuchet ms": true,
}

var letrasFijas = map[string]bool{
	"courier new": true, "courier": true, "jetbrains mono": true, "consolas": true, "menlo": true, "monaco": true,
	"lucida console": true, "cascadia code": true, "cascadia mono": true, "source code pro": true, "liberation mono": true,
}

// familia es la letra del PDF para una de CSS; sin nombre, la del tema.
func (p *pintorDiapos) familia(nombre, generica string) pdfdoc.Familia {
	if nombre == "" && generica == "" {
		nombre, generica = familiaDeCSS(p.th.Font)
	}
	return familiaPDF(nombre, generica)
}

func familiaPDF(nombre, generica string) pdfdoc.Familia {
	nombre = strings.ToLower(nombre)
	switch {
	case letrasRemate[nombre], generica == "serif":
		return pdfdoc.FamiliaRemate
	case letrasFijas[nombre], generica == "monospace":
		return pdfdoc.FamiliaFija
	case letrasPalo[nombre]:
		return pdfdoc.FamiliaPalo
	}
	return pdfdoc.FamiliaDocumento
}

// tabla es una tabla de la caja, que mide `ancho`: con el borde fino de la hoja si no trae estilo, o
// solo con los suyos si lo trae.
func (p *pintorDiapos) tabla(t *xtable, ancho float64, tinta string) *pdfdoc.TablaCuadro {
	out := &pdfdoc.TablaCuadro{}
	for _, w := range anchosDeTabla(t, 100000, ancho) {
		out.Columnas = append(out.Columnas, float64(w))
	}
	conEstilo := strings.Contains(t.css, "border-collapse")
	for _, fila := range t.rows {
		celdas := make([]pdfdoc.CeldaCuadro, len(fila))
		for k, c := range fila {
			celdas[k] = p.celda(c, tinta, conEstilo)
		}
		out.Filas = append(out.Filas, celdas)
	}
	return out
}

func (p *pintorDiapos) celda(c xcell, tinta string, conEstilo bool) pdfdoc.CeldaCuadro {
	borde := pdfdoc.Borde{Grosor: 1, Color: tinta, Opacidad: 0.35}
	if conEstilo {
		borde = pdfdoc.Borde{}
	}
	out, alinear, tinta := celdaPDF(c, tinta, borde)
	for _, x := range c.paras {
		out.Bloques = append(out.Bloques, p.parrafo(x, tinta, alinear, c.header))
	}
	return out
}

// celdaPDF es una celda sin su texto, en px y con lo que dice su CSS; borde es el de la que no trae
// ninguno. alinear y color son los de su texto.
func celdaPDF(c xcell, tinta string, borde pdfdoc.Borde) (out pdfdoc.CeldaCuadro, alinear, color string) {
	if c.covered {
		return pdfdoc.CeldaCuadro{Cubierta: true}, "", tinta
	}
	cs, rs := c.span()
	estilo := estiloCSS(c.css)
	out = pdfdoc.CeldaCuadro{
		Encabezado: c.header, ColSpan: cs, RowSpan: rs,
		Fondo:    normalizeColor(cmp.Or(estilo["background-color"], estilo["background"])),
		Vertical: map[string]pdfdoc.Alineacion{"middle": pdfdoc.Centro, "bottom": pdfdoc.Derecha}[estilo["vertical-align"]],
		Margen:   margenesCSS(estilo["padding"], [4]float64{4, 8, 4, 8}),
	}
	for k, lado := range [4]string{"top", "right", "bottom", "left"} {
		switch grosor, hex, dicho := bordeCSS(estilo, lado); {
		case dicho && grosor > 0:
			out.Bordes[k] = pdfdoc.Borde{Grosor: acotar(grosor, 0.25, grosorMax), Color: cmp.Or(hex, tinta), Opacidad: 1}
		case !dicho:
			out.Bordes[k] = borde
		}
	}
	if c.header { // como lo pone el navegador
		alinear = "center"
	}
	alinear = cmp.Or(map[string]string{"left": "left", "center": "center", "right": "right", "justify": "justify"}[estilo["text-align"]], alinear)
	return out, alinear, cmp.Or(normalizeColor(estilo["color"]), tinta)
}

// margenesCSS lee un `padding` y lo da en px (arriba, derecha, abajo, izquierda); lo que no entiende vale lo
// de serie.
func margenesCSS(v string, serie [4]float64) [4]float64 {
	var n []float64
	for _, f := range strings.Fields(v) {
		x, err := strconv.ParseFloat(strings.TrimSuffix(f, "px"), 64)
		if err != nil {
			var ok bool
			if x, ok = pxDeCSS(f, 12); !ok {
				return serie
			}
		}
		n = append(n, acotar(x, 0, margenCajaMax))
	}
	switch len(n) {
	case 1:
		return [4]float64{n[0], n[0], n[0], n[0]}
	case 2:
		return [4]float64{n[0], n[1], n[0], n[1]}
	case 3:
		return [4]float64{n[0], n[1], n[2], n[1]}
	case 4:
		return [4]float64(n)
	}
	return serie
}

// --- la sombra ---
