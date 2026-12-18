// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import "testing"

// La fusión de organizaciones descarta el perfil fiscal del origen cuando los dos
// NIF son el mismo (gancho del ERP, migraciones 0106 y 0109 de syerp). Un falso
// «distinto» solo frena la fusión; un falso «igual» borra el perfil de otra
// empresa. Por eso las formas escritas de un mismo NIF tienen que coincidir, y un
// prefijo de OTRO país no se puede quitar como si fuera adorno.
//
// VISTO EN ROJO (2026-12-14): comparando como comparaba el gancho (upper sin más),
// «b-12.345.678» y «ESB12345678» salían distintos de «B12345678»; y con MismoNIF,
// «ESB12345678» y «FRB12345678» salían el mismo.
func TestNIFComparableJuntaLasFormasDeUnMismoNIF(t *testing.T) {
	type lado struct{ nif, pais string }
	casos := []struct {
		a, b  lado
		mismo bool
	}{
		{lado{"B12345678", "ES"}, lado{"b-12.345.678", "ES"}, true},
		{lado{"B12345678", "ES"}, lado{"ESB12345678", "ES"}, true},
		{lado{"b-12.345.678", "ES"}, lado{"ES B 12345678", "ES"}, true},
		{lado{"EL123456789", "GR"}, lado{"123456789", "GR"}, true},
		// El prefijo de otro país no es opcional: son dos empresas.
		{lado{"ESB12345678", "ES"}, lado{"FRB12345678", "FR"}, false},
		{lado{"B12345678", "ES"}, lado{"FRB12345678", "FR"}, false},
		{lado{"B12345678", "ES"}, lado{"B12345678", "FR"}, false},
		// Fuera de la Unión no hay prefijo que quitar, pero el país sigue contando.
		{lado{"123", "US"}, lado{"123", "CH"}, false},
		{lado{"123", "US"}, lado{"1-2-3", "us"}, true},
		{lado{"B12345678", "ES"}, lado{"A87654321", "ES"}, false},
	}
	for _, c := range casos {
		ca, cb := NIFComparable(c.a.nif, c.a.pais), NIFComparable(c.b.nif, c.b.pais)
		if (ca == cb) != c.mismo {
			t.Errorf("%q (%s) → %q y %q (%s) → %q: mismo=%v, se esperaba %v",
				c.a.nif, c.a.pais, ca, c.b.nif, c.b.pais, cb, ca == cb, c.mismo)
		}
	}
	for _, vacio := range []string{"", " - . "} {
		if got := NIFComparable(vacio, "ES"); got != "" {
			t.Errorf("NIFComparable(%q) = %q: un NIF vacío no se puede comparar con nada", vacio, got)
		}
	}
}

// El código ISO del propio país escrito delante también es un prefijo opcional,
// aunque no sea el del IVA: «GR» en Grecia, cuyo prefijo IVA es EL, y el de su país
// fuera de la Unión (GB, NO). Sin esto, la misma empresa griega o británica escrita
// con su prefijo y sin él salía como «dos empresas» y frenaba la fusión con un texto
// falso. Solo si lo que sigue empieza por una cifra: «CHE» es parte del número suizo,
// no un prefijo, y quitarle «CH» dejaría otro número.
//
// VISTO EN ROJO (2026-12-14): con NIFComparable reconociendo solo los prefijos IVA
// de la Unión, «GR123456789» daba «ELGR123456789» y «GB123456789» daba
// «GB:GB123456789», distintos de «EL123456789» y de «GB:123456789».
func TestNIFComparableConElCodigoDeSuPropioPais(t *testing.T) {
	type lado struct{ nif, pais string }
	casos := []struct {
		a, b  lado
		mismo bool
	}{
		{lado{"GR123456789", "GR"}, lado{"EL123456789", "GR"}, true},
		{lado{"GR 123 456 789", "GR"}, lado{"123456789", "GR"}, true},
		{lado{"GB123456789", "GB"}, lado{"123456789", "GB"}, true},
		{lado{"NO123456789MVA", "NO"}, lado{"123456789MVA", "NO"}, true},
		{lado{"CHE-123.456.789", "CH"}, lado{"CHE123456789", "CH"}, true},
		// El código de otro país no es el propio: sigue siendo otra empresa.
		{lado{"GB123456789", "GB"}, lado{"123456789", "US"}, false},
		{lado{"US123456789", "GB"}, lado{"123456789", "GB"}, false},
		{lado{"GR123456789", "GR"}, lado{"123456789", "CY"}, false},
		// Sin cifra detrás no se quita: «CHE…» y «E…» son números distintos.
		{lado{"CHE123456789", "CH"}, lado{"E123456789", "CH"}, false},
	}
	for _, c := range casos {
		ca, cb := NIFComparable(c.a.nif, c.a.pais), NIFComparable(c.b.nif, c.b.pais)
		if (ca == cb) != c.mismo {
			t.Errorf("%q (%s) → %q y %q (%s) → %q: mismo=%v, se esperaba %v",
				c.a.nif, c.a.pais, ca, c.b.nif, c.b.pais, cb, ca == cb, c.mismo)
		}
	}
}
