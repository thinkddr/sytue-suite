// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// driveNavegable es Drive con carpetas: guarda (como driveFalso) y navega.
type driveNavegable struct {
	driveFalso
	errRaiz error
	pedidas []string
}

func (d *driveNavegable) Root(context.Context) (api.Folder, error) {
	return api.Folder{ID: "r", Name: "Mi unidad", IsRoot: true}, d.errRaiz
}

func (d *driveNavegable) Children(_ context.Context, carpeta, cursor string) (api.Children, error) {
	d.pedidas = append(d.pedidas, carpeta+"/"+cursor)
	switch {
	case carpeta == "r" && cursor == "":
		return api.Children{
			Folders:    []api.Folder{{ID: "p1", Name: "Proyectos"}},
			Files:      []api.File{{ID: "f1", Name: "Contrato firmado.pdf", SizeBytes: 1348213}},
			NextCursor: "c2",
		}, nil
	case carpeta == "r" && cursor == "c2":
		return api.Children{Files: []api.File{{ID: "f2", Name: "Presupuesto obra.xlsx", SizeBytes: 48213}}}, nil
	case carpeta == "p1":
		return api.Children{Files: []api.File{{ID: "f9", Name: "Plano.pdf", SizeBytes: 482133}}}, nil
	}
	return api.Children{}, nil
}

// TestAdjuntarDelEquipoLeeLosFicheros: cada fichero elegido entra entero con su nombre
// y su tipo; cancelar no hace nada y un fallo se dice.
func TestAdjuntarDelEquipoLeeLosFicheros(t *testing.T) {
	dir := t.TempDir()
	pdf, raro := filepath.Join(dir, "informe.pdf"), filepath.Join(dir, "datos.zzz")
	_ = os.WriteFile(pdf, []byte("%PDF-1.7"), 0o600)
	_ = os.WriteFile(raro, []byte{1, 2, 3}, 0o600)
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.Redactar()
	rd := b.redaccion

	b.ElegirFicheros = func() ([]string, error) { return nil, nil }
	b.adjuntarDelEquipo(rd)
	if len(rd.r.B.Adjuntos) != 0 || len(b.P.Avisos.Avisos()) != 0 {
		t.Fatal("cancelar el panel ha hecho algo")
	}
	b.ElegirFicheros = func() ([]string, error) { return []string{pdf, raro}, nil }
	b.adjuntarDelEquipo(rd)
	as := rd.r.B.Adjuntos
	if len(as) != 2 || as[0].Nombre != "informe.pdf" || as[0].Tipo != "application/pdf" || string(as[0].Datos) != "%PDF-1.7" ||
		as[1].Tipo != "application/octet-stream" {
		t.Fatalf("adjuntos: %+v", as)
	}
	b.ElegirFicheros = func() ([]string, error) { return []string{filepath.Join(dir, "no-está")}, nil }
	b.adjuntarDelEquipo(rd)
	if _, titulo := ultimoAviso(b); titulo != traductor(t).T("compose.attachSkipped", map[string]any{"names": "no-está"}) || len(rd.r.B.Adjuntos) != 2 {
		t.Errorf("un fichero ilegible: aviso %q, adjuntos %d", titulo, len(rd.r.B.Adjuntos))
	}
}

// TestElMenuDeAdjuntarOfreceDriveSoloConDrive: sin Drive que navegar, solo «del equipo».
func TestElMenuDeAdjuntarOfreceDriveSoloConDrive(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.Redactar()
	if n := len(b.menuAdjuntar(b.redaccion).Elementos); n != 1 {
		t.Errorf("sin Drive el menú tiene %d entradas", n)
	}
	b.ConDrive(&driveNavegable{})
	if n := len(b.menuAdjuntar(b.redaccion).Elementos); n != 2 {
		t.Errorf("con Drive el menú tiene %d entradas", n)
	}
}

// TestAdjuntarDeDriveNavegaYDejaElEnlace: Mi unidad, «Cargar más», entrar en una
// carpeta y elegir: el enlace va al borrador una sola vez y al .eml con su encabezado.
func TestAdjuntarDeDriveNavegaYDejaElEnlace(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	d := &driveNavegable{}
	b.ConDrive(d)
	b.URLDrive = "https://drive.example/"
	b.abrirRedactor(Borrador{Para: "grace@example.org", Asunto: "Plano", Cuerpo: "Te lo paso."})
	rd := b.redaccion
	tr := traductor(t)
	g := b.elegirDeDrive(rd)
	if !hayDialogo(w.Canvas(), tr.T("drive.title", nil)) || g.estado != Listo || len(g.ruta) != 1 || len(g.ficheros) != 1 {
		t.Fatalf("Mi unidad: %v, ruta %d, ficheros %d", g.estado, len(g.ruta), len(g.ficheros))
	}
	g.masFicheros()
	if len(g.ficheros) != 2 || g.cursor != "" {
		t.Fatalf("cargar más: %d ficheros, cursor %q", len(g.ficheros), g.cursor)
	}
	g.abrir(append(g.ruta, g.carpetas[0]))
	if len(g.ruta) != 2 || len(g.ficheros) != 1 || g.ficheros[0].ID != "f9" {
		t.Fatalf("Proyectos: ruta %d, %+v", len(g.ruta), g.ficheros)
	}
	g.elegir(g.ficheros[0])
	want := EnlaceDrive{Nombre: "Plano.pdf", URL: "https://drive.example/files/f9"}
	if len(rd.r.B.Drive) != 1 || rd.r.B.Drive[0] != want || hayDialogo(w.Canvas(), tr.T("drive.title", nil)) {
		t.Fatalf("elegir: %+v", rd.r.B.Drive)
	}
	rd.r.AdjuntarDrive(want)
	if len(rd.r.B.Drive) != 1 {
		t.Error("el mismo enlace se ha adjuntado dos veces")
	}
	_, s2, _, err := b.componer(rd.r.B, false)
	if err != nil || !strings.HasSuffix(s2.Texto, tr.T("compose.driveAttachmentsHeading", nil)+"\nPlano.pdf: https://drive.example/files/f9") {
		t.Errorf("el cuerpo no lleva el enlace: %q %v", s2.Texto, err)
	}
}

// TestElSelectorDeDriveDistingueLaSesionCaducada: un 401 no es «comprueba tu conexión».
func TestElSelectorDeDriveDistingueLaSesionCaducada(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	d := &driveNavegable{errRaiz: &api.Error{Status: 401}}
	b.ConDrive(d)
	if g := b.verSelectorDrive(func(EnlaceDrive) {}); g.estado != Error || !g.sinSesion {
		t.Errorf("401: estado %v, sin sesión %v", g.estado, g.sinSesion)
	}
	d.errRaiz = errors.New("caído")
	if g := b.verSelectorDrive(func(EnlaceDrive) {}); g.estado != Error || g.sinSesion {
		t.Errorf("caído: estado %v, sin sesión %v", g.estado, g.sinSesion)
	}
}

// TestLaCapturaDeAdjuntarSeGuarda (SYTUE_CAPTURAS): el selector y el redactor con un
// adjunto del equipo y otro de Drive.
func TestLaCapturaDeAdjuntarSeGuarda(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.ConDrive(&driveNavegable{})
	b.URLDrive = "https://drive.example"
	b.abrirRedactor(Borrador{
		Para: "grace@example.org", Asunto: "Plano", Cuerpo: "Te lo paso.",
		Adjuntos: []eml.Adjunto{{Nombre: "informe.pdf", Tipo: "application/pdf", Datos: make([]byte, 48213)}},
	})
	b.redaccion.r.AdjuntarDrive(EnlaceDrive{Nombre: "Plano.pdf", URL: "https://drive.example/files/f9"})
	guardar(t, filepath.Join(dir, "redactar-adjuntos.png"), w.Canvas().Capture())
	b.elegirDeDrive(b.redaccion)
	guardar(t, filepath.Join(dir, "adjuntar-drive.png"), w.Canvas().Capture())
}

// TestLaSesionCaducadaOfreceVolverAEntrar: con la sesión caducada el selector ofrece
// «Volver a iniciar sesión» (la web recarga); al volver de Sytue ID pide otra vez la
// carpeta y ya la enseña. Sin quien sepa entrar, el estado lo dice sin botón.
func TestLaSesionCaducadaOfreceVolverAEntrar(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	tr := traductor(t)
	d := &driveNavegable{errRaiz: &api.Error{Status: 401}}
	b.ConDrive(d)
	boton := func() *ui.Boton {
		var hay *ui.Boton
		var mirar func(fyne.CanvasObject)
		mirar = func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.Boton); ok && x.Texto == tr.T("drive.signInAgain", nil) {
				hay = x
			}
			for _, h := range hijos(o) {
				mirar(h)
			}
		}
		for _, o := range w.Canvas().Overlays().List() {
			mirar(o)
		}
		return hay
	}
	if g := b.verSelectorDrive(func(EnlaceDrive) {}); !g.sinSesion || boton() != nil {
		t.Fatal("sin quien sepa entrar se ofrece un botón que no hace nada")
	}
	b.P.Lienzo().Overlays().Remove(b.P.Lienzo().Overlays().Top())

	entradas := 0
	b.Entrar = func(context.Context) error { entradas++; d.errRaiz = nil; return nil }
	g := b.verSelectorDrive(func(EnlaceDrive) {})
	bt := boton()
	if bt == nil {
		t.Fatal("con la sesión caducada no se ofrece volver a entrar")
	}
	bt.AlPulsar()
	if entradas != 1 || g.estado != Listo || len(g.carpetas) != 1 {
		t.Errorf("tras volver a entrar: %d entradas, estado %v, %d carpetas", entradas, g.estado, len(g.carpetas))
	}
}

// bovedaNavegable son los datos privados de un Drive de la bóveda: lo que baja llega en
// claro, ya descifrado en el dispositivo.
type bovedaNavegable struct {
	api.DriveData
	bajados []string
}

func (*bovedaNavegable) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "acme", Subject: "ada", Product: "drive"}
}

func (*bovedaNavegable) Root(context.Context) (api.Folder, error) {
	return api.Folder{ID: "raiz", Name: "Mi unidad", IsRoot: true}, nil
}

func (*bovedaNavegable) Children(_ context.Context, carpeta, _ string) (api.Children, error) {
	if carpeta != "raiz" {
		return api.Children{}, nil
	}
	return api.Children{Files: []api.File{
		{ID: "contrato", Name: "Contrato.pdf", SizeBytes: 9, ContentType: "application/pdf"},
		{ID: "notas", Name: "notas.txt", SizeBytes: 5},
	}}, nil
}

func (b *bovedaNavegable) Download(_ context.Context, id string) (io.ReadCloser, error) {
	b.bajados = append(b.bajados, id)
	contenido := map[string]string{"contrato": "%PDF-1.7", "notas": "hola"}[id]
	return io.NopCloser(strings.NewReader(contenido)), nil
}

// TestAdjuntarDelDriveDeLaBovedaAdjuntaElFichero: en el buzón privado, «Adjuntar de
// Drive» navega el Drive de la bóveda y el fichero elegido va al borrador ENTERO, con
// sus bytes descifrados y su tipo, como uno del equipo: un enlace a la bóveda no lo
// abriría nadie más. Si ese Drive no abre por algo que reintentar no arregla, el
// selector dice el motivo.
//
// VISTO EN ROJO (2026-12-05): eligiendo como en el Drive del servidor (por enlace), sin
// URLDrive no se adjuntaba nada: «adjuntos: []». Sin guardar el motivo, el selector se
// quedaba en «Comprueba tu conexión»: «sin la clave: estado 3, motivo ""».
func TestAdjuntarDelDriveDeLaBovedaAdjuntaElFichero(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	datos := &bovedaNavegable{}
	boveda, err := api.NewDrive("https://drive.example", nil, nil).WithPrivateData(datos)
	if err != nil {
		t.Fatal(err)
	}
	b.URLDrive = "https://drive.example/"
	b.ConDriveCifrado(func(context.Context) (*api.Drive, error) { return boveda, nil }, func(error) string { return "" })
	if b.URLDrive != "" || b.Explorador == nil || b.P.Lector.AlGuardarEnDrive == nil {
		t.Fatalf("el Drive de la bóveda no se enganchó: URLDrive %q, explorador %v", b.URLDrive, b.Explorador != nil)
	}
	b.abrirRedactor(Borrador{Para: "grace@example.org", Asunto: "Contrato"})
	rd := b.redaccion
	tr := traductor(t)

	g := b.elegirDeDrive(rd)
	if g.estado != Listo || len(g.ficheros) != 2 {
		t.Fatalf("Mi unidad de la bóveda: %v, %d ficheros", g.estado, len(g.ficheros))
	}
	g.elegir(g.ficheros[0])
	as := rd.r.B.Adjuntos
	if len(as) != 1 || as[0].Nombre != "Contrato.pdf" || as[0].Tipo != "application/pdf" || string(as[0].Datos) != "%PDF-1.7" {
		t.Fatalf("adjuntos: %+v", as)
	}
	if len(rd.r.B.Drive) != 0 || hayDialogo(w.Canvas(), tr.T("drive.title", nil)) {
		t.Fatalf("se adjuntó un enlace (%+v) o el selector sigue abierto", rd.r.B.Drive)
	}
	if _, titulo := ultimoAviso(b); titulo != tr.T("compose.driveAttachmentAdded", nil) {
		t.Errorf("aviso %q", titulo)
	}
	// Sin tipo en Drive, el de la extensión.
	g = b.elegirDeDrive(rd)
	g.elegir(g.ficheros[1])
	if as := rd.r.B.Adjuntos; len(as) != 2 || !strings.HasPrefix(as[1].Tipo, "text/plain") || string(as[1].Datos) != "hola" {
		t.Fatalf("adjuntos: %+v", as)
	}

	sinClave := errors.New("sin la clave de Sytue ID")
	b.ConDriveCifrado(func(context.Context) (*api.Drive, error) { return nil, sinClave }, func(err error) string {
		if errors.Is(err, sinClave) {
			return "matrix.signInBody"
		}
		return ""
	})
	b.P.Lienzo().Overlays().Remove(b.P.Lienzo().Overlays().Top())
	if g := b.elegirDeDrive(rd); g.estado != Error || g.motivo != "matrix.signInBody" {
		t.Fatalf("sin la clave: estado %v, motivo %q", g.estado, g.motivo)
	}
}

// TestAdjuntarDeBovedaRechazaFicheroGrande: en el Drive de la bóveda, un fichero cuyo
// SizeBytes supera `topeAdjunto` se rechaza antes de bajar con `compose.imageTooLarge`;
// y si el flujo real supera el tope aunque SizeBytes no lo dijera, también se corta.
func TestAdjuntarDeBovedaRechazaFicheroGrande(t *testing.T) {
	antes := topeAdjunto
	topeAdjunto = 6
	t.Cleanup(func() { topeAdjunto = antes })

	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	datos := &bovedaNavegable{}
	boveda, err := api.NewDrive("https://drive.example", nil, nil).WithPrivateData(datos)
	if err != nil {
		t.Fatal(err)
	}
	b.ConDriveCifrado(func(context.Context) (*api.Drive, error) { return boveda, nil }, func(error) string { return "" })
	b.abrirRedactor(Borrador{Para: "grace@example.org"})
	rd := b.redaccion
	tr := traductor(t)
	esperado := tr.T("compose.imageTooLarge", i18n.Vars{"max": topeAdjuntoMB()})

	// contrato declara SizeBytes=9 (> 6): no llega a pedir Download.
	g := b.elegirDeDrive(rd)
	g.elegir(g.ficheros[0])
	if len(datos.bajados) != 0 || len(rd.r.B.Adjuntos) != 0 {
		t.Fatalf("bajó un fichero que ya declaraba exceder el tope: bajados=%v adjuntos=%d", datos.bajados, len(rd.r.B.Adjuntos))
	}
	if _, titulo := ultimoAviso(b); titulo != esperado {
		t.Errorf("aviso = %q, quería %q", titulo, esperado)
	}

	// Si SizeBytes miente (0) pero el contenido real tiene 8 bytes (> 6), LimitReader lo corta.
	mentiroso := api.File{ID: "contrato", Name: "Contrato.pdf", SizeBytes: 0, ContentType: "application/pdf"}
	g.elegir(mentiroso)
	if len(rd.r.B.Adjuntos) != 0 {
		t.Fatalf("adjuntó un flujo que superó el tope: %+v", rd.r.B.Adjuntos)
	}
	if _, titulo := ultimoAviso(b); titulo != esperado {
		t.Errorf("aviso flujo grande = %q, quería %q", titulo, esperado)
	}
}
