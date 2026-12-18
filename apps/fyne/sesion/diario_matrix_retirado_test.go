// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// DescartarDiarioMatrix borra lo de Matrix de ese producto y esa cuenta, en el diario
// de siempre y en el de cada app, y nada más: ni el diario de la bóveda, ni otro
// producto, ni otra cuenta, ni las cachés de Notes del mismo directorio. Con Mail o
// Rooms, que siguen en Matrix, se niega.
//
// VISTO EN ROJO (2026-12-06), cada parte con su inversión: sin negarse con Mail,
// «descartó el diario de Matrix de mail <nil>»; sin recorrer los directorios, «no borró
// el diario de Matrix de Drive 3».
func TestDescartarDiarioMatrixSoloBorraLoDeMatrixDeEseProductoYCuenta(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	base, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	legado, err := Almacen()
	if err != nil {
		t.Fatal(err)
	}
	escribir := func(journal *offline.Store, owner, namespace string) {
		t.Helper()
		if err := journal.Write(owner, namespace, "pendiente", owner); err != nil {
			t.Fatal(err)
		}
	}
	abrir := func(dir string) *offline.Store {
		t.Helper()
		journal, err := offline.OpenWithSecrets(filepath.Join(base, "private-work", dir), new(authtest.Secrets))
		if err != nil {
			t.Fatal(err)
		}
		return journal
	}
	fotos, boveda := abrir(filepath.Join("photos", "offline")), abrir(filepath.Join("drive", "pq-vault"))
	escribir(legado, duenoAnaDrive, storage.PendingUploadsNamespace)
	escribir(legado, duenoAnaDrive, storage.PrivateStagingNamespaces("drive")[0])
	escribir(legado, "acme\x00ana\x00notes", storage.PendingUploadsNamespace)
	escribir(legado, "acme\x00ana\x00mail", storage.PendingUploadsNamespace)
	escribir(legado, "acme\x00bea\x00drive", storage.PendingUploadsNamespace)
	escribir(legado, "ana/acme", notas.EspacioCapturas)
	escribir(fotos, duenoAnaDrive, storage.PendingUploadsNamespace)
	escribir(boveda, duenoAnaDrive, storage.PendingUploadsNamespace)

	ana := suite.Sesion.SnapshotIdentity()
	for _, product := range []string{"mail", "rooms", "nada"} {
		if err := suite.DescartarDiarioMatrix(t.Context(), ana, product); !errors.Is(err, auth.ErrTrabajoSesion) {
			t.Fatal("descartó el diario de Matrix de", product, err)
		}
	}
	if err := suite.DescartarDiarioMatrix(t.Context(), auth.IdentitySnapshot{Subject: "ana"}, "drive"); !errors.Is(err, auth.ErrTrabajoSesion) {
		t.Fatal("descartó sin organización", err)
	}
	if err := suite.DescartarDiarioMatrix(t.Context(), ana, "drive"); err != nil {
		t.Fatal(err)
	}

	cuenta := func(journal *offline.Store, owner string, namespaces ...string) int {
		t.Helper()
		n, err := journal.CountOwner(owner, namespaces...)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := cuenta(legado, duenoAnaDrive, espaciosDiarioPrivado("drive")...) + cuenta(fotos, duenoAnaDrive, espaciosDiarioPrivado("drive")...); n != 0 {
		t.Fatal("no borró el diario de Matrix de Drive", n)
	}
	if cuenta(boveda, duenoAnaDrive, storage.PendingUploadsNamespace) != 1 {
		t.Fatal("borró el diario de la bóveda")
	}
	if cuenta(legado, "acme\x00ana\x00notes", storage.PendingUploadsNamespace) != 1 || cuenta(legado, "acme\x00ana\x00mail", storage.PendingUploadsNamespace) != 1 {
		t.Fatal("borró el diario de Matrix de otro producto")
	}
	if cuenta(legado, "acme\x00bea\x00drive", storage.PendingUploadsNamespace) != 1 {
		t.Fatal("borró el diario de Matrix de otra cuenta")
	}
	if cuenta(legado, "ana/acme", notas.EspacioCapturas) != 1 {
		t.Fatal("borró las capturas de Notes")
	}
}

// En Android, el intermediario de la sesión pregunta a cada app cuánto le queda en su
// diario, que es el de Matrix. Lo de un producto que ya no lo usa no está pendiente,
// como en pendientesPrivados; Desechar lo sigue borrando. Mail cuenta como siempre.
//
// VISTO EN ROJO (2026-12-06) sin la excepción en contarAmbitoPrivadoUID: «el diario de
// Matrix de Drive sigue contando para el intermediario 1 <nil>».
func TestElIntermediarioNoCuentaElDiarioMatrixRetirado(t *testing.T) {
	_, work, _ := privateSuiteFixture(t)
	for _, owner := range []string{duenoAnaDrive, "acme\x00ana\x00mail"} {
		if err := work.journal.Write(owner, storage.PendingUploadsNamespace, "pendiente", "x"); err != nil {
			t.Fatal(err)
		}
	}
	metadata := metadatosPrivadosUID()
	// Avise o no el intermediario de la bóveda (D10), el diario de Matrix cuenta igual.
	for _, avisado := range []bool{false, true} {
		if n, err := metadata.Contar(anaDrive, avisado); err != nil || n != 0 {
			t.Fatal("el diario de Matrix de Drive sigue contando para el intermediario", avisado, n, err)
		}
		if n, err := metadata.Contar(storage.Scope{Tenant: "acme", Subject: "ana", Product: "mail"}, avisado); err != nil || n != 1 {
			t.Fatal("el de Mail dejó de contar", avisado, n, err)
		}
	}
	if err := metadata.Desechar(t.Context(), anaDrive, false); err != nil {
		t.Fatal(err)
	}
	if n, err := work.journal.CountOwner(duenoAnaDrive, storage.PendingUploadsNamespace); err != nil || n != 0 {
		t.Fatal("desechar no borró el diario de Matrix de Drive", n, err)
	}
}

// suiteLegada es una sesión de «ana» en acme sin identidad de sesión (sin emisor ni
// cliente): su salida va por la rama sin testigo compartido, la de salirClasico.
func suiteLegada(t *testing.T) *Suite {
	t.Helper()
	return suiteLegadaEn(t, "acme")
}

// suiteLegadaEn es suiteLegada con «ana» en la organización `org`; "" es una cuenta
// sin organización.
func suiteLegadaEn(t *testing.T, org string) *Suite {
	t.Helper()
	aparte(t)
	a := test.NewApp()
	t.Cleanup(a.Quit)
	s := Abrir(a, "sytue.eu")
	s.almacen = s.oidc.Almacen()
	tokens := auth.Tokens{Access: "synthetic-access", Subject: "ana", Organizacion: org, Expiry: time.Now().Add(time.Hour)}
	if err := s.almacen.Guardar(tokens); err != nil {
		t.Fatal(err)
	}
	s.Sesion = auth.NewSession(tokens, nil, s.almacen.Guardar)
	if s.Sesion.SnapshotIdentity().IdentidadSesion() != "" {
		t.Fatal("la sesión de prueba tiene identidad de sesión: no saldría por la rama legada")
	}
	return s
}

// diarioLegado escribe un pendiente de cada dueño en el diario de Matrix de siempre
// y devuelve cómo contarlo.
func diarioLegado(t *testing.T, owners ...string) func(owner string) int {
	t.Helper()
	legado, err := Almacen()
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range owners {
		if err := legado.Write(owner, storage.PendingUploadsNamespace, "pendiente", owner); err != nil {
			t.Fatal(err)
		}
	}
	return func(owner string) int {
		t.Helper()
		n, err := legado.CountOwner(owner, storage.PendingUploadsNamespace)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
}

// La salida sin testigo compartido dice lo mismo que la protegida. Lo que ana dejó en
// el diario de Matrix de Drive no se enviará nunca: no la retiene y se borra al salir.
// Lo de Mail, que sigue en Matrix, sí la retiene; y con el descarte explícito sale y
// se borra también. Lo de otra cuenta ni la retiene ni se borra.
//
// VISTO EN ROJO (2026-12-06), contando como antes (contarAlmacenPrivado, todo y de
// todos): «lo de Matrix de Drive retuvo la salida sesion: private work must finish or
// be explicitly discarded before logout»; y contando aunque se descarte, «el descarte
// no sacó a ana con Mail pendiente sesion: private work must finish or be explicitly
// discarded before logout».
func TestLaSalidaLegadaSueltaMatrixRetiradoYDescartaConPermiso(t *testing.T) {
	const anaMail, beaMail, beaDrive = "acme\x00ana\x00mail", "acme\x00bea\x00mail", "acme\x00bea\x00drive"

	t.Run("lo de Drive en Matrix no retiene y se borra", func(t *testing.T) {
		s := suiteLegada(t)
		cuenta := diarioLegado(t, duenoAnaDrive, beaDrive, beaMail)
		if err := s.SalirConError(); err != nil {
			t.Fatal("lo de Matrix de Drive retuvo la salida", err)
		}
		if s.Sesion.Subject() != "" {
			t.Fatal("ana sigue dentro")
		}
		if cuenta(duenoAnaDrive) != 0 {
			t.Fatal("lo de Matrix de Drive de ana se quedó en el dispositivo")
		}
		if cuenta(beaDrive) != 1 || cuenta(beaMail) != 1 {
			t.Fatal("la salida de ana borró lo de bea")
		}
	})

	t.Run("lo de Mail retiene sin descarte", func(t *testing.T) {
		s := suiteLegada(t)
		cuenta := diarioLegado(t, anaMail)
		if err := s.SalirConError(); !errors.Is(err, ErrTrabajoPendiente) {
			t.Fatal("lo pendiente de Mail no retuvo la salida", err)
		}
		if s.Sesion.Subject() != "ana" || cuenta(anaMail) != 1 {
			t.Fatal("retener la salida cerró la sesión o borró lo de Mail")
		}
	})

	t.Run("con descarte sale y borra lo de ana", func(t *testing.T) {
		s := suiteLegada(t)
		cuenta := diarioLegado(t, anaMail, duenoAnaDrive, beaMail)
		if err := s.SalirDescartando(t.Context()); err != nil {
			t.Fatal("el descarte no sacó a ana con Mail pendiente", err)
		}
		if s.Sesion.Subject() != "" || cuenta(anaMail) != 0 || cuenta(duenoAnaDrive) != 0 {
			t.Fatal("el descarte no borró lo de ana")
		}
		if cuenta(beaMail) != 1 {
			t.Fatal("el descarte de ana borró lo de bea")
		}
	})

	// Como checkPending en la protegida: el descarte también cuenta antes de cerrar,
	// aunque no le importe cuánto. Un diario que no se puede leer (o una reubicación
	// a medias, offline.ErrPendingJournal) no se descarta a ciegas, y se dice ANTES de
	// borrar los tokens: después, la sesión estaría cerrada con lo suyo aún en disco.
	//
	// VISTO EN ROJO (2026-12-06), con el descarte sin contar: «sin poder contar, el
	// descarte cerró la sesión antes de fallar».
	t.Run("con descarte, sin poder contar, no sale", func(t *testing.T) {
		s := suiteLegada(t)
		dir, err := directorioAlmacenAplicacion("mail")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir, []byte("no es un diario"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := s.SalirDescartando(t.Context()); err == nil {
			t.Fatal("el descarte salió sin poder contar lo que borraba")
		}
		if s.Sesion.Subject() != "ana" {
			t.Fatal("sin poder contar, el descarte cerró la sesión antes de fallar")
		}
	})
}

// La salida capturada sin testigo (salirLegadoAutorizado) descarta lo de la cuenta
// que se capturó, aunque la sesión en memoria ya no la tenga (un guardado fallido la
// vacía a propósito y se puede reintentar).
//
// VISTO EN ROJO (2026-12-06), con salirLegadoAutorizado mirando la cuenta de la
// sesión en memoria en vez de la capturada: sin cuenta, contaba lo de todos y no
// salía, «sesion: private work must finish or be explicitly discarded before
// logout».
func TestLaSalidaLegadaCapturadaDescartaLoDeLaCuentaCapturada(t *testing.T) {
	const anaMail = "acme\x00ana\x00mail"
	s := suiteLegada(t)
	cuenta := diarioLegado(t, anaMail)
	ana := s.Sesion.SnapshotIdentity()
	s.Sesion.Sincronizar(auth.Tokens{})
	if err := s.salirLegadoAutorizado(t.Context(), true, ana, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if n := cuenta(anaMail); n != 0 {
		t.Fatal("el descarte capturado no borró lo de ana", n)
	}
}

// En iOS sin App Group (un build sin la autorización del grupo) no hay trabajo
// compartido, y la salida va por la rama legada como en Android sin intermediario. Sus
// diarios son los de esta app, como allí: sin poder enumerar los de otras apps, que
// tampoco escribe nadie sin el grupo, la salida no puede fallar siempre. Con lo de Mail
// pendiente retiene, y descartando sale.
//
// VISTO EN ROJO (2026-12-06): sin App Group no sale ni descartando sesion: private work must finish or be explicitly discarded before logout
// ajustes: shared private session work requires the native session broker or app group
func TestLaSalidaLegadaSinAppGroupSale(t *testing.T) {
	const anaMail = "acme\x00ana\x00mail"
	previous := estadoTrabajoCompartido
	estadoTrabajoCompartido = func() (bool, error) { return false, nil }
	t.Cleanup(func() { estadoTrabajoCompartido = previous })

	s := suiteLegada(t)
	cuenta := diarioLegado(t, anaMail, duenoAnaDrive)
	if err := s.SalirConError(); !errors.Is(err, ErrTrabajoPendiente) || s.Sesion.Subject() != "ana" {
		t.Fatal("lo pendiente de Mail no retuvo la salida", err)
	}
	if err := s.SalirDescartando(t.Context()); err != nil {
		t.Fatal("sin App Group no sale ni descartando", err)
	}
	if s.Sesion.Subject() != "" || cuenta(anaMail) != 0 || cuenta(duenoAnaDrive) != 0 {
		t.Fatal("el descarte sin App Group no borró lo de ana")
	}
}

// Una cuenta sin organización (o una sesión sin persona) sale, también sin descartar, y
// su salida no cuenta ni borra lo de las demás cuentas del equipo (decisión del dueño,
// 2026-12-07). Sin organización ningún diario privado puede ser suyo, porque
// storage.Scope.Valid exige las dos; antes contaba los de todos y bastaba un correo en
// cola de bea para que ana no pudiera cerrar sesión ni descartando.
//
// VISTO EN ROJO (2026-12-07), contando como antes (todo y de todos sin persona u
// organización), con «sesion: private work must finish or be explicitly discarded
// before logout» en los tres: «sin organización, el correo de bea retuvo la salida de
// ana», «sin organización, ana no sale ni descartando» y «sin persona, el correo de bea
// retuvo la salida».
func TestLaSalidaSinOrganizacionNoCuentaLoDeOtrasCuentas(t *testing.T) {
	const beaMail = "acme\x00bea\x00mail"

	t.Run("sale sin descartar", func(t *testing.T) {
		s := suiteLegadaEn(t, "")
		cuenta := diarioLegado(t, beaMail)
		if err := s.SalirConError(); err != nil {
			t.Fatal("sin organización, el correo de bea retuvo la salida de ana", err)
		}
		if s.Sesion.Subject() != "" {
			t.Fatal("ana sigue dentro")
		}
		if cuenta(beaMail) != 1 {
			t.Fatal("la salida de ana borró el correo de bea")
		}
	})

	t.Run("sale descartando sin borrar lo de bea", func(t *testing.T) {
		s := suiteLegadaEn(t, "")
		cuenta := diarioLegado(t, beaMail)
		if err := s.SalirDescartando(t.Context()); err != nil {
			t.Fatal("sin organización, ana no sale ni descartando", err)
		}
		if s.Sesion.Subject() != "" || cuenta(beaMail) != 1 {
			t.Fatal("el descarte de ana no la sacó o borró el correo de bea")
		}
	})

	// Como con organización: un diario que no se puede leer no se descarta a ciegas, y
	// se dice antes de cerrar.
	//
	// VISTO EN ROJO (2026-12-07), saliendo sin contar también sin organización (la rama
	// de dueño solo con las dos): «sin poder contar, ana sin organización salió
	// descartando».
	t.Run("sin poder contar no sale descartando", func(t *testing.T) {
		s := suiteLegadaEn(t, "")
		dir, err := directorioAlmacenAplicacion("mail")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir, []byte("no es un diario"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := s.SalirDescartando(t.Context()); err == nil || s.Sesion.Subject() != "ana" {
			t.Fatal("sin poder contar, ana sin organización salió descartando", err)
		}
	})

	// Sin persona (falló el guardado y la memoria se vació) no hay nada que pueda ser
	// suyo: sale sin contar, y lo duradero de las demás cuentas se queda.
	t.Run("sin persona sale", func(t *testing.T) {
		s := suiteLegada(t)
		cuenta := diarioLegado(t, beaMail)
		s.Sesion.Sincronizar(auth.Tokens{})
		if err := s.SalirConError(); err != nil {
			t.Fatal("sin persona, el correo de bea retuvo la salida", err)
		}
		if cuenta(beaMail) != 1 {
			t.Fatal("la salida sin persona borró el correo de bea")
		}
	})
}

// reubicarAlmacenLegado deja el almacén de siempre (la caché y las capturas de
// Notepads) reubicado en el de la app de Notes y adoptado por la sesión, como lo deja
// almacenPrivadoAplicacion en Apple, con una captura de cada dueño escrita antes de
// mover. Devuelve cómo contar las capturas de un dueño en el destino.
func reubicarAlmacenLegado(t *testing.T, s *Suite, owners ...string) func(owner string) int {
	t.Helper()
	legado, err := Almacen()
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range owners {
		if err := legado.Write(owner, notas.EspacioCapturas, "captura", owner); err != nil {
			t.Fatal(err)
		}
	}
	source, err := directorioAlmacen()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(source, 0o700) })
	target, err := directorioAlmacenAplicacion("notes")
	if err != nil {
		t.Fatal(err)
	}
	journal, err := offline.RelocateJournalContext(t.Context(), source, target, func(context.Context) (func(), error) { return func() {}, nil })
	if err != nil {
		t.Fatal(err)
	}
	s.cacheAlmacen.Store(&almacenCache{store: journal, dir: target, source: source})
	return func(owner string) int {
		t.Helper()
		n, err := offline.CountDirectoryOwner(target, owner, notas.EspacioCapturas)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
}

// Las capturas de Notepads de una cuenta sin organización tienen dueño propio
// (`ana/`, como las escribe dueñoNotas): el diálogo de salir cuenta solo esas, y el
// descarte borra solo esas. Las de bea en acme no son de ana.
//
// VISTO EN ROJO (2026-12-07), contando como antes (todas sin organización): «el
// diálogo cuenta las capturas de bea 2 <nil>».
func TestSinOrganizacionCuentaYDescartaSoloSusCapturas(t *testing.T) {
	s := suiteLegadaEn(t, "")
	cuenta := reubicarAlmacenLegado(t, s, "ana/", "bea/acme")
	if n, err := s.PendientesSalida(); err != nil || n != 1 {
		t.Fatal("el diálogo cuenta las capturas de bea", n, err)
	}
	if err := s.SalirDescartando(t.Context()); err != nil {
		t.Fatal(err)
	}
	if cuenta("ana/") != 0 {
		t.Fatal("el descarte de ana dejó sus capturas en el dispositivo")
	}
	if cuenta("bea/acme") != 1 {
		t.Fatal("el descarte de ana borró las capturas de bea")
	}
}

// La salida capturada sin testigo cuenta las capturas de Notepads como su diálogo
// (pendientesLegados): si el diálogo ve 0 y cierra sin preguntar, la salida no puede
// fallar por lo de otra cuenta, porque el aviso de ese fallo solo ofrece Reintentar.
//
// VISTO EN ROJO (2026-12-07), contando con contarAlmacenCon (todo el almacén de
// siempre, de todos): «la salida capturada retuvo por las capturas de bea sesion:
// private work must finish or be explicitly discarded before logout».
func TestLaSalidaLegadaCapturadaCuentaComoElDialogo(t *testing.T) {
	s := suiteLegada(t)
	reubicarAlmacenLegado(t, s, "bea/acme")
	if n, err := s.PendientesSalida(); err != nil || n != 0 {
		t.Fatal("el diálogo cuenta lo de bea", n, err)
	}
	ana := s.Sesion.SnapshotIdentity()
	if err := s.salirLegadoAutorizado(t.Context(), false, ana, func() error { return nil }); err != nil {
		t.Fatal("la salida capturada retuvo por las capturas de bea", err)
	}
}
