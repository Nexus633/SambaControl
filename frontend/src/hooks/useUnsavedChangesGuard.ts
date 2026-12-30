import { useCallback, useEffect, useRef, useState } from 'react';
import {
  confirmAppQuit,
  onAppBeforeClose,
  setHasUnsavedChanges,
} from '../unsavedGuardApi';
import {
  confirmMinimizeToTray,
  onAppBeforeMinimizeToTray,
} from '../trayApi';

export type UnsavedGuardHandle = {
  dirty: boolean;
  isDirty: () => boolean;
  save: () => Promise<boolean>;
  discard: () => void;
};

export function useUnsavedChangesGuard() {
  const guardRef = useRef<UnsavedGuardHandle | null>(null);
  const [pendingAction, setPendingAction] = useState<(() => void) | null>(null);
  const [busy, setBusy] = useState(false);

  const registerGuard = useCallback((guard: UnsavedGuardHandle | null) => {
    guardRef.current = guard;
    setHasUnsavedChanges(Boolean(guard?.dirty));
  }, []);

  const guardAction = useCallback((action: () => void) => {
    if (!guardRef.current?.isDirty()) {
      action();
      return;
    }
    setPendingAction(() => action);
  }, []);

  useEffect(() => {
    const unsubscribeQuit = onAppBeforeClose(() => {
      guardAction(() => {
        void confirmAppQuit();
      });
    });
    const unsubscribeTray = onAppBeforeMinimizeToTray(() => {
      guardAction(() => {
        void confirmMinimizeToTray();
      });
    });
    return () => {
      unsubscribeQuit();
      unsubscribeTray();
      setHasUnsavedChanges(false);
    };
  }, [guardAction]);

  const cancel = useCallback(() => {
    if (!busy) {
      setPendingAction(null);
    }
  }, [busy]);

  const discard = useCallback(() => {
    if (busy) return;
    const next = pendingAction;
    guardRef.current?.discard();
    setPendingAction(null);
    next?.();
  }, [busy, pendingAction]);

  const saveAndContinue = useCallback(async () => {
    if (busy) return;
    const next = pendingAction;
    setBusy(true);
    try {
      const ok = (await guardRef.current?.save()) ?? true;
      setPendingAction(null);
      if (ok) {
        next?.();
      }
    } finally {
      setBusy(false);
    }
  }, [busy, pendingAction]);

  return {
    registerGuard,
    guardAction,
    promptProps: {
      open: pendingAction !== null,
      busy,
      onCancel: cancel,
      onDiscard: discard,
      onSaveAndContinue: () => void saveAndContinue(),
    },
  };
}
