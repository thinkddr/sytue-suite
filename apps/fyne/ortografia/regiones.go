// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build (linux && !android) || windows || (darwin && !ios)

package ortografia

// deOtraRegion son las regiones de los idiomas que no se llaman igual que la suya, primero la más
// propia.
var deOtraRegion = map[string][]string{
	"en": {"gb", "us"}, "sv": {"se"}, "da": {"dk"}, "el": {"gr"}, "cs": {"cz"}, "et": {"ee"},
	"sl": {"si"}, "nb": {"no"}, "nn": {"no"}, "ga": {"ie"}, "ca": {"es"}, "eu": {"es"}, "gl": {"es"},
	"uk": {"ua"}, "he": {"il"}, "sr": {"rs"}, "ar": {"eg"},
}
