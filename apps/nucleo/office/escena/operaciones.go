// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"math"
	"slices"
	"sort"
)

// mapear rehace la lista con fn: el mismo nodo lo deja igual (y se baja a los hijos de un
// grupo), otro lo sustituye y nil lo quita. Sin cambios, la misma lista.
func mapear(nodos []*Nodo, fn func(*Nodo) *Nodo) ([]*Nodo, bool) {
	cambio := false
	out := make([]*Nodo, 0, len(nodos))
	for _, n := range nodos {
		r := fn(n)
		if r == n && n.Tipo == Grupo {
			if hijos, si := mapear(n.Hijos, fn); si {
				c := *n
				c.Hijos = hijos
				r = &c
			}
		}
		cambio = cambio || r != n
		if r != nil {
			out = append(out, r)
		}
	}
	if !cambio {
		return nodos, false
	}
	return out, true
}

func (e *Escena) mapear(fn func(*Nodo) *Nodo) *Escena {
	return e.conCapas(func(c *Capa) *Capa {
		nodos, cambio := mapear(c.Nodos, fn)
		if !cambio {
			return c
		}
		return c.con(nodos)
	})
}

func (c *Capa) con(nodos []*Nodo) *Capa {
	n := *c
	n.Nodos = nodos
	return &n
}

// conCapas rehace la escena con cada capa pasada por fn; si no cambia ninguna, es la misma.
func (e *Escena) conCapas(fn func(*Capa) *Capa) *Escena {
	cambio := false
	capas := make([]*Capa, len(e.Capas))
	for i, c := range e.Capas {
		capas[i] = fn(c)
		cambio = cambio || capas[i] != c
	}
	if !cambio {
		return e
	}
	n := *e
	n.Capas = capas
	return &n
}

func conjunto(ids []string) map[string]bool {
	m := make(map[string]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return m
}

// Actualizar cambia el nodo `id` con fn, que recibe una COPIA suya para tocarla.
func Actualizar(e *Escena, id string, fn func(*Nodo)) *Escena {
	return e.mapear(func(n *Nodo) *Nodo {
		if n.ID != id {
			return n
		}
		c := *n
		fn(&c)
		return &c
	})
}

// Agregar pone un nodo encima de los de su capa.
func Agregar(e *Escena, capa string, n *Nodo) *Escena {
	return e.conCapas(func(c *Capa) *Capa {
		if c.ID != capa {
			return c
		}
		return c.con(append(slices.Clone(c.Nodos), n))
	})
}

func idsDe(n *Nodo, out map[string]bool) {
	out[n.ID] = true
	for _, h := range n.Hijos {
		idsDe(h, out)
	}
}

// podar quita los conectores anclados a alguno de los quitados.
func podar(e *Escena, quitados map[string]bool) *Escena {
	return e.mapear(func(n *Nodo) *Nodo {
		if n.Tipo == Conector && (quitados[n.Desde.Nodo] || quitados[n.Hasta.Nodo]) {
			return nil
		}
		return n
	})
}

// Eliminar quita esos nodos, a cualquier profundidad, y los conectores que dejen sueltos.
func Eliminar(e *Escena, ids ...string) *Escena {
	sel, quitados := conjunto(ids), map[string]bool{}
	sin := e.mapear(func(n *Nodo) *Nodo {
		if !sel[n.ID] {
			return n
		}
		idsDe(n, quitados)
		return nil
	})
	if len(quitados) == 0 {
		return e
	}
	return podar(sin, quitados)
}

func desplazar(n *Nodo, dx, dy float64) *Nodo {
	return rigido(n, trasladar(dx, dy))
}

// rigido mueve y gira un nodo con la matriz m. Un conector solo lleva sus extremos libres:
// los anclados siguen a su nodo.
func rigido(n *Nodo, m Matriz) *Nodo {
	c := *n
	switch n.Tipo {
	case Linea:
		a, b := m.Aplicar(Punto{n.X1, n.Y1}), m.Aplicar(Punto{n.X2, n.Y2})
		c.X1, c.Y1, c.X2, c.Y2 = a.X, a.Y, b.X, b.Y
	case Trazo:
		c.Puntos = make([]float64, 0, len(n.Puntos))
		for _, p := range paresDe(n.Puntos) {
			q := m.Aplicar(p)
			c.Puntos = append(c.Puntos, q.X, q.Y)
		}
	case Conector:
		for _, x := range []*Extremo{&c.Desde, &c.Hasta} {
			if x.Nodo == "" {
				q := m.Aplicar(Punto{x.X, x.Y})
				x.X, x.Y = q.X, q.Y
			}
		}
	default:
		if m[0] == 1 && m[1] == 0 { // solo se traslada: sin pasar por el centro ni el ángulo
			c.X, c.Y = n.X+m[4], n.Y+m[5]
			break
		}
		q := m.Aplicar(Punto{n.X + n.W/2, n.Y + n.H/2})
		c.X, c.Y = q.X-n.W/2, q.Y-n.H/2
		if c.Rot = a3(vuelta(n.Rot + math.Atan2(m[1], m[0])*180/math.Pi)); c.Rot == 360 {
			c.Rot = 0
		}
	}
	return &c
}

// Mover traslada esos nodos. Con un grupo y uno de sus hijos a la vez, solo se mueve el
// grupo.
func Mover(e *Escena, dx, dy float64, ids ...string) *Escena {
	if dx == 0 && dy == 0 || len(ids) == 0 {
		return e
	}
	sel := conjunto(ids)
	return e.mapear(func(n *Nodo) *Nodo {
		if !sel[n.ID] {
			return n
		}
		return desplazar(n, dx, dy)
	})
}

// Redimensionar cambia la caja de un nodo. Un grupo no se redimensiona, como en la web.
func Redimensionar(e *Escena, id string, r Rect) *Escena {
	return Actualizar(e, id, func(n *Nodo) {
		if n.EsCaja() && n.Tipo != Grupo {
			n.X, n.Y, n.W, n.H = r.X, r.Y, max(1, r.W), max(1, r.H)
		}
	})
}

// ---- orden, alinear y distribuir (`organizar.ts`) ----

// OrdenZ es una operación de orden: al frente, hacia delante, hacia atrás o al fondo.
type OrdenZ string

// Las cuatro.
const (
	AlFrente OrdenZ = "front"
	Adelante OrdenZ = "forward"
	Atras    OrdenZ = "backward"
	AlFondo  OrdenZ = "back"
)

// reordenar mueve en bloque los elegidos; el final de la lista es lo de más arriba.
func reordenar[T any](todos []T, elegido func(T) bool, op OrdenZ) []T {
	var sel, otros []T
	lo, hi := len(todos), -1
	for i, x := range todos {
		if elegido(x) {
			sel = append(sel, x)
			lo, hi = min(lo, i), i
		} else {
			otros = append(otros, x)
		}
	}
	if len(sel) == 0 || len(otros) == 0 {
		return todos
	}
	// Cuántos de los otros quedan debajo del bloque.
	debajo := 0
	switch op {
	case AlFrente:
		debajo = len(otros)
	case AlFondo:
	case Adelante:
		if hi == len(todos)-1 {
			return todos
		}
		debajo = hi + 2 - len(sel) // los que ya había hasta el bloque y el vecino de encima
	case Atras:
		if lo == 0 {
			return todos
		}
		debajo = lo - 1
	}
	return slices.Concat(otros[:debajo], sel, otros[debajo:])
}

// Ordenar cambia el orden de esos nodos de primer nivel dentro de su capa.
func Ordenar(e *Escena, op OrdenZ, ids ...string) *Escena {
	sel := conjunto(ids)
	return e.conCapas(func(c *Capa) *Capa {
		nodos := reordenar(c.Nodos, func(n *Nodo) bool { return sel[n.ID] }, op)
		if slices.Equal(nodos, c.Nodos) {
			return c
		}
		return c.con(nodos)
	})
}

type cajaConID struct {
	Rect
	id string
}

// cajasDe son las cajas de esos nodos de primer nivel, sin conectores.
func cajasDe(e *Escena, ids []string) []cajaConID {
	sel := conjunto(ids)
	var out []cajaConID
	for _, c := range e.Capas {
		for _, n := range c.Nodos {
			if !sel[n.ID] || n.Tipo == Conector {
				continue
			}
			if r, ok := CajaMundo(e, n.ID); ok {
				out = append(out, cajaConID{r, n.ID})
			}
		}
	}
	return out
}

// Borde de alineación.
type Borde string

// Los seis.
const (
	Izquierda Borde = "left"
	CentroH   Borde = "hcenter"
	Derecha   Borde = "right"
	Arriba    Borde = "top"
	CentroV   Borde = "vmiddle"
	Abajo     Borde = "bottom"
)

// Alinear lleva esos nodos a un borde o a un centro: de la envolvente de todos o, con
// alLienzo, del lienzo. Ninguno se sale de él.
func Alinear(e *Escena, borde Borde, alLienzo bool, ids ...string) *Escena {
	cajas := cajasDe(e, ids)
	lienzo := Rect{0, 0, e.Ancho, e.Alto}
	ref := lienzo
	if !alLienzo {
		rs := make([]Rect, len(cajas))
		for i, c := range cajas {
			rs[i] = c.Rect
		}
		ref = Envolvente(rs...)
	}
	tope := func(v, lado, hasta float64) float64 { return a3(min(hasta-lado, max(0, v))) }
	for _, c := range cajas {
		x, y := c.X, c.Y
		switch borde {
		case Izquierda:
			x = tope(ref.X, c.W, lienzo.W)
		case CentroH:
			x = tope(ref.X+(ref.W-c.W)/2, c.W, lienzo.W)
		case Derecha:
			x = tope(ref.X+ref.W-c.W, c.W, lienzo.W)
		case Arriba:
			y = tope(ref.Y, c.H, lienzo.H)
		case CentroV:
			y = tope(ref.Y+(ref.H-c.H)/2, c.H, lienzo.H)
		case Abajo:
			y = tope(ref.Y+ref.H-c.H, c.H, lienzo.H)
		}
		e = Mover(e, x-c.X, y-c.Y, c.id)
	}
	return e
}

// Distribuir reparte con huecos iguales; hacen falta tres o más. Los extremos no se mueven.
func Distribuir(e *Escena, vertical bool, ids ...string) *Escena {
	cajas := cajasDe(e, ids)
	if len(cajas) < 3 {
		return e
	}
	ini := func(c cajaConID) float64 { return c.X }
	lado := func(c cajaConID) float64 { return c.W }
	if vertical {
		ini = func(c cajaConID) float64 { return c.Y }
		lado = func(c cajaConID) float64 { return c.H }
	}
	orden := slices.Clone(cajas)
	sort.SliceStable(orden, func(i, j int) bool {
		a, b := orden[i], orden[j]
		if ini(a) != ini(b) {
			return ini(a) < ini(b)
		}
		return lado(a) < lado(b)
	})
	ultima := orden[len(orden)-1]
	suma := 0.0
	for _, c := range orden {
		suma += lado(c)
	}
	hueco := (ini(ultima) + lado(ultima) - ini(orden[0]) - suma) / float64(len(orden)-1)
	pos := ini(orden[0])
	for _, c := range orden {
		d := a3(pos) - ini(c)
		if vertical {
			e = Mover(e, 0, d, c.id)
		} else {
			e = Mover(e, d, 0, c.id)
		}
		pos += lado(c) + hueco
	}
	return e
}

// ---- grupos ----

// Agrupar mete nodos de primer nivel de una misma capa (dos o más, sin conectores) en un
// grupo, colocado donde estaba el de más arriba.
func Agrupar(e *Escena, idGrupo string, ids ...string) *Escena {
	sel := conjunto(ids)
	vale := func(n *Nodo) bool { return sel[n.ID] && n.Tipo != Conector }
	for _, capa := range e.Capas {
		var miembros, nodos []*Nodo
		var pts []Punto
		alto := 0
		for _, n := range capa.Nodos {
			if vale(n) {
				miembros = append(miembros, n)
				pts = append(pts, puntosDe(n)...)
				alto = len(nodos)
			} else {
				nodos = append(nodos, n)
			}
		}
		if len(miembros) < 2 {
			continue
		}
		c := envolventeDe(pts)
		g := &Nodo{ID: idGrupo, Tipo: Grupo, X: c.X, Y: c.Y, W: max(1, c.W), H: max(1, c.H)}
		for _, n := range miembros {
			g.Hijos = append(g.Hijos, desplazar(n, -c.X, -c.Y))
		}
		return e.conCapas(func(x *Capa) *Capa {
			if x != capa {
				return x
			}
			return x.con(slices.Insert(nodos, alto, g))
		})
	}
	return e
}

// Desagrupar deshace un grupo de primer nivel: los hijos pasan a la capa donde se veían.
func Desagrupar(e *Escena, idGrupo string) *Escena {
	v, ok := Buscar(e, idGrupo)
	if !ok || v.Nodo.Tipo != Grupo || len(v.Camino) > 0 {
		return e
	}
	m := MatrizDe(v.Nodo)
	return e.conCapas(func(c *Capa) *Capa {
		if c != v.Capa {
			return c
		}
		var nodos []*Nodo
		for _, n := range c.Nodos {
			if n != v.Nodo {
				nodos = append(nodos, n)
				continue
			}
			for _, h := range n.Hijos {
				nodos = append(nodos, rigido(h, m))
			}
		}
		return c.con(nodos)
	})
}

// ---- capas ----

// AgregarCapa pone una capa vacía encima de las demás.
func AgregarCapa(e *Escena, id, nombre string) *Escena {
	if e.CapaDe(id) != nil {
		return e
	}
	n := *e
	n.Capas = append(slices.Clone(e.Capas), &Capa{ID: id, Nombre: nombre, Visible: true})
	return &n
}

// ActualizarCapa cambia la capa con fn, que recibe una copia suya.
func ActualizarCapa(e *Escena, id string, fn func(*Capa)) *Escena {
	return e.conCapas(func(c *Capa) *Capa {
		if c.ID != id {
			return c
		}
		n := *c
		fn(&n)
		return &n
	})
}

// OrdenarCapa sube o baja la capa.
func OrdenarCapa(e *Escena, id string, op OrdenZ) *Escena {
	capas := reordenar(e.Capas, func(c *Capa) bool { return c.ID == id }, op)
	if slices.Equal(capas, e.Capas) {
		return e
	}
	n := *e
	n.Capas = capas
	return &n
}

// EliminarCapa quita la capa, sus nodos y los conectores que dejen sueltos. Siempre queda
// una.
func EliminarCapa(e *Escena, id string) *Escena {
	c := e.CapaDe(id)
	if c == nil || len(e.Capas) < 2 {
		return e
	}
	quitados := map[string]bool{}
	for _, n := range c.Nodos {
		idsDe(n, quitados)
	}
	n := *e
	n.Capas = slices.DeleteFunc(slices.Clone(e.Capas), func(x *Capa) bool { return x == c })
	return podar(&n, quitados)
}
