// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ocsp"

	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/platform/pkg/ssrfhttp"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// La revocación en línea del SERVICIO: las direcciones las pone el PDF que sube
// cualquiera, así que lo que se prueba aquí es la barrera SSRF de la suite
// (ssrfhttp) montada en el motor. El motor (esquema, puertos, plazos, tamaños,
// OCSP y CRL) se prueba en apps/nucleo/pdf/pdfrevocacionenlinea_test.go.

// respondedorOCSP es una CA y su respondedor de prueba, que contesta «bueno» a
// todo lo que le pregunten y cuenta las preguntas.
type respondedorOCSP struct {
	ca    *x509.Certificate
	clave *ecdsa.PrivateKey
	srv   *httptest.Server
	veces atomic.Int32
}

func nuevoRespondedorOCSP(t *testing.T) *respondedorOCSP {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "CA de revocación de prueba"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, p, p, k.Public(), k)
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := x509.ParseCertificate(der)
	o := &respondedorOCSP{ca: ca, clave: k}
	o.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o.veces.Add(1)
		cod, _ := url.PathUnescape(strings.TrimPrefix(r.URL.Path, "/ocsp/"))
		der, _ := base64.StdEncoding.DecodeString(cod)
		pet, err := ocsp.ParseRequest(der)
		if err != nil {
			http.Error(w, "petición OCSP ilegible", http.StatusBadRequest)
			return
		}
		res, err := ocsp.CreateResponse(o.ca, o.ca, ocsp.Response{
			Status: ocsp.Good, SerialNumber: pet.SerialNumber,
			ThisUpdate: time.Now().Add(-time.Minute), NextUpdate: time.Now().Add(time.Hour),
		}, o.clave)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(res)
	}))
	t.Cleanup(o.srv.Close)
	return o
}

// firmado es un PDF firmado por un certificado de la CA cuyo AIA apunta a `ocsp`,
// con la CA dentro de la firma para que se sepa a quién preguntar.
func (o *respondedorOCSP) firmado(t *testing.T, direccionOCSP string) []byte {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "Ane Goikoetxea"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageContentCommitment, OCSPServer: []string{direccionOCSP},
	}
	der, err := x509.CreateCertificate(rand.Reader, p, o.ca, &k.PublicKey, o.clave)
	if err != nil {
		t.Fatal(err)
	}
	w := pdfsimple.Nuevo()
	w.Texto("acta de la reunión", "F1", 12)
	doc, err := domain.LeerPDF(w.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	claveDER, _ := x509.MarshalPKCS8PrivateKey(k)
	cadena := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: o.ca.Raw})...)
	out, err := domain.FirmarConCertificadoPDF(doc, domain.OpcionesFirma{
		CertificadoPEM: cadena,
		ClavePEM:       pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: claveDER}),
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (o *respondedorOCSP) puerto(t *testing.T) int {
	t.Helper()
	u, _ := url.Parse(o.srv.URL)
	p, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

type informeRevocacion struct {
	Firmas            []domain.FirmaVerificada `json:"firmas"`
	RevocacionEnLinea bool                     `json:"revocacion_en_linea"`
}

func verificarPorLaPuerta(t *testing.T, h *Handler, pdf []byte) informeRevocacion {
	t.Helper()
	rec := httptest.NewRecorder()
	h.pdfVerificar(rec, multipartFirma(t, "ane", "/api/v1/pdf/verify", nil, pdf, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("verify: %d %s", rec.Code, rec.Body)
	}
	var out informeRevocacion
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Firmas) != 1 {
		t.Fatalf("firmas: %+v", out.Firmas)
	}
	return out
}

// soloLoopback deja pasar la IP de httptest y, para todo lo demás, la política de
// producción: así se ve que lo que corta es la barrera y no la falta de red.
func soloLoopback(t *testing.T) {
	t.Helper()
	t.Cleanup(ssrfhttp.SetIPPolicyForTest(func(ip net.IP) bool { return !ip.IsLoopback() && ssrfhttp.IsBlockedIP(ip) }))
}

// TestRevocacionEnLineaPorLaPuerta: apagada (lo de siempre) no se pregunta a nadie;
// encendida, el informe dice «comprobado en línea» y la pantalla sabe que lo está.
func TestRevocacionEnLineaPorLaPuerta(t *testing.T) {
	soloLoopback(t)
	o := nuevoRespondedorOCSP(t)
	pdf := o.firmado(t, o.srv.URL+"/ocsp")

	h := &Handler{firmas: &firmasEnMemoria{}}
	apagada := verificarPorLaPuerta(t, h, pdf)
	f := apagada.Firmas[0]
	if apagada.RevocacionEnLinea || f.Revocacion != "" || f.RevocacionNoComprobada != "" || o.veces.Load() != 0 {
		t.Fatalf("apagada: en_linea=%v revocacion=%q no_comprobada=%q preguntas=%d",
			apagada.RevocacionEnLinea, f.Revocacion, f.RevocacionNoComprobada, o.veces.Load())
	}

	h.revocacion = revocacionEnLinea([]int{o.puerto(t)})
	encendida := verificarPorLaPuerta(t, h, pdf)
	f = encendida.Firmas[0]
	if !encendida.RevocacionEnLinea || f.Revocacion != domain.RevocacionVigente || f.RevocacionOrigen != "en_linea" ||
		f.RevocacionFuente != "ocsp" || o.veces.Load() != 1 {
		t.Fatalf("encendida: en_linea=%v revocacion=%q origen=%q fuente=%q no_comprobada=%q preguntas=%d",
			encendida.RevocacionEnLinea, f.Revocacion, f.RevocacionOrigen, f.RevocacionFuente, f.RevocacionNoComprobada, o.veces.Load())
	}
}

// TestRevocacionEnLineaNoSaleADestinosInternos: con la política de producción, un
// PDF que apunta a este equipo, a la red interna o a los metadatos de la nube no
// consigue ni una petición; la firma queda «no se pudo comprobar en línea», sin
// cambiar su veredicto.
func TestRevocacionEnLineaNoSaleADestinosInternos(t *testing.T) {
	o := nuevoRespondedorOCSP(t)
	puerto := strconv.Itoa(o.puerto(t))
	h := &Handler{firmas: &firmasEnMemoria{}, revocacion: revocacionEnLinea([]int{o.puerto(t), 80, 443})}
	for _, destino := range []string{
		o.srv.URL + "/ocsp",                    // 127.0.0.1, el respondedor de verdad
		"http://localhost:" + puerto + "/ocsp", // un nombre que resuelve a loopback
		"http://[::1]:" + puerto + "/ocsp",
		"http://10.0.0.5/ocsp",
		"http://192.168.1.10/ocsp",
		"http://169.254.169.254/latest/meta-data/",
		"http://100.64.0.1/ocsp",
	} {
		t.Run(destino, func(t *testing.T) {
			inicio := time.Now()
			f := verificarPorLaPuerta(t, h, o.firmado(t, destino)).Firmas[0]
			if f.Revocacion != "" || f.RevocacionNoComprobada != "sin_respuesta" || f.Veredicto == domain.VeredictoInvalida {
				t.Fatalf("revocacion=%q no_comprobada=%q veredicto=%s", f.Revocacion, f.RevocacionNoComprobada, f.Veredicto)
			}
			if o.veces.Load() != 0 {
				t.Fatalf("llegaron %d preguntas al respondedor interno", o.veces.Load())
			}
			if d := time.Since(inicio); d > 3*time.Second {
				t.Fatalf("tardó %v: se intentó conectar en vez de cortar", d)
			}
		})
	}
}

// TestRevocacionEnLineaRedireccionAInterno: un respondedor «público» que redirige a
// la red interna no la alcanza: cada salto vuelve a pasar por la barrera.
func TestRevocacionEnLineaRedireccionAInterno(t *testing.T) {
	soloLoopback(t)
	o := nuevoRespondedorOCSP(t)
	for _, destino := range []string{"http://10.0.0.5/ocsp", "http://169.254.169.254/latest/meta-data/"} {
		t.Run(destino, func(t *testing.T) {
			salto := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, destino, http.StatusFound)
			}))
			defer salto.Close()
			u, _ := url.Parse(salto.URL)
			p, _ := strconv.Atoi(u.Port())
			h := &Handler{firmas: &firmasEnMemoria{}, revocacion: revocacionEnLinea([]int{p, 80, 443})}
			inicio := time.Now()
			f := verificarPorLaPuerta(t, h, o.firmado(t, salto.URL+"/ocsp")).Firmas[0]
			if f.Revocacion != "" || f.RevocacionNoComprobada != "sin_respuesta" {
				t.Fatalf("revocacion=%q no_comprobada=%q", f.Revocacion, f.RevocacionNoComprobada)
			}
			if d := time.Since(inicio); d > 3*time.Second {
				t.Fatalf("tardó %v: se siguió el salto en vez de cortarlo", d)
			}
		})
	}
}

// TestRevocacionEnLineaSeCortaConLaPeticion: si quien pidió la verificación se va,
// la consulta no sigue por su cuenta.
func TestRevocacionEnLineaSeCortaConLaPeticion(t *testing.T) {
	soloLoopback(t)
	o := nuevoRespondedorOCSP(t)
	pdf := o.firmado(t, o.srv.URL+"/ocsp")
	h := &Handler{firmas: &firmasEnMemoria{}, revocacion: revocacionEnLinea([]int{o.puerto(t)})}
	r := multipartFirma(t, "ane", "/api/v1/pdf/verify", nil, pdf, nil)
	ctx, cancelar := context.WithCancel(r.Context())
	cancelar()
	rec := httptest.NewRecorder()
	h.pdfVerificar(rec, r.WithContext(ctx))
	var out informeRevocacion
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out.Firmas) != 1 {
		t.Fatalf("verify: %d %s", rec.Code, rec.Body)
	}
	if f := out.Firmas[0]; f.RevocacionNoComprobada != "limite" || o.veces.Load() != 0 {
		t.Fatalf("con la petición cancelada: no_comprobada=%q preguntas=%d", f.RevocacionNoComprobada, o.veces.Load())
	}
}
