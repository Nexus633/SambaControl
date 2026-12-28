import type { WailsApp } from './models/sambaApi';

type RuntimeWindow = Window & {
  go?: { main?: { App?: WailsApp } };
  runtime?: {
    EventsOn?: (eventName: string, callback: () => void) => () => void;
    EventsOff?: (eventName: string) => void;
  };
};

export function setHasUnsavedChanges(dirty: boolean): void {
  const app = (window as RuntimeWindow).go?.main?.App;
  if (!app || typeof app.SetHasUnsavedChanges !== 'function') return;
  void app.SetHasUnsavedChanges(dirty).catch(() => undefined);
}

export async function confirmAppQuit(): Promise<void> {
  const app = (window as RuntimeWindow).go?.main?.App;
  if (!app || typeof app.ConfirmQuit !== 'function') return;
  await app.ConfirmQuit();
}

export function onAppBeforeClose(handler: () => void): () => void {
  const rt = (window as RuntimeWindow).runtime;
  if (!rt || typeof rt.EventsOn !== 'function') {
    return () => undefined;
  }
  const unsubscribe = rt.EventsOn('app:before-close', handler);
  return () => {
    if (typeof unsubscribe === 'function') {
      unsubscribe();
    } else if (typeof rt.EventsOff === 'function') {
      rt.EventsOff('app:before-close');
    }
  };
}
