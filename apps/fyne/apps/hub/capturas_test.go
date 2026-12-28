// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"fmt"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func enEspanol(t *testing.T) *i18n.Translator {
	t.Helper()
	es, err := i18n.New("es", i18n.Common(), catalogos.Portal())
	if err != nil {
		t.Fatal(err)
	}
	return es
}

// portadaLlena es la portada con todo lo que puede llevar a la vez.
func portadaLlena(t *testing.T) *Lanzador {
	t.Helper()
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	l := lanzadorDePrueba(t)
	l.T, l.Nombre = enEspanol(t), "Ana"
	l.Ahora = time.Date(2026, 12, 22, 9, 48, 0, 0, madrid)
	a := func(dia, hora, minuto int) time.Time { return time.Date(2026, 12, dia, hora, minuto, 0, 0, madrid) }
	l.Agenda = Agenda{Estado: Listo, HayCorreo: true, SinLeer: 17, Total: 4, Eventos: []EventoDeHoy{
		{ID: "0", Resumen: "Cierre del trimestre", Inicio: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC), TodoElDia: true},
		{ID: "1", Resumen: "Reunión de equipo", Inicio: a(22, 10, 0), Fin: a(22, 10, 30), Reunion: "https://meet.example.org/equipo"},
		{ID: "2", Resumen: "Revisión del presupuesto 2027 con el equipo de administración", Inicio: a(22, 12, 0), Fin: a(22, 13, 0), Lugar: "Sala Norte", Reunion: api.AppURL(api.ApexProd, "rooms", "", "/?rooms=!abc:sytue.eu")},
		{ID: "3", Resumen: "Comida con Marta Soler", Inicio: a(22, 14, 0), Fin: a(22, 15, 0)},
	}, Ultimos: []CorreoDeHoy{
		{Hilo: "h1", Remitente: "Cooperativa Norte", Asunto: "Presupuesto aceptado para la instalación de enero"},
		{Hilo: "h2", Remitente: "Marta Soler", Asunto: "¿Comemos a las dos?"},
		{Hilo: "h3", Remitente: "facturas@proveedor.example"},
	}}
	l.Relojes = []string{"America/New_York", "Asia/Tokyo"}
	l.AvisosPorApp = map[string]int{"mail": 17, "rooms": 3, "drive": 120}
	l.Cuota = &api.DriveQuota{LimitBytes: 50 << 30, UsedBytes: 42 << 30}
	l.Mios = RecientesMios{
		Fijados:  []Fijado{{ID: "f1", Source: "docs", Title: "Manual de acogida", URL: "https://docus.sytue.eu/docus/edit?id=f1"}},
		Quitados: []string{ClaveReciente("drive", "0")},
	}
	l.Orden = OrdenDeApps{Orden: []string{"rooms", "mail"}, Ocultas: []string{"cast", "pdf"}}
	return l
}

// TestCapturasDeLaPortada deja en SYTUE_CAPTURAS la portada, sus diálogos y las pantallas de
// las veinte funciones para mirarlas. Sin la variable no hace nada: es la cámara.
func TestCapturasDeLaPortada(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir(""); tema.FormaDeLosGuardianes() })
	for _, forma := range []string{"marco", "carril"} {
		tema.ElegirForma(forma)
		for _, modo := range []string{"claro", "oscuro"} {
			tema.Elegir(modo)
			for _, ancho := range []float32{1280, 390} {
				nombre := func(que string) string { return fmt.Sprintf("portada-%s-%s-%s-%g", que, forma, modo, ancho) }
				l := portadaLlena(t)
				w := test.NewTempWindow(t, l)
				w.SetPadded(false)
				r := test.WidgetRenderer(l).(*lanzadorRenderer)
				hoja := hojaA(ancho)
				l.Resize(fyne.NewSize(hoja, r.alto(hoja)))
				w.Resize(fyne.NewSize(hoja, r.alto(hoja)))
				guardar(t, w.Canvas().Capture(), nombre("inicio"))
				if forma != "marco" {
					continue
				}
				w.Resize(fyne.NewSize(hoja, 800))
				l.personalizar()
				guardar(t, w.Canvas().Capture(), nombre("personalizar"))
				w.Canvas().Overlays().Top().(interface{ Descartar() }).Descartar()
				l.elegirRelojes()
				guardar(t, w.Canvas().Capture(), nombre("relojes"))
				w.Canvas().Overlays().Top().(interface{ Descartar() }).Descartar()
				vista := NuevaVista(l.T, nil, l.Ahora)
				vista.lanzador.Apps = l.Apps
				p := ui.NuevaPaletaDeLaSuite(l.T)
				p.EnLienzo(w.Canvas())
				vista.EnPaleta(p, func(Destino) {})
				for que, q := range map[string]string{"paleta": "", "paleta-crear": "nue", "paleta-cuenta": "1250*1,21"} {
					p.Abrir()
					p.Escribir(q)
					time.Sleep(300 * time.Millisecond)
					fyne.DoAndWait(func() {})
					guardar(t, w.Canvas().Capture(), nombre(que))
					p.Cerrar()
				}
				for que, p := range pantallasLlenas(t) {
					w := test.NewTempWindow(t, p)
					w.SetPadded(false)
					p.Resize(fyne.NewSize(hoja, 800))
					alto := max(p.MinSize().Height, 500)
					p.Resize(fyne.NewSize(hoja, alto))
					w.Resize(fyne.NewSize(hoja, alto))
					guardar(t, w.Canvas().Capture(), nombre(que))
				}
			}
		}
	}
}

// pantallasLlenas son la búsqueda, la actividad y la bandeja acotadas de varias maneras.
func pantallasLlenas(t *testing.T) map[string]fyne.CanvasObject {
	t.Helper()
	es, ahora := enEspanol(t), time.Date(2026, 12, 22, 9, 48, 0, 0, time.UTC)
	hace := func(h time.Duration) *time.Time { x := ahora.Add(-h); return &x }
	items := []api.HubHit{
		{Source: "drive", ID: "1", Title: "Factura 2026-118 · Instalaciones y mantenimiento del local de la calle Mayor.pdf", Snippet: "184 KiB", URL: "https://drive.sytue.eu/f/1", Timestamp: hace(2 * time.Hour)},
		{Source: "mail", ID: "2", Title: "Factura de diciembre", Snippet: "Cooperativa Norte", URL: "https://mail.sytue.eu/t/2", Timestamp: hace(20 * time.Hour)},
		{Source: "drive", ID: "3", Title: "Facturas del trimestre", URL: "https://drive.sytue.eu/f/3", Timestamp: hace(200 * time.Hour)},
	}
	ponBuscar := func(f func(*Buscar)) *Buscar {
		b := NuevoBuscar(es)
		b.Apps, b.AlPonerRecientes, b.AlCopiarEnlace = AppsBuscables, func([]string) {}, func(string) {}
		f(b)
		return b
	}
	ponActividad := func(f func(*Actividad)) *Actividad {
		a := NuevaActividad(es, ahora)
		a.Estado, a.Items, a.AlCopiarEnlace = Listo, items, func(string) {}
		f(a)
		return a
	}
	ponAvisos := func(f func(*Avisos)) *Avisos {
		a := NuevaAvisos(es)
		a.Estado, a.Ahora = Listo, ahora
		a.AlSilenciarComoEste, a.AlDesmarcar = func(api.HubNotification) {}, func(api.HubNotification) {}
		for i := range 4 {
			a.Items = append(a.Items, api.HubNotification{
				ID: fmt.Sprint("c", i), Source: "docs", Type: "docs.comment", Read: i == 1,
				Title: "Marta Soler ha comentado en «Manual de acogida»", Body: "Falta el apartado de vacaciones y el teléfono de guardia.",
				URL: "https://docus.sytue.eu/d/1", CreatedAt: ahora.Add(-time.Duration(i+1) * time.Hour),
			})
		}
		a.Items = append(a.Items,
			api.HubNotification{ID: "m", Source: "mail", Type: "mail.x", Title: "Presupuesto aceptado", Body: "Cooperativa Norte", URL: "https://mail.sytue.eu/1", CreatedAt: ahora.Add(-3 * time.Hour)},
			api.HubNotification{ID: "k", Source: "calendar", Type: "calendar.x", Title: "Cierre del trimestre", Read: true, CreatedAt: ahora.Add(-30 * time.Hour)})
		f(a)
		return a
	}
	return map[string]fyne.CanvasObject{
		"buscar-recientes": ponBuscar(func(b *Buscar) { b.Recientes = []string{"factura diciembre", "presupuesto de la calle Mayor", "marta"} }),
		"buscar-filtros": ponBuscar(func(b *Buscar) {
			b.Estado, b.Termino, b.Items, b.Total, b.App, b.Periodo = Listo, "factura", items, 3, "drive", "mes"
		}),
		"actividad":          ponActividad(func(*Actividad) {}),
		"actividad-acotada":  ponActividad(func(a *Actividad) { a.Texto, a.Periodo = "factura", "semana" }),
		"actividad-sin-nada": ponActividad(func(a *Actividad) { a.Texto = "contrato" }),
		"avisos":             ponAvisos(func(*Avisos) {}),
		"avisos-desplegado":  ponAvisos(func(a *Avisos) { a.desplegados = map[string]bool{"c0": true} }),
		"avisos-eligiendo": ponAvisos(func(a *Avisos) {
			a.Eligiendo, a.Elegidos = true, map[string]bool{"c0": true, "m": true}
			a.Lote = &ResultadoDeLote{Fallidos: 2}
		}),
		"avisos-por-tipo": ponAvisos(func(a *Avisos) {
			a.tiposAbiertos = map[string]bool{"mail": true, "rooms": true, "pages": true}
			a.Reglas = []api.HubNotificationPref{{Source: "rooms", Muted: true}, {Source: "rooms", Kind: "rooms.mention"}}
			a.FalloRegla = map[string]bool{"mail:messages": true}
		}),
		"avisos-buscando": ponAvisos(func(a *Avisos) { a.Consulta = "presupuesto" }),
	}
}
