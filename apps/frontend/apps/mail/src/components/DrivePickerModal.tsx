/**
 * DrivePickerModal — selector de fichero de Sytue Drive para «Adjuntar desde
 * Drive» del compositor (intent cross-app attach-drive-to-mail), montado
 * sobre SelectorDeFicheros de @sytue/shell.
 *
 * Con el Drive en la bóveda (`boveda`), lista el Drive de la bóveda descifrando aquí y
 * el fichero elegido se adjunta como COPIA: un enlace al Drive del servidor no lleva a
 * nada con el Drive en la bóveda.
 */
import { SelectorDeFicheros, type PaginaDeFicheros, type PickerItem } from '@sytue/shell';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';

interface Props {
  /** Idioma ya negociado en el servidor; llega por props desde la isla raíz. */
  locale: Locale;
  onClose: () => void;
  /** Adjunta el fichero elegido como referencia (nombre + enlace público). */
  onPick: (name: string, link: string) => void;
  /** El Drive de la bóveda: cómo se lista y qué se hace con el fichero elegido. */
  boveda?:
    | {
        listar: (path: string, cursor?: string) => Promise<PaginaDeFicheros>;
        adjuntar: (item: PickerItem) => Promise<void>;
      }
    | undefined;
}

export function DrivePickerModal({ locale, onClose, onPick, boveda }: Props) {
  const t = useT(locale);

  return (
    <SelectorDeFicheros
      locale={locale}
      onClose={onClose}
      listar={boveda?.listar}
      onPick={(item: PickerItem) => {
        if (boveda) return boveda.adjuntar(item);
        if (!item.link) return;
        onPick(item.name, item.link);
      }}
      textos={{
        pickTitle: t('drive.title'),
        cancel: t('common.cancel'),
        path: t('drive.breadcrumb'),
        myDrive: t('drive.myDrive'),
        loading: t('drive.loadingFiles'),
        loadMore: t('common.loadMore'),
        emptyFolder: t('drive.emptyFolder'),
        byReference: boveda ? t('drive.footerVault') : t('drive.footer'),
        loadFailed: t('drive.errorTitle'),
        loadMoreFailed: t('drive.loadMoreFailed'),
        retry: t('common.retry'),
        sessionExpired: t('drive.sessionExpiredTitle'),
        sessionExpiredHelp: t('drive.sessionExpiredDescription'),
        signInAgain: t('drive.signInAgain'),
        checkConnection: t('drive.errorDescription'),
      }}
    />
  );
}
