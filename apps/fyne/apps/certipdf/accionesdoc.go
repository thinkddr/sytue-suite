// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
El panel «Acciones y guiones»: lo que el documento haría solo o al pulsarlo en otro lector, con su
código y su dirección a la vista, y quitarlo. Nada de esto se ejecuta ni se abre: son textos. Es
`accionesDelDocumento.ts` y `PanelDeAcciones.tsx`; lo que se ve está en accionesdocvista.go.
*/

const opQuitarAcciones = "quitar-acciones"

// todoElJavaScript lo dice sin nombrar ninguna.
var todoElJavaScript = map[string][]string{"tipos": {"JavaScript"}}

type panelAcciones struct {
	informeDelDocumento[motor.AccionesDelDocumento]
	l *PanelLateral

	elegidas map[string]bool
	// abiertos son los grupos y los guiones que se han desplegado o plegado a mano.
	abiertos map[string]bool
	// seVen son cuántas se enseñan de un grupo largo, por su clave.
	seVen map[string]int
	// copiada es la última cuyo guion se ha copiado, y senalada, la que se enmarca en su página.
	copiada  string
	senalada *motor.AccionDelDocumento
	mandos   mandos
	marco    *fyne.Container
}

func (l *PanelLateral) acciones() fyne.CanvasObject {
	a := l.accionesP
	if a.de != l.c {
		a.leer()
	}
	return a.vista()
}

// abrirAcciones enseña el panel, que hasta que se pide no está.
func (p *Pantalla) abrirAcciones() {
	if p.panel == nil || p.Contenido == nil {
		return
	}
	if p.panel.accionesP == nil {
		p.panel.accionesP = &panelAcciones{l: p.panel, abiertos: map[string]bool{}, seVen: map[string]int{}}
	}
	p.abrirPanel(PanelAcciones)
}

// leer pide `op: acciones`.
func (a *panelAcciones) leer() {
	a.de, a.senalada = a.l.c, nil
	a.preguntar(a.l.pant, "/pdf/edit", map[string]string{"op": "acciones"}, func() {
		a.elegidas, a.copiada = nil, "" // las de otra lista ya no son estas
		a.rehacer()
	})
}

func (a *panelAcciones) elegir(cuales []motor.AccionDelDocumento, si bool) {
	if a.elegidas == nil {
		a.elegidas = map[string]bool{}
	}
	for _, x := range cuales {
		if si {
			a.elegidas[x.ID] = true
		} else {
			delete(a.elegidas, x.ID)
		}
	}
	a.rehacer()
}

// suyas son las que cumplen eso, en su orden.
func (a *panelAcciones) suyas(es func(motor.AccionDelDocumento) bool) []motor.AccionDelDocumento {
	var out []motor.AccionDelDocumento
	for _, x := range a.informe.Acciones {
		if es(x) {
			out = append(out, x)
		}
	}
	return out
}

func (a *panelAcciones) lasElegidas() []motor.AccionDelDocumento {
	return a.suyas(func(x motor.AccionDelDocumento) bool { return a.elegidas[x.ID] })
}

func (a *panelAcciones) lasDeJavaScript() []motor.AccionDelDocumento {
	return a.suyas(func(x motor.AccionDelDocumento) bool { return x.Tipo == "JavaScript" })
}

func (a *panelAcciones) quitarElegidas() {
	cuales := a.lasElegidas()
	ids := make([]string, len(cuales))
	for i, x := range cuales {
		ids[i] = x.ID
	}
	a.quitar(cuales, map[string][]string{"ids": ids})
}

func (a *panelAcciones) quitarJavaScript() {
	a.quitar(a.lasDeJavaScript(), todoElJavaScript)
}

// quitar pregunta antes si alguna la aplica también este lector, porque entonces se nota.
func (a *panelAcciones) quitar(cuales []motor.AccionDelDocumento, datos map[string][]string) {
	p := a.l.pant
	aplicar := func() {
		p.Aplicar(api.PDFCambio{Op: opQuitarAcciones, Datos: datos}, p.t("pdf.saved.annotated"), nil)
	}
	if slices.ContainsFunc(cuales, func(x motor.AccionDelDocumento) bool { return x.Entendida }) {
		p.confirmar(p.t("pdf.actions.doc.understood.confirm"), p.t("action.removeItem"), aplicar)
		return
	}
	aplicar()
}

// trasFallar vuelve a leer si el documento ya no es el que se enseñaba.
func (a *panelAcciones) trasFallar(err error) {
	var e *api.Error
	if a != nil && errors.As(err, &e) && e.Code() == "pdf_actions_changed" {
		a.leer()
	}
}

func (a *panelAcciones) mirar(x motor.AccionDelDocumento) {
	a.senalada = &x
	a.l.pant.verSitio(sitioDelPanel{x.Pagina, x.Rect})
	a.rehacer()
}

func (a *panelAcciones) t(clave string) string { return a.l.t(clave, nil) }

func (a *panelAcciones) rehacer() {
	if a.l.on == PanelAcciones {
		a.l.Recomponer()
	}
	a.l.pant.refrescarEtiquetas()
}

func (a *panelAcciones) trasComponer() {
	if a != nil && a.l.on == PanelAcciones && a.marco != nil {
		a.mandos.noPerderElFoco(a.marco, "grupo 0")
	}
}

// ---- Cómo se cuentan ----

func delTipo(tipos ...string) func(motor.AccionDelDocumento) bool {
	return func(x motor.AccionDelDocumento) bool { return slices.Contains(tipos, x.Tipo) }
}

// gruposDeAcciones van en el orden en que se enseñan: primero, lo que ocurre sin tocar nada.
var gruposDeAcciones = []struct {
	clave string
	es    func(motor.AccionDelDocumento) bool
}{
	{"pdf.actions.doc.group.auto", func(x motor.AccionDelDocumento) bool { return x.Sola }},
	{"pdf.actions.doc.group.scripts", delTipo("JavaScript", "FormCalc")},
	{"pdf.actions.doc.group.web", delTipo("URI")},
	{"pdf.actions.doc.group.forms", delTipo("SubmitForm")},
	{"pdf.actions.doc.group.files", delTipo("Launch", "ImportData", "GoToR", "GoToE", "Thread")},
	{"pdf.actions.doc.group.other", func(motor.AccionDelDocumento) bool { return true }},
}

type grupoDeAcciones struct {
	clave    string
	acciones []motor.AccionDelDocumento
}

// enGrupos pone cada una en el primero que le toca; los vacíos no están.
func enGrupos(acciones []motor.AccionDelDocumento) []grupoDeAcciones {
	grupos := make([]grupoDeAcciones, len(gruposDeAcciones))
	for _, x := range acciones {
		for i, g := range gruposDeAcciones {
			if g.es(x) {
				grupos[i].clave, grupos[i].acciones = g.clave, append(grupos[i].acciones, x)
				break
			}
		}
	}
	return slices.DeleteFunc(grupos, func(g grupoDeAcciones) bool { return len(g.acciones) == 0 })
}

var tiposDeAccion = map[string]string{
	"URI": "pdf.field.action.web", "Launch": "pdf.actions.doc.type.launch",
	"SubmitForm": "pdf.actions.doc.type.submit", "ImportData": "pdf.actions.doc.type.import",
	"GoToR": "pdf.actions.doc.type.document", "GoToE": "pdf.actions.doc.type.document",
	"Thread": "pdf.actions.doc.type.document", "Named": "pdf.actions.doc.type.command",
	"Hide": "pdf.actions.doc.type.hide", "ResetForm": "pdf.actions.doc.type.reset",
	"SetOCGState": "pdf.actions.doc.type.layers", "Rendition": "pdf.actions.doc.type.media",
	"Movie": "pdf.actions.doc.type.media", "Sound": "pdf.actions.doc.type.media",
	"RichMediaExecute": "pdf.actions.doc.type.media", "Trans": "pdf.trans.title",
}

var sitiosDeAccion = map[string]string{
	"documento": "pdf.ribbon.group.document", "campo": "common.field", "enlace": "group.link",
	"comentario": "pdf.kind.Text", "marcador": "pdf.actions.doc.bookmark",
}

var cuandoOcurre = map[string]string{
	"abrir": "pdf.actions.doc.when.open", "antes-de-cerrar": "pdf.actions.doc.when.close",
	"antes-de-guardar": "pdf.actions.doc.when.save", "despues-de-guardar": "pdf.actions.doc.when.saved",
	"antes-de-imprimir": "pdf.actions.doc.when.print", "despues-de-imprimir": "pdf.actions.doc.when.printed",
	"abrir-pagina": "pdf.actions.doc.when.page", "ver-pagina": "pdf.actions.doc.when.page",
	"cerrar-pagina": "pdf.actions.doc.when.leavePage", "dejar-de-ver": "pdf.actions.doc.when.leavePage",
	"pulsar": "pdf.field.action", "apretar": "pdf.field.action", "soltar": "pdf.field.action",
	"entrar": "pdf.actions.doc.when.over", "salir": "pdf.actions.doc.when.out",
	"foco": "pdf.actions.doc.when.focus", "sin-foco": "pdf.actions.doc.when.blur",
	"escribir": "pdf.actions.doc.when.type", "mostrar": "pdf.actions.doc.when.format",
	"validar": "pdf.actions.doc.when.validate", "calcular": "pdf.actions.doc.when.calculate",
	"activar": "pdf.actions.doc.when.scene",
}

// loQueHace es lo que pide, y si es de lo que conviene mirar dos veces.
var loQueHace = map[string]struct {
	clave string
	ojo   bool
}{
	"fuera": {"pdf.actions.doc.does.web", true}, "ficheros": {"pdf.actions.doc.does.files", true},
	"programa": {"pdf.actions.doc.does.run", true}, "cambia": {"pdf.actions.doc.does.change", false},
	"imprime": {"pdf.actions.doc.does.print", false}, "avisa": {"pdf.actions.doc.does.windows", false},
	"escondido": {"pdf.actions.doc.does.hidden", true},
}

// queEs. Los guiones, y lo que no se conoce, con su nombre de la norma.
func (a *panelAcciones) queEs(x motor.AccionDelDocumento) string { return queHace(x.Tipo, a.t) }

func queHace(tipo string, t func(string) string) string {
	if clave, hay := tiposDeAccion[tipo]; hay {
		return t(clave)
	}
	return cmp.Or(tipo, t("pdf.field.action.other"))
}

// dondeYCuando es «Campo · total · Página 3 · Al calcular».
func (a *panelAcciones) dondeYCuando(x motor.AccionDelDocumento) string {
	var partes []string
	if x.Donde == "xfa" {
		partes = append(partes, "XFA")
	} else if clave, hay := sitiosDeAccion[x.Donde]; hay {
		partes = append(partes, a.t(clave))
	}
	if x.Nombre != "" {
		partes = append(partes, x.Nombre)
	}
	if x.Pagina >= 0 {
		partes = append(partes, a.l.t("pdf.page.n", i18n.Vars{"n": a.l.c.NombreDePagina(x.Pagina + 1)}))
	}
	cuando, hay := cuandoOcurre[x.Evento]
	if !hay {
		cuando = "pdf.actions.doc.when.other"
	}
	return strings.Join(append(partes, a.t(cuando)), " · ")
}
