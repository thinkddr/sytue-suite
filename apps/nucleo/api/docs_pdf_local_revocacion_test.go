// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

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
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ocsp"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// TestLocalVerifyRevocacionSoloSiSeEnciende: en el dispositivo, la revocación que el PDF
// no trae solo se pregunta en línea si quien monta la edición pone la consulta
// (PDFLocal.Revocacion, el ajuste de la persona); sin ella, ni una petición.
func TestLocalVerifyRevocacionSoloSiSeEnciende(t *testing.T) {
	firmado, consulta, preguntas := firmadoConOCSPLocal(t)
	pdf := motorLocal(t)
	verificar := func() (out struct {
		Firmas            []localpdf.FirmaVerificada `json:"firmas"`
		RevocacionEnLinea bool                       `json:"revocacion_en_linea"`
	},
	) {
		return verificarLocal(t, pdf, firmado)
	}

	if apagada := verificar(); apagada.RevocacionEnLinea || apagada.Firmas[0].Revocacion != "" || preguntas.Load() != 0 {
		t.Fatalf("apagada: en_linea=%v revocacion=%q preguntas=%d", apagada.RevocacionEnLinea, apagada.Firmas[0].Revocacion, preguntas.Load())
	}
	// Encendida en Ajustes, pero sin consulta montada (sin portero): sigue sin salir.
	pdf.ConLocal(PDFLocal{Revocacion: func() *localpdf.RevocacionEnLinea { return nil }})
	if sinMontar := verificar(); sinMontar.RevocacionEnLinea || preguntas.Load() != 0 {
		t.Fatalf("sin consulta montada: en_linea=%v preguntas=%d", sinMontar.RevocacionEnLinea, preguntas.Load())
	}
	pdf.ConLocal(PDFLocal{Revocacion: func() *localpdf.RevocacionEnLinea { return consulta }})
	encendida := verificar()
	f := encendida.Firmas[0]
	if !encendida.RevocacionEnLinea || f.Revocacion != localpdf.RevocacionVigente || f.RevocacionOrigen != "en_linea" || preguntas.Load() != 1 {
		t.Fatalf("encendida: en_linea=%v revocacion=%q origen=%q no_comprobada=%q preguntas=%d",
			encendida.RevocacionEnLinea, f.Revocacion, f.RevocacionOrigen, f.RevocacionNoComprobada, preguntas.Load())
	}
}

// TestLocalLTV: «Añadir validación a largo plazo» en el dispositivo pregunta lo que
// falta solo con la revocación en línea encendida, y lo deja DENTRO: después, sin
// red, la verificación ya lo encuentra.
func TestLocalLTV(t *testing.T) {
	firmado, consulta, preguntas := firmadoConOCSPLocal(t)
	pdf := motorLocal(t)
	ltv := func(campos map[string]string) PDFRespuesta {
		t.Helper()
		r, err := pdf.Motor(t.Context(), "/pdf/ltv", campos, nil, PDFFichero{Nombre: "f.pdf", Datos: firmado})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := ltv(nil); r.Cabecera.Get("X-Sytue-Ltv-En-Linea") != "false" ||
		r.Cabecera.Get("X-Sytue-Ltv-Sin-Revocacion") != "1" || preguntas.Load() != 0 {
		t.Fatalf("apagada: %v, %d preguntas", r.Cabecera, preguntas.Load())
	}
	if _, err := pdf.Motor(t.Context(), "/pdf/ltv", map[string]string{"sellar": "1"}, nil,
		PDFFichero{Nombre: "f.pdf", Datos: firmado}); err == nil {
		t.Error("sellar sin autoridad elegida no se negó")
	}
	pdf.ConLocal(PDFLocal{Revocacion: func() *localpdf.RevocacionEnLinea { return consulta }})
	r := ltv(nil)
	if r.Cabecera.Get("X-Sytue-Ltv-Preguntados") != "1" || r.Cabecera.Get("X-Sytue-Ltv-Sin-Revocacion") != "0" {
		t.Fatalf("encendida: %v", r.Cabecera)
	}
	pdf.ConLocal(PDFLocal{})
	f := verificarLocal(t, pdf, r.Datos).Firmas[0]
	if f.Revocacion != localpdf.RevocacionVigente || f.RevocacionOrigen != "incrustada" {
		t.Errorf("tras LTV, sin red: revocación %q de %q", f.Revocacion, f.RevocacionOrigen)
	}
}

func verificarLocal(t *testing.T, pdf *PDF, firmado []byte) (out struct {
	Firmas            []localpdf.FirmaVerificada `json:"firmas"`
	RevocacionEnLinea bool                       `json:"revocacion_en_linea"`
},
) {
	t.Helper()
	r, err := pdf.Motor(t.Context(), "/pdf/verify", nil, nil, PDFFichero{Nombre: "f.pdf", Datos: firmado})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(r.Datos, &out); err != nil || len(out.Firmas) != 1 {
		t.Fatalf("informe: %s %v", r.Datos, err)
	}
	return out
}

// firmadoConOCSPLocal es un PDF firmado por un certificado cuyo AIA apunta a un
// respondedor de prueba que contesta «bueno» y cuenta las preguntas, con la
// consulta en línea que lo alcanza.
func firmadoConOCSPLocal(t *testing.T) ([]byte, *localpdf.RevocacionEnLinea, *atomic.Int32) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	plantillaCA := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "CA local de prueba"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	derCA, err := x509.CreateCertificate(rand.Reader, plantillaCA, plantillaCA, k.Public(), k)
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := x509.ParseCertificate(derCA)

	preguntas := &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		preguntas.Add(1)
		cod, _ := url.PathUnescape(strings.TrimPrefix(r.URL.Path, "/ocsp/"))
		der, _ := base64.StdEncoding.DecodeString(cod)
		pet, err := ocsp.ParseRequest(der)
		if err != nil {
			http.Error(w, "petición OCSP ilegible", http.StatusBadRequest)
			return
		}
		res, _ := ocsp.CreateResponse(ca, ca, ocsp.Response{
			Status: ocsp.Good, SerialNumber: pet.SerialNumber,
			ThisUpdate: time.Now().Add(-time.Minute), NextUpdate: time.Now().Add(time.Hour),
		}, k)
		_, _ = w.Write(res)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	puerto, _ := strconv.Atoi(u.Port())

	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	hoja := &x509.Certificate{
		SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "Ane Goikoetxea"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageContentCommitment, OCSPServer: []string{srv.URL + "/ocsp"},
	}
	derHoja, err := x509.CreateCertificate(rand.Reader, hoja, ca, &clave.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	w := pdfsimple.Nuevo()
	w.Texto("acta", "F1", 12)
	doc, err := localpdf.LeerPDF(w.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	claveDER, _ := x509.MarshalPKCS8PrivateKey(clave)
	firmado, err := localpdf.FirmarConCertificadoPDF(doc, localpdf.OpcionesFirma{
		CertificadoPEM: append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derHoja}),
			pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derCA})...),
		ClavePEM: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: claveDER}),
	})
	if err != nil {
		t.Fatal(err)
	}
	consulta := localpdf.NuevaRevocacionEnLinea(localpdf.OpcionesRevocacionEnLinea{
		Cliente:    srv.Client(),
		ValidarURL: func(context.Context, string) error { return nil },
		Puertos:    []int{puerto},
	})
	return firmado, consulta, preguntas
}
