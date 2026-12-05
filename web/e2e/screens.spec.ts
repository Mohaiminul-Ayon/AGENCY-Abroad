import { test } from "@playwright/test";

// Not an assertion test: saves screenshots for visual review (run with SCREENSHOTS=1).
test.skip(!process.env.SCREENSHOTS, "screenshots only on demand");

for (const theme of ["dark", "light"] as const) {
  test(`login ${theme}`, async ({ page }) => {
    await page.addInitScript((t) => localStorage.setItem("theme", t), theme);
    await page.goto("/login");
    await page.waitForTimeout(800);
    await page.screenshot({ path: `test-results/login-${theme}-${test.info().project.name}.png` });
  });
}
