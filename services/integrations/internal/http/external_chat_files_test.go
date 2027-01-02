// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

func TestAttachmentFormRejectsAmbiguousDestinationAndOversize(t *testing.T) {
	f := &multipart.Form{Value: map[string][]string{"remote_id": {"D123"}}, File: map[string][]*multipart.FileHeader{"file": {{Filename: "informe.pdf", Size: 250}}}}
	if _, _, err := externalFileForm(f); err != nil {
		t.Fatal(err)
	}
	f.Value["remote_id"] = []string{"D123", "C321"}
	if _, _, err := externalFileForm(f); err == nil {
		t.Fatal("two destinations")
	}
	f.Value["remote_id"] = []string{"D123"}
	f.File["file"][0].Size = maxExternalBytes + 1
	if _, _, err := externalFileForm(f); err == nil {
		t.Fatal("oversize file")
	}
}

func TestUploadOnlyToSelectedSlackConversation(t *testing.T) {
	calls := 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		calls++
		switch r.URL.Path {
		case "/api/files.getUploadURLExternal":
			return roomsTestResponse(http.StatusOK, `{"ok":true,"file_id":"F123","upload_url":"https://files.slack.com/upload/v1/test"}`), nil
		case "/upload/v1/test":
			b, err := io.ReadAll(r.Body)
			if err != nil || string(b) != "abc" || r.URL.Host != "files.slack.com" || r.Header.Get("Authorization") != "" {
				t.Fatal("unexpected upload")
			}
			return roomsTestResponse(http.StatusOK, "OK"), nil
		case "/api/files.completeUploadExternal":
			if err := r.ParseForm(); err != nil || r.Form.Get("channel_id") != "D123" || r.Form.Get("initial_comment") != "hello" || !strings.Contains(r.Form.Get("files"), "F123") {
				t.Fatal("wrong Slack destination")
			}
			return roomsTestResponse(http.StatusOK, `{"ok":true}`), nil
		default:
			return unexpectedChatRequest(t, r)
		}
	})
	c := connector.Instance{TemplateKey: tmplSlackChat, Config: map[string]string{}}
	files := []externalUpload{{name: "a.txt", content: cuentaschat.Fichero{Tamano: 3, Abrir: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("abc")), nil }}}}
	in := externalWrite{RemoteID: "D123", Text: "hello"}
	if _, err := sendExternalFiles(t.Context(), c, rt, in, files); err == nil || calls != 0 {
		t.Fatal("upload without consent")
	}
	c.Config["_slack_upload"] = "yes"
	out, err := sendExternalFiles(t.Context(), c, rt, in, files)
	if err != nil || !out.Owned || len(out.Files) != 1 || out.Files[0].Name != "a.txt" || calls != 3 {
		t.Fatal("incomplete upload", err)
	}
}

func TestExternalFileDTOOmitsProviderURLs(t *testing.T) {
	m := externalSlackMessage(slackMessage{Files: []cuentaschat.FicheroSlack{{ID: "F123", Name: "a.txt", URLDescarga: "private-location"}}}, "D123", "")
	encoded, err := json.Marshal(m)
	if err != nil || strings.Contains(string(encoded), "private-location") || !strings.Contains(string(encoded), "a.txt") {
		t.Fatal("unexpected file metadata")
	}
}
