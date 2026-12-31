// Keeps recordings in the browser until the server has them, so that losing the
// connection or closing the page doesn't lose what was said.

export interface StoredRecording {
  id: string
  audio: Blob
  createdAt: string
}

const DB_NAME = 'planner'
const STORE_NAME = 'recordings'

function open(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => req.result.createObjectStore(STORE_NAME, { keyPath: 'id' })
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  })
}

async function run<T>(mode: IDBTransactionMode, fn: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const db = await open()
  try {
    return await new Promise<T>((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, mode)
      const req = fn(tx.objectStore(STORE_NAME))
      tx.oncomplete = () => resolve(req.result)
      tx.onerror = () => reject(tx.error)
      tx.onabort = () => reject(tx.error)
    })
  } finally {
    db.close()
  }
}

export const recordingStorage = {
  async list(): Promise<StoredRecording[]> {
    return run('readonly', (store) => store.getAll() as IDBRequest<StoredRecording[]>)
  },

  async save(recording: StoredRecording): Promise<void> {
    await run('readwrite', (store) => store.put(recording))
  },

  async remove(id: string): Promise<void> {
    await run('readwrite', (store) => store.delete(id))
  },
}
