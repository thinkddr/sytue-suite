// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	officemodel "git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Fusión a tres bandas del modelo de una hoja o una presentación: es `fusionar3` de la web
// (editor/state/fusion.ts), con sus mismas reglas.
//
// Hace falta porque el servicio funde cada parche con lo que escribieron los demás, y esta
// sesión no llega a verlo. Cuando un cambio no se deja decir como parche (reordenar las
// diapositivas, insertar en medio) va el registro ENTERO, y sin fundir borraría todo eso: el
// registro lo había escrito nuestro propio parche, así que no parecía haber conflicto.

// conLoAjeno es lo que hay que mandar para guardar `mio` entero sin borrar lo que el
// `servidor` tiene de otras personas, siendo `base` lo último que mandó esta sesión. Si los
// dos tocaron lo mismo gana lo propio, que es lo que llega después.
func conLoAjeno(base, mio, servidor string) (string, error) {
	if base == servidor {
		return mio, nil
	}
	b, err := parcheDecodificar(base)
	if err != nil {
		return "", err
	}
	s, err := parcheDecodificar(servidor)
	if err != nil {
		return "", err
	}
	if reflect.DeepEqual(b, s) {
		return mio, nil // lo mismo con las claves en otro orden
	}
	m, err := parcheDecodificar(mio)
	if err != nil {
		return "", err
	}
	// AplicarCambios, sin cambios, repone la marca `forma` de las hojas, como hace el
	// servicio con lo que junta de varias personas.
	fundido, err := parcheCodificar(fusionarObjetos(b, m, s))
	if err != nil {
		return "", err
	}
	if fundido, err = officemodel.AplicarCambios(fundido, nil); err != nil {
		return "", err
	}
	f, err := parcheDecodificar(fundido)
	if err != nil {
		return "", err
	}
	return parcheCodificar(f)
}

// parcheCodificar escribe el modelo como JSON.stringify: sin escapar el HTML, que contaría
// seis bytes por cada «<» contra el tope del cuerpo.
func parcheCodificar(m map[string]any) (string, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(m); err != nil {
		return "", err
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}

// esModelo dice si el registro es un modelo JSON que se guarda por parches y se funde: una
// hoja o una presentación. El texto de Docus va por otro camino.
func esModelo(clave string) bool {
	return clave == officemodel.ClaveHoja || clave == officemodel.ClaveDiapos
}

// registroEntero es conLoAjeno para el registro `clave`; los que no son un modelo salen tal cual.
func registroEntero(clave, base, mio, servidor string) (string, error) {
	if !esModelo(clave) {
		return mio, nil
	}
	return conLoAjeno(base, mio, servidor)
}

// ausente es el `undefined` de la web: una clave que no está, distinta de un null.
type ausente struct{}

func enObjeto(o map[string]any, k string) any {
	if v, ok := o[k]; ok {
		return v
	}
	return ausente{}
}

func fusionar3(base, mio, suyo any) any {
	switch {
	case reflect.DeepEqual(mio, suyo), reflect.DeepEqual(suyo, base):
		return mio
	case reflect.DeepEqual(mio, base):
		return suyo
	}
	// Los dos lo cambiaron. Un contenedor que nace a la vez en los dos lados se funde como
	// si partiera vacío.
	if m, ok := mio.(map[string]any); ok {
		if s, ok := suyo.(map[string]any); ok {
			b, _ := base.(map[string]any)
			return fusionarObjetos(b, m, s)
		}
	}
	if m, ok := mio.([]any); ok {
		if s, ok := suyo.([]any); ok {
			b, _ := base.([]any)
			for _, campo := range []string{"id", "name"} {
				kb, km, ks := parcheClavesPor(b, campo), parcheClavesPor(m, campo), parcheClavesPor(s, campo)
				if kb != nil && km != nil && ks != nil {
					return fusionarListas(b, m, s, kb, km, ks)
				}
			}
		}
	}
	return mio
}

func fusionarObjetos(base, mio, suyo map[string]any) map[string]any {
	out := map[string]any{}
	for _, o := range []map[string]any{mio, suyo, base} {
		for k := range o {
			if _, ya := out[k]; ya {
				continue
			}
			if v := fusionar3(enObjeto(base, k), enObjeto(mio, k), enObjeto(suyo, k)); v != (ausente{}) {
				out[k] = v
			}
		}
	}
	return out
}

func fusionarListas(base, mio, suyo []any, kb, km, ks []string) []any {
	porClave := func(lista []any, claves []string) map[string]any {
		out := make(map[string]any, len(claves))
		for i, k := range claves {
			out[k] = lista[i]
		}
		return out
	}
	valor := fusionarObjetos(porClave(base, kb), porClave(mio, km), porClave(suyo, ks))
	// El orden es el de quien reordenó (si fueron los dos, el propio). Lo que añadió el otro
	// entra delante de su vecino siguiente, o al final si no lo tiene.
	enAmbos := func(xs, ys []string) []string {
		return slices.DeleteFunc(slices.Clone(xs), func(k string) bool { return !slices.Contains(ys, k) })
	}
	guia, otra := ks, km
	if !slices.Equal(enAmbos(km, kb), enAmbos(kb, km)) {
		guia, otra = km, ks
	}
	hay := func(k string) bool { _, ok := valor[k]; return ok }
	orden := slices.DeleteFunc(slices.Clone(guia), func(k string) bool { return !hay(k) })
	for i, k := range otra {
		if !hay(k) || slices.Contains(orden, k) {
			continue
		}
		donde := len(orden)
		for _, x := range otra[i+1:] {
			if j := slices.Index(orden, x); j >= 0 {
				donde = j
				break
			}
		}
		orden = slices.Insert(orden, donde, k)
	}
	out := make([]any, len(orden))
	for i, k := range orden {
		out[i] = valor[k]
	}
	return out
}
