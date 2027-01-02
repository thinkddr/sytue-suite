// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

var anaDrive = storage.Scope{Tenant: "acme", Subject: "ana", Product: "drive"}

const duenoAnaDrive = "acme\x00ana\x00drive"

// El diario de la bóveda es otro directorio que el de Matrix: lo que se escribe
// en uno no aparece en el otro, aunque use el mismo espacio de nombres.
func TestVaultJournalIsSeparateFromMatrixJournal(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	suite.app = consentApp{App: suite.app, metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": "sytue-drive"}}}
	witness, err := suite.TestigoTrabajo(t.Context(), anaDrive)
	if err != nil {
		t.Fatal(err)
	}
	vault, err := suite.DiarioBoveda(t.Context(), "drive", witness)
	if err != nil {
		t.Fatal(err)
	}
	if err := vault.Write(duenoAnaDrive, storage.PendingUploadsNamespace, "job_boveda", "boveda"); err != nil {
		t.Fatal(err)
	}
	matrix, err := Almacen()
	if err != nil {
		t.Fatal(err)
	}
	if found, err := matrix.Read(duenoAnaDrive, storage.PendingUploadsNamespace, "job_boveda", new(string)); err != nil || found {
		t.Fatal("la intención de la bóveda apareció en el diario de Matrix", found, err)
	}
	if err := matrix.Write(duenoAnaDrive, storage.PendingUploadsNamespace, "job_matrix", "matrix"); err != nil {
		t.Fatal(err)
	}
	ana := suite.Sesion.SnapshotIdentity()
	if n, err := suite.PendientesPrivadosDe(t.Context(), ana, "drive", true); err != nil || n != 1 {
		t.Fatal("la bóveda cuenta solo lo suyo", n, err)
	}
	if n, err := suite.PendientesPrivadosDe(t.Context(), ana, "drive", false); err != nil || n != 1 {
		t.Fatal("Matrix cuenta solo lo suyo", n, err)
	}
	if found, err := vault.Read(duenoAnaDrive, storage.PendingUploadsNamespace, "job_matrix", new(string)); err != nil || found {
		t.Fatal("la intención de Matrix apareció en el diario de la bóveda", found, err)
	}

	// Drive no guarda el trabajo de otro producto que no consume.
	if _, err := suite.DiarioBoveda(t.Context(), "contacts", witness); err == nil {
		t.Fatal("drive abrió el diario de la bóveda de contacts")
	}
}

// Un testigo de otra sesión no abre el diario.
func TestVaultJournalRequiresCurrentWitness(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	suite.app = consentApp{App: suite.app, metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": "sytue-drive"}}}
	if _, err := suite.DiarioBoveda(t.Context(), "drive", auth.TestigoTrabajo{}); err == nil {
		t.Fatal("sin testigo válido no hay diario")
	}
}

// Salir: el trabajo pendiente de la bóveda bloquea la salida como el de Matrix, y
// el descarte explícito lo borra solo para la cuenta que sale.
func TestVaultJournalBlocksLogoutAndIsWipedByDiscard(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	base, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	dirs := map[string]string{}
	for _, app := range []string{"drive", "photos"} {
		dirs[app] = filepath.Join(base, "private-work", app, "pq-vault")
		journal, err := offline.OpenWithSecrets(dirs[app], new(authtest.Secrets))
		if err != nil {
			t.Fatal(err)
		}
		for _, subject := range []string{"ana", "bea"} {
			if err := journal.Write("acme\x00"+subject+"\x00drive", storage.PendingUploadsNamespace, "job", subject); err != nil {
				t.Fatal(err)
			}
		}
		// Lo que no es trabajo duradero se va con cualquier salida.
		if err := journal.Write("acme\x00bea\x00drive", "volatil-v1", "x", "x"); err != nil {
			t.Fatal(err)
		}
	}
	if count, err := suite.PendientesSalida(); err != nil || count != 2 {
		t.Fatal("la salida no vio el trabajo de la bóveda", count, err)
	}
	if err := suite.SalirConError(); !errors.Is(err, ErrTrabajoPendiente) {
		t.Fatal("se salió con subidas de la bóveda pendientes", err)
	}
	if err := suite.SalirDescartando(t.Context()); err != nil {
		t.Fatal(err)
	}
	for app, dir := range dirs {
		if count, err := offline.CountDirectoryOwner(dir, duenoAnaDrive, storage.PendingUploadsNamespace); err != nil || count != 0 {
			t.Fatal("el descarte no borró el diario de la bóveda", app, count, err)
		}
		if count, err := offline.CountDirectoryOwner(dir, "acme\x00bea\x00drive", storage.PendingUploadsNamespace); err != nil || count != 1 {
			t.Fatal("el descarte borró el trabajo de otra cuenta", app, count, err)
		}
		if count, err := offline.CountDirectory(dir, "volatil-v1"); err != nil || count != 0 {
			t.Fatal("la salida no limpió lo efímero del diario de la bóveda", app, count, err)
		}
	}
}

// Lo recordado de las bóvedas (ADR 0098) no es trabajo de nadie: ni se cuenta ni retiene
// la salida, y se va entero con ella, el de todas las cuentas y sin ninguna clave.
func TestSalirBorraLoRecordadoDeLasBovedas(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	dir := DirectorioEspejoBoveda()
	if dir == "" {
		t.Fatal("no hay carpeta para lo recordado")
	}
	espejo, err := offline.OpenDerivedContext(t.Context(), dir, func(string) ([]byte, error) { return bytes.Repeat([]byte{3}, 32), nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, subject := range []string{"ana", "bea"} {
		if err := espejo.Write("acme\x00"+subject+"\x00drive", "pq-vault-mirror-v1", "head", "x"); err != nil {
			t.Fatal(err)
		}
	}
	if count, err := suite.PendientesSalida(); err != nil || count != 0 {
		t.Fatal("lo recordado se contó como trabajo pendiente", count, err)
	}
	if err := suite.SalirConError(); err != nil {
		t.Fatal(err)
	}
	if count, err := offline.CountDirectory(dir, "pq-vault-mirror-v1"); err != nil || count != 0 {
		t.Fatal("la salida dejó lo recordado de las bóvedas", count, err)
	}
}

// Dentro de Sytue One (`conjunto`), las secciones Drive, Photos y CertiPDF usan su
// propio diario bajo `private-work/hub/pq-vault-<seccion>` para no chocar con los
// diarios de las apps sueltas (cuyo grupo privado del Keychain es distinto). El cierre
// de sesión cuenta y descarta también esos diarios.
func TestConjuntoVaultJournalIsIsolatedFromStandaloneApp(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	suite.app = consentApp{App: suite.app, metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": "sytue-one"}}}
	suite.ConSecciones(nil, "drive", "photos", "pdf")

	// Simula diarios ya sellados por las apps sueltas con otras claves de Keychain.
	base, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range []string{"drive", "photos", "pdf"} {
		standaloneDir := filepath.Join(base, "private-work", app, "pq-vault")
		st, err := offline.OpenWithSecrets(standaloneDir, new(authtest.Secrets))
		if err != nil {
			t.Fatal(err)
		}
		if err := st.Write(duenoAnaDrive, storage.PendingUploadsNamespace, "standalone-"+app, "x"); err != nil {
			t.Fatal(err)
		}
	}

	// Cada sección dentro de Sytue One abre su propio diario sin chocar con el de la app suelta.
	for _, sec := range []string{"drive", "photos", "pdf"} {
		secSuite := suite.Seccion(sec)
		witness, err := secSuite.TestigoTrabajo(t.Context(), anaDrive)
		if err != nil {
			t.Fatalf("testigo %s: %v", sec, err)
		}
		vault, err := secSuite.DiarioBoveda(t.Context(), "drive", witness)
		if err != nil {
			t.Fatalf("DiarioBoveda %s en conjunto falló: %v", sec, err)
		}
		if err := vault.Write(duenoAnaDrive, storage.PendingUploadsNamespace, "conjunto-"+sec, sec); err != nil {
			t.Fatal(err)
		}
	}

	// PendientesSalida ve los 3 de apps sueltas + los 3 del conjunto = 6.
	if count, err := suite.PendientesSalida(); err != nil || count != 6 {
		t.Fatalf("PendientesSalida = %d, %v; quiero 6", count, err)
	}
	if err := suite.SalirDescartando(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, sec := range []string{"drive", "photos", "pdf"} {
		cdir, err := directorioDiarioBovedaConjunto("hub", sec)
		if err != nil {
			t.Fatal(err)
		}
		if count, err := offline.CountDirectoryOwner(cdir, duenoAnaDrive, storage.PendingUploadsNamespace); err != nil || count != 0 {
			t.Fatalf("el descarte no vació el diario conjunto de %s: %d, %v", sec, count, err)
		}
	}
}

// En Android, el intermediario de la sesión pregunta a cada app cuánto le queda
// (metadatosPrivadosUID) y es la app quien borra lo suyo cuando se descarta: las demás
// no ven su carpeta. Contaba solo el diario de Matrix, así que las subidas pendientes de
// la bóveda de Photos, PDF, la ofimática, Mail o la app Drive no avisaban al salir desde
// otra app, y «Descartar» no las quitaba (D10). Cuenta y borra también los diarios de la
// bóveda de esta app, los sueltos y los de un conjunto, solo de esa cuenta y ese
// producto; lo que se guarda de paso no es una subida más, pero se borra con ella.
//
// Solo si el intermediario avisa de ello (`avisado`, ajustes.MetadatosTrabajoNativo):
// uno de v4.0.27 a v4.0.32 no avisa de Drive al salir, pero pone el aviso de descarte
// en todo registro con algo pendiente, y Photos borraba subidas de las que nadie había
// avisado. Sin aviso, la app cuenta y borra lo mismo que antes de D10.
//
// VISTO EN ROJO (2026-12-14), con el código de antes: «el intermediario no cuenta las
// subidas de la bóveda de Drive 0 <nil>»; contando la bóveda sin mirar el aviso: «se
// cuentan las subidas de la bóveda a un intermediario que no avisa de ellas 2 <nil>»;
// y borrándola sin mirarlo: «un descarte que no avisó de la bóveda borró sus subidas
// 0 <nil>».
func TestElIntermediarioCuentaYDescartaElDiarioDeLaBoveda(t *testing.T) {
	privateSuiteFixture(t)
	base, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	const anaMail, beaDrive = "acme\x00ana\x00mail", "acme\x00bea\x00drive"
	abrir := func(partes ...string) *offline.Store {
		t.Helper()
		journal, err := offline.OpenWithSecrets(filepath.Join(append([]string{base, "private-work"}, partes...)...), new(authtest.Secrets))
		if err != nil {
			t.Fatal(err)
		}
		return journal
	}
	escribir := func(journal *offline.Store, owner, namespace, id string) {
		t.Helper()
		if err := journal.Write(owner, namespace, id, "x"); err != nil {
			t.Fatal(err)
		}
	}
	// Photos suelta, y Docus dentro de Sytue One, con una subida de ana a Drive cada una.
	photos, docus, mail := abrir("photos", "pq-vault"), abrir("hub", "pq-vault-docs"), abrir("mail", "pq-vault")
	escribir(photos, duenoAnaDrive, storage.PendingUploadsNamespace, "foto")
	escribir(photos, duenoAnaDrive, storage.PrivateStagingNamespaces("drive")[0], "bloques-de-la-foto")
	escribir(docus, duenoAnaDrive, storage.PendingUploadsNamespace, "documento")
	escribir(photos, beaDrive, storage.PendingUploadsNamespace, "foto-de-bea")
	escribir(mail, anaMail, storage.MailOutboundNamespace, "correo-en-cola")

	metadata := metadatosPrivadosUID()
	anaCorreo := storage.Scope{Tenant: "acme", Subject: "ana", Product: "mail"}
	for _, ambito := range []storage.Scope{anaDrive, anaCorreo} {
		if n, err := metadata.Contar(ambito, false); err != nil || n != 0 {
			t.Fatal("se cuentan las subidas de la bóveda a un intermediario que no avisa de ellas", n, err)
		}
	}
	if n, err := metadata.Contar(anaDrive, true); err != nil || n != 2 {
		t.Fatal("el intermediario no cuenta las subidas de la bóveda de Drive", n, err)
	}
	if n, err := metadata.Contar(anaCorreo, true); err != nil || n != 1 {
		t.Fatal("el intermediario no cuenta el correo en cola de la bóveda de Mail", n, err)
	}
	if err := metadata.Desechar(t.Context(), anaDrive, false); err != nil {
		t.Fatal(err)
	}
	if n, err := metadata.Contar(anaDrive, true); err != nil || n != 2 {
		t.Fatal("un descarte que no avisó de la bóveda borró sus subidas", n, err)
	}
	if err := metadata.Desechar(t.Context(), anaDrive, true); err != nil {
		t.Fatal(err)
	}
	if n, err := metadata.Contar(anaDrive, true); err != nil || n != 0 {
		t.Fatal("desechar dejó subidas de la bóveda de Drive", n, err)
	}
	for _, journal := range []*offline.Store{photos, docus} {
		if n, err := journal.CountOwner(duenoAnaDrive, espaciosDiarioPrivado("drive")...); err != nil || n != 0 {
			t.Fatal("desechar dejó algo de ana en el diario de la bóveda", n, err)
		}
	}
	if n, err := photos.CountOwner(beaDrive, storage.PendingUploadsNamespace); err != nil || n != 1 {
		t.Fatal("desechar borró la subida de otra cuenta", n, err)
	}
	if n, err := metadata.Contar(anaCorreo, true); err != nil || n != 1 {
		t.Fatal("desechar Drive borró el correo en cola de Mail", n, err)
	}
}

// Solo abren diario de la bóveda los productos que el intermediario de Android cuenta
// (ProductoConDiarioBoveda). Uno que lo abriera sin estar en la lista escribiría subidas
// que, salido desde otra app, nadie avisaría ni borraría: se niega, y quien lo necesite
// tiene que añadirlo a la lista, que TestElIntermediarioCuentaLosMismosDiariosQueGo
// compara con la de Java.
//
// VISTO EN ROJO (2026-12-14), con el código de antes: «calendar abrió un diario de la
// bóveda que el intermediario no cuenta».
func TestSoloAbrenDiarioDeLaBovedaLosProductosQueSeCuentan(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	suite.app = consentApp{App: suite.app, metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": "sytue-calendar"}}}
	witness, err := suite.TestigoTrabajo(t.Context(), storage.Scope{Tenant: "acme", Subject: "ana", Product: "calendar"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := suite.DiarioBoveda(t.Context(), "calendar", witness); err == nil {
		t.Fatal("calendar abrió un diario de la bóveda que el intermediario no cuenta")
	}
	if _, err := suite.DiarioBoveda(t.Context(), "drive", witness); err != nil {
		t.Fatal("calendar ya no abre el Drive de la bóveda", err)
	}
}

// Una app solo abre el diario de la bóveda de su producto o el de Drive si lo consume
// (storage.NativeReturnApp). Si Photos, o el Hub sin sección, abriera el de Mail,
// escribiría en su carpeta trabajo de Mail que contarAmbitoPrivadoUID y
// descartarAmbitoPrivadoUID no miran (en esa carpeta solo buscan los productos de esa
// app, productosDeApp), así que no avisaría al salir desde otra app ni se borraría al
// descartar. La lista de productos con diario no lo frena, porque Mail está en ella: lo
// frena esta guarda, que se quedó sin prueba al añadir la lista.
//
// VISTO EN ROJO (2026-12-14), con la guarda anulada: «photos abrió el diario de la
// bóveda de mail».
func TestUnaConsumidoraNoAbreElDiarioDeLaBovedaDeOtroProducto(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	suite.app = consentApp{App: suite.app, metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": "sytue-photos"}}}
	for _, product := range []string{"mail", "drive"} {
		witness, err := suite.TestigoTrabajo(t.Context(), storage.Scope{Tenant: "acme", Subject: "ana", Product: product})
		if err != nil {
			t.Fatal(err)
		}
		_, err = suite.DiarioBoveda(t.Context(), product, witness)
		if product == "mail" && err == nil {
			t.Fatal("photos abrió el diario de la bóveda de mail")
		}
		if product == "drive" && err != nil {
			t.Fatal("photos ya no abre el Drive de la bóveda", err)
		}
	}
}

// El primer aviso de la vuelta OIDC ya debe poder abrir y registrar el diario.
// El driver de prueba despacha en el acto, sin depender de cuánto tarde Fyne.
func comprobarPrimeraEntradaBoveda(t *testing.T, s *Suite, producto string) {
	t.Helper()
	ctx := t.Context()
	var comprobado bool
	s.AlCambiar(func(e Estado) {
		if !e.Dentro() || comprobado {
			return
		}
		comprobado = true
		scope := storage.Scope{Tenant: "acme", Subject: "ada", Product: producto}
		testigo, err := s.TestigoTrabajo(ctx, scope)
		if err != nil {
			t.Errorf("%s: testigo del primer inicio: %v", producto, err)
			return
		}
		diario, err := s.DiarioBoveda(ctx, producto, testigo)
		if err != nil {
			t.Errorf("%s: diario del primer inicio: %v", producto, err)
			return
		}
		trabajo := &sessionPrivateWorkFixture{scope: scope, journal: diario}
		quitar, err := s.RegistrarTrabajoPrivado(trabajo, testigo)
		if err != nil {
			t.Errorf("%s: registro del primer inicio: %v", producto, err)
			return
		}
		defer quitar()
		soltar, err := s.ArrendamientoTrabajoPrivado(testigo, scope)(ctx)
		if err != nil {
			t.Errorf("%s: primer acceso privado: %v", producto, err)
			return
		}
		soltar()
	})
	if err := s.Entrar(ctx); err != nil {
		t.Fatal(err)
	}
	if !comprobado {
		t.Fatalf("%s no recibió la primera sesión", producto)
	}
}
