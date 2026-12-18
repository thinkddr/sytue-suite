// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/media"
)

// /media sirve exactamente `conversions/<formato><ext>` de la tabla, bajo el
// prefijo del vídeo, y nada más que cuelgue de ahí.
func TestMediaSirveLasConversiones(t *testing.T) {
	v := videoConWebM([]int32{720})
	for _, f := range domain.Formatos() {
		clave, err := claveDe(v, media.RutaConversion(f.Fichero()))
		if err != nil || clave != v.ID.String()+"/conversions/"+f.Fichero() {
			t.Errorf("%s: %q %v", f.Format, clave, err)
		}
	}
	for _, ruta := range []string{
		"conversions/", "conversions/mp4.mov", "conversions/avi.avi", "conversions/../original",
		"conversions/mp4.mp4/../../x", "conversions//mp4.mp4", "conversions/MP4.MP4", "conversions/visionado.webm",
	} {
		if _, err := claveDe(v, ruta); !errors.Is(err, domain.ErrNoExiste) {
			t.Errorf("%q se sirve", ruta)
		}
	}
}

// Una conversión es una descarga: su enlace lleva el alcance del original, y el
// de `play` (ver) no la abre.
func TestEnlaceDeLaConversion(t *testing.T) {
	f := media.New("clave")
	svc := New(Deps{Firmante: f})
	v := videoConWebM([]int32{720})
	hora := time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC)
	lista := svc.itemDe(v, domain.Conversion{Format: "mp4", Status: domain.ConversionLista, Bytes: 9, Failure: "viejo", UpdatedAt: hora})
	if !strings.HasSuffix(lista.DownloadURL, "/conversions/mp4.mp4") || lista.Failure != "" {
		t.Fatalf("lista: %+v", lista)
	}
	partes := strings.Split(lista.DownloadURL, "/")
	if err := f.Verificar(v.ID, partes[3], "conversions/mp4.mp4"); err != nil {
		t.Fatalf("el enlace no abre su conversión: %v", err)
	}
	if err := f.Verificar(v.ID, f.Emitir(v.ID, media.AlcanceVer), "conversions/mp4.mp4"); err == nil {
		t.Fatal("un token de ver abre una conversión")
	}
	for _, st := range []domain.EstadoConversion{domain.ConversionPendiente, domain.ConversionEnCurso, domain.ConversionFallida} {
		if it := svc.itemDe(v, domain.Conversion{Format: "mp4", Status: st}); it.DownloadURL != "" {
			t.Errorf("%s con enlace", st)
		}
	}
	largo := svc.itemDe(v, domain.Conversion{Format: "gif", Status: domain.ConversionFallida, Failure: strings.Repeat("x", 900)})
	if n := len([]rune(largo.Failure)); n != maxMotivoConversion {
		t.Fatalf("motivo de %d runas", n)
	}
}

// Sin sesión no se ve ni se pide nada, antes de tocar la base.
func TestConvertirSinSesion(t *testing.T) {
	svc := New(Deps{Firmante: media.New("clave")})
	ctx := context.Background()
	id := uuid.New()
	if _, err := svc.Conversiones(ctx, Quien{Anonimo: true}, id); !errors.Is(err, domain.ErrProhibido) {
		t.Fatalf("lista sin sesión: %v", err)
	}
	if _, _, err := svc.Convertir(ctx, Quien{Anonimo: true}, id, "mp4"); !errors.Is(err, domain.ErrProhibido) {
		t.Fatalf("convertir sin sesión: %v", err)
	}
	if _, _, err := svc.Convertir(ctx, Quien{Sub: "ana", Tenant: "acme"}, id, "avi"); !errors.Is(err, domain.ErrFormatoDesconocido) {
		t.Fatalf("formato desconocido: %v", err)
	}
	if err := svc.BorrarConversion(ctx, Quien{Anonimo: true}, id, "mp4"); !errors.Is(err, domain.ErrProhibido) {
		t.Fatalf("borrar sin sesión: %v", err)
	}
}
