// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// El mensaje de estado propio («De vacaciones») con su caducidad: el del menú de cuenta y
// el de la cabecera de Sytue Rooms, que son el mismo. Gemelo de
// `packages/shell/src/estado.ts`, con los mismos casos (testdata/estado.json).
//
// La presencia sigue viviendo en el Hub (ADR 0050). Lo que se guarda aquí es lo que el
// Hub no sabe: que este mensaje se puso en esta app y hasta cuándo vale. El Hub lo suelta
// a los 45 s sin latidos, así que quien tenga una app abierta lo renueva y, si se cierra
// todo, se va solo; al volver a abrirla, si no ha caducado, vuelve.

const (
	claveEstado = "sytue:estado"
	// claveEstadoRooms es donde lo guardaba solo Rooms; se muda al leerlo.
	claveEstadoRooms = "sytue-rooms:custom-status"
	// maxEstado es lo que admite el Hub, en bytes.
	maxEstado = 140
)

// estadoPropio es el mensaje que se puso en esta app; Caduca, en milisegundos, nil si no
// se quita solo.
type estadoPropio struct {
	Texto  string `json:"texto"`
	Caduca *int64 `json:"caduca"`
}

func (p *estadoPropio) hasta() time.Time {
	if p == nil || p.Caduca == nil {
		return time.Time{}
	}
	return time.UnixMilli(*p.Caduca)
}

// estadoPropio es el guardado de quien está dentro, o nil si no hay o ya caducó (y
// entonces lo borra).
func (s *Suite) estadoPropio(ahora time.Time) *estadoPropio {
	pp := s.PorPersona()
	var p estadoPropio
	if crudo := pp.Leer(claveEstado); crudo != "" {
		_ = json.Unmarshal([]byte(crudo), &p) // ilegible: como si no hubiera
	} else if viejo := pp.Leer(claveEstadoRooms); viejo != "" {
		var v struct {
			Status    string `json:"status"`
			ExpiresAt *int64 `json:"expiresAt"` //nolint:tagliatelle // Clave persistida por Rooms.
		}
		_ = json.Unmarshal([]byte(viejo), &v)
		p = estadoPropio{Texto: v.Status, Caduca: v.ExpiresAt}
		pp.Poner(claveEstadoRooms, "")
		s.guardarEstado(p.Texto, p.hasta())
	}
	if p.Texto == "" {
		return nil
	}
	if hasta := p.hasta(); !hasta.IsZero() && !ahora.Before(hasta) {
		pp.Poner(claveEstado, "")
		return nil
	}
	return &p
}

// guardarEstado guarda el mensaje de quien está dentro; "" lo quita. `caduca` cero es que
// no se quita solo.
func (s *Suite) guardarEstado(texto string, caduca time.Time) {
	if texto == "" {
		s.PorPersona().Poner(claveEstado, "")
		return
	}
	p := estadoPropio{Texto: texto}
	if !caduca.IsZero() {
		ms := caduca.UnixMilli()
		p.Caduca = &ms
	}
	crudo, _ := json.Marshal(p) //nolint:errchkjson // un texto y un entero no pueden fallar
	s.PorPersona().Poner(claveEstado, string(crudo))
}

// mensajeVivo es lo que tiene el Hub ahora; Viva es que hay una presencia sin caducar.
type mensajeVivo struct {
	Viva    bool
	Mensaje string
}

// mensajeAnunciado es lo último que publicó esta app; Adoptado es que no se puso aquí.
type mensajeAnunciado struct {
	Texto    string
	Adoptado bool
}

// decidirEstado es qué mensaje mandar en el próximo latido, el `decidirEstado` de la web:
//
//   - En el primero (`previo` nil) manda el que se puso aquí; si no hay, el que esté vivo,
//     que lo puso otra app y no hay que pisarlo.
//   - Después, si lo vivo ya no es lo último que publicó esta app, lo ha cambiado —o
//     quitado— la persona en otro sitio: se adopta y el de aquí se olvida.
//   - Uno adoptado se renueva mientras siga vivo y se va con quien lo puso, que es quien
//     sabe cuándo caduca. Uno propio que ya caducó llega aquí como `propio` nil.
//
// `vivo` nil es que no se ha podido preguntar.
func decidirEstado(vivo *mensajeVivo, propio *estadoPropio, previo *mensajeAnunciado) (nuevo mensajeAnunciado, olvidar bool) {
	if vivo == nil {
		switch {
		case propio != nil:
			return mensajeAnunciado{Texto: propio.Texto}, false
		case previo != nil && previo.Adoptado:
			return *previo, false
		}
		return mensajeAnunciado{}, false
	}
	cambiado := previo != nil && vivo.Viva && vivo.Mensaje != previo.Texto &&
		(propio == nil || vivo.Mensaje != propio.Texto)
	if propio != nil && !cambiado {
		return mensajeAnunciado{Texto: propio.Texto}, false
	}
	if vivo.Viva && (previo == nil || cambiado || previo.Adoptado) {
		return mensajeAnunciado{Texto: vivo.Mensaje, Adoptado: vivo.Mensaje != ""}, cambiado
	}
	return mensajeAnunciado{}, false
}

// recortarEstado es lo que admite el Hub: 140 bytes, sin partir un emoji.
func recortarEstado(texto string) string {
	texto = strings.TrimSpace(texto)
	if len(texto) <= maxEstado {
		return texto
	}
	i := maxEstado
	for !utf8.RuneStart(texto[i]) {
		i--
	}
	return texto[:i]
}

// PonerPresencia la publica en el Hub, que es donde vive, con el mensaje de estado que
// hubiera: cambiar a «Ausente» no quita el «De vacaciones».
func (s *Suite) PonerPresencia(ctx context.Context, e api.EstadoPresencia) error {
	s.turnoEstado.Lock()
	defer s.turnoEstado.Unlock()
	persona, propio := s.PorPersona().Persona(), s.estadoPropio(time.Now())
	s.mu.Lock()
	m, caduca := mensajeAnunciado{Texto: s.mensaje, Adoptado: s.adoptado}, s.caduca
	if s.anunciadoDe != persona { // todavía no se ha latido
		m, caduca = mensajeAnunciado{}, propio.hasta()
		if propio != nil {
			m.Texto = propio.Texto
		}
	}
	s.mu.Unlock()
	return s.publicarEstado(ctx, persona, e, m, caduca)
}

// PonerEstado publica la presencia con un mensaje; "" lo quita. `caduca` es cuándo se
// quita solo, o el cero si no. No se guarda nada si el Hub no lo acepta. Sin presencia va la que
// haya cuando le toque: la recién elegida puede no estar confirmada.
func (s *Suite) PonerEstado(ctx context.Context, e api.EstadoPresencia, texto string, caduca time.Time) error {
	texto = recortarEstado(texto)
	if texto == "" {
		caduca = time.Time{}
	}
	s.turnoEstado.Lock()
	defer s.turnoEstado.Unlock()
	if e == "" {
		e = s.presenciaPara(texto)
	}
	persona := s.PorPersona().Persona()
	if err := s.publicarEstado(ctx, persona, e, mensajeAnunciado{Texto: texto}, caduca); err != nil {
		return err
	}
	if s.PorPersona().Persona() == persona { // salió, o entró otra persona, mientras se publicaba
		s.guardarEstado(texto, caduca)
	}
	return nil
}

// presenciaPara es con la que se publica ese mensaje: la de ahora. Desconectado no hay quien lo
// lea: ponerlo es volver a estar en línea.
func (s *Suite) presenciaPara(texto string) api.EstadoPresencia {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.presencia == "" || s.presencia == api.Desconectado && texto != "" {
		return api.EnLinea
	}
	return s.presencia
}

// publicarEstado lo manda al Hub y lo da por bueno. Lo llama quien tiene `turnoEstado`:
// sin turno, un latido a medias volvería a publicar lo que se acaba de cambiar.
func (s *Suite) publicarEstado(ctx context.Context, persona string, e api.EstadoPresencia, m mensajeAnunciado, caduca time.Time) error {
	cada, err := s.Hub.PonerPresencia(ctx, e, m.Texto, zonaPropia())
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.presencia, s.mensaje, s.adoptado, s.caduca = e, m.Texto, m.Adoptado, caduca
	s.anunciadoDe, s.haciaDonde = persona, cada
	s.mu.Unlock()
	// Elegir «desconectada» se apunta para las trece: el Hub no lo distingue de no latir.
	if invisible := e == api.Desconectado; ajustes.Leer().Invisible != invisible {
		if err := ajustes.CambiarCon(ctx, func(a *ajustes.Ajustes) { a.Invisible = invisible }); err != nil {
			slog.Warn("sesion: no se ha podido recordar la presencia elegida", "error", err)
		}
	}
	s.avisar()
	return nil
}
