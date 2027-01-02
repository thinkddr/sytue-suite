// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Lo que hacen las funciones de la tanda al escribir, al programar y en las reglas.

// ---- Guardar, descartar y enviar (M36, M37, M44) ----

// aPasos deja las llamadas al servicio esperando: así se ve lo que pasa con una en camino.
func aPasos(b *Buzon) (siguiente func()) {
	var cola []func()
	b.Lanzar = func(f func()) { cola = append(cola, f) }
	return func() {
		if len(cola) > 0 {
			f := cola[0]
			cola = cola[1:]
			f()
		}
	}
}

// «Enviar» pulsado con el autoguardado en camino espera a que acabe y envía UNA vez, y el
// borrador que dejó el autoguardado no se queda en Borradores.
func TestEnviarEsperaAlAutoguardado(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	b.abrirRedactor(Borrador{Para: "grace@example.org, ", Asunto: "Obra", Cuerpo: "Hola"})
	rd := b.redaccion
	siguiente := aPasos(b)
	b.guardarBorrador(rd, true, false)
	if rd.enviar.Inerte {
		t.Error("el autoguardado apaga «Enviar»")
	}
	b.enviar(rd, avisosVistos{})
	b.enviar(rd, avisosVistos{})
	if s.pidio("Send") != 0 || !rd.enviar.Cargando {
		t.Fatal("no espera a que acabe de guardarse")
	}
	siguiente() // acaba el guardado: se envía
	if rd.r.B.ID == "" {
		t.Fatal("el envío no lleva el borrador que hay que quitar")
	}
	for range 6 {
		siguiente()
	}
	if s.pidio("Send") != 1 || s.pidio("SaveDraft") != 1 || !slices.Contains(s.llamadas, "Delete(d1)") {
		t.Errorf("llamadas: %v", s.llamadas)
	}
}

// El guardado a mano sí apaga «Enviar».
func TestGuardarAManoApagaEnviar(t *testing.T) {
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	b.abrirRedactor(Borrador{Para: "grace@example.org, ", Asunto: "Obra"})
	siguiente := aPasos(b)
	b.guardarBorrador(b.redaccion, false, false)
	if !b.redaccion.enviar.Inerte {
		t.Error("guardando a mano, «Enviar» sigue activo")
	}
	siguiente()
	if b.redaccion.enviar.Inerte {
		t.Error("ya guardado, «Enviar» sigue apagado")
	}
}

func TestElPieDiceCuandoSeGuardo(t *testing.T) {
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	b.abrirRedactor(Borrador{Asunto: "Obra"})
	rd := b.redaccion
	siguiente := aPasos(b)
	b.guardarBorrador(rd, true, false)
	if got := rd.pie.estado.Texto; got != b.P.T.T("compose.saving", nil) {
		t.Errorf("guardando dice %q", got)
	}
	siguiente()
	if got := rd.pie.estado.Texto; got == "" || got == b.P.T.T("compose.saving", nil) || rd.guardadoA.IsZero() {
		t.Errorf("guardado dice %q", got)
	}
}

// La papelera del pie pregunta con contenido y se lleva también lo autoguardado; vacío, cierra.
func TestDescartarPreguntaYBorraLoGuardado(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := ventanaConTodas(t, s)
	b.Redactar()
	b.descartar(b.redaccion)
	if b.redaccion != nil || w.Canvas().Overlays().Top() != nil {
		t.Fatal("vacío, tenía que cerrar sin preguntar")
	}
	b.abrirRedactor(Borrador{Asunto: "Obra", Cuerpo: "Hola"})
	rd := b.redaccion
	b.guardarBorrador(rd, true, false)
	b.descartar(rd)
	if b.redaccion != rd || s.pidio("Delete") != 0 {
		t.Fatal("no pregunta")
	}
	confirmar(t, b, "common.cancel")
	if b.redaccion != rd || s.pidio("Delete") != 0 {
		t.Fatal("cancelar lo tira igual")
	}
	b.descartar(rd)
	confirmar(t, b, "compose.discardConfirm")
	if b.redaccion != nil || !slices.Contains(s.llamadas, "Delete(d1)") {
		t.Errorf("queda en Borradores lo autoguardado: %v", s.llamadas)
	}
}

// Con el guardado en camino aún no hay id que borrar: se espera a tenerlo.
func TestDescartarEsperaAlGuardadoEnCamino(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	b.abrirRedactor(Borrador{Asunto: "Obra", Cuerpo: "Hola"})
	rd := b.redaccion
	siguiente := aPasos(b)
	b.guardarBorrador(rd, true, false)
	b.descartar(rd)
	confirmar(t, b, "compose.discardConfirm")
	for range 6 {
		siguiente()
	}
	if b.redaccion != nil || s.pidio("SaveDraft") != 1 || !slices.Contains(s.llamadas, "Delete(d1)") {
		t.Errorf("abierto %v, %v", b.redaccion != nil, s.llamadas)
	}
}

// Un borrador que no se puede leer no se abre: el autoguardado escribiría encima del bueno.
func TestUnBorradorQueNoSeLeeNoSeAbre(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	m := MensajeDe(sobre("roto", "hr", "dr", "A medias", true, 0))
	b.abrirBorrador(m)
	if b.redaccion != nil || s.pidio("SaveDraft") != 0 {
		t.Fatal("se ha abierto con el extracto")
	}
	a := avisoDe(t, b, b.P.T.T("compose.draftOpenFailed", nil))
	if a.RotuloAccion != b.P.T.T("common.retry", nil) {
		t.Fatalf("el aviso ofrece %q", a.RotuloAccion)
	}
	s.crudo["roto"] = "Subject: A medias\r\nTo: ana@example.org\r\n\r\nLo bueno\r\n"
	a.AlPulsarAccion()
	if b.redaccion == nil || b.redaccion.r.B.ID != "roto" || !strings.Contains(b.redaccion.r.B.Cuerpo, "Lo bueno") {
		t.Error("«Reintentar» no lo abre")
	}
}

// ---- Direcciones (F12, F13, M41, M42) ----

func TestLaCopiaParaMi(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	b.guardarAqui(ClaveCopiaParaMi, CopiaEnCCO)
	b.Redactar()
	br := b.redaccion.r.B
	if !strings.Contains(br.Cco, "ada@example.org") || br.Cc != "" {
		t.Fatalf("CC %q, CCO %q", br.Cc, br.Cco)
	}
	if br.ConContenido() {
		t.Error("con solo mi copia, el redactor está vacío: cerrar no tiene que guardar nada")
	}
	b.cerrarGuardando(b.redaccion)
	if s.pidio("SaveDraft") != 0 {
		t.Error("ha dejado un borrador vacío")
	}
	// Un borrador que ya existía se abre como estaba.
	s.crudo["m2"] = "Subject: A medias\r\nTo: ana@example.org\r\n\r\nHola\r\n"
	b.abrirBorrador(MensajeDe(sobre("m2", "h2", "dr", "A medias", true, 0)))
	if b.redaccion.r.B.Cco != "" {
		t.Error("al abrir un borrador se le ha añadido la copia")
	}
}

func muchasDirecciones(n int) string {
	var sb strings.Builder
	for i := range n {
		sb.WriteString("p" + strconvInt(i) + "@example.org, ")
	}
	return sb.String()
}

func TestMuchasDireccionesALaVista(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := ventanaConTodas(t, s)
	b.abrirRedactor(Borrador{Para: muchasDirecciones(TopeALaVista + 1), Asunto: "Obra", Cuerpo: "Hola"})
	rd := b.redaccion
	b.enviar(rd, avisosVistos{})
	if !hayDialogo(w.Canvas(), b.P.T.T("compose.manyTitle", nil)) || s.pidio("Send") != 0 {
		t.Fatal("no pregunta con más de diez a la vista")
	}
	confirmar(t, b, "compose.manyMove")
	if s.pidio("Send") != 0 || rd.r.B.Cc != "" || !strings.Contains(rd.r.B.Para, "ada@example.org") ||
		len(direccionesLaxas(rd.r.B.Cco)) != TopeALaVista+1 {
		t.Errorf("«Pasar a CCO» solo cambia los campos: %+v, %d envíos", rd.r.B, s.pidio("Send"))
	}
	// Justo diez no pregunta, y «Enviar igual» lo envía una vez.
	if b.preguntoPorMuchas(&redaccion{r: &Redactor{B: Borrador{Para: muchasDirecciones(TopeALaVista)}}}, func() {}) {
		t.Error("con diez no se pregunta")
	}
}

func TestPegarUnaColumnaDeDirecciones(t *testing.T) {
	c := NuevoCampoDirecciones("Para")
	repetidas := 0
	c.AlRepetida = func() { repetidas++ }
	c.Poner("ana@example.org, ")
	if !c.pegar("luis@example.org\nAna <ANA@example.org>\n\"Ruiz, Eva\" <eva@example.org>\n") {
		t.Fatal("no se ha hecho cargo de lo pegado")
	}
	fichas, actual := PartirDirecciones(c.Valor)
	if !slices.Equal(fichas, []string{"ana@example.org", "luis@example.org", "\"Ruiz, Eva\" <eva@example.org>"}) || actual != "" {
		t.Errorf("fichas %q, a medias %q", fichas, actual)
	}
	if repetidas == 0 {
		t.Error("no dice que Ana ya estaba")
	}
}

func TestLaMismaDireccionEnDosCampos(t *testing.T) {
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	b.abrirRedactor(Borrador{Para: "ana@example.org, ", Cc: "Ana <ana@example.org>, luis@example.org, ", Asunto: "Obra"})
	r := b.redaccion.r
	if len(r.cc.fichas) != 2 || !r.cc.fichas[0].repetida() || r.cc.fichas[1].repetida() {
		t.Fatal("la que está en Para y en CC no se señala, o se señala de más")
	}
	// Se señala, pero no impide enviar.
	if aLaVista(r.B.Para, r.B.Cc) != 2 {
		t.Errorf("cuenta %d personas y son dos", aLaVista(r.B.Para, r.B.Cc))
	}
}

// ---- Adjuntos (F14, M39, M40, M45) ----

func fotoGrande(t *testing.T, ruta string) {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 3000, 2000))
	for y := range 2000 {
		for x := range 3000 {
			// Con ruido: un color liso pesaría menos de un mega.
			im.Set(x, y, color.RGBA{uint8(x * y), uint8(x ^ y), uint8(x*7 + y*13), 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, im, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// La foto se guarda como se hizo y el EXIF dice cómo mirarla: reducida ya no lo lleva.
func TestEnderezarLasOchoOrientaciones(t *testing.T) {
	const a, b, c, d, e, f = 1, 2, 3, 4, 5, 6
	src := image.NewRGBA(image.Rect(0, 0, 3, 2)) // a b c / d e f
	for i := range 6 {
		src.SetRGBA(i%3, i/3, color.RGBA{R: uint8(i + 1), A: 255})
	}
	for orientacion, quiere := range map[uint16][][]uint8{
		0: {{a, b, c}, {d, e, f}}, 1: {{a, b, c}, {d, e, f}}, 2: {{c, b, a}, {f, e, d}},
		3: {{f, e, d}, {c, b, a}}, 4: {{d, e, f}, {a, b, c}}, 5: {{a, d}, {b, e}, {c, f}},
		6: {{d, a}, {e, b}, {f, c}}, 7: {{f, c}, {e, b}, {d, a}}, 8: {{c, f}, {b, e}, {a, d}},
	} {
		im := enderezar(src, orientacion)
		var hay [][]uint8
		for y := range im.Rect.Dy() {
			var fila []uint8
			for x := range im.Rect.Dx() {
				fila = append(fila, im.RGBAAt(x, y).R)
			}
			hay = append(hay, fila)
		}
		if !slices.EqualFunc(hay, quiere, slices.Equal) {
			t.Errorf("orientación %d: %v, y es %v", orientacion, hay, quiere)
		}
	}
}

func TestSoltarFicherosEnElRedactor(t *testing.T) {
	dir := t.TempDir()
	nota, foto := filepath.Join(dir, "nota.txt"), filepath.Join(dir, "obra.jpg")
	_ = os.WriteFile(nota, []byte("hola"), 0o600)
	fotoGrande(t, foto)
	b, w, _ := ventanaConTodas(t, servicioConTodas())
	uris := []fyne.URI{storage.NewFileURI(nota), storage.NewFileURI(foto), storage.NewFileURI(filepath.Join(dir, "no-esta.pdf"))}
	if b.SoltarFicheros(uris) {
		t.Fatal("sin el redactor abierto no son para él")
	}
	b.abrirRedactor(Borrador{Asunto: "Obra"})
	b.Arrastrar(true)
	if !b.redaccion.r.Soltando || !hayTexto(w.Canvas(), b.P.T.T("compose.dropHint", nil)) {
		t.Error("al arrastrar por encima no se dice que se puede soltar")
	}
	if !b.SoltarFicheros(uris) || b.redaccion.r.Soltando {
		t.Fatal("no los coge, o se queda el velo puesto")
	}
	if !hayDialogo(w.Canvas(), b.P.T.T("compose.photoTitle", nil)) {
		t.Fatal("la foto grande no pregunta")
	}
	confirmar(t, b, "compose.photoReduce")
	as := b.redaccion.r.B.Adjuntos
	if len(as) != 2 || as[0].Nombre != "nota.txt" || as[1].Nombre != "obra.jpg" {
		t.Fatalf("han entrado %d", len(as))
	}
	c, _, err := image.DecodeConfig(bytes.NewReader(as[1].Datos))
	if err != nil || c.Width != 2048 || c.Height != 1365 {
		t.Errorf("la foto ha quedado de %d×%d: %v", c.Width, c.Height, err)
	}
	avisoDe(t, b, b.P.T.T("compose.attachSkipped", map[string]any{"names": "no-esta.pdf"}))
}

// Los ficheros de una misma tanda van a un solo correo, y el que se estaba escribiendo se guarda
// sin ellos. Lo que no es un fichero normal no se lee.
//
// VISTO EN ROJO (24-12-2026) sin parar la espera anterior (el que llega tarde iría a otro
// correo) y con Rutas dentro del borrador (al reabrirlo se adjuntarían otra vez).
func TestUnaTandaDeFicherosEsUnCorreoNuevo(t *testing.T) {
	dir := t.TempDir()
	uno, dos := filepath.Join(dir, "uno.txt"), filepath.Join(dir, "dos (copia).txt")
	_ = os.WriteFile(uno, []byte("1"), 0o600)
	_ = os.WriteFile(dos, []byte("2"), 0o600)
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	b.abrirRedactor(Borrador{Asunto: "A medias"})
	antes := b.redaccion
	var toca func()
	vivas := 0
	b.Esperar = func(_ time.Duration, f func()) func() { toca = f; vivas++; return func() { vivas-- } }
	b.AdjuntarANuevo(uno)
	b.AdjuntarANuevo(dos, dir)
	if vivas != 1 {
		t.Errorf("hay %d esperas en marcha: el segundo no alarga la del primero", vivas)
	}
	toca()
	rd := b.redaccion
	if rd == nil || rd == antes || rd.r.B.Asunto != "" || rd.r.B.Rutas != nil {
		t.Fatalf("no es un correo nuevo: %+v", rd)
	}
	if as := rd.r.B.Adjuntos; len(as) != 2 || as[0].Nombre != "uno.txt" || as[1].Nombre != "dos (copia).txt" || string(as[1].Datos) != "2" {
		t.Fatalf("lleva %d adjuntos", len(as))
	}
	avisoDe(t, b, b.P.T.T("compose.attachSkipped", map[string]any{"names": filepath.Base(dir)}))
}

func TestDejarLasFotosComoEstan(t *testing.T) {
	foto := filepath.Join(t.TempDir(), "obra.jpg")
	fotoGrande(t, foto)
	original, _ := os.ReadFile(foto)
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	b.abrirRedactor(Borrador{Asunto: "Obra"})
	b.adjuntarRutas(b.redaccion, []string{foto})
	confirmar(t, b, "compose.photoKeep")
	if as := b.redaccion.r.B.Adjuntos; len(as) != 1 || !bytes.Equal(as[0].Datos, original) {
		t.Error("«dejarlas como están» no deja la original")
	}
}

// ---- Programados (M46, M47) ----

func TestEnviarAhoraUnProgramado(t *testing.T) {
	s := servicioConTodas()
	s.programados = []api.MailScheduled{{ID: "p1", Subject: "Informe", Recipients: []string{"g@example.org"}, ReleaseAt: time.Now().Add(48 * time.Hour)}}
	b, w, _ := ventanaConTodas(t, s)
	b.verProgramados()
	boton := ofrece(w, b.P.T.T("scheduled.sendNow", nil))
	if boton == nil {
		t.Fatal("no se ofrece")
	}
	boton.AlPulsar()
	if s.pidio("Reschedule") != 0 {
		t.Fatal("no confirma antes")
	}
	if f, es := w.Canvas().Focused().(*ui.Boton); !es || f.Texto != b.P.T.T("common.no", nil) {
		t.Errorf("el foco tiene que estar en «No» y está en %T", w.Canvas().Focused())
	}
	ofrece(w, b.P.T.T("scheduled.sendNow", nil)).AlPulsar()
	if s.pidio("Reschedule") != 1 || s.pidio("Send")+s.pidio("Schedule") != 0 || b.P.Menu.Programados != 0 {
		t.Errorf("adelantarlo es cambiarle la hora, no enviar otro: %v, quedan %d", s.llamadas, b.P.Menu.Programados)
	}
}

func TestSinConexionNoSeAdelanta(t *testing.T) {
	s := servicioConTodas()
	s.programados = []api.MailScheduled{{ID: "p1", Subject: "Informe", ReleaseAt: time.Now().Add(48 * time.Hour)}}
	b, w, _ := ventanaConTodas(t, s)
	b.mirarRed(&url.Error{Op: "Get", URL: "https://mail.sytue.eu", Err: errSinRed}) // y la lista sigue a la vista
	b.verProgramados()
	if x := ofrece(w, b.P.T.T("scheduled.sendNow", nil)); x == nil || !x.Inerte {
		t.Error("sin conexión tiene que verse inerte")
	}
}

func TestCancelarUnProgramadoLlevaABorradores(t *testing.T) {
	s := servicioConTodas()
	s.programados = []api.MailScheduled{{ID: "p1", Subject: "Informe", ReleaseAt: time.Now().Add(48 * time.Hour)}}
	b, w, _ := ventanaConTodas(t, s)
	b.verProgramados()
	ofrece(w, b.P.T.T("common.cancel", nil)).AlPulsar()
	a := avisoDe(t, b, b.P.T.T("scheduled.canceled", nil))
	if a.RotuloAccion != b.P.T.T("shortcuts.goDrafts", nil) {
		t.Fatalf("el aviso ofrece %q", a.RotuloAccion)
	}
	a.AlPulsarAccion()
	if b.carpetaID != "dr" || hayDialogo(w.Canvas(), b.P.T.T("scheduled.title", nil)) {
		t.Errorf("«Ir a Borradores» deja en %q", b.carpetaID)
	}
}

// ---- Reglas (M48, M49) ----

func TestBorrarUnaReglaPregunta(t *testing.T) {
	s := servicioConTodas()
	s.reglas = []api.MailFilter{{ID: "r1", Name: "Boletines", MatchFrom: "lista", MoveTo: "ar", Enabled: true}}
	b, w, _ := ventanaConTodas(t, s)
	g := b.verReglas(nil)
	g.borrando = "r1"
	g.pintar()
	if !hayTexto(w.Canvas(), b.P.T.T("rules.confirmDelete", nil)) {
		t.Fatal("no pregunta en la fila")
	}
	ofrece(w, b.P.T.T("common.no", nil)).AlPulsar()
	if s.pidio("DeleteFilter") != 0 || g.borrando != "" {
		t.Fatal("«No» la borra")
	}
	g.borrando = "r1"
	g.pintar()
	ofrece(w, b.P.T.T("common.yes", nil)).AlPulsar()
	if s.pidio("DeleteFilter") != 1 || len(g.lista) != 0 {
		t.Errorf("«Sí» no la borra: %v", s.llamadas)
	}
}

func TestLaReglaNuevaOfreceAplicarse(t *testing.T) {
	base := servicioConTodas()
	s, _ := enBoveda(base) // aplicarla a lo que ya se tiene lo hace el dispositivo
	b, w, _ := ventanaConTodas(t, s)
	g := b.verReglas(&BorradorRegla{De: "lista", MoverA: "ar", Nombre: "Boletines"})
	g.crear()
	a := avisoDe(t, b, b.P.T.T("rules.created", nil))
	if a.RotuloAccion != b.P.T.T("rules.apply", nil) {
		t.Fatalf("el aviso ofrece %q", a.RotuloAccion)
	}
	a.AlPulsarAccion()
	if base.pidio("ApplyFilter") != 0 || w.Canvas().Overlays().Top() == nil {
		t.Error("se aplica sin preguntar")
	}

	// Donde no se sabe aplicar, el aviso no lo ofrece.
	b2, _, _ := ventanaConTodas(t, servicioConTodas())
	g = b2.verReglas(&BorradorRegla{De: "lista", MoverA: "ar", Nombre: "Boletines"})
	g.crear()
	if a := avisoDe(t, b2, b2.P.T.T("rules.created", nil)); a.RotuloAccion != "" {
		t.Errorf("ofrece %q y no se puede", a.RotuloAccion)
	}
}

// ---- Con el correo en la bóveda ----

// Lo de la selección, limpiar y «qué ocupa más» van por el mismo servicio, que con la bóveda
// contesta desde el dispositivo; el recordatorio se ofrece igual, y posponer no.
func TestConLaBovedaSeRecuerdaYNoSePospone(t *testing.T) {
	s, _ := enBoveda(servicioConTodas())
	b, _, _ := ventanaConTodas(t, s)
	b.Abrir(hiloDe(t, b, "h1"))
	x := b.P.Lector
	if x.AlRecordar == nil || x.elementoRecordar() == nil {
		t.Error("«Recordármelo» no sale con la bóveda, y es para lo que está")
	}
	if b.P.Acciones.Posponer != nil {
		t.Error("posponer es del servicio y con la bóveda no existe")
	}
	b.abrirRedactor(Borrador{Para: "grace@example.org, ", Asunto: "Obra", Cuerpo: "Hola"})
	rd := b.redaccion
	b.guardarBorrador(rd, true, false)
	if rd.guardadoA.IsZero() {
		t.Error("con la bóveda el pie tampoco dice cuándo se guardó")
	}
	b.descartar(rd)
	confirmar(t, b, "compose.discardConfirm")
	if b.redaccion != nil {
		t.Error("descartar deja el redactor abierto")
	}
}
