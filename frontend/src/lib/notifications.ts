import {
  SendNotification,
  type NotificationOptions,
} from "../../wailsjs/runtime/runtime";
import { recordAppEvent } from "../sshApi";

type RuntimeWindow = Window & {
  runtime?: {
    SendNotification?: unknown;
  };
};

export function sendNativeNotification(options: NotificationOptions): void {
  const sender = (window as RuntimeWindow).runtime?.SendNotification;
  if (typeof sender !== "function") {
    return;
  }
  try {
    void SendNotification(options).catch((error: unknown) => {
      const detail = error instanceof Error ? error.message : String(error);
      void recordAppEvent(
        "error",
        "log.nativeNotificationFailed",
        detail,
      ).catch((logErr: unknown) => {
        console.warn("Failed to log notification error:", logErr);
      });
    });
  } catch (error) {
    const detail = error instanceof Error ? error.message : String(error);
    void recordAppEvent(
      "error",
      "log.nativeNotificationFailed",
      detail,
    ).catch((logErr: unknown) => {
      console.warn("Failed to log notification error:", logErr);
    });
  }
}
