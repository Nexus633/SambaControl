import { useEffect, useId, useState, type FormEvent } from "react";
import {
  addNetworkDrive,
  listSambaGroups,
  listSambaUsers,
  type Group,
  type Share,
  type SambaUser,
} from "../sshApi";
import { cleanupServerNetworkSessions } from "../networkDriveApi";
import { useLanguage } from "../i18n";
import { formatBackendError } from "../lib/backendMessages";
import { useToast } from "./Toast";
import { sendNativeNotification } from "../lib/notifications";

type Props = {
  profileID: string;
  shares: Share[];
  driveLetters: string[];
  initialShareName?: string;
  onClose: () => void;
  onMapped: () => void;
};

function allowedUsersFor(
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

function isNetworkDrive1219Error(error: unknown): boolean {
  const raw = error instanceof Error ? error.message : String(error ?? "");
  return (
    raw.includes("network-drive-error-1219") ||
    raw.includes("Fehler 1219") ||
    raw.includes("error 1219")
  );
}

export default function NetworkDriveDialog({
  profileID,
  shares,
  driveLetters,
  initialShareName = "",
  onClose,
  onMapped,
}: Props) {
  const { t } = useLanguage();
  const { notify } = useToast();
  const titleId = useId();
  const descriptionId = useId();
  const shareOptions = shares.filter((share) => !share.special);
  const [shareName, setShareName] = useState(
    (initialShareName || shareOptions[0]?.name) ?? "",
  );
  const [driveLetter, setDriveLetter] = useState(driveLetters[0] ?? "");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [savePassword, setSavePassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [cleaningUp, setCleaningUp] = useState(false);
  const [canCleanup1219, setCanCleanup1219] = useState(false);
  const [error, setError] = useState("");
  const busy = submitting || cleaningUp;
  const [users, setUsers] = useState<SambaUser[]>([]);
  const [groups, setGroups] = useState<Group[]>([]);
  const [peersLoading, setPeersLoading] = useState(true);
  const [peersError, setPeersError] = useState("");
  const emptyError =
    shareOptions.length === 0
      ? t("app.networkDriveNoShares")
      : driveLetters.length === 0
        ? t("app.networkDriveNoDrives")
        : "";

  useEffect(() => {
    let active = true;
    setPeersLoading(true);
    setPeersError("");
    Promise.all([listSambaUsers(profileID), listSambaGroups(profileID)])
      .then(([nextUsers, nextGroups]) => {
        if (active) {
          setUsers(nextUsers);
          setGroups(nextGroups);
        }
      })
      .catch(() => {
        if (active) setPeersError(t("app.networkDriveUsersError"));
      })
      .finally(() => {
        if (active) setPeersLoading(false);
      });
    return () => {
      active = false;
    };
  }, [profileID, t]);

  const activeShare = shares.find((share) => share.name === shareName);
  const allowedUsers = allowedUsersFor(
    users,
    groups,
    activeShare?.validUsers ?? "",
  );
  const allowedUsersKey = allowedUsers.map((user) => user.name).join("\0");

  useEffect(() => {
    if (peersLoading || peersError) return;
    const names = allowedUsersKey ? allowedUsersKey.split("\0") : [];
    if (names.length === 1) {
      setUsername(names[0]);
      return;
    }
    setUsername((current) =>
      current && !names.includes(current) ? "" : current,
    );
  }, [peersLoading, peersError, allowedUsersKey]);

  async function connectDrive() {
    setError("");
    setCanCleanup1219(false);
    try {
      await addNetworkDrive(
        profileID,
        shareName,
        driveLetter,
        username.trim(),
        password,
        savePassword,
      );
      notify(
        t("app.networkDriveAdded", { drive: driveLetter, share: shareName }),
      );
      sendNativeNotification({
        id: "network-drive-added",
        title: t("app.networkDriveAddedTitle"),
        body: t("app.networkDriveAddedBody", {
          drive: driveLetter,
          share: shareName,
        }),
      });
      onMapped();
    } catch (submitError) {
      setError(formatBackendError(submitError, t, t("app.networkDriveError")));
      setCanCleanup1219(isNetworkDrive1219Error(submitError));
    }
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!shareName || !driveLetter || !username.trim() || !password) {
      setError(t("app.networkDriveRequired"));
      setCanCleanup1219(false);
      return;
    }
    setSubmitting(true);
    try {
      await connectDrive();
    } finally {
      setSubmitting(false);
    }
  }

  async function cleanupAndRetry() {
    setCleaningUp(true);
    setError("");
    try {
      await cleanupServerNetworkSessions(profileID);
      setCanCleanup1219(false);
      await connectDrive();
    } catch (cleanupError) {
      setError(
        formatBackendError(
          cleanupError,
          t,
          t("backend.networkDriveCleanupFailed"),
        ),
      );
    } finally {
      setCleaningUp(false);
    }
  }

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !busy) onClose();
      }}
    >
      <section
        className="server-dialog network-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={descriptionId}
      >
        <div className="dialog-heading">
          <div>
            <span className="section-label">
              {t("app.networkDriveSection")}
            </span>
            <h2 id={titleId}>{t("app.networkDriveTitle")}</h2>
          </div>
          <button
            className="icon-button close-button"
            type="button"
            aria-label={t("app.closeDialog")}
            onClick={onClose}
            disabled={busy}
          >
            ×
          </button>
        </div>
        <p className="dialog-description" id={descriptionId}>
          {t("app.networkDriveHint")}
        </p>
        <form onSubmit={submit} noValidate>
          <label className="form-field">
            <span>{t("app.networkDriveShare")}</span>
            <select
              value={shareName}
              onChange={(event) => setShareName(event.target.value)}
              disabled={busy}
            >
              {shareOptions.length === 0 && (
                <option value="">{t("app.networkDriveSelect")}</option>
              )}
              {shareOptions.map((share) => (
                <option key={share.name} value={share.name}>
                  {share.name}
                </option>
              ))}
            </select>
          </label>
          <label className="form-field">
            <span>{t("app.networkDriveDrive")}</span>
            <select
              value={driveLetter}
              onChange={(event) => setDriveLetter(event.target.value)}
              disabled={busy}
            >
              {driveLetters.length === 0 && (
                <option value="">{t("app.networkDriveSelect")}</option>
              )}
              {driveLetters.map((letter) => (
                <option key={letter} value={letter}>
                  {letter}
                </option>
              ))}
            </select>
          </label>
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
                onChange={(event) => setUsername(event.target.value)}
              />
            ) : (
              <select
                value={username}
                disabled={busy}
                onChange={(event) => setUsername(event.target.value)}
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
              onChange={(event) => setPassword(event.target.value)}
            />
          </label>
          <label className="checkbox-field">
            <input
              type="checkbox"
              checked={savePassword}
              disabled={busy}
              onChange={(event) => setSavePassword(event.target.checked)}
            />
            <span>{t("app.networkDriveSavePassword")}</span>
          </label>
          {(error || emptyError) && (
            <p className="form-error" role="alert">
              {error || emptyError}
            </p>
          )}
          {canCleanup1219 && (
            <div className="network-cleanup-box" role="region">
              <strong>{t("app.networkDrive1219Title")}</strong>
              <p>{t("app.networkDrive1219Hint")}</p>
              <button
                className="secondary-button"
                type="button"
                onClick={() => void cleanupAndRetry()}
                disabled={busy}
              >
                {cleaningUp
                  ? t("app.networkDrive1219Cleaning")
                  : t("app.networkDrive1219Action")}
              </button>
            </div>
          )}
          <div className="dialog-actions">
            <button
              className="secondary-button"
              type="button"
              onClick={onClose}
              disabled={busy}
            >
              {t("app.cancel")}
            </button>
            <button
              className="primary-button"
              type="submit"
              disabled={
                busy ||
                !shareName ||
                !driveLetter ||
                !username.trim() ||
                !password
              }
            >
              {submitting ? t("app.saving") : t("app.networkDriveAdd")}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}
