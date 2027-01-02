// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestElGrupoDeCampoEsElFieldGroupDeLaWeb: la etiqueta ocupa su caja de línea de
// `text-sm` (15,75), el `gap-1.5` (5,25) y el campo debajo a todo el ancho. Con la caja
// de la FUENTE en vez de la de línea el campo subiría un par de píxeles.
func TestElGrupoDeCampoEsElFieldGroupDeLaWeb(t *testing.T) {
	campo := NuevaEntrada("")
	g := GrupoCampo("Nombre", false, campo, "", "")
	quiero := tema.TextoSM.Linea + HuecoGrupoCampo + campo.MinSize().Height
	if got := g.MinSize().Height; got != quiero {
		t.Errorf("el grupo mide %v de alto y FieldGroup %v", got, quiero)
	}
	g.Resize(fyne.NewSize(300, quiero))
	if y := campo.Position().Y; y != tema.TextoSM.Linea+HuecoGrupoCampo {
		t.Errorf("el campo empieza en y=%v", y)
	}
	if w := campo.Size().Width; w != 300 {
		t.Errorf("el campo mide %v de ancho y tiene que llenar el grupo", w)
	}
	rotulo, ok := g.Objects[0].(*Rotulo)
	if !ok || rotulo.Texto != "Nombre" {
		t.Error("la etiqueta no es la primera pieza del grupo")
	}
}

// TestElHuecoDeUnBotonSeRespeta: un disparador escrito a mano con `gap-1.5` mide 1,75
// menos que el `gap-2` de la talla, y el glifo se coloca con ese hueco.
func TestElHuecoDeUnBotonSeRespeta(t *testing.T) {
	normal := NuevoBoton("Nuevo", nil).Con(Secundario, TallaSM)
	normal.IconoDetras, normal.TamIcono = iconos.ChevronAbajo, 14
	estrecho := NuevoBoton("Nuevo", nil).Con(Secundario, TallaSM)
	estrecho.IconoDetras, estrecho.TamIcono, estrecho.Hueco = iconos.ChevronAbajo, 14, 1.5*0.25*tema.Rem
	if d := normal.MinSize().Width - estrecho.MinSize().Width; d != 2 {
		t.Errorf("el gap-1.5 ahorra %v y tiene que ahorrar 1,75", d)
	}
}

// TestLaLineaDeErrorSeParteAlAncho: un error que cabe es la LineaError de una línea; uno
// que no cabe se parte en las de debajo sin pasarse del hueco, con el texto tras el
// icono y su `gap-1`, y el icono con la PRIMERA línea (`items-start` y medio renglón menos
// medio icono; hasta el 2026-11-29 iba centrado en el bloque y con tres líneas flotaba
// frente a la segunda). VISTO EN ROJO con LineaError en la pregunta de renombrar una
// hoja: el aviso se salía del diálogo de 390.
func TestLaLineaDeErrorSeParteAlAncho(t *testing.T) {
	corto := LineaErrorA("Obligatorio", 300)
	if _, partido := corto.Layout.(*errorPartido); partido || corto.MinSize().Height > tema.TextoXS.Linea {
		t.Errorf("un error que cabe no es la línea de siempre: %T de %v de alto", corto.Layout, corto.MinSize().Height)
	}
	largo := "Ya hay una hoja llamada «Ventas» (los nombres no distinguen mayúsculas y minúsculas)."
	c := LineaErrorA(largo, 300)
	m := c.MinSize()
	if m.Width > 300 || m.Height < 2*tema.TextoXS.Linea {
		t.Fatalf("el error largo mide %v en un hueco de 300: no se parte", m)
	}
	c.Resize(m)
	icono, texto := c.Objects[0], c.Objects[1]
	if x := texto.Position().X; x != LadoIconoError+HuecoLineaError {
		t.Errorf("el texto empieza en x=%v y va tras el icono y su gap-1 (%v)", x, LadoIconoError+HuecoLineaError)
	}
	if medio, quiero := icono.Position().Y+icono.Size().Height/2, tema.TextoXS.Linea/2; medio != quiero {
		t.Errorf("el centro del icono cae en y=%v y el de la primera línea en %v", medio, quiero)
	}
	if got := LineaErrorA(largo, 0); got.MinSize().Height > tema.TextoXS.Linea {
		t.Error("sin ancho conocido el error no es la línea de siempre")
	}
}

// TestLaAyudaDeUnCampoParteEnSuAncho: la ayuda es el `<p class="text-xs">` de FieldGroup,
// un bloque que parte en el ancho del campo y no lo ensancha. Era un rótulo de UNA línea:
// «Un evento disponible sigue en tu calendario, pero no cuenta como ocupado…» medía 560
// y empujaba la columna del formulario de Calendar más allá de su diálogo, cortada a media
// letra por el borde.
//
// Visto en ROJO a mano el 2026-12-22: el grupo pedía 620 de ancho mínimo y la ayuda medía
// una línea pintando tres.
func TestLaAyudaDeUnCampoParteEnSuAncho(t *testing.T) {
	ayuda := "Un evento disponible sigue en tu calendario, pero no cuenta como ocupado cuando alguien busca un hueco contigo."
	campo := NuevaEntrada("")
	g := GrupoCampo("Mostrarme como", false, campo, ayuda, "")
	if w, quiero := g.MinSize().Width, max(campo.MinSize().Width, g.Objects[0].MinSize().Width); w > quiero+0.5 {
		t.Errorf("el grupo pide %v de ancho y su rótulo y su campo %v: la ayuda lo ensancha", w, quiero)
	}
	const ancho = 300
	alto := AltoA(g, ancho)
	g.Resize(fyne.NewSize(ancho, alto))
	lineas := len(Repartir(ayuda, tema.TextoXS, Normal, ancho))
	if lineas < 2 {
		t.Fatalf("a %v la ayuda cabe en una línea: el caso ya no se da", ancho)
	}
	p := g.Objects[len(g.Objects)-1]
	if p.Size().Width > ancho+0.5 || p.Position().Y+p.Size().Height > alto+0.5 {
		t.Errorf("la ayuda ocupa %v desde %v en un grupo de %v×%v", p.Size(), p.Position(), ancho, alto)
	}
	if h, quiero := p.Size().Height, float32(lineas)*tema.TextoXS.Linea; h < quiero-0.5 {
		t.Errorf("la ayuda mide %v de alto y pinta %d líneas (%v)", h, lineas, quiero)
	}
}

// TestElErrorDeUnCampoParteEnSuAncho: como la ayuda. Era un rótulo de una línea, y en el
// teléfono el final de un error largo —los de «Obtener datos externos» de Calcus— quedaba
// fuera del diálogo.
func TestElErrorDeUnCampoParteEnSuAncho(t *testing.T) {
	aviso := "No se ha podido leer la dirección: comprueba que empieza por https:// y que la página se puede abrir sin contraseña."
	campo := NuevaEntrada("")
	g := GrupoCampo("Dirección", false, campo, "", aviso)
	if w, quiero := g.MinSize().Width, max(campo.MinSize().Width, g.Objects[0].MinSize().Width); w > quiero+0.5 {
		t.Errorf("el grupo pide %v de ancho y su rótulo y su campo %v: el error lo ensancha", w, quiero)
	}
	const ancho = 300
	alto := AltoA(g, ancho)
	g.Resize(fyne.NewSize(ancho, alto))
	lineas := len(Repartir(aviso, tema.TextoXS, Normal, ancho-sangriaError))
	if lineas < 2 {
		t.Fatalf("a %v el error cabe en una línea: el caso ya no se da", ancho)
	}
	p := g.Objects[len(g.Objects)-1]
	if p.Position().Y+p.Size().Height > alto+0.5 {
		t.Errorf("el error ocupa %v desde %v en un grupo de %v×%v", p.Size(), p.Position(), ancho, alto)
	}
	if h, quiero := p.Size().Height, float32(lineas)*tema.TextoXS.Linea; h < quiero-0.5 {
		t.Errorf("el error mide %v de alto y pinta %d líneas (%v)", h, lineas, quiero)
	}
}
