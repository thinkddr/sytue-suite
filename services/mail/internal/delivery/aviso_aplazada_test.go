// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/callaccess"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// reservasEnMemoria hace de la tabla de avisos (store.ReservarAvisoAplazada): la última
// vez por cuenta, con la ventana que se le pide.
type reservasEnMemoria struct {
	mu        sync.Mutex
	ultima    map[uuid.UUID]time.Time
	ventanas  []time.Duration
	err       error
	soltadas  int
	sinTenant bool
}

func (r *reservasEnMemoria) ReservarAvisoAplazada(ctx context.Context, c uuid.UUID, ventana time.Duration) (time.Time, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, err := tenancy.From(ctx); err != nil {
		r.sinTenant = true
	}
	r.ventanas = append(r.ventanas, ventana)
	if r.err != nil {
		return time.Time{}, false, r.err
	}
	if r.ultima == nil {
		r.ultima = map[uuid.UUID]time.Time{}
	}
	ahora := time.Now()
	if t, ya := r.ultima[c]; ya && ahora.Sub(t) < ventana {
		return time.Time{}, false, nil
	}
	r.ultima[c] = ahora
	return ahora, true, nil
}

func (r *reservasEnMemoria) SoltarAvisoAplazada(_ context.Context, c uuid.UUID, marca time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ultima[c].Equal(marca) {
		delete(r.ultima, c)
	}
	r.soltadas++
	return nil
}

// hubFalso es el Hub: guarda cada aviso, contesta `estado` y, con `retener`, no
// contesta hasta que se cierre.
type hubFalso struct {
	mu      sync.Mutex
	avisos  []hubnotify.Notification
	estado  int
	retener chan struct{}
}

func (h *hubFalso) servir(t *testing.T) *hubnotify.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/notifications" {
			http.NotFound(w, r)
			return
		}
		var n hubnotify.Notification
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		h.mu.Lock()
		h.avisos = append(h.avisos, n)
		h.mu.Unlock()
		if h.retener != nil {
			<-h.retener
		}
		w.WriteHeader(max(h.estado, http.StatusCreated))
	}))
	t.Cleanup(srv.Close)
	return hubnotify.New(srv.URL, "")
}

func (h *hubFalso) recibidos() []hubnotify.Notification {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]hubnotify.Notification(nil), h.avisos...)
}

// aplazadorConAviso es un Inbound que aplaza por `err` de Rooms y avisa por el Hub.
func aplazadorConAviso(t *testing.T, rooms *roomsFijo, hub *hubFalso, reservas *reservasEnMemoria, registro *bytes.Buffer) *Inbound {
	t.Helper()
	return &Inbound{
		autoridad: rooms, planes: &planesFijos{plan: planDe(usuarioMatrix)},
		hubNotifier: hub.servir(t), mailPublicURL: "https://mail.sytue.eu", avisos: reservas,
		logger: slog.New(slog.NewTextHandler(registro, nil)),
	}
}

// El primer aplazamiento de una cuenta por Matrix retirada o por un traspaso a medias
// le manda UN aviso a la campana: a ella, de Mail, en su idioma por el tipo, y con el
// enlace a Mail, que es donde se pasa a la bóveda.
//
// VISTO EN ROJO (2026-12-06): retirada: quiero un aviso, llegaron [] (y lo mismo con
// traspaso).
func TestElPrimerAplazamientoAvisaALaPersona(t *testing.T) {
	for motivo, rooms := range map[string]*roomsFijo{
		MotivoRetirada: {err: callaccess.ErrStorageMatrixRetired},
		MotivoTraspaso: {autoridad: autoridadDe(usuarioBoveda)},
	} {
		t.Run(motivo, func(t *testing.T) {
			hub, reservas, registro := &hubFalso{}, &reservasEnMemoria{}, &bytes.Buffer{}
			in := aplazadorConAviso(t, rooms, hub, reservas, registro)
			if err := in.Aplazar(t.Context(), cuenta); !errors.Is(err, ErrAplazada) {
				t.Fatalf("Aplazar = %v", err)
			}
			in.avisando.Wait()
			avisos := hub.recibidos()
			if len(avisos) != 1 {
				t.Fatalf("%s: quiero un aviso, llegaron %v", motivo, avisos)
			}
			n := avisos[0]
			if n.Tenant != "acme" || n.Subject != cuenta.Subject || n.Source != "mail" || n.Type != "mail.inbound.deferred" || n.Level != "warning" {
				t.Fatalf("aviso = %+v", n)
			}
			if n.URL != "https://mail.sytue.eu/mail/acme/" {
				t.Fatalf("enlace = %q", n.URL)
			}
			if !strings.Contains(n.Title, "abre Mail") || !strings.Contains(n.Title, "bóveda") || n.Body != "" {
				t.Fatalf("texto = %q / %q", n.Title, n.Body)
			}
			if len(reservas.ventanas) != 1 || reservas.ventanas[0] != 24*time.Hour || reservas.sinTenant {
				t.Fatalf("reservas: %v (sin tenant: %v)", reservas.ventanas, reservas.sinTenant)
			}
			// Ni la dirección ni nada del correo en el aviso ni en el registro.
			if strings.Contains(n.Title+n.URL, cuenta.Address) || strings.Contains(registro.String(), cuenta.Address) {
				t.Fatal("la dirección salió en el aviso o en el registro")
			}
		})
	}
}

// Una época privada sin plan de entrada también avisa: la persona no sabe que su
// correo espera, y abrir Mail es lo que da de alta el plan de esa época. No hace
// falta preguntar a Rooms para decidirlo.
//
// VISTO EN ROJO (2026-12-06): Aplazar = <nil>.
func TestUnaEpocaSinPlanAvisaSinPreguntarARooms(t *testing.T) {
	hub, reservas, registro := &hubFalso{}, &reservasEnMemoria{}, &bytes.Buffer{}
	rooms := &roomsFijo{err: callaccess.ErrStorageMatrixRetired}
	in := aplazadorConAviso(t, rooms, hub, reservas, registro)
	in.planes = &planesFijos{plan: store.PlanDeEntrada{Scope: ambitoAplazado, Privada: true}}
	if err := in.Aplazar(t.Context(), cuenta); !errors.Is(err, ErrAplazada) || !strings.Contains(err.Error(), MotivoSinPlan) {
		t.Fatalf("Aplazar = %v", err)
	}
	in.avisando.Wait()
	if avisos := hub.recibidos(); len(avisos) != 1 || avisos[0].Subject != cuenta.Subject || avisos[0].Type != "mail.inbound.deferred" {
		t.Fatalf("quiero un aviso a la persona, llegaron %+v", avisos)
	}
	if len(rooms.preguntas) != 0 {
		t.Fatalf("sin plan se preguntó a Rooms: %v", rooms.preguntas)
	}
	if !strings.Contains(registro.String(), "motivo="+MotivoSinPlan) || strings.Contains(registro.String(), cuenta.Address) {
		t.Fatalf("registro: %s", registro.String())
	}
}

// Con Rooms sin contestar no se avisa: le pasa a todas las cuentas a la vez y no es
// nada que la persona pueda arreglar. Ni se llega a reservar.
//
// VISTO EN ROJO (2026-12-06): con sin_respuesta se avisó: [{Tenant:acme
// Subject:persona-1 Source:mail Type:mail.inbound.deferred Level:warning Title:Tu correo
// nuevo está esperando: … URL:https://mail.sytue.eu/mail/acme/ Params:map[]}].
func TestSinRespuestaDeRoomsNoSeAvisa(t *testing.T) {
	hub, reservas := &hubFalso{}, &reservasEnMemoria{}
	in := aplazadorConAviso(t, &roomsFijo{err: callaccess.ErrUnavailable}, hub, reservas, &bytes.Buffer{})
	if err := in.Aplazar(t.Context(), cuenta); !errors.Is(err, ErrAplazada) || !strings.Contains(err.Error(), MotivoSinRespuesta) {
		t.Fatalf("Aplazar = %v", err)
	}
	in.avisando.Wait()
	if avisos := hub.recibidos(); len(avisos) != 0 {
		t.Fatalf("con sin_respuesta se avisó: %+v", avisos)
	}
	if len(reservas.ventanas) != 0 {
		t.Fatalf("con sin_respuesta se reservó: %v", reservas.ventanas)
	}
}

// Cada reintento de cada remitente vuelve a aplazar: dentro del día, un solo aviso por
// cuenta, aunque cambie el motivo. Otra cuenta tiene el suyo.
//
// VISTO EN ROJO (2026-12-06): 3 aplazamientos de la misma cuenta, 3 avisos.
func TestElAvisoNoSeRepiteDentroDelDia(t *testing.T) {
	hub, reservas := &hubFalso{}, &reservasEnMemoria{}
	rooms := &roomsFijo{err: callaccess.ErrStorageMatrixRetired}
	in := aplazadorConAviso(t, rooms, hub, reservas, &bytes.Buffer{})
	for range 2 {
		if err := in.Aplazar(t.Context(), cuenta); !errors.Is(err, ErrAplazada) {
			t.Fatalf("Aplazar = %v", err)
		}
		in.avisando.Wait()
	}
	rooms.err, rooms.autoridad = nil, autoridadDe(usuarioBoveda) // ya con el traspaso a medias
	if err := in.Aplazar(t.Context(), cuenta); !errors.Is(err, ErrAplazada) {
		t.Fatalf("Aplazar = %v", err)
	}
	in.avisando.Wait()
	if avisos := hub.recibidos(); len(avisos) != 1 {
		t.Fatalf("3 aplazamientos de la misma cuenta, %d avisos", len(avisos))
	}
	otra := cuenta
	otra.AccountID, otra.Subject = uuid.MustParse("1d2e3f40-5a6b-4c7d-8e9f-0a1b2c3d4e5f"), "persona-2"
	if err := in.Aplazar(t.Context(), otra); !errors.Is(err, ErrAplazada) {
		t.Fatalf("Aplazar otra = %v", err)
	}
	in.avisando.Wait()
	if avisos := hub.recibidos(); len(avisos) != 2 || avisos[1].Subject != "persona-2" {
		t.Fatalf("otra cuenta: %+v", avisos)
	}
}

// Avisar no puede romper ni retrasar la entrega: con el Hub fallando, con la base sin
// poder reservar o con el Hub sin contestar, el destinatario sale aplazado igual (el
// 450 del MX) y sin esperar. Un aviso que falla suelta su reserva, y el siguiente
// aplazamiento lo vuelve a intentar.
//
// VISTO EN ROJO (2026-12-06): Hub caído: Aplazar = hubnotify: hub respondió HTTP 500;
// sin reserva se avisó, o no quedó en el registro: …; Aplazar esperó al Hub; con el Hub
// caído: 1 intentos y 0 reservas soltadas; quiero 2 y 2.
func TestUnFalloDelAvisoNoCambiaElAplazamiento(t *testing.T) {
	retirada := &roomsFijo{err: callaccess.ErrStorageMatrixRetired}

	t.Run("Hub caído", func(t *testing.T) {
		hub, reservas, registro := &hubFalso{estado: http.StatusInternalServerError}, &reservasEnMemoria{}, &bytes.Buffer{}
		in := aplazadorConAviso(t, retirada, hub, reservas, registro)
		for range 2 {
			if err := in.Aplazar(t.Context(), cuenta); !errors.Is(err, ErrAplazada) || !strings.Contains(err.Error(), MotivoRetirada) {
				t.Fatalf("Hub caído: Aplazar = %v", err)
			}
			in.avisando.Wait()
		}
		if n := len(hub.recibidos()); n != 2 || reservas.soltadas != 2 {
			t.Fatalf("con el Hub caído: %d intentos y %d reservas soltadas; quiero 2 y 2", n, reservas.soltadas)
		}
		if !strings.Contains(registro.String(), "avisar del correo aplazado fallido") {
			t.Fatalf("el fallo no quedó en el registro: %s", registro.String())
		}
	})

	t.Run("base sin reservar", func(t *testing.T) {
		hub, registro := &hubFalso{}, &bytes.Buffer{}
		in := aplazadorConAviso(t, retirada, hub, &reservasEnMemoria{err: errors.New("base caída")}, registro)
		if err := in.Aplazar(t.Context(), cuenta); !errors.Is(err, ErrAplazada) {
			t.Fatalf("base sin reservar: Aplazar = %v", err)
		}
		in.avisando.Wait()
		if len(hub.recibidos()) != 0 || !strings.Contains(registro.String(), "base caída") {
			t.Fatalf("sin reserva se avisó, o no quedó en el registro: %s", registro.String())
		}
	})

	t.Run("Hub sin contestar", func(t *testing.T) {
		hub := &hubFalso{retener: make(chan struct{})}
		in := aplazadorConAviso(t, retirada, hub, &reservasEnMemoria{}, &bytes.Buffer{})
		hecho := make(chan error, 1)
		go func() { hecho <- in.Aplazar(t.Context(), cuenta) }()
		select {
		case err := <-hecho:
			if !errors.Is(err, ErrAplazada) {
				t.Fatalf("Hub sin contestar: Aplazar = %v", err)
			}
		case <-time.After(time.Second):
			close(hub.retener)
			t.Fatal("Aplazar esperó al Hub")
		}
		close(hub.retener)
		in.avisando.Wait()
	})
}
