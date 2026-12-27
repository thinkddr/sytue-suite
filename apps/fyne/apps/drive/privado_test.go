// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/archivos"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type datosDePrueba struct{ api.DriveData }

func (datosDePrueba) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "owner", Product: "drive"}
}

func TestLaCuotaPrivadaUsaLaCuentaSeparadaSinAbrirDatosAntiguos(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/quota" {
			t.Errorf("unexpected old data endpoint: %s", r.URL.Path)
		}
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(api.DriveQuota{UsedBytes: 13, LimitBytes: 40})
	}))
	defer server.Close()
	account := api.NewDrive(server.URL, nil, nil)
	data, err := account.WithPrivateData(datosDePrueba{})
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductor(t), data, nil, nil)
	p.Cuenta = account
	defer p.Cerrar()
	p.cargarCuota()
	if calls.Load() != 1 {
		t.Fatal("private data facade intercepted account quota", calls.Load())
	}
}

func TestCerrarLaPantallaPrivadaBorraVistasYNoPermiteRefrescos(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	w.Resize(fyne.NewSize(320, 640))
	p := NuevaPantalla(traductor(t), nil, nil, w)
	w.SetContent(p.Objeto())
	d := ui.NuevoDialogo("Private account", ui.NuevaEntrada("Private value"))
	d.NoDescartable = true
	d.Mostrar(w.Canvas())
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("private fixture did not show")
	}
	p.explor.Elementos = []Elemento{{ID: "private", Nombre: "private data"}}
	p.papelera.Elementos = []Elemento{{Nombre: "private trash"}}
	p.sec.recientes.Elementos = []Elemento{{Nombre: "private recent"}}
	p.sec.documentos.Documentos = []Documento{{}}
	refresh := 0
	p.RefrescarDatos = func(func()) { refresh++ }
	p.Cerrar()
	p.Cerrar()
	p.Recargar()
	p.Repintar()
	if refresh != 0 || len(p.explor.Elementos) != 0 || len(p.papelera.Elementos) != 0 || len(p.sec.recientes.Elementos) != 0 || len(p.sec.documentos.Documentos) != 0 || len(p.raiz.Objects) != 0 {
		t.Fatal("closed private presenter retained or rebuilt its view")
	}
	if w.Canvas().Overlays().Top() != nil || w.Canvas().Focused() != nil {
		t.Fatal("closed private presenter retained an account dialog or focus")
	}
	d.Cerrar()
}

// datosQueBorran son los de la bóveda: borran del todo, también en lote, y apuntan qué se
// les pidió. `quedan` son los que el lote no consigue borrar.
type datosQueBorran struct {
	datosDePrueba
	pedidas   chan string
	quedan    int
	retenidos int
	fallo     error
}

func (d datosQueBorran) Purge(ctx context.Context, _ api.DriveKind, id string) error {
	d.pedidas <- id
	storage.AddEraseSourceRetained(ctx, d.retenidos)
	return d.fallo
}

func (d datosQueBorran) BatchPurge(ctx context.Context, ficheros, carpetas []string) (api.DriveLote, error) {
	d.pedidas <- strings.Join(ficheros, ",") + "/" + strings.Join(carpetas, ",")
	storage.AddEraseSourceRetained(ctx, d.retenidos)
	return api.DriveLote{Ficheros: len(ficheros) - d.quedan, Carpetas: len(carpetas)}, d.fallo
}

func (datosQueBorran) Trash(context.Context) (api.DriveTrash, error) { return api.DriveTrash{}, nil }

// TestVaciarLaBovedaEsUnaSolaOperacion: con el Drive cifrado, «Vaciar papelera» manda todo
// lo confirmado de una vez, y dice cuántos se quedan.
//
// VISTO EN ROJO sin la rama de `PuedePurgarEnLote`: se pedía una purga por elemento, y cada
// una hacía cambiar la bóveda bajo los pies de las demás.
func TestVaciarLaBovedaEsUnaSolaOperacion(t *testing.T) {
	todo := []Elemento{{ID: "f1"}, {ID: "c1", Carpeta: true}, {ID: "f2"}}
	for _, c := range []struct {
		quedan int
		clave  string
	}{{0, "trash.emptiedAll"}, {1, "trash.emptyAllPartial"}} {
		datos := datosQueBorran{pedidas: make(chan string, 8), quedan: c.quedan}
		svc, err := api.NewDrive("https://sin-servidor.invalid", nil, nil).WithPrivateData(datos)
		if err != nil {
			t.Fatal(err)
		}
		p := NuevaPantalla(traductor(t), svc, nil, nil)
		p.vaciarPapelera(todo)
		close(datos.pedidas)
		var pedidas []string
		for x := range datos.pedidas {
			pedidas = append(pedidas, x)
		}
		if !slices.Equal(pedidas, []string{"f1,f2/c1"}) {
			t.Errorf("se pidió %q", pedidas)
		}
		esperar()
		avisos := p.avisos.Avisos()
		if len(avisos) == 0 || avisos[len(avisos)-1].Titulo != p.tr.T(c.clave, i18n.Vars{"count": c.quedan}) {
			t.Errorf("con %d sin borrar se avisa %+v", c.quedan, avisos)
		}
		p.Cerrar()
	}
}

// TestPurgarAvisaCuandoElServidorConservaCopiaAnterior verifica la paridad con la web
// para `source_retained`: tanto al purgar uno como al vaciar la papelera, el aviso explica
// que el servidor todavía conserva parte de la copia anterior.
func TestPurgarAvisaCuandoElServidorConservaCopiaAnterior(t *testing.T) {
	tr := traductor(t)
	esperado := tr.T("trash.purgeSourceRetained", nil)

	svc, err := api.NewDrive("https://sin-servidor.invalid", nil, nil).WithPrivateData(datosQueBorran{
		pedidas:   make(chan string, 4),
		retenidos: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(tr, svc, nil, nil)
	defer p.Cerrar()

	p.purgar(Elemento{ID: "f1", Nombre: "acta.pdf"})
	esperar()
	avisos := p.avisos.Avisos()
	if len(avisos) == 0 || avisos[len(avisos)-1].Descripcion != esperado {
		t.Fatalf("purgar individual no avisó source_retained: %+v", avisos)
	}

	p.vaciarPapelera([]Elemento{{ID: "f2", Nombre: "otro.pdf"}})
	esperar()
	avisos = p.avisos.Avisos()
	if len(avisos) == 0 || avisos[len(avisos)-1].Descripcion != esperado {
		t.Fatalf("vaciar papelera no avisó source_retained: %+v", avisos)
	}
}

// TestEliminarEnLaBovedaDicePorQueNo: un servidor que aún no sabe borrar no ha tocado
// nada, y se dice que no está disponible; que la bóveda no deje de cambiar es pasajero, y
// no se enseña su código como si fuera un motivo.
func TestEliminarEnLaBovedaDicePorQueNo(t *testing.T) {
	tr := traductor(t)
	negado := tr.T("trash.purgeDenied", i18n.Vars{"name": "a.odt"})
	for nombre, c := range map[string]struct {
		fallo           error
		titulo, detalle string
	}{
		"servidor anterior":  {fmt.Errorf("%w: %w", api.ErrPQVaultEraseUnavailable, &api.Error{Status: http.StatusNotFound, Body: `{"code":"not_found"}`}), negado, tr.T("details.unavailable", nil)},
		"no deja de cambiar": {&api.Error{Status: http.StatusConflict, Body: `{"code":"pq_vault_changed"}`}, tr.T("trash.purgeFailed", nil), ""},
	} {
		svc, err := api.NewDrive("https://sin-servidor.invalid", nil, nil).WithPrivateData(datosQueBorran{pedidas: make(chan string, 1), fallo: c.fallo})
		if err != nil {
			t.Fatal(err)
		}
		p := NuevaPantalla(tr, svc, nil, nil)
		p.purgar(Elemento{ID: "f1", Nombre: "a.odt"})
		esperar()
		if avisos := p.avisos.Avisos(); len(avisos) != 1 || avisos[0].Titulo != c.titulo || avisos[0].Descripcion != c.detalle {
			t.Errorf("%s: se avisa %+v", nombre, avisos)
		}
		p.Cerrar()
	}
}

// TestLaPapeleraSoloOfreceBorrarDelTodoDondeSePuede: con unos datos que no saben borrar no
// salen «Vaciar papelera», «Eliminar definitivamente» ni la ayuda que manda hacerlo para
// liberar espacio; en la bóveda, en Sytue Office y con el Drive del servidor, los tres. La
// papelera de la bóveda no caduca sola, y la ayuda no dice que lo haga.
//
// VISTO EN ROJO sin `SinPurga` en `enganchar`: se ofrecían los dos botones, y los dos
// acababan siempre en «No se pudo eliminar».
func TestLaPapeleraSoloOfreceBorrarDelTodoDondeSePuede(t *testing.T) {
	tr := traductor(t)
	servidor := api.NewDrive("https://sin-servidor.invalid", nil, nil)
	disco, err := archivos.Abrir(filepath.Join(t.TempDir(), "Drive"), archivos.Opciones{Instalacion: "i"})
	if err != nil {
		t.Fatal(err)
	}
	con := func(datos api.DriveData) *api.Drive {
		d, err := servidor.WithPrivateData(datos)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	restaurar, eliminar, vaciar := tr.T("trash.restore", nil), tr.T("trash.purge", nil), tr.T("trash.emptyAll", nil)
	for _, c := range []struct {
		nombre string
		svc    *api.Drive
		purga  bool
	}{
		{"datos que no saben", con(datosDePrueba{}), false},
		{"bóveda", con(datosQueBorran{}), true},
		{"equipo", con(disco), true},
		{"servidor", servidor, true},
	} {
		for _, ventana := range []float32{360, 430, 1280} {
			p := NuevaPantalla(tr, c.svc, nil, nil)
			pap := p.papelera
			pap.Fase, pap.Ventana = Exito, ventana
			borrado := time.Now()
			// Como llega de la bóveda: borrado, y sin retención (drive.Repository.Trash).
			pap.Elementos = DePapelera(api.DriveTrash{
				Files:   []api.File{{ID: "f1", Name: "Notas de la reunión.md", SizeBytes: 4096, DeletedAt: &borrado}},
				Folders: []api.Folder{{ID: "c1", Name: "Fotos", DeletedAt: &borrado}},
			})

			var rotulos []string
			ayudas := 0
			recorrer(pap.Objeto(tema.Claro), func(o fyne.CanvasObject) {
				switch x := o.(type) {
				case *ui.Boton:
					rotulos = append(rotulos, x.Texto)
				case *ui.AyudaEnLinea:
					ayudas++
					if x.Cuerpo != tr.T("trash.help", nil) {
						t.Errorf("%s: sin cuenta atrás la ayuda dice %q", c.nombre, x.Cuerpo)
					}
				}
			})
			quiero, quieroAyudas := []string{restaurar, restaurar}, 0
			if c.purga {
				quiero, quieroAyudas = []string{vaciar, restaurar, eliminar, restaurar, eliminar}, 1
			}
			if !slices.Equal(rotulos, quiero) || ayudas != quieroAyudas {
				t.Errorf("%s a %v: botones %q y %d ayudas; se esperaban %q y %d", c.nombre, ventana, rotulos, ayudas, quiero, quieroAyudas)
			}
			if !c.purga {
				comprobarFilasConUnBoton(t, pap, ventana)
			}
			p.Cerrar()
		}
	}
}

// comprobarFilasConUnBoton: las filas empiezan arriba, sin hueco de la ayuda, y el botón va
// donde iría el último de los dos: pegado a la derecha, junto al nombre o debajo.
func comprobarFilasConUnBoton(t *testing.T, pap *VistaPapelera, ventana float32) {
	t.Helper()
	caja := pap.desplazable.Content.(*fyne.Container)
	ancho := ui.AnchoHoja(ventana, ui.AnchoMenu(false), 0)
	caja.Resize(fyne.NewSize(ancho, caja.MinSize().Height))
	y := float32(0)
	for i, o := range caja.Layout.(*listaPapelera).filas {
		f := o.(*fyne.Container).Layout.(*filaPapelera)
		b := f.botones[0]
		alto, debajo := MedidaFilaPapelera(), f.envuelve(o.Size().Width)
		if debajo {
			alto += altoTextoPapelera - ui.TeselaDrive + BajoNombrePapelera + b.MinSize().Height
		}
		if debajo != (ventana < 400) {
			t.Errorf("a %v el botón de la fila %d baja de renglón=%v", ventana, i, debajo)
		}
		if o.Position().Y != y || o.Size().Height != alto {
			t.Errorf("a %v la fila %d va en y = %v con %v de alto; tocaba %v y %v", ventana, i, o.Position().Y, o.Size().Height, y, alto)
		}
		y += alto
		if fin := b.Position().X + b.Size().Width; fin != o.Size().Width-ui.MargenFila {
			t.Errorf("a %v «%s» acaba en x = %v y la fila en %v", ventana, b.Texto, fin, o.Size().Width-ui.MargenFila)
		}
		fin := f.nombre.Position().X + ui.Medir(f.nombre.Text, tema.TextoBase, ui.Medio).Width
		if f.nombre.Text != f.completo || !debajo && fin > b.Position().X {
			t.Errorf("a %v el nombre se pinta como %q y acaba en x = %v, con el botón en %v", ventana, f.nombre.Text, fin, b.Position().X)
		}
	}
	if caja.MinSize().Height != y+PieLista {
		t.Errorf("a %v la lista mide %v y sus filas piden %v", ventana, caja.MinSize().Height, y+PieLista)
	}
}
