// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

type almacenFake struct {
	fakeStore
	usos []store.UsageInput
}

func (f *almacenFake) ListServices(context.Context, uuid.UUID) ([]domain.ManagedService, error) {
	return []domain.ManagedService{{
		Kind: domain.ServiceStorage, Status: domain.ServiceReady,
		Config: map[string]string{"bucket": "web-assets"},
	}}, nil
}

func (f *almacenFake) RecordUsage(_ context.Context, in store.UsageInput) error {
	f.usos = append(f.usos, in)
	return nil
}

// Mirar el almacenamiento no cobra: ni la raíz ni una carpeta, ni recargar la página. Lo
// mide el controlador (controller/metering_storage.go).
//
// VISTO EN ROJO (2026-12-22): con el registro que había aquí, «abrir "" anotó consumo».
func TestListStorageObjectsNoCobra(t *testing.T) {
	t.Parallel()
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = fmt.Fprintf(w, `<ListBucketResult><IsTruncated>false</IsTruncated><Contents>`+
			`<Key>%sa.txt</Key><Size>10</Size><LastModified>2026-12-01T00:00:00.000Z</LastModified>`+
			`</Contents></ListBucketResult>`, r.URL.Query().Get("prefix"))
	}))
	defer s3.Close()

	fs := &almacenFake{}
	s := newTestService(&fs.fakeStore, nil)
	s.store = fs
	s.cfg.S3Endpoint = strings.TrimPrefix(s3.URL, "http://")
	s.cfg.S3AccessKey, s.cfg.S3SecretKey = "clave", "secreto"

	for _, prefijo := range []string{"", "", "fotos/"} {
		objs, _, err := s.ListStorageObjects(tenantCtx(t), uuid.New(), prefijo)
		if err != nil || len(objs) != 1 || objs[0].Key != prefijo+"a.txt" {
			t.Fatalf("listar %q = %+v, %v", prefijo, objs, err)
		}
		if len(fs.usos) != 0 {
			t.Fatalf("abrir %q anotó consumo: %+v", prefijo, fs.usos)
		}
	}
}

// Una carpeta enorme no se trae entera: se para en el tope, y se dice.
func TestListStorageObjectsTieneTope(t *testing.T) {
	t.Parallel()
	total, pages := maxStorageObjects, 0
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		start, _ := strconv.Atoi(r.URL.Query().Get("continuation-token"))
		end := min(start+1000, total)
		w.Header().Set("Content-Type", "application/xml")
		_, _ = fmt.Fprintf(w, `<ListBucketResult><IsTruncated>%t</IsTruncated><NextContinuationToken>%d</NextContinuationToken>`, end < total, end)
		for i := start; i < end; i++ {
			_, _ = fmt.Fprintf(w, `<Contents><Key>%09d</Key><Size>1</Size><LastModified>2026-12-01T00:00:00.000Z</LastModified></Contents>`, i)
		}
		_, _ = io.WriteString(w, `</ListBucketResult>`)
	}))
	defer s3.Close()
	fs := &almacenFake{}
	s := newTestService(&fs.fakeStore, nil)
	s.store = fs
	s.cfg.S3Endpoint = strings.TrimPrefix(s3.URL, "http://")
	s.cfg.S3AccessKey, s.cfg.S3SecretKey = "clave", "secreto"
	for _, c := range []struct {
		total int
		more  bool
	}{{maxStorageObjects, false}, {1_000_000, true}} {
		total, pages = c.total, 0
		objs, more, err := s.ListStorageObjects(tenantCtx(t), uuid.New(), "")
		if err != nil || len(objs) != maxStorageObjects || more != c.more || pages > 3 {
			t.Errorf("%d objetos: %d, más=%v, %d páginas, %v", c.total, len(objs), more, pages, err)
		}
	}
}
