import { expect, test } from "@playwright/test";

test("signed-out visitors are sent to the login screen", async ({ page }) => {
  await page.goto("/");
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Continue with Google" })).toBeVisible();
});

test("language switch changes UI text to Bangla", async ({ page }) => {
  await page.goto("/login");
  await page.getByRole("radio", { name: "বাং" }).click();
  await expect(page.getByRole("heading", { name: "সাইন ইন" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("lang", "bn");
});
