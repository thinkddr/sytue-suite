// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// tinta cuenta los píxeles de esa caja (en px de la hoja) que se parecen a `c`.
func tinta(img image.Image, x0, y0, x1, y1 float32, c func(got image.Point) bool) int {
	n := 0
	for y := int(y0 * escala); y < int(y1*escala); y++ {
		for x := int(x0 * escala); x < int(x1*escala); x++ {
			if c(image.Pt(x, y)) {
				n++
			}
		}
	}
	return n
}

// TestElTituloDeLaTeselaVaEnDosLineas: el `line-clamp-2 break-words` de `DocTile`. Sin
// miniatura todas las portadas son el mismo glifo y el título es lo único que distingue
// un documento de otro; en una línea, a 1280 (teselas de 188,66), se quedaba en
// «Acta de la reunión de…». En fila la tesela reserva las dos líneas (186, medido en
// Chromium el 2026-11-29); suelta, en el teléfono, mide las que su título ocupe (164 o
// 186). VISTO EN ROJO con el título en una línea truncada.
func TestElTituloDeLaTeselaVaEnDosLineas(t *testing.T) {
	const ancho = 188.65625 // la tesela a 1280: seis columnas en 1232 con `gap-4`
	largo := api.Document{
		ID: "l", Kind: api.DocText, Title: "Acta de la reunión de dirección del 12 de noviembre de 2026 (versión revisada)",
		UpdatedAt: time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC),
	}
	corto := api.Document{ID: "c", Kind: api.DocText, Title: "Acta"}

	lineas := ui.LineasDe(parrafoTitulo(largo.Title), AnchoTextoTesela(ancho))
	if len(lineas) != LineasTituloTesela || !strings.HasSuffix(lineas[1], "…") {
		t.Fatalf("el título largo se reparte en %q; quiero dos líneas y la segunda con elipsis", lineas)
	}
	if !strings.HasPrefix(lineas[0], "Acta de la reunión") || strings.HasSuffix(lineas[0], "…") {
		t.Errorf("la primera línea es %q: tiene que ir entera, sin elipsis", lineas[0])
	}
	if n := len(ui.LineasDe(parrafoTitulo(corto.Title), AnchoTextoTesela(ancho))); n != 1 {
		t.Errorf("«Acta» ocupa %d líneas", n)
	}

	// Suelta (la columna única del teléfono, 312 a 360): lo que ocupe su título.
	sl, sc := NuevaTeselaDoc(largo, nil, "es", AccionesTesela{}), NuevaTeselaDoc(corto, nil, "es", AccionesTesela{})
	if got := sc.AltoSuelto(312); got != 164 {
		t.Errorf("la tesela de «Acta» suelta mide %g y en la web 164", got)
	}
	if got := sl.AltoSuelto(312); got != 186 {
		t.Errorf("la tesela del título largo suelta mide %g y en la web 186", got)
	}

	// Y se pinta: hay tinta del título en la SEGUNDA línea, y la fecha cae al pie.
	sl.Resize(fyne.NewSize(ancho, MedidaTesela()))
	img := pinta(t, ancho, MedidaTesela(), sl)
	texto := tema.Color("text", tema.Claro)
	esTexto := func(p image.Point) bool { return cerca(px(img, p.X, p.Y), texto) }
	arriba := tema.Borde + AltoBandaTesela + RellenoTesela
	if n := tinta(img, 12, arriba+tema.TextoRaiz.Linea, ancho-12, arriba+2*tema.TextoRaiz.Linea, esTexto); n == 0 {
		t.Error("la segunda línea del título no pinta nada")
	}
	apagado := tema.Color("text-muted", tema.Claro)
	esFecha := func(p image.Point) bool { return cerca(px(img, p.X, p.Y), apagado) }
	pie := MedidaTesela() - tema.Borde - RellenoTesela
	if n := tinta(img, 12, pie-tema.TextoSM.Linea, ancho-12, pie, esFecha); n == 0 {
		t.Error("el tipo y la fecha no van al pie del cuerpo")
	}
}

// TestLaRejillaDeUnaColumnaMideCadaTesela: a una columna (el teléfono) las teselas no
// comparten alto: cada una mide su título, con el `gap-4` entre ellas, y la rejilla
// declara la suma. En fila miden todas MedidaTesela.
func TestLaRejillaDeUnaColumnaMideCadaTesela(t *testing.T) {
	corta := NuevaTeselaDoc(api.Document{ID: "c", Title: "Acta"}, nil, "es", AccionesTesela{})
	larga := NuevaTeselaDoc(api.Document{ID: "l", Title: "Acta de la reunión de dirección del 12 de noviembre de 2026 (versión revisada)"}, nil, "es", AccionesTesela{})
	objs := []fyne.CanvasObject{corta, larga, corta}
	r := &rejillaPortada{alto: MedidaTesela(), porFila: HuecoRejillaTesela, ancho: 312}
	r.Layout(objs, fyne.NewSize(312, 0))
	if corta.Size().Height != 164 || larga.Size().Height != 186 {
		t.Errorf("a una columna miden %g y %g; quiero 164 y 186", corta.Size().Height, larga.Size().Height)
	}
	if y := larga.Position().Y; y != 164+HuecoRejillaTesela {
		t.Errorf("la segunda empieza en %g y la primera acaba en 164 más el hueco", y)
	}
	if got, quiero := r.MinSize(objs).Height, float32(164+186+164)+3*HuecoRejillaTesela; got != quiero {
		t.Errorf("la rejilla declara %g de alto y sus tres filas suman %g", got, quiero)
	}
	r.Layout(objs[:2], fyne.NewSize(1232, 0))
	if corta.Size().Height != MedidaTesela() || larga.Size().Height != MedidaTesela() {
		t.Errorf("en fila miden %g y %g; quiero las dos a %g", corta.Size().Height, larga.Size().Height, MedidaTesela())
	}
}

// TestLaBibliotecaVaciaNoPintaFiltros: sin un documento y sin filtro puesto, los
// selectores, «Destacados» y el buscador no tienen nada sobre lo que actuar y no se
// pintan (`sinNadaQueFiltrar` de `DocList.tsx`). Con documentos, o con un filtro que
// es el que ha vaciado la lista, se quedan: es con lo que se sale del vacío.
// VISTO EN ROJO con los cuatro controles sobre «Aún no tienes documentos».
func TestLaBibliotecaVaciaNoPintaFiltros(t *testing.T) {
	s := &servicio{lista: `{"documents":[]}`}
	p := portadaDePrueba(t, s)
	w := test.NewTempWindow(t, p.Objeto())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	p.Cargar()
	v := p.vista
	filtros := func() int {
		n := 0
		for _, o := range []fyne.CanvasObject{v.alcance, v.orden, v.filtro, v.buscador} {
			if slices.Contains(v.r.pagina.Objects, o) {
				n++
			}
		}
		return n
	}
	if p.Estado != Vacio || filtros() != 0 {
		t.Fatalf("con la biblioteca vacía (estado %v) se pintan %d filtros", p.Estado, filtros())
	}
	// La tarjeta del vacío empieza justo bajo el encabezado: 16 de línea y `mb-3`.
	if got, quiero := v.cuerpo.Position().Y-v.r.reciente.Objetos()[0].Position().Y, tema.TextoXS.Linea+BajoEncabezado; abs32(got-quiero) > 0.5 {
		t.Errorf("el vacío queda a %g del encabezado; quiero %g", got, quiero)
	}
	p.AlternarDestacados()
	if p.Estado != Vacio || filtros() != 4 {
		t.Errorf("con «Destacados» puesto y la lista vacía se pintan %d filtros de 4", filtros())
	}
	p.AlternarDestacados()
	s.mu.Lock()
	s.lista = dosDocs
	s.mu.Unlock()
	p.Cargar()
	if p.Estado != Listo || filtros() != 4 {
		t.Errorf("con documentos se pintan %d filtros de 4", filtros())
	}
}

// TestElGlifoDeAbrirUnArchivoSigueAlTema: el glifo se compone con la tinta del tema de
// entonces, y al cambiarlo en caliente se quedaba oscuro sobre el botón oscuro (visto en
// las capturas del 2026-11-29). VISTO EN ROJO sin el `Tenir` del refresco.
func TestElGlifoDeAbrirUnArchivoSigueAlTema(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	tema.Elegir("claro")
	p := portadaDePrueba(t, &servicio{lista: dosDocs})
	p.AlAbrirArchivo = func() {}
	w := test.NewTempWindow(t, p.Objeto())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	p.Cargar()
	tema.Elegir("oscuro")
	p.vista.Refresh()
	b := p.vista.abrir
	img := pinta(t, 1280, 800, p.Objeto())
	claro := tema.Color("text", tema.Oscuro)
	x0, y0 := b.Position().X+tema.Borde, b.Position().Y
	n := tinta(img, x0, y0, x0+tema.Espacio(3)+14, y0+b.Size().Height, func(q image.Point) bool { return cerca(px(img, q.X, q.Y), claro) })
	if n == 0 {
		t.Error("en oscuro el glifo de «Abrir un archivo» no lleva la tinta del tema: sigue con la del claro")
	}
}
