// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"errors"
	"net"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/apps/erp"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	localerp "git.sytue.eu/sytue/one/apps/nucleo/local/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
)

// comprobarWebCorreo es «Comprobar la web y el correo» del ERP de Sytue Office
// (`erp.Pantalla.ComprobarWebCorreo`): pide la web de un contacto por el permiso PUNTUAL
// del portero y pregunta por los MX del dominio de cada correo con su resolvedor, los dos
// con el propósito `web-y-correo`, que solo abren cada destino mientras dura esa
// comprobación, la que la persona acaba de pedir. Ninguna configuración lo deja abierto.
func comprobarWebCorreo(l *local.App) func(ctx context.Context, web string, correos []string) erp.ComprobacionWebCorreo {
	return comprobarWebCorreoCon(func() localerp.WebCorreo {
		return localerp.WebCorreo{
			HTTP: l.Red.Puntual(red.WebYCorreo, ""),
			DNS:  l.Red.Resolvedor(red.WebYCorreo, ""),
		}
	})
}

// comprobarWebCorreoCon es comprobarWebCorreo con lo que se le dé para comprobar: lo de
// la app o, en las pruebas, una web y un DNS de mentira. La web y los correos se
// comprueban a la vez: el plazo es el de todo.
func comprobarWebCorreoCon(wc func() localerp.WebCorreo) func(ctx context.Context, web string, correos []string) erp.ComprobacionWebCorreo {
	return func(ctx context.Context, web string, correos []string) erp.ComprobacionWebCorreo {
		c := wc()
		out := erp.ComprobacionWebCorreo{Correos: make([]erp.ComprobacionCorreo, len(correos))}
		var g sync.WaitGroup
		if web != "" {
			out.Web = &erp.ComprobacionWeb{Pedida: web}
			g.Go(func() {
				r, err := c.ComprobarWeb(ctx, web)
				if err != nil {
					if pedida, e := localerp.NormalizarWeb(web); e == nil {
						out.Web.Pedida = pedida
					}
					out.Web.Fallo = falloWeb(err)
					return
				}
				*out.Web = erp.ComprobacionWeb{Pedida: r.Pedida, Final: r.Final, Estado: r.Estado, Titulo: r.Titulo}
			})
		}
		for i, correo := range correos {
			g.Go(func() {
				r, err := c.ComprobarCorreo(ctx, correo)
				if err != nil {
					out.Correos[i] = erp.ComprobacionCorreo{Correo: correo, Fallo: falloCorreo(err)}
					return
				}
				out.Correos[i] = erp.ComprobacionCorreo{Correo: r.Correo, Servidores: r.Servidores}
			})
		}
		g.Wait()
		return out
	}
}

// falloWeb es el fallo de la web que la pantalla dice en su idioma. Que no se pueda abrir
// la conexión con una web es que esa web no responde (el resto de internet puede ir
// bien); que no se pueda ni preguntar al DNS por ella, que no hay red.
func falloWeb(err error) erp.FalloWebCorreo {
	var dns *net.DNSError
	switch {
	case errors.Is(err, localerp.ErrNoEsWeb):
		return erp.WebCorreoNoEsWeb
	case errors.Is(err, localerp.ErrNoExiste):
		return erp.WebCorreoNoExiste
	case errors.Is(err, localerp.ErrCertificado):
		return erp.WebCorreoCertificado
	case errors.Is(err, red.ErrDenegado):
		return erp.WebCorreoSinRed
	case errors.As(err, &dns) && !dns.IsTimeout:
		return erp.WebCorreoSinRed
	}
	return erp.WebCorreoNoResponde
}

// falloCorreo es el fallo de un correo que la pantalla dice en su idioma: lo que no es una
// dirección, el dominio que no existe o no recibe, el portero que no deja preguntar y, lo
// demás, que el DNS no contesta.
func falloCorreo(err error) erp.FalloWebCorreo {
	switch {
	case errors.Is(err, localerp.ErrNoEsCorreo):
		return erp.WebCorreoNoEsCorreo
	case errors.Is(err, localerp.ErrNoExiste):
		return erp.WebCorreoNoExiste
	case errors.Is(err, localerp.ErrNoRecibe):
		return erp.WebCorreoNoRecibe
	case errors.Is(err, red.ErrDenegado):
		return erp.WebCorreoSinRed
	}
	return erp.WebCorreoNoResponde
}
