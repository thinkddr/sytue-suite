// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"os"
	"strings"
	"testing"
)

// One abre los repositorios de Notes, Bases y el ERP con el plan que comparte con la app
// de cada uno (cifrado, planesCompartidos en sesion) y sin aviso de escritura —no escribe
// en ellos y su widget no es el suyo—; su portada y su widget leen la actividad de lo que
// monta (api.HubConPrivados, fuentes.DeOne), y la portada la vuelve a pedir al abrir o
// cerrar uno. Sin esto, con la cuenta fuera del servidor, esa actividad no salía.
//
// VISTO EN ROJO (2026-12-06): pasándole s.AvisarEscritura al plan de Bases, «One abre
// sus repositorios sin `cifrado.NewBasesApplicationPlan(ctx, resources, s, nil)`»; y con
// la Vista sobre s.Hub, «main.go no dice `Con(actividad)`» (hoy seccion.go, desde que el Hub es una sección).
func TestOneLeeLaActividadDeLosRepositoriosQueAbre(t *testing.T) {
	leer := func(fichero string) string {
		t.Helper()
		texto, err := os.ReadFile(fichero)
		if err != nil {
			t.Fatal(err)
		}
		return string(texto)
	}
	actividad := leer("actividad.go")
	for _, llamada := range []string{
		"cifrado.NewNotesApplicationPlan(ctx, resources, s, nil, privateNotes.New)",
		"cifrado.NewBasesApplicationPlan(ctx, resources, s, nil)",
		"cifrado.NewERPApplicationPlan(ctx, resources, s, idioma, nil)",
		"actividad.Poner(producto, lector(repository))",
	} {
		if !strings.Contains(actividad, llamada) {
			t.Errorf("One abre sus repositorios sin `%s`", llamada)
		}
	}
	principal := leer("seccion.go")
	for _, trozo := range []string{
		"Con(actividad)",
		"actividad.AlCambiar(v.RecargarReciente)",
		"fuentes.DeOne{Calendario: cal, Recientes: actividad}",
		"AbrirHit: v.AbrirHit",
	} {
		if !strings.Contains(principal, trozo) {
			t.Errorf("seccion.go no dice `%s`", trozo)
		}
	}
}
