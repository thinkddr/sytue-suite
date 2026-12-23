// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Lo que se ve del panel «Imprenta»: para qué papel, lo que saldría mal, las tintas y la hoja;
// al pie, siempre a la vista, hacer la copia.

// nivelesDeImprenta van de lo que seguro que sale mal a lo que solo conviene saber.
var nivelesDeImprenta = []struct {
	nivel, clave string
	icono        iconos.Icono
	tinta        string
}{
	{"error", "pdf.press.bad", iconos.Peligro, "danger-text"},
	{"aviso", "pdf.press.risk", iconos.Aviso, "warning-text"},
	{"nota", "pdf.press.know", iconos.Informacion, "text-muted"},
}

// tintasDeSiempre son las de la cuatricromía, con cómo se ven en el papel.
var tintasDeSiempre = map[string]struct{ clave, color string }{
	"Cyan":    {"pdf.press.ink.cyan", "#00a0e0"},
	"Magenta": {"pdf.press.ink.magenta", "#e2007a"},
	"Yellow":  {"pdf.press.ink.yellow", "#ffec00"},
	"Black":   {"pdf.press.ink.black", "#1d1d1b"},
}

func (a *panelImprenta) vista() fyne.CanvasObject {
	a.mandos.empezar()
	ancho := anchoUtil()
	partes := []fyne.CanvasObject{etiquetado(a.t("pdf.poster.paper"), ancho, a.selectorDePapel(ancho)), a.vistaEnTintas(ancho)}
	if a.fallo != "" {
		otra := mandoDe(&a.mandos, "reintentar", func() *Accion {
			return paraElDedo(botonPanel(a.t("pdf.retry"), tema.TextoXS, tema.Espacio(1.5), func() { a.leer(); a.rehacer() }))
		})
		partes = append(partes, apilar(tema.Espacio(2),
			ui.NuevoParrafo(a.fallo, tema.TextoXS, ui.Normal, "danger-text", varianteDeAhora()).A(ancho), container.New(alPrincipio{}, otra)))
	}
	if a.leyendo {
		partes = append(partes, textoDeDialogo(a.t("pdf.ai.working"), ancho))
	}
	if a.informe != nil {
		partes = append(partes, a.problemas(ancho)...)
		partes = append(partes, a.tintas(ancho)...)
		partes = append(partes, a.bloque("common.size", ui.NuevoRotulo(fmt.Sprintf("%.0f × %.0f mm", a.informe.Ancho, a.informe.Alto), tema.TextoXS, ui.Normal, "text")),
			a.opciones(ancho))
	}
	return apilar(tema.Espacio(4), partes...)
}

// bloque es una parte con su título.
func (a *panelImprenta) bloque(clave string, dentro ...fyne.CanvasObject) fyne.CanvasObject {
	titulo := ui.NuevoParrafo(a.t(clave), tema.TextoXS, ui.SemiNegrita, "text", varianteDeAhora()).A(anchoUtil())
	return apilar(tema.Espacio(1.5), append([]fyne.CanvasObject{titulo}, dentro...)...)
}

func (a *panelImprenta) selectorDePapel(ancho float32) fyne.CanvasObject {
	s := mandoDe(&a.mandos, "papel", func() *ui.Selector {
		s := ui.NuevoSelector(nil, a.elegirPapel)
		s.Rotulo, s.Ancho = a.t("pdf.poster.paper"), ancho
		s.Propio = &ui.SelectorPropio{Campo: campoPanel(tema.Espacio(1)), Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
		return s
	})
	s.Opciones, s.Elegida = a.opcionesDePapel()
	s.Refresh()
	return s
}

// ---- Lo que saldría mal ----

func (a *panelImprenta) problemas(ancho float32) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	for _, x := range nivelesDeImprenta {
		var filas []fyne.CanvasObject
		for _, pr := range a.informe.Problemas {
			if pr.Nivel == x.nivel {
				filas = append(filas, a.problema(pr, x.icono, x.tinta, ancho)...)
			}
		}
		if len(filas) > 0 {
			out = append(out, a.bloque(x.clave, filas...))
		}
	}
	if !slices.ContainsFunc(a.informe.Problemas, func(pr motor.ProblemaDeImprenta) bool { return pr.Nivel != "nota" }) {
		out = slices.Insert(out, 0, conGlifo(iconos.Tic, "success-text", a.t("pdf.press.ok"), "success-text", ancho))
	}
	return out
}

func (a *panelImprenta) problema(pr motor.ProblemaDeImprenta, icono iconos.Icono, tinta string, ancho float32) []fyne.CanvasObject {
	texto := a.t(textosDeImprenta[pr.Codigo])
	if slices.Contains(delFichero, pr.Codigo) || len(pr.Sitios) == 0 {
		return []fyne.CanvasObject{conGlifo(icono, tinta, texto, "text", ancho)}
	}
	f := mandoDe(&a.mandos, "problema "+pr.Codigo, func() *filaDeProblema {
		f := nuevaFilaDeProblema(texto, func() {
			a.abiertos[pr.Codigo] = !a.abiertos[pr.Codigo]
			a.rehacer()
		})
		f.icono, f.tinta = icono, tinta
		return f
	})
	f.poner(pr.Veces, a.abiertos[pr.Codigo])
	if !a.abiertos[pr.Codigo] {
		return []fyne.CanvasObject{f}
	}
	return []fyne.CanvasObject{f, a.sitios(pr, ancho-tema.Espacio(3))}
}

// sitios son los de un problema; pulsar uno va a él.
func (a *panelImprenta) sitios(pr motor.ProblemaDeImprenta, ancho float32) fyne.CanvasObject {
	ven := pr.Sitios[:min(len(pr.Sitios), sitiosDeProblema)]
	filas := make([]fyne.CanvasObject, 0, len(ven)+1)
	for k, s := range ven {
		f := mandoDe(&a.mandos, pr.Codigo+" "+strconv.Itoa(k), func() *filaAccesible { return nuevaFilaAccesible(ancho) })
		f.texto = a.l.t("pdf.page.n", i18n.Vars{"n": a.l.c.NombreDePagina(s.Pagina + 1)})
		f.detalle, f.elegida = a.detalleDe(pr.Codigo, s), a.sitio != nil && *a.sitio == s
		f.AlPulsar = func() { a.mirar(s); a.rehacer() }
		f.nombrar()
		filas = append(filas, f)
	}
	if len(pr.Sitios) > len(ven) {
		filas = append(filas, textoDeDialogo(a.l.t("pdf.access.many", i18n.Vars{"count": len(ven)}), ancho))
	}
	return container.New(ui.Margen{Izq: tema.Espacio(3)}, apilar(0, filas...))
}

// ---- Las tintas y la hoja ----

func (a *panelImprenta) tintas(ancho float32) []fyne.CanvasObject {
	if len(a.informe.Tintas) == 0 || a.enTintas != nil { // la vista lleva las suyas
		return nil
	}
	lado, hueco := tema.Espacio(3.5), tema.Espacio(1.5)
	filas := make([]fyne.CanvasObject, len(a.informe.Tintas))
	for i, x := range a.informe.Tintas {
		nombre, hex := x.Nombre, x.Color
		if s, hay := tintasDeSiempre[x.Nombre]; hay && !x.Plana {
			nombre, hex = a.t(s.clave), s.color
		}
		tono, _ := tokens.ParseColor(hex)
		muestra := canvas.NewRectangle(tono)
		muestra.CornerRadius, muestra.StrokeWidth, muestra.StrokeColor = 0.25*tema.Rem, tema.Borde, tema.Color("border", varianteDeAhora())
		filas[i] = container.New(filaCentrada{hueco}, container.NewGridWrap(fyne.NewSquareSize(lado), muestra),
			ui.NuevoParrafo(nombre, tema.TextoXS, ui.Normal, "text", varianteDeAhora()).A(ancho-lado-hueco))
	}
	return []fyne.CanvasObject{a.bloque("pdf.press.inks", filas...)}
}

// opciones son los límites con los que se mira, plegados.
func (a *panelImprenta) opciones(ancho float32) fyne.CanvasObject {
	const abiertas = "opciones"
	f := mandoDe(&a.mandos, abiertas, func() *filaDeProblema {
		f := nuevaFilaDeProblema(a.t("mobile.more"), func() {
			a.abiertos[abiertas] = !a.abiertos[abiertas]
			a.rehacer()
		})
		f.icono, f.tinta = iconos.Ajustes, "text-muted"
		return f
	})
	f.poner(0, a.abiertos[abiertas])
	partes := []fyne.CanvasObject{f}
	if a.abiertos[abiertas] {
		for _, x := range limitesDeImprenta {
			if x.campo == limiteDeTinta && a.enTintas != nil && a.enTintas.marca {
				continue // está con lo que marca
			}
			partes = append(partes, etiquetado(a.t(x.clave), ancho, a.campoDeLimite(x, ancho)))
		}
	}
	return apilar(tema.Espacio(2), partes...)
}

func (a *panelImprenta) campoDeLimite(x limiteDeImprenta, ancho float32) fyne.CanvasObject {
	e := mandoDe(&a.mandos, x.campo, func() *ui.Entrada {
		e := nuevoCampoPanel("", tema.Espacio(1), tema.RadioMD, ancho)
		e.Propia.Tactil = ui.EsTactil()
		e.Rotulo = a.t(x.clave)
		e.AlEnfocar = func(dentro bool) {
			if !dentro {
				a.ponerLimite(x, e)
			}
		}
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			a.ponerLimite(x, e)
			return true
		}
		return e
	})
	if !e.Enfocado() {
		e.PonerTexto(a.valorDe(x))
	}
	return e
}

// ---- El pie ----

// conPie deja a la vista, debajo de lo que se desplaza, el botón de la copia.
func (a *panelImprenta) conPie(arriba *container.Scroll) fyne.CanvasObject {
	b := mandoDe(&a.mandos, "copia", func() *Accion {
		return paraElDedo(botonPrimario(a.t("pdf.press.copy"), tema.TextoXS, tema.Espacio(2), tema.Espacio(1.5), a.pedirCopia))
	})
	b.Ancho, b.Inerte = anchoUtil(), a.l.trabajando()
	m := rellenoPanel
	a.marco = container.New(pieDelPanel{}, arriba, filetePanel(),
		container.NewVScroll(container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, b)))
	return a.marco
}
