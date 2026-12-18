// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// Lo que puede salir mal al compartir: borrar la subida propia sin haber
// asegurado la compartida (pérdida de datos), o borrar de S3 una clave
// compartida al purgar una fila (pérdida para otra organización).
func TestCompartirBlob(t *testing.T) {
	ctx := context.Background()
	acme := tenancy.Tenant{Slug: "acme"}
	hash := "ab12"
	clave := "shared/drive/acme/" + hash

	t.Run("primera vez: copia a la clave por contenido y borra la propia", func(t *testing.T) {
		fb := &fakeBlobs{existen: map[string]bool{}}
		s := &Service{blobs: fb}
		got := s.compartirBlob(ctx, acme, "files/x/propia", hash)
		if got != clave {
			t.Fatalf("clave = %q", got)
		}
		if len(fb.copias) != 1 || fb.copias[0] != "files/x/propia→"+clave {
			t.Fatalf("copias = %v", fb.copias)
		}
		if len(fb.delKeys) != 1 || fb.delKeys[0] != "files/x/propia" {
			t.Fatalf("borrados = %v", fb.delKeys)
		}
	})

	t.Run("ya existía: no copia, solo suelta la propia", func(t *testing.T) {
		fb := &fakeBlobs{existen: map[string]bool{clave: true}}
		s := &Service{blobs: fb}
		if got := s.compartirBlob(ctx, acme, "files/x/propia", hash); got != clave {
			t.Fatalf("clave = %q", got)
		}
		if len(fb.copias) != 0 || len(fb.delKeys) != 1 {
			t.Fatalf("copias=%v borrados=%v", fb.copias, fb.delKeys)
		}
	})

	// Decisión del dueño (2026-10-16): que otra organización tenga el mismo
	// fichero no se nota. Ni la clave común de antes ni la de otra organización
	// cuentan como «ya existía»: se copia, como la primera vez.
	t.Run("lo de otra organización no cuenta: copia a la clave de la suya", func(t *testing.T) {
		fb := &fakeBlobs{existen: map[string]bool{"shared/drive/" + hash: true, "shared/drive/otra/" + hash: true}}
		s := &Service{blobs: fb}
		if got := s.compartirBlob(ctx, acme, "files/x/propia", hash); got != clave {
			t.Fatalf("clave = %q; quiero %q", got, clave)
		}
		if len(fb.copias) != 1 {
			t.Fatalf("debía copiar, porque en su organización no existía: copias = %v", fb.copias)
		}
	})

	t.Run("si la copia falla, se queda con la propia y no borra nada", func(t *testing.T) {
		fb := &fakeBlobs{existen: map[string]bool{}, copiaErr: errors.New("s3")}
		s := &Service{blobs: fb}
		if got := s.compartirBlob(ctx, acme, "files/x/propia", hash); got != "files/x/propia" {
			t.Fatalf("clave = %q", got)
		}
		if len(fb.delKeys) != 0 {
			t.Fatalf("no debía borrar la subida propia: %v", fb.delKeys)
		}
	})

	t.Run("sin hash no hay nada que compartir", func(t *testing.T) {
		fb := &fakeBlobs{}
		s := &Service{blobs: fb}
		if got := s.compartirBlob(ctx, acme, "files/x/propia", ""); got != "files/x/propia" {
			t.Fatalf("clave = %q", got)
		}
	})
}

func TestSoltarBlobNoBorraLasCompartidasEnElActo(t *testing.T) {
	ctx := context.Background()
	fb := &fakeBlobs{}
	s := &Service{blobs: fb} // sin store de mantenimiento: la compartida solo se anota
	s.soltarBlob(ctx, tenancy.Tenant{Slug: "acme"}, "files/x/propia")
	s.soltarBlob(ctx, tenancy.Tenant{Slug: "acme"}, "shared/drive/ab12")
	if len(fb.delKeys) != 1 || fb.delKeys[0] != "files/x/propia" {
		t.Fatalf("solo la propia se borra en el acto: %v", fb.delKeys)
	}
}

// anotadorAnotado guarda con qué contexto se anotó cada clave y si ya estaba
// cortado al anotar.
type anotadorAnotado struct {
	claves  []string
	ctxs    []context.Context
	cortado []error
}

func (a *anotadorAnotado) AnotarBlobCandidato(ctx context.Context, key string) error {
	a.claves = append(a.claves, key)
	a.ctxs = append(a.ctxs, ctx)
	a.cortado = append(a.cortado, ctx.Err())
	return nil
}

type claveDePrueba struct{}

// La fila que usaba una clave compartida ya se borró en otra transacción: si la
// anotación no entra, nadie la vuelve a encolar. Por eso no se corta con la petición
// que la soltó (quien vacía la papelera puede cerrar la pestaña), conserva lo que
// el contexto lleva (el log de la petición) y tiene su propio plazo de 30 s.
//
// VISTO EN ROJO (2026-12-14): anotando con el contexto de la petición, la anotación
// llegaba ya cortada (context canceled).
// VISTO EN ROJO (2026-12-14): sin plazo propio, la anotación no tenía plazo; con
// uno de 60 s, el plazo era de un minuto; sin soltarlo al volver, el contexto de la
// anotación seguía vivo.
func TestSoltarUnaCompartidaLaAnotaAunqueSeCorteLaPeticion(t *testing.T) {
	peticion, cortar := context.WithCancel(context.WithValue(context.Background(), claveDePrueba{}, "log"))
	cortar()
	a := &anotadorAnotado{}
	s := &Service{blobs: &fakeBlobs{}, candidatos: a}
	antes := time.Now()
	s.soltarBlob(peticion, tenancy.Tenant{Slug: "acme"}, "shared/drive/acme/ab12")

	if len(a.claves) != 1 || a.claves[0] != "shared/drive/acme/ab12" {
		t.Fatalf("anotadas %v", a.claves)
	}
	if a.cortado[0] != nil {
		t.Errorf("la anotación llegó cortada con la petición: %v", a.cortado[0])
	}
	ctx := a.ctxs[0]
	if ctx.Value(claveDePrueba{}) != "log" {
		t.Error("la anotación perdió lo que llevaba el contexto de la petición")
	}
	limite, ok := ctx.Deadline()
	if !ok {
		t.Fatal("la anotación no tiene plazo")
	}
	if plazo := limite.Sub(antes); plazo <= 25*time.Second || plazo > 30*time.Second+time.Second {
		t.Errorf("plazo de la anotación %v; quiero 30 s", plazo)
	}
	// Al volver, su plazo se ha soltado: no se queda un temporizador vivo.
	if ctx.Err() == nil {
		t.Error("el contexto de la anotación sigue vivo después de soltarBlob")
	}
}
