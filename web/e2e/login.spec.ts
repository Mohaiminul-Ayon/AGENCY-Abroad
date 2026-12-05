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

test("privacy and terms pages work signed out (Google consent screen links)", async ({ page }) => {
  for (const [path, heading] of [["/privacy", "Privacy Policy"], ["/terms", "Terms of Service"]]) {
    await page.goto(path);
    await expect(page).toHaveURL(new RegExp(`${path}$`));
    await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
  }
  // The address comes from CONTACT_EMAIL, which differs between a reused dev server and CI.
  await expect(page.locator('a[href^="mailto:"]').first()).toBeAttached();
});

test("login screen links to privacy and terms", async ({ page }) => {
  await page.goto("/login");
  await expect(page.getByRole("link", { name: "Privacy" })).toHaveAttribute("href", "/privacy");
  await expect(page.getByRole("link", { name: "Terms" })).toHaveAttribute("href", "/terms");
});
