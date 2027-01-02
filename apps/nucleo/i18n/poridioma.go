// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"encoding/json"
	"maps"
	"sync"
	"sync/atomic"
)

// porIdioma es una tabla embebida con una entrada por idioma, que se lee al pedirla y solo
// en el idioma pedido. Una app usa uno, y a veces el inglés: leer los 26 en el `init` eran
// 1 MB de memoria y 4 ms del arranque de cada una.
type porIdioma[T any] struct {
	fichero string
	crudo   []byte

	leyendo sync.Mutex
	leidos  atomic.Pointer[map[Locale]T] // no se cambia: se pone otro con uno más
}

// de es la entrada del idioma, o el valor cero si la tabla no lo trae. El fichero va
// embebido y lo leen las pruebas en todos los idiomas: uno roto entra en pánico.
func (p *porIdioma[T]) de(l Locale) T {
	if m := p.leidos.Load(); m != nil {
		if v, hay := (*m)[l]; hay {
			return v
		}
	}

	p.leyendo.Lock()
	defer p.leyendo.Unlock()
	nuevos := map[Locale]T{}
	if m := p.leidos.Load(); m != nil {
		if v, hay := (*m)[l]; hay { // otra gorrutina lo ha leído mientras tanto
			return v
		}
		maps.Copy(nuevos, *m)
	}
	var todos map[Locale]json.RawMessage
	if err := json.Unmarshal(p.crudo, &todos); err != nil {
		panic("i18n: " + p.fichero + ": " + err.Error())
	}
	var v T
	if crudo, hay := todos[l]; hay {
		if err := json.Unmarshal(crudo, &v); err != nil {
			panic("i18n: " + p.fichero + ", " + string(l) + ": " + err.Error())
		}
	}
	nuevos[l] = v
	p.leidos.Store(&nuevos)
	return v
}
