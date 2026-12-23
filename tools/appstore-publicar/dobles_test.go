// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Dobles comunes de las pruebas: la API de App Store Connect en proceso (como
// los unittest del guion de Python, que pasaban el cliente a cada función) y un
// programa con el entorno y las salidas en memoria.

// j decodifica JSON como lo devuelve el cliente: mapas y json.Number.
func j(t testing.TB, texto string) any {
	t.Helper()
	var v any
	if err := appstore.Decodificar([]byte(texto), &v); err != nil {
		t.Fatalf("JSON de prueba ilegible %q: %v", texto, err)
	}
	return v
}

// jm es j para un objeto.
func jm(t testing.TB, texto string) map[string]any {
	t.Helper()
	m, ok := j(t, texto).(map[string]any)
	if !ok {
		t.Fatalf("%q no es un objeto", texto)
	}
	return m
}

// copia es copy.deepcopy de un valor JSON.
func copia(t testing.TB, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return j(t, string(b))
}

// copiaMapas copia una lista de objetos.
func copiaMapas(t testing.TB, l []map[string]any) []map[string]any {
	t.Helper()
	r := make([]map[string]any, 0, len(l))
	for _, x := range l {
		m, _ := copia(t, x).(map[string]any)
		r = append(r, m)
	}
	return r
}

// texto serializa como json.dumps lo escrito por el programa (pyjson.Objeto).
func texto(v any) string { return pyjson.Debe(v, false) }

// errAPI es un fallo de la API como lo daría el cliente.
func errAPI(msg string) error { return errors.New(msg) }

// salidas son stdout y stderr del programa de prueba.
type salidas struct{ out, err bytes.Buffer }

func (s *salidas) todo() string { return s.out.String() + s.err.String() }

// nuevaPrueba es el programa con el entorno dado (nada del entorno real) y las
// salidas en memoria. prohibidas son variables que no debe ni leer.
func nuevaPrueba(t testing.TB, entorno map[string]string, prohibidas ...string) (*programa, *salidas) {
	t.Helper()
	s := &salidas{}
	leer := func(clave string) (string, bool) {
		for _, p := range prohibidas {
			if strings.HasPrefix(clave, p) {
				t.Errorf("leyó %s del entorno", clave)
			}
		}
		v, ok := entorno[clave]
		return v, ok
	}
	p, err := nuevoPrograma(leer, &s.out, &s.err)
	if err != nil {
		t.Fatal(err)
	}
	p.conectar = func() (api, error) {
		t.Fatal("construyó el cliente de App Store Connect")
		return nil, errAPI("inalcanzable")
	}
	return p, s
}

// atraparPrueba corre f y devuelve la excepción que deje escapar, de cualquier tipo.
func atraparPrueba(f func()) *excepcion {
	return atrapar(f, errRuntime, errClave, errTipo, errIteracion, errValor, errURL, "IndexError")
}

// lanza comprueba que e es un RuntimeError cuyo mensaje casa con patron.
func lanza(t testing.TB, e *excepcion, patron string) {
	t.Helper()
	if e == nil {
		t.Fatalf("no lanzó; se esperaba RuntimeError %q", patron)
	}
	if e.tipo != errRuntime || !regexp.MustCompile(patron).MatchString(e.msg) {
		t.Fatalf("lanzó %s; se esperaba RuntimeError %q", e.repr(), patron)
	}
}

// base es la ruta sin consulta y consulta sus parámetros.
func base(ruta string) string { b, _, _ := strings.Cut(ruta, "?"); return b }

func consulta(t testing.TB, ruta string) url.Values {
	t.Helper()
	_, q, _ := strings.Cut(ruta, "?")
	v, err := url.ParseQuery(q)
	if err != nil {
		t.Fatalf("consulta ilegible %q: %v", ruta, err)
	}
	return v
}
