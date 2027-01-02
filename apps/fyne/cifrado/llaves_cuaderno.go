// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// El llavero de los cuadernos cifrados de Notepads (ADR 0100): lo que hace que abrir uno
// una vez valga para todas las apps y todos los equipos de la persona.
//
// Son dos sitios, en este orden:
//
//   - el EQUIPO: el almacén sellado que comparten las apps de la suite. Sin red y en
//     milisegundos, así que el cuaderno sale abierto a la primera. Se vacía al cerrar
//     sesión, como todo lo que no es trabajo sin enviar;
//   - la CUENTA: la bóveda de la persona (pqvault), que abre la clave de desbloqueo del
//     inicio de sesión. Es lo que trae la clave a un equipo nuevo. El servidor guarda un
//     registro cifrado que no puede leer.
//
// Nada de aquí es imprescindible: sin almacén, sin red o sin clave de desbloqueo, el
// cuaderno se abre con su contraseña, como siempre. Por eso los fallos se anotan y no se
// enseñan.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

const espacioLlavesCuaderno = "notebook-keys-v1"

// llaveGuardada es lo del equipo: la clave, o que aquí se bloqueó a propósito.
type llaveGuardada struct {
	Version int    `json:"v"`
	Clave   string `json:"key,omitempty"`
	Cerrado bool   `json:"locked,omitempty"`
}

// LlavesCuaderno es el llavero de una cuenta. Sus métodos bloquean: van fuera del hilo de
// la interfaz.
type LlavesCuaderno struct {
	scope storage.Scope
	// abrirAlmacen abre el almacén sellado de la suite; se hace una vez y se guarda.
	abrirAlmacen func() (*offline.Store, error)
	mu           sync.Mutex
	abierto      *offline.Store
	// boveda abre la bóveda de Notepads de la cuenta. Con `crear`, la estrena si no
	// existe; sin él, ErrSinBoveda.
	boveda func(ctx context.Context, crear bool) (*pqvault.Vault, error)
}

// NuevasLlavesCuaderno une el llavero a la cuenta montada.
func NuevasLlavesCuaderno(suite *sesion.Suite, cuenta Cuenta) *LlavesCuaderno {
	scope := cuenta.PrivateStorageScope()
	scope.Product = "notes"
	return &LlavesCuaderno{
		scope: scope, abrirAlmacen: sesion.Almacen,
		boveda: func(ctx context.Context, crear bool) (*pqvault.Vault, error) {
			if err := cuenta.Check(ctx); err != nil {
				return nil, err
			}
			clave, _ := suite.Sesion.Desbloqueo()
			defer clear(clave)
			// La clave es de la persona de la sesión: si entretanto ha cambiado, no se
			// prueba en la bóveda de otra.
			if quien := suite.Sesion.SnapshotIdentity(); quien.Subject != scope.Subject || quien.Organization != scope.Tenant {
				return nil, ErrPrivateResources
			}
			cfg := pqvault.Config{Scope: scope, Server: api.NewDrive(suite.URL("drive"), cuenta.HTTP(), nil), UnlockKey: clave}
			if crear {
				return pqvault.Open(ctx, cfg)
			}
			return AbrirBovedaExistenteSoloLectura(ctx, cfg)
		},
	}
}

func (l *LlavesCuaderno) almacen() (*offline.Store, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.abierto == nil {
		almacen, err := l.abrirAlmacen()
		if err != nil {
			return nil, err
		}
		l.abierto = almacen
	}
	return l.abierto, nil
}

func (l *LlavesCuaderno) dueno() string { return l.scope.Tenant + "\x00" + l.scope.Subject }

func refCuaderno(id string, c api.NotesCrypto) pqvault.NotebookKeyRef {
	return pqvault.NotebookKeyRef{ID: id, Salt: c.Salt, Iterations: c.Iterations}
}

// DelEquipo es la clave que este equipo ya tiene, comprobada, sin tocar la red. `cerrado`
// dice que aquí se bloqueó a propósito: entonces se pide la contraseña y no se busca en
// otro sitio.
func (l *LlavesCuaderno) DelEquipo(_ context.Context, id string, c api.NotesCrypto) (clave []byte, cerrado bool) {
	nombre, err := refCuaderno(id, c).Name()
	if err != nil {
		return nil, false
	}
	almacen, err := l.almacen()
	if err != nil {
		return nil, false
	}
	var guardada llaveGuardada
	hay, err := almacen.Read(l.dueno(), espacioLlavesCuaderno, nombre, &guardada)
	if err != nil || !hay || guardada.Version != 1 {
		return nil, false
	}
	if guardada.Cerrado {
		return nil, true
	}
	clave, err = base64.StdEncoding.DecodeString(guardada.Clave)
	if err != nil || api.ComprobarClaveNotas(c, clave) != nil {
		clear(clave)
		_ = almacen.Delete(l.dueno(), espacioLlavesCuaderno, nombre)
		return nil, false
	}
	return clave, false
}

// DeLaCuenta trae la clave de la bóveda de la persona, la comprueba y la deja en el
// equipo. Nil si no está o no se ha podido.
func (l *LlavesCuaderno) DeLaCuenta(ctx context.Context, id string, c api.NotesCrypto) []byte {
	boveda, err := l.boveda(ctx, false)
	if err != nil {
		l.anotar("buscar", err)
		return nil
	}
	defer boveda.Close()
	clave, hay, err := boveda.ReadNotebookKey(ctx, refCuaderno(id, c))
	if err != nil {
		l.anotar("buscar", err)
		return nil
	}
	if !hay || api.ComprobarClaveNotas(c, clave) != nil {
		clear(clave)
		return nil
	}
	l.escribir(id, c, llaveGuardada{Version: 1, Clave: base64.StdEncoding.EncodeToString(clave)}, true)
	return clave
}

// Guardar recuerda la clave aquí y en la cuenta. Quita el «bloqueado» de este equipo.
func (l *LlavesCuaderno) Guardar(ctx context.Context, id string, c api.NotesCrypto, clave []byte) {
	if api.ComprobarClaveNotas(c, clave) != nil {
		return
	}
	l.escribir(id, c, llaveGuardada{Version: 1, Clave: base64.StdEncoding.EncodeToString(clave)}, false)
	boveda, err := l.boveda(ctx, true)
	if err != nil {
		l.anotar("guardar", err)
		return
	}
	defer boveda.Close()
	if err := boveda.WriteNotebookKey(ctx, refCuaderno(id, c), clave); err != nil {
		l.anotar("guardar", err)
	}
}

// Cerrar es «Bloquear ahora»: este equipo olvida la clave y vuelve a pedir la contraseña.
// Los demás siguen como estaban.
func (l *LlavesCuaderno) Cerrar(_ context.Context, id string, c api.NotesCrypto) {
	l.escribir(id, c, llaveGuardada{Version: 1, Cerrado: true}, false)
}

// escribir deja `llave` en el equipo. Con `siAbierto`, un «bloqueado» que haya llegado
// mientras se buscaba en la cuenta se queda como está.
func (l *LlavesCuaderno) escribir(id string, c api.NotesCrypto, llave llaveGuardada, siAbierto bool) {
	nombre, err := refCuaderno(id, c).Name()
	if err != nil {
		return
	}
	almacen, err := l.almacen()
	if err == nil && !almacen.Encrypted() {
		err = offline.ErrEncryptedStore
	}
	if err == nil {
		err = almacen.Mutate(l.dueno(), espacioLlavesCuaderno, nombre, func(anterior json.RawMessage) (any, error) {
			var antes llaveGuardada
			if siAbierto && len(anterior) > 0 && json.Unmarshal(anterior, &antes) == nil && antes.Cerrado {
				return antes, nil
			}
			return llave, nil
		})
	}
	if err != nil {
		l.anotar("escribir en el equipo", err)
	}
}

// anotar deja en el registro lo que no es de esperar: no tener bóveda, no tener la clave
// de desbloqueo o irse de la pantalla son lo normal.
func (l *LlavesCuaderno) anotar(que string, err error) {
	if errors.Is(err, ErrSinBoveda) || errors.Is(err, pqvault.ErrSignin) || errors.Is(err, context.Canceled) {
		return
	}
	slog.Warn("notes: el llavero de los cuadernos no ha respondido", "operacion", que, "error", err)
}
