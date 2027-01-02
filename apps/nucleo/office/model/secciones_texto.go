// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Las secciones protegidas de Docus (proteccion_secciones.go) en un fichero: en Word, un control
// de contenido bloqueado (§17.5.2: w:sdt con w:lock sdtContentLocked) alrededor de sus bloques; en
// ODF, un text:section con text:protected. Viaja su identificador, NO quiénes pueden cambiarla: son
// identificadores de personas y de grupos de la organización, y el fichero sale de ella. Al volver,
// la sección sigue cerrada para todos menos para su propietario, que elige otra vez.
//
// En el modelo son dos marcas entre bloques: una con `seccion` la abre y una con `finSeccion` la
// cierra.

const (
	// prefijoSeccion es lo que distingue una sección de Docus: va en el w:tag y en el text:name.
	prefijoSeccion = "sytue-seccion:"
	maxTagDocx     = 64 // lo que admite Word en w:tag
)

// envuelveBloques dice si un elemento del cuerpo puede ser un envoltorio de bloques: dentro de una
// tabla o de una lista ni Word ni el editor lo admiten, y su contenido va seguido.
func envuelveBloques(n *html.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.DataAtom == atom.Td || p.DataAtom == atom.Th || p.DataAtom == atom.Li {
			return false
		}
	}
	return true
}

// seccionDeNodo es el identificador de un <section data-sytue-seccion> del cuerpo; "" si no lo es.
func seccionDeNodo(n *html.Node) string {
	id := attr(n, atrSeccion)
	if n.DataAtom != atom.Section || !reIDSeccion.MatchString(id) || !envuelveBloques(n) {
		return ""
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if hasAttr(p, atrSeccion) {
			return "" // dentro de otra: manda la de fuera
		}
	}
	return id
}

func (b xblock) esMarcaDeSeccion() bool { return b.seccion != "" || b.finSeccion }

// vecino es el bloque más cercano a i en esa dirección (1 o -1) sin contar las marcas de las
// secciones protegidas; el cero si no hay.
func vecino(blocks []xblock, i, paso int) xblock {
	for i += paso; i >= 0 && i < len(blocks); i += paso {
		if !blocks[i].esMarcaDeSeccion() {
			return blocks[i]
		}
	}
	return xblock{}
}

// abrirProteccionDocx abre el control de contenido de la sección id.
func abrirProteccionDocx(id string) string {
	tag := ""
	if len(prefijoSeccion+id) <= maxTagDocx {
		tag = `<w:tag w:val="` + prefijoSeccion + id + `"/>`
	}
	return `<w:sdt><w:sdtPr>` + tag + `<w:lock w:val="sdtContentLocked"/></w:sdtPr><w:sdtContent>`
}

const cerrarProteccionDocx = `</w:sdtContent></w:sdt>`

// controlesDocx son los controles de contenido de bloque (w:sdt) abiertos: los que no dejan cambiar
// lo de dentro son secciones protegidas, también los de un documento hecho en Word.
type controlesDocx struct {
	bloqueado bool   // el último w:sdtPr leído bloquea su contenido
	tag       string // su w:tag
	portada   bool   // es una portada de las de Word
	enPortada int    // cuántos había abiertos con la portada, contándola
	abiertos  []bool // por cada w:sdtContent abierto, si es una sección
}

// leerSdtPr lee el w:tag y el w:lock de un w:sdtPr ya abierto.
func (c *controlesDocx) leerSdtPr(dec *xml.Decoder) {
	c.bloqueado, c.tag, c.portada = false, "", false
	for {
		tok, err := dec.Token()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tag":
				c.tag = attrLocal(t, "val")
			case "lock":
				v := attrLocal(t, "val")
				c.bloqueado = v == "sdtContentLocked" || v == "contentLocked"
			case "docPartObj":
				var o struct {
					Galeria struct {
						Val string `xml:"val,attr"`
					} `xml:"docPartGallery"`
				}
				c.portada = dec.DecodeElement(&o, &t) == nil && o.Galeria.Val == galeriaDePortadas
				continue
			}
			_ = dec.Skip()
		case xml.EndElement:
			return
		}
	}
}

// abrir entra en un elemento de un control de contenido: de su w:sdtPr toma lo que hace falta, y de
// su w:sdtContent devuelve la marca de la sección, si lo es. Solo la de más afuera, que en el editor
// una no va dentro de otra.
func (c *controlesDocx) abrir(dec *xml.Decoder, elemento string) xblock {
	switch elemento {
	case "sdtPr":
		c.leerSdtPr(dec)
	case "sdtContent":
		es := c.bloqueado && !slices.Contains(c.abiertos, true)
		c.abiertos, c.bloqueado = append(c.abiertos, es), false
		if c.portada {
			c.portada, c.enPortada = false, len(c.abiertos)
		}
		if es {
			return xblock{seccion: idDeSeccion(c.tag)}
		}
	}
	return xblock{}
}

// cerrar sale de un elemento: con el w:sdtContent de una sección, devuelve la marca de su final.
func (c *controlesDocx) cerrar(elemento string) xblock {
	n := len(c.abiertos)
	if n == 0 || elemento != "sdtContent" {
		return xblock{}
	}
	es := c.abiertos[n-1]
	c.abiertos = c.abiertos[:n-1]
	cierre := xblock{finSeccion: es, portada: n == c.enPortada}
	if cierre.portada {
		c.enPortada = 0
	}
	return cierre
}

// idDeSeccion es el identificador que dice el nombre de una sección en el fichero; «s» si no lo
// puso Docus (encajarSecciones lo hace único).
func idDeSeccion(nombre string) string {
	if id, ok := strings.CutPrefix(nombre, prefijoSeccion); ok && reIDSeccion.MatchString(id) {
		return id
	}
	return "s"
}

// envoltorio es un elemento que va alrededor de los bloques [desde, hasta).
type envoltorio struct {
	desde, hasta int
	id           string // de la sección protegida; "" son unas columnas
	abre         xblock // el <div> de las columnas
}

// encajarSecciones cambia las marcas de las secciones protegidas por su <section>, bien encajado
// con las columnas. En Word los dos no son un árbol: el corte de unas columnas va en el último
// párrafo de ellas, dentro del control de contenido que las rodea o al revés. Una sección que solo
// se cruza a medias con unas columnas se parte en dos, para no dejar nada sin proteger.
func encajarSecciones(blocks []xblock) []xblock {
	if !slices.ContainsFunc(blocks, func(b xblock) bool { return b.esMarcaDeSeccion() || b.hoja > 0 }) {
		return blocks
	}
	var cont []xblock
	var cols, secs []envoltorio
	colAbierta := false
	for _, b := range blocks {
		switch {
		case b.seccion != "":
			secs = append(secs, envoltorio{desde: len(cont), hasta: -1, id: b.seccion})
		case b.finSeccion:
			if n := len(secs); n > 0 && secs[n-1].hasta < 0 {
				secs[n-1].hasta = len(cont)
			}
		case strings.HasPrefix(b.raw, abreColumnas):
			cols, colAbierta = append(cols, envoltorio{desde: len(cont), abre: b}), true
		case b.raw == cerrarColumnas.raw && colAbierta:
			cols[len(cols)-1].hasta, colAbierta = len(cont), false
		default:
			cont = append(cont, b)
		}
	}
	cols = porHojas(cols, cont)
	secs = partirSecciones(porHojas(secs, cont), cols)
	todos := append(slices.Clone(cols), secs...)
	out := make([]xblock, 0, len(cont)+2*len(todos))
	for i := 0; i <= len(cont); i++ {
		out = append(out, cierresEn(todos, i)...)
		out = append(out, aperturasEn(todos, i)...)
		if i < len(cont) {
			out = append(out, cont[i])
		}
	}
	return out
}

// porHojas parte los envoltorios en los que empieza una hoja (hojas.go), que no va dentro de nada.
func porHojas(es []envoltorio, cont []xblock) []envoltorio {
	out := make([]envoltorio, 0, len(es))
	for _, e := range es {
		if e.hasta < 0 {
			e.hasta = len(cont)
		}
		entero := true
		for i := e.desde; i < e.hasta; i++ {
			if cont[i].hoja == 0 {
				continue
			}
			if e.desde < i {
				trozo := e
				trozo.hasta = i
				out = append(out, trozo)
			}
			e.desde, entero = i+1, false
		}
		if entero || e.desde < e.hasta {
			out = append(out, e)
		}
	}
	return out
}

// partirSecciones quita las secciones vacías, parte las que se cruzan con unas columnas y da a cada
// una un identificador que no repite otra.
func partirSecciones(secs, cols []envoltorio) []envoltorio {
	var out []envoltorio
	vistos := map[string]bool{}
	for _, s := range secs {
		cortes := []int{s.desde}
		for _, c := range cols {
			if s.desde < c.desde && c.desde < s.hasta && s.hasta < c.hasta {
				cortes = append(cortes, c.desde)
			}
			if c.desde < s.desde && s.desde < c.hasta && c.hasta < s.hasta {
				cortes = append(cortes, c.hasta)
			}
		}
		slices.Sort(cortes)
		cortes = append(slices.Compact(cortes), s.hasta)
		for k := 1; k < len(cortes); k++ {
			if p := (envoltorio{desde: cortes[k-1], hasta: cortes[k], id: idLibre(s.id, vistos)}); p.desde < p.hasta {
				vistos[p.id] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// idLibre es id, o id con un número detrás si ya está cogido.
func idLibre(id string, vistos map[string]bool) string {
	libre := id
	for n := 2; vistos[libre]; n++ {
		suf := "-" + strconv.Itoa(n)
		libre = id[:min(len(id), 64-len(suf))] + suf
	}
	return libre
}

// aperturasEn son los envoltorios que empiezan en i, el más largo por fuera; a igual tramo, las
// columnas.
func aperturasEn(todos []envoltorio, i int) []xblock {
	var abren []envoltorio
	for _, e := range todos {
		if e.desde == i {
			abren = append(abren, e)
		}
	}
	slices.SortStableFunc(abren, func(a, b envoltorio) int { return cmp.Compare(b.hasta, a.hasta) })
	var out []xblock
	for _, e := range abren {
		switch {
		case e.id != "":
			out = append(out, xblock{raw: `<section ` + atrSeccion + `="` + e.id + `">`})
		case e.hasta == i: // unas columnas sin nada
			out = append(out, e.abre, cerrarColumnas)
		default:
			out = append(out, e.abre)
		}
	}
	return out
}

// cierresEn son los envoltorios que acaban en i, del de dentro al de fuera.
func cierresEn(todos []envoltorio, i int) []xblock {
	var cierran []envoltorio
	for _, e := range todos {
		if e.hasta == i && e.desde < i {
			cierran = append(cierran, e)
		}
	}
	slices.SortStableFunc(cierran, func(a, b envoltorio) int {
		// A igual tramo, la sección va dentro: cierra antes.
		return cmp.Or(cmp.Compare(b.desde, a.desde), cmp.Compare(b.id, a.id))
	})
	var out []xblock
	for _, e := range cierran {
		if e.id != "" {
			out = append(out, xblock{raw: "</section>"})
		} else {
			out = append(out, cerrarColumnas)
		}
	}
	return out
}
