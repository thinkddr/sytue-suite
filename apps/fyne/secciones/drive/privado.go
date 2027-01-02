// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"sync"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	nucleodrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type repositorioPrivado interface {
	api.DriveData
	Initialize(context.Context) error
	Refresh(context.Context) error
	ResumeUploads(context.Context) ([]api.File, error)
	Close()
}

// avisadorPrivado es lo que la bóveda tiene que decir sin que nadie se lo pregunte.
type avisadorPrivado interface {
	OnDisplaced(func())
	SetAside(context.Context) ([]string, error)
}

var _ avisadorPrivado = (*nucleodrive.Repository)(nil)

// One immutable presenter and repository per identity. UI callbacks always retain
// their original screen; they never acquire the next account's data service.
type drivePrivado struct {
	identidad      func() (auth.IdentitySnapshot, bool)
	iniciar        func(context.Context, func(context.Context, repositorioPrivado, func(context.Context) error)) error
	cerrarPaneles  func(func())
	mostrar        func()
	reintentar     func()
	notificarClave func()
	montar         func(context.Context, repositorioPrivado) (*drive.Pantalla, error)
	bloqueado      func(bool)
	despachar      func(func())
	avisar         func(error)
	// avisarAbierta, si está, es el aviso de un fallo con la bóveda ya abierta: su
	// Drive no cargó (la importación no cuadra, la fuente volvió a `legacy` con la
	// bóveda llena…). Además de reintentar deja vaciar, como Photos y PDF
	// (cifrado.AplicacionDrive) y la web: reintentar no arregla lo guardado. La pone
	// la rama de la bóveda (seccion.go); sin ella, avisar.
	avisarAbierta func(error)
	// vaciarPara es la cuenta que confirmó «Vaciar»: la próxima puerta de ESA cuenta
	// arranca vaciando (tomarVaciado). Otra cuenta nunca lo hereda.
	vaciarPara    auth.IdentitySnapshot
	cuenta        auth.IdentitySnapshot
	dentro        bool
	ciclo         *cicloDrive
	pantalla      *drive.Pantalla
	pendientesPre []func(*drive.Pantalla)
}

type cicloDrive struct {
	ctx              context.Context
	cancel           context.CancelFunc
	validar          func(context.Context) error
	mu               sync.Mutex
	repo             repositorioPrivado
	jobs             sync.WaitGroup
	cerrado, ocupado bool // UI thread only.
	pendientes       []func(*drive.Pantalla)
	refresco         func()
	repetir          bool
}

func (c *cicloDrive) repositorio() repositorioPrivado {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.repo
}

// alHilo pasa fn al hilo de la interfaz: con despachar si lo hay (las pruebas lo
// ponen para llevar el paso), y si no con el de Fyne.
func (d *drivePrivado) alHilo(fn func()) {
	if d.despachar != nil {
		d.despachar(fn)
		return
	}
	fyne.Do(fn)
}

func (d *drivePrivado) vigente(c *cicloDrive) bool {
	owner, dentro := d.identidad()
	return c != nil && d.ciclo == c && !c.cerrado && c.ctx.Err() == nil && dentro && owner == d.cuenta && (c.validar == nil || c.validar(c.ctx) == nil)
}

func (d *drivePrivado) cambiar() {
	owner, dentro := d.identidad()
	if d.cuenta == owner && d.dentro == dentro {
		if !dentro || d.ciclo == nil || d.vigente(d.ciclo) {
			if dentro && d.pantalla == nil && d.notificarClave != nil {
				d.notificarClave()
			}
			return
		}
	}
	d.cerrar()
	if owner != d.vaciarPara || !dentro {
		// Otra cuenta, o fuera: el vaciado que confirmó la anterior no se hereda.
		d.vaciarPara = auth.IdentitySnapshot{}
	}
	d.cuenta, d.dentro = owner, dentro
	d.bloqueado(dentro)
	if !dentro {
		d.pendientesPre = nil
		return
	}
	if dentro {
		if d.iniciar == nil {
			d.pendientesPre = nil
			d.avisar(api.ErrPrivateDriveOperation)
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		c := &cicloDrive{ctx: ctx, cancel: cancel, pendientes: d.pendientesPre}
		d.pendientesPre = nil
		d.ciclo = c
		err := d.iniciar(ctx, func(bound context.Context, repo repositorioPrivado, check func(context.Context) error) {
			if !d.vigente(c) {
				return
			}
			c.ctx, c.validar = bound, check
			c.mu.Lock()
			c.repo = repo
			c.mu.Unlock()
			d.preparar(bound)
		})
		if err != nil {
			d.avisar(err)
		}
	}
}

// vaciarBoveda es la salida «Vaciar» ya confirmada: cierra lo de esta cuenta y vuelve
// a abrir su puerta vaciando (tomarVaciado). Solo si la sesión sigue siendo la de la
// cuenta que lo confirmó.
func (d *drivePrivado) vaciarBoveda() {
	owner, dentro := d.identidad()
	if !dentro || owner != d.cuenta || owner.Subject == "" {
		return
	}
	d.vaciarPara = owner
	d.reabrir()
}

// tomarVaciado dice, una sola vez, si la puerta de `scope` arranca vaciando: solo si
// es la bóveda de la cuenta que lo confirmó. Se mira con la cuenta de la puerta ya
// creada, no con la de la sesión, para que un cambio de cuenta entre medias nunca vacíe
// la bóveda de otra persona.
func (d *drivePrivado) tomarVaciado(scope storage.Scope) bool {
	pedido := d.vaciarPara
	d.vaciarPara = auth.IdentitySnapshot{}
	return pedido.Subject != "" && pedido.Subject == scope.Subject && pedido.Organization == scope.Tenant
}

// reabrir cierra lo de esta cuenta y vuelve a elegir dónde vive su Drive: tras
// pasarlo a la bóveda, o tras volver a la copia del servidor.
func (d *drivePrivado) reabrir() {
	d.cerrar()
	d.cuenta, d.dentro = auth.IdentitySnapshot{}, false
	d.cambiar()
}

func (d *drivePrivado) cerrar() {
	d.notificarClave = nil
	drain := d.retirar()
	if d.cerrarPaneles != nil {
		d.cerrarPaneles(drain)
		d.cerrarPaneles = nil
	} else if drain != nil {
		go drain()
	}
}

func (d *drivePrivado) retirar() func() {
	c := d.ciclo
	d.ciclo = nil
	if d.pantalla != nil {
		d.pantalla.Cerrar()
		d.pantalla = nil
	}
	if c == nil {
		return nil
	}
	c.cerrado = true
	if c.cancel != nil {
		c.cancel()
	}
	c.pendientes, c.refresco = nil, nil
	var once sync.Once
	return func() {
		once.Do(func() {
			c.jobs.Wait()
			if repo := c.repositorio(); repo != nil {
				repo.Close()
			}
		})
	}
}

func (d *drivePrivado) preparar(ctx context.Context) {
	c := d.ciclo
	if ctx.Err() != nil || !d.vigente(c) || c.ocupado {
		return
	}
	if d.pantalla != nil {
		d.pantalla.Recargar() //nolint:contextcheck // The presenter retains c.ctx as Vida for every request.
		return
	}
	if c.repositorio() == nil {
		if d.reintentar != nil {
			d.reintentar()
		}
		return
	}
	c.ocupado = true
	c.jobs.Go(func() { //nolint:contextcheck // Repository work uses c.ctx; dispatched UI callbacks retain their own lifecycle.
		repo := c.repositorio()
		err := repo.Initialize(c.ctx)
		d.alHilo(func() {
			if !d.vigente(c) {
				return
			}
			c.ocupado = false
			if err != nil {
				d.avisarCarga(err)
				return
			}
			p, err := d.montar(c.ctx, repo)
			if err != nil {
				d.avisarCarga(err)
				return
			}
			d.activar(c, repo, p)
		})
	})
}

// avisarCarga es el aviso de que el repositorio ya entregado no cargó: con la bóveda
// abierta, el de la bóveda (avisarAbierta), que añade «Vaciar» si el fallo es de lo
// guardado y no pasajero (cifrado.ConVaciarTrasFallo).
func (d *drivePrivado) avisarCarga(err error) {
	if d.avisarAbierta != nil {
		d.avisarAbierta(err)
		return
	}
	d.avisar(err)
}

func (d *drivePrivado) activar(c *cicloDrive, repo repositorioPrivado, p *drive.Pantalla) {
	d.pantalla = p
	p.RefrescarDatos = func(listo func()) { d.refrescar(c, listo) }
	avisa, _ := repo.(avisadorPrivado)
	if avisa != nil {
		avisa.OnDisplaced(func() {
			d.alHilo(func() {
				if d.vigente(c) {
					p.AvisarMovido()
				}
			})
		})
	}
	pendientes := c.pendientes
	c.pendientes = nil
	for _, fn := range pendientes {
		if !d.vigente(c) {
			return
		}
		fn(p)
	}
	if !d.vigente(c) {
		return
	}
	c.jobs.Go(func() {
		_, err := repo.ResumeUploads(c.ctx)
		var apartado []string
		if avisa != nil {
			apartado, _ = avisa.SetAside(c.ctx)
		}
		d.alHilo(func() {
			if !d.vigente(c) {
				return
			}
			if len(apartado) > 0 {
				p.AvisarApartado(apartado)
			}
			if d.pantalla != nil {
				d.pantalla.Recargar()
			}
			if err != nil {
				d.avisar(err)
			}
		})
	})
}

func (d *drivePrivado) refrescar(c *cicloDrive, listo func()) {
	if !d.vigente(c) {
		return
	}
	c.refresco = listo
	if c.ocupado {
		c.repetir = true
		return
	}
	c.ocupado = true
	c.jobs.Go(func() {
		err := c.repositorio().Refresh(c.ctx)
		d.alHilo(func() {
			if !d.vigente(c) {
				return
			}
			c.ocupado = false
			callback := c.refresco
			c.refresco = nil
			if err != nil {
				c.repetir = false
				d.avisar(err)
				return
			}
			if c.repetir {
				c.repetir = false
				d.refrescar(c, callback)
				return
			}
			if callback != nil {
				callback()
			}
		})
	})
}

// siLista es cuandoLista sin esperar ni abrir nada: con Drive aún sin montar (bloqueado
// o desbloqueándose), lo que se pide se pierde. Es la de las teclas que solo tienen
// sentido sobre lo que ya se ve —Escape, Supr—, que no deben pedir que se desbloquee.
func (d *drivePrivado) siLista(fn func(*drive.Pantalla)) {
	if d.vigente(d.ciclo) && d.pantalla != nil {
		fn(d.pantalla)
	}
}

func (d *drivePrivado) cuandoLista(fn func(*drive.Pantalla)) {
	c := d.ciclo
	if c == nil {
		// Llegada en frío antes de Arrancar/cambiar: retener hasta el primer montaje.
		if len(d.pendientesPre) < 32 {
			d.pendientesPre = append(d.pendientesPre, fn)
		}
		return
	}
	if !d.vigente(c) {
		return
	}
	if d.pantalla != nil {
		fn(d.pantalla)
		return
	}
	if len(c.pendientes) < 32 {
		c.pendientes = append(c.pendientes, fn)
	}
	if d.mostrar != nil {
		d.mostrar()
	}
}
