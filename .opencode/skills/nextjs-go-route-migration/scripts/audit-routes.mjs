#!/usr/bin/env node
import { existsSync, readFileSync, readdirSync } from "node:fs";
import path from "node:path";

const args = process.argv.slice(2);
const jsonOutput = args.includes("--json");
const strict = args.includes("--strict");
const help = args.includes("--help") || args.includes("-h");
const positional = args.filter((arg) => !arg.startsWith("-"));

if (help) {
  console.log(`Usage: node audit-routes.mjs [appDir] [--json] [--strict]

Scans App Router route.ts files and flags migration risks.
Exit code is 1 with --strict when a high-risk signal is found.`);
  process.exit(0);
}

const appDir = positional[0] ?? (existsSync("src/app") ? "src/app" : "app");
if (!existsSync(appDir)) {
  console.error(`App directory not found: ${appDir}`);
  process.exit(1);
}

const HTTP_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"];
const ROUTE_FILES = new Set([
  "route.ts",
  "route.tsx",
  "route.js",
  "route.jsx",
  "route.mts",
  "route.mjs",
]);

const CHECKS = [
  {
    label: "edge runtime",
    risk: "high",
    re: /export\s+const\s+runtime\s*=\s*["']edge["']/,
  },
  {
    label: "revalidate",
    risk: "high",
    re: /export\s+const\s+revalidate\b/,
  },
  {
    label: "dynamic config",
    risk: "medium",
    re: /export\s+const\s+dynamic\b/,
  },
  {
    label: "maxDuration",
    risk: "medium",
    re: /export\s+const\s+maxDuration\b/,
  },
  {
    label: "preferredRegion",
    risk: "medium",
    re: /export\s+const\s+preferredRegion\b/,
  },
  {
    label: "generateStaticParams",
    risk: "high",
    re: /\bgenerateStaticParams\b/,
  },
  {
    label: "formData",
    risk: "medium",
    re: /\.formData\s*\(/,
  },
  {
    label: "ReadableStream",
    risk: "medium",
    re: /\bReadableStream\b/,
  },
  {
    label: "after()",
    risk: "medium",
    re: /\bafter\s*\(/,
  },
  {
    label: "WebSocket",
    risk: "high",
    re: /\bWebSocket\b/,
  },
  {
    label: "cookies()",
    risk: "medium",
    re: /\bcookies\s*\(/,
  },
  {
    label: "headers()",
    risk: "low",
    re: /\bheaders\s*\(/,
  },
  {
    label: "redirect()",
    risk: "low",
    re: /\bredirect\s*\(/,
  },
  {
    label: "notFound()",
    risk: "low",
    re: /\bnotFound\s*\(/,
  },
  {
    label: "NextResponse",
    risk: "low",
    re: /\bNextResponse\b/,
  },
  {
    label: "Prisma",
    risk: "high",
    re: /from\s+["'][^"']*prisma[^"']*["']|\bprisma\./,
  },
  {
    label: "Drizzle",
    risk: "high",
    re: /from\s+["']drizzle-orm(?:\/[^"']*)?["']/,
  },
  {
    label: "Auth.js / NextAuth",
    risk: "high",
    re: /from\s+["'](?:next-auth(?:\/[^"']*)?|@auth\/[^"']+)["']/,
  },
  {
    label: "bcrypt",
    risk: "medium",
    re: /from\s+["']bcrypt(?:js)?["']/,
  },
  {
    label: "jsonwebtoken",
    risk: "medium",
    re: /from\s+["']jsonwebtoken["']/,
  },
  {
    label: "zod",
    risk: "low",
    re: /from\s+["']zod["']/,
  },
];

function walk(dir) {
  const entries = readdirSync(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    if (entry.name === "node_modules" || entry.name === ".next") {
      continue;
    }
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...walk(full));
    } else if (entry.isFile() && ROUTE_FILES.has(entry.name)) {
      files.push(full);
    }
  }
  return files;
}

function methodsOf(source) {
  const found = new Set();
  const patterns = [
    /export\s+(?:async\s+)?function\s+(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\b/g,
    /export\s+const\s+(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\s*=/g,
  ];
  for (const pattern of patterns) {
    for (const match of source.matchAll(pattern)) {
      found.add(match[1]);
    }
  }
  return HTTP_METHODS.filter((method) => found.has(method));
}

function riskRank(risk) {
  return risk === "high" ? 3 : risk === "medium" ? 2 : 1;
}

const files = walk(appDir).sort();
const routes = files.map((file) => {
  const source = readFileSync(file, "utf8");
  const signals = CHECKS.filter((check) => check.re.test(source)).map((check) => ({
    label: check.label,
    risk: check.risk,
  }));
  const risk = signals.reduce(
    (worst, signal) => (riskRank(signal.risk) > riskRank(worst) ? signal.risk : worst),
    "low",
  );
  const relativeDir = path.relative(appDir, path.dirname(file));
  const routePath =
    "/" +
    relativeDir
      .split(path.sep)
      .filter(Boolean)
      .join("/");
  return {
    file: path.relative(process.cwd(), file),
    route: routePath,
    methods: methodsOf(source),
    risk,
    signals: [...new Map(signals.map((s) => [s.label, s])).values()],
  };
});

const summary = {
  total: routes.length,
  high: routes.filter((route) => route.risk === "high").length,
  medium: routes.filter((route) => route.risk === "medium").length,
  low: routes.filter((route) => route.risk === "low").length,
};

if (jsonOutput) {
  console.log(JSON.stringify({ appDir, routes, summary }, null, 2));
} else {
  console.log(`Next.js → Go route audit`);
  console.log(`App dir: ${appDir}`);
  console.log(`Routes:  ${summary.total}`);
  console.log("");

  const headers = ["Route", "Methods", "Risk", "Signals"];
  const rows = routes.map((route) => [
    `${route.route} (${route.file})`,
    route.methods.join(", ") || "—",
    route.risk,
    route.signals.map((signal) => signal.label).join(", ") || "—",
  ]);
  const widths = headers.map((header, index) =>
    Math.max(header.length, ...rows.map((row) => row[index].length)),
  );
  const line = (cells) =>
    cells.map((cell, index) => cell.padEnd(widths[index])).join("  ");
  console.log(line(headers));
  console.log(widths.map((width) => "-".repeat(width)).join("  "));
  for (const row of rows) {
    console.log(line(row));
  }
  console.log("");
  console.log(
    `Summary: ${summary.high} high, ${summary.medium} medium, ${summary.low} low`,
  );
  if (summary.high > 0) {
    console.log(
      "High-risk routes need a redesign or should stay in TypeScript. See references/when-not-to-migrate.md.",
    );
  }
}

if (strict && summary.high > 0) {
  process.exit(1);
}
