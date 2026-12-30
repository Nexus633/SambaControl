import type { WailsApp } from "./models/sambaApi";
import type {
  QuickConnectDriveRequest,
  QuickMountConnectRequest,
  QuickMountData,
  QuickMountRequest,
  QuickMountSharesResult,
  TrayForceDetachRequest,
} from "./models/tray";

type RuntimeWindow = Window & {
  go?: { main?: { App?: WailsApp } };
  runtime?: {
    EventsOn?: <T = unknown>(
      eventName: string,
      callback: (data?: T) => void,
    ) => () => void;
    EventsOff?: (eventName: string) => void;
  };
};

function getWailsApp(): WailsApp {
  const app = (window as RuntimeWindow).go?.main?.App;
  if (!app) {
    throw new Error("desktop-app-required");
  }
  return app;
}

function subscribeEvent<T = unknown>(
  eventName: string,
  handler: (data?: T) => void,
): () => void {
  const rt = (window as RuntimeWindow).runtime;
  if (!rt || typeof rt.EventsOn !== "function") {
    return () => undefined;
  }
  const unsubscribe = rt.EventsOn<T>(eventName, handler);
  return () => {
    if (typeof unsubscribe === "function") {
      unsubscribe();
    } else if (typeof rt.EventsOff === "function") {
      rt.EventsOff(eventName);
    }
  };
}

export async function confirmMinimizeToTray(): Promise<void> {
  const app = (window as RuntimeWindow).go?.main?.App;
  if (!app || typeof app.ConfirmMinimizeToTray !== "function") return;
  await app.ConfirmMinimizeToTray();
}

export async function closeQuickMountWindow(): Promise<void> {
  const app = (window as RuntimeWindow).go?.main?.App;
  if (!app || typeof app.CloseQuickMountWindow !== "function") return;
  await app.CloseQuickMountWindow();
}

export async function showMainWindow(): Promise<void> {
  const app = (window as RuntimeWindow).go?.main?.App;
  if (!app || typeof app.ShowMainWindow !== "function") return;
  await app.ShowMainWindow();
}

export function getQuickMountData(): Promise<QuickMountData> {
  const app = getWailsApp();
  if (typeof app.GetQuickMountData !== "function") {
    throw new Error("desktop-app-required");
  }
  return app.GetQuickMountData();
}

export function loadQuickMountServerShares(
  req: QuickMountConnectRequest,
): Promise<QuickMountSharesResult> {
  const app = getWailsApp();
  if (typeof app.LoadQuickMountServerShares !== "function") {
    throw new Error("desktop-app-required");
  }
  return app.LoadQuickMountServerShares(req);
}

export function quickConnectNetworkDrive(
  req: QuickConnectDriveRequest,
): Promise<void> {
  const app = getWailsApp();
  if (typeof app.QuickConnectNetworkDrive !== "function") {
    throw new Error("desktop-app-required");
  }
  return app.QuickConnectNetworkDrive(req);
}

export function cleanupHostNetworkSessions(host: string): Promise<number> {
  const app = getWailsApp();
  if (typeof app.CleanupHostNetworkSessions !== "function") {
    throw new Error("desktop-app-required");
  }
  return app.CleanupHostNetworkSessions(host);
}

export function onAppBeforeMinimizeToTray(handler: () => void): () => void {
  return subscribeEvent("app:before-minimize-to-tray", () => handler());
}

export function onTrayOpenQuickMount(
  handler: (req: QuickMountRequest) => void,
): () => void {
  return subscribeEvent<QuickMountRequest>("tray:open-quick-mount", (data) => {
    handler(data ?? {});
  });
}

export function onTrayConfirmForceDetach(
  handler: (req: TrayForceDetachRequest) => void,
): () => void {
  return subscribeEvent<TrayForceDetachRequest>(
    "tray:confirm-force-detach",
    (data) => {
      if (data?.drive) {
        handler(data);
      }
    },
  );
}

export function onTrayModeNormal(handler: () => void): () => void {
  return subscribeEvent("tray:mode-normal", () => handler());
}

export function onTrayNetworkDrivesChanged(handler: () => void): () => void {
  return subscribeEvent("tray:network-drives-changed", () => handler());
}
