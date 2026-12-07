// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"context"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
)

// Notepads también pasó su almacén a SQLite (los cuadernos): migrado, Ajustes → Datos lo
// ofrece, pide cerrar el Hub (que lo lee) y lo borra sin tocar los cuadernos ni el diario
// sellado, donde siguen los borradores del editor.
// VISTO EN ROJO (2026-12-06): sin la entrada de Notepads en antesDeLaMigracion, no salía
// «Notepads: lo de antes ocupa» con lo de antes migrado y presente.
func TestBorrarLasNotasDeAntesDesdeAjustes(t *testing.T) {
	t.Setenv("SYTUE_IDIOMA", "es")
	l, w := appConDatosDePrueba(t)
	l.Espacio.ID = "instalacion-1"
	dueño := l.Espacio.ID + "/local"
	dir := l.Espacio.Rutas.Producto("notes")
	rec, err := almacen.Abrir(context.Background(), dir, "notes", l.Espacio.ID)
	if err != nil {
		t.Fatal(err)
	}
	viejo, err := notes.NewLocal(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.Preparar(t.Context(), viejo); err != nil {
		t.Fatal(err)
	}
	if _, err := viejo.CreateNotebook(t.Context(), api.NotebookInput{Title: "Casa"}); err != nil {
		t.Fatal(err)
	}
	if err := rec.Config.Journal.Write(dueño, notas.EspacioBorradores, "nota-1", "a medias"); err != nil {
		t.Fatal(err)
	}
	viejo.Close()
	rec.Cerrar()
	repo, err := cuadernos.AbrirRepositorio(t.Context(), dir, l.Espacio.ID, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	var preguntadas [][]string
	antes := abiertasDeLaEdicion
	abiertasDeLaEdicion = func(cs []string) ([]string, bool) {
		preguntadas = append(preguntadas, cs)
		return nil, true
	}
	t.Cleanup(func() { abiertasDeLaEdicion = antes })
	fyne.DoAndWait(func() { w.SetContent(l.ajustesDatos(w)) })
	esperar(t, w, "Notepads: lo de antes ocupa")
	pulsarBoton(t, w, "Borrar los datos de antes de la migración")
	esperar(t, w, "Se borrarán los datos de Notepads de antes de la migración")
	pulsarBoton(t, w, "Borrar")
	esperar(t, w, "Notepads: datos de antes borrados")
	if len(preguntadas) != 1 || !slices.Equal(preguntadas[0], []string{"notes", "hub"}) {
		t.Errorf("pregunta por %v", preguntadas)
	}
	if almacen.EsAlmacen(dir) {
		t.Error("el almacén de antes sigue")
	}
	libros, err := repo.ListNotebooks(t.Context())
	if err != nil || len(libros) != 1 || libros[0].Title != "Casa" {
		t.Fatalf("los cuadernos después de borrar: %v, %v", libros, err)
	}
	diario, err := almacen.AbrirDiario(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	var borrador string
	if ok, err := diario.Read(dueño, notas.EspacioBorradores, "nota-1", &borrador); err != nil || !ok || borrador != "a medias" {
		t.Fatalf("el borrador del editor después de borrar: %v %q %v", ok, borrador, err)
	}
}
