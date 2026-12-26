// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// vectoresCarpetaRecordada es `testdata/carpeta-recordada.json`, que recorre también
// `carpeta-recordada.test.ts` de la web.
type vectoresCarpetaRecordada struct {
	Casos []struct {
		Nombre   string  `json:"nombre"`
		Guardado *string `json:"guardado"`
		Sytue    []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Role string `json:"role"`
		} `json:"sytue"`
		// Externas nil es el resumen que no contestó; vacías, ninguna cuenta.
		Externas *[]api.ExternalMailAccountSummary `json:"externas"`
		Esperado *aperturaWeb                      `json:"esperado"`
	} `json:"casos"`
}

// aperturaWeb es `AperturaCorreo` de la web, tal como la escriben los vectores.
type aperturaWeb struct {
	Tipo    string `json:"tipo"`
	ID      string `json:"id"`
	Cuenta  string `json:"cuenta"`
	Carpeta string `json:"carpeta"`
	Rol     string `json:"rol"`
}

func comoEnLaWeb(a aperturaCorreo) aperturaWeb {
	switch {
	case a.Externa == nil:
		return aperturaWeb{Tipo: recordadaBuzon, ID: a.Buzon}
	case a.Externa.Mezclada():
		return aperturaWeb{Tipo: recordadaUnificado, Rol: a.Externa.Unificado}
	default:
		return aperturaWeb{Tipo: recordadaCarpeta, Cuenta: a.Externa.Cuenta, Carpeta: a.Externa.Carpeta}
	}
}

// Mail se abría siempre en Recibidos. Ahora abre la última carpeta elegida en este
// dispositivo, con los mismos casos que la web.
//
// VISTO EN ROJO (2026-12-21): con `aperturaRecordada` abriendo siempre Recibidos, como
// antes, fallan todos los casos que abren otra carpeta.
func TestLaCarpetaRecordadaEsLaDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/carpeta-recordada.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectoresCarpetaRecordada
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Casos) < 15 {
		t.Fatalf("solo hay %d casos en los vectores", len(v.Casos))
	}
	for _, c := range v.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			sytue := make([]api.Mailbox, 0, len(c.Sytue))
			for _, s := range c.Sytue {
				sytue = append(sytue, api.Mailbox{ID: s.ID, Name: s.Name, Role: s.Role})
			}
			var arbol *ArbolDeBuzones
			if c.Externas != nil {
				a := arbolDeBuzones("es", sytue, *c.Externas)
				arbol = &a
			}
			guardado := ""
			if c.Guardado != nil {
				guardado = *c.Guardado
			}
			a, ok := aperturaRecordada(leerCarpetaRecordada(guardado), sytue, arbol)
			switch {
			case c.Esperado == nil && ok:
				t.Fatalf("abre %+v y no había nada que abrir", comoEnLaWeb(a))
			case c.Esperado != nil && !ok:
				t.Fatalf("no abre nada y la web abre %+v", *c.Esperado)
			case ok && comoEnLaWeb(a) != *c.Esperado:
				t.Fatalf("abre %+v y la web abre %+v", comoEnLaWeb(a), *c.Esperado)
			}
		})
	}
}

// La carpeta que se elige se guarda en el almacén por persona, y la próxima vez Mail se
// abre en ella sin pedir antes Recibidos. Es `carpeta-recordada-app.test.tsx` de la web.
//
// VISTO EN ROJO (2026-12-21): con `cargarCarpetas` eligiendo siempre Recibidos, como
// antes, «g a» no guardaba nada y Mail volvía a abrirse en Recibidos.
func TestMailSeAbreEnLaUltimaCarpetaElegida(t *testing.T) {
	prefs := almacenAjustesFalso{}
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	b.Preferencias = prefs
	b.Arrancar(context.Background())
	if b.P.Menu.CarpetaID != "in" {
		t.Fatalf("sin nada guardado se abre %q y no Recibidos", b.P.Menu.CarpetaID)
	}
	b.atajoDeIr('g')
	b.atajoDeIr('a')
	if want := (carpetaRecordada{Tipo: recordadaBuzon, ID: "ar", Rol: "archive"}); leerCarpetaRecordada(prefs[ClaveCarpeta]) != want {
		t.Fatalf("«g a» guarda %q", prefs[ClaveCarpeta])
	}

	s := servicioDeEjemplo()
	otra, _ := buzonDePrueba(t, s)
	otra.Preferencias = prefs
	otra.Arrancar(context.Background())
	if otra.P.Menu.CarpetaID != "ar" || otra.P.Bandeja.Titulo != "Archivo" {
		t.Fatalf("al volver a abrir Mail se abre %q («%s») y no Archivo", otra.P.Menu.CarpetaID, otra.P.Bandeja.Titulo)
	}
	if slices.Contains(s.llamadas, "Messages(in,)") {
		t.Errorf("se pidió Recibidos antes de abrir la recordada: %v", s.llamadas)
	}
}

// La carpeta recordada de una cuenta externa espera al resumen de las cuentas y se abre
// sin pasar por Recibidos. Si el resumen no contesta, Recibidos, y lo guardado sigue
// para la próxima vez; si la persona elige otra cosa mientras tanto, manda lo suyo.
//
// VISTO EN ROJO (2026-12-21): sin esperar al resumen se abría Recibidos y se quedaba ahí.
func TestLaCarpetaRecordadaDeUnaCuentaEsperaAlResumen(t *testing.T) {
	guardada := `{"tipo":"carpeta","cuenta":"nueva","carpeta":"Label_1"}`
	nuevo := func(resumenErr error) (*Buzon, *servicioFalso, almacenAjustesFalso) {
		s := &correoFalso{
			cuentas:    cuentaGmailNueva(),
			carpetas:   map[string][]api.ExternalMailFolder{"nueva": carpetasDeGmail},
			paginas:    map[string]api.ExternalMailPage{"nueva/Label_1/": {Items: []api.ExternalMailMessage{{ID: "g1", Subject: "Factura", Date: "2026-09-11T09:00:00Z"}}}},
			resumenErr: resumenErr,
		}
		b := correoDePrueba(t, s).b
		prefs := almacenAjustesFalso{ClaveCarpeta: guardada}
		b.Preferencias = prefs
		sytue, _ := b.S.(*servicioFalso)
		return b, sytue, prefs
	}

	b, sytue, prefs := nuevo(nil)
	b.cargarCarpetas()
	if b.externa != nil || b.carpetaID != "" || b.P.Bandeja.Estado != Cargando {
		t.Fatalf("sin el resumen ya hay vista: externa %+v, carpeta %q, estado %v", b.externa, b.carpetaID, b.P.Bandeja.Estado)
	}
	b.cargarExternas()
	if b.externa == nil || b.externa.Cuenta != "nueva" || b.externa.Carpeta != "Label_1" {
		t.Fatalf("con el resumen se abre %+v y no la carpeta guardada", b.externa)
	}
	if n := sytue.pidio("Messages"); n != 0 {
		t.Errorf("se pidió Recibidos %d veces antes de abrir la recordada", n)
	}
	if cs := b.P.Bandeja.Conversaciones; len(cs) != 1 || cs[0].Ultimo.Asunto != "Factura" {
		t.Errorf("la lista de la carpeta recordada: %+v", cs)
	}
	if prefs[ClaveCarpeta] != guardada {
		t.Errorf("abrirla la guarda de otra forma: %q", prefs[ClaveCarpeta])
	}

	b, _, prefs = nuevo(errors.New("upstream"))
	b.cargarCarpetas()
	b.cargarExternas()
	if b.externa != nil || b.P.Menu.CarpetaID != "in" {
		t.Fatalf("sin resumen se abre %+v / %q y no Recibidos", b.externa, b.P.Menu.CarpetaID)
	}
	if prefs[ClaveCarpeta] != guardada {
		t.Errorf("caer en Recibidos pisa lo guardado: %q", prefs[ClaveCarpeta])
	}

	b, _, _ = nuevo(nil)
	b.cargarCarpetas()
	archivo, _ := b.carpetaDeRol("archive")
	b.ElegirCarpeta(archivo)
	b.cargarExternas()
	if b.externa != nil || b.P.Menu.CarpetaID != "ar" {
		t.Fatalf("lo elegido mientras llegaba el resumen se pierde: %+v / %q", b.externa, b.P.Menu.CarpetaID)
	}
}
