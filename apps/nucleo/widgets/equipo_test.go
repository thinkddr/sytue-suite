// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"os"
	"path/filepath"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

func conBandeja(n int64) Detail { return Detail{Counters: []Counter{{Kind: "unread", Value: n}}} }

// TestSinCuentaSeEnsenaSoloLoDeEsteEquipo: con la época de este equipo puesta se publica y
// se enseña lo suyo aunque no haya sesión, lo de la cuenta ni se ve ni se publica, y al
// volver a ella no queda nada de este equipo.
func TestSinCuentaSeEnsenaSoloLoDeEsteEquipo(t *testing.T) {
	const bundle = "eu.sytue.mail"
	cuenta := fixture(t)
	ctx := t.Context()
	if err := PublishDetail(ctx, bundle, "mail", cuenta, conBandeja(9), Vigencia); err != nil {
		t.Fatal(err)
	}
	dir, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	fichero := filepath.Join(dir, "widgets", bundle+".json")

	equipo, err := AbrirEquipo(ctx)
	if err != nil || equipo.generation == "" || equipo == cuenta {
		t.Fatalf("AbrirEquipo: %+v, %v", equipo, err)
	}
	if _, err := os.Stat(fichero); err == nil {
		t.Error("al pasar a trabajar sin cuenta queda en el disco lo que publicó la cuenta")
	}
	if err := PublishDetail(ctx, bundle, "mail", equipo, conBandeja(2), Vigencia); err != nil {
		t.Fatal(err)
	}
	if s, err := Read(bundle); err != nil || s.Counters[0].Value != 2 {
		t.Errorf("no se enseña lo de este equipo: %+v, %v", s, err)
	}
	if err := PublishDetail(ctx, bundle, "mail", cuenta, conBandeja(9), Vigencia); err == nil {
		t.Error("una app que sigue abierta con cuenta publica encima de lo de este equipo")
	}
	if err := ClearIf(ctx, ajustes.Leer().Epoca); err == nil {
		t.Error("el cierre de sesión de otra app borra lo de este equipo")
	}
	if otra, err := AbrirEquipo(ctx); err != nil || otra != equipo {
		t.Errorf("cada app abre una época distinta: %+v, %v", otra, err)
	}
	if _, err := Read(bundle); err != nil {
		t.Errorf("abrir otra app sin cuenta borra lo publicado: %v", err)
	}

	if err := CerrarEquipo(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fichero); err == nil {
		t.Error("al volver a la cuenta queda en el disco lo de este equipo")
	}
	if err := PublishDetail(ctx, bundle, "mail", equipo, conBandeja(2), Vigencia); err == nil {
		t.Error("una app que sigue abierta sin cuenta publica en un equipo con cuenta")
	}
	if err := PublishDetail(ctx, bundle, "mail", cuenta, conBandeja(9), Vigencia); err != nil {
		t.Errorf("la cuenta ya no publica: %v", err)
	}
	if s, err := Read(bundle); err != nil || s.Counters[0].Value != 9 {
		t.Errorf("no se enseña lo de la cuenta: %+v, %v", s, err)
	}
	if err := CerrarEquipo(ctx); err != nil {
		t.Error(err)
	} else if _, err := Read(bundle); err != nil {
		t.Errorf("cerrar un equipo que ya trabaja con cuenta borra lo de la cuenta: %v", err)
	}
}

// TestConectarseEscondeLoDeEsteEquipo: la persona elige la cuenta y, desde ese momento y
// antes de que abra ninguna app, el widget ya no enseña lo de este equipo.
func TestConectarseEscondeLoDeEsteEquipo(t *testing.T) {
	fixture(t)
	equipo, err := AbrirEquipo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := PublishDetail(t.Context(), "eu.sytue.mail", "mail", equipo, conBandeja(2), Vigencia); err != nil {
		t.Fatal(err)
	}
	if err := ajustes.PonerModo(ajustes.ModoCuenta); err != nil {
		t.Fatal(err)
	}
	if s, err := Read("eu.sytue.mail"); err == nil {
		t.Errorf("se sigue enseñando %+v", s)
	}
}

// TestUnaEpocaDeEquipoRotaNoEnsenaNada: ni lo de este equipo ni, por si acaso, lo de la
// cuenta; y la siguiente app que abra sin cuenta la rehace.
func TestUnaEpocaDeEquipoRotaNoEnsenaNada(t *testing.T) {
	cuenta := fixture(t)
	if err := PublishDetail(t.Context(), "eu.sytue.mail", "mail", cuenta, conBandeja(9), Vigencia); err != nil {
		t.Fatal(err)
	}
	dir, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "equipo.epoca"), []byte("rota\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := Read("eu.sytue.mail"); err == nil {
		t.Errorf("se enseña %+v", s)
	}
	if equipo, err := AbrirEquipo(t.Context()); err != nil || equipo.generation == ajustes.EquipoIlegible {
		t.Errorf("no se rehace: %+v, %v", equipo, err)
	}
}
