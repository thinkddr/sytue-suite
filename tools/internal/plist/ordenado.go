// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package plist

import "fmt"

// Par es una clave y su valor dentro de un Ordenado.
type Par struct {
	Clave string
	Valor any
}

// Ordenado es un dict de Python tal como lo lee plistlib: las claves en el orden del
// fichero. Es lo que hace falta para reescribir un plist ajeno con sort_keys=False
// (el Info.plist de un artefacto, los de apps/fyne/xcode) sin moverle las claves.
type Ordenado []Par

// Valor es d.get(clave) y si estaba.
func (d Ordenado) Valor(clave string) (any, bool) {
	for _, p := range d {
		if p.Clave == clave {
			return p.Valor, true
		}
	}
	return nil, false
}

// Poner es d[clave] = v: en su sitio si la clave ya estaba y, si no, al final.
func (d Ordenado) Poner(clave string, v any) Ordenado {
	for i, p := range d {
		if p.Clave == clave {
			d[i].Valor = v
			return d
		}
	}
	return append(d, Par{clave, v})
}

// Quitar es d.pop(clave, None): sin la clave, y las demás en su orden.
func (d Ordenado) Quitar(clave string) Ordenado {
	for i, p := range d {
		if p.Clave == clave {
			return append(d[:i:i], d[i+1:]...)
		}
	}
	return d
}

// DictOrdenado lee una plist cuya raíz es un diccionario, con LeerOrdenado.
func DictOrdenado(datos []byte) (Ordenado, error) {
	v, err := LeerOrdenado(datos)
	if err != nil {
		return nil, err
	}
	d, ok := v.(Ordenado)
	if !ok {
		return nil, fmt.Errorf("plist: la raíz es %T, no un diccionario", v)
	}
	return d, nil
}

// aMapas cambia cada Ordenado por un map[string]any, que es lo que da Leer.
func aMapas(v any) any {
	switch x := v.(type) {
	case Ordenado:
		m := make(map[string]any, len(x))
		for _, p := range x {
			m[p.Clave] = aMapas(p.Valor)
		}
		return m
	case []any:
		for i, e := range x {
			x[i] = aMapas(e)
		}
		return x
	}
	return v
}
