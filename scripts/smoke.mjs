import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { existsSync, rmSync } from "node:fs";
import path from "node:path";

const port = Number(process.env.SMOKE_PORT ?? 3107);
const baseUrl = `http://127.0.0.1:${port}`;
const dbPath = path.join(process.cwd(), "data", "smoke.db");
const postgresUrl = process.env.SMOKE_DATABASE_URL;
const token = "smoke-token";

if (!existsSync(path.join(process.cwd(), ".next"))) {
  console.error("Missing .next build. Run `pnpm build` first.");
  process.exit(1);
}

if (postgresUrl) {
  console.log("Smoke test backend: Postgres (SMOKE_DATABASE_URL)");
} else {
  console.log("Smoke test backend: SQLite (temporary file)");
  for (const suffix of ["", "-shm", "-wal"]) {
    rmSync(`${dbPath}${suffix}`, { force: true });
  }
}

const serverEnv = {
  ...process.env,
  PORT: String(port),
  BLOG_WRITE_TOKEN: token,
  BLOG_SITE_URL: baseUrl,
};

if (postgresUrl) {
  serverEnv.DATABASE_URL = postgresUrl;
  delete serverEnv.BLOG_DB_PATH;
  delete serverEnv.POSTGRES_URL;
  delete serverEnv.POSTGRES_PRISMA_URL;
  delete serverEnv.POSTGRES_URL_NON_POOLING;
} else {
  // Force SQLite even if the shell or .env.local defines a Postgres URL.
  serverEnv.DATABASE_URL = "";
  serverEnv.POSTGRES_URL = "";
  serverEnv.POSTGRES_PRISMA_URL = "";
  serverEnv.POSTGRES_URL_NON_POOLING = "";
  serverEnv.BLOG_DB_PATH = dbPath;
}

const server = spawn(
  process.execPath,
  ["node_modules/next/dist/bin/next", "start"],
  {
    cwd: process.cwd(),
    env: serverEnv,
    stdio: ["ignore", "pipe", "pipe"],
  },
);

let logs = "";
server.stdout.on("data", (chunk) => {
  logs += chunk.toString();
});
server.stderr.on("data", (chunk) => {
  logs += chunk.toString();
});

async function waitForHealth() {
  const deadline = Date.now() + 30_000;
  while (Date.now() < deadline) {
    try {
      const response = await fetch(`${baseUrl}/api/health`);
      if (response.ok) {
        return;
      }
    } catch {
      // Server not ready yet.
    }
    await new Promise((resolve) => setTimeout(resolve, 400));
  }
  throw new Error("Server did not become ready in 30s");
}

async function json(pathname, init) {
  const response = await fetch(`${baseUrl}${pathname}`, init);
  const body = response.status === 204 ? null : await response.json();
  return { response, body };
}

function auth(tokenValue = token) {
  return { Authorization: `Bearer ${tokenValue}` };
}

let createdSlug = "";

try {
  await waitForHealth();

  const health = await json("/api/health");
  assert.equal(health.response.status, 200);
  assert.equal(health.body.runtime, "go");
  assert.equal(health.body.database, "ok");

  const list = await json("/api/posts?limit=10");
  assert.equal(list.response.status, 200);
  assert.ok(Array.isArray(list.body.posts));
  assert.ok(list.body.posts.length > 0, "expected seeded posts");

  const first = list.body.posts[0];
  const detail = await json(`/api/posts/${first.slug}`);
  assert.equal(detail.response.status, 200);
  assert.equal(detail.body.post.slug, first.slug);

  const missing = await json("/api/posts/does-not-exist");
  assert.equal(missing.response.status, 404);

  const invalidLimit = await json("/api/posts?limit=0");
  assert.equal(invalidLimit.response.status, 400);

  const unauthorized = await json("/api/posts", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ title: "Nope", body: "x" }),
  });
  assert.equal(unauthorized.response.status, 401);

  createdSlug = `smoke-post-${Date.now()}`;
  const created = await json("/api/posts", {
    method: "POST",
    headers: { "Content-Type": "application/json", ...auth() },
    body: JSON.stringify({
      title: "Smoke post",
      slug: createdSlug,
      excerpt: "Created by scripts/smoke.mjs",
      body: "## Smoke\n\nThis post is created by the smoke test.",
      tags: ["smoke", "go"],
      published: true,
    }),
  });
  assert.equal(created.response.status, 201);
  assert.equal(created.body.post.slug, createdSlug);

  const adminList = await json("/api/posts?all=1&limit=100", {
    headers: auth(),
  });
  assert.equal(adminList.response.status, 200);
  assert.ok(adminList.body.posts.some((post) => post.slug === createdSlug));

  const patched = await json(`/api/posts/${createdSlug}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...auth() },
    body: JSON.stringify({ title: "Smoke post updated" }),
  });
  assert.equal(patched.response.status, 200);
  assert.equal(patched.body.post.title, "Smoke post updated");

  const tags = await json("/api/tags");
  assert.equal(tags.response.status, 200);
  assert.ok(tags.body.tags.some((tag) => tag.name === "smoke"));

  const rss = await fetch(`${baseUrl}/rss.xml`);
  assert.equal(rss.status, 200);
  assert.match(rss.headers.get("content-type") ?? "", /application\/rss\+xml/);
  assert.match(await rss.text(), /<rss/);

  const options = await fetch(`${baseUrl}/api/posts`, { method: "OPTIONS" });
  assert.equal(options.status, 204);
  assert.match(options.headers.get("allow") ?? "", /GET/);
  assert.match(options.headers.get("allow") ?? "", /POST/);

  const head = await fetch(`${baseUrl}/api/posts`, { method: "HEAD" });
  assert.equal(head.status, 200);

  const deleted = await fetch(`${baseUrl}/api/posts/${createdSlug}`, {
    method: "DELETE",
    headers: auth(),
  });
  assert.equal(deleted.status, 204);

  const gone = await json(`/api/posts/${createdSlug}`);
  assert.equal(gone.response.status, 404);

  console.log("Smoke test passed:");
  console.log("  health, list, detail, 404, validation, auth");
  console.log("  create, admin list, patch, tags, RSS, OPTIONS, HEAD, delete");
} catch (error) {
  console.error("Smoke test failed:", error);
  console.error("\n--- server output ---\n");
  console.error(logs);
  process.exitCode = 1;
} finally {
  server.kill("SIGTERM");
  await new Promise((resolve) => {
    const timer = setTimeout(resolve, 3_000);
    server.once("exit", () => {
      clearTimeout(timer);
      resolve();
    });
  });
  if (!postgresUrl) {
    for (const suffix of ["", "-shm", "-wal"]) {
      rmSync(`${dbPath}${suffix}`, { force: true });
    }
  }
}
