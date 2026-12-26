// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"maps"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Dos personas en la misma celda (`components/Choques.tsx`)
//
// El servicio no ha escrito lo de esta porque lo que hay ya no es lo que veía. Se enseñan
// las dos versiones y se elige con cuál quedarse; si han chocado varias a la vez (pegar,
// rellenar, la ficha), una sola pregunta para todas. Cerrar es quedarse con la otra, que es
// lo que hay.

// choque es una celda que no se ha escrito: el registro como está ahora y lo que se quería
// poner.
type choque struct {
	registro api.BasesRecord
	campo    string
	enlace   bool
	mio      any
}

// preguntaDeChoque espera su turno: dos guardados seguidos pueden chocar los dos, y abrir
// el segundo diálogo contestaría el primero.
type preguntaDeChoque struct {
	b         *Base
	chocan    []choque
	responder func(mia bool)
}

// resolver pregunta con cuál quedarse en las celdas que otra persona ha cambiado. Lo mío se
// escribe sobre lo que se acaba de enseñar: si ha vuelto a cambiar, se vuelve a preguntar.
// Las dos respuestas llegan a `tras` con su paso, así que deshacer trae la otra. `fin`, al
// acabar. En el hilo de la interfaz.
func (p *Pantalla) resolver(b *Base, chocan []choque, tras func(map[string]api.BasesRecord, []cambioDeCelda, error), fin func()) {
	if len(chocan) == 0 {
		fin()
		return
	}
	responder := func(mia bool) {
		nuevos, paso := map[string]api.BasesRecord{}, []cambioDeCelda{}
		if !mia {
			for _, c := range chocan {
				nuevos[c.registro.ID] = c.registro
				paso = append(paso, cambioDeCelda{
					registro: c.registro.ID, campo: c.campo, enlace: c.enlace,
					antes: c.mio, despues: valorDeCelda(c.registro, c.campo, c.enlace),
				})
			}
			tras(nuevos, paso, nil)
			fin()
			return
		}
		p.fondo(func() {
			var otraVez []choque
			var fallo error
			for _, c := range chocan {
				x := p.escribirCambio(b, c.registro, cambioDeCelda{campo: c.campo, enlace: c.enlace, despues: c.mio})
				nuevos[c.registro.ID] = x.registro
				paso, otraVez = append(paso, x.paso...), append(otraVez, x.chocan...)
				if fallo == nil {
					fallo = x.err
				}
				if x.err != nil && !esDeLaFila(x.err) {
					break
				}
			}
			enHilo(func() {
				tras(nuevos, paso, fallo)
				p.resolver(b, otraVez, tras, fin)
			})
		})
	}
	p.preguntas = append(p.preguntas, preguntaDeChoque{b, chocan, responder})
	if len(p.preguntas) == 1 {
		p.preguntarChoque()
	}
}

// preguntarChoque enseña la primera pregunta que espera.
func (p *Pantalla) preguntarChoque() {
	if len(p.preguntas) == 0 {
		return
	}
	q := p.preguntas[0]
	titulo := p.t("conflict.title")
	if len(q.chocan) > 1 {
		titulo = p.t("conflict.titleMany", i18n.Vars{"n": len(q.chocan)})
	}
	var d *ui.Dialogo
	cerrar := func(mia bool) func() {
		return func() {
			if !d.Abierto() {
				return
			}
			d.Cerrar()
			p.preguntas = p.preguntas[1:]
			p.preguntarChoque()
			q.responder(mia)
		}
	}
	d = ui.Confirmacion(titulo, p.t("conflict.keepTheirs"), p.t("conflict.keepMine"), false,
		p.cuerpoDeChoque(q.b, q.chocan), cerrar(false), cerrar(true))
	d.RotuloCerrar = p.t("ui.close")
	d.Mostrar(p.ventana.Canvas())
}

// cuerpoDeChoque son las dos versiones de cada celda, con el nombre del registro y el campo.
func (p *Pantalla) cuerpoDeChoque(b *Base, chocan []choque) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := p.anchoDialogo(400)
	leer := func(c api.BasesField, r api.BasesRecord) string {
		if c.Kind == api.BasesKindCheckbox {
			if r.Data[c.ID] == true {
				return p.t("view.checked")
			}
			return p.t("view.unchecked")
		}
		if t := textoDeCelda(r, c, b.etiquetas, p.tr.Locale()); t != "" {
			return t
		}
		return p.t("conflict.empty")
	}
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(4)})
	for _, x := range chocan {
		campos := b.Campos
		if x.registro.TableID != b.Activa { // la ficha de un registro enlazado
			campos = camposDeTabla(b.Tablas, x.registro.TableID)
		}
		i := indiceDe(campos, x.campo)
		if i < 0 {
			continue // el campo se ha borrado mientras tanto
		}
		c := campos[i]
		mio := x.registro
		if ids, ok := x.mio.([]string); ok && x.enlace {
			mio.Links = maps.Clone(mio.Links)
			if mio.Links == nil {
				mio.Links = map[string][]string{}
			}
			mio.Links[c.ID] = ids
		} else {
			mio.Data = maps.Clone(mio.Data)
			if mio.Data == nil {
				mio.Data = map[string]any{}
			}
			mio.Data[c.ID] = x.mio
		}
		cuerpo.Add(container.New(ui.Columna{Hueco: tema.Espacio(2)},
			ui.NuevoParrafo(etiquetaDeRegistro(campos, x.registro)+" · "+c.Name, tema.TextoSM, ui.SemiNegrita, "text", v).A(ancho),
			versionEnCaja(p.t("conflict.theirs"), leer(c, x.registro), ancho, v),
			versionEnCaja(p.t("conflict.mine"), leer(c, mio), ancho, v)))
	}
	return cuerpo
}

// versionEnCaja es una versión: `rounded-md border bg-bg-subtle p-3`, el rótulo en
// `sytue-meta font-semibold` y el valor en `text-sm`.
func versionEnCaja(rotulo, texto string, ancho float32, v tema.Variante) fyne.CanvasObject {
	caja := ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD)
	g := tema.Espacio(3) + tema.Borde
	dentro := container.New(ui.Columna{Hueco: tema.Espacio(1)},
		ui.NuevoParrafo(rotulo, tema.TextoXS, ui.SemiNegrita, "text-subtle", v).A(ancho-2*g),
		ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v).A(ancho-2*g))
	return ui.DentroDeCaja(caja, ui.MargenXY(g, g), dentro)
}
