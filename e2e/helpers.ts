import { expect, type Page } from "@playwright/test";

export const E2E_TOKEN = "e2e-token";

export function uniqueSlug(prefix: string): string {
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
}

export async function loginAdmin(page: Page): Promise<void> {
  await page.goto("/admin");
  await page.getByLabel("Token de escritura").fill(E2E_TOKEN);
  await page.getByRole("button", { name: "Guardar token" }).click();
  await expect(page.getByRole("status")).toContainText("Token guardado");
  await expect(
    page.getByText("Next.js 16.5: Go Route Handlers en el App Router").first(),
  ).toBeVisible();
}
