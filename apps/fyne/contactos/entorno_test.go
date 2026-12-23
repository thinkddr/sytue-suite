// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los mismos casos que `client/ficha-ampliada.test.ts`.

func deOrganizacion(id, org string) api.Contact {
	c := persona(id, id)
	c.Organization = org
	return c
}

func TestLosCompanerosSonLosDeLaMismaOrganizacion(t *testing.T) {
	ana, luis, marta := deOrganizacion("ana", "Logística Sur"), deOrganizacion("luis", " logistica sur "), deOrganizacion("marta", "Otra")
	if got := nombres(companeros(ana, []api.Contact{ana, luis, marta})); !iguales(got, []string{"luis"}) {
		t.Errorf("compañeros de Ana: %v", got)
	}
	if got := companeros(persona("sola", "Sola"), []api.Contact{ana, persona("x", "X")}); len(got) != 0 {
		t.Errorf("sin organización no hay compañeros, y salen %v", nombres(got))
	}
}

func TestUnaRelacionSoloSeEnlazaSiHayUna(t *testing.T) {
	ana := persona("a1", "Ana García")
	if x := contactoPorNombre("ana garcia", []api.Contact{persona("luis", "Luis"), ana}); x == nil || x.ID != "a1" {
		t.Errorf("no enlaza a la única Ana García: %v", x)
	}
	if x := contactoPorNombre("Ana García", []api.Contact{ana, persona("a2", "Ana García")}); x != nil {
		t.Errorf("con dos Ana García enlaza a %s", x.ID)
	}
}

func TestYaExisteComparaConYSinPrefijo(t *testing.T) {
	ana := persona("ana", "Ana")
	ana.Emails = []api.ContactEmail{{Email: "Ana@x.eu"}}
	ana.Phones = []api.ContactPhone{{Phone: "+34 600 11 22 33"}}
	libreta := []api.Contact{persona("luis", "Luis"), ana}
	if x := yaGuardado(nil, []string{"600112233"}, libreta); x == nil || x.ID != "ana" {
		t.Errorf("por teléfono sin prefijo: %v", x)
	}
	if x := yaGuardado([]string{" ana@X.eu"}, nil, libreta); x == nil || x.ID != "ana" {
		t.Errorf("por correo: %v", x)
	}
	if x := yaGuardado([]string{""}, []string{"112"}, libreta); x != nil {
		t.Errorf("con tres cifras no se compara, y sale %s", x.ID)
	}
}

// TestLosVistosVanDelUltimoAlPrimero: sin repetir, con tope y por persona (el almacén).
func TestLosVistosVanDelUltimoAlPrimero(t *testing.T) {
	alm := &almacenDePrueba{}
	a := &App{Almacen: alm}
	for i := range TopeVistos + 3 {
		a.anotarVisto(persona(fmt.Sprint("c", i), "X"))
	}
	a.anotarVisto(persona("c5", "X"))
	if len(a.vistos) != TopeVistos || a.vistos[0] != "u-c5" || slices.Index(a.vistos[1:], "u-c5") >= 0 {
		t.Fatalf("vistos %v", a.vistos)
	}
	b := &App{Almacen: alm}
	b.restaurarRecuerdos()
	if !iguales(b.vistos, a.vistos) {
		t.Errorf("al volver a entrar: %v, y eran %v", b.vistos, a.vistos)
	}
	alm.Poner(ClaveVistos, "{roto")
	b.restaurarRecuerdos()
	if len(b.vistos) != 0 {
		t.Errorf("con el almacén roto se empieza de cero, y hay %v", b.vistos)
	}
}

func TestUnGrupoDescartadoDejaDeValerSiCambia(t *testing.T) {
	x, y, z := persona("a", "A"), persona("b", "B"), persona("c", "C")
	a := &App{}
	a.anotarDistintos([]api.Contact{y, x})
	if !slices.Contains(a.distintos, claveDeGrupo([]api.Contact{x, y})) {
		t.Error("en otro orden no se reconoce")
	}
	if slices.Contains(a.distintos, claveDeGrupo([]api.Contact{x, y, z})) {
		t.Error("con una persona más sigue descartado")
	}
}

// TestElICSRepiteCadaAno: el 29 de febrero se queda en febrero y ninguna línea pasa de
// los 75 octetos.
func TestElICSRepiteCadaAno(t *testing.T) {
	hoy := time.Date(2026, 1, 10, 9, 0, 0, 0, time.Local)
	nacio := func(c api.Contact, y int, m time.Month, d int) api.Contact {
		f := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		c.Birthday = &f
		return c
	}
	cs := ProximosCumpleanos([]api.Contact{
		nacio(persona("ana", "Ana, "+strings.Repeat("ñandú ", 20)), 1990, 2, 15),
		nacio(persona("leo", "Leo"), 2000, 2, 29),
	}, hoy, 366)
	got := string(ICSDeCumpleanos(cs, func(c Cumpleanos) string { return "Cumple, " + c.Contacto.DisplayName() }, hoy))
	for _, quiero := range []string{
		"DTSTART;VALUE=DATE:20260215\r\nDTEND;VALUE=DATE:20260216\r\nRRULE:FREQ=YEARLY\r\n",
		"DTSTART;VALUE=DATE:20260228\r\nDTEND;VALUE=DATE:20260301\r\nRRULE:FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=-1\r\n",
		`SUMMARY:Cumple\, Ana\, `, "UID:u-leo-birthday@contacts.sytue\r\n",
	} {
		if !strings.Contains(got, quiero) {
			t.Errorf("al .ics le falta %q:\n%s", quiero, got)
		}
	}
	for l := range strings.SplitSeq(got, "\r\n") {
		if len(l) > 75 {
			t.Errorf("línea de %d octetos: %s", len(l), l)
		}
	}
}

func TestLosTelefonosParaCopiarNoSeRepiten(t *testing.T) {
	con := func(id, tel string) api.Contact {
		c := persona(id, id)
		if tel != "" {
			c.Phones = []api.ContactPhone{{Phone: tel}}
		}
		return c
	}
	got := TelefonosParaCopiar([]api.Contact{con("a", "600 11 22 33"), con("b", ""), con("c", "600112233"), con("d", "+34 976 1")})
	if !iguales(got, []string{"600 11 22 33", "+34 976 1"}) {
		t.Errorf("teléfonos %v", got)
	}
}

func TestLosGruposPorOrganizacion(t *testing.T) {
	got := GruposPorOrganizacion([]string{"Acme", "", "acmé ", "Zeta", " "}, "Sin organización")
	texto := make([]string, 0, len(got))
	for _, g := range got {
		texto = append(texto, fmt.Sprint(g.Inicial, g.Indices))
	}
	if quiero := []string{"Acme[0 2]", "Zeta[3]", "Sin organización[1 4]"}; !iguales(texto, quiero) {
		t.Errorf("grupos %v y son %v", texto, quiero)
	}
}

func TestLaNotaNuevaVaArribaConSuFecha(t *testing.T) {
	if got := conNotaNueva("Vieja\n", "  Llamó  ", "21 dic 2026"); got != "21 dic 2026 — Llamó\nVieja" {
		t.Errorf("%q", got)
	}
	if got := conNotaNueva("", "Llamó", "21 dic 2026"); got != "21 dic 2026 — Llamó" {
		t.Errorf("sin nota previa: %q", got)
	}
}
