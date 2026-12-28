// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
)

/*
Lo que tienen en común las imágenes, las formas y los textos que ya hay en una página, cada uno
con su herramienta: se leen los de las páginas que se miran, se eligen y se cambian en su sitio.

El motor los nombra por su sitio en el contenido, que cambia al guardar: lo elegido se vuelve a
encontrar por su orden, que es el de pintado.
*/

// puesto es algo que ya está en una página, contada desde cero.
type puesto interface {
	enPagina() int
	suID() string
}

// refEnPagina identifica un elemento concreto de una página (0-based).
type refEnPagina struct {
	pagina int
	id     string
}

// elegidos son los que se están cambiando; en una sola página o, al enlazar textos, en varias.
// Sin ids ni enPaginas, ninguno.
type elegidos struct {
	pagina    int
	ids       []string
	enPaginas []refEnPagina
}

func (e elegidos) son(o elegidos) bool {
	return e.pagina == o.pagina && slices.Equal(e.ids, o.ids) && slices.Equal(e.enPaginas, o.enPaginas)
}

// enVarias dice si la selección abarca más de una página.
func (e elegidos) enVarias() bool {
	if len(e.enPaginas) < 2 {
		return false
	}
	primera := e.enPaginas[0].pagina
	return slices.ContainsFunc(e.enPaginas[1:], func(r refEnPagina) bool { return r.pagina != primera })
}

// refs son todos los elementos elegidos en orden.
func (e elegidos) refs() []refEnPagina {
	if len(e.enPaginas) > 0 {
		return e.enPaginas
	}
	out := make([]refEnPagina, len(e.ids))
	for i, id := range e.ids {
		out[i] = refEnPagina{pagina: e.pagina, id: id}
	}
	return out
}

// idsEn son los identificadores elegidos en esa página.
func (e elegidos) idsEn(pagina int) []string {
	if len(e.enPaginas) > 0 {
		var out []string
		for _, r := range e.enPaginas {
			if r.pagina == pagina {
				out = append(out, r.id)
			}
		}
		return out
	}
	if e.pagina == pagina {
		return e.ids
	}
	return nil
}

// elegidosDe construye elegidos desde una lista ordenada, sin enPaginas si todos van en una.
func elegidosDe(refs []refEnPagina) elegidos {
	vistas := map[refEnPagina]bool{}
	var unicas []refEnPagina
	for _, r := range refs {
		if r.id == "" || vistas[r] {
			continue
		}
		vistas[r] = true
		unicas = append(unicas, r)
	}
	if len(unicas) == 0 {
		return elegidos{}
	}
	primera := unicas[0].pagina
	if !slices.ContainsFunc(unicas[1:], func(r refEnPagina) bool { return r.pagina != primera }) {
		ids := make([]string, len(unicas))
		for i, r := range unicas {
			ids[i] = r.id
		}
		return elegidos{pagina: primera, ids: ids}
	}
	ultima := unicas[len(unicas)-1].pagina
	var enUltima []string
	for _, r := range unicas {
		if r.pagina == ultima {
			enUltima = append(enUltima, r.id)
		}
	}
	return elegidos{pagina: ultima, ids: enUltima, enPaginas: unicas}
}

// con suma uno de la misma página, o lo quita si ya estaba.
func (e elegidos) con(pagina int, id string) elegidos {
	if e.pagina != pagina {
		return elegidos{pagina: pagina, ids: []string{id}}
	}
	if i := slices.Index(e.ids, id); i >= 0 {
		return elegidos{pagina: pagina, ids: slices.Delete(slices.Clone(e.ids), i, i+1)}
	}
	return elegidos{pagina: pagina, ids: append(slices.Clone(e.ids), id)}
}

// conEnPaginas suma uno (incluso de otra página) o lo quita si ya estaba.
func (e elegidos) conEnPaginas(pagina int, id string) elegidos {
	refs := e.refs()
	ref := refEnPagina{pagina: pagina, id: id}
	if i := slices.Index(refs, ref); i >= 0 {
		return elegidosDe(slices.Delete(slices.Clone(refs), i, i+1))
	}
	return elegidosDe(append(slices.Clone(refs), ref))
}

// puestosDelVisor es lo que se sabe de los de una clase en el documento que se mira.
type puestosDelVisor[T puesto] struct {
	// de son los de cada página ya leída, desde cero, en orden de pintado.
	de       map[int][]T
	pidiendo map[int]bool
	elegidas elegidos
	// alLeer es lo que hay que elegir cuando se lea la página que se acaba de cambiar.
	alLeer *porElegir
}

// porElegir son los puestos que ocupan en la página, que tendrá esos en total.
type porElegir struct {
	pagina, total int
	puestos       []int
	// paginasExtra son otras páginas (0-based) que conviene releer a la vez (cadenas entre páginas).
	paginasExtra []int
	// donde empezaba, en el PDF, el texto que se cambia: por si su puesto ya no es el suyo.
	donde [2]float64
	// antes son los que había, si los que se eligen son los que salgan nuevos.
	antes losDeAntes
	// trasLeer sigue una operación en varios pasos (p. ej. alinear varios textos o editar varias páginas).
	trasLeer func(elegidos) bool
}

// juntas es la caja que las abarca.
func juntas(a, b Rect) Rect {
	return Rect{min(a[0], b[0]), min(a[1], b[1]), max(a[2], b[2]), max(a[3], b[3])}
}

// ahora son esos y sus puestos en su página, si siguen ahí todos.
func (v *puestosDelVisor[T]) ahora(e elegidos) (suyos []T, puestos []int) {
	if e.enVarias() {
		porPag := map[int]map[string]int{}
		for _, r := range e.enPaginas {
			donde, ok := porPag[r.pagina]
			if !ok {
				todos := v.de[r.pagina]
				donde = make(map[string]int, len(todos))
				for k, x := range todos {
					donde[x.suID()] = k
				}
				porPag[r.pagina] = donde
			}
			k, sigue := donde[r.id]
			if !sigue {
				return nil, nil
			}
			suyos, puestos = append(suyos, v.de[r.pagina][k]), append(puestos, k)
		}
		return suyos, puestos
	}
	if len(e.ids) == 0 {
		return nil, nil
	}
	todos := v.de[e.pagina]
	donde := make(map[string]int, len(todos)) // una página puede traer miles de formas
	for k, x := range todos {
		donde[x.suID()] = k
	}
	for _, id := range e.ids {
		k, sigue := donde[id]
		if !sigue {
			return nil, nil
		}
		suyos, puestos = append(suyos, todos[k]), append(puestos, k)
	}
	return suyos, puestos
}

// reencontrar dice qué hay que elegir tras el cambio, si ya se ha leído su página.
func (v *puestosDelVisor[T]) reencontrar() (e elegidos, x porElegir, leida bool) {
	if v.alLeer == nil {
		return e, x, false
	}
	x = *v.alLeer
	suyos, leida := v.de[x.pagina]
	if !leida {
		return e, x, false
	}
	v.alLeer = nil
	e.pagina = x.pagina
	if len(suyos) == x.total { // si no cuadra, el que ocupa el puesto sería otro
		for _, k := range x.puestos {
			e.ids = append(e.ids, suyos[k].suID())
		}
	}
	return e, x, true
}

// pedirPuestos trae los de las páginas que se miran y aún no se saben, con esa operación, que da
// nombre también a la lista que contesta.
func pedirPuestos[T puesto](p *Pantalla, v *puestosDelVisor[T], op string, alLeer func()) {
	doc := p.doc
	// Los de un XFA dinámico salen de su plantilla: no están en el PDF.
	if doc == nil || p.Contenido == nil || p.Contenido.XFA == "dinamico" {
		return
	}
	paginas := []int{p.PaginaActual - 1, p.PaginaActual, p.PaginaActual + 1, p.PaginaActual + 2}
	if v.alLeer != nil {
		for _, pg := range append([]int{v.alLeer.pagina}, v.alLeer.paginasExtra...) {
			if !slices.Contains(paginas, pg+1) {
				paginas = append(paginas, pg+1)
			}
		}
	}
	faltan := slices.DeleteFunc(paginas, func(n int) bool {
		_, hay := v.de[n-1]
		return hay || v.pidiendo[n-1] || n < 1 || n > p.Contenido.Total
	})
	if len(faltan) == 0 {
		return
	}
	if v.pidiendo == nil {
		v.de, v.pidiendo = map[int][]T{}, map[int]bool{}
	}
	for _, n := range faltan {
		v.pidiendo[n-1] = true
	}
	version := p.versionTramos // cambia con el documento
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var (
			r      map[string]json.RawMessage
			suyos  []T
			campos = map[string]string{"op": op, "paginas": enComas(faltan)}
		)
		err := doc.Leer(ctx, "/pdf/edit", campos, &r)
		if err == nil && r[op] != nil {
			err = json.Unmarshal(r[op], &suyos)
		}
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc || p.versionTramos != version {
				return
			}
			if err != nil {
				p.Error = p.t("pdf.edit.failed")
				p.Recomponer()
			}
			for _, n := range faltan {
				delete(v.pidiendo, n-1)
				v.de[n-1] = []T{} // vacía y no nil: no se vuelve a pedir
			}
			for _, x := range suyos {
				v.de[x.enPagina()] = append(v.de[x.enPagina()], x)
			}
			alLeer()
			p.ponerPuestos()
		})
	}()
}

// enComas son esas páginas como las lee el motor.
func enComas(paginas []int) string {
	s := make([]string, len(paginas))
	for i, n := range paginas {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ",")
}

// pedirLoPuesto trae lo que cambia la herramienta que se tiene. Lo llama cada recomposición y
// cada cambio de página.
func (p *Pantalla) pedirLoPuesto() {
	switch p.barra.Herramienta {
	case EditarImagenes:
		pedirPuestos(p, &p.puestas.puestosDelVisor, "imagenes", func() { p.seguirConLosObjetos(&p.puestas) })
	case EditarObjetos:
		pedirPuestos(p, &p.objetos.puestosDelVisor, "objetos", func() {
			p.seguirConLosObjetos(&p.objetos)
			if p.hayDemasiadas() {
				p.Recomponer() // lo dice la franja
			}
		})
	default:
	}
	// Lo que se escribe hay que volver a encontrarlo aunque ya se tenga otra.
	if p.barra.Herramienta == EditarTexto || p.escribe != nil {
		pedirPuestos(p, &p.bloques, "textos", func() {
			p.seguirConLosTextos()
			if p.conFranjaDeTextos() && p.sinTexto() {
				p.Recomponer() // lo dice la franja
			}
		})
	}
}

// olvidarLoPuesto tira lo leído: el documento ha cambiado, y nada se llama ya como antes.
func (p *Pantalla) olvidarLoPuesto() {
	for _, v := range []*objetosDelVisor{&p.puestas, &p.objetos} {
		v.de, v.pidiendo = nil, nil
		p.elegirObjetos(v, elegidos{})
	}
	p.bloques.de, p.bloques.pidiendo = nil, nil
	p.elegirTextos(elegidos{})
	if e := p.escribe; e != nil && e.de.ID != "" && !e.ocupada() {
		// Se vuelve a leer sin que lo haya cambiado ella: seguirá donde estaba.
		p.bloques.alLeer = &porElegir{pagina: e.de.Pagina, total: -1, puestos: []int{0}, donde: e.de.empiezaEn(p)}
	}
}

// ponerPuestos lleva a cada hoja los suyos y el marco de lo elegido.
func (p *Pantalla) ponerPuestos() {
	for _, h := range p.hojas {
		h.puestas, h.objetos, h.bloques = p.imagenesDeLaHoja(h), p.capaDe(h), p.textosDeLaHoja(h)
		h.cadenas = p.cadenasDeLaHoja(h)
		h.PonerEscritura(p.escrituraDe(h))
		h.PonerMarco(p.marcoPara(h))
		h.Refresh()
		if h.marco != nil && p.marcoEnfocado {
			p.marcoEnfocado = false
			h.marco.tomarFoco()
		}
	}
	if p.zonaEnfocada {
		p.zonaEnfocada = false
		p.enfocarZona()
	}
}

// enfocarZona da el teclado a la última que lo tuvo, o a la que ocupa ahora su puesto.
func (p *Pantalla) enfocarZona() {
	v := p.losDeLaHerramienta()
	k := min(v.foco, len(v.de[v.enFoco])) - 1
	if k < 0 {
		return
	}
	for _, h := range p.hojas {
		if h.pagina.Numero-1 != v.enFoco {
			continue
		}
		var z fyne.Focusable
		if v == &p.objetos {
			z = h.objetos.zona(k)
		} else {
			z, _ = h.puestas[k].(*enlaceHoja)
		}
		if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
			c.Focus(z)
		}
	}
}
