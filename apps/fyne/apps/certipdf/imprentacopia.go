// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"encoding/base64"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// sangreMaxima es la que admite el motor, en milímetros.
const sangreMaxima = 50

// copiaParaImprenta es el diálogo que la hace, para el papel elegido en el panel. En un paso de una
// acción también lo pregunta.
type copiaParaImprenta struct {
	dialogoDePaginas
	papelDeImprenta
	// deCual es el papel, como se lee en el panel.
	deCual              string
	titulo, sangre      *ui.Entrada
	marcas, comentarios bool
}

func (a *panelImprenta) pedirCopia() {
	a.l.pant.montarDialogo(a.t("pdf.press.copy.title"), ui.DialogoMD, func(d *dialogoAbierto) pintaDialogo {
		c := nuevaCopiaParaImprenta(d, a.papelDeImprenta)
		c.deCual = a.nombreDelPapel()
		return c.vista
	})
}

func nuevaCopiaParaImprenta(a *dialogoAbierto, papel papelDeImprenta) *copiaParaImprenta {
	c := &copiaParaImprenta{dialogoDePaginas: dialogoDePaginas{a}, papelDeImprenta: papel, titulo: entradaDialogo("", 0), sangre: entradaDialogo("", 0)}
	c.titulo.Rotulo, c.sangre.Rotulo = a.t("pdf.meta.field.title"), a.t("pdf.press.bleed")
	c.sangre.PonerTexto("0")
	if a.paso != nil {
		c.poner(a.paso.Campos)
	}
	c.sangre.AlCambiar(func(string) { c.sangre.Invalida = false })
	return c
}

// poner trae lo que ya tenía el paso.
func (c *copiaParaImprenta) poner(campos map[string]string) {
	c.papel = campos["condicion"]
	if datos, err := base64.StdEncoding.DecodeString(campos["perfil"]); err == nil && len(datos) > 0 {
		c.papel, c.perfil = perfilAjeno, ficheroElegido{nombre: "ICC", datos: datos} // el nombre no se guarda
	}
	c.sangre.PonerTexto(cmp.Or(campos["sangre"], "0"))
	c.marcas = campos["marcas"] == "1"
	c.comentarios = campos["sangre"] != "" && campos["anotaciones"] == ""
}

func (c *copiaParaImprenta) vista(ancho float32) fyne.CanvasObject {
	a := c.a
	c.titulo.Ancho, c.sangre.Ancho = ancho, ancho
	partes := []fyne.CanvasObject{textoDeDialogo(a.t("pdf.press.copy.help"), ancho)}
	if a.paso != nil {
		// El título lo pone cada documento.
		c.pie(a.t("pdf.apply"), false, c.hacer)
		partes = append(partes, c.elegirPapel(ancho))
	} else {
		c.pie(a.t("pdf.press.copy.run"), false, c.hacer)
		partes = append(partes,
			etiquetado(a.t("pdf.poster.paper"), ancho, ui.NuevoParrafo(c.deCual, tema.TextoXS, ui.Normal, "text", varianteDeAhora()).A(ancho)),
			etiquetado(c.titulo.Rotulo, ancho, c.titulo, notaDialogo(a.t("pdf.press.copy.titleHelp"), ancho)))
	}
	return c.montar(append(partes,
		etiquetado(c.sangre.Rotulo, ancho, c.sangre, notaDialogo(a.t("pdf.press.copy.bleedHelp"), ancho)),
		container.New(ui.Columna{Hueco: tema.Espacio(2)},
			casillaDeDialogo(a.t("pdf.press.copy.marks"), c.marcas, ancho, func(si bool) { c.marcas = si }),
			casillaDeDialogo(a.t("pdf.press.copy.comments"), c.comentarios, ancho, func(si bool) { c.comentarios = si })))...)
}

func (c *copiaParaImprenta) elegirPapel(ancho float32) fyne.CanvasObject {
	a := c.a
	rotulos, cual := c.rotulosDelPapel(a.t, a.t("pdf.press.paper.each"))
	s := selectorDialogo(rotulos, cual, ancho, func(i int) {
		if c.papeles[i] != otroPerfil {
			c.papel = c.papeles[i]
			return
		}
		a.rehacer() // hasta que haya fichero, sigue el de antes
		pedirPerfil(a.p.tv, func(f ficheroElegido, fallo string) {
			if a.fallo = fallo; fallo == "" {
				c.papel, c.perfil = perfilAjeno, f
			}
			if a.abierto() {
				a.rehacer()
			}
		})
	})
	s.Rotulo = a.t("pdf.poster.paper")
	return etiquetado(s.Rotulo, ancho, s)
}

func (c *copiaParaImprenta) campos() map[string]string {
	campos := map[string]string{"sangre": strings.TrimSpace(c.sangre.Texto())}
	if c.a.paso == nil {
		campos["titulo"] = strings.TrimSpace(c.titulo.Texto())
	}
	c.enCampos(campos)
	if c.marcas {
		campos["marcas"] = "1"
	}
	if !c.comentarios {
		campos["anotaciones"] = string(motor.SinComentarios)
	}
	return campos
}

// hacer guarda la copia y la abre: es la que se entrega.
func (c *copiaParaImprenta) hacer() {
	a := c.a
	if !enSusTopes(c.sangre, 0, sangreMaxima) {
		return
	}
	cambio := api.PDFCambio{Op: "imprenta", Campos: c.campos(), Sufijo: a.t("pdf.suffix.press")}
	if a.paso != nil {
		a.aplicar(cambio)
		return
	}
	a.fallo = ""
	a.p.Aplicar(cambio, "", func(bien bool) {
		a.alAplicar(bien)
		if p := a.p; bien && p.Copia != "" && p.AlAbrirRuta != nil {
			p.AlAbrirRuta(p.Copia)
		}
	})
	a.rehacer()
}
