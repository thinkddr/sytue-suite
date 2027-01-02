// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los deslizadores del panel por grupos y la pestaña de capas (`PanelDeCapas.tsx`): lo de la
// herramienta puesta, «Añadir capa», la lista y los mandos de la elegida (mandos_capa.go).

// rotulosDeGrupo son los de los grupos, en el orden de sus constantes.
var rotulosDeGrupo = [...]string{
	grupoLuz: "editor.groupLight", grupoColor: "editor.groupColor", grupoDetalle: "editor.groupDetail",
	grupoEfectos: "editor.groupEffects", grupoLente: "editor.lens", grupoGeometria: "editor.groupGeometry",
}

// mandoOpacidad es el deslizador de la capa elegida, y el nombre de su parámetro.
const mandoOpacidad = "opacidad"

// mandosDeGrupo son los deslizadores de un grupo. Los de geometría y los de la lente no son un
// paso de color: cada uno es un parámetro del mismo.
func mandosDeGrupo(g int) (tipos []string) {
	switch g {
	case grupoGeometria:
		return []string{api.PasoEnderezar, ejeVertical, ejeHorizontal}
	case grupoLente:
		for _, l := range catalogo().Lente {
			tipos = append(tipos, l.ID)
		}
		return tipos
	}
	for _, a := range Ajustes[:] {
		if a.Grupo == g {
			tipos = append(tipos, a.Tipo)
		}
	}
	return tipos
}

// mandosDelEditor son todos, que la app conserva entre repintados.
func mandosDelEditor() (tipos []string) {
	for g := range rotulosDeGrupo {
		tipos = append(tipos, mandosDeGrupo(g)...)
	}
	return tipos
}

// conCuadricula son los que mueven las rectas, y enseñan encima la cuadrícula.
func conCuadricula(tipo string) bool {
	return tipo == api.PasoEnderezar || tipo == ejeVertical || tipo == ejeHorizontal || tipo == mandoDistorsion
}

// mandoDistorsion es el único de la lente que mueve las rectas.
const mandoDistorsion = "distorsion"

// deLente es ese mando de la lente, si lo es.
func deLente(tipo string) (conRotulo, bool) {
	for _, l := range catalogo().Lente {
		if l.ID == tipo {
			return l, true
		}
	}
	return conRotulo{}, false
}

// rangoAjuste es el recorrido de cada deslizador, el de `limitesDeAjuste` de la web. Darles
// uno común dejaría la exposición moviéndose cinco veces más despacio. Enderezar va en
// grados.
func rangoAjuste(tipo string) (float64, float64) {
	if tipo == api.PasoEnderezar {
		return -model.MaxEnderezar, model.MaxEnderezar
	}
	if a, hay := ajusteDe(tipo); hay {
		return a.Min, a.Max
	}
	return -1, 1
}

// claveAjuste es el rótulo de cada deslizador (`ROTULO` de catalogo.ts).
func claveAjuste(tipo string) string {
	switch tipo {
	case api.PasoEnderezar:
		return "editor.straighten"
	case ejeVertical:
		return "editor.perspectiveV"
	case ejeHorizontal:
		return "editor.perspectiveH"
	}
	if l, hay := deLente(tipo); hay {
		return l.Rotulo
	}
	a, _ := ajusteDe(tipo)
	return a.Clave
}

// valorDelMando es lo que marca un deslizador y cómo se escribe en su idioma.
func (d Editor) valorDelMando(v Vista, tipo string) (float64, string) {
	var valor float64
	decimales, unidad := 2, ""
	switch tipo {
	case api.PasoEnderezar:
		valor, decimales, unidad = gradosDe(d.Receta), 1, "°"
	case ejeVertical, ejeHorizontal:
		valor = perspectivaDe(d.Receta, tipo)
	default:
		if _, lente := deLente(tipo); lente {
			valor = lenteDe(d.Receta, tipo)
		} else {
			valor = valorDe(d.Receta, tipo)
		}
	}
	signo := ""
	if valor > 0 {
		signo = "+"
	}
	return valor, signo + i18n.FormatFixed(v.T.Locale(), valor, decimales) + unidad
}

// grupoPlegable es el `<details>` de un grupo: su filete, el rótulo con el galón y, abierto, lo
// de dentro.
func grupoPlegable(v Vista, rotulo string, plegado bool, al func(), cuerpo []ui.Bloque) fyne.CanvasObject {
	galon := iconos.ChevronAbajo
	if plegado {
		galon = iconos.ChevronDerecha
	}
	b := filaPlana(v, rotulo, galon, al)
	b.Peso = ui.SemiNegrita
	filete := canvas.NewRectangle(tema.Color("border-subtle", v.Variante))
	return ui.PilaBloques(slices.Concat([]ui.Bloque{
		{Obj: filete, Alto: func(float32) float32 { return tema.Borde }, Margen: tema.Espacio(1)},
		{Obj: b, Margen: tema.Espacio(1)},
	}, cuerpo)...)
}

// filaPlana es un botón a todo lo ancho, sin borde: la cabecera de un grupo o el nombre de
// una capa.
func filaPlana(v Vista, rotulo string, icono iconos.Icono, al func()) *BotonEditor {
	b := NuevoBotonEditor(rotulo, al)
	b.dePlano(v, icono)
	return b
}

func (b *BotonEditor) dePlano(v Vista, icono iconos.Icono) {
	b.Escalon, b.MargenY, b.Radio, b.Hueco = tema.TextoSM, tema.Espacio(1.5), tema.RadioSM, tema.Espacio(2)
	if icono != iconos.Ninguno {
		b.Glifo, b.LadoGlifo = iconos.Trazo(icono, 16, "text-muted", v.Variante).Objeto(), 16
	}
	b.Estilo = func(v tema.Variante, b *BotonEditor) (color.NRGBA, color.NRGBA, color.NRGBA) {
		fondo, tinta := color.NRGBA{}, "text"
		if b.TintaNormal != "" {
			tinta = b.TintaNormal
		}
		if b.Elegido {
			return fondo, fondo, tema.Color("primary-text", v)
		}
		if b.Encima() {
			fondo = tema.Color("bg-subtle", v)
		}
		return fondo, color.NRGBA{}, tema.Color(tinta, v)
	}
}

// pestanaCapas es la herramienta puesta, «Añadir capa», la lista y los mandos de la elegida.
func pestanaCapas(v Vista, d Editor) []ui.Bloque {
	t := d.taller()
	capas := capasDe(d.Receta)
	capa := d.laCapa(capas)
	t.renovar(d, capa)
	var bloques []ui.Bloque
	if o := t.opcionesDeHerramienta(v, d, suParte(capa, d.parte)); o != nil {
		bloques = append(bloques, ui.Bloque{Obj: o})
	}
	bloques = append(bloques, ui.Bloque{Obj: container.NewBorder(nil, nil, botonDeAnyadir(v, d, t), enMedio(t.botonDeLUT(v, d)))})
	if len(capas) == 0 {
		return append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.noLayers"), tema.TextoSM, ui.Normal, "text-muted", v.Variante), 0))
	}
	bloques = append(bloques, t.lista(v, d, capas)...)
	if g := t.deGeometria(v, d); g != nil {
		bloques = append(bloques, ui.Bloque{Obj: g})
	}
	switch {
	case capa == nil:
	case capa.Bloqueo:
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.layerIsLocked"), tema.TextoSM, ui.Normal, "text-muted", v.Variante), 0))
	default:
		bloques = append(bloques, ui.Bloque{Obj: ui.PilaBloques(t.mandosDe(v, d, *capa)...)})
	}
	return bloques
}

// botonDeAnyadir abre el menú con las capas que se pueden estrenar, por grupos.
func botonDeAnyadir(v Vista, d Editor, t *taller) *ui.Boton {
	rotulo := v.Traduce("editor.addLayer")
	var b *ui.Boton
	b = ui.NuevoBoton(rotulo, func() {
		grupos := make([][]fyne.CanvasObject, 0, len(catalogo().Capas))
		for _, g := range catalogo().Capas {
			grupo := []fyne.CanvasObject{rotuloDeMenu(v, g.Rotulo)}
			for _, tipo := range g.Tipos {
				if d.DeFrente && tipo == model.PasoProyeccion {
					continue // una vista no lleva otra dentro
				}
				grupo = append(grupo, ui.NuevoElementoMenu(v.Traduce(catalogo().Rotulos[tipo]), iconos.Ninguno, func() { t.anyadir(tipo) }))
			}
			grupos = append(grupos, grupo)
		}
		mostrarMenu(rotulo, b, gruposConFilete(grupos...))
	}).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Mas, 0)
	b.Inerte = d.apagado() || model.Receta(d.Receta).CuantosPasos() >= model.MaxPasos
	return b
}
