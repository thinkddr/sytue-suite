// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
)

// baseLarga es una base con el nombre y la descripción que no caben en una línea.
const baseLarga = `{"id":"b8","name":"Seguimiento de candidaturas del proceso de selección de otoño 2026",` +
	`"description":"Una fila por persona candidata, con la fase del proceso, quién la entrevista y las notas de cada ronda",` +
	`"owner_sub":"u1","role":"editor","created_at":"2026-10-01T09:00:00Z","updated_at":"2026-10-05T09:00:00Z"}`

// TestCapturasEsteticas deja con SYTUE_CAPTURAS «Mis bases» vacía, la lista con dos y
// con descripciones (una, larga) y una base abierta en las ocho combinaciones de la
// auditoría del 2026-11-24 (ver `montaje.Capturar`).
func TestCapturasEsteticas(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	_, _, vacia := montar(t, map[string]string{"GET /bases": "[]"})
	montaje.Capturar(t, vacia, "bases-vacia", iconos.Bases)

	_, _, lista := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + basePedidos + "]"})
	montaje.Capturar(t, lista, "bases-lista", iconos.Bases)

	_, _, descritas := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + baseCafe + "," + baseLarga + "]"})
	montaje.Capturar(t, descritas, "bases-lista-descripciones", iconos.Bases)

	_, base := abrir(t, nuevoFalso(12))
	montaje.Capturar(t, base, "bases-base", iconos.Bases)
}

// TestCapturasDeLasFunciones retrata, en las mismas combinaciones, lo que solo se ve
// trabajando con una tabla: filas marcadas, grupos, un rango, el tablero con sumas y los
// diálogos. Sin SYTUE_CAPTURAS no abre nada.
func TestCapturasDeLasFunciones(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("solo con SYTUE_CAPTURAS")
	}
	ruta := filepath.Join(t.TempDir(), "altas de octubre.csv")
	if err := os.WriteFile(ruta, []byte("Nombre;Edad;Nivel\nAna;30;Oro\nBea;mucha;Plata\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := nuevoFalso(12)
	for i, r := range f.registros["t1"] {
		d := r["data"].(m)
		if i%4 != 3 {
			d["niv"] = []string{"Oro", "Plata"}[i%2]
		}
		if i%3 == 0 {
			d["eti"] = []string{"vip", "nuevo"}
			r["links"] = m{"emp": []string{"e1", "e2"}}
		}
	}
	f.vistas["t1"] = []m{
		{"id": "vg", "table_id": "t1", "name": "Por nivel", "kind": "grid", "config": m{"group_by": "niv", "fields": []string{"nom", "niv", "eda", "eti", "emp"}, "filters": []m{{"field": "eda", "op": "gt", "value": 5}, {"field": "alt", "op": "past_days", "value": 30}}, "sort": []m{{"field": "nom", "dir": "asc"}, {"field": "eda", "dir": "desc"}}}},
		{"id": "vk", "table_id": "t1", "name": "Tablero", "kind": "kanban", "config": m{"group_by": "niv", "fields": []string{"eda", "eti", "emp"}}},
	}
	a := almacenDePega{claveTabla + "t1": `{"color":"niv","anchos":{"nom":200},"pie":{"eda":"avg"}}`, claveGeneral: `{"pie":true,"favoritas":["b2"]}`}
	p, w := abrirCon(t, f, a)
	p.URLPublica = func(ruta string) string { return "https://bases.sytue.test" + ruta }
	p.Elegir = func(fn func([]string)) { fn([]string{ruta}) }
	// retratar deja la pantalla sin capas, la prepara y la pinta, en cada combinación.
	retratar := func(nombre string, preparar func()) {
		montaje.Capturar(t, w, nombre, iconos.Bases, func(montaje.MedidaCaptura) {
			if p.ficha != nil {
				p.ficha.volver = nil
				p.ficha.cerrar()
			}
			for _, capa := range w.Canvas().Overlays().List() {
				w.Canvas().Overlays().Remove(capa) // un diálogo de la captura anterior
			}
			p.abierta.desmarcar()
			p.abierta.rejilla.ancla = nil
			p.ponerRejilla()
			p.Repintar()
			preparar()
		})
		cerrarMenus(w)
	}
	g := func() *rejilla { return p.abierta.rejilla }
	alFinal := func() {
		enCapas(w, func(o fyne.CanvasObject) {
			if s, ok := o.(fyne.Scrollable); ok {
				s.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -5000)})
			}
		})
	}
	retratar("nuevo-marcadas", func() { marcar(p, 0, 1, 2) })
	retratar("nuevo-rango", func() {
		g().foco = celda{0, 0}
		g().mover(celda{3, 2}, true)
		p.Repintar()
	})
	retratar("nuevo-menu-columna", func() { test.Tap(menuDeCampo(w, "Edad")) })
	retratar("nuevo-valor", func() { marcar(p, 0, 1, 2); p.dialogoValorEnLote() })
	retratar("nuevo-csv", p.dialogoAnadirCSV)
	retratar("nuevo-duplicar", p.dialogoDuplicarTabla)
	retratar("nuevo-grafico", p.dialogoGrafico)
	retratar("nuevo-ficha", func() { p.abrirRegistro(g().Registros[0], false) })
	retratar("nuevo-ficha-abajo", func() {
		p.abrirRegistro(g().Registros[0], false)
		alFinal()
	})
	retratar("nuevo-crear-enlazado", func() {
		p.dialogoVarios(g().Registros[0], p.abierta.Campos[indiceDe(p.abierta.Campos, "emp")])
		campoDeDialogo(t, w, "Buscar en Empresa").PonerTexto("Init")
	})
	retratar("nuevo-lote", func() {
		p.abierta.lote = &loteEnMarcha{rotulo: p.t("batch.copying"), avance: avanceLote{hechas: 30, total: 120}}
		p.Repintar()
		p.abierta.lote = nil
	})
	p.elegirVista("vg")
	retratar("nuevo-grupos", func() {})
	retratar("nuevo-vista", p.editarVista)
	retratar("nuevo-vista-abajo", func() {
		p.editarVista()
		alFinal()
	})
	p.abierta.tablaRec.Suma = map[string]string{"vk": "eda"}
	p.abierta.tablaRec.Plegadas = map[string][]string{"vk": {"Plata"}}
	p.elegirVista("vk")
	retratar("nuevo-tablero", func() {})

	q, _, lista := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + basePedidos + "," + baseLarga + "]"})
	q.Almacen, q.general = a, nil
	q.Repintar()
	montaje.Capturar(t, lista, "nuevo-lista", iconos.Bases)
}
