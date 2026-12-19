// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// Solo Mail registra su clave de firma en Sytue ID (ADR 0087, ADR 0095); Drive y el resto
// omiten Registry para no gastar un ida y vuelta a /api/v1/me/vault-keys/ en cada apertura,
// conservando SalidasSinClave para cuentas SSO sin clave.
func TestNuevaPuertaBovedaDeSesionSoloRegistraClaveEnMail(t *testing.T) {
	s := suiteConCuenta(t)
	noop := func(context.Context, *pqvault.Vault) {}
	tr := func(k string) string { return k }

	puertaDrive, err := NuevaPuertaBovedaDeSesion(s, "drive", tr, noop)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(puertaDrive.Cerrar)
	if puertaDrive.cfg.Registry != nil {
		t.Fatal("drive no debe adjuntar Registry de Sytue ID")
	}
	if puertaDrive.cfg.SalidasSinClave == nil {
		t.Fatal("drive debe conservar SalidasSinClave")
	}

	puertaMail, err := NuevaPuertaBovedaDeSesion(s, "mail", tr, noop)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(puertaMail.Cerrar)
	if puertaMail.cfg.Registry == nil {
		t.Fatal("mail debe adjuntar Registry de Sytue ID")
	}
	if puertaMail.cfg.SalidasSinClave == nil {
		t.Fatal("mail debe conservar SalidasSinClave")
	}
}

func abrirDriveCompartidoDePrueba(t *testing.T, b *bancoDriveBoveda) (*pqvault.Vault, *RecursosBoveda, *PreparedDriveRepository) {
	t.Helper()
	vault := b.abrirBoveda(t)
	recursos, repo, err := AbrirDriveBoveda(b.ctx, b.fabrica, "https://drive.example.test", vault)
	if err != nil {
		t.Fatal(err)
	}
	return vault, recursos, repo
}

// Reutiliza el mismo *privateDrive.Repository entre varias secciones, mantiene la bóveda
// viva mientras queden préstamos y cierra y borra claves al soltar el último préstamo.
func TestAlmacenDriveCompartidoReutilizaYCuentaReferencias(t *testing.T) {
	b := nuevoBancoDriveBoveda(t)
	almacen := nuevoAlmacenDriveCompartido()
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	owner := session.SnapshotIdentity()
	clave := claveDriveCompartido{session: session, owner: owner, driveURL: "https://drive.example.test"}

	var aperturas atomic.Int32
	var vault *pqvault.Vault
	p1, err := almacen.abrirOCompartir(t.Context(), clave, func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
		aperturas.Add(1)
		v, recursos, repo := abrirDriveCompartidoDePrueba(t, b)
		vault = v
		return recursos, repo, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if aperturas.Load() != 1 {
		t.Fatalf("quería 1 apertura, tuvo %d", aperturas.Load())
	}

	p2, ok := almacen.tomar(clave)
	if !ok {
		t.Fatal("una segunda sección no reutilizó la entrada abierta")
	}
	if p1.DriveRepository() == nil || p1.DriveRepository() != p2.DriveRepository() {
		t.Fatal("las dos secciones no comparten el mismo *privateDrive.Repository")
	}
	if err := p2.Initialize(t.Context()); err != nil {
		t.Fatalf("Initialize del préstamo falló: %v", err)
	}

	// Cerrar la primera sección (incluso dos veces) NO cierra la bóveda mientras la segunda sigue viva.
	p1.Close()
	p1.Close()
	if !errors.Is(p1.Check(t.Context()), pqvault.ErrClosed) {
		t.Fatal("un préstamo cerrado siguió válido")
	}
	if vault.Closed() {
		t.Fatal("cerrar la primera sección cerró la bóveda compartida con otro préstamo activo")
	}
	if err := p2.Check(t.Context()); err != nil {
		t.Fatalf("el segundo préstamo quedó inválido al cerrar el primero: %v", err)
	}

	// Al soltar el último préstamo se cierra la bóveda y se borran sus claves de memoria.
	p2.Close()
	if !vault.Closed() {
		t.Fatal("al soltar el último préstamo la bóveda quedó abierta")
	}
	if _, ok := almacen.tomar(clave); ok {
		t.Fatal("la entrada siguió en el pool tras soltar el último préstamo")
	}
}

// Aperturas concurrentes se agrupan en una sola apertura real (singleflight), cierran la
// bóveda sobrante del seguidor y entregan el mismo repositorio a todos los llamantes.
func TestAlmacenDriveCompartidoSingleflightYDescartaSobrante(t *testing.T) {
	b := nuevoBancoDriveBoveda(t)
	almacen := nuevoAlmacenDriveCompartido()
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	owner := session.SnapshotIdentity()
	clave := claveDriveCompartido{session: session, owner: owner, driveURL: "https://drive.example.test"}

	empezado := make(chan struct{})
	seguir := make(chan struct{})
	var aperturas atomic.Int32
	var sobranteCerrada atomic.Bool

	type resultado struct {
		p   *PrestamoDriveCompartido
		err error
	}
	r1Ch := make(chan resultado, 1)
	go func() {
		p, err := almacen.abrirOCompartir(t.Context(), clave, func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
			aperturas.Add(1)
			close(empezado)
			<-seguir
			_, recursos, repo := abrirDriveCompartidoDePrueba(t, b)
			return recursos, repo, nil
		}, nil)
		r1Ch <- resultado{p: p, err: err}
	}()

	<-empezado
	if !almacen.enCursoPara(clave) {
		t.Fatal("enCursoPara no reportó la apertura en vuelo")
	}

	r2Ch := make(chan resultado, 1)
	go func() {
		p, err := almacen.abrirOCompartir(t.Context(), clave, func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
			aperturas.Add(1)
			return nil, nil, errors.New("no debía abrirse dos veces")
		}, func() {
			sobranteCerrada.Store(true)
		})
		r2Ch <- resultado{p: p, err: err}
	}()

	r3Ch := make(chan *PrestamoDriveCompartido, 1)
	go func() {
		p, _ := almacen.esperar(t.Context(), clave)
		r3Ch <- p
	}()

	// Dar un instante para que el seguidor y esperar se enganchen al vuelo antes de soltarlo.
	deadline := time.Now().Add(2 * time.Second)
	for !sobranteCerrada.Load() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !sobranteCerrada.Load() {
		t.Fatal("el seguidor no cerró su bóveda sobrante")
	}

	close(seguir)
	r1 := <-r1Ch
	r2 := <-r2Ch
	p3 := <-r3Ch
	if r1.err != nil || r2.err != nil || p3 == nil {
		t.Fatalf("falló el singleflight: r1=%v r2=%v p3=%v", r1.err, r2.err, p3)
	}
	defer r1.p.Close()
	defer r2.p.Close()
	defer p3.Close()

	if aperturas.Load() != 1 {
		t.Fatalf("quería 1 apertura real, tuvo %d", aperturas.Load())
	}
	if r1.p.DriveRepository() != r2.p.DriveRepository() || r1.p.DriveRepository() != p3.DriveRepository() {
		t.Fatal("los llamantes concurrentes recibieron repositorios distintos")
	}
}

// Salir o cambiar de cuenta expulsa la entrada del pool y borra las claves al instante;
// una segunda cuenta en la misma sesión nunca hereda la bóveda de la anterior.
func TestAlmacenDriveCompartidoInvalidaAlSalirOCambiarCuenta(t *testing.T) {
	bAlice := nuevoBancoDriveBoveda(t)
	almacen := nuevoAlmacenDriveCompartido()
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	alice := session.SnapshotIdentity()
	claveAlice := claveDriveCompartido{session: session, owner: alice, driveURL: "https://drive.example.test"}

	var vaultAlice *pqvault.Vault
	pAlice, err := almacen.abrirOCompartir(t.Context(), claveAlice, func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
		v, recursos, repo := abrirDriveCompartidoDePrueba(t, bAlice)
		vaultAlice = v
		return recursos, repo, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pAlice.Close()

	// Simular logout (`sesion.Estado{}` sin Dentro()): borrado inmediato de claves.
	almacen.invalidarSesion(session, sesion.Estado{}, auth.IdentitySnapshot{})
	if !vaultAlice.Closed() {
		t.Fatal("al salir no se borraron las claves de la bóveda compartida")
	}
	if err := pAlice.Check(t.Context()); !errors.Is(err, pqvault.ErrClosed) {
		t.Fatalf("el préstamo siguió válido tras salir: %v", err)
	}
	if _, ok := almacen.tomar(claveAlice); ok {
		t.Fatal("la entrada siguió disponible tras salir")
	}

	// Reabrir para alice y luego abrir para otra identidad en el mismo *auth.Session:
	// la de alice queda expulsada y cerrada de inmediato.
	var vaultAlice2 *pqvault.Vault
	pAlice2, err := almacen.abrirOCompartir(t.Context(), claveAlice, func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
		v, recursos, repo := abrirDriveCompartidoDePrueba(t, bAlice)
		vaultAlice2 = v
		return recursos, repo, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pAlice2.Close()

	bob := auth.IdentitySnapshot{Issuer: alice.Issuer, Client: alice.Client, Subject: "bob", Organization: alice.Organization}
	claveBob := claveDriveCompartido{session: session, owner: bob, driveURL: "https://drive.example.test"}
	pBob, err := almacen.abrirOCompartir(t.Context(), claveBob, func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
		_, recursos, repo := abrirDriveCompartidoDePrueba(t, bAlice)
		return recursos, repo, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pBob.Close()

	if !vaultAlice2.Closed() {
		t.Fatal("abrir la bóveda de otra cuenta en la misma sesión no cerró la de la anterior")
	}
	if _, ok := almacen.tomar(claveAlice); ok {
		t.Fatal("la cuenta anterior siguió en el pool tras cambiar de cuenta")
	}
}

// InvalidarDriveCompartido (usado antes de Vaciar/Reset) expulsa la entrada viva y cancela
// cualquier apertura en curso, sin dejar claves abiertas.
func TestAlmacenDriveCompartidoInvalidarParaVaciar(t *testing.T) {
	b := nuevoBancoDriveBoveda(t)
	almacen := nuevoAlmacenDriveCompartido()
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	owner := session.SnapshotIdentity()
	clave := claveDriveCompartido{session: session, owner: owner, driveURL: "https://drive.example.test"}

	var vault *pqvault.Vault
	p, err := almacen.abrirOCompartir(t.Context(), clave, func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
		v, recursos, repo := abrirDriveCompartidoDePrueba(t, b)
		vault = v
		return recursos, repo, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	almacen.invalidar(clave)
	if !vault.Closed() {
		t.Fatal("invalidar no borró las claves al instante")
	}
	if _, ok := almacen.tomar(clave); ok {
		t.Fatal("invalidar no expulsó la entrada del pool")
	}

	// También cancela una apertura en curso.
	empezado := make(chan struct{})
	cancelado := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		_, err := almacen.abrirOCompartir(t.Context(), clave, func(poolLife context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
			close(empezado)
			<-poolLife.Done()
			close(cancelado)
			return nil, nil, poolLife.Err()
		}, nil)
		errCh <- err
	}()
	<-empezado
	almacen.invalidar(clave)
	<-cancelado
	if err := <-errCh; err == nil {
		t.Fatal("la apertura en curso debía fallar al invalidarse")
	}
}

// Dos secciones (anfitrionDrive) sobre el mismo pool compartido: la primera abre la puerta
// y publica el repositorio; la segunda se monta al instante sin abrir puerta y comparte el
// mismo *privateDrive.Repository. Cerrar la primera mantiene viva la segunda.
func TestAnfitrionDriveReutilizaBovedaCompartidaSinAbrirPuerta(t *testing.T) {
	b1 := nuevoBancoAnfitrionDrive(t)
	b2 := nuevoBancoAnfitrionDrive(t)
	almacen := nuevoAlmacenDriveCompartido()
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	claveDe := func(owner auth.IdentitySnapshot) claveDriveCompartido {
		return claveDriveCompartido{session: session, owner: owner, driveURL: "https://drive.example.test"}
	}

	var vaultCompartida *pqvault.Vault
	var mu sync.Mutex
	var reposMontados []*privateDrive.Repository
	compartidoDe := func(b *bancoAnfitrionDrive) *soporteDriveCompartido {
		return &soporteDriveCompartido{
			tomar: func(owner auth.IdentitySnapshot) (*PrestamoDriveCompartido, bool) {
				return almacen.tomar(claveDe(owner))
			},
			enCurso: func(owner auth.IdentitySnapshot) bool {
				return almacen.enCursoPara(claveDe(owner))
			},
			esperar: func(ctx context.Context, owner auth.IdentitySnapshot) (*PrestamoDriveCompartido, bool) {
				return almacen.esperar(ctx, claveDe(owner))
			},
			abrir: func(ctx context.Context, owner auth.IdentitySnapshot, vault *pqvault.Vault) (*PrestamoDriveCompartido, error) {
				return almacen.abrirOCompartir(ctx, claveDe(owner), func(context.Context) (*RecursosBoveda, *PreparedDriveRepository, error) {
					recursos, repo, err := AbrirDriveBoveda(b.banco.ctx, b.banco.fabrica, "https://drive.example.test", vault)
					if err != nil {
						return nil, nil, err
					}
					vaultCompartida = vault
					return recursos, repo, nil
				}, vault.Close)
			},
			invalidar: func(owner auth.IdentitySnapshot) {
				almacen.invalidar(claveDe(owner))
			},
		}
	}
	b1.host.compartido = compartidoDe(b1)
	b2.host.compartido = compartidoDe(b2)
	for _, b := range []*bancoAnfitrionDrive{b1, b2} {
		origMontar := b.host.montar
		b.host.montar = func(ctx context.Context, c Cuenta, r *privateDrive.Repository) (ApplicationView, error) {
			mu.Lock()
			reposMontados = append(reposMontados, r)
			mu.Unlock()
			return origMontar(ctx, c, r)
		}
	}

	// Sección 1 abre la puerta y entrega la bóveda al pool compartido.
	b1.host.adoptar()
	if len(b1.puertas) != 1 {
		t.Fatalf("sección 1 debía abrir 1 puerta, abrió %d", len(b1.puertas))
	}
	b1.puertas[0].lista(b1.puertas[0].vida, b1.banco.abrirBoveda(t))
	b1.esperar()
	if b1.montajes != 1 {
		t.Fatalf("sección 1 no se montó: %d", b1.montajes)
	}

	// Sección 2 arranca: toma el préstamo al instante y se monta sin abrir PuertaBoveda.
	b2.host.adoptar()
	if len(b2.puertas) != 0 {
		t.Fatalf("sección 2 no debía abrir puerta, abrió %d", len(b2.puertas))
	}
	if b2.montajes != 1 {
		t.Fatalf("sección 2 no se montó al reutilizar el préstamo: %d", b2.montajes)
	}
	if len(reposMontados) != 2 || reposMontados[0] == nil || reposMontados[0] != reposMontados[1] {
		t.Fatal("las dos secciones no montaron el mismo *privateDrive.Repository")
	}

	// Cerrar la sección 1 NO cierra la bóveda compartida ni invalida la sección 2.
	b1.host.cerrar()
	if vaultCompartida == nil || vaultCompartida.Closed() {
		t.Fatal("cerrar sección 1 cerró la bóveda compartida con sección 2 montada")
	}
	if err := b2.host.prestamo.Check(t.Context()); err != nil {
		t.Fatalf("sección 2 perdió su préstamo al cerrar sección 1: %v", err)
	}

	// Cerrar la sección 2 suelta el último préstamo y cierra la bóveda.
	b2.host.cerrar()
	deadline := time.Now().Add(2 * time.Second)
	for !vaultCompartida.Closed() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !vaultCompartida.Closed() {
		t.Fatal("al cerrar todas las secciones la bóveda compartida quedó abierta")
	}
}
