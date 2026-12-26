// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// En la web: apps/frontend/apps/rooms/src/components/RespuestasGuardadas.tsx
//
// El diálogo de las respuestas guardadas: usarlas, cambiarlas, quitarlas y añadir otra.
// También se piden con «/nombre» en la caja (sugerencias.go).

// AltoMaxRespuestas es el `max-h-[34dvh]` de la lista, contra la ventana de 800.
var AltoMaxRespuestas float32 = 0.34 * 800

// respuestasGuardadas es el diálogo: la lista arriba y el formulario debajo.
type respuestasGuardadas struct {
	sa *Sala
	c  *Compositor
	d  *ui.Dialogo

	lista   *fyne.Container
	nombre  *ui.Entrada
	texto   *ui.AreaTexto
	nota    *ui.Rotulo
	guardar *ui.Boton
}

// AbrirRespuestas las enseña para esa caja. El formulario nace con lo que haya escrito en
// ella, que suele ser justo lo que se quiere guardar.
func (sa *Sala) AbrirRespuestas(c *Compositor) {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if lienzo == nil {
		return
	}
	t, v := sa.P.T, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &respuestasGuardadas{sa: sa, c: c}
	r.lista = container.New(ui.Columna{})
	r.nombre, r.texto = ui.NuevaEntrada(""), ui.NuevaAreaTexto("")
	r.nombre.Rotulo, r.texto.Rotulo = t.T("snippets.name", nil), t.T("snippets.text", nil)
	r.nota = ui.NuevoRotulo(" ", tema.TextoXS, ui.Normal, "text-muted")
	r.guardar = ui.NuevoBoton(t.T("action.add", nil), r.anadir).Con(ui.Secundario, ui.TallaSM)
	if s := c.Texto(); !strings.HasPrefix(s, "/") {
		r.texto.PonerTexto(s)
	}
	r.nombre.AlCambiar(func(string) { r.pintarFormulario() })
	r.nombre.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		r.anadir()
		return true
	}
	r.texto.AlCambiar(func(s string) {
		if l := []rune(s); len(l) > letrasTextoRespuesta {
			r.texto.PonerTexto(string(l[:letrasTextoRespuesta]))
			return
		}
		r.pintarFormulario()
	})
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(4)},
		ui.NuevoParrafo(t.T("snippets.help", nil), tema.TextoSM, ui.Normal, "text-muted", v),
		container.New(altoMax(AltoMaxRespuestas), container.NewVScroll(r.lista)),
		container.New(ui.Columna{Hueco: tema.Espacio(3)},
			container.New(ui.Columna{Hueco: tema.Espacio(1)}, ui.GrupoCampo(t.T("snippets.name", nil), false, r.nombre, "", ""), r.nota),
			ui.GrupoCampo(t.T("snippets.text", nil), false, r.texto, "", ""),
			container.New(alFinal{}, r.guardar)))
	r.d = ui.NuevoDialogo(t.T("snippets.title", nil), cuerpo).Con(ui.DialogoMD, nil)
	r.d.RotuloCerrar, r.d.Foco = t.T("action.close", nil), r.nombre
	sa.pregunta = r.d
	r.pintar()
	r.d.Mostrar(lienzo)
}

func (r *respuestasGuardadas) pintar() {
	t := r.sa.P.T
	r.lista.Objects = nil
	if len(r.sa.respuestas) == 0 {
		r.lista.Objects = []fyne.CanvasObject{ui.NuevoRotulo(t.T("snippets.empty", nil), tema.TextoSM, ui.Normal, "text-muted")}
	}
	for _, x := range r.sa.respuestas {
		fila := nuevaFilaDosLineas("/"+x.Nombre, strings.Join(strings.Fields(x.Texto), " "), t.T("snippets.use", i18n.Vars{"name": x.Nombre}), func() { r.usar(x) })
		r.lista.Objects = append(r.lista.Objects, fila.conBotones(
			botonDeFila(iconos.Lapiz, t.T("action.edit", nil)+": "+x.Nombre, func() {
				r.nombre.PonerTexto(x.Nombre)
				r.texto.PonerTexto(x.Texto)
			}),
			botonDeFila(iconos.Papelera, t.T("action.removeNamed", i18n.Vars{"name": x.Nombre}), func() {
				r.sa.guardarRespuestas(SinRespuesta(r.sa.respuestas, x.Nombre))
				r.pintar()
			})))
	}
	r.lista.Refresh()
	r.pintarFormulario()
	r.d.Recolocar()
}

// valida es la respuesta del formulario, si se puede guardar.
func (r *respuestasGuardadas) valida() (Respuesta, bool) {
	x := Respuesta{Nombre: NombreDeRespuesta(r.nombre.Texto()), Texto: strings.TrimSpace(r.texto.Texto())}
	cabe := r.esta(x.Nombre) || len(r.sa.respuestas) < TopeRespuestas
	return x, x.Nombre != "" && x.Texto != "" && cabe && !NombreOcupado(x.Nombre, r.c.Remotos)
}

func (r *respuestasGuardadas) esta(nombre string) bool {
	return slices.ContainsFunc(r.sa.respuestas, func(x Respuesta) bool { return x.Nombre == nombre })
}

// pintarFormulario dice cómo se pedirá —o que ese nombre ya es de un comando— y enciende
// el botón cuando se puede guardar.
func (r *respuestasGuardadas) pintarFormulario() {
	t := r.sa.P.T
	x, ok := r.valida()
	nota, token := " ", "text-muted"
	switch {
	case x.Nombre != "" && NombreOcupado(x.Nombre, r.c.Remotos):
		nota, token = t.T("snippets.nameTaken", i18n.Vars{"name": x.Nombre}), "danger-text"
	case x.Nombre != "":
		nota = "/" + x.Nombre
	}
	r.nota.Texto, r.nota.Token = nota, token
	r.nota.Refresh()
	r.guardar.Texto, r.guardar.Inerte = t.T("action.add", nil), !ok
	if r.esta(x.Nombre) {
		r.guardar.Texto = t.T("action.save", nil)
	}
	r.guardar.Refresh()
}

func (r *respuestasGuardadas) anadir() {
	x, ok := r.valida()
	if !ok {
		return
	}
	r.sa.guardarRespuestas(ConRespuesta(r.sa.respuestas, x))
	r.nombre.PonerTexto("")
	r.texto.PonerTexto("")
	r.pintar()
}

// usar la mete en la caja y cierra.
func (r *respuestasGuardadas) usar(x Respuesta) {
	r.d.Cerrar()
	r.c.PonerTexto(TextoConRespuesta(r.c.Texto(), x.Texto))
	r.c.enfocar()
}

func (sa *Sala) guardarRespuestas(lista []Respuesta) {
	sa.respuestas = lista
	sa.ponerJSON(ClaveRespuestas, lista)
	sa.ponerSuyas()
}
