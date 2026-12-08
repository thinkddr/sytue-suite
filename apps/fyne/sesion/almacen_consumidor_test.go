// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Los consumidores de Drive (PDF, Docus…) guardaban en su diario de Matrix el trabajo
// del Drive de Matrix. Drive ya no usa Matrix: eso no se enviará nunca, así que no
// bloquea la salida y se va con ella, pero solo el de la cuenta que sale.
//
// VISTO EN ROJO (2026-12-06) contándolo como antes (sin saltar en pendientesPrivados
// los productos que ya no usan Matrix): «el diario de Matrix de Drive de un consumidor
// cerrado sigue contando 2 <nil>». Y sin borrarlo al salir (sin
// descartarDiariosMatrixRetirados en la limpieza): «la salida no se llevó el diario de
// Matrix de Drive del consumidor 1 <nil>».
func TestClosedConsumerMatrixJournalsOfDriveLeaveWithTheLogout(t *testing.T) {
	suite, _, _ := privateSuiteFixture(t)
	base, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	for _, consumer := range []string{"pdf", "docs"} {
		// Independent per-app keys. Logout reads only sealed record paths, never
		// borrows another consumer's key or opens/decrypts its journal.
		journal, err := offline.OpenWithSecrets(filepath.Join(base, "private-work", consumer, "offline"), new(authtest.Secrets))
		if err != nil {
			t.Fatal(err)
		}
		for _, subject := range []string{"ana", "bea"} {
			if err = journal.Write("acme\x00"+subject+"\x00drive", "drive-private-migration-v1", "retained", subject); err != nil {
				t.Fatal(err)
			}
		}
	}
	if count, err := suite.PendientesSalida(); err != nil || count != 0 {
		t.Fatal("el diario de Matrix de Drive de un consumidor cerrado sigue contando", count, err)
	}
	if err = suite.SalirConError(); err != nil {
		t.Fatal("el diario de Matrix de Drive de un consumidor cerrado no deja salir", err)
	}
	for _, consumer := range []string{"pdf", "docs"} {
		dir := filepath.Join(base, "private-work", consumer, "offline")
		if count, err := offline.CountDirectoryOwner(dir, "acme\x00ana\x00drive", "drive-private-migration-v1"); err != nil || count != 0 {
			t.Fatal("la salida no se llevó el diario de Matrix de Drive del consumidor", count, err)
		}
		if count, err := offline.CountDirectoryOwner(dir, "acme\x00bea\x00drive", "drive-private-migration-v1"); err != nil || count != 1 {
			t.Fatal("consumer discard erased another person", count, err)
		}
	}
}

func TestNativeConsumerComesFromTheRegisteredReturnScheme(t *testing.T) {
	for _, tc := range []struct {
		product, scheme, want string
		valid                 bool
	}{
		{"drive", "sytue-drive", "", true},
		{"drive", "sytue-pdf", "pdf", true},
		{"drive", "sytue-docs", "docs", true},
		{"drive", "sytue-unknown", "", false},
		{"drive", "sytue-pdf ", "", false},
		{"mail", "sytue-pdf", "", false},
	} {
		suite := Suite{compartida: &compartida{app: consentApp{metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": tc.scheme}}}}}
		got, err := suite.ConsumidorAlmacenamiento(tc.product)
		if (err == nil) != tc.valid || got != tc.want {
			t.Fatal("recipient did not match installed scheme", tc, got, err)
		}
	}
	if api.Esquema("docs") != "sytue-docs" {
		t.Fatal("update test from authoritative native app scheme")
	}
}

func TestConsumerJournalPersistsIndependentlyAcrossAppRestart(t *testing.T) {
	aparte(t)
	pdf, err := AlmacenConsumidor(t.Context(), "pdf")
	if err != nil {
		t.Fatal(err)
	}
	docs, err := AlmacenConsumidor(t.Context(), "docs")
	if err != nil {
		t.Fatal(err)
	}
	owner := "acme\x00ana\x00drive"
	if err = pdf.Write(owner, "drive-private-migration-v1", "same-record", "pdf"); err != nil {
		t.Fatal(err)
	}
	if err = docs.Write(owner, "drive-private-migration-v1", "same-record", "docs"); err != nil {
		t.Fatal(err)
	}
	reopened, err := AlmacenConsumidor(t.Context(), "pdf")
	if err != nil {
		t.Fatal(err)
	}
	var value string
	if found, err := reopened.Read(owner, "drive-private-migration-v1", "same-record", &value); err != nil || !found || value != "pdf" {
		t.Fatal("consumer journal was lost or shared with another app", value, err)
	}
	for _, invalid := range []string{"", "drive", "../pdf", "PDF"} {
		if store, err := AlmacenConsumidor(t.Context(), invalid); store != nil || err == nil {
			t.Fatal("ambiguous journal recipient accepted", invalid)
		}
	}
}

// enAndroid hace que la prueba vea las reglas de Android (sistemaOperativo) y las
// devuelve como estaban al acabar.
func enAndroid(t *testing.T) {
	t.Helper()
	antes := sistemaOperativo
	sistemaOperativo = "android"
	t.Cleanup(func() { sistemaOperativo = antes })
}

// El Drive de la bóveda se abre en Android desde Photos, PDF, las ofimáticas y Mail
// (decisión del dueño, 2026-12-07; punto 8 de la ADR 0086). Su diario es de cada app
// (DiarioBoveda), así que basta con que el consumidor sea el de siempre. Lo que sigue
// cerrado allí es el diario de Matrix del consumidor (AlmacenConsumidor): no lo
// delega el intermediario, y abrirlo no se reabre con esto.
//
// Solo protege de verdad la mitad de AlmacenConsumidor, que lee sistemaOperativo. La de
// consumidorDe no: la exclusión de antes leía runtime.GOOS, que en la máquina de
// pruebas nunca es "android", y reponerla tal cual deja esta prueba en verde. Esa mitad
// la vigila TestConsumidorDeNoMiraElSistemaOperativo.
//
// VISTO EN ROJO (2026-12-07) con `|| sistemaOperativo == "android"` en consumidorDe
// (no con runtime.GOOS, por lo de arriba): «en Android, sytue-photos consume el Drive
// como "", ajustes: shared private session work requires the native session broker or
// app group». Y quitando a mano la condición de AlmacenConsumidor: «en Android se abrió
// el diario de Matrix del consumidor photos: <nil>».
func TestEnAndroidLosConsumidoresAbrenElDriveDeLaBoveda(t *testing.T) {
	aparte(t)
	enAndroid(t)
	for _, app := range []string{"photos", "pdf", "docs", "sheets", "slides", "mail"} {
		esquema := api.Esquema(app)
		if got, err := consumidorDe(esquema, "drive"); err != nil || got != app {
			t.Fatalf("en Android, %s consume el Drive como %q, %v", esquema, got, err)
		}
		suite := Suite{compartida: &compartida{app: consentApp{metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": esquema}}}}}
		if got, err := suite.ConsumidorAlmacenamiento("drive"); err != nil || got != app {
			t.Fatalf("en Android, la app de %s consume el Drive como %q, %v", esquema, got, err)
		}
	}
	// Lo que no es el Drive sigue sin consumidor: Photos no abre Mail.
	if got, err := consumidorDe(api.Esquema("photos"), "mail"); !errors.Is(err, ajustes.ErrTrabajoCompartidoNoDisponible) || got != "" {
		t.Fatalf("en Android, Photos abre Mail: %q, %v", got, err)
	}
	for _, consumer := range []string{"photos", "pdf"} {
		if store, err := AlmacenConsumidor(t.Context(), consumer); store != nil || !errors.Is(err, ajustes.ErrTrabajoCompartidoNoDisponible) {
			t.Fatalf("en Android se abrió el diario de Matrix del consumidor %s: %v", consumer, err)
		}
	}
}

// consumidorDe no mira el sistema: la regla del Drive de la bóveda es la misma en
// Android que en el escritorio. La prueba de arriba no puede verlo, porque en la máquina
// de pruebas runtime.GOOS nunca es "android"; esta lee el cuerpo de consumidorDe y falla
// si consulta el paquete runtime o la costura sistemaOperativo. Lo que consumidorDe
// llama (aplicacionDeEsquema, storage.NativeReturnApp) no lo mira: hoy no dependen del
// sistema, y una exclusión que volviera lo haría donde estaba.
//
// VISTO EN ROJO (2026-12-07) reponiendo a mano la exclusión tal como estaba,
// `|| runtime.GOOS == "android"`: «consumidorDe consulta runtime.GOOS
// (almacen_consumidor.go:60:52)».
func TestConsumidorDeNoMiraElSistemaOperativo(t *testing.T) {
	fset := token.NewFileSet()
	fichero, err := parser.ParseFile(fset, "almacen_consumidor.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var consumidor *ast.FuncDecl
	for _, d := range fichero.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "consumidorDe" {
			consumidor = fn
		}
	}
	if consumidor == nil || consumidor.Body == nil {
		t.Fatal("almacen_consumidor.go ya no tiene consumidorDe: esta prueba vigila otra cosa")
	}
	ast.Inspect(consumidor.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Name == "runtime" {
				t.Errorf("consumidorDe consulta runtime.%s (%s)", x.Sel.Name, fset.Position(x.Pos()))
			}
		case *ast.Ident:
			if x.Name == "sistemaOperativo" {
				t.Errorf("consumidorDe consulta sistemaOperativo (%s)", fset.Position(x.Pos()))
			}
		}
		return true
	})
}
