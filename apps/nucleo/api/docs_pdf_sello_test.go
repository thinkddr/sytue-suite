// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// servicioDeSello es el servicio de Docs con la autoridad del despliegue: GET dice si la
// tiene y POST le pide el sello, como `pdfSellar`. Guarda los cuerpos que le llegan.
type servicioDeSello struct {
	srv        *httptest.Server
	mu         sync.Mutex
	cuerpos    []string
	disponible bool
	// otraHuella hace que devuelva el sello de otro resumen.
	otraHuella bool
}

func nuevoServicioDeSello(t *testing.T) *servicioDeSello {
	t.Helper()
	var peticiones atomic.Int32
	tsa := autoridadDePrueba(t, &peticiones)
	t.Cleanup(tsa.Close)
	s := &servicioDeSello{disponible: true}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/pdf/timestamp" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodGet {
			s.mu.Lock()
			hay := s.disponible
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"disponible": hay, "autoridad": map[bool]string{true: "tsa.sytue.test"}[hay]})
			return
		}
		cuerpo, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.cuerpos = append(s.cuerpos, string(cuerpo))
		otra := s.otraHuella
		s.mu.Unlock()
		var in struct {
			Resumen []byte `json:"resumen"`
		}
		if json.Unmarshal(cuerpo, &in) != nil || len(in.Resumen) != sha256.Size {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if otra {
			falsa := sha256.Sum256([]byte("otra firma"))
			in.Resumen = falsa[:]
		}
		token, err := localpdf.PedirSello(r.Context(), in.Resumen, localpdf.OpcionesSello{URL: tsa.URL, Timeout: 2 * time.Second})
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string][]byte{"token": token})
	}))
	t.Cleanup(s.srv.Close)
	return s
}

// poner cambia la autoridad del despliegue: si la tiene y si sella otra huella.
func (s *servicioDeSello) poner(disponible, otraHuella bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.disponible, s.otraHuella = disponible, otraHuella
}

func (s *servicioDeSello) llegado() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.cuerpos...)
}

// TestLaFirmaEnLaBovedaLlevaElSelloDelDespliegue: con el Drive en la bóveda, la firma
// con el certificado del sistema y la del fichero llevan el sello de la autoridad del
// despliegue, que se anuncia antes de firmar. Al servicio solo le llega `{resumen}` de
// 32 bytes. Un token de otra huella no se mete (se ofrece seguir sin sello), y sin
// autoridad en el despliegue no se pide nada.
//
// VISTO EN ROJO (2026-12-05): sin PDFLocal.Servicio en la preparación, «la preparación
// anuncia la autoridad del despliegue» con Sello vacío; y con Sellar sin ComprobarSello,
// el token de otra huella se metió en la firma («un sello de otra huella no se mete»).
func TestLaFirmaEnLaBovedaLlevaElSelloDelDespliegue(t *testing.T) {
	servicio := nuevoServicioDeSello(t)
	pdf := motorLocal(t)
	pdf.ConLocal(PDFLocal{Servicio: NewPDFSelloDelServicio(servicio.srv.URL, nil, servicio.srv.Client())})
	cert, clave := identidadDePrueba(t)
	doc := PDFFichero{Nombre: "a.pdf", Datos: dosPaginas("Sellar")}

	prep, err := pdf.PrepararFirma(t.Context(), doc, "", PDFFirmaOpciones{}, [][]byte{cert.Raw})
	if err != nil || prep.Sello != "tsa.sytue.test" {
		t.Fatalf("la preparación anuncia la autoridad del despliegue: %q, %v", prep.Sello, err)
	}
	firmado, sellado, err := pdf.CompletarFirma(t.Context(), prep, firmarComoElSistema(t, clave, prep), PDFFirmaDER, false)
	if err != nil || !sellado {
		t.Fatalf("la firma del sistema va sellada: %v, %v", sellado, err)
	}
	r, err := pdf.Motor(t.Context(), "/pdf/verify", nil, nil, PDFFichero{Nombre: "f.pdf", Datos: firmado})
	var informe struct {
		Firmas []struct {
			Sello *struct {
				Fecha string `json:"fecha"`
			} `json:"sello"`
		} `json:"firmas"`
	}
	if err != nil || json.Unmarshal(r.Datos, &informe) != nil || len(informe.Firmas) != 1 || informe.Firmas[0].Sello == nil {
		t.Fatalf("el sello no quedó en la firma: %s, %v", r.Datos, err)
	}
	// Al servicio solo le llegó el resumen: un campo, 32 bytes.
	for _, c := range servicio.llegado() {
		var campos map[string][]byte
		if json.Unmarshal([]byte(c), &campos) != nil || len(campos) != 1 || len(campos["resumen"]) != sha256.Size {
			t.Fatalf("al servicio le llegó %s", c)
		}
	}

	// La firma con fichero de certificado, también.
	claveDER, err := x509.MarshalECPrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	partes := []PDFParte{
		{Campo: "certificado", Nombre: "c.pem", Datos: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})},
		{Campo: "clave_priv", Nombre: "k.pem", Datos: pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: claveDER})},
	}
	r, err = pdf.Motor(t.Context(), "/pdf/sign", map[string]string{"op": "certificado", "firma": `{"Pagina":0}`}, partes, doc)
	if err != nil || r.Cabecera.Get("X-Sytue-Sello") != "si" {
		t.Fatalf("firma con fichero y sello del despliegue: %v, %v", r.Cabecera, err)
	}
	if v := r.Cabecera.Get("X-Sytue-Sello-Fallido"); v != "" || pdf.SelloDelServicio().Autoridad(t.Context()) != "tsa.sytue.test" {
		t.Fatalf("con el sello puesto se dice que ha fallado (%q), o no se sabe quién sella", v)
	}

	// Un sello de otra huella no se mete: la autoridad cuenta como caída y se puede
	// seguir sin sello con la misma firma.
	servicio.poner(true, true)
	// Con el fichero la firma sale igual, sin él, y se dice: antes salía callada.
	r, err = pdf.Motor(t.Context(), "/pdf/sign", map[string]string{"op": "certificado", "firma": `{"Pagina":0}`}, partes, doc)
	if err != nil || r.Cabecera.Get("X-Sytue-Sello") != "no" || r.Cabecera.Get("X-Sytue-Sello-Fallido") != "true" {
		t.Fatalf("firma con fichero y sello que no vale: %v, %v", r.Cabecera, err)
	}
	prep, err = pdf.PrepararFirma(t.Context(), doc, "", PDFFirmaOpciones{}, [][]byte{cert.Raw})
	if err != nil {
		t.Fatal(err)
	}
	firma := firmarComoElSistema(t, clave, prep)
	if _, sellado, err := pdf.CompletarFirma(t.Context(), prep, firma, PDFFirmaDER, false); !PDFSelloCaido(err) {
		t.Fatalf("un sello de otra huella no se mete: sellado %v, %v", sellado, err)
	}
	if _, sellado, err := pdf.CompletarFirma(t.Context(), prep, firma, PDFFirmaDER, true); err != nil || sellado {
		t.Fatalf("se sigue sin sello: %v, %v", sellado, err)
	}

	// Sin autoridad en el despliegue, la preparación no la anuncia y no se pide sello.
	servicio.poner(false, false)
	antes := len(servicio.llegado())
	prep, err = pdf.PrepararFirma(t.Context(), doc, "", PDFFirmaOpciones{}, [][]byte{cert.Raw})
	if err != nil || prep.Sello != "" {
		t.Fatalf("sin autoridad: %q, %v", prep.Sello, err)
	}
	if _, sellado, err := pdf.CompletarFirma(t.Context(), prep, firmarComoElSistema(t, clave, prep), PDFFirmaDER, false); err != nil || sellado || len(servicio.llegado()) != antes {
		t.Fatalf("sin autoridad no hay sello ni petición: %v, %v", sellado, err)
	}
}
