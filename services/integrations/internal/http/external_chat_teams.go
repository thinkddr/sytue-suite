// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

// Graph may deny one team while allowing chats and other teams. Keep separate
// continuations. Only a team already present in joinedTeams can be queried.
const teamsPerPage = 5

type teamsPage struct {
	channels, chats bool
	after, token    string
}

func parseTeamsPage(cursor string) (teamsPage, error) {
	if cursor == "" {
		return teamsPage{channels: true, chats: true}, nil
	}
	kind, rest, ok := strings.Cut(cursor, ":")
	if !ok {
		return teamsPage{}, httpx.ErrBadRequest
	}
	if kind == "chats" {
		return teamsPage{chats: true, token: rest}, nil
	}
	p := teamsPage{channels: true, after: rest}
	if kind == "both" {
		p.chats = true
		p.after, p.token, ok = strings.Cut(rest, ":")
		if !ok {
			return teamsPage{}, httpx.ErrBadRequest
		}
	} else if kind != "teams" {
		return teamsPage{}, httpx.ErrBadRequest
	}
	if p.after != "" {
		if id, err := uuid.Parse(p.after); err != nil || id.String() != p.after {
			return teamsPage{}, httpx.ErrBadRequest
		}
	}
	return p, nil
}

func (p teamsPage) cursor() string {
	switch {
	case p.channels && p.chats:
		return "both:" + p.after + ":" + p.token
	case p.chats:
		return "chats:" + p.token
	case p.channels:
		return "teams:" + p.after
	default:
		return ""
	}
}

func teamsPermissionDenied(err error) bool {
	provider, ok := errors.AsType[*httpx.Error](err)
	return ok && provider.Code == "rooms_provider_permission"
}

func externalTeamsChannels(ctx context.Context, rt connector.Runtime, self, cursor string) (externalChannelPage, error) {
	page := externalChannelPage{Items: []externalChannel{}}
	work, err := parseTeamsPage(cursor)
	if err != nil {
		return page, err
	}
	g := roomsGraph(rt)
	var chatErr, channelErr error
	if work.chats {
		chats, next, e := g.PaginaChats(ctx, work.token)
		if e != nil {
			chatErr = roomsProviderError(e)
			if teamsPermissionDenied(chatErr) {
				work.chats = false
			}
			if cuentaschat.Estado(e) == http.StatusTooManyRequests {
				return page, chatErr
			}
		} else if err := work.appendChats(&page, chats, next, self); err != nil {
			return page, err
		}
	}
	if work.channels {
		channelErr = work.readChannels(ctx, rt, &page)
	}
	if len(page.Items) == 0 {
		if chatErr != nil {
			return page, chatErr
		}
		if channelErr != nil && !work.chats {
			return page, channelErr
		}
	}
	page.NextCursor = work.cursor()
	if !externalValidCursor(page.NextCursor) {
		return page, httpx.ErrUnavailable.WithCode("external_provider_response")
	}
	return page, nil
}

func (p *teamsPage) appendChats(page *externalChannelPage, chats []cuentaschat.ChatGraph, next, self string) error {
	token, err := externalGraphNext(next, "/v1.0/me/chats")
	if err != nil {
		return err
	}
	if token != "" && token == p.token {
		return httpx.ErrUnavailable.WithCode("external_provider_response")
	}
	p.token, p.chats = token, token != ""
	for _, chat := range chats {
		if !externalTeamsChatID(chat.ID) {
			continue
		}
		page.Items = append(page.Items, externalChannel{ID: cuentaschat.RemotoChat(chat.ID), Name: teamsChatName(chat, self), Kind: "direct"})
	}
	return nil
}

func teamsChatName(chat cuentaschat.ChatGraph, self string) string {
	if name := strings.TrimSpace(chat.Tema); name != "" {
		return name
	}
	var names []string
	for _, m := range chat.Miembros {
		if self != "" && strings.EqualFold(m.Usuario, self) && len(chat.Miembros) > 1 {
			continue
		}
		name := strings.TrimSpace(m.Nombre)
		if name == "" {
			name = contactEmail(m.Correo)
		}
		if name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return chat.ID
	}
	return strings.Join(names, ", ")
}

func (p *teamsPage) readChannels(ctx context.Context, rt connector.Runtime, page *externalChannelPage) error {
	teams, err := joinedTeams(ctx, rt)
	if err != nil {
		if teamsPermissionDenied(err) {
			p.channels = false
		}
		return err
	}
	for n := range teams {
		teams[n].ID = strings.ToLower(teams[n].ID)
	}
	slices.SortFunc(teams, func(a, b graphRoom) int { return strings.Compare(a.ID, b.ID) })
	n := 0
	var denied error
	for _, team := range teams {
		if team.ID <= p.after {
			continue
		}
		id, err := uuid.Parse(team.ID)
		if err != nil || id.String() != team.ID {
			continue
		}
		if n == teamsPerPage {
			return nil
		}
		n++
		items, err := teamChannels(ctx, rt, team.ID)
		if err != nil {
			if !teamsPermissionDenied(err) {
				return err
			}
			denied = err
		}
		p.after = team.ID
		for _, item := range items {
			remote := team.ID + "/" + item.ID
			if validRoomsTeamsID(remote) {
				page.Items = append(page.Items, externalChannel{ID: remote, Name: team.Name + " / " + item.Name, Kind: "channel"})
			}
		}
	}
	p.channels = false
	return denied
}

// Never POST the same member twice or guess a self-chat ID. A summary with
// incomplete membership must not redirect private notes to a different person.
func teamsOwnChat(ctx context.Context, g *cuentaschat.Graph, self string) (string, error) {
	token := ""
	for range cuentaschat.MaxPaginas {
		chats, next, err := g.PaginaChats(ctx, token)
		if err != nil {
			return "", roomsProviderError(err)
		}
		for _, chat := range chats {
			if chat.Tipo != "oneOnOne" || !externalTeamsChatID(chat.ID) || len(chat.Miembros) != 1 || !strings.EqualFold(chat.Miembros[0].Usuario, self) {
				continue
			}
			remote := cuentaschat.RemotoChat(chat.ID)
			members, err := g.MiembrosDe(ctx, remote)
			if err != nil {
				return "", roomsProviderError(err)
			}
			if len(members) == 1 && strings.EqualFold(members[0].Usuario, self) {
				return remote, nil
			}
		}
		prev := token
		token, err = externalGraphNext(next, "/v1.0/me/chats")
		if err != nil {
			return "", err
		}
		if token == "" || token == prev {
			break
		}
	}
	return "", httpx.ErrNotFound
}

// Las comprobaciones de los identificadores, la ruta de los mensajes y el mensaje de
// Graph viven en el núcleo (`apps/nucleo/cuentas/chat`, RO-01), que también usa Sytue
// Office: aquí solo se traduce su error de entrada al de la pasarela.
func externalTeamsChatID(id string) bool { return cuentaschat.IDChatTeamsValido(id) }

func externalTeamsPath(remote, thread string) (string, error) {
	path, err := cuentaschat.RutaMensajesTeams(remote, thread)
	if err != nil {
		return "", httpx.ErrBadRequest
	}
	return path, nil
}

func externalTeamsMessageID(id string) bool { return cuentaschat.IDMensajeTeamsValido(id) }

type teamsExternalMessage = cuentaschat.MensajeGraph

func externalTeamsMessageDTO(msg teamsExternalMessage, remote, self string) externalMessage {
	out := externalMessage{ID: msg.ID, RemoteID: remote, AuthorID: msg.From.User.ID, AuthorName: msg.From.User.Name, Text: msg.Texto(), CreatedAt: msg.Created, Edited: msg.Edited != nil, ThreadID: msg.ReplyTo, Owned: self != "" && msg.From.User.ID == self}
	for _, item := range msg.Attachments {
		if item.Referencia() {
			out.addFile(item.ID, item.Nombre)
		}
	}
	return out
}

func externalTeamsMessages(ctx context.Context, conn connector.Instance, rt connector.Runtime, remote, cursor, thread string) (externalMessagePage, error) {
	path, err := externalTeamsPath(remote, thread)
	if err != nil {
		return externalMessagePage{}, err
	}
	if !strings.HasPrefix(remote, "chat/") && !teamsServiceEnabled(conn.Config, teamsChannelService) {
		return externalMessagePage{Items: []externalMessage{}}, nil
	}
	msgs, next, err := roomsGraph(rt).PaginaMensajes(ctx, remote, thread, cursor, externalGraphPage)
	if err != nil {
		return externalMessagePage{}, roomsProviderError(err)
	}
	page := externalMessagePage{Items: []externalMessage{}}
	for _, msg := range msgs {
		if msg.Deleted == nil {
			page.Items = append(page.Items, externalTeamsMessageDTO(msg, remote, conn.Config["_external_user_id"]))
		}
	}
	page.NextCursor, err = externalGraphNext(next, "/v1.0"+path)
	return page, err
}

func externalTeamsSend(ctx context.Context, conn connector.Instance, rt connector.Runtime, in externalWrite) (externalMessage, error) {
	if _, err := externalTeamsPath(in.RemoteID, in.ThreadID); err != nil {
		return externalMessage{}, err
	}
	out, err := roomsGraph(rt).Enviar(ctx, in.RemoteID, in.ThreadID, in.Text)
	if err != nil {
		return externalMessage{}, roomsProviderError(err)
	}
	return externalTeamsMessageDTO(out, in.RemoteID, conn.Config["_external_user_id"]), nil
}

func externalTeamsAction(ctx context.Context, conn connector.Instance, rt connector.Runtime, in externalAction) error {
	if !strings.HasPrefix(in.RemoteID, "chat/") || !externalTeamsMessageID(in.MessageID) {
		return httpx.ErrBadRequest
	}
	if _, err := externalTeamsPath(in.RemoteID, ""); err != nil {
		return err
	}
	if in.Action == "delete" {
		self := conn.Config["_external_user_id"]
		if _, err := uuid.Parse(self); err != nil {
			return httpx.ErrForbidden
		}
		return roomsProviderError(roomsGraph(rt).Borrar(ctx, self, in.RemoteID, in.MessageID))
	}
	return roomsProviderError(roomsGraph(rt).Editar(ctx, in.RemoteID, in.MessageID, in.Text))
}
