// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"net/http/httptest"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// ochoDocs es la lista de la portada de las capturas: títulos cortos, uno que no cabe
// en dos líneas y dos destacados, con el `kind` de cada producto.
func ochoDocs(kind string) string {
	titulos := []string{
		"Propuesta de reforma de la oficina",
		"Acta de la reunión de dirección del 12 de noviembre de 2026 (versión revisada)",
		"Contrato de arrendamiento", "Notas del viaje a Lisboa", "Manual de acogida",
		"Carta al proveedor", "Informe trimestral", "Borrador sin título",
	}
	s := `{"documents":[`
	for i, t := range titulos {
		if i > 0 {
			s += ","
		}
		estrella := "false"
		if i == 0 || i == 4 {
			estrella = "true"
		}
		s += `{"id":"d` + string(rune('a'+i)) + `","kind":"` + kind + `","title":"` + t + `","starred":` + estrella +
			`,"updated_at":"2026-11-2` + string(rune('0'+i)) + `T10:00:00Z"}`
	}
	return s + `]}`
}

// TestCapturasEsteticasPortada deja con SYTUE_CAPTURAS la portada de los tres productos
// —con documentos y sin ninguno— en las ocho combinaciones de la auditoría del
// 2026-11-24 (ver `montaje.Capturar`), con los rótulos de verdad.
func TestCapturasEsteticasPortada(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		nombre, kind string
		tipo         Tipo
	}{
		{"docus", "document", Documento},
		{"calcus", "spreadsheet", Hoja},
		{"diapos", "presentation", Presentacion},
	} {
		for _, lista := range []struct{ sufijo, json string }{
			{"portada", ochoDocs(c.kind)},
			{"portada-vacia", `{"documents":[]}`},
		} {
			srv := httptest.NewServer(&servicio{lista: lista.json})
			p := NuevaPortada(c.tipo, tr.T, "es", api.NewDocs(srv.URL, sesionFija{}, srv.Client()))
			p.Lanzar = func(f func()) { f() }
			p.AlAbrirArchivo = func() {}
			w := test.NewTempWindow(t, p.Objeto())
			w.Resize(fyne.NewSize(1280, 800))
			p.Cargar()
			montaje.Capturar(t, w, c.nombre+"-"+lista.sufijo, c.tipo.Producto())
			srv.Close()
		}
	}
}
