import { useCallback, useEffect, useState } from 'react';
import type {
  QuickMountRequest,
  TrayForceDetachRequest,
} from '../models/tray';
import {
  closeQuickMountWindow,
  onTrayConfirmForceDetach,
  onTrayModeNormal,
  onTrayOpenQuickMount,
} from '../trayApi';

export function useTrayBridge() {
  const [quickMountRequest, setQuickMountRequest] =
    useState<QuickMountRequest | null>(null);
  const [forceDetachRequest, setForceDetachRequest] =
    useState<TrayForceDetachRequest | null>(null);

  useEffect(() => {
    const offQuickMount = onTrayOpenQuickMount((req) => {
      setForceDetachRequest(null);
      setQuickMountRequest(req);
    });
    const offForceDetach = onTrayConfirmForceDetach((req) => {
      setQuickMountRequest(null);
      setForceDetachRequest(req);
    });
    const offNormal = onTrayModeNormal(() => {
      setQuickMountRequest(null);
      setForceDetachRequest(null);
    });
    return () => {
      offQuickMount();
      offForceDetach();
      offNormal();
    };
  }, []);

  const closeQuickMount = useCallback(() => {
    const wasCompact = Boolean(quickMountRequest?.compact);
    setQuickMountRequest(null);
    if (wasCompact) {
      void closeQuickMountWindow();
    }
  }, [quickMountRequest]);

  const closeForceDetach = useCallback(() => {
    const wasCompact = Boolean(forceDetachRequest?.compact);
    setForceDetachRequest(null);
    if (wasCompact) {
      void closeQuickMountWindow();
    }
  }, [forceDetachRequest]);

  const compactActive = Boolean(
    quickMountRequest?.compact || forceDetachRequest?.compact,
  );

  return {
    quickMountRequest,
    forceDetachRequest,
    compactActive,
    closeQuickMount,
    closeForceDetach,
  };
}
