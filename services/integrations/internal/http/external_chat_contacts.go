// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"net/http"
	"net/mail"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

// Una página bajo demanda. Ni la libreta ni sus direcciones se persisten en Rooms.
type externalContact struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}
type externalContacts struct {
	Items []externalContact `json:"items"`
	Next  string            `json:"next_cursor,omitempty"`
}

func contactEmail(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 254 || strings.ContainsAny(raw, "?#&%\\/\r\n") {
		return ""
	}
	addr, err := mail.ParseAddress(raw)
	if err != nil || addr.Address != raw {
		return ""
	}
	return raw
}

func (p *externalContacts) add(id, name, email string) {
	name = strings.TrimSpace(name)
	email = contactEmail(email)
	if id == "" {
		id = email
	}
	if name == "" {
		name = email
	}
	if id != "" && name != "" {
		p.Items = append(p.Items, externalContact{ID: id, Name: name, Email: email})
	}
}

// El actor y el tenant salen de la sesión, el proveedor sale de la instancia.
func (h *Handlers) ExternalContacts(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "instance")
	cursor := r.URL.Query().Get("cursor")
	if _, err := uuid.Parse(id); err != nil || !externalValidCursor(cursor) {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	actor, _ := authn.FromContext(r.Context())
	if err := h.store.RequireExternalChatActor(r.Context(), id, actor.Subject); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	conn, _, err := h.oauthConnection(r.Context(), id, externalChatTemplate)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if conn.TemplateKey == tmplTeamsChat && !teamsServiceEnabled(conn.Config, teamsChatService) {
		httpx.Fail(w, r, httpx.ErrForbidden)
		return
	}
	page, err := listExternalContacts(r.Context(), conn.TemplateKey, h.egressRuntime(conn, log.From(r.Context())), cursor)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, page)
}

var slackUserID = expresion.Perezosa("^[UW][A-Z0-9]{2,31}$")

func listExternalContacts(ctx context.Context, key string, rt connector.Runtime, cursor string) (externalContacts, error) {
	p := externalContacts{Items: []externalContact{}}
	var err error
	switch key {
	case tmplSlackChat:
		err = p.slack(ctx, rt, cursor, nil)
	case tmplTeamsChat:
		err = p.teams(ctx, rt, cursor)
	case tmplGoogleConversations:
		err = p.google(ctx, rt, cursor)
	case tmplZoomRooms:
		err = p.zoom(ctx, rt, cursor)
	default:
		return p, httpx.ErrBadRequest
	}
	if p.Next == cursor {
		p.Next = ""
	}
	return p, err
}

// A bot or deactivated member can still have an existing DM. It can
// supply a label there without appearing as a new contact or sharing email.
func (p *externalContacts) slack(ctx context.Context, rt connector.Runtime, cursor string, labels map[string]string) error {
	var out struct {
		Members []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Bot     bool   `json:"is_bot"`
			Deleted bool   `json:"deleted"`
			Profile struct {
				Display string `json:"display_name"`
				Real    string `json:"real_name"`
				Email   string `json:"email"`
			} `json:"profile"`
		} `json:"members"`
		Meta cuentaschat.MetaSlack `json:"response_metadata"`
	}
	q := url.Values{"limit": {"100"}}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if err := roomsSlack(rt).Consultar(ctx, "users.list", q, &out); err != nil {
		return roomsProviderError(err)
	}
	for _, m := range out.Members {
		if !slackUserID.MatchString(m.ID) {
			continue
		}
		name := m.Profile.Display
		if name == "" {
			name = m.Profile.Real
		}
		if name == "" {
			name = m.Name
		}
		if labels != nil {
			labels[m.ID] = strings.TrimSpace(name)
		} else if !m.Bot && !m.Deleted {
			p.add(m.ID, name, m.Profile.Email)
		}
	}
	p.Next = out.Meta.Siguiente
	return nil
}

// La libreta de Teams es el directorio de la organización de quien ha
// consentido. Graph entrega el id de la persona que acepta POST /chats.
func (p *externalContacts) teams(ctx context.Context, rt connector.Runtime, cursor string) error {
	var out struct {
		Users []cuentaschat.UsuarioGraph `json:"value"`
		Next  string                     `json:"@odata.nextLink"` //nolint:tagliatelle // Graph
	}
	q := url.Values{"$select": {"id,displayName,mail,userPrincipalName"}, "$top": {"100"}}
	if cursor != "" {
		q.Set("$skiptoken", cursor)
	}
	if err := roomsGraph(rt).Pedir(ctx, http.MethodGet, "/users?"+q.Encode(), nil, &out); err != nil {
		return roomsProviderError(err)
	}
	for _, u := range out.Users {
		if _, err := uuid.Parse(u.ID); err != nil {
			continue
		}
		email := u.Correo
		if email == "" {
			email = u.UPN
		}
		p.add(u.ID, u.Nombre, email)
	}
	next, err := externalGraphNext(out.Next, "/v1.0/users")
	p.Next = next
	return err
}

func (p *externalContacts) google(ctx context.Context, rt connector.Runtime, cursor string) error {
	var out struct {
		People []struct {
			Names []struct {
				Display string `json:"displayName"` //nolint:tagliatelle // People API
			} `json:"names"`
			Addresses []struct {
				Value string `json:"value"`
			} `json:"emailAddresses"` //nolint:tagliatelle // People API
		} `json:"connections"`
		Next string `json:"nextPageToken"` //nolint:tagliatelle // People API
	}
	q := url.Values{"personFields": {"names,emailAddresses"}, "pageSize": {"100"}}
	if cursor != "" {
		q.Set("pageToken", cursor)
	}
	if err := roomsProviderJSON(ctx, rt, http.MethodGet, "https://people.googleapis.com/v1/people/me/connections?"+q.Encode(), nil, &out); err != nil {
		return err
	}
	for _, u := range out.People {
		name := ""
		if len(u.Names) > 0 {
			name = u.Names[0].Display
		}
		for _, a := range u.Addresses {
			p.add("", name, a.Value)
		}
	}
	p.Next = out.Next
	return nil
}

func (p *externalContacts) zoom(ctx context.Context, rt connector.Runtime, cursor string) error {
	var out struct {
		Contacts []struct {
			ID    string `json:"member_id"`
			First string `json:"first_name"`
			Last  string `json:"last_name"`
			Email string `json:"email"`
		} `json:"contacts"`
		Next string `json:"next_page_token"`
	}
	token, external := strings.CutPrefix(cursor, "external:")
	kind := "company"
	if external {
		kind = "external"
	}
	q := url.Values{"type": {kind}, "page_size": {"100"}}
	if token != "" {
		q.Set("next_page_token", token)
	}
	if err := zoomGET(ctx, rt, "contacts?"+q.Encode(), &out); err != nil {
		return roomsProviderError(err)
	}
	for _, u := range out.Contacts {
		p.add(u.ID, u.First+" "+u.Last, u.Email)
	}
	p.Next = out.Next
	if !external && out.Next == "" || external && out.Next != "" {
		p.Next = "external:" + out.Next
	}
	return nil
}

// Abre o recupera un directo, sin enviar un saludo automático.
func (h *Handlers) ExternalDirect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"contact_id"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	remote, err := openExternalDirect(r.Context(), conn, rt, req.ID)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, externalChannel{ID: remote, Kind: "direct", Name: req.ID, Capabilities: conversationCapabilities(conn, remote)})
}

func openTeamsDirect(ctx context.Context, rt connector.Runtime, self, id string) (string, error) {
	for _, user := range []string{self, id} {
		parsed, err := uuid.Parse(user)
		if err != nil || parsed.String() != user {
			return "", httpx.ErrBadRequest
		}
	}
	graph := roomsGraph(rt)
	if self == id {
		return teamsOwnChat(ctx, graph, self)
	}
	chat, err := graph.CrearChat(ctx, self, []string{id})
	if err != nil {
		return "", roomsProviderError(err)
	}
	return cuentaschat.RemotoChat(chat.ID), nil
}

func openExternalDirect(ctx context.Context, conn connector.Instance, rt connector.Runtime, id string) (string, error) {
	switch conn.TemplateKey {
	case tmplZoomRooms:
		if !zoomChatGranted(conn.Config) || !zoomContact(id) {
			return "", httpx.ErrBadRequest
		}
		return "contact/" + id, nil
	case tmplSlackChat:
		if !slackUserID.MatchString(id) {
			return "", httpx.ErrBadRequest
		}
		var out struct {
			Channel cuentaschat.CanalSlack `json:"channel"`
		}
		if err := roomsSlack(rt).Publicar(ctx, "conversations.open", map[string]string{"users": id}, &out); err != nil {
			return "", roomsProviderError(err)
		}
		if externalSlackID.MatchString(out.Channel.ID) && strings.HasPrefix(out.Channel.ID, "D") {
			return out.Channel.ID, nil
		}
	case tmplTeamsChat:
		return openTeamsDirect(ctx, rt, conn.Config["_external_user_id"], id)
	case tmplGoogleConversations:
		if id == "" || contactEmail(id) != id {
			return "", httpx.ErrBadRequest
		}
		space, err := roomsGoogleChat(rt).CrearConversacion(ctx, []string{"users/" + id})
		if err != nil {
			return "", roomsProviderError(err)
		}
		if roomsSpaceName.MatchString(space.Name) && space.SpaceType == "DIRECT_MESSAGE" {
			return space.Name, nil
		}
	default:
		return "", httpx.ErrBadRequest
	}
	return "", httpx.ErrUnavailable.WithCode("external_provider_response")
}
