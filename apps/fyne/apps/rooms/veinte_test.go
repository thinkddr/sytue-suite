// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// servicioConMio es el de siempre con un mensaje mío al final del canal y otro largo.
func servicioConMio() *servicioFalso {
	s := servicioConDos()
	base := s.mensajes["c1"][3].CreatedAt
	s.mensajes["c1"] = append(s.mensajes["c1"],
		api.RoomsMessage{
			ID: "largo", AuthorSub: "ana", AuthorName: "Ana", Body: strings.Repeat("Una línea.\n", 60),
			CreatedAt: base.Add(time.Minute),
		},
		api.RoomsMessage{ID: "mio", AuthorSub: "yo", AuthorName: "Yo", Body: "Lo miro en #equipo", CreatedAt: base.Add(2 * time.Minute)})
	return s
}

func salaConMio(t *testing.T) (*Sala, *servicioFalso, map[time.Duration]func(), fyne.Window) {
	t.Helper()
	s := servicioConMio()
	sa, plazos, w := salaEn(t, s, 1280)
	sa.Almacen = almacenFalso{}
	sa.Arrancar(context.Background())
	return sa, s, plazos, w
}

func (sa *Sala) mensajeDePrueba(t *testing.T, id string) Mensaje {
	t.Helper()
	for _, m := range sa.P.Canal.Historial.Mensajes {
		if m.ID == id {
			return m
		}
	}
	t.Fatalf("no está el mensaje %q", id)
	return Mensaje{}
}

// Borrar deja seis segundos para deshacerlo: la fila dice que se VA a borrar, y el borrado
// sale al acabar el plazo aunque se haya cambiado de canal. Al cerrar la app sale ya, antes
// de que nada lo pueda dejar sin mandar.
//
// VISTO EN ROJO (2026-12-22): sin `MandarBorrados` en `Parar`, el último caso no pide nada.
func TestDeshacerElBorrado(t *testing.T) {
	sa, s, plazos, _ := salaConMio(t)
	h := sa.P.Canal.Historial
	mio := sa.mensajeDePrueba(t, "mio")

	sa.PedirBorrar(mio)
	if s.pidio("Delete(mio)") || plazos[PlazoBorrado] == nil {
		t.Fatalf("borrar no deja plazo: %v", s.llamadas)
	}
	f := filaDe(t, h, "mio")
	if !strings.Contains(f.Mensaje.Cuerpo, sa.P.T.T("message.deleting", nil)) || f.enlaceCuerpo == nil {
		t.Fatalf("la fila que espera dice %q", f.Mensaje.Cuerpo)
	}
	test.Tap(f.enlaceCuerpo)
	if plazos[PlazoBorrado] != nil || filaDe(t, h, "mio").Mensaje.Cuerpo != "Lo miro en #equipo" {
		t.Error("«Deshacer» no lo deja como estaba")
	}

	sa.PedirBorrar(mio)
	plazo := plazos[PlazoBorrado]
	sa.Elegir(sa.P.Lateral.Canales[1])
	if s.pidio("Delete(mio)") {
		t.Fatal("cambiar de canal lo borra antes de tiempo")
	}
	plazo()
	if !s.pidio("Delete(mio)") {
		t.Error("el plazo acaba y el borrado no sale")
	}

	sa, s, _, _ = salaConMio(t)
	sa.PedirBorrar(sa.mensajeDePrueba(t, "mio"))
	sa.Parar()
	if !s.pidio("Delete(mio)") || sa.borrandose.Espera("mio") {
		t.Errorf("cerrar la app deja un borrado sin mandar: %v", s.llamadas)
	}
}

func TestUnBorradoQueFallaSeDice(t *testing.T) {
	sa, s, plazos, _ := salaConMio(t)
	s.errAccion = &api.Error{Status: 500}
	sa.PedirBorrar(sa.mensajeDePrueba(t, "mio"))
	plazos[PlazoBorrado]()
	if f := filaDe(t, sa.P.Canal.Historial, "mio"); f.Mensaje.Cuerpo != "Lo miro en #equipo" {
		t.Errorf("el que no se pudo borrar dice %q", f.Mensaje.Cuerpo)
	}
	if !slices.ContainsFunc(sa.P.Avisos.Avisos(), func(a *ui.Aviso) bool { return a.Titulo == sa.P.T.T("message.deleteFailed", nil) }) {
		t.Error("el fallo no se dice")
	}
}

// Citar escribe en la caja, detrás de lo que hubiera: no manda nada.
func TestCitarEscribeEnLaCaja(t *testing.T) {
	sa, s, _, _ := salaConMio(t)
	c := sa.P.Canal.Compositor
	c.PonerTexto("Antes")
	sa.Citar(sa.mensajeDePrueba(t, "m1"))
	if got := c.Texto(); !strings.HasPrefix(got, "Antes\n\n> **Ana:** hola") {
		t.Errorf("la caja dice %q", got)
	}
	if slices.ContainsFunc(s.llamadas, func(l string) bool { return strings.HasPrefix(l, "Post") }) {
		t.Error("citar no manda")
	}
}

// Seleccionar varios: se copian, se guardan, se reenvían en orden y se borran los propios.
func TestSeleccionarVarios(t *testing.T) {
	sa, s, plazos, _ := salaConMio(t)
	copiado := ""
	sa.Copiar = func(x string) { copiado = x }
	h, vista := sa.P.Canal.Historial, sa.P.Canal
	elegir := func(ids ...string) {
		for _, id := range ids {
			sa.alternarElegido(sa.mensajeDePrueba(t, id))
		}
	}
	elegir("mio", "m1")
	if vista.Lote == nil || filaDe(t, h, "m1").casilla == nil || !filaDe(t, h, "m1").casilla.Marcada || filaDe(t, h, "m4").casilla.Marcada {
		t.Fatal("la selección no se ve en las filas")
	}
	pulsar := func(clave string) {
		t.Helper()
		for _, b := range vista.Lote.Acciones {
			if b.Texto == sa.P.T.T(clave, nil) {
				test.Tap(b)
				return
			}
		}
		t.Fatalf("la barra no tiene %q", clave)
	}
	// Con uno ajeno, borrar no borra ninguno.
	pulsar("action.delete")
	if sa.borrandose.Espera("mio") {
		t.Error("borra con uno ajeno entre los elegidos")
	}
	pulsar("action.copy")
	if a, b := strings.Index(copiado, "Ana: hola"), strings.Index(copiado, "Yo: Lo miro"); a < 0 || b < a {
		t.Errorf("lo copiado es %q", copiado)
	}
	if vista.Lote != nil || sa.extras.Eligiendo || filaDe(t, h, "m1").casilla != nil {
		t.Error("copiar no acaba la selección")
	}

	elegir("m1", "mio")
	pulsar("message.forward")
	if sa.reenviar.Cuantos != 2 {
		t.Fatalf("reenvía %d", sa.reenviar.Cuantos)
	}
	// El segundo falla: al reintentar no se repite el que ya salió.
	veces := 0
	sa.S = &postQueFalla{servicioFalso: s, falla: func() bool { veces++; return veces == 2 }}
	sa.reenviar.AlElegir(sa.P.Lateral.Canales[1])
	sa.reenviar.AlElegir(sa.P.Lateral.Canales[1])
	var salieron []string
	for _, l := range s.llamadas {
		if strings.HasPrefix(l, "Post(d1") {
			salieron = append(salieron, l)
		}
	}
	if len(salieron) != 2 || !strings.Contains(salieron[0], "hola") || !strings.Contains(salieron[1], "Lo miro") {
		t.Errorf("salieron %q", salieron)
	}
	sa.S = s

	elegir("mio")
	pulsar("action.delete")
	if !sa.borrandose.Espera("mio") || plazos[PlazoBorrado] == nil {
		t.Error("borrar lo propio no empieza el plazo")
	}
	sa.borrandose.Deshacer("mio")

	// Escape la acaba antes que nada, y cambiar de canal también.
	elegir("m1")
	if !sa.atras() || sa.extras.Eligiendo {
		t.Error("Escape no acaba la selección")
	}
	elegir("m1")
	sa.Elegir(sa.P.Lateral.Canales[1])
	if sa.extras.Eligiendo || vista.Lote != nil {
		t.Error("la selección sobrevive al cambio de canal")
	}
}

type postQueFalla struct {
	*servicioFalso
	falla func() bool
}

func (p *postQueFalla) Post(ctx context.Context, c, texto string) (api.RoomsMessage, error) {
	if p.falla() {
		return api.RoomsMessage{}, &api.Error{Status: 503}
	}
	return p.servicioFalso.Post(ctx, c, texto)
}

// Un recordatorio guarda el identificador y no el texto, avisa a su hora y lleva al mensaje.
func TestRecordarUnMensaje(t *testing.T) {
	sa, s, plazos, _ := salaConMio(t)
	al := sa.Almacen.(almacenFalso)
	ahora := reloj()()
	sa.Ahora = func() time.Time { return ahora }
	sa.ponerRecordatorio(Recordatorio{Canal: "c1", Mensaje: "mio", Cuando: ahora.Add(time.Hour).UnixMilli()})
	if g := al[ClaveRecordatorios]; !strings.Contains(g, `"mio"`) || strings.Contains(g, "Lo miro") || strings.Contains(g, "equipo") {
		t.Errorf("se guarda %q: ha de bastar el identificador", g)
	}
	if sa.P.Lateral.Recordatorios != 1 || !sa.recordado("mio") || plazos[CadaRecordatorio] == nil {
		t.Fatal("no queda pendiente")
	}
	sistema := ""
	sa.AvisarSistema = func(titulo, cuerpo string) { sistema = titulo + "|" + cuerpo }
	sa.enFondo = true
	plazos[CadaRecordatorio]()
	if sistema != "" {
		t.Fatal("avisa antes de su hora")
	}
	ahora = ahora.Add(2 * time.Hour)
	plazos[CadaRecordatorio]()
	if sistema != sa.P.T.T("remind.due", nil)+"|" {
		t.Errorf("el aviso del sistema es %q y no puede decir de qué canal es", sistema)
	}
	avisos := sa.P.Avisos.Avisos()
	a := avisos[len(avisos)-1]
	if a.Descripcion != "#equipo" || a.Duracion >= 0 {
		t.Fatalf("el aviso: %+v", a)
	}
	a.AlPulsarAccion()
	if !s.pidio("Around(c1,mio)") {
		t.Errorf("el aviso no lleva al mensaje: %v", s.llamadas)
	}
	if sa.P.Lateral.Recordatorios != 0 || al[ClaveRecordatorios] != "[]" && al[ClaveRecordatorios] != "null" {
		t.Errorf("el que ha avisado sigue guardado: %q", al[ClaveRecordatorios])
	}
}

func TestNoMolestarCruzaLaMedianoche(t *testing.T) {
	a := func(h int) time.Time { return time.Date(2026, 9, 14, h, 0, 0, 0, time.Local) }
	noche := api.RoomsNotifyPrefs{DNDStart: 22 * 60, DNDEnd: 7 * 60}
	for h, quiero := range map[int]bool{23: true, 1: true, 12: false, 7: false} {
		if d := EnNoMolestar(noche, a(h)); d != quiero {
			t.Errorf("a las %d: %v", h, d)
		}
	}
	if EnNoMolestar(api.RoomsNotifyPrefs{DNDStart: 480, DNDEnd: 480}, a(8)) {
		t.Error("inicio igual a fin es que no hay")
	}
}

// «Menciones» junta las de todos los canales, lo último primero, sin las propias ni las de
// alguien bloqueado, y sin preguntarle nada al servicio.
func TestElPanelDeMenciones(t *testing.T) {
	s := servicioConDos()
	base := time.Date(2026, 9, 21, 9, 0, 0, 0, time.UTC)
	s.mensajes["c1"] = append(s.mensajes["c1"],
		api.RoomsMessage{ID: "a", ChannelID: "c1", AuthorSub: "ana", AuthorName: "Ana", Body: "@Yo mira", Mentions: []string{"yo"}, CreatedAt: base.Add(time.Hour)},
		api.RoomsMessage{ID: "mia", ChannelID: "c1", AuthorSub: "yo", Body: "@channel yo mismo", CreatedAt: base.Add(time.Hour)})
	s.mensajes["d1"] = []api.RoomsMessage{
		{ID: "b", ChannelID: "d1", AuthorSub: "beto", AuthorName: "Beto", Body: "@here a todos", CreatedAt: base.Add(2 * time.Hour)},
	}
	sa, _, _ := salaEn(t, s, 1280)
	sa.Arrancar(context.Background())
	sa.AbrirPanel(PanelMenciones)
	ids := make([]string, 0, len(sa.lista.Mensajes))
	for _, m := range sa.lista.Mensajes {
		ids = append(ids, m.ID)
	}
	if !slices.Equal(ids, []string{"b", "a"}) || sa.P.Lateral.Panel != PanelMenciones {
		t.Errorf("menciones: %v", ids)
	}
	if slices.ContainsFunc(s.llamadas, func(l string) bool { return strings.HasPrefix(l, "Search") }) {
		t.Error("las menciones se buscan en el servicio")
	}
	s.errMens = &api.Error{Status: 500}
	sa.cargarLista()
	if sa.lista.Estado != Error {
		t.Error("sin un canal leído dice que no hay menciones")
	}
}

// «Solo sin leer» deja lo pendiente y el canal abierto, y sobrevive a cerrar la app.
func TestSoloSinLeer(t *testing.T) {
	s := servicioConDos()
	s.canales = append(s.canales, api.RoomsChannel{ID: "c2", Name: "leido", Kind: "public"})
	sa, _, _ := salaEn(t, s, 1280)
	al := almacenFalso{}
	sa.Almacen = al
	sa.Arrancar(context.Background())
	l := sa.P.Lateral
	visibles := func() (ids []string) {
		for _, g := range l.grupos() {
			for _, c := range g.Canales {
				ids = append(ids, c.ID)
			}
		}
		slices.Sort(ids)
		return ids
	}
	if got := visibles(); !slices.Equal(got, []string{"c1", "c2", "d1"}) {
		t.Fatalf("sin filtro: %v", got)
	}
	l.AlSoloSinLeer(true)
	if got := visibles(); !slices.Equal(got, []string{"c1", "d1"}) {
		t.Errorf("con el filtro: %v", got)
	}
	if al[ClaveSoloSinLeer] != "true" {
		t.Errorf("no se recuerda: %v", al)
	}
	sa.Elegir(l.Canales[slices.IndexFunc(l.Canales, func(c Canal) bool { return c.ID == "d1" })])
	if got := visibles(); !slices.Equal(got, []string{"d1"}) {
		t.Errorf("leído todo, queda el abierto: %v", got)
	}
}

// `#` completa los canales propios, y pulsar un `#canal` en un mensaje lo abre. Lo que no
// es un canal de quien lee se queda en texto.
func TestEnlazarUnCanal(t *testing.T) {
	sa, _, _, _ := salaConMio(t)
	c := sa.P.Canal.Compositor
	teclear(c, "mira #equ")
	c.area.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if c.Texto() != "mira #equipo " {
		t.Fatalf("«#equ» se completa como %q", c.Texto())
	}
	if got := sa.extras.Canales; !slices.Equal(got, []string{"equipo"}) {
		t.Errorf("se pueden enlazar %v: ni directos ni archivados", got)
	}
	sa.Elegir(sa.P.Lateral.Canales[1])
	sa.abrirCitado("EQUIPO")
	if sa.abierto != "c1" {
		t.Errorf("se abre %q", sa.abierto)
	}
}

// Con «Enviar con Ctrl/⌘+Intro», Intro solo parte la línea.
func TestEnviarConCtrlIntro(t *testing.T) {
	sa, s, _, _ := salaConMio(t)
	c := sa.P.Canal.Compositor
	intro := &fyne.KeyEvent{Name: fyne.KeyReturn}
	ctrlIntro := &desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierControl}
	sa.EnviarConCtrl(true)
	c.PonerTexto("uno")
	if c.tecla(intro) {
		t.Error("Intro envía")
	}
	if !c.atajo(ctrlIntro) || !s.pidio("Post(c1,uno)") {
		t.Errorf("Ctrl+Intro no envía: %v", s.llamadas)
	}
	if sa.Almacen.(almacenFalso)[ClaveCtrlIntro] != "true" {
		t.Error("no se recuerda")
	}
	sa.EnviarConCtrl(false)
	c.PonerTexto("dos")
	if !c.tecla(intro) || !s.pidio("Post(c1,dos)") {
		t.Error("apagado, Intro ya no envía")
	}
}

// Una respuesta guardada entra en la caja y no sale sola.
func TestRespuestasGuardadas(t *testing.T) {
	sa, s, _, w := salaConMio(t)
	c := sa.P.Canal.Compositor
	c.PonerTexto("Gracias, lo miro hoy.")
	sa.AbrirRespuestas(c)
	sa.guardarRespuestas([]Respuesta{{Nombre: "gracias", Texto: "Gracias, lo miro hoy."}})
	sa.pregunta.Cerrar()
	c.PonerTexto("/gracias")
	c.Someter()
	if c.Texto() != "Gracias, lo miro hoy." {
		t.Errorf("la caja dice %q", c.Texto())
	}
	if slices.ContainsFunc(s.llamadas, func(l string) bool { return strings.HasPrefix(l, "Post") }) {
		t.Error("una respuesta guardada sale sola")
	}
	if w.Canvas().Overlays().Top() != nil {
		t.Error("el diálogo sigue abierto")
	}
}

// Los emoji recientes: el que se usa sube a la barra y se recuerda.
func TestEmojiRecientes(t *testing.T) {
	sa, _, _, _ := salaConMio(t)
	sa.P.Canal.Historial.AlReaccionar(sa.mensajeDePrueba(t, "m1"), "🦆")
	if sa.extras.Recientes[0] != "🦆" || Rapidas(sa.extras.Recientes)[0] != "🦆" {
		t.Errorf("recientes: %v", sa.extras.Recientes)
	}
	if !strings.Contains(sa.Almacen.(almacenFalso)[ClaveRecientes], "🦆") {
		t.Error("no se recuerda")
	}
}

// Un mensaje largo se pliega, y se despliega en su sitio.
func TestPlegarMensajesLargos(t *testing.T) {
	sa, _, _, _ := salaConMio(t)
	f := filaDe(t, sa.P.Canal.Historial, "largo")
	if f.enlaceCuerpo == nil || f.enlaceCuerpo.Texto != sa.P.T.T("message.showMore", nil) {
		t.Fatal("uno de 60 líneas no se pliega")
	}
	corto := f.Size().Height
	test.Tap(f.enlaceCuerpo)
	if f.enlaceCuerpo.Texto != sa.P.T.T("message.showLess", nil) || f.Size().Height <= corto {
		t.Errorf("desplegado mide %v y plegado %v", f.Size().Height, corto)
	}
	if filaDe(t, sa.P.Canal.Historial, "mio").enlaceCuerpo != nil {
		t.Error("uno corto no se pliega")
	}
}

// Ir a una fecha: pregunta al servicio por el día y nada más que el día.
func TestIrAUnaFecha(t *testing.T) {
	sa, s, _, _ := salaConMio(t)
	id, err := buscarFecha(context.Background(), s, "c1", time.Date(2026, 9, 21, 0, 0, 0, 0, time.UTC))
	if err != nil || id == "" {
		t.Fatalf("buscarFecha = %q, %v", id, err)
	}
	sa.AbrirIrAFecha()
	if sa.pregunta == nil || sa.pregunta.Foco == nil {
		t.Error("el diálogo no se abre con el foco en la fecha")
	}
}
