import type { ShareOptions, WailsApp } from "./models/sambaApi";

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

export const DEFAULT_SHARE_OPTIONS: ShareOptions = {
  hidden: false,
  recycleBin: false,
  recycleDir: ".recycle",
  recycleExcludeTemp: false,
  hideRecycleDir: false,
  macOS: false,
  timeMachine: false,
  showDotFiles: false,
  blockJunkFiles: false,
  guestOK: false,
};

function getApp(): WailsApp {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app) {
    throw new Error("desktop-app-required");
  }
  return app;
}

export function createSambaShare(
  profileID: string,
  name: string,
  path: string,
  comment: string,
  readOnly: boolean,
  validUsers: string,
  options: ShareOptions = DEFAULT_SHARE_OPTIONS,
) {
  return getApp().CreateSambaShare(
    profileID,
    name,
    path,
    comment,
    readOnly,
    validUsers,
    options,
  );
}

export function updateSambaShare(
  profileID: string,
  name: string,
  path: string,
  comment: string,
  readOnly: boolean,
  validUsers: string,
  options: ShareOptions = DEFAULT_SHARE_OPTIONS,
) {
  return getApp().UpdateSambaShare(
    profileID,
    name,
    path,
    comment,
    readOnly,
    validUsers,
    options,
  );
}
