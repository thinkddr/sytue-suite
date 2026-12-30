// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

type sistemaDeAvisos map[string]string

func (s sistemaDeAvisos) Programar(etiqueta string, a avisos.Aviso) (string, error) {
	s[etiqueta] = a.Titulo
	return etiqueta, nil
}

func (s sistemaDeAvisos) Cancelar(id string) error { delete(s, id); return nil }

func TestLosRecordatoriosSiguenALaCuentaYAlPermiso(t *testing.T) {
	sis := sistemaDeAvisos{}
	r := nuevosRecordatorios("calendar", filepath.Join(t.TempDir(), "r.json"), sis)
	permiso := escritorio.PermisoDado
	r.permiso = func() escritorio.Permiso { return permiso }
	vida, salir := context.WithCancel(t.Context())
	defer salir()
	dentro := true
	uno := func(context.Context, bool) ([]avisos.Aviso, error) {
		return []avisos.Aviso{{Clave: "a", ID: "a", Titulo: "Dentista", Cuando: time.Now().Add(time.Hour)}}, nil
	}
	ronda := func(leer LectorRecordatorios) error { return r.ronda(vida, leer, func() bool { return dentro }) }

	if err := ronda(uno); err != nil || len(sis) != 1 {
		t.Fatalf("puestos %v (%v), quiero uno", sis, err)
	}
	if err := ronda(func(context.Context, bool) ([]avisos.Aviso, error) { return nil, errors.New("sin red") }); err == nil || len(sis) != 1 {
		t.Errorf("sin red quedan %v (%v), quiero el que había", sis, err)
	}
	// Con el permiso negado no sonarían, y el Hub tiene que saber que le tocan a él.
	permiso = escritorio.PermisoNegado
	if err := ronda(uno); err != nil || len(sis) != 0 {
		t.Errorf("sin permiso quedan %v (%v)", sis, err)
	}
	permiso = escritorio.PermisoDado
	if err := ronda(uno); err != nil || len(sis) != 1 {
		t.Fatalf("puestos %v (%v), quiero uno", sis, err)
	}
	r.vaciar()
	if len(sis) != 0 {
		t.Errorf("al salir quedan %v", sis)
	}
	// Una lectura que acaba después de salir no los vuelve a poner.
	dentro = false
	if err := ronda(uno); err != nil || len(sis) != 0 {
		t.Errorf("tras salir se han puesto %v (%v)", sis, err)
	}
}

// Lo puesto se mira en el fichero y no en memoria: si otra app los quitó al salir de la
// cuenta, al volver a entrar se ponen otra vez.
func TestLosRecordatoriosQueQuitoOtraAppSeVuelvenAPoner(t *testing.T) {
	sis, ruta := sistemaDeAvisos{}, filepath.Join(t.TempDir(), "r.json")
	r := nuevosRecordatorios("calendar", ruta, sis)
	r.permiso = func() escritorio.Permiso { return escritorio.PermisoDado }
	ronda := func() {
		t.Helper()
		if err := r.ronda(t.Context(), func(context.Context, bool) ([]avisos.Aviso, error) {
			return []avisos.Aviso{{Clave: "a", ID: "a", Titulo: "Dentista", Cuando: time.Now().Add(time.Hour)}}, nil
		}, func() bool { return true }); err != nil {
			t.Fatal(err)
		}
	}
	ronda()
	if err := avisos.Abrir(ruta, sis).Reprogramar("calendar", nil, time.Now()); err != nil || len(sis) != 0 {
		t.Fatalf("la otra app deja %v (%v)", sis, err)
	}
	ronda()
	if len(sis) != 1 {
		t.Errorf("al volver a entrar hay %v, quiero el que había", sis)
	}
}

// Salir de la cuenta en una app quita lo que dejaron puesto las demás, y solo si queda algo.
func TestSalirQuitaLosRecordatoriosDeLasDemasApps(t *testing.T) {
	aparte(t)
	antes, antesAndroid := quitarPuestos, quitarAvisosDeOtraApp
	t.Cleanup(func() { quitarPuestos, quitarAvisosDeOtraApp = antes, antesAndroid })
	pedidos := make(chan string, 4)
	quitarPuestos = func(_, paquete, _ string) error { pedidos <- paquete; return nil }
	pide := func(s *Suite) []string {
		s.quitarRecordatoriosDeOtras()
		var out []string
		for {
			select {
			case p := <-pedidos:
				out = append(out, p)
			case <-time.After(200 * time.Millisecond):
				slices.Sort(out)
				return out
			}
		}
	}
	mail := &Suite{compartida: &compartida{}}
	if got := pide(mail); len(got) != 0 {
		t.Errorf("sin nada puesto se ha pedido a %v", got)
	}
	sis := sistemaDeAvisos{}
	dejar := func(producto string, cuando time.Duration) {
		ruta, err := rutaRecordatorios(producto)
		if err != nil {
			t.Fatal(err)
		}
		a := avisos.Aviso{Clave: producto, ID: producto, Titulo: "Dentista", Cuando: time.Now().Add(cuando)}
		if err := avisos.Abrir(ruta, sis).Reprogramar(producto, []avisos.Aviso{a}, time.Now().Add(min(0, cuando-time.Minute))); err != nil {
			t.Fatal(err)
		}
	}
	dejar("calendar", time.Hour)
	dejar("notes", -time.Hour) // ya sonó: no hay nada que quitar
	if got := pide(mail); !slices.Equal(got, []string{"eu.sytue.calendar"}) {
		t.Errorf("se ha pedido a %v, quiero solo a Calendar", got)
	}
	dejar("notes", time.Hour)
	calendario := &Suite{compartida: &compartida{}}
	calendario.recordatorios.Store(&recordatorios{producto: "calendar"})
	if got := pide(calendario); !slices.Equal(got, []string{"eu.sytue.notes"}) {
		t.Errorf("desde Calendar se ha pedido a %v, quiero solo a Notepads", got)
	}
	// En Android las listas de las demás no se ven desde aquí: se les pide siempre.
	quitarAvisosDeOtraApp = func(paquete string) { pedidos <- paquete }
	if got := pide(mail); !slices.Equal(got, []string{"eu.sytue.calendar", "eu.sytue.notes"}) {
		t.Errorf("en Android se ha pedido a %v", got)
	}

	// Y la app a la que se arranca para eso quita los suyos, y solo los suyos.
	if soloQuitarAvisos("eu.sytue.calendar", []string{"calendar"}, sis) || len(sis) != 2 {
		t.Errorf("un arranque normal los ha quitado: %v", sis)
	}
	if !soloQuitarAvisos("eu.sytue.calendar", []string{"calendar", escritorio.ArgQuitarAvisos}, sis) || len(sis) != 1 || sis["notes"] == "" {
		t.Errorf("Calendar deja %v, quiero solo el de Notepads", sis)
	}
}

// Lo hace la salida de verdad, y con la sesión ya cerrada: una que falla no los quita.
func TestLaSalidaPideQuitarLosRecordatoriosDeLasDemas(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	antes := quitarAvisosDeOtraApp
	t.Cleanup(func() { quitarAvisosDeOtraApp = antes })
	pedidos := make(chan bool, 4)
	quitarAvisosDeOtraApp = func(string) { pedidos <- suite.Estado().Dentro() }
	if err := suite.SalirConError(); err != nil {
		t.Fatal(err)
	}
	for range productosConRecordatorios {
		select {
		case dentro := <-pedidos:
			if dentro {
				t.Error("se han pedido quitar con la sesión todavía abierta")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("al salir no se le ha pedido a las demás apps")
		}
	}
}

// La lista que borra AvisosSistema.vaciar en Android es la que escribe Go.
func TestLaListaQueBorraAndroidEsLaDeGo(t *testing.T) {
	aparte(t)
	fuente, err := os.ReadFile(filepath.Join("..", "android", "java", "eu", "sytue", "nativo", "AvisosSistema.java"))
	if err != nil {
		t.Fatal(err)
	}
	ruta, err := rutaRecordatorios("notes")
	if err != nil {
		t.Fatal(err)
	}
	carpeta, prefijo := filepath.Base(filepath.Dir(ruta)), strings.TrimSuffix(filepath.Base(ruta), "notes.json")
	for _, x := range []string{`".config/` + carpeta + `"`, `startsWith("` + prefijo + `")`} {
		if !strings.Contains(string(fuente), x) {
			t.Errorf("AvisosSistema.java no dice %s", x)
		}
	}
}
