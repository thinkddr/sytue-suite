// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"net/http"
	"testing"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func TestFuentesDelDocumentoEnLasPropiedades(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	p.abrirDialogo(DialogoProteger)
	dlg := nuevoDialogoProteger(p.dialogo)
	f := dlg.fuentes
	p.dialogo.pintar = dlg.vista
	p.dialogo.rehacer()
	desplegar := func() {
		t.Helper()
		for _, o := range encima(w) {
			if d, ok := o.(*detalles); ok && d.resumen == "Fuentes" {
				d.AlPulsar()
				return
			}
		}
		t.Fatal("no están las fuentes")
	}
	if f.leidas || dice(encima(w), "Helvetica") {
		t.Error("se leen sin haberlas pedido")
	}
	desplegar()
	hasta(t, func() bool { return len(f.fuentes) > 0 })
	if objs := encima(w); !dice(objs, "Helvetica") || !dice(objs, "Type 1") || !dice(objs, "No va dentro: aquí se ve con TeX Gyre Heros") || f.aviso != "" {
		t.Errorf("con %+v no se dice todo; el aviso es %q", f.fuentes, f.aviso)
	}
	f.fuentes = []motor.FuenteDelDocumento{
		{Nombre: "Arial", Tipo: "TrueType", Dentro: true},
		{Nombre: "Garamond", Tipo: "Type 3", Dentro: true, Parte: true},
		{Tipo: "CID"},
	}
	p.dialogo.rehacer()
	objs := encima(w)
	for _, x := range []string{"Arial", "Va entera dentro del fichero", "Garamond", "Van dentro solo las letras que se usan", "Sin nombre", "No va dentro, y aquí no hay ninguna parecida"} {
		if !dice(objs, x) {
			t.Errorf("no dice %q", x)
		}
	}
	// Plegarla y volver a desplegarla no la pide otra vez.
	desplegar()
	if dice(encima(w), "Garamond") {
		t.Error("plegada, se sigue viendo")
	}
	desplegar()
	if !dice(encima(w), "Garamond") || len(f.fuentes) != 3 {
		t.Error("al volver a desplegarla no está lo leído")
	}
}

func TestUnDocumentoSinFuentesLoDice(t *testing.T) {
	sin := bytes.ReplaceAll(paginasDeTexto(1, "x"), []byte("/Subtype /Type1"), []byte("/Subtype /TypeX"))
	p, _, _ := abrirDeVerdad(t, sin)
	p.abrirDialogo(DialogoProteger)
	f := &fuentesDelDocumento{a: p.dialogo, abierto: true}
	p.dialogo.pintar = f.vista
	f.pedir()
	hasta(t, func() bool { return f.aviso != "Trabajando…" })
	if f.aviso != "El documento no usa ninguna fuente" || !f.leidas {
		t.Errorf("sin fuentes dice %q", f.aviso)
	}
}

// Si no se han podido leer se dice, y volver a desplegarlas las pide otra vez.
func TestLasFuentesQueNoSeLeen(t *testing.T) {
	p, listo, objetos := dialogoConMotor(t, &motorSinFuentes{}, DialogoProteger)
	f := &fuentesDelDocumento{a: p.dialogo, abierto: true}
	p.dialogo.pintar = f.vista
	f.pedir()
	esperarQue(t, listo, "el fallo", func() bool { return f.aviso != "Trabajando…" })
	if !dice(objetos(), p.t("pdf.error.unreadable")) || f.leidas {
		t.Errorf("dice %q", f.aviso)
	}
}

type motorSinFuentes struct{ motorDeCapas }

func (m *motorSinFuentes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/v1/pdf/edit" {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	m.motorDeCapas.ServeHTTP(w, r)
}
