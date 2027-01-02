// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Abrir un cuaderno cifrado una sola vez
//
// La contraseña de un cuaderno se pide la primera vez. Después lo abre el llavero de la
// suite (ADR 0100): primero lo que este equipo ya sabe, sin red, y si no lo que guarda la
// bóveda de la persona, que es lo que lo abre en un equipo nuevo tras iniciar sesión. Lo
// que se guarda es la clave ya derivada, nunca la contraseña, y el servidor no puede
// leerla.
//
// «Bloquear ahora» y el bloqueo por inactividad son para este equipo y mandan sobre el
// llavero: el cuaderno vuelve a pedir la contraseña aquí hasta que se escriba.

// Llaves es ese llavero (`cifrado.LlavesCuaderno`). Lo que devuelve ya está comprobado
// contra el testigo del cuaderno. Bloquea: siempre fuera del hilo de la interfaz.
type Llaves interface {
	DelEquipo(ctx context.Context, id string, c api.NotesCrypto) (clave []byte, cerrado bool)
	DeLaCuenta(ctx context.Context, id string, c api.NotesCrypto) []byte
	Guardar(ctx context.Context, id string, c api.NotesCrypto, clave []byte)
	Cerrar(ctx context.Context, id string, c api.NotesCrypto)
}

// Recordador es lo que hubo entre el 2026-09-24 y la ADR 0100: la clave de un cuaderno en
// el almacén seguro de UN equipo, tras Touch ID. Ya no se guarda nada así; lo que quedara
// se usa una vez —con la verificación que su dueño pidió—, pasa al llavero y se borra.
type Recordador struct {
	Motivo    string // lo que dice el diálogo del sistema, ya traducido
	Verificar func(ctx context.Context, motivo string) error
	Leer      func(cuenta string) ([]byte, error)
	Borrar    func(cuenta string) error
}

// claveRecien es la de un cuaderno que se acaba de cifrar: aún no tiene por qué existir.
type claveRecien struct {
	sal   string
	clave []byte
}

// cuentaCuaderno es la entrada del almacén seguro de la clave de un cuaderno.
func cuentaCuaderno(id string) string { return "notes-" + id }

// llaveDelEquipo busca la clave del cuaderno sin red, a la vez que se piden sus notas, y
// devuelve cómo recogerla: así el cuaderno se pinta abierto a la primera. `preguntar` dice
// que aquí no está y merece la pena buscarla en la cuenta.
func (p *Pantalla) llaveDelEquipo(ctx context.Context, id string, crudo json.RawMessage) (recoger func() (clave []byte, preguntar bool)) {
	c, ok := api.CryptoDe(crudo)
	if !ok {
		return func() ([]byte, bool) { return nil, false }
	}
	if r := p.recien.Load(); r != nil && r.sal == c.Salt && p.recien.CompareAndSwap(r, nil) {
		p.guardarLlave(id, c, r.clave) //nolint:contextcheck // guardarla no se deja a medias con esta lectura: tiene su plazo.
		return func() ([]byte, bool) { return r.clave, false }
	}
	if p.Llaves == nil {
		return func() ([]byte, bool) { return nil, false }
	}
	type hallada struct {
		clave   []byte
		cerrado bool
	}
	hecho := make(chan hallada, 1)
	go func() {
		clave, cerrado := p.Llaves.DelEquipo(ctx, id, c)
		hecho <- hallada{clave, cerrado}
	}()
	return func() ([]byte, bool) {
		select {
		case h := <-hecho:
			return h.clave, h.clave == nil && !h.cerrado
		case <-ctx.Done(): // un almacén que no contesta no retiene las notas
			return nil, false
		}
	}
}

// probarLlavero abre el cuaderno que está delante si el llavero tiene su clave: al
// cifrarlo o cambiarle la contraseña, que no vuelve a pedir sus notas.
func (p *Pantalla) probarLlavero() {
	id, crudo := p.activo.ID, bytes.Clone(p.activo.Crudo.Crypto)
	epoch, generacion := p.cryptoEpoch, p.generacionCrypto()
	p.iniciar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		clave, preguntar := p.llaveDelEquipo(ctx, id, crudo)()
		p.enHiloEsperar(func() {
			if p.activo.ID != id || !p.cryptoVigente(epoch, generacion) || !p.bloqueado {
				return
			}
			switch {
			case clave != nil:
				p.abrirCon(id, clave)
			case preguntar:
				p.buscarEnLaCuenta()
			default:
				p.pedirSiHaceFalta()
			}
		})
		clear(clave)
	})
}

// buscarEnLaCuenta trae la clave de la bóveda de la persona. Mientras, la tarjeta gira y
// la contraseña se puede escribir igual: gana lo que llegue antes.
func (p *Pantalla) buscarEnLaCuenta() {
	c, ok := api.CryptoDe(p.activo.Crudo.Crypto)
	if !ok || p.Llaves == nil || !p.hayRed() || p.buscandoLlave == p.activo.ID {
		return
	}
	id, epoch, generacion := p.activo.ID, p.cryptoEpoch, p.generacionCrypto()
	p.buscandoLlave = id
	if !p.iniciar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		clave := p.Llaves.DeLaCuenta(ctx, id, c)
		p.enHiloEsperar(func() {
			if p.buscandoLlave == id {
				p.buscandoLlave = ""
			}
			if p.activo.ID != id {
				return
			}
			if clave != nil && p.bloqueado && p.cryptoVigente(epoch, generacion) {
				if p.pideClave != nil {
					p.pideClave.Cerrar()
				}
				p.abrirCon(id, clave)
				return
			}
			p.Repintar()
			p.pedirSiHaceFalta()
		})
		clear(clave)
	}) {
		p.buscandoLlave = ""
	}
}

// pedirSiHaceFalta pide la contraseña del cuaderno que se abrió por su candado
// (abrirYDesbloquear) y que el llavero no ha podido abrir.
func (p *Pantalla) pedirSiHaceFalta() {
	if p.porCandado != "" && p.porCandado == p.activo.ID && p.bloqueado {
		p.porCandado = ""
		p.desbloquear()
	}
}

// abrirYDesbloquear es el candado del árbol. En el cuaderno abierto pide la contraseña; en
// otro, primero lo abre: el llavero puede tener ya su clave y no hay nada que preguntar.
func (p *Pantalla) abrirYDesbloquear(c Cuaderno) {
	if c.ID == p.activo.ID {
		p.desbloquear()
		return
	}
	p.abrirCuaderno(c)
	if p.activo.ID == c.ID {
		p.porCandado = c.ID
	}
}

// guardarLlave recuerda la clave recién escrita, aquí y en la cuenta, sin que nadie espere.
func (p *Pantalla) guardarLlave(id string, c api.NotesCrypto, clave []byte) {
	if p.Llaves == nil {
		return
	}
	propia := bytes.Clone(clave)
	if !p.iniciar(func() {
		defer clear(propia)
		ctx, cancelar := p.ctx()
		defer cancelar()
		p.Llaves.Guardar(ctx, id, c, propia)
	}) {
		clear(propia)
	}
}

// cerrarLlave es lo que «Bloquear ahora» le dice al llavero de este equipo.
func (p *Pantalla) cerrarLlave() {
	c, ok := api.CryptoDe(p.activo.Crudo.Crypto)
	if !ok || p.Llaves == nil || !p.activo.Cifrado {
		return
	}
	id := p.activo.ID
	p.iniciar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		p.Llaves.Cerrar(ctx, id, c)
	})
}

// conRecordada devuelve la clave que dejó el Recordador si la hay, el dueño la verifica y
// todavía abre el cuaderno. Bloquea: va en su rutina.
func (p *Pantalla) conRecordada(c api.NotesCrypto, id string) []byte {
	r := p.Recordar
	if r == nil {
		return nil
	}
	guardada, err := r.Leer(cuentaCuaderno(id))
	if err != nil || len(guardada) == 0 {
		return nil
	}
	guardada = bytes.Clone(guardada)
	ctx, cancel := p.ctx()
	defer cancel()
	if err := r.Verificar(ctx, r.Motivo); err != nil || ctx.Err() != nil || !p.vigente() {
		clear(guardada)
		return nil // canceló o no se reconoció: la contraseña
	}
	if api.ComprobarClaveNotas(c, guardada) != nil {
		clear(guardada)
		p.olvidarRecordada(id) // la contraseña se cambió: ya no vale
		return nil
	}
	return guardada
}

// olvidarRecordada borra lo que dejó el Recordador de un cuaderno.
func (p *Pantalla) olvidarRecordada(id string) {
	if p.Recordar == nil || !p.vigente() {
		return
	}
	if err := p.Recordar.Borrar(cuentaCuaderno(id)); err != nil {
		slog.Warn("notes: no se ha podido olvidar la clave del cuaderno", "error", err)
	}
}
