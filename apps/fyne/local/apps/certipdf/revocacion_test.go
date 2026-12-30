// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/apps/certipdf"
	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
)

// TestLaRevocacionEnLineaLaEnciendeLaPersona (ADR 0093): de partida no hay consulta —
// verificar no sale a la red—; encendida en Ajustes, la hay, y es la MISMA de una
// verificación a otra (lo sabido de un certificado se recuerda); apagada, deja de haberla
// en el acto. Sin portero, nunca.
func TestLaRevocacionEnLineaLaEnciendeLaPersona(t *testing.T) {
	prefs := prefsDePrueba{}
	r := nuevaRevocacionLocal(&ajustesFirma{personal: prefs, red: red.Abrir("")})
	if r.motor() != nil {
		t.Fatal("de partida verificar ya pregunta en línea")
	}
	p := &certipdf.Pantalla{}
	r.pantalla(p)
	if p.Revocacion == nil || p.Revocacion.Leer() {
		t.Fatal("la casilla de Ajustes no está, o sale marcada sin que nadie la marque")
	}
	p.Revocacion.Poner(true)
	if prefs[claveRevocacion] != "1" || !p.Revocacion.Leer() {
		t.Fatalf("marcar la casilla no se guardó: %q", prefs[claveRevocacion])
	}
	primera := r.motor()
	if primera == nil || r.motor() != primera {
		t.Fatal("encendida, no hay consulta o no es la misma de una verificación a otra")
	}
	p.Revocacion.Poner(false)
	if r.motor() != nil {
		t.Fatal("apagada, sigue preguntando")
	}

	sinPortero := nuevaRevocacionLocal(&ajustesFirma{personal: prefsDePrueba{claveRevocacion: "1"}})
	if sinPortero.motor() != nil {
		t.Fatal("sin portero hay consulta: saldría por fuera de él")
	}
}

// TestLaRevocacionLocalNoVaAEsteEquipoNiALaRedDeCasa: la barrera de cada dirección
// (también de cada redirección) corta lo que no es http(s), las IP literales que no son
// públicas —este equipo, la red de casa, los metadatos de una nube— y todo con «Sin
// conexión»; un nombre se deja al portero, que lo mira ya resuelto al marcar.
func TestLaRevocacionLocalNoVaAEsteEquipoNiALaRedDeCasa(t *testing.T) {
	portero := red.Abrir("")
	r := nuevaRevocacionLocal(&ajustesFirma{personal: prefsDePrueba{}, red: portero})
	for _, d := range []string{
		"ldap://ldap.ejemplo.eu/cn=CA?certificateRevocationList", "ftp://crl.ejemplo.eu/ca.crl", "http:///sin-host", "%zz",
		"http://127.0.0.1/ocsp", "http://[::1]/ocsp", "http://192.168.1.10/ca.crl", "http://10.0.0.7/ocsp",
		"http://169.254.169.254/latest/meta-data/", "http://100.64.0.1/ocsp", "http://0.0.0.0/ocsp",
	} {
		if err := r.validar(t.Context(), d); !errors.Is(err, red.ErrDenegado) {
			t.Errorf("%s: %v; quiero ErrDenegado", d, err)
		}
	}
	for _, d := range []string{"http://ocsp.ejemplo.eu/", "https://crl.ejemplo.eu/ca.crl", "http://ocsp.ejemplo.eu:8080/x"} {
		if err := r.validar(t.Context(), d); err != nil {
			t.Errorf("%s: %v; es una dirección pública y la decide el portero", d, err)
		}
	}
	if err := portero.PonerSinConexion(true); err != nil {
		t.Fatal(err)
	}
	if err := r.validar(t.Context(), "http://ocsp.ejemplo.eu/"); !errors.Is(err, red.ErrDenegado) {
		t.Errorf("con «Sin conexión»: %v", err)
	}
}
