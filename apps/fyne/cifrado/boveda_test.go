// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

var scopeBoveda = storage.Scope{Tenant: "acme", Subject: "persona-1", Product: "notes"}

// banco de pruebas: la puerta contra el servidor falso, con el «hilo de la
// interfaz» en manos de la prueba.
type bancoBoveda struct {
	t      *testing.T
	fake   *pqvaulttest.Fake
	puerta *PuertaBoveda
	ui     chan func()
	clave  []byte
	listas []*pqvault.Vault
	entrar func(context.Context) error
	cambio bool
}

func nuevoBancoBoveda(t *testing.T) *bancoBoveda {
	t.Helper()
	return nuevoBancoBovedaDe(t, scopeBoveda)
}

// nuevoBancoBovedaDe es el banco con la puerta de otro producto: lo que dice «Vaciar»
// depende de él (clavesVaciar). `sembrar` sigue sembrando en scopeBoveda.
func nuevoBancoBovedaDe(t *testing.T, scope storage.Scope) *bancoBoveda {
	t.Helper()
	fynetest.NewTempApp(t)
	fake, drive, account := pqvaulttest.New(t, scope)
	b := &bancoBoveda{t: t, fake: fake, ui: make(chan func(), 8), clave: claveBoveda(1)}
	puerta, err := NuevaPuertaBoveda(PuertaBovedaConfig{
		Scope: scope, Server: drive, Registry: account,
		Clave: func() []byte { return bytes.Clone(b.clave) },
		Entrar: func(ctx context.Context) error {
			if b.entrar != nil {
				return b.entrar(ctx)
			}
			return nil
		},
		Intencion: func(ctx context.Context) (context.Context, error) {
			if b.cambio {
				return nil, auth.ErrAuthorizationChanged
			}
			return ctx, nil
		},
		Lista:     func(_ context.Context, v *pqvault.Vault) { b.listas = append(b.listas, v) },
		Translate: func(k string) string { return k },
		Dispatch:  func(f func()) { b.ui <- f },
		// Estas pruebas miran los botones; la que va sola tiene la suya.
		SoloConBoton: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	b.puerta = puerta
	t.Cleanup(func() {
		puerta.Cerrar()
		for _, v := range b.listas {
			v.Close()
		}
	})
	return b
}

func claveBoveda(n byte) []byte { return bytes.Repeat([]byte{n}, recoverywrap.UnlockKeyLen) }

// esperar ejecuta en el «hilo de la interfaz» lo que la puerta le mande al acabar.
func (b *bancoBoveda) esperar() EstadoBoveda {
	b.t.Helper()
	select {
	case f := <-b.ui:
		f()
	case <-time.After(10 * time.Second):
		b.t.Fatal("la puerta no terminó")
	}
	return b.puerta.Estado()
}

// sembrar deja en el servidor una bóveda con datos sellada con otra clave.
func (b *bancoBoveda) sembrar(clave []byte) {
	b.t.Helper()
	vault, err := pqvault.Open(b.t.Context(), pqvault.Config{Scope: scopeBoveda, Server: b.puerta.cfg.Server, Registry: b.puerta.cfg.Registry, UnlockKey: clave})
	if err != nil {
		b.t.Fatal(err)
	}
	defer vault.Close()
	rec := storage.Record{Version: 1, Scope: scopeBoveda, ObjectID: "note_1", RevisionID: "rev_1", Role: "content", Payload: []byte(`{"t":"hola"}`)}
	if _, err := vault.Put(b.t.Context(), "txn_1", rec); err != nil {
		b.t.Fatal(err)
	}
}

func TestPuertaBovedaAbreYEntregaLaBoveda(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.Iniciar(t.Context())
	if b.puerta.Estado() != BovedaAbriendo || !b.puerta.vista.progreso.Visible() {
		t.Fatal("mientras abre, lo dice")
	}
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 || b.listas[0] == nil {
		t.Fatalf("la bóveda nueva se crea y se entrega: %v", got)
	}
	if b.puerta.vista.otraVez.Visible() || b.puerta.vista.vaciar.Visible() || b.puerta.vista.progreso.Visible() {
		t.Fatal("abierta, no ofrece salidas")
	}
}

func TestPuertaBovedaSinClavePideEntrarYLuegoAbre(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.clave = nil
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaEntrar || !b.puerta.vista.entrar.Visible() {
		t.Fatalf("sin la clave en el dispositivo hay que entrar en Sytue ID: %v", got)
	}
	b.entrar = func(context.Context) error {
		b.clave = claveBoveda(1)
		return nil
	}
	fynetest.Tap(b.puerta.vista.entrar)
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("tras entrar, la bóveda se abre sin más pasos: %v", got)
	}
}

// La clave es de la cuenta y vive en Sytue ID: sin ella en el dispositivo, o con
// una que no abre, la puerta va sola a buscarla, sin que la persona pulse nada. Una
// vez: si a la vuelta sigue igual, enseña el botón.
func TestPuertaBovedaSinClaveVaSolaASytueIDUnaVez(t *testing.T) {
	for _, conDatos := range []bool{false, true} {
		b := nuevoBancoBoveda(t)
		b.puerta.cfg.SoloConBoton = false
		if conDatos {
			b.sembrar(claveBoveda(9))
		} else {
			b.clave = nil
		}
		entradas := 0
		b.entrar = func(context.Context) error {
			entradas++
			if !conDatos {
				b.clave = claveBoveda(1)
			}
			return nil
		}
		b.puerta.Iniciar(t.Context())
		b.esperar() // la primera apertura: sin clave, o una que no abre
		got := b.esperar()
		if entradas != 1 {
			t.Fatalf("con datos=%v, fue a Sytue ID %d veces", conDatos, entradas)
		}
		if !conDatos {
			if got != BovedaLista || len(b.listas) != 1 {
				t.Fatalf("tras ir sola a por la clave, abre: %v", got)
			}
			continue
		}
		// La clave que trae sigue sin abrir: el botón, sin volver a ir.
		if got != BovedaNoAbre || !b.puerta.vista.otraVez.Visible() {
			t.Fatalf("si a la vuelta sigue sin abrir, lo dice: %v", got)
		}
		select {
		case <-b.ui:
			t.Fatal("no va otra vez sola")
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func TestPuertaBovedaClaveQueNoAbreOfreceEntrarOVaciar(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.sembrar(claveBoveda(9))
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaNoAbre {
		t.Fatalf("con datos, una clave que no abre no se da por buena: %v", got)
	}
	v := b.puerta.vista
	if v.mensaje.Text != "vault.wrongKeyDevice" || !v.otraVez.Visible() || !v.vaciar.Visible() || !v.reintenta.Visible() || v.confirmar.Visible() {
		t.Fatal("hay que ofrecer volver a entrar, vaciar y reintentar")
	}
	if b.fake.RecordCount() != 1 {
		t.Fatal("abrir con otra clave no toca los datos")
	}
	// Sin la confirmación, vaciar no hace nada.
	b.puerta.Vaciar(true)
	fynetest.Tap(v.vaciar)
	if !v.confirmar.Visible() || !v.vaciarYa.Disabled() {
		t.Fatal("vaciar pide antes marcar la casilla")
	}
	fynetest.Tap(v.vaciarYa)
	b.puerta.Vaciar(false)
	if b.puerta.Estado() != BovedaNoAbre || b.fake.RecordCount() != 1 {
		t.Fatal("sin la casilla marcada no se vacía nada")
	}
	fynetest.Tap(v.entiendo)
	if v.vaciarYa.Disabled() {
		t.Fatal("con la casilla marcada, se puede vaciar")
	}
	fynetest.Tap(v.vaciarYa)
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("vaciar estrena la bóveda y la entrega: %v", got)
	}
	if b.fake.RecordCount() != 0 {
		t.Fatal("vaciar borra los datos que ya nadie puede abrir")
	}
}

// La puerta del Drive de paso (SinVaciar: «Guardar en Drive» de la ofimática,
// «Adjuntar de Drive» de Mail) no vacía: con la clave que no abre o ante un fallo
// ofrece volver a entrar y reintentar, pero no «Vaciar», que borraría el Drive entero
// desde un botón que habla de «los datos de esta app». Se vacía desde la app Drive.
//
// VISTO EN ROJO (2026-12-06): «la puerta del Drive de paso ofrece vaciar».
func TestPuertaBovedaSinVaciarNoOfreceNiVacia(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.SinVaciar = true
	b.sembrar(claveBoveda(9))
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaNoAbre {
		t.Fatalf("con datos, una clave que no abre no se da por buena: %v", got)
	}
	v := b.puerta.vista
	if !v.otraVez.Visible() || !v.reintenta.Visible() {
		t.Fatal("sin vaciar, sigue ofreciendo volver a entrar y reintentar")
	}
	if v.vaciar.Visible() {
		t.Fatal("la puerta del Drive de paso ofrece vaciar")
	}
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if v.confirmar.Visible() || b.puerta.Estado() != BovedaNoAbre || b.fake.RecordCount() != 1 {
		t.Fatal("la puerta del Drive de paso vació")
	}
}

func TestPuertaBovedaVaciaSeReiniciaSola(t *testing.T) {
	b := nuevoBancoBoveda(t)
	old, err := pqvault.Open(t.Context(), pqvault.Config{Scope: scopeBoveda, Server: b.puerta.cfg.Server, UnlockKey: claveBoveda(9)})
	if err != nil {
		t.Fatal(err)
	}
	old.Close()
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaLista {
		t.Fatalf("sin nada que perder, no se pregunta: %v", got)
	}
	if b.listas[0].VaultID() == old.VaultID() {
		t.Fatal("la bóveda se reinició")
	}
}

func TestPuertaBovedaFalloOfreceReintentar(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.abrir = func(context.Context, pqvault.Config) (*pqvault.Vault, error) {
		return nil, errors.New("sin red")
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaFallo || !b.puerta.vista.reintenta.Visible() || !b.puerta.vista.otraVez.Visible() || !b.puerta.vista.vaciar.Visible() {
		t.Fatalf("ante cualquier otro fallo, las mismas salidas: %v", got)
	}
	// Con su código corto debajo, sin el texto del error.
	if !b.puerta.vista.codigo.Visible() || b.puerta.vista.codigo.Text != "other" {
		t.Fatalf("el fallo no lleva su código: %q", b.puerta.vista.codigo.Text)
	}
	b.puerta.cfg.abrir = pqvault.Open
	fynetest.Tap(b.puerta.vista.reintenta)
	if got := b.esperar(); got != BovedaLista {
		t.Fatalf("reintentar abre: %v", got)
	}
	if b.puerta.vista.codigo.Visible() {
		t.Fatal("abierta, el código del fallo de antes sigue a la vista")
	}
}

// textosVaciarPuerta es lo que dice la puerta tras un fallo al abrir y lo que dice su
// confirmación de vaciar: el aviso, el cuerpo y la casilla.
func textosVaciarPuerta(t *testing.T, producto string) (aviso, cuerpo, casilla string) {
	t.Helper()
	b := nuevoBancoBovedaDe(t, storage.Scope{Tenant: "acme", Subject: "persona-1", Product: producto})
	b.puerta.cfg.abrir = func(context.Context, pqvault.Config) (*pqvault.Vault, error) {
		return nil, errors.New("lo guardado no abre")
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaFallo {
		t.Fatalf("%s: el fallo al abrir no deja la puerta en fallo: %v", producto, got)
	}
	v := b.puerta.vista
	if !v.vaciar.Visible() || !v.reintenta.Visible() || !v.otraVez.Visible() {
		t.Fatalf("%s: la puerta no ofrece vaciar, reintentar y volver a entrar", producto)
	}
	fynetest.Tap(v.vaciar)
	if !v.confirmar.Visible() {
		t.Fatalf("%s: vaciar no pidió confirmación", producto)
	}
	etiqueta, ok := v.confirmar.Objects[1].(*widget.Label)
	if !ok {
		t.Fatalf("%s: la confirmación no empieza por su título y su cuerpo", producto)
	}
	return v.mensaje.Text, etiqueta.Text, v.entiendo.Text
}

// En la puerta de Mail, el aviso del fallo y la confirmación de vaciar dicen lo que se
// pierde del correo (D11): el texto común habla de «la clave perdida» y de «los datos
// de esta app», y en Mail vaciar borra el correo que solo está en la bóveda y cancela lo
// programado.
//
// VISTO EN ROJO (2026-12-07): con el cuerpo común en la puerta, «la puerta de Mail no
// dice lo que se pierde del correo: aviso "vault.failedMail", cuerpo "vault.emptyBody",
// casilla "vault.emptyMailUnderstood"»; con el aviso común, «aviso "vault.failed"».
func TestPuertaBovedaCorreoVaciarDiceLoQueSePierde(t *testing.T) {
	aviso, cuerpo, casilla := textosVaciarPuerta(t, "mail")
	if aviso != "vault.failedMail" || cuerpo != "vault.emptyMailBody" || casilla != "vault.emptyMailUnderstood" {
		t.Fatalf("la puerta de Mail no dice lo que se pierde del correo: aviso %q, cuerpo %q, casilla %q", aviso, cuerpo, casilla)
	}
}

func TestPuertaBovedaOtraCuentaLaCierra(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.cambio = true
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaCerrada || len(b.listas) != 0 {
		t.Fatalf("con otra cuenta en la sesión no se abre nada: %v", got)
	}
	b.cambio = false
	b.puerta.Reintentar()
	select {
	case <-b.ui:
		t.Fatal("una puerta cerrada no vuelve a abrir")
	case <-time.After(50 * time.Millisecond):
	}
}

// Una renovación de token de la misma cuenta invalida la revisión capturada al empezar
// a abrir (ErrAuthorizationChanged), pero la cuenta sigue siendo la misma: la puerta
// reintenta con una intención nueva en vez de cerrarse y quedarse en blanco.
func TestPuertaBovedaRenovacionMismaCuentaReintenta(t *testing.T) {
	b := nuevoBancoBoveda(t)
	intentos := 0
	b.puerta.cfg.abrir = func(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
		intentos++
		if intentos == 1 {
			return nil, auth.ErrAuthorizationChanged
		}
		return pqvault.Open(ctx, cfg)
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 || intentos != 2 {
		t.Fatalf("la renovación de la misma cuenta no reabrió: estado=%v listas=%d intentos=%d", got, len(b.listas), intentos)
	}
}

// Vaciar sin la clave en el dispositivo no toca nada (ni suelta la fuente): pide
// entrar, y al volver de Sytue ID termina de vaciar en vez de abrir la bóveda de antes,
// que volvería a fallar. La web lo guarda como intención (sytue.vault-reset).
func TestPuertaBovedaVaciarSinClaveTerminaAlVolverAEntrar(t *testing.T) {
	b := nuevoBancoBoveda(t)
	antes := 0
	b.puerta.cfg.AntesDeVaciar = func(context.Context, api.PQVaultExpect) error {
		antes++
		return nil
	}
	b.sembrar(claveBoveda(9))
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaNoAbre {
		t.Fatalf("estado: %v", got)
	}
	b.clave = nil
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if got := b.esperar(); got != BovedaEntrar || !b.puerta.vista.entrar.Visible() {
		t.Fatalf("sin clave, vaciar pide entrar: %v", got)
	}
	if antes != 0 || b.fake.RecordCount() != 1 {
		t.Fatal("sin clave no se suelta la fuente ni se vacía nada")
	}
	// Entrar falla (se cancela): el vaciado sigue pendiente.
	b.entrar = func(context.Context) error { return errors.New("cancelado") }
	fynetest.Tap(b.puerta.vista.entrar)
	if got := b.esperar(); got != BovedaFallo {
		t.Fatalf("estado: %v", got)
	}
	b.entrar = func(context.Context) error {
		b.clave = claveBoveda(1)
		return nil
	}
	fynetest.Tap(b.puerta.vista.otraVez)
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("al volver a entrar se termina de vaciar: %v", got)
	}
	if antes != 1 || b.fake.RecordCount() != 0 {
		t.Fatalf("vació (%d registros) tras soltar la fuente %d vez", b.fake.RecordCount(), antes)
	}
}

// Reintentar es abrir, no vaciar: olvida un vaciado pendiente de entrar.
func TestPuertaBovedaReintentarOlvidaElVaciadoPendiente(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.sembrar(claveBoveda(9))
	b.puerta.Iniciar(t.Context())
	b.esperar()
	b.clave = nil
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if got := b.esperar(); got != BovedaEntrar {
		t.Fatalf("estado: %v", got)
	}
	fynetest.Tap(b.puerta.vista.reintenta)
	if got := b.esperar(); got != BovedaEntrar {
		t.Fatalf("estado: %v", got)
	}
	b.entrar = func(context.Context) error {
		b.clave = claveBoveda(9)
		return nil
	}
	fynetest.Tap(b.puerta.vista.entrar)
	if got := b.esperar(); got != BovedaLista || b.fake.RecordCount() != 1 {
		t.Fatalf("tras reintentar, entrar abre la bóveda de antes sin vaciarla: %v", got)
	}
}

// Si AntesDeVaciar falla (Drive no pudo soltar su fuente), no se vacía nada y no
// queda nada pendiente.
func TestPuertaBovedaAntesDeVaciarFallaNoVacia(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.AntesDeVaciar = func(context.Context, api.PQVaultExpect) error { return pqvault.ErrSignin }
	b.sembrar(claveBoveda(9))
	b.puerta.Iniciar(t.Context())
	b.esperar()
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	b.esperar()
	if b.fake.RecordCount() != 1 || b.puerta.vaciarAlEntrar {
		t.Fatal("un fallo antes de vaciar vació o dejó el vaciado pendiente")
	}
}

// Vaciar borra lo que había al confirmar, no lo que haya después. Soltar la fuente
// (AntesDeVaciar) puede pedir identificarse otra vez, que son minutos: si mientras tanto
// otro dispositivo escribe en la bóveda, eso no lo vio nadie al confirmar y no se vacía
// (pqvault.ErrChanged). AntesDeVaciar recibe lo visto, para mirar antes de soltar.
//
// VISTO EN ROJO (2026-12-06): con Reset sin el Expect de lo visto, «vació lo que otro
// dispositivo escribió mientras se soltaba la fuente: 0 registros, estado 4».
func TestPuertaBovedaVaciarSoloLoQueSeVio(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.sembrar(claveBoveda(9))
	var vistos []api.PQVaultExpect
	b.puerta.cfg.AntesDeVaciar = func(ctx context.Context, visto api.PQVaultExpect) error {
		vistos = append(vistos, visto)
		// Otro dispositivo, con la clave de la bóveda, escribe mientras tanto.
		otro, err := pqvault.Open(ctx, pqvault.Config{Scope: scopeBoveda, Server: b.puerta.cfg.Server, Registry: b.puerta.cfg.Registry, UnlockKey: claveBoveda(9)})
		if err != nil {
			return err
		}
		defer otro.Close()
		rec := storage.Record{Version: 1, Scope: scopeBoveda, ObjectID: "note_2", RevisionID: "rev_1", Role: "content", Payload: []byte(`{"t":"nueva"}`)}
		_, err = otro.Put(ctx, "txn_2", rec)
		return err
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaNoAbre {
		t.Fatalf("estado: %v", got)
	}
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	got := b.esperar()
	if b.fake.RecordCount() != 2 || got != BovedaFallo {
		t.Fatalf("vació lo que otro dispositivo escribió mientras se soltaba la fuente: %d registros, estado %v", b.fake.RecordCount(), got)
	}
	if len(vistos) != 1 || vistos[0].VaultID == "" || vistos[0].Version == 0 {
		t.Fatalf("AntesDeVaciar no recibió lo que se vio de la bóveda: %+v", vistos)
	}
	// Se puede vaciar lo de ahora, pero confirmándolo otra vez (la confirmación de antes
	// no queda armada), y reintentar.
	//
	// VISTO EN ROJO (2026-12-06): con la confirmación sin cerrar al vaciar, «sin vaciar, la
	// puerta se queda sin salida o con la confirmación de antes armada (visible true)».
	if v := b.puerta.vista; v.confirmar.Visible() || !v.vaciar.Visible() || !v.reintenta.Visible() {
		t.Fatalf("sin vaciar, la puerta se queda sin salida o con la confirmación de antes armada (visible %v)", v.confirmar.Visible())
	}
}

// Una confirmación de vaciar vale para un intento. Lo que se vacía se lee al pulsar, y
// lo que hace la puerta después puede tardar minutos (identificarse otra vez, soltar la
// fuente): si acaba sin vaciar, lo que haya ahora no lo vio nadie al marcar la casilla.
// La confirmación se cierra con la casilla sin marcar, un clic más en el «Vaciar» rojo
// no hace nada, y vaciar lo de ahora pide confirmarlo otra vez, que sigue a mano.
//
// VISTO EN ROJO (2026-12-06), con la confirmación sin cerrar al empezar cada operación:
//   - vault.changed: «un clic más vació sin volver a confirmar: 0 registros, estado 4»;
//   - source.changed: «un clic más vació sin volver a confirmar: 0 registros, estado 4»;
//   - volver a entrar: «un clic más vació sin volver a confirmar: 0 registros, estado 4».
func TestPuertaBovedaLaConfirmacionDeVaciarValeUnIntento(t *testing.T) {
	// escribir es otro dispositivo, con la clave de la bóveda, que guarda algo nuevo.
	escribir := func(ctx context.Context, b *bancoBoveda) error {
		otro, err := pqvault.Open(ctx, pqvault.Config{Scope: scopeBoveda, Server: b.puerta.cfg.Server, Registry: b.puerta.cfg.Registry, UnlockKey: claveBoveda(9)})
		if err != nil {
			return err
		}
		defer otro.Close()
		rec := storage.Record{Version: 1, Scope: scopeBoveda, ObjectID: "note_2", RevisionID: "rev_1", Role: "content", Payload: []byte(`{"t":"nueva"}`)}
		_, err = otro.Put(ctx, "txn_2", rec)
		return err
	}
	casos := []struct {
		nombre string
		// preparar pone el obstáculo, que solo está la primera vez.
		preparar func(*bancoBoveda)
		// pulsar es lo que la persona pulsa con la casilla ya marcada.
		pulsar    func(*vistaBoveda)
		estado    EstadoBoveda
		codigo    string
		registros int
	}{
		{
			nombre: "otro dispositivo escribe mientras se suelta la fuente",
			preparar: func(b *bancoBoveda) {
				veces := 0
				b.puerta.cfg.AntesDeVaciar = func(ctx context.Context, _ api.PQVaultExpect) error {
					veces++
					if veces > 1 {
						return nil
					}
					return escribir(ctx, b)
				}
			},
			pulsar: func(v *vistaBoveda) { fynetest.Tap(v.vaciarYa) },
			estado: BovedaFallo, codigo: "vault.changed", registros: 2,
		},
		{
			nombre: "la fuente cambia de época al soltarla",
			preparar: func(b *bancoBoveda) {
				veces := 0
				b.puerta.cfg.AntesDeVaciar = func(context.Context, api.PQVaultExpect) error {
					veces++
					if veces > 1 {
						return nil
					}
					return api.ErrFuenteCambiada
				}
			},
			pulsar: func(v *vistaBoveda) { fynetest.Tap(v.vaciarYa) },
			estado: BovedaFallo, codigo: "source.changed", registros: 1,
		},
		{
			// Con la confirmación abierta, «Volver a entrar» son minutos en Sytue ID.
			nombre: "volver a entrar con la confirmación abierta",
			preparar: func(b *bancoBoveda) {
				veces := 0
				b.entrar = func(ctx context.Context) error {
					veces++
					if veces > 1 {
						return nil
					}
					return escribir(ctx, b)
				}
			},
			pulsar: func(v *vistaBoveda) { fynetest.Tap(v.otraVez) },
			estado: BovedaNoAbre, registros: 2,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			b := nuevoBancoBoveda(t)
			b.sembrar(claveBoveda(9))
			c.preparar(b)
			b.puerta.Iniciar(t.Context())
			if got := b.esperar(); got != BovedaNoAbre {
				t.Fatalf("estado: %v", got)
			}
			v := b.puerta.vista
			fynetest.Tap(v.vaciar)
			fynetest.Tap(v.entiendo)
			c.pulsar(v)
			if got := b.esperar(); got != c.estado || b.fake.RecordCount() != c.registros || c.codigo != "" && v.codigo.Text != c.codigo {
				t.Fatalf("tras el intento: estado %v, %d registros, código %q", got, b.fake.RecordCount(), v.codigo.Text)
			}
			fynetest.Tap(v.vaciarYa)
			if b.puerta.Estado() != c.estado {
				got := b.esperar()
				t.Fatalf("un clic más vació sin volver a confirmar: %d registros, estado %v", b.fake.RecordCount(), got)
			}
			if v.confirmar.Visible() || v.entiendo.Checked || !v.vaciarYa.Disabled() || !v.vaciar.Visible() || !v.reintenta.Visible() {
				t.Fatalf("la confirmación de antes sigue armada (visible %v, casilla %v) o falta una salida", v.confirmar.Visible(), v.entiendo.Checked)
			}
			// Confirmándolo otra vez, se vacía lo de ahora.
			fynetest.Tap(v.vaciar)
			if !v.confirmar.Visible() || v.entiendo.Checked || !v.vaciarYa.Disabled() {
				t.Fatal("la confirmación vuelve con la casilla marcada")
			}
			fynetest.Tap(v.entiendo)
			fynetest.Tap(v.vaciarYa)
			if got := b.esperar(); got != BovedaLista || b.fake.RecordCount() != 0 {
				t.Fatalf("confirmado otra vez, no vació: estado %v, %d registros", got, b.fake.RecordCount())
			}
		})
	}
}

// IniciarVaciando: la app ya confirmó (la bóveda abría, pero su contenido no cargaba).
func TestPuertaBovedaIniciarVaciando(t *testing.T) {
	b := nuevoBancoBoveda(t)
	antes := 0
	b.puerta.cfg.AntesDeVaciar = func(context.Context, api.PQVaultExpect) error {
		antes++
		return nil
	}
	b.sembrar(claveBoveda(1))
	b.puerta.IniciarVaciando(t.Context())
	if got := b.esperar(); got != BovedaLista || antes != 1 || b.fake.RecordCount() != 0 {
		t.Fatalf("iniciar vaciando suelta la fuente, vacía y entrega: %v %d %d", got, antes, b.fake.RecordCount())
	}
}

// descripcionRetenida es el texto de la vista de la fuente retenida que enseña la
// puerta: dice si se suelta aquí o desde la app del producto.
func descripcionRetenida(t *testing.T, v *vistaBoveda) string {
	t.Helper()
	if len(v.retenida.Objects) != 1 {
		t.Fatal("la puerta no tiene vista de la fuente retenida")
	}
	raiz, ok := v.retenida.Objects[0].(*fyne.Container)
	if !ok || len(raiz.Objects) != 1 {
		t.Fatalf("la fuente retenida no es la vista común: %#v", v.retenida.Objects[0])
	}
	vacio, ok := raiz.Objects[0].(*ui.Vacio)
	if !ok {
		t.Fatalf("la fuente retenida no es la vista común: %#v", raiz.Objects[0])
	}
	return vacio.Descripcion
}

// La fuente retenida (Retenida): la bóveda abre pero no se entrega; se cierra y la
// puerta enseña, en su lugar, la fuente retenida con su salida. Si soltar falla, se
// queda ahí y no se vacía nada; si sale, abre otra vez vaciando los restos y entrega
// la bóveda nueva.
//
// VISTO EN ROJO (2026-12-06): sin cerrar la bóveda retenida en abrirCon, «la bóveda
// que no se entrega quedó abierta». Con soltada abriendo sin vaciar, «tras soltar no
// se vació y entregó la bóveda: 4, 1 entregas, 1 registros».
func TestPuertaBovedaFuenteRetenida(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.sembrar(claveBoveda(1))
	modo := "frozen"
	var miradas []*pqvault.Vault
	b.puerta.cfg.Retenida = func(_ context.Context, v *pqvault.Vault) (string, error) {
		miradas = append(miradas, v)
		return modo, nil
	}
	falla := errors.New("sin red")
	soltar := falla
	b.puerta.cfg.Soltar = func(context.Context) (bool, error) { return true, soltar }
	avisos := 0
	b.puerta.cfg.AlRetener = func() { avisos++ }

	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaRetenida || len(b.listas) != 0 || avisos != 1 {
		t.Fatalf("con la fuente retenida se entregó la bóveda: %v, %d entregas, %d avisos", got, len(b.listas), avisos)
	}
	if len(miradas) != 1 || !miradas[0].Closed() {
		t.Fatal("la bóveda que no se entrega quedó abierta")
	}
	v := b.puerta.vista
	if v.puerta.Visible() || !v.retenida.Visible() {
		t.Fatal("no se enseña la fuente retenida en lugar de la puerta")
	}
	if d := descripcionRetenida(t, v); d != "vault.retiredBody vault.releaseSignIn" {
		t.Fatalf("la fuente retenida no ofrece soltarla aquí: %q", d)
	}

	if err := b.puerta.soltarRetenida(t.Context()); !errors.Is(err, falla) {
		t.Fatal(err)
	}
	if len(b.ui) != 0 || b.puerta.Estado() != BovedaRetenida || b.fake.RecordCount() != 1 {
		t.Fatal("soltar falló y aun así se abrió o se vació")
	}

	soltar, modo = nil, ""
	if err := b.puerta.soltarRetenida(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.esperar() // soltada: abre vaciando
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 || b.fake.RecordCount() != 0 {
		t.Fatalf("tras soltar no se vació y entregó la bóveda: %v, %d entregas, %d registros", got, len(b.listas), b.fake.RecordCount())
	}
	if !v.puerta.Visible() || v.retenida.Visible() {
		t.Fatal("abierta, la fuente retenida sigue a la vista")
	}
}

// Si la fuente cambió de época mientras la persona miraba la fuente retenida, soltar no
// suelta nada (api.ErrFuenteCambiada) y la puerta vuelve a mirar: enseña lo de ahora,
// con la casilla sin marcar, o abre si ya no está retenida. Sin eso se quedaba en «no
// se ha podido volver» para siempre: la época vista ya no vuelve.
//
// VISTO EN ROJO (2026-12-06): «una época cambiada es volver a mirar, no un fallo: api:
// la fuente del servidor ha cambiado».
func TestPuertaBovedaFuenteRetenidaCambiadaVuelveAMirar(t *testing.T) {
	b := nuevoBancoBoveda(t)
	modo := "frozen"
	b.puerta.cfg.Retenida = func(context.Context, *pqvault.Vault) (string, error) { return modo, nil }
	sueltas := 0
	b.puerta.cfg.Soltar = func(context.Context) (bool, error) {
		sueltas++
		return false, api.ErrFuenteCambiada
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaRetenida {
		t.Fatalf("no se paró en la fuente retenida: %v", got)
	}
	modo = ""
	if err := b.puerta.soltarRetenida(t.Context()); err != nil {
		t.Fatalf("una época cambiada es volver a mirar, no un fallo: %v", err)
	}
	b.esperar() // vuelve a mirar
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 || sueltas != 1 {
		t.Fatalf("con la época cambiada no volvió a mirar la fuente: %v, %d entregas, %d sueltas", got, len(b.listas), sueltas)
	}
}

// Sin Soltar (quien usa el Drive de paso), la fuente retenida dice que se suelta
// desde la app del producto; reintentar vuelve a mirarla, y si ya no está retenida,
// entrega la bóveda.
//
// VISTO EN ROJO (2026-12-06): con la vista recibiendo siempre soltarRetenida, «la
// fuente retenida ofrece soltarla aquí: "vault.retiredBody vault.releaseSignIn"».
func TestPuertaBovedaFuenteRetenidaSinSalidaAqui(t *testing.T) {
	b := nuevoBancoBoveda(t)
	modo := "private"
	b.puerta.cfg.Retenida = func(context.Context, *pqvault.Vault) (string, error) { return modo, nil }
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaRetenida {
		t.Fatalf("no se paró en la fuente retenida: %v", got)
	}
	if d := descripcionRetenida(t, b.puerta.vista); d != "vault.releaseElsewhere" {
		t.Fatalf("la fuente retenida ofrece soltarla aquí: %q", d)
	}
	modo = ""
	b.puerta.Reintentar()
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("reintentar no volvió a mirar la fuente: %v", got)
	}
}

// Si no se sabe si la fuente está retenida (sin red, una fuente que no vale), es un
// fallo más: la bóveda se cierra y se ofrece reintentar, nunca la entrega a ciegas.
//
// VISTO EN ROJO (2026-12-06): devolviendo la bóveda aunque Retenida fallara, «sin
// saber si está retenida se entregó la bóveda: 4».
func TestPuertaBovedaRetenidaFallaEsUnFallo(t *testing.T) {
	b := nuevoBancoBoveda(t)
	var mirada *pqvault.Vault
	b.puerta.cfg.Retenida = func(_ context.Context, v *pqvault.Vault) (string, error) {
		mirada = v
		return "", errors.New("sin red")
	}
	avisos := 0
	b.puerta.cfg.AlRetener = func() { avisos++ }
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaFallo || len(b.listas) != 0 {
		t.Fatalf("sin saber si está retenida se entregó la bóveda: %v", got)
	}
	if mirada == nil || !mirada.Closed() || avisos != 0 || !b.puerta.vista.reintenta.Visible() {
		t.Fatal("el fallo dejó la bóveda abierta, avisó de una fuente retenida o no ofrece reintentar")
	}
}
