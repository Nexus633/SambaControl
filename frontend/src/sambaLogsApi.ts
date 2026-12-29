import type { WailsApp } from "./models/sambaApi";
import type { SambaLogResult, SambaLogSource } from "./models/serverProfile";

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

function getApp(): WailsApp {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app) {
    throw new Error("desktop-app-required");
  }
  return app;
}

export function getSambaLogsFromSource(
  profileID: string,
  lines: number,
  source: SambaLogSource,
  clientFile = "",
): Promise<SambaLogResult> {
  const app = getApp();
  if (typeof app.GetSambaLogsFromSource === "function") {
    return app.GetSambaLogsFromSource(profileID, lines, source, clientFile);
  }
  return app.GetSambaLogs(profileID, lines);
}
