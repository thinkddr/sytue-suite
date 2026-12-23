// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// dialogoRenombrarVarios es «Renombrar» con varios marcados (`RenombrarLoteDialog.tsx`):
// se ve cómo queda cada nombre antes de aplicarlo, y uno que no vale o que ya está cogido
// no deja seguir (nombres.go).
type dialogoRenombrarVarios struct {
	p        *Pantalla
	elegidos []Elemento
	ocupados []Elemento
	d        *ui.Dialogo

	regla                     ReglaNombre
	buscar, por, texto, desde *ui.Entrada
	filas                     []NombreNuevo

	campos, vista *fyne.Container
	mal           *ui.Parrafo
	aplicar       *ui.Boton
	ancho         float32
}

// modosNombre son los de ReglaNombre en el orden en que se ofrecen.
var modosNombre = []string{"reemplazar", "prefijo", "numerar"}

// pedirRenombrarVarios pide antes lo que hay en las carpetas de lo marcado: sin eso no se
// sabría con qué chocan los nombres nuevos. Se llama en la rutina de la interfaz.
func (p *Pantalla) pedirRenombrarVarios(sel []Elemento) {
	sel = conID(sel)
	if p.win == nil || p.svc == nil || len(sel) == 0 || p.explor.Ocupado || p.explor.SinRed() {
		return
	}
	sel = slices.Clone(sel)
	for i := range sel {
		sel[i].Padre = p.padreDe(sel[i])
	}
	p.enSegundoPlano(func() {
		ctx, cancelar := context.WithTimeout(p.vida(), 5*time.Minute)
		defer cancelar()
		ocupados, err := p.vecinosDe(ctx, sel)
		if err != nil {
			p.avisar(ui.AvisoPeligro, p.tr.T("files.rename.failed", nil), motivo(err))
			return
		}
		enHilo(func() { p.dialogoRenombrarVarios(sel, ocupados) })
	})
}

// vecinosDe es todo lo que hay en las carpetas de unos elementos. Rellena el Padre de los
// que no lo traían: los nombres solo chocan dentro de la misma carpeta.
func (p *Pantalla) vecinosDe(ctx context.Context, sel []Elemento) ([]Elemento, error) {
	var out []Elemento
	vistas := map[string]bool{}
	for i, el := range sel {
		if el.Padre == "" {
			padre, err := PadreDe(ctx, p.svc.File, p.svc.Folder, el)
			if err != nil {
				return nil, err
			}
			sel[i].Padre = padre
		}
		if padre := sel[i].Padre; !vistas[padre] {
			vistas[padre] = true
			hijos, err := p.hijosDe(ctx, padre)
			if err != nil {
				return nil, err
			}
			out = append(out, hijos...)
		}
	}
	return out, nil
}

// dialogoRenombrarVarios abre el diálogo y lo devuelve (para el guardián).
func (p *Pantalla) dialogoRenombrarVarios(sel, ocupados []Elemento) *dialogoRenombrarVarios {
	t := func(k string) string { return p.tr.T(k, nil) }
	v := p.variante()
	r := &dialogoRenombrarVarios{
		p: p, elegidos: sel, ocupados: ocupados, regla: ReglaNombre{Modo: modosNombre[0]},
		campos: container.NewStack(), vista: container.NewStack(),
		ancho: AnchoCuerpoDialogo(ui.DialogoMD, p.explor.Ventana),
	}
	campo := func() *ui.Entrada {
		e := ui.NuevaEntrada("")
		e.AlCambiar(func(string) { r.calcular() })
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
				r.enviar()
				return true
			}
			return false
		}
		return e
	}
	r.buscar, r.por, r.texto, r.desde = campo(), campo(), campo(), campo()
	r.desde.PonerTexto("1")
	modos := ui.NuevoSegmentado(t("files.renameMany.mode"),
		[]string{t("files.renameMany.replace"), t("files.renameMany.prefix"), t("files.renameMany.number")},
		func(i int) {
			r.regla.Modo = modosNombre[i]
			r.pintarCampos()
			r.calcular()
		})
	r.mal = ui.NuevoParrafo("", tema.TextoSM, ui.Normal, "danger-text", v).A(r.ancho)
	r.aplicar = ui.NuevoBoton(t("files.rename.cta"), r.enviar).Con(ui.Primario, ui.TallaMD)
	cancelar := ui.NuevoBoton(t("files.cancel"), func() { r.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	titulo := lineaTexto(ui.Texto(t("files.renameMany.preview"), tema.TextoSM, ui.SemiNegrita, tema.Color("text-muted", v)), tema.TextoSM)
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)}, modos, r.campos, titulo, r.vista, r.mal)
	r.d = ui.NuevoDialogo(p.tr.T("files.renameMany.title", i18n.Vars{"count": len(sel)}), cuerpo).
		Con(ui.DialogoMD, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, r.aplicar))
	r.d.RotuloCerrar = t("ui.close")
	r.pintarCampos()
	r.calcular()
	r.d.Foco = r.buscar
	r.d.Mostrar(p.win.Canvas())
	return r
}

// pintarCampos pone los del modo elegido, de dos en dos donde caben.
func (r *dialogoRenombrarVarios) pintarCampos() {
	t := func(k string) string { return r.p.tr.T(k, nil) }
	var pares []fyne.CanvasObject
	switch r.regla.Modo {
	case "reemplazar":
		pares = []fyne.CanvasObject{grupoCampo(t("files.renameMany.find"), r.buscar), grupoCampo(t("files.renameMany.with"), r.por)}
	case "prefijo":
		pares = []fyne.CanvasObject{grupoCampo(t("files.renameMany.text"), r.texto)}
	default:
		pares = []fyne.CanvasObject{grupoCampo(t("files.renameMany.text"), r.texto), grupoCampo(t("files.renameMany.from"), r.desde)}
	}
	var dentro fyne.CanvasObject = container.New(ui.Columna{Hueco: tema.Espacio(3)}, pares...)
	if len(pares) == 2 && r.p.explor.Ventana >= ui.CorteSM {
		dentro = container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(3)}, pares...)
	}
	r.campos.Objects = []fyne.CanvasObject{dentro}
	r.campos.Refresh()
}

// altoVistaNombres es el `max-h-64` de la vista previa.
const altoVistaNombres float32 = 64 * 0.25 * tema.Rem

// calcular rehace la vista previa con lo escrito.
func (r *dialogoRenombrarVarios) calcular() {
	if r.d == nil {
		return
	}
	v := r.p.variante()
	t := func(k string) string { return r.p.tr.T(k, nil) }
	r.regla.Buscar, r.regla.Por, r.regla.Texto = r.buscar.Texto(), r.por.Texto(), r.texto.Texto()
	r.regla.Desde = 1
	if n, err := strconv.Atoi(strings.TrimSpace(r.desde.Texto())); err == nil {
		r.regla.Desde = min(max(n, 0), 999_999)
	}
	r.filas = RenombrarVarios(r.elegidos, r.ocupados, r.regla)
	filas := make([]fyne.CanvasObject, 0, len(r.filas))
	cambian, mal := 0, false
	for i, f := range r.filas {
		tinta, tintaMotivo, motivo := "text", "danger-text", ""
		switch f.Problema {
		case "":
			cambian++
		case nombreIgual:
			motivo, tintaMotivo = t("files.renameMany.same"), "text-subtle"
		case nombreInvalido:
			motivo, tinta, mal = t("files.renameMany.invalid"), "danger-text", true
		default:
			motivo, tinta, mal = t("files.renameMany.taken"), "danger-text", true
		}
		nuevo := f.Nuevo
		if nuevo == "" {
			nuevo = "—"
		}
		fila := &filaDialogo{lineas: []lineaFila{
			nuevaLinea(f.El.Nombre, tema.TextoSM, ui.Normal, "text-subtle", v),
			nuevaLinea(nuevo, tema.TextoBase, ui.Medio, tinta, v),
		}}
		if motivo != "" {
			fila.lineas = append(fila.lineas, nuevaLinea(motivo, tema.TextoSM, ui.Normal, tintaMotivo, v))
		}
		filas = append(filas, fila.objeto(i > 0, v))
	}
	r.vista.Objects = []fyne.CanvasObject{listaDialogo(filas, altoVistaNombres, v)}
	r.vista.Refresh()
	r.mal.Texto = ""
	if mal {
		r.mal.Texto = t("files.renameMany.blocked")
	}
	r.mal.Refresh()
	r.aplicar.Inerte = mal || cambian == 0
	r.aplicar.Refresh()
	r.d.Recolocar()
}

// enviar los renombra en el orden en que ninguno pisa a otro.
func (r *dialogoRenombrarVarios) enviar() {
	if r.aplicar.Inerte {
		return
	}
	p, orden := r.p, OrdenDeCambio(r.filas)
	r.d.Cerrar()
	p.explor.limpiarSeleccion()
	p.enSegundoPlano(func() {
		res, ok := porLotes(p, orden, func(ctx context.Context, f NombreNuevo) error {
			return p.svc.Rename(ctx, claseDe(f.El), f.El.ID, f.Nuevo)
		})
		if !ok {
			return
		}
		cambios := make([]cambio, 0, len(res.hechos))
		for _, f := range res.hechos {
			cambios = append(cambios, cambio{el: f.El, nombreDe: f.El.Nombre, nombreA: f.Nuevo})
		}
		avisarLote(p, res, p.tr.T("files.renameMany.done", i18n.Vars{"count": len(res.hechos)}),
			p.tr.T("files.rename.failed", nil), p.alDeshacer(cambios...))
		p.recargarVista()
	})
}

// pedirCarpetaConSeleccion crea una carpeta en la abierta y mete en ella lo marcado.
func (p *Pantalla) pedirCarpetaConSeleccion() {
	sel := conID(p.seleccionados())
	if p.win == nil || len(sel) == 0 || p.explor.SinRed() {
		return
	}
	carpeta := p.carpetaActual()
	campo := ui.NuevaEntrada(p.tr.T("files.newFolder.placeholder", nil))
	d := p.dialogoCampo(p.tr.T("files.selection.newFolder", nil), p.tr.T("files.newFolder.label", nil),
		p.tr.T("files.create", nil), campo, func(nombre string) bool {
			id, ok := p.crearCarpetaEn(carpeta, nombre)
			if ok {
				enHilo(func() {
					p.moverVarios(sel, id, func(n int) string {
						return p.tr.T("files.selection.newFolderDone", i18n.Vars{"count": n, "name": nombre})
					})
				})
			}
			return ok
		})
	d.Mostrar(p.win.Canvas())
}
