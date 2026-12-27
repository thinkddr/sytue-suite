// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Vistas de filtro personales
// En la web: apps/frontend/packages/office/src/editor/sheets/FiltroVistas.tsx
//
// Una vista es una foto con nombre de los criterios del autofiltro. Es de quien la crea y vive
// en el servicio, por persona y documento, así que viaja entre dispositivos y entre la web y
// esta app; NUNCA en el libro: activar una no cambia lo que ven los demás, no se guarda con el
// documento y no se deshace. «Aplicar a todos» es la única vía a lo compartido.
//
// Las reglas son las de `sheets/filtro.ts` y `refshift.ts`, y las dos partes leen los casos de
// `testdata/vistas-filtro.json`.
//
// ponytail: como en la web, van por NOMBRE de hoja (renombrarla las deja atrás) y deshacer una
// columna insertada no las devuelve a la suya.

const (
	maxVistas        = 50 // MAX_VIEWS, por hoja; el servicio rechaza más
	maxNombreVista   = 60
	esperaVistas     = 300 * time.Millisecond
	columnaSinLimite = math.MaxInt32
)

// VistaFiltro es `FilterView`. Inmutable: cambiarla es poner otra.
type VistaFiltro struct {
	ID   string                `json:"id"`
	Name string                `json:"name"`
	Excl map[string][]string   `json:"excl,omitempty"`
	Cond map[string]CondFiltro `json:"cond,omitempty"`
}

// estadoVistas es `FilterViewsState`: las vistas por hoja y la activa de cada una.
type estadoVistas struct {
	Views  map[string][]VistaFiltro `json:"views"`
	Active map[string]string        `json:"active"`
}

func sinVistas() estadoVistas {
	return estadoVistas{Views: map[string][]VistaFiltro{}, Active: map[string]string{}}
}

// leerVistas es `parseFilterViews`: lo guardado, tolerante. Lo que no se entiende se salta.
func leerVistas(crudo []byte) estadoVistas {
	out := sinVistas()
	var m struct {
		Views  any `json:"views"`
		Active any `json:"active"`
	}
	if json.Unmarshal(crudo, &m) != nil {
		return out
	}
	hojas, _ := m.Views.(map[string]any)
	for hoja, x := range hojas {
		lista, _ := x.([]any)
		for _, y := range lista[:min(len(lista), maxVistas)] {
			r, _ := y.(map[string]any)
			id, conID := r["id"].(string)
			nombre, _ := r["name"].(string)
			if !conID || strings.TrimSpace(nombre) == "" {
				continue
			}
			excl, _ := r["excl"].(map[string]any)
			cond, _ := r["cond"].(map[string]any)
			out.Views[hoja] = append(out.Views[hoja], VistaFiltro{
				ID: id, Name: hastaRunas(nombre, maxNombreVista),
				Excl: sanearExcluidos(excl, 0, columnaSinLimite), Cond: sanearCondsFiltro(cond, 0, columnaSinLimite),
			})
		}
	}
	activas, _ := m.Active.(map[string]any)
	for hoja, x := range activas {
		if id, ok := x.(string); ok && indiceVista(out.Views[hoja], id) >= 0 {
			out.Active[hoja] = id
		}
	}
	return out
}

func hastaRunas(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func indiceVista(lista []VistaFiltro, id string) int {
	return slices.IndexFunc(lista, func(v VistaFiltro) bool { return v.ID == id })
}

// unirVistas es `mergeFilterViews`: no pierde ninguna. Las de `base` mandan en un mismo id y
// las que solo trae `extra` se añaden, con el tope por hoja; la activa es la de `base` y, si no
// tiene, la de `extra`.
func unirVistas(base, extra estadoVistas) estadoVistas {
	out := sinVistas()
	for hoja, lista := range base.Views {
		out.Views[hoja] = slices.Clone(lista)
	}
	for hoja, lista := range extra.Views {
		for _, v := range lista {
			if len(out.Views[hoja]) < maxVistas && indiceVista(out.Views[hoja], v.ID) < 0 {
				out.Views[hoja] = append(out.Views[hoja], v)
			}
		}
	}
	for hoja, lista := range out.Views {
		id, ok := base.Active[hoja]
		if !ok {
			id = extra.Active[hoja]
		}
		if indiceVista(lista, id) >= 0 {
			out.Active[hoja] = id
		}
	}
	return out
}

// movida es `moverVista`: la misma vista con sus criterios en las columnas a las que han ido.
func (v VistaFiltro) movida(d formula.Desplazamiento) VistaFiltro {
	v.Excl, v.Cond = moverCriterios(v.Excl, v.Cond, func(c int) (int, bool) { return moverColumna(c, d) })
	return v
}

// ---- las del libro abierto ----

// vistasFiltro son las vistas de quien edita en el libro abierto.
type vistasFiltro struct {
	estado estadoVistas
	// AlCambiar avisa de que hay algo que guardar.
	AlCambiar func()
	// visto es el autofiltro con la vista encima, por hoja: la rejilla lo pide en cada
	// fotograma y FilasOcultas distingue uno de otro por su puntero.
	visto map[string]filtroConVista
}

type filtroConVista struct {
	de    *Autofiltro
	vista *VistaFiltro
	af    *Autofiltro
}

// activa es `activeView`: la vista con la que se mira esa hoja, o nil (el filtro compartido).
func (v *vistasFiltro) activa(hoja string) *VistaFiltro {
	if v == nil {
		return nil
	}
	lista := v.estado.Views[hoja]
	if i := indiceVista(lista, v.estado.Active[hoja]); i >= 0 {
		return &lista[i]
	}
	return nil
}

// filtroVisto es `withView`: la fila y las columnas del autofiltro compartido con los
// criterios de la vista activa. Sin vista, el compartido.
func (l *Libro) filtroVisto(h *hojaLibro) *Autofiltro {
	vista := l.vistas.activa(h.nombre)
	if h.filtro == nil || vista == nil {
		return h.filtro
	}
	k := l.vistas.visto[h.nombre]
	if k.de != h.filtro || k.vista != vista {
		k = filtroConVista{de: h.filtro, vista: vista, af: h.filtro.conCriterios(vista)}
		if l.vistas.visto == nil {
			l.vistas.visto = map[string]filtroConVista{}
		}
		l.vistas.visto[h.nombre] = k
	}
	return k.af
}

// conCriterios es `withCriterios`.
func (af *Autofiltro) conCriterios(v *VistaFiltro) *Autofiltro {
	return &Autofiltro{Row: af.Row, C1: af.C1, C2: af.C2, Excl: v.Excl, Cond: v.Cond}
}

// VistaActiva es la vista con la que se mira la hoja activa, o nil.
func (l *Libro) VistaActiva() *VistaFiltro { return l.vistas.activa(l.h().nombre) }

// VistasFiltro son las de la hoja activa.
func (l *Libro) VistasFiltro() []VistaFiltro {
	if l.vistas == nil {
		return nil
	}
	return l.vistas.estado.Views[l.h().nombre]
}

// fijarVistas pone lo que llega del servicio: se ve, pero no es un cambio que guardar.
func (l *Libro) fijarVistas(e estadoVistas) {
	l.vistas.estado = e
	l.version++ // lo oculto entra en SUBTOTAL: hay que volver a calcular
}

// ponerVistas cambia las de una hoja y cuál está activa ("" ninguna).
func (l *Libro) ponerVistas(hoja string, lista []VistaFiltro, activa string) {
	e := estadoVistas{Views: maps.Clone(l.vistas.estado.Views), Active: maps.Clone(l.vistas.estado.Active)}
	e.Views[hoja], e.Active[hoja] = lista, activa
	if len(lista) == 0 {
		delete(e.Views, hoja)
	}
	if activa == "" {
		delete(e.Active, hoja)
	}
	l.fijarVistas(e)
	if l.vistas.AlCambiar != nil {
		l.vistas.AlCambiar()
	}
}

// ElegirVista mira la hoja activa con esa vista; "" vuelve al filtro compartido.
func (l *Libro) ElegirVista(id string) {
	if l.vistas != nil {
		l.ponerVistas(l.h().nombre, l.VistasFiltro(), id)
	}
}

// GuardarVista guarda con ese nombre los criterios que se están viendo y deja la vista activa.
func (l *Libro) GuardarVista(nombre string) bool {
	nombre, af, lista := strings.TrimSpace(nombre), l.Autofiltro(), l.VistasFiltro()
	if l.vistas == nil || nombre == "" || af == nil || len(lista) >= maxVistas {
		return false
	}
	v := VistaFiltro{ID: nuevoID(), Name: hastaRunas(nombre, maxNombreVista), Excl: af.Excl, Cond: af.Cond}
	l.ponerVistas(l.h().nombre, append(slices.Clone(lista), v), v.ID)
	return true
}

// BorrarVista borra la activa: se vuelve al filtro compartido.
func (l *Libro) BorrarVista() {
	if v := l.VistaActiva(); v != nil {
		id := v.ID
		l.ponerVistas(l.h().nombre, slices.DeleteFunc(slices.Clone(l.VistasFiltro()), func(x VistaFiltro) bool { return x.ID == id }), "")
	}
}

// AplicarVista es «Aplicar a todos»: los criterios de la vista activa pasan al autofiltro
// compartido —esto sí es un cambio del libro, y se deshace— y se vuelve a mirar con él.
func (l *Libro) AplicarVista() bool {
	v, af := l.VistaActiva(), l.h().filtro
	if v == nil || af == nil {
		return false
	}
	l.anotar()
	l.h().filtro = af.conCriterios(v)
	l.ElegirVista("")
	return true
}

// editarVista cambia los criterios de la vista activa, si la hay y cubre la columna.
func (l *Libro) editarVista(col int, cambiar func(*Autofiltro) *Autofiltro) {
	v, af := l.VistaActiva(), l.Autofiltro()
	if v == nil || af == nil || col < af.C1 || col > af.C2 {
		return
	}
	nuevo, lista := cambiar(af), slices.Clone(l.VistasFiltro())
	lista[indiceVista(lista, v.ID)] = VistaFiltro{ID: v.ID, Name: v.Name, Excl: nuevo.Excl, Cond: nuevo.Cond}
	l.ponerVistas(l.h().nombre, lista, v.ID)
}

// moverVistas hace que las vistas de la hoja sigan a sus columnas al insertar o borrar.
func (l *Libro) moverVistas(hoja string, d formula.Desplazamiento) {
	if l.vistas == nil || d.Filas || len(l.vistas.estado.Views[hoja]) == 0 {
		return
	}
	lista := slices.Clone(l.vistas.estado.Views[hoja])
	for i := range lista {
		lista[i] = lista[i].movida(d)
	}
	l.ponerVistas(hoja, lista, l.vistas.estado.Active[hoja])
}

// ---- el desplegable ----

// filtrar es `editarFiltro` de los valores: con una vista activa cambia la vista —también en
// solo lectura o con la hoja protegida, que filtrar es ver— y, sin ella, el filtro compartido
// por el comando de siempre, con su permiso.
func (c *Lienzo) filtrar(col int, valores []string, oculto bool) {
	if c.Libro.VistaActiva() != nil {
		c.Libro.editarVista(col, func(af *Autofiltro) *Autofiltro { return af.conValores(col, valores, oculto) })
		c.trasVista()
		return
	}
	b, _ := json.Marshal(map[string]any{"col": col, "value": valores, "hidden": oculto})
	c.Mandar(CmdFiltrar, string(b))
}

// trasVista repinta lo que cambia al mirar con otra vista. No es trasCambio: el libro es el
// mismo y no hay nada suyo que guardar.
func (c *Lienzo) trasVista() {
	c.sincronizar()
	c.Rejilla.Refresh()
	if c.AlSeleccionar != nil {
		c.AlSeleccionar() // la barra de estado suma lo que se ve
	}
}

// barraVistas es `FiltroVistasBarra`, la cabecera del desplegable: con qué vista se mira, y
// guardarla, aplicarla a todos o eliminarla. `rehacer` vuelve a montar el desplegable, con el
// campo del nombre puesto o sin él; ese campo es lo segundo que se devuelve, para enfocarlo.
//
//	<div class="border-border flex w-64 flex-col gap-1.5 border-b px-2 pt-1 pb-1.5">
func (c *Lienzo) barraVistas(nombrando bool, rehacer func(nombrando bool)) ([]fyne.CanvasObject, *ui.Entrada) {
	l := c.Libro
	if l.vistas == nil {
		return nil, nil
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho, hueco := AnchoFormFiltro-2*tema.Espacio(2), tema.Espacio(1.5)
	cambiada := func() {
		c.trasVista()
		rehacer(false)
	}

	activa, elegida := l.VistaActiva(), ""
	if activa != nil {
		elegida = activa.ID
	}
	ops := []editor.Opcion{{Rotulo: c.t("filtro.view.shared", nil)}}
	for _, x := range l.VistasFiltro() {
		ops = append(ops, editor.Opcion{Valor: x.ID, Rotulo: x.Name})
	}
	filas := []fyne.CanvasObject{
		ui.NuevoParrafo(c.t("filtro.view", nil), tema.Texto2XS, ui.SemiNegrita, "text-subtle", v),
		editor.NuevoSelectorCinta(c.t("filtro.view", nil), ancho, ops, elegida, func(id string) {
			if id != elegida {
				l.ElegirVista(id)
				cambiada()
			}
		}),
	}
	if activa != nil {
		filas = append(filas, ui.NuevoParrafo(c.t("filtro.view.hint", nil), tema.Texto2XS, ui.Normal, "text-muted", v).A(ancho))
	}

	var campo *ui.Entrada
	if nombrando {
		campo = ui.NuevaEntrada(c.t("common.name", nil)).ConPropia(campoCinta)
		guardar := func() {
			if l.GuardarVista(campo.Texto()) {
				cambiada()
			}
		}
		boton := botonPop(c.t("action.save", nil), false, guardar)
		boton.Inerte = true
		campo.AlCambiar(func(s string) {
			boton.Inerte = strings.TrimSpace(s) == ""
			boton.Refresh()
		})
		campo.AlTeclear = func(k *fyne.KeyEvent) bool {
			switch k.Name {
			case fyne.KeyReturn, fyne.KeyEnter:
				guardar()
			case fyne.KeyEscape:
				rehacer(false)
			default:
				return false
			}
			return true
		}
		filas = append(filas, container.New(fila{hueco: hueco, elastico: 0}, campo, boton))
	} else {
		plano := func(clave string, f func()) fyne.CanvasObject { // `variant="ghost" size="xs"`
			b := botonPop(c.t(clave, nil), false, f)
			b.SinBorde = true
			return b
		}
		var botones []fyne.CanvasObject
		if len(l.VistasFiltro()) < maxVistas {
			botones = append(botones, plano("filtro.view.save", func() { rehacer(true) }))
		}
		if activa != nil {
			// Es escribir en el filtro de todos: pide poder editar y, con la hoja protegida, su permiso.
			if p := l.Proteccion(); !c.Rejilla.SoloLectura && (p == nil || p.AutoFilter) {
				botones = append(botones, plano("filtro.view.promote", func() {
					if l.AplicarVista() {
						c.trasCambio()
						rehacer(false)
					}
				}))
			}
			botones = append(botones, plano("filtro.view.delete", func() {
				l.BorrarVista()
				cambiada()
			}))
		}
		filas = append(filas, container.New(ui.Flujo{Hueco: hueco, Ancho: ancho}, botones...))
	}
	return []fyne.CanvasObject{
		container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(1), Abj: hueco},
			container.New(ui.Columna{Hueco: hueco}, filas...)),
		ui.NuevoSeparadorMenu(),
	}, campo
}

// ---- el servicio ----

// vistasAbiertas es lo que hace falta para guardar las de un documento abierto.
type vistasAbiertas struct {
	auto *editor.Autoguardado
	// cambios cuenta los de las vistas y guardados, los que ya tiene el servicio; los dos,
	// con `abierto.mu`.
	cambios, guardados uint64
	// leidas dice que lo que se ve ya parte de lo del servicio. Sin ello, guardar pisaría las
	// vistas que esta persona hizo en otro dispositivo. Del hilo de la interfaz.
	leidas bool
}

// debeVistas cuenta los cambios de las vistas si alguno no está guardado.
func (ab *abierto) debeVistas() uint64 {
	ab.mu.Lock()
	defer ab.mu.Unlock()
	if ab.vistas.cambios == ab.vistas.guardados {
		return 0
	}
	return ab.vistas.cambios
}

// pedirVistas trae las vistas de filtro de quien ha entrado, con el libro ya a la vista: no
// lo retrasan. Un documento que no vive en el servicio no las tiene, y la barra no sale.
func (a *App) pedirVistas(ab *abierto) {
	if a.Svc == nil || ab.vistas.auto != nil {
		return // otra carga del mismo libro: las vistas siguen en él
	}
	a.lanzar(func() {
		crudo, err := a.leerVistasDe(ab)
		fyne.Do(func() {
			if a.abierto != ab || ab.vistas.auto != nil ||
				errors.Is(err, api.ErrPrivateDataOnly) || err != nil && !editor.Reintentable(err) {
				return
			}
			ab.vistas.auto = &editor.Autoguardado{
				Espera:  esperaVistas,
				Guardar: func() error { return a.guardarVistas(ab) },
				AlTerminar: func(err error) {
					if err == nil || !editor.Reintentable(err) {
						return
					}
					fyne.Do(func() {
						if a.abierto == ab { // al cerrarlo ya se ha vuelto a intentar (Volcar)
							ab.vistas.auto.En(editor.ReintentoMS * time.Millisecond)
						}
					})
				},
			}
			ab.lz.Libro.vistas = &vistasFiltro{estado: sinVistas(), AlCambiar: func() {
				ab.mu.Lock()
				ab.vistas.cambios++
				ab.mu.Unlock()
				ab.vistas.auto.Cambio()
			}}
			if err != nil { // sin red: la barra vale ya y se vuelven a pedir
				ab.vistas.auto.En(editor.ReintentoMS * time.Millisecond)
				return
			}
			ab.recibirVistas(crudo)
		})
	})
}

func (a *App) leerVistasDe(ab *abierto) (json.RawMessage, error) {
	c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
	defer cancelar()
	return a.Svc.FilterViews(c, ab.id)
}

// recibirVistas une lo del servicio con lo que ya se haya hecho aquí, que manda.
func (ab *abierto) recibirVistas(crudo json.RawMessage) {
	l := ab.lz.Libro
	l.fijarVistas(unirVistas(l.vistas.estado, leerVistas(crudo)))
	ab.vistas.leidas = true
	ab.lz.trasVista()
}

// guardarVistas manda las vistas al servicio, leyendo antes las que tenga si aún no se ha
// podido. Corre fuera del hilo de la interfaz.
func (a *App) guardarVistas(ab *abierto) error {
	var leidas bool
	fyne.DoAndWait(func() { leidas = ab.vistas.leidas })
	if !leidas {
		crudo, err := a.leerVistasDe(ab)
		if err != nil {
			return err
		}
		fyne.DoAndWait(func() { ab.recibirVistas(crudo) })
	}
	var estado estadoVistas // inmutable: se puede escribir en el cable desde aquí
	var cambios uint64
	fyne.DoAndWait(func() {
		estado = ab.lz.Libro.vistas.estado
		cambios = ab.debeVistas()
	})
	if cambios == 0 {
		return nil
	}
	c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
	defer cancelar()
	if err := a.Svc.SaveFilterViews(c, ab.id, estado); err != nil {
		return err
	}
	ab.mu.Lock()
	ab.vistas.guardados = cambios
	ab.mu.Unlock()
	return nil
}
