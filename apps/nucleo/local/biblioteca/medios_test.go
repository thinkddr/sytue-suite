// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package biblioteca

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

func vozDePrueba(t *testing.T) model.Medio {
	t.Helper()
	m, err := model.NuevoMedio([]byte("\x00\x00\x00\x20ftypM4A \x00\x00\x00\x00voz"))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func narrada(t *testing.T, b *Biblioteca, m model.Medio) api.Document {
	t.Helper()
	ctx := t.Context()
	doc, _, err := b.CreateDocumentFromSource(ctx, api.DocSlides, "Charla", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarMedio(ctx, doc.ID, m); err != nil {
		t.Fatal(err)
	}
	contenido := `{"slides":[{"id":"a","boxes":[],"narration":{"media":"` + m.ID + `","type":"audio/mp4","ms":1500}}]}`
	if _, err := b.SaveDocumentContent(ctx, doc.ID, "doc:slides", contenido, api.DocDot{}, 1, false, 0); err != nil {
		t.Fatal(err)
	}
	return doc
}

// La narración es un fichero al lado del documento: se copia con él, va dentro de su fichero y se
// borra con él.
func TestLaNarracionSeGuardaAlLadoDelDocumento(t *testing.T) {
	ctx := t.Context()
	b, err := Abrir(t.TempDir(), "slides", Persona{ID: "yo"})
	if err != nil {
		t.Fatal(err)
	}
	voz := vozDePrueba(t)
	doc := narrada(t, b, voz)
	if _, err := os.Stat(filepath.Join(b.Dir(), doc.ID+".medios", voz.ID)); err != nil {
		t.Fatal(err)
	}
	if m, err := b.LeerMedio(ctx, doc.ID, voz.ID); err != nil || !bytes.Equal(m.Data, voz.Data) || m.Type != "audio/mp4" {
		t.Errorf("leída %+v %v", m, err)
	}
	if err := b.GuardarMedio(ctx, doc.ID, model.Medio{ID: voz.ID, Type: "audio/mp4", Data: []byte("<!doctype html>")}); !errors.Is(err, model.ErrMedioNoValido) {
		t.Errorf("se guarda cualquier cosa: %v", err)
	}
	if _, err := b.LeerMedio(ctx, doc.ID, "../"+doc.ID+".json"); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("sale de su carpeta: %v", err)
	}

	copia, err := b.CopyDocument(ctx, doc, "Copia")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.LeerMedio(ctx, copia.ID, voz.ID); err != nil {
		t.Errorf("la copia es muda: %v", err)
	}
	if err := b.DeleteDocument(ctx, copia.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.PurgeDocument(ctx, copia.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(b.rutaMedios(copia.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("quedan los audios de lo borrado: %v", err)
	}

	for _, nombre := range []string{"charla.diapos", "charla.pptx", "charla.odp"} {
		ruta := filepath.Join(t.TempDir(), nombre)
		if _, err := b.GuardarComo(ctx, doc.ID, ruta); err != nil {
			t.Fatal(nombre, err)
		}
		otra, err := Abrir(t.TempDir(), "slides", Persona{ID: "otra"})
		if err != nil {
			t.Fatal(err)
		}
		ab, err := otra.AbrirFichero(ctx, ruta, true)
		if err != nil {
			t.Fatal(nombre, err)
		}
		if m, err := otra.LeerMedio(ctx, ab.Documento.ID, voz.ID); err != nil || !bytes.Equal(m.Data, voz.Data) {
			t.Errorf("%s: la narración no vuelve: %v", nombre, err)
		}
	}
}

// Un `.diapos` cuyo audio no es lo que dice su nombre se abre sin él.
func TestUnMedioFalsoNoEntraEnElDiapos(t *testing.T) {
	voz := vozDePrueba(t)
	raw, err := model.EscribirNativo(model.Nativo{
		Kind: model.KindPresentation, Contenido: `{"slides":[]}`,
		Medios: []model.Medio{{ID: voz.ID, Data: []byte("<!doctype html><script>")}, voz},
	})
	if !errors.Is(err, nil) {
		t.Fatal(err)
	}
	if _, err := model.LeerNativo(raw); !errors.Is(err, model.ErrNativo) {
		t.Errorf("dos entradas con el mismo nombre: %v", err)
	}
	raw, err = model.EscribirNativo(model.Nativo{Kind: model.KindPresentation, Contenido: `{"slides":[]}`, Medios: []model.Medio{{ID: voz.ID, Data: []byte("<!doctype html><script>")}}})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := model.LeerNativo(raw); err != nil || len(n.Medios) != 0 {
		t.Errorf("%+v %v", n.Medios, err)
	}
}
