// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"maps"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

/*
Lo escrito en el formulario y aún sin guardar (`relleno.ts` de la web). Uno solo para el
panel y para la página: se empieza un campo en un sitio y se sigue en el otro.

Quien enseña un campo se apunta y se le avisa solo de ese: en un impreso de miles de campos,
una letra no puede repintarlos todos.
*/
type relleno struct {
	// campos son los que llevan valor: todos menos los botones.
	campos []Campo
	// escrito es lo que se ha puesto, por nombre; firme, lo que ya se dejó de escribir,
	// que es con lo que se echan las cuentas.
	escrito, firme map[string]string
	totales        formularioCalculado
	// con son los valores con los que se echaron: las cuentas de antes no valen para lo de
	// ahora.
	con map[string]string
	// rechazo es el campo que el motor no admite, con el aviso del propio impreso.
	rechazo *CampoRechazado
	// mandado es lo que ya se ha guardado, mientras no se vuelve a leer el documento.
	mandado map[string]string
	// ocultos son los campos que un botón ha ocultado (true) o enseñado, y el documento aún no,
	// y porNombre, todos, que también se ocultan los botones.
	ocultos   map[string]bool
	porNombre map[string]Campo
	// sigue es el de después de volver a leer el documento. Un control de antes puede seguir a mano
	// —una lista abierta, un campo de una página que aún no se dibuja— y lo que se ponga en él va ahí.
	sigue *relleno
	// imagenes son las elegidas para los campos de imagen; nil, quitarle la que trae.
	imagenes map[string]*imagenDeCampo

	conCuentas bool
	vuelta     int
	// calcular echa las cuentas fuera y contesta en el hilo de la interfaz. Nil: no se echan.
	calcular func(datos map[string]string, listo func(formularioCalculado, error))

	enPagina, enPanel map[string][]func()
	// alCambiar avisa de que hay algo que guardar o ha dejado de haberlo.
	alCambiar func()
	habia     bool
	// alOcultar avisa de que se ven otros campos.
	alOcultar func()
	// alTeclear avisa de lo que escribe la persona en un campo.
	alTeclear func(Campo)
}

// formularioCalculado es lo que contesta `op: calcular`: los totales y cómo se lee cada
// campo con formato («1.234,50 €»).
type formularioCalculado struct {
	Valores  map[string]string `json:"valores"`
	Visibles map[string]string `json:"visibles"`
}

func nuevoRelleno(campos []Campo) *relleno {
	r := &relleno{
		escrito: map[string]string{}, firme: map[string]string{}, ocultos: map[string]bool{}, porNombre: map[string]Campo{},
		imagenes: map[string]*imagenDeCampo{},
		enPagina: map[string][]func(){}, enPanel: map[string][]func(){},
	}
	for _, x := range campos {
		r.porNombre[x.Nombre] = x
		if x.Tipo != "boton" {
			r.campos = append(r.campos, x)
			r.conCuentas = r.conCuentas || x.Calculado || x.Formato != nil
		}
	}
	return r
}

// valorDelDocumento es el que trae; «Off» es como se dice que algo no está marcado.
func valorDelDocumento(x Campo) string {
	if x.Valor == "Off" && (x.Tipo == "casilla" || x.Tipo == "opcion") {
		return ""
	}
	return x.Valor
}

// valor es el de ahora: el total recién calculado, lo escrito o lo que trae el documento.
func (r *relleno) valor(x Campo) string {
	if v, ok := r.totales.Valores[x.Nombre]; ok && x.Calculado {
		return v
	}
	if v, ok := r.escrito[x.Nombre]; ok {
		return v
	}
	return valorDelDocumento(x)
}

// visible es como se lee cuando no se está escribiendo en él: con el formato del impreso.
func (r *relleno) visible(x Campo) string {
	v := r.valor(x)
	if con, ok := r.con[x.Nombre]; x.Calculado || (ok && con == v) {
		if s, ok := r.totales.Visibles[x.Nombre]; ok {
			return s
		}
	}
	return v
}

func (r *relleno) cambiado(x Campo) bool {
	_, otraImagen := r.imagenes[x.Nombre]
	return otraImagen || r.valor(x) != valorDelDocumento(x)
}

// cambios es lo que se guardaría.
func (r *relleno) cambios() map[string]string {
	return cambiosDe(r.campos, r.escrito, r.mandado)
}

func (r *relleno) hayCambios() bool { return len(r.ocultos)+len(r.imagenes)+len(r.cambios()) > 0 }

// ocultar enseña y oculta los campos que dice un botón.
func (r *relleno) ocultar(muestra, oculta []string) {
	if r.sigue != nil {
		r.sigue.ocultar(muestra, oculta)
		return
	}
	for _, n := range muestra {
		r.ponerOculto(n, false)
	}
	for _, n := range oculta {
		r.ponerOculto(n, true)
	}
	r.avisarDeOcultos()
}

// ponerOculto apunta solo lo que es distinto de como está en el documento.
func (r *relleno) ponerOculto(nombre string, si bool) {
	sitios := r.porNombre[nombre].Ocultos
	if si {
		sitios = r.porNombre[nombre].Sitios
	}
	delete(r.ocultos, nombre)
	if len(sitios) > 0 {
		r.ocultos[nombre] = si
	}
}

func (r *relleno) avisarDeOcultos() {
	if r.alOcultar != nil {
		r.alOcultar()
	}
	r.avisarSiHay()
}

// seVe dice si se ve un campo en uno de sus sitios, que en el documento está oculto o no.
func (r *relleno) seVe(x Campo, oculto bool) bool {
	if si, hay := r.ocultos[x.Nombre]; hay {
		return !si
	}
	return !oculto
}

func (r *relleno) sitiosVistos(x Campo) []SitioDeCampo {
	si, hay := r.ocultos[x.Nombre]
	switch {
	case !hay:
		return x.Sitios
	case si:
		return nil
	}
	return slices.Concat(x.Sitios, x.Ocultos)
}

func (r *relleno) poner(x Campo, valor string) {
	if r.sigue != nil {
		r.sigue.poner(x, valor)
		return
	}
	if r.valor(x) == valor {
		return
	}
	r.escrito[x.Nombre] = valor
	if r.rechazo != nil && r.rechazo.Campo == x.Nombre {
		// Lo que dijo el motor es del valor que se mandó: al cambiarlo, deja de valer.
		r.rechazo = nil
	}
	if x.Tipo != "texto" && !x.Editable {
		r.dejar() // se elige de golpe: no hay que esperar a que se termine de escribir
	}
	r.avisar(x.Nombre)
}

// dejar es que se ha terminado de escribir: toca echar las cuentas.
func (r *relleno) dejar() {
	if maps.Equal(r.firme, r.escrito) {
		return
	}
	r.firme = maps.Clone(r.escrito)
	r.vuelta++
	esta, datos := r.vuelta, r.cambios()
	if !r.conCuentas || r.calcular == nil || len(datos) == 0 {
		r.ponerTotales(formularioCalculado{}, nil)
		return
	}
	r.calcular(datos, func(f formularioCalculado, err error) {
		if esta != r.vuelta {
			return // las de antes pueden llegar después
		}
		if err != nil {
			// Lo que el impreso no admite se dice al dejar el campo; si el fallo es otro, los
			// totales se verán al guardar.
			r.rechazar(campoRechazado(err))
			return
		}
		r.ponerTotales(f, datos)
	})
}

// ponerTotales cambia las cuentas y avisa a los campos que se leen distinto.
func (r *relleno) ponerTotales(f formularioCalculado, con map[string]string) {
	antes := make([]string, len(r.campos))
	for i, x := range r.campos {
		antes[i] = r.visible(x)
	}
	r.totales, r.con = f, con
	for i, x := range r.campos {
		if r.visible(x) != antes[i] {
			r.avisar(x.Nombre)
		}
	}
}

// rechazar señala el campo que el motor no admite, y deja de señalar el que hubiera.
func (r *relleno) rechazar(q *CampoRechazado) {
	antes := r.rechazo
	r.rechazo = q
	for _, x := range []*CampoRechazado{antes, q} {
		if x != nil {
			r.avisar(x.Campo)
		}
	}
}

// restablecer es la acción ResetForm sobre lo que hay en pantalla: se guarda después con el
// relleno de siempre.
func (r *relleno) restablecer(a Restablecimiento) {
	todos := make(map[string]string, len(r.campos))
	for _, x := range r.campos {
		if v, ok := r.escrito[x.Nombre]; ok {
			todos[x.Nombre] = v
		} else {
			todos[x.Nombre] = valorDelDocumento(x)
		}
	}
	r.cambiarTodo(restablecerCampos(r.campos, todos, a))
}

func (r *relleno) descartar() {
	if len(r.ocultos) > 0 {
		clear(r.ocultos)
		r.avisarDeOcultos()
	}
	for n := range r.imagenes {
		delete(r.imagenes, n)
		r.avisar(n)
	}
	r.cambiarTodo(map[string]string{})
}

func (r *relleno) cambiarTodo(escrito map[string]string) {
	r.escrito, r.rechazo = escrito, nil
	r.dejar()
	for _, x := range r.campos {
		r.avisar(x.Nombre)
	}
}

// avisar repinta un campo donde se vea.
func (r *relleno) avisar(nombre string) {
	for _, f := range slices.Concat(r.enPagina[nombre], r.enPanel[nombre]) {
		f()
	}
	r.avisarSiHay()
}

// avisarSiHay dice si hay algo que guardar o ha dejado de haberlo.
func (r *relleno) avisarSiHay() {
	if hay := r.hayCambios(); hay != r.habia {
		r.habia = hay
		if r.alCambiar != nil {
			r.alCambiar()
		}
	}
}

// quedaMarcado dice si ESE sitio de una casilla o de un grupo de opciones lo está con un
// valor.
func quedaMarcado(x Campo, s SitioDeCampo, valor string) bool {
	if valor == "" || valor == "Off" {
		return false
	}
	if s.Valor == valor {
		return true
	}
	if x.Tipo == "casilla" {
		return valor == "si" && s.Valor == x.EstadoActivado
	}
	// El panel elige por el nombre de la opción: si la tienen varios sitios, el primero.
	todos := slices.Concat(x.Sitios, x.Ocultos)
	i := slices.IndexFunc(todos, func(q SitioDeCampo) bool {
		if q.Opcion != "" {
			return q.Opcion == valor
		}
		return q.Valor == valor
	})
	return i >= 0 && todos[i].Orden == s.Orden
}

// respuestas es el relleno del documento que se ve.
func (l *PanelLateral) respuestas() *relleno {
	if l.rell == nil || l.rellDe != l.c {
		antes := l.rell
		l.rell, l.rellDe = nuevoRelleno(l.c.Campos), l.c
		if p := l.pant; p != nil {
			l.rell.calcular, l.rell.alCambiar = p.calcular, p.Recomponer
			l.rell.alOcultar, l.rell.alTeclear = p.rehacerCampos, p.sugerir
		}
		if antes != nil {
			// Lo que se escribió mientras se guardaba sigue sin guardar.
			l.rell.escrito, antes.sigue = antes.cambios(), l.rell
			for n, si := range antes.ocultos {
				l.rell.ponerOculto(n, si)
			}
			for n, im := range antes.imagenes {
				if x := l.rell.porNombre[n]; deImagen(x) {
					l.rell.ponerImagen(x, im)
				}
			}
			l.rell.habia = l.rell.hayCambios()
			l.rell.dejar()
		}
	}
	return l.rell
}

// calcular es `op: calcular`: los totales con lo escrito, sin tocar el documento.
func (p *Pantalla) calcular(datos map[string]string, listo func(formularioCalculado, error)) {
	doc := p.doc
	valores, err := json.Marshal(datos)
	if doc == nil || err != nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var f formularioCalculado
		err := doc.Leer(ctx, "/pdf/form", map[string]string{"op": "calcular", "valores": string(valores)}, &f)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc == doc {
				listo(f, err)
			}
		})
	}()
}

// HayRespuestas dice si hay algo escrito, en el formulario, en un texto de la página, en las
// etiquetas o al repasar el OCR, y sin guardar.
func (p *Pantalla) HayRespuestas() bool {
	return p.hayEnElFormulario() || p.escribe != nil && p.escribe.sinGuardar() || p.hayEtiquetas() || p.hayRepaso()
}

func (p *Pantalla) hayRepaso() bool { return p.panel != nil && p.panel.repasoP.haySinGuardar() }

func (p *Pantalla) hayEtiquetas() bool {
	return p.panel != nil && p.panel.accesibleP != nil && p.panel.accesibleP.haySinGuardar()
}

func (p *Pantalla) hayEnElFormulario() bool {
	return p.panel != nil && p.Contenido != nil && p.panel.respuestas().hayCambios()
}

// guardarRespuestas es Ctrl+S: lo escrito y sin guardar.
func (p *Pantalla) guardarRespuestas() { p.guardarRelleno(nil) }

// guardarRelleno guarda lo escrito, y dice si se guardó: con nada que guardar, sí.
func (p *Pantalla) guardarRelleno(hecho func(bool)) {
	switch e := p.escribe; {
	case e != nil && e.ocupada():
		e.luego(func() { p.guardarRelleno(hecho) }, hecho)
	case e != nil && e.sinGuardar():
		e.guardar(e.editor.Texto(), nil, false, func(ok bool) {
			if ok {
				p.guardarFormulario(hecho)
			} else {
				responder(hecho, false)
			}
		})
	case p.hayEtiquetas():
		p.panel.accesibleP.guardar(func(ok bool) {
			if ok {
				p.guardarRepaso(hecho)
			} else {
				responder(hecho, false)
			}
		})
	default:
		p.guardarRepaso(hecho)
	}
}

// guardarRepaso guarda lo dicho al repasar el OCR, y después el formulario.
func (p *Pantalla) guardarRepaso(hecho func(bool)) {
	if !p.hayRepaso() {
		p.guardarFormulario(hecho)
		return
	}
	p.panel.repasoP.guardar(func(ok bool) {
		if ok {
			p.guardarFormulario(hecho)
		} else {
			responder(hecho, false)
		}
	})
}

// guardarFormulario manda SOLO lo que cambió (`op: rellenar`).
func (p *Pantalla) guardarFormulario(hecho func(bool)) {
	if !p.hayEnElFormulario() {
		responder(hecho, true)
		return
	}
	if p.Trabajando {
		responder(hecho, false)
		return
	}
	r := p.panel.respuestas()
	cambios, ocultos, imagenes := r.cambios(), maps.Clone(r.ocultos), maps.Clone(r.imagenes)
	cambio := api.PDFCambio{Op: "rellenar", Datos: cambios, Campos: map[string]string{}}
	if len(ocultos) > 0 {
		cambio.Campos["ocultar"] = enJSON(ocultos)
	}
	if len(imagenes) > 0 {
		ficheros := map[string][]byte{} // en JSON van en base64, y vacío es quitarla
		for n, im := range imagenes {
			ficheros[n] = []byte{}
			if im != nil {
				ficheros[n] = im.datos
			}
		}
		cambio.Campos["imagenes"] = enJSON(ficheros)
	}
	p.Aplicar(cambio, p.t("pdf.saved.filled"), func(ok bool) {
		if ok {
			r.mandado = cambios
			loQueQueda(r.ocultos, ocultos, func(si bool) bool { return !si })
			loQueQueda(r.imagenes, imagenes, func(*imagenDeCampo) *imagenDeCampo { return nil })
			p.recordar(r.campos, cambios)
		}
		responder(hecho, ok)
	})
}

// loQueQueda deja por guardar lo que ha cambiado mientras se guardaba lo demás: también lo que se ha
// guardado y ya se había deshecho.
func loQueQueda[T comparable](ahora, guardado map[string]T, deshecho func(T) T) {
	for n, v := range guardado {
		switch a, hay := ahora[n]; {
		case !hay:
			ahora[n] = deshecho(v)
		case a == v:
			delete(ahora, n)
		}
	}
}

func enJSON(v any) string {
	datos, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(datos)
}

func responder(hecho func(bool), ok bool) {
	if hecho != nil {
		hecho(ok)
	}
}

// conLasRespuestas hace algo con el documento —imprimirlo, firmarlo, llevárselo—, y si hay
// respuestas sin guardar las guarda antes: sin eso saldría sin ellas.
func (p *Pantalla) conLasRespuestas(f func()) {
	if !p.HayRespuestas() {
		f()
		return
	}
	p.guardarRelleno(func(ok bool) {
		if ok {
			f()
		}
	})
}

// problemaDeCampo es por qué no vale lo escrito en un campo, o vacío: lo que el motor no
// admitió o lo que no encaja con lo que pide.
func (l *PanelLateral) problemaDeCampo(x Campo) string {
	r := l.respuestas()
	if q := r.rechazo; q != nil && q.Campo == x.Nombre {
		if q.Aviso != "" {
			return q.Aviso
		}
		return l.t("pdf.fields.invalid", nil)
	}
	// Solo de lo que se ha cambiado: un valor que ya traía el documento no se comprueba al
	// guardar, y avisar de él sería pedir arreglar lo que nadie tocó.
	if v := r.valor(x); v != valorDelDocumento(x) {
		return l.textoDeReparo(reparoDeValor(x.Formato, v), x.Formato)
	}
	return ""
}
