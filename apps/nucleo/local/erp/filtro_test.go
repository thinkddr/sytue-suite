// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestFiltroPorCampo: la lista, su recuento y su CSV acotan por el mismo campo, con el
// valor en el tipo en que se guarda (un importe son céntimos, no el texto «12100»).
func TestFiltroPorCampo(t *testing.T) {
	ctx := t.Context()
	e, _ := abrir(t, t.TempDir())
	if _, err := e.GuardarOrganizacion(ctx, api.ERPOrganizacion{Nombre: "Taller Ruiz", Pais: "ES", Forma: "autonomo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.CambiarModulo(ctx, "facturacion", true); err != nil {
		t.Fatal(err)
	}
	crear := func(modelo string, data map[string]any) string {
		t.Helper()
		r, err := e.Crear(ctx, modelo, data)
		if err != nil {
			t.Fatal(err)
		}
		return r.ID
	}
	ana := crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona", "nif": "12345678Z"})
	luis := crear("contacto", map[string]any{"nombre": "Luis", "tipo": "persona"})
	f1 := crear("factura_venta", map[string]any{"cliente": ana, "fecha": "2026-03-04", "base": 10000, "iva": 2100, "total": 12100})
	crear("factura_venta", map[string]any{"cliente": ana, "fecha": "2026-03-05", "base": 100, "iva": 21, "total": 121})
	crear("factura_venta", map[string]any{"cliente": luis, "fecha": "2026-03-05", "base": 100, "iva": 21, "total": 121})
	if _, err := e.CambiarEstado(ctx, "factura_venta", f1, "anulado"); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		modelo string
		f      api.ERPFiltro
		n      int
	}{
		{"contacto", api.ERPFiltro{Campo: "nif", Valor: "12345678Z"}, 1},
		{"contacto", api.ERPFiltro{Campo: "nif", Valor: "1234"}, 0}, // igualdad, no «contiene»
		{"factura_venta", api.ERPFiltro{Campo: "cliente", Valor: ana}, 2},
		{"factura_venta", api.ERPFiltro{Campo: "total", Valor: "12100"}, 1},
		{"factura_venta", api.ERPFiltro{Campo: "cliente", Valor: ana, Estado: "anulado"}, 1},
	} {
		pag, err := e.ListarCon(ctx, c.modelo, c.f)
		if err != nil || len(pag.Registros) != c.n {
			t.Errorf("%s %+v: %d filas, %v", c.modelo, c.f, len(pag.Registros), err)
		}
		st, err := e.EstadisticasDe(ctx, c.modelo, c.f)
		if err != nil || st.Filtrados != c.n {
			t.Errorf("%s %+v: recuento %+v, %v", c.modelo, c.f, st, err)
		}
	}
	st, err := e.EstadisticasDe(ctx, "factura_venta", api.ERPFiltro{Campo: "cliente", Valor: ana, Estado: "anulado"})
	if err != nil || st.Total != 2 || st.PorEstado["borrador"] != 1 || st.SumaDinero != 12100 {
		t.Errorf("las píldoras cuentan sin el estado y la suma con él: %+v, %v", st, err)
	}
	for _, f := range []api.ERPFiltro{{Campo: "nada", Valor: "x"}, {Campo: "total", Valor: "doce"}} {
		if _, err := e.ListarCon(ctx, "factura_venta", f); estado(err) != http.StatusBadRequest {
			t.Errorf("%+v se admite: %v", f, err)
		}
	}
	cuerpo, _, err := e.ExportarEnOrden(ctx, "factura_venta", api.ERPFiltro{Campo: "cliente", Valor: ana, Orden: "total", Asc: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	crudo, _ := io.ReadAll(cuerpo)
	_ = cuerpo.Close()
	lineas := strings.Split(strings.TrimSpace(string(crudo)), "\n")
	if len(lineas) != 3 || !strings.Contains(lineas[1], "1.21") || !strings.Contains(lineas[2], "121.00") {
		t.Errorf("CSV filtrado y en orden:\n%s", crudo)
	}
}

// TestLibroPorPaginas: con `tras` se baja el diario entero aunque un solo día tenga más
// asientos que una página, sin saltarse ninguno ni repetirlo.
func TestLibroPorPaginas(t *testing.T) {
	ctx := t.Context()
	e, alm := abrir(t, t.TempDir())
	for i := range 23 {
		cuando := alm.ahora().Add(time.Duration(i/9) * time.Second).UTC().Format(time.RFC3339Nano) // empates de `creado`
		if _, err := alm.db.ExecContext(ctx, `INSERT INTO asiento (`+columnasAsiento+`, creado) VALUES (?, 'ventas', ?, ?, 'c', 'EUR', 'asentado', '', ?)`,
			"a"+string(rune('a'+i)), i, []string{"2026-03-04", "2026-03-05"}[i/20], cuando); err != nil {
			t.Fatal(err)
		}
	}
	var vistos []string
	for tras := ""; ; {
		as, err := e.LibroTras(ctx, 5, "2026-01-01", "", tras)
		if err != nil {
			t.Fatal(err)
		}
		if len(as) == 0 {
			break
		}
		for _, a := range as {
			vistos = append(vistos, a.ID)
		}
		tras = as[len(as)-1].ID
	}
	unicos := slices.Compact(slices.Sorted(slices.Values(vistos)))
	if len(vistos) != 23 || len(unicos) != 23 {
		t.Errorf("%d asientos leídos, %d distintos; quería 23", len(vistos), len(unicos))
	}
}
