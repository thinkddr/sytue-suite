// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
El panel «Repasar el texto reconocido»: de una palabra de la que el OCR no se fía a la siguiente,
con el trozo de la página donde está y un campo para decir lo que pone (`PanelDeRepaso.tsx`).
Aquí está lo que se dice de cada una y cómo se guarda; lo que se ve, en repasovista.go.
*/

const opCorregirTexto = "corregir-texto"

// respiroDeRepaso es lo que se espera a guardar lo dicho. Se guarda junto: guardar es volver a
// subir el escaneo entero, y deja una versión.
var respiroDeRepaso = 8 * time.Second

const (
	// Lo que admite el motor: cuántas de una vez, y lo larga que es una.
	correccionesDeUnaVez = 5000
	letrasDePalabra      = 200
)

// palabraDudosa es una de las que hay que mirar.
type palabraDudosa struct {
	pagina, n int // desde 0; n cambia al quitar otra de su página
	texto     string
	rect      Rect
	// dicho es lo que pone de verdad, o nada si no es texto; nil, sin mirar.
	dicho    *string
	guardada bool
}

func (w *palabraDudosa) porGuardar() bool { return w.dicho != nil && !w.guardada }

// dice es lo que se enseña de ella: nada, si no es texto.
func (w *palabraDudosa) dice() string { return valorDe(w.dicho, w.texto) }

// decir es lo que pone. Repetirlo no la vuelve a guardar.
func (w *palabraDudosa) decir(texto string) {
	if !w.guardada || texto != w.texto {
		w.dicho, w.guardada = &texto, false
	}
}

func correcciones(lista []*palabraDudosa) []motor.CorreccionDeOCR {
	var out []motor.CorreccionDeOCR
	for _, w := range lista {
		if w.porGuardar() && len(out) < correccionesDeUnaVez {
			out = append(out, motor.CorreccionDeOCR{Pagina: w.pagina, N: w.n, Era: w.texto, Texto: *w.dicho})
		}
	}
	return out
}

// yaCorregidas es la lista con `hechas` en el documento. Lo que se ha dicho mientras se guardaba
// sigue por guardar; las quitadas ya no están, y las de detrás en su página corren un puesto.
func yaCorregidas(lista []*palabraDudosa, hechas []motor.CorreccionDeOCR) []*palabraDudosa {
	var out []*palabraDudosa
	for _, w := range lista {
		antes, k := 0, -1
		for i, x := range hechas {
			switch {
			case x.Pagina != w.pagina:
			case x.N == w.n:
				k = i
			case x.N < w.n && x.Texto == "":
				antes++
			}
		}
		if k >= 0 {
			if hechas[k].Texto == "" {
				continue
			}
			w.texto = hechas[k].Texto
			if w.dicho == nil {
				w.dicho = &hechas[k].Texto // se descartó cuando ya iba de camino
			}
			w.guardada = *w.dicho == w.texto
		}
		w.n -= antes
		out = append(out, w)
	}
	return out
}

// releidas es otra lectura del documento, con lo que se había dicho y no se ha guardado.
func releidas(antes, ahora []*palabraDudosa) []*palabraDudosa {
	for _, w := range ahora {
		if k := slices.IndexFunc(antes, func(x *palabraDudosa) bool { return x.porGuardar() && x.texto == w.texto && x.enElSitioDe(w) }); k >= 0 {
			w.dicho = antes[k].dicho
		}
	}
	return ahora
}

func (w *palabraDudosa) enElSitioDe(x *palabraDudosa) bool {
	return w.pagina == x.pagina && w.rect == x.rect
}

// sinMirarDesde es la primera sin mirar desde esa, dando la vuelta al llegar al final.
func sinMirarDesde(lista []*palabraDudosa, desde int) *palabraDudosa {
	for i := range lista {
		if w := lista[(max(desde, 0)+i)%len(lista)]; w.dicho == nil {
			return w
		}
	}
	return nil
}

// alrededorDe es lo que se enseña de la página: la palabra en medio y lo que tiene al lado.
func alrededorDe(pag Pagina, r Rect, forma float64) (palabra, zona CajaSVG) {
	palabra = RectEnSVG(pag, r)
	zona.Ancho = max(1.3*palabra.Ancho, 10*palabra.Alto, 3*palabra.Alto*forma)
	zona.Alto = zona.Ancho / forma
	dentro := func(centro, mide, total float64) float64 {
		if mide >= total {
			return (total - mide) / 2
		}
		return min(max(centro-mide/2, 0), total-mide)
	}
	zona.X = dentro(palabra.X+palabra.Ancho/2, zona.Ancho, pag.Ancho)
	zona.Y = dentro(palabra.Y+palabra.Alto/2, zona.Alto, pag.Alto)
	return palabra, zona
}

type panelRepaso struct {
	l *PanelLateral
	// de es el documento leído, y siguiente, la página por la que seguir, o -1.
	de        *Contenido
	siguiente int
	leyendo   bool
	vez       int // lo que se pidió antes ya no vale
	fallo     string

	lista []*palabraDudosa
	// elegida es la que se mira; nil, si no queda.
	elegida *palabraDudosa
	// escrito es lo que hay en el campo sin haberlo dicho.
	escrito *string

	// guardando es un cambio en vuelo; esperando, que falta leer lo que dejó, y cola, quien
	// espera a que se guarde lo que se ha dicho entretanto.
	guardando, esperando bool
	cola                 []func(bool)
	reloj                *time.Timer

	mandos mandos
	cuerpo *fyne.Container
	dibujo dibujoDeRepaso
	// empezado: ya se ha puesto el teclado en el campo.
	empezado bool
}

// abrirRepaso enseña el panel, que hasta que se pide no está.
func (p *Pantalla) abrirRepaso() {
	if p.panel == nil || p.Contenido == nil {
		return
	}
	if p.panel.repasoP == nil {
		p.panel.repasoP = &panelRepaso{l: p.panel, siguiente: -1}
	}
	p.abrirPanel(PanelRepaso)
}

// contarDudosas dice en el aviso cuántas palabras hay que repasar en la copia que se acaba de
// reconocer.
func (p *Pantalla) contarDudosas(doc *Documento, r api.PDFAplicado) {
	if r.Cabecera.Get("X-Sytue-Ocr-Paginas") == "" {
		return
	}
	copia := p.Copia
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		_, clave := doc.paraElMotor()
		var leido motor.RepasoDeOCR
		l, err := doc.pdf.Motor(ctx, "/pdf/ocr", map[string]string{"op": "repasar", "clave": clave}, nil, api.PDFFichero{Nombre: r.Fichero.Name, Datos: r.Datos})
		if err == nil {
			err = json.Unmarshal(l.Datos, &leido)
		}
		n := 0
		for _, x := range leido.Paginas {
			n += len(x.Palabras)
		}
		fyne.Do(func() {
			defer p.avisarRed()
			if err != nil || n == 0 || p.doc != doc || p.Copia != copia {
				return
			}
			p.dudosas.en, p.dudosas.cuantas = copia, strconv.Itoa(n)
			if leido.Siguiente >= 0 {
				p.dudosas.cuantas += "+"
			}
			p.Recomponer()
		})
	}()
}

func (l *PanelLateral) repaso() fyne.CanvasObject {
	r := l.repasoP
	if r == nil {
		return container.NewWithoutLayout()
	}
	if r.de != l.c && !r.esperando {
		r.leer(0)
	}
	return r.vista()
}

// alCambiarDocumento: si lo ha dejado así lo que se acaba de guardar, no hay que releerlo.
func (r *panelRepaso) alCambiarDocumento() {
	if r == nil {
		return
	}
	if r.esperando {
		r.esperando, r.de = false, r.l.c
	}
	r.seguir()
}

// leer pide las dudosas de todo el documento, o las que no cupieron, de esa página en adelante.
func (r *panelRepaso) leer(desde int) {
	p, c := r.l.pant, r.l.c
	if p == nil || p.doc == nil {
		return
	}
	r.vez++
	r.de, r.leyendo, r.fallo = c, true, ""
	doc, vez, campos := p.doc, r.vez, map[string]string{"op": "repasar"}
	if desde > 0 {
		campos["paginas"] = fmt.Sprintf("%d-%d", desde+1, c.Total)
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var leido motor.RepasoDeOCR
		err := doc.Leer(ctx, "/pdf/ocr", campos, &leido)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc || r.vez != vez {
				return
			}
			r.leyendo = false
			if err != nil {
				r.fallo = p.mensajeDeError(err, "pdf.error.open")
			} else {
				r.poner(&leido, desde)
			}
			r.rehacer()
			r.seguir()
		})
	}()
}

// poner es lo leído, y sigue por donde se iba.
func (r *panelRepaso) poner(leido *motor.RepasoDeOCR, desde int) {
	var nuevas []*palabraDudosa
	for _, pag := range leido.Paginas {
		for _, w := range pag.Palabras {
			nuevas = append(nuevas, &palabraDudosa{pagina: pag.Pagina, n: w.N, texto: w.Texto, rect: w.Rect})
		}
	}
	antes, pagina := r.elegida, r.l.PaginaActual-1
	if desde > 0 {
		r.lista, pagina = append(r.lista, nuevas...), desde
	} else {
		r.lista = releidas(r.lista, nuevas)
	}
	r.siguiente, r.elegida = leido.Siguiente, nil
	if antes != nil {
		pagina = antes.pagina
		if k := slices.IndexFunc(r.lista, func(w *palabraDudosa) bool { return w.dicho == nil && w.enElSitioDe(antes) }); k >= 0 {
			r.elegida = r.lista[k]
		}
	}
	if r.elegida == nil {
		r.escrito = nil
		r.elegida = sinMirarDesde(r.lista, slices.IndexFunc(r.lista, func(w *palabraDudosa) bool { return w.pagina >= pagina }))
	}
}

// ---- Lo que se dice ----

func (r *panelRepaso) porMirar() (n int) {
	for _, w := range r.lista {
		if w.dicho == nil {
			n++
		}
	}
	return n
}

func (r *panelRepaso) cual() int { return slices.Index(r.lista, r.elegida) }

// recoger: lo tecleado en la que se deja, sin haber dicho nada, también vale.
func (r *panelRepaso) recoger() {
	if t := r.tecleado(); t != "" {
		r.elegida.decir(t)
	}
	r.escrito = nil
}

// tecleado es lo escrito en el campo, si es otra cosa que lo que ya dice.
func (r *panelRepaso) tecleado() string {
	if r.escrito == nil || r.elegida == nil {
		return ""
	}
	t := strings.TrimSpace(*r.escrito)
	if t == r.elegida.dice() {
		return ""
	}
	return t
}

// decir es lo que pone la palabra, y a la siguiente.
func (r *panelRepaso) decir(texto string) {
	if r.elegida == nil {
		return
	}
	r.escrito = nil
	r.elegida.decir(texto)
	r.elegir(sinMirarDesde(r.lista, r.cual()+1))
	r.programar()
}

// darPorBuena: las que quedan de su página están bien.
func (r *panelRepaso) darPorBuena() {
	if r.elegida == nil {
		return
	}
	r.recoger()
	for _, w := range r.lista {
		if w.pagina == r.elegida.pagina && w.dicho == nil {
			w.decir(w.texto)
		}
	}
	r.elegir(sinMirarDesde(r.lista, r.cual()))
	r.programar()
}

// haciaDonde es la de antes o la de después, se haya mirado o no; nil, si no hay.
func (r *panelRepaso) haciaDonde(paso int) *palabraDudosa {
	i := r.cual() + paso
	if r.elegida == nil && paso < 0 {
		i = len(r.lista) - 1
	}
	if i < 0 || i >= len(r.lista) || r.elegida == nil && paso > 0 {
		return nil
	}
	return r.lista[i]
}

func (r *panelRepaso) ir(paso int) {
	if a := r.haciaDonde(paso); a != nil {
		r.recoger()
		r.elegir(a)
		r.programar()
	}
}

func (r *panelRepaso) elegir(w *palabraDudosa) {
	r.elegida, r.escrito = w, nil
	r.rehacer()
}

// ---- Guardar ----

func (r *panelRepaso) haySinGuardar() bool {
	return r != nil && (r.tecleado() != "" || slices.ContainsFunc(r.lista, (*palabraDudosa).porGuardar))
}

// descartar es dejar el documento sin guardar lo dicho.
func (r *panelRepaso) descartar() {
	if r == nil {
		return
	}
	r.escrito = nil
	for _, w := range r.lista {
		if w.porGuardar() {
			w.dicho = nil
		}
	}
}

// programar lo guarda dentro de un respiro, o ya si no queda ninguna por mirar.
func (r *panelRepaso) programar() {
	if r.porMirar() == 0 {
		r.mandarEn(0)
	} else {
		r.mandarEn(respiroDeRepaso)
	}
}

func (r *panelRepaso) mandarEn(espera time.Duration) {
	if r.reloj != nil {
		r.reloj.Stop()
	}
	if !slices.ContainsFunc(r.lista, (*palabraDudosa).porGuardar) {
		return
	}
	r.reloj = time.AfterFunc(espera, func() {
		fyne.Do(func() {
			switch {
			case r.l.pant.panel != r.l:
			case r.l.trabajando() && !r.guardando:
				r.mandarEn(reposoDeEtiquetas) // el cambio es de otro, y al acabar no avisa
			default:
				r.mandar(nil)
			}
		})
	})
}

// guardar guarda lo dicho y lo tecleado; con nada que guardar, va bien.
func (r *panelRepaso) guardar(hecho func(bool)) {
	r.recoger()
	r.mandar(hecho)
}

func (r *panelRepaso) mandar(hecho func(bool)) {
	if r.guardando || r.esperando || r.leyendo {
		r.cola = append(r.cola, hecho)
		return
	}
	cambios := correcciones(r.lista)
	if len(cambios) == 0 {
		responder(hecho, true)
		return
	}
	p := r.l.pant
	r.guardando = true
	p.Aplicar(api.PDFCambio{Op: opCorregirTexto, Datos: cambios}, p.t("pdf.ocr.review.saved"), func(ok bool) {
		r.guardando, r.esperando = false, ok
		switch {
		case ok:
			i := r.cual()
			r.lista = yaCorregidas(r.lista, cambios)
			if r.elegida != nil && r.cual() < 0 {
				r.elegida, r.escrito = sinMirarDesde(r.lista, i), nil
			}
		case p.Error == "":
			r.descartar() // ha dicho que no a perder las firmas: se queda lo del documento
		case p.Error == p.t(erroresPDF["pdf_ocr_changed"]):
			r.leer(0)
		}
		r.rehacer()
		responder(hecho, ok)
		r.seguir()
	})
}

// seguir hace lo que esperaba a que se acabara de leer o de guardar.
func (r *panelRepaso) seguir() {
	if r.guardando || r.esperando || r.leyendo {
		return
	}
	if cola := r.cola; len(cola) > 0 {
		r.cola = nil
		r.mandar(func(ok bool) {
			for _, f := range cola {
				responder(f, ok)
			}
		})
		return
	}
	if r.fallo == "" && r.siguiente >= 0 && r.porMirar() == 0 && !r.haySinGuardar() && r.l.on == PanelRepaso {
		r.leer(r.siguiente)
		r.rehacer()
	}
}

// rehacer vuelve a pintar el panel, si es el que se ve.
func (r *panelRepaso) rehacer() {
	if r.l.on == PanelRepaso {
		r.l.Recomponer()
	}
}
