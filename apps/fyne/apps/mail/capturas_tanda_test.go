// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// servicioParaMirar trae una conversación larga y un poco de cada cosa.
func servicioParaMirar(t *testing.T) *servicioFalso {
	t.Helper()
	s := servicioConTodas()
	for i := range s.carpetas {
		if s.carpetas[i].Role == "drafts" {
			s.carpetas[i].TotalEmails = 4
		}
	}
	for i := range 9 {
		id := "x" + strconvInt(i)
		m := sobre(id, "h1", "in", "Calendario de la obra", i < 8, time.Duration(9-i)*time.Hour)
		m.From, m.FromName = []string{"ana@estudio.example", "ada@example.org", "luis@obra.example"}[i%3], []string{"Ana Ruiz", "Ada Lovelace", "Luis Prado"}[i%3]
		m.To = []string{"ada@example.org", "Luis Prado <luis@obra.example>", "Eva Marín <eva.marin@ayuntamiento.example>", "contabilidad@estudio.example", "Una persona con un nombre muy largo <persona.larga@empresa-con-nombre-largo.example>"}
		m.HasAttachment = i%4 == 0
		s.hilo = append(s.hilo, m)
		s.crudo[id] = "Subject: Calendario\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=\"z\"\r\n\r\n--z\r\nContent-Type: text/html\r\n\r\n" +
			"<p>Hola: os paso las ventanas de la cocina. La obra empieza el lunes " + strconvInt(i) + ".</p><p>Está todo en <a href=\"https://estudio.example/obra?id=4&utm_source=correo&utm_medium=boletin\">la carpeta de la obra</a> y en https://ayuntamiento.example/licencias.</p>\r\n" +
			"--z\r\nContent-Type: application/pdf\r\nContent-Disposition: attachment; filename=\"plano-" + strconvInt(i) + ".pdf\"\r\n\r\ncontenido\r\n--z--\r\n"
	}
	s.paginas[""] = append([]api.MailMessage{s.hilo[8]}, s.paginas[""][1:2]...)
	s.paginas[""][1].Keywords = append(s.paginas[""][1].Keywords, api.MailFlagFlagged, "e1")
	for i := range 4 {
		m := sobre("g"+strconvInt(i), "hg"+strconvInt(i), "in", []string{"Fotos de la visita", "Presupuesto de la reforma, segunda versión con todas las partidas", "Vídeo", "Actas"}[i], true, time.Duration(i+5)*time.Hour)
		m.Size, m.HasAttachment = int64(24-5*i)*1_000_000, true
		s.buscados = append(s.buscados, m)
		s.paginas[""] = append(s.paginas[""], m)
	}
	s.siguiente = nil
	s.programados = []api.MailScheduled{
		{ID: "p1", Subject: "Informe trimestral", Recipients: []string{"direccion@example.org"}, ReleaseAt: hace.Add(48 * time.Hour)},
		{ID: "p2", Subject: "Convocatoria", Recipients: []string{"luis@obra.example"}, ReleaseAt: hace.Add(72 * time.Hour)},
	}
	s.reglas = []api.MailFilter{
		{ID: "r1", Name: "Boletines", Enabled: true, MatchFrom: "newsletter@", MoveTo: "ar", MarkRead: true},
		{ID: "r2", Name: "Dirección", Enabled: true, MatchFrom: "direccion@example.org", MarkFlagged: true},
	}
	return s
}

// TestLasCapturasDeLaTanda: lo que cambia de aspecto, a 1280 y a 390, en claro y en oscuro.
// Solo con SYTUE_CAPTURAS, que hay que mirar.
func TestLasCapturasDeLaTanda(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	ui.SinMovimiento = true
	t.Cleanup(func() { ui.SinMovimiento = false; tema.Elegir("") })
	lleno := func(b *Buzon) *redaccion {
		b.abrirRedactor(Borrador{
			Para: "Ana Ruiz <ana@estudio.example>, luis@obra.example, ", Cc: "ana@estudio.example, eva.marin@ayuntamiento.example, ",
			Asunto: "Ventanas de la cocina", Cuerpo: "Hola:\n\nOs paso las medidas.",
			Adjuntos: []eml.Adjunto{{Nombre: "plano.pdf", Tipo: "application/pdf", Datos: make([]byte, 840_000)}, {Nombre: "medidas.txt", Tipo: "text/plain", Datos: make([]byte, 3000)}},
		})
		b.guardarBorrador(b.redaccion, true, false)
		return b.redaccion
	}
	escenas := []struct {
		nombre string
		abrir  func(b *Buzon, w fyne.Window)
	}{
		{"lista", func(b *Buzon, _ fyne.Window) {
			b.guardarAqui(ClaveRecordatorios, []Recordatorio{{"h2", "2026-09-10T08:00:00.000Z"}})
			b.marcarImportante("luis@obra.example", true)
			b.leerRecordatorios()
		}},
		{"lateral", func(b *Buzon, _ fyne.Window) { b.P.ponerCajon(true) }},
		{"lote", func(b *Buzon, _ fyne.Window) { marcarTodas(b) }},
		{"lote-mover", func(b *Buzon, _ fyne.Window) { marcarTodas(b); b.P.Bandeja.r.seleccion.AbrirMover() }},
		{"lote-etiquetar", func(b *Buzon, _ fyne.Window) { marcarTodas(b); b.P.Bandeja.r.seleccion.AbrirEtiquetar() }},
		{"busqueda", func(b *Buzon, _ fyne.Window) { b.buscarGuardada("has:attachment") }},
		{"lector", func(b *Buzon, _ fyne.Window) { b.Abrir(b.P.Bandeja.Conversaciones[0]) }},
		{"lector-direcciones", func(b *Buzon, _ fyne.Window) {
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			b.P.Lector.r.todas[len(b.P.Lector.r.todas)-1].alternarDirecciones()
		}},
		{"lector-buscar", func(b *Buzon, _ fyne.Window) {
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			b.P.Lector.AbrirBusqueda()
			b.P.Lector.r.busca.entrada.PonerTexto("obra")
			b.P.Lector.buscarEnHilo("obra")
			b.P.Lector.pasarA(1)
		}},
		{"lector-mas", func(b *Buzon, w fyne.Window) {
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			ofrece(w, b.P.T.T("reader.moreActions", nil)).Tapped(nil)
		}},
		{"lector-fallo", func(b *Buzon, _ fyne.Window) {
			b.Abrir(hiloParaMirar(b, "h2"))
			b.P.Lector.FalloHilo = true
			b.P.Lector.Refresh()
		}},
		{"lector-cuerpo-fallo", func(b *Buzon, _ fyne.Window) {
			s, _ := b.S.(*servicioFalso)
			delete(s.crudo, "x8")
			b.Abrir(b.P.Bandeja.Conversaciones[0])
		}},
		{"lector-grande", func(b *Buzon, _ fyne.Window) {
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			b.P.Lector.AlTamano(150)
		}},
		{"enlaces", func(b *Buzon, _ fyne.Window) {
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			b.verEnlaces(b.P.Lector.Conversacion.Mensajes[0])
		}},
		{"adjuntos", func(b *Buzon, _ fyne.Window) { b.Abrir(b.P.Bandeja.Conversaciones[0]); b.verAdjuntosDelHilo() }},
		{"recordar", func(b *Buzon, _ fyne.Window) {
			b.Abrir(b.P.Bandeja.Conversaciones[0])
			b.P.Lector.pedirRecordatorio()
		}},
		{"limpiar", func(b *Buzon, _ fyne.Window) {
			b.limpiarRemitente(Direccion{Correo: "g0@example.org"})
		}},
		{"ir-a", func(b *Buzon, _ fyne.Window) { b.verIrA() }},
		{"ocupa", func(b *Buzon, _ fyne.Window) { b.verLoQueOcupa() }},
		{"renombrar", func(b *Buzon, _ fyne.Window) { b.renombrarBusqueda("from:ana has:attachment") }},
		{"redactor-recien", func(b *Buzon, _ fyne.Window) {
			b.abrirRedactor(Borrador{Para: "ana@example.org, ", Asunto: "Obra", Cuerpo: "Hola:\n\nOs paso las medidas."})
		}},
		{"redactor", func(b *Buzon, _ fyne.Window) { lleno(b) }},
		{"redactor-programar", func(b *Buzon, _ fyne.Window) { lleno(b).r.AlternarProgramar() }},
		{"redactor-soltar", func(b *Buzon, _ fyne.Window) { lleno(b); b.Arrastrar(true) }},
		{"redactor-preparando", func(b *Buzon, _ fyne.Window) {
			rd := lleno(b)
			rd.r.Preparando, rd.preparando = []string{"IMG_2041.jpg"}, 1
			rd.r.avisarRepetida(rd.r.filaPara)
			b.pintarBotonesRedactor(rd)
		}},
		{"redactor-muchas", func(b *Buzon, _ fyne.Window) {
			b.abrirRedactor(Borrador{Para: muchasDirecciones(14), Asunto: "Obra", Cuerpo: "Hola"})
			b.enviar(b.redaccion, avisosVistos{})
		}},
		{"redactor-fotos", func(b *Buzon, _ fyne.Window) { lleno(b); b.preguntarPorFotos(14_200_000, func(bool) {}) }},
		{"programados", func(b *Buzon, w fyne.Window) {
			b.verProgramados()
			ofrece(w, b.P.T.T("scheduled.sendNow", nil)).AlPulsar()
		}},
		{"programados-hora", func(b *Buzon, w fyne.Window) {
			b.verProgramados()
			ofrece(w, b.P.T.T("scheduled.editTime", nil)).AlPulsar()
		}},
		{"programados-vacio", func(b *Buzon, _ fyne.Window) {
			s, _ := b.S.(*servicioFalso)
			s.programados = nil
			b.verProgramados()
		}},
		{"reglas", func(b *Buzon, _ fyne.Window) {
			g := b.verReglas(nil)
			g.borrando = "r1"
			g.pintar()
		}},
		{"externas", func(b *Buzon, _ fyne.Window) { cuentasParaMirar(b) }},
		{"externas-proveedor", func(b *Buzon, _ fyne.Window) { altaParaMirar(b, "gmail", 0) }},
		{"externas-oauth", func(b *Buzon, _ fyne.Window) { altaParaMirar(b, "gmail", 1) }},
		{"externas-icloud", func(b *Buzon, _ fyne.Window) { altaParaMirar(b, "icloud", 1) }},
		{"externas-imap", func(b *Buzon, _ fyne.Window) { altaParaMirar(b, "imap", 1) }},
		{"externas-falta", func(b *Buzon, _ fyne.Window) {
			c := altaParaMirar(b, "imap", 1)
			for k, v := range map[string]string{"address": "ana@example.eu", "host": "imap.example.eu", "password": "synthetic", "port": "99999"} {
				c.campos[k].PonerTexto(v)
			}
			c.valido() // el puerto, plegado y mal
		}},
		{"externas-revisar", func(b *Buzon, _ fyne.Window) {
			c := altaParaMirar(b, "imap", 1)
			for k, v := range map[string]string{"address": "ana@example.eu", "host": "imap.example.eu", "smtpHost": "smtp.example.eu", "password": "synthetic"} {
				c.campos[k].PonerTexto(v)
			}
			c.asis.Avanzar()
		}},
		{"ajustes", func(b *Buzon, _ fyne.Window) {
			b.marcarImportante("ana@estudio.example", true)
			b.verAjustes()
		}},
	}
	for _, e := range escenas {
		if solo := os.Getenv("SYTUE_ESCENAS"); solo != "" && !slices.Contains(strings.Split(solo, ","), e.nombre) {
			continue
		}
		for _, v := range []struct {
			nombre      string
			ancho, alto float32
			modo        string
		}{
			{"1280", 1280, 800, "claro"},
			{"1280-oscuro", 1280, 800, "oscuro"},
			{"390", 390, 844, "claro"},
			{"390-oscuro", 390, 844, "oscuro"},
		} {
			t.Run(e.nombre+"-"+v.nombre, func(t *testing.T) {
				tema.Elegir(v.modo)
				alto := v.alto
				if e.nombre == "ajustes" {
					alto = 3200 // la página entera de una vez
				}
				b, w, _ := ventanaConTodas(t, servicioParaMirar(t))
				w.Resize(fyne.NewSize(v.ancho, alto))
				b.ConFormato()
				b.guardarBusquedas(Busquedas{Guardadas: []string{"from:ana has:attachment", "is:unread"}})
				b.guardarNombres(map[string]string{"from:ana has:attachment": "Planos de Ana"})
				e.abrir(b, w)
				for _, a := range b.P.Avisos.Avisos() {
					b.P.Avisos.Descartar(a)
				}
				guardarCaptura(t, w.Canvas().Capture(), "tanda-"+e.nombre+"-"+v.nombre)
			})
		}
	}
}

func hiloParaMirar(b *Buzon, hilo string) Conversacion {
	for _, c := range b.P.Bandeja.Conversaciones {
		if c.HiloID == hilo {
			return c
		}
	}
	return Conversacion{}
}

// cuentasParaMirar abre el diálogo de cuentas externas con una de cada.
func cuentasParaMirar(b *Buzon) *correoExterno {
	proveedores := proveedoresDePrueba("yahoo")
	proveedores[0].Services = []api.LinkedServiceCapability{
		{Service: "mail", Available: true},
		{Service: "calendar", Available: true},
		{Service: "contacts", Available: true},
		{Service: "notes", Reason: "workspace_admin_required"},
	}
	b.ConCorreoExterno(&correoFalso{cuentas: api.ExternalMailAccounts{Providers: proveedores, Items: []api.ExternalMailAccount{
		{InstanceID: "a", Provider: "gmail", Name: "Ana", Address: "ana@example.eu", Connected: true, Services: []string{"mail", "calendar"}},
		{InstanceID: "b", Provider: "yahoo", Name: "La de siempre", Address: "una.direccion.bastante.larga.de.ana@yahoo.example"},
		cuentaICloud(),
	}}}, nil)
	b.abrirCorreoExterno()
	return b.correoAbierto
}

func altaParaMirar(b *Buzon, proveedor string, paso int) *correoExterno {
	c := cuentasParaMirar(b)
	c.anadir()
	c.elegirProveedor(proveedor)
	c.paso = paso
	c.pintar()
	return c
}
