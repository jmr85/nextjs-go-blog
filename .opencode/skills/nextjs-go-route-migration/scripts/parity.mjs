#!/usr/bin/env node
import { readFileSync } from "node:fs";

const args = process.argv.slice(2);
const help = args.includes("--help") || args.includes("-h");

function valueOf(flag) {
  const index = args.indexOf(flag);
  return index >= 0 ? args[index + 1] : undefined;
}

const oldBase = valueOf("--old");
const newBase = valueOf("--new");
const manifestPath = valueOf("--manifest");
const ignore = new Set(
  (valueOf("--ignore") ?? "id,createdAt,updatedAt")
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean),
);
const compareCookies = args.includes("--compare-cookies");
const verbose = args.includes("--verbose");

if (help || !oldBase || !newBase || !manifestPath) {
  console.log(`Usage: node parity.mjs --old <url> --new <url> --manifest <file> [options]

Options:
  --ignore a,b,c        JSON fields to ignore (default: id,createdAt,updatedAt)
  --compare-cookies     Compare Set-Cookie headers (attribute order is normalized)
  --verbose             Print bodies for mismatches

Manifest:
  [
    { "name": "list", "method": "GET", "path": "/api/posts?limit=2" },
    {
      "name": "create",
      "method": "POST",
      "path": "/api/posts",
      "headers": { "Authorization": "Bearer test" },
      "body": { "title": "Hello", "body": "World" },
      "status": 201
    }
  ]`);
  process.exit(help ? 0 : 1);
}

const cases = JSON.parse(readFileSync(manifestPath, "utf8"));
if (!Array.isArray(cases)) {
  console.error("Manifest must be a JSON array.");
  process.exit(1);
}

function normalize(value, ignored) {
  if (Array.isArray(value)) {
    return value.map((item) => normalize(item, ignored));
  }
  if (value && typeof value === "object") {
    const result = {};
    for (const key of Object.keys(value).sort()) {
      if (ignored.has(key)) {
        continue;
      }
      result[key] = normalize(value[key], ignored);
    }
    return result;
  }
  return value;
}

function contentType(headers) {
  return (headers.get("content-type") ?? "").split(";")[0].trim().toLowerCase();
}

function normalizeCookie(cookie) {
  return cookie
    .split(";")
    .map((part) => part.trim())
    .sort()
    .join("; ");
}

async function call(base, test) {
  const headers = { ...(test.headers ?? {}) };
  let body;
  if (test.body !== undefined) {
    if (typeof test.body === "string") {
      body = test.body;
    } else {
      body = JSON.stringify(test.body);
      headers["Content-Type"] ??= "application/json";
    }
  }

  const response = await fetch(`${base.replace(/\/$/, "")}${test.path}`, {
    method: test.method ?? "GET",
    headers,
    body,
    redirect: "manual",
  });
  const text = await response.text();
  let json;
  try {
    json = text ? JSON.parse(text) : undefined;
  } catch {
    json = undefined;
  }

  return {
    status: response.status,
    contentType: contentType(response.headers),
    location: response.headers.get("location"),
    cookies: response.headers.getSetCookie?.() ?? [],
    text,
    json,
  };
}

function diff(name, oldResult, newResult) {
  const problems = [];
  if (oldResult.status !== newResult.status) {
    problems.push(`status: old=${oldResult.status} new=${newResult.status}`);
  }
  if (oldResult.contentType !== newResult.contentType) {
    problems.push(
      `content-type: old=${oldResult.contentType || "—"} new=${newResult.contentType || "—"}`,
    );
  }
  if ((oldResult.location ?? "") !== (newResult.location ?? "")) {
    problems.push(
      `location: old=${oldResult.location ?? "—"} new=${newResult.location ?? "—"}`,
    );
  }

  if (oldResult.json !== undefined || newResult.json !== undefined) {
    const oldJson = JSON.stringify(normalize(oldResult.json, ignore));
    const newJson = JSON.stringify(normalize(newResult.json, ignore));
    if (oldJson !== newJson) {
      problems.push("json body differs");
      if (verbose) {
        problems.push(`  old: ${oldJson}`);
        problems.push(`  new: ${newJson}`);
      }
    }
  } else if (oldResult.text !== newResult.text) {
    problems.push("text body differs");
    if (verbose) {
      problems.push(`  old: ${oldResult.text.slice(0, 500)}`);
      problems.push(`  new: ${newResult.text.slice(0, 500)}`);
    }
  }

  if (compareCookies) {
    const oldCookies = oldResult.cookies.map(normalizeCookie).sort();
    const newCookies = newResult.cookies.map(normalizeCookie).sort();
    if (JSON.stringify(oldCookies) !== JSON.stringify(newCookies)) {
      problems.push(`set-cookie differs: old=${oldCookies.join(" | ")} new=${newCookies.join(" | ")}`);
    }
  }

  return problems;
}

let failures = 0;
for (const test of cases) {
  const name = test.name ?? `${test.method ?? "GET"} ${test.path}`;
  try {
    const [oldResult, newResult] = await Promise.all([
      call(oldBase, test),
      call(newBase, test),
    ]);
    const problems = diff(name, oldResult, newResult);
    if (problems.length > 0) {
      failures += 1;
      console.log(`FAIL ${name}`);
      for (const problem of problems) {
        console.log(`  - ${problem}`);
      }
    } else {
      console.log(`PASS ${name}`);
    }
  } catch (error) {
    failures += 1;
    console.log(`FAIL ${name}`);
    console.log(`  - ${error instanceof Error ? error.message : String(error)}`);
  }
}

console.log("");
console.log(`${cases.length - failures}/${cases.length} cases matched`);
if (failures > 0) {
  process.exit(1);
}
