// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

func TestReimportarCuadernoCifradoEnLocal(t *testing.T) {
	pass := "mi-contrasena-secreta-123"
	cryptoOrig, claveOrig, err := api.NuevoCifradoNotas(pass)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(claveOrig)

	cifradaOk, err := api.EmpaquetarNota(claveOrig, api.NotaEnClaro{
		Title:   "Confidencial",
		Content: "<p>Hola</p><script>alert(1)</script>",
		Data:    json.RawMessage(`{"icon":"🔐"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, otraClave, err := api.NuevoCifradoNotas("otra-contrasena-distinta")
	if err != nil {
		t.Fatal(err)
	}
	defer clear(otraClave)
	cifradaAjena, err := api.EmpaquetarNota(otraClave, api.NotaEnClaro{Title: "Ajena", Content: "<p>no</p>"})
	if err != nil {
		t.Fatal(err)
	}

	nb := model.Notebook{
		Title:      "Bóveda",
		Emoji:      "🔒",
		Color:      "#146a47",
		Layout:     model.LayoutTree,
		Visibility: model.VisPublic,
		Encrypted:  true,
		Crypto: &model.CryptoParams{
			V:          cryptoOrig.V,
			KDF:        cryptoOrig.KDF,
			Salt:       cryptoOrig.Salt,
			Iterations: cryptoOrig.Iterations,
			Check:      cryptoOrig.Check,
		},
	}
	notas := []model.Note{
		{Kind: model.KindText, ContentCipher: cifradaOk, Data: json.RawMessage(`{}`), Position: 2, Width: 300, Pinned: true},
		{Kind: model.KindText, ContentCipher: cifradaAjena, Data: json.RawMessage(`{}`)},
	}
	onex := []byte(model.NotebookANativo(nb, notas))

	// 1. Detecta y valida en local tanto `.onex` como el HTML nativo.
	vc, esCifrado, err := leerVolcadoCifradoLocal(onex, "boveda.onex")
	if err != nil || !esCifrado || vc.entrada.Title != "Bóveda" {
		t.Fatalf("leerVolcadoCifradoLocal(.onex) = (%+v, %v, %v)", vc, esCifrado, err)
	}
	htmlExport := []byte(model.NotebookAHTML(nb, notas))
	if _, ok, err := leerVolcadoCifradoLocal(htmlExport, "boveda.html"); err != nil || !ok {
		t.Fatalf("leerVolcadoCifradoLocal(.html) = (%v, %v)", ok, err)
	}

	// Un volcado cifrado con restos en claro falla en local sin tocar la red.
	inseguro := []byte(model.NotebookANativo(nb, []model.Note{
		{Kind: model.KindText, Title: "fuga", ContentCipher: cifradaOk, Data: json.RawMessage(`{}`)},
	}))
	if _, _, err := leerVolcadoCifradoLocal(inseguro, "inseguro.onex"); !errors.Is(err, model.ErrEncryptedBackupReview) {
		t.Fatalf("volcado inseguro: err = %v; quiero ErrEncryptedBackupReview", err)
	}

	// Un volcado en claro devuelve esCifrado=false para seguir el camino habitual.
	claro := []byte(model.NotebookANativo(model.Notebook{Title: "Normal"}, nil))
	if _, ok, err := leerVolcadoCifradoLocal(claro, "normal.onex"); err != nil || ok {
		t.Fatalf("volcado claro: ok=%v err=%v", ok, err)
	}

	// 2. Descifra localmente para la vista previa saneada y cuenta las que no abren.
	prep, vp := descifrarVolcadoCifrado(vc, claveOrig)
	if vp.Descartadas != 1 || len(vp.Notas) != 1 {
		t.Fatalf("vista previa: notas=%d descartadas=%d", len(vp.Notas), vp.Descartadas)
	}
	if vp.Notas[0].Title != "Confidencial" || strings.Contains(vp.Notas[0].Content, "<script") {
		t.Fatalf("vista previa sin sanear o mal descifrada: %+v", vp.Notas[0])
	}

	// 3. Re-sella con sal y clave nuevas y sube por POST /notebooks + POST /notebooks/{id}/encrypted-notes.
	cryptoDest, claveDest, err := api.NuevoCifradoNotas(pass)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(claveDest)
	if cryptoDest.Salt == cryptoOrig.Salt {
		t.Fatal("la sal destino coincide con la origen")
	}

	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notebooks":                          `{"id":"nb-nuevo","title":"Bóveda","encrypted":true,"visibility":"personal"}`,
		"POST /notebooks/nb-nuevo/encrypted-notes": `{"id":"n-nueva","notebook_id":"nb-nuevo","kind":"text","content_cipher":"encv1:ok"}`,
	})
	res, err := importarVolcadoCifrado(context.Background(), p.svc, prep, claveDest, cryptoDest)
	if err != nil {
		t.Fatalf("importarVolcadoCifrado: %v", err)
	}
	if res.Importadas != 1 || res.Descartadas != 1 || res.Notebook.ID != "nb-nuevo" {
		t.Fatalf("resultado inesperado: %+v", res)
	}

	nbEnv := falso.ultima(t, "POST /notebooks")
	if nbEnv["encrypted"] != true || nbEnv["visibility"] != "personal" || nbEnv["indexable"] != false {
		t.Errorf("cuaderno enviado incorrecto: %+v", nbEnv)
	}
	notaEnv := falso.ultima(t, "POST /notebooks/nb-nuevo/encrypted-notes")
	cipherNuevo, _ := notaEnv["content_cipher"].(string)
	if cipherNuevo == "" || cipherNuevo == cifradaOk {
		t.Fatalf("la nota no se reselló: %q", cipherNuevo)
	}
	if notaEnv["title"] != "" && notaEnv["title"] != nil {
		t.Errorf("se filtró título en claro: %+v", notaEnv)
	}
	if notaEnv["content"] != "" && notaEnv["content"] != nil {
		t.Errorf("se filtró contenido en claro: %+v", notaEnv)
	}
	// La nota resellada abre con la clave destino y NO con la origen.
	if _, err := api.DesempaquetarNota(claveOrig, cipherNuevo); err == nil {
		t.Fatal("la nota resellada abre todavía con la clave origen")
	}
	reabierta, err := api.DesempaquetarNota(claveDest, cipherNuevo)
	if err != nil {
		t.Fatalf("la nota resellada no abre con la clave destino: %v", err)
	}
	if reabierta.Title != "Confidencial" || !strings.Contains(reabierta.Content, "<p>Hola</p>") || string(reabierta.Data) != `{"icon":"🔐"}` {
		t.Errorf("contenido reabierto = %+v", reabierta)
	}
}

// TestDescartarLaVistaPreviaDeImportarLaCierra: el aspa, Escape y tocar fuera cierran la vista
// previa, y al cerrarse sin importar se borra la clave preparada; importar la usa entera.
//
// VISTO EN ROJO: Escape borraba la clave y dejaba el diálogo abierto. Pulsar entonces
// «Importar» subía las notas selladas con una clave de ceros, que ni la contraseña abre ni
// protege de nadie. Y «Cancelar» cerraba sin borrarla.
func TestDescartarLaVistaPreviaDeImportarLaCierra(t *testing.T) {
	p, w := montarCaptura(t, 1280, 900, "list")
	boton := func(clave string) func() {
		return func() {
			for _, b := range botonesDe(w.Canvas().Overlays().Top()) {
				if b.Texto == p.tr.T(clave, nil) {
					b.AlPulsar()
					return
				}
			}
			t.Fatalf("no está el botón %s", clave)
		}
	}
	for nombre, x := range map[string]struct {
		pulsar                 func()
		importadas, canceladas int
	}{
		"Escape":   {func() { ui.Descartar(w.Canvas()) }, 0, 1},
		"Cancelar": {boton("common.cancel"), 0, 1},
		"Importar": {boton("import.action"), 1, 0},
	} {
		importadas, canceladas := 0, 0
		p.dialogoImportarCon(api.VistaPreviaVolcado{Notebook: api.Notebook{Title: "Bóveda"}},
			func() { importadas++ }, func() { canceladas++ })
		x.pulsar()
		if w.Canvas().Overlays().Top() != nil {
			t.Errorf("%s: la vista previa sigue abierta", nombre)
			ui.Descartar(w.Canvas())
			w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
		}
		if importadas != x.importadas || canceladas != x.canceladas {
			t.Errorf("%s: importa %d veces y cancela %d; quiero %d y %d", nombre, importadas, canceladas, x.importadas, x.canceladas)
		}
	}
}

// TestImportarCifradoPideLaClaveYEnsenaLaVistaPrevia: tras la contraseña buena queda a la vista
// la vista previa, y al importar las notas suben selladas con una clave que abre esa contraseña.
func TestImportarCifradoPideLaClaveYEnsenaLaVistaPrevia(t *testing.T) {
	const pass = "mi-contrasena-secreta-123"
	crypto, clave, err := api.NuevoCifradoNotas(pass)
	if err != nil {
		t.Fatal(err)
	}
	cifrada, err := api.EmpaquetarNota(clave, api.NotaEnClaro{Title: "Confidencial", Content: "<p>Hola</p>"})
	if err != nil {
		t.Fatal(err)
	}
	onex := []byte(model.NotebookANativo(model.Notebook{
		Title: "Bóveda", Layout: model.LayoutList, Visibility: model.VisPrivate, Encrypted: true,
		Crypto: &model.CryptoParams{V: crypto.V, KDF: crypto.KDF, Salt: crypto.Salt, Iterations: crypto.Iterations, Check: crypto.Check},
	}, []model.Note{{Kind: model.KindText, ContentCipher: cifrada, Data: json.RawMessage(`{}`)}}))
	vc, _, err := leerVolcadoCifradoLocal(onex, "boveda.onex")
	if err != nil {
		t.Fatal(err)
	}
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notebooks":                          `{"id":"nb-nuevo","title":"Bóveda","encrypted":true}`,
		"POST /notebooks/nb-nuevo/encrypted-notes": `{"id":"n-nueva","notebook_id":"nb-nuevo","kind":"text"}`,
	})
	w := test.NewTempWindow(t, p.Objeto())
	w.Resize(fyne.NewSize(1280, 900))
	p.win = w
	pulsar := func(clave string) (hecho bool) {
		p.enHiloEsperar(func() {
			for _, b := range botonesDe(w.Canvas().Overlays().Top()) {
				if b.Texto == p.tr.T(clave, nil) && !b.Inerte && !hecho {
					hecho = true
					b.AlPulsar()
				}
			}
		})
		return hecho
	}
	clavear := func() {
		p.importarCifrado(vc)
		var campo *ui.Entrada
		recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if e, es := o.(*ui.Entrada); es {
				campo = e
			}
		})
		campo.PonerTexto(pass)
		if !pulsar("crypto.unlock") {
			t.Fatal("no se puede dar la contraseña")
		}
	}
	// Cancelar mientras se deriva la clave es cancelar: no se abre nada después.
	clavear()
	deriva := w.Canvas().Overlays().Top()
	ui.Descartar(w.Canvas())
	esperar(t, func() (acabada bool) { // la rueda del botón se quita al acabar
		p.enHiloEsperar(func() {
			acabada = !slices.ContainsFunc(botonesDe(deriva), func(b *ui.Boton) bool { return b.Cargando })
		})
		return acabada
	})
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("cancelada la contraseña, se ha abierto la vista previa")
	}
	clavear()
	esperar(t, func() bool { return pulsar("import.action") })
	const sube = "POST /notebooks/nb-nuevo/encrypted-notes"
	esperar(t, func() bool { return slices.Contains(falso.rutas(), sube) })
	var destino api.NotesCrypto
	crudo, _ := json.Marshal(falso.ultima(t, "POST /notebooks")["crypto"])
	if err := json.Unmarshal(crudo, &destino); err != nil {
		t.Fatal(err)
	}
	abierta, err := api.AbrirCifradoNotas(destino, pass)
	if err != nil {
		t.Fatal(err)
	}
	sellada, _ := falso.ultima(t, sube)["content_cipher"].(string)
	if n, err := api.DesempaquetarNota(abierta, sellada); err != nil || n.Title != "Confidencial" {
		t.Errorf("la contraseña no abre lo importado: %+v, %v", n, err)
	}
}
