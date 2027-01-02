// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"sync"
	"testing"
)

// TestLasTablasSeLeenEnTodosLosIdiomas: la tabla de un idioma se lee al pedirla, así que
// un fichero mal generado ya no tira el arranque. Lo tiene que ver esta prueba.
//
// VISTO EN ROJO poniendo un número donde paises.json lleva el nombre de España en maltés:
// «i18n: paises.json, mt: json: cannot unmarshal number».
func TestLasTablasSeLeenEnTodosLosIdiomas(t *testing.T) {
	for _, l := range Locales {
		if f := fechas.de(l); len(f.Fecha) == 0 || len(f.MesesLargos) != 12 || f.Dias[0] == "" {
			t.Errorf("fechas.json no trae completo el idioma %s", l)
		}
		if f := formatos.de(l); f.Porcentaje == "" || f.Moneda == "" {
			t.Errorf("formato.json no trae completo el idioma %s", l)
		}
		if p := paises.de(l); p["ES"] == "" {
			t.Errorf("paises.json no trae el idioma %s", l)
		}
	}
}

func TestPorIdiomaLeeSoloElPedido(t *testing.T) {
	// El francés está roto a propósito: leer el español no lo toca.
	tabla := porIdioma[map[string]string]{fichero: "prueba.json", crudo: []byte(`{"es":{"a":"uno"},"en":{"a":"one"},"fr":7}`)}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if v := tabla.de("es")["a"]; v != "uno" {
				t.Errorf("es: %q", v)
			}
			if v := tabla.de("en")["a"]; v != "one" {
				t.Errorf("en: %q", v)
			}
		})
	}
	wg.Wait()
	if n := len(*tabla.leidos.Load()); n != 2 {
		t.Errorf("se han leído %d idiomas y se han pedido dos", n)
	}
	if v := tabla.de("xx"); v != nil {
		t.Errorf("un idioma que no está da %v", v)
	}
	defer func() {
		if recover() == nil {
			t.Error("una entrada rota no entra en pánico")
		}
	}()
	tabla.de("fr")
}

// TestFormatearNoVuelveALeerLaTabla: la lista de Drive y la agenda ponen una fecha por fila.
func TestFormatearNoVuelveALeerLaTabla(t *testing.T) {
	formatos.de("es")
	if n := testing.AllocsPerRun(100, func() { formatos.de("es") }); n != 0 {
		t.Errorf("pedir un idioma ya leído asigna %.0f veces", n)
	}
}
