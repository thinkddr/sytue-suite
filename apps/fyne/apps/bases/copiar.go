// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"errors"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Copiar una tabla en otra nueva de la misma base (`lib/copiar.ts`)
//
// Sus campos, valores por defecto, fórmulas, vistas y, si se pide, sus registros. El
// servicio no tiene esa operación: se crea pieza a pieza, así que NO es atómico y un fallo
// a medias deja una tabla incompleta. Por eso el error (errCopiaAMedias) lleva la tabla que
// ha quedado: quien llama lo dice.
//
// Una fórmula cita los campos por id (`{id}`, o `{enlace.campo}` a través de un enlace) y
// una vista también: al copiarlos hay que ponerles los ids nuevos, o la copia calcularía
// con los campos de la original. Las plantillas de base usan lo mismo con tablas escritas a
// mano (plantillas.go).

// errCopiaAMedias: `tabla` existe y le falta algo.
type errCopiaAMedias struct {
	tabla api.BasesTable
	causa error
}

func (e *errCopiaAMedias) Error() string { return "copia a medias: " + e.causa.Error() }
func (e *errCopiaAMedias) Unwrap() error { return e.causa }

// copiarEsquema crea en la base una tabla `nombre` con los campos y las vistas de `origen`,
// y apunta en `ids` los ids nuevos. Si falla con la tabla ya creada, el error es
// errCopiaAMedias. Habla con la red: va dentro de `fondo`.
func (p *Pantalla) copiarEsquema(base, nombre string, origen api.BasesTable, vistas []api.BasesView, ids copiatabla.IDs) (api.BasesTable, error) {
	var tabla api.BasesTable
	if err := p.pedir(func(ctx context.Context) (err error) {
		tabla, err = p.svc.CreateTable(ctx, base, nombre)
		return err
	}); err != nil {
		return tabla, err
	}
	ids[origen.ID] = tabla.ID
	if err := p.copiarPiezas(tabla.ID, origen.Fields, vistas, ids); err != nil {
		return tabla, &errCopiaAMedias{tabla, err}
	}
	return tabla, nil
}

func (p *Pantalla) copiarPiezas(tabla string, campos []api.BasesField, vistas []api.BasesView, ids copiatabla.IDs) error {
	orden := copiatabla.Orden(campos)
	for _, c := range orden {
		pedido := api.BasesNewField{
			Name: c.Name, Kind: c.Kind, Choices: c.Choices, LinkTableID: ids.Nuevo(c.LinkTableID),
			Formula: copiatabla.Formula(c.Formula, ids), Result: c.Result, Currency: c.Currency,
		}
		var nuevo api.BasesField
		if err := p.pedir(func(ctx context.Context) (err error) {
			nuevo, err = p.svc.CreateField(ctx, tabla, pedido)
			return err
		}); err != nil {
			return err
		}
		ids[c.ID] = nuevo.ID
		if c.Default == nil {
			continue
		}
		if err := p.pedir(func(ctx context.Context) error { return p.svc.SetFieldDefault(ctx, nuevo.ID, c.Default) }); err != nil {
			return err
		}
	}
	if !slices.Equal(idsDe(orden), idsDe(campos)) {
		if err := p.pedir(func(ctx context.Context) error {
			return p.svc.ReorderFields(ctx, tabla, ids.Nuevos(idsDe(campos)))
		}); err != nil {
			return err
		}
	}
	for _, v := range vistas {
		if err := p.pedir(func(ctx context.Context) error {
			_, err := p.svc.CreateView(ctx, tabla, v.Name, v.Kind, copiatabla.Config(v.Config, ids))
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

// dialogoDuplicarTabla pide el nombre de la copia y si lleva también los registros.
func (p *Pantalla) dialogoDuplicarTabla() {
	b := p.abierta
	t := b.tabla()
	if t == nil {
		return
	}
	origen := *t
	origen.Fields = b.Campos // los de la página: los de la lista pueden ser de antes de un cambio
	nombre := ui.NuevaEntrada("")
	nombre.Rotulo = p.t("table.namePrompt")
	nombre.PonerTexto(nombreDeCopia(p.t("view.copyName", i18n.Vars{"name": t.Name})))
	registros := ui.NuevaCasilla(p.t("table.withRecords"), nil)
	registros.Marcada = true
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fallo := ""
	cuerpo := func() fyne.CanvasObject {
		hijos := []fyne.CanvasObject{
			ui.GrupoCampo(p.t("table.namePrompt"), true, nombre, "", ""), registros,
			ui.NuevoParrafo(p.t("table.duplicateHelp"), tema.TextoXS, ui.Normal, "text-muted", v).A(p.anchoDialogo(560)),
		}
		if fallo != "" {
			hijos = append(hijos, alerta(fallo, v))
		}
		return container.New(ui.Columna{Hueco: tema.Espacio(4)}, hijos...)
	}
	var d *ui.Dialogo
	var copiar *ui.Boton
	d, copiar = p.dialogo(p.t("table.duplicate"), cuerpo(), p.t("table.duplicate"), func() {
		if copia := strings.TrimSpace(nombre.Texto()); copia != "" && b.lote == nil && !copiar.Cargando {
			copiar.Cargando = true // dos toques serían dos tablas
			copiar.Refresh()
			p.duplicarTabla(origen, copia, registros.Marcada, func(m string) {
				if copiar.Cargando = false; m == "" {
					d.Cerrar()
					return
				}
				copiar.Refresh()
				fallo = m
				d.CambiarCuerpo(cuerpo())
			})
		}
	})
	nombre.AlCambiar(func(s string) {
		copiar.Inerte = strings.TrimSpace(s) == ""
		copiar.Refresh()
	})
	d.Foco = nombre
	d.Mostrar(p.ventana.Canvas())
}

// nombreDeCopia recorta un nombre al tope del servicio.
func nombreDeCopia(nombre string) string {
	r := []rune(nombre)
	return string(r[:min(len(r), 120)])
}

// duplicarTabla crea la copia y, si se pide, sus registros. No es una sola operación del
// servicio: si algo falla con la tabla ya creada, se queda como esté y se dice, y se abre
// para que se vea. `alCrear` recibe el mensaje si no se ha llegado a crear nada, y si no "".
func (p *Pantalla) duplicarTabla(origen api.BasesTable, nombre string, conRegistros bool, alCrear func(string)) {
	b := p.abierta
	p.fondo(func() {
		var vistas []api.BasesView
		var copia api.BasesTable
		var registros []api.BasesRecord
		ids := copiatabla.IDs{}
		err := p.pedir(func(ctx context.Context) (err error) {
			vistas, err = p.svc.ListViews(ctx, origen.ID)
			return err
		})
		if err == nil {
			copia, err = p.copiarEsquema(b.ID, nombre, origen, vistas, ids)
		}
		if err == nil && conRegistros {
			if registros, _, err = p.todosLosRegistros(origen.ID, "", api.BasesLectura{}, 0, func() bool { return false }); err != nil {
				err = &errCopiaAMedias{copia, err}
			}
		}
		enHilo(func() {
			if p.abierta != b {
				return
			}
			var aMedias *errCopiaAMedias
			switch {
			case errors.As(err, &aMedias):
				alCrear("")
				p.verCopia(aMedias.tabla.ID, juntar(p.t("table.copyPartial", i18n.Vars{"name": nombre}), p.mensajeDeError(aMedias.causa)))
			case err != nil:
				alCrear(p.mensajeDeError(err))
			default:
				alCrear("")
				p.copiarRegistros(origen, copia.ID, nombre, registros, ids)
			}
		})
	})
}

// enlacePropio es un enlace entre dos registros de la tabla que se copia.
type enlacePropio struct {
	registro, campo string
	enlaces         []string
}

// copiarRegistros copia los registros en la tabla nueva y, cuando ya están todos, los
// enlaces entre ellos.
func (p *Pantalla) copiarRegistros(origen api.BasesTable, copia, nombre string, registros []api.BasesRecord, ids copiatabla.IDs) {
	var propios []enlacePropio
	retirados := 0
	conLote(p, p.t("batch.copying"), registros, func(r api.BasesRecord) error {
		x := copiatabla.DeRegistro(origen.Fields, r, ids)
		return p.pedir(func(ctx context.Context) error {
			nuevo, err := p.svc.CreateRecord(ctx, copia, x.Datos, x.Enlaces)
			if err != nil {
				return err
			}
			ids[r.ID] = nuevo.ID
			retirados += x.Retirados
			for campo, enlaces := range x.Propios {
				propios = append(propios, enlacePropio{nuevo.ID, campo, enlaces})
			}
			return nil
		})
	}, func(primero resultadoLote) {
		conLote(p, p.t("batch.saving"), propios, func(x enlacePropio) error {
			var destinos []string
			for _, id := range x.enlaces { // uno que no se copió no tiene a quién apuntar
				if nuevo, hay := ids[id]; hay {
					destinos = append(destinos, nuevo)
				}
			}
			if len(destinos) == 0 {
				return nil
			}
			op := idAleatorio()
			return p.pedir(func(ctx context.Context) error {
				_, err := p.svc.WriteCell(ctx, x.registro, x.campo, api.BasesCell{Links: destinos}, op)
				return err
			})
		}, func(segundo resultadoLote) {
			aviso := juntar(p.balance(primero), p.balance(segundo))
			if aviso != "" {
				aviso = juntar(p.t("table.copyPartial", i18n.Vars{"name": nombre}), aviso)
			}
			if retirados > 0 {
				aviso = juntar(aviso, p.t("table.copyRetired", i18n.Vars{"n": retirados}))
			}
			p.verCopia(copia, aviso)
		})
	})
}

// verCopia abre la tabla recién creada cuando llegue la estructura, con lo que haya que
// decir de ella.
func (p *Pantalla) verCopia(tabla, aviso string) {
	b := p.abierta
	b.irA.tabla, b.irA.registro = tabla, ""
	b.Aviso = aviso
	p.cargarEstructura()
}
