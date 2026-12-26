// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// La política se trata como JSON genérico: se cambia lo que hay que cambiar y
// el resto vuelve a Scaleway tal como vino (con los números como se
// escribieron, gracias a UseNumber).

func leerPolitica(cuerpo []byte) (map[string]any, error) {
	d := json.NewDecoder(bytes.NewReader(cuerpo))
	d.UseNumber()
	var politica map[string]any
	if err := d.Decode(&politica); err != nil {
		return nil, fmt.Errorf("la política no es un objeto JSON: %w", err)
	}
	if politica == nil {
		return nil, fmt.Errorf("la política es null")
	}
	return politica, nil
}

func escribirPolitica(politica map[string]any) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(politica) // un map de lo que salió de json no falla al volver
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

// declaraciones son los statements que son objetos; modificarlos modifica la
// política.
func declaraciones(politica map[string]any) []map[string]any {
	var salida []map[string]any
	for _, v := range lista(politica["Statement"]) {
		if st, ok := v.(map[string]any); ok {
			salida = append(salida, st)
		}
	}
	return salida
}

func lista(v any) []any {
	l, _ := v.([]any)
	return l
}

func dict(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// o es `a or b`.
func o(a, b any) any {
	if comopython.Verdadero(a) {
		return a
	}
	return b
}

// corregir cambia el Allow-con-TLS por Deny-sin-TLS y deja a las identidades
// internas su acceso.
//
// El `Allow` a `*` no solo abría el bucket a internet: era también por donde
// entraban los servicios. Quitarlo a secas deja a Drive, Mail y Docs sin poder
// leer sus propios blobs —medido: `/readyz` de Drive pasó a 503—. Así que se
// sustituye por un Allow a las identidades que nombra principales, que es el
// acceso legítimo: cubre las credenciales IAM de los servicios y no concede
// nada a los anónimos.
func corregir(politica map[string]any, principales []string) (cambiada, abierto bool) {
	for _, st := range declaraciones(politica) {
		tls := dict(dict(st["Condition"])["Bool"])["aws:SecureTransport"]
		if st["Effect"] == "Allow" && st["Principal"] == "*" && tls == "true" {
			st["Sid"] = "DenyNonTLSRequests"
			st["Effect"] = "Deny"
			st["Condition"] = map[string]any{"Bool": map[string]any{"aws:SecureTransport": "false"}}
			cambiada, abierto = true, true
		}
	}
	if len(principales) == 0 {
		return cambiada, abierto
	}
	// `abierto` va SEPARADO de `cambiada`, y no es un detalle. Antes se
	// reescribía este statement siempre, así que `cambiada` salía true aunque
	// el agujero estuviera cerrado, y el informe respondía «PÚBLICO — se
	// corregiría» sobre los 19 buckets recién cerrados. Un informe que da por
	// abierto lo que acabas de cerrar se deja de mirar, que es justo lo que no
	// puede pasar con esto.
	var previo map[string]any
	resto := []any{}
	for _, v := range lista(politica["Statement"]) {
		if st, ok := v.(map[string]any); ok && st["Sid"] == "AllowInternalIdentities" {
			if previo == nil {
				previo = st
			}
			continue
		}
		resto = append(resto, v)
	}
	politica["Statement"] = resto

	var recurso any
	for _, st := range declaraciones(politica) {
		if st["Sid"] == "DenyNonTLSRequests" {
			recurso = st["Resource"]
			break
		}
	}
	if !comopython.Verdadero(recurso) {
		recurso = nil
		for _, st := range declaraciones(politica) {
			if comopython.Verdadero(st["Resource"]) {
				recurso = st["Resource"]
				break
			}
		}
	}
	if !comopython.Verdadero(recurso) {
		return cambiada, abierto
	}
	scw := make([]any, 0, len(principales))
	for _, p := range principales {
		scw = append(scw, p)
	}
	nuevo := map[string]any{
		"Sid":       "AllowInternalIdentities",
		"Effect":    "Allow",
		"Principal": map[string]any{"SCW": scw},
		"Action":    "s3:*",
		"Resource":  recurso,
	}
	politica["Statement"] = append(resto, nuevo)
	// Solo cuenta como cambio si de verdad difiere: si no, cada pasada
	// escribía una política idéntica sobre los 19 buckets.
	//
	// Comparando en crudo NUNCA coinciden: Scaleway devuelve la lista de
	// principals ordenada alfabéticamente y la de aquí va en el orden en que se
	// escribió. Se normaliza el orden en los dos lados, o la herramienta informa
	// para siempre de un cambio pendiente que no existe.
	if !reflect.DeepEqual(normalizar(previo), normalizar(nuevo)) {
		cambiada = true
	}
	return cambiada, abierto
}

// normalizar da un statement comparable: mismas listas, mismo orden. Solo para
// comparar; lo que se ESCRIBE se deja como está.
func normalizar(st map[string]any) map[string]any {
	if st == nil {
		return nil
	}
	s := make(map[string]any, len(st))
	for k, v := range st {
		s[k] = v
	}
	if pr, ok := st["Principal"].(map[string]any); ok {
		if scw, ok := pr["SCW"].([]any); ok {
			s["Principal"] = map[string]any{"SCW": ordenada(scw)}
		}
	}
	for _, k := range []string{"Resource", "Action"} {
		if l, ok := st[k].([]any); ok {
			s[k] = ordenada(l)
		}
	}
	return s
}

func ordenada(l []any) []any {
	c := append([]any(nil), l...)
	sort.SliceStable(c, func(i, j int) bool { return comopython.Texto(c[i]) < comopython.Texto(c[j]) })
	return c
}
