import { expect, test } from "@playwright/test";

test.use({ viewport: { width: 390, height: 844 } });

test("home and detail render on mobile without horizontal scroll", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await expect(page.getByText("Recién salidas del horno")).toBeVisible();

  const homeOverflow = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth + 1,
  );
  expect(homeOverflow).toBe(false);

  await page.goto("/posts/nextjs-16-5-go-route-handlers");
  await expect(page.getByRole("heading", { level: 1 })).toContainText(
    "Next.js 16.5: Go Route Handlers en el App Router",
  );

  const detailOverflow = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth + 1,
  );
  expect(detailOverflow).toBe(false);
});
