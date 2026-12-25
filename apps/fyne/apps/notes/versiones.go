// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El historial de versiones de una nota: `VersionesNota.tsx` de la web. Cómo estaba
// antes de cada tanda de edición, para verla y volver a ella.
//
// El servicio guarda la versión al empezar a editar y la guarda tal cual: en un
// cuaderno cifrado, el criptograma. Por eso se abre AQUÍ, con la clave que ya está en
// memoria, y volver a una versión es un guardado normal de la nota (`editar`): el que
// cifra, avisa de conflictos y se deshace con el «Deshacer» del cuaderno. El servidor
// no ve nunca el claro de una versión.
//
// La lista llega sin texto; cada versión se pide al elegirla. En la bóveda no hay
// historial (`api.Notes.ConVersiones`) y la entrada del «…» no sale.

// MaxVistaVersion es cuánto se enseña del texto de una versión (`MAX_VISTA`): basta
// para reconocerla y decidir.
const MaxVistaVersion = 2000

// AnchoListaVersiones es el `minmax(0,14rem)` de la columna de fechas, y
// HuecoVersiones, el `gap-3` entre las dos columnas.
const (
	AnchoListaVersiones = 14 * tema.Rem
	HuecoVersiones      = 3 * 0.25 * tema.Rem
)

// claroDeVersion es lo que se enseña y se restaura: el texto en claro y los datos
// (adjuntos, casillas…).
type claroDeVersion struct {
	titulo, contenido string
	datos             json.RawMessage
}

// abrirVersion es `abrir` de la web. Sin criptograma, la versión ya está en claro. Con
// él y sin la clave, se queda cerrada. Con la clave, se abre como la nota: con sus
// datos públicos de entonces al lado y sin `data_json`, que es la representación de
// la nota de AHORA y no la de la versión.
func abrirVersion(nota api.Note, v api.NoteVersion, clave []byte) (c claroDeVersion, cerrada bool, err error) {
	if v.ContentCipher == "" {
		return claroDeVersion{titulo: v.Title, contenido: v.Content, datos: v.Data}, false, nil
	}
	if clave == nil {
		return claroDeVersion{}, true, nil
	}
	base := nota
	base.Title, base.Content, base.ContentCipher, base.Data, base.DataJSON = "", "", v.ContentCipher, v.Data, ""
	claro, _, err := api.AbrirContenidoNota(clave, base)
	if err != nil {
		return claroDeVersion{}, false, err
	}
	return claroDeVersion{titulo: claro.Title, contenido: claro.Content, datos: claro.Data}, false, nil
}

// estadoVista es lo que enseña el recuadro de la derecha.
type estadoVista int

const (
	vistaCargando estadoVista = iota
	vistaCerrada
	vistaFallo
	vistaLista
)

// historialNota es el diálogo abierto. Todo se toca en el hilo de la interfaz; lo que
// sale a la red lleva consigo lo que necesita.
type historialNota struct {
	p *Pantalla
	n Nota
	d *ui.Dialogo
	// cuerpo es el mismo contenedor de principio a fin: cambiar sus hijos no devuelve el
	// desplazamiento arriba, y elegir una fecha al fondo de la lista no la pierde de vista.
	cuerpo *fyne.Container

	fase    Fase
	lista   []api.NoteVersion
	elegida string
	// pedido corta la versión que llega después de elegir otra (el `vivo` de la web).
	pedido int
	vista  estadoVista
	claro  claroDeVersion

	restaurar   *ui.Boton
	restaurando bool
	// cambios es «Ver cambios», que se conserva al pasar de una versión a otra.
	cambios *ui.Conmutador
}

// dialogoVersiones abre el historial de la nota.
func (p *Pantalla) dialogoVersiones(n Nota) {
	t := p.tr.T
	// `mb-3` bajo la explicación, y el mismo hueco hasta las columnas.
	h := &historialNota{p: p, n: n, fase: Cargando, cuerpo: container.New(ui.Columna{Hueco: tema.Espacio(3)})}
	h.d = ui.NuevoDialogo(t("versions.title", nil), h.cuerpo).Con(ui.DialogoLG, nil)
	h.cambios = interruptorCambios(p.tr, func(bool) { h.pintar() })
	h.pedir()
	p.mostrar(h.d)
}

// pedir trae la lista y, con ella, la versión más reciente.
func (h *historialNota) pedir() {
	p, id := h.p, h.n.ID
	h.fase = Cargando
	h.pintar()
	if p.svc == nil {
		return
	}
	p.iniciar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		vs, err := p.svc.Versions(ctx, id)
		p.enHilo(func() {
			h.lista, h.fase = vs, FaseDe(err, p.hayRed(), len(vs))
			if len(vs) == 0 {
				h.pintar()
				return
			}
			h.ponerPie()
			h.elegir(vs[0].ID)
		})
	})
}

// ponerPie es `Cerrar` y «Restaurar esta versión», solo cuando hay alguna que elegir.
func (h *historialNota) ponerPie() {
	t := h.p.tr.T
	cerrar := ui.NuevoBoton(t("common.close", nil), h.d.Cerrar).Con(ui.Fantasma, ui.TallaMD)
	h.restaurar = ui.NuevoBoton(t("versions.restore", nil), h.restaurarElegida)
	h.d.CambiarPie(container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cerrar, h.restaurar))
}

// elegir pide la versión y la abre. La nota de base es la de AHORA (la web lee
// `notaRef.current`), y la clave se toma en el hilo, antes de salir.
func (h *historialNota) elegir(id string) {
	p := h.p
	h.elegida, h.vista, h.claro = id, vistaCargando, claroDeVersion{}
	h.pedido++
	pedido := h.pedido
	h.pintar()
	if p.svc == nil {
		return
	}
	base := h.n.Crudo
	if actual, ok := p.nota(h.n.ID); ok {
		base = actual.Crudo
	}
	clave, nota := p.clave, h.n.ID
	p.iniciar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		var (
			c       claroDeVersion
			cerrada bool
		)
		v, err := p.svc.Version(ctx, nota, id)
		if err == nil {
			c, cerrada, err = abrirVersion(base, v, clave)
		}
		p.enHilo(func() {
			if pedido != h.pedido {
				return
			}
			switch {
			case err != nil:
				h.vista = vistaFallo
			case cerrada:
				h.vista = vistaCerrada
			default:
				h.vista, h.claro = vistaLista, c
			}
			h.pintar()
		})
	})
}

// restaurarElegida vuelve a la versión elegida con un guardado normal de la nota, con
// su paso de deshacer. Lo que el editor tuviera abierto de esa nota se descarta, como
// al quedarse con la versión del otro en un conflicto: la versión elegida lo reemplaza
// entero, y un autoguardado del editor que llegara después la pisaría.
func (h *historialNota) restaurarElegida() {
	if h.vista != vistaLista || h.restaurando {
		return
	}
	p, c, id := h.p, h.claro, h.n.ID
	if n, ok := p.nota(id); ok && n.Protegida() {
		p.avisarProtegida() // se ha protegido en otro sitio con el historial abierto
		return
	}
	h.restaurando = true
	h.pintar()
	p.descartarEdicion(id)
	titulo, contenido, datos := c.titulo, c.contenido, c.datos
	if len(datos) == 0 {
		datos = json.RawMessage(`{}`) // `v.data ?? {}`: sin datos es SIN datos, no «no tocar»
	}
	p.iniciar(func() {
		err := p.editar(id, Parche{Titulo: &titulo, Contenido: &contenido, Datos: datos}, true)
		p.enHilo(func() {
			h.restaurando = false
			if err != nil { // `editar` ya ha avisado del fallo
				h.pintar()
				return
			}
			h.d.Cerrar()
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, p.tr.T("versions.restored", nil), ""))
		})
	})
}

// pintar rehace el cuerpo con el estado de ahora.
func (h *historialNota) pintar() {
	v, t := h.p.variante(), h.p.tr.T
	var piezas []fyne.CanvasObject
	switch h.fase {
	case Cargando:
		piezas = []fyne.CanvasObject{ruedaVersiones(v)}
	case Vacia:
		piezas = []fyne.CanvasObject{ui.NuevoVacio(t("versions.empty", nil), t("versions.body", nil))}
	case Exito:
		piezas = []fyne.CanvasObject{
			ui.NuevoParrafo(t("versions.body", nil), tema.TextoSM, ui.Normal, "text-muted", v),
			container.New(columnasVersiones{}, h.listaDeFechas(v), h.vistaElegida(v)),
		}
	default:
		piezas = []fyne.CanvasObject{falloConReintento(h.p.tr, "versions.loadFailed", h.pedir, v)}
	}
	h.cuerpo.Objects = piezas
	h.cuerpo.Refresh()
	if h.restaurar != nil {
		if h.vista == vistaLista && !h.restaurando {
			h.restaurar.Enable()
		} else {
			h.restaurar.Disable()
		}
	}
	h.d.Refresh()
}

// listaDeFechas son las versiones, la elegida marcada (`aria-pressed`): `min-h-11
// rounded-md px-3 py-2 text-sm`, en negrita y sobre `bg-subtle` la elegida.
func (h *historialNota) listaDeFechas(v tema.Variante) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, 0, len(h.lista))
	for _, x := range h.lista {
		fecha := i18n.FormatDateTime(h.p.loc, x.CreatedAt.Local())
		elegida := x.ID == h.elegida
		peso, tinta := ui.Normal, "text-muted"
		if elegida {
			peso, tinta = ui.SemiNegrita, "text"
		}
		id := x.ID
		o := NuevaOpcion(fecha, lineaTok(fecha, tema.TextoSM, peso, tinta, v), func() {
			if id != h.elegida {
				h.elegir(id)
			}
		})
		o.Radio, o.PX, o.PY, o.Fila = tema.RadioMD, PXFilaDialogo, PYFilaDialogo, true
		o.Activa, o.FondoActivo = elegida, tema.Color("bg-subtle", v)
		filas = append(filas, o)
	}
	return container.New(ui.Columna{Hueco: 0.25 * tema.Rem}, filas...)
}

// vistaElegida es el recuadro de la versión: `rounded-md border bg-bg-subtle p-3`, con
// el título en negrita y el texto plano, recortado.
func (h *historialNota) vistaElegida(v tema.Variante) fyne.CanvasObject {
	t := h.p.tr.T
	var dentro fyne.CanvasObject
	switch h.vista {
	case vistaCargando:
		dentro = ruedaVersiones(v)
	case vistaCerrada:
		dentro = ui.NuevoParrafo(t("versions.locked", nil), tema.TextoSM, ui.Normal, "text-muted", v)
	case vistaFallo:
		dentro = falloConReintento(h.p.tr, "versions.loadFailed", func() { h.elegir(h.elegida) }, v)
	default:
		if h.cambios.Encendido {
			dentro = cajaCambios(h.p.tr, h.cambiosDeLaElegida(), v)
			break
		}
		titulo := strings.TrimSpace(h.claro.titulo)
		if titulo == "" {
			titulo = t("note.untitled", nil)
		}
		texto := recortarVersion(strings.TrimSpace(htmltext.Text(h.claro.contenido)))
		if texto == "" {
			texto = t("conflict.empty", nil)
		}
		dentro = container.New(ui.Columna{Hueco: 2 * 0.25 * tema.Rem},
			ui.NuevoParrafo(titulo, tema.TextoBase, ui.SemiNegrita, "text", v),
			ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v))
	}
	caja := ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD)
	recuadro := ui.DentroDeCaja(caja, ui.MargenXY(tema.Espacio(3)+tema.Borde, tema.Espacio(3)+tema.Borde), dentro)
	if h.vista == vistaCerrada || h.vista == vistaFallo {
		return recuadro
	}
	piezas := []fyne.CanvasObject{h.cambios}
	if h.cambios.Encendido {
		piezas = append(piezas, ui.NuevoParrafo(t("versions.compareHint", nil), tema.TextoXS, ui.Normal, "text-subtle", v))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, append(piezas, recuadro)...)
}

// cambiosDeLaElegida la compara con la nota de ahora, que puede haber cambiado con el historial
// abierto.
func (h *historialNota) cambiosDeLaElegida() []lineaDif {
	n := h.n
	if x, ok := h.p.nota(n.ID); ok {
		n = x
	}
	return cambiosEntre(textoComparado{h.claro.titulo, h.claro.contenido}, textoComparado{n.Titulo, n.Contenido})
}

// falloConReintento es la frase en rojo de un diálogo y, debajo, el botón que lo vuelve a pedir.
func falloConReintento(tr *i18n.Translator, clave string, reintentar func(), v tema.Variante) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: tema.Espacio(2)},
		ui.NuevoParrafo(tr.T(clave, nil), tema.TextoSM, ui.Normal, "danger-text", v),
		container.New(ui.Fila{}, ui.NuevoBoton(tr.T("common.retry", nil), reintentar).Con(ui.Secundario, ui.TallaSM)))
}

// ruedaVersiones es `flex justify-center py-6` con la rueda de la suite.
func ruedaVersiones(v tema.Variante) fyne.CanvasObject {
	return container.New(&centrado{margen: 6 * 0.25 * tema.Rem}, ui.NuevaRueda(24, "text-muted", v))
}

// recortarVersion deja el texto en MaxVistaVersion runas, la última una elipsis.
func recortarVersion(s string) string {
	if utf8.RuneCountInString(s) <= MaxVistaVersion {
		return s
	}
	r := []rune(s)
	return string(r[:MaxVistaVersion-1]) + "…"
}

// columnasVersiones es `grid gap-3 sm:grid-cols-[minmax(0,14rem)_1fr]`: las fechas a
// la izquierda, 14rem como mucho, y la versión al lado. Donde no caben las dos con la
// vista al menos tan ancha como la lista, una debajo de otra, como la web en estrecho.
type columnasVersiones struct{}

var _ fyne.Layout = columnasVersiones{}

// partir dice el ancho de la lista y si van lado a lado.
func (columnasVersiones) partir(ancho float32) (lista float32, lado bool) {
	if ancho < 2*AnchoListaVersiones+HuecoVersiones {
		return ancho, false
	}
	return AnchoListaVersiones, true
}

// MinSize, sin ancho que repartir, es la de las dos apiladas.
func (columnasVersiones) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var s fyne.Size
	for i, o := range objs {
		m := o.MinSize()
		if i > 0 {
			s.Height += HuecoVersiones
		}
		s.Width, s.Height = max(s.Width, m.Width), s.Height+m.Height
	}
	return s
}

func (c columnasVersiones) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	if len(objs) != 2 {
		return c.MinSize(objs).Height
	}
	lista, lado := c.partir(ancho)
	if lado {
		return max(ui.AltoA(objs[0], lista), ui.AltoA(objs[1], ancho-lista-HuecoVersiones))
	}
	return ui.AltoA(objs[0], ancho) + HuecoVersiones + ui.AltoA(objs[1], ancho)
}

func (c columnasVersiones) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) != 2 {
		return
	}
	lista, lado := c.partir(t.Width)
	if lado {
		resto := t.Width - lista - HuecoVersiones
		objs[0].Move(fyne.NewPos(0, 0))
		objs[0].Resize(fyne.NewSize(lista, ui.AltoA(objs[0], lista)))
		objs[1].Move(fyne.NewPos(lista+HuecoVersiones, 0))
		objs[1].Resize(fyne.NewSize(resto, ui.AltoA(objs[1], resto)))
		return
	}
	alto := ui.AltoA(objs[0], t.Width)
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(t.Width, alto))
	objs[1].Move(fyne.NewPos(0, alto+HuecoVersiones))
	objs[1].Resize(fyne.NewSize(t.Width, ui.AltoA(objs[1], t.Width)))
}
