// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type cuentaOficina struct {
	scope storage.Scope
	err   error
}

func (c cuentaOficina) Context() context.Context           { return context.Background() }
func (c cuentaOficina) PrivateStorageScope() storage.Scope { return c.scope }
func (cuentaOficina) HTTP() api.Session                    { return nil }
func (c cuentaOficina) Check(context.Context) error        { return c.err }

type repoOficina struct{ guardardrive.Repositorio }

// El Drive de la bóveda de la ofimática solo se da a la persona que lo abrió; sin
// Drive de la bóveda en el dispositivo se dice, y nunca se pide desbloquear nada
// a una cuenta que ya no es la de la sesión.
func TestDriveOficinaBoveda(t *testing.T) {
	ana := cuentaOficina{scope: storage.Scope{Tenant: "acme", Subject: "ana", Product: "docs"}}
	luis := cuentaOficina{scope: storage.Scope{Tenant: "acme", Subject: "luis", Product: "docs"}}
	d := &DriveOficina{slot: container.NewStack(), fallo: ErrPrivateResources, dispatch: func(f func()) { f() }}
	repo := &repoOficina{}
	d.acceso.Store(&accesoOficina{repo: repo, cuenta: cuentaOficina{scope: storage.Scope{Tenant: "acme", Subject: "ana", Product: "drive"}}})

	if r, err := d.boveda(ana)(t.Context()); err != nil || r != repo {
		t.Fatalf("la de ana = %v, %v", r, err)
	}
	if _, err := d.boveda(luis)(t.Context()); !errors.Is(err, guardardrive.ErrBovedaNoDisponible) {
		t.Fatalf("la de luis = %v", err)
	}
	fuera := errors.New("la sesión ya es de otra persona")
	if _, err := d.boveda(cuentaOficina{scope: ana.scope, err: fuera})(t.Context()); !errors.Is(err, fuera) {
		t.Fatalf("con la cuenta caducada = %v", err)
	}
	if d.pedido || len(d.slot.Objects) != 0 {
		t.Fatal("se pidió desbloquear sin poder")
	}
}

// datosDeDrive son los datos privados de un Drive de la bóveda montado: aquí solo
// cuenta de quién son.
type datosDeDrive struct{ api.DriveData }

func (datosDeDrive) PrivateStorageScope() storage.Scope { return scopeDriveBoveda }

// driveDePaso es el Drive de paso de Mail sobre el anfitrión de pruebas: la puerta
// es falsa, pero decidir, abrir la bóveda y montar son los de verdad.
func driveDePaso(b *bancoAnfitrionDrive) *DriveOficina {
	d := &DriveOficina{
		slot:      container.NewStack(),
		dispatch:  b.host.dispatch,
		identidad: func() auth.IdentitySnapshot { return b.owner },
		enBoveda:  func(context.Context, Cuenta) (bool, error) { return true, nil },
		clave:     func() bool { return true },
	}
	d.app = &AplicacionDrive{host: b.host}
	b.host.puede, b.host.alDecidir, b.host.estado = d.puedeEmpezar, d.alDecidir, d.alEstado
	b.host.montar = func(_ context.Context, c Cuenta, _ *privateDrive.Repository) (ApplicationView, error) {
		b.montajes++
		return ApplicationView{Object: b.vista, Detach: d.abierto(&accesoOficina{datos: datosDeDrive{}, cuenta: c})}, nil
	}
	return d
}

// alicia es la cuenta del buzón de Mail que pide el Drive de su bóveda.
var alicia = cuentaOficina{scope: storage.Scope{Tenant: "acme", Subject: "alice", Product: "mail"}}

type drivePedido struct {
	drive *api.Drive
	err   error
}

// pedirDrive llama a Abierto fuera del hilo de la interfaz, como el buzón.
func pedirDrive(ctx context.Context, d *DriveOficina) <-chan drivePedido {
	fin := make(chan drivePedido, 1)
	go func() {
		drive, err := d.Abierto(ctx, alicia)
		fin <- drivePedido{drive, err}
	}()
	return fin
}

func recibir(t *testing.T, fin <-chan drivePedido) drivePedido {
	t.Helper()
	select {
	case r := <-fin:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("Abierto no volvió")
		return drivePedido{}
	}
}

// esperandoA espera a que haya `n` Abierto esperando a que abra.
func esperandoA(t *testing.T, d *DriveOficina, n int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		d.mu.Lock()
		esperando := d.esperando
		d.mu.Unlock()
		if esperando == n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("esperan %d, no %d", esperando, n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Mail pide el Drive de la bóveda cerrado y Abierto ESPERA: enseña la puerta, la puerta
// abre con la clave de Sytue ID del dispositivo y la misma llamada devuelve el Drive,
// sin que nadie vuelva a pulsar. Quien lo pide mientras abre espera con el primero (no
// reabre la puerta), y con el Drive ya abierto vuelve en el acto.
//
// VISTO EN ROJO (2026-12-05): con Abierto devolviendo ErrBovedaCerrada nada más pedir
// la puerta (lo que hace Destinos para la ofimática), el primer pedido volvía sin
// esperar: «esperan 0, no 1». Pidiendo la puerta en cada Abierto, el segundo pedido
// mandaba otra al hilo de la interfaz: «se pidió la puerta 2 veces».
func TestElDriveDePasoEsperaAQueAbra(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	b.elige["alice"] = DriveEnBoveda
	d := driveDePaso(b)

	primero := pedirDrive(t.Context(), d)
	esperandoA(t, d, 1)
	segundo := pedirDrive(t.Context(), d)
	esperandoA(t, d, 2)
	if len(b.ui) != 1 {
		t.Fatalf("se pidió la puerta %d veces", len(b.ui))
	}
	b.esperar() // pedir: la franja enseña el anfitrión, que decide.
	if len(d.slot.Objects) != 1 {
		t.Fatal("no se enseña la puerta encima de la app")
	}
	b.esperar() // decidido: la cuenta va por la bóveda, puerta iniciada.
	if len(b.puertas) != 1 || b.puertas[0].vida == nil {
		t.Fatal("no se abrió la puerta de la bóveda")
	}
	select {
	case r := <-primero:
		t.Fatalf("volvió antes de abrir: %v, %v", r.drive, r.err)
	case <-time.After(50 * time.Millisecond):
	}

	b.puertas[0].lista(b.banco.ctx, b.banco.abrirBoveda(t))
	b.esperar() // inicializada: se monta y despierta a quien espera.
	for _, fin := range []<-chan drivePedido{primero, segundo} {
		r := recibir(t, fin)
		if r.err != nil || !r.drive.Privado() {
			t.Fatalf("al abrir = %v, %v", r.drive, r.err)
		}
	}
	if b.montajes != 1 || len(d.slot.Objects) != 0 {
		t.Fatal("la puerta sigue encima de la app tras abrir", b.montajes)
	}

	// Ya abierto: ni puerta ni hilo de la interfaz.
	if r := recibir(t, pedirDrive(t.Context(), d)); r.err != nil || !r.drive.Privado() {
		t.Fatalf("abierto = %v, %v", r.drive, r.err)
	}
	if len(b.ui) != 0 || len(b.puertas) != 1 {
		t.Fatal("con el Drive abierto se volvió a pedir la puerta")
	}
}

// Cuando el Drive de la bóveda no puede abrir, Abierto lo dice con su motivo, y sin
// mandar a nadie a desbloquear lo que no toca: sin clave en el dispositivo no se va a
// Sytue ID, con el Drive aún en el servidor no se abre la bóveda (que lo importaría), y
// con la cuenta en Matrix no arranca Matrix. Un fallo al abrir o el plazo cumplido
// dejan la puerta arriba, con su «Reintentar».
//
// VISTO EN ROJO (2026-12-05): sin mirar la fuente del servidor ni la clave, «en el
// servidor» y «sin clave» pedían la puerta y se quedaban esperando: «Abierto no
// volvió». Sin avisar en alDecidir y en alEstado, igual con la cuenta en Matrix y con
// el fallo de red: esperaban el plazo entero en vez de decir por qué.
func TestElDriveDePasoDicePorQueNoAbre(t *testing.T) {
	sinPuerta := []struct {
		nombre  string
		cambiar func(*DriveOficina)
		quiero  error
		motivo  string
	}{
		{"sin Drive de la bóveda en el dispositivo", func(d *DriveOficina) { d.fallo = ErrPrivateResources }, guardardrive.ErrBovedaNoDisponible, "matrix.failed"},
		{"en el servidor", func(d *DriveOficina) {
			d.enBoveda = func(context.Context, Cuenta) (bool, error) { return false, nil }
		}, guardardrive.ErrBovedaPendiente, "vault.moveOffer"},
		{"sin clave", func(d *DriveOficina) { d.clave = func() bool { return false } }, guardardrive.ErrBovedaSinClave, "matrix.signInBody"},
	}
	for _, c := range sinPuerta {
		t.Run(c.nombre, func(t *testing.T) {
			b := nuevoBancoAnfitrionDrive(t)
			b.elige["alice"] = DriveEnBoveda
			d := driveDePaso(b)
			c.cambiar(d)
			r := recibir(t, pedirDrive(t.Context(), d))
			if !errors.Is(r.err, c.quiero) || MotivoDriveDePaso(r.err) != c.motivo {
				t.Fatalf("= %v (%q), quiero %v (%q)", r.err, MotivoDriveDePaso(r.err), c.quiero, c.motivo)
			}
			if len(b.ui) != 0 || len(d.slot.Objects) != 0 {
				t.Fatal("se pidió la puerta")
			}
		})
	}

	t.Run("en Matrix", func(t *testing.T) {
		b := nuevoBancoAnfitrionDrive(t)
		b.elige["alice"] = DriveEnMatrix
		d := driveDePaso(b)
		fin := pedirDrive(t.Context(), d)
		b.esperar() // pedir
		b.esperar() // decidido: Matrix
		if r := recibir(t, fin); !errors.Is(r.err, guardardrive.ErrBovedaPendiente) {
			t.Fatalf("= %v", r.err)
		}
		for _, arranco := range b.matrix.arranco {
			if arranco {
				t.Fatal("Matrix arrancó por pedir el Drive de paso")
			}
		}
		if len(b.puertas) != 0 || len(d.slot.Objects) != 0 {
			t.Fatal("se enseñó algo que desbloquear con la cuenta en Matrix")
		}
	})

	t.Run("falla al abrir", func(t *testing.T) {
		b := nuevoBancoAnfitrionDrive(t)
		b.fallo = errors.New("sin red")
		d := driveDePaso(b)
		fin := pedirDrive(t.Context(), d)
		b.esperar() // pedir
		b.esperar() // decidido: falla
		r := recibir(t, fin)
		if !errors.Is(r.err, guardardrive.ErrBovedaCerrada) || !errors.Is(r.err, b.fallo) || MotivoDriveDePaso(r.err) != "vault.failed" {
			t.Fatalf("= %v", r.err)
		}
		if len(d.slot.Objects) != 1 {
			t.Fatal("el fallo no queda arriba para reintentar")
		}
	})

	t.Run("no abre a tiempo", func(t *testing.T) {
		antes := esperaDriveBoveda
		esperaDriveBoveda = 20 * time.Millisecond
		t.Cleanup(func() { esperaDriveBoveda = antes })
		b := nuevoBancoAnfitrionDrive(t)
		b.elige["alice"] = DriveEnBoveda
		d := driveDePaso(b)
		if r := recibir(t, pedirDrive(t.Context(), d)); !errors.Is(r.err, guardardrive.ErrBovedaCerrada) {
			t.Fatalf("= %v", r.err)
		}
	})
}
