// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"crypto/x509"
	"encoding/json"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza"
	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza/listaprueba"
	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// El motor del dispositivo con la lista de la UE que encendió la persona (ADR 0094):
// sin copia, como sin lista y diciéndolo; con copia, la firma es de confianza por la
// lista; y las raíces del sistema solo si se encienden.
func TestLocalVerifyWithTheEUTrustedList(t *testing.T) {
	pdf := motorLocal(t)
	cert, clave := identidadDePrueba(t)
	prep, err := pdf.PrepararFirma(t.Context(), PDFFichero{Nombre: "c.pdf", Datos: dosPaginas("Contrato", "Firmas")}, "",
		PDFFirmaOpciones{Rect: [4]float64{50, 50, 250, 110}}, [][]byte{cert.Raw})
	if err != nil {
		t.Fatal(err)
	}
	firmado, _, err := pdf.CompletarFirma(t.Context(), prep, firmarComoElSistema(t, clave, prep), PDFFirmaDER, false)
	if err != nil {
		t.Fatal(err)
	}
	type informe struct {
		Firmas  []localpdf.FirmaVerificada `json:"firmas"`
		Anclas  bool                       `json:"anclas"`
		ListaUE *localpdf.EstadoListaUE    `json:"lista_ue"`
	}
	verificar := func() (out informe) {
		r, err := pdf.Motor(t.Context(), "/pdf/verify", nil, nil, PDFFichero{Nombre: "f.pdf", Datos: firmado})
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(r.Datos, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	srv := listaprueba.NuevoServidor(t)
	lotl := listaprueba.NuevaClave(t, "Comisión Europea")
	url := listaprueba.Publicar(t, srv, lotl, time.Now().Add(-time.Hour), listaprueba.Pais{
		Codigo: "PT", Clave: listaprueba.NuevaClave(t, "Supervisor PT"),
		Servicios: []listaprueba.Servicio{listaprueba.CA("Prestador PT", cert, time.Date(2016, 7, 1, 0, 0, 0, 0, time.UTC))},
	})
	almacen, err := listaconfianza.Nuevo(listaconfianza.Opciones{URL: url, Anclas: []*x509.Certificate{lotl.Cert}, Cliente: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	pdf.ConLocal(PDFLocal{ListaUE: func() *listaconfianza.Almacen { return almacen }})

	sinCopia := verificar()
	if sinCopia.Anclas || sinCopia.ListaUE == nil || sinCopia.ListaUE.Disponible || sinCopia.Firmas[0].Confianza != localpdf.ConfianzaSinAnclas {
		t.Fatalf("encendida sin copia: %+v / %+v", sinCopia.ListaUE, sinCopia.Firmas[0])
	}
	if err := almacen.Actualizar(t.Context()); err != nil {
		t.Fatal(err)
	}
	con := verificar()
	f := con.Firmas[0]
	if !con.Anclas || !con.ListaUE.Disponible || f.FuenteConfianza == nil || f.FuenteConfianza.Tipo != localpdf.FuenteListaUE || f.FuenteConfianza.Pais != "PT" {
		t.Fatalf("con copia: %+v / %+v", con.ListaUE, f.FuenteConfianza)
	}

	// Apagada otra vez, y con las raíces del sistema: el informe no habla de la
	// lista, y la firma de prueba no está en el sistema.
	pdf.ConLocal(PDFLocal{RaicesSistema: func() bool { return true }})
	sis := verificar()
	if !sis.Anclas || sis.ListaUE != nil || sis.Firmas[0].Confianza != localpdf.ConfianzaNoConfiable || sis.Firmas[0].Veredicto == localpdf.VeredictoValida {
		t.Fatalf("raíces del sistema: %+v", sis)
	}
}
