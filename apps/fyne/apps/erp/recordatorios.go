// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El recordatorio de pago de varias facturas (`RecordatoriosLote.tsx`)
//
// Un correo por factura, y nada sale hasta que se pulsa: antes se enseña a quién va cada
// uno, quién no tiene correo y a quién ya se le escribió hoy (que se queda fuera salvo que
// se marque a mano).
//
// # Nunca dos veces al mismo
//
// Lo enviado no se vuelve a enviar aunque se repita tras un fallo. Y si el envío se corta
// sin respuesta, no se sabe si salió: el servicio deja una nota en el historial de la
// factura con la dirección, así que se mira ahí antes de insistir. Si no se puede mirar, no
// se insiste.

// reclamables son las que se pueden reclamar: vencidas y con algo que cobrar.
func reclamables(rs []Registro, hoy time.Time) []Registro {
	return slices.DeleteFunc(slices.Clone(rs), func(r Registro) bool {
		return diasVencida(r, hoy) == 0 || abiertaDe(r).Total <= 0
	})
}

// marcadas son las filas elegidas, en el orden de la lista.
func (l *Lista) marcadas() []Registro {
	return slices.DeleteFunc(slices.Clone(l.registros()), func(r Registro) bool { return !l.Marcadas[r.ID] })
}

func (l *Lista) reclamables() int { return len(reclamables(l.marcadas(), ahora())) }

// faseRecordatorio es en qué está el recordatorio de una factura.
type faseRecordatorio int

const (
	recordatorioListo faseRecordatorio = iota
	recordatorioEnviando
	recordatorioEnviado
	recordatorioFallo
)

// filaRecordatorio es una factura del lote.
type filaRecordatorio struct {
	factura Registro
	para    string
	// incluida es la casilla; avisadaHoy, que ya se le escribió hoy.
	incluida, avisadaHoy bool
	// notas son las del historial con esa dirección antes de empezar: una nueva dice que el
	// correo salió.
	notas map[string]bool
	fase  faseRecordatorio
	// enDuda: se cortó y no se sabe si salió.
	enDuda bool
	motivo string
}

// RecordatoriosLote es el estado del diálogo.
type RecordatoriosLote struct {
	p *Pantalla
	// filas es nil mientras se mira a quién va cada una.
	filas           []*filaRecordatorio
	facturas        []Registro
	saltadas        int
	etiquetas       map[string]string
	disponible      bool
	fallo           string
	enviando, hecho bool
	repinta         func()
}

// notasCon son las notas del historial que llevan esa dirección: el servicio la escribe al
// enviar.
func (p *Pantalla) notasCon(ctx context.Context, factura, para string) ([]api.ERPEntradaHistorial, error) {
	h, err := p.svc.Historial(ctx, api.ERPFacturaVenta, factura)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(h, func(e api.ERPEntradaHistorial) bool {
		return e.Tipo != "nota" || para == "" || !strings.Contains(e.Texto, para)
	}), nil
}

// sinSalir son los códigos del 502 con los que el servicio, o la edición local, dice que el
// correo no salió.
var sinSalir = []string{"correo_no_enviado", "cuenta_correo_desconocida", "correo_acceso", "correo_sin_red"}

// correoIncierto es el de la edición local cuando el servidor de correo se cortó tras recibir
// el mensaje: nadie sabe si salió, y su historial tampoco lo dice.
const correoIncierto = "correo_incierto"

// seguroQueNoSalio es lo que el servicio contestó sin haber mandado nada. Un corte o un 5xx
// no lo dicen: un 502 sin el código del servicio es de lo que hay por medio, y puede llegar
// con el correo ya fuera.
func seguroQueNoSalio(e *api.Error) bool {
	return e != nil && (e.Status >= 400 && e.Status < 500 || slices.Contains(sinSalir, e.Code()))
}

// mirar pregunta a quién va cada una y si ya se le escribió hoy. Va en la rutina de fondo.
// Sin saberlo de todas, no se manda ninguna.
func (x *RecordatoriosLote) mirar() {
	hoy := HoyISO(ahora())
	filas := make([]*filaRecordatorio, 0, len(x.facturas))
	disponible := true
	var fallo error
	for _, r := range x.facturas {
		ctx, cancelar := x.p.ctx()
		d, err := x.p.svc.DatosEnvio(ctx, r.ID)
		var notas []api.ERPEntradaHistorial
		if err == nil {
			notas, err = x.p.notasCon(ctx, r.ID, d.Para)
		}
		cancelar()
		if err != nil {
			fallo = err
			break
		}
		disponible = disponible && d.Disponible
		f := &filaRecordatorio{factura: r, para: d.Para, notas: map[string]bool{}}
		for _, n := range notas {
			f.notas[n.ID] = true
			f.avisadaHoy = f.avisadaHoy || HoyISO(n.CreadoEn) == hoy
		}
		f.incluida = d.Para != "" && !f.avisadaHoy
		filas = append(filas, f)
	}
	enHilo(func() {
		if fallo != nil {
			x.fallo = MensajeDeError(fallo, x.p.tr)
		} else {
			x.filas, x.disponible = filas, disponible
		}
		x.repinta()
	})
}

func (x *RecordatoriosLote) cuantas(si func(*filaRecordatorio) bool) (n int) {
	for _, f := range x.filas {
		if si(f) {
			n++
		}
	}
	return n
}

func (x *RecordatoriosLote) pendientes() []*filaRecordatorio {
	return slices.DeleteFunc(slices.Clone(x.filas), func(f *filaRecordatorio) bool {
		return !f.incluida || f.fase == recordatorioEnviado
	})
}

// comoQuedo es lo que pasó con el correo de una factura.
type comoQuedo struct {
	fase faseRecordatorio
	// enDuda: se cortó, y antes de repetir hay que mirar el historial. incierto: ni el
	// historial lo sabe.
	enDuda, incierto bool
	motivo           string
}

// enviarUna manda el de una factura y devuelve cómo ha quedado. Va en la rutina de fondo.
func (x *RecordatoriosLote) enviarUna(f filaRecordatorio) comoQuedo {
	p, r := x.p, f.factura
	ctx, cancelar := p.ctx()
	defer cancelar()
	salio := func(ctx context.Context) (bool, error) {
		notas, err := p.notasCon(ctx, r.ID, f.para)
		return slices.ContainsFunc(notas, func(n api.ERPEntradaHistorial) bool { return !f.notas[n.ID] }), err
	}
	if f.enDuda {
		switch ya, err := salio(ctx); {
		case err != nil:
			return comoQuedo{fase: recordatorioFallo, enDuda: true, motivo: p.t("remind.unknown")}
		case ya:
			return comoQuedo{fase: recordatorioEnviado}
		}
	}
	ref := cmp.Or(r.Ref, NombreDe(r))
	venc, _ := r.Data["vencimiento"].(string)
	err := p.svc.EnviarFactura(ctx, r.ID, f.para, p.t("remind.defaultSubject", i18n.Vars{"ref": ref}),
		p.t("remind.defaultMessage", i18n.Vars{
			"ref": ref, "amount": i18n.FormatCurrency(p.tr.Locale(), abiertaDe(r).Total),
			"date": Celda(Campo{Tipo: api.ERPFecha}, venc, p.tr.Locale(), nil),
		}), true)
	if err == nil {
		return comoQuedo{fase: recordatorioEnviado}
	}
	e, _ := errors.AsType[*api.Error](err)
	switch {
	case e != nil && e.Code() == correoIncierto:
		return comoQuedo{fase: recordatorioFallo, incierto: true, motivo: MensajeEnvio(err, p.tr)}
	case seguroQueNoSalio(e):
		return comoQuedo{fase: recordatorioFallo, motivo: MensajeEnvio(err, p.tr)}
	}
	// Con otro plazo: el de la petición puede ser justo lo que se agotó.
	mirando, fin := p.ctx()
	defer fin()
	if ya, errNotas := salio(mirando); errNotas == nil && ya {
		return comoQuedo{fase: recordatorioEnviado}
	}
	return comoQuedo{fase: recordatorioFallo, enDuda: true, motivo: p.t("remind.unknown")}
}

// enviar manda los incluidos, uno detrás de otro: si algo va mal de raíz, se ve en el
// primero y no en los treinta.
func (x *RecordatoriosLote) enviar() {
	pendientes := x.pendientes()
	if x.enviando || !x.disponible || len(pendientes) == 0 {
		return
	}
	x.enviando = true
	copias := make([]filaRecordatorio, len(pendientes))
	for i, f := range pendientes {
		copias[i] = *f
	}
	x.repinta()
	x.p.fondo(func() {
		for i, f := range pendientes {
			enHilo(func() { f.fase, f.motivo = recordatorioEnviando, ""; x.repinta() })
			q := x.enviarUna(copias[i])
			enHilo(func() {
				f.fase, f.enDuda, f.motivo = q.fase, q.enDuda, q.motivo
				// Lo incierto no entra solo en «Reintentar»: hay que volver a marcarlo.
				f.incluida = !q.incierto
				x.repinta()
			})
		}
		enHilo(func() { x.enviando, x.hecho = false, true; x.repinta() })
	})
}

// recordarLote abre el diálogo con las filas marcadas; nil si no hay nada que reclamar.
func (p *Pantalla) recordarLote() *RecordatoriosLote {
	l := p.lista
	marcadas := l.marcadas()
	x := &RecordatoriosLote{
		p: p, facturas: reclamables(marcadas, ahora()), etiquetas: l.Pagina.Etiquetas, disponible: true, repinta: func() {},
	}
	x.saltadas = len(marcadas) - len(x.facturas)
	if p.svc == nil || len(x.facturas) == 0 {
		return nil
	}
	d := p.nuevoDialogoVivo(p.t("remind.batch"), ui.DialogoMD)
	x.repinta = func() { d.NoDescartable = x.enviando; d.pintar() }
	d.Cuerpo = x.cuerpo
	cerrar := func() {
		if x.enviando {
			return
		}
		d.Cerrar()
		if x.hecho && len(x.pendientes()) == 0 && x.cuantas(func(f *filaRecordatorio) bool { return f.fase == recordatorioFallo }) == 0 {
			l.Marcadas = map[string]bool{}
			p.Repintar()
		}
	}
	d.AlCerrar = cerrar
	d.Pie = func() []fyne.CanvasObject {
		c := ui.NuevoBoton(p.t("action.close"), cerrar).Con(ui.Fantasma, ui.TallaMD)
		c.Inerte = x.enviando
		n := len(x.pendientes())
		if x.hecho && n == 0 {
			return []fyne.CanvasObject{c}
		}
		clave := "remind.batchSend"
		if x.hecho {
			clave = "action.retry"
		}
		e := ui.NuevoBoton(p.t(clave, i18n.Vars{"count": n}), x.enviar).Con(ui.Primario, ui.TallaMD)
		e.Cargando = x.enviando
		e.Inerte = x.filas == nil || !x.disponible || n == 0
		return []fyne.CanvasObject{c, e}
	}
	d.abrir()
	p.fondo(x.mirar)
	return x
}

func (x *RecordatoriosLote) cuerpo(v tema.Variante, ancho float32) fyne.CanvasObject {
	p := x.p
	gris := func(s string) fyne.CanvasObject {
		return parrafoEn(s, tema.TextoSM, ui.Normal, "text-muted", v, ancho)
	}
	hijos := []fyne.CanvasObject{gris(p.t("remind.batchHint"))}
	if !x.disponible {
		hijos = append(hijos, avisoEn(p.t("send.unavailable"), ui.AyudaAviso, ancho))
	}
	if x.fallo != "" {
		hijos = append(hijos, avisoEn(x.fallo, ui.AyudaPeligro, ancho))
	}
	if x.saltadas > 0 {
		hijos = append(hijos, gris(p.t("remind.skipped", i18n.Vars{"count": x.saltadas})))
	}
	if n := x.cuantas(func(f *filaRecordatorio) bool { return f.para == "" }); n > 0 {
		hijos = append(hijos, avisoEn(p.t("remind.withoutEmail", i18n.Vars{"count": n}), ui.AyudaAviso, ancho))
	}
	if x.hecho {
		hijos = append(hijos, parrafoEn(p.t("remind.result", i18n.Vars{
			"sent":   x.cuantas(func(f *filaRecordatorio) bool { return f.fase == recordatorioEnviado }),
			"failed": x.cuantas(func(f *filaRecordatorio) bool { return f.fase == recordatorioFallo }),
		}), tema.TextoSM, ui.Medio, "text", v, ancho))
	}
	if x.filas == nil {
		if x.fallo == "" {
			b := ui.NuevosBloquesEsqueleto()
			hijos = append(hijos, b.Con(b.BloqueFraccion(1, 8*tema.Rem)))
		}
		return columna(tema.Espacio(3), hijos...)
	}
	filas := make([]fyne.CanvasObject, len(x.filas))
	for i, f := range x.filas {
		filas[i] = container.New(ui.Margen{Arr: HuecoUno, Abj: HuecoDos}, x.fila(v, f, ancho))
	}
	return columna(tema.Espacio(3), append(hijos, listaConFiletes(v, filas...))...)
}

// fila es una factura: la casilla con su cliente, debajo el importe, los días y la
// dirección, y a la derecha cómo ha quedado.
func (x *RecordatoriosLote) fila(v tema.Variante, f *filaRecordatorio, ancho float32) fyne.CanvasObject {
	p, r := x.p, f.factura
	cliente, _ := r.Data["cliente"].(string)
	nombre := cmp.Or(x.etiquetas[cliente], NombreDe(r)) + " · " + r.Ref
	var der []fyne.CanvasObject
	switch f.fase {
	case recordatorioEnviado:
		der = append(der, ui.NuevaInsignia(p.t("remind.rowSent"), ui.InsigniaExito))
	case recordatorioFallo:
		der = append(der, ui.NuevaInsignia(p.t("remind.rowFailed"), ui.InsigniaPeligro))
	case recordatorioListo, recordatorioEnviando:
	}
	return extremos(ancho, func(libre float32) fyne.CanvasObject {
		k := ui.NuevaCasilla(nombre, func(si bool) { f.incluida = si; x.repinta() })
		k.Escalon, k.Marcada = tema.TextoSM, f.incluida
		k.AnchoEtiqueta = max(libre-2*tema.Rem, 0)
		if f.para == "" || x.enviando || f.fase == recordatorioEnviado {
			k.Disable()
		}
		sangria := 1.75 * float32(tema.Rem)
		sub := func(s, tinta string) fyne.CanvasObject {
			return conSangria(sangria, parrafoEn(s, tema.TextoXS, ui.Normal, tinta, v, max(libre-sangria, 0)))
		}
		partes := []fyne.CanvasObject{espacio(HuecoUno), k, sub(strings.Join([]string{
			i18n.FormatCurrency(p.tr.Locale(), abiertaDe(r).Total),
			p.t("due.overdue", i18n.Vars{"n": diasVencida(r, ahora())}),
			cmp.Or(f.para, p.t("remind.noEmail")),
		}, " · "), "text-muted")}
		switch {
		case f.motivo != "":
			partes = append(partes, sub(f.motivo, "danger-text"))
		case f.avisadaHoy && f.fase == recordatorioListo:
			partes = append(partes, sub(p.t("remind.today"), "text-muted"))
		}
		return columna(0, append(partes, espacio(HuecoUno))...)
	}, der...)
}

// espacio es un hueco vertical de ese alto.
func espacio(alto float32) fyne.CanvasObject {
	r := canvas.NewRectangle(sinColor)
	r.SetMinSize(fyne.NewSize(0, alto))
	return r
}
