// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// iosFingido es lo que hace iOS con las tareas de fondo de los cerrojos.
type iosFingido struct {
	pedidas, terminadas atomic.Int32
	niega               atomic.Bool
}

func (i *iosFingido) abiertas() int32 { return i.pedidas.Load() - i.terminadas.Load() }

func fingirIOS(t *testing.T) *iosFingido {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	i := &iosFingido{}
	AlSostenerCerrojo(func(string) func() {
		if i.niega.Load() {
			return nil
		}
		i.pedidas.Add(1)
		return func() { i.terminadas.Add(1) }
	})
	t.Cleanup(func() {
		AppEnPrimerPlano()
		AlSostenerCerrojo(nil)
	})
	return i
}

func ficheroDeCerrojo(t *testing.T, ruta string) *os.File {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// libreParaOtro dice si otro proceso podría tomar ahora el cerrojo de ruta.
func libreParaOtro(t *testing.T, ruta string) bool {
	t.Helper()
	f := ficheroDeCerrojo(t, ruta)
	defer func() { _ = f.Close() }()
	libre, err := intentarCerrojo(f, false)
	if err != nil {
		t.Fatal(err)
	}
	return libre
}

func tomarDe(t *testing.T, ctx context.Context, ruta string) func() { //nolint:revive // t primero, como en las demás ayudas
	t.Helper()
	soltar, err := CerrojoFichero(ctx, ficheroDeCerrojo(t, ruta))
	if err != nil {
		t.Fatal(err)
	}
	return soltar
}

func TestElCerrojoPideTiempoDeFondoHastaSoltarse(t *testing.T) {
	ios := fingirIOS(t)
	soltar, err := Cerrojo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if ios.pedidas.Load() != 0 {
		t.Fatal("en primer plano no hay nada que pedir")
	}
	AppEnFondo()
	if ios.abiertas() != 1 {
		t.Fatalf("al fondo con el cerrojo tomado: %d tareas", ios.abiertas())
	}
	soltar()
	if ios.abiertas() != 0 {
		t.Fatal("soltado el cerrojo, la tarea de fondo sigue")
	}
	// Y uno que se toma ya en segundo plano.
	if soltar, err = Cerrojo(t.Context()); err != nil {
		t.Fatal(err)
	}
	if ios.abiertas() != 1 {
		t.Fatal("tomado en segundo plano sin pedir tiempo")
	}
	AppEnPrimerPlano()
	if ios.abiertas() != 0 {
		t.Fatal("de vuelta, la tarea de fondo sobra")
	}
	soltar()
	pedidas := ios.pedidas.Load()
	AlSostenerCerrojo(nil)
	AppEnFondo()
	soltar, err = Cerrojo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	soltar()
	if ios.pedidas.Load() != pedidas {
		t.Fatal("sin gancho no se pide nada")
	}
}

// Cualquier cerrojo de la suite vale para que iOS mate la app, no solo los de la sesión.
func TestTodosLosCerrojosDeLaSuitePidenTiempo(t *testing.T) {
	ios := fingirIOS(t)
	const almacen = testSessionStore
	identidad := strings.Repeat("a", 64)
	if err := PonerAccesoSesion(almacen, identidad, true); err != nil {
		t.Fatal(err)
	}
	acceso, err := LeerAccesoSesion(almacen)
	if err != nil {
		t.Fatal(err)
	}
	fichero := filepath.Join(t.TempDir(), "uno.cerrojo")
	for nombre, tomar := range map[string]func(context.Context) (func(), error){
		"suite":   Cerrojo,
		"sesion":  CerrojoSesion,
		"cierre":  func(ctx context.Context) (func(), error) { return CerrojoCierreSesion(ctx, almacen, acceso) },
		"trabajo": func(ctx context.Context) (func(), error) { return CerrojoTrabajoSesion(ctx, almacen, acceso, false) },
		"trabajo exclusivo": func(ctx context.Context) (func(), error) {
			return CerrojoTrabajoSesion(ctx, almacen, acceso, true)
		},
		"fichero": func(ctx context.Context) (func(), error) {
			return CerrojoFichero(ctx, ficheroDeCerrojo(t, fichero))
		},
		"fichero compartido": func(ctx context.Context) (func(), error) {
			return CerrojoFicheroCompartido(ctx, ficheroDeCerrojo(t, fichero))
		},
	} {
		AppEnPrimerPlano()
		soltar, err := tomar(t.Context())
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		AppEnFondo()
		if ios.abiertas() != 1 {
			t.Errorf("%s: la app se suspendería con él tomado", nombre)
		}
		soltar()
		if ios.abiertas() != 0 {
			t.Errorf("%s: soltado, la tarea de fondo sigue", nombre)
		}
	}
}

// Varios a la vez llevan una sola tarea, hasta el último.
func TestVariosCerrojosCompartenLaTareaDeFondo(t *testing.T) {
	ios := fingirIOS(t)
	dir := t.TempDir()
	uno := tomarDe(t, t.Context(), filepath.Join(dir, "uno"))
	dos := tomarDe(t, t.Context(), filepath.Join(dir, "dos"))
	AppEnFondo()
	tres := tomarDe(t, t.Context(), filepath.Join(dir, "tres"))
	if ios.pedidas.Load() != 1 {
		t.Fatalf("%d tareas para tres cerrojos", ios.pedidas.Load())
	}
	uno()
	uno() // soltar dos veces no cuenta dos
	tres()
	if ios.abiertas() != 1 {
		t.Fatal("queda uno tomado y la tarea ya ha acabado")
	}
	dos()
	if ios.abiertas() != 0 {
		t.Fatal("sin cerrojos, la tarea sobra")
	}
}

func TestAlAgotarseElTiempoNoQuedaNingunCerrojo(t *testing.T) {
	ios := fingirIOS(t)
	dir := t.TempDir()
	ruta, otra := filepath.Join(dir, "uno"), filepath.Join(dir, "dos")
	trabajo, cancelar := context.WithCancel(t.Context())
	defer cancelar()
	soltar := tomarDe(t, ConAvisoDePerdida(trabajo, cancelar), ruta)
	sinAviso := tomarDe(t, t.Context(), otra)
	AppEnFondo()
	if libreParaOtro(t, ruta) || libreParaOtro(t, otra) {
		t.Fatal("con tiempo, los cerrojos siguen tomados")
	}
	FondoAgotado()
	if !libreParaOtro(t, ruta) || !libreParaOtro(t, otra) {
		t.Fatal("iOS suspende la app con un cerrojo tomado (0xdead10cc)")
	}
	if !errors.Is(trabajo.Err(), context.Canceled) {
		t.Fatal("quien perdió el cerrojo no se ha enterado")
	}

	// Lo que quede corriendo no toma otro hasta volver.
	espera, parar := context.WithTimeout(t.Context(), 80*time.Millisecond)
	defer parar()
	if _, err := CerrojoFichero(espera, ficheroDeCerrojo(t, ruta)); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("tomado sin tiempo del sistema: %v", err)
	}
	if ios.pedidas.Load() != 1 {
		t.Fatal("con el tiempo agotado no se vuelve a pedir enseguida")
	}
	tomado := make(chan func(), 1)
	go func() {
		s, err := CerrojoFichero(t.Context(), ficheroDeCerrojo(t, ruta))
		if err != nil {
			t.Error(err)
		}
		tomado <- s
	}()
	select {
	case <-tomado:
		t.Fatal("tomado antes de volver")
	case <-time.After(60 * time.Millisecond):
	}
	AppEnPrimerPlano()
	nuevo := <-tomado
	// El que lo perdió lo suelta tarde: no le quita el cerrojo al nuevo.
	soltar()
	sinAviso()
	if libreParaOtro(t, ruta) {
		t.Fatal("soltar un cerrojo perdido ha soltado el de otro")
	}
	nuevo()
	if !libreParaOtro(t, ruta) {
		t.Fatal("sigue tomado")
	}
}

func TestUnDespertarVuelveADarTiempo(t *testing.T) {
	ios := fingirIOS(t)
	ruta := filepath.Join(t.TempDir(), "uno")
	AppEnFondo()
	FondoAgotado()
	acabar := TiempoDeFondo()
	soltar := tomarDe(t, t.Context(), ruta)
	if ios.abiertas() != 1 {
		t.Fatal("despertada, el cerrojo se toma con su tarea")
	}
	acabar()
	if libreParaOtro(t, ruta) || ios.abiertas() != 1 {
		t.Fatal("acabado el despertar, el cerrojo sigue con su tarea")
	}
	soltar()

	// Aunque iOS no dé otra tarea, el despertar ya es tiempo; al acabar, no queda nada.
	ios.niega.Store(true)
	acabar = TiempoDeFondo()
	soltar = tomarDe(t, t.Context(), ruta)
	defer soltar()
	if libreParaOtro(t, ruta) {
		t.Fatal("durante el despertar el cerrojo no se suelta")
	}
	acabar()
	if !libreParaOtro(t, ruta) {
		t.Fatal("acabado el despertar y sin tarea, el cerrojo sigue tomado")
	}
}

// El aviso de que se acaba el tiempo gana a un despertar que no ha acabado.
func TestAgotadoDuranteUnDespertar(t *testing.T) {
	fingirIOS(t)
	ruta := filepath.Join(t.TempDir(), "uno")
	AppEnFondo()
	acabar := TiempoDeFondo()
	soltar := tomarDe(t, t.Context(), ruta)
	defer soltar()
	FondoAgotado()
	if !libreParaOtro(t, ruta) {
		t.Fatal("sigue tomado")
	}
	espera, parar := context.WithTimeout(t.Context(), 60*time.Millisecond)
	defer parar()
	if _, err := CerrojoFichero(espera, ficheroDeCerrojo(t, ruta)); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("tomado sin tiempo del sistema: %v", err)
	}
	acabar()
}

func TestSinTiempoDelSistemaNoSeSostieneNinguno(t *testing.T) {
	ios := fingirIOS(t)
	ruta := filepath.Join(t.TempDir(), "uno")
	var perdido atomic.Bool
	soltar := tomarDe(t, ConAvisoDePerdida(t.Context(), func() { perdido.Store(true) }), ruta)
	defer soltar()
	ios.niega.Store(true)
	AppEnFondo()
	if !libreParaOtro(t, ruta) || !perdido.Load() {
		t.Fatal("iOS no da tiempo y el cerrojo sigue tomado")
	}
}

// Una transacción de SQLite en el App Group cuenta como un cerrojo.
func TestUnaTransaccionNoSeQuedaAMediasAlSuspenderse(t *testing.T) {
	ios := fingirIOS(t)
	dejar, err := SinSuspender(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	AppEnFondo()
	if ios.abiertas() != 1 {
		t.Fatal("la app se suspendería con la transacción a medias")
	}
	acabada := make(chan struct{})
	go func() {
		time.Sleep(20 * time.Millisecond)
		close(acabada)
		dejar()
	}()
	FondoAgotado()
	select {
	case <-acabada:
	default:
		t.Fatal("el tiempo se acabó sin esperar a la transacción en curso")
	}
	// Otra no empieza hasta volver.
	espera, parar := context.WithTimeout(t.Context(), 60*time.Millisecond)
	defer parar()
	if _, err := SinSuspender(espera); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("empezada sin tiempo del sistema: %v", err)
	}
	AppEnPrimerPlano()
	dejar, err = SinSuspender(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	dejar()
	sostenidos.mu.Lock()
	defer sostenidos.mu.Unlock()
	if sostenidos.interesados != 0 || sostenidos.breves != 0 {
		t.Fatalf("quedan %d interesados y %d breves", sostenidos.interesados, sostenidos.breves)
	}
}

// Lo de una sola app no la mata: ni pide tiempo ni se suelta.
func TestElCerrojoDelContenedorPrivadoNoCuenta(t *testing.T) {
	ios := fingirIOS(t)
	ruta := filepath.Join(t.TempDir(), "Containers", "Data", "Application", "UNA-APP", "cerrojo")
	soltar := tomarDe(t, t.Context(), ruta)
	AppEnFondo()
	if ios.pedidas.Load() != 0 {
		t.Fatal("un cerrojo privado no necesita tiempo")
	}
	FondoAgotado()
	if libreParaOtro(t, ruta) {
		t.Fatal("un cerrojo privado no hay que soltarlo")
	}
	soltar()
	if !libreParaOtro(t, ruta) {
		t.Fatal("sigue tomado")
	}
}

// Idas y vueltas con cerrojos a medias: la cuenta siempre vuelve a cero, y al agotarse el
// tiempo nunca queda ninguno.
func TestIdasYVueltasConCerrojosAMedias(t *testing.T) {
	ios := fingirIOS(t)
	dir := t.TempDir()
	ctx, parar := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for i := range 8 {
		ruta := filepath.Join(dir, string(rune('a'+i%3)))
		wg.Go(func() {
			for ctx.Err() == nil {
				soltar, err := CerrojoFichero(ctx, ficheroDeCerrojo(t, ruta))
				if err != nil {
					return
				}
				time.Sleep(time.Millisecond)
				soltar()
			}
		})
	}
	for range 40 {
		AppEnFondo()
		time.Sleep(2 * time.Millisecond)
		FondoAgotado()
		for _, n := range []string{"a", "b", "c"} {
			if !libreParaOtro(t, filepath.Join(dir, n)) {
				t.Error("agotado el tiempo, queda un cerrojo tomado")
			}
		}
		AppEnPrimerPlano()
		time.Sleep(2 * time.Millisecond)
	}
	parar()
	wg.Wait()
	sostenidos.mu.Lock()
	defer sostenidos.mu.Unlock()
	if sostenidos.interesados != 0 || len(sostenidos.tomados) != 0 || sostenidos.tarea != nil {
		t.Fatalf("quedan %d interesados, %d tomados, tarea=%v", sostenidos.interesados, len(sostenidos.tomados), sostenidos.tarea != nil)
	}
	if ios.terminadas.Load() > ios.pedidas.Load() {
		t.Fatal("se han terminado más tareas de las pedidas")
	}
}
