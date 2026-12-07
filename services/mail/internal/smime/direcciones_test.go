// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package smime_test

import (
	"context"
	"crypto"
	"crypto/x509"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/smime"
)

// vaultEnClaro es una KEK de prueba: no cifra, solo deja pasar.
type vaultEnClaro struct{}

func (vaultEnClaro) Enabled() bool                    { return true }
func (vaultEnClaro) Encrypt(s string) (string, error) { return s, nil }
func (vaultEnClaro) Decrypt(s string) (string, error) { return s, nil }

// almacenEnMemoria guarda una autoridad y un certificado por dirección de cada
// cuenta, como smime_identities. Contesta «no hay» con vacíos y sin error, como el
// store real.
type almacenEnMemoria struct {
	mu            sync.Mutex
	caCert, caKey string
	certs         map[string][2]string // cuenta/dirección → certificado y clave
	emisiones     int
}

func clave(cuenta uuid.UUID, direccion string) string { return cuenta.String() + "/" + direccion }

func (a *almacenEnMemoria) Authority(context.Context, string) (string, string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.caCert, a.caKey, nil
}

func (a *almacenEnMemoria) SaveAuthority(_ context.Context, _, cert, key string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.caCert, a.caKey = cert, key
	return nil
}

func (a *almacenEnMemoria) IdentityOf(_ context.Context, cuenta uuid.UUID, direccion string) (string, string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.certs[clave(cuenta, strings.ToLower(direccion))]
	return c[0], c[1], nil
}

func (a *almacenEnMemoria) SaveIdentity(_ context.Context, cuenta uuid.UUID, _, direccion, cert, key string, _ time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.certs == nil {
		a.certs = map[string][2]string{}
	}
	a.certs[clave(cuenta, strings.ToLower(direccion))] = [2]string{cert, key}
	a.emisiones++
	return nil
}

func mismaClave(a, b *x509.Certificate) bool {
	return a.PublicKey.(interface{ Equal(crypto.PublicKey) bool }).Equal(b.PublicKey)
}

// TestCadaDireccionFirmaConElSuyo: el roadmap «S/MIME de los alias». La principal
// y cada alias tienen su certificado, con su clave. Con uno por cuenta, lo que
// salía de un alias iba sin firmar —con el de la principal «no coincide con el
// remitente»— y meter los alias en el mismo certificado se los enseñaría a
// cualquiera que reciba un correo firmado; con la misma clave en todos, quien los
// recibe podría unirlos igual.
//
// Es también lo que pasa al cambiar de principal (ADR 0088): la anterior pasa a
// alias y sigue firmando con el suyo, y la nueva estrena uno.
//
// VISTO EN ROJO con el servicio de antes, que reemitía el de la cuenta para la
// dirección pedida con la misma clave: «la principal y el alias comparten clave:
// quien reciba de los dos puede unirlos»; y con un almacén de uno por cuenta:
// «ventas@acme.test firma con [marta@acme.test]».
func TestCadaDireccionFirmaConElSuyo(t *testing.T) {
	t.Parallel()
	almacen := &almacenEnMemoria{}
	s := smime.NewService(almacen, vaultEnClaro{}, nil)
	ctx := context.Background()
	cuenta := uuid.New()
	firmaCon := func(direccion string) *smime.Identity {
		t.Helper()
		id, err := s.IdentityFor(ctx, "acme", "Acme", cuenta, direccion, "")
		if err != nil || id == nil {
			t.Fatalf("IdentityFor(%q): %+v, %v", direccion, id, err)
		}
		return id
	}

	marta := firmaCon("marta@acme.test")
	ventas := firmaCon("Ventas@Acme.test")
	if got := ventas.Certificate.EmailAddresses; len(got) != 1 || got[0] != "ventas@acme.test" {
		t.Fatalf("ventas@acme.test firma con %v", got)
	}
	if mismaClave(marta.Certificate, ventas.Certificate) {
		t.Fatal("la principal y el alias comparten clave: quien reciba de los dos puede unirlos")
	}
	if otra := firmaCon("MARTA@acme.test"); !otra.Certificate.Equal(marta.Certificate) {
		t.Fatalf("el de marta@acme.test ya no es el que tenía: %v", otra.Certificate.EmailAddresses)
	}
	if almacen.emisiones != 2 {
		t.Fatalf("%d emisiones para dos direcciones", almacen.emisiones)
	}
	if _, err := smime.Sign(ventas, []byte(mensaje)); err != nil {
		t.Fatalf("el del alias no firma: %v", err)
	}
}

// TestUnImportadoSeQuedaConSusDirecciones: el certificado de una CA pública se
// guarda para las direcciones de la cuenta que nombra, y solo para ellas. Uno del
// alias no le quita el suyo a la principal, que sigue con el de la organización.
//
// VISTO EN ROJO con el servicio de antes, que solo probaba con la principal:
// «importar: smime: el certificado no es de marta@acme.test (lleva
// [ventas@acme.test])».
func TestUnImportadoSeQuedaConSusDirecciones(t *testing.T) {
	t.Parallel()
	almacen := &almacenEnMemoria{}
	s := smime.NewService(almacen, vaultEnClaro{}, nil)
	ctx := context.Background()
	cuenta := uuid.New()
	direcciones := []string{"marta@acme.test", "ventas@acme.test"}

	_, bundle := comoUnaCAPublica(t, "ventas@acme.test")
	cert, key := smime.SplitBundle(bundle)
	ids, err := s.Import(ctx, "acme", cuenta, direcciones, cert, key)
	if err != nil {
		t.Fatalf("importar: %v", err)
	}
	instaladas := make([]string, 0, len(ids))
	for _, id := range ids {
		instaladas = append(instaladas, id.Address)
	}
	if len(instaladas) != 1 || instaladas[0] != "ventas@acme.test" {
		t.Fatalf("se instaló para %v", instaladas)
	}

	ventas, err := s.IdentityFor(ctx, "acme", "Acme", cuenta, "ventas@acme.test", "")
	if err != nil || ventas == nil || !ventas.Certificate.Equal(ids[0].Certificate) {
		t.Fatalf("el alias no firma con el importado: %v", err)
	}
	marta, err := s.IdentityFor(ctx, "acme", "Acme", cuenta, "marta@acme.test", "")
	if err != nil || marta == nil {
		t.Fatalf("la principal no firma: %v", err)
	}
	if got := marta.Certificate.Issuer.CommonName; got != "Sytue Mail S/MIME — Acme" {
		t.Fatalf("la principal firma con uno de %q", got)
	}
}

// TestImportarDiceElMotivoQueNoDependeDeLaDireccion: se prueba con cada dirección
// de la cuenta, la principal primero. Si el certificado es de un alias y está
// caducado, lo que sirve es «no está vigente»: «no es de» la principal manda a
// buscar el fallo donde no está.
//
// VISTO EN ROJO quedándose con el primer error, el de la principal: «motivo:
// smime: el certificado no es de marta@acme.test (lleva [ventas@acme.test])».
func TestImportarDiceElMotivoQueNoDependeDeLaDireccion(t *testing.T) {
	t.Parallel()
	s := smime.NewService(&almacenEnMemoria{}, vaultEnClaro{}, nil)
	_, bundle := comoUnaCAPublicaCon(t, "ventas@acme.test", func(c *x509.Certificate) {
		c.NotBefore, c.NotAfter = time.Now().Add(-48*time.Hour), time.Now().Add(-24*time.Hour)
	})
	cert, key := smime.SplitBundle(bundle)
	_, err := s.Import(context.Background(), "acme", uuid.New(), []string{"marta@acme.test", "ventas@acme.test"}, cert, key)
	if err == nil || !strings.Contains(err.Error(), "no está vigente") {
		t.Fatalf("motivo: %v", err)
	}
}
