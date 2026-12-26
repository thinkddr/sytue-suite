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

// mapaDeIDs va de los ids viejos (tablas, campos, registros) a los nuevos.
type mapaDeIDs map[string]string

func (m mapaDeIDs) nuevo(id string) string {
	if n, ok := m[id]; ok {
		return n
	}
	return id
}

func (m mapaDeIDs) nuevos(ids []string) []string {
	if len(ids) == 0 {
		return nil // «todos» viaja como una lista que falta
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = m.nuevo(id)
	}
	return out
}

// errCopiaAMedias: `tabla` existe y le falta algo.
type errCopiaAMedias struct {
	tabla api.BasesTable
	causa error
}

func (e *errCopiaAMedias) Error() string { return "copia a medias: " + e.causa.Error() }
func (e *errCopiaAMedias) Unwrap() error { return e.causa }

// citas son los ids que cita una fórmula, sin mirar lo que va entre comillas.
func citas(formula string) []string {
	var out []string
	_, _ = sustituir(formula, func(dentro string) (string, bool) {
		out = append(out, strings.Split(dentro, ".")...)
		return dentro, true
	})
	return out
}

// reasignarFormula es una fórmula con los ids nuevos. Lo que no está en el mapa (el campo
// de otra tabla) se queda.
func reasignarFormula(formula string, ids mapaDeIDs) string {
	out, ok := sustituir(formula, func(dentro string) (string, bool) {
		return strings.Join(ids.nuevos(strings.Split(dentro, ".")), "."), true
	})
	if !ok {
		return formula // una llave sin cerrar: el servicio dirá
	}
	return out
}

// reasignarConfig es la configuración de una vista con los ids nuevos.
func reasignarConfig(cfg api.BasesViewConfig, ids mapaDeIDs) api.BasesViewConfig {
	cfg.Filters, cfg.Sort = slices.Clone(cfg.Filters), slices.Clone(cfg.Sort)
	for i := range cfg.Filters {
		cfg.Filters[i].Field = ids.nuevo(cfg.Filters[i].Field)
	}
	for i := range cfg.Sort {
		cfg.Sort[i].Field = ids.nuevo(cfg.Sort[i].Field)
	}
	cfg.GroupBy = ids.nuevo(cfg.GroupBy)
	cfg.Fields, cfg.Required = ids.nuevos(cfg.Fields), ids.nuevos(cfg.Required)
	return cfg
}

// ordenDeCreacion es en qué orden se crean los campos: primero los que se escriben y
// después cada fórmula tras las que cita, porque el servicio no admite una que nombre un
// campo que aún no existe.
func ordenDeCreacion(campos []api.BasesField) []api.BasesField {
	var out, quedan []api.BasesField
	for _, c := range campos {
		if c.Kind == api.BasesKindFormula {
			quedan = append(quedan, c)
		} else {
			out = append(out, c)
		}
	}
	for len(quedan) > 0 {
		var listas, esperan []api.BasesField
		for _, c := range quedan {
			if slices.ContainsFunc(citas(c.Formula), func(id string) bool { return existeCampo(quedan, id) }) {
				esperan = append(esperan, c)
			} else {
				listas = append(listas, c)
			}
		}
		if len(listas) == 0 {
			// Un ciclo no lo admite el servicio; si llegara, se crean como están y él dirá.
			listas, esperan = esperan, nil
		}
		out, quedan = append(out, listas...), esperan
	}
	return out
}

// copiarEsquema crea en la base una tabla `nombre` con los campos y las vistas de `origen`,
// y apunta en `ids` los ids nuevos. Si falla con la tabla ya creada, el error es
// errCopiaAMedias. Habla con la red: va dentro de `fondo`.
func (p *Pantalla) copiarEsquema(base, nombre string, origen api.BasesTable, vistas []api.BasesView, ids mapaDeIDs) (api.BasesTable, error) {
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

func (p *Pantalla) copiarPiezas(tabla string, campos []api.BasesField, vistas []api.BasesView, ids mapaDeIDs) error {
	orden := ordenDeCreacion(campos)
	for _, c := range orden {
		pedido := api.BasesNewField{
			Name: c.Name, Kind: c.Kind, Choices: c.Choices, LinkTableID: ids.nuevo(c.LinkTableID),
			Formula: reasignarFormula(c.Formula, ids), Result: c.Result, Currency: c.Currency,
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
			return p.svc.ReorderFields(ctx, tabla, ids.nuevos(idsDe(campos)))
		}); err != nil {
			return err
		}
	}
	for _, v := range vistas {
		if err := p.pedir(func(ctx context.Context) error {
			_, err := p.svc.CreateView(ctx, tabla, v.Name, v.Kind, reasignarConfig(v.Config, ids))
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

// copiaRegistro es lo que se escribe para copiar un registro (copiaDeRegistro).
type copiaRegistro struct {
	datos            map[string]any
	enlaces, propios map[string][]string
	retirados        int
}

// copiaDeRegistro: las fórmulas se calculan solas y los adjuntos no se copian. Un valor que
// ya no es opción de su campo no lo admite el servicio en un alta: se deja fuera y se
// cuenta, en vez de perder el registro entero. Los enlaces a la propia tabla van aparte
// (`propios`): su destino puede no estar copiado todavía.
func copiaDeRegistro(campos []api.BasesField, r api.BasesRecord, ids mapaDeIDs) copiaRegistro {
	out := copiaRegistro{datos: map[string]any{}, enlaces: map[string][]string{}, propios: map[string][]string{}}
	for _, c := range campos {
		id, hay := ids[c.ID]
		if !hay || c.Kind == api.BasesKindFormula || c.Kind == api.BasesKindAttachment {
			continue
		}
		if c.Kind == api.BasesKindLink {
			switch destinos := r.Links[c.ID]; {
			case len(destinos) == 0:
			case c.LinkTableID == c.TableID:
				out.propios[id] = destinos
			default:
				out.enlaces[id] = destinos
			}
			continue
		}
		v := r.Data[c.ID]
		switch c.Kind {
		case api.BasesKindMultiselect:
			tiene := cadenasDe(v)
			validos := slices.DeleteFunc(slices.Clone(tiene), func(x string) bool { return !slices.Contains(c.Choices, x) })
			out.retirados += len(tiene) - len(validos)
			if v = nil; len(validos) > 0 {
				v = validos
			}
		case api.BasesKindSelect:
			if s, _ := v.(string); s != "" && !slices.Contains(c.Choices, s) {
				out.retirados++
				v = nil
			}
		}
		// Vacío en un campo con valor por defecto viaja como `null`: sin él, el servicio
		// pondría el defecto y la copia tendría un valor que el original no tiene.
		if v != nil || c.Default != nil {
			out.datos[id] = v
		}
	}
	return out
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
		ids := mapaDeIDs{}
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
func (p *Pantalla) copiarRegistros(origen api.BasesTable, copia, nombre string, registros []api.BasesRecord, ids mapaDeIDs) {
	var propios []enlacePropio
	retirados := 0
	conLote(p, p.t("batch.copying"), registros, func(r api.BasesRecord) error {
		x := copiaDeRegistro(origen.Fields, r, ids)
		return p.pedir(func(ctx context.Context) error {
			nuevo, err := p.svc.CreateRecord(ctx, copia, x.datos, x.enlaces)
			if err != nil {
				return err
			}
			ids[r.ID] = nuevo.ID
			retirados += x.retirados
			for campo, enlaces := range x.propios {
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
