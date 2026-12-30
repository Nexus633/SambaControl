export type SSHAgentKey = {
  type: string;
  fingerprint: string;
  comment?: string;
};

export type SSHAgentStatus = {
  available: boolean;
  source?: string;
  keyCount: number;
  keys: SSHAgentKey[];
};

type AgentWindow = Window & {
  go?: { main?: { App?: { GetSSHAgentStatus?: () => Promise<SSHAgentStatus> } } };
};

export function getSSHAgentStatus(): Promise<SSHAgentStatus> {
  const app = (window as AgentWindow).go?.main?.App;
  if (!app?.GetSSHAgentStatus) {
    return Promise.resolve({ available: false, keyCount: 0, keys: [] });
  }
  return app.GetSSHAgentStatus();
}