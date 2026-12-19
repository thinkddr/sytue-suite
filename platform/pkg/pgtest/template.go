// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package pgtest

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// noTemplateEnv desactiva el caché de plantillas si se necesita depurar
// migraciones en cada llamada a Start.
const noTemplateEnv = "PGTEST_NO_TEMPLATE"

type templateKey struct {
	dsnBase string
	dir     string
	digest  string
}

type templateEntry struct {
	once    sync.Once
	cloneMu sync.Mutex
	name    string
	err     error
}

var (
	templatesMu    sync.Mutex
	templatesCache = map[templateKey]*templateEntry{}
)

// schemaDigest calcula una huella determinista del árbol de migraciones bajo
// dir (fs.WalkDir recorre las entradas en orden lexicográfico). Así cada esquema
// distinto obtiene su propia base plantilla sin colisiones.
func schemaDigest(fsys fs.FS, dir string) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(h, "%s:%d\n", p, len(data))
		_, _ = h.Write(data)
		_, _ = h.Write([]byte{'\n'})
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("pgtest: huella de migraciones (%s): %w", dir, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// obtenerPlantilla devuelve (o crea una sola vez por proceso) una base ya
// migrada con el rol de aplicación y sus permisos listos, lista para clonar con
// CREATE DATABASE ... TEMPLATE.
func obtenerPlantilla(ctx context.Context, dsnBase string, fsys fs.FS, dir string) (*templateEntry, error) {
	digest, err := schemaDigest(fsys, dir)
	if err != nil {
		return nil, err
	}
	key := templateKey{dsnBase: dsnBase, dir: dir, digest: digest}

	templatesMu.Lock()
	entry, ok := templatesCache[key]
	if !ok {
		entry = &templateEntry{}
		templatesCache[key] = entry
	}
	templatesMu.Unlock()

	entry.once.Do(func() {
		tplCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Minute)
		defer cancel()
		entry.name, entry.err = crearPlantilla(tplCtx, dsnBase, fsys, dir)
	})
	if entry.err != nil {
		templatesMu.Lock()
		if templatesCache[key] == entry {
			delete(templatesCache, key)
		}
		templatesMu.Unlock()
		return nil, entry.err
	}
	return entry, nil
}

func crearPlantilla(ctx context.Context, dsnBase string, fsys fs.FS, dir string) (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("pgtest: nombre de plantilla: %w", err)
	}
	name := "pgtest_tpl_" + hex.EncodeToString(b[:])
	dsn, terminate, err := crearBase(ctx, dsnBase, name)
	if err != nil {
		return "", err
	}
	if err := execPrivileged(ctx, dsn, appRoleCreate); err != nil {
		terminate()
		return "", err
	}
	if err := pg.MigrateUp(fsys, dir, dsn); err != nil {
		terminate()
		return "", fmt.Errorf("pgtest: migrar plantilla: %w", err)
	}
	if err := execPrivileged(ctx, dsn, appRoleGrants); err != nil {
		terminate()
		return "", err
	}
	if err := desconectarPlantilla(ctx, dsnBase, name); err != nil {
		terminate()
		return "", err
	}
	return name, nil
}

// desconectarPlantilla cierra cualquier sesión rezagada sobre la plantilla antes
// de ofrecerla a CREATE DATABASE ... TEMPLATE (PostgreSQL exige cero conexiones).
func desconectarPlantilla(ctx context.Context, dsnBase, name string) error {
	admin, err := pgx.Connect(ctx, dsnBase)
	if err != nil {
		return fmt.Errorf("pgtest: conectar admin para cerrar plantilla: %w", err)
	}
	defer func() { _ = admin.Close(ctx) }()
	_, err = admin.Exec(ctx,
		`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`,
		name)
	if err != nil {
		return fmt.Errorf("pgtest: desconectar sesiones de plantilla %s: %w", name, err)
	}
	return nil
}

// startConPlantilla clona una base ya migrada desde la plantilla del proceso y
// abre el pool con el rol de aplicación (NOSUPERUSER + NOBYPASSRLS).
func startConPlantilla(ctx context.Context, dsnBase, base string, fsys fs.FS, dir string) (*Harness, error) {
	tpl, err := obtenerPlantilla(ctx, dsnBase, fsys, dir)
	if err != nil {
		return nil, err
	}
	dsn, terminate, err := clonarBase(ctx, dsnBase, base, tpl)
	if err != nil {
		return nil, err
	}
	return conectarPool(ctx, dsn, nil, terminate)
}

func clonarBase(ctx context.Context, dsnBase, base string, tpl *templateEntry) (string, func(), error) {
	tpl.cloneMu.Lock()
	defer tpl.cloneMu.Unlock()

	admin, err := pgx.Connect(ctx, dsnBase)
	if err != nil {
		return "", nil, fmt.Errorf("pgtest: conectar a PGTEST_DSN: %w", err)
	}
	stmt := `CREATE DATABASE ` + pgx.Identifier{base}.Sanitize() + ` TEMPLATE ` + pgx.Identifier{tpl.name}.Sanitize()
	var createErr error
	for intento := range 8 {
		_, createErr = admin.Exec(ctx, stmt)
		if createErr == nil {
			break
		}
		// 55006: source database is being accessed by other users (sesión recién cerrada).
		if pgErr, ok := errors.AsType[*pgconn.PgError](createErr); !ok || pgErr.Code != "55006" || intento == 7 {
			break
		}
		time.Sleep(time.Duration(intento+1) * 25 * time.Millisecond)
	}
	_ = admin.Close(ctx)
	if createErr != nil {
		return "", nil, fmt.Errorf("pgtest: clonar base %s desde plantilla %s: %w", base, tpl.name, createErr)
	}

	dsn, err := conBaseDeDatos(dsnBase, base)
	if err != nil {
		return "", nil, err
	}
	return dsn, destructorDeBase(ctx, dsnBase, base), nil
}

func usarPlantilla(dsnBase string) bool {
	return dsnBase != "" && os.Getenv(traspasoSQLEnv) == "" && os.Getenv(noTemplateEnv) == ""
}
