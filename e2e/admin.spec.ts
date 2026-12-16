import { expect, test } from "@playwright/test";

import { E2E_TOKEN, loginAdmin, uniqueSlug } from "./helpers";

test.describe.configure({ mode: "serial" });

test("requires a valid token before listing drafts", async ({ page }) => {
  await page.goto("/admin");

  const authError = page
    .getByRole("alert")
    .filter({ hasText: "Missing or invalid bearer token" });

  await expect(authError).toBeVisible();

  await page.getByLabel("Token de escritura").fill("wrong-token");
  await page.getByRole("button", { name: "Guardar token" }).click();
  await expect(authError).toBeVisible();

  await page.getByLabel("Token de escritura").fill(E2E_TOKEN);
  await page.getByRole("button", { name: "Guardar token" }).click();
  await expect(page.getByRole("status")).toContainText("Token guardado");
  await expect(
    page.getByText("Next.js 16.5: Go Route Handlers en el App Router").first(),
  ).toBeVisible();
});

test("creates, edits and deletes a post", async ({ page, request }) => {
  const slug = uniqueSlug("e2e-admin");
  const title = "Post E2E";
  const updatedTitle = "Post E2E actualizado";

  await loginAdmin(page);

  try {
    await page.getByLabel("Título").fill(title);
    await page.getByLabel("Slug").fill(slug);
    await page.getByLabel("Resumen").fill("Resumen E2E");
    await page
      .getByLabel("Contenido (Markdown)")
      .fill("## Hola E2E\n\nContenido de prueba.");
    await page.getByLabel("Tags").fill("e2e, test");
    await page.getByRole("button", { name: "Crear post" }).click();

    await expect(page.getByRole("status")).toContainText("Post creado.");
    await expect(page.getByTestId(`admin-post-${slug}`)).toBeVisible();

    await page.goto(`/posts/${slug}`);
    await expect(
      page.getByRole("heading", { level: 1, name: title }),
    ).toBeVisible();

    await loginAdmin(page);

    await page
      .getByTestId(`admin-post-${slug}`)
      .getByRole("button", { name: "Editar" })
      .click();
    await expect(
      page.getByRole("heading", { name: "Editar post" }),
    ).toBeVisible();
    await page.getByLabel("Título").fill(updatedTitle);
    await page.getByRole("button", { name: "Guardar cambios" }).click();

    await expect(page.getByRole("status")).toContainText("Post actualizado.");
    await expect(page.getByTestId(`admin-post-${slug}`)).toContainText(
      updatedTitle,
    );

    page.once("dialog", (dialog) => dialog.accept());
    await page
      .getByTestId(`admin-post-${slug}`)
      .getByRole("button", { name: "Borrar" })
      .click();

    await expect(page.getByRole("status")).toContainText("Post borrado.");
    await expect(page.getByTestId(`admin-post-${slug}`)).toHaveCount(0);

    const response = await request.get(`/api/posts/${slug}`);
    expect(response.status()).toBe(404);
  } finally {
    await request.delete(`/api/posts/${slug}`, {
      headers: { Authorization: `Bearer ${E2E_TOKEN}` },
    });
  }
});
