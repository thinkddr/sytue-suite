// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestConElDedoLaBarraDeAccionesVaBajoElMensaje: en un teléfono, tocar un mensaje
// despliega su barra EN LÍNEA —bajo el texto, de canalón a canalón, sin caja y con
// dianas de 44— en vez de flotando sobre el nombre y la hora, y la fila crece para
// hacerle sitio; lo de debajo baja con ella. Volver a tocarlo la recoge y todo vuelve a
// su sitio. Con ratón no cambia nada: sigue flotando en su esquina.
//
// Es `BARRA_EN_LINEA` de AccionesDeMensaje.tsx (design.md §4, 2026-08-12: «la barra de
// acciones de mensaje de Rooms flota sobre el mensaje»).
//
// VISTO EN ROJO sin `altoBarraEnLinea` en `MedidaFilaMensaje`: la fila no crece y la
// tira se pinta sobre el mensaje siguiente.
func TestConElDedoLaBarraDeAccionesVaBajoElMensaje(t *testing.T) {
	web := webref.Read(t, "apps/frontend/apps/rooms/src/components/AccionesDeMensaje.tsx")
	vista := webref.Read(t, "apps/frontend/apps/rooms/src/components/MessageView.tsx")
	for _, c := range []struct{ fuente, trozo string }{
		{web, `export const BARRA_EN_LINEA = 'order-last flex basis-full flex-wrap items-center pt-1';`},
		{vista, `class={m.id === tocado ? BARRA_EN_LINEA : cx(BARRA_FLOTANTE, '-top-3.5 right-2')}`},
		{vista, `{...(m.id === tocado ? { 'data-suelo-tactil': '' } : {})}`},
		{vista, `m.id === tocado && 'bg-bg-subtle',`},
	} {
		if !strings.Contains(c.fuente, c.trozo) {
			t.Errorf("la web ya no dice %q: la barra en línea de aquí ha dejado de ser la suya", c.trozo)
		}
	}
	t.Cleanup(ui.TactilDePrueba(true))
	sa, _, _ := salaEn(t, servicioConDos(), 390)
	sa.Arrancar(context.Background())
	h := sa.P.Canal.Historial
	f := filaDe(t, h, "m1")
	if f.barra == nil {
		t.Fatal("la fila no lleva barra de acciones")
	}
	test.WidgetRenderer(f.barra)
	altoAntes, yAntes := f.Size().Height, f.Position().Y
	siguiente := filaDe(t, h, "m4")
	yDeDebajo := siguiente.Position().Y

	test.Tap(f)
	if !f.barra.EnLinea || f.barra.Apagada {
		t.Fatalf("tocar el mensaje no despliega la barra en línea (EnLinea=%v, Apagada=%v)", f.barra.EnLinea, f.barra.Apagada)
	}
	n := len(f.barra.botones)
	_, abajo, canalon := f.aires()
	medida := MedidaBarraEnLinea(n, f.Size().Width-2*canalon)
	if medida.Height != ui.SueloTactilBarra || medida.Width != float32(n)*ui.SueloTactilBarra {
		t.Errorf("la tira mide %v con %d botones; van en un renglón de %v, a %v cada uno", medida, n, ui.SueloTactilBarra, ui.SueloTactilBarra)
	}
	if crece := f.Size().Height - altoAntes; crece != AireBarraEnLinea+medida.Height {
		t.Errorf("la fila crece %v y son %v: el `pt-1` y la tira", crece, AireBarraEnLinea+medida.Height)
	}
	if got := siguiente.Position().Y - yDeDebajo; got != AireBarraEnLinea+medida.Height || f.Position().Y != yAntes {
		t.Errorf("lo de debajo baja %v (y la fila se mueve a %v); baja lo que crece la fila y ella no se mueve", got, f.Position().Y)
	}
	if p := f.barra.Position(); p.X != canalon || p.Y != f.Size().Height-abajo-medida.Height {
		t.Errorf("la tira está en %v; va al final de la fila, desde su canalón (%v, %v)", p, canalon, f.Size().Height-abajo-medida.Height)
	}
	// Bajo el texto, no encima: ni el nombre ni la hora quedan tapados.
	if f.barra.Position().Y < f.nombre.Position().Y+tema.TextoSM.Linea {
		t.Errorf("la tira empieza en %v y el nombre acaba en %v: lo tapa", f.barra.Position().Y, f.nombre.Position().Y+tema.TextoSM.Linea)
	}
	for i, b := range f.barra.botones {
		if s := b.Size(); s.Width != ui.SueloTactilBarra || s.Height != ui.SueloTactilBarra {
			t.Errorf("el botón %d mide %v y con el dedo son %v de lado", i, s, ui.SueloTactilBarra)
		}
	}
	for _, o := range f.barra.caja.Objetos() {
		if o.Visible() {
			t.Error("la tira en línea pinta caja, y es una tira de la fila")
		}
	}

	// Tocar un segundo mensaje recoge la barra del primero (`tocado` de MessageView.tsx).
	test.Tap(siguiente)
	if f.barra.EnLinea || !f.barra.Apagada || !siguiente.barra.EnLinea || siguiente.barra.Apagada {
		t.Errorf("tocar el siguiente mensaje no cerró el anterior: m1=%v/%v m4=%v/%v",
			f.barra.EnLinea, f.barra.Apagada, siguiente.barra.EnLinea, siguiente.barra.Apagada)
	}
	test.Tap(siguiente)
	if siguiente.barra.EnLinea || !siguiente.barra.Apagada || f.Size().Height != altoAntes || siguiente.Position().Y != yDeDebajo {
		t.Errorf("volver a tocar no la recoge: EnLinea=%v, fila de %v (era %v), lo de debajo en %v (era %v)",
			siguiente.barra.EnLinea, f.Size().Height, altoAntes, siguiente.Position().Y, yDeDebajo)
	}

	// Con ratón, la de siempre: flotante en su esquina, y tocar no hace nada.
	ui.TactilDePrueba(false)
	test.Tap(f)
	if f.barra.EnLinea || f.Size().Height != altoAntes {
		t.Error("con ratón, pulsar el mensaje despliega la tira del dedo")
	}
	if got := f.barra.MinSize(); got != MedidaBarraMensaje(n) {
		t.Errorf("con ratón la barra mide %v y es la flotante, %v", got, MedidaBarraMensaje(n))
	}
}

// TestCapturaDeLaBarraEnLinea deja con SYTUE_CAPTURAS el canal con un mensaje tocado: en
// el teléfono, su tira de acciones debajo. Aparte del guardián porque `montaje.Capturar`
// rehace las filas en cada medida, y la tira hay que desplegarla en la que se retrata.
func TestCapturaDeLaBarraEnLinea(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	sa, _, w := salaEn(t, servicioConDos(), 390)
	sa.Arrancar(context.Background())
	montaje.Capturar(t, w, "rooms-acciones-con-el-dedo", iconos.Rooms, func(m montaje.MedidaCaptura) {
		if m.Tactil {
			test.Tap(filaDe(t, sa.P.Canal.Historial, "m4"))
		}
	})
}

// TestElEsqueletoDelHistorialEsLaFilaDeUnMensaje: mientras llegan los mensajes, cada fila
// gris tiene la geometría de la de verdad —el `px-2`, el avatar REDONDO de 32 en su
// columna de `w-9` y el texto a 12 de ella—, y lo mismo en el hilo y en «Miembros». Era
// un cuadrado a ras del canalón: al llegar los mensajes el texto se corría 12 px y el
// avatar cambiaba de forma.
//
// VISTO EN ROJO con `ui.DelanteroTesela` y sin el canalón: el texto empieza en 44.
func TestElEsqueletoDelHistorialEsLaFilaDeUnMensaje(t *testing.T) {
	vista := webref.Read(t, "apps/frontend/apps/rooms/src/components/MessageView.tsx")
	for _, trozo := range []string{
		`<div key={i} class="mt-5 flex gap-3 px-2">`,
		`<div class="w-9 shrink-0">`,
		`<Skeleton circle width="2rem" height="2rem" />`,
	} {
		if !strings.Contains(vista, trozo) {
			t.Errorf("la web ya no dice %q: el esqueleto del historial de aquí ha dejado de ser el suyo", trozo)
		}
	}
	for nombre, e := range map[string]*ui.FilasEsqueleto{
		"historial": NuevoEsqueletoMensajes(""), "hilo": NuevoEsqueletoHilo(""), "miembros": nuevoEsqueletoMiembros(""),
	} {
		if e.Delantero != ui.DelanteroAvatar {
			t.Errorf("el esqueleto de %s lleva un cuadro delante y el avatar es redondo", nombre)
		}
	}
	e := NuevoEsqueletoMensajes("")
	if e.Receta.Izq != CanalonFila || e.Receta.Delantero != ui.MedidaAvatar(ui.AvatarSM) {
		t.Errorf("la fila gris entra %v y su avatar mide %v; son el `px-2` (%v) y el avatar de la fila (%v)",
			e.Receta.Izq, e.Receta.Delantero, CanalonFila, ui.MedidaAvatar(ui.AvatarSM))
	}
	// El texto empieza donde el de un mensaje: canalón, columna del avatar y su hueco.
	if got, quiero := e.Receta.Izq+e.Receta.Delantero.Width+e.Receta.HuecoDelantero, CanalonFila+ColumnaAvatar+HuecoFila; got != quiero {
		t.Errorf("el texto gris empieza en %v y el de un mensaje en %v", got, quiero)
	}
	w := test.NewTempWindow(t, e)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 360))
	capturarCompositor(t, w, "rooms-historial-cargando-390")
}

// TestLaTiraEnLineaSeParteSiNoCabe: `flex-wrap`. Siete dianas de 44 son 308; en menos,
// las que no caben bajan a otro renglón.
func TestLaTiraEnLineaSeParteSiNoCabe(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	if got := MedidaBarraEnLinea(7, 342); got != fyne.NewSize(308, 44) {
		t.Errorf("siete botones en 342 miden %v y caben en un renglón de 308 × 44", got)
	}
	if got := MedidaBarraEnLinea(7, 272); got != fyne.NewSize(264, 88) {
		t.Errorf("siete botones en 272 miden %v y son dos renglones de seis y uno: 264 × 88", got)
	}
}

// TestUnaLlamadaTerminadaEsUnaLinea: la llamada que ya no se puede unir es UNA línea
// —el disco, el texto y la hora detrás—, de 32 de alto con su `mt-2`; la abierta sigue
// siendo una tarjeta de dos líneas. En dos renglones cada una, un canal con una reunión
// al día era media pantalla de avisos de sistema.
//
// VISTO EN ROJO con la hora bajo el texto: la línea mide 48 y la hora empieza en la x
// del texto.
func TestUnaLlamadaTerminadaEsUnaLinea(t *testing.T) {
	vista := webref.Read(t, "apps/frontend/apps/rooms/src/components/MessageView.tsx")
	for _, trozo := range []string{
		`<div class={cx('min-w-0 flex-1', !destacada && 'flex items-baseline gap-2')}>`,
		`<span class="sytue-meta shrink-0" title={fullDateLabel(locale, m.createdAt)}>`,
	} {
		if !strings.Contains(vista, trozo) {
			t.Errorf("la web ya no dice %q: la línea de llamada de aquí ha dejado de ser la suya", trozo)
		}
	}
	if got, quiero := MedidaTarjetaLlamada(false).Height, AireTarjeta+2*RellenoLinea+DiscoLinea; got != quiero {
		t.Errorf("la línea de una llamada mide %v y son %v: su `mt-2`, su `py-1` y el disco", got, quiero)
	}
	if MedidaTarjetaLlamada(true).Height <= MedidaTarjetaLlamada(false).Height {
		t.Error("la llamada abierta ya no es más alta que una línea: es una tarjeta de dos")
	}
	sa, _, _ := salaEn(t, servicioConDos(), 1280)
	sa.Arrancar(context.Background())
	sc := scrollHistorial(t, sa.P.Canal.Historial)
	var linea *TarjetaLlamada
	for _, o := range sc.Content.(*fyne.Container).Objects { //nolint:errcheck,forcetypeassert // el historial es una columna
		if c, ok := o.(*TarjetaLlamada); ok && c.Mensaje.Terminada {
			linea = c
		}
	}
	if linea == nil {
		t.Fatal("no hay ninguna llamada terminada en el canal de prueba")
	}
	test.WidgetRenderer(linea).Layout(linea.Size())
	if linea.Size().Height != MedidaTarjetaLlamada(false).Height {
		t.Errorf("la línea pintada mide %v y declara %v", linea.Size().Height, MedidaTarjetaLlamada(false).Height)
	}
	ancho := ui.Medir(linea.texto.Text, tema.TextoSM, ui.Normal).Width
	if got, quiero := linea.hora.Position().X, linea.texto.Position().X+ancho+HuecoHoraLinea; got < quiero-0.5 || got > quiero+0.5 {
		t.Errorf("la hora empieza en %v y va detrás del texto, a su `gap-2`: %v", got, quiero)
	}
	if dy := linea.hora.Position().Y - linea.texto.Position().Y; dy < 0 || dy > tema.TextoSM.Linea/2 {
		t.Errorf("la hora está %v por debajo del texto; van en la misma línea", dy)
	}
}
