// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Lo que el verificador tiene que saber leer de los PDF que firmaron OTROS, hace
// años o con otras herramientas: los /SubFilter antiguos de la norma, SHA-1, los
// datos de revocación incrustados y los formularios que se rellenan después de
// firmar. Las firmas se fabrican aquí a mano, byte a byte, y no con el firmador
// de la casa: si firmar y verificar compartieran un malentendido, pasarían los
// dos.
package pdf

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/hex"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ocsp"
)

// autoridadConCRL es una CA que además puede firmar listas de revocación, como
// las de verdad.
func autoridadConCRL(t *testing.T, nombre string) autoridadDePrueba {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: nombre},
		NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: time.Now().Add(10 * 365 * 24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		SubjectKeyId: []byte{1, 2, 3, 4},
	}
	der, err := x509.CreateCertificate(rand.Reader, p, p, clave.Public(), clave)
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := x509.ParseCertificate(der)
	return autoridadDePrueba{ca: ca, clave: clave}
}

// emitirRSA es emitir con clave RSA: las firmas antiguas son RSA.
func (a autoridadDePrueba) emitirRSA(t *testing.T, cn string) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return a.emitirParaClave(t, cn, clave), clave
}

// claveRSACortaDePrueba fabrica a mano una clave RSA de `bits` bits: rsa.GenerateKey
// ya no las da por debajo de 1024, que es justo lo que se prueba.
func claveRSACortaDePrueba(t *testing.T, bits int) *rsa.PrivateKey {
	t.Helper()
	e := big.NewInt(65537)
	uno := big.NewInt(1)
	for {
		p, err := rand.Prime(rand.Reader, bits/2)
		if err != nil {
			t.Fatal(err)
		}
		q, err := rand.Prime(rand.Reader, bits/2)
		if err != nil {
			t.Fatal(err)
		}
		n := new(big.Int).Mul(p, q)
		phi := new(big.Int).Mul(new(big.Int).Sub(p, uno), new(big.Int).Sub(q, uno))
		d := new(big.Int).ModInverse(e, phi)
		if p.Cmp(q) == 0 || n.BitLen() != bits || d == nil {
			continue
		}
		return &rsa.PrivateKey{N: n, E: 65537, D: d, Primes: []*big.Int{p, q}}
	}
}

// firmarPKCS1AMano es RSASSA-PKCS1-v1_5 de libro (RFC 8017 §8.2.1), porque
// crypto/rsa no firma con una clave de menos de 1024 bits. El DigestInfo se escribe
// con asn1 y no con la tabla del verificador: así se contrastan.
func firmarPKCS1AMano(t *testing.T, clave *rsa.PrivateKey, h crypto.Hash, resumen []byte) []byte {
	t.Helper()
	oid := oidSHA256
	if h == crypto.SHA1 {
		oid = oidSHA1Prueba
	}
	info, err := asn1.Marshal(struct {
		Algoritmo pkix.AlgorithmIdentifier
		Resumen   []byte
	}{pkix.AlgorithmIdentifier{Algorithm: oid, Parameters: asn1.NullRawValue}, resumen})
	if err != nil {
		t.Fatal(err)
	}
	k := (clave.N.BitLen() + 7) / 8
	em := make([]byte, k)
	em[1] = 1
	for i := 2; i < k-len(info)-1; i++ {
		em[i] = 0xFF
	}
	copy(em[k-len(info):], info)
	return new(big.Int).Exp(new(big.Int).SetBytes(em), clave.D, clave.N).FillBytes(make([]byte, k))
}

// emitirParaClave emite un certificado de firma de esta CA para la clave dada.
func (a autoridadDePrueba) emitirParaClave(t *testing.T, cn string, clave *rsa.PrivateKey) *x509.Certificate {
	t.Helper()
	serie, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	p := &x509.Certificate{
		SerialNumber: serie, Subject: pkix.Name{CommonName: cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(365 * 24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageContentCommitment,
	}
	der, err := x509.CreateCertificate(rand.Reader, p, a.ca, clave.Public(), a.clave)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

var oidSHA1Prueba = asn1.ObjectIdentifier{1, 3, 14, 3, 2, 26}

// cmsAMano arma un SignedData RSA con el resumen pedido. Con `dentro` lleva ese
// contenido encapsulado (adbe.pkcs7.sha1); sin él es desprendido sobre `contenido`.
// `crls` va en el campo crls del SignedData.
func cmsAMano(t *testing.T, cert, ca *x509.Certificate, clave *rsa.PrivateKey, h crypto.Hash, contenido, dentro []byte, crls ...[]byte) []byte {
	t.Helper()
	oidH := oidSHA256
	if h == crypto.SHA1 {
		oidH = oidSHA1Prueba
	}
	algH := pkix.AlgorithmIdentifier{Algorithm: oidH, Parameters: asn1.NullRawValue}
	resumir := func(b []byte) []byte {
		r := h.New()
		r.Write(b)
		return r.Sum(nil)
	}
	firmado := contenido
	datos := contenidoConDatos{Tipo: oidDatosCMS}
	if dentro != nil {
		firmado = dentro
		sobre, _ := asn1.Marshal(dentro)
		datos.Datos = asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: sobre}
	}
	tipo, _ := asn1.Marshal(oidDatosCMS)
	resumenDER, _ := asn1.Marshal(resumir(firmado))
	atributos, err := ordenarComoDER([]atributo{
		{Tipo: oidTipoContenido, Valores: []asn1.RawValue{{FullBytes: tipo}}},
		{Tipo: oidResumen, Valores: []asn1.RawValue{{FullBytes: resumenDER}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	porFirmar, _ := derDeAtributos(atributos)
	var firma []byte
	if clave.N.BitLen() < 1024 {
		firma = firmarPKCS1AMano(t, clave, h, resumir(porFirmar))
	} else if firma, err = rsa.SignPKCS1v15(rand.Reader, clave, h, resumir(porFirmar)); err != nil {
		t.Fatal(err)
	}
	cuerpo := struct {
		Version   int
		Algs      []pkix.AlgorithmIdentifier `asn1:"set"`
		Contenido contenidoConDatos
		Certs     asn1.RawValue  `asn1:"optional,tag:0"`
		CRLs      asn1.RawValue  `asn1:"optional,tag:1"`
		Firmantes []infoFirmante `asn1:"set"`
	}{
		Version: 1, Algs: []pkix.AlgorithmIdentifier{algH}, Contenido: datos,
		Certs: asn1.RawValue{
			Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true,
			Bytes: append(append([]byte(nil), cert.Raw...), ca.Raw...),
		},
		Firmantes: []infoFirmante{{
			Version:           1,
			Emisor:            emisorYSerie{Emisor: asn1.RawValue{FullBytes: cert.RawIssuer}, Serie: cert.SerialNumber},
			AlgoritmoResumen:  algH,
			AtributosFirmados: atributos,
			AlgoritmoFirma:    pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}, Parameters: asn1.NullRawValue},
			Firma:             firma,
		}},
	}
	if len(crls) > 0 {
		cuerpo.CRLs = asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 1, IsCompound: true, Bytes: bytes.Join(crls, nil)}
	}
	der, err := asn1.Marshal(cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	out, err := asn1.Marshal(contenidoInfo{Tipo: oidFirmadoPKCS7, Contenido: asn1.RawValue{
		Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: der,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// pdfFirmadoAMano escribe un PDF de una página con una firma del /SubFilter
// pedido. `firmar` recibe los dos tramos de /ByteRange y devuelve lo que va en
// /Contents. `extraSig` son claves de más del diccionario de firma (/Cert);
// `extraCatalogo` y `extraObjs`, del catálogo (/DSS) con sus objetos, numerados
// desde el 7.
func pdfFirmadoAMano(t *testing.T, subfiltro, extraSig, extraCatalogo string, extraObjs []string, firmar func([]byte) []byte) []byte {
	t.Helper()
	const hueco = 16384
	objs := append([]string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] /SigFlags 3 >> ` + extraCatalogo + ` >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [5 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Firma1) /Rect [0 0 0 0] /F 132 /P 3 0 R /V 6 0 R >>`,
		`<< /Type /Sig /Filter /Adobe.PPKLite /SubFilter /` + subfiltro + ` ` + extraSig +
			` /ByteRange [0 AAAAAAAAAA BBBBBBBBBB CCCCCCCCCC] /Contents <` + strings.Repeat("0", hueco) + `> >>`,
	}, extraObjs...)
	buf := pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
	h0 := bytes.Index(buf, []byte("/Contents <")) + len("/Contents ")
	h1 := h0 + hueco + 2
	for marca, v := range map[string]int{"AAAAAAAAAA": h0, "BBBBBBBBBB": h1, "CCCCCCCCCC": len(buf) - h1} {
		buf = bytes.Replace(buf, []byte(marca), fmt.Appendf(nil, "%010d", v), 1)
	}
	contenido := append(append([]byte{}, buf[:h0]...), buf[h1:]...)
	der := firmar(contenido)
	if len(der)*2 > hueco {
		t.Fatalf("la firma (%d bytes) no cabe en el hueco", len(der))
	}
	hex.Encode(buf[h0+1:], der)
	return buf
}

// escenarioLegado es una CA, un firmante RSA y la hora de la verificación.
type escenarioLegado struct {
	ca    autoridadDePrueba
	cert  *x509.Certificate
	clave *rsa.PrivateKey
}

func nuevoEscenarioLegado(t *testing.T) escenarioLegado {
	t.Helper()
	ca := autoridadConCRL(t, "CA antigua de prueba")
	cert, clave := ca.emitirRSA(t, "Firmante de 2012")
	return escenarioLegado{ca: ca, cert: cert, clave: clave}
}

func (e escenarioLegado) opciones() OpcionesVerificacion {
	return OpcionesVerificacion{Anclas: e.ca.anclas(), Ahora: time.Now()}
}

func (e escenarioLegado) desprendida(t *testing.T, h crypto.Hash, crls ...[]byte) func([]byte) []byte {
	return func(contenido []byte) []byte {
		return cmsAMano(t, e.cert, e.ca.ca, e.clave, h, contenido, nil, crls...)
	}
}

// Una firma con SHA-1 se comprueba —quién firmó y que los bytes son los mismos—,
// pero no sale válida: sale indeterminada y dice por qué. Antes salía «formato»,
// «no se sabe comprobar», para cualquier PDF firmado antes de 2016.
func TestVerificarFirmaSHA1EsIntegraPeroDebil(t *testing.T) {
	e := nuevoEscenarioLegado(t)
	pdf := pdfFirmadoAMano(t, "adbe.pkcs7.detached", "", "", nil, e.desprendida(t, crypto.SHA1))
	f := unaFirma(t, verificar(t, pdf, e.opciones()))
	if !f.Integra || f.Veredicto != VeredictoIndeterminada || !slices.Contains(f.Motivos, MotivoAlgoritmoDebil) {
		t.Fatalf("SHA-1: integra=%v veredicto=%s motivos=%v; quería íntegra, indeterminada y algoritmo_debil", f.Integra, f.Veredicto, f.Motivos)
	}
	if f.Confianza != ConfianzaConfiable || f.Firmante == nil || f.Firmante.Sujeto != "Firmante de 2012" {
		t.Errorf("firmante = %+v, confianza = %s", f.Firmante, f.Confianza)
	}

	// La misma firma con SHA-256 es válida a secas: lo débil era el resumen.
	pdf = pdfFirmadoAMano(t, "adbe.pkcs7.detached", "", "", nil, e.desprendida(t, crypto.SHA256))
	if f := unaFirma(t, verificar(t, pdf, e.opciones())); f.Veredicto != VeredictoValida {
		t.Errorf("SHA-256: veredicto=%s motivos=%v; quería válida", f.Veredicto, f.Motivos)
	}

	// Y débil no es crédula: un byte cambiado dentro de lo firmado sigue siendo
	// «no es lo que se firmó».
	pdf = pdfFirmadoAMano(t, "adbe.pkcs7.detached", "", "", nil, e.desprendida(t, crypto.SHA1))
	pdf[bytes.Index(pdf, []byte("/MediaBox [0 0 300"))+len("/MediaBox [0 0 3")] = '9'
	if f := unaFirma(t, verificar(t, pdf, e.opciones())); f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoIntegridad) {
		t.Errorf("manipulado: veredicto=%s motivos=%v; quería inválida por integridad", f.Veredicto, f.Motivos)
	}
}

// Una clave RSA de menos de 1024 bits, de las de antes de 2010: crypto/rsa ni la
// mira, y la firma salía «no es lo que se firmó» con el documento intacto. Ahora
// se comprueba y sale como SHA-1: íntegra, indeterminada y algoritmo_debil.
func TestVerificarClaveRSACortaEsIntegraPeroDebil(t *testing.T) {
	ca := autoridadConCRL(t, "CA antigua de prueba")
	clave := claveRSACortaDePrueba(t, 512)
	e := escenarioLegado{ca: ca, cert: ca.emitirParaClave(t, "Firmante de 2004", clave), clave: clave}
	for _, h := range []crypto.Hash{crypto.SHA256, crypto.SHA1} {
		pdf := pdfFirmadoAMano(t, "adbe.pkcs7.detached", "", "", nil, e.desprendida(t, h))
		f := unaFirma(t, verificar(t, pdf, e.opciones()))
		if !f.Integra || f.Veredicto != VeredictoIndeterminada || !slices.Contains(f.Motivos, MotivoAlgoritmoDebil) {
			t.Fatalf("%v: integra=%v veredicto=%s motivos=%v; quería íntegra, indeterminada y algoritmo_debil", h, f.Integra, f.Veredicto, f.Motivos)
		}
		if f.Confianza != ConfianzaConfiable || f.Firmante == nil || f.Firmante.Sujeto != "Firmante de 2004" {
			t.Errorf("%v: firmante = %+v, confianza = %s", h, f.Firmante, f.Confianza)
		}
		pdf[bytes.Index(pdf, []byte("/MediaBox [0 0 300"))+len("/MediaBox [0 0 3")] = '9'
		if f := unaFirma(t, verificar(t, pdf, e.opciones())); f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoIntegridad) {
			t.Errorf("%v manipulado: veredicto=%s motivos=%v; quería inválida por integridad", h, f.Veredicto, f.Motivos)
		}
	}

	// Y en /adbe.x509.rsa_sha1, que no pasa por el CMS.
	cert := "/Cert [<" + hex.EncodeToString(e.cert.Raw) + "> <" + hex.EncodeToString(ca.ca.Raw) + ">]"
	pdf := pdfFirmadoAMano(t, "adbe.x509.rsa_sha1", cert, "", nil, func(contenido []byte) []byte {
		r := sha256.Sum256(contenido)
		der, _ := asn1.Marshal(firmarPKCS1AMano(t, clave, crypto.SHA256, r[:]))
		return der
	})
	f := unaFirma(t, verificar(t, pdf, e.opciones()))
	if !f.Integra || f.Veredicto != VeredictoIndeterminada || !slices.Contains(f.Motivos, MotivoAlgoritmoDebil) {
		t.Fatalf("x509.rsa_sha1: integra=%v veredicto=%s motivos=%v", f.Integra, f.Veredicto, f.Motivos)
	}
}

// /SubFilter /adbe.pkcs7.sha1: el CMS lleva dentro el SHA-1 de los dos tramos.
func TestVerificarPKCS7SHA1(t *testing.T) {
	e := nuevoEscenarioLegado(t)
	firmar := func(contenido []byte) []byte {
		r := crypto.SHA1.New()
		r.Write(contenido)
		// El CMS firma con SHA-256, pero el vínculo con el documento es SHA-1.
		return cmsAMano(t, e.cert, e.ca.ca, e.clave, crypto.SHA256, nil, r.Sum(nil))
	}
	pdf := pdfFirmadoAMano(t, "adbe.pkcs7.sha1", "", "", nil, firmar)
	f := unaFirma(t, verificar(t, pdf, e.opciones()))
	if f.Tipo != "adbe.pkcs7.sha1" || !f.Integra || f.Veredicto != VeredictoIndeterminada || !slices.Contains(f.Motivos, MotivoAlgoritmoDebil) {
		t.Fatalf("tipo=%s integra=%v veredicto=%s motivos=%v", f.Tipo, f.Integra, f.Veredicto, f.Motivos)
	}
	pdf[bytes.Index(pdf, []byte("/MediaBox [0 0 300"))+len("/MediaBox [0 0 3")] = '9'
	if f := unaFirma(t, verificar(t, pdf, e.opciones())); f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoIntegridad) {
		t.Errorf("manipulado: veredicto=%s motivos=%v; quería inválida por integridad", f.Veredicto, f.Motivos)
	}
}

// /SubFilter /adbe.x509.rsa_sha1: firma PKCS#1 a secas y certificados en /Cert. A
// pesar del nombre, también se firmó así con SHA-256: solo SHA-1 es débil.
func TestVerificarX509RSA(t *testing.T) {
	e := nuevoEscenarioLegado(t)
	cert := "/Cert [<" + hex.EncodeToString(e.cert.Raw) + "> <" + hex.EncodeToString(e.ca.ca.Raw) + ">]"
	firmarCon := func(h crypto.Hash) func([]byte) []byte {
		return func(contenido []byte) []byte {
			r := h.New()
			r.Write(contenido)
			firma, err := rsa.SignPKCS1v15(rand.Reader, e.clave, h, r.Sum(nil))
			if err != nil {
				t.Fatal(err)
			}
			der, _ := asn1.Marshal(firma) // el /Contents es un OCTET STRING con la firma
			return der
		}
	}
	for _, c := range []struct {
		h         crypto.Hash
		veredicto string
		debil     bool
	}{{crypto.SHA1, VeredictoIndeterminada, true}, {crypto.SHA256, VeredictoValida, false}} {
		pdf := pdfFirmadoAMano(t, "adbe.x509.rsa_sha1", cert, "", nil, firmarCon(c.h))
		f := unaFirma(t, verificar(t, pdf, e.opciones()))
		if !f.Integra || f.Veredicto != c.veredicto || slices.Contains(f.Motivos, MotivoAlgoritmoDebil) != c.debil {
			t.Errorf("%v: integra=%v veredicto=%s motivos=%v", c.h, f.Integra, f.Veredicto, f.Motivos)
		}
		if f.Firmante == nil || f.Firmante.Sujeto != "Firmante de 2012" {
			t.Errorf("%v: firmante = %+v", c.h, f.Firmante)
		}
		pdf[bytes.Index(pdf, []byte("/MediaBox [0 0 300"))+len("/MediaBox [0 0 3")] = '9'
		if f := unaFirma(t, verificar(t, pdf, e.opciones())); f.Veredicto != VeredictoInvalida {
			t.Errorf("%v manipulado: veredicto=%s motivos=%v", c.h, f.Veredicto, f.Motivos)
		}
	}
	// Sin /Cert no hay con qué comprobar: se dice, no se adivina.
	pdf := pdfFirmadoAMano(t, "adbe.x509.rsa_sha1", "", "", nil, firmarCon(crypto.SHA256))
	if f := unaFirma(t, verificar(t, pdf, e.opciones())); f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoFormato) {
		t.Errorf("sin /Cert: veredicto=%s motivos=%v", f.Veredicto, f.Motivos)
	}
}

func (e escenarioLegado) crl(t *testing.T, ca autoridadDePrueba, revocados ...*big.Int) []byte {
	t.Helper()
	plantilla := &x509.RevocationList{Number: big.NewInt(7), ThisUpdate: time.Now().Add(-time.Minute), NextUpdate: time.Now().Add(24 * time.Hour)}
	for _, s := range revocados {
		plantilla.RevokedCertificateEntries = append(plantilla.RevokedCertificateEntries,
			x509.RevocationListEntry{SerialNumber: s, RevocationTime: time.Now().Add(-30 * time.Minute)})
	}
	firmante, ok := ca.clave.(*ecdsa.PrivateKey)
	if !ok {
		t.Fatal("la CA de prueba no es ECDSA")
	}
	der, err := x509.CreateRevocationList(rand.Reader, plantilla, ca.ca, firmante)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

// La revocación se comprueba con lo que el fichero trae dentro, sin salir a la
// red: una CRL del emisor que nombra al firmante lo da por revocado; una que no
// lo nombra, por vigente; y una CRL fabricada por otro con el mismo nombre no
// cuenta para nada.
func TestVerificarRevocacionIncrustada(t *testing.T) {
	e := nuevoEscenarioLegado(t)
	dss := func(crl []byte) (string, []string) {
		return "/DSS 7 0 R", []string{
			`<< /Type /DSS /CRLs [8 0 R] >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(crl), crl),
		}
	}

	t.Run("revocado en el DSS", func(t *testing.T) {
		cat, objs := dss(e.crl(t, e.ca, e.cert.SerialNumber))
		pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", cat, objs, e.desprendida(t, crypto.SHA256))
		f := unaFirma(t, verificar(t, pdf, e.opciones()))
		if f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoRevocado) || f.Revocacion != RevocacionRevocado || f.RevocacionFecha == "" {
			t.Fatalf("veredicto=%s motivos=%v revocacion=%q %q", f.Veredicto, f.Motivos, f.Revocacion, f.RevocacionFecha)
		}
	})
	t.Run("vigente en el DSS", func(t *testing.T) {
		cat, objs := dss(e.crl(t, e.ca, big.NewInt(424242)))
		pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", cat, objs, e.desprendida(t, crypto.SHA256))
		f := unaFirma(t, verificar(t, pdf, e.opciones()))
		if f.Veredicto != VeredictoValida || f.Revocacion != RevocacionVigente {
			t.Fatalf("veredicto=%s motivos=%v revocacion=%q", f.Veredicto, f.Motivos, f.Revocacion)
		}
	})
	t.Run("revocado en el campo crls de la firma", func(t *testing.T) {
		pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", "", nil, e.desprendida(t, crypto.SHA256, e.crl(t, e.ca, e.cert.SerialNumber)))
		f := unaFirma(t, verificar(t, pdf, e.opciones()))
		if f.Veredicto != VeredictoInvalida || !slices.Contains(f.Motivos, MotivoRevocado) {
			t.Fatalf("veredicto=%s motivos=%v", f.Veredicto, f.Motivos)
		}
	})
	t.Run("una CRL de otro con el mismo nombre no cuenta", func(t *testing.T) {
		impostor := autoridadConCRL(t, "CA antigua de prueba")
		cat, objs := dss(e.crl(t, impostor, e.cert.SerialNumber))
		pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", cat, objs, e.desprendida(t, crypto.SHA256))
		f := unaFirma(t, verificar(t, pdf, e.opciones()))
		if f.Veredicto != VeredictoValida || f.Revocacion != "" {
			t.Fatalf("veredicto=%s motivos=%v revocacion=%q; una CRL ajena no debe tocar el veredicto", f.Veredicto, f.Motivos, f.Revocacion)
		}
	})
	// La defensa de arriba la da la firma de la CRL; esta, la elección del emisor.
	// Sin confianza no hay cadena verificada y los candidatos salen de la propia
	// firma, donde cualquiera pone el certificado que quiera delante del bueno.
	t.Run("el emisor es quien firmó el certificado, no quien se llama igual", func(t *testing.T) {
		impostor := autoridadConCRL(t, "CA antigua de prueba")
		if got := emisorDe(e.cert, []*x509.Certificate{nil, impostor.ca, e.ca.ca}); got != e.ca.ca {
			t.Fatalf("emisorDe eligió a %v", got)
		}
		if got := emisorDe(e.cert, []*x509.Certificate{impostor.ca}); got != nil {
			t.Fatal("emisorDe dio por emisor a un certificado que no firmó al firmante")
		}
	})
	t.Run("sin datos no se decide", func(t *testing.T) {
		pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", "", nil, e.desprendida(t, crypto.SHA256))
		if f := unaFirma(t, verificar(t, pdf, e.opciones())); f.Veredicto != VeredictoValida || f.Revocacion != "" {
			t.Fatalf("veredicto=%s revocacion=%q", f.Veredicto, f.Revocacion)
		}
	})
	t.Run("respuesta OCSP del emisor", func(t *testing.T) {
		firmante, _ := e.ca.clave.(*ecdsa.PrivateKey)
		for estado, quiero := range map[int]string{ocsp.Good: RevocacionVigente, ocsp.Revoked: RevocacionRevocado} {
			resp, err := ocsp.CreateResponse(e.ca.ca, e.ca.ca, ocsp.Response{
				Status: estado, SerialNumber: e.cert.SerialNumber, ThisUpdate: time.Now().Add(-time.Minute),
				NextUpdate: time.Now().Add(time.Hour), RevokedAt: time.Now().Add(-10 * time.Minute),
			}, firmante)
			if err != nil {
				t.Fatal(err)
			}
			pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", "/DSS 7 0 R", []string{
				`<< /Type /DSS /VRI << /ABCD << /OCSP [8 0 R] >> >> >>`,
				fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(resp), resp),
			}, e.desprendida(t, crypto.SHA256))
			f := unaFirma(t, verificar(t, pdf, e.opciones()))
			if f.Revocacion != quiero || (quiero == RevocacionRevocado) != slices.Contains(f.Motivos, MotivoRevocado) {
				t.Errorf("OCSP %d: revocacion=%q motivos=%v", estado, f.Revocacion, f.Motivos)
			}
		}
	})
}

// Rellenar un formulario DESPUÉS de firmarlo es lo que el formulario espera: la
// firma sigue válida y se dice qué campos se rellenaron. Antes salía «modificada»
// (y una certificación /P 2, que lo permite expresamente, salía inválida), cuando
// Acrobat, Foxit y pyHanko la dan por buena. El caso /P 2 no se prueba aquí porque
// el firmador de la casa solo certifica con /P 1: lo cubre la misma rama, que deja
// de contar el relleno como «otros cambios».
func TestVerificarRellenoTrasFirmar(t *testing.T) {
	esc := nuevoEscenario(t)
	id := esc.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	rellenar := func(t *testing.T, firmado []byte) []byte {
		t.Helper()
		salida, err := RellenarFormularioPDF(reabrir(t, firmado), map[string]string{"nombre": "Luis Gil", "acepto": "sí"})
		if err != nil {
			t.Fatalf("rellenar: %v", err)
		}
		return salida
	}

	t.Run("firma corriente", func(t *testing.T) {
		firmado := firmarPara(t, reabrir(t, pdfConFormulario(t)), id, nil)
		f := unaFirma(t, verificar(t, rellenar(t, firmado), esc.opciones(time.Now())))
		if f.Veredicto != VeredictoValida || f.Cambios.Alcance != AlcanceFormulario || !slices.Contains(f.Motivos, MotivoFormularioRelleno) {
			t.Fatalf("veredicto=%s motivos=%v cambios=%+v", f.Veredicto, f.Motivos, f.Cambios)
		}
		if !slices.Equal(f.Cambios.Campos, []string{"acepto", "nombre"}) {
			t.Errorf("campos = %v", f.Cambios.Campos)
		}
	})
	t.Run("cambiar el campo de sitio no es rellenarlo", func(t *testing.T) {
		firmado := firmarPara(t, reabrir(t, pdfConFormulario(t)), id, nil)
		movido := anexarRevision(t, firmado, 5, `<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /TU (Nombre completo) `+
			`/Rect [0 0 300 300] /DA (/Helv 10 Tf 0 g) /Ff 2 /V (Luis) >>`)
		f := unaFirma(t, verificar(t, movido, esc.opciones(time.Now())))
		if f.Veredicto != VeredictoModificada || f.Cambios.Alcance != AlcanceOtros {
			t.Fatalf("veredicto=%s motivos=%v cambios=%+v; un campo que crece hasta tapar la página es un cambio", f.Veredicto, f.Motivos, f.Cambios)
		}
	})
}

// anexarRevision añade una revisión incremental que redefine el objeto `num`.
func anexarRevision(t *testing.T, pdf []byte, num int, cuerpo string, trailerExtra ...string) []byte {
	t.Helper()
	return anexarObjetos(t, pdf, map[int]string{num: cuerpo}, trailerExtra...)
}

// anexarObjetos es anexarRevision con varios objetos en la misma revisión.
func anexarObjetos(t *testing.T, pdf []byte, objs map[int]string, trailerExtra ...string) []byte {
	t.Helper()
	d := reabrir(t, pdf)
	antes, err := offsetDelUltimoXref(pdf)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.Write(pdf)
	b.WriteString("\n")
	nums := slices.Sorted(maps.Keys(objs))
	offs := map[int]int{}
	for _, num := range nums {
		offs[num] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", num, objs[num])
	}
	xref := b.Len()
	raiz, _ := d.trailer["Root"].(pdfRef)
	tam, _ := comoEntero(d.trailer["Size"])
	b.WriteString("xref\n")
	for _, num := range nums {
		fmt.Fprintf(&b, "%d 1\n%010d 00000 n \n", num, offs[num])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root %d 0 R /Prev %d %s>>\nstartxref\n%d\n%%%%EOF\n",
		max(tam, int64(nums[len(nums)-1])+1), raiz.Num, antes, strings.Join(trailerExtra, " "), xref)
	return b.Bytes()
}

// Los campos que una firma bloquea (FieldMDP o el /Lock de su campo) no se pueden
// rellenar después sin que la firma lo acuse.
func TestBloqueoDeCamposDeUnaFirma(t *testing.T) {
	d := &PDFDoc{objs: map[int]pdfObj{}, xref: map[int]xrefEntrada{}}
	nombres := func(ns ...string) pdfArray {
		a := make(pdfArray, 0, len(ns))
		for _, n := range ns {
			a = append(a, pdfString(n))
		}
		return a
	}
	fieldMDP := func(accion string, campos ...string) pdfDict {
		return pdfDict{"Reference": pdfArray{pdfDict{
			"TransformMethod": pdfName("FieldMDP"),
			"TransformParams": pdfDict{"Action": pdfName(accion), "Fields": nombres(campos...)},
		}}}
	}
	for _, c := range []struct {
		que      string
		firma    campoDeFirma
		relleno  []string
		bloquead bool
	}{
		{"sin cerrojo", campoDeFirma{sig: pdfDict{}}, []string{"a"}, false},
		{"All", campoDeFirma{sig: fieldMDP("All")}, []string{"a"}, true},
		{"Include nombrado", campoDeFirma{sig: fieldMDP("Include", "a")}, []string{"a"}, true},
		{"Include otro", campoDeFirma{sig: fieldMDP("Include", "a")}, []string{"b"}, false},
		{"Include el padre", campoDeFirma{sig: fieldMDP("Include", "datos")}, []string{"datos.nif"}, true},
		{"Exclude nombrado", campoDeFirma{sig: fieldMDP("Exclude", "a")}, []string{"a"}, false},
		{"Exclude otro", campoDeFirma{sig: fieldMDP("Exclude", "a")}, []string{"b"}, true},
		{"/Lock del campo", campoDeFirma{sig: pdfDict{}, lock: pdfDict{"Action": pdfName("Include"), "Fields": nombres("a")}}, []string{"a"}, true},
	} {
		if got := d.bloqueaAlguno(c.firma, c.relleno); got != c.bloquead {
			t.Errorf("%s: bloquea=%v, quería %v", c.que, got, c.bloquead)
		}
	}
}
