// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package casthttp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/cast/db"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/media"
	"git.sytue.eu/sytue/one/services/cast/internal/service"
	"git.sytue.eu/sytue/one/services/cast/internal/store"
)

// objetosDePrueba es el almacén de Cast en un mapa, con el tipo de cada objeto.
type objetosDePrueba struct {
	mu    sync.Mutex
	datos map[string][]byte
	tipos map[string]string
}

func (o *objetosDePrueba) Put(_ context.Context, tenant, key string, r io.Reader, _ int64, tipo string) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.datos[tenant+"/"+key], o.tipos[tenant+"/"+key] = b, tipo
	return nil
}

func (o *objetosDePrueba) Get(_ context.Context, tenant, key, _ string) (service.Fichero, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	b, ok := o.datos[tenant+"/"+key]
	if !ok {
		return service.Fichero{}, domain.ErrNoExiste
	}
	return service.Fichero{Cuerpo: io.NopCloser(bytes.NewReader(b)), Tamano: int64(len(b)), ContentType: o.tipos[tenant+"/"+key]}, nil
}

func (o *objetosDePrueba) DeletePrefix(_ context.Context, tenant, prefix string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	for k := range o.datos {
		if strings.HasPrefix(k, tenant+"/"+prefix) {
			delete(o.datos, k)
		}
	}
	return nil
}

// Las tres rutas de las conversiones y /media con `?download=`, sobre la base de
// verdad: lo que la web y la app nativa van a ver por el cable.
func TestConversionesPorHTTP(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := t.Context()
	id := uuid.New()
	pre := id.String() + "/"
	if err := h.PoolSinRLS(t).InTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO videos(id,tenant,owner_sub,kind,status,visibility,title,original_key,hls_key,bytes_original,bytes_total,has_audio,original_type)
			VALUES($1,'acme','ana','upload','ready','org','Mi vídeo',$2,$3,10,10,true,'video/quicktime')`, id, pre+"original", pre+"hls/master.m3u8")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	obj := &objetosDePrueba{datos: map[string][]byte{}, tipos: map[string]string{}}
	_ = obj.Put(ctx, "acme", pre+"original", strings.NewReader("moov"), 4, "video/quicktime")
	firmante := media.New("clave")
	hd := &Handlers{svc: service.New(service.Deps{Store: st, Objetos: obj, Firmante: firmante})}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if sub := req.Header.Get("X-Prueba-Sub"); sub != "" {
				req = req.WithContext(authn.Into(req.Context(), authn.Claims{Subject: sub, Tenant: req.Header.Get("X-Prueba-Tenant")}))
			}
			next.ServeHTTP(w, req)
		})
	})
	r.Get("/api/v1/videos/{id}/conversions", hd.Conversiones)
	r.Post("/api/v1/videos/{id}/conversions", hd.Convertir)
	r.Delete("/api/v1/videos/{id}/conversions/{format}", hd.BorrarConversion)
	r.Get("/media/{id}/{token}/*", hd.Media)

	pedir := func(metodo, ruta, cuerpo, sub, tenant string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		if sub != "" {
			req.Header.Set("X-Prueba-Sub", sub)
			req.Header.Set("X-Prueba-Tenant", tenant)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}
	base := "/api/v1/videos/" + id.String() + "/conversions"

	if rec := pedir(http.MethodGet, base, "", "", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("sin sesión: %d %s", rec.Code, rec.Body)
	}
	if rec := pedir(http.MethodGet, base, "", "luis", "acme"); rec.Code != http.StatusForbidden {
		t.Fatalf("sin permiso de descarga: %d %s", rec.Code, rec.Body)
	}
	if rec := pedir(http.MethodGet, base, "", "pepe", "otra"); rec.Code != http.StatusNotFound {
		t.Fatalf("otra organización: %d %s", rec.Code, rec.Body)
	}
	rec := pedir(http.MethodGet, base, "", "ana", "acme")
	var lista struct {
		Formats  []map[string]any `json:"formats"`
		Original struct {
			Extension string `json:"extension"`
			Name      string `json:"name"`
		} `json:"original"`
		Items    []map[string]any `json:"items"`
		HasAudio bool             `json:"has_audio"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &lista) != nil || len(lista.Formats) != 8 || lista.Original.Extension != ".mov" || lista.Original.Name != "MOV" || len(lista.Items) != 0 || !lista.HasAudio {
		t.Fatalf("lista: %d %s", rec.Code, rec.Body)
	}
	if rec := pedir(http.MethodPost, base, `{"format":"mp4"}`, "ana", "acme"); rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), `"status":"pending"`) {
		t.Fatalf("pedir: %d %s", rec.Code, rec.Body)
	}
	if rec := pedir(http.MethodPost, base, `{"format":"mp4"}`, "ana", "acme"); rec.Code != http.StatusOK {
		t.Fatalf("pedir otra vez: %d %s", rec.Code, rec.Body)
	}

	// La convierte el transcodificador (aquí, la store y el almacén a mano).
	j, err := st.Reclamar(ctx, "replica")
	if err != nil {
		t.Fatal(err)
	}
	if rec := pedir(http.MethodDelete, base+"/mp4", "", "ana", "acme"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "conversion_running") {
		t.Fatalf("borrar la que se cuece: %d %s", rec.Code, rec.Body)
	}
	_ = obj.Put(ctx, "acme", pre+"conversions/mp4.mp4", strings.NewReader("ftypisom"), 8, "video/mp4")
	if _, err := st.Terminar(ctx, j.ID, store.Estado{Conversion: &store.ResultadoConversion{Format: "mp4", Key: pre + "conversions/mp4.mp4", Bytes: 8}}); err != nil {
		t.Fatal(err)
	}
	rec = pedir(http.MethodGet, base, "", "ana", "acme")
	_ = json.Unmarshal(rec.Body.Bytes(), &lista)
	if len(lista.Items) != 1 || lista.Items[0]["status"] != "ready" {
		t.Fatalf("lista tras convertir: %s", rec.Body)
	}
	enlace, _ := lista.Items[0]["download_url"].(string)
	if !strings.HasPrefix(enlace, "/media/"+id.String()+"/") || !strings.HasSuffix(enlace, "/conversions/mp4.mp4") {
		t.Fatalf("download_url %q", enlace)
	}

	// /media la sirve con su enlace y, con ?download=, como adjunto .mp4.
	rec = pedir(http.MethodGet, enlace+"?download="+"Mi%20v%C3%ADdeo.mov", "", "", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "ftypisom" || rec.Header().Get("Content-Type") != "video/mp4" {
		t.Fatalf("media: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="Mi v_deo.mov.mp4"; filename*=UTF-8''Mi%20v%C3%ADdeo.mov.mp4` {
		t.Fatalf("Content-Disposition %q", cd)
	}
	// El original, igual, con la extensión de su tipo.
	original := "/media/" + id.String() + "/" + firmante.Emitir(id, media.AlcanceOriginal) + "/original?download=Charla"
	if rec := pedir(http.MethodGet, original, "", "", ""); rec.Code != http.StatusOK || rec.Header().Get("Content-Disposition") != `attachment; filename="Charla.mov"; filename*=UTF-8''Charla.mov` {
		t.Fatalf("original: %d %v", rec.Code, rec.Header())
	}
	// Con el token de ver, nada: ni la conversión ni el original.
	ver := firmante.Emitir(id, media.AlcanceVer)
	for _, ruta := range []string{"conversions/mp4.mp4", "original"} {
		if rec := pedir(http.MethodGet, "/media/"+id.String()+"/"+ver+"/"+ruta, "", "", ""); rec.Code != http.StatusNotFound {
			t.Fatalf("token de ver abre %s: %d", ruta, rec.Code)
		}
	}
	// Lo que no se descarga no lleva Content-Disposition aunque lo pidan.
	_ = obj.Put(ctx, "acme", pre+"hls/master.m3u8", strings.NewReader("#EXTM3U"), 7, "application/vnd.apple.mpegurl")
	if rec := pedir(http.MethodGet, "/media/"+id.String()+"/"+ver+"/hls/master.m3u8?download=x", "", "", ""); rec.Code != http.StatusOK || rec.Header().Get("Content-Disposition") != "" {
		t.Fatalf("hls con ?download=: %d %v", rec.Code, rec.Header())
	}

	// Borrar: 204, y el enlace deja de servir.
	if rec := pedir(http.MethodDelete, base+"/mp4", "", "ana", "acme"); rec.Code != http.StatusNoContent {
		t.Fatalf("borrar: %d %s", rec.Code, rec.Body)
	}
	if rec := pedir(http.MethodGet, enlace, "", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("borrada y se sirve: %d", rec.Code)
	}
	if rec := pedir(http.MethodDelete, base+"/mp4", "", "ana", "acme"); rec.Code != http.StatusNotFound {
		t.Fatalf("borrar dos veces: %d %s", rec.Code, rec.Body)
	}
}
