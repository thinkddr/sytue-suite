// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// peticionDeFrase es lo que llega al Hub.
type peticionDeFrase struct {
	texto string
	f     api.HubFiltro
	desde int
}

// hubQueEntiende no encuentra nada con las palabras tal cual; con la IA, veinte de treinta.
type hubQueEntiende struct {
	hubDoble
	pedidas []peticionDeFrase
	// retiene la segunda vuelta hasta que se cierra.
	retiene chan struct{}
}

func (h *hubQueEntiende) SearchCon(_ context.Context, texto string, f api.HubFiltro, _, desde int) (api.HubBusqueda, error) {
	h.mu.Lock()
	h.pedidas = append(h.pedidas, peticionDeFrase{texto, f, desde})
	h.mu.Unlock()
	switch {
	case f.IA:
		<-h.retiene
		de, a := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC), time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
		return api.HubBusqueda{
			Hits: hits(PorPaginaBusqueda, "drive", de), Total: 23, HasMore: true,
			Interpretado: &api.HubInterpretado{Text: "factura", Sources: []string{"drive"}, Kinds: []string{"file"}, From: &de, To: &a},
		}, nil
	case desde > 0:
		return api.HubBusqueda{Hits: hits(3, "mail", diaDePrueba()), Total: 23}, nil
	}
	return api.HubBusqueda{}, nil
}

func (h *hubQueEntiende) lista() []peticionDeFrase {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.pedidas)
}

// textosDeBuscar son los párrafos, rótulos, fichas y botones que se leen en la pantalla.
func textosDeBuscar(v *Vista) (out []string, literal *ui.Boton) {
	fyne.DoAndWait(func() {
		for _, o := range test.WidgetRenderer(v.buscar).Objects() {
			switch x := o.(type) {
			case *ui.Parrafo:
				out = append(out, x.Texto)
			case *ui.Rotulo:
				out = append(out, x.Texto)
			case *ui.Insignia:
				out = append(out, x.Texto)
			case *ui.Boton:
				if x.Texto == "Buscar las palabras exactas" {
					literal = x
				}
			}
		}
	})
	return out, literal
}

// TestLaFraseSeEntiendeYSeDice: una frase que no encuentra nada se vuelve a buscar con lo
// que entiende la IA; se dice qué ha acotado, «Cargar más» sigue con ESO sin volver a
// preguntarle y «Buscar las palabras exactas» lo deshace.
func TestLaFraseSeEntiendeYSeDice(t *testing.T) {
	const frase = "facturas de Acme del mes pasado"
	d := &hubQueEntiende{retiene: make(chan struct{})}
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).Con(d)
	v.Ir(ABuscar)
	lee := func(f func(b *Buscar) bool) func() bool {
		return func() bool { v.mu.Lock(); defer v.mu.Unlock(); return f(v.buscar) }
	}
	fyne.DoAndWait(func() { v.buscar.AlBuscar(frase) })
	esperar(t, "la segunda vuelta", lee(func(b *Buscar) bool { return b.Entendiendo }))
	if vistos, _ := textosDeBuscar(v); !slices.Contains(vistos, "Entendiendo lo que buscas…") {
		t.Errorf("mientras tanto no lo dice: %q", vistos)
	}
	close(d.retiene)
	esperar(t, "lo entendido", lee(func(b *Buscar) bool { return b.Estado == Listo && len(b.Items) == PorPaginaBusqueda }))

	vistos, literal := textosDeBuscar(v)
	for _, quiero := range []string{"Entendido como", "en Drive", "solo archivos", "1 nov – 30 nov"} {
		if !slices.Contains(vistos, quiero) {
			t.Errorf("no se lee %q en %q", quiero, vistos)
		}
	}
	if literal == nil {
		t.Fatal("no se puede volver a las palabras exactas")
	}

	v.cargarMasBusqueda()
	esperar(t, "la página siguiente", lee(func(b *Buscar) bool { return b.Paginas == 2 }))
	ultima := d.lista()[len(d.lista())-1]
	if ultima.texto != "factura" || ultima.f.IA || ultima.desde != PorPaginaBusqueda ||
		!slices.Equal(ultima.f.Origenes, []string{"drive"}) || !slices.Equal(ultima.f.Tipos, []string{"file"}) || ultima.f.Hasta.IsZero() {
		t.Errorf("«Cargar más» pide otra cosa: %+v", ultima)
	}

	fyne.DoAndWait(func() { literal.Tapped(&fyne.PointEvent{}) })
	esperar(t, "las palabras exactas", lee(func(b *Buscar) bool { return b.Estado == Listo && len(b.Items) == 0 }))
	if p := d.lista(); len(p) != 4 || p[3].f.IA || p[3].texto != frase {
		t.Errorf("literal no es literal: %+v", p)
	}
	if vistos, _ := textosDeBuscar(v); slices.Contains(vistos, "Entendido como") {
		t.Error("sigue diciendo que ha entendido algo")
	}
}
