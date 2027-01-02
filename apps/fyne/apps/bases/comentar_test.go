// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// cerrarDialogo cierra el que esté abierto encima.
func cerrarDialogo(t *testing.T, w fyne.Window) {
	t.Helper()
	var d *ui.Dialogo
	enCapas(w, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Dialogo); ok {
			d = x
		}
	})
	if d == nil {
		t.Fatal("no hay ningún diálogo abierto")
	}
	d.Cerrar()
}

// TestLosComentariosSeAbrenDesdeLaTabla: la fila de la rejilla y las tarjetas del tablero y de
// la galería llevan su botón, también para quien solo lee; no hace falta abrir la ficha.
//
// VISTO EN ROJO quitando cada uno de los tres botones.
func TestLosComentariosSeAbrenDesdeLaTabla(t *testing.T) {
	f := nuevoFalso(2)
	f.rol = "viewer"
	f.comentarios = []m{{"id": "c1", "record_id": "r002", "author_sub": "u2", "author_name": "Bea", "body": "Falta su contrato", "created_at": "2026-10-05T09:00:00Z"}}
	f.vistas["t1"] = []m{
		{"id": "vk", "table_id": "t1", "name": "Por nivel", "kind": "kanban", "config": m{"group_by": "niv"}},
		{"id": "vg", "table_id": "t1", "name": "Fotos", "kind": "gallery", "config": m{}},
	}
	_, w := abrir(t, f)
	for _, x := range []struct{ donde, vista, boton string }{
		{"la fila", "", "Comentarios de Fila 2"},
		{"la tarjeta del tablero", "Por nivel · Tablero", "Comentarios de Persona 2"},
		{"la tarjeta de la galería", "Fotos · Galería", "Comentarios de Persona 2"},
	} {
		if x.vista != "" {
			elegir(t, w, "Vistas", x.vista)
		}
		pulsar(t, w, x.boton)
		if got := textos(w); !strings.Contains(got, "Falta su contrato") {
			t.Errorf("%s no abre los comentarios de su registro:\n%s", x.donde, got)
		}
		capturar(t, w, "comentar-desde-"+strings.ReplaceAll(x.donde, " ", "-"))
		cerrarDialogo(t, w)
	}
}

// TestLaGaleriaDiceQuienEsta: quien tiene abierto el registro sale al pie de su tarjeta, como
// en el tablero.
//
// VISTO EN ROJO sin el pie de los presentes.
func TestLaGaleriaDiceQuienEsta(t *testing.T) {
	f := nuevoFalso(2)
	f.vistas["t1"] = []m{{"id": "vg", "table_id": "t1", "name": "Fotos", "kind": "gallery", "config": m{}}}
	p, w := abrir(t, f)
	elegir(t, w, "Vistas", "Fotos · Galería")
	if strings.Contains(textos(w), "está aquí") {
		t.Fatal("dice que hay alguien antes de que llegue nadie")
	}
	suyo := p.abierta.rt
	p.abierta.rt = &enVivo{presentes: []api.BasesPresence{{Conn: "otra", Name: "Bea", TableID: "t1", RecordID: "r002"}}}
	p.Repintar()
	if n := strings.Count(textos(w), "Bea está aquí"); n != 1 {
		t.Errorf("«Bea está aquí» sale %d veces:\n%s", n, textos(w))
	}
	capturar(t, w, "galeria-presentes")
	p.abierta.rt = suyo
}

// TestQuienSoloLeeVeLasOpcionesEnSuColor: en la ficha, una elección sale con su insignia, y la
// que ya no es del campo lo dice.
//
// VISTO EN ROJO con el texto de antes.
func TestQuienSoloLeeVeLasOpcionesEnSuColor(t *testing.T) {
	f := nuevoFalso(1)
	f.rol = "viewer"
	datos := f.registros["t1"][0]["data"].(m)
	datos["niv"], datos["eti"] = "Plata", []string{"vip", "antiguo"}
	_, w := abrir(t, f)
	pulsar(t, w, "Abrir la fila 1")
	campo := api.BasesField{Kind: api.BasesKindSelect, Choices: []string{"Oro", "Plata"}}
	tonos := map[string]ui.Tono{}
	enCapas(w, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Insignia); ok {
			tonos[x.Texto] = x.Tono
		}
	})
	if tono, hay := tonos["Plata"]; !hay || tono != tonoDeOpcion(campo, "Plata") {
		t.Errorf("«Plata» no sale con su color: %v", tonos)
	}
	if _, hay := tonos["vip"]; !hay {
		t.Errorf("la selección múltiple no sale con insignias: %v", tonos)
	}
	if tono, hay := tonos["antiguo · opción retirada"]; !hay || tono != ui.InsigniaNeutra {
		t.Errorf("la opción retirada no lo dice: %v", tonos)
	}
	capturar(t, w, "ficha-de-lectura")
}
