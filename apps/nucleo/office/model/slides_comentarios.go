// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/json"
	"encoding/xml"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// # Los comentarios de una presentación en un fichero
//
// Cada hilo va con su diapositiva (`{"slide": id, "text": «Diapositiva 3»}`, que valida
// apps/nucleo/office/ancla). Al exportar:
//
//   - .pptx: los comentarios de ISO/IEC 29500 (`p:cmLst`, con sus autores en
//     `ppt/commentAuthors.xml`), que abren todos los PowerPoint, LibreOffice y Keynote; el hilo va
//     en la extensión de PowerPoint 2013 (`p15:threadingInfo`, [MS-PPTX] 2.4.1.7). Los modernos de
//     Microsoft 365 no los ve un PowerPoint 2019. Los de siempre no tienen «resuelto»: un hilo
//     resuelto no sale, como en las notas de una hoja (sheet_notas.go).
//   - .odp: la anotación de la página que escribe LibreOffice (`officeooo:annotation`), con el hilo
//     y «resuelto» como en un .odt.
//
// Al importar se leen los dos de PowerPoint, los de siempre y los modernos (`p188:cm`), y las
// anotaciones de ODF.

const (
	relComentariosPptx = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/comments"
	relAutoresPptx     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/commentAuthors"
	ctComentariosPptx  = "application/vnd.openxmlformats-officedocument.presentationml.comments+xml"
	ctAutoresPptx      = "application/vnd.openxmlformats-officedocument.presentationml.commentAuthors+xml"
)

// comentariosDe son los comentarios de cada diapositiva, cada hilo con su raíz delante y las
// respuestas colgando de ella. El que no dice cuál es la suya, o es una que ya no está, va en la
// primera, como en un texto el que ha perdido su sitio.
func (m *slidesModel) comentariosDe(cs []Comment, resueltos bool) [][]xcomment {
	out := make([][]xcomment, len(m.Slides))
	raices := map[string]int{} // id del comentario → su raíz en cs
	pos := map[string]int{}
	for i, c := range cs {
		pos[c.ID] = i
	}
	hilos := make([][]int, len(cs))
	for i := range cs {
		r := i
		for range cs {
			p := cs[r].ParentID
			if p == nil {
				break
			}
			j, ok := pos[*p]
			if !ok {
				break
			}
			r = j
		}
		raices[cs[i].ID] = r
		if r != i {
			hilos[r] = append(hilos[r], i)
		}
	}
	for i, c := range cs {
		if raices[c.ID] != i || c.Resolved && !resueltos {
			continue
		}
		k := max(0, slices.IndexFunc(m.Slides, func(s slideT) bool { return s.ID != "" && s.ID == diapoDeAncla(c.Anchor) }))
		raiz := len(out[k])
		out[k] = append(out[k], comentarioDeFichero(c, -1))
		for _, j := range hilos[i] {
			out[k] = append(out[k], comentarioDeFichero(cs[j], raiz))
		}
	}
	return out
}

func comentarioDeFichero(c Comment, padre int) xcomment {
	return xcomment{author: cmp.Or(c.AuthorName, c.AuthorSub), date: c.CreatedAt, paras: strings.Split(c.Body, "\n"), parent: padre, resolved: c.Resolved}
}

// diapoDeAncla es el id de la diapositiva de un comentario; "" si no es de ninguna.
func diapoDeAncla(ancla json.RawMessage) string {
	var a struct {
		Slide string `json:"slide"`
	}
	_ = json.Unmarshal(ancla, &a)
	return a.Slide
}

// --- .pptx ---

// comentariosPptx escribe los comentarios de las diapositivas en su parte, y la de sus autores.
type comentariosPptx struct {
	autores []string
	ultimo  []int // el índice del último comentario de cada autor
}

// comentarios escribe los de la diapositiva n y los relaciona con ella.
func (pb *pptxBuild) comentarios(cs []xcomment, n int, rels *relSet) {
	if len(cs) == 0 {
		return
	}
	nombre := "comment" + strconv.Itoa(n) + ".xml"
	pb.parte("ppt/comments/"+nombre, ctComentariosPptx, pb.coment.lista(cs))
	rels.add(relComentariosPptx, "../comments/"+nombre, "")
}

// parte añade una parte que no es un medio, con su tipo de contenido.
func (pb *pptxBuild) parte(nombre, tipo, cuerpo string) {
	if pb.partes == nil {
		pb.partes = map[string]string{}
	}
	pb.partes[nombre], pb.media[nombre] = tipo, []byte(cuerpo)
}

// firma apunta un comentario más de ese autor: el índice del autor y el suyo.
func (c *comentariosPptx) firma(autor string) (id, idx int) {
	id = slices.Index(c.autores, autor)
	if id < 0 {
		id = len(c.autores)
		c.autores, c.ultimo = append(c.autores, autor), append(c.ultimo, 0)
	}
	c.ultimo[id]++
	return id, c.ultimo[id]
}

func (c *comentariosPptx) lista(cs []xcomment) string {
	const uriHilo = `{C676402C-5697-4E1C-873F-D02D1690AC5C}`
	var b strings.Builder
	b.WriteString(xmlHeader + `<p:cmLst ` + pptxNS + `>`)
	de := make([]string, len(cs)) // autor e índice de cada uno, para que lo citen sus respuestas
	raices := 0
	for i, x := range cs {
		id, idx := c.firma(x.author)
		de[i] = ` authorId="` + strconv.Itoa(id) + `" idx="` + strconv.Itoa(idx) + `"`
		fecha, padre := "", ""
		if !x.date.IsZero() {
			fecha = ` dt="` + x.date.UTC().Format("2006-01-02T15:04:05.000") + `"`
		}
		if x.parent >= 0 {
			padre = `<p15:parentCm` + de[x.parent] + `/>`
		} else {
			raices++
		}
		// En la esquina, un hilo debajo de otro (en 1/576 de pulgada).
		b.WriteString(`<p:cm authorId="` + strconv.Itoa(id) + `"` + fecha + ` idx="` + strconv.Itoa(idx) + `"><p:pos x="10" y="` + strconv.Itoa(10+(raices-1)*146) +
			`"/><p:text>` + xmlEscape(strings.Join(x.paras, "\n")) + `</p:text><p:extLst><p:ext uri="` + uriHilo +
			`"><p15:threadingInfo xmlns:p15="http://schemas.microsoft.com/office/powerpoint/2012/main" timeZoneBias="0">` +
			padre + `</p15:threadingInfo></p:ext></p:extLst></p:cm>`)
	}
	b.WriteString(`</p:cmLst>`)
	return b.String()
}

// autoresDeComentarios escribe la parte de los autores, si ha habido comentarios.
func (pb *pptxBuild) autoresDeComentarios(rels *relSet) {
	if len(pb.coment.autores) == 0 {
		return
	}
	var b strings.Builder
	b.WriteString(xmlHeader + `<p:cmAuthorLst ` + pptxNS + `>`)
	for i, a := range pb.coment.autores {
		n := strconv.Itoa(i)
		b.WriteString(`<p:cmAuthor id="` + n + `" name="` + xmlEscape(a) + `" initials="` + xmlEscape(initials(a)) +
			`" lastIdx="` + strconv.Itoa(pb.coment.ultimo[i]) + `" clrIdx="` + n + `"/>`)
	}
	b.WriteString(`</p:cmAuthorLst>`)
	pb.parte("ppt/commentAuthors.xml", ctAutoresPptx, b.String())
	rels.add(relAutoresPptx, "commentAuthors.xml", "")
}

// leerAutoresPptx son los autores de los comentarios, por su id: los de siempre se numeran y los
// modernos llevan un GUID, así que no se pisan.
func leerAutoresPptx(files map[string][]byte, presRels map[string]string) map[string]string {
	out := map[string]string{}
	for _, target := range presRels {
		if strings.HasSuffix(target, "commentAuthors.xml") || strings.HasSuffix(target, "authors.xml") {
			var lista xnode
			if xml.Unmarshal(files[path.Clean("ppt/"+target)], &lista) == nil {
				for i := range lista.Kids {
					out[lista.Kids[i].attr("id")] = strings.TrimSpace(lista.Kids[i].attr("name"))
				}
			}
		}
	}
	return out
}

// leerComentariosPptx lee los comentarios de una diapositiva, los de siempre y los modernos.
func leerComentariosPptx(files map[string][]byte, slidePath string, autores map[string]string) []*rawComment {
	var out []*rawComment
	for _, r := range parseRelsTyped(files[relsPath(slidePath)]) {
		var lista xnode
		if !strings.HasSuffix(r.Type, "/comments") || xml.Unmarshal(files[path.Clean(path.Dir(slidePath)+"/"+r.Target)], &lista) != nil {
			continue
		}
		for i := range lista.Kids {
			cm := &lista.Kids[i]
			if cm.XMLName.Local != "cm" {
				continue
			}
			if texto := cm.kid("text"); texto != nil {
				out = append(out, comentarioClasico(cm, texto.Text, autores))
				continue
			}
			raiz := comentarioModerno(cm, autores)
			out = append(out, raiz)
			for j, rs := 0, cm.kids("replyLst"); j < len(rs); j++ {
				re := comentarioModerno(&rs[j], autores)
				re.parentKey = raiz.key
				out = append(out, re)
			}
		}
	}
	return out
}

func comentarioClasico(cm *xnode, texto string, autores map[string]string) *rawComment {
	clave := func(n *xnode) string { return n.attr("authorId") + "/" + n.attr("idx") }
	c := &rawComment{key: clave(cm), author: autores[cm.attr("authorId")], paras: strings.Split(texto, "\n")}
	desfase := 0
	if h := cm.first("threadingInfo"); h != nil {
		desfase, _ = strconv.Atoi(h.attr("timeZoneBias")) // UTC = la hora escrita + el desfase
		if p := h.kid("parentCm"); p != nil && clave(p) != c.key {
			c.parentKey = clave(p)
		}
	}
	if t := parseTrackTime(cm.attr("dt")); t != 0 {
		c.date = time.UnixMilli(t).UTC().Add(time.Duration(max(-1440, min(desfase, 1440))) * time.Minute).Format(time.RFC3339)
	}
	return c
}

func comentarioModerno(cm *xnode, autores map[string]string) *rawComment {
	c := &rawComment{key: cm.attr("id"), author: autores[cm.attr("authorId")], date: rfc3339(cm.attr("created"))}
	estado := cm.attr("status")
	c.resolved = estado == "resolved" || estado == "closed"
	if cuerpo := cm.kid("txBody"); cuerpo != nil {
		cuerpo.each("p", func(p *xnode) {
			var b strings.Builder
			for i := range p.Kids {
				switch p.Kids[i].XMLName.Local {
				case "br":
					b.WriteString("\n")
				case "r", "fld":
					if t := p.Kids[i].kid("t"); t != nil {
						b.WriteString(t.Text)
					}
				}
			}
			c.paras = append(c.paras, b.String())
		})
	}
	return c
}

// --- .odp ---

// comentariosODP son las anotaciones de una página. nC numera las de todo el documento.
func (b *odpBuild) comentariosODP(cs []xcomment) string {
	var out strings.Builder
	base := b.nC
	for i, c := range cs {
		if c.parent >= 0 {
			c.parent += base
		}
		out.WriteString(anotacionODF("officeooo:annotation", ` xmlns:officeooo="http://openoffice.org/2009/office" svg:x="0cm" svg:y="0cm"`, base+i, c))
	}
	b.nC += len(cs)
	return out.String()
}

// --- Al importar ---

// comentar apunta los comentarios de una diapositiva leída, la n (desde 1), si alguien los va a
// guardar. Los vacíos no se traen, y una respuesta cuyo hilo falta queda como un hilo.
func (p *presupuesto) comentar(diapo string, n int, leidos []*rawComment) {
	if p == nil || p.comentarios == nil {
		return
	}
	leidos = slices.DeleteFunc(leidos, func(c *rawComment) bool { return strings.TrimSpace(strings.Join(c.paras, "")) == "" })
	for i, c := range leidos {
		c.id = markID(len(*p.comentarios)+i, c.author, c.date, strings.Join(c.paras, "\n"))
	}
	for _, c := range importedComments(leidos) {
		if len(*p.comentarios) >= maxNotasLibro {
			return
		}
		if c.ParentID == "" {
			c.Slide, c.Quote = diapo, strconv.Itoa(n)
		}
		*p.comentarios = append(*p.comentarios, c)
	}
}

// rotularDiapos pone en cada hilo con qué se cita su diapositiva, en el idioma de quien abre el
// fichero: es lo que queda si la diapositiva se borra.
func rotularDiapos(cs []ImportedComment, idioma string) {
	for i := range cs {
		if cs[i].Slide != "" {
			cs[i].Quote = strings.Replace(avisoImportar(idioma, "diapositiva"), "{n}", cs[i].Quote, 1)
		}
	}
}
