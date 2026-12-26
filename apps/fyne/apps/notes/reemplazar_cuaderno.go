// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «REEMPLAZAR EN EL CUADERNO» (ReemplazarEnCuaderno.tsx): un texto por otro en todas sus notas,
// también las que esconde un filtro. Dice cuántas veces sale y en cuántas notas mientras se
// escribe, porque es un cambio que se hace a ciegas.

// reemplazo es lo que cambia en una nota: su título y su contenido, antes y después.
type reemplazo struct {
	nota         Nota
	antes, ahora [2]string
	veces        int
}

// reemplazoEn es lo que cambiaría en `n`. Lo que no es HTML va como texto llano.
func reemplazoEn(n Nota, q, por string, mayus bool) reemplazo {
	r := reemplazo{nota: n, antes: [2]string{n.Titulo, n.Contenido}}
	titulo, a := reemplazarEnTexto(n.Titulo, q, por, mayus)
	cambiar := reemplazarEnTexto
	if n.Tipo == "text" || n.Tipo == "todo" {
		cambiar = reemplazarEnHTML
	}
	contenido, b := cambiar(n.Contenido, q, por, mayus)
	r.ahora, r.veces = [2]string{titulo, contenido}, a+b
	return r
}

// reemplazosEn son los de todas las notas y cuántas protegidas se quedan como están.
func reemplazosEn(notas []Nota, q, por string, mayus bool) (lista []reemplazo, veces, protegidas int) {
	if q == "" {
		return nil, 0, 0
	}
	for _, n := range notas {
		r := reemplazoEn(n, q, por, mayus)
		switch {
		case r.veces == 0:
		case n.Protegida():
			protegidas++
		default:
			lista, veces = append(lista, r), veces+r.veces
		}
	}
	return lista, veces, protegidas
}

// dialogoReemplazar es el diálogo. Quien lo abre ya ha guardado lo que se estaba escribiendo
// (trasGuardar): lo que cuenta y lo que cambia es lo guardado.
func (p *Pantalla) dialogoReemplazar() {
	v, t := p.variante(), p.tr.T
	que, por := ui.NuevaEntrada(""), ui.NuevaEntrada("")
	que.Rotulo, por.Rotulo = t("editor.find", nil), t("editor.replaceWith", nil)
	var (
		d       *ui.Dialogo
		aceptar *ui.Boton
		mayus   bool
		ocupado bool
	)
	cuenta := container.New(ui.Columna{Hueco: tema.Espacio(0.5)})
	ver := func() {
		notas, veces, protegidas := reemplazosEn(p.notas, que.Texto(), "", mayus)
		linea := func(s string) fyne.CanvasObject {
			return ui.NuevoParrafo(s, tema.TextoSM, ui.Normal, "text-muted", v)
		}
		cuenta.Objects = nil
		if que.Texto() != "" {
			dice := t("find.none", nil)
			if veces > 0 {
				dice = t("replaceAll.found", i18n.Vars{"count": veces, "notes": len(notas)})
			}
			cuenta.Add(linea(dice))
		}
		if protegidas > 0 {
			cuenta.Add(linea(t("replaceAll.protected", i18n.Vars{"count": protegidas})))
		}
		aceptar.Inerte, aceptar.Cargando = veces == 0, ocupado
		aceptar.Refresh()
		cuenta.Refresh()
		d.Refresh()
	}
	reemplazar := func() {
		if ocupado || aceptar.Inerte {
			return
		}
		ocupado = true
		ver()
		q, nuevo, exacto := que.Texto(), por.Texto(), mayus
		p.iniciar(func() {
			hecho := p.reemplazarEnCuaderno(q, nuevo, exacto)
			p.enHilo(func() {
				ocupado = false
				if hecho {
					d.Cerrar()
					return
				}
				ver()
			})
		})
	}
	aceptar = ui.NuevoBoton(t("editor.replaceAll", nil), reemplazar)
	cancelar := ui.NuevoBoton(t("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	intro := func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		reemplazar()
		return true
	}
	que.AlTeclear, por.AlTeclear = intro, intro
	que.AlCambiar(func(string) { ver() })
	casilla := ui.NuevaCasilla(t("editor.matchCase", nil), func(si bool) { mayus = si; ver() })
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		grupoCampo(t("editor.find", nil), que, v), grupoCampo(t("editor.replaceWith", nil), por, v), casilla, cuenta)
	d = ui.NuevoDialogo(t("replaceAll.title", nil), cuerpo).Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, aceptar))
	d.Foco = que
	ver()
	p.mostrar(d)
}

// reemplazarEnCuaderno cambia todas las notas sin proteger, en UN paso de deshacer, y dice si
// alguna ha cambiado. Fuera del hilo.
func (p *Pantalla) reemplazarEnCuaderno(q, por string, mayus bool) bool {
	var lista []reemplazo
	p.enHiloEsperar(func() { lista, _, _ = reemplazosEn(p.notas, q, por, mayus) })
	poner := func(r reemplazo, que [2]string) error {
		return p.guardarNota(r.nota.ID, Parche{Titulo: &que[0], Contenido: &que[1]})
	}
	hechas, fallidas := ui.EnTandas(lista, func(r reemplazo) error { return poner(r, r.ahora) }, ui.EnParalelo)
	p.releer()
	if len(fallidas) > 0 {
		p.avisar(ui.AvisoPeligro, p.tr.T("select.failed", i18n.Vars{"count": len(fallidas)}), "")
	}
	if len(hechas) == 0 {
		return false
	}
	// La que alguien ha tocado después se deja como está.
	cambiar := func(de, a func(reemplazo) [2]string) func() error {
		return func() error {
			var siguen []reemplazo
			p.enHiloEsperar(func() {
				for _, r := range hechas {
					if n, ok := p.nota(r.nota.ID); ok && ([2]string{n.Titulo, n.Contenido}) == de(r) {
						siguen = append(siguen, r)
					}
				}
			})
			var mu sync.Mutex
			var fallo error
			_, _ = ui.EnTandas(siguen, func(r reemplazo) error {
				err := poner(r, a(r))
				if err != nil {
					mu.Lock()
					defer mu.Unlock()
					fallo = err
				}
				return err
			}, ui.EnParalelo)
			p.releer()
			return fallo
		}
	}
	antes, ahora := func(r reemplazo) [2]string { return r.antes }, func(r reemplazo) [2]string { return r.ahora }
	p.registrarLote(nil, "history.replace", p.tr.T("replaceAll.done", i18n.Vars{"count": len(hechas)}), cambiar(ahora, antes), cambiar(antes, ahora))
	return true
}
