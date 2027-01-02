// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/policy"
)

const (
	maxExternalFiles     = 5
	maxExternalBytes     = 20 << 20
	maxExternalFormBytes = maxExternalBytes + (256 << 10) // Campos de texto y delimitadores multipart.
)

// One explicit send, only to the selected personal provider account. Neither
// file bytes nor upload URLs are stored in the native Rooms channel or Drive.
func (h *Handlers) ExternalChatUpload(w http.ResponseWriter, r *http.Request) {
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if r.ContentLength > maxExternalFormBytes {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxExternalFormBytes)
	//nolint:gosec // G120: http.MaxBytesReader acota el cuerpo incluso sin Content-Length.
	if err := r.ParseMultipartForm(maxExternalFormBytes); err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	in, files, err := externalFileForm(r.MultipartForm)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	out, err := sendExternalFiles(r.Context(), conn, rt, in, files)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusCreated, out)
}

type externalFile struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

func (m *externalMessage) addFile(id, name string) {
	name = strings.TrimSpace(name)
	if name != "" && len(name) <= 512 && len(id) <= 768 && strings.IndexFunc(name, unicode.IsControl) < 0 {
		m.Files = append(m.Files, externalFile{ID: id, Name: name})
	}
}

type externalUpload struct {
	name    string
	content cuentaschat.Fichero
}

func externalFileForm(form *multipart.Form) (externalWrite, []externalUpload, error) {
	files := form.File["file"]
	var in externalWrite
	if len(files) < 1 || len(files) > maxExternalFiles || len(form.File) != 1 {
		return in, nil, httpx.ErrBadRequest
	}
	for k, values := range form.Value {
		if len(values) != 1 || !utf8.ValidString(values[0]) {
			return in, nil, httpx.ErrBadRequest
		}
		switch k {
		case "text":
			in.Text = values[0]
		case "remote_id":
			in.RemoteID = values[0]
		case "thread_id":
			in.ThreadID = values[0]
		default:
			return in, nil, httpx.ErrBadRequest
		}
	}
	if in.RemoteID == "" || len(in.RemoteID) > 768 || len(in.ThreadID) > 768 || utf8.RuneCountInString(in.Text) > 40000 {
		return in, nil, httpx.ErrBadRequest
	}
	var total int64
	out := make([]externalUpload, 0, len(files))
	for _, f := range files {
		name := strings.TrimSpace(f.Filename)
		if !validExternalUploadName(name) || f.Size <= 0 || f.Size > maxExternalBytes-total {
			return in, nil, httpx.ErrBadRequest
		}
		total += f.Size
		out = append(out, externalUpload{name: name, content: cuentaschat.Fichero{Tamano: f.Size, Tipo: "application/octet-stream", Abrir: func() (io.ReadCloser, error) { return f.Open() }}})
	}
	return in, out, nil
}

func validExternalUploadName(name string) bool {
	return name != "" && name != "." && name != ".." && len(name) <= 255 &&
		utf8.ValidString(name) && !strings.ContainsAny(name, "/\\") && strings.IndexFunc(name, unicode.IsControl) < 0
}

func sendExternalFiles(ctx context.Context, conn connector.Instance, rt connector.Runtime, in externalWrite, files []externalUpload) (externalMessage, error) {
	if len(files) == 0 || len(files) > maxExternalFiles {
		return externalMessage{}, httpx.ErrBadRequest
	}
	if !conversationCapabilities(conn, in.RemoteID)["attachments"] {
		return externalMessage{}, httpx.ErrForbidden.WithCode("external_reconnect_required")
	}
	var out externalMessage
	var err error
	switch conn.TemplateKey {
	case tmplZoomRooms:
		out, err = zoomSend(ctx, conn, rt, in, files)
	case tmplSlackChat:
		out, err = sendSlackFiles(ctx, rt, in, files)
	case tmplGoogleConversations:
		out, err = sendGoogleFiles(ctx, rt, in, files)
	case tmplTeamsChat:
		out, err = sendTeamsFiles(ctx, conn, rt, in, files)
	default:
		return out, httpx.ErrBadRequest
	}
	if err != nil {
		return externalMessage{}, roomsProviderError(err)
	}
	out.Owned = true
	out.AuthorID = conn.Config["_external_user_id"]
	out.RemoteID, out.Text, out.ThreadID = in.RemoteID, in.Text, in.ThreadID
	if out.CreatedAt.IsZero() {
		out.CreatedAt = time.Now().UTC()
	}
	if len(out.Files) == 0 {
		for _, file := range files {
			out.Files = append(out.Files, externalFile{Name: file.name})
		}
	}
	return out, nil
}

// Slack's one-use upload URL must not receive the user's Web API bearer.
type slackUploadTransport struct{ client *http.Client }

func (t slackUploadTransport) Do(req *http.Request) (*http.Response, error) {
	u := req.URL
	if u.Scheme != "https" || u.Host != "files.slack.com" || u.User != nil || !strings.HasPrefix(u.Path, "/upload/v1/") || strings.Contains(u.Path, "..") || u.Fragment != "" {
		return nil, cuentaschat.ErrEntrada
	}
	client := *t.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client.Do(req.WithContext(policy.SinCredencial(req.Context())))
}

func sendSlackFiles(ctx context.Context, rt connector.Runtime, in externalWrite, files []externalUpload) (externalMessage, error) {
	if !externalSlackID.MatchString(in.RemoteID) || in.ThreadID != "" && !externalSlackTS.MatchString(in.ThreadID) {
		return externalMessage{}, cuentaschat.ErrEntrada
	}
	batch := make([]cuentaschat.ArchivoSlack, len(files))
	for i, f := range files {
		batch[i] = cuentaschat.ArchivoSlack{Nombre: f.name, Fichero: f.content}
	}
	ids, err := roomsSlack(rt).CompartirFicheros(ctx, in.RemoteID, in.ThreadID, in.Text, batch, slackUploadTransport{rt.HTTP})
	if err != nil {
		return externalMessage{}, err
	}
	// Slack assigns the message timestamp asynchronously. Until history returns
	// it, this local receipt is neither editable nor a valid thread root.
	return externalMessage{ID: "upload-" + ids[0]}, nil
}

func sendGoogleFiles(ctx context.Context, rt connector.Runtime, in externalWrite, files []externalUpload) (externalMessage, error) {
	if _, _, err := cuentaschat.EnvioGoogle(in.RemoteID, in.ThreadID, in.Text); err != nil {
		return externalMessage{}, err
	}
	g := roomsGoogleChat(rt)
	refs := make([]cuentaschat.RefAdjuntoGoogle, 0, len(files))
	for _, f := range files {
		ref, err := g.Subir(ctx, in.RemoteID, f.name, f.content)
		if err != nil {
			return externalMessage{}, err
		}
		refs = append(refs, ref)
	}
	m, err := g.EnviarConAdjuntos(ctx, in.RemoteID, in.ThreadID, in.Text, refs)
	if err != nil {
		return externalMessage{}, err
	}
	if !cuentaschat.NombreMensaje.MatchString(m.Name) || !strings.HasPrefix(m.Name, in.RemoteID+"/messages/") {
		return externalMessage{}, cuentaschat.ErrRespuesta
	}
	return externalGoogleMessageDTO(m, in.RemoteID, ""), nil
}

// A channel uses its own files folder and its existing membership. A chat
// uses the sender's OneDrive with read access for the current participants.
func teamsUploadTarget(ctx context.Context, g *cuentaschat.Graph, remote, self string) (string, []string, error) {
	if id, ok := cuentaschat.EsChat(remote); ok {
		chat, err := g.Chat(ctx, id)
		if err != nil {
			return "", nil, err
		}
		if chat.ID != id || len(chat.Miembros) == 0 || len(chat.Miembros) > 25 {
			return "", nil, cuentaschat.ErrRespuesta
		}
		var others []string
		member := false
		for _, m := range chat.Miembros {
			if _, err := uuid.Parse(m.Usuario); err != nil {
				return "", nil, cuentaschat.ErrRespuesta
			}
			if m.Usuario == self {
				member = true
				continue
			}
			others = append(others, m.Usuario)
		}
		if !member {
			return "", nil, cuentaschat.ErrRespuesta
		}
		return "", others, nil
	}
	messages, err := cuentaschat.RutaMensajesTeams(remote, "")
	if err != nil {
		return "", nil, err
	}
	var folder struct {
		ID     string `json:"id"`
		Parent struct {
			Drive string `json:"driveId"` //nolint:tagliatelle // contrato de Microsoft Graph
		} `json:"parentReference"` //nolint:tagliatelle // contrato de Microsoft Graph
	}
	if err := g.Pedir(ctx, http.MethodGet, strings.TrimSuffix(messages, "/messages")+"/filesFolder", nil, &folder); err != nil {
		return "", nil, err
	}
	for _, part := range []string{folder.ID, folder.Parent.Drive} {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, "/\\?#\x00\r\n") {
			return "", nil, cuentaschat.ErrRespuesta
		}
	}
	return "/drives/" + url.PathEscape(folder.Parent.Drive) + "/items/" + url.PathEscape(folder.ID), nil, nil
}

func sendTeamsFiles(ctx context.Context, conn connector.Instance, rt connector.Runtime, in externalWrite, files []externalUpload) (externalMessage, error) {
	if _, err := cuentaschat.RutaMensajesTeams(in.RemoteID, in.ThreadID); err != nil {
		return externalMessage{}, err
	}
	g := roomsGraph(rt)
	self := conn.Config["_external_user_id"]
	folder, others, err := teamsUploadTarget(ctx, g, in.RemoteID, self)
	if err != nil {
		return externalMessage{}, err
	}
	uploaded := make([]cuentaschat.ElementoDrive, 0, len(files))
	for _, f := range files {
		var item cuentaschat.ElementoDrive
		if folder == "" {
			item, err = g.SubirOneDrive(ctx, f.name, f.content)
		} else {
			item, err = g.SubirCarpetaTeams(ctx, folder, f.name, f.content)
		}
		if err != nil {
			return externalMessage{}, err
		}
		uploaded = append(uploaded, item)
	}
	for _, item := range uploaded {
		if len(others) > 0 {
			if err := g.Compartir(ctx, item.ID, others); err != nil {
				return externalMessage{}, err
			}
		}
	}
	m, err := g.EnviarConAdjuntos(ctx, in.RemoteID, in.ThreadID, in.Text, uploaded)
	if err != nil {
		return externalMessage{}, err
	}
	if !externalTeamsMessageID(m.ID) {
		return externalMessage{}, cuentaschat.ErrRespuesta
	}
	return externalTeamsMessageDTO(m, in.RemoteID, self), nil
}
