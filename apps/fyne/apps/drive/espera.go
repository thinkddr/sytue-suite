// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Lo que no se ha podido subir (`lib/subida.ts` y `enEspera` de PrivateFileBrowser.tsx)
//
// Un lote que falla a medias no se pierde: lo que falta se queda en una franja con el
// motivo, sus nombres y «Reintentar», para no tener que volver a elegirlo.

// Los motivos, que son también la clave de lo que dice la franja.
const (
	esperaRed   = "files.waiting.network"
	esperaSitio = "files.waiting.space"
	esperaFallo = "files.waiting.failed"
)

// motivoDe es por qué falló: sin red (no hubo respuesta), sin sitio, u otra cosa.
func motivoDe(err error) string {
	switch c := codigo(err); {
	case c == http.StatusInsufficientStorage:
		return esperaSitio
	case c == http.StatusBadGateway || c == http.StatusServiceUnavailable || c == http.StatusGatewayTimeout,
		esDeRed(err):
		return esperaRed
	default:
		return esperaFallo
	}
}

// esDeRed dice si no hubo respuesta: la petición no salió, se cortó o agotó su plazo. Un
// fichero que no se deja leer a mitad llega envuelto igual, y no lo es.
func esDeRed(err error) bool {
	if _, disco := errors.AsType[*fs.PathError](err); disco {
		return false
	}
	_, peticion := errors.AsType[*url.Error](err)
	_, conexion := errors.AsType[*net.OpError](err)
	return peticion || conexion || errors.Is(err, context.DeadlineExceeded)
}

// nombresEnFranja es cuántos nombres se dicen antes de «y 12 más».
const nombresEnFranja = 5

// primerosNombres junta unos nombres sin llenar la pantalla con mil.
func primerosNombres(tr *i18n.Translator, nombres []string) string {
	if n := len(nombres) - nombresEnFranja; n > 0 {
		return strings.Join(nombres[:nombresEnFranja], ", ") + ", " + tr.T("files.upload.andMore", i18n.Vars{"count": n})
	}
	return strings.Join(nombres, ", ")
}

// nombresDeEntradas son los nombres con que quedarían en Drive.
func nombresDeEntradas(es []Entrada) []string {
	out := make([]string, 0, len(es))
	for _, e := range es {
		out = append(out, e.nombre())
	}
	return out
}

// loteEnEspera es lo que falta de una subida y dónde iba: la carpeta y el Drive de
// entonces, que la persona puede estar ya en otra unidad.
type loteEnEspera struct {
	svc      *api.Drive
	carpeta  string
	entradas []Entrada
	motivo   string
}

// dejarEnEspera apunta lo que falta. Se llama fuera de la interfaz.
func (p *Pantalla) dejarEnEspera(l loteEnEspera) {
	if len(l.entradas) == 0 {
		return
	}
	enHilo(func() {
		p.pendientes = append(p.pendientes, l)
		p.pintarEspera()
	})
}

// pintarEspera pone la franja según lo que haya. En la rutina de la interfaz.
func (p *Pantalla) pintarEspera() {
	p.explor.Espera = nil
	if n := len(p.pendientes); n > 0 {
		nombres := make([]string, 0, n)
		for _, l := range p.pendientes {
			nombres = append(nombres, nombresDeEntradas(l.entradas)...)
		}
		p.explor.Espera = &Espera{
			Texto:      p.tr.T(p.pendientes[n-1].motivo, nil) + " " + primerosNombres(p.tr, nombres),
			Reintentar: p.reintentarSubidas,
			Ocultar:    p.olvidarSubidas,
		}
	}
	p.Repintar()
}

// olvidarSubidas es «Ocultar»: lo que faltaba ya no se va a subir.
func (p *Pantalla) olvidarSubidas() {
	for _, l := range p.pendientes {
		cerrar(l.entradas)
	}
	p.pendientes = nil
	p.pintarEspera()
}

// reintentarSubidas sube lo que falta, donde iba y sin volver a preguntar.
func (p *Pantalla) reintentarSubidas() {
	lotes := p.pendientes
	p.pendientes = nil
	p.pintarEspera()
	p.enSegundoPlano(func() {
		defer p.turnoDeSubir()()
		for _, l := range lotes {
			p.subirA(l.svc, l.carpeta, l.entradas)
		}
	})
}

// turnoDeSubir espera a que acabe la subida que esté en marcha —dos a la vez decidirían los
// nombres repetidos sin verse— y lo dice si toca esperar. Devuelve cómo soltarlo. Se llama
// fuera de la interfaz.
func (p *Pantalla) turnoDeSubir() (soltar func()) {
	if !p.subiendo.TryLock() {
		p.avisar(ui.AvisoInfo, p.tr.T("files.upload.queued", nil), "")
		p.subiendo.Lock()
	}
	return p.subiendo.Unlock
}

// Espera es la franja de lo que no se ha podido subir.
type Espera struct {
	Texto               string
	Reintentar, Ocultar func()
}

// franjaEspera es la franja: la común de los avisos entre la barra y el contenido.
func (e *Explorador) franjaEspera() fyne.CanvasObject {
	f := ui.NuevaFranjaSoloLectura(e.Espera.Texto).ConGlifo(iconos.Aviso).
		ConSecundaria(e.t("files.waiting.hide"), e.Espera.Ocultar).
		Con(e.t("files.retry"), e.Espera.Reintentar)
	f.Accion.Inerte = e.SinRed()
	return f
}

// Lo que se da a cada fichero: diez minutos más lo que tarde a 50 KB/s. Un plazo fijo para
// todo el lote cortaba por la mitad los de varios GB con una conexión normal.
const (
	plazoBase     = 10 * time.Minute
	ritmoMinimo   = 50 << 10 // bytes por segundo
	plazoSinSaber = 6 * time.Hour
)

// conPlazo es el contexto para mover `tamano` bytes; menor que cero, no se sabe cuántos.
func conPlazo(ctx context.Context, tamano int64) (context.Context, context.CancelFunc) {
	plazo := plazoSinSaber
	if tamano >= 0 {
		plazo = plazoBase + time.Duration(tamano/ritmoMinimo)*time.Second
	}
	return context.WithTimeout(ctx, plazo)
}
