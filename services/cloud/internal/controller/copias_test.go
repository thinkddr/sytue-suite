// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"compress/gzip"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// correrEn ejecuta el script del contenedor en `sh` de verdad, con /work en `dir` y las
// órdenes de `tools` por delante en el PATH.
func correrEn(t *testing.T, dir, script string, tools map[string]string, salida *string) error {
	t.Helper()
	bin := t.TempDir()
	for nombre, cuerpo := range tools {
		if err := os.WriteFile(filepath.Join(bin, nombre), []byte("#!/bin/sh\n"+cuerpo+"\n"), 0o700); err != nil { //nolint:gosec // tiene que ser ejecutable
			t.Fatal(err)
		}
	}
	cmd := exec.Command("sh", "-c", strings.ReplaceAll(script, "/work", dir)) //nolint:gosec // el script es el del producto
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"),
		"POSTGRES_PASSWORD=x", "POSTGRES_USER=app", "POSTGRES_DB=svc", "TRABAJO="+dir)
	out, err := cmd.CombinedOutput()
	*salida = string(out)
	return err
}

// Un volcado que falla tiene que hacer fallar la copia. Con `pg_dump | gzip` salía bien:
// se subía un fichero vacío como la copia del día y la retención borraba las buenas.
func TestUnVolcadoQueFallaNoEsUnaCopia(t *testing.T) {
	var salida string
	if err := correrEn(t, t.TempDir(), pgDumpScript("db"), map[string]string{
		"pg_dump": `echo "pg_dump: error: connection failed" >&2; exit 1`,
	}, &salida); err == nil {
		t.Error("el volcado falló y la copia se da por buena")
	}
}

// La restauración comprueba la copia ANTES de tocar la base, y la aplica entera o nada.
func TestRestaurarNoEmpiezaConUnaCopiaCortada(t *testing.T) {
	const fin = "--\n-- PostgreSQL database dump complete\n--\n\n\\unrestrict abc\n\n"
	for _, c := range []struct {
		nombre, sql string
		corta       bool
		ok          bool
	}{
		{"entera", "CREATE TABLE a();\n" + fin, false, true},
		{"volcado cortado", "CREATE TABLE a();\n", false, false},
		{"gzip cortado", strings.Repeat("INSERT INTO a VALUES (1);\n", 5000) + fin, true, false},
		{"vacía", "", false, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			dir := t.TempDir()
			f := filepath.Join(dir, "backup.sql.gz")
			w, err := os.Create(f)
			if err != nil {
				t.Fatal(err)
			}
			z := gzip.NewWriter(w)
			_, _ = z.Write([]byte(c.sql))
			_ = z.Close()
			_ = w.Close()
			if c.corta {
				st, _ := os.Stat(f)
				if err := os.Truncate(f, st.Size()/2); err != nil {
					t.Fatal(err)
				}
			}
			var salida string
			err = correrEn(t, dir, pgRestoreScript("db"), map[string]string{
				"psql": `echo "$@" > "$TRABAJO/orden"; cat > "$TRABAJO/sql"`,
			}, &salida)
			orden, noCorrio := os.ReadFile(filepath.Join(dir, "orden"))
			if c.ok {
				sql, _ := os.ReadFile(filepath.Join(dir, "sql"))
				if err != nil || string(sql) != c.sql {
					t.Fatalf("err = %v, psql recibió %d bytes de %d: %s", err, len(sql), len(c.sql), salida)
				}
				if !strings.Contains(string(orden), "-1 ") || !strings.Contains(string(orden), "ON_ERROR_STOP=1") {
					t.Errorf("psql %q: tiene que ir en una transacción y parar al primer error", orden)
				}
				return
			}
			if err == nil || noCorrio == nil {
				t.Errorf("err = %v y psql corrió = %v; con la copia dañada no se toca la base", err, noCorrio == nil)
			}
		})
	}
}

// Dos restauraciones seguidas ocurren las dos, y una en marcha no se corta.
func TestRestaurarOtraVez(t *testing.T) {
	cs := fake.NewSimpleClientset()
	p := newKubeProvisionerFor(cs, restoreCfg(), nil, nil)
	ctx := context.Background()
	svc := domain.ManagedService{ID: uuid.New(), Tenant: "acme", ProjectID: uuid.New(), Kind: domain.ServicePostgres}
	jobs := cs.BatchV1().Jobs("tenant-acme")
	copia := func() string {
		t.Helper()
		j, err := jobs.Get(ctx, svcResourceName(svc)+"-pg-restore", metav1.GetOptions{})
		if err != nil {
			t.Fatalf("Job de restauración: %v", err)
		}
		return j.Spec.Template.Spec.InitContainers[0].Env[0].Value
	}
	for _, b := range []string{"20260720T030000Z.sql.gz", "20260721T030000Z.sql.gz"} {
		if err := p.RestorePostgres(ctx, svc, b); err != nil {
			t.Fatalf("RestorePostgres(%s): %v", b, err)
		}
		if !strings.HasSuffix(copia(), b) {
			t.Errorf("se restaura %q, se pidió %q", copia(), b)
		}
	}
	j, _ := jobs.Get(ctx, svcResourceName(svc)+"-pg-restore", metav1.GetOptions{})
	j.Status.Active = 1
	if _, err := jobs.Update(ctx, j, metav1.UpdateOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := p.RestorePostgres(ctx, svc, "20260722T030000Z.sql.gz"); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("err = %v; con una restauración en marcha se esperaba ErrConflict", err)
	}
	if !strings.HasSuffix(copia(), "20260721T030000Z.sql.gz") {
		t.Error("se cortó la restauración que estaba en marcha")
	}
}
