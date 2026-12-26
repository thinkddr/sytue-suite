// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// relojDePrueba es un sistema de avisos que cuenta cuántas veces lo ponen en hora.
type relojDePrueba struct {
	avisos.Temporizador
	veces int
}

func (r *relojDePrueba) Reajustar() { r.veces++ }

// Al despertar el equipo, los recordatorios se ponen en hora; al dormirse o bloquearse, no
// hay nada que poner.
//
// VISTO EN ROJO (24-12-2026) mirando solo Suspende.
func TestLosRecordatoriosSePonenEnHoraAlDespertar(t *testing.T) {
	var suceso func(escritorio.SucesoEquipo)
	alSucesoDelEquipo = func(f func(escritorio.SucesoEquipo)) (func(), error) { suceso = f; return func() {}, nil }
	t.Cleanup(func() { alSucesoDelEquipo = escritorio.AlSuceso })
	r := &relojDePrueba{}
	l := &App{Avisos: avisos.Abrir(filepath.Join(t.TempDir(), "avisos.json"), r)}
	l.seguirSuspension()
	for _, c := range []struct {
		que    escritorio.SucesoEquipo
		quiero int
	}{{escritorio.Suspende, 0}, {escritorio.Reanuda, 1}, {escritorio.Bloquea, 1}, {escritorio.Desbloquea, 2}} {
		suceso(c.que)
		if r.veces != c.quiero {
			t.Errorf("con %v van %d veces; quería %d", c.que, r.veces, c.quiero)
		}
	}
}

// A los recientes del sistema van los ficheros del equipo que se han abierto; ni lo que no
// se entiende, ni lo que llega de otro sitio.
//
// VISTO EN ROJO apuntándolo antes de abrirlo, y en el CI (26-12-2026) con la puerta al
// sistema en una variable del paquete: caía aquí lo que otra prueba había abierto antes.
func TestALosRecientesVaLoAbierto(t *testing.T) {
	test.NewTempApp(t)
	recientes := make(chan string, 4)
	hecho := make(chan struct{}, 4)
	l := &App{
		alFallar:   func(error) { hecho <- struct{}{} },
		alReciente: func(ruta, _ string) error { recientes <- ruta; return nil },
	}
	l.abrir = func(_ context.Context, ap api.Apertura) error {
		if filepath.Base(ap.Local) == "roto.docx" {
			return errors.New("no se entiende")
		}
		return nil
	}
	ruta := filepath.Join(t.TempDir(), "acta.docx")
	l.entregar(api.Apertura{Local: storage.NewFileURI(filepath.Join(t.TempDir(), "roto.docx")).String()})
	for limite := time.Now().Add(5 * time.Second); len(hecho) == 0; time.Sleep(5 * time.Millisecond) {
		fyne.DoAndWait(func() {}) // corre lo encolado con fyne.Do
		if time.Now().After(limite) {
			t.Fatal("el que no se entiende no se dice")
		}
	}
	l.apuntarReciente(api.Apertura{Local: "content://proveedor/documento/7"})
	l.entregar(api.Apertura{Local: storage.NewFileURI(ruta).String()})
	select {
	case got := <-recientes:
		if got != ruta {
			t.Errorf("a los recientes va %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("lo abierto no está en los recientes")
	}
	if len(recientes) != 0 {
		t.Errorf("y también %q", <-recientes)
	}
}
