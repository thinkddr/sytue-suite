// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// casosDeReceta son las recetas que las dos partes tienen que aceptar o rechazar igual: las
// lee también `editor/receta.test.ts`. Una que el navegador diera por buena y el servicio
// no sería una edición que no se puede guardar.
type casosDeReceta struct {
	Validas   [][]Paso `json:"validas"`
	Invalidas [][]Paso `json:"invalidas"`
	// Documentos son recetas enteras: con estados de capas, o justo en el tope.
	Documentos []struct {
		Vale   bool   `json:"vale"`
		Receta Receta `json:"receta"`
	} `json:"documentos"`
}

func leerCasos(t *testing.T) (c casosDeReceta) {
	t.Helper()
	crudo, err := os.ReadFile("testdata/recetas.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// huellasFijadas son las de `validas`, en su orden. Las tiene también `editor/receta.test.ts`.
var huellasFijadas = []string{
	"53600d98c18e", "4ee843aa6349",
	"f8ff76bef696", "a8b3f43010fc",
	"1333b1b7c509", "b87994efbdaf",
	"de1c1bd56dd0", "738ed28fc55c",
	"47925a9ecf23", "a918831b25b3",
	"aa2cbbf777b8", "2390b6513683",
	"7290db935c2b", "35dfda24c734",
	"b03eae39abc8", "ef54b296ee4b",
	"db5aaf3e44e5", "6d4ccfd8a8dd",
	"ebf888dcca3d", "a82cc514a983",
	"2ef65c7c5f6a", "165c887706d3",
	"bf9125b88829", "4f85ba05f919",
	"5ed6fc69923f", "6b03135e308f",
	"53aa53a2d090", "65a1343842cb",
	"487ba507ea8e", "2bfad13ec53c",
	"996e180ccea1", "40a5bbf6e4b7", "2d93231fa4b0",
	"55480116a53a", "5003efe9ca11", "903629e230cb",
	"256efeeae363", "dbabbfe6dab6", "6f21de9dfdca",
	"541b7a541d80", "617128d4a597", "8f7b719bcb02",
	"8a6b673d3ac8", "c393cdad1a10", "875db214e541", "cb0724f93a7b",
	"b6df6c13c0f5", "059dbac5aeba", "4b1d7612d64d", "336b8d4e6b96",
	"908179c7a210",
	"6d518b54aac1",
	"a9a35aa5d5fc",
	"38c29eb1c762",
	"6eedcc6692d5",
	"f8e66fc3d970",
	"993dfefef62e", "394b8be1f8bb", "cda2ae7fbd49", "5f1453b88b01", "d291fac294d1", "743b63241aaa",
	"9ea0ff4e6561", "65d9df649f9e",
}

func TestRecetasQueSeAceptanYQueNo(t *testing.T) {
	casos := leerCasos(t)
	huellas := make([]string, 0, len(casos.Validas))
	for i, pasos := range casos.Validas {
		r := Receta{Version: 1, Pasos: pasos}
		if err := r.Valida(); err != nil {
			t.Errorf("válida %d: %v", i, err)
		}
		h, err := r.Huella()
		if err != nil {
			t.Fatal(err)
		}
		huellas = append(huellas, h)
		if o := r.Clonar(); !reflect.DeepEqual(o, r) {
			t.Errorf("válida %d: clonar pierde algo: %+v", i, o)
		}
	}
	if !slices.Equal(huellas, huellasFijadas) {
		t.Errorf("las huellas han cambiado, y con ellas el nombre de lo ya guardado:\n%s", strings.Join(huellas, "\n"))
	}
	for i, pasos := range casos.Invalidas {
		if err := (Receta{Version: 1, Pasos: pasos}).Valida(); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("inválida %d: %v", i, err)
		}
	}
}

func TestDocumentosQueSeAceptanYQueNo(t *testing.T) {
	var huellas []string
	for i, c := range leerCasos(t).Documentos {
		if err := c.Receta.Valida(); (err == nil) != c.Vale || (err != nil && !errors.Is(err, ErrInvalidInput)) {
			t.Errorf("documento %d: %v", i, err)
		}
		if o := c.Receta.Clonar(); !reflect.DeepEqual(o, c.Receta) {
			t.Errorf("documento %d: clonar pierde algo: %+v", i, o)
		}
		h, err := c.Receta.Huella()
		if err != nil {
			t.Fatal(err)
		}
		if c.Vale {
			huellas = append(huellas, h)
		}
	}
	if fijadas := []string{"fcc0446adfa0", "8bc2480b7681", "be15d5b03e06", "f829e705a497", "e51daa92d8be", "fa8f14634e86", "75ee33184991", "51de28e25ddb", "ec5adbfaaa1f", "ec5adbfaaa1f", "ec5adbfaaa1f"}; !slices.Equal(huellas, fijadas) {
		t.Errorf("las huellas de los documentos han cambiado: %q", huellas)
	}
}

// El navegador lleva los mismos rangos escritos a mano, porque su orden es el de los mandos.
// `editor/receta.test.ts` los compara con este fichero, y así no se separan. Para rehacerlo:
//
//	ACTUALIZAR_ESQUEMA=1 go test -tags goolm ./photos/model -run TestElEsquemaEsElDelNavegador
func TestElEsquemaEsElDelNavegador(t *testing.T) {
	type tipo struct {
		Params     limites `json:"params"`
		Opcionales limites `json:"opcionales"`
	}
	esquema := struct {
		Pasos    map[TipoPaso]tipo           `json:"pasos"`
		Mascaras map[string]tipo             `json:"mascaras"`
		Efectos  map[string]tipo             `json:"efectos"`
		Mezclas  []string                    `json:"mezclas"`
		Enteros  []string                    `json:"enteros"`
		Topes    map[string]int              `json:"topes"`
		Puntos   map[TipoPaso]listaDeNumeros `json:"puntos"`
		Pintura  map[string]any              `json:"pintura"`
		Ayudas   limites                     `json:"ayudas"`
		Vista    limites                     `json:"vista"`
		Figuras  map[string]limites          `json:"figuras"`
		Muestra  limites                     `json:"muestra"`
	}{
		map[TipoPaso]tipo{},
		map[string]tipo{},
		map[string]tipo{},
		Mezclas, enteros,
		map[string]int{
			"pasos": MaxPasos, "puntos": MaxPuntosPincel, "texto": MaxTexto, "curva": MaxPuntosCurva,
			"nombre": MaxNombre, "etiqueta": MaxEtiqueta, "niveles": MaxNiveles, "efectos": MaxEfectos,
			"partes": MaxPartes, "paradas": MaxParadas, "estados": MaxEstados,
			"fotos": MaxFotos, "fotosdentro": MaxFotosDentro,
			"selecciones": MaxSelecciones, "mascarasdentro": MaxHondoMascara, "guias": MaxGuias, "vistas": MaxVistas, "muestras": MaxMuestras,
			"capturas": MaxCapturas, "momentos": MaxMomentos, "pasosdehistoria": MaxPasosDeHistoria,
			"puntas": MaxPuntas, "dibujos": MaxDibujos, "otras": MaxOtras, "ladopunta": MaxLadoPunta, "bytespunta": MaxBytesPunta,
			"curvas": MaxCurvas, "nudos": MaxNudosDeCurva, "ancla": MaxAncla, "textoqr": MaxTextoQR,
		},
		numerosDePaso,
		map[string]any{
			"punta": rangosDePunta, "dentro": rangosDePuntaDentro, "sifalta": siFaltaEnPunta,
			"trazo": deTrazo, "pincelada": dePintura,
			"cambia": CambiaDePunta, "mandan": MandanEnPunta, "canales": CanalesDeTrazo,
		},
		deAyudas, deVista, figuras, deMuestra,
	}
	for n, l := range rangos {
		esquema.Pasos[n] = tipo{l, con(Paso{Tipo: n}.opcionales(), nil)}
	}
	for n, l := range rangosMascara {
		esquema.Mascaras[n] = tipo{l, opcionalesDeMascaraDe(n)}
	}
	for n, l := range rangosDeEfecto {
		esquema.Efectos[n] = tipo{l, con(opcionalesDeEfecto[n], nil)}
	}
	for _, familia := range []map[string]tipo{esquema.Pasos, esquema.Mascaras, esquema.Efectos} {
		for n, x := range familia {
			if x.Opcionales == nil {
				x.Opcionales = limites{}
				familia[n] = x
			}
		}
	}
	nuevo, err := json.MarshalIndent(esquema, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	const donde = "testdata/esquema.json"
	if os.Getenv("ACTUALIZAR_ESQUEMA") != "" {
		if err := os.WriteFile(donde, append(nuevo, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	viejo, err := os.ReadFile(donde)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.TrimSpace(viejo), nuevo) {
		t.Error("el contrato ha cambiado, y el navegador no lo sabe")
	}
}

func TestTopeDePuntosDelPincel(t *testing.T) {
	r := Receta{Version: 1}
	for range 2 {
		r.Pasos = append(r.Pasos, Paso{Tipo: PasoInvertir, Mascara: &Mascara{
			Tipo: MascaraPincel, Trazos: []Trazo{{Radio: 0.1, Puntos: make([]float64, MaxPuntosPincel)}},
		}})
	}
	if err := r.Valida(); err != nil {
		t.Errorf("justo el máximo: %v", err)
	}
	r.Pasos = append(r.Pasos, r.Pasos[0])
	if r.Valida() == nil {
		t.Error("el tope es de la receta entera, y se ha pasado")
	}
}

// Clonar da una copia de verdad: pintar en una no pinta en la otra.
func TestClonarNoComparte(t *testing.T) {
	a := Receta{Version: 1, Pasos: []Paso{{Tipo: PasoCurvas, Params: map[string]float64{"canal": 0}, Puntos: []float64{0, 0, 1, 1}, Mascara: &Mascara{
		Tipo: MascaraPincel, Trazos: []Trazo{{Radio: 0.1, Puntos: []float64{0.5, 0.5}}},
	}}}}
	b := a.Clonar()
	b.Pasos[0].Puntos[1], b.Pasos[0].Mascara.Trazos[0].Puntos[0], b.Pasos[0].Params["canal"] = 0.9, 0.9, 1
	if a.Pasos[0].Puntos[1] != 0 || a.Pasos[0].Mascara.Trazos[0].Puntos[0] != 0.5 || a.Pasos[0].Params["canal"] != 0 {
		t.Errorf("cambiar la copia ha cambiado el original: %+v", a)
	}
}
