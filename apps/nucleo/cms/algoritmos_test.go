// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto"
	"crypto/dsa" //nolint:staticcheck // SA1019: solo para comprobar lo que firmaron otros.
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha3"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"testing"
	"time"
)

// Lo de testdata/algoritmos-* lo firmó OpenSSL (generar-algoritmos.sh) con lo que
// crypto/x509 no comprueba y las pruebas de firma de iText traían: SHA3-256 y
// RIPEMD-160 con PKCS#1 v1.5, DSA y una clave RSA declarada id-RSASSA-PSS. Antes
// salían todas «formato».
func TestAlgoritmosDeOpenSSL(t *testing.T) {
	contenido, err := os.ReadFile("testdata/algoritmos-contenido.txt")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("testdata/algoritmos-autoridad.crt")
	if err != nil {
		t.Fatal(err)
	}
	bloque, _ := pem.Decode(b)
	autoridad, err := x509.ParseCertificate(bloque.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	anclas := x509.NewCertPool()
	anclas.AddCert(autoridad)

	for _, c := range []struct {
		fichero, firmante string
		debil             bool // RIPEMD-160: como SHA-1, solo en lo recibido y marcada
	}{
		{"rsa-sha3-256", "rsa", false},
		{"rsa-ripemd160", "rsa", true},
		{"dsa-sha256", "dsa", false},
		{"clavepss-sha256", "pss", false},
	} {
		t.Run(c.fichero, func(t *testing.T) {
			der, err := os.ReadFile("testdata/algoritmos-" + c.fichero + ".p7s")
			if err != nil {
				t.Fatal(err)
			}
			sig, err := InspectRecibida(der, contenido)
			if err != nil {
				t.Fatalf("no se lee: %v", err)
			}
			if sig.Signer.Subject.CommonName != "Firmante "+c.firmante || sig.ResumenDebil != c.debil || sig.ClaveCorta {
				t.Fatalf("firmante %q, resumen débil %v, clave corta %v",
					sig.Signer.Subject.CommonName, sig.ResumenDebil, sig.ClaveCorta)
			}
			otro := bytes.Replace(contenido, []byte("Firmado"), []byte("Firmada"), 1)
			if _, err := InspectRecibida(der, otro); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("otro contenido: %v", err)
			}
			falsa := bytes.Clone(der)
			falsa[len(falsa)-5] ^= 1
			if _, err := InspectRecibida(falsa, contenido); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("firma tocada: %v", err)
			}

			// Fuera de lo recibido, RIPEMD-160 no; el resto, con su cadena.
			_, err = Verify(der, contenido, x509.VerifyOptions{Roots: anclas})
			switch {
			case c.debil && (err == nil || errors.Is(err, ErrNoCorresponde)):
				t.Fatalf("la suite tiene que rechazar RIPEMD-160 sin darla por manipulada: %v", err)
			case !c.debil && err != nil:
				t.Fatalf("no se verifica: %v", err)
			}
		})
	}
}

// firmaCon monta una firma CMS desprendida con el resumen h, cuyo OID es
// oidResumen, y el algoritmo de firma alg; `firmar` firma el resumen de los
// atributos.
func firmaCon(t *testing.T, cert *x509.Certificate, contenido []byte, h crypto.Hash, oidResumen asn1.ObjectIdentifier,
	alg algorithmIdentifier, firmar func(resumen []byte) ([]byte, error),
) []byte {
	t.Helper()
	attrs, err := signedAttributes(cert, resumir(h, contenido), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	setDER, err := asn1.MarshalWithParams(attrs, "set")
	if err != nil {
		t.Fatal(err)
	}
	firma, err := firmar(resumir(h, setDER))
	if err != nil {
		t.Fatal(err)
	}
	sid, err := asn1.Marshal(issuerAndSerial{Issuer: asn1.RawValue{FullBytes: cert.RawIssuer}, Serial: cert.SerialNumber})
	if err != nil {
		t.Fatal(err)
	}
	return empaquetar(t, signedData{
		Version:          1,
		DigestAlgorithms: []algorithmIdentifier{{Algorithm: oidResumen}},
		EncapContentInfo: encapContentInfo{ContentType: oidData},
		Certificates:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: cert.Raw},
		SignerInfos: []signerInfo{{
			Version:            1,
			SID:                asn1.RawValue{FullBytes: sid},
			DigestAlgorithm:    algorithmIdentifier{Algorithm: oidResumen},
			SignedAttrs:        asn1.RawValue{FullBytes: retag(setDER, 0xa0)},
			SignatureAlgorithm: alg,
			Signature:          firma,
		}},
	})
}

// SHA-3 con ECDSA y con RSASSA-PSS (ISO/TS 32001), que iText trae y OpenSSL 3.0
// no sabe firmar en CMS. crypto/x509 no los comprueba.
func TestSHA3ConECDSAYPSS(t *testing.T) {
	contenido := []byte("contenido firmado con SHA-3")
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certEC := certificadoDe(t, "Firmante ECDSA", ec, x509.KeyUsageDigitalSignature).cert
	certRSA := certificadoDe(t, "Firmante RSA", rs, x509.KeyUsageDigitalSignature).cert
	conPSS := func(h crypto.Hash, oid asn1.ObjectIdentifier) algorithmIdentifier {
		return algorithmIdentifier{Algorithm: oidRSAPSS, Parameters: paramsPSS(t, oid, oid, h.Size(), 1)}
	}
	firmarPSS := func(h crypto.Hash) func([]byte) ([]byte, error) {
		return func(r []byte) ([]byte, error) {
			return rsa.SignPSS(rand.Reader, rs, h, r, &rsa.PSSOptions{SaltLength: h.Size(), Hash: h})
		}
	}
	firmarEC := func(r []byte) ([]byte, error) { return ecdsa.SignASN1(rand.Reader, ec, r) }

	for _, c := range []struct {
		nombre string
		der    []byte
	}{
		{"ECDSA con SHA3-256", firmaCon(t, certEC, contenido, crypto.SHA3_256, oidSHA3_256,
			algorithmIdentifier{Algorithm: asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 3, 10}}, firmarEC)},
		{"ECDSA con SHA3-512", firmaCon(t, certEC, contenido, crypto.SHA3_512, oidSHA3_512,
			algorithmIdentifier{Algorithm: asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 3, 12}}, firmarEC)},
		{"RSASSA-PSS con SHA3-256", firmaCon(t, certRSA, contenido, crypto.SHA3_256, oidSHA3_256,
			conPSS(crypto.SHA3_256, oidSHA3_256), firmarPSS(crypto.SHA3_256))},
		{"RSASSA-PSS con SHA3-384", firmaCon(t, certRSA, contenido, crypto.SHA3_384, oidSHA3_384,
			conPSS(crypto.SHA3_384, oidSHA3_384), firmarPSS(crypto.SHA3_384))},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			for nombre, inspeccionar := range map[string]func([]byte, []byte) (*Signature, error){
				"recibida": InspectRecibida, "suite": Inspect,
			} {
				sig, err := inspeccionar(c.der, contenido)
				if err != nil {
					t.Fatalf("%s: no se lee: %v", nombre, err)
				}
				if sig.Debil() {
					t.Fatalf("%s: SHA-3 no es débil", nombre)
				}
				if _, err := inspeccionar(c.der, []byte("otro contenido")); !errors.Is(err, ErrNoCorresponde) {
					t.Fatalf("%s: otro contenido: %v", nombre, err)
				}
				falsa := bytes.Clone(c.der)
				falsa[len(falsa)-5] ^= 1
				if _, err := inspeccionar(falsa, contenido); !errors.Is(err, ErrNoCorresponde) {
					t.Fatalf("%s: firma tocada: %v", nombre, err)
				}
			}
		})
	}
}

// emisorCon codifica un Name con solo el CN, en la cadena de ASN.1 `tipo`.
func emisorCon(t *testing.T, tipo int, cn string) []byte {
	t.Helper()
	valor, err := asn1.Marshal(asn1.RawValue{Tag: tipo, Bytes: []byte(cn)})
	if err != nil {
		t.Fatal(err)
	}
	der, err := asn1.Marshal(pkix.RDNSequence{{{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: asn1.RawValue{FullBytes: valor}}}})
	if err != nil {
		t.Fatal(err)
	}
	return der
}

// El emisor del SignerInfo puede venir con otra codificación que el del
// certificado: iText lo prueba con «C=BY» en UTF8String y PrintableString
// (signatureWithNameEncodingDifferences.pdf). RFC 5280 §7.1 compara lo que
// dicen, sin mayúsculas ni espacios de más.
func TestEmisorConOtraCodificacion(t *testing.T) {
	contenido := []byte("contenido firmado")
	sd, cert := firmaDePrueba(t, contenido)
	if !bytes.Equal(emisorCon(t, asn1.TagPrintableString, "Firmante de prueba"), cert.RawIssuer) {
		t.Fatal("el emisor de prueba no se codifica como el del certificado")
	}
	for _, c := range []struct {
		nombre string
		tipo   int
		cn     string
		serie  int64
		quiero bool
	}{
		{"los mismos bytes", asn1.TagPrintableString, "Firmante de prueba", 77, true},
		{"en UTF8String", asn1.TagUTF8String, "Firmante de prueba", 77, true},
		{"con mayúsculas y espacios de más", asn1.TagUTF8String, "  FIRMANTE   de Prueba ", 77, true},
		{"otro nombre", asn1.TagUTF8String, "Firmante de otra", 77, false},
		{"otra serie", asn1.TagUTF8String, "Firmante de prueba", 78, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			sid, err := asn1.Marshal(issuerAndSerial{
				Issuer: asn1.RawValue{FullBytes: emisorCon(t, c.tipo, c.cn)}, Serial: big.NewInt(c.serie),
			})
			if err != nil {
				t.Fatal(err)
			}
			sd.SignerInfos[0].SID = asn1.RawValue{FullBytes: sid}
			sig, err := Inspect(empaquetar(t, sd), contenido)
			if c.quiero && (err != nil || !sig.Signer.Equal(cert)) {
				t.Fatalf("no se encuentra el firmante: %v", err)
			}
			if !c.quiero && err == nil {
				t.Fatal("se aceptó un firmante que no es")
			}
		})
	}
}

// parametrosDSACortos busca un grupo DSA de 512 bits: crypto/dsa no genera de
// menos de 1024, y es lo que hay que ver rechazado fuera de lo recibido.
func parametrosDSACortos(t *testing.T) dsa.Parameters {
	t.Helper()
	uno := big.NewInt(1)
	q, err := rand.Prime(rand.Reader, 160)
	if err != nil {
		t.Fatal(err)
	}
	tope := new(big.Int).Lsh(uno, 351)
	for {
		k, err := rand.Int(rand.Reader, tope)
		if err != nil {
			t.Fatal(err)
		}
		p := new(big.Int).Lsh(new(big.Int).Mul(k, q), 1)
		p.Add(p, uno)
		if p.BitLen() != 512 || !p.ProbablyPrime(20) {
			continue
		}
		e := new(big.Int).Div(new(big.Int).Sub(p, uno), q)
		for h := int64(2); ; h++ {
			if g := new(big.Int).Exp(big.NewInt(h), e, p); g.Cmp(uno) != 0 {
				return dsa.Parameters{P: p, Q: q, G: g}
			}
		}
	}
}

// Una clave DSA de menos de 1024 bits es como una RSA corta: en lo recibido se
// comprueba y se marca débil; en la suite, no se admite.
func TestClaveDSACorta(t *testing.T) {
	var clave dsa.PrivateKey
	clave.Parameters = parametrosDSACortos(t)
	if err := dsa.GenerateKey(&clave, rand.Reader); err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{PublicKey: &clave.PublicKey}
	datos := []byte("atributos firmados")
	r, s, err := dsa.Sign(rand.Reader, &clave, resumir(crypto.SHA256, datos)[:20])
	if err != nil {
		t.Fatal(err)
	}
	firma, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		t.Fatal(err)
	}
	si := signerInfo{
		SignatureAlgorithm: algorithmIdentifier{Algorithm: asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 3, 2}},
		Signature:          firma,
	}
	if !claveDebil(cert) {
		t.Fatal("una clave DSA de 512 bits tiene que salir débil")
	}
	if err := comprobarValorDe(cert, si, crypto.SHA256, datos, true); err != nil {
		t.Fatalf("lo recibido la comprueba: %v", err)
	}
	if err := comprobarValorDe(cert, si, crypto.SHA256, []byte("otros datos"), true); !errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("otros datos: %v", err)
	}
	if err := comprobarValorDe(cert, si, crypto.SHA256, datos, false); err == nil || errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("la suite no la admite, y no por manipulada: %v", err)
	}
}

// El certificado que nombra signing-certificate-v2 puede venir resumido con
// SHAKE256, que es como iText lo hace con un firmante Ed448: el algoritmo va
// entero, no solo su OID, porque SHAKE256 lleva el largo aparte.
func TestCertificadoDeFirmaResumidoConSHAKE256(t *testing.T) {
	_, cert := firmaDePrueba(t, []byte("contenido firmado"))
	atributos := func(resumen []byte) []attribute {
		der, err := asn1.Marshal(signingCertificateV2{Certs: []essCertIDv2{{
			HashAlgorithm: algorithmIdentifier{Algorithm: oidSHAKE256}, CertHash: resumen,
		}}})
		if err != nil {
			t.Fatal(err)
		}
		return []attribute{{Type: oidSigningCertV2, Values: set(der)}}
	}
	bueno := sha3.SumSHAKE256(cert.Raw, 64)
	if _, err := checkSigningCertificate(atributos(bueno), cert, false); err != nil {
		t.Fatalf("con SHAKE256: %v", err)
	}
	otro := bytes.Clone(bueno)
	otro[0] ^= 1
	if _, err := checkSigningCertificate(atributos(otro), cert, false); !errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("otro certificado: %v", err)
	}
}
