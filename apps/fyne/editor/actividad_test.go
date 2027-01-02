// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// enActividad son los textos y los botones de la columna del panel, por el orden en que se
// pintan.
func enActividad(p *panelActividad) (escritos []string, botones []*ui.Boton) {
	var ver func(fyne.CanvasObject)
	ver = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Rotulo:
			escritos = append(escritos, x.Texto)
		case *ui.Parrafo:
			escritos = append(escritos, x.Texto)
		case *ui.Boton:
			botones = append(botones, x)
		case *fyne.Container:
			for _, h := range x.Objects {
				ver(h)
			}
		}
	}
	ver(p.columna)
	return escritos, botones
}

// TestActividadFiltraYPagina: el panel pide la primera página al abrirse, «Cargar más»
// añade la de detrás, los filtros eligen entre lo ya cargado y un fallo deja reintentar la
// MISMA página sin perder las anteriores.
func TestActividadFiltraYPagina(t *testing.T) {
	test.NewTempApp(t)
	var pedidas []int64
	falla := false
	entrada := func(sub, tipo, celda string) api.DocActividad {
		return api.DocActividad{AuthorSub: sub, Kind: tipo, Count: 2, At: time.Now(), Paths: []string{"sheets/h1/cells/" + celda}}
	}
	c := &Contexto{Tipo: Hoja}
	c.Actividad = func(antesDe int64, listo func(api.PaginaActividad, error)) {
		pedidas = append(pedidas, antesDe)
		switch {
		case falla:
			listo(api.PaginaActividad{}, errors.New("sin red"))
		case antesDe == 0:
			listo(api.PaginaActividad{
				Entradas:  []api.DocActividad{entrada("u-ada", "patch", "A1"), entrada("u-desconocida", "set", "A2")},
				Siguiente: 7, Nombres: map[string]string{"u-ada": "Ada"},
			}, nil)
		default:
			listo(api.PaginaActividad{Entradas: []api.DocActividad{entrada("u-ada", "set", "A3")}}, nil)
		}
	}
	c.AbrirPanel(PanelActividad)
	cuerpoPanel(c, PanelActividad)
	p := c.actividad
	celdas := func() string {
		escritos, _ := enActividad(p)
		var out []string
		for _, s := range escritos {
			if _, que, ok := strings.Cut(s, " · "); ok {
				out = append(out, que)
			}
		}
		return strings.Join(out, ", ")
	}
	if got := celdas(); got != "A1 ×2, A2 ×2" {
		t.Fatalf("la primera página: %q", got)
	}
	if escritos, _ := enActividad(p); !slices.Contains(escritos, "Ada") || !slices.Contains(escritos, "u-descon") {
		t.Errorf("los autores: %q", escritos)
	}

	falla = true
	_, botones := enActividad(p)
	if len(botones) != 1 || botones[0].Texto != "activity.more" {
		t.Fatalf("con otra página detrás falta «Cargar más»: %d botones", len(botones))
	}
	botones[0].AlPulsar()
	escritos, botones := enActividad(p)
	if !slices.Contains(escritos, "audit.error") || len(botones) != 1 || botones[0].Texto != "activity.retry" {
		t.Fatalf("el fallo no se dice o no deja reintentar: %q", escritos)
	}
	falla = false
	botones[0].AlPulsar()
	if got := celdas(); got != "A1 ×2, A2 ×2, A3 ×2" {
		t.Errorf("tras reintentar: %q", got)
	}
	if want := []int64{0, 7, 7}; !slices.Equal(pedidas, want) {
		t.Errorf("páginas pedidas %v, quiero %v", pedidas, want)
	}
	if _, botones = enActividad(p); len(botones) != 0 {
		t.Errorf("en la última página sobra %q", botones[0].Texto)
	}

	if want := []string{"activity.allPeople", "Ada", "u-descon"}; !slices.Equal(p.porPersona.Opciones, want) {
		t.Fatalf("las personas del filtro: %q", p.porPersona.Opciones)
	}
	p.porPersona.AlElegir(1)
	if got := celdas(); got != "A1 ×2, A3 ×2" {
		t.Errorf("solo Ada: %q", got)
	}
	p.porTipo.AlElegir(1 + slices.Index(tiposActividad, "set"))
	if got := celdas(); got != "A3 ×2" {
		t.Errorf("solo Ada y solo «set»: %q", got)
	}
	p.porPersona.AlElegir(2)
	p.porTipo.AlElegir(1 + slices.Index(tiposActividad, "patch"))
	if escritos, _ = enActividad(p); !slices.Contains(escritos, "activity.noMatch") {
		t.Errorf("sin coincidencias no lo dice: %q", escritos)
	}

	// Cerrarlo y volverlo a abrir lo pide de nuevo; recomponer con él abierto, no.
	cuerpoPanel(c, PanelActividad)
	if len(pedidas) != 3 {
		t.Errorf("recomponer vuelve a pedir: %v", pedidas)
	}
	c.AbrirPanel(PanelActividad)
	c.AbrirPanel(PanelActividad)
	cuerpoPanel(c, PanelActividad)
	if len(pedidas) != 4 || pedidas[3] != 0 {
		t.Errorf("al reabrir no se pide la primera página: %v", pedidas)
	}
}

// TestActividadSoloDelPropietario: sin ella —el servicio da 403 a quien no es propietario— ni
// el carril ni «Colaboración» la ofrecen.
func TestActividadSoloDelPropietario(t *testing.T) {
	test.NewTempApp(t)
	c := &Contexto{Tipo: Hoja}
	if slices.Contains(NuevoCarril(c).paneles, PanelActividad) {
		t.Error("el carril ofrece la actividad a quien no es propietario")
	}
	c.Actividad = func(int64, func(api.PaginaActividad, error)) {}
	if !slices.Contains(NuevoCarril(c).paneles, PanelActividad) {
		t.Error("al propietario le falta la actividad en el carril")
	}
}
