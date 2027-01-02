// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import "slices"

// # Dónde se quedó la lista
//
// Volver a una carpeta deja la lista donde estaba. Solo mientras dure la sesión, por vista, y
// con el hilo que había arriba en vez de los puntos: entretanto ha podido entrar correo.

// sitioLista es la primera fila visible y cuánto estaba desplazada.
type sitioLista struct {
	hilo string
	dy   float32
}

// claveDeVista distingue unas vistas de otras.
func (b *Buzon) claveDeVista() string {
	switch {
	case b.consulta != "":
		return "busca:" + b.consulta
	case b.externa != nil:
		return "externa:" + b.externa.Unificado + "|" + b.externa.Cuenta + "|" + b.externa.Carpeta
	case b.compartido != nil:
		return "compartido:" + b.compartido.AccountID
	case b.etiquetaID != "":
		return "etiqueta:" + b.etiquetaID
	}
	return "carpeta:" + b.carpetaID
}

// cambiarDeVista apunta dónde se queda la que se deja, antes de vaciar la lista. Solo va
// arriba lo que se pide —«Actualizar», o pulsar la carpeta en la que ya se está, el
// `arribaVez` de la web—: tras deshacer, borrar o reintentar, la lista sigue donde estaba.
func (b *Buzon) cambiarDeVista() {
	nueva := b.claveDeVista()
	if b.sitios == nil {
		b.sitios = map[string]sitioLista{}
	}
	if nueva == b.enPantalla && b.arriba {
		delete(b.sitios, nueva)
	} else if b.P.Bandeja.Estado == Listo {
		delete(b.sitios, b.enPantalla)
		if s, hay := b.P.Bandeja.sitio(); hay {
			b.sitios[b.enPantalla] = s
		}
	}
	b.enPantalla, b.porVolver, b.arriba = nueva, true, false
}

// volverAlSitio pone la lista recién pintada donde estaba.
func (b *Buzon) volverAlSitio() {
	if !b.porVolver || b.P.Bandeja.Estado != Listo {
		return
	}
	b.porVolver = false
	b.P.Bandeja.irASitio(b.sitios[b.enPantalla])
}

func (r *bandejaRenderer) altoDeCelda(i int) float32 {
	if a, hay := r.altos[i]; hay {
		return a
	}
	return AltoFilaConversacion()
}

func (b *Bandeja) sitio() (sitioLista, bool) {
	if b.r == nil || b.r.lista.GetScrollOffset() <= 0 {
		return sitioLista{}, false
	}
	off, y := b.r.lista.GetScrollOffset(), float32(0)
	for i, el := range b.r.elementos {
		alto := b.r.altoDeCelda(i)
		if y+alto > off && !el.esGrupo && !el.esPie && el.indice < len(b.Conversaciones) {
			return sitioLista{b.Conversaciones[el.indice].HiloID, off - y}, true
		}
		y += alto
	}
	return sitioLista{}, false
}

// irASitio desplaza la lista; sin sitio, o si ese hilo ya no está, arriba.
func (b *Bandeja) irASitio(s sitioLista) {
	if b.r == nil {
		return
	}
	i := slices.IndexFunc(b.Conversaciones, func(c Conversacion) bool { return c.HiloID == s.hilo })
	if s.hilo == "" || i < 0 {
		if b.r.lista.GetScrollOffset() > 0 {
			b.r.lista.ScrollToOffset(0)
		}
		return
	}
	y := float32(0)
	for j := range b.r.celdaDeConv(i) {
		y += b.r.altoDeCelda(j)
	}
	b.r.lista.ScrollToOffset(max(y+s.dy, 0))
}

// ---- Buscar solo en esta carpeta ----

// pocosResultados son los que no llenan la lista: por debajo, un filtro o una búsqueda acotada
// piden más páginas solos, hasta el tope.
const pocosResultados = 10

// carpetaDeBusqueda es el nombre de la carpeta desde la que se busca, o vacío si no se puede
// acotar: desde una etiqueta, una cuenta externa o «Todos los buzones» no hay una.
func (b *Buzon) carpetaDeBusqueda() string {
	if b.consulta == "" || b.externa != nil || b.compartido != nil {
		return ""
	}
	for _, c := range b.carpetas {
		if c.ID == b.carpetaID && b.carpetaID != "" {
			return RotuloCarpeta(b.P.T, c.Name, c.Role)
		}
	}
	return ""
}

// acotarBusqueda deja ver solo los resultados de la carpeta, o todos.
func (b *Buzon) acotarBusqueda(solo bool) {
	b.soloCarpeta = solo
	b.P.Bandeja.Marcadas, b.ancla = map[string]bool{}, -1
	b.cursorAtajo, b.paginasFiltro = 0, 0
	b.pintarLista()
	b.P.Bandeja.irASitio(sitioLista{})
}

// sinLeerDeLaVista es el número del lateral para la carpeta o la etiqueta que se mira; nil si
// lo que se ve no es entero: con un filtro, en una búsqueda o en buzones mezclados.
func (b *Buzon) sinLeerDeLaVista() *int {
	if b.consulta != "" || b.P.Bandeja.Filtro != FiltroTodas || b.compartido != nil {
		return nil
	}
	if b.externa != nil {
		if b.externa.Mezclada() {
			return nil
		}
		for _, c := range b.P.Menu.Cuentas {
			for _, f := range c.Carpetas {
				if c.ID == b.externa.Cuenta && f.ID == b.externa.Carpeta {
					n := int(f.Unread)
					return &n
				}
			}
		}
		return nil
	}
	if b.etiquetaID != "" {
		for _, e := range b.P.Menu.Etiquetas {
			if e.ID == b.etiquetaID {
				return &e.SinLeer
			}
		}
		return nil
	}
	if c, hay := b.carpetaActual(); hay && c.Rol != "drafts" {
		return &c.SinLeer
	}
	return nil
}
