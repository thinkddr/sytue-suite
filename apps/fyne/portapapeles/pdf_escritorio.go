// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !ios && !js && !wasm

package portapapeles

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.design/x/clipboard"
)

// maxPDFPortapapeles es el tope de tamaño al leer un PDF copiado (coincide con el del motor).
var maxPDFPortapapeles int64 = 100 << 20

// cabeceraPDFMax es cuántos bytes del principio se miran buscando `%PDF-` (ISO 32000-1 §7.5.2).
const cabeceraPDFMax = 1024

// formatosPDF son los nombres de formato con los que cada escritorio publica un PDF en crudo.
func formatosPDF() []clipboard.Format {
	if runtime.GOOS == "windows" {
		return []clipboard.Format{
			clipboard.Register("Portable Document Format"),
			clipboard.Register("application/pdf"),
		}
	}
	// En macOS golang.design/x/clipboard traduce "application/pdf" a "com.adobe.pdf";
	// en Linux (X11/Wayland) el átomo o tipo MIME es "application/pdf".
	return []clipboard.Format{clipboard.Register("application/pdf")}
}

// PDF devuelve el PDF copiado en el portapapeles —un fichero `.pdf` copiado desde el gestor
// de ficheros o un flujo `application/pdf`— junto con su nombre si viene de un fichero; o
// [ErrSinPDF] si lleva otra cosa. Si supera el tope, devuelve [ErrPDFGrande].
//
// NO se llama en el hilo de la interfaz (ver [Ficheros]).
func PDF(ctx context.Context) (nombre string, datos []byte, err error) {
	ctx, parar := context.WithTimeout(ctx, esperaFicheros)
	defer parar()
	for _, ruta := range Ficheros(ctx) {
		if !strings.EqualFold(filepath.Ext(ruta), ".pdf") {
			continue
		}
		b, rerr := leerPDFDeDisco(ruta)
		if rerr != nil {
			if errors.Is(rerr, ErrPDFGrande) {
				return "", nil, ErrPDFGrande
			}
			continue
		}
		return filepath.Base(ruta), b, nil
	}
	for _, f := range formatosPDF() {
		b, rerr := leer(ctx, f)
		if rerr != nil || len(b) == 0 {
			continue
		}
		if int64(len(b)) > maxPDFPortapapeles {
			if parecePDF(b) {
				return "", nil, ErrPDFGrande
			}
			continue
		}
		if parecePDF(b) {
			return "", b, nil
		}
	}
	return "", nil, ErrSinPDF
}

func parecePDF(datos []byte) bool {
	if len(datos) < 5 {
		return false
	}
	return bytes.Contains(datos[:min(len(datos), cabeceraPDFMax)], []byte("%PDF-"))
}

func leerPDFDeDisco(ruta string) ([]byte, error) {
	info, err := os.Stat(ruta)
	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrSinPDF
	}
	if info.Size() > maxPDFPortapapeles {
		return nil, ErrPDFGrande
	}
	f, err := os.Open(ruta) //nolint:gosec // G304: ruta local elegida por la persona al copiar el fichero
	if err != nil {
		return nil, ErrSinPDF
	}
	defer func() { _ = f.Close() }()
	datos, err := io.ReadAll(io.LimitReader(f, maxPDFPortapapeles+1))
	if err != nil {
		return nil, ErrSinPDF
	}
	if int64(len(datos)) > maxPDFPortapapeles {
		return nil, ErrPDFGrande
	}
	if !parecePDF(datos) {
		return nil, ErrSinPDF
	}
	return datos, nil
}
