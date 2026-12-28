// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package escena es la ESCENA vectorial común (`packages/escena` de la web): el dibujo de
// Docus. Un lienzo de ancho × alto con capas de abajo arriba, y en cada capa nodos también
// de abajo arriba.
//
// El formato manda: lo que se guarda en el documento es el texto de [Serializar], y tiene
// que salir igual que el de la web —las mismas claves, en el mismo orden y con los mismos
// números— para que un dibujo pase de una a otra sin cambiar. Lo comprueban los vectores de
// testdata/vectores.json, generados con el paquete de la web.
//
// Las escenas y los nodos son INMUTABLES: cada operación devuelve una escena nueva, o el
// mismo puntero si no cambia nada (así el editor sabe si hay algo que deshacer).
package escena

import (
	"crypto/rand"
	"encoding/hex"
	"math"
)

// Version es la del formato (`ESCENA_VERSION`). Un documento con una mayor no se abre.
const Version = 1

// GrosorDefecto es el del trazo cuando el estilo no lo fija.
const GrosorDefecto = 1.5

// TamTextoDefecto es el tamaño del texto que no lo fija.
const TamTextoDefecto = 14

// Tipo es la clase de un nodo.
type Tipo string

// Los tipos de nodo.
const (
	Forma    Tipo = "forma"
	Texto    Tipo = "texto"
	Imagen   Tipo = "imagen"
	Grupo    Tipo = "grupo"
	Linea    Tipo = "linea"
	Conector Tipo = "conector"
	Trazo    Tipo = "trazo"
)

// Estilo de un nodo. Un color vacío es la tinta del tema (`currentColor`).
type Estilo struct {
	Relleno, Trazo string
	// Grosor y Opacidad, nil si no se fijan: 0 es un valor válido en los dos.
	Grosor, Opacidad *float64
	Discontinuo      bool
}

// Extremo de un conector: anclado a un nodo (con lado o por el que mira al otro) o, sin
// Nodo, un punto libre del lienzo.
type Extremo struct {
	Nodo, Lado string
	X, Y       float64
}

// Nodo es cualquier objeto del dibujo. Es la unión de la web en una sola estructura: cada
// tipo usa sus campos y los demás van a cero. No se modifica uno que ya esté en una escena:
// se copia (`c := *n`).
type Nodo struct {
	ID     string
	Tipo   Tipo
	Nombre string
	Estilo *Estilo

	// Forma es la de un nodo de tipo Forma ("rect", "ellipse"…).
	Forma string
	// La caja de forma, texto, imagen y grupo, en el sistema de su padre, y su giro en
	// grados alrededor del centro.
	X, Y, W, H, Rot float64
	// Los extremos de una línea.
	X1, Y1, X2, Y2 float64
	// Trazado de un conector: "straight", "elbow" o "curved".
	Trazado      string
	Desde, Hasta Extremo
	// Puntos de un trazo a mano alzada: x0, y0, x1, y1…
	Puntos    []float64
	Href, Alt string
	Texto     string
	// TamTexto a 0 es TamTextoDefecto.
	TamTexto float64
	// Alinear: "" (inicio), "middle" o "end".
	Alinear              string
	Negrita              bool
	FlechaIni, FlechaFin bool
	Hijos                []*Nodo
}

// Capa con nombre; sus nodos, de abajo arriba.
type Capa struct {
	ID, Nombre         string
	Visible, Bloqueada bool
	Nodos              []*Nodo
}

// Escena es el dibujo entero; sus capas, de abajo arriba.
type Escena struct {
	Ancho, Alto                float64
	Titulo, Descripcion, Fondo string
	Capas                      []*Capa
}

// Punto del lienzo.
type Punto struct{ X, Y float64 }

// EsCaja dice si el nodo tiene x/y/w/h.
func (n *Nodo) EsCaja() bool {
	return n.Tipo == Forma || n.Tipo == Texto || n.Tipo == Imagen || n.Tipo == Grupo
}

// GrosorTrazo es el grosor con el que se pinta.
func (n *Nodo) GrosorTrazo() float64 { return n.Estilo.grosor() }

func (e *Estilo) grosor() float64 {
	if e == nil || e.Grosor == nil {
		return GrosorDefecto
	}
	return *e.Grosor
}

func (n *Nodo) tam() float64 {
	if n.TamTexto == 0 {
		return TamTextoDefecto
	}
	return n.TamTexto
}

// Vacia es una escena de una capa sin nodos.
func Vacia(ancho, alto float64, nombreCapa string) *Escena {
	return &Escena{Ancho: ancho, Alto: alto, Capas: []*Capa{{ID: "capa1", Nombre: nombreCapa, Visible: true}}}
}

// Visita es un nodo encontrado: en qué capa y dentro de qué grupos (de fuera adentro).
type Visita struct {
	Nodo   *Nodo
	Capa   *Capa
	Camino []*Nodo
}

// Recorrer llama a fn con cada nodo, en profundidad y de abajo arriba, hasta que devuelve
// false.
func Recorrer(e *Escena, fn func(Visita) bool) {
	var dentro func(c *Capa, nodos, camino []*Nodo) bool
	dentro = func(c *Capa, nodos, camino []*Nodo) bool {
		for _, n := range nodos {
			if !fn(Visita{n, c, camino}) {
				return false
			}
			if n.Tipo == Grupo && !dentro(c, n.Hijos, append(camino[:len(camino):len(camino)], n)) {
				return false
			}
		}
		return true
	}
	for _, c := range e.Capas {
		if !dentro(c, c.Nodos, nil) {
			return
		}
	}
}

// Buscar es el nodo con ese id, a cualquier profundidad.
func Buscar(e *Escena, id string) (Visita, bool) {
	var hallado Visita
	Recorrer(e, func(v Visita) bool {
		if v.Nodo.ID == id {
			hallado = v
			return false
		}
		return true
	})
	return hallado, hallado.Nodo != nil
}

// CapaDe es la capa con ese id, o nil.
func (e *Escena) CapaDe(id string) *Capa {
	for _, c := range e.Capas {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// NuevoID es un id corto que no existe aún en la escena. Es aleatorio y no un contador a
// propósito: un comentario anclado a un nodo borrado no puede acabar señalando a otro que
// reutilice su id.
func NuevoID(e *Escena, prefijo string) string {
	usados := map[string]bool{}
	for _, c := range e.Capas {
		usados[c.ID] = true
	}
	Recorrer(e, func(v Visita) bool { usados[v.Nodo.ID] = true; return true })
	for {
		if id := prefijo + aleatorio(); !usados[id] {
			return id
		}
	}
}

func aleatorio() string {
	var b [4]byte
	_, _ = rand.Read(b[:]) // no falla nunca: crypto/rand aborta antes el proceso
	return hex.EncodeToString(b[:])
}

// redondo es `Math.round`: las mitades, hacia +∞ (math.Round las aleja del cero).
func redondo(v float64) float64 {
	v = float64(v) // que un producto no se funda con la resta (ver Matriz): cambiaría el lado de una mitad
	r := math.Floor(v)
	if v-r >= 0.5 {
		r++
	}
	return r
}

// a3, a2 y a1 redondean a esos decimales, sin -0.
func a3(v float64) float64 { return redondo(v*1000)/1000 + 0 }
func a2(v float64) float64 { return redondo(v*100)/100 + 0 }
func a1(v float64) float64 { return redondo(v*10)/10 + 0 }
