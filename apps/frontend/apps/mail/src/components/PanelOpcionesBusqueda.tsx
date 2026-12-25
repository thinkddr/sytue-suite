/**
 * PanelOpcionesBusqueda — «Opciones de búsqueda», junto al buscador de la lista.
 *
 * El servicio entiende `from:`, `to:`, `subject:`, `has:attachment`, `is:unread`,
 * `after:` y `before:`, pero solo lo decía un `title` en inglés técnico, que no llega ni
 * a la pantalla táctil ni al lector de pantalla. Este panel pregunta en lenguaje llano
 * (De, Para, Asunto, Contiene, Desde, Hasta, Con adjuntos, Sin leer, Destacados), escribe la
 * consulta con `componerConsulta` y lanza la búsqueda. Al abrirse con una consulta ya
 * escrita la desmonta en campos (`desmontarConsulta`), así que se puede afinar lo que
 * ya se buscaba sin volver a teclearlo. Es `panelOpcionesBusqueda` de Fyne
 * (apps/fyne/apps/mail/consulta.go).
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Checkbox, FieldGroup, Icon, Input, Popover } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { alternarGuardada, type Busquedas } from '../client/enElDispositivo.js';
import { Glyph } from './glyphs.js';
import {
  OPCIONES_BUSQUEDA_VACIAS,
  componerConsulta,
  desmontarConsulta,
  type OpcionesBusqueda,
} from './utils.js';

interface Props {
  /** Idioma ya negociado en el servidor; llega por props desde la isla raíz. */
  locale: Locale;
  /** Lo escrito ahora en el buscador: el panel se abre con ello desmontado. */
  query: string;
  /** Escribe la consulta compuesta en el buscador, que es quien busca. */
  onBuscar: (consulta: string) => void;
  /** Lo buscado hace poco y lo guardado, en este dispositivo. */
  busquedas?: Busquedas | undefined;
  onBusquedas?: ((busquedas: Busquedas) => void) | undefined;
  /** El nombre que lleva en el lateral cada guardada que lo tiene. */
  nombres?: Readonly<Record<string, string>> | undefined;
}

const SIN_NOMBRES: Readonly<Record<string, string>> = {};

export function PanelOpcionesBusqueda({
  locale,
  query,
  onBuscar,
  busquedas,
  onBusquedas,
  nombres = SIN_NOMBRES,
}: Props): JSX.Element {
  const t = useT(locale);
  return (
    <Popover
      label={t('list.searchOptions')}
      align="end"
      trigger={(props) => (
        <Button
          type="button"
          variant="ghost"
          size="sm"
          iconOnly
          aria-label={t('list.searchOptions')}
          title={t('list.searchOptions')}
          leadingIcon={<Glyph name="filter" size={16} />}
          {...props}
        />
      )}
    >
      {(cerrar) => {
        const buscar = (q: string): void => {
          onBuscar(q);
          cerrar();
        };
        return (
          <div class="flex w-72 max-w-full flex-col gap-4">
            {busquedas && onBusquedas ? (
              <BusquedasDeAntes
                locale={locale}
                query={query}
                onBuscar={buscar}
                busquedas={busquedas}
                onBusquedas={onBusquedas}
                nombres={nombres}
              />
            ) : null}
            <Formulario locale={locale} query={query} onBuscar={buscar} />
          </div>
        );
      }}
    </Popover>
  );
}

/**
 * Lo guardado y lo reciente, para repetirlo de una pulsación. La de ahora se guarda desde
 * aquí; para cambiar una guardada se busca, se afina abajo y se guarda otra vez.
 */
function BusquedasDeAntes({
  locale,
  query,
  onBuscar,
  busquedas,
  onBusquedas,
  nombres,
}: Required<Pick<Props, 'locale' | 'query' | 'onBuscar'>> & {
  busquedas: Busquedas;
  nombres: Readonly<Record<string, string>>;
  onBusquedas: (busquedas: Busquedas) => void;
}): JSX.Element | null {
  const t = useT(locale);
  const actual = query.trim();
  const guardable = actual !== '' && !busquedas.guardadas.includes(actual);
  const { recientes, guardadas } = busquedas;
  if (!guardable && recientes.length === 0 && guardadas.length === 0) return null;
  const grupos = [
    {
      titulo: t('list.savedSearches'),
      lista: guardadas,
      quitar: (q: string) => alternarGuardada(busquedas, q),
    },
    {
      titulo: t('list.recentSearches'),
      lista: recientes,
      quitar: (q: string) => ({ ...busquedas, recientes: recientes.filter((r) => r !== q) }),
    },
  ].filter((g) => g.lista.length > 0);
  return (
    <div class="border-border-subtle flex flex-col gap-3 border-b pb-3">
      {guardable ? (
        <Button
          type="button"
          variant="secondary"
          size="sm"
          class="max-w-full self-start"
          leadingIcon={<Icon name="plus" size={14} />}
          onClick={() => onBusquedas(alternarGuardada(busquedas, actual))}
        >
          <span class="truncate">{t('list.saveSearch', { query: actual })}</span>
        </Button>
      ) : null}
      {grupos.map((g) => (
        <section key={g.titulo} aria-label={g.titulo}>
          <h3 class="text-text-subtle mb-1 text-xs font-semibold">{g.titulo}</h3>
          <ul class="flex max-h-40 flex-col overflow-y-auto">
            {g.lista.map((q) => (
              <li key={q} class="flex items-center gap-1">
                <button
                  type="button"
                  title={q}
                  onClick={() => onBuscar(q)}
                  class="text-text hover:bg-bg-subtle sytue-focus-ring rounded-control min-w-0 flex-1 truncate px-2 py-1 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
                >
                  {nombres[q] ?? q}
                </button>
                <Button
                  type="button"
                  variant="ghost"
                  size="xs"
                  iconOnly
                  class="shrink-0"
                  aria-label={t('list.removeSearch', { query: nombres[q] ?? q })}
                  leadingIcon={<Icon name="close" size={14} />}
                  onClick={() => onBusquedas(g.quitar(q))}
                />
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}

/** Los campos de texto, en el orden en que se leen. */
const CAMPOS_TEXTO = [
  ['de', 'list.searchFrom'],
  ['para', 'list.searchTo'],
  ['asunto', 'list.searchSubject'],
  ['contiene', 'list.searchWords'],
] as const;

/**
 * El formulario vive solo mientras el panel está abierto: cada apertura vuelve a
 * desmontar la consulta de ese momento en vez de enseñar lo que quedó la vez anterior.
 */
function Formulario({
  locale,
  query,
  onBuscar,
}: Pick<Props, 'locale' | 'query' | 'onBuscar'>): JSX.Element {
  const t = useT(locale);
  const [o, setO] = useState<OpcionesBusqueda>(() => desmontarConsulta(query));
  const poner = <K extends keyof OpcionesBusqueda>(k: K, v: OpcionesBusqueda[K]): void =>
    setO((prev) => ({ ...prev, [k]: v }));
  return (
    <form
      class="flex flex-col gap-3"
      onSubmit={(e: Event) => {
        e.preventDefault();
        onBuscar(componerConsulta(o));
      }}
    >
      {CAMPOS_TEXTO.map(([k, clave]) => (
        <FieldGroup key={k} label={t(clave)} htmlFor={`busqueda-${k}`}>
          <Input
            id={`busqueda-${k}`}
            type="text"
            autocomplete="off"
            value={o[k]}
            onInput={(e) => poner(k, e.currentTarget.value)}
          />
        </FieldGroup>
      ))}
      <div class="grid grid-cols-2 gap-2">
        <FieldGroup label={t('list.searchSince')} htmlFor="busqueda-desde" class="min-w-0">
          <Input
            id="busqueda-desde"
            type="date"
            value={o.desde}
            max={o.hasta || undefined}
            onInput={(e) => poner('desde', e.currentTarget.value)}
          />
        </FieldGroup>
        <FieldGroup label={t('list.searchUntil')} htmlFor="busqueda-hasta" class="min-w-0">
          <Input
            id="busqueda-hasta"
            type="date"
            value={o.hasta}
            min={o.desde || undefined}
            onInput={(e) => poner('hasta', e.currentTarget.value)}
          />
        </FieldGroup>
      </div>
      <div class="flex flex-col gap-2">
        <Checkbox
          label={t('filter.attachments')}
          checked={o.conAdjuntos}
          onChange={(e) => poner('conAdjuntos', e.currentTarget.checked)}
        />
        <Checkbox
          label={t('filter.unread')}
          checked={o.sinLeer}
          onChange={(e) => poner('sinLeer', e.currentTarget.checked)}
        />
        <Checkbox
          label={t('filter.starred')}
          checked={o.destacados}
          onChange={(e) => poner('destacados', e.currentTarget.checked)}
        />
      </div>
      <div class="flex justify-end gap-2">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={() => setO(OPCIONES_BUSQUEDA_VACIAS)}
        >
          {t('list.searchReset')}
        </Button>
        <Button type="submit" variant="primary" size="sm">
          {t('list.searchApply')}
        </Button>
      </div>
    </form>
  );
}
