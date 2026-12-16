import { expect, test } from "@playwright/test";

test("home renders seeded posts", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toContainText(
    "Un blog con la API en",
  );
  await expect(page.getByText("Recién salidas del horno")).toBeVisible();
  await expect(
    page.getByRole("link", {
      name: "Next.js 16.5: Go Route Handlers en el App Router",
    }),
  ).toBeVisible();
  await expect(page.locator('a[href="/rss.xml"]').first()).toBeVisible();
});

test("search filters posts", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("textbox", { name: "Buscar posts" }).fill("SQLite");
  await page.getByRole("button", { name: "Buscar" }).click();

  await expect(page).toHaveURL(/\?q=SQLite/);
  await expect(
    page.getByRole("link", {
      name: /SQLite pure-Go: CGO deshabilitado sin drama/,
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: /Cuándo NO migrar una ruta a Go/ }),
  ).toHaveCount(0);
});

test("tag filter and empty state", async ({ page }) => {
  await page.goto("/");
  await page.locator('a[href="/?tag=nextjs"]').click();

  await expect(page).toHaveURL(/\?tag=nextjs/);
  await expect(
    page.getByRole("link", {
      name: "Next.js 16.5: Go Route Handlers en el App Router",
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: /SQLite pure-Go/ }),
  ).toHaveCount(0);

  await page.getByRole("textbox", { name: "Buscar posts" }).fill("zzzz-no-existe-e2e");
  await page.getByRole("button", { name: "Buscar" }).click();

  await expect(page.getByText("No hay posts con ese filtro.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Ver todos los posts" })).toBeVisible();
});
