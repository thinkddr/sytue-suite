// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// El póster: cuánto se amplía, en qué papel, cuánto se repite en las hojas vecinas y qué
// lleva cada una para montarlas. Es `OpcionesDePoster.tsx`.

const puntosPorMM = 72 / 25.4

// papelesDePoster son `PAPELES`, en puntos y de pie; el último es el de la página.
var papelesDePoster = []struct {
	clave string
	mide  [2]float64
}{
	{"layout.size.a4", [2]float64{595.28, 841.89}},
	{"A3", [2]float64{841.89, 1190.55}},
	{"layout.size.letter", [2]float64{612, 792}},
	{"pdf.poster.samePaper", [2]float64{}},
}

type opcionesDePoster struct {
	escala, solape *ui.Entrada
	papel          int
	marcas, rotulo bool
}

func nuevasOpcionesDePoster(a *dialogoAbierto) *opcionesDePoster {
	o := &opcionesDePoster{escala: entradaDialogo("", 0), solape: entradaDialogo("", 0), marcas: true, rotulo: true}
	o.escala.Rotulo, o.solape.Rotulo = a.t("pdf.poster.scale"), a.t("pdf.poster.overlap")
	o.escala.PonerTexto("200")
	o.solape.PonerTexto("5")
	for _, e := range []*ui.Entrada{o.escala, o.solape} {
		e.AlCambiar(func(string) { e.Invalida = false; a.rehacer() })
	}
	return o
}

// vale marca y corrige lo que se sale de sus topes.
func (o *opcionesDePoster) vale() bool {
	escala, solape := enSusTopes(o.escala, 10, 2000), enSusTopes(o.solape, 0, 35)
	return escala && solape
}

func (o *opcionesDePoster) numero(e *ui.Entrada) float64 {
	n, _ := strconv.Atoi(strings.TrimSpace(e.Texto()))
	return float64(n)
}

// hojas son las que saldrían de esas páginas; 0 si no se sabe cómo es alguna.
func (o *opcionesDePoster) hojas(paginas []int, c *Contenido) int {
	total := 0
	for _, n := range paginas {
		if n > len(c.Paginas) || o.numero(o.escala) <= 0 {
			return 0
		}
		p := c.Paginas[n-1]
		columnas, filas, _ := motor.CuadriculaDePoster(p.Ancho, p.Alto, motor.OpcionesPoster{
			Escala: o.numero(o.escala) / 100, Papel: papelesDePoster[o.papel].mide, Solape: o.numero(o.solape) * puntosPorMM,
		})
		total += columnas * filas
	}
	return total
}

func (o *opcionesDePoster) vista(a *dialogoAbierto, paginas []int, ancho float32) []fyne.CanvasObject {
	papeles := make([]string, len(papelesDePoster))
	for i, x := range papelesDePoster {
		if papeles[i] = x.clave; strings.Contains(x.clave, ".") {
			papeles[i] = a.t(x.clave)
		}
	}
	hueco := tema.Espacio(3)
	medio := (ancho - hueco) / 2
	papel := selectorDialogo(papeles, o.papel, ancho, func(i int) { o.papel = i; a.rehacer() })
	papel.Rotulo = a.t("pdf.poster.paper")
	o.escala.Ancho, o.solape.Ancho = medio, medio
	cuenta := ""
	if n := o.hojas(paginas, a.p.Contenido); n > 0 {
		cuenta = a.p.tv("pdf.poster.count", i18n.Vars{"total": n})
	}
	return []fyne.CanvasObject{
		etiquetado(papel.Rotulo, ancho, papel),
		container.New(ui.Rejilla{Fijas: 2, Hueco: hueco},
			etiquetado(o.escala.Rotulo, medio, o.escala), etiquetado(o.solape.Rotulo, medio, o.solape)),
		casillaDeDialogo(a.t("pdf.poster.marks"), o.marcas, ancho, func(v bool) { o.marcas = v }),
		casillaDeDialogo(a.t("pdf.poster.labels"), o.rotulo, ancho, func(v bool) { o.rotulo = v }),
		textoDeDialogo(cuenta, ancho),
	}
}

// en suma los campos que entiende el motor (`PageLayoutFields`).
func (o *opcionesDePoster) en(campos map[string]string, p *Pantalla) {
	campos["escala"] = strings.TrimSpace(o.escala.Texto())
	campos["solape"] = strconv.FormatFloat(o.numero(o.solape)*puntosPorMM, 'f', -1, 64)
	if m := papelesDePoster[o.papel].mide; m[0] > 0 {
		campos["papel"] = fmt.Sprintf("%g,%g", m[0], m[1])
	}
	if o.marcas {
		campos["marcas"] = "1"
	}
	if o.rotulo {
		campos["rotulo"] = p.tv("pdf.poster.label", i18n.Vars{
			"name": p.nombreSinExtension(), "page": "{pagina}", "row": "{fila}", "column": "{columna}",
		})
	}
}
