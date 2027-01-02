// SPDX-License-Identifier: Apache-2.0
package rooms

import (
	"context"
	"embed"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

//go:embed servicios/*.svg
var marcasExternas embed.FS

func simboloServicio(nombre string, lado float32) fyne.CanvasObject {
	marca := map[string]string{"Slack": "slack", "Microsoft Teams": "teams", "Zoom": "zoom", "Google Chat": "google-chat", "Google Meet": "google-meet"}[nombre]
	svg, err := marcasExternas.ReadFile("servicios/" + marca + ".svg")
	if err != nil {
		return ui.NuevoAvatar(nombre).Con(ui.AvatarSM)
	}
	return container.NewCenter(iconos.DeSVG(svg, fyne.NewSize(lado, lado)).Objeto())
}

func avatarServicio(nombre string) fyne.CanvasObject { return simboloServicio(nombre, 36) }

// Una cuenta autorizada puede carecer de licencia para el chat. Solo una
// lectura de canales confirma el acceso durante esta apertura del selector.
func (c *conversacionExterna) estadoAcceso(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	clave := "meet.connected"
	for _, id := range ids {
		if ok, comprobada := c.accesoCanales[id]; !comprobada {
			clave = "external.linked"
		} else if !ok {
			return "appConnection.review"
		}
	}
	return clave
}

func (c *conversacionExterna) tarjetaServicio(nombre, estado string, disponible bool, abrir func()) fyne.CanvasObject {
	detalle := ""
	if !disponible {
		detalle = c.sa.P.T.T("external.unavailable", i18n.Vars{"provider": nombre})
	}
	b := ui.NuevaTarjetaEleccion(nombre, detalle, abrir)
	b.Densa = true
	b.Inerte = c.ocupado || c.cargando || !disponible
	b.Ancho = max(140, min(468, c.lienzo.Size().Width-104))
	if estado != "" && disponible {
		b.Insignia = c.sa.P.T.T(estado, nil)
		b.TonoInsignia = ui.InsigniaNeutra
		switch estado {
		case "meet.connected":
			b.TonoInsignia = ui.InsigniaExito
		case "appConnection.review":
			b.TonoInsignia = ui.InsigniaAviso
		}
	}
	return container.NewBorder(nil, nil, avatarServicio(nombre), nil, b)
}

func (c *conversacionExterna) elegirConversaciones(id string, propias []string) {
	c.proveedor, c.instancia, c.esperada, c.pendiente = id, "", "", ""
	c.libreta = libretaExterna{}
	c.errorClave = ""
	c.paso = 1
	if len(propias) == 0 {
		for _, a := range c.cuentas.Items {
			if a.Provider == c.proveedor && !a.PendingConsent && a.InstanceID != "" {
				if c.instancia != "" {
					c.instancia = ""
					break
				}
				c.instancia = a.InstanceID
			}
		}
	}
	if len(propias) == 1 {
		c.instancia = propias[0]
		c.cargarCanales(false)
		return
	}
	c.pintar()
}

func (c *conversacionExterna) serviciosExternos() []fyne.CanvasObject {
	t := c.sa.P.T
	hijos := []fyne.CanvasObject{ui.NuevoRotulo(t.T("sidebar.directMessages", nil), tema.TextoBase, ui.SemiNegrita, "text")}
	for _, p := range proveedoresConversaciones {
		var propias []string
		for _, a := range c.cuentas.Items {
			if a.Provider == p.id && a.Connected {
				propias = append(propias, a.InstanceID)
			}
		}
		estado := c.estadoProveedor(p.id)
		hijos = append(hijos, c.tarjetaServicio(p.nombre, c.estadoAcceso(propias), !estado.DisabledByOrg && (estado.Available || len(propias) > 0), func() { c.elegirConversaciones(p.id, propias) }))
	}
	hijos = append(hijos, c.texto(t.T("external.body", nil)))
	if len(c.cuentas.Meetings) > 0 {
		hijos = append(hijos, ui.NuevoRotulo(t.T("external.meet.title", nil), tema.TextoBase, ui.SemiNegrita, "text"))
	}
	for _, p := range []struct{ id, nombre string }{{"zoom", "Zoom"}, {"microsoft-teams", "Microsoft Teams"}, {"google-meet", "Google Meet"}} {
		existe, activa, disponible := false, false, false
		for _, m := range c.cuentas.Meetings {
			if m.Provider != p.id {
				continue
			}
			existe = true
			activa = activa || m.Connected
			disponible = disponible || !m.DisabledByOrg && (m.Available || m.Connected)
		}
		if !existe {
			continue
		}
		estado := ""
		if activa {
			estado = "external.linked"
		}
		hijos = append(hijos, c.tarjetaServicio(p.nombre, estado, disponible, func() {
			c.video = true
			c.errorClave = ""
			c.libreta = libretaExterna{}
			c.cambiarProveedorMeet(p.id)
			c.pintar()
		}))
	}
	return hijos
}

func canalVisible(s api.ExternalChannelSelection, id string) bool {
	return s.All != slices.Contains(s.IDs, id)
}

func (c *conversacionExterna) guardarSeleccion() {
	if c.ocupado || c.editarCanales == nil {
		return
	}
	elegidos := *c.editarCanales
	id := c.instancia
	c.ocupado = true
	c.errorClave = ""
	c.pintar()
	pedirEn(c.ctx, c.sa, func(ctx context.Context) (api.ExternalChannelSelection, error) {
		return c.sa.CuentasApps.SaveExternalChannels(ctx, id, elegidos)
	}, func(p api.ExternalChannelSelection, err error) {
		if c.cerrado {
			return
		}
		c.ocupado = false
		if err != nil {
			c.errorClave = "appConnection.failed"
		} else if c.instancia == id {
			c.seleccion = p
			c.editarCanales = nil
			c.filtro = ""
		}
		c.pintar()
	})
}

func (c *conversacionExterna) editarSeleccion() []fyne.CanvasObject {
	t := c.sa.P.T
	if c.editarCanales == nil {
		rotulo := t.T("external.allChannels", nil)
		if !c.seleccion.All || len(c.seleccion.IDs) > 0 {
			rotulo = t.T("sidebar.channels", nil)
			if !c.seleccion.All {
				rotulo = t.T("select.count", i18n.Vars{"count": len(c.seleccion.IDs)})
			}
		}
		editar := c.boton("action.edit", func() { s := c.seleccion; s.IDs = slices.Clone(s.IDs); c.editarCanales = &s; c.pintar() })
		return []fyne.CanvasObject{container.NewBorder(nil, nil, nil, editar, ui.NuevoRotulo(rotulo, tema.TextoSM, ui.SemiNegrita, "text"))}
	}
	s := c.editarCanales
	todos := s.All && len(s.IDs) == 0
	casilla := ui.NuevaCasilla(t.T("external.allChannels", nil), func(bool) { *s = api.ExternalChannelSelection{All: !todos, IDs: []string{}}; c.pintar() })
	casilla.Marcada = todos
	casilla.Parcial = len(s.IDs) > 0
	casilla.AnchoEtiqueta = max(116, min(442, c.lienzo.Size().Width-98))
	if c.ocupado {
		casilla.Disable()
	}
	guardar := c.boton("action.save", c.guardarSeleccion).Con(ui.Primario, ui.TallaSM)
	guardar.Inerte = guardar.Inerte || !s.All && len(s.IDs) == 0
	cancelar := c.boton("action.cancel", func() { c.editarCanales = nil; c.errorClave = ""; c.pintar() })
	return []fyne.CanvasObject{casilla, container.New(ui.Fila{Hueco: tema.Espacio(2)}, cancelar, guardar)}
}

func (c *conversacionExterna) selectorCanal() fyne.CanvasObject {
	ancho := max(160, min(520, c.lienzo.Size().Width-52))
	filas := container.New(ui.Columna{Hueco: tema.Espacio(1)})
	canales := slices.Clone(c.canales)
	slices.SortStableFunc(canales, func(a, b api.ExternalChatChannel) int {
		if (a.Kind == "direct") != (b.Kind == "direct") {
			if a.Kind == "direct" {
				return 1
			}
			return -1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	anterior := ""
	for _, canal := range canales {
		if c.editarCanales == nil && !canalVisible(c.seleccion, canal.ID) {
			continue
		}
		if c.filtro != "" && !buscar.Contiene(canal.Name, c.filtro) {
			continue
		}
		grupo := "sidebar.channels"
		if canal.Kind == "direct" {
			grupo = "sidebar.directMessages"
		}
		if anterior != grupo {
			anterior = grupo
			filas.Objects = append(filas.Objects, ui.NuevoRotulo(c.sa.P.T.T(grupo, nil), tema.TextoSM, ui.SemiNegrita, "text-muted"))
		}
		fila := c.filaCanalExterno(canal, ancho)
		filas.Objects = append(filas.Objects, container.NewBorder(nil, nil, simboloServicio(c.nombre(), 22), nil, fila))
	}
	if len(filas.Objects) == 0 && len(c.canales) > 0 && !c.ocupado {
		return c.texto(c.sa.P.T.T("search.noResults", nil))
	}
	return filas
}

func (c *conversacionExterna) filaCanalExterno(canal api.ExternalChatChannel, ancho float32) fyne.CanvasObject {
	nombre := canal.Name
	if canal.Kind != "direct" {
		nombre = "#" + nombre
	}
	if s := c.editarCanales; s != nil {
		casilla := ui.NuevaCasilla(nombre, func(bool) {
			if i := slices.Index(s.IDs, canal.ID); i >= 0 {
				s.IDs = slices.Delete(s.IDs, i, i+1)
			} else {
				s.IDs = append(s.IDs, canal.ID)
			}
			c.pintar()
		})
		casilla.Marcada = canalVisible(*s, canal.ID)
		casilla.AnchoEtiqueta = ancho - 76
		if c.ocupado {
			casilla.Disable()
		}
		return casilla
	}
	tarjeta := ui.NuevaTarjetaEleccion(nombre, "", func() { c.remoto = canal.ID; c.paso = 3; c.avanzar() })
	tarjeta.Densa, tarjeta.Inerte, tarjeta.Ancho = true, c.ocupado, ancho-36
	return tarjeta
}

func (c *conversacionExterna) volverALista() {
	if c.ocupado || c.incierto || c.cargando || len(c.archivos) > 0 || strings.TrimSpace(c.entrada.Texto()) != "" {
		return
	}
	c.version++
	if c.temporizador != nil {
		c.temporizador.Stop()
	}
	c.lector, c.cursorIniciado, c.paso = false, false, 2
	c.hilo, c.edicion, c.remoto, c.cursor, c.errorClave = "", "", "", "", ""
	c.entrada.PonerTexto("")
	c.mensajes = nil
	c.d.Titulo = c.sa.P.T.T("external.title", nil)
	c.pintar()
}
