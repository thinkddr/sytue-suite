// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func hit(origen, id string, ms *int64) api.HubHit {
	h := api.HubHit{Source: origen, ID: id, Title: id, URL: "https://" + origen + ".sytue.eu/" + id}
	if ms != nil {
		t := time.UnixMilli(*ms)
		h.Timestamp = &t
	}
	return h
}

func idsDeHits(hs []api.HubHit) []string {
	out := make([]string, 0, len(hs))
	for _, h := range hs {
		out = append(out, h.Source+":"+h.ID)
	}
	return out
}

// TestLasInteraccionesSonLasDeLaWeb recorre testdata/interacciones.json, que recorre
// también lib/interacciones.test.ts.
func TestLasInteraccionesSonLasDeLaWeb(t *testing.T) {
	datos, err := os.ReadFile("testdata/interacciones.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos struct {
		Correos []struct {
			Nombre         string
			Crudos, Quiero []string
		}
		Union []struct {
			Nombre string
			Listas [][][3]any
			Quiero []string
		}
		Validas []struct {
			Nombre string
			Hay    int
			Caidos []string
			Quiero bool
		}
	}
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos.Correos) == 0 || len(casos.Union) == 0 || len(casos.Validas) == 0 {
		t.Fatal("faltan casos")
	}
	for _, c := range casos.Correos {
		if got := correosABuscar(c.Crudos); !slices.Equal(got, c.Quiero) {
			t.Errorf("%s: %v; quiero %v", c.Nombre, got, c.Quiero)
		}
	}
	for _, c := range casos.Union {
		listas := make([][]api.HubHit, len(c.Listas))
		for i, l := range c.Listas {
			for _, r := range l {
				var ms *int64
				if n, ok := r[2].(float64); ok {
					x := int64(n)
					ms = &x
				}
				listas[i] = append(listas[i], hit(r[0].(string), r[1].(string), ms))
			}
		}
		if got := idsDeHits(unirInteracciones(listas...)); !slices.Equal(got, c.Quiero) {
			t.Errorf("%s: %v; quiero %v", c.Nombre, got, c.Quiero)
		}
	}
	for _, c := range casos.Validas {
		b := api.HubBusqueda{Hits: make([]api.HubHit, c.Hay)}
		for _, o := range c.Caidos {
			b.Sources = append(b.Sources, api.HubOrigen{Source: o, Error: "x"})
		}
		if got := busquedaValida(b); got != c.Quiero {
			t.Errorf("%s: %v", c.Nombre, got)
		}
	}
	// Los dos cifrados en su repositorio privado tampoco es «no hay ninguno».
	if busquedaValida(api.HubBusqueda{Sources: []api.HubOrigen{{Source: "mail", Private: true}, {Source: "calendar", Private: true}}}) {
		t.Error("con el correo y el calendario cifrados dice que no hay nada")
	}
}

type hubFalso struct {
	mu       sync.Mutex
	buscado  []string
	respondo map[string]api.HubBusqueda
	err      error
}

func (h *hubFalso) SearchCon(_ context.Context, texto string, f api.HubFiltro, limite, _ int) (api.HubBusqueda, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.buscado = append(h.buscado, texto+" "+strings.Join(f.Origenes, ","))
	if limite != maxInteracciones {
		return api.HubBusqueda{}, errors.New("límite inesperado")
	}
	b, ok := h.respondo[texto]
	if !ok {
		return b, h.err
	}
	return b, nil
}

func TestLaFichaEnsenaLasInteraccionesDeSuPersona(t *testing.T) {
	ana, luis, sin := persona("ana", "Ana"), persona("luis", "Luis"), persona("sin", "Sin correo")
	ana.Emails = []api.ContactEmail{{Email: "ana@x.eu"}, {Email: "caida@x.eu"}}
	luis.Emails = []api.ContactEmail{{Email: "luis@x.eu"}}
	a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{ana, luis, sin}})
	ab := &abridorFalso{}
	a.Abridor = ab
	hub := &hubFalso{err: errors.New("caído"), respondo: map[string]api.HubBusqueda{
		"ana@x.eu": {Hits: []api.HubHit{hit("mail", "m1", nil), hit("calendar", "e1", new(int64))}},
	}}
	a.Hub = hub
	a.Cargar()

	// Recorrer la lista no pregunta nada; abrir una ficha, sí, por cada dirección.
	if len(hub.buscado) != 0 {
		t.Fatalf("sin ninguna ficha abierta ya se ha buscado %v", hub.buscado)
	}
	a.elegir(ana)
	slices.Sort(hub.buscado)
	if !slices.Equal(hub.buscado, []string{"ana@x.eu mail,calendar", "caida@x.eu mail,calendar"}) {
		t.Errorf("se busca %v", hub.buscado)
	}
	it := a.Pantalla.interacciones
	if it == nil || it.estado != ui.EstadoExito || !slices.Equal(idsDeHits(it.items), []string{"calendar:e1", "mail:m1"}) {
		t.Fatalf("con una dirección caída se sigue con la otra: %+v", it)
	}
	// Repintar no vuelve a preguntar.
	a.repintar()
	if len(hub.buscado) != 2 {
		t.Errorf("repintar vuelve a buscar: %v", hub.buscado)
	}
	a.Pantalla.AlAbrirInteraccion(it.items[1])
	if len(ab.urls) != 1 || !strings.HasSuffix(ab.urls[0], "/m1") {
		t.Errorf("abre %v", ab.urls)
	}

	// Todas caídas es «no disponible», no «no hay ninguno»; y sin correo no hay sección.
	a.elegir(luis)
	if it := a.Pantalla.interacciones; it == nil || it.estado != ui.EstadoError {
		t.Errorf("con el Hub caído: %+v", it)
	}
	a.elegir(sin)
	if a.Pantalla.interacciones != nil {
		t.Error("sin correo, la sección sale")
	}
}
