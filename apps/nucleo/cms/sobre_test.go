// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// destinatario es un certificado autofirmado con su clave (RSA o de curva elíptica),
// en un directorio donde openssl lo puede leer.
type destinatario struct {
	cert  *x509.Certificate
	clave crypto.Signer
	pem   string
}

func nuevoDestinatario(t *testing.T, nombre string) destinatario {
	t.Helper()
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return certificadoDe(t, nombre, clave, x509.KeyUsageKeyEncipherment)
}

// nuevoDestinatarioEC es un destinatario con una clave de la curva dada, que acuerda
// claves (keyAgreement) en vez de cifrarlas.
func nuevoDestinatarioEC(t *testing.T, nombre string, curva elliptic.Curve) destinatario {
	t.Helper()
	clave, err := ecdsa.GenerateKey(curva, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return certificadoDe(t, nombre, clave, x509.KeyUsageKeyAgreement)
}

func certificadoDe(t *testing.T, nombre string, clave crypto.Signer, uso x509.KeyUsage) destinatario {
	t.Helper()
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: nombre},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		SubjectKeyId: []byte(nombre + "-ski"),
		KeyUsage:     uso,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, clave.Public(), clave)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), nombre+".pem")
	if err := os.WriteFile(ruta, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return destinatario{cert: cert, clave: clave, pem: ruta}
}

// sobreDeOpenSSL cifra contenido para los destinatarios con `openssl cms`: un
// productor que no es el nuestro. Sin openssl (o sin el proveedor heredado, para
// RC2), el caso se salta.
func sobreDeOpenSSL(t *testing.T, contenido []byte, opciones []string, para ...destinatario) []byte {
	t.Helper()
	bin, err := exec.LookPath("openssl")
	if err != nil {
		t.Skip("sin openssl en el entorno: este test necesita un productor independiente")
	}
	dir := t.TempDir()
	entrada, salida := filepath.Join(dir, "claro"), filepath.Join(dir, "sobre.der")
	if err := os.WriteFile(entrada, contenido, 0o600); err != nil {
		t.Fatal(err)
	}
	args := make([]string, 0, 9+2*len(para)+len(opciones))
	args = append(args, "cms", "-encrypt", "-binary", "-in", entrada, "-outform", "DER", "-out", salida)
	for _, d := range para {
		args = append(args, "-recip", d.pem)
	}
	// Detrás de los destinatarios: -keyopt se aplica al último -recip.
	args = append(args, opciones...)
	if out, err := exec.Command(bin, args...).CombinedOutput(); err != nil { //nolint:gosec // G204: openssl del entorno, argumentos del test
		t.Skipf("openssl no cifra con %v: %s", opciones, out)
	}
	sobre, err := os.ReadFile(salida)
	if err != nil {
		t.Fatal(err)
	}
	return sobre
}

// Lo que cifra openssl, con cada algoritmo que emiten los que protegen PDF con
// certificado, se abre con la clave del destinatario.
func TestDescifrarSobreDeOpenSSL(t *testing.T) {
	ana := nuevoDestinatario(t, "ana")
	// Semilla de 20 bytes y permisos: lo que lleva el sobre de un PDF.
	semilla := append(bytes.Repeat([]byte{0x5a}, 20), 0xFF, 0xFF, 0xF0, 0xC4)
	casos := []struct {
		nombre   string
		opciones []string
	}{
		{"AES-256, PKCS#1 v1.5", []string{"-aes256"}},
		{"AES-128", []string{"-aes128"}},
		{"3DES", []string{"-des3"}},
		{"RC2-128 (iText, PDFBox 2)", []string{"-rc2", "-provider", "legacy", "-provider", "default"}},
		{"BER de longitud indefinida", []string{"-aes256", "-stream"}},
		{"por identificador de clave", []string{"-aes256", "-keyid"}},
		{"RSAES-OAEP con SHA-256", []string{"-aes256", "-keyopt", "rsa_padding_mode:oaep", "-keyopt", "rsa_oaep_md:sha256"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			sobre := sobreDeOpenSSL(t, semilla, c.opciones, ana)
			claro, err := DescifrarSobre(sobre, ana.cert, ana.clave)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(claro, semilla) {
				t.Errorf("contenido %x, quería %x", claro, semilla)
			}
		})
	}
}

// Con varios destinatarios cada uno abre el suyo; quien no está, no abre nada, y
// con el certificado de uno y la clave de otro el sobre no se abre.
func TestDescifrarSobreSoloParaSuDestinatario(t *testing.T) {
	ana, luis, otra := nuevoDestinatario(t, "ana"), nuevoDestinatario(t, "luis"), nuevoDestinatario(t, "otra")
	semilla := bytes.Repeat([]byte{7}, 24)
	sobre := sobreDeOpenSSL(t, semilla, []string{"-aes256"}, ana, luis)
	for _, d := range []destinatario{ana, luis} {
		if claro, err := DescifrarSobre(sobre, d.cert, d.clave); err != nil || !bytes.Equal(claro, semilla) {
			t.Errorf("%s: %x, %v", d.cert.Subject.CommonName, claro, err)
		}
	}
	if _, err := DescifrarSobre(sobre, otra.cert, otra.clave); !errors.Is(err, ErrNoEsDestinatario) {
		t.Errorf("quien no es destinatario: %v", err)
	}
	if _, err := DescifrarSobre(sobre, ana.cert, otra.clave); !errors.Is(err, ErrSobre) {
		t.Errorf("certificado de ana con la clave de otra: %v", err)
	}
}

func TestDescifrarSobreRechazaLoQueNoLoEs(t *testing.T) {
	ana := nuevoDestinatario(t, "ana")
	for _, basura := range [][]byte{nil, {0x30, 0x00}, []byte("no soy un sobre"), {0x30, 0x84, 0x7f, 0xff, 0xff, 0xff}} {
		if _, err := DescifrarSobre(basura, ana.cert, ana.clave); !errors.Is(err, ErrSobre) {
			t.Errorf("%x: %v", basura, err)
		}
	}
}

// Lo que se cifra lo abre openssl con la clave de cada destinatario (un lector que
// no es el nuestro), y nuestro lector también; quien no está, no. Con claves RSA,
// de cada curva de NIST, y mezcladas en un mismo sobre.
func TestCifrarSobreLoAbreOpenSSL(t *testing.T) {
	bin, err := exec.LookPath("openssl")
	if err != nil {
		t.Skip("sin openssl en el entorno: este test necesita un lector independiente")
	}
	ana, luis, otra := nuevoDestinatario(t, "ana"), nuevoDestinatario(t, "luis"), nuevoDestinatario(t, "otra")
	eva, iker, nora := nuevoDestinatarioEC(t, "eva", elliptic.P256()), nuevoDestinatarioEC(t, "iker", elliptic.P384()), nuevoDestinatarioEC(t, "nora", elliptic.P521())
	otraEC := nuevoDestinatarioEC(t, "otra-ec", elliptic.P256())
	for nombre, para := range map[string][]destinatario{
		"RSA":            {ana, luis},
		"curva elíptica": {eva, iker, nora},
		"mezclados":      {ana, eva},
	} {
		t.Run(nombre, func(t *testing.T) {
			cifrarYAbrirConOpenSSL(t, bin, para, otra, otraEC)
		})
	}
}

func cifrarYAbrirConOpenSSL(t *testing.T, bin string, para []destinatario, ajenos ...destinatario) {
	t.Helper()
	contenido := append(bytes.Repeat([]byte{0x33}, 20), 0xFF, 0xFF, 0xF0, 0xC4)
	certs := make([]*x509.Certificate, 0, len(para))
	for _, d := range para {
		certs = append(certs, d.cert)
	}
	sobre, err := CifrarSobre(contenido, certs)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	ruta := filepath.Join(dir, "sobre.der")
	if err := os.WriteFile(ruta, sobre, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, d := range para {
		clave := filepath.Join(dir, d.cert.Subject.CommonName+".key")
		der, err := x509.MarshalPKCS8PrivateKey(d.clave)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(clave, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(bin, "cms", "-decrypt", "-binary", "-inform", "DER", "-in", ruta, //nolint:gosec // G204: openssl del entorno, argumentos del test
			"-recip", d.pem, "-inkey", clave).Output()
		if err != nil {
			t.Fatalf("openssl no abre el sobre de %s: %v", d.cert.Subject.CommonName, err)
		}
		if !bytes.Equal(out, contenido) {
			t.Errorf("openssl sacó %x, quería %x", out, contenido)
		}
		if claro, err := DescifrarSobre(sobre, d.cert, d.clave); err != nil || !bytes.Equal(claro, contenido) {
			t.Errorf("nuestro lector: %x, %v", claro, err)
		}
	}
	for _, d := range ajenos {
		if _, err := DescifrarSobre(sobre, d.cert, d.clave); !errors.Is(err, ErrNoEsDestinatario) {
			t.Errorf("%s, que no es destinatario: %v", d.cert.Subject.CommonName, err)
		}
	}
}

// Un certificado cuya clave no es RSA ni de una curva de NIST, o que no deja cifrar
// con ella, no recibe sobre: se dice, en vez de escribir uno que nadie abrirá.
func TestCifrarSobreRechazaLoQueNoSirve(t *testing.T) {
	ana := nuevoDestinatario(t, "ana")
	soloFirma := *ana.cert
	soloFirma.KeyUsage = x509.KeyUsageDigitalSignature
	eva := nuevoDestinatarioEC(t, "eva", elliptic.P256())
	ecSoloFirma := *eva.cert
	ecSoloFirma.KeyUsage = x509.KeyUsageDigitalSignature
	p224 := nuevoDestinatarioEC(t, "p224", elliptic.P224())
	// Un EC con keyEncipherment (como lo pide pyHanko) sí recibe sobre.
	ecCifra := *eva.cert
	ecCifra.KeyUsage = x509.KeyUsageKeyEncipherment
	if _, err := CifrarSobre([]byte("x"), []*x509.Certificate{&ecCifra}); err != nil {
		t.Errorf("EC con keyEncipherment: %v", err)
	}
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for nombre, para := range map[string][]*x509.Certificate{
		"sin destinatarios":   nil,
		"solo para firmar":    {&soloFirma},
		"EC solo para firmar": {&ecSoloFirma},
		"curva P-224":         {p224.cert},
		"Ed25519, que firma":  {{PublicKey: pub}},
		"certificado vacío":   {nil},
	} {
		if _, err := CifrarSobre([]byte("x"), para); !errors.Is(err, ErrDestinatarioNoUsable) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

// Lo que cifra openssl para un certificado de curva elíptica (ECDH efímero-estático),
// con el KDF por defecto (SHA-1) y los de SHA-2, con cofactor, con el destinatario
// por identificador de clave, y junto a uno RSA.
func TestDescifrarSobreECDHDeOpenSSL(t *testing.T) {
	eva, iker, nora := nuevoDestinatarioEC(t, "eva", elliptic.P256()), nuevoDestinatarioEC(t, "iker", elliptic.P384()), nuevoDestinatarioEC(t, "nora", elliptic.P521())
	ana := nuevoDestinatario(t, "ana")
	semilla := append(bytes.Repeat([]byte{0x5a}, 20), 0xFF, 0xFF, 0xF0, 0xC4)
	casos := []struct {
		nombre   string
		para     []destinatario
		opciones []string
	}{
		{"P-256, KDF por defecto (SHA-1)", []destinatario{eva}, []string{"-aes256"}},
		{"P-256, KDF SHA-256 y AES-128", []destinatario{eva}, []string{"-aes128", "-keyopt", "ecdh_kdf_md:sha256"}},
		{"P-384, KDF SHA-384", []destinatario{iker}, []string{"-aes256", "-keyopt", "ecdh_kdf_md:sha384"}},
		{"P-521, KDF SHA-512", []destinatario{nora}, []string{"-aes256", "-keyopt", "ecdh_kdf_md:sha512"}},
		{"con cofactor", []destinatario{eva}, []string{"-aes256", "-keyopt", "ecdh_cofactor_mode:1"}},
		{"por identificador de clave", []destinatario{eva}, []string{"-aes256", "-keyid"}},
		{"BER de longitud indefinida", []destinatario{eva}, []string{"-aes256", "-stream"}},
		{"con uno RSA", []destinatario{ana, eva}, []string{"-aes256"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			sobre := sobreDeOpenSSL(t, semilla, c.opciones, c.para...)
			for _, d := range c.para {
				claro, err := DescifrarSobre(sobre, d.cert, d.clave)
				if err != nil {
					t.Fatalf("%s: %v", d.cert.Subject.CommonName, err)
				}
				if !bytes.Equal(claro, semilla) {
					t.Errorf("%s: contenido %x, quería %x", d.cert.Subject.CommonName, claro, semilla)
				}
			}
		})
	}
}

// Un sobre ECDH no lo abre otra clave de la misma curva puesta con el certificado del
// destinatario, ni una clave RSA: el acuerdo sale distinto y la envoltura lo delata.
func TestDescifrarSobreECDHConOtraClave(t *testing.T) {
	eva, otra, ana := nuevoDestinatarioEC(t, "eva", elliptic.P256()), nuevoDestinatarioEC(t, "otra", elliptic.P256()), nuevoDestinatario(t, "ana")
	sobre, err := CifrarSobre([]byte("semilla de veinte by"), []*x509.Certificate{eva.cert})
	if err != nil {
		t.Fatal(err)
	}
	for nombre, clave := range map[string]crypto.PrivateKey{"otra EC": otra.clave, "una RSA": ana.clave} {
		if _, err := DescifrarSobre(sobre, eva.cert, clave); !errors.Is(err, ErrSobre) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

// AES key wrap con los vectores de RFC 3394 §4, y una clave envuelta tocada no se
// desenvuelve.
func TestEnvolturaAESDeRFC3394(t *testing.T) {
	h := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, v := range []struct{ nombre, kek, clave, envuelta string }{
		{
			"4.1: KEK de 128, clave de 128", "000102030405060708090A0B0C0D0E0F", "00112233445566778899AABBCCDDEEFF",
			"1FA68B0A8112B447AEF34BD8FB5A7B829D3E862371D2CFE5",
		},
		{
			"4.3: KEK de 256, clave de 128", "000102030405060708090A0B0C0D0E0F101112131415161718191A1B1C1D1E1F", "00112233445566778899AABBCCDDEEFF",
			"64E8C3F9CE0F5BA263E9777905818A2A93C8191E7D6E8AE7",
		},
		{
			"4.6: KEK de 256, clave de 256", "000102030405060708090A0B0C0D0E0F101112131415161718191A1B1C1D1E1F",
			"00112233445566778899AABBCCDDEEFF000102030405060708090A0B0C0D0E0F",
			"28C9F404C4B810F4CBCCB35CFB87F8263F5786E2D80ED326CBC7F0E71A99F43BFB988B9B7A02DD21",
		},
	} {
		envuelta, err := envolverAES(h(v.kek), h(v.clave))
		if err != nil || !bytes.Equal(envuelta, h(v.envuelta)) {
			t.Errorf("%s: envuelve %X, %v", v.nombre, envuelta, err)
		}
		clave, err := desenvolverAES(h(v.kek), h(v.envuelta))
		if err != nil || !bytes.Equal(clave, h(v.clave)) {
			t.Errorf("%s: desenvuelve %X, %v", v.nombre, clave, err)
		}
		tocada := h(v.envuelta)
		tocada[len(tocada)-1] ^= 1
		if _, err := desenvolverAES(h(v.kek), tocada); err == nil {
			t.Errorf("%s: una clave envuelta tocada se desenvuelve", v.nombre)
		}
	}
}
