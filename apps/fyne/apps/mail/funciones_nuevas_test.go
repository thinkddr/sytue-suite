// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Los casos de lo que la web y Fyne deciden igual: los mismos JSON los lee
// `apps/frontend/apps/mail/src/lib/lectura-compartida.test.ts`.

func casosCompartidos[T any](t *testing.T, fichero string) T {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join("testdata", fichero))
	if err != nil {
		t.Fatal(err)
	}
	var casos T
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	return casos
}

func igual(t *testing.T, nombre string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %#v, y se esperaba %#v", nombre, got, want)
	}
}

func TestRevisarHTML(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, HTML string
		Enganosos    []EnlaceEnganoso
		Rastreadores int
	}](t, "revisar-html.json") {
		got := Revisar(c.HTML)
		if len(got.Enganosos)+len(c.Enganosos) > 0 {
			igual(t, c.Nombre, got.Enganosos, c.Enganosos)
		}
		igual(t, c.Nombre+" (rastreadores)", got.Rastreadores, c.Rastreadores)
	}
}

func TestCodigoVerificacion(t *testing.T) {
	for _, c := range casosCompartidos[[]struct{ Nombre, Asunto, Texto, Codigo string }](t, "codigos.json") {
		igual(t, c.Nombre, CodigoVerificacion(c.Asunto, c.Texto), c.Codigo)
	}
}

func TestPartirOriginal(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Datos, Cabeceras, Cuerpo string
		Tope                             int
		Cortado                          bool
	}](t, "original.json") {
		igual(t, c.Nombre, PartirOriginal([]byte(c.Datos), c.Tope), Original{c.Cabeceras, c.Cuerpo, c.Cortado})
	}
}

func TestTipoDeVista(t *testing.T) {
	for _, c := range casosCompartidos[[]struct{ Nombre, Tipo, Vista string }](t, "vista-previa.json") {
		igual(t, c.Nombre+" "+c.Tipo, tipoDeVista(c.Nombre, c.Tipo), c.Vista)
	}
}

//nolint:tagliatelle // Los nombres son los del JSON que comparte con la web.
type casosDispositivo struct {
	Fijadas []struct {
		Nombre, Hilo   string
		Fijadas, Queda []string
	}
	Busquedas []struct {
		Nombre          string
		Antes, Despues  Busquedas
		Anotar, Guardar *string
	}
	Firmas []struct {
		Nombre, De, Firma string
		Guardado          any
	}
	Seguimientos []struct {
		Nombre   string
		Ahora    time.Time
		Guardado any
		Vencidos []string
	}
	Contestados []struct {
		Nombre, Desde string
		Mensajes      []struct {
			De    string
			Fecha time.Time
		}
		Contestado bool
	}
	Fuera []struct {
		Nombre                          string
		Para, Propias, Conocidos, Fuera []string
	}
}

func TestEnElDispositivo(t *testing.T) {
	casos := casosCompartidos[casosDispositivo](t, "en-el-dispositivo.json")
	for _, c := range casos.Fijadas {
		got, _ := alternarFijada(c.Fijadas, c.Hilo)
		igual(t, c.Nombre, got, c.Queda)
	}
	for _, c := range casos.Busquedas {
		got := c.Antes
		if c.Anotar != nil {
			got = got.anotar(*c.Anotar)
		} else {
			got = got.alternarGuardada(*c.Guardar)
		}
		igual(t, c.Nombre, got, c.Despues)
	}
	for _, c := range casos.Firmas {
		igual(t, c.Nombre, firmaPara(normalizarFirmas(c.Guardado), c.De, "La de siempre"), c.Firma)
	}
	for _, c := range casos.Seguimientos {
		var hilos []string
		for _, s := range vencidos(normalizarSeguimientos(c.Guardado), c.Ahora) {
			hilos = append(hilos, s.Hilo)
		}
		igual(t, c.Nombre, hilos, c.Vencidos)
	}
	for _, c := range casos.Contestados {
		ms := make([]escrito, 0, len(c.Mensajes))
		for _, m := range c.Mensajes {
			ms = append(ms, escrito{de: m.De, fecha: m.Fecha})
		}
		igual(t, c.Nombre, Seguimiento{Hilo: "a", Desde: c.Desde, Dias: 3}.contestado(ms, []string{"yo@acme.eu"}), c.Contestado)
	}
	for _, c := range casos.Fuera {
		igual(t, c.Nombre, dominiosDeFuera(c.Para, c.Propias, c.Conocidos), c.Fuera)
	}
}
