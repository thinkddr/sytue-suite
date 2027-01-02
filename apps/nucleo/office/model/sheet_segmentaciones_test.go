// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// hojaSegmentada tiene ventas con su zona y su fecha, un autofiltro, una tabla dinámica y tarjetas de
// las cuatro clases.
func hojaSegmentada(t *testing.T) sheetData {
	t.Helper()
	sd := sheetData{Name: "Ventas", Cells: map[string]string{"A1": "Zona", "B1": "Fecha", "C1": "Importe"}, Formats: map[string]numFmtSpec{}}
	zonas := []string{"Norte", "Sur", "Este", ""}
	for i := range 12 {
		n := strconv.Itoa(i + 2)
		sd.Cells["B"+n], sd.Cells["C"+n] = strconv.Itoa(45292+i*31), strconv.Itoa(100+i*7) // desde el 1/1/2024
		sd.Formats["B"+n] = numFmtSpec{ID: "date"}
		if z := zonas[i%4]; z != "" {
			sd.Cells["A"+n] = z
		}
	}
	sd.AutoFilter = &sheetAutoFilter{Row: 0, C1: 0, C2: 2, Excl: map[string][]string{"0": {"Sur"}}, Cond: map[string]filterCond{"1": {Op: "between", A: "01/02/2024", B: "31/05/2024"}}}
	var dinamica pivotSpec
	if err := json.Unmarshal([]byte(`{"name":"Resumen","source":"A1:C13","anchor":"E1","range":"E1:F4","rows":[{"field":0,"hidden":["Este"]}],"cols":[],"values":[{"field":2,"fn":"sum"}],"dateFilters":[{"field":1,"from":45323,"to":45504}]}`), &dinamica); err != nil {
		t.Fatal(err)
	}
	sd.Pivots = []pivotSpec{dinamica}
	en := func(x, y float64) (a, b *float64) { return &x, &y }
	for i, s := range []sheetSlicer{{Col: 0}, {Col: 1, Dates: "months"}, {Col: 0, Pivot: "Resumen"}, {Col: 1, Pivot: "Resumen", Dates: "quarters"}} {
		s.ID = strconv.Itoa(i)
		s.X, s.Y = en(40+float64(i%2)*200, 28+24*15+float64(i/2)*200)
		sd.Slicers = append(sd.Slicers, s)
	}
	return sd
}

// TestLasSegmentacionesSalenEnElPapel: cada tarjeta con su campo, sus valores y lo elegido, y lo que
// dicen, para quien no las ve.
func TestLasSegmentacionesSalenEnElPapel(t *testing.T) {
	t.Parallel()
	sd := hojaSegmentada(t)
	m := &sheetModel{Sheets: []sheetData{sd}}
	l := nuevoLibroImpreso(m, "es", pdfdoc.Nuevo(pdfdoc.Opciones{}))
	flotantes := l.flotantes("Ventas", &sd)
	alts := make([]string, 0, len(flotantes))
	for _, f := range flotantes {
		alts = append(alts, f.objeto.Alt)
	}
	if quiero := []string{
		"Segmentación: Zona — Este, Norte, (Vacías) (3 de 4)",
		"Escala de tiempo: Fecha — febrero 2024 – mayo 2024",
		"Segmentación: Zona — Norte, Sur, (en blanco) (3 de 4)",
		"Escala de tiempo: Fecha — 1/2/2024 – 31/7/2024",
	}; !slices.Equal(alts, quiero) {
		t.Errorf("las tarjetas dicen\n%s\ny deben decir\n%s", strings.Join(alts, "\n"), strings.Join(quiero, "\n"))
	}
	data := impresa(t, sd)
	p := textoDePDF(t, data)
	if len(p) != 1 {
		t.Fatalf("%d páginas", len(p))
	}
	for _, s := range []string{"3 de 4", "febrero 2024 – mayo 2024", "2024", "dic", "T3"} {
		if !strings.Contains(p[0], s) {
			t.Errorf("falta %q en el papel:\n%s", s, p[0])
		}
	}
	if n := strings.Count(string(data), "/S /Figure"); n != 4 {
		t.Errorf("%d figuras de 4 tarjetas", n)
	}
	if errs := uacheck.Verificar(data); len(errs) > 0 {
		t.Errorf("no es PDF/UA: %v", errs)
	}
	capturar(t, data, "segmentaciones", 1)
}

// TestLasSegmentacionesSinNadaQueEnsenar no salen: su filtro no cubre la columna, su tabla se borró, su
// columna está en blanco o no tiene fechas.
func TestLasSegmentacionesSinNadaQueEnsenar(t *testing.T) {
	t.Parallel()
	sd := hojaSegmentada(t)
	sd.Slicers = []sheetSlicer{{Col: 7}, {Col: 0, Pivot: "Otra"}, {Col: 0, Dates: "years"}, {Col: 9, Pivot: "Resumen"}, {Col: -1, Pivot: "Resumen"}}
	m := &sheetModel{Sheets: []sheetData{sd}}
	l := nuevoLibroImpreso(m, "es", pdfdoc.Nuevo(pdfdoc.Opciones{}))
	if f := l.flotantes("Ventas", &sd); len(f) != 0 {
		t.Errorf("salen %d", len(f))
	}
	sd.AutoFilter = nil
	sd.Slicers = []sheetSlicer{{Col: 0}, {Col: 1, Dates: "days"}}
	if f := l.flotantes("Ventas", &sd); len(f) != 0 {
		t.Errorf("sin autofiltro salen %d", len(f))
	}
}

// TestLaListaLargaSaleRecortada como en la hoja, sin pasar de su alto y con la cuenta entera.
func TestLaListaLargaSaleRecortada(t *testing.T) {
	t.Parallel()
	sd := sheetData{Name: "L", Cells: map[string]string{"A1": "Código"}, AutoFilter: &sheetAutoFilter{}, Slicers: []sheetSlicer{{}}}
	for i := range 40 {
		sd.Cells["A"+strconv.Itoa(i+2)] = "Código número " + strconv.Itoa(i+1) + " con un nombre que no cabe"
	}
	m := &sheetModel{Sheets: []sheetData{sd}}
	l := nuevoLibroImpreso(m, "es", pdfdoc.Nuevo(pdfdoc.Opciones{}))
	f := l.flotantes("L", &sd)
	if len(f) != 1 || f[0].h > 290 || f[0].objeto.Alt != "Segmentación: Código (40 de 40)" {
		t.Fatalf("%+v", f)
	}
	textos := 0
	for _, x := range f[0].objeto.Dibujos[0].Trazos {
		if x.Texto != "" {
			textos++
		}
	}
	if textos != 12 { // el campo, diez valores y la cuenta
		t.Errorf("%d textos", textos)
	}
}
