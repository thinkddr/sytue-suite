// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"cmp"
	"context"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// # La actividad reciente de los productos que viven en el repositorio privado
//
// Con la fuente de Notes, Bases, el ERP o Drive fuera del servidor (ADR 0086), el Hub
// ya no da su actividad: lo dice con `private` en el origen (HubOrigen.Private) y no
// manda nada, porque lo que el servicio tiene es lo congelado (ADR 0078, enmienda del
// 2026-12-06). Quien la enseña en un dispositivo —la portada de One y su widget— la lee
// del repositorio privado que ese dispositivo ya ha abierto, con la forma que le daría el
// Hub, y la mezcla con la del servidor: HubConPrivados.
//
// Solo se lee. Los lectores de abajo reciben la interfaz de datos del repositorio
// (api.*Data), no la fachada: así no hay camino por el que una lectura vuelva al
// servidor, y no tienen a mano nada que escriba.

// LectorReciente lee lo último de UN producto de su repositorio privado, ya con la forma
// de la actividad del Hub: como mucho `limite`, lo más reciente primero.
type LectorReciente func(ctx context.Context, limite int) ([]HubHit, error)

// limiteRecientes es el que se aplica si no se dice: el SEARCH_LIMIT del Hub.
const limiteRecientes = 20

// largoExtracto es lo que se deja del texto de una nota: el Hub da el extracto que corta
// el servicio de Notes, y el repositorio privado da la nota entera.
const largoExtracto = 160

// RecientesDeNotes son las últimas notas que cambiaron, como las da el conector de Notes
// del Hub (services/hub/internal/connectors/notes.go): sin término, sin lo archivado.
func RecientesDeNotes(datos NotesData, apex string) LectorReciente {
	return func(ctx context.Context, limite int) ([]HubHit, error) {
		notas, err := datos.Search(ctx, "", limiteDe(limite), false)
		if err != nil {
			return nil, err
		}
		out := make([]HubHit, 0, len(notas))
		for _, n := range notas {
			titulo := strings.TrimSpace(n.Title)
			if titulo == "" {
				// Como el Hub: una nota sin título se reconoce por su cuaderno.
				titulo = n.Notebook
			}
			out = append(out, hitPrivado(HubHit{
				Source: "notes", Kind: "note", ID: n.ID, Title: titulo, Snippet: extracto(n.Snippet),
				URL: AppURL(apex, "notes", "", "notebooks/"+url.PathEscape(n.NotebookID)+"?note="+url.QueryEscape(n.ID)),
			}, n.UpdatedAt))
		}
		return out, nil
	}
}

// RecientesDeBases son las bases que cambiaron las últimas, como el `/search` sin término
// de Bases que pide el Hub.
func RecientesDeBases(datos BasesData, apex string) LectorReciente {
	return func(ctx context.Context, limite int) ([]HubHit, error) {
		bases, err := datos.ListBases(ctx)
		if err != nil {
			return nil, err
		}
		slices.SortStableFunc(bases, func(a, b BasesBase) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
		bases = bases[:min(len(bases), limiteDe(limite))]
		out := make([]HubHit, 0, len(bases))
		for _, b := range bases {
			out = append(out, hitPrivado(HubHit{
				Source: "bases", Kind: "base", ID: b.ID, Title: strings.TrimSpace(b.Name), Snippet: b.Description,
				URL: AppURL(apex, "bases", "", "base/"+url.PathEscape(b.ID)),
			}, b.UpdatedAt))
		}
		return out, nil
	}
}

// RecientesDeERP son los registros editados los últimos, de cualquier modelo: el
// `/search` sin término del ERP (ERPData.Buscar), con el título y el extracto que les
// pone el Hub.
func RecientesDeERP(datos ERPData, apex string) LectorReciente {
	return func(ctx context.Context, limite int) ([]HubHit, error) {
		regs, err := datos.Buscar(ctx, "", limiteDe(limite))
		if err != nil {
			return nil, err
		}
		out := make([]HubHit, 0, len(regs))
		for _, r := range regs {
			titulo := strings.TrimSpace(r.Etiqueta)
			if r.Ref != "" {
				titulo = strings.TrimSuffix(r.Ref+" · "+titulo, " · ")
			}
			extracto := r.Modelo
			if r.Estado != "" {
				extracto += " · " + r.Estado
			}
			cuando := r.EditadoEn
			if cuando.IsZero() {
				cuando = r.CreadoEn
			}
			out = append(out, hitPrivado(HubHit{
				Source: "erp", Kind: r.Modelo, ID: r.ID, Title: titulo, Snippet: extracto,
				URL: AppURL(apex, "erp", "", "?m="+url.QueryEscape(r.Modelo)+"&r="+url.QueryEscape(r.ID)),
			}, cuando))
		}
		return out, nil
	}
}

// RecientesDeDrive son los últimos ficheros de «Mi unidad» (sin carpetas, como el Hub).
// El enlace es el de la vista previa por ruta (`?preview=`), que entienden la web y
// Drive nativo: el `/files/{id}` del Hub es del servicio, que con la cuenta fuera no
// tiene el fichero.
func RecientesDeDrive(datos DriveData, apex string) LectorReciente {
	return func(ctx context.Context, limite int) ([]HubHit, error) {
		items, _, err := datos.Recent(ctx, "")
		if err != nil {
			return nil, err
		}
		limite = limiteDe(limite)
		out := make([]HubHit, 0, min(len(items), limite))
		for _, f := range items {
			if len(out) == limite {
				break
			}
			if f.IsDir || f.DeletedAt != nil {
				continue
			}
			tam := f.SizeBytes
			out = append(out, hitPrivado(HubHit{
				Source: "drive", Kind: "file", ID: f.ID, Title: f.Name, SizeBytes: &tam,
				URL: AppURL(apex, "drive", "", "?preview="+url.QueryEscape(f.Path)),
			}, f.UpdatedAt))
		}
		return out, nil
	}
}

func limiteDe(n int) int {
	if n <= 0 {
		return limiteRecientes
	}
	return n
}

// hitPrivado marca el resultado como leído en el dispositivo; sin fecha (cero) va sin
// ella, al final, como en el Hub.
func hitPrivado(h HubHit, cuando time.Time) HubHit {
	h.DelDispositivo = true
	if !cuando.IsZero() {
		h.Timestamp = &cuando
	}
	return h
}

func extracto(texto string) string {
	texto = strings.Join(strings.Fields(texto), " ")
	if utf8.RuneCountInString(texto) <= largoExtracto {
		return texto
	}
	return string([]rune(texto)[:largoExtracto-1]) + "…"
}

// MezclarRecientes junta la actividad del servidor con la leída de los repositorios
// privados del dispositivo (`privados`, un origen por producto). El repositorio manda
// sobre su producto: lo que el servidor diera de él (congelado, o de un instante en que
// aún no sabía que había pasado) se descarta. Queda ordenado por fecha, lo más reciente
// primero y lo sin fecha al final, sin repetir un mismo elemento de un mismo producto.
func MezclarRecientes(servidor HubBusqueda, privados []HubOrigen) HubBusqueda {
	leidos := make(map[string]bool, len(privados))
	for _, o := range privados {
		leidos[o.Source] = true
	}
	out := HubBusqueda{Query: servidor.Query}
	for _, h := range servidor.Hits {
		if !leidos[h.Source] {
			out.Hits = append(out.Hits, h)
		}
	}
	for _, o := range servidor.Sources {
		if !leidos[o.Source] {
			out.Sources = append(out.Sources, o)
		}
	}
	for _, o := range privados {
		out.Hits = append(out.Hits, o.Hits...)
		o.Private, o.DelDispositivo = true, true
		out.Sources = append(out.Sources, o)
	}
	slices.SortStableFunc(out.Hits, func(a, b HubHit) int {
		switch {
		case a.Timestamp == nil && b.Timestamp == nil:
			return 0
		case a.Timestamp == nil:
			return 1
		case b.Timestamp == nil:
			return -1
		}
		return b.Timestamp.Compare(*a.Timestamp)
	})
	vistos := make(map[[2]string]bool, len(out.Hits))
	out.Hits = slices.DeleteFunc(out.Hits, func(h HubHit) bool {
		clave := [2]string{h.Source, h.ID}
		repetido := vistos[clave]
		vistos[clave] = true
		return repetido
	})
	slices.SortStableFunc(out.Sources, func(a, b HubOrigen) int { return cmp.Compare(a.Source, b.Source) })
	out.Total = len(out.Hits)
	return out
}

// HubConPrivados es el cliente del Hub de un dispositivo que, además, tiene abiertos los
// repositorios privados de algunos productos (Poner): su actividad reciente es la del
// servidor con la de esos repositorios (MezclarRecientes). Lo demás —la búsqueda, las
// apps— es el Hub tal cual.
type HubConPrivados struct {
	*Hub

	mu        sync.Mutex
	turno     uint64
	lectores  map[string]lectorPuesto
	alCambiar func()
}

type lectorPuesto struct {
	turno uint64
	leer  LectorReciente
}

// NewHubConPrivados envuelve el cliente del Hub; sin lectores puestos es él mismo.
func NewHubConPrivados(h *Hub) *HubConPrivados {
	return &HubConPrivados{Hub: h, lectores: map[string]lectorPuesto{}}
}

// AlCambiar se llama, fuera de cualquier cerrojo, cada vez que se pone o se quita un
// lector: lo que enseña la actividad la vuelve a pedir.
func (h *HubConPrivados) AlCambiar(f func()) {
	h.mu.Lock()
	h.alCambiar = f
	h.mu.Unlock()
}

// Poner hace que la actividad de `producto` se lea de su repositorio privado con `leer`
// hasta que se llame a lo que devuelve (cuando se cierra el repositorio: otra cuenta,
// salir, el bloqueo). Quitar uno que ya sustituyó otro más nuevo no quita el nuevo.
func (h *HubConPrivados) Poner(producto string, leer LectorReciente) (quitar func()) {
	h.mu.Lock()
	h.turno++
	turno := h.turno
	h.lectores[producto] = lectorPuesto{turno: turno, leer: leer}
	avisar := h.alCambiar
	h.mu.Unlock()
	if avisar != nil {
		avisar()
	}
	var una sync.Once
	return func() {
		una.Do(func() {
			h.mu.Lock()
			quitado := h.lectores[producto].turno == turno
			if quitado {
				delete(h.lectores, producto)
			}
			avisar := h.alCambiar
			h.mu.Unlock()
			if quitado && avisar != nil {
				avisar()
			}
		})
	}
}

// Recent es RecentDe de todos los productos.
func (h *HubConPrivados) Recent(ctx context.Context, limite int) (HubBusqueda, error) {
	return h.RecentDe(ctx, nil, limite)
}

// RecentDe pide la actividad al Hub y, a la vez, a cada repositorio puesto (de los
// `origenes` pedidos, si se acota), y las mezcla. Si el Hub falla, falla: lo leído del
// dispositivo solo no es «la actividad», y enseñarlo como tal escondería el fallo. Un
// repositorio que falla sale en Sources con su error, como un origen caído del Hub.
func (h *HubConPrivados) RecentDe(ctx context.Context, origenes []string, limite int) (HubBusqueda, error) {
	h.mu.Lock()
	leer := make(map[string]LectorReciente, len(h.lectores))
	for producto, l := range h.lectores {
		if len(origenes) == 0 || slices.Contains(origenes, producto) {
			leer[producto] = l.leer
		}
	}
	h.mu.Unlock()
	if len(leer) == 0 {
		return h.Hub.RecentDe(ctx, origenes, limite)
	}
	var (
		lecturas sync.WaitGroup
		mu       sync.Mutex
		privados = make([]HubOrigen, 0, len(leer))
	)
	for producto, l := range leer {
		lecturas.Go(func() {
			hits, err := l(ctx, limite)
			o := HubOrigen{Source: producto, Hits: hits}
			if err != nil {
				o.Hits, o.Error = nil, err.Error()
			}
			mu.Lock()
			privados = append(privados, o)
			mu.Unlock()
		})
	}
	servidor, err := h.Hub.RecentDe(ctx, origenes, limite)
	lecturas.Wait()
	if err != nil {
		return HubBusqueda{}, err
	}
	return MezclarRecientes(servidor, privados), nil
}
