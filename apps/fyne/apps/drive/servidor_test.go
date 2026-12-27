// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// datosBovedaServidor simula la bóveda privada (`WithPrivateData`) para las pruebas de
// «Lo que sigue en el servidor»: registra las carpetas y ficheros que se traen a ella y
// falla la prueba si alguien intenta descargar o purgar del servidor a través de ella.
type datosBovedaServidor struct {
	datosDePrueba
	mu            sync.Mutex
	t             *testing.T
	hijosRaiz     []api.File
	carpetas      []string // "<padre>/<nombre>"
	subidos       map[string]string
	tamanos       map[string]int64
	siguienteID   int
	borradas      []string
	fallarSubida  bool
	descargasRepo int
}

func (d *datosBovedaServidor) Root(context.Context) (api.Folder, error) {
	return api.Folder{ID: "boveda-raiz", Name: "Mi unidad", IsRoot: true}, nil
}

func (d *datosBovedaServidor) Children(_ context.Context, carpeta, _ string) (api.Children, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if carpeta == "boveda-raiz" {
		return api.Children{Files: slices.Clone(d.hijosRaiz)}, nil
	}
	return api.Children{}, nil
}

func (d *datosBovedaServidor) CreateFolder(_ context.Context, padre, nombre string) (api.Folder, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.siguienteID++
	id := "bov-dir-" + string(rune('0'+d.siguienteID))
	d.carpetas = append(d.carpetas, padre+"/"+nombre)
	return api.Folder{ID: id, Name: nombre, ParentID: &padre}, nil
}

func (d *datosBovedaServidor) Upload(_ context.Context, carpeta, nombre, _ string, cuerpo io.Reader, tamano int64) (api.File, error) {
	datos, err := io.ReadAll(cuerpo)
	if err != nil {
		return api.File{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.fallarSubida {
		return api.File{}, &api.Error{Status: http.StatusInternalServerError}
	}
	if tamano < 0 || tamano != int64(len(datos)) {
		d.t.Errorf("Upload(%q) recibió tamaño %d para %d bytes (la bóveda exige tamaño exacto >= 0)", nombre, tamano, len(datos))
	}
	if d.subidos == nil {
		d.subidos = map[string]string{}
	}
	if d.tamanos == nil {
		d.tamanos = map[string]int64{}
	}
	clave := carpeta + "/" + nombre
	d.subidos[clave] = string(datos)
	d.tamanos[clave] = tamano
	d.siguienteID++
	return api.File{ID: "bov-f-" + string(rune('0'+d.siguienteID)), FolderID: carpeta, Name: nombre, SizeBytes: tamano}, nil
}

func (d *datosBovedaServidor) Download(context.Context, string) (io.ReadCloser, error) {
	d.mu.Lock()
	d.descargasRepo++
	d.mu.Unlock()
	d.t.Error("se descargó desde la bóveda privada en vez del cliente original de la cuenta")
	return nil, api.ErrPrivateDriveOperation
}

func (d *datosBovedaServidor) Delete(_ context.Context, _ api.DriveKind, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.borradas = append(d.borradas, id)
	return nil
}

type servicioServidorPropio struct {
	mu         sync.Mutex
	peticiones []string
	items      []api.ServerItem
	requests   map[string][]api.Peticion
	hijos      map[string]api.Children
	contenidos map[string]string
}

func (s *servicioServidorPropio) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		clave := r.Method + " " + r.URL.Path
		s.mu.Lock()
		s.peticiones = append(s.peticiones, clave)
		s.mu.Unlock()

		switch {
		case clave == "GET /api/v1/shared-with-me":
			_, _ = io.WriteString(w, `{"items":[]}`)
		case clave == "GET /api/v1/private-storage/server-items":
			s.mu.Lock()
			copia := slices.Clone(s.items)
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"items": copia})
		case clave == "POST /api/v1/directory:resolve":
			_, _ = io.WriteString(w, `{"user_id":"sub-bob","email":"bob@acme.test","name":"Bob"}`)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/shared/") && strings.HasSuffix(r.URL.Path, "/edit-requests"):
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/shared/"), "/edit-requests")
			s.mu.Lock()
			ps := slices.Clone(s.requests[id])
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"requests": ps})
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/v1/shared/") && strings.HasSuffix(r.URL.Path, "/grant"):
			partes := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/shared/"), "/")
			if len(partes) == 4 {
				id, sub := partes[0], partes[2]
				s.mu.Lock()
				s.requests[id] = quitarPeticion(s.requests[id], sub)
				s.mu.Unlock()
			}
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v1/shared/") && strings.Contains(r.URL.Path, "/edit-requests/"):
			partes := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/shared/"), "/")
			if len(partes) == 3 {
				id, sub := partes[0], partes[2]
				s.mu.Lock()
				s.requests[id] = quitarPeticion(s.requests[id], sub)
				s.mu.Unlock()
			}
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v1/shares/"):
			shareID := strings.TrimPrefix(r.URL.Path, "/api/v1/shares/")
			s.mu.Lock()
			for i := range s.items {
				quedan := s.items[i].Shares[:0]
				for _, sh := range s.items[i].Shares {
					if sh.ID != shareID {
						quedan = append(quedan, sh)
					}
				}
				s.items[i].Shares = quedan
				if len(quedan) == 0 {
					s.items[i].Shared = false
				}
			}
			s.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/folders/") && strings.HasSuffix(r.URL.Path, "/children"):
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/folders/"), "/children")
			s.mu.Lock()
			h := s.hijos[id]
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(h)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/files/") && strings.HasSuffix(r.URL.Path, "/content"):
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/files/"), "/content")
			s.mu.Lock()
			c, ok := s.contenidos[id]
			s.mu.Unlock()
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = io.WriteString(w, c)
		case r.Method == http.MethodDelete && (strings.HasPrefix(r.URL.Path, "/api/v1/files/") || strings.HasPrefix(r.URL.Path, "/api/v1/folders/")):
			if strings.HasSuffix(r.URL.Path, "/purge") {
				trimmed := strings.TrimSuffix(r.URL.Path, "/purge")
				id := trimmed[strings.LastIndexByte(trimmed, '/')+1:]
				s.mu.Lock()
				quedan := s.items[:0]
				for _, it := range s.items {
					if it.ID != id {
						quedan = append(quedan, it)
					}
				}
				s.items = quedan
				s.mu.Unlock()
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (s *servicioServidorPropio) llamadas() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.peticiones)
}

func quitarPeticion(ps []api.Peticion, sub string) []api.Peticion {
	var out []api.Peticion
	for _, p := range ps {
		if p.Sub != sub {
			out = append(out, p)
		}
	}
	return out
}

func pantallaServidorPrueba(t *testing.T, srv *httptest.Server, boveda *datosBovedaServidor) *Pantalla {
	t.Helper()
	cuenta := api.NewDrive(srv.URL, sesionDoble{}, nil)
	privado, err := cuenta.WithPrivateData(boveda)
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductor(t), privado, nil, nil)
	p.Cuenta = cuenta
	p.Directorio = api.NewDirectorio(srv.URL, sesionDoble{}, nil)
	p.aparte = func(f func()) { f() }
	w := test.NewWindow(container.NewStack())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	p.win = w
	w.SetContent(p.Objeto())
	t.Cleanup(p.Cerrar)
	return p
}

// TestServidorPropioListaRevocaYPeticionesPorLaCuenta comprueba D7 fase 2 en Fyne:
// listar con ServerItems, resolver nombres, mostrar y resolver peticiones de edición con
// Peticiones, revocar con Revoke y abrir carpetas del servidor; todo por el cliente
// original de la cuenta, nunca por WithPrivateData.
func TestServidorPropioListaRevocaYPeticionesPorLaCuenta(t *testing.T) {
	s := &servicioServidorPropio{
		items: []api.ServerItem{{
			ID: "c1", Kind: "folder", Name: "Proyecto", Path: "/Proyecto",
			Shared: true, EnBoveda: true, Cambiado: true,
			Shares: []api.DriveShare{
				{ID: "s1", Kind: "user", Permission: "edit", Subject: "sub-bob"},
				{ID: "s2", Kind: "link", Permission: "read"},
			},
		}},
		requests: map[string][]api.Peticion{
			"c1": {{Sub: "u9", Name: "Zoe"}},
		},
		hijos: map[string]api.Children{
			"c1": {Files: []api.File{{ID: "f9", Name: "acta.txt", SizeBytes: 4}}},
		},
	}
	boveda := &datosBovedaServidor{t: t}
	p := pantallaServidorPrueba(t, s.servidor(t), boveda)
	p.seccion = CompartidoConmigo
	p.cargarCompartido()

	sv := p.sec.servidor
	if len(sv.Items) != 1 || sv.Personas["sub-bob"].Nombre != "Bob" || len(sv.Peticiones["c1"]) != 1 {
		t.Fatalf("estado de servidor = %+v, personas=%+v, peticiones=%+v", sv.Items, sv.Personas, sv.Peticiones)
	}

	o := p.sec.compartido.Objeto(tema.Claro)
	for _, esperado := range []string{
		p.tr.T("servidor.title", nil),
		"Proyecto",
		p.tr.T("servidor.shared", nil),
		p.tr.T("servidor.changed", nil),
		p.tr.T("servidor.inVault", nil),
		"Bob",
		p.tr.T("servidor.link", nil),
		p.tr.T("readOnly.editRequest", map[string]any{"name": "Zoe"}),
	} {
		if !contieneTexto(o, esperado) {
			t.Errorf("falta %q en «Lo que sigue en el servidor»", esperado)
		}
	}
	// EnBoveda == true: no se ofrece «Eliminar definitivamente», sí «Pasar a la bóveda» (porque cambió).
	if botonCon(o, p.tr.T("trash.purge", nil)) != nil {
		t.Error("una entrada ya en la bóveda no debe ofrecer «Eliminar definitivamente»")
	}
	if botonCon(o, p.tr.T("vault.moveAction", nil)) == nil {
		t.Error("una entrada cambiada debe ofrecer «Pasar a la bóveda»")
	}

	// Conceder la petición de edición de Zoe.
	test.Tap(botonCon(o, p.tr.T("readOnly.grant", nil)))
	if len(sv.Peticiones["c1"]) != 0 {
		t.Errorf("tras conceder siguen las peticiones: %+v", sv.Peticiones)
	}

	// Revocar el share de Bob (primer botón «Dejar de compartir»; botonCon devuelve el último).
	o = p.sec.compartido.Objeto(tema.Claro)
	var primerDejar *ui.Boton
	recorrer(o, func(x fyne.CanvasObject) {
		if primerDejar == nil {
			if b, ok := x.(*ui.Boton); ok && b.Texto == p.tr.T("servidor.stopSharing", nil) {
				primerDejar = b
			}
		}
	})
	if primerDejar == nil {
		t.Fatal("falta el botón de dejar de compartir")
	}
	test.Tap(primerDejar)
	if len(sv.Items[0].Shares) != 1 || sv.Items[0].Shares[0].ID != "s2" {
		t.Errorf("tras revocar s1 quedan %+v", sv.Items[0].Shares)
	}

	// Abrir la carpeta en el servidor y volver atrás con `atras()`.
	p.abrirCarpetaServidor(CarpetaServidor{ID: "c1", Nombre: "Proyecto", Ruta: "/Proyecto"})
	if len(sv.Abiertas) != 1 || len(sv.Contenido) != 1 || sv.Contenido[0].Nombre != "acta.txt" {
		t.Fatalf("abrir carpeta del servidor = abiertas:%+v contenido:%+v", sv.Abiertas, sv.Contenido)
	}
	if !p.atras() || len(sv.Abiertas) != 0 {
		t.Errorf("atras() no sacó la carpeta del servidor: abiertas=%+v", sv.Abiertas)
	}

	llamadas := s.llamadas()
	for _, quiero := range []string{
		"GET /api/v1/private-storage/server-items",
		"GET /api/v1/shared/c1/edit-requests",
		"POST /api/v1/shared/c1/edit-requests/u9/grant",
		"DELETE /api/v1/shares/s1",
		"GET /api/v1/folders/c1/children",
	} {
		if !slices.Contains(llamadas, quiero) {
			t.Errorf("no llegó %q al cliente original; llegaron %q", quiero, llamadas)
		}
	}
}

// TestServidorPropioTraerABovedaYQuitarDelServidor verifica «Traer a la bóveda» (fichero
// con nombre repetido, carpeta recursiva, y elemento ya en la bóveda que cambió) y
// «Quitar del servidor» (`Delete` + `Purge` por el cliente original, nunca por la bóveda).
func TestServidorPropioTraerABovedaYQuitarDelServidor(t *testing.T) {
	s := &servicioServidorPropio{
		items: []api.ServerItem{
			{ID: "raiz-srv", Kind: "folder", Name: "Mi unidad", Path: "/", Shared: true, EnBoveda: true, Shares: []api.DriveShare{{ID: "sr", Kind: "link", Permission: "read"}}},
			{ID: "f1", Kind: "file", Name: "plan.txt", Path: "/plan.txt", Shared: false, EnBoveda: false},
			{ID: "d1", Kind: "folder", Name: "Proyecto", Path: "/Proyecto", Shared: false, EnBoveda: false},
			{ID: "f2", Kind: "file", Name: "viejo.txt", Path: "/viejo.txt", Shared: false, EnBoveda: false},
			{ID: "f3", Kind: "file", Name: "editado.txt", Path: "/editado.txt", Shared: false, EnBoveda: true, Cambiado: true},
		},
		hijos: map[string]api.Children{
			"d1": {
				Folders: []api.Folder{{ID: "d2", Name: "Actas"}},
				Files:   []api.File{{ID: "f10", Name: "resumen.md", SizeBytes: 7, ContentType: "text/markdown"}},
			},
			"d2": {
				Files: []api.File{{ID: "f11", Name: "acta.txt", SizeBytes: 4, ContentType: "text/plain"}},
			},
		},
		contenidos: map[string]string{
			"f1":  "contenido nuevo",
			"f10": "resumen",
			"f11": "acta",
			"f3":  "cambio tras captura",
		},
	}
	boveda := &datosBovedaServidor{
		t:         t,
		hijosRaiz: []api.File{{ID: "existente", Name: "plan.txt"}},
	}
	p := pantallaServidorPrueba(t, s.servidor(t), boveda)
	p.cargarServidor()

	// La raíz compartida no puede traerse ni quitarse.
	sv := p.sec.servidor
	if sv.puedeTraer(s.items[0]) || sv.puedeQuitar(s.items[0]) {
		t.Error("la raíz compartida no debe ofrecer ni «Pasar a la bóveda» ni «Eliminar definitivamente»")
	}

	// 1. Traer un fichero no capturado con colisión de nombre: crea «plan (2).txt» y borra del servidor.
	p.traerABoveda(api.ServerItem{ID: "f1", Kind: "file", Name: "plan.txt", Path: "/plan.txt", EnBoveda: false})
	if got := boveda.subidos["boveda-raiz/plan (2).txt"]; got != "contenido nuevo" {
		t.Errorf("el fichero traído quedó como %+v; quiero plan (2).txt = contenido nuevo", boveda.subidos)
	}
	llamadas := s.llamadas()
	for _, quiero := range []string{"GET /api/v1/files/f1/content", "DELETE /api/v1/files/f1", "DELETE /api/v1/files/f1/purge"} {
		if !slices.Contains(llamadas, quiero) {
			t.Errorf("traer fichero f1 no mandó %q al servidor original; llegaron %q", quiero, llamadas)
		}
	}

	// 2. Traer una carpeta no capturada con subcarpeta y ficheros: copia todo y borra la carpeta del servidor.
	p.traerABoveda(api.ServerItem{ID: "d1", Kind: "folder", Name: "Proyecto", Path: "/Proyecto", EnBoveda: false})
	if !slices.Contains(boveda.carpetas, "boveda-raiz/Proyecto") {
		t.Errorf("no se creó la carpeta Proyecto en la bóveda: %q", boveda.carpetas)
	}
	encontrados := map[string]string{}
	for k, v := range boveda.subidos {
		encontrados[k[strings.LastIndexByte(k, '/')+1:]] = v
	}
	if encontrados["resumen.md"] != "resumen" || encontrados["acta.txt"] != "acta" {
		t.Errorf("la carpeta traída perdió ficheros: %+v", boveda.subidos)
	}
	llamadas = s.llamadas()
	for _, quiero := range []string{"DELETE /api/v1/folders/d1", "DELETE /api/v1/folders/d1/purge"} {
		if !slices.Contains(llamadas, quiero) {
			t.Errorf("traer carpeta d1 no mandó %q al servidor original; llegaron %q", quiero, llamadas)
		}
	}

	// 3. Traer un fichero ya capturado que cambió: lo copia a la bóveda pero NO intenta purgarlo del servidor.
	p.traerABoveda(api.ServerItem{ID: "f3", Kind: "file", Name: "editado.txt", Path: "/editado.txt", EnBoveda: true, Cambiado: true})
	if got := boveda.subidos["boveda-raiz/editado.txt"]; got != "cambio tras captura" {
		t.Errorf("editado.txt no llegó a la bóveda: %+v", boveda.subidos)
	}
	llamadas = s.llamadas()
	if slices.Contains(llamadas, "DELETE /api/v1/files/f3") || slices.Contains(llamadas, "DELETE /api/v1/files/f3/purge") {
		t.Errorf("un fichero ya en la bóveda (EnBoveda=true) no debe borrarse del servidor: %q", llamadas)
	}

	// 4. Quitar del servidor (con confirmación): pide confirmar y al aceptar borra y purga en el cliente original.
	p.pedirQuitarDelServidor(api.ServerItem{ID: "f2", Kind: "file", Name: "viejo.txt", Path: "/viejo.txt", EnBoveda: false})
	top := p.win.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("quitar del servidor no abrió el diálogo de confirmación")
	}
	confirmar := botonCon(top, p.tr.T("trash.purge", nil))
	if confirmar == nil {
		t.Fatal("el diálogo de confirmación no trae el botón de eliminar definitivamente")
	}
	test.Tap(confirmar)
	llamadas = s.llamadas()
	for _, quiero := range []string{"DELETE /api/v1/files/f2", "DELETE /api/v1/files/f2/purge"} {
		if !slices.Contains(llamadas, quiero) {
			t.Errorf("quitar f2 no mandó %q al servidor original; llegaron %q", quiero, llamadas)
		}
	}
	if boveda.descargasRepo != 0 {
		t.Errorf("se hicieron %d descargas por la bóveda privada", boveda.descargasRepo)
	}
}

// TestServidorPropioNuncaUsaWithPrivateDataSinCuenta garantiza que si `p.Cuenta` falta y
// `p.svc` es una fachada privada (`WithPrivateData`), ninguna operación de «Lo que sigue
// en el servidor» ni `AtenderPeticion` cae sobre el cliente privado.
func TestServidorPropioNuncaUsaWithPrivateDataSinCuenta(t *testing.T) {
	llamadas := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		llamadas++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	cuenta := api.NewDrive(srv.URL, sesionDoble{}, nil)
	privado, err := cuenta.WithPrivateData(&datosBovedaServidor{t: t})
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductor(t), privado, nil, nil)
	p.aparte = func(f func()) { f() }
	defer p.Cerrar()

	if p.clienteServidor() != nil {
		t.Fatal("clienteServidor() devolvió un cliente cuando solo había WithPrivateData")
	}
	it := api.ServerItem{ID: "f1", Kind: "file", Name: "a.txt", Path: "/a.txt"}
	p.cargarServidor()
	p.revocarDelServidor("s1")
	p.resolverPeticionServidor("f1", "u1", true)
	p.traerABoveda(it)
	p.quitarDelServidor(it)
	p.AtenderPeticion("f1")
	if llamadas != 0 {
		t.Errorf("se hicieron %d llamadas HTTP sin cliente original de cuenta", llamadas)
	}
}

// TestAtenderPeticionUsaElClienteOriginalYSePintaEnRepintar: `AtenderPeticion` en enlace.go
// usaba `p.svc.Peticiones` (que falla con WithPrivateData) y `Repintar` no volvía a pintar
// `p.peticionDueno`. Ambas cosas quedan cubiertas.
func TestAtenderPeticionUsaElClienteOriginalYSePintaEnRepintar(t *testing.T) {
	s := &servicioServidorPropio{
		requests: map[string][]api.Peticion{
			"f7": {{Sub: "u9", Name: "Zoe"}},
		},
	}
	p := pantallaServidorPrueba(t, s.servidor(t), &datosBovedaServidor{t: t})
	p.AtenderPeticion("f7")

	var quien string
	for range 50 {
		fyne.DoAndWait(func() { quien = p.peticionDueno.Quien })
		if quien == "Zoe" {
			break
		}
		esperar()
	}
	if quien != "Zoe" {
		t.Fatalf("AtenderPeticion no cargó la petición pendiente por el cliente original; llamadas=%q", s.llamadas())
	}
	var encontrado bool
	esperado := p.tr.T("readOnly.editRequest", map[string]any{"name": "Zoe"})
	fyne.DoAndWait(func() {
		p.Repintar()
		encontrado = contieneTexto(p.win.Content(), esperado)
	})
	if !encontrado {
		t.Error("la vista tras Repintar no pinta la franja de petición del dueño")
	}
}

// TestServidorPropioVacioNoSePintaYSePintaEnLosDosTemas comprueba que sin entradas ni
// fallo la vista no ocupa espacio ni añade ruido, y que con datos, fallo o carpeta abierta
// pinta en claro y oscuro sin pánicos por tokens desconocidos.
func TestServidorPropioVacioNoSePintaYSePintaEnLosDosTemas(t *testing.T) {
	tr := traductor(t)
	sv := NuevaVistaServidor(tr)
	if sv.Objeto(tema.Claro) != nil {
		t.Fatal("sin entradas ni fallo la sección no debe pintarse")
	}

	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		// Estado de error con botón de reintento.
		conFallo := NuevaVistaServidor(tr)
		conFallo.Fallo, conFallo.Ventana = true, 1280
		oFallo := conFallo.Objeto(v)
		if oFallo == nil || !contieneTexto(oFallo, tr.T("servidor.loadFailed", nil)) || botonCon(oFallo, tr.T("files.retry", nil)) == nil {
			t.Errorf("variante %v: fallo no pinta aviso y reintento", v)
		}

		// Con entradas, shares, peticiones y acciones de fase 2.
		conDatos := NuevaVistaServidor(tr)
		conDatos.Ventana, conDatos.PuedeTraer = 1280, true
		conDatos.Items = []api.ServerItem{
			{
				ID: "c1", Kind: "folder", Name: "Proyecto", Path: "/Proyecto", Shared: true, EnBoveda: false,
				Shares: []api.DriveShare{{ID: "s1", Kind: "user", Permission: "edit", Subject: "sub-bob"}},
			},
			{ID: "f1", Kind: "file", Name: "notas.txt", Path: "/notas.txt", Shared: false, EnBoveda: true, Cambiado: true},
		}
		conDatos.Personas["sub-bob"] = api.Persona{ID: "sub-bob", Nombre: "Bob"}
		conDatos.Peticiones["c1"] = []api.Peticion{{Sub: "u9", Name: "Zoe"}}

		// Dentro de una carpeta del servidor.
		enCarpeta := NuevaVistaServidor(tr)
		enCarpeta.Ventana = 1280
		enCarpeta.Items = conDatos.Items
		enCarpeta.Abiertas = []CarpetaServidor{{ID: "c1", Nombre: "Proyecto", Ruta: "/Proyecto"}}
		enCarpeta.Contenido = []Elemento{{ID: "f9", Nombre: "acta.pdf"}}
		enCarpeta.CursorDentro = "sig"

		c := NuevaVistaCompartido(tr)
		c.Fase, c.Ventana, c.Servidor = Vacia, 1280, conDatos

		for _, obj := range []fyne.CanvasObject{oFallo, conDatos.Objeto(v), enCarpeta.Objeto(v), c.Objeto(v)} {
			w := test.NewWindow(obj)
			w.SetPadded(false)
			w.Resize(fyne.NewSize(1020, 744))
			w.Canvas().Capture()
			w.Close()
		}
	}
}

// TestTraerCarpetaFallaLimpiaLaCopiaIncompletaYNoBorraElServidor: si falla una subida
// a medias al traer una carpeta a la bóveda, se retira la carpeta a medias de la bóveda
// y el servidor original no se toca.
func TestTraerCarpetaFallaLimpiaLaCopiaIncompletaYNoBorraElServidor(t *testing.T) {
	s := &servicioServidorPropio{
		items: []api.ServerItem{{ID: "d1", Kind: "folder", Name: "Proyecto", Path: "/Proyecto", EnBoveda: false}},
		hijos: map[string]api.Children{
			"d1": {Files: []api.File{{ID: "f10", Name: "a.txt", SizeBytes: 3}}},
		},
		contenidos: map[string]string{"f10": "uno"},
	}
	boveda := &datosBovedaServidor{t: t, fallarSubida: true}
	p := pantallaServidorPrueba(t, s.servidor(t), boveda)
	p.cargarServidor()
	p.traerABoveda(s.items[0])

	if len(boveda.borradas) != 1 {
		t.Errorf("la carpeta a medias no se retiró de la bóveda: borradas=%q", boveda.borradas)
	}
	llamadas := s.llamadas()
	if slices.Contains(llamadas, "DELETE /api/v1/folders/d1") || slices.Contains(llamadas, "DELETE /api/v1/folders/d1/purge") {
		t.Errorf("fallando la importación no debe borrarse nada del servidor: %q", llamadas)
	}
	if avisos := p.avisos.Avisos(); len(avisos) == 0 || avisos[len(avisos)-1].Tono != ui.AvisoPeligro {
		t.Errorf("no se avisó del fallo al traer la carpeta: %+v", avisos)
	}
}
