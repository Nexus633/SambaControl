import type { Share, NetworkDriveMapping } from "../sshApi";
import { listNetworkDriveLetters, listNetworkDriveMappings } from "../sshApi";
import { onTrayNetworkDrivesChanged } from "../trayApi";
import { useCallback, useEffect, useState } from "react";
import { useLanguage } from "../i18n";
import { formatBackendError } from "../lib/backendMessages";
import {
  DEFAULT_STORAGE_FORMAT,
  formatStorageBytes,
  type StorageFormatOptions,
} from "../lib/storageFormat";
import NetworkDriveDialog from "./NetworkDriveDialog";
import NetworkDriveDialogs from "./NetworkDriveDialogs";
import TablePagination, { usePagination } from "./TablePagination";

type Props = {
  profileID: string;
  host: string;
  shares: Share[];
  loading: boolean;
  error?: string;
  showSpecialShares: boolean;
  storageFormat?: StorageFormatOptions;
  onRefresh: () => void;
  onCreateShare: () => void;
  onEdit: (share: Share) => void;
  onDelete: (share: Share) => void;
};

function accessLabel(share: Share, t: (key: string) => string) {
  if (!share.available) return t("app.shareDisabled");
  return share.readOnly ? t("app.shareReadOnlyShort") : t("app.shareReadWrite");
}

function normalizedRemote(value: string | undefined) {
  return (value ?? "").replace(/\\+$/, "").toUpperCase();
}

export default function SharesPanel({
  profileID,
  host,
  shares,
  loading,
  error,
  showSpecialShares,
  storageFormat = DEFAULT_STORAGE_FORMAT,
  onRefresh,
  onCreateShare,
  onEdit,
  onDelete,
}: Props) {
  const { language, t } = useLanguage();
  const [driveLetters, setDriveLetters] = useState<string[]>([]);
  const [mappingShare, setMappingShare] = useState("");
  const [dialogOpen, setDialogOpen] = useState(false);
  const [dialogError, setDialogError] = useState("");
  const [mappings, setMappings] = useState<NetworkDriveMapping[]>([]);
  const [detachRequest, setDetachRequest] =
    useState<NetworkDriveMapping | null>(null);
  const [mappingError, setMappingError] = useState("");
  const visibleShares = showSpecialShares
    ? shares
    : shares.filter((share) => !share.special);
  const pagination = usePagination(visibleShares, 10);

  const loadMappings = useCallback(async () => {
    try {
      setMappings(await listNetworkDriveMappings());
      setMappingError("");
    } catch (mappingError) {
      setMappingError(
        formatBackendError(mappingError, t, t("app.mappingsError")),
      );
    }
  }, [t]);

  useEffect(() => {
    void loadMappings();
    return onTrayNetworkDrivesChanged(() => {
      void loadMappings();
    });
    // Reload after mapping/detach actions; no dependency on t so the initial
    // load is not repeated on every render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function mappingForShare(share: Share) {
    const wanted = `\\\\${host}\\${share.name}`.toUpperCase();
    return mappings.find(
      (mapping) => normalizedRemote(mapping.remotePath) === wanted,
    );
  }

  async function openMapping(share: Share) {
    setDialogError("");
    setMappingShare(share.name);
    try {
      setDriveLetters(await listNetworkDriveLetters());
      setDialogOpen(true);
    } catch (mappingError) {
      setDialogError(
        formatBackendError(mappingError, t, t("app.networkDriveError")),
      );
    }
  }

  return (
    <div>
      <div className="table-toolbar">
        <div>
          <h2>{t("app.shares")}</h2>
          <span className="table-caption">
            {loading
              ? t("app.sharesLoading")
              : t("app.sharesCount", { count: visibleShares.length })}
          </span>
        </div>
        <div className="toolbar-actions">
          <button
            className="secondary-button"
            type="button"
            onClick={onRefresh}
            disabled={loading}
          >
            {loading
              ? t("app.sharesRefreshing")
              : t("app.serverSettingsRefresh")}
          </button>
          <button
            className="primary-button"
            type="button"
            onClick={onCreateShare}
            disabled={loading}
          >
            {t("app.sharesAdd")}
          </button>
        </div>
      </div>
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      {mappingError && (
        <p className="form-error" role="alert">
          {mappingError}
        </p>
      )}
      <div className="table-header shares-table" role="row">
        <span>{t("app.shareName")}</span>
        <span>{t("app.sharePathAndStorage")}</span>
        <span>{t("app.shareCommentColumn")}</span>
        <span>{t("app.shareAccessColumn")}</span>
        <span>{t("app.sharesActions")}</span>
      </div>
      {!error && visibleShares.length === 0 && (
        <div className="table-empty">
          <div className="empty-symbol" aria-hidden="true">
            —
          </div>
          <h3>{loading ? t("app.sharesLoading") : t("app.sharesEmpty")}</h3>
          <p>
            {loading ? t("app.sharesLoadingHint") : t("app.sharesEmptyHint")}
          </p>
        </div>
      )}
      {!error && visibleShares.length > 0 && (
        <div className="table-body" role="rowgroup">
          {pagination.pageItems.map((share) => {
            const mapping = mappingForShare(share);
            return (
              <div
                className="table-row shares-table"
                role="row"
                key={share.name}
              >
                <span role="cell">
                  <strong>{share.name}</strong>
                  {share.special && (
                    <span className="badge">{t("app.shareSpecial")}</span>
                  )}
                  {!share.available && (
                    <span className="badge">{t("app.shareDisabled")}</span>
                  )}
                  {share.hidden && (
                    <span className="badge">{t("app.shareBadgeHidden")}</span>
                  )}
                  {share.recycleBin && (
                    <span className="badge">{t("app.shareBadgeRecycle")}</span>
                  )}
                  {share.timeMachine ? (
                    <span className="badge">{t("app.shareBadgeTimeMachine")}</span>
                  ) : share.macOS ? (
                    <span className="badge">{t("app.shareBadgeMacOS")}</span>
                  ) : null}
                  {share.guestOK && (
                    <span className="badge">{t("app.shareBadgeGuest")}</span>
                  )}
                  {mapping && (
                    <div className="share-mapping">
                      {t("app.shareMapped", { drive: mapping.drive })}
                    </div>
                  )}
                </span>
                <span role="cell" className="share-path-cell">
                  <span className="monospace">{share.path || "—"}</span>
                  {share.diskUsage && share.diskUsage.totalBytes > 0 && (() => {
                    const usage = share.diskUsage;
                    const clampedPct = Math.max(0, Math.min(100, Math.round(usage.usedPercent)));
                    const barClass =
                      clampedPct >= 95
                        ? "is-danger"
                        : clampedPct >= 85
                          ? "is-warning"
                          : "";
                    const freeText = formatStorageBytes(usage.availableBytes, storageFormat, language);
                    const usedText = formatStorageBytes(usage.usedBytes, storageFormat, language);
                    const totalText = formatStorageBytes(usage.totalBytes, storageFormat, language);
                    const tooltip = usage.mountPoint
                      ? t("app.shareDiskTooltipMount", {
                          used: usedText,
                          free: freeText,
                          total: totalText,
                          percent: clampedPct,
                          mount: usage.mountPoint,
                        })
                      : t("app.shareDiskTooltip", {
                          used: usedText,
                          free: freeText,
                          total: totalText,
                          percent: clampedPct,
                        });
                    return (
                      <div className="share-disk-usage" title={tooltip}>
                        <div className="share-disk-bar" aria-hidden="true">
                          <div
                            className={`share-disk-bar-fill ${barClass}`.trim()}
                            style={{ width: `${clampedPct}%` }}
                          />
                        </div>
                        <span className="share-disk-meta">
                          {t("app.shareDiskFreeOf", {
                            free: freeText,
                            total: totalText,
                          })}
                        </span>
                      </div>
                    );
                  })()}
                </span>
                <span role="cell">{share.comment || "—"}</span>
                <span role="cell" className="access-cell">
                  <strong>{accessLabel(share, t)}</strong>
                  <span className="valid-users" title={t("app.peerLabel")}>
                    {share.validUsers
                      ? t("app.shareUsers", { users: share.validUsers })
                      : share.available
                        ? share.guestOK
                          ? t("app.shareGuestAccess")
                          : t("app.shareAllUsers")
                        : t("app.shareNoAccess")}
                  </span>
                </span>
                <span role="cell" className="row-actions">
                  {share.special ? (
                    <span
                      className="special-note"
                      title={t("app.shareSpecialEditHint")}
                    >
                      {t("app.shareSpecialManaged")}
                    </span>
                  ) : (
                    <>
                      {mapping ? (
                        <button
                          className="table-action danger"
                          type="button"
                          onClick={() => setDetachRequest(mapping)}
                        >
                          {t("app.shareDetach")}
                        </button>
                      ) : (
                        <button
                          className="table-action"
                          type="button"
                          onClick={() => void openMapping(share)}
                        >
                          {t("app.shareAddNetworkDrive")}
                        </button>
                      )}
                      <button
                        className="table-action"
                        type="button"
                        onClick={() => onEdit(share)}
                      >
                        {t("app.sharesEdit")}
                      </button>
                      <button
                        className="table-action danger"
                        type="button"
                        onClick={() => onDelete(share)}
                      >
                        {t("app.sharesDelete")}
                      </button>
                    </>
                  )}
                </span>
              </div>
            );
          })}
        </div>
      )}
      {!error && visibleShares.length > 0 && (
        <TablePagination
          page={pagination.page}
          pageSize={pagination.pageSize}
          totalItems={pagination.totalItems}
          totalPages={pagination.totalPages}
          startIndex={pagination.startIndex}
          endIndex={pagination.endIndex}
          onPageChange={pagination.setPage}
          onPageSizeChange={pagination.setPageSize}
        />
      )}
      {dialogOpen && (
        <NetworkDriveDialog
          profileID={profileID}
          shares={shares}
          driveLetters={driveLetters}
          initialShareName={mappingShare}
          onClose={() => setDialogOpen(false)}
          onMapped={() => {
            setDialogOpen(false);
            void loadMappings();
          }}
        />
      )}
      {dialogError && (
        <p className="form-error" role="alert">
          {dialogError}
        </p>
      )}
      <NetworkDriveDialogs
        target={detachRequest}
        getShareName={(mapping) =>
          visibleShares.find(
            (share) => mappingForShare(share)?.drive === mapping.drive,
          )?.name ?? ""
        }
        onClose={() => setDetachRequest(null)}
        onChanged={() => void loadMappings()}
      />
    </div>
  );
}
