// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// catalogoDePrueba es un catálogo con las entradas dadas: el JSON de cada una, o el
// error al leerla.
type catalogoDePrueba struct {
	entradas []records.Entry
	json     map[string][]byte
	fallos   map[string]error
}

func (c catalogoDePrueba) Entries() ([]records.Entry, error) { return c.entradas, nil }

func (c catalogoDePrueba) ReadJSON(_ context.Context, entry records.Entry) ([]byte, error) {
	if err := c.fallos[entry.ID]; err != nil {
		return nil, err
	}
	return bytes.Clone(c.json[entry.ID]), nil
}

// Abrir Bases valida el catálogo entero repartiendo las entradas entre los núcleos, y
// tiene que rechazarlo igual que cuando las leía una a una: por cualquier entrada que no
// es de la fuente, es binaria, no se puede leer o no es JSON, y con el error de la
// primera en su orden, aunque otro núcleo acabe antes.
//
// VISTO EN ROJO: sin mirar los fallos de las entradas («un registro que no es JSON: el
// catálogo se aceptó»), y quedándose con el último fallo en vez del primero («dos
// entradas que no se leen: lectura 120 en vez de lectura 37»).
func TestValidarElCatalogoRechazaComoUnaAUna(t *testing.T) {
	cfg, err := recordsConfiguration(Config{Scope: storage.Scope{Tenant: "local", Subject: "persona", Product: "bases"}})
	if err != nil {
		t.Fatal(err)
	}
	nuevo := func() catalogoDePrueba {
		c := catalogoDePrueba{json: map[string][]byte{}, fallos: map[string]error{}}
		for i := range 200 {
			id := fmt.Sprintf("r%03d", i)
			c.entradas = append(c.entradas, records.Entry{Kind: "record", ID: id, State: "live"})
			c.json[id] = fmt.Appendf(nil, `{"id":%q}`, id)
		}
		return c
	}
	lectura37, lectura120 := errors.New("lectura 37"), errors.New("lectura 120")
	casos := []struct {
		nombre  string
		cambiar func(*catalogoDePrueba)
		quiero  error
	}{
		{"todo bien", func(*catalogoDePrueba) {}, nil},
		{"un registro que no es JSON", func(c *catalogoDePrueba) { c.json["r150"] = []byte(`{"id":`) }, ErrBases},
		{"una entrada binaria", func(c *catalogoDePrueba) { c.entradas[10].Binary = true }, ErrBases},
		{"una entrada que no es de la fuente", func(c *catalogoDePrueba) { c.entradas[199].Kind = "otra" }, ErrBases},
		{"dos entradas que no se leen", func(c *catalogoDePrueba) {
			c.fallos["r037"], c.fallos["r120"] = lectura37, lectura120
		}, lectura37},
	}
	for _, caso := range casos {
		c := nuevo()
		caso.cambiar(&c)
		err := cfg.ValidateCatalog(context.Background(), c)
		switch {
		case caso.quiero == nil && err != nil:
			t.Errorf("%s: el catálogo se rechazó: %v", caso.nombre, err)
		case caso.quiero != nil && err == nil:
			t.Errorf("%s: el catálogo se aceptó", caso.nombre)
		case caso.quiero != nil && !errors.Is(err, caso.quiero):
			t.Errorf("%s: %v en vez de %v", caso.nombre, err, caso.quiero)
		}
	}
}

// La primera foto lee las filas vivas repartidas entre los núcleos y tiene que dar lo
// mismo que leyéndolas una a una: todos los registros vivos y ninguno borrado, y si una
// fila no se lee o no es de su tipo, el error de la primera en su orden.
//
// VISTO EN ROJO: sin mirar los fallos al leer cada fila («un registro que no es de su
// tipo: la foto se leyó»; antes de esta prueba no lo cazaba ninguna), y quedándose con
// el último fallo en vez del primero («dos filas que no se leen: lectura 120 en vez de
// lectura 37»).
func TestLaPrimeraFotoLeeComoUnaAUna(t *testing.T) {
	nuevo := func() catalogoDePrueba {
		c := catalogoDePrueba{json: map[string][]byte{}, fallos: map[string]error{}}
		for i := range 200 {
			id := fmt.Sprintf("r%03d", i)
			estado := "live"
			if i%10 == 9 {
				estado = "trash"
			}
			c.entradas = append(c.entradas, records.Entry{Kind: "record", ID: id, State: estado})
			c.json[id] = fmt.Appendf(nil, `{"id":%q,"table_id":"t"}`, id)
		}
		return c
	}
	f, err := leerFotoDe(context.Background(), nuevo())
	if err != nil {
		t.Fatal(err)
	}
	if len(f.mundo.registros) != 180 {
		t.Fatalf("la foto tiene %d registros, no los 180 vivos", len(f.mundo.registros))
	}
	for id := range f.mundo.registros {
		if id[3] == '9' {
			t.Fatalf("la foto tiene %s, que está en la papelera", id)
		}
	}
	lectura37, lectura120 := errors.New("lectura 37"), errors.New("lectura 120")
	casos := []struct {
		nombre  string
		cambiar func(*catalogoDePrueba)
		quiero  error
	}{
		{"un registro que no es de su tipo", func(c *catalogoDePrueba) { c.json["r150"] = []byte(`{"id":5}`) }, ErrBases},
		{"dos filas que no se leen", func(c *catalogoDePrueba) {
			c.fallos["r037"], c.fallos["r120"] = lectura37, lectura120
		}, lectura37},
	}
	for _, caso := range casos {
		c := nuevo()
		caso.cambiar(&c)
		switch _, err := leerFotoDe(context.Background(), c); {
		case err == nil:
			t.Errorf("%s: la foto se leyó", caso.nombre)
		case !errors.Is(err, caso.quiero):
			t.Errorf("%s: %v en vez de %v", caso.nombre, err, caso.quiero)
		}
	}
}
