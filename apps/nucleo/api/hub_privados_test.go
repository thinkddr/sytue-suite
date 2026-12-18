// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func cuando(minuto int) *time.Time {
	t := time.Date(2026, 12, 6, 10, minuto, 0, 0, time.UTC)
	return &t
}

func ids(hits []HubHit) []string {
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.Source + "/" + h.ID
	}
	return out
}

// Lo leído del repositorio manda sobre su producto: lo que el servidor diera de él se
// descarta. El resto se intercala por fecha, lo sin fecha al final, y un mismo elemento
// sale una vez.
//
// VISTO EN ROJO (2026-12-06): sin descartar lo del servidor de un producto leído, la
// nota congelada salió la primera, «mezcla = [notes/viejo erp/e1 notes/n1 …]»; sin
// quitar repetidos, «erp/e1» salió dos veces; y con lo sin fecha delante, «[drive/d
// erp/e1 …]».
func TestMezclarRecientesConLoDelDispositivo(t *testing.T) {
	servidor := HubBusqueda{
		Hits: []HubHit{
			{Source: "drive", ID: "d"},
			{Source: "notes", ID: "viejo", Timestamp: cuando(30)},
			{Source: "mail", ID: "m1", Timestamp: cuando(10)},
		},
		Sources: []HubOrigen{{Source: "mail"}, {Source: "drive"}, {Source: "notes"}, {Source: "bases", Private: true}},
	}
	privados := []HubOrigen{
		{Source: "notes", Hits: []HubHit{{Source: "notes", ID: "n1", Timestamp: cuando(11)}, {Source: "notes", ID: "n2", Timestamp: cuando(9)}}},
		{Source: "erp", Hits: []HubHit{{Source: "erp", ID: "e1", Timestamp: cuando(13)}, {Source: "erp", ID: "e1", Timestamp: cuando(8)}}},
	}
	got := MezclarRecientes(servidor, privados)
	if want := []string{"erp/e1", "notes/n1", "mail/m1", "notes/n2", "drive/d"}; !slices.Equal(ids(got.Hits), want) {
		t.Fatalf("mezcla = %v, quiero %v", ids(got.Hits), want)
	}
	if got.Total != len(got.Hits) {
		t.Errorf("Total = %d con %d resultados", got.Total, len(got.Hits))
	}
	if sin := got.SinLeer(); !slices.Equal(sin, []string{"bases"}) {
		t.Errorf("SinLeer = %v, quiero [bases]: notes y erp se han leído del dispositivo", sin)
	}
}

// El cliente del dispositivo pide al Hub y a cada repositorio puesto a la vez; al
// quitarlo vuelve a ser el Hub tal cual, y el producto vuelve a faltar (SinLeer). Cada
// cambio avisa para que la portada vuelva a pedir.
//
// VISTO EN ROJO (2026-12-06): sin que Poner guarde el lector, «mezcla = [mail/m1], quiero
// [notes/n1 mail/m1]»; y sin el aviso al quitar, «avisos = 1, quiero 2 (poner y quitar)».
func TestHubConPrivadosMezclaLoPuesto(t *testing.T) {
	var pedidos atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/recent" {
			t.Errorf("ruta %s", r.URL.Path)
		}
		pedidos.Add(1)
		_ = json.NewEncoder(w).Encode(HubBusqueda{
			Hits:    []HubHit{{Source: "mail", ID: "m1", Timestamp: cuando(10)}},
			Sources: []HubOrigen{{Source: "mail"}, {Source: "notes", Private: true}},
		})
	}))
	defer srv.Close()
	h := NewHubConPrivados(NewHub(srv.URL, nil, nil))
	var avisos atomic.Int32
	h.AlCambiar(func() { avisos.Add(1) })
	quitar := h.Poner("notes", func(_ context.Context, limite int) ([]HubHit, error) {
		if limite != 8 {
			t.Errorf("límite = %d, quiero el pedido", limite)
		}
		return []HubHit{{Source: "notes", ID: "n1", Timestamp: cuando(11), DelDispositivo: true}}, nil
	})
	got, err := h.RecentDe(t.Context(), nil, 8)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"notes/n1", "mail/m1"}; !slices.Equal(ids(got.Hits), want) {
		t.Fatalf("mezcla = %v, quiero %v", ids(got.Hits), want)
	}
	if len(got.SinLeer()) != 0 {
		t.Errorf("SinLeer = %v con notes leído", got.SinLeer())
	}
	if solo, _ := h.RecentDe(t.Context(), []string{"mail"}, 8); !slices.Equal(ids(solo.Hits), []string{"mail/m1"}) {
		t.Errorf("acotado a mail = %v: el repositorio de notes no se pide", ids(solo.Hits))
	}
	quitar()
	quitar() // dos veces no avisa dos veces
	got, err = h.RecentDe(t.Context(), nil, 8)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids(got.Hits), []string{"mail/m1"}) || !slices.Equal(got.SinLeer(), []string{"notes"}) {
		t.Errorf("quitado: %v, SinLeer %v; quiero solo el servidor y notes sin leer", ids(got.Hits), got.SinLeer())
	}
	if avisos.Load() != 2 {
		t.Errorf("avisos = %d, quiero 2 (poner y quitar)", avisos.Load())
	}
}

// Un repositorio que falla es un origen caído más: lo demás sale y él se cuenta en
// Fallidos. Y si falla el Hub, falla todo: lo del dispositivo solo no es la actividad.
//
// VISTO EN ROJO (2026-12-06): devolviendo la mezcla con el Hub caído, «err = <nil>,
// quiero el fallo del Hub».
func TestHubConPrivadosFallos(t *testing.T) {
	caido := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if caido {
			http.Error(w, "no", http.StatusBadGateway)
			return
		}
		_ = json.NewEncoder(w).Encode(HubBusqueda{Hits: []HubHit{{Source: "mail", ID: "m1"}}})
	}))
	defer srv.Close()
	h := NewHubConPrivados(NewHub(srv.URL, nil, nil))
	h.Poner("bases", func(context.Context, int) ([]HubHit, error) { return nil, context.DeadlineExceeded })
	got, err := h.RecentDe(t.Context(), nil, 8)
	if err != nil || !slices.Equal(got.Fallidos(), []string{"bases"}) || !slices.Equal(ids(got.Hits), []string{"mail/m1"}) {
		t.Fatalf("con bases fallando = (%v, %v, %v)", ids(got.Hits), got.Fallidos(), err)
	}
	caido = true
	if _, err := h.RecentDe(t.Context(), nil, 8); err == nil {
		t.Error("err = <nil>, quiero el fallo del Hub")
	}
}

type notasRecientesFalsas struct {
	NotesData
	notas []NoteHit
}

func (n notasRecientesFalsas) Search(_ context.Context, q string, _ int, archivadas bool) ([]NoteHit, error) {
	if q != "" || archivadas {
		return nil, ErrPrivateNotesOperation
	}
	return n.notas, nil
}

type basesRecientesFalsas struct {
	BasesData
	bases []BasesBase
}

func (b basesRecientesFalsas) ListBases(context.Context) ([]BasesBase, error) { return b.bases, nil }

type erpRecienteFalso struct {
	ERPData
	regs []ERPRegistro
}

func (e erpRecienteFalso) Buscar(_ context.Context, q string, _ int) ([]ERPRegistro, error) {
	if q != "" {
		return nil, ErrPrivateERPOperation
	}
	return e.regs, nil
}

type driveRecienteFalso struct {
	DriveData
	items Compartidos
}

func (d driveRecienteFalso) Recent(context.Context, string) (Compartidos, string, error) {
	return d.items, "", nil
}

// Cada lector da lo de su repositorio con la forma del conector del Hub de su producto
// (services/hub/internal/connectors): el mismo enlace, título y extracto. Drive enlaza
// por ruta y sin carpetas; las bases, las últimas primero y cortadas.
//
// VISTO EN ROJO (2026-12-06): enlazando Drive por `/files/{id}` como el Hub, el enlace
// salió «https://drive.sytue.eu/drive/files/f1»; sin ordenar las bases, salió «b1»
// (Vieja) en vez de «b2»; y sin marcar DelDispositivo, «notes/n1 no viene del
// dispositivo», y lo mismo bases/b2, erp/r1 y drive/f1.
func TestLosLectoresTienenLaFormaDelHub(t *testing.T) {
	ctx := t.Context()
	notas, err := RecientesDeNotes(notasRecientesFalsas{notas: []NoteHit{
		{ID: "n1", NotebookID: "c 1", Notebook: "Cuaderno", Snippet: strings.Repeat("palabra ", 40), UpdatedAt: *cuando(5)},
	}}, "sytue.eu")(ctx, 8)
	if err != nil || len(notas) != 1 {
		t.Fatalf("notas = (%v, %v)", notas, err)
	}
	if n := notas[0]; n.URL != "https://notes.sytue.eu/notes/notebooks/c%201?note=n1" || n.Title != "Cuaderno" ||
		len([]rune(n.Snippet)) != largoExtracto || !n.DelDispositivo || n.Kind != "note" {
		t.Errorf("nota = %+v", n)
	}
	bases, _ := RecientesDeBases(basesRecientesFalsas{bases: []BasesBase{
		{ID: "b1", Name: "Vieja", UpdatedAt: *cuando(1)}, {ID: "b2", Name: " Nueva ", UpdatedAt: *cuando(2)},
	}}, "sytue.eu")(ctx, 1)
	if len(bases) != 1 || bases[0].ID != "b2" || bases[0].Title != "Nueva" || bases[0].URL != "https://bases.sytue.eu/bases/base/b2" {
		t.Errorf("bases = %+v", bases)
	}
	erp, _ := RecientesDeERP(erpRecienteFalso{regs: []ERPRegistro{
		{ID: "r1", Modelo: "factura", Ref: "FV-1", Etiqueta: "Acme", Estado: "borrador", CreadoEn: *cuando(1)},
	}}, "sytue.eu")(ctx, 8)
	if len(erp) != 1 || erp[0].Title != "FV-1 · Acme" || erp[0].Snippet != "factura · borrador" ||
		erp[0].URL != "https://erp.sytue.eu/erp/?m=factura&r=r1" || !erp[0].Timestamp.Equal(*cuando(1)) {
		t.Errorf("erp = %+v", erp)
	}
	drive, _ := RecientesDeDrive(driveRecienteFalso{items: Compartidos{
		{IsDir: true, File: File{ID: "c", Name: "Carpeta"}},
		{File: File{ID: "f1", Name: "Informe.pdf", Path: "/Informes/Informe.pdf", SizeBytes: 42, UpdatedAt: *cuando(3)}},
	}}, "sytue.eu")(ctx, 8)
	if len(drive) != 1 || drive[0].URL != "https://drive.sytue.eu/drive/?preview=%2FInformes%2FInforme.pdf" ||
		drive[0].SizeBytes == nil || *drive[0].SizeBytes != 42 {
		t.Errorf("drive = %+v", drive)
	}
	for _, h := range append(append(notas, bases...), append(erp, drive...)...) {
		if !h.DelDispositivo {
			t.Errorf("%s/%s no viene del dispositivo", h.Source, h.ID)
		}
	}
}
