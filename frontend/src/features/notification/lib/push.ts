import { api } from "../../../shared/api/client";

const STORAGE_KEY = "pjj.push_subscription_id";

function decodeKey(base64: string): Uint8Array<ArrayBuffer> {
  const padded = `${base64}${"=".repeat((4 - (base64.length % 4)) % 4)}`
    .replace(/-/g, "+")
    .replace(/_/g, "/");
  const raw = atob(padded);
  const bytes = new Uint8Array(new ArrayBuffer(raw.length));
  for (let i = 0; i < raw.length; i += 1) {
    bytes[i] = raw.charCodeAt(i);
  }
  return bytes;
}

export function pushSupported(): boolean {
  return "serviceWorker" in navigator && "PushManager" in window && "Notification" in window;
}

export async function currentSubscription(): Promise<PushSubscription | null> {
  if (!pushSupported()) {
    return null;
  }
  const registration = await navigator.serviceWorker.ready;
  return registration.pushManager.getSubscription();
}

export async function enablePush(vapidPublicKey: string): Promise<boolean> {
  const permission = await Notification.requestPermission();
  if (permission !== "granted") {
    return false;
  }
  const registration = await navigator.serviceWorker.ready;
  const subscription =
    (await registration.pushManager.getSubscription()) ??
    (await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: decodeKey(vapidPublicKey),
    }));
  const json = subscription.toJSON();
  const saved = await api.post<{ id: string }>("/push-subscriptions", {
    endpoint: subscription.endpoint,
    keys: { p256dh: json.keys?.p256dh ?? "", auth: json.keys?.auth ?? "" },
  });
  localStorage.setItem(STORAGE_KEY, saved.id);
  return true;
}

export async function disablePush(): Promise<void> {
  const id = localStorage.getItem(STORAGE_KEY);
  if (id) {
    await api.delete(`/push-subscriptions/${id}`).catch(() => undefined);
    localStorage.removeItem(STORAGE_KEY);
  }
  const subscription = await currentSubscription();
  await subscription?.unsubscribe();
}
