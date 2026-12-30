// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

var cuenta = storage.Scope{Tenant: "t1", Subject: "yo", Product: "contacts"}

// bien es el valor, o el fin de la prueba.
func bien[T any](v T, err error) func(testing.TB) T {
	return func(t testing.TB) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func memoria(t *testing.T, dir string) *Memoria {
	t.Helper()
	return bien(AbrirMemoria(dir, cuenta, "contacts"))(t)
}

// loteDe tiene n elementos, y subir dice cómo va cada uno.
func loteDe(n int, subir func(i int) (Resultado, error)) *Lote {
	l := &Lote{}
	for i := range n {
		l.Elementos = append(l.Elementos, Elemento{Clave: "e" + strconv.Itoa(i), Huella: "1", Nombre: "E" + strconv.Itoa(i), Subir: func(context.Context, *Memoria) (Resultado, error) {
			return subir(i)
		}})
	}
	return l
}

var sinRed = &url.Error{Op: "Get", URL: "https://x", Err: errors.New("no hay red")}

// Lo que ya subió no se vuelve a ofrecer, ni en otra ejecución; lo que falla o cambia, sí.
func TestLoSubidoNoSeVuelveAOfrecer(t *testing.T) {
	dir := t.TempDir()
	l := loteDe(3, func(i int) (Resultado, error) {
		if i == 1 {
			return Resultado{}, errors.New("esta no")
		}
		return Resultado{Destino: "d" + strconv.Itoa(i), YaEstaba: i == 2, Sin: i}, nil
	})
	parte, err := Nuevo(memoria(t, dir), l).Subir(t.Context(), nil)
	if err != nil || parte.Subidos != 1 || parte.YaEstaban != 1 || parte.Sin != 2 || len(parte.Fallidos) != 1 || parte.Fallidos[0].Nombre != "E1" || parte.Faltan != 0 {
		t.Fatalf("%+v %v", parte, err)
	}
	otra := memoria(t, dir)
	if a, ya := otra.Apunte("e0"); !ya || a.Destino != "d0" {
		t.Errorf("apunte %+v", a)
	}
	if n := Nuevo(otra, l).Pendientes(); n != 1 {
		t.Errorf("quedan %d; quiero 1", n)
	}
	l.Elementos[0].Huella = "2"
	if n := Nuevo(otra, l).Pendientes(); n != 2 {
		t.Errorf("al cambiar uno quedan %d; quiero 2", n)
	}
	// Cada cuenta tiene su memoria.
	ajena := bien(AbrirMemoria(dir, storage.Scope{Tenant: "t2", Subject: "yo"}, "contacts"))(t)
	if n := Nuevo(ajena, l).Pendientes(); n != 3 {
		t.Errorf("en otra cuenta quedan %d; quiero 3", n)
	}
}

// Una línea a medias no pierde las demás, ni se come la siguiente.
func TestLaMemoriaSobreviveAUnCorte(t *testing.T) {
	dir := t.TempDir()
	m := memoria(t, dir)
	if err := m.apuntar(Apunte{Clave: "a"}); err != nil {
		t.Fatal(err)
	}
	f := bien(os.OpenFile(m.ruta, os.O_APPEND|os.O_WRONLY, 0o600))(t)
	bien(f.WriteString(`{"c":"cor`))(t)
	_ = f.Close()
	if err := memoria(t, dir).apuntar(Apunte{Clave: "b"}); err != nil {
		t.Fatal(err)
	}
	m = memoria(t, dir)
	_, a := m.Apunte("a")
	_, b := m.Apunte("b")
	if !a || !b || len(m.apuntes) != 2 {
		t.Errorf("%+v", m.apuntes)
	}
}

// Sin red o sin sitio se para: los que quedan no se cuentan como fallos, faltan.
func TestSinRedSePara(t *testing.T) {
	for _, mal := range []error{sinRed, &api.Error{Status: http.StatusInsufficientStorage}} {
		l := loteDe(10, func(i int) (Resultado, error) {
			if i > 2 {
				return Resultado{}, mal
			}
			return Resultado{}, nil
		})
		tr := Nuevo(memoria(t, t.TempDir()), l)
		parte, err := tr.Subir(t.Context(), nil)
		if !errors.Is(err, mal) || parte.Subidos != 3 || len(parte.Fallidos) != 2 || parte.Faltan != 5 || tr.Pendientes() != 7 {
			t.Errorf("%v: %+v, quedan %d", err, parte, tr.Pendientes())
		}
	}
	if !SinSitio(&api.Error{Status: http.StatusInsufficientStorage}) || SinSitio(sinRed) {
		t.Error("SinSitio")
	}
}

// Cancelar conserva lo hecho y hace también lo de después con lo que ya está arriba.
func TestCancelarConservaLoHecho(t *testing.T) {
	ctx, parar := context.WithCancel(t.Context())
	defer parar()
	l := loteDe(5, func(i int) (Resultado, error) {
		if i == 2 {
			parar()
			return Resultado{}, context.Canceled
		}
		return Resultado{}, nil
	})
	despues := 0
	l.Despues = func(ctx context.Context) error { despues++; return ctx.Err() }
	dir := t.TempDir()
	tr := Nuevo(memoria(t, dir), l)
	parte, err := tr.Subir(ctx, nil)
	if !errors.Is(err, context.Canceled) || parte.Subidos != 2 || len(parte.Fallidos) != 0 || parte.Faltan != 3 || despues != 1 {
		t.Fatalf("%+v %v, después %d", parte, err, despues)
	}
	if n := Nuevo(memoria(t, dir), l).Pendientes(); n != 3 {
		t.Errorf("quedan %d; quiero 3", n)
	}
}

// Si no se puede apuntar lo que sube, no se sube nada: se duplicaría.
func TestSinMemoriaNoSeEmpieza(t *testing.T) {
	fichero := filepath.Join(t.TempDir(), "no-es-carpeta")
	if err := os.WriteFile(fichero, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	m := &Memoria{ruta: filepath.Join(fichero, "x.jsonl"), apuntes: map[string]Apunte{}}
	subidos := 0
	parte, err := Nuevo(m, loteDe(2, func(int) (Resultado, error) { subidos++; return Resultado{}, nil })).Subir(t.Context(), nil)
	if err == nil || subidos != 0 || parte.Faltan != 2 {
		t.Errorf("%+v %v, subidos %d", parte, err, subidos)
	}
}

// «Ahora no» vale para lo que había: en cuanto hay algo nuevo se vuelve a ofrecer.
func TestAhoraNoValeHastaQueHayAlgoNuevo(t *testing.T) {
	dir := t.TempDir()
	nada := func(int) (Resultado, error) { return Resultado{}, nil }
	tr := Nuevo(memoria(t, dir), loteDe(2, nada))
	if tr.Aplazado() {
		t.Error("aplazado sin haberlo dicho")
	}
	if err := tr.Aplazar(); err != nil {
		t.Fatal(err)
	}
	if !Nuevo(memoria(t, dir), loteDe(2, nada)).Aplazado() {
		t.Error("no recuerda «Ahora no»")
	}
	if Nuevo(memoria(t, dir), loteDe(3, nada)).Aplazado() {
		t.Error("lo nuevo no se ofrece")
	}
}

// Varios a la vez: todos suben, una vez, y el plazo es el de cada uno.
func TestVariosALaVez(t *testing.T) {
	veces := make([]int, 50)
	l := loteDe(50, func(i int) (Resultado, error) { veces[i]++; return Resultado{}, nil })
	l.ALaVez = 4
	l.Elementos[7].Plazo = time.Millisecond
	l.Elementos[7].Subir = func(ctx context.Context, _ *Memoria) (Resultado, error) {
		veces[7]++
		<-ctx.Done()
		return Resultado{}, ctx.Err()
	}
	parte, err := Nuevo(memoria(t, t.TempDir()), l).Subir(t.Context(), nil)
	if err != nil || parte.Subidos != 49 || len(parte.Fallidos) != 1 || slices.Max(veces) != 1 || slices.Min(veces) != 1 {
		t.Errorf("%+v %v %v", parte, err, veces)
	}
}

func TestUnLoteVacioNoTieneNada(t *testing.T) {
	tr := Nuevo(memoria(t, t.TempDir()), nil)
	if parte, err := tr.Subir(t.Context(), nil); tr.Pendientes() != 0 || err != nil || parte.Subidos != 0 {
		t.Errorf("%+v %v", parte, err)
	}
	tr.Cerrar()
}
