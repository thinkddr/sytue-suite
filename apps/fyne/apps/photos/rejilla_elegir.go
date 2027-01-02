// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// escalaElegir es el tamaño de las fotos en el diálogo, más pequeñas que en la galería.
const escalaElegir = 0.65

// paginaDeFotos es una de la galería, y por dónde sigue.
type paginaDeFotos struct {
	fotos     []api.Photo
	siguiente string
}

// rejillaParaElegir es RejillaParaElegir.tsx: la galería dentro de un diálogo, con su buscador y
// de página en página. Qué pasa al pulsar una lo dice quien la usa.
type rejillaParaElegir struct {
	a *App
	d *ui.Dialogo
	// pagina pide una; corre fuera del hilo de la interfaz.
	pagina func(c context.Context, cli *api.Photos, texto, cursor string) (paginaDeFotos, error)
	// vestir le pone a cada tesela lo suyo; alEmpezar, si no es nil, avisa de una lista nueva.
	vestir    func(i int, m *Miniatura)
	alEmpezar func()

	buscador *ui.Entrada
	espera   *time.Timer
	cuerpo   *fyne.Container

	fotos    []api.Photo
	teselas  []*Miniatura
	cursor   string
	cargando bool
	error    string
	// deNuevo es «Reintentar»: repite lo que falló, la página o lo que se hace con las elegidas.
	deNuevo func()
	// vuelta distingue una página de la búsqueda de ahora de la de una anterior.
	vuelta int
}

// armar hace el buscador y el sitio de las fotos.
func (x *rejillaParaElegir) armar() fyne.CanvasObject {
	x.buscador = nuevoBuscador(x.a.v, "")
	x.buscador.AlCambiar(func(string) { x.buscar() })
	x.cuerpo = container.New(ui.Margen{})
	return ui.PilaBloques(ui.Bloque{Obj: x.buscador, Margen: tema.Espacio(3)}, ui.Bloque{Obj: x.cuerpo})
}

// cerrar cierra el diálogo; lo que siga llegando para él se tira.
func (x *rejillaParaElegir) cerrar() {
	x.vuelta++
	if x.espera != nil {
		x.espera.Stop()
	}
	x.d.Cerrar()
}

func (x *rejillaParaElegir) buscar() {
	if x.espera != nil {
		x.espera.Stop()
	}
	x.vuelta++
	mia := x.vuelta
	x.espera = time.AfterFunc(x.a.espera, func() {
		fyne.Do(func() {
			if x.vuelta == mia {
				x.cargar(true)
			}
		})
	})
}

// cargar pide la primera página de lo buscado o la siguiente.
func (x *rejillaParaElegir) cargar(desdeElPrincipio bool) {
	x.vuelta++
	mia, texto, cursor := x.vuelta, strings.TrimSpace(x.buscador.Texto()), x.cursor
	if desdeElPrincipio {
		cursor = ""
	}
	x.cargando, x.error = true, ""
	x.pintar()
	pedir(x.a, func(c context.Context, cli *api.Photos) (paginaDeFotos, error) {
		return x.pagina(c, cli, texto, cursor)
	}, func(p paginaDeFotos, err error) {
		if x.vuelta != mia {
			return
		}
		// Lo pinta [App.pintar], que corre después de esto.
		x.cargando = false
		switch {
		case err != nil:
			x.error, x.deNuevo = x.a.textoDeFallo(err), func() { x.cargar(desdeElPrincipio) }
		case desdeElPrincipio:
			x.fotos, x.cursor = p.fotos, p.siguiente
			if x.alEmpezar != nil {
				x.alEmpezar()
			}
		default:
			x.fotos, x.cursor = append(x.fotos, p.fotos...), p.siguiente
		}
	})
}

// pintar rehace lo de debajo del buscador, que conserva su foco y lo escrito.
func (x *rejillaParaElegir) pintar() {
	v := x.a.v
	v.Escala = escalaElegir
	v.Desplaza = x.d.Desplazador()
	var bloques []ui.Bloque
	if x.error != "" {
		bloques = append(bloques,
			ui.Bloque{Obj: ui.NuevoParrafo(x.error, tema.TextoSM, ui.Normal, "danger-text", v.Variante), Margen: tema.Espacio(3)},
			ui.Bloque{Obj: container.New(ui.Fila{},
				ui.NuevoBoton(v.Traduce("action.retry"), x.deNuevo).Con(ui.Secundario, ui.TallaSM)), Margen: tema.Espacio(3)})
	}
	if !x.cargando && x.error == "" && len(x.fotos) == 0 {
		titulo := v.Traduce("gallery.empty.title")
		if q := strings.TrimSpace(x.buscador.Texto()); q != "" {
			titulo = v.T.T("gallery.noResults.title", i18n.Vars{"query": q})
		}
		vacio := ui.NuevoVacio(titulo, "")
		vacio.Compacto = true
		bloques = append(bloques, ui.Bloque{Obj: vacio})
	}
	x.teselas = x.teselas[:0]
	if len(x.fotos) > 0 {
		hijos := make([]fyne.CanvasObject, len(x.fotos))
		for i, f := range x.fotos {
			m := NuevaMiniatura(f, v.Teca)
			m.Filete, m.Seleccionando = true, true
			m.Rotulo = v.T.T("gallery.selectTile", i18n.Vars{"name": f.Name})
			x.vestir(i, m)
			x.teselas = append(x.teselas, m)
			hijos[i] = m
		}
		enlazarFlechas(v, hijos)
		bloques = append(bloques, ui.Bloque{Obj: container.New(filasDe(v, x.fotos), hijos...), Margen: tema.Espacio(3)})
	}
	switch {
	case x.cargando:
		r := ui.NuevaRueda(ui.LadoRueda, "text", v.Variante)
		r.Rotulo = v.Traduce("ui.loading")
		bloques = append(bloques, ui.Bloque{Obj: container.New(centradoH{}, r)})
	case x.cursor != "":
		mas := ui.NuevoBoton(v.Traduce("notifications.loadMore"), func() { x.cargar(false) }).Con(ui.Secundario, ui.TallaSM)
		bloques = append(bloques, ui.Bloque{Obj: container.New(centradoH{}, mas)})
	}
	x.cuerpo.Objects = []fyne.CanvasObject{ui.PilaBloques(bloques...)}
	x.cuerpo.Refresh()
	x.d.Desplazador().Refresh()
	x.d.Recolocar()
}
