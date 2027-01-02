// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"
)

// # Ningún cerrojo tomado con la app suspendida (iOS)
//
// En iOS, la app que se suspende con un cerrojo de fichero tomado en el App Group muere
// (0xdead10cc). En el App Group están la sesión, los ajustes, los arriendos de trabajo
// privado, los diarios y los dispositivos de Matrix, y muchos de esos cerrojos se
// sostienen lo que dure una operación por la red: bastaba con salir de la app a medias.
//
// Por eso todos los cerrojos de fichero de la suite pasan por aquí (cerrojoFichero), los
// tome quien los tome. Con la app en segundo plano:
//
//   - mientras haya alguno tomado, o alguien esperándolo, se tiene UNA tarea de fondo: iOS
//     no suspende la app hasta que se suelten o se acabe el tiempo (unos 30 s);
//   - sin esa tarea no se toma ninguno;
//   - si el tiempo se acaba, se sueltan los que queden y se avisa a quien los tenía
//     (ConAvisoDePerdida). Es lo mismo que haría iOS al matarla, pero con la app viva;
//   - después nadie toma otro hasta que la app vuelve o el sistema la despierta.
//
// Las transacciones de SQLite en el App Group cuentan igual para iOS, y ese cerrojo no es
// nuestro: SinSuspender les da la misma tarea y las hace esperar si no la hay.
//
// En primer plano no se pide nada al sistema, y fuera de iOS nada de esto existe: sin
// AlSostenerCerrojo un cerrojo es solo un cerrojo.

// nombreTareaCerrojos es la tarea de fondo en los registros de iOS.
const nombreTareaCerrojos = "sytue-cerrojos"

// contenedorPrivado es la carpeta de iOS (y del simulador) con lo de UNA app. Un cerrojo
// de ahí no lo comparte con nadie, y suspenderse con él tomado no la mata.
const contenedorPrivado = "/Containers/Data/Application/"

// vueltasSinTiempo son las esperas de cerrojoFichero (20 ms cada una, y solo corren con
// la app viva) tras las que se vuelve a pedir tiempo: 5 s después de quedarse sin él, la
// app sigue corriendo por otra cosa (una llamada, un despertar) y no la van a suspender ya.
const vueltasSinTiempo = 250

// plazoBreves es lo que FondoAgotado espera, en el hilo principal, a que acaben las
// transacciones en curso (SinSuspender).
const plazoBreves = 500 * time.Millisecond

type cerrojosTomados struct {
	mu sync.Mutex
	// pedir es AlSostenerCerrojo; nil, no se vigila nada.
	pedir   func(nombre string) (terminar func())
	enFondo bool
	// sinTiempo: iOS avisó de que se acababa, o no lo dio.
	sinTiempo bool
	// interesados son los cerrojos tomados y las esperas de uno: con alguno, hace falta la
	// tarea de fondo.
	interesados int
	tomados     map[*cerrojoTomado]struct{}
	// tarea termina la tarea de fondo en curso; pidiendo, que se está pidiendo.
	tarea    func()
	pidiendo bool
	// concesiones son los TiempoDeFondo en curso: el sistema tiene la app despierta para
	// algo suyo, y no hace falta otra tarea.
	concesiones map[*concesion]struct{}
	// breves son los SinSuspender en curso; sinBreves se cierra al acabar el último.
	breves    int
	sinBreves chan struct{}
}

type cerrojoTomado struct {
	f        *os.File
	alPerder func()
}

// concesion no puede estar vacía: dos punteros a algo sin tamaño pueden ser iguales.
type concesion struct{ _ byte }

var sostenidos = &cerrojosTomados{tomados: map[*cerrojoTomado]struct{}{}, concesiones: map[*concesion]struct{}{}}

// AlSostenerCerrojo apunta cómo pedir al sistema que no suspenda la app mientras tenga un
// cerrojo de la suite: devuelve con qué avisar de que ya no hace falta, o nil si no da más
// tiempo. Lo apunta sistema en iOS, que además avisa de AppEnFondo, AppEnPrimerPlano y
// FondoAgotado; en los demás no hay nada que pedir.
func AlSostenerCerrojo(f func(nombre string) (terminar func())) {
	c := sostenidos
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pedir, c.enFondo, c.sinTiempo = f, false, false
}

// AppEnFondo dice que la app ha dejado el primer plano, antes de que iOS la suspenda.
func AppEnFondo() { sostenidos.fondo() }

// AppEnPrimerPlano dice que la app vuelve: ya no se la suspende.
func AppEnPrimerPlano() { sostenidos.primerPlano() }

// FondoAgotado dice que iOS va a suspender la app ya. Al volver no queda ningún cerrojo
// tomado. Corre en el hilo principal: los avisos de ConAvisoDePerdida no pueden esperar.
func FondoAgotado() { sostenidos.agotado() }

// TiempoDeFondo dice que el sistema ha despertado la app en segundo plano y le da tiempo
// (la tarea de refresco, un aviso silencioso) hasta que se llama a acabar.
func TiempoDeFondo() (acabar func()) { return sostenidos.conceder() }

type claveAvisoDePerdida struct{}

// ConAvisoDePerdida hace que los cerrojos que se tomen con el contexto devuelto llamen a f
// si iOS los hace soltar (FondoAgotado): quien los tenía ya no excluye a nadie, y tiene que
// parar o comprobar lo suyo al volver. f no puede esperar a nada; suele ser un cancel.
func ConAvisoDePerdida(ctx context.Context, f func()) context.Context {
	return context.WithValue(ctx, claveAvisoDePerdida{}, f)
}

// SinSuspender es para lo que toma un cerrojo que no es de aquí, una transacción de SQLite
// en el App Group: hasta que se llama a dejar, la app no se suspende. Con la app en segundo
// plano y sin tiempo del sistema, espera. Tiene que ser breve: FondoAgotado solo lo espera
// un momento, y dentro no se puede esperar a otro cerrojo.
func SinSuspender(ctx context.Context) (dejar func(), err error) { return sostenidos.breve(ctx) }

func (c *cerrojosTomados) breve(ctx context.Context) (func(), error) {
	if !c.activo() {
		return func() {}, nil
	}
	dejar := c.interesar()
	for vuelta := 1; ; vuelta++ {
		c.asegurarTiempo()
		if c.empezarBreve() {
			return func() {
				c.mu.Lock()
				c.breves--
				if c.breves == 0 {
					close(c.sinBreves)
				}
				c.mu.Unlock()
				dejar()
			}, nil
		}
		if err := c.otraVuelta(ctx, vuelta); err != nil {
			dejar()
			return nil, err
		}
	}
}

func (c *cerrojosTomados) empezarBreve() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.hayTiempoLocked() {
		return false
	}
	if c.breves == 0 {
		c.sinBreves = make(chan struct{})
	}
	c.breves++
	return true
}

// otraVuelta espera antes de volver a intentarlo, con espera corta inicial
// (2 -> 4 -> 8 -> 16 -> 20 ms) para no regalar 20 ms ante contenciones breves.
func (c *cerrojosTomados) otraVuelta(ctx context.Context, vuelta int) error {
	if vuelta%vueltasSinTiempo == 0 {
		c.conTiempo()
	}
	espera := 20 * time.Millisecond
	switch vuelta {
	case 1:
		espera = 2 * time.Millisecond
	case 2:
		espera = 4 * time.Millisecond
	case 3:
		espera = 8 * time.Millisecond
	case 4:
		espera = 16 * time.Millisecond
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(espera):
		return nil
	}
}

// hayTiempoLocked dice si la app no se puede suspender ahora mismo.
func (c *cerrojosTomados) hayTiempoLocked() bool {
	return !c.enFondo || c.tarea != nil || len(c.concesiones) > 0
}

func (c *cerrojosTomados) activo() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pedir != nil
}

// vigila dice si suspenderse con el cerrojo de f mataría la app.
func (c *cerrojosTomados) vigila(f *os.File) bool {
	return c.activo() && !strings.Contains(f.Name(), contenedorPrivado)
}

// interesar cuenta un interesado más hasta que se llama a lo que devuelve, una vez.
func (c *cerrojosTomados) interesar() (dejar func()) {
	c.mu.Lock()
	c.interesados++
	c.mu.Unlock()
	return c.desinteresar
}

func (c *cerrojosTomados) desinteresar() {
	c.mu.Lock()
	c.interesados--
	var terminar func()
	if c.interesados == 0 {
		terminar, c.tarea = c.tarea, nil
	}
	c.mu.Unlock()
	if terminar != nil {
		terminar()
	}
}

// intentar toma el cerrojo de f si está libre ahora. En segundo plano y sin tiempo del
// sistema cuenta como ocupado.
func (c *cerrojosTomados) intentar(ctx context.Context, f *os.File, compartido bool) (soltar func(), libre bool, err error) {
	if !c.vigila(f) {
		libre, err = intentarCerrojo(f, compartido)
		return func() { _ = f.Close() }, libre, err
	}
	dejar := c.interesar()
	c.asegurarTiempo()
	t := &cerrojoTomado{f: f}
	t.alPerder, _ = ctx.Value(claveAvisoDePerdida{}).(func())
	c.mu.Lock()
	// Se toma sin soltar c.mu (el intento no espera): si el tiempo se acaba ahora, agotado
	// lo encuentra apuntado o lo deja sin tomar.
	if c.hayTiempoLocked() {
		libre, err = intentarCerrojo(f, compartido)
	}
	if err != nil || !libre {
		c.mu.Unlock()
		dejar()
		return nil, false, err
	}
	c.tomados[t] = struct{}{}
	c.mu.Unlock()
	return func() { c.soltar(t) }, true, nil
}

func (c *cerrojosTomados) soltar(t *cerrojoTomado) {
	c.mu.Lock()
	_, tomado := c.tomados[t]
	delete(c.tomados, t)
	_ = t.f.Close() // cerrar el fichero suelta el cerrojo
	c.mu.Unlock()
	if tomado {
		c.desinteresar()
	}
}

// asegurarTiempo pide la tarea de fondo si hace falta y no la hay. La pide sin c.mu: es
// una llamada al sistema, y el aviso de que se acaba el tiempo toma c.mu en otro hilo.
func (c *cerrojosTomados) asegurarTiempo() {
	c.mu.Lock()
	if c.pedir == nil || !c.enFondo || c.sinTiempo || c.interesados == 0 || c.tarea != nil || c.pidiendo {
		c.mu.Unlock()
		return
	}
	c.pidiendo = true
	pedir := c.pedir
	c.mu.Unlock()
	terminar := pedir(nombreTareaCerrojos)
	c.mu.Lock()
	c.pidiendo = false
	var avisos []func()
	switch {
	case terminar == nil:
		c.sinTiempo = c.enFondo
		if !c.hayTiempoLocked() {
			avisos = c.perderLocked()
		}
	case c.enFondo && !c.sinTiempo && c.interesados > 0:
		c.tarea, terminar = terminar, nil
	}
	c.mu.Unlock()
	if terminar != nil {
		terminar() // mientras se pedía dejó de hacer falta
	}
	avisar(avisos)
}

func (c *cerrojosTomados) fondo() {
	c.mu.Lock()
	c.enFondo, c.sinTiempo = true, false
	c.mu.Unlock()
	c.asegurarTiempo()
}

func (c *cerrojosTomados) primerPlano() {
	c.mu.Lock()
	c.enFondo, c.sinTiempo = false, false
	terminar := c.tarea
	c.tarea = nil
	c.mu.Unlock()
	if terminar != nil {
		terminar()
	}
}

func (c *cerrojosTomados) agotado() {
	c.mu.Lock()
	c.tarea = nil // la termina quien avisa
	var avisos []func()
	var breves chan struct{}
	clear(c.concesiones)
	if c.enFondo {
		avisos = c.perderLocked()
		if c.breves > 0 {
			breves = c.sinBreves
		}
	}
	c.mu.Unlock()
	avisar(avisos)
	if breves == nil {
		return
	}
	select {
	case <-breves:
	case <-time.After(plazoBreves):
	}
}

func (c *cerrojosTomados) conTiempo() {
	c.mu.Lock()
	c.sinTiempo = false
	c.mu.Unlock()
}

func (c *cerrojosTomados) conceder() (acabar func()) {
	esta := &concesion{}
	c.mu.Lock()
	c.concesiones[esta] = struct{}{}
	c.sinTiempo = false
	c.mu.Unlock()
	return func() {
		c.mu.Lock()
		delete(c.concesiones, esta)
		var avisos []func()
		if c.sinTiempo && !c.hayTiempoLocked() {
			avisos = c.perderLocked()
		}
		c.mu.Unlock()
		avisar(avisos)
		c.asegurarTiempo()
	}
}

// perderLocked suelta todos los cerrojos tomados y devuelve a quién avisar. Los ficheros
// siguen abiertos: los cierra quien los tenía, al soltarlos.
func (c *cerrojosTomados) perderLocked() (avisos []func()) {
	c.sinTiempo = true
	for t := range c.tomados {
		soltarCerrojo(t.f)
		if t.alPerder != nil {
			avisos = append(avisos, t.alPerder)
		}
		c.interesados--
	}
	clear(c.tomados)
	return avisos
}

func avisar(avisos []func()) {
	for _, f := range avisos {
		f()
	}
}
