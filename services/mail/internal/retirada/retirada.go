// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package retirada quita del servidor la copia antigua del correo de quien ya lo tiene
// importado en su bóveda (ADR 0097). Las condiciones y el borrado son de
// store.RetirarFuente; aquí van el reparto, la pregunta a Drive antes de cada paso, lo
// que hay que borrar fuera de la base, lo que se le dice a la app y el aviso al Hub.
package retirada

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

const (
	// Cada es cada cuánto mira el barrido si le toca a alguna cuenta.
	Cada = 5 * time.Minute
	// cuentasPorRonda y plazoPorCuenta acotan una ronda. El reparto no devuelve la
	// misma cuenta a otra réplica antes de quince minutos, y aunque lo hiciera cada
	// paso bloquea su fila y vuelve a decidir.
	cuentasPorRonda = 20
	plazoPorCuenta  = 10 * time.Minute
)

type almacen interface {
	ReclamarRetiradas(ctx context.Context, limite int) ([]store.CuentaPorRetirar, error)
	RetirarFuente(ctx context.Context, c store.CuentaPorRetirar, drive store.BovedaDeDrive, gracia time.Duration) (store.PasoDeRetirada, error)
	TerminarRetirada(ctx context.Context, c store.CuentaPorRetirar, drive store.BovedaDeDrive, gracia time.Duration) (bool, error)
	RetirarEntradaConfirmada(ctx context.Context, c store.CuentaPorRetirar, drive store.BovedaDeDrive, gracia time.Duration) (int, error)
	EstadoDeRetirada(ctx context.Context, owner string) (store.EstadoDeRetirada, error)
}

type bovedas interface {
	Boveda(ctx context.Context, scope storage.Scope) (store.BovedaDeDrive, error)
}

// subidas borra los adjuntos subidos y nunca enviados (*objectstore.Client).
type subidas interface {
	DeletePrefix(ctx context.Context, t tenancy.Tenant, prefix string) error
}

// Retirada es el barrido y lo que la API pregunta de él.
type Retirada struct {
	Store   almacen
	Drive   bovedas
	Objetos subidas
	// Gracia son los días que espera cada condición antes de retirar; 0 lo apaga.
	Gracia time.Duration
	Log    *slog.Logger
}

// Nueva monta la retirada. Sin Drive (dirección o secreto sin configurar) no retira nada.
func Nueva(st *store.Store, drive *Drive, objetos subidas, gracia time.Duration, logger *slog.Logger) *Retirada {
	return &Retirada{Store: st, Drive: drive, Objetos: objetos, Gracia: gracia, Log: logger}
}

// apagada: sin margen o sin saber a quién preguntar por la bóveda, no se retira nada.
func (r *Retirada) apagada() bool {
	d, esDrive := r.Drive.(*Drive)
	return r.Gracia <= 0 || esDrive && d == nil
}

// Ejecutar repite Ronda hasta que se cancela ctx. Sus fallos no paran el servicio.
func (r *Retirada) Ejecutar(ctx context.Context) {
	if r.apagada() {
		r.Log.WarnContext(ctx, "mail: la copia antigua del correo no se retira: MAIL_SOURCE_RETIREMENT_GRACE está a 0 o falta DRIVE_INTERNAL_URL (o el secreto interno)",
			"margen", r.Gracia.String())
		return
	}
	t := time.NewTicker(Cada)
	defer t.Stop()
	for {
		if err := r.Ronda(ctx); err != nil && ctx.Err() == nil {
			r.Log.ErrorContext(ctx, "mail: no se pudo repartir la retirada de la copia antigua", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Ronda da los pasos que toquen a las cuentas que le toquen. Un fallo con una no para a
// las demás: se queda como estaba y vuelve en otra ronda.
func (r *Retirada) Ronda(ctx context.Context) error {
	cuentas, err := r.Store.ReclamarRetiradas(ctx, cuentasPorRonda)
	if err != nil {
		return err
	}
	for _, c := range cuentas {
		plazo, cancelar := context.WithTimeout(ctx, plazoPorCuenta)
		err := r.cuenta(plazo, c)
		cancelar()
		if err != nil && ctx.Err() == nil {
			r.Log.WarnContext(ctx, "mail: la copia antigua del correo de una cuenta no se retira en esta ronda",
				"tenant", c.Tenant, "account", c.Cuenta, "error", err)
		}
	}
	return ctx.Err()
}

func (r *Retirada) cuenta(ctx context.Context, c store.CuentaPorRetirar) error {
	// Primero la entrada sellada: no depende de la importación.
	for {
		drive, err := r.Drive.Boveda(ctx, c.Scope())
		if err != nil {
			return err
		}
		n, err := r.Store.RetirarEntradaConfirmada(ctx, c, drive, r.Gracia)
		if err != nil {
			return err
		}
		if n == 0 {
			break
		}
		r.Log.InfoContext(ctx, "mail: correo sellado ya confirmado, a borrar del almacén", "tenant", c.Tenant, "account", c.Cuenta, "n", n)
	}
	for {
		// A Drive se le pregunta otra vez antes de CADA paso. Es lo que cierra la carrera
		// con quien vacía la bóveda: desde que la retirada consta como empezada, una
		// bóveda nueva ya ve la fuente reducida, y una que se creó antes sale aquí.
		drive, err := r.Drive.Boveda(ctx, c.Scope())
		if err != nil {
			return err
		}
		paso, err := r.Store.RetirarFuente(ctx, c, drive, r.Gracia)
		if err != nil {
			return err
		}
		switch paso {
		case store.RetiradaEmpezada:
			r.anotar(ctx, c, paso)
		case store.RetiradaBorrada:
		case store.RetiradaVacia:
			return r.terminar(ctx, c, drive)
		case store.RetiradaConfirmada, store.RetiradaMarcada, store.RetiradaOlvidada:
			r.anotar(ctx, c, paso)
			return nil
		case store.RetiradaEspera, store.RetiradaTerminada:
			return nil
		}
	}
}

// terminar borra los adjuntos que se subieron y nunca se enviaron, que no tienen fila, y
// cierra la retirada. Si el almacén falla no se cierra, y la siguiente ronda repite.
func (r *Retirada) terminar(ctx context.Context, c store.CuentaPorRetirar, drive store.BovedaDeDrive) error {
	if err := r.Objetos.DeletePrefix(ctx, tenancy.Tenant{Slug: c.Tenant}, "blobs/"+c.Cuenta.String()+"/"); err != nil {
		return fmt.Errorf("retirada: adjuntos sin enviar: %w", err)
	}
	hecho, err := r.Store.TerminarRetirada(ctx, c, drive, r.Gracia)
	if err == nil && hecho {
		r.anotar(ctx, c, store.RetiradaTerminada)
	}
	return err
}

func (r *Retirada) anotar(ctx context.Context, c store.CuentaPorRetirar, paso store.PasoDeRetirada) {
	r.Log.InfoContext(ctx, "mail: retirada de la copia antigua del correo", "tenant", c.Tenant, "account", c.Cuenta, "paso", string(paso))
}

// Vista es lo que la retirada cambia de lo que ve la app de su fuente.
type Vista struct {
	// SeRetira: se borrará ese día; vaciar la bóveda aún devuelve el correo. Retirada:
	// ya no. Nunca van las dos.
	SeRetira, Retirada *time.Time
	// Reducida: la bóveda de ahora no es la que importó la fuente entera, así que solo
	// hay Filas y Cuerpos, y Envios envíos. Si es la que la importó, los recuentos son
	// los de siempre, y Envios los que tenía entonces.
	Empezada, Reducida     bool
	Filas, Cuerpos, Envios int64
}

// Vista lee por dónde va la retirada de `scope`. Empezada, hay que saber qué bóveda
// pregunta: sin Drive es un error, no un recuento que podría no ser el suyo.
func (r *Retirada) Vista(ctx context.Context, scope storage.Scope) (Vista, error) {
	e, err := r.Store.EstadoDeRetirada(ctx, scope.Subject)
	if err != nil {
		return Vista{}, err
	}
	if e.Empezada == nil && r.apagada() { // no se va a retirar, y no hay nada borrado
		return Vista{}, nil
	}
	v := Vista{Retirada: e.Marcada}
	if e.Marcada == nil && e.Confirmada != nil {
		dia := e.Confirmada.Add(r.Gracia)
		v.SeRetira = &dia
	}
	if e.Empezada == nil {
		return v, nil
	}
	drive, err := r.Drive.Boveda(ctx, scope)
	if err != nil {
		return Vista{}, err
	}
	v.Empezada, v.Reducida = true, drive.VaultID != e.Boveda
	v.Filas, v.Cuerpos, v.Envios = e.Filas, e.Cuerpos, e.Envios
	return v, nil
}

// AvisoAlHub reparte el evento de una cuenta retirada: el Hub borra los avisos de correo
// recibido que guardó en claro. Sin Hub configurado es un error, para que el evento
// espere en la bandeja en vez de darse por entregado.
func AvisoAlHub(hub *hubnotify.Client) events.Handler {
	return func(ctx context.Context, ev events.Event) error {
		var p struct {
			Subject string `json:"subject"`
		}
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return fmt.Errorf("retirada: evento ilegible: %w", err)
		}
		if hub == nil {
			return errors.New("retirada: sin Hub configurado")
		}
		return hub.CorreoRetirado(ctx, ev.Tenant, p.Subject, ev.CreatedAt)
	}
}
