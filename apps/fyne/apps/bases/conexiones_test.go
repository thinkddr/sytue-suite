// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestConexionesDeSoloLectura: el propietario concede a Calcus la tabla entera y a otro
// producto solo una vista; ve el token una vez, lo cambia preguntando antes y revoca.
func TestConexionesDeSoloLectura(t *testing.T) {
	f := nuevoFalso(1)
	f.vistas["t1"] = []m{
		{"id": "v1", "table_id": "t1", "name": "Mayores", "kind": "grid", "config": m{}},
		{"id": "v2", "table_id": "t1", "name": "Alta", "kind": "form", "config": m{}},
	}
	p, w := abrir(t, f)
	pulsarEnMenu(t, w, "Clientes", "Conexiones")
	capturar(t, w, "dialogo-conexiones")
	if got := textos(w); !strings.Contains(got, "Todavía no hay conexiones.") {
		t.Fatalf("sin conexiones no se dice:\n%s", got)
	}
	if b := boton(w, "Crear conexión"); b == nil || !b.Inerte {
		t.Error("una conexión sin nombre no se crea")
	}

	nombre := func() { campoDeDialogo(t, w, "Nombre de la conexión").PonerTexto(" Informe ") }
	nombre()
	campoDeDialogo(t, w, "Válida durante (días)").PonerTexto("366")
	pulsar(t, w, "Crear conexión")
	if got := textos(w); !strings.Contains(got, "Escribe un número de días entre 1 y 365.") {
		t.Errorf("366 días no se explican:\n%s", got)
	}
	campoDeDialogo(t, w, "Válida durante (días)").PonerTexto("30")
	elegir(t, w, "Producto que la usará", "SyERP")
	pulsar(t, w, "Crear conexión")
	if got := textos(w); !strings.Contains(got, "Este producto solo lee una vista: crea una y elígela.") {
		t.Errorf("la tabla entera para SyERP no se explica:\n%s", got)
	}
	if n := len(f.peticiones("POST /tables/t1/connections")); n != 0 {
		t.Fatalf("lo que no vale se ha mandado %d veces", n)
	}
	// La vista «Alta» es un formulario: no se ofrece.
	elegir(t, w, "Qué puede leer", "Solo la vista Mayores")
	pulsar(t, w, "Crear conexión")
	if !f.vio(`POST /tables/t1/connections {"name":"Informe","view_id":"v1","days":30,"consumer":"erp"}`) {
		t.Fatalf("crear: %q", f.peticiones("POST /tables/t1/connections"))
	}
	if got := campoDeDialogo(t, w, "Token de la conexión").Texto(); got != "tok-1" {
		t.Errorf("el token recién creado es %q", got)
	}
	if got := textos(w); !strings.Contains(got, "Informe") || !strings.Contains(got, "Nunca se ha leído") {
		t.Errorf("la conexión nueva no sale en la lista:\n%s", got)
	}

	// Cambiar el token pregunta antes: quien lo usa se queda fuera.
	pulsar(t, w, "Token nuevo")
	if len(f.peticiones("POST /connections/")) != 0 {
		t.Fatal("el token se cambia sin preguntar")
	}
	pulsar(t, w, "Token nuevo") // el de la confirmación, que está encima
	if got := campoDeDialogo(t, w, "Token de la conexión").Texto(); got != "tok-2" {
		t.Errorf("el token nuevo es %q", got)
	}
	pulsar(t, w, "Revocar")
	if got := textos(w); !strings.Contains(got, "Revocada") || strings.Contains(got, "tok-2") || boton(w, "Revocar") != nil {
		t.Errorf("tras revocar:\n%s", got)
	}

	// Quien no es propietario no las ve.
	f.rol = "editor"
	p.Abrir("b1")
	if slices.Contains(elementosDe(t, w, "Clientes"), "Conexiones") {
		t.Error("un editor no concede conexiones")
	}
}

func TestElEstadoDeUnaConexion(t *testing.T) {
	ahora := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	for quiero, c := range map[string]api.BasesConnection{
		"active":  {ExpiresAt: ahora.Add(time.Hour)},
		"expired": {ExpiresAt: ahora},
		"revoked": {ExpiresAt: ahora.Add(time.Hour), RevokedAt: &ahora},
	} {
		if got := estadoDeConexion(c, ahora); got != quiero {
			t.Errorf("%+v está %s, quiero %s", c, got, quiero)
		}
	}
}
