// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// pantallaConPanel monta la pantalla a 1280×800 con el documento de la medida y abre el
// panel pedido, como hace quien pulsa su pestaña.
func pantallaConPanel(t *testing.T, a PanelActivo) (*Pantalla, fyne.Window) {
	t.Helper()
	return pantallaConDocumento(t, documentoDePrueba(), a)
}

// pantallaConDocumento es pantallaConPanel con otro documento.
func pantallaConDocumento(t *testing.T, c *Contenido, a PanelActivo) (*Pantalla, fyne.Window) {
	t.Helper()
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	p.PonerContenido(c)
	p.panel.Abrir(a)
	w.Resize(fyne.NewSize(1280, 801))
	w.Resize(fyne.NewSize(1280, 800))
	return p, w
}

func cerca(t *testing.T, que string, got, quiero float32) {
	t.Helper()
	if math.Abs(float64(got-quiero)) > 0.05 {
		t.Errorf("%s: %g; la web, %g", que, got, quiero)
	}
}

// TestLosComentariosSeColocanComoEnLaWeb: Paneles.tsx real en Chromium, CSS1Compat,
// Figtree cargada y raíz de 16 px, con Ada y una réplica de Grace sin texto.
// Filtro en 8,155 de 271×26; casilla en 185; ficha en 207 de 103 de alto;
// selector en 183,256 de 87×21, pegado a 270; «Aplanar» en 8,318 de 144,60938×30.
// Re-medido el 2026-12-22 con el «Editar» de la réplica, que añade una línea de 16: ficha
// de 120 y «Aplanar» en 335, con el `<select>` en 22 —la letra de la web es otra desde
// entonces— y no en los 21 de aquí.
func TestLosComentariosSeColocanComoEnLaWeb(t *testing.T) {
	p, w := pantallaConPanel(t, PanelComentarios)
	defer w.Close()
	c := p.panel.comentariosP
	if c == nil {
		t.Fatal("el panel de comentarios no se ha montado")
	}
	f := absoluta(c.filtro)
	cerca(t, "el filtro x", f.X, 8)
	cerca(t, "el filtro y", f.Y, 155)
	cerca(t, "el alto del filtro", c.filtro.Size().Height, 26)

	var casilla *casillaNativa
	var fichas []*recuadro
	var selector *ui.Selector
	var aplanar *Accion
	todos(w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *casillaNativa:
			casilla = x
		case *recuadro:
			fichas = append(fichas, x)
		case *ui.Selector:
			selector = x
		case *Accion:
			if x.Texto == "Aplanar las anotaciones" {
				aplanar = x
			}
		}
	})
	if casilla == nil || len(fichas) != 1 || selector == nil || aplanar == nil {
		t.Fatalf("faltan piezas: casilla %v, %d fichas, selector %v, aplanar %v", casilla != nil, len(fichas), selector != nil, aplanar != nil)
	}
	cerca(t, "«solo sin resolver» y", absoluta(casilla).Y, 185)
	cerca(t, "la ficha y", absoluta(fichas[0]).Y, 207)
	cerca(t, "el alto de la ficha", fichas[0].Size().Height, 119)
	s := absoluta(selector)
	cerca(t, "el select y", s.Y, 256)
	// El ancho sale de medir «Descartado», y un rótulo queda a ≤0,17 del navegador
	// (REGLAS §3). El DOM medido da 87 px y el extremo derecho en 270.
	if d := math.Abs(float64(selector.Size().Width - 87)); d > 0.17 || math.Abs(float64(s.X+selector.Size().Width-270)) > 0.05 {
		t.Errorf("el select mide %g y acaba en %g; la web: 87, pegado a 270", selector.Size().Width, s.X+selector.Size().Width)
	}
	a := absoluta(aplanar)
	cerca(t, "«Aplanar» y", a.Y, 334)
	cerca(t, "el alto de «Aplanar»", aplanar.Size().Height, 30)
	if math.Abs(float64(aplanar.Size().Width-146.672)) > 0.6 {
		t.Errorf("«Aplanar» mide %g de ancho; la web, 144,60938", aplanar.Size().Width)
	}
}

// TestBuscarSeColocaComoEnLaWeb: Paneles.tsx real en Chromium a rem16, Figtree cargada.
// Con «Contrato» y Reemplazar abierto: campo en 155 de 30; details en 193 de 104
// (border p-2, resumen16, gap-2, campo30, gap-1.5 y botón26); resultado en 329 de 44.
// Entre el campo y el details van los mandos de los hallazgos: cuatro casillas de 16 y la
// fila de 28 a `gap-1.5`, más su `gap-2`: 124, por cuenta y no por otra medida en Chromium.
// Y «En varios PDF…», 26 y su `gap-2`: 34, medido el 2026-12-23.
func TestBuscarSeColocaComoEnLaWeb(t *testing.T) {
	p, w := pantallaConPanel(t, PanelBuscar)
	defer w.Close()
	b := p.panel.buscarP
	b.campo.PonerTexto("Contrato")
	p.halla.lista = []ZonaEncontrada{{Texto: "Contrato", Zonas: []Rect{{60, 700, 100, 714}}}}
	b.abierto = true
	b.rehacer()
	w.Resize(fyne.NewSize(1280, 801))
	w.Resize(fyne.NewSize(1280, 800))

	cerca(t, "el campo y", absoluta(b.campo).Y, 155)
	cerca(t, "el alto del campo", b.campo.Size().Height, 30)
	var caja *recuadro
	var resumen *detalles
	var fila *filaResultado
	var revisar *Accion
	todos(w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *recuadro:
			if caja == nil {
				caja = x
			}
		case *detalles:
			if resumen == nil {
				resumen = x
			}
		case *filaResultado:
			fila = x
		case *Accion:
			if x.Texto == "Ver qué cambiaría" {
				revisar = x
			}
		}
	})
	if caja == nil || resumen == nil || fila == nil || revisar == nil {
		t.Fatalf("faltan piezas: caja %v, resumen %v, fila %v, revisar %v", caja != nil, resumen != nil, fila != nil, revisar != nil)
	}
	cerca(t, "el details y", absoluta(caja).Y, 193+158)
	cerca(t, "el alto del details abierto", caja.Size().Height, 104)
	cerca(t, "el resumen y", absoluta(resumen).Y, 202+158)
	cerca(t, "el reemplazo x", absoluta(b.reemplazo).X, 17)
	cerca(t, "el reemplazo y", absoluta(b.reemplazo).Y, 226+158)
	cerca(t, "el ancho del reemplazo", b.reemplazo.Size().Width, 253)
	cerca(t, "«Ver qué cambiaría» y", absoluta(revisar).Y, 262+158)
	cerca(t, "el alto de «Ver qué cambiaría»", revisar.Size().Height, 26)
	// 329 medido antes de que «Buscar para censurar» se pusiera entre medias: plegado son
	// 34 (border p-2, resumen16) y el gap-2 de delante. Medido otra vez el 2026-12-22: 371.
	// Y sin la línea de «N coincidencias» (16 y su hueco de 8): la cuenta va arriba. Lo mismo
	// que «Buscar para censurar» ocupa «Marcar lo encontrado», también plegado.
	cerca(t, "el resultado y", absoluta(fila).Y, 329+2*(34+8)+158-24)
	cerca(t, "el alto del resultado", fila.Size().Height, 44)
}

// TestLosHilosSonLosDeLaWeb: una réplica no abre hilo; buscar su texto enseña el hilo
// donde se dijo; «solo sin resolver» esconde los aceptados y los hechos.
func TestLosHilosSonLosDeLaWeb(t *testing.T) {
	t.Parallel()
	cero, uno := 0, 1
	a := []AnotacionLeida{
		{Texto: "revisar precio", Autor: "Ada"},
		{Texto: "de acuerdo con el IVA", Autor: "Grace", RespuestaA: &cero},
		{Texto: "firma", Autor: "Ada", Estado: "Accepted"},
		{Texto: "gracias", RespuestaA: &uno},
	}
	ven := func(texto string, soloAbiertos bool) []int {
		return hilosVisibles(a, filtroDeComentarios{texto: texto, soloAbiertos: soloAbiertos}, "")
	}
	if v := ven("", false); !slices.Equal(v, []int{0, 2}) {
		t.Errorf("sin filtro: %v", v)
	}
	if v := ven("iva", false); !slices.Equal(v, []int{0}) {
		t.Errorf("buscar el texto de una réplica tiene que enseñar su hilo: %v", v)
	}
	if v := ven("", true); !slices.Equal(v, []int{0}) {
		t.Errorf("solo sin resolver: %v", v)
	}
	// Se busca también en lo que contesta a una respuesta, y uno resuelto lo está con las suyas.
	if v := ven("gracias", false); !slices.Equal(v, []int{0}) {
		t.Errorf("la respuesta de una respuesta: %v", v)
	}
	a[0].Estado = "Completed"
	if v := ven("", true); len(v) != 0 {
		t.Errorf("resueltos todos quedan %v", v)
	}
	// De los agrupados se enseña lo que dice cada uno, si dice algo que no diga el primero.
	grupo := []AnotacionLeida{{Texto: "x"}, van(0, AnotacionLeida{Texto: "x"}), van(0, AnotacionLeida{Texto: "y"}), van(0, AnotacionLeida{})}
	if got := dichoEnElHilo(grupo); len(got) != 1 || !slices.Equal(got[0], []int{2}) {
		t.Errorf("del grupo se enseña %v", got)
	}
}

// TestLaFichaDeAdjuntoLlevaGuardar: Paneles.tsx real en Chromium a rem16.
// Ficha en 8,155 de 271×98; «Guardar el fichero» en 17,218 de 26 px de alto.
func TestLaFichaDeAdjuntoLlevaGuardar(t *testing.T) {
	_, w := pantallaConPanel(t, PanelAdjuntos)
	defer w.Close()
	var ficha *recuadro
	var guardar *Accion
	todos(w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *recuadro:
			ficha = x
		case *Accion:
			if x.Texto == "Guardar el fichero" {
				guardar = x
			}
		}
	})
	if ficha == nil || guardar == nil {
		t.Fatal("la ficha o su «Guardar» no están")
	}
	cerca(t, "la ficha y", absoluta(ficha).Y, 155)
	cerca(t, "el alto de la ficha", ficha.Size().Height, 98)
	g := absoluta(guardar)
	cerca(t, "«Guardar» x", g.X, 17)
	cerca(t, "«Guardar» y", g.Y, 218)
	cerca(t, "el alto de «Guardar»", guardar.Size().Height, 26)
}

// TestLosPanelesEnElCajonSonLosDeLaWeb: a 360×740 el cajón mide 288 de ancho,
// con cabecera45 y tira35; p-2 deja el cuerpo en 8,88. Los mismos controles de
// escritorio conservan sus cajas de línea con la raíz de 16 px.
func TestLosPanelesEnElCajonSonLosDeLaWeb(t *testing.T) {
	// PanelLateral móvil: h-11 y border-b (45), tira de pestañas (35) y p-2 (8).
	// El campo añade «Resaltar los campos» (16 y gap-2) y su etiqueta text-xs (16); el
	// asistente, dos líneas text-xs,
	// dos gap-2 y una fila de Button sm (32): 88 + 32 + 16 + 32 = 168.
	for _, c := range []struct {
		panel PanelActivo
		que   string
		y     float32
	}{
		{PanelComentarios, "el filtro", 88},
		{PanelCampos, "el primer campo", 128},
		{PanelAsistente, "el campo de pregunta", 168},
	} {
		p := NuevaPantalla(traductorES(t))
		w := ventanaSinRelleno(p.Objeto())
		w.Resize(fyne.NewSize(360, 740))
		p.PonerContenido(documentoConCampos())
		p.panel.Abrir(c.panel)
		p.PanelAbierto = true
		p.Recomponer()
		w.Resize(fyne.NewSize(360, 741))
		w.Resize(fyne.NewSize(360, 740))
		var e *ui.Entrada
		top := w.Canvas().Overlays().Top()
		if top != nil {
			todos(top, func(o fyne.CanvasObject) {
				if x, ok := o.(*ui.Entrada); ok && e == nil {
					e = x
				}
			})
		}
		if e == nil {
			t.Errorf("%s: no se ve en el cajón", c.que)
			w.Close()
			continue
		}
		cerca(t, c.que+" x", absoluta(e).X, 8)
		cerca(t, c.que+" y", absoluta(e).Y, c.y)
		w.Close()
	}
}
