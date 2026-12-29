import type { ServerProfile } from '../models/serverProfile';
import { useLanguage } from '../i18n';

export type View = 'system' | 'shares' | 'users' | 'groups' | 'serverSettings' | 'appSettings';

type Props = {
  view: View;
  onViewChange: (view: View) => void;
  selectedProfile: ServerProfile | null;
  selectedConnected: boolean;
  tabsDisabled: boolean;
  onConnect: () => void;
  onDisconnect: () => void;
};

export default function PageHeader({
  view,
  onViewChange,
  selectedProfile,
  selectedConnected,
  tabsDisabled,
  onConnect,
  onDisconnect,
}: Props) {
  const { t } = useLanguage();

  const info = {
    shares: { title: t('app.shares'), subtitle: t('app.sharesSubtitle') },
    users: { title: t('app.users'), subtitle: t('app.usersSubtitle') },
    groups: { title: t('app.groups'), subtitle: t('app.groupsSubtitle') },
    system: { title: t('app.systemStatus'), subtitle: t('app.systemStatusSubtitle') },
    serverSettings: { title: t('app.serverSettings'), subtitle: t('app.serverSettingsSubtitle') },
    appSettings: { title: t('app.settingsTitle'), subtitle: t('app.settingsSubtitle') },
  }[view];

  return (
    <>
      <div className="page-heading">
        <div>
          <h1>{info.title}</h1>
          <p className="page-subtitle">{info.subtitle}</p>
        </div>
        {selectedProfile &&
          (selectedConnected ? (
            <button className="secondary-button" type="button" onClick={onDisconnect}>
              {t('app.disconnectConfirm')}
            </button>
          ) : (
            <button className="primary-button" type="button" onClick={onConnect}>
              {t('app.connectButton')}
            </button>
          ))}
      </div>
      <div className="view-tabs" role="tablist" aria-label={t('app.tabsLabel')}>
        <button
          role="tab"
          type="button"
          aria-selected={view === 'system'}
          className={view === 'system' ? 'is-active' : ''}
          disabled={!selectedConnected}
          onClick={() => onViewChange('system')}
        >
          {t('app.systemStatus')}
        </button>
        <button
          role="tab"
          type="button"
          aria-selected={view === 'shares'}
          className={view === 'shares' ? 'is-active' : ''}
          disabled={tabsDisabled}
          onClick={() => onViewChange('shares')}
        >
          {t('app.shares')}
        </button>
        <button
          role="tab"
          type="button"
          aria-selected={view === 'users'}
          className={view === 'users' ? 'is-active' : ''}
          disabled={tabsDisabled}
          onClick={() => onViewChange('users')}
        >
          {t('app.users')}
        </button>
        <button
          role="tab"
          type="button"
          aria-selected={view === 'groups'}
          className={view === 'groups' ? 'is-active' : ''}
          disabled={tabsDisabled}
          onClick={() => onViewChange('groups')}
        >
          {t('app.groups')}
        </button>
        <button
          role="tab"
          type="button"
          aria-selected={view === 'serverSettings'}
          className={view === 'serverSettings' ? 'is-active' : ''}
          disabled={tabsDisabled}
          onClick={() => onViewChange('serverSettings')}
        >
          {t('app.serverSettings')}
        </button>
      </div>
    </>
  );
}