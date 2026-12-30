// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestLosTiposDeAvisosSonLosDeLaWeb: las filas de «Por tipo» son `TIPOS_DE_AVISOS` de
// @sytue/shell, y los tipos partidos, los del Hub.
func TestLosTiposDeAvisosSonLosDeLaWeb(t *testing.T) {
	ts := webref.Read(t, "apps/frontend/packages/shell/src/avisos.ts")
	ts = regexp.MustCompile(`\.{3}peticiones\('(\w+)'\)`).ReplaceAllString(ts,
		`{ id: 'accessRequests', tipos: ['$1.access.requested'] }, { id: 'accessGranted', tipos: ['$1.access.granted'] }`)
	corte := func(desde, hasta string) string {
		_, resto, ok := strings.Cut(ts, desde)
		dentro, _, ok2 := strings.Cut(resto, hasta)
		if !ok || !ok2 {
			t.Fatalf("avisos.ts ya no tiene %q: revisar el espejo", desde)
		}
		return dentro
	}
	filas := func(texto string) (out []FilaDeTipos) {
		for _, m := range regexp.MustCompile(`(?s)\{\s*id: '(\w+)',\s*tipos: \[([^\]]*)\],?\s*(critico: true)?`).FindAllStringSubmatch(texto, -1) {
			f := FilaDeTipos{ID: m[1], Critico: m[3] != ""}
			for _, tipo := range regexp.MustCompile(`'([\w.]+)'`).FindAllStringSubmatch(m[2], -1) {
				f.Tipos = append(f.Tipos, tipo[1])
			}
			out = append(out, f)
		}
		return out
	}
	documentos := filas(corte("const documentos: readonly TipoDeAviso[] = [", "\n];"))
	web := map[string][]FilaDeTipos{}
	bloque := corte("export const TIPOS_DE_AVISOS", "\n};")
	marcas := regexp.MustCompile(`(?m)^ {2}(\w+): `).FindAllStringSubmatchIndex(bloque, -1)
	for i, m := range marcas {
		fin := len(bloque)
		if i+1 < len(marcas) {
			fin = marcas[i+1][0]
		}
		cuerpo := bloque[m[1]:fin]
		if strings.HasPrefix(cuerpo, "documentos") {
			web[bloque[m[2]:m[3]]] = documentos
			continue
		}
		web[bloque[m[2]:m[3]]] = filas(cuerpo)
	}
	if len(web) < 10 {
		t.Fatalf("solo se han leído %d orígenes de avisos.ts", len(web))
	}
	for origen := range web {
		if !reflect.DeepEqual(web[origen], TiposDeAvisos[origen]) {
			t.Errorf("%s: aquí\n%v\ny en la web\n%v", origen, TiposDeAvisos[origen], web[origen])
		}
	}
	tr := traductor(t)
	var criticos []string
	for origen, fs := range TiposDeAvisos {
		if _, ok := web[origen]; !ok {
			t.Errorf("%s no tiene tipos en la web", origen)
		}
		for _, f := range fs {
			if clave := "inbox.prefsKind." + f.ID; tr.T(clave, nil) == clave {
				t.Errorf("no hay rótulo para %s", f.ID)
			}
			if f.Critico {
				criticos = append(criticos, f.Tipos...)
			}
		}
	}
	slices.Sort(criticos)
	if quiero := slices.Sorted(slices.Values(TiposCriticos)); !slices.Equal(criticos, quiero) {
		t.Errorf("filas críticas %v; el Hub dice %v", criticos, quiero)
	}

	hub := webref.Read(t, "services/hub/internal/domain/domain.go")
	_, hub, _ = strings.Cut(hub, "var tiposPartidos = map[string]string{")
	hub, _, _ = strings.Cut(hub, "\n}")
	partidos := map[string]string{}
	for _, m := range regexp.MustCompile(`"([\w.]+)":\s*"([\w.]+)"`).FindAllStringSubmatch(hub, -1) {
		partidos[m[1]] = m[2]
	}
	if len(partidos) == 0 || !reflect.DeepEqual(partidos, TiposPartidos) {
		t.Errorf("TiposPartidos = %v; el Hub dice %v", TiposPartidos, partidos)
	}
}

// TestPorTipoBajoCadaOrigen: «Por tipo» sale cerrado bajo los orígenes que tienen tipos;
// abierto, cada fila dice lo que decide el Hub y los críticos salen fijos con su porqué.
func TestPorTipoBajoCadaOrigen(t *testing.T) {
	a := NuevaAvisos(traductor(t))
	a.Estado = Listo
	a.Reglas = []api.HubNotificationPref{
		{Source: "rooms", Muted: true},
		{Source: "rooms", Kind: "rooms.mention", Muted: false},
		{Source: "cloud", Kind: "cloud.deploy", Muted: true}, // de antes de partirse
	}
	var origen, fila string
	var silencio bool
	a.AlSilenciarFila = func(o string, f FilaDeTipos, s bool) { origen, fila, silencio = o, f.ID, s }
	w := test.NewTempWindow(t, a)
	w.Resize(fyne.NewSize(900, 3000))
	r := test.WidgetRenderer(a).(*avisosRenderer)

	if r.tipos["contacts"] != nil || r.tipos["integrations"] != nil {
		t.Error("un origen sin tipos ofrece «Por tipo»")
	}
	rooms := r.tipos["rooms"]
	if rooms == nil || !seVe(r, rooms.boton) || seVe(r, rooms.filas[0].interruptor) {
		t.Fatal("el «Por tipo» de Rooms no está, o sale ya abierto")
	}
	if rooms.boton.AccessibilityLabel() != a.T.T("inbox.prefsKindsOf", map[string]any{"app": "Sytue Rooms"}) {
		t.Errorf("el botón se anuncia %q", rooms.boton.AccessibilityLabel())
	}
	antes := r.MinSize().Height
	test.Tap(rooms.boton)
	if r.MinSize().Height <= antes {
		t.Error("al abrir «Por tipo» la pantalla no crece: lo de debajo quedaría tapado")
	}
	encendidas := map[string]bool{}
	for i, f := range rooms.filas {
		if !seVe(r, f.interruptor) || f.interruptor.Size().Height == 0 {
			t.Fatalf("la fila %q no se ve", f.fila.ID)
		}
		if i > 0 && f.interruptor.Position().Y < rooms.filas[i-1].interruptor.Position().Y+rooms.filas[i-1].interruptor.Size().Height {
			t.Errorf("la fila %q pisa a la anterior", f.fila.ID)
		}
		encendidas[f.fila.ID] = f.interruptor.Encendido
	}
	quiero := map[string]bool{"directMessages": false, "mentions": true, "invitations": false, "reports": true}
	if !reflect.DeepEqual(encendidas, quiero) {
		t.Errorf("con Rooms callado salvo las menciones salen %v", encendidas)
	}
	critica := rooms.filas[3]
	if !critica.interruptor.Disabled() || critica.nota == nil || !seVe(r, critica.nota) ||
		critica.nota.Texto != a.T.T("inbox.prefsKindCritical", nil) {
		t.Error("las denuncias se pueden tocar o no dicen por qué no")
	}
	test.Tap(rooms.filas[0].interruptor)
	if origen != "rooms" || fila != "directMessages" || silencio {
		t.Errorf("encender los mensajes directos pide %q %q silenciado=%v", origen, fila, silencio)
	}
	if r.tipos["cloud"].filas[0].interruptor.Encendido {
		t.Error("los despliegues, callados antes de partirse en dos tipos, salen encendidos")
	}
}

// buzonPorTipo falla al guardar solo el tipo que se le diga.
type buzonPorTipo struct {
	*buzonDoble
	falla string
}

func (b *buzonPorTipo) SetNotificationPref(ctx context.Context, p api.HubNotificationPref) (api.HubNotificationPref, error) {
	out, err := b.buzonDoble.SetNotificationPref(ctx, p)
	if p.Kind != "" && b.mira(func() bool { return b.falla == p.Kind }) {
		return api.HubNotificationPref{}, errors.New("503")
	}
	return out, err
}

// VISTO EN ROJO: la bandeja nacía con las reglas «listas» hasta que arrancaba la rutina que las
// pide. Lo que se callaba en ese hueco lo borraba la carga al llegar (ci-mobile, con el runner
// ocupado: «tras fallar uno de los dos quedan []»).
func TestLasReglasNoSalenListasAntesDePedirlas(t *testing.T) {
	d := &buzonDoble{items: avisosDePrueba(), flujo: make(chan api.HubNotification)}
	v := NuevaVista(traductor(t), nil, time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)).ConBuzon(d)
	for range 2 { // también al volver, con las de la vez anterior
		v.abrirBandeja()
		v.mu.Lock()
		carga := v.avisos.CargaReglas
		v.mu.Unlock()
		if carga != ReglasCargando {
			t.Fatal("recién abierta, la bandeja da por cargadas las reglas y deja tocar los interruptores")
		}
		esperar(t, "la carga", func() bool {
			v.mu.Lock()
			defer v.mu.Unlock()
			return v.avisos.CargaReglas == ReglasListas
		})
		v.cerrarBandeja()
	}
}

// TestCallarPorTipoLlegaAlHub: una fila guarda cada uno de sus tipos y, si alguno falla,
// solo ese vuelve a su sitio y la fila lo dice; permitir el origen se lleva lo contrario.
func TestCallarPorTipoLlegaAlHub(t *testing.T) {
	d := &buzonPorTipo{buzonDoble: &buzonDoble{items: avisosDePrueba(), flujo: make(chan api.HubNotification)}}
	v := NuevaVista(traductor(t), nil, time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)).ConBuzon(d)
	lee := func(f func(a *Avisos) bool) func() bool {
		return func() bool {
			v.mu.Lock()
			defer v.mu.Unlock()
			return f(v.avisos)
		}
	}
	v.Ir(AAvisos)
	defer v.Ir(AInicio)
	esperar(t, "la carga", lee(func(a *Avisos) bool { return a.Estado == Listo && a.CargaReglas == ReglasListas }))
	r := test.WidgetRenderer(v.avisos).(*avisosRenderer)
	rooms := r.tipos["rooms"]
	pulsar := func(i int) {
		fyne.DoAndWait(func() { test.Tap(rooms.filas[i].interruptor) })
		clave := claveDeFila("rooms", rooms.filas[i].fila)
		esperar(t, clave, lee(func(a *Avisos) bool { return !a.GuardandoRegla[clave] }))
	}

	// Las invitaciones son dos tipos del Hub: falla uno.
	d.mira(func() bool { d.falla = "rooms.invitation.direct"; return true })
	pulsar(2)
	if !d.mira(func() bool { return len(d.puestas) == 2 }) {
		t.Fatalf("callar las invitaciones guarda %v", d.puestas)
	}
	if !lee(func(a *Avisos) bool {
		return a.FalloRegla["rooms:invitations"] && TipoSilenciado(a.Reglas, "rooms", "rooms.invitation") &&
			!TipoSilenciado(a.Reglas, "rooms", "rooms.invitation.direct")
	})() {
		t.Errorf("tras fallar uno de los dos quedan %v", v.avisos.Reglas)
	}
	fyne.DoAndWait(func() {
		if n := rooms.filas[2].nota; n == nil || n.Texto != v.t.T("inbox.prefsSaveError", nil) || !rooms.filas[2].interruptor.Encendido {
			t.Error("la fila no dice que no se ha guardado, o sale callada entera")
		}
	})
	d.mira(func() bool { d.falla = ""; return true })
	pulsar(2) // ahora sí, callada entera
	pulsar(2) // y vuelta a encender: sin el origen callado no queda ni rastro
	if !lee(func(a *Avisos) bool { return len(a.Reglas) == 0 })() {
		t.Errorf("volver a permitir las invitaciones deja reglas: %v", v.avisos.Reglas)
	}

	// Callar Rooms y permitir las menciones; al volver a permitir Rooms, eso ya sobra.
	callar := func() {
		fyne.DoAndWait(func() { test.Tap(r.conmutadores["rooms"]) })
		esperar(t, "el origen", lee(func(a *Avisos) bool { return !a.GuardandoRegla["rooms"] }))
	}
	callar()
	pulsar(1)
	if !lee(func(a *Avisos) bool {
		return !TipoSilenciado(a.Reglas, "rooms", "rooms.mention") && TipoSilenciado(a.Reglas, "rooms", "rooms.message")
	})() {
		t.Errorf("Rooms callado salvo las menciones: %v", v.avisos.Reglas)
	}
	callar() // lo permite entero
	callar() // y lo vuelve a callar
	if !lee(func(a *Avisos) bool { return TipoSilenciado(a.Reglas, "rooms", "rooms.mention") })() {
		t.Error("callar Rooms otra vez sigue dejando pasar las menciones")
	}
}
