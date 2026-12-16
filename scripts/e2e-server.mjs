import { spawn } from "node:child_process";
import { existsSync, rmSync } from "node:fs";
import path from "node:path";

const root = process.cwd();
const port = Number(process.env.E2E_PORT ?? 3111);
const dbPath = path.join(root, "data", "e2e.db");

if (!existsSync(path.join(root, ".next"))) {
  console.error("Missing .next build. Run `pnpm build` first.");
  process.exit(1);
}

function removeDb() {
  for (const suffix of ["", "-shm", "-wal"]) {
    rmSync(`${dbPath}${suffix}`, { force: true });
  }
}

removeDb();

const child = spawn(
  process.execPath,
  ["node_modules/next/dist/bin/next", "start"],
  {
    cwd: root,
    env: {
      ...process.env,
      PORT: String(port),
      NODE_ENV: "production",
      BLOG_DB_PATH: dbPath,
      BLOG_WRITE_TOKEN: "e2e-token",
      BLOG_SITE_URL: `http://127.0.0.1:${port}`,
      // Force the isolated SQLite backend even when the shell or .env.local
      // defines a Neon/Postgres URL.
      DATABASE_URL: "",
      POSTGRES_URL: "",
      POSTGRES_PRISMA_URL: "",
      POSTGRES_URL_NON_POOLING: "",
    },
    stdio: "inherit",
  },
);

function shutdown(signal) {
  removeDb();
  if (!child.killed) {
    child.kill(signal);
  }
}

process.on("SIGTERM", () => shutdown("SIGTERM"));
process.on("SIGINT", () => shutdown("SIGINT"));
process.on("exit", removeDb);

child.on("exit", (code, signal) => {
  removeDb();
  process.exit(code ?? (signal ? 1 : 0));
});
