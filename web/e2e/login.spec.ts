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

test("desktop login shows the product pitch; phones get the card alone", async ({ page }, info) => {
  await page.goto("/login");
  const pitch = page.getByRole("heading", { level: 2, name: /autopilot/ });
  if (info.project.name === "desktop") await expect(pitch).toBeVisible();
  else await expect(pitch).toBeHidden();
});

test("installable: manifest and icons load signed out", async ({ request }) => {
  const manifest = await request.get("/manifest.webmanifest");
  expect(manifest.ok()).toBe(true);
  const json = await manifest.json();
  expect(json).toMatchObject({ name: "Agent Abroad", display: "standalone", start_url: "/" });
  for (const src of ["/icon/192", "/icon/512", "/apple-icon"]) {
    const icon = await request.get(src);
    expect(icon.ok(), src).toBe(true);
    expect(icon.headers()["content-type"]).toContain("image/png");
  }
});
