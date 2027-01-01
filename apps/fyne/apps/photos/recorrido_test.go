// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada modal que se abre (ver `ui/recorrido`).
func TestRecorridoConSesion(t *testing.T) {
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		capturarEscenasTiendaPhotos(t, dir)
		return
	}
	a, w := appDePrueba(t, &servicioFalso{fotos: fotosDelServicio(30), porPagina: 10})
	a.v.Teca.Pedir = pedirEscena
	a.Arrancar()
	if len(a.g.fotos) == 0 {
		t.Fatal("la galería debe estar cargada antes de girar")
	}
	montaje.ComprobarRotacion(t, w, "photos/galeria", iconos.Photos, true, func() {
		recorrido.PrepararCaptura(w, a.v.Teca.Esperar, a.pintar)
		if a.v.Teca.Pintada(a.g.fotos[0].ID) == nil {
			t.Fatal("la primera miniatura debe estar decodificada antes de retratar")
		}
	})
	recorrido.Comprobar(t, w, 400)
}

func fotosDeTienda() []api.Photo {
	nombres := []string{
		"Costa_Amalfi.jpg", "Lago_Dolomitas.jpg", "Barcelona_Atardecer.jpg", "Bosque_Otono.jpg",
		"Cafe_Manana.jpg", "Lisboa_Tranvia.jpg", "Pirineos_Noche.jpg", "Estudio_Luz.jpg",
		"Vinedos_Rioja.jpg", "Acantilados_Galicia.jpg", "Ceramica_Taller.jpg", "Equipo_Estudio.jpg",
	}
	base := time.Date(2026, 9, 24, 18, 30, 0, 0, time.UTC)
	out := make([]api.Photo, len(nombres))
	for i, nom := range nombres {
		t := base.Add(-time.Duration(i*19) * time.Hour)
		out[i] = api.Photo{
			ID:            fmt.Sprintf("muestra-%02d", i+1),
			Name:          nom,
			ContentType:   "image/jpeg",
			Width:         1200,
			Height:        900,
			SizeBytes:     int64(2400000 + i*180000),
			TakenAt:       t,
			TakenFromEXIF: true,
			Favorite:      i == 0 || i == 1 || i == 5 || i == 6 || i == 9,
		}
	}
	return out
}

func capturarEscenasTiendaPhotos(t *testing.T, dir string) {
	t.Helper()
	fotos := fotosDeTienda()
	a, w := appDePrueba(t, &servicioFalso{fotos: fotos, porPagina: 50})
	a.v.Teca.Pedir = pedirEscena
	recorrido.AMedida(w)
	a.Arrancar()
	recorrido.PrepararCaptura(w, a.v.Teca.Esperar, a.pintar)
	recorrido.GuardarEscena(t, w, dir, "901-galeria")

	a.abrirEnGaleria(fotos[0].ID)
	recorrido.PrepararCaptura(w, a.v.Teca.Esperar, a.pintar)
	recorrido.GuardarEscena(t, w, dir, "902-visor")
	a.cerrarVisor()

	a.abrirEditorCon(fotos[1], "", nil)
	recorrido.PrepararCaptura(w, a.v.Teca.Esperar, a.pintar)
	recorrido.GuardarEscena(t, w, dir, "903-editor")
	a.cerrarEditor()

	v := a.v
	v.Ventana, v.Estado = w.Canvas().Size().Width, Exito
	albumes := PantallaAlbumes(v, Albumes{Lista: []api.Album{
		{ID: "costa", Title: "Costa Mediterránea", CoverAssetID: fotos[0].ID, Count: 24},
		{ID: "alpes", Title: "Dolomitas y Alpes", CoverAssetID: fotos[1].ID, Count: 18},
		{ID: "lisboa", Title: "Escapada a Lisboa", CoverAssetID: fotos[5].ID, Count: 31},
		{ID: "estudio", Title: "Estudio y arquitectura", CoverAssetID: fotos[2].ID, Count: 15},
	}})
	w.SetContent(albumes)
	recorrido.PrepararCaptura(w, v.Teca.Esperar, albumes.Refresh)
	recorrido.GuardarEscena(t, w, dir, "904-albumes")
	guardarEn(t, dir, "albumes-portadas", w.Canvas().Capture())
}

func fotoMuestraReal(id string) ([]byte, bool) {
	if !escenasPlay {
		return nil, false
	}
	var idx int
	if _, err := fmt.Sscanf(id, "muestra-%d", &idx); err == nil && idx >= 1 && idx <= 12 {
		if b, err := os.ReadFile(filepath.Join("testdata", "muestras", fmt.Sprintf("%02d.jpg", idx))); err == nil {
			return b, true
		}
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	n := int(h.Sum32()%12) + 1
	if b, err := os.ReadFile(filepath.Join("testdata", "muestras", fmt.Sprintf("%02d.jpg", n))); err == nil {
		return b, true
	}
	return nil, false
}

func pedirEscena(_ context.Context, id, _ string) ([]byte, error) {
	if b, ok := fotoMuestraReal(id); ok {
		return b, nil
	}
	if !escenasPlay && os.Getenv("SYTUE_ROTACION_CAPTURAS") == "" && os.Getenv("SYTUE_DISPOSITIVOS_CAPTURAS") == "" {
		return pngDe(escena(id, 64, 48)), nil
	}
	return pngDe(escena(id, 512, 384)), nil
}

// escenasPlay: con SYTUE_CAPTURAS_PLAY las miniaturas son paisajes pintados en vez de
// «JPEG», que el visor no sabe enseñar: una galería de cuadros grises no es una captura.
var escenasPlay = os.Getenv("SYTUE_CAPTURAS_PLAY") != ""

// escena es un paisaje sencillo —cielo en degradado, sol y dos lomas— con el tono sacado
// de la ruta, para que cada foto sea distinta y la misma foto salga siempre igual.
func escena(ruta string, ancho, alto int) image.Image {
	h := fnv.New32a()
	_, _ = h.Write([]byte(ruta))
	n := h.Sum32()
	tono := float64(n%360) / 360
	m := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	solX, solY := float64(ancho)*(0.2+float64(n%60)/100), float64(alto)*0.3
	for y := range alto {
		for x := range ancho {
			fy := float64(y) / float64(alto)
			c := hsl(tono, 0.55, 0.78-0.25*fy)
			if math.Hypot(float64(x)-solX, float64(y)-solY) < float64(alto)/10 {
				c = color.RGBA{255, 244, 214, 255}
			}
			lejos := 0.62 + 0.06*math.Sin(float64(x)/float64(ancho)*5+float64(n%7))
			cerca := 0.78 + 0.05*math.Sin(float64(x)/float64(ancho)*3+float64(n%11))
			switch {
			case fy > cerca:
				c = hsl(math.Mod(tono+0.3, 1), 0.45, 0.30)
			case fy > lejos:
				c = hsl(math.Mod(tono+0.35, 1), 0.35, 0.45)
			}
			m.Set(x, y, c)
		}
	}
	return m
}

func hsl(h, s, l float64) color.RGBA {
	f := func(n float64) uint8 {
		k := math.Mod(n+h*12, 12)
		a := s * math.Min(l, 1-l)
		return uint8(255 * (l - a*math.Max(-1, math.Min(math.Min(k-3, 9-k), 1))))
	}
	return color.RGBA{f(0), f(8), f(4), 255}
}
