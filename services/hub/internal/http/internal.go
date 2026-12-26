// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hubhttp

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/hub/internal/domain"
)

// ---------------------------------------------------------------------------
// Endpoint INTERNO service-to-service: POST /internal/notifications
//
// Los servicios de la suite (Mail, Drive, Calendar, Rooms) lo llaman para emitir
// avisos unificados sin pasar por un JWT de usuario (los procesos en segundo plano
// —entrega SMTP, vencimiento de recordatorios— no tienen sesión).
//
// Autenticación: secreto compartido (Authorization: Bearer <HUB_INTERNAL_SECRET>),
// comparado en tiempo constante (subtle). El tenant y el subject viajan en el payload
// JSON; el tenant se inyecta en el contexto para aislamiento RLS.
// ---------------------------------------------------------------------------

type internalNotificationRequest struct {
	Tenant  string            `json:"tenant"`
	Subject string            `json:"subject"`
	Source  string            `json:"source"`
	Type    string            `json:"type"`
	Level   string            `json:"level"`
	Title   string            `json:"title"`
	Body    string            `json:"body"`
	URL     string            `json:"url"`
	Params  map[string]string `json:"params"`
}

// internalAuth valida el secreto compartido para las rutas /internal/*.
//
// Y antes, que la llamada venga de DENTRO. El Ingress de hub.sytue.eu publica «/»
// entero, así que esto se podía pedir desde internet (medido el 2026-09-24: un POST
// sin secreto contestaba 401 «Invalid internal secret», no 404), y ningún chart da
// HUB_INTERNAL_SECRET: los dos extremos caen al valor de desarrollo que está en el
// código. Cualquiera podía dejar un aviso con su enlace en la campana de cualquiera.
// Traefik es quien pone X-Forwarded-For y los servicios llaman al Service sin pasar
// por él: es la misma frontera que ya usa httpx.HealthHandler para la versión.
func (h *Handlers) internalAuth(next http.Handler) http.Handler {
	return httpx.SoloDesdeDentro(h.cfg.InternalSecret)(next)
}

// CreateInternalNotification atiende POST /internal/notifications.
func (h *Handlers) CreateInternalNotification(w http.ResponseWriter, r *http.Request) {
	var req internalNotificationRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}

	req.Tenant = strings.TrimSpace(req.Tenant)
	req.Subject = strings.TrimSpace(req.Subject)
	if req.Tenant == "" || req.Subject == "" {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("tenant and subject are required"))
		return
	}
	if hubnotify.SoloParaLaSenal(req.Subject) {
		httpx.Fail(w, r, errSoloLaSenal)
		return
	}

	t, err := tenancy.New(req.Tenant)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("invalid tenant slug"))
		return
	}
	tctx := tenancy.Into(r.Context(), t)

	n, err := h.notify.Create(tctx, domain.NewNotification{
		Subject: req.Subject,
		Source:  domain.Source(req.Source),
		Type:    req.Type,
		Level:   domain.NotificationLevel(req.Level),
		Title:   req.Title,
		Body:    req.Body,
		URL:     req.URL,
		Params:  req.Params,
	})
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.JSON(w, r, http.StatusCreated, n)
}

type internalHistoricRequest struct {
	internalNotificationRequest
	Key       string    `json:"key"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateInternalHistoricNotification atiende POST /internal/notifications/historic:
// un aviso RECONSTRUIDO de algo que pasó antes de que existiera el registro de avisos.
// Solo lo llama el comando de mantenimiento `avisos-historicos` de cada servicio, con
// la misma verja que las demás rutas internas. Lo que puede dejar es más estrecho que
// lo de /internal/notifications —ya leído, sin tiempo real, fechado antes del registro
// en vivo (notify.Service.CreateHistorico)—, así que la ruta no abre nada nuevo.
// Contesta 200 con {"result": …} en todos los casos que no son un error: para quien
// reconstruye, «ya estaba» o «lo tiene silenciado» son el recuento, no un fallo.
func (h *Handlers) CreateInternalHistoricNotification(w http.ResponseWriter, r *http.Request) {
	var req internalHistoricRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	t, err := tenancy.New(strings.TrimSpace(req.Tenant))
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("invalid tenant slug"))
		return
	}
	if hubnotify.SoloParaLaSenal(strings.TrimSpace(req.Subject)) {
		httpx.Fail(w, r, errSoloLaSenal)
		return
	}
	resultado, err := h.notify.CreateHistorico(tenancy.Into(r.Context(), t), domain.NewHistorico{
		Subject: req.Subject,
		Source:  domain.Source(req.Source),
		Type:    req.Type,
		Level:   domain.NotificationLevel(req.Level),
		Title:   req.Title,
		Body:    req.Body,
		URL:     req.URL,
		Params:  req.Params,
		Clave:   req.Key,
		Fecha:   req.CreatedAt,
	})
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]string{"result": resultado})
}

// errSoloLaSenal: un destinatario ALaPersona o colectivo en un aviso o en un evento que
// no es la señal. Un aviso a «organizacion:*» se guardaría para un buzón que no lee
// nadie, y en vivo le llegaría a toda la organización.
var errSoloLaSenal = httpx.ErrBadRequest.WithMessage("persona:, grupo:, rol: and organizacion:* are only for the datos signal")

type internalEventRequest struct {
	Tenant  string          `json:"tenant"`
	Subject string          `json:"subject"`
	Event   string          `json:"event"`
	Data    json.RawMessage `json:"data"`
}

// eventosDeEstado son los nombres que acepta /internal/events. Lista cerrada: el
// nombre sale tal cual como `event:` del flujo, y `notification` o `ready` en
// manos de un emisor se harían pasar por lo que no son.
var eventosDeEstado = map[string]bool{hubnotify.EventoAvatar: true, hubnotify.EventoDatos: true}

// datosDeCambio deja la señal de cambios (hubnotify.EventoDatos) en {"producto"} con
// un producto de la lista cerrada, y nada más: lo que un emisor añadiera —un título,
// un id— saldría por el flujo a todas las pantallas de la persona.
func datosDeCambio(crudo json.RawMessage) (json.RawMessage, bool) {
	var d hubnotify.DatosCambio
	if json.Unmarshal(crudo, &d) != nil || !hubnotify.ProductoDeDatos(d.Producto) {
		return nil, false
	}
	b, err := json.Marshal(hubnotify.DatosCambio{Producto: d.Producto})
	return b, err == nil
}

// CreateInternalEvent atiende POST /internal/events: un evento de ESTADO para las
// pantallas abiertas de una persona (hubnotify.Evento). No se guarda ni sale en la
// campana; 202 porque no queda nada que devolver.
func (h *Handlers) CreateInternalEvent(w http.ResponseWriter, r *http.Request) {
	var req internalEventRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	req.Subject = strings.TrimSpace(req.Subject)
	t, err := tenancy.New(strings.TrimSpace(req.Tenant))
	if err != nil || req.Subject == "" || !eventosDeEstado[req.Event] {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("tenant, subject and a known event are required"))
		return
	}
	// Un destinatario de todas sus organizaciones (hubnotify.ALaPersona) o colectivo (un
	// grupo, un rol, toda la organización) solo para la señal: un avatar es de la
	// organización en la que se cambió y de nadie más. Vacío («grupo:») no es de nadie.
	if hubnotify.SoloParaLaSenal(req.Subject) && (req.Event != hubnotify.EventoDatos ||
		slices.Contains([]string{hubnotify.ALaPersona(""), hubnotify.AlGrupo(""), hubnotify.AlRol("")}, req.Subject)) {
		httpx.Fail(w, r, errSoloLaSenal)
		return
	}
	if len(req.Data) == 0 {
		req.Data = json.RawMessage("{}")
	}
	producto := ""
	if req.Event == hubnotify.EventoDatos {
		datos, ok := datosDeCambio(req.Data)
		if !ok {
			httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("datos needs a known producto"))
			return
		}
		req.Data = datos
		var d hubnotify.DatosCambio
		_ = json.Unmarshal(datos, &d)
		producto = d.Producto
	}
	if err := h.notify.PublishEvent(r.Context(), t.Slug, req.Subject, req.Event, req.Data); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	// Y con la app cerrada, el despertar de iOS (internal/despertar): la recibe UNA
	// réplica, la que atiende esta petición, y no el relay de todas. No espera a Apple.
	if producto != "" && h.despertar != nil {
		h.despertar.Cambio(r.Context(), t.Slug, req.Subject, producto)
	}
	w.WriteHeader(http.StatusAccepted)
}

// OlvidarBuzonInterno atiende POST /internal/notifications/forget {address}: Sytue ID
// ha retirado esa dirección, y sus avisos se borran en todas las organizaciones para
// que quien la reciba después no los herede (ADR 0053). 204 aunque no hubiera ninguno.
func (h *Handlers) OlvidarBuzonInterno(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address string `json:"address"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if !strings.Contains(req.Address, "@") {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("address is required"))
		return
	}
	if _, err := h.store.OlvidarBuzon(r.Context(), hubnotify.PorCorreo(req.Address)); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.NoContent(w)
}

// RetirarAvisosDeCorreo atiende POST /internal/notifications/mail-retired {tenant,
// subject, at}: Mail ha retirado la copia antigua del correo de esa persona
// (hubnotify.EventoCorreoRetirado) y se borran sus avisos con remitente y asunto hasta la
// fecha del evento. 204 aunque no hubiera ninguno: el evento puede repetirse.
func (h *Handlers) RetirarAvisosDeCorreo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tenant  string    `json:"tenant"`
		Subject string    `json:"subject"`
		At      time.Time `json:"at"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	t, err := tenancy.New(strings.TrimSpace(req.Tenant))
	if err != nil || strings.TrimSpace(req.Subject) == "" || req.At.IsZero() {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("tenant, subject and at are required"))
		return
	}
	n, err := h.store.RetirarAvisosDeCorreo(tenancy.Into(r.Context(), t), req.Subject, req.At)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	log.From(r.Context()).Info("avisos de correo retirados", "tenant", t.Slug, "count", n)
	httpx.NoContent(w)
}
