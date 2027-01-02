// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/policy"
)

type zoomUploadBody struct {
	io.Reader
	io.Closer
}

// Compose a streaming multipart envelope. Uploads are staged without
// posting to the user's personal chat; the final post has one destination.
func zoomUpload(ctx context.Context, rt connector.Runtime, f externalUpload) (string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if _, err := writer.CreateFormFile("file", f.name); err != nil {
		return "", err
	}
	offset := buf.Len()
	if err := writer.Close(); err != nil {
		return "", err
	}
	body := cuentaschat.Fichero{Tipo: writer.FormDataContentType(), Tamano: f.content.Tamano + int64(buf.Len()), Abrir: func() (io.ReadCloser, error) {
		rc, err := f.content.Abrir()
		if err != nil {
			return nil, err
		}
		return zoomUploadBody{io.MultiReader(bytes.NewReader(buf.Bytes()[:offset]), rc, bytes.NewReader(buf.Bytes()[offset:])), rc}, nil
	}}
	var out struct {
		ID string `json:"id"`
	}
	const target = "https://file.zoom.us/v2/chat/users/me/files?postToPersonalChat=false"
	if err := cuentaschat.PedirJSON(ctx, rt.HTTP, http.MethodPost, target, body, &out, roomsProviderMax); err != nil {
		return "", err
	}
	if !zoomID.MatchString(out.ID) {
		return "", cuentaschat.ErrRespuesta
	}
	return out.ID, nil
}

func zoomFileBody(ctx context.Context, rt connector.Runtime, remote, message, file, thread string) (string, io.ReadCloser, error) {
	sec, id, _ := strings.Cut(file, ".")
	stamp, err := strconv.ParseInt(sec, 10, 64)
	if err != nil || stamp <= 0 || stamp > time.Now().Unix()+60 || !zoomID.MatchString(id) || thread != "" {
		return "", nil, cuentaschat.ErrEntrada
	}
	at := time.Unix(stamp, 0).UTC()
	q := url.Values{"from": {at.Add(-time.Second).Format(time.RFC3339)}, "to": {at.Add(time.Second).Format(time.RFC3339)}, "page_size": {"100"}}
	out, err := zoomRead(ctx, rt, remote, q)
	if err != nil {
		return "", nil, err
	}
	for _, e := range out.Items {
		if e.ID != message || e.Status == "Deleted" || e.Date.Unix() != stamp {
			continue
		}
		for _, f := range e.attachments() {
			if f.ID != id {
				continue
			}
			u, err := url.Parse(f.URL)
			if err != nil || u.Scheme != "https" || u.Host != "zoom.us" || u.User != nil || u.Fragment != "" || !strings.HasPrefix(u.Path, "/file/download/") || !zoomID.MatchString(strings.TrimPrefix(u.Path, "/file/download/")) {
				return "", nil, cuentaschat.ErrEntrada
			}
			body, err := downloadProviderFile(policy.SinCredencial(ctx), rt, f.URL)
			return f.Name, body, err
		}
	}
	return "", nil, cuentaschat.ErrEntrada
}
