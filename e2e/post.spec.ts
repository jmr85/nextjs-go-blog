import { expect, test } from "@playwright/test";

test("renders post detail with markdown and code", async ({ page }) => {
  await page.goto("/posts/nextjs-16-5-go-route-handlers");

  await expect(page.getByRole("heading", { level: 1 })).toContainText(
    "Next.js 16.5: Go Route Handlers en el App Router",
  );
  await expect(page.getByText("API: Go", { exact: true })).toBeVisible();
  await expect(page.locator("pre").first()).toContainText("package route");
  await expect(page.getByRole("link", { name: "#nextjs" })).toBeVisible();
});

test("unknown slug returns the 404 page", async ({ page }) => {
  const response = await page.goto("/posts/no-existe-e2e");

  expect(response?.status()).toBe(404);
  await expect(
    page.getByRole("heading", { name: "Esta página no existe." }),
  ).toBeVisible();
});
