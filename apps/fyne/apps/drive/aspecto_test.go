// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLosGlifosDelPieDeDetallesSeVen: «Historial de versiones» y «Compartir» son
// secundarios, de CONTORNO (`bg-surface text-text`), y su glifo va en la tinta de su
// rótulo, en claro y en oscuro.
//
// VISTO EN ROJO (2026-11-29): llevaban `on-primary`, de cuando el secundario era el
// relleno de marca. En claro era blanco sobre blanco: los dos botones salían con el
// hueco del glifo vacío.
func TestLosGlifosDelPieDeDetallesSeVen(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		srv, _ := servicioDetalles(t, 0)
		p := pantallaDePrueba(t, srv)
		p.raizID = "raiz"
		p.win.SetContent(p.Objeto())
		p.win.Resize(fyne.NewSize(1280, 800))
		dd := &dialogoDetalles{p: p, el: Elemento{ID: "f1", Nombre: "acta.odt"}}
		v := p.variante()
		tinta, relleno := tema.Color("text", v), tema.Color("surface", v)
		var vistos int
		for _, o := range dd.pie().(*fyne.Container).Objects {
			b, es := o.(*ui.Boton)
			if !es || b.Variante != ui.Secundario || b.Glifo == nil {
				continue
			}
			vistos++
			if got := b.Glifo.Tinta(); got != tinta {
				t.Errorf("%s: el glifo de «%s» es %v y su rótulo %v", modo, b.Texto, got, tinta)
			}
			if got := b.Glifo.Tinta(); got == relleno {
				t.Errorf("%s: el glifo de «%s» es del color de su relleno (%v): no se ve", modo, b.Texto, relleno)
			}
		}
		if vistos != 2 {
			t.Errorf("%s: el pie de un fichero lleva %d atajos con glifo y son dos", modo, vistos)
		}
	}
}

// TestLaPapeleraNoEscondeElNombreEnElTelefono: `flex-wrap` con el nombre en `basis-40`.
// Si «Restaurar» y «Eliminar definitivamente» no caben junto a 160 px de nombre, bajan a
// un segundo renglón y el nombre se queda con el ancho entero; la fila crece lo que
// ocupan, y la lista con ella. En escritorio, un renglón, como estaba.
//
// VISTO EN ROJO con `envuelve` siempre a false: a 336 px de fila el nombre se quedaba
// con 0 px, y no se sabía qué se estaba restaurando.
func TestLaPapeleraNoEscondeElNombreEnElTelefono(t *testing.T) {
	tr := traductor(t)
	hoy := time.Date(2026, 9, 6, 9, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		ventana float32
		debajo  bool
	}{{360, true}, {1280, false}} {
		p := NuevaVistaPapelera(tr)
		p.Fase, p.Ahora, p.Ventana = Exito, hoy, c.ventana
		p.Elementos = []Elemento{{ID: "f1", Nombre: "Notas de la reunión.md", Tamano: 4096, Modificado: hoy}}
		caja := p.fila(tema.Claro, p.Elementos[0]).(*fyne.Container)
		f := caja.Layout.(*filaPapelera)
		ancho := ui.AnchoHoja(c.ventana, ui.AnchoMenu(false), 0) - 2*canalonLista(c.ventana)
		if got := f.envuelve(ancho); got != c.debajo {
			t.Fatalf("a %v los botones bajan=%v y tocaba %v", c.ventana, got, c.debajo)
		}
		alto := f.alto(ancho)
		caja.Resize(fyne.NewSize(ancho, alto))

		natural := ui.Medir(f.completo, tema.TextoBase, ui.Medio).Width
		if got := ui.Medir(f.nombre.Text, tema.TextoBase, ui.Medio).Width; got < natural-0.01 {
			t.Errorf("a %v el nombre se pinta como %q (%v px) y entero mide %v", c.ventana, f.nombre.Text, got, natural)
		}
		finNombre := f.nombre.Position().Y + tema.TextoBase.Linea
		for _, b := range f.botones {
			if fin := b.Position().X + b.Size().Width; fin > ancho-ui.MargenFila+0.01 {
				t.Errorf("a %v «%s» acaba en x = %v, fuera de la fila (%v)", c.ventana, b.Texto, fin, ancho-ui.MargenFila)
			}
			if debajo := b.Position().Y >= finNombre; debajo != c.debajo {
				t.Errorf("a %v «%s» va debajo del nombre=%v y tocaba %v", c.ventana, b.Texto, debajo, c.debajo)
			}
			if fin := b.Position().Y + b.Size().Height; fin > alto-tema.Borde+0.01 {
				t.Errorf("a %v «%s» acaba en y = %v y la fila mide %v", c.ventana, b.Texto, fin, alto)
			}
		}
		if !c.debajo && alto != MedidaFilaPapelera() {
			t.Errorf("a %v la fila mide %v y en un renglón son %v", c.ventana, alto, MedidaFilaPapelera())
		}
		if c.debajo && alto <= MedidaFilaPapelera() {
			t.Errorf("a %v la fila mide %v y con los botones debajo pide más que %v", c.ventana, alto, MedidaFilaPapelera())
		}
	}
}

// TestLaPapeleraDiceEnteroHastaCuandoSeGuarda: lo borrado sin retención dice que no se borra
// solo, como en la web, menos donde no se puede eliminar del todo; y en el teléfono, en
// cualquier idioma, el plazo se lee entero en los renglones que haga falta.
//
// VISTO EN ROJO: la frase estaba en los catálogos y nadie la decía, y la cuenta atrás se
// cortaba a 360.
func TestLaPapeleraDiceEnteroHastaCuandoSeGuarda(t *testing.T) {
	ahora := time.Date(2026, 9, 6, 9, 0, 0, 0, time.UTC)
	borrado := ahora.Add(-time.Hour)
	fichero := []api.File{{ID: "f1", Name: "Notas.md", SizeBytes: 1536, DeletedAt: &borrado}}
	seQueda := DePapelera(api.DriveTrash{Files: fichero})[0]
	conPlazo := DePapelera(api.DriveTrash{Files: fichero, RetentionSeconds: 30 * 24 * 3600})[0]
	sinFecha := DePapelera(api.DriveTrash{Files: []api.File{{ID: "f1", Name: "Notas.md"}}})[0]
	for _, locale := range i18n.Locales {
		tr, err := i18n.New(locale, i18n.Common(), catalogos.Drive())
		if err != nil {
			t.Fatal(err)
		}
		p := NuevaVistaPapelera(tr)
		p.Fase, p.Ahora = Exito, ahora
		if f := p.frasePurga(seQueda); f != tr.T("purge.never", nil) {
			t.Errorf("%s: sin retención dice %q", locale, f)
		}
		if f := p.frasePurga(sinFecha); f != "" {
			t.Errorf("%s: sin saber cuándo se borró dice %q", locale, f)
		}
		p.SinPurga = true
		if f := p.frasePurga(seQueda); f != "" {
			t.Errorf("%s: donde no se puede eliminar dice %q", locale, f)
		}
		p.SinPurga = false
		for _, e := range []Elemento{seQueda, conPlazo} {
			for _, ventana := range []float32{320, 360, 1280} {
				caja := p.fila(tema.Claro, e).(*fyne.Container)
				f := caja.Layout.(*filaPapelera)
				ancho := ui.AnchoHoja(ventana, ui.AnchoMenu(false), 0) - 2*CanalonLista
				caja.Resize(fyne.NewSize(ancho, f.alto(ancho)))
				var dicho []string
				fin := float32(0)
				for _, l := range f.meta {
					if l.Text == "" {
						continue
					}
					dicho = append(dicho, l.Text)
					fin = l.Position().Y + tema.TextoXS.Linea
				}
				if got := strings.Join(dicho, " "); got != p.meta(e) {
					t.Errorf("%s a %v: se lee %q y es %q", locale, ventana, got, p.meta(e))
				}
				if b := f.botones[0].Position().Y; ventana < 400 && fin > b {
					t.Errorf("%s a %v: la meta acaba en y = %v y los botones empiezan en %v", locale, ventana, fin, b)
				}
			}
		}
	}
}

// TestLaCabeceraDeSeccionVaEnUnaFilaEnElTelefono: el renglón de ayuda de «Recientes»,
// «Destacados» y la Papelera va desde `sm:` (640); en el teléfono no cabe y la cabecera
// se queda en el glifo y el título.
//
// VISTO EN ROJO sin el corte: a 360 decía «Los archivos que has subido o modificado
// hace p…».
func TestLaCabeceraDeSeccionVaEnUnaFilaEnElTelefono(t *testing.T) {
	const ayuda = "Lo que borras se queda aquí."
	for ventana, quiero := range map[float32]string{0: ayuda, 360: "", 639: "", 640: ayuda, 1280: ayuda} {
		if got := subtituloDeSeccion(ventana, ayuda); got != quiero {
			t.Errorf("a %v el renglón de ayuda es %q y tocaba %q", ventana, got, quiero)
		}
	}
}
