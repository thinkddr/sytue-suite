// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"os"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada modal que se abre (ver `ui/recorrido`).
func TestRecorridoConSesion(t *testing.T) {
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		capturarEscenasTiendaRooms(t, dir)
		return
	}
	sa, _, w := salaEn(t, servicioConDos(), 1280)
	sa.Arrancar(context.Background())
	h := sa.P.Canal.Historial
	comprobarHistorialRotacion(t, w, h, "antes")
	montaje.ComprobarRotacion(t, w, "rooms/canal", iconos.Rooms, true, func() {
		comprobarHistorialRotacion(t, w, h, "girado")
	})
	recorrido.Comprobar(t, w, 400)
}

func capturarEscenasTiendaRooms(t *testing.T, dir string) {
	t.Helper()
	t0 := time.Date(2026, 9, 24, 9, 30, 0, 0, time.UTC)
	s := &servicioFalso{
		canales: []api.RoomsChannel{
			{ID: "c1", Name: "producto", Kind: "public", Topic: "Hoja de ruta y lanzamientos"},
			{ID: "c2", Name: "diseño", Kind: "public", Topic: "Sistema visual y accesibilidad"},
			{ID: "c3", Name: "lanzamiento", Kind: "public", Topic: "Coordinación de publicación en escritorio y móvil"},
			{ID: "c4", Name: "general", Kind: "public", Topic: "Anuncios del equipo"},
			{ID: "d1", Name: "dm-elena", Kind: "direct", Peers: []string{"Elena Ruiz"}},
			{ID: "d2", Name: "dm-carlos", Kind: "direct", Peers: []string{"Carlos Mendoza"}},
			{ID: "d3", Name: "dm-lucia", Kind: "direct", Peers: []string{"Lucía Navarro"}},
		},
		pend: []api.RoomsUnread{
			{ChannelID: "c2", Unread: 2},
			{ChannelID: "d1", Unread: 1, Mentions: 1},
		},
		mensajes: map[string][]api.RoomsMessage{
			"c1": {
				{
					ID: "rm1", AuthorSub: "elena", AuthorName: "Elena Ruiz",
					Body:      "Buenos días a todos. Ya tenemos listas las pantallas de escritorio y móvil con el nuevo contraste y modo oscuro.",
					CreatedAt: t0,
					Reactions: []api.RoomsReaction{{Emoji: "👏", Count: 3, Subs: []string{"carlos", "lucia", "yo"}}},
				},
				{
					ID: "rm2", AuthorSub: "carlos", AuthorName: "Carlos Mendoza",
					Body:      "Acabo de revisar el rendimiento en móvil y escritorio: la sincronización sin conexión responde al instante.",
					CreatedAt: t0.Add(6 * time.Minute),
					Reactions: []api.RoomsReaction{{Emoji: "🚀", Count: 4, Subs: []string{"elena", "lucia", "marta", "yo"}}},
				},
				{ID: "rm3", AuthorSub: "elena", AuthorName: "Elena Ruiz", Body: "", Type: "call", CreatedAt: t0.Add(15 * time.Minute)},
				{ID: "rm4", AuthorSub: "elena", AuthorName: "Elena Ruiz", Body: "1140", Type: "call", CreatedAt: t0.Add(34 * time.Minute)},
				{
					ID: "rm5", AuthorSub: "lucia", AuthorName: "Lucía Navarro",
					Body:      "Gran sesión. Dejo subidas las notas del sprint y el calendario de publicación en Drive para revisión final.",
					CreatedAt: t0.Add(40 * time.Minute),
					Reactions: []api.RoomsReaction{{Emoji: "✅", Count: 2, Subs: []string{"elena", "yo"}}},
				},
			},
			"c2": {
				{
					ID: "ds1", AuthorSub: "elena", AuthorName: "Elena Ruiz",
					Body:      "He actualizado los iconos de barra y el espaciado en vistas estrechas para pantalla móvil. ¿Qué os parece el nuevo encabezado?",
					CreatedAt: t0.Add(10 * time.Minute),
					Reactions: []api.RoomsReaction{{Emoji: "✨", Count: 3, Subs: []string{"lucia", "carlos", "yo"}}},
				},
				{
					ID: "ds2", AuthorSub: "marta", AuthorName: "Marta Soler",
					Body:      "Muchísimo más limpio y legible. El contraste sobre fondo gris frío queda impecable en alta resolución.",
					CreatedAt: t0.Add(18 * time.Minute),
				},
			},
			"c3": {
				{
					ID: "lz1", AuthorSub: "carlos", AuthorName: "Carlos Mendoza",
					Body:     "Checklist de publicación v4.5 completado: instaladores firmados, verificaciones automáticas en verde y fichas traducidas.",
					Priority: "important", CreatedAt: t0.Add(22 * time.Minute),
					Reactions: []api.RoomsReaction{{Emoji: "🎉", Count: 5, Subs: []string{"elena", "lucia", "marta", "javier", "yo"}}},
				},
			},
			"d1": {
				{
					ID: "dm0", AuthorSub: "elena", AuthorName: "Elena Ruiz",
					Body:      "He terminado las pruebas de audio y vídeo con el nuevo diseño de barra lateral.",
					CreatedAt: t0.Add(30 * time.Minute),
				},
				{
					ID: "dm0b", AuthorSub: "yo", AuthorName: "Daniel Delgado",
					Body:      "Genial, ¿notaste algún retraso al compartir pantalla o cambiar de sala?",
					CreatedAt: t0.Add(34 * time.Minute),
				},
				{
					ID: "dm1", AuthorSub: "elena", AuthorName: "Elena Ruiz",
					Body:      "Nada, fluido al instante. ¿Hacemos una llamada rápida de 5 minutos para validar las capturas nuevas antes de subirlas?",
					CreatedAt: t0.Add(45 * time.Minute),
				},
				{
					ID: "dm2", AuthorSub: "yo", AuthorName: "Daniel Delgado",
					Body:      "Perfecto, entro ahora mismo y comparto pantalla para revisarlas juntos.",
					CreatedAt: t0.Add(47 * time.Minute),
					Reactions: []api.RoomsReaction{{Emoji: "👍", Count: 1, Subs: []string{"elena"}}},
				},
			},
		},
	}
	sa, _, w := salaEn(t, s, 1280)
	recorrido.AMedida(w)
	sa.Arrancar(context.Background())
	recorrido.GuardarEscena(t, w, dir, "901-producto")

	elegir := func(id string) {
		for _, c := range sa.P.Lateral.Canales {
			if c.ID == id {
				sa.Elegir(c)
				return
			}
		}
	}
	elegir("c2")
	recorrido.GuardarEscena(t, w, dir, "902-diseno")

	elegir("d1")
	recorrido.GuardarEscena(t, w, dir, "903-directo")

	elegir("c3")
	recorrido.GuardarEscena(t, w, dir, "904-lanzamiento")
}
