export type MCPDataChangedEvent = {
  scope: string;
  profileId?: string;
  timestamp: string;
};

export type MCPSessionEvent = {
  scope: string;
  action: string;
  profileId?: string;
  connectedProfileIds?: string[];
  timestamp: string;
};

type RuntimeWindow = Window & {
  runtime?: {
    EventsOn?: <T = unknown>(
      eventName: string,
      callback: (data?: T) => void,
    ) => () => void;
    EventsOff?: (eventName: string) => void;
  };
};

function subscribeEvent<T>(
  eventName: string,
  handler: (data: T) => void,
): () => void {
  const rt = (window as RuntimeWindow).runtime;
  if (!rt || typeof rt.EventsOn !== "function") {
    return () => undefined;
  }
  const unsubscribe = rt.EventsOn<T>(eventName, (data) => {
    if (data !== undefined && data !== null) {
      handler(data);
    }
  });
  return () => {
    if (typeof unsubscribe === "function") {
      unsubscribe();
    } else if (typeof rt.EventsOff === "function") {
      rt.EventsOff(eventName);
    }
  };
}

export function onMCPDataChanged(
  handler: (event: MCPDataChangedEvent) => void,
): () => void {
  return subscribeEvent<MCPDataChangedEvent>("mcp:data-changed", (data) => {
    if (typeof data.scope === "string") {
      handler(data);
    }
  });
}

export function onMCPSessionChanged(
  handler: (event: MCPSessionEvent) => void,
): () => void {
  return subscribeEvent<MCPSessionEvent>("mcp:session", (data) => {
    if (typeof data.action === "string") {
      handler(data);
    }
  });
}
