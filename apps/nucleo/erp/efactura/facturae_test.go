// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package efactura

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/erp/dominio"
)

func emisorPrueba() Parte {
	return Parte{
		Nombre: "Acme Ibérica SL", NIF: "B12345678",
		Direccion: "Gran Vía 1", CP: "28013", Ciudad: "Madrid", Pais: "ES",
	}
}

func receptorPrueba() *Parte {
	return &Parte{
		Nombre: "Cliente Demo SL", NIF: "B87654321",
		Direccion: "Calle Mayor 10", CP: "28013", Ciudad: "Madrid", Pais: "ES",
	}
}

// hijosXML devuelve los nombres locales de los hijos directos del primer elemento
// cuyo nombre local sea `objetivo`. Sirve para vigilar el orden estricto de las
// secuencias del XSD de Facturae 3.2.2.
func hijosXML(t *testing.T, cuerpo []byte, objetivo string) []string {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(cuerpo))
	dentro := false
	prof := 0
	var hijos []string
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("XML inválido: %v\n%s", err, cuerpo)
		}
		switch x := tok.(type) {
		case xml.StartElement:
			if !dentro {
				if x.Name.Local == objetivo {
					dentro = true
					prof = 1
				}
				continue
			}
			if prof == 1 {
				hijos = append(hijos, x.Name.Local)
			}
			prof++
		case xml.EndElement:
			if dentro {
				prof--
				if prof == 0 {
					return hijos
				}
			}
		}
	}
	return hijos
}

func TestFacturaeVencimiento(t *testing.T) {
	// Sin vencimiento: no aparece PaymentDetails (un bloque vacío invalida el XSD).
	sinVence, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
		Numero: "FV-2026-00001", Fecha: "2026-05-04", Base: 10000, IVA: 2100,
	})
	if err != nil {
		t.Fatal(err)
	}
	xmlSin, err := sinVence.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(xmlSin), "PaymentDetails") {
		t.Fatalf("sin vencimiento no debe aparecer PaymentDetails:\n%s", xmlSin)
	}

	// Con vencimiento pendiente: PaymentDetails con fecha, importe exigible y medio de pago.
	for _, caso := range []struct {
		nombre     string
		estado     string
		venc       string
		medio      string
		wantFecha  string
		wantImport string
		wantMedio  string
	}{
		{"pendiente por defecto", "confirmado", "2026-06-03", "", "2026-06-03", "121.00", "13"},
		{"pendiente efectivo", "confirmado", " 2026-06-03 ", "efectivo", "2026-06-03", "121.00", "01"},
		{"pendiente tarjeta RFC3339", "confirmado", "2026-06-03T00:00:00Z", "tarjeta", "2026-06-03", "121.00", "19"},
		{"pagada cuadra con exigible 0.00", "pagado", "2026-06-03", "tarjeta", "2026-06-03", "0.00", "19"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			doc, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
				Numero: "FV-2026-00002", Fecha: "2026-05-04", Vencimiento: caso.venc,
				Estado: caso.estado, MedioPago: caso.medio, Base: 10000, IVA: 2100,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(doc.Factura.Vencimientos) != 1 {
				t.Fatalf("vencimientos = %+v, quiero 1", doc.Factura.Vencimientos)
			}
			v := doc.Factura.Vencimientos[0]
			if v.Fecha != caso.wantFecha || v.Importe != caso.wantImport || v.MedioPago != caso.wantMedio {
				t.Fatalf("vencimiento = %+v, quiero fecha=%s importe=%s medio=%s",
					v, caso.wantFecha, caso.wantImport, caso.wantMedio)
			}
			if v.Importe != doc.Factura.Exigible {
				t.Errorf("InstallmentAmount (%s) != TotalExecutableAmount (%s)", v.Importe, doc.Factura.Exigible)
			}
			cuerpo, err := doc.Bytes()
			if err != nil {
				t.Fatal(err)
			}
			// Ida y vuelta: Leer recupera el vencimiento desde PaymentDetails.
			leidas, err := Leer(cuerpo)
			if err != nil || len(leidas) != 1 || leidas[0].Vencimiento != caso.wantFecha {
				t.Fatalf("ida y vuelta vencimiento: err=%v leidas=%+v", err, leidas)
			}
		})
	}

	// Fecha de vencimiento inválida se rechaza antes de emitir un xs:date roto.
	if _, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
		Numero: "FV-2026-00003", Fecha: "2026-05-04", Vencimiento: "mañana", Base: 10000, IVA: 2100,
	}); err == nil {
		t.Fatal("un vencimiento ilegible debe fallar")
	}
}

func TestFacturaeExencionesIVA(t *testing.T) {
	casos := []struct {
		regimen     string
		wantLeyenda bool
		wantCodigo  string // "" = sin SpecialTaxableEvent
	}{
		{"", false, ""},
		{"iva_general", false, ""},
		{"iva_exenta", true, "01"},
		{"iva_exportacion", true, "01"},
		{"iva_entrega_ue", true, "01"},
		{"iva_no_sujeta", true, "02"},
		{"iva_inversion", true, ""},
	}
	for _, c := range casos {
		t.Run("regimen="+c.regimen, func(t *testing.T) {
			doc, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
				Numero: "FV-2026-00010", Fecha: "2026-05-04",
				RegimenIVA: c.regimen, Base: 50000, IVA: 0,
			})
			if err != nil {
				t.Fatal(err)
			}
			cuerpo, err := doc.Bytes()
			if err != nil {
				t.Fatal(err)
			}
			x := string(cuerpo)
			leyenda := LeyendasIVA[c.regimen]
			if c.wantLeyenda {
				if len(doc.Factura.Leyendas) != 1 || doc.Factura.Leyendas[0] != leyenda {
					t.Fatalf("leyendas = %v, quiero [%q]", doc.Factura.Leyendas, leyenda)
				}
				if !strings.Contains(x, "<LegalLiterals>") || !strings.Contains(x, "<LegalReference>"+leyenda+"</LegalReference>") {
					t.Fatalf("falta LegalLiterals en:\n%s", x)
				}
			} else if strings.Contains(x, "LegalLiterals") {
				t.Fatalf("no debe haber LegalLiterals para %q:\n%s", c.regimen, x)
			}

			ev := doc.Factura.Lineas[0].EventoEspecial
			if c.wantCodigo == "" {
				if ev != nil || strings.Contains(x, "SpecialTaxableEvent") {
					t.Fatalf("no debe haber SpecialTaxableEvent para %q: %+v", c.regimen, ev)
				}
			} else {
				if ev == nil || ev.Codigo != c.wantCodigo || ev.Motivo != leyenda {
					t.Fatalf("SpecialTaxableEvent = %+v, quiero codigo=%q motivo=%q", ev, c.wantCodigo, leyenda)
				}
				if !strings.Contains(x, "<SpecialTaxableEventCode>"+c.wantCodigo+"</SpecialTaxableEventCode>") {
					t.Fatalf("falta SpecialTaxableEventCode=%s en:\n%s", c.wantCodigo, x)
				}
			}
		})
	}

	// Factura mixta con líneas: solo las líneas al 0 % llevan SpecialTaxableEvent;
	// la línea sujeta al 21 % NO.
	mixta, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
		Numero: "FV-2026-00011", Fecha: "2026-05-04",
		RegimenIVA: "iva_exenta", Base: 6000, IVA: 210,
		Lineas: []dominio.LineaFactura{
			{Descripcion: "Libro", Cantidad: "1", Precio: 1210, Tipo: 21, Importe: 1210},
			{Descripcion: "Curso exento", Cantidad: "1", Precio: 5000, Tipo: 0, Importe: 5000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if mixta.Factura.Lineas[0].EventoEspecial != nil {
		t.Errorf("la línea al 21 %% no puede llevar SpecialTaxableEvent: %+v", mixta.Factura.Lineas[0].EventoEspecial)
	}
	if ev := mixta.Factura.Lineas[1].EventoEspecial; ev == nil || ev.Codigo != "01" || ev.Motivo != LeyendasIVA["iva_exenta"] {
		t.Errorf("la línea al 0 %% debe llevar SpecialTaxableEvent 01: %+v", ev)
	}
	if len(mixta.Factura.Leyendas) != 1 || mixta.Factura.Leyendas[0] != LeyendasIVA["iva_exenta"] {
		t.Errorf("leyendas mixta = %v", mixta.Factura.Leyendas)
	}
}

func TestFacturaeNumeroMayorDe20(t *testing.T) {
	casos := []struct {
		nombre     string
		numero     string
		id         string
		wantSerie  string
		wantNumero string
		wantNombre string
		roundTrip  string // si no está vacío, Leer() debe devolver esto exactamente
	}{
		{
			nombre: "corto sin serie", numero: "FV-2026-00001",
			wantSerie: "", wantNumero: "FV-2026-00001", wantNombre: "facturae-FV-2026-00001.xml",
			roundTrip: "FV-2026-00001",
		},
		{
			nombre: "exacto 20 runas", numero: "12345678901234567890",
			wantSerie: "", wantNumero: "12345678901234567890", wantNombre: "facturae-12345678901234567890.xml",
			roundTrip: "12345678901234567890",
		},
		{
			nombre: "largo con barra", numero: "SERIE-LARGA-2026/000001",
			wantSerie: "SERIE-LARGA-2026", wantNumero: "000001", wantNombre: "facturae-SERIE-LARGA-2026-000001.xml",
			roundTrip: "SERIE-LARGA-2026/000001",
		},
		{
			nombre: "largo con varias barras", numero: "SERIE-A/2026/00000000001",
			wantSerie: "SERIE-A/2026", wantNumero: "00000000001", wantNombre: "facturae-SERIE-A-2026-00000000001.xml",
			roundTrip: "SERIE-A/2026/00000000001",
		},
		{
			nombre: "largo con guiones", numero: "FACTURA-VENTA-2026-000001",
			wantSerie: "FACTURA-VENTA-2026", wantNumero: "000001", wantNombre: "facturae-FACTURA-VENTA-2026-000001.xml",
		},
		{
			nombre: "UUID de respaldo sin referencia", numero: "", id: "550e8400-e29b-41d4-a716-446655440000",
			wantSerie: "550e8400-e29b-41d4", wantNumero: "a716-446655440000",
			wantNombre: "facturae-550e8400-e29b-41d4-a716-446655440000.xml",
		},
		{
			nombre: "largo sin separador 21 runas", numero: "A00000000000000000001",
			wantSerie: "A", wantNumero: "00000000000000000001", wantNombre: "facturae-A-00000000000000000001.xml",
		},
		{
			nombre: "maximo 40 runas sin separador", numero: strings.Repeat("A", 20) + strings.Repeat("9", 20),
			wantSerie: strings.Repeat("A", 20), wantNumero: strings.Repeat("9", 20),
			wantNombre: "facturae-" + strings.Repeat("A", 20) + "-" + strings.Repeat("9", 20) + ".xml",
		},
		{
			nombre: "41 runas con barra en el centro", numero: strings.Repeat("S", 20) + "/" + strings.Repeat("1", 20),
			wantSerie: strings.Repeat("S", 20), wantNumero: strings.Repeat("1", 20),
			wantNombre: "facturae-" + strings.Repeat("S", 20) + "-" + strings.Repeat("1", 20) + ".xml",
			roundTrip:  strings.Repeat("S", 20) + "/" + strings.Repeat("1", 20),
		},
		{
			nombre: "multibyte UTF-8 mayor de 20 runas", numero: "AÑO-2026-FACTURA-0001",
			wantSerie: "AÑO-2026-FACTURA", wantNumero: "0001", wantNombre: "facturae-AÑO-2026-FACTURA-0001.xml",
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			doc, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
				ID: c.id, Numero: c.numero, Fecha: "2026-05-04", Base: 10000, IVA: 2100,
			})
			if err != nil {
				t.Fatal(err)
			}
			if doc.Factura.Serie != c.wantSerie || doc.Factura.Numero != c.wantNumero {
				t.Fatalf("serie=%q numero=%q, quiero serie=%q numero=%q",
					doc.Factura.Serie, doc.Factura.Numero, c.wantSerie, c.wantNumero)
			}
			if len([]rune(doc.Factura.Serie)) > 20 || len([]rune(doc.Factura.Numero)) > 20 {
				t.Fatalf("supera el tope XSD de 20 runas: serie=%q numero=%q", doc.Factura.Serie, doc.Factura.Numero)
			}
			if doc.Nombre() != c.wantNombre {
				t.Errorf("Nombre() = %q, quiero %q", doc.Nombre(), c.wantNombre)
			}
			cuerpo, err := doc.Bytes()
			if err != nil {
				t.Fatal(err)
			}
			if c.wantSerie == "" && strings.Contains(string(cuerpo), "InvoiceSeriesCode") {
				t.Errorf("sin serie no debe aparecer InvoiceSeriesCode")
			}
			if c.roundTrip != "" {
				leidas, err := Leer(cuerpo)
				if err != nil || len(leidas) != 1 || leidas[0].Numero != c.roundTrip {
					t.Fatalf("round-trip: err=%v leidas=%+v, quiero %q", err, leidas, c.roundTrip)
				}
			}
		})
	}

	// Más de 40 caracteres sin partición válida: error claro en vez de truncar en silencio.
	if _, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
		Numero: strings.Repeat("X", 41), Fecha: "2026-05-04", Base: 10000, IVA: 2100,
	}); err == nil {
		t.Fatal("un número de 41 caracteres sin separador debe rechazarse, no truncarse")
	}
	if _, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
		Numero: "", ID: "", Fecha: "2026-05-04", Base: 10000, IVA: 2100,
	}); err == nil {
		t.Fatal("una factura sin número ni ID debe fallar")
	}
}

// TestFacturaeOrdenXSD322 vigila el orden exacto de las secuencias del esquema
// Facturaev3_2_2.xsd cuando coinciden serie, vencimiento, exención y QR.
func TestFacturaeOrdenXSD322(t *testing.T) {
	doc, err := Facturae(emisorPrueba(), receptorPrueba(), Factura{
		Numero:      "SERIE-LARGA-2026/000001",
		Fecha:       "2026-05-04",
		Vencimiento: "2026-06-03",
		RegimenIVA:  "iva_exenta",
		Base:        50000,
		IVA:         0,
		QR:          "https://sede.agenciatributaria.gob.es/qr?x=1",
	})
	if err != nil {
		t.Fatal(err)
	}
	cuerpo, err := doc.Bytes()
	if err != nil {
		t.Fatal(err)
	}

	assertOrden := func(padre string, want []string) {
		t.Helper()
		got := hijosXML(t, cuerpo, padre)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("<%s> hijos = %v, quiero %v\n%s", padre, got, want, cuerpo)
		}
	}

	assertOrden("InvoiceHeader", []string{
		"InvoiceNumber", "InvoiceSeriesCode", "InvoiceDocumentType", "InvoiceClass",
	})
	assertOrden("Invoice", []string{
		"InvoiceHeader", "InvoiceIssueData", "TaxesOutputs", "InvoiceTotals",
		"Items", "PaymentDetails", "LegalLiterals", "AdditionalData",
	})
	assertOrden("InvoiceLine", []string{
		"ItemDescription", "Quantity", "UnitOfMeasure", "UnitPriceWithoutTax",
		"TotalCost", "GrossAmount", "TaxesOutputs", "SpecialTaxableEvent",
	})
	assertOrden("Installment", []string{
		"InstallmentDueDate", "InstallmentAmount", "PaymentMeans",
	})
	assertOrden("SpecialTaxableEvent", []string{
		"SpecialTaxableEventCode", "SpecialTaxableEventReason",
	})
}
