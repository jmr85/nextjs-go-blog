import { spawnSync } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";

function escapeXml(value) {
  return value.replace(/[<>&'"]/g, (char) => {
    switch (char) {
      case "<":
        return "&lt;";
      case ">":
        return "&gt;";
      case "&":
        return "&amp;";
      case "'":
        return "&apos;";
      default:
        return "&quot;";
    }
  });
}

const started = Date.now();
const result = spawnSync(process.execPath, ["scripts/smoke.mjs"], {
  env: process.env,
  stdio: "inherit",
});
const duration = ((Date.now() - started) / 1000).toFixed(3);
const failed = result.status !== 0;
const message = failed
  ? result.error?.message ?? "Smoke HTTP test failed; see the console output above."
  : "";

const xml = `<?xml version="1.0" encoding="UTF-8"?>
<testsuite name="smoke.http" tests="1" failures="${failed ? 1 : 0}" errors="0" skipped="0" time="${duration}">
  <testcase classname="smoke.http" name="HTTP API end-to-end against next start" time="${duration}">
${failed ? `    <failure message="Smoke test failed">${escapeXml(message)}</failure>\n` : ""}  </testcase>
</testsuite>
`;

const resultsDir = path.join(process.cwd(), "allure-results");
mkdirSync(resultsDir, { recursive: true });
writeFileSync(path.join(resultsDir, "junit-smoke.xml"), xml);
process.exit(result.status ?? 1);
