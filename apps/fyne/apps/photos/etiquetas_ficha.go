// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// etiquetasFicha son las `#etiqueta` de la foto (`EtiquetasDeLaFoto` en Visor.tsx): pulsar
// una la busca en la galería y, si se pueden editar, cada una se quita con su aspa y
// debajo se escribe otra. `ancho` es el que tienen, para saber dónde parten.
func etiquetasFicha(v Vista, d Visor, ancho float32) []ui.Bloque {
	editable := d.AlEtiqueta != nil && d.CampoEtiqueta != nil
	if len(d.Etiquetas) == 0 && !editable {
		return nil
	}
	bloques := []ui.Bloque{{Obj: ParrafoEn(v.Traduce("viewer.infoTags"), tema.TextoXS, ui.SemiNegrita, "text", v.Variante), Margen: tema.Espacio(2)}}
	if len(d.Etiquetas) > 0 {
		hijos := make([]fyne.CanvasObject, len(d.Etiquetas))
		for i, e := range d.Etiquetas {
			hijos[i] = fichaEtiqueta(v, d, e, ancho)
		}
		flujo := ui.Flujo{Hueco: tema.Espacio(1), Ancho: ancho}
		bloques = append(bloques, ui.Bloque{Obj: container.New(flujo, hijos...), Margen: tema.Espacio(2)})
	}
	if editable {
		anyadir := ui.NuevoBotonIcono(iconos.Mas, v.Traduce("viewer.addTag"), d.AlEtiqueta)
		anyadir.Lado, anyadir.TamIcono = ui.LadoIconoLG, IconoMando
		anyadir.Inerte = d.GuardandoEtiqueta
		bloques = append(bloques, ui.Bloque{Obj: container.New(filaConCampoElastico{Hueco: tema.Espacio(2)}, d.CampoEtiqueta, anyadir)})
	}
	bloques[len(bloques)-1].Margen = 0
	return bloques
}

// fichaEtiqueta es una: `bg-surface border rounded-sm text-xs`, el texto con su `px-2
// py-0.5` y el aspa.
func fichaEtiqueta(v Vista, d Visor, etiqueta string, ancho float32) fyne.CanvasObject {
	texto := canvas.NewText("", nil)
	cabe := ancho - 2*(tema.Espacio(2)+tema.Borde)
	if d.AlQuitarEtiqueta != nil {
		cabe -= ui.SueloTactil(ui.LadoIconoSM)
	}
	ui.Truncar(texto, "#"+etiqueta, tema.TextoXS, ui.Normal, cabe)
	enlace := ui.NuevoEnlace(texto.Text, tema.TextoXS, ui.Normal, "text-muted", func() {
		if d.AlBuscarEtiqueta != nil {
			d.AlBuscarEtiqueta(etiqueta)
		}
	})
	enlace.Nombre = v.T.T("viewer.searchTag", i18n.Vars{"tag": etiqueta})
	enlace.Sangria = max((ui.SueloTactil(ui.LadoIconoSM)-tema.TextoXS.Linea)/2, 0)
	hijos := []fyne.CanvasObject{enlace}
	margen := ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2)}
	if d.AlQuitarEtiqueta != nil {
		quitar := ui.NuevoBotonIcono(iconos.Cerrar, v.T.T("viewer.removeTag", i18n.Vars{"tag": etiqueta}), func() { d.AlQuitarEtiqueta(etiqueta) })
		quitar.Lado, quitar.TamIcono = ui.LadoIconoSM, 12
		quitar.Inerte = d.GuardandoEtiqueta
		hijos = append(hijos, quitar)
		margen.Der = 0
	}
	return recuadro(v, "surface", "border", tema.RadioSM, margen, container.New(ui.Fila{Hueco: tema.Espacio(1)}, hijos...))
}

// ponerEtiqueta guarda la que se ha escrito. Solo se borra del campo si entra.
func (a *App) ponerEtiqueta() {
	e := a.vis
	escrita := e.campoEtiqueta.Texto()
	if etiquetaEscrita(escrita) == "" {
		return
	}
	a.cambiarEtiquetas(func(suyas []string) ([]string, bool) { return conEtiqueta(suyas, escrita) },
		func() { e.campoEtiqueta.PonerTexto("") })
}

func (a *App) quitarEtiqueta(etiqueta string) {
	a.cambiarEtiquetas(func(suyas []string) ([]string, bool) { return sinEtiqueta(suyas, etiqueta), true }, func() {})
}

// cambiarEtiquetas aplica el cambio sobre las que tiene la foto AHORA (etiquetas.go). Si
// alguien había tocado la descripción o las etiquetas, lo suyo se queda y se dice.
func (a *App) cambiarEtiquetas(cambio func([]string) ([]string, bool), alGuardar func()) {
	e := a.vis
	f, ok := e.fotoDelServidor()
	if !ok || e.guardandoEtiqueta || a.cli == nil {
		return
	}
	e.guardandoEtiqueta = true
	a.pintarVisor()
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		var etiquetas []string
		cabe := true
		ahora, err := a.cli.Photo(c, f.ID)
		if err == nil {
			etiquetas, cabe = cambio(ahora.Tags)
		}
		if err == nil && cabe && !mismasEtiquetas(etiquetas, ahora.Tags) {
			err = a.cli.SetDescription(c, f.ID, ahora.Description, etiquetas)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.vis != e {
				return
			}
			e.guardandoEtiqueta = false
			switch {
			case err != nil:
				e.aviso = a.v.Traduce("viewer.tagsFailed")
			case !cabe:
				e.aviso = a.v.T.T("viewer.tagLimit", i18n.Vars{"count": maxEtiquetas})
			default:
				e.aviso = a.v.Traduce("viewer.tagsSaved")
				if ahora.Description != f.Description || !mismasEtiquetas(ahora.Tags, f.Tags) {
					e.aviso = a.v.Traduce("viewer.tagsMerged")
				}
				a.ponerDescripcion(f.ID, ahora.Description, etiquetas)
				if enLaFoto(e, f.ID) {
					alGuardar()
				}
			}
			a.pintar()
		})
	})
}

// buscarEtiqueta cierra el visor y busca en la galería las que la llevan.
func (a *App) buscarEtiqueta(etiqueta string) {
	a.cerrarVisor()
	if !a.enLineaDeTiempo() {
		a.Ir(RutaFotos)
	}
	a.buscador.PonerTexto(strings.TrimSpace(etiqueta))
}
