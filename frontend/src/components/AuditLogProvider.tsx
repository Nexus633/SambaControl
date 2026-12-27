import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react';

export type AuditLevel = 'success' | 'error' | 'info';

export type AuditEntry = {
  id: string;
  timestamp: string;
  level: AuditLevel;
  message: string;
  params?: Record<string, string>;
  detail?: string;
};

type AuditContextValue = {
  logs: AuditEntry[];
  add: (level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => void;
  clear: () => void;
};

const AuditContext = createContext<AuditContextValue | null>(null);
const MAX_ENTRIES = 200;

export function AuditLogProvider({ children, record }: { children: ReactNode; record?: (entry: AuditEntry) => void }) {
  const [logs, setLogs] = useState<AuditEntry[]>([]);

  const add = useCallback((level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => {
    const id = typeof crypto !== 'undefined' && 'randomUUID' in crypto
      ? crypto.randomUUID()
      : `${Date.now()}-${Math.random()}`;
    const entry: AuditEntry = {
      id,
      timestamp: new Date().toISOString(),
      level,
      message: message.slice(0, 500),
      params,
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
