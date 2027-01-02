// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # «Interacciones recientes» (`InteraccionesRecientes.tsx` y `lib/interacciones.ts`)
//
// Los últimos correos y eventos con la persona de la ficha, de la búsqueda federada del
// Hub. Solo lectura: no se guarda nada, se pregunta cada vez que se abre una ficha —y no
// antes: recorrer la lista no lanza una búsqueda por fila—. Cada fila abre el correo o el
// evento en su app.

const (
	// maxInteracciones es `MAX_INTERACCIONES`: la ficha es un resumen.
	maxInteracciones = 5
	// maxCorreosInteracciones es `MAX_CORREOS`: diez alias no merecen diez búsquedas.
	maxCorreosInteracciones = 3
)

// origenesInteracciones es `ORIGENES_INTERACCIONES`: con quién se ha hablado y quedado.
var origenesInteracciones = []string{"mail", "calendar"}

// pareceCorreo es `CORREO`: lo justo para no mandar al Hub cualquier texto.
var pareceCorreo = expresion.Perezosa(`^[^\s@]{1,64}@[^\s@]{1,253}$`)

// errHubSinOrigenes: el Hub contesta, pero ni el correo ni el calendario.
var errHubSinOrigenes = errors.New("contactos: ni el correo ni el calendario han contestado")

// BuscadorHub es lo que la ficha le pide al Hub. Lo cumple *api.Hub.
type BuscadorHub interface {
	SearchCon(ctx context.Context, texto string, f api.HubFiltro, limite, desde int) (api.HubBusqueda, error)
}

var _ BuscadorHub = (*api.Hub)(nil)

// interacciones es lo que la ficha sabe: `correos` dice de quién.
type interacciones struct {
	correos string
	estado  Estado
	items   []api.HubHit
}

// correosABuscar son las direcciones válidas, sin repetidos (sin distinguir mayúsculas) y
// acotadas.
func correosABuscar(crudos []string) []string {
	var out []string
	for _, c := range crudos {
		c = strings.ToLower(strings.TrimSpace(c))
		if !pareceCorreo.MatchString(c) || slices.Contains(out, c) {
			continue
		}
		if out = append(out, c); len(out) == maxCorreosInteracciones {
			break
		}
	}
	return out
}

// unirInteracciones junta las búsquedas de cada dirección: solo correo y calendario, sin
// repetidos y lo más reciente primero. Lo que no trae fecha va al final: no se puede decir
// que sea reciente.
func unirInteracciones(listas ...[]api.HubHit) []api.HubHit {
	var out []api.HubHit
	for _, h := range slices.Concat(listas...) {
		if slices.Contains(origenesInteracciones, h.Source) &&
			!slices.ContainsFunc(out, func(x api.HubHit) bool { return x.Source == h.Source && x.ID == h.ID }) {
			out = append(out, h)
		}
	}
	instante := func(h api.HubHit) time.Time {
		if h.Timestamp == nil {
			return time.Time{}
		}
		return *h.Timestamp
	}
	slices.SortStableFunc(out, func(a, b api.HubHit) int { return instante(b).Compare(instante(a)) })
	return out[:min(len(out), maxInteracciones)]
}

// busquedaValida dice si una respuesta sirve: el Hub contesta bien aunque correo y
// calendario hayan fallado por dentro. Sin resultados y con los dos caídos es «no
// disponible», no «no hay ninguno»; y lo mismo si los dos viven cifrados en su repositorio
// privado, donde el Hub no llega.
func busquedaValida(b api.HubBusqueda) bool {
	if len(b.Hits) > 0 {
		return true
	}
	sin := append(b.Fallidos(), b.SinLeer()...)
	return slices.ContainsFunc(origenesInteracciones, func(o string) bool { return !slices.Contains(sin, o) })
}

// buscarInteracciones pregunta por cada dirección a la vez. Si falla una se sigue con las
// demás; solo es un error si fallan todas.
func buscarInteracciones(ctx context.Context, hub BuscadorHub, correos []string) ([]api.HubHit, error) {
	listas, errores := make([][]api.HubHit, len(correos)), make([]error, len(correos))
	var todas sync.WaitGroup
	for i, c := range correos {
		todas.Go(func() {
			b, err := hub.SearchCon(ctx, c, api.HubFiltro{Origenes: origenesInteracciones}, maxInteracciones, 0)
			if err == nil && !busquedaValida(b) {
				err = errHubSinOrigenes
			}
			listas[i], errores[i] = b.Hits, err
		})
	}
	todas.Wait()
	if !slices.Contains(errores, nil) {
		return nil, cmp.Or(errores...)
	}
	return unirInteracciones(listas...), nil
}

// pedirInteracciones deja en la Pantalla las de la ficha abierta y, si es otra persona, las
// pide. En el hilo de la interfaz, desde repintarPartes.
func (a *App) pedirInteracciones() {
	p := a.Pantalla
	if a.Hub == nil || p.Seleccionado == nil {
		p.interacciones = nil
		return
	}
	crudos := make([]string, len(p.Seleccionado.Emails))
	for i, e := range p.Seleccionado.Emails {
		crudos[i] = e.Email
	}
	correos := correosABuscar(crudos)
	clave := strings.Join(correos, "\n")
	if clave == "" { // sin correo no hay a quién buscar: la sección ni aparece
		p.interacciones = nil
		return
	}
	if p.interacciones != nil && p.interacciones.correos == clave {
		return
	}
	estas := &interacciones{correos: clave, estado: ui.EstadoCargando}
	p.interacciones = estas
	hub := a.Hub
	a.programar(func(scope cargaContacts) {
		ctx, cancelar := context.WithTimeout(scope.ctx, a.Plazo)
		defer cancelar()
		items, err := buscarInteracciones(ctx, hub, correos)
		fyne.Do(func() {
			// La respuesta de la ficha anterior no pinta en esta.
			if !a.vigente(scope) || p.interacciones != estas {
				return
			}
			if estas.items, estas.estado = items, ui.EstadoExito; err != nil {
				slog.Warn("contactos: sin interacciones recientes", "error", err)
				estas.estado = ui.EstadoError
			}
			p.rehacerFicha()
		})
	})
}

// tarjetaInteracciones es la sección de la ficha, o nil si no toca.
func (p *Pantalla) tarjetaInteracciones(v tema.Variante) fyne.CanvasObject {
	if p.interacciones == nil {
		return nil
	}
	var dentro fyne.CanvasObject
	frase := func(clave string) fyne.CanvasObject {
		ancho := p.anchoTarjeta() - 2*tema.Borde - 2*RellenoHCampo(p.Ventana)
		return conRelleno(ui.Margen{Izq: RellenoHCampo(p.Ventana), Der: RellenoHCampo(p.Ventana), Arr: tema.Espacio(3), Abj: tema.Espacio(3)},
			ui.NuevoParrafo(p.t(clave, nil), tema.TextoSM, ui.Normal, "text-subtle", v).A(max(ancho, 0)))
	}
	switch {
	case p.interacciones.estado == ui.EstadoCargando:
		dentro = frase("detail.interactionsLoading")
	case p.interacciones.estado == ui.EstadoError:
		dentro = frase("detail.interactionsError")
	case len(p.interacciones.items) == 0:
		dentro = frase("detail.interactionsEmpty")
	default:
		filas := make([]fyne.CanvasObject, 0, len(p.interacciones.items))
		for _, h := range p.interacciones.items {
			filas = append(filas, p.filaInteraccion(h, v))
		}
		// Como «Misma organización»: la fila trae su relleno.
		dentro = conRelleno(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(2), Abj: tema.Espacio(2)},
			ui.EnColumna(0, filas...))
	}
	t := ui.NuevaTarjeta(p.t("detail.interactionsTitle", nil), dentro)
	t.SinRelleno = true
	return t
}

// filaInteraccion es el asunto con «Correo · hace 2 días» debajo.
func (p *Pantalla) filaInteraccion(h api.HubHit, v tema.Variante) fyne.CanvasObject {
	icono, tipo := iconos.Correo, "detail.interactionMail"
	if h.Source == "calendar" {
		icono, tipo = iconos.Calendario, "detail.interactionEvent"
	}
	detalle := p.t(tipo, nil)
	if h.Timestamp != nil {
		detalle += " · " + i18n.FormatTimeAgo(p.locale(), *h.Timestamp, time.Now())
	}
	fila := ui.NuevaFilaLista(cmp.Or(h.Title, "—"), detalle)
	fila.Delantero = iconos.Trazo(icono, 20, "text-muted", v).Objeto()
	if h.URL != "" && p.AlAbrirInteraccion != nil {
		fila.AlPulsar = func() { p.AlAbrirInteraccion(h) }
	}
	return fila
}

// abrirInteraccion abre el correo o el evento en su app, o en la web si no está instalada.
func (a *App) abrirInteraccion(h api.HubHit) {
	if err := api.AbrirURL(a.abridor(), h.Source, h.URL); err != nil {
		slog.Warn("contactos: no se pudo abrir la interacción", "origen", h.Source, "error", err)
	}
}
