// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	fynetest "fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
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
	if b.puerta.Estado() != BovedaAbriendo || !b.puerta.vista.abriendo() {
		t.Fatal("mientras abre, lo dice")
	}
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 || b.listas[0] == nil {
		t.Fatalf("la bóveda nueva se crea y se entrega: %v", got)
	}
	if b.puerta.vista.ofrece(b.puerta.vista.otraVez) || b.puerta.vista.ofrece(b.puerta.vista.vaciar) || b.puerta.vista.abriendo() {
		t.Fatal("abierta, no ofrece salidas")
	}
}

// Abrir la app otra vez no vuelve a descargar ni a descifrar la bóveda (ADR 0098): la
// puerta le da a la bóveda dónde recordar lo que ya abrió.
func TestPuertaBovedaRecuerdaLoYaDescifrado(t *testing.T) {
	b := nuevoBancoBoveda(t)
	dir := t.TempDir()
	var pedida []string
	b.puerta.cfg.Espejo = dir
	b.puerta.cfg.abrir = func(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
		pedida = append(pedida, cfg.Espejo)
		return pqvault.Open(ctx, cfg)
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaLista {
		t.Fatalf("no abre: %v", got)
	}
	if len(pedida) != 1 || pedida[0] != dir {
		t.Fatalf("la bóveda se abrió recordando en %q", pedida)
	}
}

func TestPuertaBovedaSinClavePideEntrarYLuegoAbre(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.clave = nil
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaEntrar || !b.puerta.vista.ofrece(b.puerta.vista.entrar) {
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
		if got != BovedaNoAbre || !b.puerta.vista.ofrece(b.puerta.vista.otraVez) {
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
	if v.pantalla.Descripcion != "vault.wrongKeyDevice" || !v.ofrece(v.otraVez) || !v.ofrece(v.vaciar) || !v.ofrece(v.reintenta) || v.confirmando() {
		t.Fatal("hay que ofrecer volver a entrar, vaciar y reintentar")
	}
	if b.fake.RecordCount() != 1 {
		t.Fatal("abrir con otra clave no toca los datos")
	}
	// Sin la confirmación, vaciar no hace nada.
	b.puerta.Vaciar(true)
	fynetest.Tap(v.vaciar)
	if !v.confirmando() || !v.vaciarYa.Disabled() {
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
	if !v.ofrece(v.otraVez) || !v.ofrece(v.reintenta) {
		t.Fatal("sin vaciar, sigue ofreciendo volver a entrar y reintentar")
	}
	if v.ofrece(v.vaciar) {
		t.Fatal("la puerta del Drive de paso ofrece vaciar")
	}
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if v.confirmando() || b.puerta.Estado() != BovedaNoAbre || b.fake.RecordCount() != 1 {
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
	if got := b.esperar(); got != BovedaFallo || !b.puerta.vista.ofrece(b.puerta.vista.reintenta) || !b.puerta.vista.ofrece(b.puerta.vista.otraVez) || !b.puerta.vista.ofrece(b.puerta.vista.vaciar) {
		t.Fatalf("ante cualquier otro fallo, las mismas salidas: %v", got)
	}
	// Con su código corto debajo, sin el texto del error.
	if b.puerta.vista.pantalla.Codigo == "" || b.puerta.vista.pantalla.Codigo != "other" {
		t.Fatalf("el fallo no lleva su código: %q", b.puerta.vista.pantalla.Codigo)
	}
	b.puerta.cfg.abrir = pqvault.Open
	fynetest.Tap(b.puerta.vista.reintenta)
	if got := b.esperar(); got != BovedaLista {
		t.Fatalf("reintentar abre: %v", got)
	}
	if b.puerta.vista.pantalla.Codigo != "" {
		t.Fatal("abierta, el código del fallo de antes sigue a la vista")
	}
}

// Un fallo pasajero al abrir la bóveda —sin red, un 5xx, un 429, la sesión o el acceso
// (401, 403), un plazo vencido— no ofrece «Vaciar» (D14): lo arregla reintentar o volver
// a entrar, y vaciar borraba lo que solo está en la bóveda —en Mail, el correo recibido
// desde el traspaso; en Drive, la fuente soltada y el Drive entero—. «Vaciar» tampoco
// hace nada aunque se llame. Lo que no se reconoce cuenta como de lo guardado y lo
// sigue ofreciendo, y reintentar siempre está.
//
// VISTO EN ROJO (2026-12-07): con la puerta ofreciendo vaciar ante cualquier fallo, «la
// puerta de drive ofrece vaciar ante un fallo pasajero (http.503)» y «la puerta de drive
// vació ante un fallo pasajero (http.503)», y lo mismo con http.429, http.401, http.403,
// timeout, other (sin red) y auth.login, en drive, notes y mail.
//
// Y sin «Vaciar», el aviso tampoco lo promete («puedes vaciar…»): dice el de la web en
// ese caso (`matrix.failed`). VISTO EN ROJO (2026-12-13) con el aviso de vaciar
// siempre: «la puerta de drive ante http.503 dice "vault.failed", quiero
// "matrix.failed"», y lo mismo con los demás fallos pasajeros.
func TestPuertaBovedaFalloPasajeroNoOfreceVaciar(t *testing.T) {
	sinRed := &url.Error{Op: "Get", URL: "https://drive.example", Err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}}
	casos := []struct {
		err     error
		ofrecer bool
	}{
		{&api.Error{Status: 503}, false},
		{&api.Error{Status: 429}, false},
		{&api.Error{Status: 401}, false},
		{&api.Error{Status: 403}, false},
		{fmt.Errorf("claves: %w", context.DeadlineExceeded), false},
		{sinRed, false},
		{auth.ErrLoginRequired, false},
		// Lo guardado, o lo que no se sabe de dónde viene: vaciar sigue siendo la salida.
		{pqvault.ErrIdentity, true},
		{&api.Error{Status: 404}, true},
		{errors.New("envoltorio roto"), true},
	}
	for _, producto := range []string{"drive", "notes", "mail"} {
		for _, c := range casos {
			b := nuevoBancoBovedaDe(t, storage.Scope{Tenant: "acme", Subject: "persona-1", Product: producto})
			b.puerta.cfg.abrir = func(context.Context, pqvault.Config) (*pqvault.Vault, error) { return nil, c.err }
			vaciados := 0
			b.puerta.cfg.vaciar = func(context.Context, pqvault.Config) (*pqvault.Vault, error) {
				vaciados++
				return nil, c.err
			}
			b.puerta.Iniciar(t.Context())
			if got := b.esperar(); got != BovedaFallo {
				t.Fatalf("%s %s: estado %v", producto, CodigoFallo(c.err), got)
			}
			v := b.puerta.vista
			if !v.ofrece(v.reintenta) || !v.ofrece(v.otraVez) {
				t.Fatalf("%s %s: sin reintentar o volver a entrar", producto, CodigoFallo(c.err))
			}
			switch ofrece := v.ofrece(v.vaciar); {
			case ofrece && !c.ofrecer:
				t.Errorf("la puerta de %s ofrece vaciar ante un fallo pasajero (%s)", producto, CodigoFallo(c.err))
			case !ofrece && c.ofrecer:
				t.Errorf("la puerta de %s no ofrece vaciar ante un fallo de lo guardado (%s)", producto, CodigoFallo(c.err))
			}
			// Sin «Vaciar», el aviso tampoco lo promete; con él, el de vaciar de la app.
			aviso := clavesVaciar(producto, false).fallo
			if !c.ofrecer {
				aviso = "matrix.failed"
			}
			if v.pantalla.Descripcion != aviso {
				t.Errorf("la puerta de %s ante %s dice %q, quiero %q", producto, CodigoFallo(c.err), v.pantalla.Descripcion, aviso)
			}
			if c.ofrecer {
				continue
			}
			// Ni llamándolo a mano: sin la salida en pantalla, no hay confirmación ni vaciado.
			b.puerta.PedirVaciado()
			b.puerta.Vaciar(true)
			if v.confirmando() || b.puerta.Estado() != BovedaFallo || vaciados != 0 {
				t.Errorf("la puerta de %s vació ante un fallo pasajero (%s)", producto, CodigoFallo(c.err))
			}
		}
	}
}

// Si lo que falla es un vaciado ya confirmado (soltar la fuente antes de vaciar, o
// vaciar), «Vaciar» sigue: no se tocó nada y es repetir lo que la persona pidió,
// confirmándolo otra vez, como `release` en la web. Reintentar abre, y si lo de ahora
// no abre, la puerta vuelve a ofrecerlo por su regla.
//
// VISTO EN ROJO (2026-12-07): con `vaciable` solo por el fallo, «tras un vaciado que
// falló (http.503) la puerta no ofrece repetirlo».
func TestPuertaBovedaVaciadoFallidoSigueOfreciendoVaciar(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.sembrar(claveBoveda(9))
	veces := 0
	b.puerta.cfg.AlVaciar = antesDeVaciar(func(context.Context, api.PQVaultExpect) error {
		veces++
		if veces == 1 {
			return &api.Error{Status: 503}
		}
		return nil
	})
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaNoAbre {
		t.Fatalf("estado: %v", got)
	}
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if got := b.esperar(); got != BovedaFallo || b.fake.RecordCount() != 1 {
		t.Fatalf("el fallo al soltar vació o no dejó la puerta en fallo: %v", got)
	}
	if !b.puerta.vista.ofrece(b.puerta.vista.vaciar) {
		t.Fatalf("tras un vaciado que falló (%s) la puerta no ofrece repetirlo", b.puerta.vista.pantalla.Codigo)
	}
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if got := b.esperar(); got != BovedaLista || b.fake.RecordCount() != 0 {
		t.Fatalf("confirmado otra vez, no vació: %v", got)
	}
}

// La puerta del Drive suelta la fuente al vaciar (AlVaciar): su confirmación pide
// también la casilla de lo que se pierde al soltar, como la web y como la del Drive ya
// abierto (D18). Las demás apps no sueltan nada y no la enseñan.
//
// VISTO EN ROJO (2026-12-07): sin la segunda casilla, «la puerta de drive vacía con una
// sola casilla (suelta nil)».
func TestPuertaBovedaDriveVaciarPideLaCasillaDeSoltar(t *testing.T) {
	for _, producto := range []string{"drive", "notes"} {
		b := nuevoBancoBovedaDe(t, storage.Scope{Tenant: "acme", Subject: "persona-1", Product: producto})
		b.puerta.cfg.abrir = func(context.Context, pqvault.Config) (*pqvault.Vault, error) {
			return nil, errors.New("lo guardado no abre")
		}
		vaciados := 0
		b.puerta.cfg.vaciar = func(context.Context, pqvault.Config) (*pqvault.Vault, error) {
			vaciados++
			return nil, errors.New("lo guardado no abre")
		}
		b.puerta.Iniciar(t.Context())
		if got := b.esperar(); got != BovedaFallo {
			t.Fatalf("%s: estado %v", producto, got)
		}
		v := b.puerta.vista
		fynetest.Tap(v.vaciar)
		fynetest.Tap(v.entiendo)
		if producto != "drive" {
			if v.suelta != nil && v.suelta.Visible() {
				t.Fatalf("la puerta de %s pide soltar una fuente que no suelta", producto)
			}
			if v.vaciarYa.Disabled() {
				t.Fatalf("la puerta de %s no deja vaciar con su casilla", producto)
			}
			continue
		}
		if v.suelta == nil || !v.suelta.Visible() || !v.vaciarYa.Disabled() {
			t.Fatalf("la puerta de drive vacía con una sola casilla (suelta %v)", v.suelta)
		}
		// Ni pulsando a mano el botón de peligro.
		b.puerta.Vaciar(v.entiendo.Marcada && v.suelta.Marcada)
		if vaciados != 0 || b.puerta.Estado() != BovedaFallo {
			t.Fatal("la puerta de drive vació sin la casilla de soltar")
		}
		fynetest.Tap(v.suelta)
		if v.vaciarYa.Disabled() {
			t.Fatal("con las dos casillas la puerta de drive no deja vaciar")
		}
		fynetest.Tap(v.vaciarYa)
		b.esperar()
		if vaciados != 1 {
			t.Fatalf("con las dos casillas la puerta de drive no vació: %d", vaciados)
		}
		// La confirmación siguiente empieza con las dos sin marcar.
		if v.entiendo.Marcada || v.suelta.Marcada {
			t.Fatal("la confirmación de antes deja marcada una casilla")
		}
	}
}

// textosVaciarPuerta es lo que dice la puerta tras un fallo al abrir y lo que dice su
// confirmación de vaciar: el aviso, el cuerpo y la casilla.
func textosVaciarPuerta(t *testing.T, producto string, sinCopia func(context.Context) bool) (aviso, cuerpo, casilla string) {
	t.Helper()
	b := nuevoBancoBovedaDe(t, storage.Scope{Tenant: "acme", Subject: "persona-1", Product: producto})
	b.puerta.cfg.SinCopia = sinCopia
	b.puerta.cfg.abrir = func(context.Context, pqvault.Config) (*pqvault.Vault, error) {
		return nil, errors.New("lo guardado no abre")
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaFallo {
		t.Fatalf("%s: el fallo al abrir no deja la puerta en fallo: %v", producto, got)
	}
	v := b.puerta.vista
	if !v.ofrece(v.vaciar) || !v.ofrece(v.reintenta) || !v.ofrece(v.otraVez) {
		t.Fatalf("%s: la puerta no ofrece vaciar, reintentar y volver a entrar", producto)
	}
	aviso = v.pantalla.Descripcion
	fynetest.Tap(v.vaciar)
	if sinCopia != nil {
		if v.confirmando() || !v.vaciar.Disabled() {
			t.Fatalf("%s: la confirmación no espera a saber qué se pierde", producto)
		}
		b.esperar()
	}
	if !v.confirmando() {
		t.Fatalf("%s: vaciar no pidió confirmación", producto)
	}
	return aviso, v.pantalla.Descripcion, v.entiendo.Etiqueta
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
	aviso, cuerpo, casilla := textosVaciarPuerta(t, "mail", func(context.Context) bool { return false })
	if aviso != "vault.failedMail" || cuerpo != "vault.emptyMailBody" || casilla != "vault.emptyMailUnderstood" {
		t.Fatalf("la puerta de Mail no dice lo que se pierde del correo: aviso %q, cuerpo %q, casilla %q", aviso, cuerpo, casilla)
	}
	// Con la copia del servidor ya retirada (ADR 0097), el correo no vuelve.
	_, cuerpo, casilla = textosVaciarPuerta(t, "mail", func(context.Context) bool { return true })
	if cuerpo != "vault.emptyMailLostBody" || casilla != "vault.emptyMailLostUnderstood" {
		t.Fatalf("la puerta de Mail promete un correo que no vuelve: cuerpo %q, casilla %q", cuerpo, casilla)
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

// Al arrancar una app se juntan varias rotaciones de la misma cuenta mientras la puerta
// abre: la renovación del arranque, la sesión que se vuelve a leer al conectar la escena
// y las renovaciones de las otras apps de la suite. Con la persona ya dentro y su clave
// en el dispositivo, ninguna cierra la bóveda: antes, a la segunda la puerta quedaba
// cerrada y en blanco, sin ningún botón, hasta salir y volver a entrar.
func TestPuertaBovedaVariasRenovacionesMismaCuentaNoLaCierran(t *testing.T) {
	b := nuevoBancoBoveda(t)
	intentos := 0
	b.puerta.cfg.abrir = func(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
		intentos++
		if intentos <= 3 {
			return nil, auth.ErrAuthorizationChanged
		}
		return pqvault.Open(ctx, cfg)
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 || intentos != 4 {
		t.Fatalf("las renovaciones de la misma cuenta cerraron la bóveda: estado=%v listas=%d intentos=%d", got, len(b.listas), intentos)
	}
}

// Si la misma cuenta sigue rotando sin parar mientras abre, la puerta no se queda
// cerrada para siempre: es un fallo pasajero, con «Reintentar» y sin «Vaciar», y
// reintentar la abre.
func TestPuertaBovedaRenovacionesSinFinMismaCuentaOfrecenReintentar(t *testing.T) {
	b := nuevoBancoBoveda(t)
	rotando := true
	b.puerta.cfg.abrir = func(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
		if rotando {
			return nil, auth.ErrAuthorizationChanged
		}
		return pqvault.Open(ctx, cfg)
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaFallo {
		t.Fatalf("con la misma cuenta en la sesión la puerta no se cierra: %v", got)
	}
	if !b.puerta.vista.ofrece(b.puerta.vista.reintenta) || b.puerta.ofreceVaciar() {
		t.Fatal("un fallo de la sesión ofrece reintentar y no vaciar")
	}
	rotando = false
	b.puerta.Reintentar()
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("reintentar no abrió la bóveda: %v", got)
	}
}

// Y sin pulsar nada: el siguiente cambio de la sesión (NotificarClave, que mandan las
// apps al cambiar la sesión) la vuelve a abrir aunque la clave sea la misma que probó.
func TestPuertaBovedaRenovacionesSinFinReabreAlCambiarLaSesion(t *testing.T) {
	b := nuevoBancoBoveda(t)
	rotando := true
	b.puerta.cfg.abrir = func(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
		if rotando {
			return nil, auth.ErrAuthorizationChanged
		}
		return pqvault.Open(ctx, cfg)
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaFallo {
		t.Fatalf("con la misma cuenta en la sesión la puerta no se cierra: %v", got)
	}
	rotando = false
	b.puerta.NotificarClave()
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("el cambio de la sesión no volvió a abrir la bóveda: %v", got)
	}
}

// La app recibe la bóveda con una intención capturada al entregarla, no con la de cuando
// la puerta empezó a abrir: si entretanto otra app renovó el token de la misma cuenta,
// la vieja ya no deja capturar la sesión de trabajo y la app enseñaba un fallo.
func TestPuertaBovedaEntregaConLaIntencionDeAhora(t *testing.T) {
	type marca struct{}
	b := nuevoBancoBoveda(t)
	capturas := 0
	b.puerta.cfg.Intencion = func(ctx context.Context) (context.Context, error) {
		capturas++
		return context.WithValue(ctx, marca{}, capturas), nil
	}
	alAbrir := 0
	b.puerta.cfg.abrir = func(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
		alAbrir, _ = ctx.Value(marca{}).(int)
		return pqvault.Open(ctx, cfg)
	}
	var entregada int
	b.puerta.cfg.Lista = func(ctx context.Context, v *pqvault.Vault) {
		entregada, _ = ctx.Value(marca{}).(int)
		b.listas = append(b.listas, v)
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaLista {
		t.Fatalf("no abrió: %v", got)
	}
	if alAbrir == 0 || entregada != capturas || entregada <= alAbrir {
		t.Fatalf("la entrega lleva la intención de cuando empezó a abrir: al abrir %d, entregada %d, capturas %d", alAbrir, entregada, capturas)
	}
}

// Vaciar sin la clave en el dispositivo no toca nada (ni suelta la fuente): pide
// entrar, y al volver de Sytue ID termina de vaciar en vez de abrir la bóveda de antes,
// que volvería a fallar. La web lo guarda como intención (sytue.vault-reset).
func TestPuertaBovedaVaciarSinClaveTerminaAlVolverAEntrar(t *testing.T) {
	b := nuevoBancoBoveda(t)
	antes := 0
	b.puerta.cfg.AlVaciar = antesDeVaciar(func(context.Context, api.PQVaultExpect) error {
		antes++
		return nil
	})
	b.sembrar(claveBoveda(9))
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaNoAbre {
		t.Fatalf("estado: %v", got)
	}
	b.clave = nil
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if got := b.esperar(); got != BovedaEntrar || !b.puerta.vista.ofrece(b.puerta.vista.entrar) {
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

// Si AlVaciar falla antes de vaciar (Drive no pudo leer su fuente), no se vacía nada
// y no queda nada pendiente.
func TestPuertaBovedaAntesDeVaciarFallaNoVacia(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.AlVaciar = antesDeVaciar(func(context.Context, api.PQVaultExpect) error { return pqvault.ErrSignin })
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
// (AlVaciar) puede pedir identificarse otra vez, que son minutos: si mientras tanto
// otro dispositivo escribe en la bóveda, eso no lo vio nadie al confirmar y no se vacía
// (pqvault.ErrChanged). AlVaciar recibe lo visto.
//
// VISTO EN ROJO (2026-12-06): con Reset sin el Expect de lo visto, «vació lo que otro
// dispositivo escribió mientras se soltaba la fuente: 0 registros, estado 4».
func TestPuertaBovedaVaciarSoloLoQueSeVio(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.sembrar(claveBoveda(9))
	var vistos []api.PQVaultExpect
	b.puerta.cfg.AlVaciar = antesDeVaciar(func(ctx context.Context, visto api.PQVaultExpect) error {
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
	})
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
		t.Fatalf("AlVaciar no recibió lo que se vio de la bóveda: %+v", vistos)
	}
	// Se puede vaciar lo de ahora, pero confirmándolo otra vez (la confirmación de antes
	// no queda armada), y reintentar.
	//
	// VISTO EN ROJO (2026-12-06): con la confirmación sin cerrar al vaciar, «sin vaciar, la
	// puerta se queda sin salida o con la confirmación de antes armada (visible true)».
	if v := b.puerta.vista; v.confirmando() || !v.ofrece(v.vaciar) || !v.ofrece(v.reintenta) {
		t.Fatalf("sin vaciar, la puerta se queda sin salida o con la confirmación de antes armada (visible %v)", v.confirmando())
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
				b.puerta.cfg.AlVaciar = antesDeVaciar(func(ctx context.Context, _ api.PQVaultExpect) error {
					veces++
					if veces > 1 {
						return nil
					}
					return escribir(ctx, b)
				})
			},
			pulsar: func(v *vistaBoveda) { fynetest.Tap(v.vaciarYa) },
			estado: BovedaFallo, codigo: "vault.changed", registros: 2,
		},
		{
			nombre: "la fuente cambia de época al soltarla",
			preparar: func(b *bancoBoveda) {
				veces := 0
				b.puerta.cfg.AlVaciar = antesDeVaciar(func(context.Context, api.PQVaultExpect) error {
					veces++
					if veces > 1 {
						return nil
					}
					return api.ErrFuenteCambiada
				})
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
			if got := b.esperar(); got != c.estado || b.fake.RecordCount() != c.registros || c.codigo != "" && v.pantalla.Codigo != c.codigo {
				t.Fatalf("tras el intento: estado %v, %d registros, código %q", got, b.fake.RecordCount(), v.pantalla.Codigo)
			}
			fynetest.Tap(v.vaciarYa)
			if b.puerta.Estado() != c.estado {
				got := b.esperar()
				t.Fatalf("un clic más vació sin volver a confirmar: %d registros, estado %v", b.fake.RecordCount(), got)
			}
			if v.confirmando() || v.entiendo.Marcada || !v.vaciarYa.Disabled() || !v.ofrece(v.vaciar) || !v.ofrece(v.reintenta) {
				t.Fatalf("la confirmación de antes sigue armada (visible %v, casilla %v) o falta una salida", v.confirmando(), v.entiendo.Marcada)
			}
			// Confirmándolo otra vez, se vacía lo de ahora.
			fynetest.Tap(v.vaciar)
			if !v.confirmando() || v.entiendo.Marcada || !v.vaciarYa.Disabled() {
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

// El Drive suelta su fuente con el mismo vaciado (AlVaciar, ADR 0091 D17): la época
// viaja en la petición que vacía, con el contexto que AlVaciar le da a `vaciar`. Si
// otro dispositivo escribe en la bóveda entre que se confirma y se vacía, el servidor
// no aplica ni lo uno ni lo otro: la fuente sigue retenida y la bóveda, como estaba.
//
// VISTO EN ROJO (2026-12-13): vaciando con el contexto de la puerta en vez del que da
// AlVaciar, «vació sin soltar la fuente: estado 4, soltadas [], 0 registros».
func TestPuertaBovedaSueltaLaFuenteConElMismoVaciado(t *testing.T) {
	drive := storage.Scope{Tenant: "acme", Subject: "persona-1", Product: "drive"}
	const epoca = "0f8fad5b-d9cb-469f-a165-70867728950e"
	for _, otroEscribe := range []bool{false, true} {
		b := nuevoBancoBovedaDe(t, drive)
		vault, err := pqvault.Open(t.Context(), pqvault.Config{Scope: drive, Server: b.puerta.cfg.Server, Registry: b.puerta.cfg.Registry, UnlockKey: claveBoveda(9)})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := vault.Put(t.Context(), "txn_1", storage.Record{Version: 1, Scope: drive, ObjectID: "obj_1", RevisionID: "rev_1", Role: "content", Payload: []byte(`{}`)}); err != nil {
			t.Fatal(err)
		}
		vault.Close()
		b.puerta.cfg.AlVaciar = func(ctx context.Context, _ api.PQVaultExpect, vaciar func(context.Context) error) error {
			if otroEscribe {
				b.fake.BeforeReset = func(f *pqvaulttest.Fake) { f.Version++ }
			}
			return vaciar(api.WithPQVaultRelease(ctx, epoca))
		}
		b.puerta.Iniciar(t.Context())
		if got := b.esperar(); got != BovedaNoAbre {
			t.Fatalf("estado: %v", got)
		}
		b.puerta.PedirVaciado()
		b.puerta.Vaciar(true)
		got := b.esperar()
		if otroEscribe {
			if got != BovedaFallo || len(b.fake.Releases) != 0 || b.fake.RecordCount() != 1 {
				t.Fatalf("con la bóveda cambiada soltó o vació: estado %v, soltadas %v, %d registros", got, b.fake.Releases, b.fake.RecordCount())
			}
			continue
		}
		if got != BovedaLista || !slices.Equal(b.fake.Releases, []string{epoca}) || b.fake.RecordCount() != 0 {
			t.Fatalf("vació sin soltar la fuente: estado %v, soltadas %v, %d registros", got, b.fake.Releases, b.fake.RecordCount())
		}
	}
}

// servidorEnFusion es el Drive con la organización en plena fusión: un vaciado que
// suelta la fuente contesta api.ErrFusionEnCurso (503 private_storage_admission_closed,
// que api.Drive ya traduce) sin tocar nada.
type servidorEnFusion struct {
	pqvault.Server
	fusion *bool
}

func (s servidorEnFusion) PutPQVaultKey(ctx context.Context, scope storage.Scope, w recoverywrap.PQVaultWrapper, active bool, reset *api.PQVaultExpect) (api.PQVaultState, error) {
	if reset != nil && *s.fusion {
		return api.PQVaultState{}, fmt.Errorf("vaciar: %w", api.ErrFusionEnCurso)
	}
	return s.Server.PutPQVaultKey(ctx, scope, w, active, reset)
}

// Vaciar el Drive soltando la fuente (D17) con la organización en plena fusión: no se
// soltó ni se vació nada. La puerta lo dice con vault.releaseMerging —no con el aviso
// de fallo, ni con su código, ni con «Volver a entrar», que no arregla nada— y no
// repite sola. «Vaciar» queda para cuando acabe.
//
// VISTO EN ROJO (2026-12-13) sin distinguirla: «durante una fusión dice
// "vault.failed"»; y enseñando «Volver a entrar» como en un fallo, «la fusión sale
// como un fallo (con su código o con «Volver a entrar»)».
func TestPuertaBovedaVaciarDuranteUnaFusionLoDiceSinRepetir(t *testing.T) {
	drive := storage.Scope{Tenant: "acme", Subject: "persona-1", Product: "drive"}
	const epoca = "0f8fad5b-d9cb-469f-a165-70867728950e"
	b := nuevoBancoBovedaDe(t, drive)
	vault, err := pqvault.Open(t.Context(), pqvault.Config{Scope: drive, Server: b.puerta.cfg.Server, Registry: b.puerta.cfg.Registry, UnlockKey: claveBoveda(9)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vault.Put(t.Context(), "txn_1", storage.Record{Version: 1, Scope: drive, ObjectID: "obj_1", RevisionID: "rev_1", Role: "content", Payload: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	vault.Close()
	fusion := true
	b.puerta.cfg.Server = servidorEnFusion{Server: b.puerta.cfg.Server, fusion: &fusion}
	vaciados := 0
	b.puerta.cfg.AlVaciar = func(ctx context.Context, _ api.PQVaultExpect, vaciar func(context.Context) error) error {
		vaciados++
		return vaciar(api.WithPQVaultRelease(ctx, epoca))
	}
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaNoAbre {
		t.Fatalf("estado: %v", got)
	}
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	b.esperar()
	v := b.puerta.vista
	if v.pantalla.Descripcion != "vault.releaseMerging" {
		t.Fatalf("durante una fusión dice %q", v.pantalla.Descripcion)
	}
	if v.pantalla.Codigo != "" || v.ofrece(v.otraVez) {
		t.Fatal("la fusión sale como un fallo (con su código o con «Volver a entrar»)")
	}
	if !v.ofrece(v.vaciar) || !v.ofrece(v.reintenta) {
		t.Fatal("no deja vaciar cuando acabe, o reintentar")
	}
	select {
	case f := <-b.ui:
		f()
		t.Fatal("repitió sola")
	case <-time.After(50 * time.Millisecond):
	}
	if vaciados != 1 || len(b.fake.Releases) != 0 || b.fake.RecordCount() != 1 {
		t.Fatalf("vaciados %d, soltadas %v, %d registros", vaciados, b.fake.Releases, b.fake.RecordCount())
	}
	// Acabada la fusión, «Vaciar» a mano suelta y vacía.
	fusion = false
	b.puerta.PedirVaciado()
	b.puerta.Vaciar(true)
	if got := b.esperar(); got != BovedaLista || !slices.Equal(b.fake.Releases, []string{epoca}) || b.fake.RecordCount() != 0 {
		t.Fatalf("acabada la fusión no vació: estado %v, soltadas %v", got, b.fake.Releases)
	}
}

// IniciarVaciando: la app ya confirmó (la bóveda abría, pero su contenido no cargaba).
func TestPuertaBovedaIniciarVaciando(t *testing.T) {
	b := nuevoBancoBoveda(t)
	antes := 0
	b.puerta.cfg.AlVaciar = antesDeVaciar(func(context.Context, api.PQVaultExpect) error {
		antes++
		return nil
	})
	b.sembrar(claveBoveda(1))
	b.puerta.IniciarVaciando(t.Context())
	if got := b.esperar(); got != BovedaLista || antes != 1 || b.fake.RecordCount() != 0 {
		t.Fatalf("iniciar vaciando suelta la fuente, vacía y entrega: %v %d %d", got, antes, b.fake.RecordCount())
	}
}

// ofrece dice si `accion` está entre lo que se puede pulsar ahora en la tarjeta.
func (v *vistaBoveda) ofrece(accion *ui.Boton) bool {
	if accion == v.vaciar {
		return v.pantalla.Discreta == fyne.CanvasObject(accion) && accion.Visible()
	}
	return slices.Contains(v.pantalla.Acciones, fyne.CanvasObject(accion))
}

// confirmando dice si la tarjeta pide confirmar el vaciado, y abriendo, si trabaja sola.
func (v *vistaBoveda) confirmando() bool { return v.pantalla.Estado == ui.DesbloqueoBorrado }
func (v *vistaBoveda) abriendo() bool    { return v.pantalla.Estado == ui.DesbloqueoAbriendo }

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
	aviso, ok := raiz.Objects[0].(*ui.Desbloqueo)
	if !ok {
		t.Fatalf("la fuente retenida no es la vista común: %#v", raiz.Objects[0])
	}
	return aviso.Descripcion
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
	if v.pantalla.Visible() || !v.retenida.Visible() {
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
	if !v.pantalla.Visible() || v.retenida.Visible() {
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
	if mirada == nil || !mirada.Closed() || avisos != 0 || !b.puerta.vista.ofrece(b.puerta.vista.reintenta) {
		t.Fatal("el fallo dejó la bóveda abierta, avisó de una fuente retenida o no ofrece reintentar")
	}
}

// antesDeVaciar es AlVaciar con un paso antes de vaciar: si sale bien, vacía con el
// mismo contexto (lo que hacía AntesDeVaciar antes de D17).
func antesDeVaciar(antes func(context.Context, api.PQVaultExpect) error) func(context.Context, api.PQVaultExpect, func(context.Context) error) error {
	return func(ctx context.Context, visto api.PQVaultExpect, vaciar func(context.Context) error) error {
		if err := antes(ctx, visto); err != nil {
			return err
		}
		return vaciar(ctx)
	}
}

// Si otra app o sección entrega la clave de desbloqueo en la sesión compartida,
// NotificarClave abre la bóveda automáticamente sin intervención; con la misma clave
// incorrecta ya probada no entra en bucle, pero con una clave nueva sí reintenta.
func TestPuertaBovedaNotificarClaveDesbloqueaDesdeOtraApp(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.clave = nil
	b.puerta.Iniciar(t.Context())
	if got := b.esperar(); got != BovedaEntrar {
		t.Fatalf("sin clave debía quedar en BovedaEntrar: %v", got)
	}
	// Sin clave todavía: NotificarClave no hace nada.
	b.puerta.NotificarClave()
	select {
	case <-b.ui:
		t.Fatal("NotificarClave abrió sin clave disponible")
	case <-time.After(30 * time.Millisecond):
	}
	// Llega la clave desde otra app: abre sola.
	b.clave = claveBoveda(1)
	b.puerta.NotificarClave()
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("NotificarClave no abrió la bóveda al llegar la clave: %v", got)
	}

	// En BovedaNoAbre: repetir con la misma clave errónea no reintenta; con la buena sí.
	b2 := nuevoBancoBoveda(t)
	b2.sembrar(claveBoveda(9))
	b2.puerta.Iniciar(t.Context())
	if got := b2.esperar(); got != BovedaNoAbre {
		t.Fatalf("con clave distinta debía quedar en BovedaNoAbre: %v", got)
	}
	b2.puerta.NotificarClave()
	select {
	case <-b2.ui:
		t.Fatal("NotificarClave entró en bucle con la misma clave errónea")
	case <-time.After(30 * time.Millisecond):
	}
	b2.clave = claveBoveda(9)
	b2.puerta.NotificarClave()
	if got := b2.esperar(); got != BovedaLista || len(b2.listas) != 1 {
		t.Fatalf("NotificarClave con la clave nueva no abrió la bóveda: %v", got)
	}
}

// Si dos secciones piden entrar a la vez y la segunda recibe sesion.ErrYaEntrando, no
// enseña un fallo rojo: queda esperando y NotificarClave la abre al terminar el primero.
func TestPuertaBovedaErrYaEntrandoNoPintaFalloYDesbloqueaAlLlegarClave(t *testing.T) {
	b := nuevoBancoBoveda(t)
	b.puerta.cfg.SoloConBoton = false
	b.clave = nil
	b.entrar = func(context.Context) error { return sesion.ErrYaEntrando }
	b.puerta.Iniciar(t.Context())
	b.esperar() // primera apertura: sin clave -> dispara VolverAEntrar sola
	if got := b.esperar(); got != BovedaEntrar {
		t.Fatalf("con ErrYaEntrando debía esperar en BovedaEntrar, no pintar fallo: %v", got)
	}
	b.clave = claveBoveda(1)
	b.puerta.NotificarClave()
	if got := b.esperar(); got != BovedaLista || len(b.listas) != 1 {
		t.Fatalf("al llegar la clave del otro login no desbloqueó: %v", got)
	}
}
