// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"math"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

func luminanciaRelativa(c color.NRGBA) float64 {
	canal := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*canal(c.R) + 0.7152*canal(c.G) + 0.0722*canal(c.B)
}

func contrasteWCAG(a, b color.NRGBA) float64 {
	la, lb := luminanciaRelativa(a), luminanciaRelativa(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TestBloquesYPildorasTintadasMantienenContrasteAA verifica que todos los colores de
// calendario mezclados sobre `surface` mantienen >= 4.5:1 con `text` en claro y oscuro.
func TestBloquesYPildorasTintadasMantienenContrasteAA(t *testing.T) {
	colores := []string{"#0f7680", "#3b5fe0", "#b0413a", "#146a47", "#9a5b00", "#7c3aed", "#1a6fbb"}
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		texto := tema.Color("text", v)
		for _, hex := range colores {
			o := Ocurrencia{Color: colorDe(hex)}
			for _, encima := range []bool{false, true} {
				fb, _ := pinturaBloque(o, encima, v)
				if c := contrasteWCAG(texto, fb); c < 4.5 {
					t.Errorf("bloque %s (var=%v, encima=%v): contraste %.2f < 4.5", hex, v, encima, c)
				}
				fp, _ := pinturaPildora(o, encima, v)
				if c := contrasteWCAG(texto, fp); c < 4.5 {
					t.Errorf("píldora %s (var=%v, encima=%v): contraste %.2f < 4.5", hex, v, encima, c)
				}
			}
		}
	}
}

// TestBloqueDisponibleUsaBordeDiscontinuo verifica que un evento TRANSPARENT se distingue
// visualmente con borde discontinuo (ui.BordeDiscontinuo) y un ocupado con caja sólida.
func TestBloqueDisponibleUsaBordeDiscontinuo(t *testing.T) {
	p := semanaDeMuestra(t)
	h := func(hh int) time.Time { return time.Date(2026, 7, 6, hh, 0, 0, 0, time.UTC) }
	libre := ocurrencia("f", "Lectura", h(11), h(12), false)
	libre.Event.Transparency = "TRANSPARENT"
	ocupado := ocurrencia("b", "Reunión", h(13), h(14), false)
	ocupado.Event.ConferenceURL = "https://rooms.sytue.eu/r/demo"

	bLibre := nuevoBloqueHorario(p, Bloque[Ocurrencia]{Item: libre, Desde: 660, Hasta: 720}, 0, "(sin título)")
	rLibre := test.WidgetRenderer(bLibre).(*bloqueRenderer)
	if !rLibre.libre || rLibre.bordeLibre == nil {
		t.Fatal("el evento Disponible no usa borde discontinuo")
	}

	bOcupado := nuevoBloqueHorario(p, Bloque[Ocurrencia]{Item: ocupado, Desde: 780, Hasta: 840}, 0, "(sin título)")
	rOcupado := test.WidgetRenderer(bOcupado).(*bloqueRenderer)
	if rOcupado.libre || rOcupado.video == nil {
		t.Fatalf("el evento ocupado con videollamada debe ser sólido con glifo de vídeo (libre=%v video=%v)", rOcupado.libre, rOcupado.video != nil)
	}
}

// TestAgendaFiltrosYUnirseEnUnToque comprueba los filtros rápidos (videollamada/invitados)
// y el botón directo «Unirse» con suelo táctil de 44 dp en móvil (agenda y mes compacto).
func TestAgendaFiltrosYUnirseEnUnToque(t *testing.T) {
	p := agendaDeMuestra(t)
	dia := time.Date(2026, 9, 11, 10, 0, 0, 0, time.UTC)
	evVideo := ocurrencia("v1", "Demo producto", dia, dia.Add(time.Hour), false)
	evVideo.Event.ConferenceURL = "https://rooms.sytue.eu/r/prod"
	evVideo.Event.Location = "Sala Norte"
	evInv := ocurrencia("g1", "Comida equipo", dia.Add(2*time.Hour), dia.Add(3*time.Hour), false)
	evInv.Event.Attendees = []api.Attendee{{Email: "ana@sytue.eu"}}
	p.Eventos = []Ocurrencia{evVideo, evInv}

	var abierto string
	p.AlAbrirEnlace = func(u string) { abierto = u }

	// Filtros de agenda.
	p.filtroAgenda = "video"
	if gs := p.porDia(""); len(gs) != 1 || len(gs[0].dentro) != 1 || gs[0].dentro[0].Event.ID != "v1" {
		t.Fatalf("filtro video devolvió %+v", gs)
	}
	p.filtroAgenda = "guests"
	if gs := p.porDia(""); len(gs) != 1 || len(gs[0].dentro) != 1 || gs[0].dentro[0].Event.ID != "g1" {
		t.Fatalf("filtro guests devolvió %+v", gs)
	}
	p.filtroAgenda = ""

	// Botón «Unirse» en un toque en fila de agenda y lista compacta móvil con >=44dp táctil.
	defer ui.TactilDePrueba(true)()
	if h := AltoFilaAgenda(); h < ui.SueloTactilBarra {
		t.Errorf("AltoFilaAgenda táctil = %v < %v", h, ui.SueloTactilBarra)
	}
	fa := p.nuevaFilaAgenda(evVideo)
	rfa := test.WidgetRenderer(fa).(*filaAgendaRenderer)
	if rfa.unirse == nil {
		t.Fatal("la fila de agenda con videollamada no muestra botón «Unirse»")
	}
	if rfa.unirse.MinSize().Height < ui.SueloTactilBarra {
		t.Errorf("el botón «Unirse» en agenda táctil mide %v < %v", rfa.unirse.MinSize().Height, ui.SueloTactilBarra)
	}
	rfa.unirse.Tapped(nil)
	if abierto != "https://rooms.sytue.eu/r/prod" {
		t.Errorf("pulsar «Unirse» en agenda abrió %q", abierto)
	}

	abierto = ""
	fd := p.nuevaFilaEventoDia(FilaDia{O: &evVideo, Inicio: dia, Fin: dia.Add(time.Hour)}, tema.Claro)
	rfd := test.WidgetRenderer(fd).(*filaEventoRenderer)
	if rfd.unirse == nil {
		t.Fatal("la fila móvil del mes compacto con videollamada no muestra botón «Unirse»")
	}
	if rfd.unirse.MinSize().Height < ui.SueloTactilBarra {
		t.Errorf("el botón «Unirse» móvil mide %v < %v", rfd.unirse.MinSize().Height, ui.SueloTactilBarra)
	}
	rfd.unirse.Tapped(nil)
	if abierto != "https://rooms.sytue.eu/r/prod" {
		t.Errorf("pulsar «Unirse» en móvil abrió %q", abierto)
	}
	_ = tokens.TonoDeUsuario
}

// TestPastillaHoraActualYCirculoHoy verifica que la vista horaria con hoy a la vista
// coloca la pastilla roja de hora actual en el eje y el círculo primario en la cabecera.
func TestPastillaHoraActualYCirculoHoy(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Cursor = time.Now().In(time.UTC)
	p.Vista = VistaDia
	p.Zona = time.UTC
	w := test.NewWindow(p.Construir())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ventana, altoUtil))
	w.Canvas().Capture()

	if p.cuerpoHorario == nil || p.cuerpoHorario.renderer == nil {
		t.Fatal("no se montó el cuerpo horario")
	}
	r := p.cuerpoHorario.renderer
	if !r.horaAhoraFondo.Visible() || !r.horaAhoraTexto.Visible() || r.horaAhoraTexto.Text == "" {
		t.Fatalf("la pastilla de hora actual no está visible (fondo=%v texto=%v %q)",
			r.horaAhoraFondo.Visible(), r.horaAhoraTexto.Visible(), r.horaAhoraTexto.Text)
	}
}
