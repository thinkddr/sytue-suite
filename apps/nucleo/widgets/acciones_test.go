// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const bundleNotas = "eu.sytue.notes"

func tarea(ref string) Item {
	return Item{Title: "Tarea " + ref, Route: "/?note=" + ref, Ref: ref, Action: AccionCompletar}
}

// vistaTareas publica unas tareas en la sección dada (vacía, la app suelta) y devuelve su
// vista.
func vistaTareas(t *testing.T, scope Scope, seccion string, refs ...string) View {
	t.Helper()
	v := NewView(bundleNotas, "notes", scope)
	if seccion != "" {
		v = NewViewSeccion("eu.sytue.one", seccion, scope)
	}
	items := make([]Item, 1, 1+len(refs))
	items[0].Title = "Fijada"
	for _, r := range refs {
		items = append(items, tarea(r))
	}
	if err := publishDetail(context.Background(), v.bundle, v.seccion, v.product, scope, Detail{Items: items}, Vigencia); err != nil {
		t.Fatal(err)
	}
	return v
}

func pedir(t *testing.T, v View, ref string) {
	t.Helper()
	pedirA(t, v, ref, time.Now())
}

func pedirA(t *testing.T, v View, ref string, cuando time.Time) {
	t.Helper()
	if err := PedirAccion(v.bundle, v.seccion, Accion{Ref: ref, Action: AccionCompletar, At: cuando.Unix()}); err != nil {
		t.Fatal(err)
	}
}

func refs(acciones []Accion) (out []string) {
	for _, a := range acciones {
		out = append(out, a.Ref)
	}
	return out
}

func TestUnElementoConAccionNecesitaUnRefOpaco(t *testing.T) {
	for _, it := range []Item{
		{Title: "x", Ref: "https://evil/x", Action: AccionCompletar},
		{Title: "x", Ref: "../../etc", Action: AccionCompletar},
		{Title: "x", Ref: "abc", Action: "delete"},
		{Title: "x", Ref: "abc"},
		{Title: "x", Action: AccionCompletar},
	} {
		if validItems([]Item{it}) {
			t.Errorf("se publica %+v", it)
		}
		if limpio, ok := SanitizeItem(it); !ok || limpio.Ref != "" || limpio.Action != "" {
			t.Errorf("el saneado conserva la acción de %+v: %+v", it, limpio)
		}
	}
	uuid := tarea("0b9f3c1e-6c55-4a0e-9a49-1f2b3c4d5e6f")
	if limpio, _ := SanitizeItem(uuid); limpio != uuid || !validItems([]Item{uuid}) {
		t.Fatalf("un UUID con «complete» no se publica: %+v", limpio)
	}
}

// TestSoloSeTomaLoQueElWidgetOfrecia: también en la cola de una sección de Sytue One, que
// es la suya y no la del binario.
func TestSoloSeTomaLoQueElWidgetOfrecia(t *testing.T) {
	for _, seccion := range []string{"", "notes"} {
		scope := fixture(t)
		v := vistaTareas(t, scope, seccion, "t1", "t2")
		pedir(t, v, "t1")
		pedir(t, v, "otra")
		pedirA(t, v, "t2", time.Now().Add(-48*time.Hour))
		if seccion != "" && !cambioAcciones(NewView("eu.sytue.one", "one", scope)).IsZero() {
			t.Fatal("la petición de la sección va a la cola de Sytue One")
		}
		got, habia, err := tomarAcciones(context.Background(), v)
		if err != nil || !habia || !slices.Equal(refs(got), []string{"t1"}) {
			t.Fatalf("tomadas: %+v %v %v", got, habia, err)
		}
		if got, habia, _ := tomarAcciones(context.Background(), v); habia || len(got) != 0 {
			t.Fatalf("se toman dos veces: %+v", got)
		}
	}
}

func TestUnaAccionDeOtraSesionNoSeEjecuta(t *testing.T) {
	pedir(t, vistaTareas(t, fixture(t), "", "t1"), "t1")
	v := vistaTareas(t, entrar(t, "bea"), "", "t1")
	if got, habia, err := tomarAcciones(context.Background(), v); err != nil || !habia || len(got) != 0 {
		t.Fatalf("la acción de ana se ejecuta con bea: %+v %v", got, err)
	}
}

// TestLaColaYElLienzoSeVanConSuSnapshot: al cerrar sesión, los de todos; al rechazar la
// sesión de una sección, solo los suyos.
func TestLaColaYElLienzoSeVanConSuSnapshot(t *testing.T) {
	scope := fixture(t)
	suelta, seccion := vistaTareas(t, scope, "", "t1"), vistaTareas(t, scope, "notes", "t1")
	dir, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	quedan := func() (n []string) {
		for _, x := range []string{
			"acciones/eu.sytue.notes.json", "lienzos/eu.sytue.notes",
			"acciones/eu.sytue.one.notes.json", "lienzos/eu.sytue.one.notes",
		} {
			if _, err := os.Stat(filepath.Join(dir, "widgets", x)); err == nil {
				n = append(n, x)
			}
		}
		return n
	}
	for _, v := range []View{suelta, seccion} {
		pedir(t, v, "t1")
		if err := PedirSuperficies(v.bundle, v.seccion, pequena); err != nil {
			t.Fatal(err)
		}
		if nuevo, err := publicarLienzo(context.Background(), v, pintorDePrueba()); err != nil || !nuevo {
			t.Fatal(nuevo, err)
		}
	}
	if n := quedan(); len(n) != 4 {
		t.Fatalf("antes de borrar: %v", n)
	}
	if err := ClearSeccionIf(context.Background(), "eu.sytue.one", "notes", scope.generation); err != nil {
		t.Fatal(err)
	}
	if n := quedan(); !slices.Equal(n, []string{"acciones/eu.sytue.notes.json", "lienzos/eu.sytue.notes"}) {
		t.Fatalf("tras borrar la sección quedan %v", n)
	}
	if err := Clear(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := quedan(); len(n) != 0 {
		t.Fatalf("tras cerrar sesión quedan %v", n)
	}
}

// bancoAcciones es un Publicador de tareas con un reloj a mano y un ejecutor de prueba.
type bancoAcciones struct {
	reloj    *RelojDePrueba
	pub      *Publicador
	v        View
	abiertas []string
	intentos []string
	falla    map[string]error
}

func nuevoBancoAcciones(t *testing.T, abiertas ...string) *bancoAcciones {
	t.Helper()
	b := &bancoAcciones{
		reloj: NuevoRelojDePrueba(time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)),
		v:     NewViewSeccion("eu.sytue.one", "notes", fixture(t)), abiertas: abiertas, falla: map[string]error{},
	}
	b.pub = NuevoPublicador(b.reloj.Opciones(OpcionesPublicador{
		Vista: func() View { return b.v },
		Fuente: func(context.Context) (Detail, error) {
			var d Detail
			for _, r := range b.abiertas {
				d.Items = append(d.Items, tarea(r))
			}
			return d, nil
		},
		Ejecutor: func(_ context.Context, a Accion) error {
			b.intentos = append(b.intentos, a.Ref)
			if err := b.falla[a.Ref]; err != nil {
				return err
			}
			b.abiertas = slices.DeleteFunc(b.abiertas, func(r string) bool { return r == a.Ref })
			return nil
		},
	}))
	b.pub.Avisar()
	b.reloj.Avanzar(5 * time.Second)
	return b
}

func (b *bancoAcciones) publicadas() (out []string) {
	s, _ := ReadSeccion(b.v.bundle, b.v.seccion)
	for _, it := range s.Items {
		out = append(out, it.Ref)
	}
	return out
}

// TestElPublicadorHaceLoQuePideElWidget: con la app abierta, la vigía ve la cola, la ronda
// ejecuta lo pedido, devuelve a la cola lo que falló por la red y publica el cambio.
func TestElPublicadorHaceLoQuePideElWidget(t *testing.T) {
	b := nuevoBancoAcciones(t, "t1", "t2", "t3")
	b.falla["t2"], b.falla["t3"] = errors.New("sin red"), &api.Error{Status: 404}
	for _, r := range []string{"t1", "t2", "t3"} {
		pedir(t, b.v, r)
	}
	b.reloj.Avanzar(VigiaAccionesWidget + 2*time.Second)
	if !slices.Equal(b.intentos, []string{"t1", "t2", "t3"}) || !slices.Equal(b.publicadas(), []string{"t2", "t3"}) {
		t.Fatalf("intentos %v, publicado %v", b.intentos, b.publicadas())
	}
	ruta, _ := rutaEn(carpetaAcciones, b.v.bundle, b.v.seccion)
	if cola, err := leerCola(ruta); err != nil || !slices.Equal(refs(cola.Actions), []string{"t2"}) {
		t.Fatalf("a la cola solo vuelve lo que falló por la red: %+v %v", cola, err)
	}
	// Sin red no se reintenta cada 15 s: la cola devuelta no es nueva.
	b.intentos = nil
	b.reloj.Avanzar(5 * time.Minute)
	if len(b.intentos) != 0 {
		t.Fatalf("la vigía reintenta sin que nadie pida nada: %v", b.intentos)
	}
	// Con la siguiente ronda, sea por lo que sea, sí.
	delete(b.falla, "t2")
	b.pub.Avisar()
	b.reloj.Avanzar(5 * time.Second)
	if !slices.Equal(b.intentos, []string{"t2"}) || !slices.Equal(b.publicadas(), []string{"t3"}) {
		t.Fatalf("al volver la red: intentos %v, publicado %v", b.intentos, b.publicadas())
	}
}

// TestSeAvisaAlLectorDeLoDescartado: el widget enseña hecha la tarea pedida; si el servidor
// dice que no, el contenido es el mismo y no se reescribe, pero hay que repintar.
func TestSeAvisaAlLectorDeLoDescartado(t *testing.T) {
	b := nuevoBancoAcciones(t, "t1")
	b.falla["t1"] = &api.Error{Status: 403}
	antes := notifyPlatform
	avisos := 0
	notifyPlatform = func(string) { avisos++ }
	t.Cleanup(func() { notifyPlatform = antes })
	pedir(t, b.v, "t1")
	b.pub.Avisar()
	b.reloj.Avanzar(5 * time.Second)
	if avisos != 1 {
		t.Fatalf("%d avisos al lector; quiero 1", avisos)
	}
}

// TestLaCacheConservaQueHaceFaltaLaApp: republicar sin red (otra marca de sesión) no puede
// perder «Se actualiza con la app abierta».
func TestLaCacheConservaQueHaceFaltaLaApp(t *testing.T) {
	d := clonarDetalle(Detail{SoloConLaApp: true})
	if !d.SoloConLaApp {
		t.Fatal("la caché pierde SoloConLaApp")
	}
}

// TestLaColaDeLosLectoresLaLeeGo: testdata/cola.json es lo que escriben Java
// (WidgetSnapshotPrueba lo compara byte a byte) y Swift (SnapshotTests).
func TestLaColaDeLosLectoresLaLeeGo(t *testing.T) {
	c, err := leerCola("testdata/cola.json")
	if err != nil || c.Generation != "generation-one" || len(c.Actions) != 2 ||
		c.Actions[0].Action != AccionCompletar || c.Actions[1].At != 1792500030 {
		t.Fatalf("cola: %+v %v", c, err)
	}
	if datos, _ := os.ReadFile("testdata/cola.json"); bytes.Count(datos, []byte("\n")) > 0 {
		t.Fatal("la cola se compara byte a byte: sin saltos de línea")
	}
}
