// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/correo"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func TestPendientesAlmacenamientoCuentaDiariosCifradosYNotepads(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	defer a.Quit()

	s := Abrir(a, "sytue.eu")
	alm, err := Almacen()
	if err != nil {
		t.Fatal(err)
	}
	if err := alm.Write("ada/", notas.EspacioBorradores, "nb-1", "borrador"); err != nil {
		t.Fatal(err)
	}
	if err := alm.Write("ada/", storage.PendingUploadsNamespace, "job-1", map[string]string{"id": "job-1"}); err != nil {
		t.Fatal(err)
	}

	if got := PendientesNotepads(); got != 1 {
		t.Fatalf("PendientesNotepads = %d; quiero 1", got)
	}
	if got := PendientesAlmacenamiento(); got != 2 {
		t.Fatalf("PendientesAlmacenamiento = %d; quiero 2", got)
	}

	// El diseño de la rama cierra a la defensiva: con trabajo privado en disco,
	// SalirConError RECHAZA (ErrTrabajoPendiente) sin borrar nada. El borrado
	// explícito del propio ámbito es SalirDescartando, que trabajo_privado_test.go
	// cubre con sesión y testigo (TestExplicitPrivateDiscardKeepsOtherAccounts…).
	if err := s.SalirConError(); !errors.Is(err, ErrTrabajoPendiente) {
		t.Fatalf("SalirConError no rechazó la salida con 2 pendientes: %v", err)
	}
	if got := PendientesAlmacenamiento(); got != 2 {
		t.Fatalf("el rechazo alteró los pendientes en disco: %d; quiero 2", got)
	}
}

// TestPendientesAlmacenamientoCuentaLaCopiaDelRedactorDeMail: lo escrito en Mail sin
// red también se borra al salir, así que también se avisa; y «Subir» sin sesión (o sin
// red) no lo da por subido.
func TestPendientesAlmacenamientoCuentaLaCopiaDelRedactorDeMail(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	defer a.Quit()

	s := Abrir(a, "sytue.eu")
	alm, err := Almacen()
	if err != nil {
		t.Fatal(err)
	}
	if err := correo.Guardar(alm, "ada/acme", "r1", correo.Copia{De: "ada@acme.eu", Crudo: []byte("Subject: Sin red\r\n\r\nHola")}); err != nil {
		t.Fatal(err)
	}
	if got := PendientesAlmacenamiento(); got != 1 {
		t.Fatalf("PendientesAlmacenamiento = %d; quiero 1 (la copia del redactor)", got)
	}
	if got := (&Suite{compartida: &compartida{}}).SubirPendientes(t.Context()); got != 1 {
		t.Fatalf("SubirPendientes sin sesión deja %d; la copia sigue en el equipo", got)
	}
	if err := s.SalirConError(); err != nil {
		t.Fatal(err)
	}
	if got := PendientesAlmacenamiento(); got != 0 {
		t.Fatalf("tras SalirConError quedan %d pendientes en disco", got)
	}
}

func TestSalirCancelaYEsperaTareasAlmacenamientoAntesDeVaciarCache(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	defer a.Quit()

	s := Abrir(a, "sytue.eu")
	alm, err := Almacen()
	if err != nil {
		t.Fatal(err)
	}

	enCurso := make(chan struct{})
	cancelada := make(chan struct{})
	soltarLimpieza := make(chan struct{})

	ctx, fin := s.IniciarTareaAlmacenamiento(context.Background())
	go func() {
		defer fin()
		close(enCurso)
		<-ctx.Done()
		close(cancelada)
		<-soltarLimpieza
		// Simula un último volcado del ejecutor antes de devolver el control a `fin()`:
		// como SalirConError espera a `fin()` ANTES de vaciar la caché, este rastro
		// tiene que desaparecer cuando SalirConError termine. Se usa un BORRADOR
		// desechable, no un diario de subidas: el diseño de la rama protege los
		// diarios durable frente al vaciado (solo el descarte explícito los borra),
		// y el borrador es justamente lo que el vaciado sí se lleva.
		_ = alm.Write("ada/", notas.EspacioBorradores, "job-en-vuelo", map[string]string{"id": "job-en-vuelo"})
	}()

	<-enCurso
	cierre := make(chan error, 1)
	go func() {
		cierre <- s.SalirConError()
	}()

	select {
	case <-cancelada:
	case <-time.After(5 * time.Second):
		t.Fatal("SalirConError no canceló la tarea activa de almacenamiento")
	}
	if !errors.Is(context.Cause(ctx), ErrSesionCerrada) {
		t.Fatalf("causa de cancelación = %v; quiero %v", context.Cause(ctx), ErrSesionCerrada)
	}

	// Mientras SalirConError está esperando a que terminen las tareas, cualquier
	// intento nuevo recibe un contexto ya cancelado y no se cuela detrás del vaciado.
	ctxTardia, finTardia := s.IniciarTareaAlmacenamiento(context.Background())
	defer finTardia()
	if !errors.Is(context.Cause(ctxTardia), ErrSesionCerrada) {
		t.Fatalf("tarea iniciada durante el cierre no nació cancelada: %v", context.Cause(ctxTardia))
	}

	select {
	case err := <-cierre:
		t.Fatalf("SalirConError terminó sin esperar a la tarea activa: %v", err)
	case <-time.After(30 * time.Millisecond):
	}

	close(soltarLimpieza)
	select {
	case err := <-cierre:
		if err != nil {
			t.Fatalf("SalirConError: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SalirConError no terminó tras finalizar la tarea")
	}

	if got := PendientesAlmacenamiento(); got != 0 {
		t.Fatalf("el rastro escrito antes de fin() sobrevivió a vaciarAlmacen: %d", got)
	}

	// Tras completarse el cierre, una sesión posterior vuelve a admitir tareas.
	ctxNueva, finNueva := s.IniciarTareaAlmacenamiento(context.Background())
	defer finNueva()
	if err := ctxNueva.Err(); err != nil {
		t.Fatalf("tras completar el cierre las tareas nuevas siguen bloqueadas: %v", err)
	}
}
