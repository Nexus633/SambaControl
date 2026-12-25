import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';

export type AuditLevel = 'success' | 'error' | 'info';

export type AuditEntry = {
  id: string;
  timestamp: string;
  level: AuditLevel;
  message: string;
  detail?: string;
};

type AuditContextValue = {
  logs: AuditEntry[];
  add: (level: AuditLevel, message: string, detail?: string) => void;
  clear: () => void;
};

const AuditContext = createContext<AuditContextValue | null>(null);
const STORAGE_KEY = 'samba-control:audit-logs:v1';
const MAX_ENTRIES = 200;

function loadLogs(): AuditEntry[] {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed
      .filter((entry): entry is AuditEntry =>
        typeof entry === 'object'
        && entry !== null
        && typeof (entry as AuditEntry).id === 'string'
        && typeof (entry as AuditEntry).timestamp === 'string'
        && typeof (entry as AuditEntry).message === 'string'
        && ['success', 'error', 'info'].includes((entry as AuditEntry).level))
      .slice(0, MAX_ENTRIES);
  } catch {
    return [];
  }
}

export function AuditLogProvider({ children, record }: { children: ReactNode; record?: (entry: AuditEntry) => void }) {
  const [logs, setLogs] = useState<AuditEntry[]>(loadLogs);

  useEffect(() => {
    try {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(logs));
    } catch {
      // Logs are best-effort; private mode or full storage must not break the app.
    }
  }, [logs]);

  const add = useCallback((level: AuditLevel, message: string, detail?: string) => {
    const id = typeof crypto !== 'undefined' && 'randomUUID' in crypto
      ? crypto.randomUUID()
      : `${Date.now()}-${Math.random()}`;
    const entry: AuditEntry = {
      id,
      timestamp: new Date().toISOString(),
      level,
      message: message.slice(0, 500),
      detail: detail?.slice(0, 1000),
    };
    setLogs((current) => [entry, ...current].slice(0, MAX_ENTRIES));
    if (record) {
      void record(entry);
    }
  }, [record]);

  const clear = useCallback(() => setLogs([]), []);
  const value = useMemo(() => ({ logs, add, clear }), [logs, add, clear]);

  return <AuditContext.Provider value={value}>{children}</AuditContext.Provider>;
}

export function useAuditLog(): AuditContextValue {
  const context = useContext(AuditContext);
  if (!context) throw new Error('useAuditLog must be used inside AuditLogProvider');
  return context;
}