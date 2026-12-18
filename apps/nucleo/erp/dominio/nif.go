// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import "strings"

// VariantesNIF devuelve las formas con las que un NIF puede aparecer escrito en
// otra parte: en mayúsculas, sin espacios ni guiones, y también sin el prefijo
// de país del NIF-IVA. «ES B-12345678» da ["ESB12345678", "B12345678"].
//
// El prefijo solo se quita si son DOS LETRAS: un NIF español empieza por una
// letra y una cifra (B1…, X1…), así que no se confunde con él.
func VariantesNIF(nif string) []string {
	var b strings.Builder
	for _, r := range strings.ToUpper(nif) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	n := b.String()
	if n == "" {
		return nil
	}
	if len(n) > 3 && n[0] >= 'A' && n[0] <= 'Z' && n[1] >= 'A' && n[1] <= 'Z' {
		return []string{n, n[2:]}
	}
	return []string{n}
}

// MismoNIF dice si dos NIF escritos de forma distinta son el mismo.
func MismoNIF(a, b string) bool {
	for _, x := range VariantesNIF(a) {
		for _, y := range VariantesNIF(b) {
			if x == y {
				return true
			}
		}
	}
	return false
}

// miembrosUE son los Estados de la Unión: sus empresas se identifican con el
// NIF-IVA.
var miembrosUE = func() map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Fields("AT BE BG CY CZ DE DK EE ES FI FR GR HR HU IE IT LT LU LV MT NL PL PT RO SE SI SK") {
		m[p] = true
	}
	return m
}()

// MiembroUE dice si el país (ISO 3166-1 alfa-2) es de la Unión Europea.
func MiembroUE(pais string) bool { return miembrosUE[pais] }

// PrefijoIVA es el prefijo del NIF-IVA de un país de la Unión: el de su código,
// salvo Grecia, que usa EL.
func PrefijoIVA(pais string) string {
	if pais == "GR" {
		return "EL"
	}
	return pais
}

// prefijosIVA son los prefijos con que empieza un NIF-IVA de la Unión: los
// códigos de sus Estados, con EL en lugar de GR.
var prefijosIVA = func() map[string]bool {
	m := map[string]bool{}
	for p := range miembrosUE {
		m[PrefijoIVA(p)] = true
	}
	return m
}()

// NIFComparable es la forma de un NIF con la que se decide si dos organizaciones
// son la misma empresa: solo letras y cifras, en mayúsculas (sin espacios,
// guiones ni puntos), y SIEMPRE con su país delante. El prefijo de país de la
// Unión es opcional al escribirlo: si falta, se pone el del país de la
// organización, así que «B12345678», «b-12.345.678» y «ESB12345678» de una
// organización española dan las tres «ESB12345678».
//
// El código ISO del PROPIO país escrito delante también es opcional, aunque no sea
// el prefijo del IVA: «GR123456789» de una organización griega es su NIF-IVA
// «EL123456789», y «GB123456789» de una británica da lo mismo que «123456789»:
// «GB:123456789» (fuera de la Unión, con «:», ver abajo). Solo si lo que
// sigue empieza por una cifra: en Suiza «CHE» es parte del número, y quitarle «CH»
// dejaría otro.
//
// Lo que no hace es quitar el prefijo de OTRO país: «FRB12345678» sigue siendo
// francés aunque la organización diga ES. Quitarlo (como hace MismoNIF, que no sabe
// el país) convertiría dos empresas de países distintos en la misma, y en una
// fusión eso borra el perfil fiscal de una de ellas. Fuera de la Unión no hay
// prefijo del IVA, pero el país se antepone igual, separado con «:», por la misma
// razón.
//
// El gancho de fusión del ERP lo repite en SQL (`erp_nif_comparable`, migración
// 0109 de syerp); la prueba de integración de esa migración compara las dos
// contra esta, que es la que manda.
func NIFComparable(nif, pais string) string {
	var b strings.Builder
	for _, r := range nif {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	n := strings.ToUpper(b.String())
	if n == "" {
		return ""
	}
	if len(n) > 2 && prefijosIVA[n[:2]] {
		return n
	}
	pais = strings.ToUpper(strings.TrimSpace(pais))
	if len(n) > 2 && n[:2] == pais && n[2] >= '0' && n[2] <= '9' {
		n = n[2:]
	}
	if MiembroUE(pais) {
		return PrefijoIVA(pais) + n
	}
	return pais + ":" + n
}
