// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Las medidas de la lista contra la web, sacadas el 2026-12-29 de Chromium con los mismos
// mensajes en las dos (`MessageList.tsx`, `BarraFlotanteMovil.tsx`, `StorageMeter.tsx`).

func casi(a, b float32) bool { return a-b < 0.06 && b-a < 0.06 }

// TestLaCabeceraDeLaListaMideLoDeLaWeb: el rótulo de grupo son 38 (`pt-3 pb-1` y la línea
// de 22 de la página, que `text-[11px]` no cambia), los filtros van a `gap-1.5` y el campo
// de buscar es `flex-1`, así que el embudo queda a 16 del borde.
//
// VISTO EN ROJO: rótulo de 32, filtros a 4 y el embudo a 81 del borde.
func TestLaCabeceraDeLaListaMideLoDeLaWeb(t *testing.T) {
	if AltoGrupoFecha != 38 {
		t.Errorf("el rótulo de grupo mide %v y en la web son 38", AltoGrupoFecha)
	}
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 744))
	r := test.WidgetRenderer(b.P.Bandeja).(*bandejaRenderer)
	if x := r.opciones.Position().X + r.opciones.Size().Width; !casi(b.P.Bandeja.Size().Width-tema.Borde-x, 16) {
		t.Errorf("el embudo acaba en %v de %v: tenía que quedar a 16 del borde", x, b.P.Bandeja.Size().Width)
	}
	uno, dos := r.filtros[0], r.filtros[1]
	if h := dos.Position().X - uno.Position().X - uno.Size().Width; !casi(h, 6) {
		t.Errorf("entre dos filtros hay %v y es `gap-1.5`", h)
	}
}

// TestLaBarraDeNoLeidaCuentaDesdeElBorde: `inset-inline-start: 3px` y `after:inset-x-0`
// cuentan desde dentro del `border-l` de la fila, y el avatar lleva su `ring-1`.
//
// VISTO EN ROJO: la barra en x=3, el filete en x=0 y el avatar sin aro.
func TestLaBarraDeNoLeidaCuentaDesdeElBorde(t *testing.T) {
	f := NuevaFilaConversacion()
	f.Poner(ejemplo()[0], "Sofía Nogueira", "Calendario", "11 sept")
	f.Resize(fyne.NewSize(320, AltoFilaConversacion()))
	r := test.WidgetRenderer(f).(*filaRenderer)
	if x := r.barraSinLeer.Position().X; x != ui.BarraFila()+3 {
		t.Errorf("la barra de no leída está en x=%v", x)
	}
	if x := r.filete.Position().X; x != ui.BarraFila() {
		t.Errorf("el filete empieza en x=%v", x)
	}
	if a := r.avatar; r.aroAvatar.Size().Width != a.Size().Width+2 || r.aroAvatar.Position().X != a.Position().X-1 || !r.aroAvatar.Visible() {
		t.Errorf("el aro del avatar está en %v con %v", r.aroAvatar.Position(), r.aroAvatar.Size())
	}
}

// TestLaListaDelTelefonoMideLoDeLaWeb: la fila son 64,15 (`py-3`, `15.5px × 1.3` y los 20
// de la estrella), con el avatar a media altura también si hay chips; el chip de categoría
// lleva `px-3` y su filete en peso 500, y «No leídos», `pl-4 pr-3`, también en 500.
//
// VISTO EN ROJO: 72, el asunto a 24 del nombre, el avatar pegado arriba con chips, el
// chip 2 px más ancho y «No leídos» en seminegrita.
func TestLaListaDelTelefonoMideLoDeLaWeb(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	if !casi(AltoFilaMovil, 64.15) || !casi(altoFilaMovilCompacta, 52.15) {
		t.Errorf("la fila mide %v y la compacta %v; en la web, 64,15 y 52,15", AltoFilaMovil, altoFilaMovilCompacta)
	}
	f := NuevaFilaConversacion()
	f.Movil = true
	f.Chips = []Etiqueta{{Nombre: "Facturas"}}
	f.Poner(ejemplo()[0], "Sofía Nogueira", "Calendario", "11 sept")
	alto := AltoFilaMovilCon(f.Chips, 390)
	f.Resize(fyne.NewSize(390, alto))
	r := test.WidgetRenderer(f).(*filaRenderer)
	if y := r.avatar.Position().Y; !casi(y, (alto-40)/2) {
		t.Errorf("con chips el avatar está en y=%v de %v", y, alto)
	}
	if d := r.asunto.Position().Y - r.nombre.Position().Y; d < 19 || d > 21 {
		t.Errorf("el asunto va a %v del nombre y en la web a 19,9", d)
	}
	c := nuevoChipCategoriaIcono("Social", 0, nil)
	if quiero := 2*13 + 16 + 8 + ui.Medir("Social", tallaChipCategoria, ui.Medio).Width; !casi(c.MinSize().Width, quiero) {
		t.Errorf("el chip mide %v y en la web %v", c.MinSize().Width, quiero)
	}
	p := nuevaPildoraNoLeidos("No leídos", nil)
	if quiero := 17 + ui.Medir("No leídos", tallaPildoraNoLeidos, ui.Medio).Width + 13; !casi(p.MinSize().Width, quiero) {
		t.Errorf("«No leídos» mide %v y en la web %v", p.MinSize().Width, quiero)
	}
}

// TestElMedidorVaASuSangria: `px-1` dentro del `px-4` del pie, `py-1` si se pulsa, y el
// «de 5,0 GB» apagado. VISTO EN ROJO: pegado a la izquierda del botón y en una sola tinta.
func TestElMedidorVaASuSangria(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 744))
	m := b.P.Menu
	m.EstadoCuota, m.CuotaUso, m.CuotaDe, m.AlVerLoQueOcupa = Listo, "1,2 GB de 5,0 GB", "de 5,0 GB", func() {}
	caja := m.medidor().(*todoPulsable)
	caja.Resize(fyne.NewSize(228, caja.MinSize().Height))
	var med *ui.Medidor
	recorrer(caja, func(o fyne.CanvasObject) {
		if x, es := o.(*ui.Medidor); es {
			med = x
		}
	})
	if med == nil || med.Position() != fyne.NewPos(4, 4) || med.Size().Width != 220 {
		t.Fatalf("el medidor no va con `px-1 py-1`: %+v", med)
	}
	if med.Cuanto != "1,2 GB" || med.De != "de 5,0 GB" {
		t.Errorf("el uso es %q y el total %q", med.Cuanto, med.De)
	}
}
