// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// vistasLargas son las cuatro vistas del calendario en alemán: 441 px en la talla mediana.
var vistasLargas = []string{"Tagesansicht", "Wochenansicht", "Monatsansicht", "Jahresübersicht"}

// TestElSegmentadoEncogeEnVezDeDesbordar es el `max-w-full` del grupo con el `min-w-0` de
// sus opciones (SegmentedControl.tsx): en una fila, si la caja es más estrecha que el
// grupo, las opciones ceden a la vez y cada rótulo acaba en «…». Hasta el 2026-11-29 se
// pintaban a su ancho y la última quedaba FUERA de la caja —fuera de la pantalla de un
// teléfono, sin desplazamiento con que alcanzarla—.
//
// Lo que se mira: ninguna opción pasa del borde de la caja, todas siguen siendo
// pulsables, los rótulos que no caben llevan sus puntos suspensivos y la medida que el
// grupo PIDE sigue siendo la natural (encoger no es pedir menos).
//
// VISTO EN ROJO (2026-11-29) sin la llamada a `encoger`: «la opción 3 llega a 438.7 y la
// caja mide 351».
func TestElSegmentadoEncogeEnVezDeDesbordar(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/SegmentedControl.tsx")
	for _, trozo := range []string{
		": 'marco:rounded-full inline-flex max-w-full items-center gap-0.5',",
		": cx(talla.margen, 'min-w-0'),",
		`<span class="min-w-0 truncate">{o.rotulo}</span>`,
	} {
		if !strings.Contains(web, trozo) {
			t.Fatalf("SegmentedControl.tsx ya no dice %q: revisad `Segmentado.encoger`", trozo)
		}
	}

	s := NuevoSegmentado("Vista", vistasLargas, nil)
	s.Talla = SegmentoMD
	natural := s.MinSize()
	const caja = 351 // un teléfono de 375 con sus dos márgenes de 12
	if natural.Width <= caja {
		t.Fatalf("el grupo mide %v de ancho natural: el caso ya no es estrecho", natural.Width)
	}
	s.Resize(fyne.NewSize(caja, natural.Height))
	r := test.WidgetRenderer(s).(*segmentadoRenderer)
	r.Layout(s.Size())

	if got := s.MinSize(); got != natural {
		t.Errorf("colocado en %v px el grupo pide %v y antes pedía %v: encoger no es pedir menos", float32(caja), got, natural)
	}
	cajas, tams, _ := s.reparto()
	m := s.Talla.medida()
	for i := range cajas {
		if fin := cajas[i].X + tams[i].Width; fin > caja-RellenoSegmentado+0.5 {
			t.Errorf("la opción %d llega a %.1f y la caja mide %v", i, fin, float32(caja))
		}
		// El `px-*` no cede: lo que encoge es el contenido.
		if tams[i].Width < 2*m.margen {
			t.Errorf("la opción %d mide %.1f, menos que su relleno (%v)", i, tams[i].Width, 2*m.margen)
		}
		// Sigue siendo pulsable donde se pinta.
		centro := fyne.NewPos(cajas[i].X+tams[i].Width/2, cajas[i].Y+tams[i].Height/2)
		if got := s.enQue(centro); got != i {
			t.Errorf("pulsar en el centro de la opción %d elige la %d", i, got)
		}
		// Y su rótulo cabe en lo que le queda, con puntos suspensivos si se recortó.
		txt := r.rotulos[i].Text
		if ancho := Medir(txt, m.escalon, m.peso).Width; ancho > tams[i].Width-2*m.margen+0.5 {
			t.Errorf("el rótulo %q mide %.1f y en su opción caben %.1f", txt, ancho, tams[i].Width-2*m.margen)
		}
		if txt != vistasLargas[i] && !strings.HasSuffix(txt, "…") {
			t.Errorf("el rótulo %q se ha recortado sin puntos suspensivos", txt)
		}
	}
	if r.rotulos[3].Text == vistasLargas[3] {
		t.Error("la opción más larga no se ha recortado: el caso no prueba nada")
	}

	// Con sitio, cada opción a su ancho natural y el rótulo entero.
	s.Resize(fyne.NewSize(natural.Width+80, natural.Height))
	r.Layout(s.Size())
	_, tams, _ = s.reparto()
	for i, o := range vistasLargas {
		if tams[i].Width != s.anchoOpcion(i) || r.rotulos[i].Text != o {
			t.Errorf("con sitio, la opción %d mide %v (natural %v) y dice %q", i, tams[i].Width, s.anchoOpcion(i), r.rotulos[i].Text)
		}
	}

	// Las de solo icono son cuadrados y no ceden.
	ic := NuevoSegmentado("Vista", []string{"Lista", "Cuadrícula"}, nil)
	ic.Talla, ic.SoloIcono = SegmentoMD, true
	ic.Iconos = []iconos.Icono{iconos.Menu, iconos.Rejilla}
	ic.Resize(fyne.NewSize(40, ic.MinSize().Height))
	if _, tams, _ := ic.reparto(); tams[0].Width != 28 || tams[1].Width != 28 {
		t.Errorf("las opciones de solo icono miden %v y %v; son cuadrados de 28 que no encogen", tams[0].Width, tams[1].Width)
	}
}

// TestElSegmentadoMideCuarentaYCuatroConElDedo es el
// `pointer-coarse:min-h-[max(44px,2.75rem)]` de SegmentedControl.tsx: con el dedo cada
// opción sube a 44 de alto, como un botón, y la de solo icono también de ancho
// (`pointer-coarse:min-w-…`). Con ratón, las de siempre: 24 y 28.
//
// VISTO EN ROJO (2026-11-29) sin el SueloTactil de `medida`: «con el dedo la mediana mide
// 32 de alto y tiene que medir 48».
func TestElSegmentadoMideCuarentaYCuatroConElDedo(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/SegmentedControl.tsx")
	for _, trozo := range []string{
		"'pointer-coarse:min-h-[max(44px,2.75rem)]',",
		"cx(talla.lado, 'shrink-0 pointer-coarse:min-w-[max(44px,2.75rem)]')",
	} {
		if !strings.Contains(web, trozo) {
			t.Fatalf("SegmentedControl.tsx ya no dice %q: revisad `TallaSegmento.medida`", trozo)
		}
	}
	opciones := []string{"Mes", "Semana", "Día"}
	medir := func(talla TallaSegmento, soloIcono bool) fyne.Size {
		s := NuevoSegmentado("Vista", opciones, nil)
		s.Talla, s.SoloIcono = talla, soloIcono
		if soloIcono {
			s.Iconos = []iconos.Icono{iconos.Menu, iconos.Rejilla, iconos.Menu}
		}
		return s.MinSize()
	}

	// Con ratón no cambia nada.
	if got := medir(SegmentoSM, false).Height; got != 28 {
		t.Errorf("con ratón la pequeña mide %v de alto y son 28 (24 + 2×2)", got)
	}
	if got := medir(SegmentoMD, false).Height; got != 32 {
		t.Errorf("con ratón la mediana mide %v de alto y son 32 (28 + 2×2)", got)
	}

	t.Cleanup(TactilDePrueba(true))
	const quiero = SueloTactilBarra + 2*RellenoSegmentado // 44 y el `p-0.5` del carril
	for nombre, talla := range map[string]TallaSegmento{"la pequeña": SegmentoSM, "la mediana": SegmentoMD} {
		if got := medir(talla, false).Height; got != quiero {
			t.Errorf("con el dedo %s mide %v de alto y tiene que medir %v", nombre, got, float32(quiero))
		}
	}
	if got := MedidaSegmentado(opciones).Height; got != quiero {
		t.Errorf("MedidaSegmentado dice %v de alto con el dedo y el widget pide %v: la medida se declara UNA vez", got, float32(quiero))
	}
	// Solo icono: cuadrados de 44.
	cuadrados := medir(SegmentoMD, true)
	if ancho := 2*RellenoSegmentado + 3*SueloTactilBarra + 2*HuecoRejillaSegmento; cuadrados.Width != ancho || cuadrados.Height != quiero {
		t.Errorf("con el dedo, tres opciones de solo icono miden %v; quiero %v × %v", cuadrados, ancho, float32(quiero))
	}
}
