// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package subir copia a la cuenta de Sytue lo que una app guardó en este equipo mientras
// trabajaba sin cuenta (ADR 0116): es lo contrario de `local/traer`.
//
// Quien usó Contacts sin cuenta y un día la conecta tiene su libreta en `~/Sytue Office` y
// una cuenta vacía. Nada se mueve solo: la app conectada lo OFRECE, y si la persona dice que
// sí, cada cosa se copia con las mismas llamadas con que la app la habría creado a mano. Lo
// de este equipo se abre en SOLO LECTURA y se queda como estaba.
//
// Cada app da un [Lote]: lo que tiene guardado, elemento a elemento, y cómo se sube cada uno.
//
//	Contacts                cada contacto, con su foto y sus etiquetas   [Contactos]
//	Calendar                cada evento o serie                          [Calendario]
//	Notepads                cada cuaderno, con sus notas                 [Cuadernos]
//	Docus, Calcus, Diapos   cada documento, con sus comentarios          [Documentos]
//	Drive, CertiPDF         cada fichero, en su carpeta                  [Ficheros]
//	Photos                  cada original, con sus álbumes               [Fotos]
//	Cast                    cada vídeo                                   [Videos]
//	Bases                   cada base, con sus tablas y adjuntos         [Bases]
//
// Lo subido se apunta en una [Memoria], por cuenta: volver a mirar no lo ofrece otra vez, y
// una subida cortada sigue donde se quedó. Además cada lote mira antes lo que la cuenta ya
// tiene, para no duplicar lo que llegó por otro camino.
//
// Lo que no se sube, porque la cuenta no puede tenerlo igual: el correo (vive en sus
// cuentas), las notas propias de Rooms (perderían su fecha) y lo del ERP (una factura
// emitida no se vuelve a emitir).
//
// Solo lo enlaza la edición conectada: Sytue Office no tiene cuenta a la que subir.
package subir

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Elemento es una cosa guardada en este equipo.
type Elemento struct {
	// Clave la nombra en la [Memoria]: es estable mientras exista.
	Clave string
	// Huella cambia cuando cambia su contenido. Vacía en lo que con subirlo una vez basta.
	Huella string
	// Nombre es como la conoce la persona; sale si no se puede subir.
	Nombre string
	// Plazo es lo más que puede tardar; cero, [plazoNormal].
	Plazo time.Duration
	// Falta dice, si no es nil, si hay algo suyo por subir; si lo es, se compara la Huella.
	Falta func(m *Memoria) bool
	// Subir la copia a la cuenta; m es lo que se sabe de otras veces.
	Subir func(ctx context.Context, m *Memoria) (Resultado, error)
}

// Resultado es cómo ha quedado un elemento en la cuenta.
type Resultado struct {
	// Destino es su identificador en la cuenta, y Suma, la de lo que se dejó allí: con ella
	// se sabe si allí ha cambiado desde entonces.
	Destino, Suma string
	// YaEstaba: la cuenta ya lo tenía y no se ha copiado nada.
	YaEstaba bool
	// Sin es cuántas de sus partes no ha admitido la cuenta (notas de un cuaderno, adjuntos
	// de una base): lo demás sí está.
	Sin int
	// Tambien son apuntes de sus partes, que se guardan con el suyo. Si Subir falla a medias
	// se guardan igual: es por donde sigue la próxima vez.
	Tambien []Apunte
}

// Lote es lo que una app tiene guardado en este equipo.
type Lote struct {
	// Elementos, en el orden en que se suben.
	Elementos []Elemento
	// ALaVez es cuántos se suben a la vez; cero, uno detrás de otro.
	ALaVez int
	// Antes lee de la cuenta lo que haga falta para no duplicar. Se llama una vez, solo si
	// la persona dice que sí.
	Antes func(ctx context.Context) error
	// Despues hace lo que necesita que ya estén todos: las etiquetas, los álbumes.
	Despues func(ctx context.Context) error
	// Cerrar suelta los almacenes de este equipo.
	Cerrar func()
}

// Parte es cómo ha ido una subida.
type Parte struct {
	// Subidos son los que se han copiado; YaEstaban, los que la cuenta ya tenía.
	Subidos, YaEstaban int
	// Sin son las partes que la cuenta no ha admitido ([Resultado.Sin]).
	Sin int
	// Fallidos son los que no se han podido copiar.
	Fallidos []Fallo
	// Faltan son los que ni se han intentado: se canceló, o se paró porque no había red o
	// sitio. Se vuelven a ofrecer.
	Faltan int
}

// Fallo es un elemento que no se ha podido copiar.
type Fallo struct {
	Nombre string
	Err    error
}

// Trabajo es un lote con su memoria: lo que falta por subir a una cuenta.
type Trabajo struct {
	lote       *Lote
	memoria    *Memoria
	pendientes []Elemento
}

// Nuevo mira qué falta por subir de l. Un lote nil no tiene nada.
func Nuevo(m *Memoria, l *Lote) *Trabajo {
	t := &Trabajo{lote: l, memoria: m}
	if l == nil {
		return t
	}
	for _, e := range l.Elementos {
		a, ya := m.Apunte(e.Clave)
		falta := !ya || a.Huella != e.Huella
		if e.Falta != nil {
			falta = e.Falta(m)
		}
		if falta {
			t.pendientes = append(t.pendientes, e)
		}
	}
	return t
}

// Pendientes son los que faltan por subir.
func (t *Trabajo) Pendientes() int { return len(t.pendientes) }

// Aplazado dice si la persona ya dijo «Ahora no» a esto mismo. En cuanto hay algo nuevo que
// subir deja de estarlo.
func (t *Trabajo) Aplazado() bool { return t.memoria.aplazado() == t.huella() }

// Aplazar apunta que la persona ha dicho «Ahora no».
func (t *Trabajo) Aplazar() error { return t.memoria.aplazar(t.huella()) }

// huella es la de lo que falta por subir.
func (t *Trabajo) huella() string {
	h := make([]string, len(t.pendientes))
	for i, e := range t.pendientes {
		h[i] = e.Clave + "\x00" + e.Huella
	}
	slices.Sort(h)
	return Huella(h...)
}

// Cerrar suelta los almacenes de este equipo. Se puede llamar más de una vez.
func (t *Trabajo) Cerrar() {
	if t.lote != nil && t.lote.Cerrar != nil {
		t.lote.Cerrar()
		t.lote.Cerrar = nil
	}
}

const (
	// plazoNormal es lo más que se espera por un elemento que no dice otra cosa.
	plazoNormal = 3 * time.Minute
	// seguidosSinRemedio es a cuántos fallos seguidos por falta de red o de sitio se para:
	// uno es un tropiezo; con dos, los que quedan van a fallar igual.
	seguidosSinRemedio = 2
)

// Subir copia a la cuenta lo que falta. avance dice cuántos van y cuál empieza; se llama
// desde cualquier rutina. Uno que falla no para a los demás: solo se para si se cancela ctx o
// si no hay red o sitio. El error es el que lo ha parado, o el de lo que se hace antes o
// después; con Parte se sabe hasta dónde ha llegado.
func (t *Trabajo) Subir(ctx context.Context, avance func(hechos, total int, nombre string)) (Parte, error) {
	if avance == nil {
		avance = func(int, int, string) {}
	}
	if len(t.pendientes) == 0 {
		return Parte{}, nil
	}
	// Si no se puede apuntar no se empieza: lo subido se volvería a ofrecer, y a duplicar.
	if err := t.memoria.preparar(); err != nil {
		return Parte{Faltan: len(t.pendientes)}, err
	}
	if t.lote.Antes != nil {
		if err := t.lote.Antes(ctx); err != nil {
			return Parte{Faltan: len(t.pendientes)}, err
		}
	}
	r := &recorrido{t: t, avance: avance}
	var todos sync.WaitGroup
	for range min(max(t.lote.ALaVez, 1), len(t.pendientes)) {
		todos.Go(func() { r.trabajar(ctx) })
	}
	todos.Wait()
	r.parte.Faltan = len(t.pendientes) - r.siguiente
	t.pendientes = r.quedan(t.pendientes)
	err := cmpErr(ctx.Err(), r.parado)
	if t.lote.Despues != nil && r.parte.Subidos > 0 {
		// También si se ha parado: lo que ya está arriba queda con sus etiquetas.
		fin, soltar := context.WithTimeout(context.WithoutCancel(ctx), plazoNormal)
		defer soltar()
		if mal := t.lote.Despues(fin); err == nil {
			err = mal
		}
	}
	return r.parte, err
}

// recorrido es una subida en marcha.
type recorrido struct {
	t      *Trabajo
	avance func(int, int, string)

	mu        sync.Mutex
	siguiente int
	hechos    int
	seguidos  int
	parado    error
	parte     Parte
	resueltos map[string]bool
}

func (r *recorrido) trabajar(ctx context.Context) {
	for {
		r.mu.Lock()
		if ctx.Err() != nil || r.parado != nil || r.siguiente >= len(r.t.pendientes) {
			r.mu.Unlock()
			return
		}
		e := r.t.pendientes[r.siguiente]
		r.siguiente++
		r.avance(r.hechos, len(r.t.pendientes), e.Nombre)
		r.mu.Unlock()
		res, err := subirUno(ctx, e, r.t.memoria)
		if err == nil {
			res.Tambien = append(res.Tambien, Apunte{Clave: e.Clave, Huella: e.Huella, Destino: res.Destino, Suma: res.Suma})
		}
		if len(res.Tambien) > 0 {
			err = cmpErr(err, r.t.memoria.apuntar(res.Tambien...))
		}
		r.anotar(ctx, e, res, err)
	}
}

func subirUno(ctx context.Context, e Elemento, m *Memoria) (Resultado, error) {
	plazo := e.Plazo
	if plazo <= 0 {
		plazo = plazoNormal
	}
	uno, soltar := context.WithTimeout(ctx, plazo)
	defer soltar()
	return e.Subir(uno, m)
}

// anotar cuenta cómo ha ido e.
func (r *recorrido) anotar(ctx context.Context, e Elemento, res Resultado, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		if ctx.Err() != nil {
			r.siguiente-- // cancelada a medias: no ha fallado, falta
			return
		}
		r.hechos++
		r.parte.Fallidos = append(r.parte.Fallidos, Fallo{Nombre: e.Nombre, Err: err})
		if !SinRemedio(err) {
			r.seguidos = 0
			return
		}
		r.seguidos++
		if r.seguidos >= seguidosSinRemedio {
			r.parado = err
		}
		return
	}
	r.hechos++
	r.seguidos = 0
	if r.resueltos == nil {
		r.resueltos = map[string]bool{}
	}
	r.resueltos[e.Clave] = true
	r.parte.Sin += res.Sin
	if res.YaEstaba {
		r.parte.YaEstaban++
	} else {
		r.parte.Subidos++
	}
}

// quedan son los de es que aún faltan.
func (r *recorrido) quedan(es []Elemento) []Elemento {
	return slices.DeleteFunc(slices.Clone(es), func(e Elemento) bool { return r.resueltos[e.Clave] })
}

// SinRemedio dice si a los que quedan les va a pasar lo mismo: no hay red, no hay sitio, o la
// cuenta ya no deja escribir.
func SinRemedio(err error) bool {
	if e, ok := errors.AsType[*api.Error](err); ok {
		switch e.Status {
		case http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusInsufficientStorage,
			http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
		return false
	}
	if _, disco := errors.AsType[*fs.PathError](err); disco {
		return false
	}
	_, peticion := errors.AsType[*url.Error](err)
	_, conexion := errors.AsType[*net.OpError](err)
	return peticion || conexion
}

// SinSitio dice si err es que en la cuenta no cabe más.
func SinSitio(err error) bool {
	e, ok := errors.AsType[*api.Error](err)
	return ok && e.Status == http.StatusInsufficientStorage
}

func cmpErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

// Huella resume unos textos: iguales, la misma.
func Huella(textos ...string) string {
	h := sha256.New()
	for _, t := range textos {
		_, _ = h.Write([]byte(t))
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// igual compara dos nombres como los compara la persona.
func igual(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
