// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que se hace con muchas filas a la vez: marcarlas en la rejilla y, desde la barra que
// sale, ponerles un valor, duplicarlas o borrarlas. Y lo que cada cual ajusta de la tabla en
// su dispositivo.

func (b *Base) sinAcceso() bool { return b.rt != nil && b.rt.sinAcceso }

// desmarcar olvida las filas marcadas: con otra tabla, otra vista u otra búsqueda se haría
// algo con filas que ya no se ven.
func (b *Base) desmarcar() { b.marcadas, b.marcada = map[string]bool{}, "" }

// elegidas son las filas marcadas que siguen cargadas: es sobre lo que se actúa y lo que se
// cuenta.
func (b *Base) elegidas() []api.BasesRecord {
	return slices.DeleteFunc(slices.Clone(b.vent.registros()), func(r api.BasesRecord) bool { return !b.marcadas[r.ID] })
}

func idDeRegistro(r api.BasesRecord) string { return r.ID }

func (p *Pantalla) marcarFila(fila int, mayus bool) {
	b := p.abierta
	filas := b.rejilla.Registros
	ancla := slices.IndexFunc(filas, func(r api.BasesRecord) bool { return r.ID == b.marcada })
	if a := ui.MarcarConTramo(b.marcadas, filas, idDeRegistro, fila, ancla, mayus); a >= 0 && a < len(filas) {
		b.marcada = filas[a].ID
	}
	p.trasMarcar()
}

// marcarTodas marca o desmarca las filas que se ven: las de un grupo plegado no.
func (p *Pantalla) marcarTodas(si bool) {
	b := p.abierta
	for _, r := range b.rejilla.Registros {
		if si {
			b.marcadas[r.ID] = true
		} else {
			delete(b.marcadas, r.ID)
		}
	}
	p.trasMarcar()
}

func (p *Pantalla) trasMarcar() {
	p.abierta.rejilla.Refresh()
	p.Repintar()
}

// barraDeLote es la barra que sale con filas marcadas, o nil sin ninguna.
func (p *Pantalla) barraDeLote() fyne.CanvasObject {
	b := p.abierta
	n := len(b.elegidas())
	if n == 0 || !puedeEscribir(b.rol()) || b.sinAcceso() {
		return nil
	}
	var acciones []*ui.Boton
	if slices.ContainsFunc(b.Campos, admiteDefecto) {
		acciones = append(acciones, botonSM(p.t("batch.setValue"), ui.Secundario, p.dialogoValorEnLote).ConIcono(iconos.Lapiz, 14))
	}
	acciones = append(acciones,
		botonSM(p.t("record.duplicate"), ui.Secundario, p.duplicarMarcadas).ConIcono(iconos.Copias, 14),
		botonSM(p.t("common.delete"), ui.Peligro, p.borrarMarcadas).ConIcono(iconos.Papelera, 14))
	for _, x := range acciones {
		x.Inerte = b.lote != nil
	}
	return ui.NuevaBarraDeLote(p.t("batch.selected", i18n.Vars{"n": n}), p.t("ui.bulk.region"), p.t("ui.bulk.clear"), acciones, func() {
		b.desmarcar()
		p.ponerRejilla()
		p.Repintar()
	}).ConNumero(n)
}

// borrarMarcadas pregunta antes. Uno que otro registro enlaza no se borra (el servicio lo
// niega): cuenta como que no salió y se queda marcado, para mirarlo de uno en uno.
func (p *Pantalla) borrarMarcadas() {
	b := p.abierta
	filas := b.elegidas()
	p.confirmar(p.t("batch.deleteConfirm", i18n.Vars{"n": len(filas)}), p.t("common.delete"), func() {
		fuera := map[string]bool{}
		conLote(p, p.t("batch.deleting"), filas, func(r api.BasesRecord) error {
			err := p.pedir(func(ctx context.Context) error { return p.svc.DeleteRecord(ctx, r.ID, false) })
			if err == nil {
				fuera[r.ID] = true
			}
			return err
		}, func(resultadoLote) {
			b.vent.editar(func(x api.BasesRecord) (api.BasesRecord, bool) { return x, !fuera[x.ID] })
			p.ponerRejilla()
			p.pedirResumen()
		})
	})
}

func (p *Pantalla) duplicarMarcadas() {
	b := p.abierta
	anadirRegistros(p, p.t("batch.copying"), b.elegidas(), func(ctx context.Context, r api.BasesRecord) (api.BasesRecord, error) {
		return p.svc.DuplicateRecord(ctx, r.ID)
	}, func(r resultadoLote) {
		if r.hechas == r.total {
			b.desmarcar()
		}
	})
}

// crearVarios da de alta en la tabla abierta un registro por cada conjunto de valores.
func (p *Pantalla) crearVarios(filas []map[string]any, luego func(resultadoLote)) {
	tabla := p.abierta.Activa
	anadirRegistros(p, p.t("batch.adding"), filas, func(ctx context.Context, datos map[string]any) (api.BasesRecord, error) {
		return p.svc.CreateRecord(ctx, tabla, datos, nil)
	}, luego)
}

// anadirRegistros crea un registro por cada cosa y los enseña al final de la rejilla.
func anadirRegistros[C any](p *Pantalla, rotulo string, cosas []C, crear func(context.Context, C) (api.BasesRecord, error), luego func(resultadoLote)) {
	b := p.abierta
	tabla := b.Activa
	var creados []api.BasesRecord
	conLote(p, rotulo, cosas, func(c C) error {
		return p.pedir(func(ctx context.Context) error {
			r, err := crear(ctx, c)
			if err == nil {
				creados = append(creados, r)
			}
			return err
		})
	}, func(r resultadoLote) {
		if b.Activa != tabla {
			return
		}
		for _, x := range creados {
			b.vent.anadir(x)
		}
		if len(creados) > 0 {
			b.Estado = p.t("grid.added")
		}
		luego(r)
		p.ponerRejilla()
		p.pedirResumen()
	})
}

// dialogoValorEnLote pone el mismo valor en un campo de todas las filas marcadas. Los
// enlaces y los adjuntos no se ponen así: son de cada registro.
func (p *Pantalla) dialogoValorEnLote() {
	b := p.abierta
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	campos := camposDeCsv(b.Campos)
	campo, valor := campos[0], borradorDefecto{}
	var d *ui.Dialogo
	var guardar *ui.Boton
	var repintar func()
	var entrada *ui.Entrada
	otroCampo := func(i int) {
		campo, valor = campos[i], borradorDefecto{}
		entrada = ui.NuevaEntrada("")
		if campo.Kind == api.BasesKindDate {
			entrada = ui.CampoFecha(ui.CampoMD)
		}
		entrada.Rotulo = p.t("view.filterValue")
		entrada.AlCambiar(func(s string) { valor.texto = s; repintar() })
	}
	otroCampo(0)
	escrito := func() (any, bool) {
		x, vale := valorDeDefecto(campo, valor)
		if campo.Kind == api.BasesKindCheckbox && x == nil {
			x = false // sin marcar es «no», y no «vacía»
		}
		return x, vale
	}
	selector := ui.NuevoSelector(nombresDe(campos), func(i int) { otroCampo(i); repintar() })
	selector.Rotulo = p.t("field.name")
	cuerpo := func() fyne.CanvasObject {
		control := p.controlDeValor(campo, &valor, entrada, false, repintar)
		pedido := campoConAyuda(p.t("view.filterValue"), false, control, p.t("batch.valueHelp"), p.anchoDialogo(560))
		if _, vale := escrito(); !vale {
			pedido = ui.GrupoCampo(p.t("view.filterValue"), false, control, "", p.t("grid.invalidValue"))
		}
		return container.New(ui.Columna{Hueco: tema.Espacio(4)},
			ui.NuevoParrafo(p.t("batch.selected", i18n.Vars{"n": len(b.elegidas())}), tema.TextoSM, ui.Normal, "text-muted", v).A(p.anchoDialogo(560)),
			ui.GrupoCampo(p.t("field.name"), false, selector, "", ""),
			pedido)
	}
	repintar = func() {
		_, vale := escrito()
		guardar.Inerte = !vale
		guardar.Refresh()
		d.CambiarCuerpo(cuerpo())
	}
	d, guardar = p.dialogo(p.t("batch.setValue"), cuerpo(), p.t("common.save"), func() {
		x, vale := escrito()
		if !vale {
			return
		}
		d.Cerrar()
		filas := b.elegidas()
		cambios := make([]cambioDeFila, len(filas))
		for i, r := range filas {
			cambios[i] = cambioDeFila{r, map[string]any{campo.ID: x}}
		}
		p.cambiarVarios(cambios)
	})
	d.Foco = selector
	d.Mostrar(p.ventana.Canvas())
}

// barraDeRango es la línea que sale con un rango de celdas marcado: cuántas son, y copiar y
// rellenar para quien no usa el teclado.
func (p *Pantalla) barraDeRango() fyne.CanvasObject {
	g := p.abierta.rejilla
	r := g.rango()
	hijos := []fyne.CanvasObject{
		ui.NuevoRotulo(p.t("grid.rangeCount", i18n.Vars{"n": r.celdas()}), tema.TextoXS, ui.Normal, "text-muted"),
		botonSM(p.t("formlink.copy"), ui.Fantasma, func() { ui.Copiar(fyne.CurrentApp().Clipboard(), g.textoMarcado()) }).ConIcono(iconos.Copias, 14),
	}
	if g.PuedeEditar && r.hasta.fila > r.desde.fila {
		hijos = append(hijos, botonSM(p.t("grid.fillDown"), ui.Fantasma, func() { g.escribirRango(planDeRelleno) }).ConIcono(iconos.ChevronAbajo, 14))
	}
	return container.New(ui.Flujo{Hueco: tema.Espacio(2), Ancho: p.anchoContenido()}, hijos...)
}

// plegar pliega o despliega un grupo de la rejilla o una columna del tablero, en la vista
// que se mira.
func (p *Pantalla) plegar(valor string) {
	b := p.abierta
	plegadas := alternarEn(b.tablaRec.Plegadas[b.VistaID], valor)
	b.tablaRec.Plegadas = conEntrada(b.tablaRec.Plegadas, b.VistaID, plegadas, len(plegadas) > 0)
	p.guardarTabla()
}

// ajustesDeColumna son los del menú ▾ de cada columna que guarda este dispositivo.
func (p *Pantalla) ajustesDeColumna() *ajustesDeColumna {
	rec := &p.abierta.tablaRec
	a := &ajustesDeColumna{
		calculos: rec.Pie,
		alAncho: func(campo string, px int) {
			rec.Anchos = conEntrada(rec.Anchos, campo, px, px > 0)
			p.guardarTabla()
		},
		alColor: func(campo string) {
			rec.Color = campo
			p.guardarTabla()
		},
	}
	if p.recuerdosGenerales().Pie {
		a.alCalculo = func(campo, calculo string) {
			rec.Pie = conEntrada(rec.Pie, campo, calculo, true)
			p.guardarTabla()
		}
	}
	return a
}
