// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package service_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/syphotos/db"
	"git.sytue.eu/sytue/one/services/syphotos/internal/domain"
	"git.sytue.eu/sytue/one/services/syphotos/internal/drive"
	"git.sytue.eu/sytue/one/services/syphotos/internal/service"
	"git.sytue.eu/sytue/one/services/syphotos/internal/store"
)

func lisa(t *testing.T, c color.NRGBA) []byte {
	t.Helper()
	m := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	draw.Draw(m, m.Rect, image.NewUniform(c), image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Una foto con otra encima, exportada por el servicio: la otra sale de la galería de su dueño, y
// de la de nadie más.
//
// VISTO EN ROJO (2026-12-28) buscándola sin su dueño, sin la papelera, y dando por buena la que
// Drive no ha podido servir.
func TestLasOtrasFotosSonDeSuDuenyo(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "t1"})
	rojo, azul, gris := color.NRGBA{200, 0, 0, 255}, color.NRGBA{0, 0, 200, 255}, color.NRGBA{9, 9, 9, 255}
	enDrive := map[string][]byte{
		"principal": lisa(t, gris), "suya": lisa(t, rojo), "tirada": lisa(t, azul), "ajena": lisa(t, azul), "caida": nil,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cual, _ := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/files/"), "/content")
		datos, hay := enDrive[cual]
		switch {
		case !hay:
			http.NotFound(w, r)
		case datos == nil:
			w.WriteHeader(http.StatusBadGateway)
		default:
			_, _ = w.Write(datos)
		}
	}))
	defer srv.Close()
	alta := func(driveID, duenyo string) domain.Activo {
		t.Helper()
		a, err := st.Ingerir(ctx, domain.Activo{
			Duenyo: duenyo, DriveID: driveID, Nombre: driveID + ".png", Tipo: "image/png", Bytes: int64(len(enDrive[driveID])), Ancho: 10, Alto: 10, Orientacion: 1,
		})
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	principal, tirada := alta("principal", "u1"), alta("tirada", "u1")
	if err := st.ALaPapelera(ctx, tirada.ID, "u1"); err != nil {
		t.Fatal(err)
	}
	in := service.NuevaIngesta(st, drive.Nuevo(srv.URL, 5*time.Second), nil, 0, nil)
	for _, c := range []struct {
		que, foto string
		bien      color.NRGBA
		falla     bool
	}{
		{"la suya", alta("suya", "u1").ID.String(), rojo, false},
		{"la que está en su papelera", tirada.ID.String(), azul, false},
		{"la de otra persona", alta("ajena", "u2").ID.String(), gris, false},
		{"una que no existe", uuid.NewString(), gris, false},
		{"una que no es de aquí", "abc", gris, false},
		{"la que ya no está en Drive", alta("borrada", "u1").ID.String(), gris, false},
		{"la que Drive no ha podido dar", alta("caida", "u1").ID.String(), gris, true},
	} {
		var out bytes.Buffer
		err := in.Exportar(ctx, &out, "tok", principal, domain.Receta{Version: 1, Pasos: []domain.Paso{{
			Tipo: "imagen", Foto: c.foto, Params: map[string]float64{"x": 0.5, "y": 0.5, "ancho": 1},
		}}}, "png")
		if c.falla {
			if err == nil {
				t.Errorf("%s: se da por buena", c.que)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.que, err)
			continue
		}
		m, err := png.Decode(&out)
		if err != nil {
			t.Fatal(err)
		}
		if sale := color.NRGBAModel.Convert(m.At(5, 5)); sale != c.bien {
			t.Errorf("%s: sale %v", c.que, sale)
		}
	}
}
