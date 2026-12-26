/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * AnadirAGrupo — meter en un grupo a las personas marcadas en el directorio.
 *
 * Solo grupos normales: la membresía de uno dinámico la calcula su regla y Sytue ID no
 * deja tocarla a mano. Cada persona es una petición, así que se dice a quién no se
 * añadió, y cuántas quedan dentro se cuenta volviendo a leer el grupo.
 */
import { useEffect, useState } from 'preact/hooks';
import { Button, FieldGroup, InlineHelp, Modal, Select } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import type { AdminGroup } from '../lib/types.js';
import { anadirAlGrupo, type ResultadoDeAlta } from '../lib/miembros.js';
import { pedirJson, useCarga } from '../lib/useCarga.js';
import { EstadoDeCarga, FallosPorPersona } from './EstadoDeCarga.js';

export default function AnadirAGrupo({
  personas,
  locale,
  onCerrar,
}: {
  /** Las marcadas, con el nombre que se ve en la lista. */
  personas: readonly { id: string; nombre: string }[];
  locale: Locale;
  /** `hecho`: se ha añadido a alguien y la selección ya no hace falta. */
  onCerrar: (hecho: boolean) => void;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const [carga, cargar] = useCarga(() => pedirJson<{ groups?: AdminGroup[] }>('/api/admin/groups'));
  const [grupo, setGrupo] = useState('');
  const [trabajando, setTrabajando] = useState(false);
  const [resultado, setResultado] = useState<ResultadoDeAlta | null>(null);

  useEffect(() => {
    void cargar();
    // Una vez, al abrir.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const grupos = carga.estado === 'ok' ? (carga.datos.groups ?? []).filter((g) => !g.dynamic) : [];
  const nombreGrupo = grupos.find((g) => g.id === grupo)?.name ?? '';

  async function anadir() {
    if (!grupo || trabajando) return;
    setTrabajando(true);
    setResultado(await anadirAlGrupo(grupo, personas));
    setTrabajando(false);
  }

  return (
    <Modal
      open
      onClose={() => {
        if (!trabajando) onCerrar(resultado?.fallos.length === 0);
      }}
      title={th('herr.grupo.abrir')}
      size="sm"
      footer={
        resultado ? (
          <Button variant="primary" onClick={() => onCerrar(resultado.fallos.length === 0)}>
            {t('common.close')}
          </Button>
        ) : (
          <>
            <Button variant="ghost" disabled={trabajando} onClick={() => onCerrar(false)}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="primary"
              loading={trabajando}
              disabled={!grupo}
              onClick={() => void anadir()}
            >
              {t('tenants.member.submit')}
            </Button>
          </>
        )
      }
    >
      <div class="flex flex-col gap-3">
        {resultado ? (
          <ResultadoDeMiembros
            resultado={resultado}
            total={personas.length}
            grupo={nombreGrupo}
            locale={locale}
          />
        ) : carga.estado === 'ok' ? (
          grupos.length === 0 ? (
            <p class="text-text-muted text-sm">{th('herr.grupo.ninguno')}</p>
          ) : (
            <FieldGroup
              label={th('herr.grupo.cual', { count: personas.length })}
              htmlFor="lote-grupo"
              help={th('herr.grupo.sinDinamicos')}
            >
              <Select
                id="lote-grupo"
                value={grupo}
                disabled={trabajando}
                onChange={(e) => setGrupo(e.currentTarget.value)}
              >
                <option value="">{th('herr.elige')}</option>
                {grupos.map((g) => (
                  <option key={g.id} value={g.id}>
                    {g.name}
                  </option>
                ))}
              </Select>
            </FieldGroup>
          )
        ) : (
          <EstadoDeCarga carga={carga} locale={locale} onReintentar={() => void cargar()} />
        )}
      </div>
    </Modal>
  );
}

/** Cuántas están en el grupo ahora, según Sytue ID, y a quién no se pudo añadir. */
export function ResultadoDeMiembros({
  resultado,
  total,
  grupo,
  locale,
}: {
  resultado: ResultadoDeAlta;
  total: number;
  grupo: string;
  locale: Locale;
}) {
  const th = useTHerramientas(locale);
  return (
    <>
      {resultado.dentro === null ? (
        <InlineHelp tone="warning">{th('herr.sinComprobar')}</InlineHelp>
      ) : (
        <InlineHelp tone={resultado.dentro === total ? 'success' : 'warning'}>
          {th('herr.grupo.dentro', { group: grupo, count: resultado.dentro, total })}
        </InlineHelp>
      )}
      <FallosPorPersona fallos={resultado.fallos} locale={locale} />
    </>
  );
}
