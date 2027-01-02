// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

func instalar(ctx context.Context, ruta string) error {
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		return err
	}
	return instalarEn(ctx, ruta, exe, relanzar)
}

// instalarEn es [poner] para una sola, con la persona delante: si la carpeta no es suya, le
// deja el paquete extraído con su instalador. `abrir` se llama con el ejecutable ya nuevo.
func instalarEn(ctx context.Context, ruta, exe string, abrir func(string)) error {
	err := poner(ctx, ruta, []string{exe})
	if errors.Is(err, ErrSinPermiso) {
		return extraerYEnsenar(ctx, ruta)
	}
	if err == nil && abrir != nil {
		abrir(exe)
	}
	return err
}

// poner saca de `ruta` (el .tar.xz del bundle) los ejecutables nuevos y pone cada uno en lugar
// del instalado. Se extraen, todos de una pasada, en una carpeta junto al primero para que el
// cambio sea un rename en el mismo disco, atómico.
func poner(ctx context.Context, ruta string, destinos []string) error {
	tmp, err := os.MkdirTemp(filepath.Dir(destinos[0]), ".sytue-actualizar-")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSinPermiso, err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	nombres := make([]string, len(destinos))
	for i, d := range destinos {
		nombres[i] = filepath.Base(d)
	}
	nuevos, err := extraerEjecutables(ctx, ruta, tmp, nombres)
	if len(nuevos) == 0 {
		return err
	}
	var fallos []error
	for _, d := range destinos {
		nuevo, ok := nuevos[filepath.Base(d)]
		if !ok {
			fallos = append(fallos, fmt.Errorf("escritorio: el paquete no trae %s", filepath.Base(d)))
			continue
		}
		if err := os.Chmod(nuevo, 0o755); err != nil { //nolint:gosec // es un ejecutable
			fallos = append(fallos, err)
			continue
		}
		if err := os.Rename(nuevo, d); err != nil {
			fallos = append(fallos, err)
		}
	}
	return errors.Join(fallos...)
}

// destinoDe: en Linux se cambia el propio ejecutable, si su carpeta es de la persona.
func destinoDe(exe string) (string, bool) {
	return exe, unix.Access(filepath.Dir(exe), unix.W_OK) == nil
}

// hermanasDe son los `sytue-<app>` de la carpeta de `exe`, sin contarlo. Su versión no la
// dice nada en Linux (el ejecutable no la lleva aparte): quien llama supone la de esta.
func hermanasDe(exe string) []Hermana {
	candidatas, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), "sytue-*"))
	var out []Hermana
	for _, c := range candidatas {
		info, err := os.Stat(c)
		if c == exe || err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o100 == 0 {
			continue
		}
		if app := AppDeEjecutable(c); app != "" {
			out = append(out, Hermana{App: app, Destino: c})
		}
	}
	return out
}

func instalarHermana(ctx context.Context, ruta, destino string) error {
	return instalarEn(ctx, ruta, destino, nil)
}

// extraerEjecutables saca de `ruta` SOLO los ejecutables `nombres` y dice dónde ha quedado
// cada uno. El bundle los lleva en `sytue-<bundle>/bin/` y el paquete suelto de Fyne de antes,
// en `sytue-<app>/usr/local/bin/`: se pide `*/bin/<nombre>` y vale para los dos. Sacar el
// bundle entero por cada app que se pone serían trece copias de cientos de megas junto
// al ejecutable. Si falta alguno, vuelven los demás (y sin ninguno, el error).
func extraerEjecutables(ctx context.Context, ruta, dir string, nombres []string) (map[string]string, error) {
	args := append(make([]string, 0, 5+len(nombres)), "-xJf", ruta, "-C", dir, "--wildcards")
	for _, n := range nombres {
		args = append(args, "*/bin/"+n)
	}
	salida, err := exec.CommandContext(ctx, "tar", args...).CombinedOutput()
	if err != nil {
		err = fmt.Errorf("escritorio: el paquete no trae %s: %w: %s", strings.Join(nombres, ", "), err, salida)
		if ctx.Err() != nil {
			return nil, err // a medias: ninguno es de fiar
		}
	}
	nuevos := map[string]string{}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && slices.Contains(nombres, d.Name()) && filepath.Base(filepath.Dir(p)) == "bin" {
			nuevos[d.Name()] = p
		}
		return nil
	})
	if len(nuevos) == 0 && err == nil {
		err = fmt.Errorf("escritorio: el paquete no trae %s", strings.Join(nombres, ", "))
	}
	return nuevos, err
}

// extraer desempaqueta el .tar.xz con el `tar` del sistema, que en cualquier escritorio
// de Linux trae xz: la biblioteca estándar no lo descomprime y no vale una dependencia
// para esto.
func extraer(ctx context.Context, ruta, dir string) error {
	salida, err := exec.CommandContext(ctx, "tar", "-xJf", ruta, "-C", dir).CombinedOutput()
	if err != nil {
		return fmt.Errorf("escritorio: tar: %w: %s", err, salida)
	}
	return nil
}

// extraerYEnsenar deja el paquete extraído en la carpeta temporal y la abre: dentro va
// el instalador del bundle, `sudo ./instalar.sh`.
func extraerYEnsenar(ctx context.Context, ruta string) error {
	dir, err := os.MkdirTemp("", "sytue-actualizar-")
	if err != nil {
		return err
	}
	if err := extraer(ctx, ruta, dir); err != nil {
		return errors.Join(err, os.RemoveAll(dir))
	}
	return exec.CommandContext(ctx, "xdg-open", dir).Start()
}

// relanzar abre la app nueva cuando esta ya ha salido: dos segundos es lo que tarda en
// soltar su enchufe de instancia única, y sin esperar la nueva vería a la vieja viva,
// le pasaría el testigo y saldría (`sesion.Traer`).
//
// ponytail: una espera fija; se releva esperando a que el enchufe deje de contestar.
func relanzar(exe string) {
	cmd := exec.CommandContext(context.Background(), "/bin/sh", "-c", `sleep 2; exec "$0"`, exe) //nolint:contextcheck,gosec // tiene que sobrevivir a esta app; el ejecutable es el propio y va como argumento, no en la orden
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	_ = cmd.Start()
}

// volverAAbrir es [VolverAAbrir]. Una AppImage se abre por el fichero que la persona tiene
// (`$APPIMAGE`): el ejecutable de dentro vive en un montaje que se va con el proceso.
func volverAAbrir() error {
	exe := os.Getenv("APPIMAGE")
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return err
		}
	}
	relanzar(exe)
	return nil
}
