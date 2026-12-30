// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// almacenMediosFalso guarda las filas de los medios por su clave.
type almacenMediosFalso struct {
	filas    map[string]domain.Blob
	ocupado  int64
	registra error
}

func (a *almacenMediosFalso) MedioDe(_ context.Context, _, clave string) (*domain.Blob, error) {
	b, ok := a.filas[clave]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &b, nil
}

func (a *almacenMediosFalso) PesoDeMedios(context.Context, string) (int64, error) {
	return a.ocupado, nil
}

func (a *almacenMediosFalso) RegistrarMedio(_ context.Context, b domain.Blob, _ int64) error {
	if a.registra != nil {
		return a.registra
	}
	a.filas[b.BlobKey] = b
	return nil
}

// Copiar completa Object Storage en memoria (miniaturas_test.go).
func (o *objetosFalsos) Copiar(_ context.Context, t tenancy.Tenant, origen, destino string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	b, ok := o.datos[t.Slug+"/"+origen]
	if !ok {
		return domain.ErrNotFound
	}
	o.datos[t.Slug+"/"+destino], o.tipos[t.Slug+"/"+destino] = b, o.tipos[t.Slug+"/"+origen]
	return nil
}

const vozMP4 = "\x00\x00\x00\x20ftypM4A \x00\x00\x00\x00voz"

func conMedios(fs *fakeStore) (*Handler, *almacenMediosFalso, *objetosFalsos) {
	h, filas, objetos := newHandler(fs), &almacenMediosFalso{filas: map[string]domain.Blob{}}, nuevosObjetos()
	h.medios = &medios{almacen: filas, objetos: objetos, cerco: h.withLegacyObjectWrite}
	return h, filas, objetos
}

func deLaOrganizacion(r *http.Request) *http.Request {
	return r.WithContext(tenancy.Into(r.Context(), tenancy.Tenant{Slug: "acme"}))
}

// La narración se sube con el papel de editor, se guarda por lo que ES y la oye quien puede ver
// el documento.
func TestSubirYEscucharUnaNarracion(t *testing.T) {
	fs := &fakeStore{doc: &domain.Document{ID: "d1", OwnerSub: "owner", Kind: domain.KindPresentation}}
	h, filas, objetos := conMedios(fs)
	id := map[string]string{"id": "d1"}

	rec := httptest.NewRecorder()
	peticion := deLaOrganizacion(req(t, "POST", "/v1/documents/d1/media", ownerClaims(), id, vozMP4))
	peticion.Header.Set("Content-Type", "text/html") // lo que diga la cabecera no cuenta
	h.subirMedio(rec, peticion)
	if rec.Code != http.StatusCreated {
		t.Fatalf("subir: %d %s", rec.Code, rec.Body)
	}
	var res struct {
		Media struct{ ID, Type string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || !domain.IDDeMedio(res.Media.ID) || res.Media.Type != "audio/mp4" {
		t.Fatalf("respuesta %s (%v)", rec.Body, err)
	}
	clave := "docs/d1/media/" + res.Media.ID
	if b := filas.filas[clave]; b.ContentType != "audio/mp4" || b.SizeBytes != int64(len(vozMP4)) || b.CreatedBy != "owner" {
		t.Errorf("fila %+v", b)
	}
	if got := objetos.tipos["acme/"+clave]; got != "audio/mp4" {
		t.Errorf("tipo guardado %q", got)
	}

	rec = httptest.NewRecorder()
	h.getMedio(rec, deLaOrganizacion(req(t, "GET", "/v1/x", ownerClaims(), map[string]string{"id": "d1", "mediaId": res.Media.ID}, "")))
	cab := rec.Header()
	if rec.Code != http.StatusOK || rec.Body.String() != vozMP4 || cab.Get("Content-Type") != "audio/mp4" ||
		cab.Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(cab.Get("Content-Security-Policy"), "sandbox") ||
		!strings.HasPrefix(cab.Get("Cache-Control"), "private") {
		t.Errorf("escuchar: %d %v", rec.Code, cab)
	}
	for nombre, malo := range map[string]string{"otro documento": "../../d2/media/x", "uno que no está": strings.Repeat("0", 64)} {
		rec = httptest.NewRecorder()
		h.getMedio(rec, deLaOrganizacion(req(t, "GET", "/v1/x", ownerClaims(), map[string]string{"id": "d1", "mediaId": malo}, "")))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d", nombre, rec.Code)
		}
	}
}

func TestLoQueNoSeGuardaComoNarracion(t *testing.T) {
	for nombre, c := range map[string]struct {
		kind    domain.Kind
		cuerpo  string
		ocupado int64
		codigo  int
	}{
		"una página":               {domain.KindPresentation, "<!doctype html><script>", 0, http.StatusBadRequest},
		"en un documento de texto": {domain.KindDocument, vozMP4, 0, http.StatusBadRequest},
		"sin sitio":                {domain.KindPresentation, vozMP4, domain.MaxMediosDocumento, http.StatusRequestEntityTooLarge},
		"demasiado grande":         {domain.KindPresentation, vozMP4 + strings.Repeat("x", domain.MaxMedio), 0, http.StatusRequestEntityTooLarge},
	} {
		h, filas, objetos := conMedios(&fakeStore{doc: &domain.Document{ID: "d1", OwnerSub: "owner", Kind: c.kind}})
		filas.ocupado = c.ocupado
		rec := httptest.NewRecorder()
		h.subirMedio(rec, deLaOrganizacion(req(t, "POST", "/v1/x", ownerClaims(), map[string]string{"id": "d1"}, c.cuerpo)))
		if rec.Code != c.codigo || len(objetos.claves()) != 0 || len(filas.filas) != 0 {
			t.Errorf("%s: %d %s, guardado %v", nombre, rec.Code, rec.Body, objetos.claves())
		}
	}
}

func presentacionNarrada(t *testing.T, id string) *domain.State {
	t.Helper()
	contenido, err := json.Marshal(`{"slides":[{"id":"a","narration":{"media":"` + id + `","type":"audio/mp4","ms":1500},"boxes":[]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	st := domain.NewState()
	if _, err := st.Apply(domain.Op{Kind: domain.OpSet, Key: "doc:slides", Value: contenido, Dot: domain.Dot{Actor: "a", Counter: 1}, Lamport: 1}); err != nil {
		t.Fatal(err)
	}
	return st
}

// «Hacer una copia» se lleva la voz. Si no puede, no deja una copia muda.
func TestLaCopiaSeLlevaLaNarracion(t *testing.T) {
	voz, err := domain.NuevoMedio([]byte(vozMP4))
	if err != nil {
		t.Fatal(err)
	}
	original := &domain.Document{ID: "d1", OwnerSub: "owner", Kind: domain.KindPresentation, Title: "Charla"}
	h, filas, objetos := conMedios(&fakeStore{doc: original, loaded: &domain.LoadedState{State: presentacionNarrada(t, voz.ID)}})
	copiar := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.createDocument(rec, deLaOrganizacion(req(t, "POST", "/v1/documents", ownerClaims(), nil, `{"copy_of":"d1"}`)))
		return rec
	}
	// En el original tampoco está: la copia es igual que él.
	if rec := copiar(); rec.Code != http.StatusCreated || len(filas.filas) != 0 {
		t.Fatalf("copia sin audio: %d %v", rec.Code, filas.filas)
	}
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	if err := h.medios.guardar(ctx, "d1", "owner", voz); err != nil {
		t.Fatal(err)
	}
	if rec := copiar(); rec.Code != http.StatusCreated {
		t.Fatalf("copiar: %d %s", rec.Code, rec.Body)
	}
	if got := string(objetos.datos["acme/docs/new/media/"+voz.ID]); got != vozMP4 || filas.filas["docs/new/media/"+voz.ID].DocumentID != "new" {
		t.Errorf("la copia no tiene la voz: %q %v", got, filas.filas)
	}
	filas.registra = errors.New("base de datos caída")
	if rec := copiar(); rec.Code < 500 {
		t.Errorf("una copia que pierde la voz no puede decir que está: %d", rec.Code)
	}
}

func TestLaExportacionLlevaLaNarracion(t *testing.T) {
	voz, err := domain.NuevoMedio([]byte(vozMP4))
	if err != nil {
		t.Fatal(err)
	}
	h, _, _ := conMedios(&fakeStore{})
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	if err := h.medios.guardar(ctx, "d1", "owner", voz); err != nil {
		t.Fatal(err)
	}
	st := presentacionNarrada(t, voz.ID)
	if err := h.cargarMedios(ctx, "d1", domain.KindPresentation, st, domain.FormatOOXML); err != nil {
		t.Fatal(err)
	}
	data, _, _, err := domain.Export(domain.KindPresentation, "Charla", st, domain.FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := zr.Open("ppt/media/media1.m4a")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if got, _ := io.ReadAll(f); string(got) != vozMP4 {
		t.Errorf("en el .pptx: %q", got)
	}
}
