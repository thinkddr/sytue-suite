// SPDX-License-Identifier: Apache-2.0
package rooms

import (
	"context"
	"errors"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

type estadoActividad struct {
	at      int64
	offset  int
	cuentas map[string]int
}

func (e *estadoActividad) cambio(a api.ExternalChatActivity) bool {
	if e.cuentas == nil || a.At-e.at > int64(5*time.Minute/time.Millisecond) {
		e.cuentas = map[string]int{}
	}
	aviso := a.Incoming
	for id, n := range a.Unread {
		if antes, ok := e.cuentas[id]; ok && n > antes {
			aviso = true
		}
		e.cuentas[id] = n
	}
	aviso = aviso && e.at != 0
	e.at, e.offset = a.At, a.Offset
	return aviso
}

func (sa *Sala) detenerAvisosExternos() {
	if sa.pararAvisosExternos != nil {
		sa.pararAvisosExternos()
		sa.pararAvisosExternos = nil
	}
}

func (sa *Sala) silenciarExternos() bool {
	return !sa.enFondo || sa.directosCallados || (sa.AvisarSistema == nil && sa.AvisarExterno == nil) || sa.AvisosEnPausa() || EnNoMolestar(sa.prefsAviso, sa.ahora()) || noMolestar()
}

// El sondeo en segundo plano cubre todas las cuentas también cuando la ventana
// se quedó en el selector de servicios. No lee los textos ni el historial.
func (sa *Sala) iniciarAvisosExternos() {
	if sa.ctx == nil || sa.CuentasApps == nil || (sa.AvisarSistema == nil && sa.AvisarExterno == nil) || sa.pararAvisosExternos != nil || sa.directosCallados {
		return
	}
	ctx, cancel := context.WithCancel(sa.ctx)
	sa.pararAvisosExternos = cancel
	cliente := sa.CuentasApps
	estados := map[claveActividad]*estadoActividad{}
	var comprobar func()
	comprobar = func() {
		if ctx.Err() != nil {
			return
		}
		if sa.silenciarExternos() {
			clear(estados)
			programarAvisos(ctx, time.Minute, comprobar)
			return
		}
		pedirEn(ctx, sa, func(ctx context.Context) (resultadoAvisos, error) {
			return consultarAvisosExternos(ctx, cliente, estados)
		}, func(resultado resultadoAvisos, err error) {
			demora := resultado.demora

			if ctx.Err() != nil {
				return
			}
			if err != nil {
				demora = max(demora, time.Minute)
			}
			if len(resultado.proveedores) > 0 {
				// El flujo del Hub comparte esta consulta y suele llegar primero.
				// Darle tiempo a entrar en la campana antes del aviso de respaldo.
				programarAvisos(ctx, 2*time.Second, func() {
					if ctx.Err() == nil {
						sa.notificarDirectosExternos(resultado.proveedores)
					}
				})
			}
			programarAvisos(ctx, demora, comprobar)
		})
	}
	comprobar()
}

func (sa *Sala) notificarDirectosExternos(proveedores []avisoDirectoExterno) {
	if sa.silenciarExternos() {
		return
	}
	avisados := map[string]bool{}
	for _, aviso := range proveedores {
		id := aviso.proveedor
		nombre := nombreServicioExterno(id)
		if nombre == "" || avisados[id] {
			continue
		}
		avisados[id] = true
		cuerpo := sa.P.T.T("notify.newMessage", nil)
		if sa.AvisarExterno == nil {
			sa.AvisarSistema(nombre, cuerpo)
			continue
		}
		yo, org := sa.Yo, sa.org()
		generacion := ""
		if sa.GeneracionSesion != nil {
			generacion = sa.GeneracionSesion()
		}
		sa.AvisarExterno(id, nombre, cuerpo, time.UnixMilli(aviso.desde), func() {
			if !sa.arrancada || sa.ctx == nil || sa.ctx.Err() != nil || sa.Yo != yo || sa.org() != org {
				return
			}
			if sa.GeneracionSesion != nil && (generacion == "" || sa.GeneracionSesion() != generacion) {
				return
			}
			sa.AbrirServicioPorEnlace(api.DestinoServicioRooms{Servicio: id, Organizacion: org})
		})
	}
}

type (
	claveActividad      struct{ instancia, cuenta string }
	avisoDirectoExterno struct {
		proveedor string
		desde     int64
	}
	resultadoAvisos struct {
		proveedores []avisoDirectoExterno
		demora      time.Duration
	}
)

func consultarAvisosExternos(ctx context.Context, cliente *api.Integraciones, estados map[claveActividad]*estadoActividad) (resultadoAvisos, error) {
	demora := 30 * time.Second
	var avisos []avisoDirectoExterno
	datos, err := cliente.ExternalChatAccounts(ctx)
	if err != nil {
		return resultadoAvisos{}, err
	}
	activas := map[claveActividad]bool{}
	for _, a := range datos.Items {
		if !a.Connected || ctx.Err() != nil {
			continue
		}
		desactivada := false
		for _, p := range datos.Providers {
			if p.Provider == a.Provider && p.DisabledByOrg {
				desactivada = true
			}
		}
		if desactivada {
			continue
		}
		k := claveActividad{a.InstanceID, a.AccountID}
		activas[k] = true
		if estados[k] == nil {
			estados[k] = &estadoActividad{}
		}
		e := estados[k]
		pagina, err := cliente.ExternalActivity(ctx, a.InstanceID, e.at, e.offset)
		if err != nil {
			demora = max(demora, time.Minute)
			var fallo *api.Error
			if errors.As(err, &fallo) {
				demora = max(demora, fallo.RetryAfter())
			}
			continue
		}
		desde := e.at
		if e.cambio(pagina) {
			avisos = append(avisos, avisoDirectoExterno{proveedor: a.Provider, desde: desde})
		}
	}
	for k := range estados {
		if !activas[k] {
			delete(estados, k)
		}
	}
	if len(activas) == 0 {
		demora = 5 * time.Minute
	}
	return resultadoAvisos{avisos, demora}, nil
}

func programarAvisos(ctx context.Context, d time.Duration, fn func()) {
	go func() {
		select {
		case <-ctx.Done():
		case <-time.After(d):
			fyne.Do(fn)
		}
	}()
}
