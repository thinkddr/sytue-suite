// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// ErrSesionAjena impide presentar un refresh token a otro emisor o cliente OIDC.
var ErrSesionAjena = errors.New("auth: la sesión pertenece a otro emisor o cliente OIDC")

// ErrSesionNoDisponible exige olvidar también la sesión en memoria. Un broker
// perdido, bloqueado o rechazado nunca autoriza renovar con una copia antigua.
var ErrSesionNoDisponible = ajustes.ErrSesionNoDisponible

// AlmacenSesion es la entrada estable de una sesión nativa. El nombre depende sólo
// del emisor y cliente OIDC; nunca de la app, su versión ni su ruta de instalación.
// Los productos comparten el refresh cuando usan el mismo cliente público, sin
// compartirlo con otro entorno o con clientes de audiencias distintas.
type AlmacenSesion struct {
	emisor, cliente, cuenta string
}

func (o *OIDC) Almacen() *AlmacenSesion {
	emisor, cliente := strings.TrimRight(o.Issuer, "/"), o.clientID()
	suma := sha256.Sum256([]byte(emisor + "\x00" + cliente))
	return &AlmacenSesion{emisor: emisor, cliente: cliente, cuenta: fmt.Sprintf("sesion-%x", suma[:16])}
}

// Identificador es el nombre estable, no secreto, del almacén de esta sesión.
func (a *AlmacenSesion) Identificador() string { return a.cuenta }

func (a *AlmacenSesion) pertenece(t Tokens) bool {
	return (t.Issuer == "" || strings.TrimRight(t.Issuer, "/") == a.emisor) &&
		(t.Cliente == "" || t.Cliente == a.cliente)
}

// Cargar no renueva ni abre un navegador. Los tokens sólo salen del almacén seguro
// de la plataforma, y nunca se aceptan si pertenecen a otro emisor o cliente.
func (a *AlmacenSesion) Cargar() (t Tokens, err error) {
	defer func() {
		if err != nil || t.Refresh == "" {
			if fallo := ajustes.PonerAccesoDrive("", false); fallo != nil {
				err = errors.Join(err, ErrSesionNoDisponible, fallo)
			}
		}
	}()
	if t, compartida, err := cargarCompartida(a); compartida {
		if err == nil && t.Refresh != "" && (t.Issuer != a.emisor || t.Cliente != a.cliente) {
			return Tokens{}, errors.Join(ErrSesionNoDisponible, ErrSesionAjena)
		}
		return t, err
	}
	ruta, err := a.marcaCierre()
	if err != nil {
		return Tokens{}, err
	}
	if _, err := os.Stat(ruta); err == nil {
		return Tokens{}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return Tokens{}, err
	}
	t, err = cargarCuenta(a.cuenta)
	if err == nil && t.Refresh != "" && (t.Issuer != a.emisor || t.Cliente != a.cliente) {
		return Tokens{}, ErrSesionAjena
	}
	return t, err
}

func (a *AlmacenSesion) marcaMigracion() (string, error) {
	dir, err := ajustes.Carpeta()
	return filepath.Join(dir, a.cuenta+".migrada"), err
}

func (a *AlmacenSesion) marcaCierre() (string, error) {
	dir, err := ajustes.Carpeta()
	return filepath.Join(dir, a.cuenta+".cerrada"), err
}

func (a *AlmacenSesion) marcarMigracion() error {
	ruta, err := a.marcaMigracion()
	if err != nil {
		return err
	}
	// Sólo un testigo sin secretos. Impide resucitar una copia por app después
	// del cierre compartido cuando otra app se actualiza más tarde.
	return ajustes.EscribirEntero(ruta, []byte("1\n"))
}

// Guardar es el callback de Session y Compartida. Los tokens y secretos permanecen
// en el llavero/Keystore; la marca compartida sólo avisa a los demás procesos.
func (a *AlmacenSesion) Guardar(t Tokens) (err error) {
	var errAcceso error
	defer func() {
		err = errors.Join(err, errAcceso)
		if err != nil {
			err = errors.Join(err, ajustes.PonerAccesoDrive("", false))
		}
	}()
	if !a.pertenece(t) {
		return ErrSesionAjena
	}
	identidad := (IdentitySnapshot{Issuer: a.emisor, Client: a.cliente, Subject: t.Subject, Organization: organizacionDe(t)}).IdentidadDrive()
	if err := a.prepararAccesoTrabajo(t); err != nil {
		return err
	}
	anterior, _ := ajustes.LeerAccesoDrive()
	if t.Refresh == "" || anterior.Identidad != identidad {
		if err := ajustes.PonerAccesoDrive("", false); err != nil {
			if t.Refresh != "" {
				return errors.Join(ErrSesionNoDisponible, err)
			}
			// Un fallo de la marca no impide retirar el refresh ni dejar el
			// testigo de cierre. Se comunica después de intentar ambas cosas.
			errAcceso = errors.Join(ErrSesionNoDisponible, err)
		}
	}
	if compartida, err := guardarCompartida(a, t); compartida {
		if err != nil {
			return err
		}
		// Con el broker, la marca es su generación: la época se confirma con ella.
		return errors.Join(a.publicarAccesoDrive(t), a.publicarAccesoTrabajo(t), ajustes.MarcarIdentidad(a.IdentidadWidgets(t)))
	}
	var errMarca error
	rutaCierre, errCierre := a.marcaCierre()
	if errCierre != nil && t.Refresh != "" {
		return errCierre
	}
	if t.Refresh == "" {
		// El cierre sigue siendo efectivo si el llavero no deja borrar. Una
		// copia antigua del refresh no vuelve a abrir la sesión en otra app.
		if errCierre == nil {
			errCierre = ajustes.EscribirEntero(rutaCierre, []byte("1\n"))
		}
		errMarca = a.marcarMigracion()
	} else {
		t.Issuer, t.Cliente = a.emisor, a.cliente
		t = a.conservarDesbloqueoGuardado(rutaCierre, t)
	}
	err = guardarCuenta(a.cuenta, t)
	if t.Refresh != "" && err == nil {
		errMarca = a.marcarMigracion()
		if errQuitar := os.Remove(rutaCierre); errQuitar != nil && !errors.Is(errQuitar, os.ErrNotExist) {
			errCierre = errQuitar
		}
	}
	if err == nil && errCierre == nil {
		errMarca = errors.Join(errMarca, a.publicarAccesoDrive(t), a.publicarAccesoTrabajo(t))
	}
	ajustes.MarcarSesion()
	// Después de la marca y aún bajo CerrojoSesion: la época se confirma con la marca
	// que se acaba de escribir y solo rota si ha cambiado quién (ajustes/epoca.go).
	errEpoca := ajustes.MarcarIdentidad(a.IdentidadWidgets(t))
	return errors.Join(err, errMarca, errCierre, errEpoca)
}

// IdentidadWidgets es IdentidadWidgets con el emisor y el cliente de este almacén, que
// son los que se guardan con el refresh.
func (a *AlmacenSesion) IdentidadWidgets(t Tokens) ajustes.Identidad {
	return identidadWidgets(a.emisor, a.cliente, t)
}

// Migrar conserva la sesión anterior al actualizar, una sola vez y bajo exclusión.
// Una entrada antigua sin emisor sólo se importa si quien configura la app sabe
// que éste es su entorno y cliente históricos. Nunca se prueba el token contra un
// servidor para adivinar a quién pertenece.
//
//nolint:contextcheck // Los callbacks del llavero no reciben contexto; su consulta D-Bus tiene plazo propio.
func (a *AlmacenSesion) Migrar(ctx context.Context, permitirSinEmisor bool) error {
	_, err := a.MigrarYCargar(ctx, permitirSinEmisor)
	return err
}

// MigrarYCargar ejecuta la migración (si procede) y devuelve los tokens vigentes
// bajo un único CerrojoSesion y una sola lectura del llavero/broker, ahorrando un
// ciclo completo de bloqueo + lectura al arrancar cada app nativa.
//
//nolint:contextcheck // Los callbacks del llavero no reciben contexto; su consulta D-Bus tiene plazo propio.
func (a *AlmacenSesion) MigrarYCargar(ctx context.Context, permitirSinEmisor bool) (Tokens, error) {
	return a.MigrarYCargarCon(ctx, permitirSinEmisor, (*AlmacenSesion).Cargar)
}

// MigrarYCargarCon es MigrarYCargar leyendo la cuenta a través de cargarCuentaActual
// (por defecto AlmacenSesion.Cargar), para que las pruebas que simulan un llavero
// bloqueado en plataformas sin bus de sesión sigan pasando por ese punto.
//
//nolint:contextcheck // Los callbacks del llavero no reciben contexto; su consulta D-Bus tiene plazo propio.
func (a *AlmacenSesion) MigrarYCargarCon(ctx context.Context, permitirSinEmisor bool, cargarCuentaActual func(*AlmacenSesion) (Tokens, error)) (Tokens, error) {
	soltar, err := ajustes.CerrojoSesion(ctx)
	if err != nil {
		return Tokens{}, err
	}
	defer soltar()
	return a.MigrarYCargarBajoCerrojo(permitirSinEmisor, cargarCuentaActual)
}

// MigrarYCargarBajoCerrojo permite leer también las marcas de la sesión antes
// de que otra app cambie los tokens. Quien llama debe tener ajustes.CerrojoSesion
// durante toda la operación. Para leer solo los tokens, usar MigrarYCargar.
func (a *AlmacenSesion) MigrarYCargarBajoCerrojo(permitirSinEmisor bool, cargarCuentaActual func(*AlmacenSesion) (Tokens, error)) (Tokens, error) {
	if cargarCuentaActual == nil {
		cargarCuentaActual = (*AlmacenSesion).Cargar
	}
	if compartida, err := migrarCompartida(a, permitirSinEmisor); compartida {
		if err != nil {
			return Tokens{}, err
		}
		tokens, err := cargarCuentaActual(a)
		if err != nil {
			return Tokens{}, err
		}
		return tokens, a.publicarAccesoTrabajo(tokens)
	}
	t, err := cargarCuentaActual(a)
	if err != nil {
		return Tokens{}, err
	}
	if t.Refresh != "" {
		return t, a.publicarAccesoTrabajo(t)
	}
	ruta, err := a.marcaMigracion()
	if err != nil {
		return Tokens{}, err
	}
	if _, err = os.Stat(ruta); err == nil {
		return Tokens{}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return Tokens{}, err
	}
	legada, err := cargar()
	if err != nil || legada.Refresh == "" {
		return Tokens{}, err
	}
	if !a.pertenece(legada) || (legada.Issuer == "" && !permitirSinEmisor) {
		return Tokens{}, nil
	}
	if err := a.Guardar(legada); err != nil {
		return Tokens{}, err
	}
	if err := guardar(Tokens{}); err != nil {
		return legada, err
	}
	return legada, nil
}

// conservarDesbloqueoGuardado lee la sesión vigente del almacén local sin tocar marcas de
// acceso, para que un login o renovación de la misma cuenta sin clave de desbloqueo no
// borre la clave ya guardada por otra app de la suite en la misma sesión.
func (a *AlmacenSesion) conservarDesbloqueoGuardado(rutaCierre string, t Tokens) Tokens {
	if t.Desbloqueo.valida() || t.Subject == "" {
		return t
	}
	if _, err := os.Stat(rutaCierre); err == nil {
		return t
	} else if !errors.Is(err, os.ErrNotExist) {
		return t
	}
	prev, err := cargarCuenta(a.cuenta)
	if err == nil && prev.Refresh != "" && prev.Subject == t.Subject &&
		prev.Issuer == a.emisor && prev.Cliente == a.cliente && prev.Desbloqueo.valida() {
		t.Desbloqueo = prev.Desbloqueo
	}
	return t
}

func (a *AlmacenSesion) prepararAccesoTrabajo(t Tokens) error {
	identidadTrabajo := (IdentitySnapshot{Issuer: a.emisor, Client: a.cliente, Subject: t.Subject, Organization: organizacionDe(t)}).IdentidadSesion()
	previousWork, err := ajustes.LeerAccesoSesion(a.cuenta)
	if err != nil && !errors.Is(err, os.ErrNotExist) && t.Refresh != "" {
		return errors.Join(ErrSesionNoDisponible, err)
	}
	if t.Refresh != "" && previousWork.Activo && (previousWork.Identidad != identidadTrabajo || t.adopcion) {
		if err := ajustes.PonerAccesoSesion(a.cuenta, "", false); err != nil {
			return errors.Join(ErrSesionNoDisponible, err)
		}
	}
	return nil
}
