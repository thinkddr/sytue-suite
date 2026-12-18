// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/binary"
	"hash/maphash"
	"math"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

// # Los párrafos ya maquetados
//
// Escribir una letra rehace las líneas del documento ENTERO (remaquetar). MEDIDO el
// 2026-12-05 con BenchmarkDocusTecla: 6,7 ms por tecla con cien párrafos y 55-64 ms con
// mil (más de tres fotogramas), casi todo en partir en fichas y medir párrafos que no se
// habían tocado. Las líneas de un párrafo dependen solo de su texto, sus estilos, su
// sangría y el ancho, mientras nada flote a su lado; así que se guardan, y en cada tecla
// solo se rehace el párrafo tocado.
//
// Se guarda solo lo que no depende de nada más que eso. Quedan fuera los bloques con
// objetos: una imagen flota y aparta a los vecinos, y un número de página o un campo
// cambian de texto sin que cambie el bloque. También quedan fuera las regiones y lo que
// tiene algo flotando a su altura. La clave es un resumen del texto y del ancho, y al
// acertar se compara el bloque entero: dos bloques con el mismo resumen solo cuestan
// rehacer uno. Las medidas de las palabras ya se guardaban para siempre (`medidor`), así
// que esto no deja nada más viejo de lo que ya podía quedar.

var maquetados struct {
	sync.Mutex
	semilla maphash.Seed
	hechos  map[uint64]*maquetado
}

// topeMaquetados acota lo guardado: unos cuantos documentos largos. Al llenarse se
// empieza de cero, que solo cuesta volver a maquetar una vez.
const topeMaquetados = 8192

// maquetado es un bloque ya maquetado y lo que lo decide, copiado: sin los nodos del
// árbol, para no retener documentos cerrados.
type maquetado struct {
	tipo           rico.Tipo
	nivel, sangria int
	marca          string
	base           rico.Estilo
	tramos         []tramoMaquetado
	ancho          float32
	c              caja // con c.b vacío y c.y a cero
}

type tramoMaquetado struct {
	texto  string
	estilo rico.Estilo
	salto  bool
}

func init() { maquetados.semilla = maphash.MakeSeed() }

// maquetarBloqueGuardado es maquetarBloque, con lo ya maquetado si sirve.
func maquetarBloqueGuardado(b rico.Bloque, ancho float32, fl *flotantes, y float32) caja {
	// Lo que flota y acaba por encima del bloque ya no aparta a ninguna de sus líneas.
	if !guardable(b) || fl.fondo() > y {
		return maquetarBloque(b, ancho, fl, y)
	}
	clave := resumenBloque(b, ancho)
	maquetados.Lock()
	m := maquetados.hechos[clave]
	maquetados.Unlock()
	if m != nil && m.es(b, ancho) {
		c := m.c
		c.b, c.y = b, y
		return c
	}
	c := maquetarBloque(b, ancho, fl, y)
	m = &maquetado{tipo: b.Tipo, nivel: b.Nivel, sangria: b.Sangria, marca: b.Marca, base: b.Base, ancho: ancho, c: c}
	m.c.b, m.c.y = rico.Bloque{}, 0
	m.tramos = make([]tramoMaquetado, len(b.Tramos))
	for i, t := range b.Tramos {
		m.tramos[i] = tramoMaquetado{t.Texto, t.Estilo, t.Salto}
	}
	maquetados.Lock()
	if maquetados.hechos == nil || len(maquetados.hechos) >= topeMaquetados {
		maquetados.hechos = make(map[uint64]*maquetado)
	}
	maquetados.hechos[clave] = m
	maquetados.Unlock()
	return c
}

// guardable: un bloque de texto sin objetos, en la corriente.
func guardable(b rico.Bloque) bool {
	if (b.Tipo != rico.Parrafo && b.Tipo != rico.Titulo && b.Tipo != rico.Cita) || b.Region != "" {
		return false
	}
	for _, t := range b.Tramos {
		if t.Objeto != "" || t.Imagen != nil || t.CampoPagina || t.Campo != "" || t.Formulario != nil || t.Rotulo != "" {
			return false
		}
	}
	return true
}

func resumenBloque(b rico.Bloque, ancho float32) uint64 {
	var h maphash.Hash
	h.SetSeed(maquetados.semilla)
	var n [4]byte
	binary.LittleEndian.PutUint32(n[:], math.Float32bits(ancho))
	_, _ = h.Write(n[:])
	for _, t := range b.Tramos {
		_, _ = h.WriteString(t.Texto)
		_ = h.WriteByte(0) // «ab»+«c» no es «a»+«bc»
	}
	return h.Sum64()
}

// es dice si lo guardado es la maquetación de b a ese ancho.
func (m *maquetado) es(b rico.Bloque, ancho float32) bool {
	if m.ancho != ancho || m.tipo != b.Tipo || m.nivel != b.Nivel || m.sangria != b.Sangria ||
		m.marca != b.Marca || m.base != b.Base || len(m.tramos) != len(b.Tramos) {
		return false
	}
	for i, t := range b.Tramos {
		if g := m.tramos[i]; g.texto != t.Texto || g.estilo != t.Estilo || g.salto != t.Salto {
			return false
		}
	}
	return true
}
