// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSinCuentaSoloSiNadieHaEntrado: recién instalada, la suite trabaja sin cuenta; donde ya
// se entró alguna vez sigue con ella; y lo que elige la persona manda sobre las dos cosas.
func TestSinCuentaSoloSiNadieHaEntrado(t *testing.T) {
	aparte(t)
	if !SinCuenta() {
		t.Error("recién instalada, la suite pide cuenta")
	}
	if err := PonerModo(ModoCuenta); err != nil {
		t.Fatal(err)
	}
	if SinCuenta() {
		t.Error("con «Conectar con Sytue» elegido sigue sin cuenta")
	}
	if err := PonerModo(""); err != nil {
		t.Fatal(err)
	}
	MarcarSesion()
	if SinCuenta() {
		t.Error("donde ya se había entrado, al actualizar se abre sin cuenta")
	}
	if err := PonerModo(ModoEquipo); err != nil {
		t.Fatal(err)
	}
	if !SinCuenta() {
		t.Error("con «Usar sin cuenta» elegido sigue pidiendo la cuenta")
	}
}

// TestElModoNoTocaLosDemasAjustes: elegir el modo conserva la apariencia y el idioma.
func TestElModoNoTocaLosDemasAjustes(t *testing.T) {
	aparte(t)
	if err := Cambiar(func(a *Ajustes) { a.Tema, a.Idioma = "oscuro", "ca" }); err != nil {
		t.Fatal(err)
	}
	if err := PonerModo(ModoEquipo); err != nil {
		t.Fatal(err)
	}
	if a := Leer().Ajustes; a.Tema != "oscuro" || a.Idioma != "ca" || a.Modo != ModoEquipo {
		t.Errorf("quedó %+v", a)
	}
}

// TestSinPoderLeerNoEsSinCuenta: unos ajustes que el sistema no deja leer (iOS con el
// teléfono bloqueado) no son una instalación nueva.
func TestSinPoderLeerNoEsSinCuenta(t *testing.T) {
	aparte(t)
	dir, err := Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	// Una carpeta donde va el fichero: se lee con error y no es «no existe».
	if err := os.Mkdir(filepath.Join(dir, ficheroAjustes), 0o700); err != nil {
		t.Fatal(err)
	}
	if SinCuenta() {
		t.Error("con los ajustes ilegibles se abre sin cuenta")
	}
}

// TestLaCuentaDelBroker: solo un broker que dice que nunca guardó una sesión vale para
// abrir sin cuenta; uno anterior, que no lo dice, no.
func TestLaCuentaDelBroker(t *testing.T) {
	for estado, quiero := range map[string]bool{
		`{"generacion":"a","con_cuenta":false}`: false,
		`{"generacion":"a","con_cuenta":true}`:  true,
		`{"generacion":"a"}`:                    true,
		`{"generacion":"","bloqueo":true}`:      true,
		`no es JSON`:                            true,
		``:                                      true,
	} {
		if got := cuentaEnBroker(estado); got != quiero {
			t.Errorf("cuentaEnBroker(%s) = %v; quiero %v", estado, got, quiero)
		}
	}
}

// TestAlMigrarQuienTeniaCuentaLaConserva: la carpeta del grupo de Apple nace sin la marca de
// sesión; quien ya había entrado, aunque no hubiera tocado ningún ajuste, sigue con cuenta, y
// quien no, sin ella.
func TestAlMigrarQuienTeniaCuentaLaConserva(t *testing.T) {
	for _, conSesion := range []bool{true, false} {
		antes, dir := t.TempDir(), aparte(t)
		if err := os.MkdirAll(filepath.Join(antes, "sytue"), permisoCarpeta); err != nil {
			t.Fatal(err)
		}
		if conSesion {
			if err := os.WriteFile(filepath.Join(antes, "sytue", ficheroSesion), []byte("marca"), permisoFichero); err != nil {
				t.Fatal(err)
			}
		}
		if err := migrarPreferencias(filepath.Dir(dir), antes); err != nil {
			t.Fatal(err)
		}
		if SinCuenta() == conSesion {
			t.Errorf("con sesión anterior = %v, SinCuenta() = %v", conSesion, !conSesion)
		}
	}
}
