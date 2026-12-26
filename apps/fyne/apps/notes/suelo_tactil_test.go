// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"math"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los «ROJO DEDUCIDO» de este fichero salen de leer el código anterior y de las capturas del
// 2026-12-24: se escribieron sin ejecutar las pruebas, que van en el CI.

// TestLaCabeceraDeLaTarjetaVaAUnaAlturaConElDedo: la casilla, el asa, la chincheta, el
// recordatorio y el «…» van centrados con la línea del título, los que se pulsan miden 44
// y la cabecera no crece por ellos.
//
// ROJO DEDUCIDO con cada pieza arriba más su `baja`: la casilla caía 9 px por debajo del
// título y el «…», con sus 44, 11; y con el título de 22 de alto.
func TestLaCabeceraDeLaTarjetaVaAUnaAlturaConElDedo(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	tj := NuevaTarjeta(trInterno(t), DeNota(api.Note{ID: "a", Kind: "todo", Title: "Sí", Pinned: true}))
	tj.AlSoltar, tj.AlRenombrar, tj.AlRecordatorio = func(fyne.Position) {}, func() {}, func() {}
	tj.Recordatorio = &api.NoteReminder{NoteID: "a", DueAt: time.Now().Add(time.Hour)}
	r := test.WidgetRenderer(tj).(*tarjetaRenderer)
	tj.Resize(fyne.NewSize(361, 120))

	titulo, ok := r.titulo.(*BotonTitulo)
	if !ok {
		t.Fatalf("el título es %T", r.titulo)
	}
	centro := func(o fyne.CanvasObject) float32 { return o.Position().Y + o.Size().Height/2 }
	if s := titulo.Size(); s.Height < ui.SueloTactilBarra || s.Width < ui.SueloTactilBarra {
		t.Errorf("el título se pulsa en %v", s)
	}
	if len(r.izq) != 1 || len(r.der) != 4 {
		t.Fatalf("la cabecera lleva %d y %d piezas", len(r.izq), len(r.der))
	}
	for _, p := range append(append([]pieza{}, r.izq...), r.der...) {
		if d := centro(p.o) - centro(titulo); math.Abs(float64(d)) > 0.5 {
			t.Errorf("%T va %v px por debajo del título", p.o, d)
		}
		if _, ok := p.o.(fyne.Tappable); ok && p.o.Size().Height < ui.SueloTactilBarra {
			t.Errorf("%T se pulsa en %v", p.o, p.o.Size())
		}
	}
	cerca(t, "la cabecera con el dedo", tj.altoCabecera(335), ui.LadoIconoSM)
}

// TestLaCasillaNoSeSaleDeSuSitioConElDedo: la diana crece alrededor del cuadradito y el
// cuadradito se queda donde iba, en la tarjeta y en la columna de la marca de Tareas.
//
// VISTO EN ROJO en las capturas del 2026-12-24 (51630309089): con la etiqueta vacía en vez
// de `SinEtiqueta` se pintaba pegado a la izquierda de su diana, 14 px fuera, encima del
// borde de la tarjeta. Y el lector de pantalla no decía qué tarea era.
func TestLaCasillaNoSeSaleDeSuSitioConElDedo(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	// El punto del radio va en el centro del cuadradito, se vea o no.
	centroX := func(c *ui.Eleccion) float32 {
		for _, o := range test.WidgetRenderer(c).Objects() {
			if p, ok := o.(*canvas.Circle); ok {
				return c.Position().X + p.Position().X + p.Size().Width/2
			}
		}
		t.Fatal("la casilla no tiene cuadradito")
		return 0
	}

	tj := NuevaTarjeta(trInterno(t), DeNota(api.Note{ID: "a", Kind: "todo", Title: "Llamar al casero"}))
	r := test.WidgetRenderer(tj).(*tarjetaRenderer)
	tj.Resize(fyne.NewSize(361, 120))
	c := r.izq[0].o.(*ui.Eleccion)
	margen, _, _ := tj.geometria()
	cerca(t, "el centro de la casilla en la tarjeta", centroX(c), margen+LadoCasilla/2)
	if c.AccessibilityLabel() != "Llamar al casero" {
		t.Errorf("la casilla se anuncia como %q", c.AccessibilityLabel())
	}

	p := &Pantalla{tr: trInterno(t)}
	fila := p.filaTarea(api.Tarea{Note: api.Note{ID: "a", Kind: "todo", Title: "Llamar al casero"}}, tema.Claro)
	fila.Resize(fyne.NewSize(360, fila.MinSize().Height))
	c = nil
	recorrerInterno(fila, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Eleccion); ok {
			c = x
		}
	})
	if c == nil {
		t.Fatal("la fila de Tareas no tiene casilla")
	}
	cerca(t, "el centro de la casilla en Tareas", centroX(c), ColumnaGlifoFila/2)
}

// TestElTituloDeUnaFilaLlegaA44SinEstirarla: en Tareas y Recordatorios, con el cuaderno
// debajo del título, la fila mide lo mismo.
//
// ROJO DEDUCIDO con el botón puesto a su línea: 22 de alto.
func TestElTituloDeUnaFilaLlegaA44SinEstirarla(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	b := NuevoBotonTitulo("Llamar al casero", "text", "", nil).ConLetra(tema.TextoBase, ui.Normal)
	c := container.New(tituloDeFila{}, b)
	cerca(t, "la línea del título", c.MinSize().Height, tema.TextoBase.Linea)
	c.Resize(fyne.NewSize(200, c.MinSize().Height))
	if b.Size().Height < ui.SueloTactilBarra {
		t.Errorf("el título se pulsa en %v", b.Size())
	}
	cerca(t, "el centro del título", b.Position().Y+b.Size().Height/2, tema.TextoBase.Linea/2)
}

// TestLosFiltrosDelCuadernoSonUnaLineaEnElTelefono: los cuatro en una tira que se desplaza
// y el ojo a su derecha.
//
// ROJO DEDUCIDO con la fila que partía: el ojo salía solo en una segunda línea.
func TestLosFiltrosDelCuadernoSonUnaLineaEnElTelefono(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	p, w := montarCaptura(t, 360, 740, "columns")
	p.Repintar()
	var tira *ui.TiraDeslizable
	var ojo *ui.BotonIcono
	recorrerInterno(w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.TiraDeslizable:
			if len(x.Objetos) == len(focosDiario) {
				tira = x
			}
		case *ui.BotonIcono:
			if x.Rotulo == p.tr.T("daily.hideFinished", nil) {
				ojo = x
			}
		}
	})
	if tira == nil || ojo == nil {
		t.Fatalf("tira %v, ojo %v", tira != nil, ojo != nil)
	}
	d := fyne.CurrentApp().Driver()
	pt, po := d.AbsolutePositionForObject(tira), d.AbsolutePositionForObject(ojo)
	cerca(t, "la altura del ojo", po.Y+ojo.Size().Height/2, pt.Y+tira.Size().Height/2)
	if po.X < pt.X+tira.Size().Width {
		t.Errorf("el ojo empieza en %v y los filtros acaban en %v", po.X, pt.X+tira.Size().Width)
	}
}

// TestElDesplazadorVuelveASuSitio: la lista conservada entre repintados empieza justo bajo
// la barra también cuando pasa a colgar de `ui.RefrescarAlTirar`, que da tamaño y no sitio.
//
// ROJO DEDUCIDO sin el Move de `ui.RefrescarAlTirar`: la lista empezaba lo que mide la barra
// más abajo, y su final quedaba detrás de la captura.
func TestElDesplazadorVuelveASuSitio(t *testing.T) {
	test.NewTempApp(t)
	p, _ := montarCaptura(t, 390, 844, "columns")
	p.Repintar()
	if p.desplazador.Position().Y == 0 {
		t.Fatal("el cuaderno no lleva barra encima: la prueba no comprueba nada")
	}
	t.Cleanup(ui.MovilDePrueba(true))
	p.Repintar()
	if y := p.desplazador.Position().Y; y != 0 {
		t.Errorf("la lista queda corrida %v px", y)
	}
}

// TestElConmutadorDeLaCapturaNoCambiaDeAncho: raya o casilla, el botón mide lo mismo, y 44
// por lado con el dedo.
//
// ROJO DEDUCIDO con la marca suelta: 22 de ancho con la raya y 28 con la casilla.
func TestElConmutadorDeLaCapturaNoCambiaDeAncho(t *testing.T) {
	test.NewTempApp(t)
	p, _ := montarCaptura(t, 390, 844, "list")
	medir := func(tipo string) fyne.Size {
		p.tipoCaptura = tipo
		var m fyne.Size
		recorrerInterno(p.capturaDiaria(tema.Claro, false), func(o fyne.CanvasObject) {
			if x, ok := o.(*Opcion); ok && x.Rotulo == p.tr.T("note.newTodo", nil) {
				m = x.MinSize()
			}
		})
		return m
	}
	if raya, casilla := medir("text"), medir("todo"); raya != casilla || raya.Width != ui.LadoIconoMD {
		t.Errorf("con el ratón mide %v con la raya y %v con la casilla", raya, casilla)
	}
	t.Cleanup(ui.TactilDePrueba(true))
	if m := medir("text"); m != fyne.NewSquareSize(ui.SueloTactilBarra) {
		t.Errorf("con el dedo mide %v", m)
	}
}

// TestElFiltroDelCuadernoLlegaA44ConElDedo, como la ✕ que lleva al lado.
//
// ROJO DEDUCIDO sin el suelo de `ui.AltoCampo` en `CampoSM`: 24.
func TestElFiltroDelCuadernoLlegaA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	if h := NuevaBarra(trInterno(t)).campoFiltro().MinSize().Height; h < ui.SueloTactilBarra {
		t.Errorf("el filtro mide %v de alto", h)
	}
}

// TestUnaPaginaEnElTelefonoLlevaElMargenDelTelefono: los 16 de la barra y del diario.
//
// ROJO DEDUCIDO mirando el ancho del panel: a 393, 24.
func TestUnaPaginaEnElTelefonoLlevaElMargenDelTelefono(t *testing.T) {
	test.NewTempApp(t)
	o := canvas.NewRectangle(tema.Color("surface", tema.Claro))
	w := test.NewWindow(container.New(columnaPagina{}, o))
	w.SetPadded(false)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(393, 852))
	cerca(t, "el margen de la página", o.Position().X, tema.Espacio(4))
}

// TestEnElTelefonoLosBotonesDeLaPapeleraVanDebajo: el nombre de la nota se queda con la
// fila entera.
//
// ROJO DEDUCIDO con los dos botones al lado: a 360 el nombre medía 120 px.
func TestEnElTelefonoLosBotonesDeLaPapeleraVanDebajo(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	w.SetPadded(false)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(360, 740))
	p := NuevaPapelera(trInterno(t))
	p.purgas = map[string]*ui.Boton{}
	w.SetContent(p.fila(DeNota(api.Note{ID: "a", Kind: "text", Title: "Presupuesto de la mudanza"}), tema.Claro))
	w.Resize(fyne.NewSize(360, 740))
	var nombre *ui.Parrafo
	recorrerInterno(w.Content(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Parrafo); ok && nombre == nil {
			nombre = x
		}
	})
	if nombre == nil || nombre.Size().Width < 280 {
		t.Fatalf("el nombre de la nota no tiene la fila entera: %+v", nombre)
	}
}

// TestUnaColumnaVaciaOcupaPocoEnElTelefono: ahí van una debajo de otra.
//
// ROJO DEDUCIDO con los 64 de siempre.
func TestUnaColumnaVaciaOcupaPocoEnElTelefono(t *testing.T) {
	for ancho, quiero := range map[float32]float32{390: tema.Espacio(11), 1280: tema.Espacio(16), 0: tema.Espacio(16)} {
		cv := &columnaVirtual{l: &Lienzo{AnchoVentana: ancho}, destino: true}
		cerca(t, "la columna vacía", cv.AltoCon(nil, 300), quiero)
	}
}

// TestLaPaletaDeColorDelTextoLlegaA44ConElDedo: los ocho colores y «por defecto».
//
// ROJO DEDUCIDO con las muestras de 28 y la rejilla al ancho del rótulo de arriba.
func TestLaPaletaDeColorDelTextoLlegaA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	ed := NuevoEditorNota(trInterno(t), Leer("<p>hola</p>"), "")
	w := test.NewWindow(ed)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(390, 844))
	ed.paletaColor(ed)
	muestras := 0
	recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *Muestra:
			muestras++
			if s := x.Size(); s.Width < ui.SueloTactilBarra || s.Height < ui.SueloTactilBarra {
				t.Errorf("la muestra %s mide %v", x.Rotulo, s)
			}
		case *Opcion:
			if h := x.Size().Height; h < ui.SueloTactilBarra {
				t.Errorf("«%s» mide %v de alto", x.Rotulo, h)
			}
		}
	})
	if muestras != len(ColoresTexto) {
		t.Errorf("la paleta enseña %d colores", muestras)
	}
}

// TestElNombreDeUnCuadernoArchivadoLlegaA44ConElDedo: es lo que lo abre.
//
// ROJO DEDUCIDO sin `Fila`: 22 de alto.
func TestElNombreDeUnCuadernoArchivadoLlegaA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	a := &Archivo{tr: trInterno(t), Cuadernos: []Cuaderno{{ID: "c1", Titulo: "Viejo"}}}
	hay := false
	recorrerInterno(a.Objeto(tema.Claro), func(o fyne.CanvasObject) {
		if x, ok := o.(*Opcion); ok && x.Rotulo == "Viejo" {
			hay = true
			if h := x.MinSize().Height; h < ui.SueloTactilBarra {
				t.Errorf("mide %v de alto", h)
			}
		}
	})
	if !hay {
		t.Error("el archivo no enseña el cuaderno")
	}
}

// TestLaFilaDePaginaAguantaElCambioDeForma: una fila de página se repinta al pasar de Marco
// a Carril antes de que la página se rehaga, y su color tiene que existir en las dos.
//
// ROJO DEDUCIDO con `ui.FondoHoja()`: es el pánico que se vio en la tira de estados de ERP.
func TestLaFilaDePaginaAguantaElCambioDeForma(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(func() { tema.FormaDeLosGuardianes() })
	tema.ElegirForma("marco")
	o := filaDePagina(NuevaOpcion("Mudanza", canvas.NewText("Mudanza", tema.Color("text", tema.Claro)), nil))
	r := test.WidgetRenderer(o)
	tema.ElegirForma("carril")
	r.Refresh()
}
