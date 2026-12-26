// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"reflect"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// propiedadesDeLaNorma son las que tiene cualquier documento: su rótulo, dónde las dice y en
// qué campo del cambio van.
var propiedadesDeLaNorma = []struct {
	rotulo string
	dice   func(*Huella) string
	va     func(*motor.Metadatos) **string
}{
	{"pdf.meta.field.title", func(h *Huella) string { return h.Titulo }, func(m *motor.Metadatos) **string { return &m.Titulo }},
	{"pdf.meta.field.author", func(h *Huella) string { return h.Autor }, func(m *motor.Metadatos) **string { return &m.Autor }},
	{"pdf.meta.field.subject", func(h *Huella) string { return h.Asunto }, func(m *motor.Metadatos) **string { return &m.Asunto }},
	{"pdf.meta.field.keywords", func(h *Huella) string { return h.Palabras }, func(m *motor.Metadatos) **string { return &m.Palabras }},
}

// formularioDePropiedades es «Corregir las propiedades»: las de la norma y las que alguien le
// puso con su nombre. En una acción, lo vacío no se toca: es para documentos que no se están
// viendo. Es `PropiedadesDelDocumento.tsx` de la web.
type formularioDePropiedades struct {
	a *dialogoAbierto
	// deLaNorma, en el orden de propiedadesDeLaNorma.
	deLaNorma []*ui.Entrada
	// decian y antes son lo que dice el documento; en una acción, que no lo está viendo, nada.
	decian []string
	antes  []motor.Propiedad
	filas  []*filaDePropiedad
	anadir *Accion
}

type filaDePropiedad struct {
	dice          motor.Propiedad
	nombre, valor *ui.Entrada
	quitar        *ui.BotonIcono
}

func (f *formularioDePropiedades) vista(ancho float32) fyne.CanvasObject {
	a := f.a
	if f.anadir == nil {
		f.montar()
	}
	campos := make([]fyne.CanvasObject, 0, len(propiedadesDeLaNorma)+4)
	campos = append(campos, ui.NuevoRotulo(a.t("pdf.meta.editTitle"), tema.TextoXS, ui.Normal, "text-muted"))
	for i, e := range f.deLaNorma {
		e.Ancho = ancho
		campos = append(campos, container.New(ui.Columna{Hueco: tema.Espacio(0.5)},
			ui.NuevoRotulo(a.t(propiedadesDeLaNorma[i].rotulo), tema.Texto2XS, ui.Normal, "text-muted"), e))
	}
	hueco := tema.Espacio(1)
	propias := make([]fyne.CanvasObject, 0, len(f.filas)+1)
	for _, x := range f.filas {
		libre := ancho - x.quitar.Lado - 2*hueco
		x.nombre.Ancho = libre * 2 / 5
		x.valor.Ancho = libre - x.nombre.Ancho
		propias = append(propias, container.New(aLosLados{}, container.New(ui.Fila{Hueco: hueco}, x.nombre, x.valor), x.quitar))
	}
	propias = append(propias, container.New(alPrincipio{}, f.anadir))
	guardar := botonPanel(a.t("pdf.meta.save"), tema.TextoXS, tema.Espacio(1.5), f.guardar)
	guardar.Inerte = a.p.Trabajando
	vacio := "pdf.meta.emptyClears"
	if a.paso != nil {
		vacio = "pdf.actions.emptyKeeps"
	}
	campos = append(campos, container.New(ui.Columna{Hueco: tema.Espacio(0.5)},
		ui.NuevoRotulo(a.t("pdf.meta.custom"), tema.Texto2XS, ui.Normal, "text-muted"), container.New(ui.Columna{Hueco: hueco}, propias...)), notaDialogo(a.t(vacio), ancho), container.New(alPrincipio{}, guardar))
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, campos...)
}

func (f *formularioDePropiedades) montar() {
	a := f.a
	dicen, propias := make([]string, len(propiedadesDeLaNorma)), []motor.Propiedad(nil)
	f.decian = make([]string, len(dicen))
	switch {
	case a.paso == nil:
		for i, c := range propiedadesDeLaNorma {
			dicen[i] = c.dice(&a.p.Contenido.Huella)
			f.decian[i] = enUnaLinea(dicen[i])
		}
		propias = a.p.Contenido.Huella.Propias
		f.antes = propias
	case a.paso.Datos != nil:
		for i, c := range propiedadesDeLaNorma {
			if v := *c.va(a.paso.Datos); v != nil {
				dicen[i] = *v
			}
		}
		propias = a.paso.Datos.Propias
	}
	for _, dice := range dicen {
		f.deLaNorma = append(f.deLaNorma, f.campo("", dice))
	}
	for _, p := range propias {
		f.filas = append(f.filas, f.fila(p))
	}
	f.anadir = NuevaAccion(a.t("pdf.meta.custom.add"), func() {
		x := f.fila(motor.Propiedad{})
		f.filas = append(f.filas, x)
		f.seguirEn(x.nombre)
	})
	b := f.anadir
	b.Escalon, b.Peso, b.PX, b.PY, b.Alto = tema.TextoXS, ui.Normal, 0, 0, ui.SueloTactil(ui.LadoIconoSM)
	b.Tinta, b.TintaEncima, b.FondoEncima = "text-muted", "text", ""
	b.Icono, b.TamIcono, b.Hueco = iconos.Mas, 12, tema.Espacio(1)
}

func (f *formularioDePropiedades) fila(p motor.Propiedad) *filaDePropiedad {
	a := f.a
	x := &filaDePropiedad{dice: p, nombre: f.campo(a.t("pdf.meta.custom.name"), p.Nombre), valor: f.campo(a.t("pdf.meta.custom.value"), p.Valor)}
	x.quitar = ui.NuevoBotonIcono(iconos.Cerrar, "", func() {
		f.filas = slices.DeleteFunc(f.filas, func(o *filaDePropiedad) bool { return o == x })
		f.seguirEn(f.anadir)
	})
	x.quitar.Lado, x.quitar.TamIcono = ui.SueloTactil(ui.LadoIconoSM), 14
	// El valor y el aspa se anuncian con el nombre de su propiedad.
	nombrar := func(nombre string) {
		x.valor.Rotulo = strings.TrimSpace(nombre)
		x.quitar.Rotulo = a.p.tv("pdf.meta.custom.remove", i18n.Vars{"v": x.valor.Rotulo})
	}
	nombrar(p.Nombre)
	x.nombre.AlCambiar(nombrar)
	return x
}

// campo es uno de una línea. Es un `<form>` aparte dentro del diálogo: Intro guarda las
// propiedades, no protege el documento.
func (f *formularioDePropiedades) campo(marca, dice string) *ui.Entrada {
	e := nuevoCampoPanel(marca, tema.Espacio(1), tema.RadioMD, 0)
	e.PonerTexto(enUnaLinea(dice))
	conIntro(e, func() {
		if !f.a.p.Trabajando {
			f.guardar()
		}
	})
	return e
}

// seguirEn: lo pulsado ya no está, o ha puesto otro delante; se sigue ahí.
func (f *formularioDePropiedades) seguirEn(x fyne.Focusable) {
	f.a.rehacer()
	if c := fyne.CurrentApp().Driver().CanvasForObject(f.a.cuerpo); c != nil {
		c.Focus(x)
	}
}

// cambio son las propiedades que ya no dicen lo mismo: una vacía se borra o, en una acción, se
// queda como esté.
func (f *formularioDePropiedades) cambio() api.PDFCambio {
	var m motor.Metadatos
	for i, e := range f.deLaNorma {
		if e.Texto() != f.decian[i] {
			*propiedadesDeLaNorma[i].va(&m) = new(e.Texto())
		}
	}
	filas := make([]motor.Propiedad, len(f.filas))
	for i, x := range f.filas {
		filas[i] = motor.Propiedad{Nombre: x.nombre.Texto(), Valor: x.valor.Texto()}
		if filas[i].Valor == enUnaLinea(x.dice.Valor) {
			filas[i].Valor = x.dice.Valor
		}
	}
	m.Propias = cambiosDePropias(f.antes, filas)
	return api.PDFCambio{Op: "metadatos", Datos: m}
}

// guardar sobrescribe (no deja copia) y lo dice con su frase. Sin nada que cambiar no se toca
// el documento.
func (f *formularioDePropiedades) guardar() {
	c := f.cambio()
	if f.a.paso == nil && reflect.ValueOf(c.Datos).IsZero() {
		f.a.cerrar()
		return
	}
	f.a.aplicarCon(c, f.a.t("pdf.meta.saved"))
}

// cambiosDePropias son las que hay que mandar: las que dicen otra cosa y, vacías, las que ya no
// están. Dos con el mismo nombre van las dos, para que el motor diga que no puede ser en vez
// de quedarse con una. Es `propiedades.ts` de la web.
func cambiosDePropias(antes, filas []motor.Propiedad) []motor.Propiedad {
	decia := make(map[string]string, len(antes))
	for _, p := range antes {
		decia[p.Nombre] = p.Valor
	}
	escritas, veces := make([]motor.Propiedad, 0, len(filas)), map[string]int{}
	for _, p := range filas {
		// Uno que ya estaba se deja como es: quitarle los espacios sería ponerle otro nombre.
		if _, estaba := decia[p.Nombre]; !estaba {
			p.Nombre = strings.TrimSpace(p.Nombre)
		}
		if p.Nombre != "" || strings.TrimSpace(p.Valor) != "" {
			escritas = append(escritas, p)
			veces[p.Nombre]++
		}
	}
	var van []motor.Propiedad
	for _, p := range antes {
		if veces[p.Nombre] == 0 {
			van = append(van, motor.Propiedad{Nombre: p.Nombre})
		}
	}
	for _, p := range escritas {
		if veces[p.Nombre] > 1 || p.Valor != decia[p.Nombre] {
			van = append(van, p)
		}
	}
	return van
}

// enUnaLinea es como se enseña en un campo, que solo tiene una.
func enUnaLinea(valor string) string {
	return strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(valor)
}
