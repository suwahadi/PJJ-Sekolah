import { clearStores } from "./idb";

const PRIVATE_CACHES = ["materials"];

export async function clearLocalData() {
  const tasks: Promise<unknown>[] = [clearStores()];
  if (typeof caches !== "undefined") {
    tasks.push(...PRIVATE_CACHES.map((name) => caches.delete(name)));
  }
  await Promise.allSettled(tasks);
}
