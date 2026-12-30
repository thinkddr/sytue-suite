// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// listaDeVarios es marcar varios de una lista (ListaDeVarios.tsx): las opciones de una
// selección múltiple o los registros de un enlace. La usan el selector de una celda y la
// ficha del registro. En un enlace cuya tabla se puede escribir, lo que se busca y no está
// se crea sin salir de aquí: antes había que cerrar, cambiar de tabla, darlo de alta y
// volver a empezar.
type listaDeVarios struct {
	p        *Pantalla
	b        *Base
	campo    api.BasesField
	marcados map[string]bool
	// fuera son los marcados que no están entre las opciones (un valor que ya no es opción,
	// un enlace más allá de los que se cargan): se ven y se pueden desmarcar.
	fuera []opcion
	// buscar es el MISMO campo entre repintados: escribir no puede perder el foco.
	buscar  *ui.Entrada
	creando bool
	fallo   string
	// alCambiar vuelve a pintar lo que la lleva dentro.
	alCambiar func()
}

// umbralBusqueda es a partir de cuántas opciones la lista lleva su búsqueda.
const umbralBusqueda = 8

func (p *Pantalla) nuevaListaDeVarios(campo api.BasesField, r api.BasesRecord) *listaDeVarios {
	rotulo := p.t("record.search", i18n.Vars{"name": campo.Name})
	l := &listaDeVarios{p: p, b: p.abierta, campo: campo, marcados: map[string]bool{}, buscar: ui.NuevoBuscador(rotulo)}
	l.buscar.Rotulo = rotulo
	l.buscar.AlCambiar(func(string) { l.repintar() })
	elegidos := copiatabla.Cadenas(r.Data[campo.ID])
	if campo.Kind == api.BasesKindLink {
		elegidos = r.Links[campo.ID]
	}
	opciones := l.opciones()
	for _, id := range elegidos {
		l.marcados[id] = true
		if !slices.ContainsFunc(opciones, func(o opcion) bool { return o.id == id }) {
			etiqueta := id
			if campo.Kind == api.BasesKindLink {
				etiqueta = nombresDeEnlace(api.BasesRecord{Links: map[string][]string{campo.ID: {id}}}, campo, l.b.etiquetas)[0]
			}
			l.fuera = append(l.fuera, opcion{id, etiqueta})
		}
	}
	return l
}

func (l *listaDeVarios) repintar() {
	if l.alCambiar != nil {
		l.alCambiar()
	}
}

// opciones son las que se ofrecen: las del campo o los registros de la tabla enlazada.
func (l *listaDeVarios) opciones() []opcion {
	if l.campo.Kind == api.BasesKindLink {
		return l.b.opciones[l.campo.LinkTableID]
	}
	out := make([]opcion, len(l.campo.Choices))
	for i, o := range l.campo.Choices {
		out[i] = opcion{o, o}
	}
	return out
}

func (l *listaDeVarios) todas() []opcion { return slices.Concat(l.opciones(), l.fuera) }

// ids son los marcados, en el orden de las opciones y no en el de los toques.
func (l *listaDeVarios) ids() []string {
	ids := []string{}
	for _, o := range l.todas() {
		if l.marcados[o.id] {
			ids = append(ids, o.id)
		}
	}
	return ids
}

// destino es la tabla enlazada si se puede crear en ella.
func (l *listaDeVarios) destino() (api.BasesTable, bool) {
	i := slices.IndexFunc(l.b.Tablas, func(t api.BasesTable) bool { return t.ID == l.campo.LinkTableID })
	if l.campo.Kind != api.BasesKindLink || i < 0 || l.b.sinAcceso() {
		return api.BasesTable{}, false
	}
	return l.b.Tablas[i], puedeEscribir(l.b.rolEn(l.b.Tablas[i]))
}

func (l *listaDeVarios) conBusqueda() bool {
	_, crea := l.destino()
	return crea || len(l.todas()) > umbralBusqueda
}

// objeto es la lista a ese ancho.
func (l *listaDeVarios) objeto(ancho float32) fyne.CanvasObject {
	p := l.p
	_, crea := l.destino()
	todas := l.todas()
	q := strings.TrimSpace(l.buscar.Texto())
	var hijos, casillas []fyne.CanvasObject
	if l.conBusqueda() {
		hijos = append(hijos, l.buscar)
	}
	existe := false
	for _, o := range todas {
		existe = existe || buscar.Plegar(o.etiqueta) == buscar.Plegar(q)
		if !buscar.Contiene(o.etiqueta, q) {
			continue
		}
		x := ui.NuevaCasilla(o.etiqueta, func(si bool) { l.marcados[o.id] = si })
		x.Marcada = l.marcados[o.id]
		casillas = append(casillas, x)
	}
	apagado := func(clave string) fyne.CanvasObject {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		return ui.NuevoParrafo(p.t(clave), tema.TextoSM, ui.Normal, "text-muted", v).A(ancho)
	}
	switch {
	case len(todas) == 0 && !crea:
		hijos = append(hijos, apagado("pick.none"))
	case len(todas) == 0 && q == "":
		hijos = append(hijos, apagado("pick.createHelp"))
	case len(casillas) == 0 && len(todas) > 0:
		hijos = append(hijos, apagado("record.noMatches"))
	case len(casillas) > 0:
		hijos = append(hijos, container.New(ui.Columna{Hueco: tema.Espacio(2)}, casillas...))
	}
	if crea && q != "" && !existe {
		x := botonSM(p.t("pick.create", i18n.Vars{"name": q}), ui.Secundario, func() { l.crear(q) }).ConIcono(iconos.Mas, 14)
		x.Inerte = l.creando
		hijos = append(hijos, container.New(ui.Fila{}, x))
	}
	if l.fallo != "" {
		hijos = append(hijos, alerta(l.fallo, tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, hijos...)
}

// crear da de alta en la tabla enlazada un registro con ese nombre y lo deja marcado.
func (l *listaDeVarios) crear(nombre string) {
	p, b := l.p, l.b
	destino, puede := l.destino()
	if !puede || l.creando {
		return
	}
	datos, vale := datosDeNombre(destino.Fields, nombre)
	if !vale {
		l.fallo = p.t("pick.cannotCreate")
		l.repintar()
		return
	}
	l.creando, l.fallo = true, ""
	l.repintar()
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		r, err := p.svc.CreateRecord(ctx, destino.ID, datos, nil)
		enHilo(func() {
			l.creando = false
			if err != nil {
				l.fallo = p.mensajeDeError(err)
				l.repintar()
				return
			}
			nueva := opcion{r.ID, etiquetaDeRegistro(destino.Fields, r)}
			b.opciones[destino.ID] = append(slices.Clone(b.opciones[destino.ID]), nueva)
			b.etiquetas[destino.ID] = conEntrada(b.etiquetas[destino.ID], nueva.id, nueva.etiqueta, true)
			l.marcados[nueva.id] = true
			l.buscar.PonerTexto("")
			if p.abierta == b && b.Activa == destino.ID {
				b.vent.anadir(r)
				p.ponerRejilla()
				p.Repintar()
			}
			l.repintar()
		})
	})
}

// rolEn es lo que se puede hacer en una tabla de la base.
func (b *Base) rolEn(t api.BasesTable) string {
	if t.ID == b.Activa {
		return b.rol()
	}
	if t.Role != "" {
		return t.Role
	}
	return b.Datos.Role
}
