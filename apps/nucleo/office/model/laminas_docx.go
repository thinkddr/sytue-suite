// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

const (
	nsWpg = "http://schemas.microsoft.com/office/word/2010/wordprocessingGroup"
)

func emuDePx(px float64) string { return strconv.Itoa(int(math.Round(px * emuPorPx))) }

// lamina escribe una figura en su renglón: una forma de Word, un gráfico con su libro o, si es un
// diagrama, un grupo de formas.
func (w *docxWriter) lamina(img *ximage) {
	ancho, alto := medidasLamina(*img.lamina, w.seccion.anchoTexto())
	id := strconv.Itoa(w.nextRel)
	w.nextRel++
	var nombre, dentro string
	uri, requiere := nsWps, "wps"
	switch l := img.lamina; {
	case l.Grafico != nil:
		w.nGrafico++
		n := strconv.Itoa(w.nGrafico)
		partes, ok := partesDeGrafico(graficoDeFigura(l.Grafico), 11*puntosPorPx, n, "word/")
		if !ok {
			return
		}
		for ruta, datos := range partes {
			w.media[ruta] = datos
		}
		w.imageTypes["xlsx"] = tipoLibro
		w.overrides += `<Override PartName="/word/charts/chart` + n + `.xml" ContentType="` + tipoGrafico + `"/>`
		w.relDefs = append(w.relDefs, `<Relationship Id="rId`+id+`" Type="`+relGrafico+`" Target="charts/chart`+n+`.xml"/>`)
		nombre, uri, requiere = "Gráfico "+id, nsGrafico, ""
		dentro = `<c:chart xmlns:c="` + nsGrafico + `" r:id="rId` + id + `"/>`
	case l.Smart != nil:
		nombre, uri, requiere = nombreSmart(*l.Smart), nsWpg, "wpg"
		var b strings.Builder
		b.WriteString(`<wpg:wgp><wpg:cNvGrpSpPr/><wpg:grpSpPr>` + xfrmDML(0, 0, ancho, alto, true) + `</wpg:grpSpPr>`)
		for i, p := range piezasDeLamina(*l, ancho, alto) {
			n := strconv.Itoa(i + 1)
			b.WriteString(p.wsp(`<wps:cNvPr id="` + n + `" name="Pieza ` + n + `"/>`))
		}
		dentro = b.String() + `</wpg:wgp>`
	default:
		nombre, dentro = nombreDeForma(l.Forma.Tipo), piezasDeLamina(*l, ancho, alto)[0].wsp("")
	}
	dibujo := `<w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="` + emuDePx(ancho) + `" cy="` + emuDePx(alto) + `"/>` +
		`<wp:effectExtent l="0" t="0" r="0" b="0"/><wp:docPr id="` + id + `" name="` + nombre + `" descr="` + xmlEscape(img.alt) + `"/><wp:cNvGraphicFramePr/>` +
		`<a:graphic><a:graphicData uri="` + uri + `">` + dentro + `</a:graphicData></a:graphic></wp:inline></w:drawing>`
	if requiere != "" {
		dibujo = `<mc:AlternateContent xmlns:wpg="` + nsWpg + `"><mc:Choice Requires="` + requiere + `">` + dibujo + `</mc:Choice></mc:AlternateContent>`
	}
	w.body.WriteString(`<w:r>` + dibujo + `</w:r>`)
}

// xfrmDML es el sitio de una forma o, si es un grupo, también el de lo que lleva dentro.
func xfrmDML(x, y, w, h float64, grupo bool) string {
	sitio := func(pre, a, b string) string {
		return `<a:` + pre + a + ` x="` + emuDePx(x) + `" y="` + emuDePx(y) + `"/><a:` + pre + b + ` cx="` + emuDePx(w) + `" cy="` + emuDePx(h) + `"/>`
	}
	out := sitio("", "off", "ext")
	if grupo {
		out += sitio("ch", "Off", "Ext")
	}
	return `<a:xfrm>` + out + `</a:xfrm>`
}

// wsp es la forma de Word de una pieza; `nv` es su nombre, si va en un grupo.
func (p piezaLamina) wsp(nv string) string {
	liso := func(c string) string {
		if c == "" {
			return `<a:noFill/>`
		}
		return `<a:solidFill><a:srgbClr val="` + c + `"/></a:solidFill>`
	}
	geometria, relleno := geometriaDML(p.forma), liso(p.relleno)
	if escena.SanearDegradado(p.relleno) != "" {
		relleno = rellenoFormaDML(p.relleno, 1)
	}
	if p.forma == "" {
		geometria = p.caminoDML()
	}
	texto := ""
	if p.texto != "" {
		jc := "center"
		if p.izquierda {
			jc = "left"
		}
		tam := strconv.Itoa(max(2, int(math.Round(p.letra*puntosPorPx*2))))
		texto = `<wps:txbx><w:txbxContent><w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="288" w:lineRule="auto"/><w:jc w:val="` + jc + `"/></w:pPr>` +
			`<w:r><w:rPr><w:color w:val="` + strings.TrimPrefix(p.tinta, "#") + `"/><w:sz w:val="` + tam + `"/><w:szCs w:val="` + tam + `"/></w:rPr>` +
			`<w:t xml:space="preserve">` + xmlEscape(p.texto) + `</w:t></w:r></w:p></w:txbxContent></wps:txbx>`
	}
	return `<wps:wsp>` + nv + `<wps:cNvSpPr/><wps:spPr>` + xfrmDML(p.x, p.y, p.w, p.h, false) + geometria + relleno +
		`<a:ln w="` + emuDePx(p.grosor) + `" cap="rnd">` + liso(p.trazo) + `<a:round/></a:ln></wps:spPr>` + texto +
		`<wps:bodyPr rot="0" vert="horz" wrap="square" lIns="` + emuDePx(10) + `" tIns="` + emuDePx(6) + `" rIns="` + emuDePx(10) + `" bIns="` + emuDePx(6) +
		`" anchor="ctr"><a:noAutofit/></wps:bodyPr></wps:wsp>`
}

// caminoDML es la geometría de unas líneas sueltas.
func (p piezaLamina) caminoDML() string {
	var b strings.Builder
	b.WriteString(`<a:custGeom><a:avLst/><a:gdLst/><a:ahLst/><a:cxnLst/><a:rect l="0" t="0" r="r" b="b"/><a:pathLst><a:path w="` + emuDePx(p.w) +
		`" h="` + emuDePx(p.h) + `" fill="none">`)
	for _, l := range p.lineas {
		for i, c := range l {
			tag := "lnTo"
			if i == 0 {
				tag = "moveTo"
			}
			b.WriteString(`<a:` + tag + `><a:pt x="` + emuDePx(c.x) + `" y="` + emuDePx(c.y) + `"/></a:` + tag + `>`)
		}
	}
	return b.String() + `</a:path></a:pathLst></a:custGeom>`
}
