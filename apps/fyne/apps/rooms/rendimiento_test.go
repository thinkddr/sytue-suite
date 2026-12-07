// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// LOS BANCOS DE ROOMS: lo que cuesta un mensaje que llega al canal abierto con 50 y con
// 200 mensajes cargados (200 es el tope del historial, TopeHistorial), en escritorio
// (1280) y en el teléfono (390), y una tecla en el compositor. La trama recarga la
// última página, la une con lo cargado y vuelve a pintar el historial, que no virtualiza
// (ver «Por qué NO hay virtualizador» en historial.go) y rehace solo las filas que
// cambian (filasguardadas.go). Medidos el 2026-12-05 (docs/roadmap.md, «Rendimiento de
// las apps nativas»); se quedan para volver a medir.
//
//	go test -tags goolm -run '^$' -bench 'Rooms' -benchmem ./apps/rooms/

// mensajesDeBanco son n mensajes de tres personas en ráfagas (unos abren grupo y otros
// no), con texto de varios largos, formato, enlaces, código, reacciones y respuestas.
func mensajesDeBanco(n int) []api.RoomsMessage {
	desde := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	gente := []struct{ sub, nombre string }{{"ana", "Ana Ruiz"}, {"beto", "Beto Sanz"}, {"yo", "Yo"}}
	out := make([]api.RoomsMessage, 0, n)
	for i := range n {
		quien := gente[(i/3)%len(gente)]
		m := api.RoomsMessage{
			ID: fmt.Sprintf("m%04d", i), ChannelID: "c1", AuthorSub: quien.sub, AuthorName: quien.nombre,
			CreatedAt: desde.Add(time.Duration(i) * time.Minute),
		}
		switch i % 6 {
		case 0:
			m.Body = "¿Revisamos el despliegue de hoy antes de las cinco?"
		case 1:
			m.Body = "**Hecho.** Lo dejé en https://sytue.eu/estado y en el canal de guardias. " + strings.Repeat("Una frase más para que el mensaje parta en varias líneas. ", 1+i%3)
			m.Reactions = []api.RoomsReaction{{Emoji: "👍", Count: 2, Subs: []string{"ana", "yo"}}}
		case 2:
			m.Body = "```\ngo test ./...\nok  git.sytue.eu/sytue/one 1.2s\n```"
		case 3:
			m.Body = "@ana mira esto cuando puedas, por favor"
			m.ReplyCount = 3
		case 4:
			m.Body = "- uno\n- dos\n- tres"
		default:
			m.Body = "vale"
		}
		out = append(out, m)
	}
	return out
}

// salaDeBanco abre el canal c1 con n mensajes en una ventana de ese ancho. El servicio
// devuelve luego solo la última página, como el de verdad (`Messages` sin «antes»).
func salaDeBanco(b *testing.B, ancho float32, n int) *Sala {
	b.Helper()
	sa, _ := salaYServicioDeBanco(b, ancho, n)
	return sa
}

// salaYServicioDeBanco es salaDeBanco con su servicio, para que lleguen mensajes.
func salaYServicioDeBanco(b *testing.B, ancho float32, n int) (*Sala, *servicioFalso) {
	b.Helper()
	s := servicioConDos()
	todos := mensajesDeBanco(n)
	s.mensajes["c1"] = todos
	sa, _, _ := salaEn(b, s, ancho)
	sa.Arrancar(context.Background())
	if got := len(sa.P.Canal.Historial.Mensajes); got != n {
		b.Fatalf("el historial tiene %d mensajes y quiero %d", got, n)
	}
	s.mensajes["c1"] = todos[max(0, n-PorPagina):]
	return sa, s
}

// BenchmarkRoomsMensajeNuevo es la trama `message` en el canal abierto con un mensaje
// que de verdad es nuevo: recargar el final, pintar los mensajes y refrescar el
// historial (con 200, el más viejo sale por arriba).
func BenchmarkRoomsMensajeNuevo(b *testing.B) {
	for _, pantalla := range []struct {
		nombre string
		ancho  float32
	}{{"escritorio", 1280}, {"movil", 390}} {
		for _, n := range []int{PorPagina, TopeHistorial} {
			b.Run(fmt.Sprintf("%s/%d", pantalla.nombre, n), func(b *testing.B) {
				// Con el tope en n, el historial se queda en n mientras llegan.
				defer func(tope int) { TopeHistorial = tope }(TopeHistorial)
				TopeHistorial = n
				sa, s := salaYServicioDeBanco(b, pantalla.ancho, n)
				// Los que van llegando, preparados antes de medir: los de un banco más
				// largo, desde el último que ya hay.
				llegan := mensajesDeBanco(n + 100_000)[n:]
				b.ReportAllocs()
				b.ResetTimer()
				i := 0
				for b.Loop() {
					m := llegan[i%len(llegan)]
					i++
					// Sale el más viejo de la página y entra el nuevo, en una lista nueva: la
					// de antes la puede tener aún la sala.
					s.mensajes["c1"] = append(slices.Clone(s.mensajes["c1"][1:]), m)
					carga, _ := json.Marshal(api.RoomsMessage{ID: m.ID, ChannelID: "c1", AuthorSub: m.AuthorSub})
					sa.alLlegar(api.RoomsEvent{Type: "message", ChannelID: "c1", Subject: m.AuthorSub, Payload: carga})
				}
				if got := sa.P.Canal.Historial.Mensajes; len(got) != n || got[n-1].ID != llegan[(i-1)%len(llegan)].ID {
					b.Fatalf("el historial no termina en el último que llegó (%d mensajes)", len(got))
				}
			})
		}
	}
}

// BenchmarkRoomsTecla es una letra en el compositor con el canal abierto: el borrador,
// el aviso de «escribiendo» y el autocompletado, sin tocar el historial.
func BenchmarkRoomsTecla(b *testing.B) {
	for _, n := range []int{PorPagina, TopeHistorial} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			sa := salaDeBanco(b, 1280, n)
			area := sa.P.Canal.Compositor.area
			if area == nil {
				b.Fatal("el compositor no tiene área")
			}
			b.ReportAllocs()
			b.ResetTimer()
			i := 0
			for b.Loop() {
				if i%40 == 39 {
					area.PonerTexto("")
				}
				area.TypedRune(rune('a' + i%26))
				i++
			}
		})
	}
}
