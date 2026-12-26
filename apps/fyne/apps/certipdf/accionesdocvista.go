// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Lo que se ve del panel «Acciones y guiones»: cuántas hay, por grupos, y al pie, quitarlas.

// Un formulario con cálculos lleva cientos: un grupo así va plegado, y se enseña por partes.
const (
	accionesDeUnVistazo = 20
	accionesDeUnaVez    = 100
	renglonesDeUnGuion  = 14
)

func (a *panelAcciones) vista() fyne.CanvasObject {
	a.mandos.empezar()
	ancho := anchoUtil()
	partes := []fyne.CanvasObject{textoDeDialogo(a.t("pdf.actions.doc.help"), ancho)}
	if a.leyendo {
		partes = append(partes, a.parrafo(a.t("pdf.working"), ui.Medio, ancho))
	} else if a.informe != nil {
		partes = append(partes, a.resumen(ancho)...)
	}
	if a.fallo != "" {
		partes = append(partes, a.l.falloYReintentar(&a.mandos, a.fallo, func() { a.leer(); a.rehacer() }))
	}
	if a.informe != nil {
		for i, g := range enGrupos(a.informe.Acciones) {
			partes = append(partes, a.grupo("grupo "+strconv.Itoa(i), g, ancho))
		}
		if n := len(a.informe.Acciones); a.informe.Total > n {
			partes = append(partes, textoDeDialogo(a.l.t("pdf.actions.doc.limit", i18n.Vars{"n": n, "total": a.informe.Total}), ancho))
		}
	}
	return apilar(tema.Espacio(3), partes...)
}

func (a *panelAcciones) parrafo(texto string, peso ui.Peso, ancho float32) *ui.Parrafo {
	x := ui.NuevoParrafo(texto, tema.TextoXS, peso, "text", varianteDeAhora()).A(ancho)
	x.PartirPalabras = true // una dirección no tiene por dónde partirse
	return x
}

func (a *panelAcciones) resumen(ancho float32) []fyne.CanvasObject {
	inf := a.informe
	if inf.Total > 0 {
		solas := len(a.suyas(func(x motor.AccionDelDocumento) bool { return x.Sola }))
		return []fyne.CanvasObject{a.parrafo(a.l.t("pdf.actions.doc.summary", i18n.Vars{"n": inf.Total, "auto": solas}), ui.Medio, ancho)}
	}
	out := []fyne.CanvasObject{a.parrafo(a.t("pdf.actions.doc.empty"), ui.Medio, ancho)}
	if inf.Saltos > 0 {
		out = append(out, textoDeDialogo(a.l.t("pdf.actions.doc.jumps", i18n.Vars{"n": inf.Saltos}), ancho))
	}
	return out
}

// plegable es una fila que enseña o esconde lo que lleva debajo. deFabrica es cómo empieza.
func (a *panelAcciones) plegable(nombre, clave, texto string, n int, deFabrica bool, ancho float32) (f *filaDeProblema, abierto bool) {
	abierto, tocado := a.abiertos[clave]
	if !tocado {
		abierto = deFabrica
	}
	f = mandoDe(&a.mandos, nombre, func() *filaDeProblema { return nuevaFilaDeProblema(texto, nil) })
	f.AlPulsar = func() {
		a.abiertos[clave] = !abierto
		a.rehacer()
	}
	f.texto, f.parr.Texto, f.icono, f.ancho = texto, texto, iconos.Ninguno, ancho
	f.poner(n, abierto)
	return f, abierto
}

func (a *panelAcciones) casilla(nombre, rotulo, dice string, marcada bool, ancho float32, f func(bool)) fyne.CanvasObject {
	c := mandoDe(&a.mandos, nombre, func() *casillaNativa { return casillaDeFirma(rotulo, marcada, f) })
	c.rotulo, c.Nombre, c.marcada, c.AlCambiar = rotulo, dice, marcada, f
	o := enDialogo(c, ancho)
	c.tinta = "text"
	c.Refresh()
	return o
}

func (a *panelAcciones) grupo(nombre string, g grupoDeAcciones, ancho float32) fyne.CanvasObject {
	titulo, n := a.t(g.clave), len(g.acciones)
	f, abierto := a.plegable(nombre, g.clave, titulo, n, n <= accionesDeUnVistazo, ancho)
	f.parr.Peso = ui.SemiNegrita
	f.Refresh()
	if !abierto {
		return f
	}
	todas := true
	for _, x := range g.acciones {
		todas = todas && a.elegidas[x.ID]
	}
	elegir := a.t("pdf.actions.doc.pick")
	ven := min(n, max(a.seVen[g.clave], accionesDeUnaVez))
	filas := make([]fyne.CanvasObject, 0, ven+3)
	filas = append(filas, f, a.casilla("todas "+g.clave, elegir, elegir+": "+titulo, todas, ancho, func(si bool) { a.elegir(g.acciones, si) }))
	for _, x := range g.acciones[:ven] {
		filas = append(filas, container.New(conLineaArriba{sep: tema.Espacio(1.5)}, filetePanel(), a.accion(x, ancho)))
	}
	if n > ven {
		mas := min(accionesDeUnaVez, n-ven)
		b := mandoDe(&a.mandos, "mas "+g.clave, func() *Accion { return enlaceBoton("", "text", nil) })
		b.Texto = a.l.t("pdf.actions.doc.more", i18n.Vars{"n": mas})
		b.Nombre, b.Escalon = b.Texto, tema.TextoXS
		b.AlPulsar = func() { a.seVen[g.clave] = ven + mas; a.rehacer() }
		filas = append(filas, container.New(alPrincipio{}, b))
	}
	return apilar(tema.Espacio(1.5), filas...)
}

func (a *panelAcciones) accion(x motor.AccionDelDocumento, ancho float32) fyne.CanvasObject {
	que, donde := a.queEs(x), a.dondeYCuando(x)
	cual := que + " · " + donde
	sangria := ladoCasillaNativa + tema.Espacio(2)
	cabe := ancho - sangria
	sitio := ui.NuevoParrafo(donde, tema.TextoXS, ui.Normal, "text-muted", varianteDeAhora()).A(cabe)
	sitio.PartirPalabras = true
	dentro := []fyne.CanvasObject{sitio}
	if x.Adonde != "" {
		dentro = append(dentro, a.parrafo(x.Adonde, ui.Mono, cabe))
	}
	var hace []fyne.CanvasObject
	for _, h := range x.Hace {
		if y, hay := loQueHace[h]; hay {
			tono := ui.InsigniaNeutra
			if y.ojo {
				tono = ui.InsigniaAviso
			}
			hace = append(hace, ui.NuevaInsignia(a.t(y.clave), tono))
		}
	}
	if len(hace) > 0 {
		dentro = append(dentro, container.New(&filaQueEnvuelve{hueco: tema.Espacio(1), ancho: cabe}, hace...))
	}
	if x.Entendida {
		dentro = append(dentro, textoDeDialogo(a.t("pdf.actions.doc.understood"), cabe))
	}
	if x.Codigo != "" {
		dentro = append(dentro, a.guion(x, cual, cabe)...)
	}
	if x.Pagina >= 0 && x.Rect != nil {
		ver := a.t("pdf.view.reflow.onPage")
		b := mandoDe(&a.mandos, "ver "+x.ID, func() *Accion { return enlaceBoton(ver, "text", nil) })
		b.Nombre, b.Escalon, b.AlPulsar = ver+": "+cual, tema.TextoXS, func() { a.mirar(x) }
		dentro = append(dentro, container.New(alPrincipio{}, b))
	}
	return apilar(tema.Espacio(1),
		a.casilla("accion "+x.ID, que, cual, a.elegidas[x.ID], ancho, func(si bool) { a.elegir([]motor.AccionDelDocumento{x}, si) }),
		container.New(ui.Margen{Izq: sangria}, apilar(tema.Espacio(1), dentro...)))
}

// guion es su código, plegado: se lee y se copia, y no hace nada más.
func (a *panelAcciones) guion(x motor.AccionDelDocumento, cual string, ancho float32) []fyne.CanvasObject {
	rotulo := a.t("scripts.code")
	f, abierto := a.plegable("codigo "+x.ID, x.ID, rotulo, 0, false, ancho)
	f.Nombre = rotulo + ": " + cual
	if !abierto {
		return []fyne.CanvasObject{f}
	}
	letra := mandoDe(&a.mandos, "guion "+x.ID, func() *ui.AreaTexto {
		e := ui.NuevaAreaTexto("")
		medidas := campoPanel(tema.Espacio(2))
		medidas.Mono, medidas.Relleno = true, "bg-subtle"
		e.ConPropia(medidas)
		e.Radio, e.Rotulo, e.Ancho = tema.RadioMD, f.Nombre, ancho
		e.Filas = altoDelGuion(x.Codigo, ancho-2*(medidas.MargenX+tema.Borde))
		e.PonerTexto(x.Codigo)
		e.SoloLectura(true)
		return e
	})
	out := []fyne.CanvasObject{f, letra}
	if x.Recortado {
		out = append(out, textoDeDialogo(a.t("pdf.actions.doc.cut"), ancho))
	}
	copiar := mandoDe(&a.mandos, "copiar "+x.ID, func() *Accion {
		return paraElDedo(botonPanel(a.t("pdf.ai.copy"), tema.TextoXS, tema.Espacio(1), func() {
			fyne.CurrentApp().Clipboard().SetContent(x.Codigo)
			a.copiada = x.ID
			a.rehacer()
		}))
	})
	pie := []fyne.CanvasObject{copiar}
	if a.copiada == x.ID {
		pie = append(pie, ui.NuevoRotulo(a.t("share.copied"), tema.TextoXS, ui.Normal, "text-muted"))
	}
	return append(out, container.New(filaCentrada{tema.Espacio(2)}, pie...))
}

// altoDelGuion son los renglones que ocupa ese código con letra de ancho fijo, sin pasar de los que caben
// de un vistazo.
func altoDelGuion(codigo string, ancho float32) int {
	caben := max(int(ancho/ui.Medir("0", tema.TextoXS, ui.Mono).Width), 1)
	n := 0
	for linea := range strings.SplitSeq(codigo, "\n") {
		n += 1 + max(utf8.RuneCountInString(linea)-1, 0)/caben
		if n >= renglonesDeUnGuion {
			return renglonesDeUnGuion
		}
	}
	return n
}

// ---- El pie ----

// conPie deja a la vista, debajo de lo que se desplaza, quitar las elegidas y todo el JavaScript.
func (a *panelAcciones) conPie(arriba *container.Scroll) fyne.CanvasObject {
	if a.informe == nil || len(a.informe.Acciones) == 0 {
		a.marco = container.New(pieDelPanel{}, arriba)
		return a.marco
	}
	quieto := a.l.trabajando() || a.leyendo
	n := len(a.lasElegidas())
	quitar := mandoDe(&a.mandos, "quitar", func() *Accion {
		return botonPrimario("", tema.TextoXS, tema.Espacio(2), tema.Espacio(1.5), a.quitarElegidas)
	})
	botones := []fyne.CanvasObject{alAnchoDelPanel(quitar, a.l.t("pdf.actions.doc.remove", i18n.Vars{"n": n}), quieto || n == 0)}
	if len(a.lasDeJavaScript()) > 0 {
		b := mandoDe(&a.mandos, "quitar js", func() *Accion { return botonPanel("", tema.TextoXS, tema.Espacio(1.5), a.quitarJavaScript) })
		botones = append(botones, alAnchoDelPanel(b, a.t("pdf.actions.doc.removeJs"), quieto))
	}
	m := rellenoPanel
	a.marco = container.New(pieDelPanel{}, arriba, filetePanel(),
		container.NewVScroll(container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, apilar(tema.Espacio(2), botones...))))
	return a.marco
}

// alAnchoDelPanel reparte el rótulo en los renglones que haga falta: en otros idiomas no cabe en uno.
func alAnchoDelPanel(b *Accion, texto string, inerte bool) *Accion {
	b.Texto, b.Nombre, b.Inerte = texto, texto, inerte
	b.Ancho, b.Alto, b.Envuelto = anchoUtil(), 0, true
	b.Refresh()
	return paraElDedo(b)
}
