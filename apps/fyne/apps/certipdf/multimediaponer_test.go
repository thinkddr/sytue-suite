// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

const videoMinimo = "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"

// Se dibuja dónde va, se elige el fichero y queda elegido; se mueve, se le pone portada y se
// quita, con el ratón y con el teclado.
func TestPonerUnVideoEnLaPagina(t *testing.T) {
	antesMedio, antesImagen := elegirMedio, elegirImagen
	t.Cleanup(func() { elegirMedio, elegirImagen = antesMedio, antesImagen })
	var fallo error
	elegirMedio = func(_ string, listo func(string, []byte, error)) { listo("clase.mp4", []byte(videoMinimo), fallo) }
	portada := pngLiso(t, 8, 4)
	elegirImagen = func(_ string, listo func([]byte)) { listo(portada) }

	w := pdfsimple.Nuevo()
	w.Texto("con vídeo", "F1", 12)
	p, v, caja, listo := abrirConMotor(t, w.Bytes())
	elegir(p, PonerMultimedia)
	if p.franjaMedios() == nil {
		t.Error("no dice qué se hace")
	}
	visto := p.Contenido
	hecho := func(veces int32) []motor.Multimedia {
		t.Helper()
		esperarQue(t, listo, "guardar y volver a leer", func() bool {
			return caja.guardados.Load() == veces && !p.Trabajando && p.Contenido != nil && p.Contenido != visto
		})
		if p.Error != "" {
			t.Fatal(p.Error)
		}
		visto = p.Contenido
		return visto.Multimedia
	}
	h := p.hojas[0]
	h.AlGesto(h, Gesto{Desde: enHoja(p, 100, 500), Hasta: enHoja(p, 300, 400)}, true)
	ms := hecho(1)
	if len(ms) != 1 || ms[0].Nombre != "clase.mp4" || !casiRect(ms[0].Rect, Rect{100, 400, 300, 500}) {
		t.Fatalf("%+v", ms)
	}
	h = p.hojas[0]
	if h.marco == nil || h.marco.nombre != "clase.mp4" || len(h.medios) != 1 {
		t.Fatal("el recién puesto no queda elegido")
	}

	// Con el ratón se coge y se mueve; fuera de él se suelta.
	desde := enHoja(p, 200, 450)
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 20)}, true)
	if ms = hecho(2); !casiRect(ms[0].Rect, Rect{130, 380, 330, 480}) {
		t.Errorf("queda en %v", ms[0].Rect)
	}
	h = p.hojas[0]
	pulsarOpcion(t, h.marco, "Imagen de portada…")
	if ms = hecho(3); !casiRect(ms[0].Rect, Rect{130, 380, 330, 480}) {
		t.Errorf("la portada lo mueve a %v", ms[0].Rect)
	}

	// Uno demasiado grande lo dice y no pone nada.
	fallo = errAdjuntoGrande
	p.ponerMedioEnElCentro()
	if p.Error == "" || p.Trabajando {
		t.Error("no dice que es demasiado grande")
	}
	fallo, p.Error = nil, ""

	// Con el teclado: se llega a él, se elige, y Supr lo quita.
	p.elegirElMedio("")
	h = p.hojas[0]
	h.medios[0].(*enlaceHoja).AlPulsar()
	if h.marco == nil {
		t.Fatal("Intro no lo elige")
	}
	v.Canvas().Focus(h.marco)
	h.marco.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if ms = hecho(4); len(ms) != 0 || p.hojas[0].marco != nil {
		t.Errorf("sigue: %+v", ms)
	}
}

// Lo que pone un enlace o un botón ni se elige ni se quita, y lo que no se guarda se dice.
func TestElMedioDeUnEnlaceNoSeCambia(t *testing.T) {
	p, _, caja, listo := abrirConMotor(t, pdfConMultimedia())
	for i := range p.Contenido.Multimedia {
		if !p.Contenido.Multimedia[i].Fijo {
			t.Fatal("se esperaban fijos: sus anotaciones van escritas dentro de la página")
		}
	}
	elegir(p, PonerMultimedia)
	h := p.hojas[0]
	if len(h.medios) != 0 || p.gestoSobreMedio(h, Gesto{Desde: enHoja(p, 50, 150), Hasta: enHoja(p, 50, 150)}, true) {
		t.Error("se deja elegir")
	}
	p.Contenido.Multimedia[0].Fijo = false
	id := p.Contenido.Multimedia[0].ID
	caja.falla = errors.New("sin sitio")
	p.elegirElMedio(id)
	p.quitarMedio(p.Contenido.Multimedia[0], nil)
	esperarQue(t, listo, "fallar", func() bool { return p.Error != "" })
	if p.medio != id {
		t.Error("se suelta sin haberse quitado")
	}
}

// El marco sale solo en la hoja del elegido, el recién puesto es el último de su página, y
// mientras se guarda no se coge ninguno.
func TestElMedioElegidoEsElDeSuHoja(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	p.Contenido.Multimedia = []motor.Multimedia{
		{ID: "a", Pagina: 0, Rect: Rect{100, 400, 300, 500}}, {ID: "b", Pagina: 0, Rect: Rect{100, 400, 300, 500}}, {ID: "c", Pagina: 1, Rect: Rect{100, 400, 300, 500}},
	}
	p.medioNuevo = 1
	p.elegirElMedioNuevo(p.Contenido)
	if p.medio != "b" {
		t.Errorf("elige el %q", p.medio)
	}
	h := p.hojas[0]
	if p.marcoDeMedio(h) == nil || p.marcoDeMedio(&Hoja{pagina: p.Contenido.Paginas[1]}) != nil {
		t.Error("el marco no sale en su hoja, o sale en otra")
	}
	p.medio, p.Trabajando = "", true
	if g := enHoja(p, 200, 450); !p.gestoSobreMedio(h, Gesto{Desde: g, Hasta: g}, true) || p.medio != "" {
		t.Errorf("mientras se guarda se coge el %q", p.medio)
	}
}
