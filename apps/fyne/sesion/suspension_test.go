// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Dormirse cierra lo que no aguanta una siesta, y despertar lo abre y late; bloquear la
// pantalla no hace nada, que quien va por un café quiere seguir oyendo sus avisos. Los de
// «he vuelto a la app» solo corren si la app estaba delante.
//
// VISTO EN ROJO (24-12-2026) sin mirar enFondo: Rooms daba por visto el canal abierto con
// la ventana detrás.
func TestElEquipoSeDuermeYDespierta(t *testing.T) {
	var pasa []string
	apuntar := func(que string) func() { return func() { pasa = append(pasa, que) } }
	aparte(t)
	a := test.NewApp()
	defer a.Quit()
	s := Abrir(a, "sytue.eu")
	s.AlDormirElEquipo(apuntar("dormir"), apuntar("despertar"))
	s.AlVolver(apuntar("volver"))
	latido := func() bool {
		select {
		case <-s.senalVuelta():
			return true
		default:
			return false
		}
	}
	for _, c := range []struct {
		nombre string
		que    escritorio.SucesoEquipo
		fondo  bool
		quiero []string
		late   bool
	}{
		{"se duerme", escritorio.Suspende, false, []string{"dormir"}, false},
		{"despierta", escritorio.Reanuda, false, []string{"despertar", "volver"}, true},
		{"se bloquea", escritorio.Bloquea, false, nil, false},
		{"se desbloquea", escritorio.Desbloquea, false, []string{"despertar", "volver"}, true},
		{"despierta con la app detrás", escritorio.Reanuda, true, []string{"despertar"}, true},
	} {
		pasa = nil
		s.enFondo.Store(c.fondo)
		s.ProbarSucesoDelEquipo(c.que)
		if !slices.Equal(pasa, c.quiero) || latido() != c.late {
			t.Errorf("%s: %v; quería %v (y latir: %v)", c.nombre, pasa, c.quiero, c.late)
		}
	}
}

// La sesión escucha al sistema al arrancar, y que el sistema no sepa avisar no es un fallo.
func TestLaSesionEscuchaAlEquipo(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	defer a.Quit()
	var suceso func(escritorio.SucesoEquipo)
	alSucesoDelEquipo = func(f func(escritorio.SucesoEquipo)) (func(), error) {
		suceso = f
		return nil, escritorio.ErrNoDisponible
	}
	t.Cleanup(func() { alSucesoDelEquipo = escritorio.AlSuceso })
	s := Abrir(a, "sytue.eu")
	dormido := make(chan struct{}, 1)
	s.AlDormirElEquipo(func() { dormido <- struct{}{} }, nil)
	s.seguirSuspension()
	if suceso == nil {
		t.Fatal("la sesión no escucha al sistema")
	}
	suceso(escritorio.Suspende)
	if _, ok := recibir(dormido, 5*time.Second); !ok {
		t.Error("el equipo se duerme y no se entera nadie")
	}
}

// A los recientes del sistema va lo que se ha abierto de verdad y está en este equipo.
//
// VISTO EN ROJO apuntándolo antes de `cargar`: quedaba en recientes un fichero que la app
// no sabe abrir.
func TestALosRecientesVaLoQueSeHaAbierto(t *testing.T) {
	aparte(t)
	_ = ajustes.Cambiar(func(a *ajustes.Ajustes) { a.SubirAlAbrir = true })
	a := test.NewApp()
	defer a.Quit()
	recientes := make(chan string, 4)
	alReciente = func(ruta, _ string) error { recientes <- ruta; return nil }
	t.Cleanup(func() { alReciente = escritorio.ApuntarReciente })
	s := Abrir(a, "sytue.eu")
	s.app = nuevaEspia(a)

	fallos := make(chan struct{}, 4)
	s.aceptarFicheros(a.NewWindow("docus"), func() { fallos <- struct{}{} })
	bueno, malo := fichero(t, "acta.docx", "PK"), fichero(t, "roto.docx", "x")
	cargar := func(_ context.Context, ap api.Apertura) error {
		if ap.Local != storage.NewFileURI(bueno).String() {
			return errors.New("no se entiende")
		}
		return nil
	}
	s.abrirLocal("docs", storage.NewFileURI(malo), cargar)
	if _, ok := recibir(fallos, 5*time.Second); !ok {
		t.Fatal("el que no se entiende no se dice")
	}
	s.abrirLocal("docs", storage.NewFileURI(bueno), cargar)
	if got := esperar(t, recientes); got != bueno {
		t.Errorf("a los recientes va %q", got)
	}
	if otro, ok := recibir(recientes, 100*time.Millisecond); ok {
		t.Errorf("y también %q", otro)
	}
}
