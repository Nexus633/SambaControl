import { useLanguage } from "../i18n";
import type { Group, SambaUser } from "../sshApi";

export function allowedUsersFor(
  users: SambaUser[],
  groups: Group[],
  validUsers: string,
): SambaUser[] {
  if (!validUsers.trim()) return users;
  const knownUsers = new Set(users.map((user) => user.name));
  const allowed = new Set<string>();
  for (const entry of validUsers.trim().split(/[\s,]+/).filter(Boolean)) {
    if (
      entry.startsWith("@") ||
      entry.startsWith("%") ||
      entry.startsWith("+")
    ) {
      const group = groups.find(
        (candidate) => candidate.name === entry.slice(1),
      );
      if (group) for (const member of group.members) allowed.add(member);
    } else if (knownUsers.has(entry)) {
      allowed.add(entry);
    }
  }
  return users.filter((user) => allowed.has(user.name));
}

export function isNetworkDrive1219Error(error: unknown): boolean {
  const raw = error instanceof Error ? error.message : String(error ?? "");
  return (
    raw.includes("network-drive-error-1219") ||
    raw.includes("Fehler 1219") ||
    raw.includes("error 1219")
  );
}

type Props = {
  guestAvailable: boolean;
  useGuest: boolean;
  onUseGuestChange: (next: boolean) => void;
  username: string;
  onUsernameChange: (next: string) => void;
  password: string;
  onPasswordChange: (next: string) => void;
  savePassword: boolean;
  onSavePasswordChange: (next: boolean) => void;
  allowedUsers: SambaUser[];
  peersLoading: boolean;
  peersError: string;
  busy: boolean;
};

export default function NetworkDriveCredentials({
  guestAvailable,
  useGuest,
  onUseGuestChange,
  username,
  onUsernameChange,
  password,
  onPasswordChange,
  savePassword,
  onSavePasswordChange,
  allowedUsers,
  peersLoading,
  peersError,
  busy,
}: Props) {
  const { t } = useLanguage();

  return (
    <>
      {guestAvailable && (
        <label className="checkbox-field">
          <input
            type="checkbox"
            checked={useGuest}
            disabled={busy}
            onChange={(event) => onUseGuestChange(event.target.checked)}
          />
          <span>{t("app.networkDriveGuest")}</span>
        </label>
      )}
      {useGuest ? (
        <p className="form-note">{t("app.networkDriveGuestHint")}</p>
      ) : (
        <>
          <label className="form-field">
            <span>{t("app.networkDriveUser")}</span>
            {peersLoading ? (
              <select value={username} disabled>
                <option value="">{t("app.loading")}</option>
              </select>
            ) : peersError ? (
              <input
                value={username}
                autoComplete="off"
                disabled={busy}
                onChange={(event) => onUsernameChange(event.target.value)}
              />
            ) : (
              <select
                value={username}
                disabled={busy}
                onChange={(event) => onUsernameChange(event.target.value)}
              >
                <option value="">{t("app.networkDriveSelectUser")}</option>
                {allowedUsers.map((user) => (
                  <option key={user.name} value={user.name}>
                    {user.name}
                  </option>
                ))}
              </select>
            )}
          </label>
          {peersError && (
            <p className="form-error" role="alert">
              {peersError}
            </p>
          )}
          {!peersLoading && !peersError && allowedUsers.length === 0 && (
            <p className="form-error" role="alert">
              {t("app.networkDriveNoAllowedUsers")}
            </p>
          )}
          <label className="form-field">
            <span>{t("app.networkDrivePassword")}</span>
            <input
              type="password"
              value={password}
              autoFocus
              autoComplete="new-password"
              disabled={busy}
              onChange={(event) => onPasswordChange(event.target.value)}
            />
          </label>
        </>
      )}
      <label className="checkbox-field">
        <input
          type="checkbox"
          checked={savePassword}
          disabled={busy}
          onChange={(event) => onSavePasswordChange(event.target.checked)}
        />
        <span>
          {useGuest
            ? t("app.networkDrivePersistGuest")
            : t("app.networkDriveSavePassword")}
        </span>
      </label>
    </>
  );
}
