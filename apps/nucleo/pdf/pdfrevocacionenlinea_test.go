// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La revocación en línea, contra respondedores OCSP y CRL de `httptest`: sin red de
// verdad. La barrera de IP (ssrfhttp) se prueba donde se monta, en services/docs;
// aquí, lo que exige el motor por su cuenta (esquema, puerto, redirecciones, plazos,
// tamaños, presupuesto) y que la barrera que le pasan se consulte en cada salto.
package pdf

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ocsp"
)

// enLinea es un escenario: la CA, un respondedor de prueba y un firmante cuyas
// direcciones apuntan a él.
type enLinea struct {
	ca  autoridadDePrueba
	srv *httptest.Server
	// ocsp y crl contestan; nil = 404.
	ocsp func(w http.ResponseWriter, r *http.Request, pet *ocsp.Request)
	crl  func(w http.ResponseWriter, r *http.Request)
	// pedidas es cada petición que llegó («GET /ocsp/…», «POST /ocsp»).
	mu      sync.Mutex
	pedidas []string
	// barrera son las direcciones que pasaron por ValidarURL.
	barrera []string
}

func nuevoEnLinea(t *testing.T) *enLinea {
	t.Helper()
	e := &enLinea{ca: autoridadConCRL(t, "CA en línea de prueba")}
	e.srv = httptest.NewServer(http.HandlerFunc(e.atender))
	t.Cleanup(e.srv.Close)
	return e
}

func (e *enLinea) atender(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	e.pedidas = append(e.pedidas, r.Method+" "+r.URL.Path)
	ocspF, crlF := e.ocsp, e.crl
	e.mu.Unlock()
	// La ruta se lee CODIFICADA: la petición OCSP por GET va en base64, que trae «/»,
	// y decodificada, http.Redirect le pasaba path.Clean y un «//» suyo llegaba como
	// «/» (TestLasRedireccionesDeLaPruebaNoTocanLaPeticion).
	ruta := r.URL.EscapedPath()
	// /vedado/<ruta> contesta como <ruta>: existe, pero la barrera de la prueba lo veda.
	if resto, ok := strings.CutPrefix(ruta, "/vedado"); ok {
		ruta = resto
	}
	switch {
	case strings.HasPrefix(ruta, "/salto/"):
		// /salto/N/<resto>: redirige a /salto/N-1/<resto>; /salto/0/<resto> es /ocsp/<resto>.
		partes := strings.SplitN(strings.TrimPrefix(ruta, "/salto/"), "/", 2)
		n, _ := strconv.Atoi(partes[0])
		resto := ""
		if len(partes) == 2 {
			resto = partes[1]
		}
		destino := fmt.Sprintf("/salto/%d/%s", n-1, resto)
		if n <= 1 {
			destino = "/ocsp/" + resto
		}
		http.Redirect(w, r, destino, http.StatusFound)
	case strings.HasPrefix(ruta, "/ocsp") && ocspF != nil:
		var der []byte
		if r.Method == http.MethodPost {
			der, _ = io.ReadAll(r.Body)
		} else {
			cod, _ := url.PathUnescape(strings.TrimPrefix(ruta, "/ocsp/"))
			der, _ = base64.StdEncoding.DecodeString(cod)
		}
		pet, err := ocsp.ParseRequest(der)
		if err != nil {
			http.Error(w, "petición OCSP ilegible", http.StatusBadRequest)
			return
		}
		ocspF(w, r, pet)
	case ruta == "/crl" && crlF != nil:
		crlF(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (e *enLinea) vistas() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(e.pedidas)
}

// puerto es el del servidor de la prueba, que no es ni el 80 ni el 443.
func (e *enLinea) puerto(t *testing.T) int {
	t.Helper()
	u, _ := url.Parse(e.srv.URL)
	p, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// consultor admite el puerto de la prueba y anota lo que pasa por la barrera, que
// rechaza las IP privadas y de enlace local salvo la de este equipo (la del
// servidor de la prueba) y, para ver que su «no» se respeta, /vedado/.
func (e *enLinea) consultor(t *testing.T, ajustar ...func(*OpcionesRevocacionEnLinea)) *RevocacionEnLinea {
	t.Helper()
	o := OpcionesRevocacionEnLinea{
		Cliente: e.srv.Client(),
		ValidarURL: func(_ context.Context, d string) error {
			e.mu.Lock()
			e.barrera = append(e.barrera, d)
			e.mu.Unlock()
			u, err := url.Parse(d)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(u.Hostname()); ip != nil && !ip.IsLoopback() &&
				(ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()) {
				return errors.New("barrera de la prueba: destino interno")
			}
			if strings.HasPrefix(u.Path, "/vedado/") {
				return errors.New("barrera de la prueba: destino vedado")
			}
			return nil
		},
		Puertos: []int{e.puerto(t)},
	}
	for _, f := range ajustar {
		f(&o)
	}
	r := NuevaRevocacionEnLinea(o)
	if r == nil {
		t.Fatal("NuevaRevocacionEnLinea devolvió nil con cliente y barrera")
	}
	return r
}

// firmante emite un certificado RSA de la CA con estas direcciones de revocación.
func (e *enLinea) firmante(t *testing.T, ocsps, crls []string) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	serie, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	p := &x509.Certificate{
		SerialNumber: serie, Subject: pkix.Name{CommonName: "Firmante en línea"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:   x509.KeyUsageDigitalSignature | x509.KeyUsageContentCommitment,
		OCSPServer: ocsps, CRLDistributionPoints: crls,
	}
	der, err := x509.CreateCertificate(rand.Reader, p, e.ca.ca, clave.Public(), e.ca.clave)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	return cert, clave
}

// verificarCon firma un PDF con ese firmante (y la CA dentro de la firma, salvo
// sinEmisor) y lo verifica con la consulta en línea de r.
func (e *enLinea) verificarCon(t *testing.T, r *RevocacionEnLinea, cert *x509.Certificate, clave *rsa.PrivateKey, sinEmisor bool) FirmaVerificada {
	t.Helper()
	ca, anclas := e.ca.ca, e.ca.anclas()
	if sinEmisor {
		// Ni en la firma ni en las anclas: la cadena verificada también lo traería.
		ca, anclas = cert, nil
	}
	pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", "", nil, func(contenido []byte) []byte {
		return cmsAMano(t, cert, ca, clave, crypto.SHA256, contenido, nil)
	})
	opts := OpcionesVerificacion{Anclas: anclas, Ahora: time.Now()}
	if r != nil {
		opts.EnLinea = r.Consulta(context.Background())
	}
	return unaFirma(t, verificar(t, pdf, opts))
}

// respuesta es una respuesta OCSP: CertID de `deQuien`, firmada por `firma` con la
// clave `k`; `incluir` va dentro (respondedor delegado).
func respuestaOCSP(t *testing.T, deQuien, firma *x509.Certificate, k crypto.Signer, plantilla ocsp.Response, incluir bool) []byte {
	t.Helper()
	if incluir {
		plantilla.Certificate = firma
	}
	der, err := ocsp.CreateResponse(deQuien, firma, plantilla, k)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func estado(s int, serie *big.Int) ocsp.Response {
	return ocsp.Response{
		Status: s, SerialNumber: serie, ThisUpdate: time.Now().Add(-time.Minute), NextUpdate: time.Now().Add(time.Hour),
		RevokedAt: time.Now().Add(-10 * time.Minute), RevocationReason: ocsp.KeyCompromise,
	}
}

// delegado emite un respondedor OCSP de `de`, con o sin id-kp-OCSPSigning, vigente
// hasta `hasta`.
func delegado(t *testing.T, de autoridadDePrueba, eku bool, hasta time.Time) (*x509.Certificate, crypto.Signer) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := &x509.Certificate{
		SerialNumber: big.NewInt(77), Subject: pkix.Name{CommonName: "Respondedor OCSP de prueba"},
		NotBefore: time.Now().Add(-2 * time.Hour), NotAfter: hasta,
		KeyUsage: x509.KeyUsageDigitalSignature,
	}
	if eku {
		p.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageOCSPSigning}
	}
	der, err := x509.CreateCertificate(rand.Reader, p, de.ca, k.Public(), de.clave)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	return c, k
}

func (e *enLinea) contestarOCSP(der func(pet *ocsp.Request) []byte) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ocsp = func(w http.ResponseWriter, _ *http.Request, pet *ocsp.Request) {
		w.Header().Set("Content-Type", "application/ocsp-response")
		_, _ = w.Write(der(pet))
	}
}

func (e *enLinea) contestarCRL(der []byte) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.crl = func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(der) }
}

// crlDe es una CRL de `ca` (o de quien firme) con estos revocados y esta vigencia.
func crlDe(t *testing.T, ca autoridadDePrueba, esta, proxima time.Time, extra []pkix.Extension, revocados ...*big.Int) []byte {
	t.Helper()
	p := &x509.RevocationList{Number: big.NewInt(9), ThisUpdate: esta, NextUpdate: proxima, ExtraExtensions: extra}
	for _, s := range revocados {
		p.RevokedCertificateEntries = append(p.RevokedCertificateEntries,
			x509.RevocationListEntry{SerialNumber: s, RevocationTime: time.Now().Add(-30 * time.Minute), ReasonCode: 4})
	}
	firmante, ok := ca.clave.(*ecdsa.PrivateKey)
	if !ok {
		t.Fatal("la CA de prueba no es ECDSA")
	}
	der, err := x509.CreateRevocationList(rand.Reader, p, ca.ca, firmante)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

// TestRevocacionEnLineaOCSP: lo que dice el respondedor del emisor cuenta, y lo que
// dice cualquier otro, o fuera de plazo, no. Lo que no se puede usar deja la firma
// como estaba y dice por qué.
func TestRevocacionEnLineaOCSP(t *testing.T) {
	e := nuevoEnLinea(t)
	caK := e.ca.clave
	cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, nil)
	impostor := autoridadConCRL(t, "CA en línea de prueba") // mismo nombre, otra clave

	casos := []struct {
		nombre    string
		respuesta func(pet *ocsp.Request) []byte
		revoc     string
		fallo     string
		veredicto string
	}{
		{"bueno", func(*ocsp.Request) []byte {
			return respuestaOCSP(t, e.ca.ca, e.ca.ca, caK, estado(ocsp.Good, cert.SerialNumber), false)
		}, RevocacionVigente, "", VeredictoValida},
		{"revocado", func(*ocsp.Request) []byte {
			return respuestaOCSP(t, e.ca.ca, e.ca.ca, caK, estado(ocsp.Revoked, cert.SerialNumber), false)
		}, RevocacionRevocado, "", VeredictoInvalida},
		{"desconocido", func(*ocsp.Request) []byte {
			return respuestaOCSP(t, e.ca.ca, e.ca.ca, caK, estado(ocsp.Unknown, cert.SerialNumber), false)
		}, "", revocacionNoConcluye, VeredictoValida},
		// El CertID es el bueno; la firma, de otra clave con el mismo nombre.
		{"firma falsa", func(*ocsp.Request) []byte {
			return respuestaOCSP(t, e.ca.ca, impostor.ca, impostor.clave, estado(ocsp.Revoked, cert.SerialNumber), false)
		}, "", revocacionNoConcluye, VeredictoValida},
		// Firmada por la CA, pero el CertID nombra a otro emisor con la misma serie.
		{"CertID de otro emisor", func(*ocsp.Request) []byte {
			return respuestaOCSP(t, impostor.ca, e.ca.ca, caK, estado(ocsp.Revoked, cert.SerialNumber), false)
		}, "", revocacionNoConcluye, VeredictoValida},
		{"delegado con id-kp-OCSPSigning", func(*ocsp.Request) []byte {
			d, k := delegado(t, e.ca, true, time.Now().Add(24*time.Hour))
			return respuestaOCSP(t, e.ca.ca, d, k, estado(ocsp.Good, cert.SerialNumber), true)
		}, RevocacionVigente, "", VeredictoValida},
		// Un certificado cualquiera de la CA no puede hablar por ella.
		{"delegado sin id-kp-OCSPSigning", func(*ocsp.Request) []byte {
			d, k := delegado(t, e.ca, false, time.Now().Add(24*time.Hour))
			return respuestaOCSP(t, e.ca.ca, d, k, estado(ocsp.Revoked, cert.SerialNumber), true)
		}, "", revocacionNoConcluye, VeredictoValida},
		// Ni uno que ya había caducado cuando firmó la respuesta.
		{"delegado caducado", func(*ocsp.Request) []byte {
			d, k := delegado(t, e.ca, true, time.Now().Add(-10*time.Minute))
			return respuestaOCSP(t, e.ca.ca, d, k, estado(ocsp.Revoked, cert.SerialNumber), true)
		}, "", revocacionNoConcluye, VeredictoValida},
		// Ni el de otra CA que se llame igual.
		{"delegado de otra CA", func(*ocsp.Request) []byte {
			d, k := delegado(t, impostor, true, time.Now().Add(24*time.Hour))
			return respuestaOCSP(t, e.ca.ca, d, k, estado(ocsp.Revoked, cert.SerialNumber), true)
		}, "", revocacionNoConcluye, VeredictoValida},
		{"caducada", func(*ocsp.Request) []byte {
			r := estado(ocsp.Revoked, cert.SerialNumber)
			r.ThisUpdate, r.NextUpdate = time.Now().Add(-48*time.Hour), time.Now().Add(-24*time.Hour)
			return respuestaOCSP(t, e.ca.ca, e.ca.ca, caK, r, false)
		}, "", revocacionNoConcluye, VeredictoValida},
		{"del futuro", func(*ocsp.Request) []byte {
			r := estado(ocsp.Revoked, cert.SerialNumber)
			r.ThisUpdate, r.NextUpdate = time.Now().Add(time.Hour), time.Now().Add(2*time.Hour)
			return respuestaOCSP(t, e.ca.ca, e.ca.ca, caK, r, false)
		}, "", revocacionNoConcluye, VeredictoValida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e.contestarOCSP(c.respuesta)
			f := e.verificarCon(t, e.consultor(t), cert, clave, false)
			if f.Revocacion != c.revoc || f.RevocacionNoComprobada != c.fallo || f.Veredicto != c.veredicto {
				t.Fatalf("revocacion=%q no_comprobada=%q veredicto=%s motivos=%v; quiero %q %q %s",
					f.Revocacion, f.RevocacionNoComprobada, f.Veredicto, f.Motivos, c.revoc, c.fallo, c.veredicto)
			}
			if c.revoc != "" && (f.RevocacionOrigen != origenEnLinea || f.RevocacionFuente != fuenteOCSP || f.RevocacionFecha == "") {
				t.Errorf("origen=%q fuente=%q fecha=%q", f.RevocacionOrigen, f.RevocacionFuente, f.RevocacionFecha)
			}
			if c.revoc == RevocacionRevocado && (!slices.Contains(f.Motivos, MotivoRevocado) || f.RevocacionMotivo != "clave_comprometida") {
				t.Errorf("motivos=%v motivo de la baja=%q", f.Motivos, f.RevocacionMotivo)
			}
		})
	}
}

// TestOCSPPorGETYPorPOST: la petición corta va por GET (RFC 5019, cacheable); si el
// respondedor no atiende GET, se repite por POST.
func TestOCSPPorGETYPorPOST(t *testing.T) {
	e := nuevoEnLinea(t)
	cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, nil)
	bueno := respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Good, cert.SerialNumber), false)
	e.mu.Lock()
	e.ocsp = func(w http.ResponseWriter, r *http.Request, pet *ocsp.Request) {
		if pet.SerialNumber.Cmp(cert.SerialNumber) != 0 {
			t.Errorf("piden por la serie %v", pet.SerialNumber)
		}
		_, _ = w.Write(bueno)
	}
	e.mu.Unlock()
	if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.Revocacion != RevocacionVigente {
		t.Fatalf("GET: revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
	}
	if v := e.vistas(); len(v) != 1 || !strings.HasPrefix(v[0], "GET /ocsp/") {
		t.Fatalf("por GET: %v", v)
	}

	e.mu.Lock()
	e.pedidas = nil
	e.ocsp = func(w http.ResponseWriter, r *http.Request, _ *ocsp.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "solo POST", http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Content-Type") != "application/ocsp-request" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		_, _ = w.Write(bueno)
	}
	e.mu.Unlock()
	if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.Revocacion != RevocacionVigente {
		t.Fatalf("POST: revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
	}
	if v := e.vistas(); len(v) != 2 || v[1] != "POST /ocsp" {
		t.Fatalf("tras el 405: %v", v)
	}
}

// TestRevocacionEnLineaCRL: sin OCSP, la CRL del punto de distribución. Cuenta la
// del emisor, vigente y completa.
func TestRevocacionEnLineaCRL(t *testing.T) {
	e := nuevoEnLinea(t)
	cert, clave := e.firmante(t, nil, []string{e.srv.URL + "/crl"})
	impostor := autoridadConCRL(t, "CA en línea de prueba")
	ahora := time.Now()
	delta := pkix.Extension{Id: asn1.ObjectIdentifier{2, 5, 29, 27}, Critical: true, Value: []byte{2, 1, 8}}

	casos := []struct {
		nombre string
		crl    []byte
		revoc  string
		fallo  string
	}{
		{"buena", crlDe(t, e.ca, ahora.Add(-time.Minute), ahora.Add(time.Hour), nil, big.NewInt(1)), RevocacionVigente, ""},
		{"revocada", crlDe(t, e.ca, ahora.Add(-time.Minute), ahora.Add(time.Hour), nil, cert.SerialNumber), RevocacionRevocado, ""},
		{"caducada", crlDe(t, e.ca, ahora.Add(-48*time.Hour), ahora.Add(-24*time.Hour), nil, cert.SerialNumber), "", revocacionNoConcluye},
		{"firmada por otro", crlDe(t, impostor, ahora.Add(-time.Minute), ahora.Add(time.Hour), nil, cert.SerialNumber), "", revocacionNoConcluye},
		// Una delta no dice nada de quien no aparece en ella.
		{"delta sin él", crlDe(t, e.ca, ahora.Add(-time.Minute), ahora.Add(time.Hour), []pkix.Extension{delta}), "", revocacionNoConcluye},
		{"basura", []byte("no es una CRL"), "", revocacionNoConcluye},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e.contestarCRL(c.crl)
			f := e.verificarCon(t, e.consultor(t), cert, clave, false)
			if f.Revocacion != c.revoc || f.RevocacionNoComprobada != c.fallo {
				t.Fatalf("revocacion=%q no_comprobada=%q motivos=%v; quiero %q %q", f.Revocacion, f.RevocacionNoComprobada, f.Motivos, c.revoc, c.fallo)
			}
			if c.revoc != "" && (f.RevocacionOrigen != origenEnLinea || f.RevocacionFuente != fuenteCRL) {
				t.Errorf("origen=%q fuente=%q", f.RevocacionOrigen, f.RevocacionFuente)
			}
			if c.revoc == RevocacionRevocado && (f.Veredicto != VeredictoInvalida || f.RevocacionMotivo != "sustituido") {
				t.Errorf("veredicto=%s motivo=%q", f.Veredicto, f.RevocacionMotivo)
			}
			if c.revoc == "" && f.Veredicto != VeredictoValida {
				t.Errorf("lo que no se pudo comprobar cambió el veredicto: %s %v", f.Veredicto, f.Motivos)
			}
		})
	}
}

// TestCRLCompleta: una CRL que no nombra al certificado solo lo da por vigente si
// habla de todos los de su clase: un issuingDistributionPoint que la parte (por
// motivos, por tipo de certificado, indirecta) o una extensión crítica que no se
// entiende la dejan sin decidir.
func TestCRLCompleta(t *testing.T) {
	e := nuevoEnLinea(t)
	cert, _ := e.firmante(t, nil, nil)
	ahora := time.Now()
	campo := func(tag int, compuesto bool, datos []byte) []byte {
		der, err := asn1.Marshal(asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: tag, IsCompound: compuesto, Bytes: datos})
		if err != nil {
			t.Fatal(err)
		}
		return der
	}
	idp := func(campos ...[]byte) []pkix.Extension {
		der, err := asn1.Marshal(asn1.RawValue{Tag: asn1.TagSequence, IsCompound: true, Bytes: bytes.Join(campos, nil)})
		if err != nil {
			t.Fatal(err)
		}
		return []pkix.Extension{{Id: oidPuntoDistribucionEmisor, Critical: true, Value: der}}
	}
	cierto := []byte{0xff}
	punto := campo(0, true, campo(0, true, campo(6, false, []byte("http://crl.ejemplo.eu/ca.crl"))))
	casos := []struct {
		nombre   string
		extra    []pkix.Extension
		entradas []x509.RevocationListEntry
		completa bool
		// deCA: se pregunta por una CA (la propia) en vez de por el firmante.
		deCA bool
	}{
		{"sin extensiones", nil, nil, true, false},
		{"solo con su punto de distribución", idp(punto), nil, true, false},
		{"solo de usuarios, y él lo es", idp(punto, campo(1, false, cierto)), nil, true, false},
		{"solo de CA", idp(campo(2, false, cierto)), nil, false, false},
		{"solo de usuarios, y es una CA", idp(campo(1, false, cierto)), nil, false, true},
		{"solo de CA, y lo es", idp(campo(2, false, cierto)), nil, true, true},
		{"solo algunos motivos", idp(campo(3, false, []byte{0x07, 0x80})), nil, false, false},
		{"indirecta", idp(campo(4, false, cierto)), nil, false, false},
		{"solo de atributos", idp(campo(5, false, cierto)), nil, false, false},
		{"issuingDistributionPoint ilegible", []pkix.Extension{{Id: oidPuntoDistribucionEmisor, Critical: true, Value: []byte{1, 2, 3}}}, nil, false, false},
		{"extensión crítica desconocida", []pkix.Extension{{Id: asn1.ObjectIdentifier{1, 2, 3, 4}, Critical: true, Value: []byte{5, 0}}}, nil, false, false},
		{"entrada con extensión crítica", nil, []x509.RevocationListEntry{{
			SerialNumber: big.NewInt(1), RevocationTime: ahora.Add(-time.Hour),
			ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 29}, Critical: true, Value: []byte{0x30, 0}}},
		}}, false, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			sobre := cert
			if c.deCA {
				sobre = e.ca.ca
			}
			p := &x509.RevocationList{
				Number: big.NewInt(3), ThisUpdate: ahora.Add(-time.Minute), NextUpdate: ahora.Add(time.Hour),
				ExtraExtensions: c.extra, RevokedCertificateEntries: c.entradas,
			}
			der, err := x509.CreateRevocationList(rand.Reader, p, e.ca.ca, e.ca.clave)
			if err != nil {
				t.Fatal(err)
			}
			x := segunCRL(der, sobre, e.ca.ca)
			if x.fuente != fuenteCRL || !x.baja.IsZero() {
				t.Fatalf("fuente=%q baja=%v", x.fuente, x.baja)
			}
			if completa := !x.vigente.IsZero(); completa != c.completa {
				t.Fatalf("la da por completa: %v, quiero %v", completa, c.completa)
			}
		})
	}
}

// TestLoIncrustadoManda: con datos dentro del PDF no se pregunta a nadie, aunque la
// consulta esté activada.
func TestLoIncrustadoManda(t *testing.T) {
	e := nuevoEnLinea(t)
	cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, []string{e.srv.URL + "/crl"})
	e.contestarOCSP(func(*ocsp.Request) []byte {
		return respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Revoked, cert.SerialNumber), false)
	})
	dentro := crlDe(t, e.ca, time.Now().Add(-time.Minute), time.Now().Add(time.Hour), nil, big.NewInt(1))
	pdf := pdfFirmadoAMano(t, "ETSI.CAdES.detached", "", "", nil, func(contenido []byte) []byte {
		return cmsAMano(t, cert, e.ca.ca, clave, crypto.SHA256, contenido, nil, dentro)
	})
	f := unaFirma(t, verificar(t, pdf, OpcionesVerificacion{Anclas: e.ca.anclas(), EnLinea: e.consultor(t).Consulta(context.Background())}))
	if f.Revocacion != RevocacionVigente || f.RevocacionOrigen != origenIncrustada || f.RevocacionFuente != fuenteCRL {
		t.Fatalf("revocacion=%q origen=%q fuente=%q", f.Revocacion, f.RevocacionOrigen, f.RevocacionFuente)
	}
	if v := e.vistas(); len(v) != 0 {
		t.Fatalf("con datos dentro se preguntó en línea: %v", v)
	}
}

// TestSinConsultaNoSeSaleALaRed: sin EnLinea, como siempre; y sin cliente o sin
// barrera no hay consulta que montar.
func TestSinConsultaNoSeSaleALaRed(t *testing.T) {
	e := nuevoEnLinea(t)
	cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, []string{e.srv.URL + "/crl"})
	f := e.verificarCon(t, nil, cert, clave, false)
	if f.Revocacion != "" || f.RevocacionNoComprobada != "" || len(e.vistas()) != 0 {
		t.Fatalf("revocacion=%q no_comprobada=%q pedidas=%v", f.Revocacion, f.RevocacionNoComprobada, e.vistas())
	}
	if NuevaRevocacionEnLinea(OpcionesRevocacionEnLinea{Cliente: http.DefaultClient}) != nil ||
		NuevaRevocacionEnLinea(OpcionesRevocacionEnLinea{ValidarURL: func(context.Context, string) error { return nil }}) != nil {
		t.Fatal("sin cliente o sin barrera se montó la consulta")
	}
	var nada *RevocacionEnLinea
	if nada.Consulta(context.Background()) != nil {
		t.Fatal("una consulta sin montar preguntaría")
	}
	if f := e.verificarCon(t, e.consultor(t), cert, clave, true); f.RevocacionNoComprobada != revocacionSinEmisor || len(e.vistas()) != 0 {
		t.Fatalf("sin el emisor en el PDF: no_comprobada=%q pedidas=%v", f.RevocacionNoComprobada, e.vistas())
	}
}

// TestDireccionesQueNoSeTocan: el PDF elige las direcciones, así que file:, ldap:,
// otros puertos o credenciales en la URL ni siquiera llegan a la barrera.
func TestDireccionesQueNoSeTocan(t *testing.T) {
	e := nuevoEnLinea(t)
	u, _ := url.Parse(e.srv.URL)
	malas := []string{
		"file:///etc/passwd", "ldap://ldap.ejemplo.eu/cn=CA?certificateRevocationList", "gopher://127.0.0.1/",
		"http://" + u.Hostname() + ":8080/ocsp", "http://ana:secreto@" + u.Host + "/ocsp", "http:///sin-host",
	}
	cert, clave := e.firmante(t, malas, malas)
	f := e.verificarCon(t, e.consultor(t), cert, clave, false)
	if f.RevocacionNoComprobada != revocacionSinDireccion || len(e.vistas()) != 0 || len(e.barrera) != 0 {
		t.Fatalf("no_comprobada=%q pedidas=%v barrera=%v", f.RevocacionNoComprobada, e.vistas(), e.barrera)
	}
	// Lo que la barrera veda no se pide, aunque exista y contestara.
	cert, clave = e.firmante(t, []string{e.srv.URL + "/vedado/ocsp"}, []string{e.srv.URL + "/vedado/crl"})
	e.contestarOCSP(func(*ocsp.Request) []byte {
		return respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Good, cert.SerialNumber), false)
	})
	if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.RevocacionNoComprobada != revocacionSinRespuesta || len(e.vistas()) != 0 {
		t.Fatalf("vedado: revocacion=%q no_comprobada=%q pedidas=%v", f.Revocacion, f.RevocacionNoComprobada, e.vistas())
	}
	// Sin Puertos, solo el 80 y el 443: el de la prueba ya no vale.
	r := NuevaRevocacionEnLinea(OpcionesRevocacionEnLinea{Cliente: e.srv.Client(), ValidarURL: func(context.Context, string) error { return nil }})
	for d, quiero := range map[string]bool{"http://ocsp.ejemplo.eu/": true, "https://ocsp.ejemplo.eu:443/": true, "http://ocsp.ejemplo.eu:80/": true, e.srv.URL + "/ocsp": false} {
		u, _ := url.Parse(d)
		if (r.admitida(u) == nil) != quiero {
			t.Errorf("admitida(%s) != %v", d, quiero)
		}
	}
}

// TestLasRedireccionesDeLaPruebaNoTocanLaPeticion: la petición OCSP por GET viaja
// en base64 dentro de la ruta, y el base64 trae «/». El respondedor de la prueba la
// decodificaba antes de redirigir, y http.Redirect limpia la ruta (path.Clean): un
// «//» del base64 se quedaba en «/», la petición llegaba rota y el GET acababa en
// «sin_respuesta». Pasaba según las claves que tocaran: 3 de cada 400 ejecuciones de
// «dos saltos valen», y una en ci-desktop. VISTO EN ROJO con el respondedor de antes:
// llegaba «GET /ocsp/QUJD/REVG+SA==».
func TestLasRedireccionesDeLaPruebaNoTocanLaPeticion(t *testing.T) {
	e := nuevoEnLinea(t)
	const cod = "QUJD//REVG+SA=="
	resp, err := e.srv.Client().Get(e.srv.URL + "/salto/2/" + url.QueryEscape(cod))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if v := e.vistas(); len(v) != 3 || v[2] != "GET /ocsp/"+cod {
		t.Fatalf("pedidas=%q; la última tenía que ser «GET /ocsp/%s»", v, cod)
	}
}

// TestRedirecciones: dos saltos como mucho, y cada uno pasa por la barrera y por
// las reglas del motor.
func TestRedirecciones(t *testing.T) {
	e := nuevoEnLinea(t)
	bueno := func(cert *x509.Certificate) func(*ocsp.Request) []byte {
		return func(*ocsp.Request) []byte {
			return respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Good, cert.SerialNumber), false)
		}
	}
	t.Run("dos saltos valen", func(t *testing.T) {
		cert, clave := e.firmante(t, []string{e.srv.URL + "/salto/2"}, nil)
		e.contestarOCSP(bueno(cert))
		e.barrera = nil
		if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.Revocacion != RevocacionVigente {
			t.Fatalf("revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
		}
		if len(e.barrera) != 3 {
			t.Fatalf("la barrera vio %d direcciones, no la de cada salto: %v", len(e.barrera), e.barrera)
		}
	})
	t.Run("tres no", func(t *testing.T) {
		cert, clave := e.firmante(t, []string{e.srv.URL + "/salto/3"}, nil)
		e.contestarOCSP(bueno(cert))
		if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.Revocacion != "" || f.RevocacionNoComprobada != revocacionSinRespuesta {
			t.Fatalf("revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
		}
	})
	// Los destinos que existen (el vedado y el del otro puerto) contestarían «vigente»:
	// si la consulta acaba sin respuesta es porque el salto se cortó.
	otro := httptest.NewServer(http.HandlerFunc(e.atender))
	defer otro.Close()
	puerto := strconv.Itoa(e.puerto(t))
	for _, c := range []struct {
		nombre, destino string
		// laBarreraLoVe: el salto lo corta la barrera (y no antes el motor).
		laBarreraLoVe bool
	}{
		{"a una IP privada", "http://10.0.0.5:" + puerto + "/ocsp", true},
		{"a los metadatos de la nube", "http://169.254.169.254:" + puerto + "/ocsp", true},
		{"a un destino que la veda", e.srv.URL + "/vedado/ocsp", true},
		{"a un puerto que no se admite", otro.URL + "/ocsp", false},
		{"a un fichero", "file:///etc/passwd", false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, c.destino+strings.TrimPrefix(r.URL.EscapedPath(), "/ocsp"), http.StatusFound)
			}))
			defer srv.Close()
			u, _ := url.Parse(srv.URL)
			p, _ := strconv.Atoi(u.Port())
			cert, clave := e.firmante(t, []string{srv.URL + "/ocsp"}, nil)
			e.contestarOCSP(bueno(cert))
			e.mu.Lock()
			e.barrera, e.pedidas = nil, nil
			e.mu.Unlock()
			r := e.consultor(t, func(o *OpcionesRevocacionEnLinea) { o.Puertos = append(o.Puertos, p) })
			inicio := time.Now()
			if f := e.verificarCon(t, r, cert, clave, false); f.Revocacion != "" || f.RevocacionNoComprobada != revocacionSinRespuesta {
				t.Fatalf("revocacion=%q no_comprobada=%q pedidas=%v", f.Revocacion, f.RevocacionNoComprobada, e.vistas())
			}
			if time.Since(inicio) > 3*time.Second {
				t.Fatalf("tardó %v: se intentó conectar en vez de cortar", time.Since(inicio))
			}
			if v := e.vistas(); len(v) != 0 {
				t.Fatalf("el salto llegó a su destino: %v", v)
			}
			e.mu.Lock()
			vio := slices.ContainsFunc(e.barrera, func(b string) bool { return strings.HasPrefix(b, c.destino) })
			e.mu.Unlock()
			if vio != c.laBarreraLoVe {
				t.Fatalf("la barrera vio el salto: %v, quiero %v (%v)", vio, c.laBarreraLoVe, e.barrera)
			}
		})
	}
}

// TestLimitesDeLaConsulta: tamaño de la respuesta, plazo por petición, consultas y
// plazo por documento.
func TestLimitesDeLaConsulta(t *testing.T) {
	t.Run("OCSP demasiado grande", func(t *testing.T) {
		e := nuevoEnLinea(t)
		cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, nil)
		bueno := respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Good, cert.SerialNumber), false)
		e.contestarOCSP(func(*ocsp.Request) []byte { return append(bueno, make([]byte, maxRespuestaOCSP)...) })
		if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.Revocacion != "" || f.RevocacionNoComprobada != revocacionSinRespuesta {
			t.Fatalf("revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
		}
	})
	t.Run("CRL demasiado grande", func(t *testing.T) {
		e := nuevoEnLinea(t)
		cert, clave := e.firmante(t, nil, []string{e.srv.URL + "/crl"})
		var escritos atomic.Int64
		hecho := make(chan struct{})
		e.mu.Lock()
		e.crl = func(w http.ResponseWriter, _ *http.Request) {
			defer close(hecho)
			// Sin Content-Length: el corte lo da la lectura, no la cabecera.
			trozo := make([]byte, 1<<20)
			for range 64 {
				n, err := w.Write(trozo)
				escritos.Add(int64(n))
				if err != nil {
					return
				}
			}
		}
		e.mu.Unlock()
		if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.RevocacionNoComprobada != revocacionSinRespuesta {
			t.Fatalf("revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
		}
		select {
		case <-hecho:
		case <-time.After(10 * time.Second):
			t.Fatal("el servidor sigue escribiendo")
		}
		// Lo que pasa del tope queda en los búferes del sistema, no en la memoria del
		// proceso: la lectura se corta en 10 MiB y la conexión se cierra.
		if n := escritos.Load(); n >= 48<<20 {
			t.Fatalf("se leyeron %d MiB de una CRL de 64: la lectura no se corta en el tope", n>>20)
		}
	})
	t.Run("Content-Length que no cabe", func(t *testing.T) {
		e := nuevoEnLinea(t)
		cert, clave := e.firmante(t, nil, []string{e.srv.URL + "/crl"})
		e.mu.Lock()
		e.crl = func(w http.ResponseWriter, r *http.Request) {
			// Anuncia más de lo admitido y no manda nada: se corta sin esperar al cuerpo.
			w.Header().Set("Content-Length", strconv.Itoa(maxRespuestaCRL+1))
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			select {
			case <-time.After(10 * time.Second):
			case <-r.Context().Done():
			}
		}
		e.mu.Unlock()
		inicio := time.Now()
		if f := e.verificarCon(t, e.consultor(t), cert, clave, false); f.RevocacionNoComprobada != revocacionSinRespuesta {
			t.Fatalf("revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
		}
		if d := time.Since(inicio); d > 3*time.Second {
			t.Fatalf("esperó %v a un cuerpo que ya se sabía demasiado grande", d)
		}
	})
	t.Run("respondedor colgado", func(t *testing.T) {
		e := nuevoEnLinea(t)
		cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, nil)
		e.mu.Lock()
		e.ocsp = func(w http.ResponseWriter, r *http.Request, _ *ocsp.Request) {
			select {
			case <-time.After(10 * time.Second):
			case <-r.Context().Done():
			}
		}
		e.mu.Unlock()
		r := e.consultor(t, func(o *OpcionesRevocacionEnLinea) { o.PlazoPeticion = 200 * time.Millisecond })
		inicio := time.Now()
		f := e.verificarCon(t, r, cert, clave, false)
		if f.RevocacionNoComprobada != revocacionSinRespuesta || f.Revocacion != "" || f.Veredicto != VeredictoValida {
			t.Fatalf("revocacion=%q no_comprobada=%q veredicto=%s", f.Revocacion, f.RevocacionNoComprobada, f.Veredicto)
		}
		if d := time.Since(inicio); d > 3*time.Second {
			t.Fatalf("esperó %v a un respondedor colgado", d)
		}
	})
	t.Run("consultas por documento", func(t *testing.T) {
		e := nuevoEnLinea(t)
		cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp", e.srv.URL + "/ocsp/otra"}, []string{e.srv.URL + "/crl"})
		r := e.consultor(t, func(o *OpcionesRevocacionEnLinea) { o.MaxConsultas = 2 })
		if f := e.verificarCon(t, r, cert, clave, false); f.RevocacionNoComprobada != revocacionLimite {
			t.Fatalf("no_comprobada=%q", f.RevocacionNoComprobada)
		}
		if v := e.vistas(); len(v) != 2 {
			t.Fatalf("con dos consultas por documento se hicieron %d: %v", len(v), v)
		}
	})
	t.Run("plazo por documento", func(t *testing.T) {
		e := nuevoEnLinea(t)
		cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, []string{e.srv.URL + "/crl"})
		e.mu.Lock()
		e.ocsp = func(_ http.ResponseWriter, r *http.Request, _ *ocsp.Request) {
			select {
			case <-time.After(10 * time.Second):
			case <-r.Context().Done():
			}
		}
		e.mu.Unlock()
		r := e.consultor(t, func(o *OpcionesRevocacionEnLinea) { o.PlazoDocumento = 300 * time.Millisecond })
		inicio := time.Now()
		if f := e.verificarCon(t, r, cert, clave, false); f.RevocacionNoComprobada != revocacionLimite {
			t.Fatalf("no_comprobada=%q", f.RevocacionNoComprobada)
		}
		if d := time.Since(inicio); d > 3*time.Second {
			t.Fatalf("el documento esperó %v", d)
		}
		if v := e.vistas(); slices.Contains(v, "GET /crl") {
			t.Fatalf("pasado el plazo se siguió preguntando: %v", v)
		}
	})
}

// TestLoSabidoSeRecuerda: el mismo certificado no se pregunta dos veces mientras su
// respuesta vale, y se vuelve a preguntar cuando deja de valer.
func TestLoSabidoSeRecuerda(t *testing.T) {
	e := nuevoEnLinea(t)
	cert, clave := e.firmante(t, []string{e.srv.URL + "/ocsp"}, nil)
	var veces atomic.Int32
	bueno := respuestaOCSP(t, e.ca.ca, e.ca.ca, e.ca.clave, estado(ocsp.Good, cert.SerialNumber), false)
	e.contestarOCSP(func(*ocsp.Request) []byte { veces.Add(1); return bueno })
	r := e.consultor(t)
	for i := range 3 {
		if f := e.verificarCon(t, r, cert, clave, false); f.Revocacion != RevocacionVigente {
			t.Fatalf("vuelta %d: revocacion=%q no_comprobada=%q", i, f.Revocacion, f.RevocacionNoComprobada)
		}
	}
	if veces.Load() != 1 {
		t.Fatalf("se preguntó %d veces por lo mismo", veces.Load())
	}
	// Pasado su nextUpdate (una hora), se pregunta otra vez.
	r.reloj = func() time.Time { return time.Now().Add(2 * time.Hour) }
	_ = e.verificarCon(t, r, cert, clave, false)
	if veces.Load() != 2 {
		t.Fatalf("caducada la respuesta, se preguntó %d veces en total", veces.Load())
	}
	// Y la caché no pasa de su tope.
	r.reloj = time.Now
	r.maxGuarda = 3
	for i := range 10 {
		r.recordar(claveRevocacion{serie: strconv.Itoa(i)}, datoRevocacion{esta: time.Now(), proxima: time.Now().Add(time.Hour)})
	}
	if n := len(r.guardados); n > 3 {
		t.Fatalf("la caché tiene %d entradas con un tope de 3", n)
	}
}

// TestLoQueDecideEnLinea: un dato sin fuente (no se autenticó) no decide aunque
// traiga fechas; un «no revocado» de hoy sobre un certificado ya caducado tampoco
// (las CRL sacan a los caducados); una baja, sí.
func TestLoQueDecideEnLinea(t *testing.T) {
	e := nuevoEnLinea(t)
	q := e.consultor(t).Consulta(context.Background())
	ahora := time.Now()
	caducado := &x509.Certificate{NotAfter: ahora.Add(-time.Hour)}
	bueno := datoRevocacion{fuente: fuenteOCSP, vigente: ahora, esta: ahora, proxima: ahora.Add(time.Hour)}
	sinFuente := bueno
	sinFuente.fuente = ""
	if _, err := q.decide(sinFuente, &x509.Certificate{NotAfter: ahora.Add(time.Hour)}); !errors.Is(err, errNoConcluyente) {
		t.Fatalf("un dato sin fuente decidió: err=%v", err)
	}
	if _, err := q.decide(bueno, caducado); !errors.Is(err, errNoConcluyente) {
		t.Fatalf("«no revocado» de un caducado: err=%v", err)
	}
	baja := datoRevocacion{fuente: fuenteOCSP, baja: ahora.Add(-48 * time.Hour), esta: ahora, proxima: ahora.Add(time.Hour)}
	if _, err := q.decide(baja, caducado); err != nil {
		t.Fatalf("la baja de un caducado sí cuenta: %v", err)
	}
	if _, err := q.decide(bueno, &x509.Certificate{NotAfter: ahora.Add(time.Hour)}); err != nil {
		t.Fatalf("«no revocado» de un vigente: %v", err)
	}
}
