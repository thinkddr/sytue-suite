// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"context"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	basesSQLite "git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// Bases también pasó su almacén a SQLite (`local/tablas`): migrado, Ajustes → Datos lo
// ofrece, pide cerrar el Hub (que lo lee) y lo borra sin tocar las bases.
// VISTO EN ROJO (2026-12-06): sin la entrada de Bases en antesDeLaMigracion, «la
// ventana no dice "Dashboards: lo de antes ocupa"» con lo de antes migrado y presente.
func TestBorrarLasBasesDeAntesDesdeAjustes(t *testing.T) {
	t.Setenv("SYTUE_IDIOMA", "es")
	l, w := appConDatosDePrueba(t)
	l.Espacio.ID = "instalacion-1"
	dir := l.Espacio.Rutas.Producto("bases")
	rec, err := almacen.Abrir(context.Background(), dir, "bases", l.Espacio.ID)
	if err != nil {
		t.Fatal(err)
	}
	viejo, err := bases.New(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.Preparar(t.Context(), viejo); err != nil {
		t.Fatal(err)
	}
	if _, err := viejo.CreateBase(t.Context(), "Tienda"); err != nil {
		t.Fatal(err)
	}
	viejo.Close()
	rec.Cerrar()
	repo, err := basesSQLite.AbrirRepositorio(t.Context(), dir, l.Espacio.ID, basesSQLite.Opciones{})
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
	esperar(t, w, "Dashboards: lo de antes ocupa")
	pulsarBoton(t, w, "Borrar los datos de antes de la migración")
	esperar(t, w, "Se borrarán los datos de Dashboards de antes de la migración")
	pulsarBoton(t, w, "Borrar")
	esperar(t, w, "Dashboards: datos de antes borrados")
	if len(preguntadas) != 1 || !slices.Equal(preguntadas[0], []string{"bases", "hub"}) {
		t.Errorf("pregunta por %v", preguntadas)
	}
	if almacen.EsAlmacen(dir) {
		t.Error("el almacén de antes sigue")
	}
	bs, err := repo.ListBases(t.Context())
	if err != nil || len(bs) != 1 || bs[0].Name != "Tienda" {
		t.Fatalf("las bases después de borrar: %v, %v", bs, err)
	}
}
