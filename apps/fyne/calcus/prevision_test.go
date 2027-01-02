// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

const libroPrevision = `{"active":0,"sheets":[{"name":"Ventas","cells":{"A1":"Mes","B1":"Ventas",
"A2":"45658","B2":"100","A3":"45689","B3":"110","A4":"45717","B4":"120","A5":"45748","B5":"130","A6":"45778","B6":"140","A7":"45809","B7":"150"},
"formats":{"A2":{"id":"date"},"B2":{"id":"currency"}}}]}`

// TestLaHojaDePrevision: el cuadro propone las columnas de la zona y deja una hoja nueva con la
// tabla, su formato y su gráfico, como test/sheets-prevision.test.tsx.
func TestLaHojaDePrevision(t *testing.T) {
	c, _ := lienzoCon(t, libroPrevision)
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 1000))
	c.Rejilla.Seleccionar(1, 2, false)
	f := c.cuadroPrevision()
	if a, b := f.tiempo.Texto(), f.valores.Texto(); a != "A1:A7" || b != "B1:B7" || f.q.aceptar.Inerte {
		t.Fatalf("propone %q y %q; inerte: %v", a, b, f.q.aceptar.Inerte)
	}
	f.q.aceptar.AlPulsar()
	l := c.Libro
	if h := l.Hojas(); len(h) != 2 || l.Hoja() != "Previsión 1" {
		t.Fatalf("hojas %q; activa %q", h, l.Hoja())
	}
	for ref, debe := range map[string]string{
		"A1": "<b>Mes</b>", "E1": "<b>Límite superior</b>", "C6": "", "C7": "150",
		"C8": "=FORECAST.ETS(A8,$B$2:$B$7,$A$2:$A$7,1,1)", "A10": "",
	} {
		k, _ := celdaDe(ref)
		if got := l.HTML(k.C, k.F); got != debe {
			t.Errorf("%s = %q; debe ser %q", ref, got, debe)
		}
	}
	if v, ok := l.Valor(2, 7).(float64); !ok || v < 155 || v > 165 {
		t.Errorf("lo previsto es %v; debe rondar 160", l.Valor(2, 7))
	}
	fecha, dinero := l.formatoDe(Celda{F: 7}), l.formatoDe(Celda{C: 2, F: 7})
	if fecha == nil || fecha.ID != "date" || dinero == nil || dinero.ID != "currency" {
		t.Errorf("los formatos no llegan: %v y %v", fecha, dinero)
	}
	h := l.h()
	if len(h.tablas) != 1 || h.tablas[0].Range != "A1:E9" || h.filtro == nil || h.filtro.C2 != 4 {
		t.Errorf("tabla %+v; filtro %+v", h.tablas, h.filtro)
	}
	if g := h.graficos[0]; g.Type != "line" || g.Range != "A1:E9" || g.Blanks != "gap" || len(g.Colors) != 4 {
		t.Errorf("gráfico %+v", g)
	}
	l.Deshacer()
	if len(l.Hojas()) != 1 {
		t.Error("deshacer no quita la hoja")
	}
}

// TestElCuadroDePrevision dice qué falla mientras se escribe.
func TestElCuadroDePrevision(t *testing.T) {
	c, aviso := lienzoCon(t, libroPrevision)
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 1000))
	c.Rejilla.Seleccionar(0, 0, false)
	f := c.cuadroPrevision()
	falla := func(debe string) {
		t.Helper()
		_, errores, bien := f.leer()
		for _, x := range errores {
			if debe != "" && strings.Contains(x, debe) {
				debe = ""
			}
		}
		if debe != "" || bien || !f.q.aceptar.Inerte {
			t.Errorf("falta %q en %v; se puede aceptar: %v", debe, errores, bien)
		}
	}
	f.tiempo.PonerTexto("Nada!A1:A7")
	f.rehacer()
	falla("Escribe un rango de este libro")
	f.tiempo.PonerTexto("A1:A3")
	f.rehacer()
	falla("uno por cada fecha")
	f.valores.PonerTexto("B1:B3")
	f.rehacer()
	falla("al menos tres fechas")
	f.tiempo.PonerTexto("A:A")
	f.valores.PonerTexto("B:B")
	f.estacion.Elegida = 2
	f.rehacer()
	falla("como mucho, 3 periodos")
	f.cada.PonerTexto("3")
	f.confianza.PonerTexto("100")
	f.rehacer()
	falla("")
	f.confianza.PonerTexto("80")
	f.periodos.PonerTexto("4")
	f.tipo.Elegida, f.medidas.Marcada = 1, true
	f.rehacer()
	f.q.aceptar.AlPulsar()
	l := c.Libro
	if got := l.HTML(3, 10); !strings.Contains(got, "$A$2:$A$7,0.8,3,1)") {
		t.Errorf("D11 = %q", got)
	}
	if a, b := l.HTML(6, 1), l.HTML(7, 7); a != "α" || b != "=FORECAST.ETS.STAT($B$2:$B$7,$A$2:$A$7,7,3,1)" {
		t.Errorf("las medidas son %q y %q", a, b)
	}
	if g := l.h().graficos[0]; g.Type != "combo" || len(g.LineSeries) != 2 || l.HTML(2, 6) != "" {
		t.Errorf("gráfico %+v; C7 = %q", g, l.HTML(2, 6))
	}

	l.Activar(0)
	antes := c.Serializar()
	c.Mandar(CmdPrevision, `{"time":"A1:A7","values":"B1:B7","season":9}`)
	if c.Serializar() != antes || !strings.Contains(*aviso, "como mucho, 3 periodos") {
		t.Errorf("un ciclo que no cabe: %q", *aviso)
	}
}
