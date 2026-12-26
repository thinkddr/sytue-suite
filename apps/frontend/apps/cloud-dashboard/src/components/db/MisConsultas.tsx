/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las consultas guardadas y las últimas ejecutadas, para volver a traerlas al editor.
 *
 * Se leen al abrir y no al cargar la página: viven en este navegador (lib/consultas.ts) y el
 * servidor no las conoce. Elegir una la escribe en el editor; no la ejecuta.
 */
import { useState } from 'preact/hooks';
import { Button, EmptyState, FieldGroup, InlineHelp, Input, Modal } from '@sytue/ui';
import type { T } from '../../i18n/index.js';
import {
  guardarConsulta,
  leerGuardadas,
  leerHistorial,
  llevaSecreto,
  quitarGuardada,
  vaciar,
  type Dueno,
} from '../../lib/consultas.js';

export default function MisConsultas({
  de,
  sql,
  t,
  onElegir,
  onClose,
}: {
  de: Dueno;
  /** Lo que hay ahora en el editor: es lo que se guarda. */
  sql: string;
  t: T;
  onElegir: (sql: string) => void;
  onClose: () => void;
}) {
  const [guardadas, setGuardadas] = useState(() => leerGuardadas(de));
  const [historial, setHistorial] = useState(() => leerHistorial(de));
  const [nombre, setNombre] = useState('');
  const [error, setError] = useState<string | undefined>(undefined);
  const [vaciando, setVaciando] = useState(false);

  function guardar(e: Event) {
    e.preventDefault();
    if (!nombre.trim()) return;
    const lista = guardarConsulta(de, { nombre, sql });
    if (!lista) {
      setError(t(llevaSecreto(sql) ? 'db.saved.secret' : 'db.saved.fail'));
      return;
    }
    setError(undefined);
    setGuardadas(lista);
    setNombre('');
  }

  const fila = (clave: string, titulo: string | null, consulta: string) => (
    <li
      key={clave}
      class="border-border flex flex-wrap items-center gap-2 border-b py-2 last:border-0"
    >
      <div class="min-w-0 flex-1">
        {titulo ? <p class="text-text truncate font-medium">{titulo}</p> : null}
        <p class="text-text-muted truncate font-mono text-sm" title={consulta}>
          {consulta}
        </p>
      </div>
      <Button
        variant="secondary"
        size="sm"
        aria-label={t('runtime.probe.usePath', { path: titulo ?? consulta })}
        onClick={() => onElegir(consulta)}
      >
        {t('runtime.probe.use')}
      </Button>
      {titulo ? (
        <Button
          variant="danger-ghost"
          size="sm"
          aria-label={t('env.deleteVar', { key: titulo })}
          onClick={() => setGuardadas(quitarGuardada(de, titulo))}
        >
          {t('common.delete')}
        </Button>
      ) : null}
    </li>
  );

  return (
    <Modal
      open
      onClose={onClose}
      title={t('db.saved.title')}
      footer={
        <>
          {guardadas.length + historial.length === 0 ? null : vaciando ? (
            <Button
              variant="danger"
              onClick={() => {
                vaciar(de);
                setGuardadas([]);
                setHistorial([]);
                setVaciando(false);
              }}
            >
              {t('db.saved.clear.confirm')}
            </Button>
          ) : (
            <Button variant="danger-ghost" onClick={() => setVaciando(true)}>
              {t('db.saved.clear')}
            </Button>
          )}
          <Button variant="ghost" onClick={onClose}>
            {t('common.close')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4">
        <InlineHelp>{t('db.saved.privacy')}</InlineHelp>
        <form class="flex flex-wrap items-end gap-2" onSubmit={guardar}>
          <FieldGroup
            label={t('db.saved.name')}
            htmlFor="consulta-nombre"
            class="min-w-0 flex-1 max-sm:basis-full"
            {...(error ? { error } : {})}
          >
            <Input
              id="consulta-nombre"
              value={nombre}
              maxLength={80}
              invalid={Boolean(error)}
              onInput={(e) => setNombre(e.currentTarget.value)}
            />
          </FieldGroup>
          <Button type="submit" variant="primary" disabled={!nombre.trim() || !sql.trim()}>
            {t('common.save')}
          </Button>
        </form>
        {guardadas.length + historial.length === 0 ? (
          <EmptyState compact title={t('db.saved.empty')} />
        ) : null}
        {guardadas.length > 0 ? (
          <section>
            <h3 class="text-text text-sm font-semibold">{t('db.saved.list')}</h3>
            <ul>{guardadas.map((g) => fila(`g:${g.nombre}`, g.nombre, g.sql))}</ul>
          </section>
        ) : null}
        {historial.length > 0 ? (
          <section>
            <h3 class="text-text text-sm font-semibold">{t('db.saved.recent')}</h3>
            <ul>{historial.map((q) => fila(`h:${q}`, null, q))}</ul>
          </section>
        ) : null}
      </div>
    </Modal>
  );
}
