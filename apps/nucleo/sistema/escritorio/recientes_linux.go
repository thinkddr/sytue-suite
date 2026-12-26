// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// recientesMu: dos ficheros abiertos a la vez no se pisan. Entre programas no hay cerrojo
// común, y GTK tampoco lo tiene.
var recientesMu sync.Mutex

// topeRecientes es el tamaño a partir del que no se lee: GTK guarda mil entradas.
const topeRecientes = 16 << 20

func apuntarReciente(ruta, tipoMIME string) error {
	if recientesApagados() {
		return ErrNoDisponible
	}
	quien, err := estaApp()
	if err != nil {
		return err
	}
	return cambiarRecientes(func(lista []byte) ([]byte, error) {
		return conReciente(lista, ruta, tipoMIME, quien, time.Now())
	})
}

func recientes() []string {
	quien, err := estaApp()
	if err != nil {
		return nil
	}
	lista, err := leerRecientes()
	if err != nil {
		return nil
	}
	return recientesDe(lista, quien.nombre)
}

func olvidarRecientes() error {
	quien, err := estaApp()
	if err != nil {
		return err
	}
	return cambiarRecientes(func(lista []byte) ([]byte, error) {
		if len(lista) == 0 {
			return nil, nil
		}
		return sinRecientesDe(lista, quien.nombre)
	})
}

// estaApp se nombra por su ejecutable, que es lo que hay que ejecutar para abrirlo otra vez.
func estaApp() (appReciente, error) {
	exe, err := os.Executable()
	return appReciente{nombre: filepath.Base(exe), orden: exe}, err
}

func rutaRecientes() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return filepath.Join(d, "recently-used.xbel"), nil
	}
	casa, err := os.UserHomeDir()
	return filepath.Join(casa, ".local", "share", "recently-used.xbel"), err
}

// leerRecientes devuelve la lista, vacía si aún no hay ninguna.
func leerRecientes() ([]byte, error) {
	ruta, err := rutaRecientes()
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(ruta)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, err
	case !fi.Mode().IsRegular() || fi.Size() > topeRecientes || fi.Mode().Perm()&0o200 == 0:
		// Dejarla de solo lectura, o con una carpeta en su sitio, es la forma de siempre de
		// decir que no se quieren recientes.
		return nil, ErrNoDisponible
	}
	return os.ReadFile(ruta) //nolint:gosec // G304: la lista de recientes de la carpeta XDG de la persona
}

// cambiarRecientes la escribe en un temporal al lado y la pone de una vez: otro programa que
// la lea a la vez ve la vieja o la nueva, nunca media.
func cambiarRecientes(cambio func([]byte) ([]byte, error)) error {
	recientesMu.Lock()
	defer recientesMu.Unlock()
	lista, err := leerRecientes()
	if err != nil {
		return err
	}
	nueva, err := cambio(lista)
	if err != nil || nueva == nil {
		return err
	}
	ruta, err := rutaRecientes()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(ruta), ".recently-used.*") // 0600, como la deja GTK
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(nueva)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), ruta)
}

// recientesApagados es Privacidad → Historial de archivos de GNOME, que lo publica el portal
// de ajustes: con él quitado no se apunta nada, como en cualquier programa de GTK.
func recientesApagados() bool {
	conn, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	var v dbus.Variant
	err = llamar(conn.Object(portalNombre, portalRuta), "org.freedesktop.portal.Settings.ReadOne",
		"org.gnome.desktop.privacy", "remember-recent-files").Store(&v)
	recordar, es := v.Value().(bool)
	return err == nil && es && !recordar
}
