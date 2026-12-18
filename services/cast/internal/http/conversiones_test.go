// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package casthttp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/service"
)

// Los errores de las conversiones son contrato con la web y con las nativas:
// cada uno con su código HTTP y su `code`.
func TestTraducirLosErroresDeConvertir(t *testing.T) {
	casos := []struct {
		nombre string
		err    error
		status int
		code   string
	}{
		{"formato desconocido", domain.ErrFormatoDesconocido, http.StatusBadRequest, "invalid_format"},
		{"formato que no pasa el CHECK", fmt.Errorf("%w: %w", domain.ErrFormatoDesconocido, domain.ErrEntradaInvalida), http.StatusBadRequest, "invalid_format"},
		{"vídeo sin terminar", domain.ErrVideoNoListo, http.StatusConflict, "video_not_ready"},
		{"solo audio sin sonido", domain.ErrSinAudio, http.StatusUnprocessableEntity, "no_audio"},
		{"borrar la que se cuece", domain.ErrConversionEnCurso, http.StatusConflict, "conversion_running"},
		{"sin cuota", &domain.SinCuota{Disponibles: 0}, http.StatusInsufficientStorage, "quota_exceeded"},
		{"fuente en la bóveda", fmt.Errorf("cast: encolar: %w", &pgconn.PgError{Code: "PST01"}), http.StatusConflict, "private_storage_frozen"},
		{"sin permiso de descarga", domain.ErrProhibido, http.StatusForbidden, "forbidden"},
		{"no lo ve", domain.ErrNoExiste, http.StatusNotFound, "not_found"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var e *httpx.Error
			if !errors.As(traducir(c.err), &e) {
				t.Fatalf("traducir(%v) no es un httpx.Error", c.err)
			}
			if e.Status != c.status || e.Code != c.code {
				t.Fatalf("traducir(%v) = %d %q; quiero %d %q", c.err, e.Status, e.Code, c.status, c.code)
			}
		})
	}
	var e *httpx.Error
	_ = errors.As(traducir(&domain.SinCuota{Disponibles: 0}), &e)
	if d, ok := e.Details.(map[string]any); !ok || d["available_bytes"] != int64(0) {
		t.Fatalf("la cuota dice cuánto queda: %v", e.Details)
	}
}

// El cable de GET /videos/{id}/conversions, clave a clave: la web y la app nativa
// lo leen tal cual.
func TestConversionesEnElCable(t *testing.T) {
	hora := time.Date(2026, 12, 6, 17, 0, 0, 0, time.FixedZone("CET", 3600))
	c := service.Conversiones{
		Formatos:          domain.Formatos(),
		OriginalExtension: ".mov", OriginalNombre: "MOV",
		Items: []service.ItemDeConversion{
			{Conversion: domain.Conversion{Format: "mp4", Status: domain.ConversionLista, Bytes: 123456, UpdatedAt: hora}, DownloadURL: "/media/x/t/conversions/mp4.mp4"},
			{Conversion: domain.Conversion{Format: "mp3", Status: domain.ConversionPendiente, UpdatedAt: hora}},
		},
		HasAudio: true,
	}
	b, err := json.Marshal(conversionesDTOde(c))
	if err != nil {
		t.Fatal(err)
	}
	quiere := `{"formats":[` +
		`{"format":"mp4","extension":".mp4","name":"MP4","audio_only":false,"remux":false,"max_seconds":0},` +
		`{"format":"webm","extension":".webm","name":"WebM","audio_only":false,"remux":false,"max_seconds":0},` +
		`{"format":"mov","extension":".mov","name":"MOV","audio_only":false,"remux":false,"max_seconds":0},` +
		`{"format":"mkv","extension":".mkv","name":"MKV","audio_only":false,"remux":true,"max_seconds":0},` +
		`{"format":"gif","extension":".gif","name":"GIF","audio_only":false,"remux":false,"max_seconds":60},` +
		`{"format":"mp3","extension":".mp3","name":"MP3","audio_only":true,"remux":false,"max_seconds":0},` +
		`{"format":"m4a","extension":".m4a","name":"M4A","audio_only":true,"remux":false,"max_seconds":0},` +
		`{"format":"opus","extension":".opus","name":"Opus","audio_only":true,"remux":false,"max_seconds":0}],` +
		`"original":{"extension":".mov","name":"MOV"},` +
		`"items":[` +
		`{"format":"mp4","status":"ready","bytes":123456,"failure":"","updated_at":"2026-12-06T16:00:00Z","download_url":"/media/x/t/conversions/mp4.mp4"},` +
		`{"format":"mp3","status":"pending","bytes":0,"failure":"","updated_at":"2026-12-06T16:00:00Z"}],` +
		`"has_audio":true}`
	if string(b) != quiere {
		t.Fatalf("cable:\n%s\nquiero:\n%s", b, quiere)
	}
	// Sin nada: listas vacías, no null, y el original sin formato.
	b, _ = json.Marshal(conversionesDTOde(service.Conversiones{}))
	if got := string(b); got != `{"formats":[],"original":{"extension":"","name":""},"items":[],"has_audio":false}` {
		t.Fatalf("vacío: %s", got)
	}
}

// Un formato que no está en la tabla es un 400 antes de mirar nada más.
func TestFormatoDesconocidoPorHTTP(t *testing.T) {
	h := &Handlers{}
	r := chi.NewRouter()
	r.Post("/api/v1/videos/{id}/conversions", h.Convertir)
	r.Delete("/api/v1/videos/{id}/conversions/{format}", h.BorrarConversion)
	id := uuid.NewString()
	for _, p := range []struct{ metodo, ruta, cuerpo string }{
		{http.MethodPost, "/api/v1/videos/" + id + "/conversions", `{"format":"avi"}`},
		{http.MethodPost, "/api/v1/videos/" + id + "/conversions", `{"format":"MP4"}`},
		{http.MethodPost, "/api/v1/videos/" + id + "/conversions", `{}`},
		{http.MethodDelete, "/api/v1/videos/" + id + "/conversions/avi", ""},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(p.metodo, p.ruta, strings.NewReader(p.cuerpo))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(rec, req)
		var out struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if rec.Code != http.StatusBadRequest || out.Error.Code != "invalid_format" {
			t.Errorf("%s %s %s: %d %s", p.metodo, p.ruta, p.cuerpo, rec.Code, rec.Body.String())
		}
	}
}

func TestContentDispositionSaneado(t *testing.T) {
	casos := []struct {
		pedido, ext, quiere string
	}{
		{"Mi vídeo.mp4", ".mp4", `attachment; filename="Mi v_deo.mp4"; filename*=UTF-8''Mi%20v%C3%ADdeo.mp4`},
		// La extensión es la de lo que se sirve, aunque pidan otra.
		{"Mi vídeo.mov", ".mp4", `attachment; filename="Mi v_deo.mov.mp4"; filename*=UTF-8''Mi%20v%C3%ADdeo.mov.mp4`},
		{"Charla", ".opus", `attachment; filename="Charla.opus"; filename*=UTF-8''Charla.opus`},
		{"CHARLA.MP4", ".mp4", `attachment; filename="CHARLA.mp4"; filename*=UTF-8''CHARLA.mp4`},
		// Solo el último trozo de una ruta, sin controles ni comillas que rompan la cabecera.
		{`../../etc/passwd`, ".mp4", `attachment; filename="passwd.mp4"; filename*=UTF-8''passwd.mp4`},
		{`C:\Users\ana\clip`, ".gif", `attachment; filename="clip.gif"; filename*=UTF-8''clip.gif`},
		{"a\"b\r\nX-Malo: 1", ".mp3", `attachment; filename="a_bX-Malo: 1.mp3"; filename*=UTF-8''a%22bX-Malo%3A%201.mp3`},
		{"", ".m4a", `attachment; filename="video.m4a"; filename*=UTF-8''video.m4a`},
		{" .. ", ".mkv", `attachment; filename="video.mkv"; filename*=UTF-8''video.mkv`},
		// Un original de tipo desconocido no fuerza extensión.
		{"clip.avi", "", `attachment; filename="clip.avi"; filename*=UTF-8''clip.avi`},
	}
	for _, c := range casos {
		if got := contentDisposition(c.pedido, c.ext); got != c.quiere {
			t.Errorf("%q %q:\n got %s\nwant %s", c.pedido, c.ext, got, c.quiere)
		}
	}
	// 150 runas como mucho, con la extensión incluida y sin cortar una runa.
	largo := nombreDeDescarga(strings.Repeat("ñ", 400), ".webm")
	if n := len([]rune(largo)); n != maxNombreDescarga || !strings.HasSuffix(largo, ".webm") {
		t.Fatalf("nombre largo: %d runas, %q", n, largo)
	}
	for _, ruta := range []string{"original", "/original", "conversions/mp4.mp4"} {
		if !esDescarga(ruta) {
			t.Errorf("%s se descarga", ruta)
		}
	}
	for _, ruta := range []string{"hls/master.m3u8", "webm/720p.webm", "poster.jpg"} {
		if esDescarga(ruta) {
			t.Errorf("%s no lleva Content-Disposition", ruta)
		}
	}
}
