import type { WailsApp } from "./models/sambaApi";

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

export function applyShareSELinuxContext(
  profileID: string,
  path: string,
): Promise<void> {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app || typeof app.ApplyShareSELinuxContext !== "function") {
    return Promise.reject(new Error("desktop-app-required"));
  }
  return app.ApplyShareSELinuxContext(profileID, path);
}
