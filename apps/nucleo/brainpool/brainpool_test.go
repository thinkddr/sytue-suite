// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package brainpool

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"math/big"
	"os"
	"testing"
	"time"
)

// Los certificados de testdata los emitió OpenSSL 3.0 (testdata/generar.sh): una
// autoridad en brainpoolP384r1 y un firmante en cada curva, firmados con
// ECDSA-SHA384. Es la prueba de que esto lee lo que hacen los demás.

func leerPEM(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + nombre)
	if err != nil {
		t.Fatal(err)
	}
	bloque, _ := pem.Decode(b)
	if bloque == nil {
		t.Fatalf("%s no es PEM", nombre)
	}
	return bloque.Bytes
}

func leerCertificado(t *testing.T, nombre string) *x509.Certificate {
	t.Helper()
	c, err := ParseCertificate(leerPEM(t, nombre))
	if err != nil {
		t.Fatalf("%s: %v", nombre, err)
	}
	return c
}

// Las pruebas usan *curva y no elliptic.Curve, cuyos métodos están en desuso
// para quien LLAMA (staticcheck SA1019): este paquete los implementa.
var curvas = []struct {
	nombre  string
	publica elliptic.Curve
	curva   *curva
	pem     string
}{
	{"brainpoolP256r1", P256r1(), p256r1, "firmante-p256.crt"},
	{"brainpoolP320r1", P320r1(), p320r1, "firmante-p320.crt"},
	{"brainpoolP384r1", P384r1(), p384r1, "firmante-p384.crt"},
	{"brainpoolP512r1", P512r1(), p512r1, "firmante-p512.crt"},
}

func TestAritmeticaDeLasCurvas(t *testing.T) {
	for _, tc := range curvas {
		t.Run(tc.nombre, func(t *testing.T) {
			c := tc.curva
			p := c.Params()
			if p.Name != tc.nombre || tc.publica != elliptic.Curve(c) {
				t.Fatalf("nombre %q", p.Name)
			}
			if !c.IsOnCurve(p.Gx, p.Gy) {
				t.Fatal("el generador no está en la curva")
			}
			if c.IsOnCurve(new(big.Int), new(big.Int)) {
				t.Fatal("el infinito no es un punto de la curva")
			}
			// Una coordenada fuera de [0, p) no es la del punto, aunque lo sea módulo p:
			// sería otra forma de escribir la misma clave.
			if c.IsOnCurve(new(big.Int).Add(p.Gx, p.P), p.Gy) || c.IsOnCurve(p.Gx, new(big.Int).Sub(p.Gy, p.P)) {
				t.Fatal("acepta una coordenada fuera de [0, p)")
			}
			if x, y := c.ScalarBaseMult(p.N.Bytes()); x.Sign() != 0 || y.Sign() != 0 {
				t.Fatal("N·G no es el infinito: el orden o la aritmética están mal")
			}
			if x, y := c.ScalarBaseMult([]byte{1}); x.Cmp(p.Gx) != 0 || y.Cmp(p.Gy) != 0 {
				t.Fatal("1·G no es G")
			}
			dx, dy := c.Double(p.Gx, p.Gy)
			if x, y := c.Add(p.Gx, p.Gy, p.Gx, p.Gy); x.Cmp(dx) != 0 || y.Cmp(dy) != 0 {
				t.Fatal("G + G no es 2G")
			}
			if x, y := c.ScalarBaseMult([]byte{2}); x.Cmp(dx) != 0 || y.Cmp(dy) != 0 {
				t.Fatal("2·G no es el doble de G")
			}
			tx, ty := c.Add(dx, dy, p.Gx, p.Gy)
			if x, y := c.ScalarBaseMult([]byte{3}); x.Cmp(tx) != 0 || y.Cmp(ty) != 0 || !c.IsOnCurve(x, y) {
				t.Fatal("3·G no es 2G + G")
			}
			// (N − 1)·G = −G: la misma x y la y opuesta.
			n1 := new(big.Int).Sub(p.N, big.NewInt(1))
			x, y := c.ScalarBaseMult(n1.Bytes())
			if x.Cmp(p.Gx) != 0 || new(big.Int).Add(y, p.Gy).Cmp(p.P) != 0 {
				t.Fatal("(N−1)·G no es −G")
			}
			// G + (−G) es el infinito, y el infinito no cambia lo que se le suma.
			if x, y := c.Add(p.Gx, p.Gy, x, y); x.Sign() != 0 || y.Sign() != 0 {
				t.Fatal("G − G no es el infinito")
			}
			if x, y := c.Add(new(big.Int), new(big.Int), p.Gx, p.Gy); x.Cmp(p.Gx) != 0 || y.Cmp(p.Gy) != 0 {
				t.Fatal("∞ + G no es G")
			}
		})
	}
}

func TestCertificadosDeOpenSSL(t *testing.T) {
	ca := leerCertificado(t, "autoridad-p384.crt")
	if k, ok := ca.PublicKey.(*ecdsa.PublicKey); !ok || k.Curve.Params().Name != "brainpoolP384r1" {
		t.Fatalf("la clave de la autoridad es %T", ca.PublicKey)
	}
	if err := ca.CheckSignatureFrom(ca); err != nil {
		t.Fatalf("la autoridad no se firma a sí misma: %v", err)
	}
	raices := x509.NewCertPool()
	raices.AddCert(ca)
	for _, tc := range curvas {
		t.Run(tc.nombre, func(t *testing.T) {
			der := leerPEM(t, tc.pem)
			c := leerCertificado(t, tc.pem)
			k, ok := c.PublicKey.(*ecdsa.PublicKey)
			if !ok || k.Curve != tc.curva || c.PublicKeyAlgorithm != x509.ECDSA {
				t.Fatalf("clave %T (%v)", c.PublicKey, c.PublicKeyAlgorithm)
			}
			if !bytes.Equal(c.Raw, der) || !bytes.Contains(der, c.RawTBSCertificate) ||
				!bytes.Contains(c.RawTBSCertificate, c.RawSubjectPublicKeyInfo) {
				t.Fatal("los bytes del certificado no son los originales")
			}
			if c.Subject.CommonName != "Firmante "+tc.nombre || c.Issuer.CommonName != ca.Subject.CommonName {
				t.Fatalf("sujeto %q, emisor %q", c.Subject.CommonName, c.Issuer.CommonName)
			}
			if c.KeyUsage&x509.KeyUsageContentCommitment == 0 || len(c.AuthorityKeyId) == 0 {
				t.Fatal("se han perdido las extensiones")
			}
			// La cadena, por el camino de siempre: x509 comprueba la firma ECDSA de la
			// autoridad sobre el certificado con la curva de este paquete.
			if _, err := c.Verify(x509.VerifyOptions{Roots: raices, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}}); err != nil {
				t.Fatalf("la cadena no se construye: %v", err)
			}
			// Y un bit cambiado en lo firmado la rompe.
			falso := bytes.Clone(der)
			falso[bytes.Index(falso, []byte("Firmante"))] ^= 0x20
			f, err := ParseCertificate(falso)
			if err != nil {
				t.Fatal(err)
			}
			if f.CheckSignatureFrom(ca) == nil {
				t.Fatal("un certificado alterado pasa por bueno")
			}
		})
	}
}

func TestLosDemasCertificadosNoCambian(t *testing.T) {
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := &x509.Certificate{
		SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "P-256"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, p, p, clave.Public(), clave)
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	if k := c.PublicKey.(*ecdsa.PublicKey); k.Curve != elliptic.P256() || !bytes.Equal(c.Raw, der) {
		t.Fatal("un certificado P-256 no se lee como lo lee x509")
	}
}

func TestLoQueNoSeLee(t *testing.T) {
	der := leerPEM(t, "firmante-p256.crt")
	casos := map[string][]byte{
		"vacío":     nil,
		"basura":    {0x30, 0x03, 0x02, 0x01, 0x01},
		"recortado": der[:len(der)-20],
	}
	// Un punto que no es de la curva: la última cifra de la y cambiada.
	c := leerCertificado(t, "firmante-p256.crt")
	fuera := bytes.Clone(der)
	i := bytes.Index(fuera, c.RawSubjectPublicKeyInfo) + len(c.RawSubjectPublicKeyInfo) - 1
	fuera[i] ^= 1
	casos["punto fuera de la curva"] = fuera
	for nombre, b := range casos {
		if _, err := ParseCertificate(b); err == nil {
			t.Errorf("%s: se lee", nombre)
		}
	}
	// Una clave que no es id-ecPublicKey (aquí, 1.2.840.10045.2.2) no es ECDSA,
	// aunque nombre una curva Brainpool. (x509 lee ese certificado, sin clave.)
	if _, ok := ClavePublica(c.RawSubjectPublicKeyInfo); !ok {
		t.Fatal("no lee la clave buena")
	}
	otro := bytes.Clone(c.RawSubjectPublicKeyInfo)
	otro[bytes.Index(otro, oidClavePublicaEC)+len(oidClavePublicaEC)-1] = 2
	if _, ok := ClavePublica(otro); ok {
		t.Error("lee como ECDSA una clave de otro algoritmo")
	}
}

func TestPuntoComprimido(t *testing.T) {
	for _, tc := range curvas {
		var spki struct {
			Algoritmo pkix.AlgorithmIdentifier
			Clave     asn1.BitString
		}
		if _, err := asn1.Unmarshal(leerCertificado(t, tc.pem).RawSubjectPublicKeyInfo, &spki); err != nil {
			t.Fatal(err)
		}
		punto := spki.Clave.Bytes // 04‖x‖y, como lo escribió OpenSSL
		n := (tc.curva.params.BitSize + 7) / 8
		x0, y0, ok := tc.curva.leerPunto(punto)
		if !ok || punto[0] != 4 || len(punto) != 1+2*n {
			t.Fatalf("%s: el punto sin comprimir no se lee", tc.nombre)
		}
		comprimido := append([]byte{2 + punto[len(punto)-1]&1}, punto[1:1+n]...)
		x, y, ok := tc.curva.leerPunto(comprimido)
		if !ok || x.Cmp(x0) != 0 || y.Cmp(y0) != 0 {
			t.Fatalf("%s: el punto comprimido no da el mismo", tc.nombre)
		}
		// Con la paridad contraria sale el opuesto, que también es de la curva.
		comprimido[0] ^= 1
		if _, y, ok := tc.curva.leerPunto(comprimido); !ok || new(big.Int).Add(y, y0).Cmp(tc.curva.params.P) != 0 {
			t.Fatalf("%s: la paridad no decide la y", tc.nombre)
		}
	}
}

func TestAppendCertsFromPEM(t *testing.T) {
	b, err := os.ReadFile("testdata/autoridad-p384.crt")
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	if !AppendCertsFromPEM(pool, append([]byte("-----BEGIN NADA-----\nAAAA\n-----END NADA-----\n"), b...)) {
		t.Fatal("no añade la autoridad brainpool")
	}
	if _, err := leerCertificado(t, "firmante-p512.crt").Verify(x509.VerifyOptions{Roots: pool}); err != nil {
		t.Fatalf("la autoridad añadida no sirve de raíz: %v", err)
	}
	// Un bloque con cabeceras (cifrado) no es un certificado, como en x509.
	bloque, _ := pem.Decode(b)
	cifrado := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Headers: map[string]string{"Proc-Type": "4,ENCRYPTED"}, Bytes: bloque.Bytes})
	if AppendCertsFromPEM(x509.NewCertPool(), cifrado) {
		t.Fatal("añade un bloque con cabeceras")
	}
	if AppendCertsFromPEM(x509.NewCertPool(), []byte("sin PEM")) {
		t.Fatal("dice que añadió algo sin haber nada")
	}
	if x509.NewCertPool().AppendCertsFromPEM(b) {
		t.Fatal("x509 ya lee brainpool: este paquete sobra")
	}
}
