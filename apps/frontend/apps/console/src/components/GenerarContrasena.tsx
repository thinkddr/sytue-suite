/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * GenerarContrasena — una contraseña de verdad al dar de alta o restablecer.
 *
 * Quien administra escribía «Bienvenida2026» y la usaba para todos. La genera el
 * navegador con el mismo generador que Mi cuenta y con la política de la organización;
 * se enseña para copiarla, porque hay que dársela a la persona y no se vuelve a ver.
 */
import { useState } from 'preact/hooks';
import { Button, CopyField } from '@sytue/ui';
import { sugerirContrasena } from '@sytue/config/contrasena-segura';
import type { Locale } from '@sytue/i18n';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import { pedirJson } from '../lib/useCarga.js';

export default function GenerarContrasena({
  valor,
  locale,
  onGenerada,
}: {
  /** Lo que hay en el campo: si se cambia a mano, la generada deja de enseñarse. */
  valor: string;
  locale: Locale;
  onGenerada: (contrasena: string) => void;
}) {
  const th = useTHerramientas(locale);
  const [generada, setGenerada] = useState('');
  const [generando, setGenerando] = useState(false);

  async function generar() {
    setGenerando(true);
    // Sin poder leer la política (solo la ve administración) sale la de por defecto,
    // de 23 caracteres; si la organización pidiera más, Sytue ID lo dice al guardar.
    const politica = await pedirJson<{ min_length: number }>(
      '/api/admin/org/password-policy',
    ).catch(() => null);
    const nueva = sugerirContrasena(politica);
    setGenerada(nueva);
    onGenerada(nueva);
    setGenerando(false);
  }

  return (
    <div class="flex flex-col gap-2">
      <Button
        size="sm"
        variant="secondary"
        class="self-start"
        loading={generando}
        onClick={() => void generar()}
      >
        {th('herr.contrasena.generar')}
      </Button>
      {generada && generada === valor ? (
        <>
          <CopyField label={th('herr.contrasena.generada')} value={generada} labelWidth="stacked" />
          <p class="text-text-muted text-sm">{th('herr.contrasena.copiala')}</p>
        </>
      ) : null}
    </div>
  );
}
