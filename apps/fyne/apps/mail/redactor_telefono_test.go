// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// El redactor en el teléfono: a toda la altura, y con el teclado fuera se sigue viendo lo que
// se escribe (`tallOnPhone` y las clases `max-md:` de RichTextEditor.tsx).

func redactorEn(t *testing.T, ventana fyne.Size, texto string) (*redaccion, fyne.Window) {
	t.Helper()
	b, w, _ := buzonConVentana(t, servicioConTodas(), ventana)
	b.abrirRedactor(Borrador{Para: "grace@example.org, ", Cuerpo: texto})
	return b.redaccion, w
}

// altoCuerpo es lo que ocupa el cuerpo en la columna, con su relleno.
func altoCuerpo(r *Redactor) float32 {
	return r.cuerpo.Size().Height + 2*rellenoCuerpoY - 2*notes.PYZonaEd
}

// renglonVisible dice si el renglón del cursor se ve entero en el cuerpo y en el diálogo.
func renglonVisible(rd *redaccion) bool {
	en := fyne.CurrentApp().Driver().AbsolutePositionForObject
	arriba := en(rd.r.cuerpo.Content).Y + rd.r.renglon.arriba
	for _, s := range []fyne.CanvasObject{rd.r.cuerpo, rd.d.Desplazador()} {
		if arriba < en(s).Y || arriba+rd.r.renglon.alto > en(s).Y+s.Size().Height {
			return false
		}
	}
	return true
}

func TestElRedactorLlenaElTelefono(t *testing.T) {
	largo := strings.Repeat("Una línea del mensaje\n", 60)
	for _, x := range []struct {
		que     string
		ventana fyne.Size
		texto   string
		lleno   bool
	}{
		{"390 vacío", fyne.NewSize(390, 744), "", true},
		{"390 largo", fyne.NewSize(390, 744), largo, true},
		{"320 vacío", fyne.NewSize(320, 568), "", true},
		{"escritorio", fyne.NewSize(1280, 744), "", false},
	} {
		dedo := ui.TactilDePrueba(x.lleno)
		t.Cleanup(dedo)
		rd, w := redactorEn(t, x.ventana, x.texto)
		w.Canvas().Unfocus() // en reposo: con el foco, el cuerpo pide su 40 %
		rd.r.relayout()
		s := rd.d.Desplazador()
		if lleno := rd.d.Size().Height == x.ventana.Height-ui.HuecoHoja; lleno != x.lleno {
			t.Errorf("%s: la hoja mide %v de %v", x.que, rd.d.Size().Height, x.ventana.Height)
		}
		// Solo se desplaza si ni con el cuerpo en su mínimo cabe lo demás.
		if sobra := s.Content.MinSize().Height - s.Size().Height; sobra > 0.5 && altoCuerpo(rd.r) > minCuerpo/2 {
			t.Errorf("%s: en reposo el diálogo se desplaza %v px y el cuerpo mide %v", x.que, sobra, altoCuerpo(rd.r))
		}
		if !x.lleno {
			if altoCuerpo(rd.r) != minCuerpo {
				t.Errorf("%s: el cuerpo mide %v; quiero %v", x.que, altoCuerpo(rd.r), minCuerpo)
			}
			continue
		}
		// El cuerpo es lo último de la columna y llega hasta su final.
		if fin := rd.r.cuerpo.Position().Y - rellenoCuerpoY + notes.PYZonaEd + altoCuerpo(rd.r); fin < rd.r.contenedor.Size().Height-0.5 {
			t.Errorf("%s: bajo el cuerpo quedan %v px", x.que, rd.r.contenedor.Size().Height-fin)
		}
	}
}

// Tumbado, las salidas caben al lado de las herramientas y el pie es de una fila
// (`max-md:basis-64`); de pie bajan a la suya. «Enviar» llena lo que queda en las dos.
func TestElPieDelRedactorEnElTelefono(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	for _, x := range []struct {
		ventana fyne.Size
		filas   int
	}{{fyne.NewSize(390, 744), 2}, {fyne.NewSize(744, 360), 1}} {
		rd, _ := redactorEn(t, x.ventana, "")
		en := fyne.CurrentApp().Driver().AbsolutePositionForObject
		centro := func(o fyne.CanvasObject) float32 { return en(o).Y + o.Size().Height/2 }
		filas := 1
		if centro(rd.enviar) != centro(rd.adjuntar) {
			filas = 2
		}
		if filas != x.filas {
			t.Errorf("a %v el pie tiene %d filas; quiero %d", x.ventana.Width, filas, x.filas)
		}
		if fin, borde := en(rd.enviar).X+rd.enviar.Size().Width, en(rd.cajaPie).X+rd.cajaPie.Size().Width; fin != borde {
			t.Errorf("a %v «Enviar» acaba en %v; quiero %v", x.ventana.Width, fin, borde)
		}
		if junto := en(rd.guardar).X + rd.guardar.Size().Width + huecoSalidas; en(rd.enviar).X != junto {
			t.Errorf("a %v «Enviar» empieza en %v; quiero %v, junto a «Guardar»", x.ventana.Width, en(rd.enviar).X, junto)
		}
	}
}

// Tocar el cuerpo saca el teclado: la hoja se apoya en él, «Enviar» incluido, y el renglón en
// el que se escribe queda a la vista.
func TestElRedactorConElTecladoDelTelefono(t *testing.T) {
	defer ui.MovilDePrueba(true)()
	defer ui.TactilDePrueba(true)()
	var alto atomic.Int32
	antes := ui.AltoTeclado
	ui.AltoTeclado = func(fyne.Canvas) float32 { return float32(alto.Load()) }
	t.Cleanup(func() { ui.AltoTeclado = antes })

	rd, w := redactorEn(t, fyne.NewSize(390, 744), strings.Repeat("Una línea del mensaje\n", 60))
	t.Cleanup(rd.d.Cerrar)
	alto.Store(300)
	w.Canvas().Focus(rd.r.rico.Zona())
	en := fyne.CurrentApp().Driver().AbsolutePositionForObject
	// De sobra: solo se agota si el teclado no aparta «Enviar». Con `-race` y la máquina ocupada, 3 s no bastaron.
	plazo := time.Now().Add(30 * time.Second)
	for fin := float32(0); ; time.Sleep(10 * time.Millisecond) {
		fyne.DoAndWait(func() { fin = en(rd.enviar).Y + rd.enviar.Size().Height })
		if fin <= 744-300 {
			break
		}
		if time.Now().After(plazo) {
			t.Fatalf("«Enviar» acaba en %v, debajo del teclado (desde 444)", fin)
		}
	}
	fyne.DoAndWait(func() {
		if quiero := parteEscribiendo * 444; altoCuerpo(rd.r) < quiero {
			t.Errorf("escribiendo, el cuerpo mide %v; quiero %v", altoCuerpo(rd.r), quiero)
		}
		if !renglonVisible(rd) {
			t.Error("al salir el teclado, el renglón del cursor no se ve")
		}
		rd.r.rico.Zona().TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
		rd.r.rico.Zona().TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
		if !renglonVisible(rd) {
			t.Error("al bajar por el mensaje, el renglón del cursor no se ve")
		}
		// Quien sube a mirar «Para» y sigue escribiendo vuelve a ver lo que escribe.
		rd.d.Desplazador().ScrollToTop()
		rd.r.rico.Zona().TypedRune('x')
		if !renglonVisible(rd) {
			t.Error("al seguir escribiendo desde arriba del diálogo, el renglón del cursor no se ve")
		}
	})
}
