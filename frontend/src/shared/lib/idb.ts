const DB_NAME = "pjj";
const DB_VERSION = 1;
export const ANSWER_STORE = "pending_answers";
export const EVENT_STORE = "pending_events";

type Keyed = { key: string };

let opening: Promise<IDBDatabase> | null = null;
const memory = new Map<string, Map<string, unknown>>();

function memoryStore(store: string): Map<string, unknown> {
  let entries = memory.get(store);
  if (!entries) {
    entries = new Map();
    memory.set(store, entries);
  }
  return entries;
}

function createStores(db: IDBDatabase) {
  for (const name of [ANSWER_STORE, EVENT_STORE]) {
    if (!db.objectStoreNames.contains(name)) {
      db.createObjectStore(name, { keyPath: "key" });
    }
  }
}

export function openDatabase(): Promise<IDBDatabase> {
  if (!opening) {
    const attempt = new Promise<IDBDatabase>((resolve, reject) => {
      if (typeof indexedDB === "undefined") {
        reject(new Error("indexeddb unavailable"));
        return;
      }
      let req: IDBOpenDBRequest;
      try {
        req = indexedDB.open(DB_NAME, DB_VERSION);
      } catch (error) {
        reject(error instanceof Error ? error : new Error(String(error)));
        return;
      }
      req.onupgradeneeded = () => createStores(req.result);
      req.onsuccess = () => {
        const db = req.result;
        db.onversionchange = () => {
          db.close();
          opening = null;
        };
        db.onclose = () => {
          opening = null;
        };
        resolve(db);
      };
      req.onerror = () => reject(req.error ?? new Error("indexeddb open failed"));
    });
    attempt.catch(() => {
      if (opening === attempt) {
        opening = null;
      }
    });
    opening = attempt;
  }
  return opening;
}

export async function closeDatabaseForTests(): Promise<void> {
  if (opening) {
    const db = await opening.catch(() => null);
    db?.close();
  }
  opening = null;
  memory.clear();
}

async function database(): Promise<IDBDatabase | null> {
  try {
    return await openDatabase();
  } catch {
    return null;
  }
}

function run<T>(
  db: IDBDatabase,
  store: string,
  mode: IDBTransactionMode,
  action: (objects: IDBObjectStore) => IDBRequest<T>,
): Promise<T> {
  return new Promise((resolve, reject) => {
    const tx = db.transaction(store, mode);
    const req = action(tx.objectStore(store));
    tx.oncomplete = () => resolve(req.result);
    tx.onerror = () => reject(tx.error ?? req.error ?? new Error("indexeddb transaction failed"));
    tx.onabort = () => reject(tx.error ?? new Error("indexeddb transaction aborted"));
  });
}

export async function putRecord<T extends Keyed>(store: string, value: T): Promise<void> {
  const db = await database();
  if (db) {
    try {
      await run(db, store, "readwrite", (objects) => objects.put(value));
      memoryStore(store).delete(value.key);
      return;
    } catch {
      memoryStore(store).set(value.key, value);
      return;
    }
  }
  memoryStore(store).set(value.key, value);
}

export async function deleteRecord(store: string, key: string): Promise<void> {
  memoryStore(store).delete(key);
  const db = await database();
  if (db) {
    await run(db, store, "readwrite", (objects) => objects.delete(key)).catch(() => undefined);
  }
}

export async function allRecords<T extends Keyed>(store: string): Promise<T[]> {
  const fallback = [...memoryStore(store).values()] as T[];
  const db = await database();
  if (!db) {
    return fallback;
  }
  const stored = await run(db, store, "readonly", (objects) => objects.getAll() as IDBRequest<T[]>).catch(
    () => [] as T[],
  );
  const keys = new Set(fallback.map((item) => item.key));
  return [...stored.filter((item) => !keys.has(item.key)), ...fallback];
}

export async function clearStores(): Promise<void> {
  memory.clear();
  const db = await database();
  if (db) {
    for (const store of [ANSWER_STORE, EVENT_STORE]) {
      await run(db, store, "readwrite", (objects) => objects.clear()).catch(() => undefined);
    }
  }
}
