// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los guardianes de este fichero se escribieron sin poder ejecutarlos (las pruebas van al
// CI): lo que cada uno da por ROJO sale de leer el código anterior, no de verlo fallar.

// anchoTelefono es lo que le queda a una página en un teléfono de 360.
const anchoTelefono float32 = 328

// alAncho coloca `o` a ese ancho, con el alto que pide.
func alAncho(o fyne.CanvasObject, ancho float32) fyne.Size {
	t := fyne.NewSize(ancho, ui.AltoA(o, ancho))
	o.Resize(t)
	return t
}

// TestLosCamposDeCastMidenComoSuBoton: con el dedo, el campo y el valor que se copia miden
// lo que el botón de su fila; con el ratón, la talla `sm` de siempre.
//
// ROJO DEDUCIDO con la caja del valor en 32 y sin el suelo de `ui.AltoCampo`: 24 en el campo.
func TestLosCamposDeCastMidenComoSuBoton(t *testing.T) {
	if tallaCampo() != ui.CampoSM {
		t.Error("con el ratón la talla de los campos no cambia")
	}
	t.Cleanup(ui.TactilDePrueba(true))
	quiero := ui.NuevoBoton("Comentar", nil).Con(ui.Primario, ui.TallaSM).MinSize().Height
	for que, got := range map[string]float32{
		"el campo":              ui.NuevaEntrada("").Con(tallaCampo()).MinSize().Height,
		"el selector":           ui.NuevoSelector([]string{"a"}, nil).Con(tallaCampo()).MinSize().Height,
		"el valor que se copia": (&cajaValor{}).MinSize(nil).Height,
	} {
		if got != quiero {
			t.Errorf("%s mide %v; su botón, %v", que, got, quiero)
		}
	}
}

// TestLosFiltrosDeMisVideosLlenanElTelefono: dos y dos, de canto a canto, y centrados con
// «Seleccionar».
//
// ROJO con la FilaAuto de escritorio: cada selector a su ancho, un hueco a la derecha
// distinto en cada fila y el botón, más alto que ellos.
func TestLosFiltrosDeMisVideosLlenanElTelefono(t *testing.T) {
	conVariante(t, tema.Claro)
	t.Cleanup(ui.TactilDePrueba(true))
	v := vistaDePrueba(t, tema.Claro)
	v.Ventana = 360
	b := barraMios{
		Estados:   []string{api.CastStatusReady, api.CastStatusFailed},
		AlFiltrar: func(FiltroMios) {}, AlElegir: func() {},
	}
	o := b.objeto(v).(*fyne.Container)
	alAncho(o, anchoTelefono)
	if len(o.Objects) != 4 {
		t.Fatalf("la barra lleva %d mandos; quiero 4", len(o.Objects))
	}
	for i := 0; i < len(o.Objects); i += 2 {
		a, z := o.Objects[i], o.Objects[i+1]
		if a.Position().X != 0 || a.Position().Y != z.Position().Y || a.Size().Height != z.Size().Height {
			t.Errorf("la fila %d: %v con %v y %v con %v", i/2, a.Position(), a.Size(), z.Position(), z.Size())
		}
		if fin := z.Position().X + z.Size().Width; fin < anchoTelefono-0.5 || fin > anchoTelefono+0.5 {
			t.Errorf("la fila %d acaba en %v; quiero %v", i/2, fin, anchoTelefono)
		}
	}
}

// TestLasAccionesDeUnComentarioLleganA44: «Responder», «Denunciar» y compañía, y sin
// salirse de un teléfono de 360.
//
// ROJO con el enlace a pelo: 16 de alto, tres dianas pegadas al texto.
func TestLasAccionesDeUnComentarioLleganA44(t *testing.T) {
	conVariante(t, tema.Claro)
	t.Cleanup(ui.TactilDePrueba(true))
	v := vistaDePrueba(t, tema.Claro)
	v.Ventana = 360
	c := api.CastComment{ID: "k1", Author: api.CastAuthor{Sub: "u2", Name: "Marta Ruiz"}, Body: "Muy claro lo del 1:30", CreatedAt: ahoraFijo}
	c.Can.Delete = true
	nada := func(api.CastComment) {}
	o := filaComentario(v, c, Comentarios{ConSesion: true, MiSub: "u1", AlResponder: nada, AlBorrar: nada, AlDenunciar: nada, AlBloquear: nada}, false)
	w := test.NewTempWindow(t, o) // `desbordado` mira posiciones absolutas
	w.SetPadded(false)
	w.Resize(fyne.NewSize(anchoTelefono, ui.AltoA(o, anchoTelefono)))
	alAncho(o, anchoTelefono)
	enlaces := 0
	recorrer(o, func(x fyne.CanvasObject) {
		e, ok := x.(*ui.Enlace)
		if !ok {
			return
		}
		enlaces++
		if e.Size().Height < ui.SueloTactilBarra {
			t.Errorf("«%s» mide %v de alto", e.Texto, e.Size().Height)
		}
	})
	if enlaces != 4 {
		t.Errorf("hay %d acciones; quiero 4", enlaces)
	}
	if fuera := desbordado(o, anchoTelefono); fuera != "" {
		t.Error(fuera)
	}
}

// TestElAutorLlevaSusDatosDebajoEnElTelefono: como en la web, el nombre y los datos van en
// una columna a la derecha del avatar, y el nombre se pulsa con 44 sin abrir la línea.
//
// ROJO con las dos filas de antes: los datos caían bajo el avatar, en x = 0.
func TestElAutorLlevaSusDatosDebajoEnElTelefono(t *testing.T) {
	conVariante(t, tema.Claro)
	t.Cleanup(ui.TactilDePrueba(true))
	v := vistaDePrueba(t, tema.Claro)
	v.Ventana = 360
	o := autorEnMovil(v, Ver{Video: misVideos()[0], AlCanal: func() {}}).(*fyne.Container)
	tam := alAncho(o, anchoTelefono)
	avatar, nombre, datos := o.Objects[0], o.Objects[1], o.Objects[2]
	x := avatar.Size().Width + HuecoTitulo
	if nombre.Position().X != x || datos.Position().X != x {
		t.Errorf("el nombre va en x=%v y los datos en %v; quiero %v", nombre.Position().X, datos.Position().X, x)
	}
	if got := nombre.Size().Height; got < ui.SueloTactilBarra {
		t.Errorf("el nombre se pulsa en %v de alto", got)
	}
	// La línea del nombre es el centro de su diana.
	if fin := nombre.Position().Y + (nombre.Size().Height+tema.TextoSM.Linea)/2; datos.Position().Y < fin-0.5 || datos.Position().Y > fin+0.5 {
		t.Errorf("los datos empiezan en %v; el nombre acaba en %v", datos.Position().Y, fin)
	}
	if fin := datos.Position().Y + datos.Size().Height; fin > tam.Height+0.5 {
		t.Errorf("los datos acaban en %v y la línea mide %v", fin, tam.Height)
	}
}

// TestLaFilaDeUnaCalidadNoSumaDosAires: la casilla de 44 es la fila; y si el texto se parte,
// la fila crece con él.
//
// ROJO con el `py-1.5` fijo: 56 por calidad con el dedo.
func TestLaFilaDeUnaCalidadNoSumaDosAires(t *testing.T) {
	conVariante(t, tema.Claro)
	t.Cleanup(ui.TactilDePrueba(true))
	v := vistaDePrueba(t, tema.Claro)
	fila := func(texto string, ancho float32) (*fyne.Container, fyne.Size) {
		o := container.New(&filaCalidad{}, ui.NuevaCasilla("1080p", nil), Parrafo(v, texto, tema.TextoSM, ui.Normal, "text-muted"))
		return o, alAncho(o, ancho)
	}
	if _, tam := fila("1,2 GB", anchoTelefono); tam.Height != ui.SueloTactilBarra {
		t.Errorf("la fila mide %v; quiero %v", tam.Height, ui.SueloTactilBarra)
	}
	o, tam := fila("No disponible para este vídeo porque el original es más pequeño", 200)
	if fin := o.Objects[1].Position().Y + o.Objects[1].Size().Height; fin > tam.Height+0.5 {
		t.Errorf("el texto acaba en %v y la fila mide %v", fin, tam.Height)
	}
}
