// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"slices"
	"sync"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
)

// # Marcar varias fotos
//
// La misma selección en la galería, dentro de un álbum y dentro de un álbum cifrado: qué
// hay marcado y desde dónde cuenta Mayús. Lo que se hace con ello está en app_lote.go.

// marcas es la selección de una pantalla.
type marcas struct {
	seleccion map[string]bool // nil, fuera del modo selección
	// ancla es el id de la última marcada SIN Mayús, desde la que Mayús + clic marca el
	// tramo; "", ninguna. Va por id y no por posición porque la lista cambia en pleno modo
	// selección (quitar una favorita en su vista, deshacer una tirada).
	ancla string
	// enCurso es la acción que corre sobre lo marcado; nil, ninguna. Es una marca propia de
	// cada tanda: si al volver no es la misma, la selección ya es otra y no se toca.
	enCurso *tanda
}

// tanda es una acción que corre sobre varias fotos; `accion` dice qué mando enseña la rueda.
type tanda struct{ accion string }

// marcas es la selección de la pantalla abierta. En las que no se selecciona, una vacía.
func (a *App) marcas() *marcas {
	switch a.ruta {
	case RutaFotos, RutaFavoritas:
		return &a.g.marcas
	case RutaAlbum:
		return &a.uno.marcas
	case RutaAlbumes:
		return &a.cif.marcas
	case RutaPapelera:
		return &a.pap.marcas
	case RutaRepetidas, RutaParecidas, RutaCerca, RutaPublica, RutaCompartidos, RutaCompartido:
	}
	return &marcas{}
}

// fotosALaVista son las que se pueden marcar en la pantalla abierta, en el orden en que
// se ven (los grupos parten la lista, no la reordenan).
func (a *App) fotosALaVista() []api.Photo {
	switch a.ruta {
	case RutaAlbum:
		return a.visiblesDelAlbum()
	case RutaAlbumes:
		return a.fotosAlbumCifrado()
	case RutaPapelera:
		return a.pap.fotos
	default:
		return a.lineaMezclada()
	}
}

// entrarEnSeleccion es «Seleccionar». La lista de álbumes del menú se pide aquí y no al
// abrirlo: el menú se pinta con lo que haya.
func (a *App) entrarEnSeleccion() { a.seleccionarDesde("") }

// empezarSeleccion es mantener pulsada una tesela (en el escritorio, el clic derecho):
// entra en el modo selección con esa foto ya marcada y de ancla, sin abrir el visor.
// Es el gesto de Google Photos en el móvil, donde «Seleccionar» queda lejos del dedo.
func (a *App) empezarSeleccion(f api.Photo) {
	if a.marcas().seleccion != nil {
		a.alternar(f)
		return
	}
	a.seleccionarDesde(f.ID)
}

func (a *App) seleccionarDesde(id string) {
	m := a.marcas()
	*m = marcas{seleccion: map[string]bool{}, ancla: id}
	if id != "" {
		m.seleccion[id] = true
	}
	a.pintar()
	if a.ruta != RutaAlbumes && a.ruta != RutaPapelera { // los cifrados ya están en el índice
		a.conAlbumes(func(albumesDelMenu) {}) // que el menú de la barra los encuentre ya
	}
}

func (a *App) salirDeSeleccion() {
	*a.marcas() = marcas{}
	a.recetas.olvidar()
	a.pintar()
}

// dejarMarcadas es lo que queda tras hacer algo con lo marcado: las que no salieron, para
// repetirlo; si salieron todas, se sale de la selección. No repinta: lo hace quien llama.
func (a *App) dejarMarcadas(ids []string) {
	m := a.marcas()
	*m = marcas{enCurso: m.enCurso}
	if len(ids) == 0 {
		a.recetas.olvidar()
		return
	}
	m.seleccion = make(map[string]bool, len(ids))
	for _, id := range ids {
		m.seleccion[id] = true
	}
}

// mayusPulsada es `ui.Mayus`, en variable para que las pruebas pulsen Mayús sin un
// driver de escritorio.
var mayusPulsada = ui.Mayus

// alternar marca o desmarca una foto; con Mayús, añade el tramo desde el ancla.
func (a *App) alternar(f api.Photo) {
	m := a.marcas()
	if m.seleccion == nil {
		return
	}
	lista, desde := a.fotosALaVista(), -1
	if m.ancla != "" {
		desde = posicion(lista, m.ancla)
	}
	if i := ui.MarcarConTramo(m.seleccion, lista, idDeFoto, posicion(lista, f.ID), desde, mayusPulsada()); i >= 0 {
		m.ancla = lista[i].ID
	}
	a.pintar()
}

func idDeFoto(f api.Photo) string { return f.ID }

// alternarMes marca las fotos de un grupo o, si ya estaban todas, las desmarca.
func (a *App) alternarMes(fotos []api.Photo) {
	sel := a.marcas().seleccion
	if sel == nil {
		return
	}
	todas := todasMarcadas(fotos, sel)
	for _, f := range fotos {
		if todas {
			delete(sel, f.ID)
		} else {
			sel[f.ID] = true
		}
	}
	a.pintar()
}

func todasMarcadas(fotos []api.Photo, sel map[string]bool) bool {
	return !slices.ContainsFunc(fotos, func(f api.Photo) bool { return !sel[f.ID] })
}

// seleccionarTodo marca las que hay a la vista: en la galería, las ya cargadas.
func (a *App) seleccionarTodo() {
	if sel := a.marcas().seleccion; sel != nil {
		for _, f := range a.fotosALaVista() {
			sel[f.ID] = true
		}
		a.pintar()
	}
}

// invertirSeleccion marca las que no lo estaban y suelta las que sí.
func (a *App) invertirSeleccion() {
	m := a.marcas()
	if m.seleccion == nil {
		return
	}
	nueva := map[string]bool{}
	for _, f := range a.fotosALaVista() {
		if !m.seleccion[f.ID] {
			nueva[f.ID] = true
		}
	}
	m.seleccion, m.ancla = nueva, ""
	a.pintar()
}

// marcadas son las fotos marcadas, de las dos clases, en el orden en que se ven.
func (a *App) marcadas() []api.Photo {
	sel := a.marcas().seleccion
	var out []api.Photo
	for _, f := range a.fotosALaVista() {
		if sel[f.ID] {
			out = append(out, f)
		}
	}
	return out
}

// seleccionadas son las marcadas del servidor: lo que pasa por él no se hace con las
// cifradas (ADR 0086).
func (a *App) seleccionadas() []api.Photo { return sinCifradas(a.marcadas()) }

func sinCifradas(fotos []api.Photo) []api.Photo {
	return slices.DeleteFunc(slices.Clone(fotos), func(f api.Photo) bool { return EsCifrada(f.ID) })
}

func soloCifradas(fotos []api.Photo) []api.Photo {
	return slices.DeleteFunc(slices.Clone(fotos), func(f api.Photo) bool { return !EsCifrada(f.ID) })
}

// avisarCifradasFuera dice cuántas de las marcadas se quedan fuera de lo que solo
// entiende el servidor.
func (a *App) avisarCifradasFuera() {
	if n := len(soloCifradas(a.marcadas())); n > 0 {
		a.avisar(ui.AvisoInfo, a.v.T.T("gallery.encryptedSkipped", i18n.Vars{"count": n}), "")
	}
}

// enLote hace una cosa con cada foto, `aLaVez` como mucho, y llama a `listo` en el hilo de
// la interfaz con las que salieron, las que no y el primer motivo. Mientras corre, otra
// acción sobre lo marcado no empieza. `misma` dice si la selección sigue siendo la de
// cuando empezó: si no, lo hecho está hecho y se dice, pero no se toca lo marcado.
func (a *App) enLote(accion string, fotos []api.Photo, aLaVez int, hacer func(context.Context, api.Photo) error, listo func(hechas, fallidas []api.Photo, fallo error, misma bool)) {
	m := a.marcas()
	if len(fotos) == 0 || m.enCurso != nil {
		return
	}
	mia := &tanda{accion: accion}
	m.enCurso = mia
	a.pintar()
	a.enSesion(func(vida context.Context) {
		var mu sync.Mutex
		var fallo error
		hechas, fallidas := ui.EnTandas(fotos, func(f api.Photo) error {
			c, fin := a.ctxAlbum(vida)
			defer fin()
			err := hacer(c, f)
			if err != nil {
				mu.Lock()
				defer mu.Unlock()
				if fallo == nil {
					fallo = err
				}
			}
			return err
		}, aLaVez)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if a.cerrada || vida.Err() != nil {
				return
			}
			misma := a.marcas().enCurso == mia
			if misma {
				a.marcas().enCurso = nil
			}
			listo(hechas, fallidas, fallo, misma)
			a.pintar()
		})
	})
}

// entradas junta, desde varias goroutines, las fotos cifradas que han cambiado.
type entradas struct {
	mu    sync.Mutex
	lista []galeriacifrada.Foto
}

func (e *entradas) poner(f galeriacifrada.Foto) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lista = append(e.lista, f)
}
