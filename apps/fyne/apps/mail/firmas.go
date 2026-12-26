// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Las firmas (`SignatureModal.tsx` y `client/firmas.ts`)
//
// La de siempre va con la cuenta: su botón espera al servidor. Las de más se quedan en este
// dispositivo (`en_el_dispositivo.go`) y se guardan al momento, así que tienen el suyo.

const (
	// maxFirma es el `maxLength={2000}`: no llega a los 8 KiB que el servicio rechaza ni en
	// el peor UTF-8, así que el rechazo del servidor queda fuera de lo que se teclea.
	maxFirma = 2000
	// maxNombreFirma es el `maxLength={60}` de su nombre.
	maxNombreFirma = 60
	// anchoNombreFirma es el `max-w-72` de su nombre en el menú.
	anchoNombreFirma = 288
)

// ---- En el cuerpo del redactor ----

// bloquesDeFirma son los renglones que ConFirma añade al cuerpo por una firma, como los
// tiene el editor (`ParaEditar`: sin el `<br>` de un renglón vacío).
func bloquesDeFirma(firma string) []notes.Bloque {
	if strings.TrimSpace(firma) == "" {
		return nil
	}
	return notes.Leer(HTMLDeTexto(strings.TrimPrefix(ConFirma("", firma, false), "\n"))).ParaEditar().Bloques
}

func htmlDeBloques(bs []notes.Bloque) string {
	return (&notes.Documento{Bloques: bs}).ParaGuardar()
}

// cambiarFirma es el cuerpo con `nueva` en el sitio de `anterior`; false, no hay que
// tocarlo.
//
// `anterior` es la que se puso al abrir (nil, no se sabe: un borrador reabierto). Si la
// persona la ha retocado o borrado, cambiar de dirección «De» la deja como está; elegirla a
// mano la añade al final, que es lo que se ha pedido.
func cambiarFirma(cuerpo []notes.Bloque, anterior *string, nueva string, elegida bool) (string, bool) {
	sitio, largo := -1, 0
	if anterior != nil {
		vieja := bloquesDeFirma(*anterior)
		sitio, largo = len(cuerpo), len(vieja)
		if largo > 0 {
			como := htmlDeBloques(vieja)
			for sitio -= largo; sitio >= 0 && htmlDeBloques(cuerpo[sitio:sitio+largo]) != como; {
				sitio--
			}
			sitio = max(sitio, -1) // una firma más larga que el cuerpo
		}
	}
	if sitio < 0 {
		if !elegida {
			return "", false
		}
		sitio, largo = len(cuerpo), 0
	}
	return htmlDeBloques(slices.Concat(cuerpo[:sitio], bloquesDeFirma(nueva), cuerpo[sitio+largo:])), true
}

// PonerFirma cambia la firma del cuerpo por `nueva`. `elegida`, desde su menú: entonces
// entra aunque no se encuentre la de antes.
func (r *Redactor) PonerFirma(nueva string, elegida bool) {
	if !elegida && r.firma != nil && *r.firma == nueva {
		return
	}
	html, cambia := cambiarFirma(r.rico.Documento().Bloques, r.firma, nueva, elegida)
	if !cambia {
		return
	}
	r.firma = &nueva
	r.cambiarCuerpo(html)
}

// firmaAlAbrir es la firma que lleva puesta un borrador que se abre, o nil si no se sabe:
// uno reabierto puede llevar cualquiera.
func (b *Buzon) firmaAlAbrir(br Borrador) *string {
	firma := b.firmaDe(br.De)
	switch {
	case strings.TrimSpace(firma) != "" && strings.HasSuffix(br.Cuerpo, ConFirma("", firma, false)):
		return &firma
	case strings.TrimSpace(firma) == "" && br.ID == "" && br.Copia == "" && !strings.Contains(br.Cuerpo, "\n-- \n"):
		return new(string)
	}
	return nil
}

// menuFirmas elige la firma de este correo. Sin firmas de más no hay menú: la de siempre ya
// va puesta.
func (b *Buzon) menuFirmas(rd *redaccion) *ui.Menu {
	t := b.P.T
	entrada := func(rotulo, firma string) *ui.ElementoMenu {
		return ui.NuevoElementoMenu(rotulo, iconos.Ninguno, func() { rd.r.PonerFirma(firma, true) })
	}
	var elementos []fyne.CanvasObject
	if strings.TrimSpace(b.firma) != "" {
		elementos = append(elementos, entrada(t.T("compose.signatureDefault", nil), b.firma))
	}
	for _, f := range b.firmasExtra() {
		e := entrada(f.Nombre, f.Texto)
		// El menú no parte ni recorta: un nombre de 60 letras se salía del teléfono.
		corto := canvas.NewText("", color.Transparent)
		ui.Truncar(corto, f.Nombre, tema.TextoSM, ui.Normal, anchoNombreFirma)
		e.Texto, e.Rotulo = corto.Text, f.Nombre
		elementos = append(elementos, e)
	}
	m := ui.NuevoMenu(append(elementos, entrada(t.T("compose.signatureNone", nil), ""))...)
	m.Rotulo, m.AlInicio, m.Arriba = t.T("signature.title", nil), true, true
	return m
}

// ---- El diálogo ----

// conFirma es la lista con `f` puesta: en su sitio si ya estaba, al final si es nueva. Una
// dirección, una firma: la nueva se la quita a la que la tuviera.
func conFirma(firmas []FirmaExtra, f FirmaExtra) []FirmaExtra {
	f.Nombre, f.Texto = strings.TrimSpace(f.Nombre), strings.TrimRight(f.Texto, " \t\r\n")
	out, puesta := slices.Clone(firmas), false
	for i, o := range out {
		switch {
		case o.ID == f.ID:
			out[i], puesta = f, true
		case f.De != "" && o.De == f.De:
			out[i].De = ""
		}
	}
	if !puesta {
		out = append(out, f)
	}
	return out
}

type dialogoFirmas struct {
	b     *Buzon
	d     *ui.Dialogo
	ancho float32
	// mas es la sección de las firmas de este dispositivo: su lista, o la que se escribe.
	mas      *fyne.Container
	guardar  *ui.Boton
	editando *FirmaExtra
	// Los campos de la que se escribe.
	nombre *ui.Entrada
	texto  *ui.AreaTexto
}

// editarFirma abre «Firma». El diálogo solo se cierra cuando el servidor confirma la de
// siempre, y mientras tanto el botón carga.
func (b *Buzon) editarFirma() *dialogoFirmas {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return nil
	}
	t := b.P.T
	g := &dialogoFirmas{b: b, ancho: AnchoCuerpoDialogo(ui.DialogoMD, lienzo.Size().Width), mas: container.New(ui.Columna{Hueco: tema.Espacio(2)})}
	area := ui.NuevaAreaTexto(t.T("signature.placeholder", nil))
	area.Filas, area.Ancho = 5, g.ancho
	area.PonerTexto(b.firma)
	area.AlCambiar(func(s string) {
		if corto, sobra := hastaRunas(s, maxFirma); sobra {
			area.PonerTexto(corto)
		}
	})
	grupo := ui.GrupoCampo(t.T("signature.title", nil), false, area, t.T("signature.help", nil), "")
	cancelar := ui.NuevoBoton(t.T("common.cancel", nil), func() { g.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	g.guardar = ui.NuevoBoton(t.T("common.save", nil), func() {
		valor := area.Texto()
		g.guardar.Cargando, cancelar.Inerte = true, true
		g.guardar.Refresh()
		cancelar.Refresh()
		pedir(b, func(ctx context.Context) (struct{}, error) {
			return struct{}{}, b.S.SetSignature(ctx, valor)
		}, func(_ struct{}, err error) {
			g.guardar.Cargando, cancelar.Inerte = false, false
			g.guardar.Refresh()
			cancelar.Refresh()
			if err != nil {
				b.avisar(ui.AvisoPeligro, "error.signature", nil)
				return
			}
			b.firma = valor
			g.d.Cerrar()
			b.leerEstadoAjustes()
		})
	}).Con(ui.Primario, ui.TallaMD)
	g.d = ui.NuevoDialogo(t.T("signature.title", nil), container.New(ui.Columna{Hueco: tema.Espacio(5)}, grupo, g.mas)).
		Con(ui.DialogoMD, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, g.guardar))
	g.d.RotuloCerrar = t.T("ui.close", nil)
	g.d.Foco = area
	g.pintar()
	g.d.Mostrar(lienzo)
	return g
}

// hastaRunas corta un texto a n letras; dice si sobraban.
func hastaRunas(s string, n int) (string, bool) {
	if r := []rune(s); len(r) > n {
		return string(r[:n]), true
	}
	return s, false
}

func (g *dialogoFirmas) pintar() {
	t := g.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	objs := []fyne.CanvasObject{
		ui.NuevoRotulo(t.T("signature.moreTitle", nil), tema.TextoSM, ui.SemiNegrita, "text"),
		ui.NuevoParrafo(t.T("signature.moreHint", nil), tema.TextoSM, ui.Normal, "text-subtle", v).A(g.ancho),
	}
	if g.editando != nil {
		objs = append(objs, g.editor(v))
	} else {
		firmas := g.b.firmasExtra()
		if len(firmas) > 0 {
			filas := make([]fyne.CanvasObject, len(firmas))
			for i, f := range firmas {
				filas[i] = g.fila(f, v)
			}
			objs = append(objs, enCajaConFiletes(filas))
		}
		if len(firmas) < TopeFirmas {
			nueva := ui.NuevoBoton(t.T("signature.add", nil), func() { g.escribir(FirmaExtra{ID: uuid.NewString()}) }).
				Con(ui.Secundario, ui.TallaSM)
			nueva.Icono = iconos.Mas
			objs = append(objs, container.New(ui.Fila{}, nueva))
		}
	}
	g.mas.Objects = objs
	g.mas.Refresh()
	// Con una firma de más a medias, el botón del pie la perdería sin decirlo.
	g.guardar.Inerte = g.editando != nil
	g.guardar.Refresh()
	g.d.Recolocar()
}

// fila es una firma: su nombre, la dirección con la que entra sola, y editarla o quitarla.
func (g *dialogoFirmas) fila(f FirmaExtra, v tema.Variante) fyne.CanvasObject {
	t := g.b.P.T
	texto := container.New(ui.Columna{}, textoRecortado(f.Nombre, tema.TextoSM, ui.Medio, "text", v))
	if f.De != "" {
		texto.Add(textoRecortado(f.De, tema.TextoXS, ui.Normal, "text-subtle", v))
	}
	editar := ui.NuevoBoton(t.T("settings.edit", nil), func() { g.escribir(f) }).Con(ui.Fantasma, ui.TallaSM)
	editar.Rotulo = t.T("signature.editNamed", i18n.Vars{"name": f.Nombre})
	quitar := botonQuitar(t.T("signature.removeNamed", i18n.Vars{"name": f.Nombre}), func() {
		g.poner(slices.DeleteFunc(g.b.firmasExtra(), func(o FirmaExtra) bool { return o.ID == f.ID }))
	})
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(1.5), Arr: tema.Espacio(1.5), Abj: tema.Espacio(1.5)},
		container.New(extremos{centro: true}, texto, container.New(ui.Fila{Hueco: tema.Espacio(1)}, editar, quitar)))
}

func (g *dialogoFirmas) poner(firmas []FirmaExtra) {
	g.editando = nil
	g.b.guardarAqui(ClaveFirmas, firmas)
	g.pintar()
}

// escribir abre la firma en sus campos, con el foco en el nombre.
func (g *dialogoFirmas) escribir(f FirmaExtra) {
	g.editando = &f
	g.pintar()
	if c := fyne.CurrentApp().Driver().CanvasForObject(g.nombre); c != nil {
		c.Focus(g.nombre)
	}
}

// editor es `EditorDeFirma`: nombre, texto y la dirección «De» con la que entra sola.
func (g *dialogoFirmas) editor(v tema.Variante) fyne.CanvasObject {
	t, f := g.b.P.T, g.editando
	margen := tema.Espacio(3)
	ancho := g.ancho - 2*(margen+tema.Borde)
	var guardar *ui.Boton
	vale := func() {
		guardar.Inerte = strings.TrimSpace(f.Nombre) == "" || strings.TrimSpace(f.Texto) == ""
		guardar.Refresh()
	}
	cancelar := ui.NuevoBoton(t.T("common.cancel", nil), func() { g.editando = nil; g.pintar() }).Con(ui.Fantasma, ui.TallaSM)
	guardar = ui.NuevoBoton(t.T("signature.saveOne", nil), func() { g.poner(conFirma(g.b.firmasExtra(), *f)) }).Con(ui.Primario, ui.TallaSM)

	g.nombre = ui.NuevaEntrada("")
	g.nombre.Ancho = ancho
	g.nombre.PonerTexto(f.Nombre)
	g.nombre.AlCambiar(func(s string) {
		if corto, sobra := hastaRunas(s, maxNombreFirma); sobra {
			g.nombre.PonerTexto(corto)
			return
		}
		f.Nombre = s
		vale()
	})
	g.texto = ui.NuevaAreaTexto("")
	g.texto.Filas, g.texto.Ancho = 4, ancho
	g.texto.PonerTexto(f.Texto)
	g.texto.AlCambiar(func(s string) {
		if corto, sobra := hastaRunas(s, maxFirma); sobra {
			g.texto.PonerTexto(corto)
			return
		}
		f.Texto = s
		vale()
	})
	// La que ya tuviera, aunque esa dirección hoy no esté (un alias quitado): no se pierde
	// solo por abrir la firma.
	direcciones := []string{""}
	for _, d := range append(g.b.opcionesDe(), f.De) {
		if d = strings.ToLower(d); !slices.Contains(direcciones, d) {
			direcciones = append(direcciones, d)
		}
	}
	rotulos := slices.Clone(direcciones)
	rotulos[0] = t.T("signature.noAddress", nil)
	de := ui.NuevoSelector(rotulos, func(i int) { f.De = direcciones[i] })
	de.Elegida, de.Ancho = max(slices.Index(direcciones, f.De), 0), ancho
	vale()

	caja := ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border", v), tema.RadioMD)
	campos := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		ui.GrupoCampo(t.T("signature.name", nil), false, g.nombre, "", ""),
		ui.GrupoCampo(t.T("signature.text", nil), false, g.texto, "", ""),
		ui.GrupoCampo(t.T("signature.forAddress", nil), false, de, "", ""),
		container.New(extremos{centro: true}, container.New(ui.Fila{}), container.New(ui.Fila{Hueco: tema.Espacio(2)}, cancelar, guardar)))
	return ui.DentroDeCaja(caja, ui.MargenXY(tema.Borde+margen, tema.Borde+margen), campos)
}
