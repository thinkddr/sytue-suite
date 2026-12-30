// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// hubConPrivadosDoble contesta la actividad como api.HubConPrivados: lo del dispositivo
// ya mezclado y los productos que faltan en Sources.
type hubConPrivadosDoble struct {
	hubDoble
	res api.HubBusqueda
}

func (h *hubConPrivadosDoble) RecentDe(context.Context, []string, int) (api.HubBusqueda, error) {
	return h.res, nil
}

// La actividad que vive en un repositorio privado que One no ha leído falta, y la
// portada lo dice en una línea encima de lo demás, como «Hoy» con un calendario que no
// contestó: entera, con su filete, y las filas debajo. Sin productos que falten, no hay
// línea.
//
// VISTO EN ROJO (2026-12-06): sin pasar SinLeer en cargarReciente, «falta la actividad
// de [] y la portada no lo dice»; y sin bajar las filas lo que mide el aviso, «la primera
// fila empieza en 49 y va bajo el aviso, en 82».
func TestLaPortadaDiceQueActividadFalta(t *testing.T) {
	es, err := i18n.New("es", i18n.Common(), catalogos.Portal())
	if err != nil {
		t.Fatal(err)
	}
	hace := time.Date(2026, 9, 21, 11, 0, 0, 0, time.UTC)
	d := &hubConPrivadosDoble{res: api.HubBusqueda{
		Hits: []api.HubHit{{Source: "notes", ID: "n1", Title: "Acta", URL: "https://notes.sytue.eu/notes/notebooks/c?note=n1", Timestamp: &hace, DelDispositivo: true}},
		Sources: []api.HubOrigen{
			{Source: "notes", Private: true, DelDispositivo: true},
			{Source: "bases", Private: true},
			{Source: "erp", Private: true},
			{Source: "mail"},
		},
	}}
	v := NuevaVista(es, nil, time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)).Con(d)
	v.cargarReciente()
	if !slices.Equal(v.lanzador.Reciente.SinLeer, []string{"bases", "erp"}) {
		t.Fatalf("falta la actividad de %v y la portada no lo dice", v.lanzador.Reciente.SinLeer)
	}

	l := lanzadorDePrueba(t)
	l.T = es
	l.Reciente = v.lanzador.Reciente
	_, r := pinta(t, l, ventana)
	if r.avisoPriv == nil {
		t.Fatal("sin la línea de lo que falta")
	}
	texto := strings.Join(ui.LineasDe(r.avisoPriv, r.anchoAvisoPriv), " ")
	if !strings.Contains(texto, "Dashboards y ") || strings.Contains(texto, "…") {
		t.Errorf("la línea dice %q: nombra los productos, entera", texto)
	}
	primera := r.conMenu[0]
	if got, quiero := primera.Position().Y-r.recientes.Position().Y, tema.Borde+r.recientes.altoCabecera()+r.altoAvisoPriv(); !cerca(got, quiero) {
		t.Errorf("la primera fila empieza en %v y va bajo el aviso, en %v", got, quiero)
	}

	l.Reciente.SinLeer = nil
	if _, r := pinta(t, l, ventana); r.avisoPriv != nil {
		t.Error("sin nada que falte, la portada sigue diciendo que falta")
	}
}

// Una fila del Hub se abre en la web, como siempre; una leída del repositorio privado de
// este dispositivo, en la app de su producto (su web, con la cuenta fuera del servidor,
// no la ve). Y la fila de la portada llega a la Vista con el resultado entero, no solo
// con su enlace.
//
// VISTO EN ROJO (2026-12-06): abriendo todo con AbrirURL, «se abrió
// [https://notes.sytue.eu/notes/notebooks/c?note=n1 …], quiero
// [sytue-notes:/notes/notebooks/c?note=n1 …]»; y sin AlAbrirHit en la fila, «la fila no da
// el resultado: <nil>».
func TestLoDelDispositivoSeAbreEnSuApp(t *testing.T) {
	v := NuevaVista(traductor(t), nil, time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC))
	a := &abridorDoble{}
	v.abrir = a
	nota := api.HubHit{Source: "notes", ID: "n1", URL: "https://notes.sytue.eu/notes/notebooks/c?note=n1", DelDispositivo: true}
	v.AbrirHit(nota)
	v.AbrirHit(api.HubHit{Source: "mail", URL: "https://mail.sytue.eu/mail/m/1"})
	if want := []string{"sytue-notes:/notes/notebooks/c?note=n1", "https://mail.sytue.eu/mail/m/1"}; !slices.Equal(a.abiertas, want) {
		t.Errorf("se abrió %v, quiero %v", a.abiertas, want)
	}

	l := lanzadorDePrueba(t)
	l.Reciente = Reciente{Estado: Listo, Items: []api.HubHit{nota}}
	var abierto *api.HubHit
	l.AlAbrirHit = func(h api.HubHit) { abierto = &h }
	_, r := pinta(t, l, ventana)
	test.Tap(r.filas[0])
	if abierto == nil || !abierto.DelDispositivo {
		t.Errorf("la fila no da el resultado: %v", abierto)
	}
}

// Drive desde la bóveda: cuando falta, tanto la portada como /actividad lo incluyen en
// SinLeer y enseñan el aviso «en dispositivo»; en cuanto se lee del dispositivo, sus
// ficheros se mezclan en ambas pantallas, Drive desaparece del aviso y al pulsar una fila
// se abre en la app Drive con su ruta de vista previa.
func TestDrivePrivadoEnPortadaYActividad(t *testing.T) {
	es, err := i18n.New("es", i18n.Common(), catalogos.Portal())
	if err != nil {
		t.Fatal(err)
	}
	ahora := time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)
	hace := ahora.Add(-time.Hour)
	tam := int64(2048)

	// Sin bóveda de Drive abierta: Drive y Bases salen en el aviso de ambas pantallas.
	d := &hubConPrivadosDoble{res: api.HubBusqueda{
		Hits: []api.HubHit{{Source: "mail", ID: "m1", Title: "Reunión", URL: "https://mail.sytue.eu/mail/m/1", Timestamp: &hace}},
		Sources: []api.HubOrigen{
			{Source: "mail"},
			{Source: "drive", Private: true},
			{Source: "bases", Private: true},
		},
	}}
	v := NuevaVista(es, nil, ahora).Con(d)
	v.cargarReciente()
	v.cargarActividad("")
	if !slices.Equal(v.lanzador.Reciente.SinLeer, []string{"drive", "bases"}) {
		t.Fatalf("portada SinLeer = %v; quería [drive bases]", v.lanzador.Reciente.SinLeer)
	}
	if !slices.Equal(v.actividad.SinLeer, []string{"drive", "bases"}) {
		t.Fatalf("actividad SinLeer = %v; quería [drive bases]", v.actividad.SinLeer)
	}

	ac := NuevaActividad(es, ahora)
	ac.Estado = Listo
	ac.Items = v.actividad.Items
	ac.SinLeer = v.actividad.SinLeer
	r := test.WidgetRenderer(ac).(*actividadRenderer)
	pintaWidget(t, ac, r.alto)
	if r.avisoPriv == nil {
		t.Fatal("actividad no pinta el aviso de productos en el dispositivo")
	}

	// Con Drive leído desde su bóveda: Drive desaparece del aviso y sus ficheros se mezclan.
	hitDrive := api.HubHit{
		Source: "drive", Kind: "file", ID: "f1", Title: "contrato.pdf",
		SizeBytes: &tam, URL: "https://drive.sytue.eu/drive/?preview=%2Fcontrato.pdf",
		Timestamp: &hace, DelDispositivo: true,
	}
	d.res = api.HubBusqueda{
		Hits: []api.HubHit{hitDrive, d.res.Hits[0]},
		Sources: []api.HubOrigen{
			{Source: "mail"},
			{Source: "drive", Private: true, DelDispositivo: true},
			{Source: "bases", Private: true},
		},
	}
	v.cargarReciente()
	v.cargarActividad("")
	if !slices.Equal(v.lanzador.Reciente.SinLeer, []string{"bases"}) {
		t.Fatalf("portada con Drive leído SinLeer = %v; Drive debía desaparecer", v.lanzador.Reciente.SinLeer)
	}
	if !slices.Equal(v.actividad.SinLeer, []string{"bases"}) {
		t.Fatalf("actividad con Drive leído SinLeer = %v; Drive debía desaparecer", v.actividad.SinLeer)
	}
	if len(v.lanzador.Reciente.Items) != 2 || v.lanzador.Reciente.Items[0].Title != "contrato.pdf" {
		t.Fatalf("portada no mezcló Drive: %+v", v.lanzador.Reciente.Items)
	}
	if len(v.actividad.Items) != 2 || v.actividad.Items[0].Title != "contrato.pdf" {
		t.Fatalf("actividad no mezcló Drive: %+v", v.actividad.Items)
	}

	// Sin productos faltantes, el aviso desaparece también en /actividad.
	ac.SinLeer = nil
	r.Refresh()
	if r.avisoPriv != nil {
		t.Fatal("actividad sigue pintando el aviso sin productos en SinLeer")
	}

	// Abrir un fichero de Drive leído del dispositivo va por el esquema nativo de Drive.
	abridor := &abridorDoble{}
	v.abrir = abridor
	v.AbrirHit(hitDrive)
	if want := []string{"sytue-drive:/drive/?preview=%2Fcontrato.pdf"}; !slices.Equal(abridor.abiertas, want) {
		t.Errorf("AbrirHit de Drive abrió %v, quiero %v", abridor.abiertas, want)
	}
}
