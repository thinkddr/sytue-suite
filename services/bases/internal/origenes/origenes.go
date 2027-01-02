// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package origenes trae a las tablas de Sytue Bases los datos de fuera (ADR 0103): une los
// conectores de la plataforma, que van a buscarlos, con el almacén, que los guarda. La red
// queda siempre fuera de las transacciones.
//
// La credencial de un origen solo existe en claro aquí y mientras dura la lectura: se guarda
// cifrada y atada al id de su fila, y ni se devuelve ni se registra.
package origenes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/connectors"
	"git.sytue.eu/sytue/one/platform/pkg/ssrfhttp"
	"git.sytue.eu/sytue/one/services/bases/internal/domain"
	"git.sytue.eu/sytue/one/services/bases/internal/store"
)

const (
	// MaxFilas son las que caben en una tabla alimentada.
	MaxFilas = 50_000
	// FilasDeMuestra son las que se leen para enseñar qué hay antes de traerlo todo.
	FilasDeMuestra = 50
	// EsperaAMano es lo que espera quien lo pide desde la pantalla.
	EsperaAMano = 45 * time.Second
	// aLaVez son las lecturas simultáneas de una réplica: cada una tiene en memoria hasta
	// 8 MiB de respuesta y lo que ocupa ya leída.
	aLaVez = 2
)

// ErrSinCifrado se da al guardar una credencial sin clave en el servidor.
var ErrSinCifrado = connectors.ErrNoCipher

// Servicio va a buscar los datos y los deja en las tablas.
type Servicio struct {
	st                   *store.Store
	sellador             *connectors.Sealer
	muestra, mano, bucle *connectors.Executor
	turno                chan struct{}
}

// Nuevo construye el servicio. `pasarela` es la raíz interna del Integration Gateway.
func Nuevo(st *store.Store, sellador *connectors.Sealer, pasarela string) *Servicio {
	// Una fila de más dice que el origen tenía más de las que caben.
	return &Servicio{
		st: st, sellador: sellador, turno: make(chan struct{}, aLaVez),
		muestra: connectors.NewExecutor(connectors.Limits{MaxRows: FilasDeMuestra, Timeout: 20 * time.Second}, pasarela),
		mano:    connectors.NewExecutor(connectors.Limits{MaxRows: MaxFilas + 1, Timeout: EsperaAMano}, pasarela),
		bucle:   connectors.NewExecutor(connectors.Limits{MaxRows: MaxFilas + 1, Timeout: 2 * time.Minute}, pasarela),
	}
}

// Entrada es lo que se escribe para conectar un origen. Credentials nil no la toca.
type Entrada struct {
	Name        string                  `json:"name"`
	Kind        connectors.Kind         `json:"kind"`
	Config      json.RawMessage         `json:"config"`
	Credentials *connectors.Credentials `json:"credentials"`
}

func (e Entrada) sanear() (nombre string, config json.RawMessage, err error) {
	if nombre, err = domain.LimpiarNombre(e.Name); err != nil {
		return "", nil, err
	}
	if !e.Kind.Valid() || e.Kind == connectors.KindBases {
		return "", nil, fmt.Errorf("%w: tipo de origen", domain.ErrInvalido)
	}
	config, err = connectors.SanitizeConfig(e.Kind, e.Config)
	return nombre, config, err
}

// Crear guarda un origen nuevo.
func (s *Servicio) Crear(ctx context.Context, a domain.Actor, base string, e Entrada) (store.Origen, error) {
	nombre, config, err := e.sanear()
	if err != nil {
		return store.Origen{}, err
	}
	o := store.Origen{ID: uuid.NewString(), BaseID: base, Name: nombre, Kind: e.Kind, Config: config}
	sellada, err := s.sellar(o.ID, e.Credentials)
	if err != nil {
		return o, err
	}
	return s.st.CrearOrigen(ctx, a, o, sellada)
}

// Cambiar edita un origen; el tipo no cambia. Si la credencial guardada pasaría a viajar a
// OTRO sitio y no se ha vuelto a escribir, se quita: quien edita no tiene por qué saberla.
func (s *Servicio) Cambiar(ctx context.Context, a domain.Actor, id string, e Entrada) (store.Origen, error) {
	return s.st.ActualizarOrigen(ctx, a, id, func(o store.Origen) (store.CambioDeOrigen, error) {
		e.Kind = o.Kind
		nombre, config, err := e.sanear()
		if err != nil {
			return store.CambioDeOrigen{}, err
		}
		c := store.CambioDeOrigen{Name: nombre, Config: config, CambiaCredencial: e.Credentials != nil}
		if c.Sellada, err = s.sellar(id, e.Credentials); err != nil {
			return c, err
		}
		if connectors.Destino(o.Kind, o.Config) != connectors.Destino(o.Kind, config) {
			c.CambiaCredencial = true
		}
		return c, nil
	})
}

// Muestra lee las primeras filas de una consulta, sin guardar nada.
func (s *Servicio) Muestra(ctx context.Context, a domain.Actor, origen string, spec json.RawMessage) (*connectors.Result, error) {
	o, sellada, err := s.st.OrigenConCredencial(ctx, a, origen)
	if err != nil {
		return nil, err
	}
	if spec, err = connectors.SanitizeSpec(o.Kind, spec); err != nil {
		return nil, err
	}
	return s.leer(ctx, s.muestra, o, sellada, spec)
}

// Pedido es qué traer a una tabla y cada cuánto.
type Pedido struct {
	Name           string          `json:"name"`
	Spec           json.RawMessage `json:"spec"`
	KeyColumn      string          `json:"key_column"`
	RefreshMinutes *int            `json:"refresh_minutes"`
}

// CrearTabla trae los datos y crea con ellos una tabla alimentada.
func (s *Servicio) CrearTabla(ctx context.Context, a domain.Actor, origen string, p Pedido) (store.TablaConCampos, store.Refresco, error) {
	o, sellada, err := s.st.OrigenConCredencial(ctx, a, origen)
	if err != nil {
		return store.TablaConCampos{}, store.Refresco{}, err
	}
	if p.Spec, err = connectors.SanitizeSpec(o.Kind, p.Spec); err != nil {
		return store.TablaConCampos{}, store.Refresco{}, err
	}
	res, err := s.leer(ctx, s.mano, o, sellada, p.Spec)
	if err != nil {
		return store.TablaConCampos{}, store.Refresco{}, err
	}
	return s.st.CrearTablaAlimentada(ctx, a, origen, p.Name, store.EntradaAlimentacion{
		Spec: p.Spec, KeyColumn: p.KeyColumn, RefreshMinutes: p.RefreshMinutes,
	}, datosDe(res))
}

// CambiarTabla cambia de qué se llena una tabla. Una consulta vacía es la que ya tenía.
func (s *Servicio) CambiarTabla(ctx context.Context, a domain.Actor, tabla string, p Pedido) (store.Alimentacion, error) {
	return s.st.CambiarAlimentacion(ctx, a, tabla, func(f store.Alimentacion) (store.EntradaAlimentacion, error) {
		e := store.EntradaAlimentacion{Spec: f.Spec, KeyColumn: p.KeyColumn, RefreshMinutes: p.RefreshMinutes}
		if len(p.Spec) == 0 {
			return e, nil
		}
		var err error
		e.Spec, err = connectors.SanitizeSpec(f.SourceKind, p.Spec)
		return e, err
	})
}

// Refrescar vuelve a pedir los datos de una tabla ahora y espera a tenerlos. En una
// aplicación conectada, `ctx` lleva la sesión de quien lo pide (connectors.WithUserToken).
func (s *Servicio) Refrescar(ctx context.Context, a domain.Actor, tabla string) (store.Refresco, error) {
	t, err := s.st.TomarRefresco(ctx, a, tabla, false)
	if err != nil {
		return store.Refresco{}, err
	}
	return s.refrescar(ctx, a, s.mano, t, tabla)
}

func (s *Servicio) refrescar(ctx context.Context, a domain.Actor, ex *connectors.Executor, t store.Tarea, tabla string) (store.Refresco, error) {
	res, err := s.leer(ctx, ex, t.Origen, t.Sellada, t.Spec)
	var r store.Refresco
	if err == nil {
		r, err = s.st.AplicarRefresco(ctx, a, t, datosDe(res))
	}
	if err == nil || errors.Is(err, store.ErrRefrescando) {
		return r, err
	}
	// Aunque quien esperaba se haya ido, el fallo se anota y la tabla queda libre.
	aparte, fin := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer fin()
	if e := s.st.FallarRefresco(aparte, a, t, Codigo(err)); e != nil {
		return r, errors.Join(err, fmt.Errorf("anotar el fallo de %s: %w", tabla, e))
	}
	return r, err
}

// RefrescarPendientes atiende las tablas a las que ya les toca y dice cuántas ha hecho. Que
// un origen no conteste no es un error del bucle: queda anotado en su tabla, a la vista de
// quien la use. Con varias réplicas, cada tabla la toma una sola (TomarRefresco).
func (s *Servicio) RefrescarPendientes(ctx context.Context) (int, error) {
	pendientes, err := s.st.RefrescosPendientes(ctx)
	if err != nil {
		return 0, err
	}
	var espera sync.WaitGroup
	var mu sync.Mutex
	hechos := 0
	var fallos error
	for _, p := range pendientes {
		espera.Go(func() {
			a := domain.Actor{Sub: store.ActorDeRefresco, Tenant: p.Tenant}
			t, err := s.st.TomarRefresco(ctx, a, p.Tabla, true)
			if err == nil {
				_, err = s.refrescar(ctx, a, s.bucle, t, p.Tabla)
			}
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				hechos++
			case errors.Is(err, store.ErrRefrescando), errors.Is(err, domain.ErrNoExiste):
				// La lleva otra réplica, o la han borrado mientras tanto.
			case Codigo(err) == codigoInterno:
				fallos = errors.Join(fallos, err)
			default:
				hechos++
			}
		})
	}
	espera.Wait()
	return hechos, fallos
}

// leer va al origen, con la credencial en claro solo durante la llamada.
func (s *Servicio) leer(ctx context.Context, ex *connectors.Executor, o store.Origen, sellada []byte, spec json.RawMessage) (*connectors.Result, error) {
	var cred connectors.Credentials
	if len(sellada) > 0 {
		claro, err := s.sellador.OpenPara(sellada, []byte(o.ID))
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(claro, &cred); err != nil {
			return nil, connectors.ErrCiphertext
		}
	}
	select {
	case s.turno <- struct{}{}:
		defer func() { <-s.turno }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return ex.ExecuteRaw(ctx, o.Kind, o.Config, cred, spec)
}

// sellar cifra la credencial, atada a la fila del origen; nil si no hay secreto que guardar.
func (s *Servicio) sellar(id string, c *connectors.Credentials) ([]byte, error) {
	if c == nil || c.Secret == "" {
		return nil, nil
	}
	claro, err := json.Marshal(c) //nolint:gosec // G117: se serializa para cifrarlo en la línea siguiente
	if err != nil {
		return nil, err
	}
	return s.sellador.SealPara(claro, []byte(id))
}

func datosDe(r *connectors.Result) store.Datos {
	d := store.Datos{Columnas: make([]domain.ColumnaDeOrigen, len(r.Columns)), Filas: r.Rows}
	for i, c := range r.Columns {
		d.Columnas[i] = domain.ColumnaDeOrigen{Name: c.Name, Type: c.Type}
	}
	if len(d.Filas) > MaxFilas {
		d.Filas, d.Cortados = d.Filas[:MaxFilas], true
	}
	return d
}

const codigoInterno = "internal"

// Codigo resume por qué ha fallado una lectura, sin nada de lo que haya dicho el origen: es
// lo que se guarda y lo que la pantalla traduce.
func Codigo(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, connectors.ErrInvalid), errors.Is(err, domain.ErrInvalido):
		return "invalid"
	case errors.Is(err, ssrfhttp.ErrBlocked), errors.Is(err, ssrfhttp.ErrInvalidURL):
		return "blocked"
	case errors.Is(err, connectors.ErrNoCipher), errors.Is(err, connectors.ErrCiphertext):
		return "credentials"
	case errors.Is(err, connectors.ErrNotAllowed):
		return "not_allowed"
	case errors.Is(err, connectors.ErrUpstream):
		return "upstream"
	case errors.Is(err, domain.ErrLimite):
		return "limit"
	case errors.Is(store.PrivateStorageError(err), store.ErrPrivateStorageFrozen):
		return "frozen"
	}
	return codigoInterno
}
