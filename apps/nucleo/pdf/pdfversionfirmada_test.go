// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

// Lo que se añade después de firmar no está en la versión que se firmó, y se dice qué es.
func TestLaVersionQueSeFirmo(t *testing.T) {
	e := nuevoEscenario(t)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(365*24*time.Hour))
	firmado := firmarPara(t, docDePrueba(t, "contrato de arrendamiento"), ana, nil)
	datos, err := AnadirAnotacionesPDF(reabrir(t, firmado), []Anotacion{{Tipo: AnotRectangulo, Rect: [4]float64{100, 100, 200, 200}, Color: [3]float64{1, 0, 0}, Grosor: 4, Opacidad: 1, Texto: "Revisar"}})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, datos)
	antes, err := d.VersionFirmada(0)
	if err != nil || !bytes.Equal(antes.buf, firmado) {
		t.Fatalf("la versión firmada: %v", err)
	}
	crudo, err := ApplyCompareOperation(t.Context(), d, d, map[string]string{"modo": "lado", "firma": "1"})
	if err != nil {
		t.Fatal(err)
	}
	var c ComparacionLado
	if err := json.Unmarshal(crudo, &c); err != nil || resumenDe(&c) != "1-1(1) | comentario anadido Square «»→«Revisar»" {
		t.Errorf("%s %v", crudo, err)
	}
	hojas, err := json.Marshal(c.HojasA)
	if quiero, _ := json.Marshal(pageSizes(antes)); err != nil || len(c.HojasA) != 1 || c.HojasA[0].Ancho <= 0 || c.HojasA[0].Extracto != nil || !bytes.Equal(hojas, quiero) {
		t.Errorf("las hojas de la firmada: %s", hojas)
	}
	pinta := func(firma string) string {
		v, err := RenderView(t.Context(), d, map[string]string{"pagina": "1", "firma": firma})
		if err != nil {
			t.Fatal(err)
		}
		return string(v.Data)
	}
	solo, err := RenderView(t.Context(), reabrir(t, firmado), map[string]string{"pagina": "1"})
	if err != nil || pinta("1") != string(solo.Data) || pinta("1") == pinta("") {
		t.Errorf("lo que se pinta: %v", err)
	}
	for _, firma := range []string{"2", "0", "uno"} {
		if _, err := RenderView(t.Context(), d, map[string]string{"pagina": "1", "firma": firma}); err == nil {
			t.Errorf("con la firma %q", firma)
		}
		if _, err := ApplyCompareOperation(t.Context(), d, d, map[string]string{"firma": firma}); err == nil {
			t.Errorf("comparar con la firma %q", firma)
		}
	}
	if _, err := d.VersionFirmada(-1); DescribeOperationError(err).Code != "pdf_signed_version" {
		t.Error(err)
	}
}

// Un formulario XFA se compara por lo que enseña, no por la hoja de «espere»; y uno consigo mismo
// se puede, aunque esté abierto una sola vez.
func TestCompararLoQueSeVe(t *testing.T) {
	alta := func(quien string) *PDFDoc {
		return conPlantillaXFA(t, plantillaDeXFA(dibujoXFA("Solicitud de alta", "0.5in")+
			`<field name="nombre" w="4in" h="0.4in"><ui><textEdit/></ui></field>`), datosDeXFA("<nombre>"+quien+"</nombre>"))
	}
	ana := alta("Ana")
	for _, modo := range []string{"texto", "lado", "visual"} {
		for b, iguales := range map[*PDFDoc]bool{alta("Eva"): false, ana: true} {
			crudo, err := ApplyCompareOperation(t.Context(), ana, b, map[string]string{"modo": modo})
			var c struct {
				Iguales bool            `json:"iguales"`
				Hojas   json.RawMessage `json:"hojas_a"`
			}
			if err != nil || json.Unmarshal(crudo, &c) != nil || c.Iguales != iguales || c.Hojas != nil {
				t.Errorf("%s: %s %v", modo, crudo, err)
			}
			if modo == "lado" && !iguales && !bytes.Contains(crudo, []byte(`"texto":"Eva"`)) {
				t.Errorf("no dice el nombre: %s", crudo)
			}
		}
	}
}
