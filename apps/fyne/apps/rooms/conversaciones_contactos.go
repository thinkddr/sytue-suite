// SPDX-License-Identifier: Apache-2.0
package rooms

import (
	"context"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

type libretaExterna struct {
	cuenta, filtro, cursor string
	personas               []api.ExternalContact
	fallo                  bool
}

func (c *conversacionExterna) contactos(id string, zoom bool) []fyne.CanvasObject {
	t := c.sa.P.T
	mostrar := c.libreta.cuenta == id
	cambiar := c.boton("dataflow.item.contacts", func() {
		c.libreta = libretaExterna{}
		if mostrar {
			c.pintar()
			return
		}
		c.libreta.cuenta = id
		c.cargarContactos(id)
	})
	if !mostrar {
		return []fyne.CanvasObject{cambiar}
	}
	campo := ui.NuevaEntrada(t.T("dm.searchPlaceholder", nil))
	campo.Rotulo = t.T("dataflow.item.contacts", nil)
	campo.PonerTexto(c.libreta.filtro)
	lista := container.New(ui.Columna{Hueco: tema.Espacio(1)})
	filtrar := func(filtro string) {
		c.libreta.filtro = filtro
		lista.Objects = nil
		for _, p := range c.libreta.personas {
			if filtro != "" && !buscar.Contiene(p.Name+" "+p.Email, filtro) {
				continue
			}
			lista.Objects = append(lista.Objects, c.tarjetaContacto(id, p, zoom))
		}
		if len(lista.Objects) == 0 && !c.ocupado && !c.libreta.fallo {
			lista.Objects = append(lista.Objects, c.texto(t.T("search.noResults", nil)))
		}
		lista.Refresh()
	}
	filtrar(c.libreta.filtro)
	campo.AlCambiar(filtrar)
	hijos := []fyne.CanvasObject{cambiar, campo, lista}
	if c.libreta.fallo {
		hijos = append(hijos, c.texto(t.T("appConnection.failed", nil)), c.boton("action.retry", func() { c.cargarContactos(id) }))
		if !zoom {
			hijos = append(hijos, c.boton("appConnection.authorize", c.autorizar))
		}
	} else if c.libreta.cursor != "" {
		hijos = append(hijos, c.boton("action.loadMore", func() { c.cargarContactos(id) }))
	}
	return hijos
}

func (c *conversacionExterna) tarjetaContacto(id string, p api.ExternalContact, zoom bool) fyne.CanvasObject {
	correo := p.Email
	if correo == p.Name {
		correo = ""
	}
	b := ui.NuevaTarjetaEleccion(p.Name, correo, func() {
		if !zoom {
			c.abrirDirecto(id, p)
			return
		}
		t := c.sa.P.T
		if err := api.AbrirCorreo(fyne.CurrentApp(), p.Email, t.T("link.joinMeeting", i18n.Vars{"provider": "Zoom"}), c.enlaceMeet); err != nil {
			c.sa.P.Avisar(ui.AvisoPeligro, t.T("share.failed", nil))
		}
	})
	b.Ancho = max(180, min(520, c.lienzo.Size().Width-48))
	b.Inerte = c.ocupado || c.cargando || zoom && p.Email == ""
	return b
}

func (c *conversacionExterna) cargarContactos(id string) {
	if c.ocupado || c.cerrado || id == "" || id != c.libreta.cuenta {
		return
	}
	c.ocupado = true
	c.libreta.fallo = false
	cursor := c.libreta.cursor
	c.pintar()
	pedirEn(c.ctx, c.sa, func(ctx context.Context) (api.ExternalContacts, error) {
		return c.sa.CuentasApps.ExternalContacts(ctx, id, cursor)
	}, func(p api.ExternalContacts, err error) {
		if c.cerrado {
			return
		}
		c.ocupado = false
		if c.libreta.cuenta != id {
			c.pintar()
			return
		}
		c.libreta.fallo = err != nil
		if err == nil {
			vistos := map[string]bool{}
			for _, prev := range c.libreta.personas {
				vistos[prev.ID] = true
			}
			for _, persona := range p.Items {
				if !vistos[persona.ID] {
					c.libreta.personas = append(c.libreta.personas, persona)
					vistos[persona.ID] = true
				}
			}
			c.libreta.cursor = p.NextCursor
		}
		c.pintar()
	})
}

func (c *conversacionExterna) abrirDirecto(id string, persona api.ExternalContact) {
	if c.ocupado || c.cerrado || id != c.instancia {
		return
	}
	c.ocupado = true
	c.errorClave = ""
	c.pintar()
	pedirEn(c.ctx, c.sa, func(ctx context.Context) (api.ExternalChatChannel, error) {
		return c.sa.CuentasApps.ExternalDirect(ctx, id, persona.ID)
	}, func(canal api.ExternalChatChannel, err error) {
		if c.cerrado {
			return
		}
		c.ocupado = false
		if err != nil || id != c.instancia || canal.ID == "" || canal.Kind != "direct" {
			c.errorClave = "appConnection.failed"
			c.pintar()
			return
		}
		canal.Name = persona.Name
		c.canales = slices.DeleteFunc(c.canales, func(ch api.ExternalChatChannel) bool { return ch.ID == canal.ID })
		c.canales = append(c.canales, canal)
		c.remoto = canal.ID
		c.paso = 3
		c.avanzar()
	})
}
