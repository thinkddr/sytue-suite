// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
)

// La app Drive (secciones/drive) usa la salida «Vaciar» de este paquete, no una copia:
// el botón en el aviso, la confirmación con su casilla en el mismo sitio, vaciar solo
// con la casilla marcada y «Atrás» de vuelta al aviso.
//
// VISTO EN ROJO (2026-12-06): con ConVaciarTrasFallo vacía, «el aviso no ofrece vaciar».
func TestConVaciarTrasFalloPideConfirmacionYVuelveAlAviso(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	vacio := ui.NuevoVacioError("matrix.failed", "drive.source")
	var enseñado fyne.CanvasObject
	vaciados := 0
	ConVaciarTrasFallo(vacio, privateDrive.ErrSource, func(k string) string { return k }, func(o fyne.CanvasObject) { enseñado = o }, SalidasTrasFallo{Vaciar: func() { vaciados++ }})
	boton, ok := vacio.AccionSecundaria.(*ui.Boton)
	if !ok || boton.Texto != "vault.empty" {
		t.Fatal("el aviso no ofrece vaciar")
	}
	boton.AlPulsar()
	confirmacion, ok := enseñado.(*fyne.Container)
	if !ok {
		t.Fatal("vaciar no pidió confirmación")
	}
	var casilla *ui.Eleccion
	var peligro, atras *ui.Boton
	for _, o := range confirmacion.Objects {
		switch v := o.(type) {
		case *ui.Eleccion:
			casilla = v
		case *fyne.Container:
			for _, b := range v.Objects {
				if boton, ok := b.(*ui.Boton); ok && boton.Variante == ui.Peligro {
					peligro = boton
				} else if ok {
					atras = boton
				}
			}
		}
	}
	if casilla == nil || peligro == nil || atras == nil {
		t.Fatal("la confirmación no tiene casilla, botón de peligro y «Atrás»")
	}
	peligro.Tapped(nil)
	if vaciados != 0 {
		t.Fatal("vació sin la casilla")
	}
	casilla.Marcada = true
	casilla.AlCambiar(true)
	peligro.Tapped(nil)
	if vaciados != 1 {
		t.Fatalf("con la casilla marcada no vació: vaciados = %d", vaciados)
	}
	atras.AlPulsar()
	if enseñado != vacio {
		t.Fatal("«Atrás» no vuelve al aviso")
	}
}

// «Vaciar» en el Drive cuya bóveda abrió solo sale cuando reintentar no lo arregla:
// lo guardado no cuadra con la fuente (ErrSource: begin_items, inventory,
// source_mode…) o una comprobación de la importación lo paró (receipt, row_heads).
// Un fallo pasajero —sin red, un 503, un plazo vencido— o uno que no es de lo
// guardado se queda en «Reintentar», como antes: vaciar ahí suelta la fuente
// descartando lo escrito desde la migración y estrena la bóveda, el Drive entero.
//
// VISTO EN ROJO (2026-12-06): «http.503: ofrece vaciar el Drive entero ante un fallo
// que reintentar puede arreglar», y lo mismo con http.500, timeout, other, auth.login,
// drive.import.foreign_epoch, drive.not_ready y resources.
func TestConVaciarTrasFalloSoloSiReintentarNoLoArregla(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	sinRed := &url.Error{Op: "Get", URL: "https://drive.example", Err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}}
	casos := []struct {
		err     error
		ofrecer bool
	}{
		{&privateDrive.ImportError{Check: "begin_items", Err: privateDrive.ErrSource}, true},
		{&privateDrive.ImportError{Check: "inventory", Err: privateDrive.ErrSource}, true},
		{fmt.Errorf("catálogo: %w", privateDrive.ErrSource), true},
		{&privateDrive.ImportError{Check: "receipt", Err: privateDrive.ErrConflict}, true},
		{&privateDrive.ImportError{Check: "row_heads", Err: privateDrive.ErrConflict}, true},
		{&api.Error{Status: 503}, false},
		{&api.Error{Status: 500}, false},
		{fmt.Errorf("refrescar: %w", context.DeadlineExceeded), false},
		{sinRed, false},
		{auth.ErrLoginRequired, false},
		// Otro dispositivo está importando: se espera, no se vacía su época.
		{&privateDrive.ImportError{Check: "foreign_epoch", Err: privateDrive.ErrNotReady}, false},
		{privateDrive.ErrNotReady, false},
		{ErrPrivateResources, false},
		{errors.New("sin vista"), false},
	}
	for _, c := range casos {
		vacio := ui.NuevoVacioError("matrix.failed", CodigoFallo(c.err))
		ConVaciarTrasFallo(vacio, c.err, func(k string) string { return k }, func(fyne.CanvasObject) {}, SalidasTrasFallo{Vaciar: func() {}})
		switch ofrece := vacio.AccionSecundaria != nil; {
		case ofrece && !c.ofrecer:
			t.Errorf("%s: ofrece vaciar el Drive entero ante un fallo que reintentar puede arreglar", CodigoFallo(c.err))
		case !ofrece && c.ofrecer:
			t.Errorf("%s: lo guardado no cuadra y no ofrece vaciar", CodigoFallo(c.err))
		}
	}
}

// «Reintentar» en el aviso de la app Drive abre una puerta nueva (SalidasTrasFallo.Reintentar),
// como Photos y PDF, con cualquier fallo: también con los que no ofrecen vaciar. Volver a
// inicializar el mismo repositorio no miraba la fuente, y una fuente retenida que apareció
// después de abrir la puerta («foreign_epoch») se quedaba en «Reintentar» sin «Soltar».
// Reintentar nunca vacía.
//
// VISTO EN ROJO (2026-12-06): sin sustituir el «Reintentar» del aviso,
// «drive.import.foreign_epoch: «Reintentar» no abre una puerta nueva (0 puertas, 1
// reintentos del repositorio, 0 vaciados)».
func TestConVaciarTrasFalloReintentaConUnaPuertaNueva(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	for _, err := range []error{
		&privateDrive.ImportError{Check: "foreign_epoch", Err: privateDrive.ErrNotReady},
		&privateDrive.ImportError{Check: "begin_items", Err: privateDrive.ErrSource},
		&api.Error{Status: 503},
	} {
		vacio := ui.NuevoVacioError("matrix.failed", CodigoFallo(err))
		mismo := 0
		vacio.Accion = ui.NuevoBoton("action.retry", func() { mismo++ })
		puertas, vaciados := 0, 0
		ConVaciarTrasFallo(vacio, err, func(k string) string { return k }, func(fyne.CanvasObject) {}, SalidasTrasFallo{
			Vaciar:     func() { vaciados++ },
			Reintentar: func() { puertas++ },
		})
		boton, ok := vacio.Accion.(*ui.Boton)
		if !ok || boton.Texto != "action.retry" {
			t.Fatalf("%s: el aviso se quedó sin «Reintentar»", CodigoFallo(err))
		}
		boton.AlPulsar()
		if puertas != 1 || mismo != 0 || vaciados != 0 {
			t.Fatalf("%s: «Reintentar» no abre una puerta nueva (%d puertas, %d reintentos del repositorio, %d vaciados)", CodigoFallo(err), puertas, mismo, vaciados)
		}
	}
}

// textosDeConfirmacion es lo que dice una confirmación de vaciar (confirmacionVaciar):
// su cuerpo, el segundo texto tras el título, y su casilla.
func textosDeConfirmacion(t *testing.T, o fyne.CanvasObject) (cuerpo, casilla string) {
	t.Helper()
	confirmacion, ok := o.(*fyne.Container)
	if !ok {
		t.Fatalf("vaciar no pidió confirmación: %T", o)
	}
	var textos []string
	for _, o := range confirmacion.Objects {
		switch v := o.(type) {
		case *widget.Label:
			textos = append(textos, v.Text)
		case *ui.Eleccion:
			casilla = v.Etiqueta
		}
	}
	if len(textos) < 2 || casilla == "" {
		t.Fatalf("la confirmación no tiene título, cuerpo y casilla: %q, casilla %q", textos, casilla)
	}
	return textos[1], casilla
}

// En el Drive, vaciar sigue diciendo el texto común: lo que dice Mail (D11) es de Mail,
// y se elige por producto en un solo sitio (clavesVaciar). Lo miran la app Drive
// (ConVaciarTrasFallo) y la puerta del Drive.
//
// VISTO EN ROJO (2026-12-07): con ConVaciarTrasFallo pasando "mail", «la app Drive no
// vacía con el texto común: cuerpo "vault.emptyMailBody", casilla
// "vault.emptyMailUnderstood"».
func TestDriveVaciarSigueConElTextoComun(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	vacio := ui.NuevoVacioError("matrix.failed", "drive.source")
	var enseñado fyne.CanvasObject
	ConVaciarTrasFallo(vacio, privateDrive.ErrSource, func(k string) string { return k }, func(o fyne.CanvasObject) { enseñado = o }, SalidasTrasFallo{Vaciar: func() {}})
	vacio.AccionSecundaria.(*ui.Boton).AlPulsar()
	if cuerpo, casilla := textosDeConfirmacion(t, enseñado); cuerpo != "vault.emptyBody" || casilla != "vault.emptyUnderstood" {
		t.Fatalf("la app Drive no vacía con el texto común: cuerpo %q, casilla %q", cuerpo, casilla)
	}
	aviso, cuerpo, casilla := textosVaciarPuerta(t, "drive")
	if aviso != "vault.failed" || cuerpo != "vault.emptyBody" || casilla != "vault.emptyUnderstood" {
		t.Fatalf("la puerta del Drive no vacía con el texto común: aviso %q, cuerpo %q, casilla %q", aviso, cuerpo, casilla)
	}
}
