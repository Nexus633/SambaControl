import type { HostFacts, WailsApp } from "./models/sambaApi";

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

export const HOST_FACTS_UPDATED_EVENT = "sambacontrol:host-facts-updated";

export type HostFactsUpdatedDetail = {
  profileID: string;
  facts: HostFacts;
};

export async function allowSambaFirewall(
  profileID: string,
): Promise<HostFacts> {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app || typeof app.AllowSambaFirewall !== "function") {
    throw new Error("desktop-app-required");
  }
  const facts = await app.AllowSambaFirewall(profileID);
  window.dispatchEvent(
    new CustomEvent<HostFactsUpdatedDetail>(HOST_FACTS_UPDATED_EVENT, {
      detail: { profileID, facts },
    }),
  );
  return facts;
}

export async function removeSambaFirewall(
  profileID: string,
): Promise<HostFacts> {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app || typeof app.RemoveSambaFirewall !== "function") {
    throw new Error("desktop-app-required");
  }
  const facts = await app.RemoveSambaFirewall(profileID);
  window.dispatchEvent(
    new CustomEvent<HostFactsUpdatedDetail>(HOST_FACTS_UPDATED_EVENT, {
      detail: { profileID, facts },
    }),
  );
  return facts;
}
