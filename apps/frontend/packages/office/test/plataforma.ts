/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las pruebas dan lo mismo en un Mac que en el CI. Los atajos se deciden al cargar el
 * módulo (`esMac()`), con el `navigator` de Bun, que dice en qué máquina corre: en un Mac no
 * hay Ctrl+H, y las del modo lectura salían rojas solo ahí.
 */
Object.defineProperty(navigator, 'platform', { configurable: true, value: 'Linux x86_64' });
