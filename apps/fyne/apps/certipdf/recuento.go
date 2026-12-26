// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// «Recuento de palabras» del PDF: del documento o de unas páginas, y de lo que esté
// seleccionado al abrirlo. Es `RecuentoDePalabras.tsx`.

// esperaDelRecuento es lo que se espera a que se acabe de escribir qué páginas.
const esperaDelRecuento = 400 * time.Millisecond

type dialogoRecuento struct {
	dialogoDePaginas
	paginas *campoDePaginas
	texto   string // lo seleccionado
	cuenta  *struct{ Paginas, Seleccion *motor.Recuento }
	pedidas string // de qué páginas es la última cuenta pedida
	reloj   *time.Timer
}

func nuevoDialogoRecuento(a *dialogoAbierto) *dialogoRecuento {
	d := &dialogoRecuento{dialogoDePaginas: dialogoDePaginas{a: a}, texto: a.p.textoElegido()}
	d.paginas = nuevoCampoDePaginas(a.p.Contenido.Total, func() { d.alEscribir(); a.rehacer() })
	d.contar()
	return d
}

func (d *dialogoRecuento) alEscribir() {
	if d.reloj != nil {
		d.reloj.Stop()
	}
	if _, bien := d.paginas.cuantas(); !bien || d.paginas.texto() == d.pedidas {
		return
	}
	d.reloj = time.AfterFunc(esperaDelRecuento, func() {
		fyne.Do(func() {
			if d.a.abierto() {
				d.contar()
			}
		})
	})
}

func (d *dialogoRecuento) contar() {
	p, doc := d.a.p, d.a.p.doc
	d.pedidas = d.paginas.texto()
	pedidas := d.pedidas
	campos := d.paginas.en(map[string]string{"op": "contar", "texto": d.texto})
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var c struct{ Paginas, Seleccion *motor.Recuento }
		err := doc.Leer(ctx, "/pdf/edit", campos, &c)
		fyne.Do(func() {
			defer p.avisarRed()
			if !d.a.abierto() || d.pedidas != pedidas {
				return
			}
			d.a.fallo = ""
			if err != nil {
				d.a.fallo = p.mensajeDeError(err, "pdf.error.open")
			} else {
				d.cuenta = &c
			}
			d.a.rehacer()
		})
	}()
}

func (d *dialogoRecuento) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	a.pie, a.botonAplicar = container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
		ui.NuevoBoton(a.t("action.close"), a.cerrar).Con(ui.Secundario, ui.TallaMD)), nil
	partes := []fyne.CanvasObject{d.paginas.vista(a.p.tv, "", ancho)}
	switch {
	case d.cuenta != nil:
		partes = append(partes, d.tabla(ancho))
		c, loc := d.cuenta.Paginas, i18n.Locale(a.p.Idioma)
		if c.Repetidas > 0 {
			partes = append(partes, textoDeDialogo(a.p.tv("pdf.count.repeated", i18n.Vars{"n": i18n.FormatNumber(loc, float64(c.Repetidas))}), ancho))
		}
		if c.SinLeer > 0 {
			partes = append(partes, avisoDeColor(a.p.tv("pdf.outline.partial", i18n.Vars{"n": i18n.FormatNumber(loc, float64(c.Paginas-c.SinLeer))}), "warning-text", "warning-bg", ancho))
		}
	case a.fallo == "":
		partes = append(partes, textoDeDialogo(a.t("pdf.ai.working"), ancho))
	}
	return d.montar(partes...)
}

func (d *dialogoRecuento) tabla(ancho float32) fyne.CanvasObject {
	a, suyo, elegido := d.a, d.cuenta.Paginas, d.cuenta.Seleccion
	num := func(n int) string { return i18n.FormatNumber(i18n.Locale(a.p.Idioma), float64(n)) }
	filas := []struct {
		clave string
		de    func(*motor.Recuento) int
	}{
		{"wordcount.pages", func(r *motor.Recuento) int { return r.Paginas }},
		{"wordcount.words", func(r *motor.Recuento) int { return r.Palabras }},
		{"wordcount.characters", func(r *motor.Recuento) int { return r.Caracteres }},
		{"wordcount.charactersNoSpaces", func(r *motor.Recuento) int { return r.SinEspacios }},
		{"wordcount.lines", func(r *motor.Recuento) int { return r.Lineas }},
	}
	columnas := []ui.ColumnaTabla{{Clave: "dato"}}
	cifra := func(clave, rotulo string) {
		mide := ui.MedirVersal(rotulo, tema.TextoXS, ui.PesoCabeceraTabla) + 2*ui.MargenCelda + tema.Borde
		columnas = append(columnas, ui.ColumnaTabla{Clave: clave, Rotulo: rotulo, Alineacion: ui.Fin, Ancho: max(mide, editor.AnchoCifraRecuento)})
	}
	if elegido != nil {
		cifra("seleccion", a.t("wordcount.selection"))
	}
	rotulo := "wordcount.document"
	if suyo.Paginas < a.p.Contenido.Total {
		rotulo = "wordcount.pages"
	}
	cifra("paginas", a.t(rotulo))
	tabla := ui.NuevaTabla(columnas, func() int { return len(filas) }, func(i, col int) string {
		switch columnas[col].Clave {
		case "dato":
			return a.t(filas[i].clave)
		case "seleccion":
			if i == 0 { // lo seleccionado no son páginas
				return ""
			}
			return num(filas[i].de(elegido))
		}
		return num(filas[i].de(suyo))
	})
	alto := ui.AltoCabeceraTabla + float32(len(filas))*ui.AltoFilaTabla() + 2*tema.Borde
	return container.New(anchoFijo{ancho: ancho}, container.New(ui.AltoFijo(alto), tabla))
}

// textoElegido es el seleccionado, si sigue a la vista: lo que copia Ctrl+C.
func (p *Pantalla) textoElegido() string {
	if c := p.enColumna(); c != nil {
		return c.seleccionado()
	}
	for _, h := range p.hojas {
		if len(h.seleccion) > 0 {
			return p.copiable
		}
	}
	return ""
}
