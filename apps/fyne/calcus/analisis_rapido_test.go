// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestAnalisisRapidoConLosVectoresDeLaWeb: los totales, los minigráficos y la tabla dinámica
// propuesta salen iguales que en `sheets/analisisRapido.ts`.
func TestAnalisisRapidoConLosVectoresDeLaWeb(t *testing.T) {
	v := leerHerramientas(t)
	if len(v.Analisis) == 0 || len(v.Minigraficos) == 0 || len(v.Dinamicas) == 0 {
		t.Fatal("sin casos de análisis rápido")
	}
	mira := func(caso casoAnalisis, got any) {
		t.Helper()
		if !reflect.DeepEqual(got, caso.Sale) {
			t.Errorf("%s: %v, quería %v", caso.Nombre, got, caso.Sale)
		}
	}
	for _, caso := range v.Analisis {
		cols, filas := MaxColumnas, MaxFilas
		if caso.Topes != nil {
			cols, filas = caso.Topes.Cols, caso.Topes.Filas
		}
		plan, fallo := planDeTotales(rangoDe(t, caso.Sel), caso.Total, caso.Side == "below", caso.lector(), cols, filas)
		if fallo != "" {
			mira(caso, fallo)
			continue
		}
		formulas := map[string]any{}
		for _, x := range plan.formulas {
			formulas[Ref(x.celda.C, x.celda.F)] = x.formula
		}
		got := map[string]any{"formulas": formulas}
		if plan.rotulo != nil {
			got["rotulo"] = Ref(plan.rotulo.C, plan.rotulo.F)
		}
		mira(caso, got)
	}
	for _, caso := range v.Minigraficos {
		plan, fallo := planDeMinigraficos(rangoDe(t, caso.Sel), caso.lector(), MaxColumnas)
		if fallo != "" {
			mira(caso, fallo)
			continue
		}
		got := map[string]any{}
		for _, x := range plan {
			got[x[0]] = x[1]
		}
		mira(caso, got)
	}
	for _, caso := range v.Dinamicas {
		if valor, ok := campoDeDinamica(rangoDe(t, caso.Sel), caso.lector()); ok {
			mira(caso, float64(valor))
		} else {
			mira(caso, nil)
		}
	}
	for _, mala := range []string{"", "x", "{}", `{"total":"SUM"}`, `{"total":"X","side":"right"}`} {
		if _, ok := saneaAnalisis(mala); ok {
			t.Errorf("da por buena %q", mala)
		}
	}
}

const libroVentas = `{"active":0,"sheets":[{"name":"H","cells":{"A1":"Zona","B1":"Enero","C1":"Febrero","A2":"Norte","B2":"10","C2":"30","A3":"Sur","B3":"20","C3":"40"},"formats":{"B2":{"id":"currency"},"B3":{"id":"currency"}}}]}`

// TestAnalisisRapidoEnLaHoja: como test/sheets-herramientas.test.tsx.
func TestAnalisisRapidoEnLaHoja(t *testing.T) {
	c, aviso := lienzoCon(t, libroVentas)
	l := c.Libro
	c.Rejilla.Seleccionar(1, 1, false)
	c.Mandar(CmdAnalisisRapido, `{"total":"SUM","side":"below"}`)
	if l.Crudo(0, 3) != "Suma" || l.Crudo(1, 3) != "=SUM(B2:B3)" || l.Crudo(2, 3) != "=SUM(C2:C3)" {
		t.Errorf("la suma deja %q, %q y %q", l.Crudo(0, 3), l.Crudo(1, 3), l.Crudo(2, 3))
	}
	if f := l.formatoDe(Celda{C: 1, F: 3}); f == nil || f.ID != "currency" {
		t.Errorf("el total de unos importes queda con el formato %v", f)
	}
	l.Deshacer()
	if l.Crudo(0, 3) != "" || l.Crudo(2, 3) != "" {
		t.Error("no se deshace de una vez")
	}

	c.Mandar(CmdAnalisisRapido, `{"total":"PCT","side":"right"}`)
	if f := l.formatoDe(Celda{C: 3, F: 1}); l.Crudo(3, 1) != "=SUM(B2:C2)/SUM($B$2:$C$3)" || f == nil || f.ID != "percent" || *f.Decimales != 2 {
		t.Errorf("el %% del total deja %q con %v", l.Crudo(3, 1), f)
	}
	antes := c.Serializar()
	c.Rejilla.Seleccionar(0, 0, false)
	c.Rejilla.Seleccionar(2, 2, true)
	c.Mandar(CmdAnalisisRapido, `{"spark":"line"}`)
	if c.Serializar() != antes || !strings.Contains(*aviso, "Ya hay datos donde irían los resultados.") {
		t.Errorf("escribe encima de lo que hay, o no avisa: %q", *aviso)
	}
	l.Deshacer()

	c.Mandar(CmdAnalisisRapido, `{"spark":"line"}`)
	if m := l.Minigraficos(); len(m) != 2 || m[0].Cell != "D2" || m[0].Range != "B2:C2" || m[1].Cell != "D3" {
		t.Errorf("minigráficos %v", m)
	}
	l.Deshacer()
	if len(l.Minigraficos()) != 0 {
		t.Error("los minigráficos no se deshacen de una vez")
	}
}

// TestElCuadroDeAnalisisRapido: Ctrl+Q lo abre sobre todos los datos, y cada botón hace lo
// suyo y lo cierra.
func TestElCuadroDeAnalisisRapido(t *testing.T) {
	c, _ := lienzoCon(t, libroVentas)
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 1000))
	c.Rejilla.Seleccionar(1, 1, false)
	c.Rejilla.atajoDeHoja(fyne.KeyQ, fyne.KeyModifierControl)
	if c1, f1, c2, f2 := c.Rejilla.Rango(); c1 != 0 || f1 != 0 || c2 != 2 || f2 != 2 {
		t.Errorf("elige de (%d,%d) a (%d,%d), no todos los datos", c1, f1, c2, f2)
	}
	botones := func() map[string]*ui.Boton {
		out := map[string]*ui.Boton{}
		for _, o := range w.Canvas().Overlays().List() {
			for _, b := range test.LaidOutObjects(o) {
				if b, ok := b.(*ui.Boton); ok {
					out[b.Texto] = b
				}
			}
		}
		return out
	}
	if _, hay := botones()["Quitar las reglas de estas celdas"]; hay {
		t.Error("ofrece quitar unas reglas que no hay")
	}
	pulsa := func(rotulo string) {
		t.Helper()
		b := botones()[rotulo]
		if b == nil {
			t.Fatalf("no está «%s»", rotulo)
		}
		b.AlPulsar()
	}
	h := c.Libro.h()
	pulsa("Barra de datos")
	if len(h.condiciones) != 1 || h.condiciones[0].Rango != "A1:C3" {
		t.Errorf("reglas %v", h.condiciones)
	}
	c.Mandar(CmdAnalisisRapido, "")
	pulsa("Quitar las reglas de estas celdas")
	c.Mandar(CmdAnalisisRapido, "")
	pulsa("Líneas")
	c.Mandar(CmdAnalisisRapido, "")
	pulsa("Tabla dinámica")
	h = c.Libro.h()
	if len(h.condiciones) != 0 || len(c.Libro.Graficos()) != 1 {
		t.Errorf("quedan %d reglas y %d gráficos", len(h.condiciones), len(c.Libro.Graficos()))
	}
	if ds := c.Libro.Dinamicas(); len(ds) != 1 || ds[0].Source != "A1:C3" || c.Libro.Crudo(4, 1) != "Norte" || c.Libro.Crudo(5, 1) != "10" {
		t.Errorf("tabla dinámica %v: %q %q", ds, c.Libro.Crudo(4, 1), c.Libro.Crudo(5, 1))
	}

	// Sin números, solo lo que vale para textos.
	c, _ = lienzoCon(t, `{"active":0,"sheets":[{"name":"H","cells":{"A1":"Ana","A2":"Eva"}}]}`)
	w.SetContent(c)
	c.Mandar(CmdAnalisisRapido, "")
	hay := botones()
	rotulos := make([]string, 0, len(hay))
	for k := range hay {
		rotulos = append(rotulos, k)
	}
	if slices.Contains(rotulos, "Suma") || slices.Contains(rotulos, "Líneas") || !slices.Contains(rotulos, "Valores duplicados") {
		t.Errorf("con textos ofrece %q", rotulos)
	}
}
