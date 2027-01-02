// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// opcion es un registro de una tabla enlazada, con el nombre con el que se ofrece.
type opcion struct{ id, etiqueta string }

// elegirTabla cambia la tabla que se mira: sus vistas guardadas, y se vuelve a «todos
// los registros».
func (p *Pantalla) elegirTabla(id string) {
	b := p.abierta
	b.Activa, b.VistaID, b.Vistas, b.Estado = id, b.baseRec.Vistas[id], nil, ""
	if b.irA.registro != "" {
		b.VistaID = "" // un enlace a un registro no hereda el filtro de la última vista
	}
	b.tablaRec = tablaDe(p.recordado(claveTabla + id))
	b.hechos, b.rehechos = nil, nil
	b.desmarcar()
	b.Campos, b.vent, b.RolTabla, b.Recalculando = nil, sinVentanas(), "", false
	// Otra tabla, otros campos: la búsqueda y el orden de un momento no la siguen.
	if b.espera != nil {
		b.espera.Stop()
	}
	b.lectura, b.espera = lectura{}, nil
	b.busqueda = p.nuevoBuscador(b)
	b.rejilla = nuevaRejilla(p.t)
	b.rejilla.idioma = p.tr.Locale()
	b.rejilla.AlCambiar = func(r api.BasesRecord, campo api.BasesField, valor any) {
		p.cambiar(r, map[string]any{campo.ID: valor}, nil)
	}
	b.rejilla.AlElegirVarios = p.dialogoVarios
	b.rejilla.AlAbrir = func(r api.BasesRecord) { p.abrirRegistro(r, false) }
	b.rejilla.AlComentar = p.comentarRegistro
	// Intro sobre una celda de adjuntos abre la ficha, que es donde se ven y se suben.
	b.rejilla.AlPegar = p.pegar
	b.rejilla.AlAdjuntos = func(r api.BasesRecord, _ api.BasesField) { p.abrirRegistro(r, false) }
	b.rejilla.AlMover = func(pos fyne.Position, tam fyne.Size) {
		p.dejarALaVista(pos, tam)
		p.alEnfocarCelda(b)
	}
	b.rejilla.AlAyuda = p.verAtajos
	b.rejilla.AlEscribir = p.cambiarVarios
	b.rejilla.AlHistoria = p.moverHistoria
	b.rejilla.AlRango = p.Repintar
	b.rejilla.AlPlegar = p.plegar
	b.rejilla.AlAbrirEnlazado = func(campo api.BasesField, id string) { p.abrirEnlazado(campo, id, nil) }
	// `overflow-auto`: la rejilla se desplaza de lado y la rueda sigue bajando la página.
	b.lado = ui.NuevoDesplazaLado(b.rejilla, 0, func() fyne.Scrollable {
		if p.scroll == nil {
			return nil
		}
		return p.scroll
	})
	b.lado.AlDesplazar = p.fijarRejilla
	if p.scroll != nil {
		p.scroll.Offset = fyne.Position{}
	}
	if b.rt != nil {
		b.rt.ponerLatido(p.latidoDe(b), true) // otra tabla: los demás lo saben ya
	}
	p.Repintar()
	if id == "" || p.svc == nil {
		return
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		vistas, err := p.svc.ListViews(ctx, id)
		enHilo(func() {
			if p.abierta != b || b.Activa != id || err != nil {
				return
			}
			b.Vistas = vistas
			switch v := b.vista(); {
			case v == nil && b.VistaID != "":
				p.elegirVista("") // la recordada ya no existe
			case v != nil:
				p.alLlegarLaVista()
			default:
				p.Repintar()
			}
		})
	})
	p.cargarRegistros("inicio")
}

// elegirVista cambia la vista guardada que se mira ("" = todos los registros).
func (p *Pantalla) elegirVista(id string) {
	b := p.abierta
	b.VistaID, b.vent = id, sinVentanas()
	b.enlaces, b.enlaceNuevo, b.falloEnlaces = nil, "", ""
	b.desmarcar()
	b.lado.Mostrar(0, 0) // otra vista, otros registros: se vuelve al principio también de lado
	p.alLlegarLaVista()
	p.cargarRegistros("inicio")
}

// alLlegarLaVista enseña la vista elegida: lo que ya haya cargado, con sus columnas y sus
// grupos, y los enlaces públicos si es un formulario.
func (p *Pantalla) alLlegarLaVista() {
	b := p.abierta
	if v := b.vista(); v != nil && v.Kind == api.BasesForm && puedeEsquema(b.Datos.Role) && !p.SinFormularios {
		p.cargarEnlaces()
	}
	p.ponerRejilla()
	p.Repintar()
}

// vista es la vista guardada que se está mirando, o nil.
func (b *Base) vista() *api.BasesView {
	for i := range b.Vistas {
		if b.Vistas[i].ID == b.VistaID {
			return &b.Vistas[i]
		}
	}
	return nil
}

// campoDelTablero es el campo de selección por el que agrupa la vista que se mira, si es
// un tablero. Sin él (se borró el campo, o ya no es una elección) la vista se pinta en rejilla.
func (b *Base) campoDelTablero() (api.BasesField, bool) {
	v := b.vista()
	if v == nil || v.Kind != api.BasesKanban {
		return api.BasesField{}, false
	}
	for _, c := range b.Campos {
		if c.ID == v.Config.GroupBy && c.Kind == api.BasesKindSelect {
			return c, true
		}
	}
	return api.BasesField{}, false
}

// rol es el de la tabla si el servicio lo ha dicho, y si no el de la base.
func (b *Base) rol() string {
	if b.RolTabla != "" {
		return b.RolTabla
	}
	return b.Datos.Role
}

// cargarRegistros pide la primera ventana ("inicio"), la que sigue ("mas") o la anterior
// ("antes"): `GET /tables/{id}/records` con el cursor de la página, nunca la tabla entera.
func (p *Pantalla) cargarRegistros(hacia string) {
	b := p.abierta
	if b == nil || b.Activa == "" || p.svc == nil {
		return
	}
	tabla, vista, v, cursor, l := b.Activa, b.VistaID, b.vent, "", b.lectura
	switch hacia {
	case "mas":
		if cursor = v.siguiente; cursor == "" {
			return
		}
	case "antes":
		var hay bool
		if cursor, hay = cursorAnterior(v); !hay {
			return
		}
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		pag, err := p.svc.ListRecordsCon(ctx, tabla, vista, cursor, pagina, l.api())
		var opciones map[string][]opcion
		if err == nil && hacia == "inicio" {
			opciones, err = p.opcionesDeEnlaces(ctx, pag.Fields)
		}
		enHilo(func() {
			if p.abierta == b && b.Activa == tabla && b.VistaID == vista && b.lectura == l {
				p.recibirPagina(hacia, v, pag, opciones, err)
			}
		})
	})
}

// opcionesDeEnlaces pide las etiquetas y opciones de los campos de enlace: los registros
// de cada tabla destino.
func (p *Pantalla) opcionesDeEnlaces(ctx context.Context, campos []api.BasesField) (map[string][]opcion, error) {
	opciones := map[string][]opcion{}
	for _, c := range campos {
		if c.Kind != api.BasesKindLink || c.LinkTableID == "" || opciones[c.LinkTableID] != nil {
			continue
		}
		otra, err := p.svc.ListRecords(ctx, c.LinkTableID, "", "", maxOpcionesEnlace)
		if err != nil {
			return nil, err
		}
		lista := make([]opcion, len(otra.Records))
		for i, r := range otra.Records {
			lista[i] = opcion{r.ID, etiquetaDeRegistro(otra.Fields, r)}
		}
		opciones[c.LinkTableID] = lista
	}
	return opciones, nil
}

// recibirPagina pone en la base abierta la página que ha llegado (o su fallo).
func (p *Pantalla) recibirPagina(hacia string, v ventanas, pag api.BasesRecordPage, opciones map[string][]opcion, err error) {
	b := p.abierta
	if err != nil {
		// El cursor es del orden de la vista: si la vista cambió, se vuelve a empezar.
		var e *api.Error
		if hacia != "inicio" && errors.As(err, &e) && e.Status == http.StatusUnprocessableEntity {
			b.vent = sinVentanas()
			p.cargarRegistros("inicio")
			return
		}
		b.Fallo = p.mensajeDeError(err)
		p.Repintar()
		return
	}
	b.Campos, b.RolTabla, b.Recalculando, b.Fallo = pag.Fields, pag.Role, pag.Recalculating, ""
	switch hacia {
	case "mas":
		b.vent = avanzar(v, pag)
	case "antes":
		b.vent = retroceder(v, pag)
	default:
		b.vent = empezar(pag)
	}
	b.Estado = ""
	if hacia != "inicio" {
		desde := b.vent.primera * pagina
		b.Estado = p.t("grid.window", i18n.Vars{"from": desde + 1, "to": desde + len(b.vent.registros())})
	}
	b.ponerOpciones(opciones)
	p.ponerRejilla()
	p.Repintar()
	if hacia == "inicio" {
		p.pedirResumen()
	}
	if hacia == "inicio" && b.irA.registro != "" && b.irA.tabla == b.Activa {
		p.irAlRegistro(b.irA.registro, b.irA.ficha)
		b.irA.tabla, b.irA.registro = "", ""
	}
}

// ponerOpciones guarda los registros que se ofrecen de cada tabla enlazada, y cómo se llaman.
func (b *Base) ponerOpciones(opciones map[string][]opcion) {
	for destino, lista := range opciones {
		b.opciones[destino] = lista
		b.etiquetas[destino] = map[string]string{}
		for _, o := range lista {
			b.etiquetas[destino][o.id] = o.etiqueta
		}
	}
}

// renombrarOpcion cambia cómo se llama un registro de una tabla enlazada.
func (b *Base) renombrarOpcion(tabla string, nueva opcion) {
	lista := slices.Clone(b.opciones[tabla])
	if i := slices.IndexFunc(lista, func(o opcion) bool { return o.id == nueva.id }); i >= 0 {
		lista[i] = nueva
	}
	b.opciones[tabla] = lista
	b.etiquetas[tabla] = conEntrada(b.etiquetas[tabla], nueva.id, nueva.etiqueta, true)
}

// irAlRegistro abre la ficha del registro de un enlace y, si es el aviso de un comentario,
// su hilo. Se pide suelto: no tiene por qué estar en la primera ventana de la rejilla.
func (p *Pantalla) irAlRegistro(id string, soloFicha bool) {
	b := p.abierta
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		r, err := p.svc.GetRecord(ctx, id)
		enHilo(func() {
			if p.abierta != b {
				return
			}
			if err != nil {
				b.Fallo = p.mensajeDeError(err)
				if estadoDe(err) == http.StatusNotFound {
					b.Fallo = p.t("record.linkGone")
				}
				p.Repintar()
				return
			}
			p.abrirRegistro(r, false)
			if p.ficha != nil && !soloFicha {
				p.ficha.verComentarios()
			}
		})
	})
}

// ponerRejilla le da a la rejilla lo que hay en memoria.
func (p *Pantalla) ponerRejilla() {
	b := p.abierta
	g := b.rejilla
	if t := b.tabla(); t != nil {
		g.Tabla = t.Name
	}
	g.PuedeEditar, g.Etiquetas, g.Desde = puedeEscribir(b.rol()), b.etiquetas, b.vent.primera*pagina
	if b.rt != nil {
		g.Presentes = presentesPorCelda(b.rt.presentes, b.Activa, p.conn)
	}
	rec := &b.tablaRec
	g.Anchos, g.Color = rec.Anchos, nil
	if i := indiceDe(b.Campos, rec.Color); i >= 0 && b.Campos[i].Kind == api.BasesKindSelect {
		g.Color = &b.Campos[i]
	}
	g.Ajustes = p.ajustesDeColumna()
	g.Marcadas, g.AlMarcar, g.AlMarcarTodas = b.marcadas, nil, nil
	if g.PuedeEditar && !b.sinAcceso() {
		g.AlMarcar, g.AlMarcarTodas = p.marcarFila, p.marcarTodas
	}
	// En el menú ▾ de cada cabecera, lo que cambia el campo es solo para quien puede
	// cambiar el esquema.
	g.AlCampo, g.AlMoverCampo, g.AlNuevoCampo = nil, nil, nil
	if puedeEsquema(b.Datos.Role) {
		g.AlCampo, g.AlNuevoCampo = p.alCampo, p.dialogoCampo
		// Mover solo cuando la rejilla enseña el orden de la tabla: con una vista que
		// elige sus campos manda el orden de la vista, y mover no se vería.
		if v := b.vista(); v == nil || len(v.Config.Fields) == 0 {
			g.AlMoverCampo = p.moverCampo
		}
	}
	campos, filas := b.Campos, b.vent.registros()
	if v := b.vista(); v != nil && v.Kind != api.BasesForm {
		campos = camposVisibles(b.Campos, v.Config.Fields)
	}
	g.Numeros, g.Grupos = nil, nil
	if campo, hay := b.campoDeGrupos(); hay {
		filas, g.Numeros, g.Grupos = agruparFilas(campo, filas, rec.Plegadas[b.VistaID], p.t("board.noValue"))
	}
	g.Poner(campos, filas)
}

// dejarALaVista desplaza lo justo para que la celda con el foco se vea: de lado en la
// rejilla y de arriba abajo en la página.
func (p *Pantalla) dejarALaVista(pos fyne.Position, tam fyne.Size) {
	b := p.abierta
	if b == nil || b.lado == nil || p.scroll == nil {
		return
	}
	if b.pegada != nil { // y con sitio para la barra de lo marcado, encima de la cabecera
		alto := b.pegada.barra.Size().Height
		pos.Y, tam.Height = pos.Y-alto, tam.Height+alto
	}
	// Si no cabe entera, que se vea su principio.
	b.lado.Mostrar(pos.X, min(tam.Width, b.lado.Size().Width))
	d := fyne.CurrentApp().Driver()
	arriba := d.AbsolutePositionForObject(b.rejilla).Y - d.AbsolutePositionForObject(p.scroll).Y + pos.Y
	if arriba < 0 {
		p.scroll.Offset.Y += arriba
	} else if sobra := arriba + tam.Height - p.scroll.Size().Height; sobra > 0 {
		p.scroll.Offset.Y += sobra
	}
	p.scroll.Refresh()
	p.fijarRejilla()
}

// idAleatorio es el identificador (UUID v4) de una operación de celda: repetirla no la
// aplica dos veces.
func idAleatorio() string {
	var u [16]byte
	_, _ = rand.Read(u[:])
	u[6], u[8] = u[6]&0x0f|0x40, u[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
}

// cambiar escribe celdas (o los enlaces de un campo) como operaciones con identificador:
// no pide la versión del registro, así que dos personas en celdas distintas no se
// estorban; en la misma, a quien llega después se le enseña lo que hay y elige (choque.go).
func (p *Pantalla) cambiar(r api.BasesRecord, datos map[string]any, enlaces map[string][]string) {
	p.cambiarY(r, datos, enlaces, nil)
}

// cambiarY es cambiar, y `luego` con el registro como ha quedado. Lo que se escribe a mano
// es UN paso que se deshace entero. Se pregunta aunque ya se haya salido de la base: lo que
// ha chocado no está escrito en ningún sitio.
func (p *Pantalla) cambiarY(r api.BasesRecord, datos map[string]any, enlaces map[string][]string, luego func(api.BasesRecord, error)) {
	b := p.abierta
	tabla := b.Activa
	p.fondo(func() {
		x := p.escribirCeldas(b, r, datos, enlaces)
		enHilo(func() {
			tras := func(nuevos map[string]api.BasesRecord, paso []cambioDeCelda, err error) {
				x.registro = nuevos[r.ID]
				if x.err == nil {
					x.err = err
				}
				if p.abierta == b && b.Activa == tabla {
					b.apuntar(paso)
					p.trasCambiar(nuevos, x.pisado, x.err)
				}
			}
			tras(map[string]api.BasesRecord{r.ID: x.registro}, x.paso, x.err)
			p.resolver(b, x.chocan, tras, func() {
				if p.abierta == b && luego != nil {
					luego(x.registro, x.err)
				}
			})
		})
	})
}

// trasCambiar pone en la rejilla los registros como han quedado, y dice si se ha pisado el
// valor de otra persona o si la escritura ha fallado.
func (p *Pantalla) trasCambiar(nuevos map[string]api.BasesRecord, pisado bool, err error) {
	b := p.abierta
	b.ponerRegistros(nuevos)
	p.ponerRejilla()
	b.Estado = ""
	if pisado {
		b.Estado = p.t("rt.overwrote")
	}
	b.Fallo = ""
	if err != nil {
		b.Fallo = p.mensajeDeError(err)
	}
	p.pedirResumen() // una celda editada mueve la suma
	p.Repintar()     // el tablero se pinta con lo que hay: una tarjeta movida cambia de columna
}

func (p *Pantalla) nuevoRegistro() { p.crearRegistro(nil) }

// crearRegistro añade un registro con `datos` de partida (los de la columna del tablero
// donde se añade, o nada) y abre su ficha.
func (p *Pantalla) crearRegistro(datos map[string]any) {
	b := p.abierta
	tabla := b.Activa
	var r api.BasesRecord
	p.hacer(func() (err error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		r, err = p.svc.CreateRecord(ctx, tabla, datos, nil)
		return err
	}, func() {
		if b.Activa != tabla {
			return
		}
		b.vent.anadir(r)
		b.Estado = p.t("grid.added")
		p.ponerRejilla()
		p.pedirResumen()
		p.Repintar()
		// Añadir es rellenar: la ficha del registro nuevo se abre sola.
		p.abrirRegistro(r, true)
	})
}

// duplicarRegistro copia un registro en uno nuevo de su tabla (valores y enlaces; los
// adjuntos no) y abre su ficha: casi siempre se duplica para cambiar algo.
func (p *Pantalla) duplicarRegistro(r api.BasesRecord) {
	b := p.abierta
	tabla := b.Activa
	var copia api.BasesRecord
	p.hacer(func() (err error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		copia, err = p.svc.DuplicateRecord(ctx, r.ID)
		return err
	}, func() {
		if b.Activa != tabla {
			return
		}
		b.vent.anadir(copia)
		b.Estado = p.t("record.duplicated")
		p.ponerRejilla()
		p.Repintar()
		p.abrirRegistro(copia, false)
	})
}

// duplicarVista crea una vista con la configuración de la que se mira y «(copia)» en el
// nombre: «Pendientes de Ana» a partir de «Pendientes» sin volver a montar filtro, orden y
// agrupación. Los enlaces públicos de un formulario no se copian: son de la vista.
func (p *Pantalla) duplicarVista() {
	b := p.abierta
	v := b.vista()
	if v == nil {
		return
	}
	tabla, original := b.Activa, *v
	nombre := nombreDeCopia(p.t("view.copyName", i18n.Vars{"name": original.Name}))
	var creada api.BasesView
	var vistas []api.BasesView
	p.hacer(func() (err error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		if creada, err = p.svc.CreateView(ctx, tabla, nombre, original.Kind, original.Config); err != nil {
			return err
		}
		vistas, err = p.svc.ListViews(ctx, tabla)
		return err
	}, func() {
		if p.abierta == b && b.Activa == tabla {
			b.Vistas = vistas
			p.elegirVista(creada.ID)
			p.recordarSitio()
		}
	})
}

// borrarRegistro pregunta antes. Si otros registros enlazan con él, el propietario puede
// borrarlo quitando esos enlaces, con una segunda pregunta.
func (p *Pantalla) borrarRegistro(r api.BasesRecord) {
	b := p.abierta
	quitar := func() {
		p.olvidarEnFicha(r.ID)
		if r.TableID != "" && r.TableID != b.Activa { // uno enlazado: su nombre se lee aquí
			p.cargarRegistros("inicio")
			return
		}
		b.vent.editar(func(x api.BasesRecord) (api.BasesRecord, bool) { return x, x.ID != r.ID })
		p.ponerRejilla()
		p.Repintar()
	}
	borrar := func(forzar bool) func() error {
		return func() error {
			ctx, cancelar := p.ctx()
			defer cancelar()
			return p.svc.DeleteRecord(ctx, r.ID, forzar)
		}
	}
	p.confirmar(p.t("grid.deleteConfirm"), p.t("common.delete"), func() {
		p.fondo(func() {
			err := borrar(false)()
			enHilo(func() {
				var e *api.Error
				switch {
				case err == nil:
					quitar()
				case errors.As(err, &e) && e.Code() == "referenced" && puedeEsquema(b.Datos.Role):
					p.confirmar(p.t("grid.forceConfirm"), p.t("common.delete"), func() { p.hacer(borrar(true), quitar) })
				default:
					b.Fallo = p.mensajeDeError(err)
					p.Repintar()
				}
			})
		})
	})
}

// olvidarEnFicha quita de la ficha abierta los enlaces a un registro que se ha borrado: es la
// que lo abrió, y guardarla después volvería a escribirlos.
func (p *Pantalla) olvidarEnFicha(id string) {
	f := p.ficha
	if f == nil {
		return
	}
	enlaces := make(map[string][]string, len(f.r.Links))
	for campo, ids := range f.r.Links {
		enlaces[campo] = slices.DeleteFunc(slices.Clone(ids), func(x string) bool { return x == id })
	}
	f.r.Links = enlaces
	f.d.Cerrar()
	p.montarFicha(f)
}

func (p *Pantalla) nuevaTabla() {
	b := p.abierta
	p.preguntar(p.t("table.namePrompt"), "", p.t("table.create"), func(nombre string) {
		var t api.BasesTable
		p.hacer(func() (err error) {
			ctx, cancelar := p.ctx()
			defer cancelar()
			t, err = p.svc.CreateTable(ctx, b.ID, nombre)
			return err
		}, func() {
			b.Activa = t.ID // la estructura, al llegar, la encuentra y la abre
			b.rejilla = nil
			p.cargarEstructura()
		})
	})
}

func (p *Pantalla) renombrarTabla() {
	t := p.abierta.tabla()
	if t == nil {
		return
	}
	id, viejo := t.ID, t.Name
	p.preguntar(p.t("table.namePrompt"), viejo, p.t("ui.save"), func(nombre string) {
		if nombre == viejo {
			return
		}
		p.hacer(func() error {
			ctx, cancelar := p.ctx()
			defer cancelar()
			return p.svc.RenameTable(ctx, id, nombre)
		}, p.cargarEstructura)
	})
}

func (p *Pantalla) borrarTabla() {
	t := p.abierta.tabla()
	if t == nil {
		return
	}
	id := t.ID
	p.confirmar(p.t("table.deleteConfirm", i18n.Vars{"name": t.Name}), p.t("common.delete"), func() {
		p.hacer(func() error {
			ctx, cancelar := p.ctx()
			defer cancelar()
			return p.svc.DeleteTable(ctx, id)
		}, p.cargarEstructura)
	})
}

func (p *Pantalla) borrarVista() {
	b := p.abierta
	v := b.vista()
	if v == nil {
		return
	}
	id := v.ID
	p.confirmar(p.t("view.deleteConfirm", i18n.Vars{"name": v.Name}), p.t("common.delete"), func() {
		p.hacer(func() error {
			ctx, cancelar := p.ctx()
			defer cancelar()
			return p.svc.DeleteView(ctx, id)
		}, func() {
			for i, x := range b.Vistas {
				if x.ID == id {
					b.Vistas = append(b.Vistas[:i:i], b.Vistas[i+1:]...)
					break
				}
			}
			p.elegirVista("")
			p.recordarSitio()
		})
	})
}

// botonSM es un botón de las barras de la tabla: `size="sm"`, con su variante.
func botonSM(texto string, v ui.Variante, alPulsar func()) *ui.Boton {
	return ui.NuevoBoton(texto, alPulsar).Con(v, ui.TallaSM)
}

// historiaEnMenu es deshacer y rehacer en un teléfono, donde no caben en la barra.
func (p *Pantalla) historiaEnMenu() []fyne.CanvasObject {
	if p.tam.Width == 0 || p.tam.Width >= ui.CorteSM {
		return nil
	}
	var out []fyne.CanvasObject
	for _, rehacer := range []bool{false, true} {
		icono, rotulo, inerte := p.historia(rehacer)
		x := ui.NuevoElementoMenu(rotulo, icono, func() { p.moverHistoria(rehacer) })
		x.Inerte = inerte
		out = append(out, x)
	}
	return out
}

// cifrasEnMenu es el gráfico y los totales del pie: para cualquiera que lea la tabla.
func (p *Pantalla) cifrasEnMenu() []fyne.CanvasObject {
	b := p.abierta
	var acciones []fyne.CanvasObject
	if (b.vista() == nil || b.vista().Kind != api.BasesForm) && len(b.Campos) > 0 {
		acciones = append(acciones, ui.NuevoElementoMenu(p.t("chart.analysis"), iconos.Grafico, func() { p.abrirGrafico(true) }))
	}
	if (b.vista() == nil || b.vista().Kind != api.BasesForm) && len(camposRepartibles(b.Campos)) > 0 {
		acciones = append(acciones, ui.NuevoElementoMenu(p.t("chart.title"), iconos.Grafico, p.dialogoGrafico))
	}
	if b.enRejilla() {
		rotulo := p.t("summary.show")
		if p.recuerdosGenerales().Pie {
			rotulo = p.t("summary.hide")
		}
		acciones = append(acciones, ui.NuevoElementoMenu(rotulo, iconos.Grafico, p.alternarPie))
	}
	return acciones
}

// accionesDeTabla es el menú «⋯» de la tabla: lo que el propietario hace con ella, las
// vistas para quien escribe y, para cualquiera que la lea, exportarla. Lo que borra va al
// final, en rojo y tras una raya. Se arma en cada apertura: un elemento recuerda el menú
// en el que va.
func (p *Pantalla) accionesDeTabla() []fyne.CanvasObject {
	b := p.abierta
	puedeEditar, esquema := puedeEscribir(b.rol()), puedeEsquema(b.Datos.Role)
	esForm := b.vista() != nil && b.vista().Kind == api.BasesForm
	var acciones, peligro []fyne.CanvasObject
	if puedeEditar && !esForm {
		acciones = p.historiaEnMenu()
	}
	if esquema {
		acciones = append(acciones,
			ui.NuevoElementoMenu(p.t("field.add"), iconos.Mas, p.dialogoCampo),
			ui.NuevoElementoMenu(p.t("table.rename"), iconos.Lapiz, p.renombrarTabla))
		copiar := ui.NuevoElementoMenu(p.t("table.duplicate"), iconos.Copias, p.dialogoDuplicarTabla)
		copiar.Inerte = b.lote != nil
		acciones = append(acciones, copiar)
	}
	if puedeEditar {
		acciones = append(acciones, ui.NuevoElementoMenu(p.t("view.add"), iconos.Mas, p.dialogoVista))
		if b.vista() != nil {
			acciones = append(acciones,
				ui.NuevoElementoMenu(p.t("view.edit"), iconos.Ajustes, p.editarVista),
				ui.NuevoElementoMenu(p.t("view.duplicate"), iconos.Copias, p.duplicarVista))
		}
	}
	if puedeEditar && !esForm && p.Elegir != nil {
		x := ui.NuevoElementoMenu(p.t("append.open"), iconos.Subir, p.dialogoAnadirCSV)
		x.Inerte = b.lote != nil || len(camposDeCsv(b.Campos)) == 0
		acciones = append(acciones, x)
	}
	if p.Guardar != nil {
		acciones = append(acciones,
			ui.NuevoElementoMenu(p.t("export.csv"), iconos.Descargar, func() { p.exportar("csv") }),
			ui.NuevoElementoMenu(p.t("export.json"), iconos.Descargar, func() { p.exportar("json") }))
	}
	acciones = append(acciones, p.cifrasEnMenu()...)
	acciones = append(acciones, ui.NuevoElementoMenu(p.t("shortcuts.title"), iconos.Teclado, p.verAtajos))
	if puedeEditar && b.vista() != nil {
		x := ui.NuevoElementoMenu(p.t("view.delete"), iconos.Papelera, p.borrarVista)
		x.Peligro = true
		peligro = append(peligro, x)
	}
	if esquema {
		x := ui.NuevoElementoMenu(p.t("table.delete"), iconos.Papelera, p.borrarTabla)
		x.Peligro = true
		peligro = append(peligro, x)
	}
	if len(acciones) > 0 && len(peligro) > 0 {
		acciones = append(acciones, ui.NuevoSeparadorMenu())
	}
	return append(acciones, peligro...)
}

// objetoTabla es el contenido de la pestaña activa: una barra con la vista que se mira
// y lo que se puede hacer con la tabla, y debajo la rejilla (o lo que pinte la vista).
//
// La barra es UNA línea: el selector de vista a la izquierda, que se lleva lo que sobra,
// y a la derecha el botón primario «Añadir registro» (salvo en vistas de formulario) y
// el menú «⋯» con el resto («Añadir campo», renombrar, exportar, las vistas, borrar),
// como BaseApp.tsx.
func (p *Pantalla) objetoTabla(v tema.Variante) fyne.CanvasObject {
	b := p.abierta
	puedeEditar := puedeEscribir(b.rol())
	vista := b.vista()

	// Las vistas: «Todos los registros» y las guardadas, en un selector.
	rotulos := make([]string, 0, 1+len(b.Vistas))
	rotulos = append(rotulos, p.t("view.all"))
	elegida := 0
	for i, x := range b.Vistas {
		rotulos = append(rotulos, x.Name+" · "+p.t("view.kind."+x.Kind))
		if x.ID == b.VistaID {
			elegida = i + 1
		}
	}
	vistas := b.Vistas
	selector := ui.NuevoSelector(rotulos, func(i int) {
		id := ""
		if i > 0 {
			id = vistas[i-1].ID
		}
		p.elegirVista(id)
		p.recordarSitio()
	})
	anadir := botonSM(p.t("grid.addRecord"), ui.Primario, p.nuevoRegistro).ConIcono(iconos.Mas, 14)
	// `h-8`: el selector, a la altura de los botones de la barra, y con la letra del de
	// «Ordenar por» de debajo: en `CampoSM` iba en `text-xs` y los dos desplegables de la
	// barra tenían tallas distintas (auditoría del 2026-11-24).
	selector.Rotulo, selector.Elegida = p.t("view.list"), elegida
	selector.Alto = ui.MedidaBotonDe(anadir).Height
	barra := []fyne.CanvasObject{container.New(tope{Max: 18 * tema.Rem}, selector)}
	if puedeEditar && (vista == nil || vista.Kind != api.BasesForm) {
		if p.tam.Width == 0 || p.tam.Width >= ui.CorteSM {
			for _, rehacer := range []bool{false, true} {
				icono, rotulo, inerte := p.historia(rehacer)
				x := ui.NuevoBotonIcono(icono, rotulo, func() { p.moverHistoria(rehacer) })
				x.Lado, x.Inerte = ui.MedidaBotonDe(anadir).Height, inerte
				barra = append(barra, x)
			}
		}
		barra = append(barra, anadir)
	}

	if len(p.accionesDeTabla()) > 0 {
		nombre := ""
		if t := b.tabla(); t != nil {
			nombre = t.Name
		}
		barra = append(barra, p.menuMas(p.t("actions.more")+" · "+nombre, p.accionesDeTabla))
	}
	hijos := []fyne.CanvasObject{container.New(extremos{Hueco: tema.Espacio(2), Centro: true}, barra...)}

	switch campo, hay := b.campoDelTablero(); {
	case vista != nil && vista.Kind == api.BasesForm:
		hijos = append(hijos, p.vistaFormulario(v, *vista))
	case hay:
		// La búsqueda y el orden se conservan al cambiar de vista: el tablero también
		// lleva la barra, o filtraría con algo que ni se ve ni se puede quitar.
		hijos = append(hijos, p.barraLectura(), p.objetoTablero(v, campo, puedeEditar))
	case vista != nil && vista.Kind == api.BasesGallery:
		hijos = append(hijos, p.barraLectura(), p.objetoGaleria(v, puedeEditar))
	default:
		hijos = append(hijos, p.objetoRejilla(puedeEditar))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, hijos...)
}

// vistaFormulario es lo que se ve de una vista de formulario: los campos que rellenará
// quien tenga el enlace.
func (p *Pantalla) vistaFormulario(v tema.Variante, vista api.BasesView) fyne.CanvasObject {
	b := p.abierta
	campos := camposDeFormulario(b.Campos)
	if len(vista.Config.Fields) > 0 {
		campos = campos[:0:0]
		for _, c := range b.Campos {
			for _, id := range vista.Config.Fields {
				if c.ID == id {
					campos = append(campos, c)
				}
			}
		}
	}
	hijos := make([]fyne.CanvasObject, 0, 1+len(campos))
	hijos = append(hijos, ui.NuevoRotulo(p.t("form.preview"), tema.TextoSM, ui.Normal, "text-muted"))
	for _, c := range campos {
		hijos = append(hijos, ui.NuevoRotulo("•  "+c.Name+" ("+p.t("field.kind."+c.Kind)+")", tema.TextoSM, ui.Normal, "text"))
	}
	previa := container.New(ui.Columna{Hueco: tema.Espacio(1)}, hijos...)
	if !puedeEsquema(b.Datos.Role) || p.SinFormularios {
		return previa
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, previa, p.panelFormulario(v))
}

// objetoRejilla es Rejilla.tsx con lo que la rodea: la ayuda, «Cargar anteriores», la
// tabla, y debajo «Añadir registro» y «Cargar más».
func (p *Pantalla) objetoRejilla(puedeEditar bool) fyne.CanvasObject {
	b := p.abierta
	if len(b.Campos) == 0 {
		// Sin campos no hay rejilla que pintar: solo el paso siguiente, si es suyo darlo.
		esquema := puedeEsquema(b.Datos.Role)
		return p.vacioGuiado(vacioDe(sinCampos, permisos{esquema: esquema, escribir: puedeEditar}, false),
			map[accionVacio]func(){anadirCampo: p.dialogoCampo}, false)
	}
	// La ayuda de teclado no dice nada en una pantalla táctil: ahí se toca la celda o se
	// abre la ficha de la fila. Que no se pueda cambiar, en cambio, se dice siempre.
	// Es un párrafo y no un rótulo: en una ventana estrecha parte en líneas en vez de
	// ensanchar la página entera y sacar de la vista lo que va a la derecha.
	hijos := []fyne.CanvasObject{p.barraLectura()}
	ayuda := func(clave string) fyne.CanvasObject {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		return ui.NuevoParrafo(p.t(clave), tema.TextoXS, ui.Normal, "text-muted", v).A(p.anchoContenido())
	}
	if b.vent.siguiente != "" || b.vent.primera > 0 {
		if _, agrupada := b.campoDeGrupos(); agrupada {
			hijos = append(hijos, ayuda("grid.partialLoaded"))
		}
	}
	switch {
	case !puedeEditar:
		hijos = append(hijos, ayuda("grid.readOnly"))
	case b.rejilla.rango().celdas() > 1:
		hijos = append(hijos, p.barraDeRango())
	case !ui.EsTactil():
		hijos = append(hijos, ayuda("grid.help"))
	}
	if b.vent.primera > 0 {
		hijos = append(hijos, container.New(ui.Fila{},
			botonSM(p.t("grid.loadPrevious"), ui.Fantasma, func() { p.cargarRegistros("antes") })))
	}
	b.pegada = nil
	if lote := p.barraDeLote(); lote != nil {
		b.pegada = nuevaBarraPegada(lote, b.lado)
		hijos = append(hijos, b.pegada.caja)
	} else {
		hijos = append(hijos, b.lado)
	}
	if pie := p.lineaResumen(tema.De(fyne.CurrentApp().Settings().ThemeVariant())); pie != nil {
		hijos = append(hijos, pie)
	}
	// Sin filas, el estado vacío dice si la tabla está vacía o si nada pasa el recorte
	// (una búsqueda o una vista con filtros), y ofrece el paso siguiente.
	recorte := esRecorte(b.lectura, b.vista())
	vacia := len(b.vent.registros()) == 0
	if vacia {
		estado := sinRegistros
		if recorte {
			estado = sinResultados
		}
		vc := vacioDe(estado, permisos{escribir: puedeEditar}, b.lectura.Q != "")
		hijos = append(hijos, p.vacioGuiado(vc, map[accionVacio]func(){
			anadirRegistro: p.nuevoRegistro,
			verTodos:       p.verTodosLosRegistros,
		}, true))
	}
	pie := []fyne.CanvasObject{}
	// Con la tabla vacía, «Añadir registro» ya es la acción del estado vacío.
	if puedeEditar && (!vacia || recorte) {
		pie = append(pie, botonSM(p.t("grid.addRecord"), ui.Secundario, p.nuevoRegistro).ConIcono(iconos.Mas, 14))
	}
	if b.vent.siguiente != "" {
		pie = append(pie, botonSM(p.t("grid.loadMore"), ui.Fantasma, func() { p.cargarRegistros("mas") }))
	}
	hijos = append(hijos, container.New(ui.Fila{Hueco: tema.Espacio(2)}, pie...))
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, hijos...)
}

// tope pone su hijo al principio de la línea con el ancho que haya, pero no más de Max
// (`w-full max-w-*`): el selector de vistas no cruza una ventana de escritorio entera.
type tope struct{ Max float32 }

func (t tope) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (t tope) Layout(objs []fyne.CanvasObject, tam fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(0, (tam.Height-m.Height)/2))
	objs[0].Resize(fyne.NewSize(max(min(tam.Width, t.Max), 0), m.Height))
}
