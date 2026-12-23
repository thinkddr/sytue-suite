// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
)

func correr(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		t.Fatal(err)
	}
	var salida, errores bytes.Buffer
	sinAPI := func(appstore.Entorno) (capacidades.API, error) {
		t.Error("--seco y los errores de uso no hablan con Apple")
		return nil, errors.New("sin API")
	}
	codigo := ejecutar(raiz, args, func(string) (string, bool) { return "", false }, sinAPI, &salida, &errores)
	return codigo, salida.String(), errores.String()
}

// La misma línea que daba `apple-widgets.py --seco` sobre el árbol: todas las apps con
// widget en el orden del catálogo, el grupo de la suite y Push en los hosts.
func TestSecoEsElDeApplePy(t *testing.T) {
	t.Setenv("SYTUE_WIDGETS_APPLE", "1")
	t.Setenv("SYTUE_DESPERTAR_APPLE", "1")
	codigo, salida, errores := correr(t, "--seco")
	quiero := `{"widgets": ["eu.sytue.bases.widgets", "eu.sytue.calcus.widgets", "eu.sytue.calendar.widgets", ` +
		`"eu.sytue.cast.widgets", "eu.sytue.certipdf.widgets", "eu.sytue.contacts.widgets", "eu.sytue.diapos.widgets", ` +
		`"eu.sytue.docus.widgets", "eu.sytue.drive.widgets", "eu.sytue.erp.widgets", "eu.sytue.one.widgets", ` +
		`"eu.sytue.mail.widgets", "eu.sytue.notes.widgets", "eu.sytue.photos.widgets", "eu.sytue.rooms.widgets"], ` +
		`"group": "group.eu.sytue.suite", "hostPush": true}` + "\n"
	if codigo != 0 || salida != quiero || errores != "" {
		t.Errorf("salida %d\n%s\nquiero\n%s\nerrores %q", codigo, salida, quiero, errores)
	}
}

func TestSecoConAppsYSinDespertar(t *testing.T) {
	for _, c := range []struct{ widgets, despertar, push string }{
		{"1", "0", "false"}, {"0", "1", "false"}, {"1", "1", "true"},
	} {
		t.Setenv("SYTUE_WIDGETS_APPLE", c.widgets)
		t.Setenv("SYTUE_DESPERTAR_APPLE", c.despertar)
		codigo, salida, _ := correr(t, "mail", "--seco", "hub")
		quiero := `{"widgets": ["eu.sytue.mail.widgets", "eu.sytue.one.widgets"], "group": "group.eu.sytue.suite", "hostPush": ` + c.push + "}\n"
		if codigo != 0 || salida != quiero {
			t.Errorf("%+v: %d %s", c, codigo, salida)
		}
	}
}

func TestErroresDeUso(t *testing.T) {
	const catalogoWidgetKit = "las apps deben pertenecer al catálogo WidgetKit y no repetirse"
	for _, c := range []struct {
		args    []string
		mensaje string
	}{
		{[]string{"--seco", "mail", "mail"}, catalogoWidgetKit},
		{[]string{"--seco", "noexiste"}, catalogoWidgetKit},
		{[]string{"--registrar", "--seco"}, "--seco y --registrar son incompatibles"},
		{[]string{"--registrar", "mail", "mail"}, catalogoWidgetKit},
		{[]string{"noexiste"}, catalogoWidgetKit},
		{[]string{"--seco", "--otro"}, "argumento desconocido: --otro"},
	} {
		codigo, salida, errores := correr(t, c.args...)
		if codigo != 2 || salida != "" || !strings.HasPrefix(errores, uso+"\napple-widgets: error: ") ||
			!strings.Contains(errores, c.mensaje) {
			t.Errorf("%v: %d %q %q", c.args, codigo, salida, errores)
		}
	}
	if codigo, salida, _ := correr(t, "--help"); codigo != 0 || salida != uso+"\n" {
		t.Errorf("--help: %d %q", codigo, salida)
	}
}

// Un interruptor que no vale para con el mensaje del catálogo y salida 1.
func TestInterruptorRoto(t *testing.T) {
	t.Setenv("SYTUE_WIDGETS_APPLE", "quizá")
	codigo, salida, errores := correr(t, "--seco")
	if codigo != 1 || salida != "" || errores != "SYTUE_WIDGETS_APPLE vale «quizá»: solo YES/NO (o 1/0 en el entorno)\n" {
		t.Errorf("%d %q %q", codigo, salida, errores)
	}
}
