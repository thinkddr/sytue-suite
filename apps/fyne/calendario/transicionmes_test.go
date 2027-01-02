// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"image/color"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// capturarTransicionMes intercepta `empezarTransicionMes` para inspeccionar los
// fotogramas intermedios (0, 0.5 y 1) sin que el driver de pruebas la termine en el acto.
func capturarTransicionMes(t *testing.T) *[]*fyne.Animation {
	t.Helper()
	t.Cleanup(sistema.FijarMenosMovimiento(false))
	antes := empezarTransicionMes
	var anims []*fyne.Animation
	empezarTransicionMes = func(a *fyne.Animation) { anims = append(anims, a) }
	t.Cleanup(func() { empezarTransicionMes = antes })
	return &anims
}

func alfaColor(c color.Color) uint8 {
	if c == nil {
		return 0
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA).A
}

func casiIgual(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

// TestParidadTransicionMesConWeb asegura que las constantes de Fyne coinciden con las de
// la web (`styles/app.css`): 200 ms, ±24 px en el mes, ±12 px en el mini-mes, curva
// estándar y respeto a `prefers-reduced-motion`.
func TestParidadTransicionMesConWeb(t *testing.T) {
	css := webref.Read(t, "apps/frontend/apps/calendar/src/styles/app.css")
	for _, trozo := range []string{
		"200ms var(--ease-standard)",
		"--sytue-mes-dx: 24px",
		"--sytue-mes-dx: 12px",
		"prefers-reduced-motion: reduce",
	} {
		if !strings.Contains(css, trozo) {
			t.Errorf("app.css ya no declara %q", trozo)
		}
	}
	if DuracionTransicionMes != 200*time.Millisecond {
		t.Errorf("duración %v, quiero 200ms", DuracionTransicionMes)
	}
	if DesplazamientoMes != 24 || DesplazamientoMiniMes != 12 {
		t.Errorf("desplazamientos (%v, %v), quiero (24, 12)", DesplazamientoMes, DesplazamientoMiniMes)
	}
}

// TestTransicionMesEscritorio verifica la transición direccional en la rejilla mensual de
// escritorio: avance/retroceso, cabecera de días fija, cancelación en pulsaciones rápidas,
// no disparar al cambiar de vista o día del mismo mes, recorte (`IsClip`) y reducción de
// movimiento.
func TestTransicionMesEscritorio(t *testing.T) {
	anims := capturarTransicionMes(t)
	a, _ := appDeBanco(t, 1280, 800, VistaMes)
	p := a.P
	m := p.mes
	r := m.renderer
	if _, recorta := any(r).(interface{ IsClip() }); !recorta {
		t.Fatal("mesRenderer debe implementar IsClip para recortar el deslizamiento")
	}
	if len(*anims) != 0 {
		t.Fatalf("el primer pintado no debe animar (arrancadas=%d)", len(*anims))
	}

	xCeldaReposo := r.celdas[0].Position().X
	xCabDia := r.dias[0].Objetos()[0].Position().X

	// Cambiar de día dentro del mismo mes no dispara la transición.
	p.Cursor = cursorDeBanco.AddDate(0, 0, 5)
	a.pintar()
	if len(*anims) != 0 {
		t.Fatalf("cambiar de día en el mismo mes no debe animar (arrancadas=%d)", len(*anims))
	}

	// Avanzar a diciembre: entra desde +24 dp con velo opaco, dejando fija la fila de días.
	p.Cursor = cursorDeBanco.AddDate(0, 1, 0)
	a.pintar()
	if len(*anims) != 2 { // mes + mini-mes del lateral
		t.Fatalf("avanzar de mes arrancó %d animaciones y esperaba 2 (mes + mini-mes)", len(*anims))
	}
	animMes := (*anims)[0]
	if animMes.Duration != DuracionTransicionMes {
		t.Errorf("duración %v, quiero %v", animMes.Duration, DuracionTransicionMes)
	}
	if got := r.celdas[0].Position().X; !casiIgual(got, xCeldaReposo+DesplazamientoMes, 0.1) {
		t.Errorf("fotograma 0 (avance): celda[0].X = %v, quiero %v", got, xCeldaReposo+DesplazamientoMes)
	}
	if got := r.dias[0].Objetos()[0].Position().X; got != xCabDia {
		t.Errorf("la fila de nombres de día se movió de %v a %v", xCabDia, got)
	}
	if !r.velo.Visible() || alfaColor(r.velo.FillColor) < 250 {
		t.Errorf("velo inicial: visible=%v alfa=%d", r.velo.Visible(), alfaColor(r.velo.FillColor))
	}

	animMes.Tick(0.5)
	if got := r.celdas[0].Position().X; !casiIgual(got, xCeldaReposo+DesplazamientoMes/2, 0.1) {
		t.Errorf("fotograma 0.5: celda[0].X = %v, quiero %v", got, xCeldaReposo+DesplazamientoMes/2)
	}
	if alfa := alfaColor(r.velo.FillColor); alfa < 100 || alfa > 155 {
		t.Errorf("velo en 0.5: alfa=%d, quiero ~128", alfa)
	}

	// Pulsación rápida al mes anterior mientras la primera aún corre: cancela la anterior.
	p.Cursor = cursorDeBanco
	a.pintar()
	animAtras := (*anims)[len(*anims)-2]
	if got := r.celdas[0].Position().X; !casiIgual(got, xCeldaReposo-DesplazamientoMes, 0.1) {
		t.Errorf("fotograma 0 (retroceso): celda[0].X = %v, quiero %v", got, xCeldaReposo-DesplazamientoMes)
	}
	// Un tick tardío de la animación cancelada NO mueve la nueva.
	animMes.Tick(0.9)
	if got := r.celdas[0].Position().X; !casiIgual(got, xCeldaReposo-DesplazamientoMes, 0.1) {
		t.Errorf("un tick cancelado pisó la transición nueva: X=%v", got)
	}

	animAtras.Tick(1)
	if got := r.celdas[0].Position().X; !casiIgual(got, xCeldaReposo, 0.1) {
		t.Errorf("fotograma 1: celda[0].X = %v, quiero %v", got, xCeldaReposo)
	}
	if r.velo.Visible() {
		t.Error("el velo debe ocultarse al acabar la transición")
	}

	// Cambiar a Semana y volver a Mes en otro mes no desliza el mes principal.
	*anims = nil
	p.Vista = VistaSemana
	a.pintar()
	p.Cursor = cursorDeBanco.AddDate(0, 2, 0)
	p.Vista = VistaMes
	a.pintar()
	if m.trans.enCurso() {
		t.Error("entrar desde otra vista a Mes no debe arrancar la transición del mes")
	}

	// Con «Reducir movimiento» no arranca ninguna animación.
	*anims = nil
	t.Cleanup(sistema.FijarMenosMovimiento(true))
	p.Cursor = cursorDeBanco.AddDate(0, 3, 0)
	a.pintar()
	if len(*anims) != 0 || m.trans.enCurso() || r.velo.Visible() {
		t.Errorf("con MenosMovimiento arrancó animación (n=%d, enCurso=%v, velo=%v)", len(*anims), m.trans.enCurso(), r.velo.Visible())
	}
}

// TestTransicionMesEscritorioConRedMantieneRejilla comprueba que, tras la primera carga,
// cambiar de mes en escritorio mantiene la rejilla montada y atenuada (`Recargando`) en
// lugar de sustituirla por el esqueleto mientras responde el servidor; `Recargar()` sí
// sigue pasando por `EstadoCargando`.
func TestTransicionMesEscritorioConRedMantieneRejilla(t *testing.T) {
	anims := capturarTransicionMes(t)
	var pendiente func()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/calendars":
			_, _ = w.Write([]byte(`{"calendars":[{"id":"mio","display_name":"Personal","is_default":true}]}`))
		case "/api/v1/calendars/shared-with-me":
			_, _ = w.Write([]byte(`{"calendars":[]}`))
		default:
			_, _ = w.Write([]byte(`{"instances":[]}`))
		}
	}))
	t.Cleanup(srv.Close)

	p := &Pantalla{T: traductor(t), Cursor: cursorDeBanco, Zona: time.UTC, Ventana: 1280}
	p.Ahora = func() time.Time { return p.Cursor }
	a := NuevaApp(p, api.NewCalendars(srv.URL, nil, nil))
	a.lanzar = func(f func(context.Context)) bool { f(a.vida); return true }
	a.enUI = func(f func()) { f() }
	w := test.NewWindow(a.Objeto())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	a.Arrancar()

	if !a.tuvoEventos || p.Estado != ui.EstadoExito {
		t.Fatalf("tras el arranque: tuvoEventos=%v estado=%v", a.tuvoEventos, p.Estado)
	}

	// Retenemos la siguiente petición de eventos para ver el estado intermedio al cambiar de mes.
	*anims = nil
	a.lanzar = func(f func(context.Context)) bool {
		pendiente = func() { f(a.vida) }
		return true
	}
	p.AlNavegar(1)
	if p.Estado != ui.EstadoExito || !p.Recargando {
		t.Fatalf("navegando de mes con red en vuelo: estado=%v recargando=%v (quiero Exito + Recargando)", p.Estado, p.Recargando)
	}
	if !p.mes.trans.enCurso() || len(*anims) == 0 {
		t.Error("la transición de mes no arrancó mientras cargan los eventos del mes nuevo")
	}
	if pendiente != nil {
		pendiente()
	}

	// Recargar() limpia tuvoEventos y vuelve a pasar por EstadoCargando.
	pendiente = nil
	a.Recargar()
	if p.Estado != ui.EstadoCargando {
		t.Errorf("Recargar() con carga pendiente dejó estado=%v y quiero EstadoCargando", p.Estado)
	}
}

// TestTransicionMesCompactoTelefono verifica la transición direccional en la hoja y la
// lista del día del teléfono:
//   - En mes: cambiar de mes desliza la hoja (±24 dp con velo, iniciales y asa fijas) y la
//     lista del día; cambiar de día dentro del mismo mes desliza SOLO la lista del día.
//   - La llegada de eventos a mitad de la animación continúa sin saltar.
//   - Plegar mes → semana detiene la transición sin deslizar en horizontal.
//   - En semana: cambiar de día en la misma semana desliza solo la lista del día; cambiar
//     de semana desliza la hoja y la lista del día.
func TestTransicionMesCompactoTelefono(t *testing.T) {
	anims := capturarTransicionMes(t)
	a, w := appTelefono(t)
	p := a.P

	encontrarHoja := func() *mesCompacto {
		t.Helper()
		m, _ := buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool { _, es := o.(*mesCompacto); return es }).(*mesCompacto)
		if m == nil {
			t.Fatal("no hay mesCompacto en la ventana")
		}
		return m
	}
	primerDia := func(m *mesCompacto) *diaCompacto {
		for _, d := range m.dias {
			if d != nil {
				return d
			}
		}
		t.Fatal("mesCompacto sin días")
		return nil
	}

	m0 := encontrarHoja()
	r0 := test.WidgetRenderer(m0).(*mesCompactoRenderer)
	xIni0 := r0.iniciales[0].Position().X

	// Avanzar de mes desde el mes compacto: desliza la hoja y la lista del día.
	*anims = nil
	p.Cursor = p.Cursor.AddDate(0, 1, 0)
	a.pintar()
	if !p.transCompacta.enCurso() || p.transCompacta.anim == nil {
		t.Fatalf("no arrancó la transición del mes compacto (anims=%d)", len(*anims))
	}
	if !p.transDia.enCurso() || p.transDia.anim == nil {
		t.Fatal("al cambiar de mes tampoco arrancó la transición de la lista del día")
	}
	animHoja := p.transCompacta.anim
	animDia := p.transDia.anim

	m1 := encontrarHoja()
	r1 := test.WidgetRenderer(m1).(*mesCompactoRenderer)
	d1 := primerDia(m1)
	col0 := 0
	for i, d := range m1.dias {
		if d == d1 {
			col0 = i % 7
			break
		}
	}
	xBase, _ := columnaCompacta(m1.Size().Width, col0)
	if got := d1.Position().X; !casiIgual(got, xBase+DesplazamientoMes, 0.1) {
		t.Errorf("fotograma 0 móvil: dia.X=%v, quiero %v", got, xBase+DesplazamientoMes)
	}
	if !r1.velo.Visible() {
		t.Error("velo del mes compacto oculto en fotograma 0")
	}
	if r1.iniciales[0].Position().X != xIni0 {
		t.Errorf("las iniciales de día se movieron de %v a %v", xIni0, r1.iniciales[0].Position().X)
	}
	if m1.asa.Position().X != 0 {
		t.Errorf("el asa se movió en X a %v", m1.asa.Position().X)
	}

	// A mitad de la transición llegan eventos nuevos y reconstruyen mesCompacto: la
	// animación en curso debe seguir suavemente en el widget nuevo.
	animHoja.Tick(0.5)
	a.porCal["c"] = append(a.porCal["c"], api.Instance{
		Event: api.Event{ID: "ev1", Summary: "Navidad", DTStart: p.Cursor, DTEnd: p.Cursor.Add(time.Hour)},
		Start: p.Cursor, End: p.Cursor.Add(time.Hour),
	})
	a.pintar()
	m2 := encontrarHoja()
	if m2 == m1 {
		t.Fatal("la llegada de eventos debía reconstruir mesCompacto")
	}
	d2 := primerDia(m2)
	if got := d2.Position().X; !casiIgual(got, xBase+DesplazamientoMes/2, 0.1) {
		t.Errorf("tras reconstruir a mitad de animación: dia.X=%v, quiero %v", got, xBase+DesplazamientoMes/2)
	}

	animHoja.Tick(1)
	animDia.Tick(1)
	r2 := test.WidgetRenderer(m2).(*mesCompactoRenderer)
	if got := d2.Position().X; !casiIgual(got, xBase, 0.1) {
		t.Errorf("fotograma 1 móvil: dia.X=%v, quiero %v", got, xBase)
	}
	if r2.velo.Visible() {
		t.Error("el velo del mes compacto debe ocultarse al acabar")
	}

	// Cambiar de día DENTRO del mismo mes: la hoja se queda quieta y solo desliza la lista del día.
	*anims = nil
	p.Cursor = p.Cursor.AddDate(0, 0, 2)
	a.pintar()
	if p.transCompacta.enCurso() {
		t.Error("cambiar de día dentro del mismo mes no debe deslizar la hoja mensual")
	}
	if !p.transDia.enCurso() || p.marcoDiaActivo == nil {
		t.Fatal("cambiar de día en el mes compacto debe deslizar la lista del día")
	}
	mrDia := test.WidgetRenderer(p.marcoDiaActivo).(*marcoTransicionRenderer)
	if _, recorta := any(mrDia).(interface{ IsClip() }); !recorta {
		t.Fatal("marcoTransicionRenderer debe implementar IsClip")
	}
	if got := p.marcoDiaActivo.hijo.Position().X; !casiIgual(got, DesplazamientoMes, 0.1) {
		t.Errorf("lista del día fotograma 0: X=%v, quiero %v", got, DesplazamientoMes)
	}
	p.transDia.anim.Tick(1)

	// Plegar a semana (mismo cursor) no desliza en horizontal.
	*anims = nil
	p.Vista = VistaSemana
	a.pintar()
	if p.transCompacta.enCurso() {
		t.Error("plegar de mes a semana no debe arrancar la transición horizontal de la hoja")
	}

	// En semana, cambiar de día en la MISMA semana solo desliza la lista del día.
	lunes := InicioSemana(p.Cursor.In(p.zona()))
	p.Cursor = lunes
	a.pintar()
	if p.transCompacta.enCurso() {
		p.transCompacta.anim.Tick(1)
	}
	if p.transDia.enCurso() {
		p.transDia.anim.Tick(1)
	}
	*anims = nil
	p.Cursor = lunes.AddDate(0, 0, 2)
	a.pintar()
	if p.transCompacta.enCurso() {
		t.Error("cambiar de día en la misma semana no debe deslizar la hoja semanal")
	}
	if !p.transDia.enCurso() {
		t.Error("cambiar de día en la misma semana sí debe deslizar la lista del día")
	}
	p.transDia.anim.Tick(1)

	// Avanzar una semana en la vista plegada desliza la hoja (±24 dp) y la lista del día.
	*anims = nil
	p.Cursor = lunes.AddDate(0, 0, 7)
	a.pintar()
	if !p.transCompacta.enCurso() || !casiIgual(p.transCompacta.dx(), DesplazamientoMes, 0.1) {
		t.Errorf("avanzar de semana en hoja compacta: enCurso=%v dx=%v (quiero true, +24)", p.transCompacta.enCurso(), p.transCompacta.dx())
	}
	if !p.transDia.enCurso() {
		t.Error("avanzar de semana también debe deslizar la lista del día")
	}
	p.transCompacta.anim.Tick(1)
	p.transDia.anim.Tick(1)
}

// TestTransicionVistasHorariasYAgenda verifica las transiciones direccionales en Semana,
// 3 días, Día (escritorio y teléfono) y Agenda: unidad por vista, eje horario y buscador
// fijos, recorte (`IsClip`), silencio al cambiar de vista o filtrar, y limpieza al acabar.
func TestTransicionVistasHorariasYAgenda(t *testing.T) {
	anims := capturarTransicionMes(t)
	a, w := appDeBanco(t, 1280, 800, VistaSemana)
	p := a.P
	lunes := InicioSemana(cursorDeBanco.In(p.zona()))
	p.Cursor = lunes
	a.porCal = map[string][]api.Instance{"c1": {{
		Event: api.Event{ID: "reunion", Summary: "Reunión", DTStart: lunes.Add(10 * time.Hour), DTEnd: lunes.Add(11 * time.Hour)},
		Start: lunes.Add(10 * time.Hour), End: lunes.Add(11 * time.Hour),
	}}}
	a.pintar()
	if p.transHorario.enCurso() {
		p.transHorario.anim.Tick(1)
	}
	if p.transMini.enCurso() {
		p.transMini.anim.Tick(1)
	}
	w.Canvas().Capture()

	cab0 := p.cabHorarioAct
	cuerpo0 := p.cuerpoHorarioAc
	if cab0 == nil || cuerpo0 == nil {
		t.Fatal("VistaSemana no registró cabHorarioAct/cuerpoHorarioAc")
	}
	rc0 := test.WidgetRenderer(cab0).(*cabeceraHorariaRenderer)
	if _, recorta := any(rc0).(interface{ IsClip() }); !recorta {
		t.Fatal("cabeceraHorariaRenderer debe implementar IsClip")
	}
	xColReposo := rc0.cols[0].fondo.Position().X
	xImanReposo := rc0.iman.Position().X
	rb0 := test.WidgetRenderer(cuerpo0.propio.(fyne.Widget)).(*cuerpoRenderer)
	xHoraReposo := rb0.horas[0][0].Position().X

	// 1. Semana: otro día de la MISMA semana no anima la rejilla horaria.
	*anims = nil
	p.Cursor = lunes.AddDate(0, 0, 2)
	a.pintar()
	if p.transHorario.enCurso() {
		t.Error("cambiar de día dentro de la misma semana no debe animar VistaSemana")
	}

	// Avanzar una semana: columnas y bloques entran desde +24 dp; imantado y horas quedan fijos.
	sigSemana := lunes.AddDate(0, 0, 7)
	a.porCal = map[string][]api.Instance{"c1": {{
		Event: api.Event{ID: "sig", Summary: "Siguiente", DTStart: sigSemana.Add(10 * time.Hour), DTEnd: sigSemana.Add(11 * time.Hour)},
		Start: sigSemana.Add(10 * time.Hour), End: sigSemana.Add(11 * time.Hour),
	}}}
	p.Cursor = sigSemana
	a.pintar()
	if !p.transHorario.enCurso() || p.transHorario.anim == nil {
		t.Fatal("avanzar una semana no arrancó transHorario")
	}
	w.Canvas().Capture()
	rc1 := test.WidgetRenderer(p.cabHorarioAct).(*cabeceraHorariaRenderer)
	rb1 := test.WidgetRenderer(p.cuerpoHorarioAc.propio.(fyne.Widget)).(*cuerpoRenderer)
	if got := rc1.cols[0].fondo.Position().X; !casiIgual(got, xColReposo+DesplazamientoMes, 0.1) {
		t.Errorf("cabecera semana fotograma 0: col[0].X=%v, quiero %v", got, xColReposo+DesplazamientoMes)
	}
	if got := rc1.iman.Position().X; got != xImanReposo {
		t.Errorf("el imantado de la cabecera se movió de %v a %v", xImanReposo, got)
	}
	if !rc1.velo.Visible() || !rc1.fondoEje.Visible() {
		t.Errorf("cabecera semana: velo=%v fondoEje=%v (quiero ambos visibles)", rc1.velo.Visible(), rc1.fondoEje.Visible())
	}
	if got := rb1.horas[0][0].Position().X; got != xHoraReposo {
		t.Errorf("el eje de horas se movió de %v a %v", xHoraReposo, got)
	}
	if len(rb1.bloques) != 1 || !casiIgual(rb1.bloques[0].Position().X, xColReposo+DesplazamientoMes, 0.1) {
		t.Errorf("bloque horario fotograma 0: bloques=%d X=%v (quiero %v)", len(rb1.bloques), rb1.bloques[0].Position().X, xColReposo+DesplazamientoMes)
	}
	if !rb1.velo.Visible() || !rb1.fondoEje.Visible() {
		t.Errorf("cuerpo semana: velo=%v fondoEje=%v (quiero ambos visibles)", rb1.velo.Visible(), rb1.fondoEje.Visible())
	}
	p.transHorario.anim.Tick(1)
	if got := rc1.cols[0].fondo.Position().X; !casiIgual(got, xColReposo, 0.1) || rc1.velo.Visible() || rb1.velo.Visible() {
		t.Errorf("semana fotograma 1: col.X=%v veloCab=%v veloCuerpo=%v", got, rc1.velo.Visible(), rb1.velo.Visible())
	}

	// 2. Cambiar de Semana a 3 días (aunque cambie el cursor) NO dispara deslizamiento.
	p.Vista = VistaDias
	p.Cursor = sigSemana.AddDate(0, 0, 1)
	a.pintar()
	if p.transHorario.enCurso() {
		t.Error("cambiar de VistaSemana a VistaDias no debe deslizar")
	}

	// 3. VistaDias: avanzar 3 días entra desde +24, retroceder 3 días desde -24.
	p.Cursor = p.Cursor.AddDate(0, 0, 3)
	a.pintar()
	if !p.transHorario.enCurso() || !casiIgual(p.transHorario.dx(), DesplazamientoMes, 0.1) {
		t.Errorf("avanzar en VistaDias: enCurso=%v dx=%v", p.transHorario.enCurso(), p.transHorario.dx())
	}
	p.Cursor = p.Cursor.AddDate(0, 0, -3)
	a.pintar()
	if !p.transHorario.enCurso() || !casiIgual(p.transHorario.dx(), -DesplazamientoMes, 0.1) {
		t.Errorf("retroceder en VistaDias: enCurso=%v dx=%v", p.transHorario.enCurso(), p.transHorario.dx())
	}
	p.transHorario.anim.Tick(1)

	// 4. VistaDia de escritorio: cambiar de día desliza ±24 dp.
	p.Vista = VistaDia
	a.pintar()
	if p.transHorario.enCurso() {
		t.Error("entrar en VistaDia desde VistaDias no debe deslizar")
	}
	p.Cursor = p.Cursor.AddDate(0, 0, 1)
	a.pintar()
	if !p.transHorario.enCurso() || !casiIgual(p.transHorario.dx(), DesplazamientoMes, 0.1) {
		t.Errorf("avanzar día en VistaDia: enCurso=%v dx=%v", p.transHorario.enCurso(), p.transHorario.dx())
	}
	p.transHorario.anim.Tick(1)

	// 5. VistaAgenda: cambiar de día desliza la lista (marcoTransicion con IsClip), pero
	// teclear en el buscador NO desliza y el buscador queda fijo.
	p.Vista = VistaAgenda
	a.pintar()
	if p.transAgenda.enCurso() || p.marcoAgendaActivo == nil {
		t.Fatalf("al entrar en agenda: enCurso=%v marco=%v", p.transAgenda.enCurso(), p.marcoAgendaActivo != nil)
	}
	mrAg := test.WidgetRenderer(p.marcoAgendaActivo).(*marcoTransicionRenderer)
	if _, recorta := any(mrAg).(interface{ IsClip() }); !recorta {
		t.Fatal("marcoTransicionRenderer de agenda debe implementar IsClip")
	}
	p.Cursor = p.Cursor.AddDate(0, 0, 7)
	a.pintar()
	if !p.transAgenda.enCurso() || !casiIgual(p.marcoAgendaActivo.hijo.Position().X, DesplazamientoMes, 0.1) {
		t.Errorf("avanzar periodo en agenda: enCurso=%v X=%v", p.transAgenda.enCurso(), p.marcoAgendaActivo.hijo.Position().X)
	}
	p.transAgenda.anim.Tick(1)
	if p.buscadorAgenda == nil {
		t.Fatal("agenda sin buscadorAgenda")
	}
	p.buscadorAgenda.PonerTexto("reunion")
	if p.transAgenda.enCurso() {
		t.Error("filtrar en el buscador de agenda no debe deslizar la lista")
	}

	// 6. Día del teléfono (horasDia bajo la hoja semanal): avanzar un día dentro de la misma
	// semana anima las horas (+24 dp) sin deslizar la hoja semanal.
	aTel, _ := appTelefono(t)
	pTel := aTel.P
	pTel.Vista = VistaDia
	pTel.Cursor = InicioSemana(cursorDeBanco.In(pTel.zona()))
	aTel.pintar()
	if pTel.transHorario.enCurso() {
		pTel.transHorario.anim.Tick(1)
	}
	if pTel.transCompacta.enCurso() {
		pTel.transCompacta.anim.Tick(1)
	}
	pTel.Cursor = pTel.Cursor.AddDate(0, 0, 1)
	aTel.pintar()
	if !pTel.transHorario.enCurso() || !casiIgual(pTel.transHorario.dx(), DesplazamientoMes, 0.1) {
		t.Errorf("avanzar día en VistaDia teléfono: transHorario enCurso=%v dx=%v", pTel.transHorario.enCurso(), pTel.transHorario.dx())
	}
	if pTel.transCompacta.enCurso() {
		t.Error("avanzar un día en la misma semana del teléfono no debe deslizar la hoja semanal")
	}
	pTel.transHorario.anim.Tick(1)
}

// TestTransicionMiniMesLateralYSelectorFecha comprueba la transición ±12 dp en el
// mini-mes del lateral (incluyendo la banda de semana y `IsClip`) y en el desplegable de
// fecha del formulario.
func TestTransicionMiniMesLateralYSelectorFecha(t *testing.T) {
	anims := capturarTransicionMes(t)
	a, w := appDeBanco(t, 1280, 800, VistaSemana)
	p := a.P

	miniDe := func() *MiniMes {
		t.Helper()
		m, _ := buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool { _, es := o.(*MiniMes); return es }).(*MiniMes)
		if m == nil {
			t.Fatal("no hay MiniMes en el lateral")
		}
		return m
	}

	m0 := miniDe()
	r0 := test.WidgetRenderer(m0).(*miniMesRenderer)
	gr0 := test.WidgetRenderer(r0.rejilla).(*rejillaMiniRenderer)
	if _, recorta := any(gr0).(interface{ IsClip() }); !recorta {
		t.Fatal("rejillaMiniRenderer debe implementar IsClip")
	}
	xCab0 := r0.titulo.Position().X
	xDia0 := r0.dias[0].Position().X

	// Avanzar de mes en el lateral (anima el mini-mes ±12 dp, y la semana ±24 dp).
	*anims = nil
	p.Cursor = p.Cursor.AddDate(0, 1, 0)
	a.pintar()
	if !p.transMini.enCurso() || p.transMini.anim == nil {
		t.Fatalf("mini-mes lateral: enCurso=%v anims=%d", p.transMini.enCurso(), len(*anims))
	}
	animMini := p.transMini.anim
	m1 := miniDe()
	r1 := test.WidgetRenderer(m1).(*miniMesRenderer)
	gr1 := test.WidgetRenderer(r1.rejilla).(*rejillaMiniRenderer)
	if got := r1.dias[0].Position().X; !casiIgual(got, xDia0+DesplazamientoMiniMes, 0.1) {
		t.Errorf("mini-mes fotograma 0: dia[0].X=%v, quiero %v", got, xDia0+DesplazamientoMiniMes)
	}
	if r1.titulo.Position().X != xCab0 {
		t.Errorf("el título del mini-mes se movió de %v a %v", xCab0, r1.titulo.Position().X)
	}
	if !gr1.velo.Visible() {
		t.Error("velo del mini-mes oculto en fotograma 0")
	}
	if r1.franja.Visible() {
		// La banda de semana se mueve con su primer día.
		var primero *diaMini
		for _, d := range r1.dias {
			if m1.enFranja(d.dia) {
				primero = d
				break
			}
		}
		if primero != nil && r1.franja.Position().X != primero.Position().X {
			t.Errorf("la banda de semana (%v) no se movió con su primer día (%v)", r1.franja.Position().X, primero.Position().X)
		}
	}
	animMini.Tick(1)
	if got := r1.dias[0].Position().X; !casiIgual(got, xDia0, 0.1) || gr1.velo.Visible() {
		t.Errorf("mini-mes fotograma 1: dia[0].X=%v velo=%v", got, gr1.velo.Visible())
	}

	// Selector de fecha del formulario (`selectorfecha.go`): avanzar de mes anima ±12 dp
	// con velo `menu-surface` y cerrar el desplegable para la animación.
	*anims = nil
	campo := ui.NuevaEntrada("")
	campo.PonerTexto(ui.EscribirFecha(cursorDeBanco) + ", " + ui.EscribirHora(cursorDeBanco))
	wForm := test.NewWindow(campo)
	t.Cleanup(wForm.Close)
	wForm.Resize(fyne.NewSize(600, 500))
	f := &formulario{p: p}
	f.abrirSelectorFecha(campo, func() time.Time { return cursorDeBanco })

	overlays := wForm.Canvas().Overlays().List()
	if len(overlays) == 0 {
		t.Fatal("el selector de fecha no abrió el desplegable")
	}
	var miniForm *MiniMes
	buscarObjeto(overlays[len(overlays)-1], func(o fyne.CanvasObject) bool {
		miniForm, _ = o.(*MiniMes)
		return miniForm != nil
	})
	if miniForm == nil || !miniForm.Superficie {
		t.Fatal("el desplegable no contiene el MiniMes de superficie")
	}
	miniForm.AlDesplazar(1)
	if len(*anims) != 1 {
		t.Fatalf("desplazar mes en selectorfecha arrancó %d animaciones (quiero 1)", len(*anims))
	}
	overlays = wForm.Canvas().Overlays().List()
	miniForm = nil
	buscarObjeto(overlays[len(overlays)-1], func(o fyne.CanvasObject) bool {
		miniForm, _ = o.(*MiniMes)
		return miniForm != nil
	})
	if miniForm == nil || !miniForm.trans.enCurso() {
		t.Fatal("el MiniMes del selector de fecha no quedó animándose")
	}
	if got := miniForm.fondoVelo(); got != "menu-surface" {
		t.Errorf("fondoVelo del selector de fecha = %q, quiero menu-surface", got)
	}
	(*anims)[0].Tick(1)
	if miniForm.trans.enCurso() {
		t.Error("la transición del selector de fecha no terminó en Tick(1)")
	}
}

// TestVistaDiasEnMovilAlineaElMenu vigila que en el teléfono (< 640), la vista de 3 días
// (`VistaDias`) alinea el selector de vista, buscar, recordatorios e invitaciones dentro
// del cajón lateral igual que mes/semana/día/agenda, sin duplicarlos en la barra superior;
// y que al volver a escritorio (>= 640) vuelven a la cabecera.
func TestVistaDiasEnMovilAlineaElMenu(t *testing.T) {
	a, w := appTelefono(t)
	p := a.P
	p.Recordatorios = []api.Reminder{
		{ID: "r1", Summary: "Dentista", DTStart: time.Date(2026, 11, 9, 8, 0, 0, 0, time.UTC)},
	}
	p.Invitaciones = 2
	a.recCargando = false

	// Cambiamos a la vista de 3 días en teléfono (390 px).
	p.Vista = VistaDias
	p.cajonAbierto = true
	a.pintar()

	if !p.enMovil() || p.compacta() {
		t.Fatalf("a 390 en VistaDias: enMovil=%v compacta=%v (quiero true, false)", p.enMovil(), p.compacta())
	}

	arm := w.Content().(*fyne.Container).Objects[0].(*ui.Armazon)
	// 1. Barra móvil alineada: título centrado, botón «Hoy» y aviso de pendientes.
	bm, ok := arm.BarraMovil.(*ui.BarraMovil)
	if !ok || !bm.TituloCentrado || bm.Titulo == "" || len(bm.Acciones) == 0 || bm.Aviso == "" {
		t.Fatalf("barra móvil en VistaDias desalineada: %+v", bm)
	}

	// 2. Cajón lateral: contiene el selector de vista, buscar, recordatorios e invitaciones.
	segCajon, _ := buscarObjeto(arm.Menu, func(o fyne.CanvasObject) bool { _, es := o.(*ui.Segmentado); return es }).(*ui.Segmentado)
	if segCajon == nil {
		t.Fatal("el cajón en VistaDias no lleva el selector de vista")
	}
	filaRec, _ := buscarObjeto(arm.Menu, func(o fyne.CanvasObject) bool {
		f, es := o.(*ui.FilaLateral)
		return es && f.Rotulo == "Recordatorios"
	}).(*ui.FilaLateral)
	if filaRec == nil {
		t.Fatal("el cajón en VistaDias no lleva Recordatorios")
	}
	test.Tap(filaRec)
	if !p.recEnCajon || !p.cajonAbierto {
		t.Fatalf("pulsar Recordatorios en VistaDias: desplegado=%v cajonAbierto=%v", p.recEnCajon, p.cajonAbierto)
	}

	// 3. Subcabecera de VistaDias: solo `[‹ | ›]` + título; sin selector, sin «Hoy», sin
	// buscar, sin campana ni invitaciones.
	cab, _ := buscarObjeto(arm.Contenido, func(o fyne.CanvasObject) bool { _, es := o.(*CabeceraVista); return es }).(*CabeceraVista)
	if cab == nil {
		t.Fatal("VistaDias necesita su subcabecera de flechas y rango")
	}
	if len(cab.Derecha) != 0 {
		t.Errorf("la cabecera de VistaDias en móvil tiene %d controles a la derecha y debe tener 0", len(cab.Derecha))
	}
	if buscarObjeto(cab, func(o fyne.CanvasObject) bool { _, es := o.(*ui.Segmentado); return es }) != nil {
		t.Error("el selector de vista sigue apareciendo en la cabecera superior en VistaDias móvil")
	}
	pil, _ := buscarObjeto(cab, func(o fyne.CanvasObject) bool { _, es := o.(*pildoraNavegacion); return es }).(*pildoraNavegacion)
	if pil == nil || pil.hoy != nil || pil.antes == nil || pil.despues == nil {
		t.Fatalf("la píldora de VistaDias móvil debe llevar solo [‹|›] sin Hoy: %+v", pil)
	}

	// 4. Flechas del selector en el cajón cruzan por VistaDias sin perder el foco ni cerrar el cajón.
	p.Vista = VistaSemana
	a.pintar()
	c := w.Canvas()
	c.Focus(p.grupoCajon)
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if p.Vista != VistaDias || !p.cajonAbierto || c.Focused() != p.grupoCajon {
		t.Fatalf("cruzar con flecha a VistaDias: vista=%d cajon=%v foco=%T", p.Vista, p.cajonAbierto, c.Focused())
	}

	// 5. Al cruzar el corte (>= 640) en VistaDias, pide rehacer y devuelve los controles a la cabecera.
	rehechos := 0
	p.AlRehacer = func() { rehechos++ }
	p.medirVentana(1024)
	if rehechos != 1 {
		t.Errorf("cruzar 640 en VistaDias llamó AlRehacer %d veces (quiero 1)", rehechos)
	}
	a.pintar()
	arm = w.Content().(*fyne.Container).Objects[0].(*ui.Armazon)
	if buscarObjeto(arm.Menu, func(o fyne.CanvasObject) bool { _, es := o.(*ui.Segmentado); return es }) != nil {
		t.Error("en escritorio (>= 640) el cajón no debe llevar el selector de vista")
	}
	cab, _ = buscarObjeto(arm.Contenido, func(o fyne.CanvasObject) bool { _, es := o.(*CabeceraVista); return es }).(*CabeceraVista)
	if cab == nil || buscarObjeto(cab, func(o fyne.CanvasObject) bool { _, es := o.(*ui.Segmentado); return es }) == nil {
		t.Error("en escritorio (>= 640) la cabecera de VistaDias debe llevar el selector de vista")
	}
}
