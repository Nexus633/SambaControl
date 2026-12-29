import { useCallback, useEffect, useState, type Dispatch, type SetStateAction } from 'react';
import { EventsOn } from '../wailsjs/runtime/runtime';
import { HOST_FACTS_UPDATED_EVENT, type HostFactsUpdatedDetail } from './firewallApi';
import { useLanguage } from './i18n';
import { formatBackendError } from './lib/backendMessages';
import { prepareServer, type HostFacts } from './sshApi';

export type PrepareStepID = 'probe' | 'packages' | 'services' | 'config' | 'verify';
export type PrepareStepStatus = 'pending' | 'running' | 'done' | 'skipped' | 'error';
export type PrepareStepState = { status: PrepareStepStatus; detail?: string; detailKey?: string };
export type PrepareStepsMap = Record<PrepareStepID, PrepareStepState>;

export const PREPARE_STEP_IDS: PrepareStepID[] = ['probe', 'packages', 'services', 'config', 'verify'];

type PrepareStepEvent = {
  profileId?: string;
  stepId?: string;
  status?: string;
  detail?: string;
  detailKey?: string;
};

type PrepareOptions = {
  onSuccess?: (profileID: string, facts: HostFacts) => void;
  onError?: (message: string) => void;
};

type RuntimeWindow = Window & {
  runtime?: {
    EventsOn?: unknown;
  };
};

function createInitialSteps(firstRunning = false): PrepareStepsMap {
  return {
    probe: { status: firstRunning ? 'running' : 'pending' },
    packages: { status: 'pending' },
    services: { status: 'pending' },
    config: { status: 'pending' },
    verify: { status: 'pending' },
  };
}

function isStepID(value: string): value is PrepareStepID {
  return (PREPARE_STEP_IDS as string[]).includes(value);
}

function isStepStatus(value: string): value is PrepareStepStatus {
  return ['pending', 'running', 'done', 'skipped', 'error'].includes(value);
}

export function usePrepareServer(
  setHostFactsById: Dispatch<SetStateAction<Record<string, HostFacts>>>,
  options: PrepareOptions = {},
) {
  const { t } = useLanguage();
  const [preparingIDs, setPreparingIDs] = useState<string[]>([]);
  const [prepareErrorsById, setPrepareErrorsById] = useState<Record<string, string>>({});
  const [prepareStepsById, setPrepareStepsById] = useState<Record<string, PrepareStepsMap>>({});

  useEffect(() => {
    const hasEventsOn = typeof (window as RuntimeWindow).runtime?.EventsOn === 'function';
    if (!hasEventsOn) return;
    const off = EventsOn('server:prepare:progress', (raw: unknown) => {
      if (!raw || typeof raw !== 'object') return;
      const ev = raw as PrepareStepEvent;
      if (!ev.profileId || !ev.stepId || !ev.status) return;
      if (!isStepID(ev.stepId) || !isStepStatus(ev.status)) return;
      const profileID = ev.profileId;
      const stepID = ev.stepId;
      const status = ev.status;
      setPrepareStepsById((current) => {
        const base = current[profileID] ?? createInitialSteps();
        return {
          ...current,
          [profileID]: {
            ...base,
            [stepID]: { status, detail: ev.detail, detailKey: ev.detailKey },
          },
        };
      });
    });
    return () => {
      if (typeof off === 'function') off();
    };
  }, []);

  useEffect(() => {
    const onFactsUpdated = (event: Event) => {
      const detail = (event as CustomEvent<HostFactsUpdatedDetail>).detail;
      if (!detail?.profileID || !detail.facts) return;
      setHostFactsById((current) => ({ ...current, [detail.profileID]: detail.facts }));
    };
    window.addEventListener(HOST_FACTS_UPDATED_EVENT, onFactsUpdated);
    return () => {
      window.removeEventListener(HOST_FACTS_UPDATED_EVENT, onFactsUpdated);
    };
  }, [setHostFactsById]);

  const resetPrepareState = useCallback((profileID: string) => {
    setPrepareErrorsById((current) => {
      if (!(profileID in current)) return current;
      const next = { ...current };
      delete next[profileID];
      return next;
    });
    setPrepareStepsById((current) => {
      if (!(profileID in current)) return current;
      const next = { ...current };
      delete next[profileID];
      return next;
    });
  }, []);

  async function runPrepare(profileID: string) {
    setPreparingIDs((current) => (current.includes(profileID) ? current : [...current, profileID]));
    setPrepareErrorsById((current) => ({ ...current, [profileID]: '' }));
    setPrepareStepsById((current) => ({ ...current, [profileID]: createInitialSteps(true) }));
    try {
      const facts = await prepareServer(profileID);
      setHostFactsById((current) => ({ ...current, [profileID]: facts }));
      setPrepareStepsById((current) => {
        const base = current[profileID] ?? createInitialSteps();
        const next = { ...base };
        for (const id of PREPARE_STEP_IDS) {
          if (next[id].status === 'pending' || next[id].status === 'running') {
            next[id] = { ...next[id], status: 'done' };
          }
        }
        return { ...current, [profileID]: next };
      });
      options.onSuccess?.(profileID, facts);
    } catch (error) {
      const message = formatBackendError(error, t, t('app.serverPrepareFailed'));
      setPrepareErrorsById((current) => ({ ...current, [profileID]: message }));
      setPrepareStepsById((current) => {
        const base = current[profileID] ?? createInitialSteps();
        const next = { ...base };
        for (const id of PREPARE_STEP_IDS) {
          if (next[id].status === 'running') {
            next[id] = { status: 'error', detail: message };
          }
        }
        return { ...current, [profileID]: next };
      });
      options.onError?.(message);
    } finally {
      setPreparingIDs((current) => current.filter((id) => id !== profileID));
    }
  }

  return { preparingIDs, prepareErrorsById, prepareStepsById, runPrepare, resetPrepareState };
}
