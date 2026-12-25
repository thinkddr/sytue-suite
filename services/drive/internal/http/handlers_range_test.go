package drivehttp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/service"
)

// TestTodoContenidoVaPorTramos: lo compartido, lo de una unidad, un enlace y una versión
// anterior se bajan igual que lo propio. Sin tramos, un vídeo compartido no deja saltar
// de minuto y una descarga cortada empieza de cero.
func TestTodoContenidoVaPorTramos(t *testing.T) {
	id := uuid.New()
	f := domain.File{ID: id, Name: "v.mp4", ContentType: "video/mp4", SizeBytes: 10, Checksum: "abc"}
	nodo := func() service.PublicNode {
		return service.PublicNode{File: f, Body: io.NopCloser(strings.NewReader("0123456789"))}
	}
	svc := &fakeSvc{
		openFile: f, openBody: "0123456789", teamOpenFile: f, teamOpenBody: "0123456789",
		openVer: domain.FileVersion{ContentType: "video/mp4", SizeBytes: 10, Checksum: "abc"}, openVerBody: "0123456789",
		pubShare: domain.Share{FileID: &id}, pubTenant: "acme",
	}
	h := newHandlers(svc)
	for ruta, handler := range map[string]http.HandlerFunc{
		"compartido": h.SharedContent, "unidad": h.DownloadTeamDriveFile, "enlace": h.PublicEntry, "versión": h.DownloadFileVersion,
	} {
		svc.sharedNode, svc.pubNode = nodo(), nodo()
		req := mkReq(http.MethodGet, "/x", "", map[string]string{"id": id.String(), "fileID": id.String(), "version": "1", "token": "tok"})
		req.Header.Set("Range", "bytes=2-5")
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusPartialContent || rec.Body.String() != "2345" || rec.Header().Get("Content-Range") != "bytes 2-5/10" {
			t.Errorf("%s: %d %q %q", ruta, rec.Code, rec.Body.String(), rec.Header().Get("Content-Range"))
		}
		if rec.Header().Get("ETag") != `"abc"` || rec.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment;") {
			t.Errorf("%s: cabeceras %v", ruta, rec.Header())
		}
	}
}

// TestDownloadFileRange guarda lo que necesita un <video>/<audio> para buscar: un
// Range de un tramo contesta 206 con el trozo justo, y lo que no se sabe servir
// cae al 200 entero (nunca a un error).
func TestDownloadFileRange(t *testing.T) {
	const body = "0123456789"
	for _, tc := range []struct {
		name, rng, ifRange string
		code               int
		want, crange       string
	}{
		{"sin Range", "", "", 200, body, ""},
		{"tramo cerrado", "bytes=2-5", "", 206, "2345", "bytes 2-5/10"},
		{"hasta el final", "bytes=7-", "", 206, "789", "bytes 7-9/10"},
		{"sufijo", "bytes=-3", "", 206, "789", "bytes 7-9/10"},
		{"fin recortado", "bytes=8-99", "", 206, "89", "bytes 8-9/10"},
		{"fuera del fichero", "bytes=10-", "", 416, "", "bytes */10"},
		{"varios tramos", "bytes=0-1,4-5", "", 200, body, ""},
		{"sintaxis rara", "items=0-1", "", 200, body, ""},
		{"If-Range coincide", "bytes=0-0", `"abc"`, 206, "0", "bytes 0-0/10"},
		{"If-Range caducado", "bytes=0-0", `"otro"`, 200, body, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := uuid.New()
			h := newHandlers(&fakeSvc{
				openFile: domain.File{ID: id, Name: "v.mp4", ContentType: "video/mp4", SizeBytes: 10, Checksum: "abc"},
				openBody: body,
			})
			req := mkReq(http.MethodGet, "/x", "", map[string]string{"id": id.String()})
			if tc.rng != "" {
				req.Header.Set("Range", tc.rng)
			}
			if tc.ifRange != "" {
				req.Header.Set("If-Range", tc.ifRange)
			}
			rec := httptest.NewRecorder()
			h.DownloadFile(rec, req)
			if rec.Code != tc.code {
				t.Fatalf("código = %d, quiero %d", rec.Code, tc.code)
			}
			if rec.Body.String() != tc.want {
				t.Fatalf("cuerpo = %q, quiero %q", rec.Body.String(), tc.want)
			}
			if got := rec.Header().Get("Content-Range"); got != tc.crange {
				t.Fatalf("Content-Range = %q, quiero %q", got, tc.crange)
			}
			if rec.Header().Get("Accept-Ranges") != "bytes" {
				t.Fatal("falta Accept-Ranges: bytes")
			}
		})
	}
}
