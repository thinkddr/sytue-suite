// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza"
	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza/listaprueba"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// TestVerificarConLaListaDeLaUE: con la lista encendida pero sin copia, todo sigue
// como sin ella y el informe dice que no está disponible; con copia, la firma es de
// confianza por la lista, con su país y prestador, y el informe da la fecha.
func TestVerificarConLaListaDeLaUE(t *testing.T) {
	cert, clave := certificadoDeFirma(t)
	h := &Handler{firmas: &firmasEnMemoria{}}
	p := preparar(t, h, "irati", cert)
	firma, err := rsa.SignPKCS1v15(rand.Reader, clave, crypto.SHA256, p.Resumen)
	if err != nil {
		t.Fatal(err)
	}
	rec := completar(t, h, "irati", p, p.Preparado, firma, map[string]string{"sin_sello": "1"})
	if rec.Code != http.StatusOK {
		t.Fatalf("completar: %d %s", rec.Code, rec.Body)
	}
	firmado := rec.Body.Bytes()

	type informe struct {
		Firmas  []domain.FirmaVerificada `json:"firmas"`
		Anclas  bool                     `json:"anclas"`
		ListaUE *domain.EstadoListaUE    `json:"lista_ue"`
	}
	pedir := func() (out informe) {
		rec := httptest.NewRecorder()
		h.pdfVerificar(rec, multipartFirma(t, "irati", "/api/v1/pdf/verify", nil, firmado, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("verify: %d %s", rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	if apagada := pedir(); apagada.ListaUE != nil {
		t.Fatalf("lista apagada y el informe habla de ella: %+v", apagada.ListaUE)
	}

	srv := listaprueba.NuevoServidor(t)
	lotl := listaprueba.NuevaClave(t, "Comisión Europea")
	url := listaprueba.Publicar(t, srv, lotl, time.Now().Add(-time.Hour), listaprueba.Pais{
		Codigo: "ES", Clave: listaprueba.NuevaClave(t, "Supervisor ES"),
		Servicios: []listaprueba.Servicio{listaprueba.CA("Prestador ES", cert, time.Date(2016, 7, 1, 0, 0, 0, 0, time.UTC))},
	})
	h.listaUE, err = listaconfianza.Nuevo(listaconfianza.Opciones{URL: url, Anclas: []*x509.Certificate{lotl.Cert}, Cliente: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}

	sinCopia := pedir()
	if sinCopia.Anclas || sinCopia.ListaUE == nil || sinCopia.ListaUE.Disponible ||
		sinCopia.Firmas[0].Confianza != domain.ConfianzaSinAnclas || sinCopia.Firmas[0].Veredicto != domain.VeredictoIndeterminada {
		t.Fatalf("encendida sin copia: anclas %v, lista %+v, firma %+v", sinCopia.Anclas, sinCopia.ListaUE, sinCopia.Firmas[0])
	}

	if err := h.listaUE.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	con := pedir()
	f := con.Firmas[0]
	if !con.Anclas || con.ListaUE == nil || !con.ListaUE.Disponible || con.ListaUE.Copia == "" || con.ListaUE.Paises != 1 {
		t.Fatalf("con copia: anclas %v, lista %+v", con.Anclas, con.ListaUE)
	}
	if f.Veredicto != domain.VeredictoValida || f.FuenteConfianza == nil || f.FuenteConfianza.Tipo != domain.FuenteListaUE ||
		f.FuenteConfianza.Pais != "ES" || f.FuenteConfianza.Prestador != "Prestador ES" {
		t.Fatalf("con copia: veredicto %q, fuente %+v", f.Veredicto, f.FuenteConfianza)
	}
}
