// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"errors"
	"testing"
)

func TestDatosRectificativa(t *testing.T) {
	orig := map[string]any{
		"cliente": "c1", "fecha": "2026-11-02", "vencimiento": "2026-12-02", "tipo_factura": "F2", "regimen_iva": "iva_general",
		"base": float64(10001), "iva": int64(2100), "total": int64(12101), "pedido": "p1", "medio_pago": "efectivo", "tpv_operacion": "x", "notas": "n",
	}
	d, err := DatosRectificativa("pagado", orig, "f1", "2026-11-25")
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]any{
		"cliente": "c1", "fecha": "2026-11-25", "tipo_factura": "F2", "regimen_iva": "iva_general", "rectifica": "f1",
		"base": int64(-10001), "iva": int64(-2100), "total": int64(-12101),
	}
	if len(d) != len(quiero) {
		t.Fatalf("datos = %v", d)
	}
	for k, v := range quiero {
		if d[k] != v {
			t.Errorf("%s = %v, quería %v", k, d[k], v)
		}
	}
	for _, estado := range []string{"borrador", "anulado", ""} {
		if _, err := DatosRectificativa(estado, orig, "f1", "2026-11-25"); !errors.Is(err, ErrDatos) {
			t.Errorf("se rectifica una factura en «%s»: %v", estado, err)
		}
	}
}

// TestLineaRectificativaCuadra: las líneas en negativo suman exactamente lo contrario que
// las de la factura, con sus tipos de IVA y su redondeo: si no, no se podría emitir.
func TestLineaRectificativaCuadra(t *testing.T) {
	lineas := []map[string]any{
		{"factura": "f1", "descripcion": "Café", "cantidad": "3", "precio_con_iva": int64(125), "tipo_iva": "10"},
		{"factura": "f1", "descripcion": "Queso", "cantidad": "0.355", "precio_con_iva": int64(1799), "tipo_iva": "4"},
		{"factura": "f1", "descripcion": "Taza", "cantidad": "1", "precio_con_iva": int64(999), "tipo_iva": "21"},
		{"factura": "f1", "descripcion": "Vale", "cantidad": "-1", "precio_con_iva": int64(50), "tipo_iva": "21"},
		{"factura": "f1", "descripcion": "Regalo", "cantidad": "0", "precio_con_iva": int64(50), "tipo_iva": "21"},
	}
	leer := func(ds []map[string]any) []GrupoIVA {
		t.Helper()
		out := make([]LineaFactura, 0, len(ds))
		for _, d := range ds {
			l, err := LineaDe(d)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, l)
		}
		return Desglose(out)
	}
	negadas := make([]map[string]any, 0, len(lineas))
	for _, l := range lineas {
		n, err := LineaRectificativa(l, "r1")
		if err != nil {
			t.Fatal(err)
		}
		if n["factura"] != "r1" || l["factura"] != "f1" {
			t.Fatalf("la línea es de otra factura: %v, %v", n, l)
		}
		negadas = append(negadas, n)
	}
	a, b := leer(lineas), leer(negadas)
	if len(a) != 3 || len(a) != len(b) {
		t.Fatalf("grupos: %v y %v", a, b)
	}
	for i := range a {
		if a[i].Tipo != b[i].Tipo || a[i].Base != -b[i].Base || a[i].Cuota != -b[i].Cuota || a[i].Total != -b[i].Total {
			t.Errorf("%+v no se anula con %+v", a[i], b[i])
		}
	}
	if _, err := LineaRectificativa(map[string]any{"descripcion": "x"}, "r1"); !errors.Is(err, ErrDatos) {
		t.Errorf("una línea sin cantidad se acepta: %v", err)
	}
}
