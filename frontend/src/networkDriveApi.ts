import type { WailsApp } from "./models/sambaApi";

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

function getWailsApp(): WailsApp {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app) {
    throw new Error("desktop-app-required");
  }
  return app;
}

export function cleanupServerNetworkSessions(profileID: string): Promise<number> {
  return getWailsApp().CleanupServerNetworkSessions(profileID);
}
