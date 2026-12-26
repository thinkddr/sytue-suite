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

// elegidos son los que se están cambiando, de una sola página. Sin ids, ninguno.
type elegidos struct {
	pagina int
	ids    []string
}

func (e elegidos) son(o elegidos) bool {
	return e.pagina == o.pagina && slices.Equal(e.ids, o.ids)
}

// con suma uno, o lo quita si ya estaba.
func (e elegidos) con(pagina int, id string) elegidos {
	if e.pagina != pagina {
		return elegidos{pagina, []string{id}}
	}
	if i := slices.Index(e.ids, id); i >= 0 {
		return elegidos{pagina, slices.Delete(slices.Clone(e.ids), i, i+1)}
	}
	return elegidos{pagina, append(slices.Clone(e.ids), id)}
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
	// donde empezaba, en el PDF, el texto que se cambia: por si su puesto ya no es el suyo.
	donde [2]float64
	// antes son los que había, si los que se eligen son los que salgan nuevos.
	antes losDeAntes
}

// juntas es la caja que las abarca.
func juntas(a, b Rect) Rect {
	return Rect{min(a[0], b[0]), min(a[1], b[1]), max(a[2], b[2]), max(a[3], b[3])}
}

// ahora son esos y sus puestos en la página, si siguen ahí todos.
func (v *puestosDelVisor[T]) ahora(e elegidos) (suyos []T, puestos []int) {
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
	if v.alLeer != nil && !slices.Contains(paginas, v.alLeer.pagina+1) {
		paginas = append(paginas, v.alLeer.pagina+1)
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
		pedirPuestos(p, &p.bloques, "textos", p.seguirConLosTextos)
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
