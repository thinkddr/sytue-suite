// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// escaneosDeUnaVez son las páginas que mira el motor en una petición.
const escaneosDeUnaVez = 300

// clavesDeCuanto van de 0 a 3, como lo pide el motor.
var clavesDeCuanto = []string{"pdf.tools.scans.off", "pdf.tools.scans.light", "pdf.tools.scans.medium", "pdf.tools.scans.strong"}

// mejoraDeEscaneos es «Mejorar escaneos» (`MejorarEscaneos.tsx`): enderezar las hojas torcidas,
// blanquear el papel y quitar las motas. Va a una copia: el escaneo de antes es la prueba.
type mejoraDeEscaneos struct {
	enderezar    bool
	papel, motas int
	paginas      *campoDePaginas
}

func nuevaMejoraDeEscaneos(paginas *campoDePaginas) *mejoraDeEscaneos {
	m := &mejoraDeEscaneos{enderezar: true, papel: 2, motas: 1, paginas: paginas}
	if paginas.total > escaneosDeUnaVez {
		m.paginas.poner(fmt.Sprintf("1-%d", escaneosDeUnaVez))
	}
	return m
}

// poner trae lo elegido antes, si es de esto.
func (m *mejoraDeEscaneos) poner(c map[string]string) {
	m.paginas.poner(c["paginas"])
	if c["papel"] == "" {
		return
	}
	m.enderezar = c["enderezar"] != ""
	m.papel, _ = strconv.Atoi(c["papel"])
	m.motas, _ = strconv.Atoi(c["motas"])
}

func (m *mejoraDeEscaneos) campos() map[string]string {
	c := map[string]string{"papel": strconv.Itoa(m.papel), "motas": strconv.Itoa(m.motas)}
	if m.enderezar {
		c["enderezar"] = "1"
	}
	return m.paginas.en(c)
}

func (d *dialogoHerramientas) mejorar(ancho float32) fyne.CanvasObject {
	a, m := d.a, d.escaneos
	cuanto := func(clave string, valor *int, ancho float32) fyne.CanvasObject {
		opciones := make([]string, len(clavesDeCuanto))
		for i, k := range clavesDeCuanto {
			opciones[i] = a.t(k)
		}
		s := selectorDialogo(opciones, *valor, ancho, func(i int) { *valor = i; a.rehacer() })
		s.Rotulo = a.t(clave)
		return etiquetado(s.Rotulo, ancho, s)
	}
	hueco := tema.Espacio(3)
	mitad := (ancho - hueco) / 2
	hacer := d.secundario("pdf.tools.scans", func() {
		a.aplicar(api.PDFCambio{Op: "escaneos", Campos: m.campos(), Sufijo: a.t("pdf.suffix.scans")})
	})
	_, seEntiende := m.paginas.cuantas()
	hacer.Inerte = hacer.Inerte || !seEntiende || !m.enderezar && m.papel == 0 && m.motas == 0
	return seccion(a.t("pdf.tools.scans"), true,
		notaTenue(a.t("pdf.tools.scans.help"), "text-muted", ancho),
		container.New(ui.Margen{Arr: tema.Espacio(1), Abj: tema.Espacio(1)}, // la `Casilla` de la web mide 24
			casillaDeDialogo(a.t("pdf.tools.scans.straighten"), m.enderezar, ancho, func(si bool) { m.enderezar = si; a.rehacer() })),
		container.New(ui.Fila{Hueco: hueco}, cuanto("pdf.tools.scans.paper", &m.papel, mitad), cuanto("pdf.tools.scans.specks", &m.motas, mitad)),
		m.paginas.vista(a.p.tv, "", ancho),
		container.New(alPrincipio{}, hacer))
}
