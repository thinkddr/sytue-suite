// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/correo"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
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

	// Sin nadie dentro, SalirConError no rechaza por los diarios que haya en disco
	// (decisión del dueño, 2026-12-07): no sabe de quién son, y contarlos de todos
	// dejaba sin salida a quien no tiene organización. Pero el borrador de Notepads sin
	// reubicar sí lo cuenta, como su diálogo (PendientesSalida) y la salida capturada:
	// esta salida lo borra (vaciarAlmacenCon), así que no se va sin preguntar.
	//
	// VISTO EN ROJO (2026-12-07) sobre la salida que no contaba nada sin persona:
	// «SalirConError sin nadie dentro salió con un borrador sin reubicar: <nil>».
	if err := s.SalirConError(); !errors.Is(err, ErrTrabajoPendiente) {
		t.Fatalf("SalirConError sin nadie dentro salió con un borrador sin reubicar: %v", err)
	}
	if got := PendientesAlmacenamiento(); got != 2 {
		t.Fatalf("el rechazo alteró los pendientes en disco: %d; quiero 2", got)
	}
	// Descartando sí sale (antes ni así: contaba la subida pendiente de todos). Se va el
	// borrador, que es lo que se eligió perder, y lo duradero se queda para quien lo
	// dejó. El descarte del propio ámbito con sesión y testigo lo cubre
	// trabajo_privado_test.go (TestExplicitPrivateDiscardKeepsOtherAccounts…).
	//
	// VISTO EN ROJO (2026-12-07), devolviendo a mano a salidaLegada el recuento de los
	// diarios de todos sin persona: «SalirDescartando sin nadie dentro no sale: sesion:
	// private work must finish or be explicitly discarded before logout»; y vaciando a
	// mano en vaciarAlmacenCon también lo duradero: «la salida sin nadie dentro borró la
	// subida pendiente: 0».
	if err := s.SalirDescartando(t.Context()); err != nil {
		t.Fatalf("SalirDescartando sin nadie dentro no sale: %v", err)
	}
	if n, err := contarAlmacen(notas.EspacioBorradores); err != nil || n != 0 {
		t.Fatalf("descartando, el borrador sigue: %d, %v", n, err)
	}
	if n, err := contarAlmacen(storage.PendingUploadsNamespace); err != nil || n != 1 {
		t.Fatalf("la salida sin nadie dentro borró la subida pendiente: %d, %v", n, err)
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
	soltar := sync.OnceFunc(func() { close(soltarLimpieza) })
	defer soltar()
	escritura := make(chan error, 1)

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
		escritura <- alm.Write("ada/", notas.EspacioBorradores, "job-en-vuelo", map[string]string{"id": "job-en-vuelo"})
	}()

	<-enCurso
	cierre := make(chan error, 1)
	go func() {
		cierre <- s.SalirConError()
	}()

	select {
	case <-cancelada:
	case <-time.After(plazoCuelgue):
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

	soltar()
	select {
	case err := <-escritura:
		if err != nil {
			t.Fatalf("escribir el borrador antes del cierre: %v", err)
		}
	case <-time.After(plazoCuelgue):
		t.Fatal("la tarea no terminó de escribir el borrador")
	}
	select {
	case err := <-cierre:
		if err != nil {
			t.Fatalf("SalirConError: %v", err)
		}
	case <-time.After(plazoCuelgue):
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

// Lo grabado en Cast y sin subir se borra al salir, así que se cuenta y retiene la salida
// como las notas; una vez por grabación, no por trozo. Con el almacén reubicado (Apple), lo
// de otra cuenta ni cuenta ni se borra.
func TestCerrarSesionCuentaLoGrabadoEnCast(t *testing.T) {
	grabar := func(t *testing.T, a *offline.Store, dueño string) {
		t.Helper()
		for espacio, ids := range map[string][]string{api.EspacioGrabaciones: {"g"}, api.EspacioTrozosGrabacion: {"g_0", "g_1"}} {
			for _, id := range ids {
				if err := a.Write(dueño, espacio, id, "x"); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	quedan := func(t *testing.T, a *offline.Store, dueño string) int {
		t.Helper()
		n, err := a.CountOwner(dueño, api.EspacioGrabaciones, api.EspacioTrozosGrabacion)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	t.Run("almacén de siempre", func(t *testing.T) {
		s := suiteLegadaEn(t, "")
		a, err := Almacen()
		if err != nil {
			t.Fatal(err)
		}
		grabar(t, a, s.DuenoSinSubir())
		if n, err := s.PendientesSalida(); err != nil || n != 1 {
			t.Fatalf("el diálogo cuenta %d (%v); quiero 1", n, err)
		}
		if err := s.SalirConError(); !errors.Is(err, ErrTrabajoPendiente) {
			t.Fatalf("salió sin avisar de la grabación: %v", err)
		}
		if n := quedan(t, a, "ana/"); n != 3 {
			t.Fatalf("la salida retenida dejó %d registros; quiero 3", n)
		}
		if err := s.SalirDescartando(t.Context()); err != nil {
			t.Fatal(err)
		}
		if n := quedan(t, a, "ana/"); n != 0 {
			t.Fatalf("tras descartar quedan %d registros", n)
		}
	})

	t.Run("reubicado", func(t *testing.T) {
		s := suiteLegadaEn(t, "")
		reubicarAlmacenLegado(t, s)
		a := s.cacheAlmacen.Load().store
		grabar(t, a, "ana/")
		grabar(t, a, "bea/acme")
		if n, err := s.PendientesSalida(); err != nil || n != 1 {
			t.Fatalf("el diálogo cuenta %d (%v); quiero 1", n, err)
		}
		if err := s.SalirDescartando(t.Context()); err != nil {
			t.Fatal(err)
		}
		if n := quedan(t, a, "ana/"); n != 0 {
			t.Fatalf("el descarte de ana dejó %d registros suyos", n)
		}
		if n := quedan(t, a, "bea/acme"); n != 3 {
			t.Fatalf("el descarte de ana dejó %d registros de bea; quiero 3", n)
		}
	})
}
