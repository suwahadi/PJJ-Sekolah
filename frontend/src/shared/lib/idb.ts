const DB_NAME = "pjj";
const DB_VERSION = 1;
export const ANSWER_STORE = "pending_answers";
export const EVENT_STORE = "pending_events";

let opening: Promise<IDBDatabase> | null = null;

export function openDatabase(): Promise<IDBDatabase> {
  if (!opening) {
    opening = new Promise((resolve, reject) => {
      const req = indexedDB.open(DB_NAME, DB_VERSION);
      req.onupgradeneeded = () => {
        const db = req.result;
        if (!db.objectStoreNames.contains(ANSWER_STORE)) {
          db.createObjectStore(ANSWER_STORE, { keyPath: "key" });
        }
        if (!db.objectStoreNames.contains(EVENT_STORE)) {
          db.createObjectStore(EVENT_STORE, { keyPath: "key" });
        }
      };
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => reject(req.error);
    });
  }
  return opening;
}

export async function closeDatabaseForTests(): Promise<void> {
  if (opening) {
    const db = await opening.catch(() => null);
    db?.close();
  }
  opening = null;
}

function wrap<T>(req: IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

export async function putRecord<T>(store: string, value: T): Promise<void> {
  const db = await openDatabase();
  await wrap(db.transaction(store, "readwrite").objectStore(store).put(value));
}

export async function deleteRecord(store: string, key: string): Promise<void> {
  const db = await openDatabase();
  await wrap(db.transaction(store, "readwrite").objectStore(store).delete(key));
}

export async function allRecords<T>(store: string): Promise<T[]> {
  const db = await openDatabase();
  return wrap(db.transaction(store, "readonly").objectStore(store).getAll() as IDBRequest<T[]>);
}
