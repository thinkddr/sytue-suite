// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// anchoPanelProteger es el `w-64` de los dos paneles de protección.
var anchoPanelProteger = tema.Espacio(64)

// formProteger es lo que se va marcando en «Proteger hoja» antes de pulsarlo.
type formProteger struct {
	clave                 string
	sinSeleccion, formato bool
	permisos              Proteccion
	// concesiones son los rangos ya permitidos; ref, correo y fallo, lo que hay en su formulario.
	concesiones        []concesionRango
	ref, correo, fallo string
	buscando           bool
	// em es el panel que lo enseña: cada cambio lo rehace.
	em *ui.Emergente
}

// concesionRango es `ConcesionRango`: este rango, esta persona.
type concesionRango struct{ ref, sub, correo string }

// rangosDeConcesiones los junta por referencia, en su orden, como `doProtect`.
func rangosDeConcesiones(cs []concesionRango) []model.RangoEditable {
	out := make([]model.RangoEditable, 0, len(cs))
	for _, g := range cs {
		i := slices.IndexFunc(out, func(r model.RangoEditable) bool { return r.Ref == g.ref })
		if i < 0 {
			i = len(out)
			out = append(out, model.RangoEditable{Ref: g.ref})
		}
		if !slices.Contains(out[i].Users, g.sub) {
			out[i].Users = append(out[i].Users, g.sub)
		}
	}
	return out
}

// botonProtegerHoja es el escudo de `ProtectSheetMenu`, encendido con la hoja protegida.
func (lz *Lienzo) botonProtegerHoja(c *editor.Contexto) *editor.BotonCinta {
	var b *editor.BotonCinta
	b = editor.NuevoBotonCinta(iconos.EdEscudo, c.Traducir("data.protectSheet"), func() {
		lz.abrirProtegerHoja(c, b, &formProteger{})
	})
	b.Activo, b.Inerte = lz.Estado().Protegida, c.SoloLectura
	return b
}

// botonProtegerLibro es el libro de `ProtectWorkbookMenu`.
func (lz *Lienzo) botonProtegerLibro(c *editor.Contexto) *editor.BotonCinta {
	var b *editor.BotonCinta
	b = editor.NuevoBotonCinta(iconos.EdLibro, c.Traducir("data.protectBook"), func() { lz.abrirProtegerLibro(c, b) })
	b.Activo, b.Inerte = lz.Estado().ProtegidoLibro, c.SoloLectura
	return b
}

// abrirProtegerHoja es `ProtectSheetMenu`: ocultar la fórmula de la celda y, debajo,
// quitar la protección —con su contraseña, si la tiene— o ponerla con sus permisos.
func (lz *Lienzo) abrirProtegerHoja(c *editor.Contexto, disparador *editor.BotonCinta, f *formProteger) {
	var em *ui.Emergente
	// Cada cambio vuelve a abrir el panel con lo marcado (`g`). Desproteger tampoco
	// cierra: si la contraseña falla, el aviso lo dice y se reintenta; si acierta, el
	// panel pasa a ofrecer proteger.
	reabrir := func(g *formProteger) { em.Cerrar(); lz.abrirProtegerHoja(c, disparador, g) }
	st := lz.Estado()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	titulo := func(clave string) fyne.CanvasObject {
		return ui.NuevoParrafo(c.Traducir(clave), tema.TextoXS, ui.Medio, "text", v)
	}
	oculta := nuevaCasillaXS(c.Traducir("data.protect.hideFormula"), st.Estilo.Oculta, tema.Espacio(1.5), func(si bool) {
		b, _ := json.Marshal(map[string]bool{"hidden": si})
		c.Mandar(CmdEstilo, string(b))
		reabrir(f)
	})
	if st.Protegida {
		oculta.Inerte()
	}
	filas := []fyne.CanvasObject{oculta, container.New(bordeArriba{}, filetePanel(v), container.NewStack())}
	if st.Protegida {
		desproteger := func() {
			c.Mandar(CmdDesproteger, f.clave)
			reabrir(&formProteger{})
		}
		filas = append(filas, titulo("data.protect.sheetProtected"))
		if len(st.Rangos) > 0 {
			// `sytue-meta-dense`: el rótulo pequeño y apagado, como el de los campos.
			filas = append(filas, ui.NuevoParrafo(c.Traducir("data.protect.ranges")+": "+strings.Join(st.Rangos, ", "),
				tema.Texto2XS, ui.Normal, "text-subtle", v))
		}
		if st.ConClave {
			filas = append(filas, conEtiqueta(c.Traducir("data.password"), campoClave(f, desproteger)))
		}
		filas = append(filas, anchoEntero(botonPop(c.Traducir("data.protect.unprotectSheet"), false, desproteger)))
	} else {
		casilla := func(clave string, marcada bool, poner func(bool)) fyne.CanvasObject {
			return nuevaCasillaXS(c.Traducir(clave), marcada, tema.Espacio(1.5), func(si bool) { poner(si); reabrir(f) })
		}
		permisos := make([]fyne.CanvasObject, 0, len(Permisos))
		for _, p := range Permisos {
			campo := p.Campo(&f.permisos)
			permisos = append(permisos, casilla(p.Rotulo, *campo, func(si bool) { *campo = si }))
		}
		proteger := botonPop(c.Traducir("data.protectSheet"), false, func() {
			// El comando es el de la web (`{ password, selectCells, … }`): la contraseña
			// la aparta mandarProteccion y no entra en el modelo.
			p := map[string]any{"password": f.clave, "formatCells": f.formato, "selectCells": !f.sinSeleccion}
			for _, pm := range Permisos {
				p[pm.Clave] = *pm.Campo(&f.permisos)
			}
			if len(f.concesiones) > 0 {
				p["ranges"] = rangosDeConcesiones(f.concesiones)
			}
			b, _ := json.Marshal(p)
			c.Mandar(CmdProteger, string(b))
			em.Cerrar()
		})
		filas = append(filas, titulo("data.protectSheet"),
			conEtiqueta(c.Traducir("data.passwordOptional"), campoClave(f, nil)),
			casilla("data.perm.selectCells", !f.sinSeleccion, func(si bool) { f.sinSeleccion = !si }),
			casilla("data.perm.formatCells", f.formato, func(si bool) { f.formato = si }),
			titulo("data.validation.allowAlso"),
			recuadro(topeAlto(tema.Espacio(32), container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, permisos...))))
		filas = append(append(filas, lz.camposRangos(c, f, func() {
			f.em.Cerrar() // el de ahora: mientras se buscaba a la persona se ha podido rehacer
			lz.abrirProtegerHoja(c, disparador, f)
		})...), anchoEntero(proteger))
	}
	em = abrirEmergente(disparador, panel{ancho: anchoPanelProteger, hueco: tema.Espacio(1.5), filas: filas}.objeto())
	f.em = em
}

// camposRangos es `RangosEditablesCampo`: a quién se le deja escribir qué celdas aunque estén
// bloqueadas. La persona se pone por su correo y Sytue ID la traduce a su `sub`. Se definen al
// proteger; cambiarlos es desproteger y volver a proteger, como en Excel.
func (lz *Lienzo) camposRangos(c *editor.Contexto, f *formProteger, rehacer func()) []fyne.CanvasObject {
	if lz.PersonaPorCorreo == nil {
		return nil
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	filas := []fyne.CanvasObject{ui.NuevoParrafo(c.Traducir("data.protect.ranges"), tema.TextoXS, ui.Medio, "text", v)}
	for i, g := range f.concesiones {
		quien := g.ref + " · " + g.correo
		quitar := editor.NuevoBotonCinta(iconos.EdCerrar, c.Traducir("action.removeItem")+" "+quien, func() {
			f.concesiones = slices.Delete(slices.Clone(f.concesiones), i, i+1)
			rehacer()
		})
		filas = append(filas, container.New(fila{hueco: tema.Espacio(1)},
			ui.NuevoParrafo(quien, tema.TextoXS, ui.Normal, "text", v).Recortado(1), container.New(ladoFijo{ladoBotonRegla}, quitar)))
	}
	var permitir *editor.BotonPequeno
	apagado := func() bool {
		return f.buscando || strings.TrimSpace(f.ref) == "" || strings.TrimSpace(f.correo) == ""
	}
	alDia := func() {
		permitir.Inerte = apagado()
		permitir.Refresh()
	}
	anadir := func() {
		if apagado() {
			return
		}
		if _, ok := formula.ParseRangeRef(f.ref); !ok {
			f.fallo = "data.protect.rangeBad"
			rehacer()
			return
		}
		ref := strings.ReplaceAll(strings.ToUpper(strings.TrimSpace(f.ref)), "$", "")
		f.buscando = true
		alDia()
		lz.PersonaPorCorreo(strings.TrimSpace(f.correo), func(p api.Persona, ok bool) {
			f.buscando, f.fallo = false, ""
			if ok {
				f.concesiones = append(f.concesiones, concesionRango{ref: ref, sub: p.ID, correo: cmp.Or(p.Email, strings.TrimSpace(f.correo))})
				f.ref, f.correo = "", ""
			} else {
				f.fallo = "data.protect.rangeUnknown"
			}
			if f.em.Abierto() { // si se ha cerrado mientras se buscaba, no se vuelve a abrir
				rehacer()
			}
		})
	}
	permitir = botonPop(c.Traducir("data.protect.rangeAdd"), false, anadir)
	permitir.Inerte = apagado()
	rango := entradaPanel("B2:D10", f.ref, func(s string) { f.ref = s; alDia() }, anadir)
	rango.Rotulo, rango.Ancho = c.Traducir("data.protect.rangeRef"), tema.Espacio(16)
	correo := entradaPanel(c.Traducir("data.protect.rangePerson"), f.correo, func(s string) { f.correo = s; alDia() }, anadir)
	correo.Rotulo = c.Traducir("data.protect.rangePerson")
	filas = append(filas, container.New(fila{hueco: tema.Espacio(1), elastico: 1}, rango, correo), anchoEntero(permitir))
	if f.fallo != "" {
		filas = append(filas, ui.NuevoParrafo(c.Traducir(f.fallo), tema.TextoXS, ui.Normal, "danger-text", v))
	}
	return append(filas, meta(c.Traducir("data.protect.rangesHint"), v))
}

// abrirProtegerLibro es `ProtectWorkbookMenu`: proteger la estructura del libro, con
// contraseña opcional, o quitarle la protección.
func (lz *Lienzo) abrirProtegerLibro(c *editor.Contexto, disparador *editor.BotonCinta) {
	var em *ui.Emergente
	st := lz.Estado()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f := &formProteger{}
	texto := func(clave string, e tema.Escalon, p ui.Peso, token string) fyne.CanvasObject {
		return ui.NuevoParrafo(c.Traducir(clave), e, p, token, v)
	}
	var filas []fyne.CanvasObject
	if st.ProtegidoLibro {
		desproteger := func() {
			c.Mandar(CmdDesprotegerLibro, f.clave)
			em.Cerrar()
			if lz.Libro.ProteccionLibro() != nil {
				lz.abrirProtegerLibro(c, disparador) // la contraseña no era: se reintenta
			}
		}
		filas = append(filas, texto("data.protect.bookProtected", tema.TextoXS, ui.Medio, "text"),
			texto("data.protect.bookLocked", tema.Texto2XS, ui.Normal, "text-subtle"))
		if st.ConClaveLibro {
			filas = append(filas, conEtiqueta(c.Traducir("data.password"), campoClave(f, desproteger)))
		}
		filas = append(filas, anchoEntero(botonPop(c.Traducir("data.protect.unprotectBook"), false, desproteger)))
	} else {
		filas = append(filas, texto("data.protectBook", tema.TextoXS, ui.Medio, "text"),
			texto("data.protect.lockStructure", tema.Texto2XS, ui.Normal, "text-subtle"),
			conEtiqueta(c.Traducir("data.passwordOptional"), campoClave(f, nil)),
			anchoEntero(botonPop(c.Traducir("data.protectBook"), false, func() {
				b, _ := json.Marshal(map[string]string{"password": f.clave})
				c.Mandar(CmdProtegerLibro, string(b))
				em.Cerrar()
			})))
	}
	em = abrirEmergente(disparador, panel{ancho: anchoPanelProteger, hueco: tema.Espacio(1.5), filas: filas}.objeto())
}

// campoClave es el `<input type="password">` del panel; Intro hace `alIntro`, si hay.
func campoClave(f *formProteger, alIntro func()) *ui.Entrada {
	e := ui.NuevaEntrada("").ConPropia(campoPanel)
	e.Contrasena(true)
	e.PonerTexto(f.clave)
	e.AlCambiar(func(s string) { f.clave = s })
	if alIntro != nil {
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			alIntro()
			return true
		}
	}
	return e
}

// conEtiqueta es `<label class="block"><span class="sytue-meta-dense mb-0.5 block">`: el
// rótulo pequeño encima de su campo.
func conEtiqueta(rotulo string, o fyne.CanvasObject) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, ui.NuevoParrafo(rotulo, tema.Texto2XS, ui.Normal, "text-subtle", v), o)
}

// anchoEntero estira un botón a lo ancho del panel (`w-full`).
func anchoEntero(b fyne.CanvasObject) fyne.CanvasObject { return container.NewStack(b) }

// bloqueoPropio es la franja de la hoja protegida (`FranjaHojaProtegida.tsx`): el caso
// (a) de la franja de solo lectura. La protección es de quien edita, así que «Editar»
// la quita al momento, o pide antes la contraseña si la tiene; una contraseña que no es
// la rechaza el servidor al guardar, y `adoptarServidor` la devuelve y lo dice.
func (lz *Lienzo) bloqueoPropio(c *editor.Contexto) (string, func()) {
	st := lz.Estado()
	if !st.Protegida {
		return "", nil
	}
	return c.Traducir("readOnly.protectedSheet"), func() {
		if !st.ConClave {
			c.Mandar(CmdDesproteger, "")
			return
		}
		f := &formProteger{}
		var d *ui.Dialogo
		quitar := func() { d.Cerrar(); c.Mandar(CmdDesproteger, f.clave) }
		// Título «Editar», como la web (`usePrompt` con `titulo`): la frase entera de
		// «Esta hoja está protegida…» no es un título.
		d = ui.Confirmacion(c.Traducir("readOnly.edit"), c.Traducir("ui.cancel"), c.Traducir("readOnly.edit"), false,
			conEtiqueta(c.Traducir("readOnly.password"), campoClave(f, quitar)), nil, quitar)
		if lienzo := fyne.CurrentApp().Driver().CanvasForObject(lz.Objeto()); lienzo != nil {
			d.Mostrar(lienzo)
		}
	}
}
