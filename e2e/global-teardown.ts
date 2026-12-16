import { rmSync } from "node:fs";
import path from "node:path";

export default function globalTeardown(): void {
  const dbPath = path.join(process.cwd(), "data", "e2e.db");
  for (const suffix of ["", "-shm", "-wal"]) {
    try {
      rmSync(`${dbPath}${suffix}`, { force: true });
    } catch {
      // Best effort: the web server should already be stopped.
    }
  }
}
