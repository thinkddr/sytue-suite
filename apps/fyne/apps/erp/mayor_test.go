// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"net/http"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestElMayorSeAbreDesdeSuCuenta: en el sumas y saldos la cuenta se pulsa en su fila, y el
// mayor dice con cuánto entra, cada apunte y con cuánto sale. Recortado no se exporta.
//
// VISTO EN ROJO: con la cuenta escrita y sin enlace, como antes, no hay qué pulsar.
func TestElMayorSeAbreDesdeSuCuenta(t *testing.T) {
	c := nuevoTaller(t)
	recortado := "false"
	c.red.antes = func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/balance"):
			return contesta(http.StatusOK, `{"cuentas":[{"cuenta":"430000","debe":121000,"haber":0,"saldo":121000},{"cuenta":"700000","debe":0,"haber":121000,"saldo":-121000}],"total_debe":121000,"total_haber":121000}`), nil
		case strings.HasSuffix(r.URL.Path, "/mayor"):
			return contesta(http.StatusOK, `{"cuenta":"430000","saldo_inicial":500,"saldo_final":121500,"recortado":`+recortado+
				`,"apuntes":[{"asiento_id":"a1","ref":"AS-1","fecha":"2026-09-02T00:00:00Z","concepto":"Factura FV-1","debe":121000,"haber":0,"saldo":121500}]}`), nil
		}
		return seguir()
	}
	c.p.IrA(VistaBalance)
	abrir := c.p.t("ledger.openAccount", i18n.Vars{"account": "430000"})
	c.pulsarEnlace(abrir)
	if n := c.red.con("GET mayor?"); n != 1 {
		t.Fatalf("%d peticiones del mayor", n)
	}
	c.dice(c.p.t("ledger.accountTitle", i18n.Vars{"account": "430000"}), "Factura FV-1", "AS-1",
		c.p.t("ledger.openingBalance", i18n.Vars{"amount": i18n.FormatCurrency("es", 500)}),
		c.p.t("ledger.closingBalance", i18n.Vars{"amount": i18n.FormatCurrency("es", 121_500)}))
	c.calla(c.p.t("ledger.exportShorter"))
	c.pulsar("action.close")

	recortado = "true"
	c.pulsarEnlace(abrir)
	c.dice(c.p.t("ledger.exportShorter"))
	if b := botonDe(c.encima(), c.p.t("list.exportCsv")); b == nil || !b.Inerte {
		t.Error("un mayor recortado se puede exportar")
	}
}

// TestLasColumnasDelMayorCuadran: las cifras acaban en el mismo sitio que su rótulo, y en el
// teléfono la tabla se desplaza de lado en vez de aplastar el concepto.
//
// VISTO EN ROJO: con las cifras a la izquierda de su columna, la corta acaba antes que la larga.
func TestLasColumnasDelMayorCuadran(t *testing.T) {
	b := &Libro{tr: traductor(t), loc: "es"}
	apuntes := []api.ERPApunteMayor{
		{Ref: "AS-1", Fecha: "2026-09-02", Concepto: "Factura FV-1", Debe: 1_234_567, Saldo: 1_234_567},
		{Ref: "AS-2", Fecha: "2026-09-03", Haber: 1_234_467, Saldo: 100},
	}
	o := b.tablaMayor(tema.Claro, apuntes, 700)
	o.Resize(fyne.NewSize(700, o.MinSize().Height))
	bordes := map[string]float32{}
	recorrer(o, func(x fyne.CanvasObject) {
		if tx, ok := x.(*canvas.Text); ok {
			bordes[tx.Text] = tx.Position().X
		}
	})
	fin := func(s string, p ui.Peso) float32 { return bordes[s] + ui.Medir(s, tema.TextoSM, p).Width }
	largo, corto := i18n.FormatCurrency("es", 1_234_567), i18n.FormatCurrency("es", 100)
	cerca(t, "el saldo de la primera fila", fin(largo, ui.Medio), 700-celdaMayorPX)
	cerca(t, "el saldo de la segunda", fin(corto, ui.Medio), 700-celdaMayorPX)
	if _, ok := b.tablaMayor(tema.Claro, apuntes, 240).(*desplazaLado); !ok {
		t.Error("en el teléfono la tabla no se desplaza")
	}
}
