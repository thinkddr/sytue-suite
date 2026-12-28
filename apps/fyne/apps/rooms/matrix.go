// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

// Lo de Rooms que nombra el cifrado de la suite y su cliente de Matrix vive aquí y en
// llamada_cifrada.go, y no entra con `edicionlocal`: Sytue Office habla Matrix sin
// cifrar por `nucleo/local/chat`, y con ellos su binario enlazaría el panel de
// dispositivos (`cifrado`), la sesión de la suite y `nucleo/auth`. Lo que la pantalla
// compartida usa de aquí lo da matrix_local.go en la edición.

package rooms

import (
	"context"
	"errors"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
)

// MotivoDrive es la clave del texto que dice por qué no abrió el Drive de la bóveda, con
// las dos frases de la web para lo que la persona puede arreglar; "" si no se sabe.
func MotivoDrive(err error) string {
	switch {
	case errors.Is(err, guardardrive.ErrBovedaSinClave):
		return "drive.vaultSignIn"
	case errors.Is(err, guardardrive.ErrBovedaPendiente):
		return "drive.vaultPending"
	}
	return cifrado.MotivoDriveDePaso(err)
}

// Cifrado adds Rooms peers and calls to the shared native verification panel.
type Cifrado struct {
	*cifrado.Panel
	API *api.Rooms
}

func NuevoCifrado(sala *Sala, service *api.Rooms, base mx.Config, abrir func(string) error) *Cifrado {
	c := &Cifrado{API: service}
	var bootstrap func(context.Context) (mx.Bootstrap, error)
	if service != nil {
		bootstrap = service.MatrixBootstrap
	}
	c.Panel = &cifrado.Panel{
		Base: base, Abrir: abrir, Bootstrap: bootstrap, Discreto: true,
		Custodio:   c.custodio(),
		AlContexto: func(ctx context.Context) { sala.ctx = ctx },
		AlEsperar: func() { // lo que decía «Desbloqueando…» ya no se está desbloqueando
			if len(sala.mensajes) > 0 {
				sala.pintarMensajes()
				sala.P.Canal.Historial.Refresh()
			}
		},
		Lienzo: func() fyne.Canvas {
			if canvas := fyne.CurrentApp().Driver().CanvasForObject(sala.P.Objeto()); canvas != nil {
				return canvas
			}
			for _, win := range fyne.CurrentApp().Driver().AllWindows() {
				if win != nil && win.Canvas() != nil {
					return win.Canvas()
				}
			}
			return nil
		},
		Traducir: func(key string) string { return sala.P.T.T(key, nil) },
		Copiar:   func(value string) { sala.Copiar(value) },
		Avisar:   func(message string) { sala.P.Avisar(ui.AvisoPeligro, message) },
		Personas: func() []cifrado.Persona {
			peers := make([]cifrado.Persona, 0, len(sala.roster))
			for _, member := range sala.roster {
				if member.ID != sala.Yo {
					peers = append(peers, cifrado.Persona{Subject: member.ID, Name: member.Nombre})
				}
			}
			return peers
		},
		Licencias: "\n" + llamada.ThirdPartyNotices,
	}
	return c
}

type custodioClave = cifrado.CustodioClave

// custodio evita la trampa de la interfaz con un *api.Rooms nil dentro.
func (c *Cifrado) custodio() custodioClave {
	if c.API == nil {
		return nil
	}
	return c.API
}

func (c *Cifrado) restablecer()        { c.Restablecer() }
func (c *Cifrado) t(key string) string { return c.Traducir(key) }

// siSinVerificar abre la verificación si el servicio contestó que el dispositivo que
// escribe no está verificado.
func (c *Cifrado) siSinVerificar(err error) {
	if errors.Is(err, mx.ErrUnverified) {
		c.PedirVerificacion()
	}
}

// rechazadoPorCifrado: el servicio cifrado de la app (`mx.RoomsService`) rechaza sin
// preguntar lo que con el cifrado no puede hacer, como buscar.
func rechazadoPorCifrado(err error) bool { return errors.Is(err, mx.ErrUnsupported) }

// EventoCifrado runs on the UI thread after authenticated Matrix decryption.
// A key that arrives after the metadata receipt retries the visible placeholder.
func (sa *Sala) EventoCifrado(value mx.DecryptedEvent, err error) {
	if err != nil || value.ChannelID == "" || value.ChannelID != sa.abierto {
		return
	}
	retry := sa.P.Canal.Historial.Estado == Cargando || sa.raizHilo != ""
	for _, message := range sa.mensajes {
		if message.EncryptionError && message.MatrixEvent != nil && *message.MatrixEvent == value.Reference {
			retry = true
			break
		}
	}
	if !retry {
		return
	}
	if sa.pararCifrado != nil {
		sa.pararCifrado()
	}
	sa.pararCifrado = sa.Esperar(150*time.Millisecond, func() {
		sa.pararCifrado = nil
		if sa.ctx == nil || sa.ctx.Err() != nil || sa.abierto != value.ChannelID {
			return
		}
		sa.recargarMensajes()
		if sa.raizHilo != "" {
			sa.cargarHilo(false)
		}
	})
}
