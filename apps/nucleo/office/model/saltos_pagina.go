// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"

	"golang.org/x/net/html"
)

// Los saltos de página del documento: en el editor, un bloque suyo; en un .docx, un párrafo con su
// w:br (§17.3.3.1), y en un .odt, el fo:break-before del párrafo o de la tabla que le sigue (§20.184
// de ODF 1.3). Uno justo delante de una sección no se escribe: la sección ya empieza página.

// htmlSaltoPagina es el que pone el editor (PAGE_BREAK_HTML, en Insertar.tsx).
const htmlSaltoPagina = `<div data-page-break="" contenteditable="false" ` +
	`style="page-break-after:always;break-after:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"></div>`

// AtributoPortada es el del salto con el que acaba la portada del documento (`canvas/portada.ts`): lo de
// delante es la portada. En Word va en el control de contenido de las suyas (§17.5.2.12), que es con lo que
// «Quitar portada actual» la reconoce; ODF no las distingue y vuelve como texto corriente.
const AtributoPortada = "data-portada"

// HTMLSaltoDePortada es ese salto.
const HTMLSaltoDePortada = `<div data-page-break="" ` + AtributoPortada + `="" contenteditable="false" ` +
	`style="page-break-after:always;break-after:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"></div>`

const (
	galeriaDePortadas = "Cover Pages"
	abrirPortadaDocx  = `<w:sdt><w:sdtPr><w:docPartObj><w:docPartGallery w:val="` + galeriaDePortadas +
		`"/><w:docPartUnique/></w:docPartObj></w:sdtPr><w:sdtContent>`
)

// saltoDePortada dice si un salto cierra la portada: el primero que lo dice, y sin una sección, unas columnas
// ni una hoja con su papel por delante, que no caben en un control de contenido.
func saltoDePortada(n *html.Node, antes []xblock) bool {
	return hasAttr(n, AtributoPortada) && !slices.ContainsFunc(antes, func(b xblock) bool {
		return b.portada || b.esMarcaDeSeccion() || b.hoja > 0 || b.cols > 0
	})
}

// ponerPortada marca el último salto leído como el de la portada, que acaba de cerrarse.
func ponerPortada(blocks []xblock, cierre xblock) {
	if !cierre.portada {
		return
	}
	for i := len(blocks) - 1; i >= 0; i-- {
		if blocks[i].pagina {
			blocks[i].portada = true
			return
		}
	}
}

// sinSaltosDeMas quita los que van justo delante de una sección.
func sinSaltosDeMas(blocks []xblock) []xblock {
	out := blocks[:0:0]
	for i, b := range blocks {
		if !b.pagina || !slices.ContainsFunc(blocks[i+1:min(i+2, len(blocks))], func(b xblock) bool { return b.hoja > 0 }) {
			out = append(out, b)
		}
	}
	return out
}

// cortarPorSaltos parte un párrafo por sus saltos de página: lo de antes del primero y lo que sigue a
// cada uno. Uno de un cuadro de texto, que no se parte entre páginas, se queda como está.
func (p xpara) cortarPorSaltos(tiene bool) (antes xpara, resto []xpara) {
	if !tiene || p.marco != "" {
		return p, nil
	}
	todos := p.runs
	partes := []xpara{p}
	partes[0].runs = nil
	for _, r := range todos {
		u := &partes[len(partes)-1]
		if !r.salto {
			u.runs = append(u.runs, r)
			continue
		}
		p.runs, p.id, p.list = nil, "", ""
		partes = append(partes, p)
	}
	return partes[0], partes[1:]
}

// ponerTrasSaltos pone lo que sigue a cada salto de un párrafo con el salto delante. Devuelve el último
// párrafo puesto (nil si solo hay saltos) y dónde empieza la última página.
func ponerTrasSaltos(blocks []xblock, resto []xpara) (out []xblock, previo *xpara, inicioPag int) {
	for i := range resto {
		blocks, previo = append(blocks, xblock{pagina: true}), nil
		inicioPag = len(blocks)
		if q := &resto[i]; !q.sinNada() {
			blocks, previo = append(blocks, xblock{para: q}), q
		}
	}
	return blocks, previo, inicioPag
}

// tipoDeSalto es el atributo del w:br de un salto de página.
func (r xrun) tipoDeSalto() string {
	if r.salto {
		return ` w:type="page"`
	}
	return ""
}

// sinNada dice si un párrafo no tiene más que blancos: solo estaba para llevar un salto.
func (p xpara) sinNada() bool {
	return p.id == "" && !slices.ContainsFunc(p.runs, func(r xrun) bool { return r.brk || !sinTexto(r) })
}
