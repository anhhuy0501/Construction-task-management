import { test, expect, type Page } from "@playwright/test";

test.use({ launchOptions: { executablePath: process.env.CHROMIUM_PATH } });
test("manager and crew complete an inspection", async ({
  browser,
  page: manager,
}) => {
  const url = process.env.DEMO_URL || "http://127.0.0.1:8080";
  const crew = await browser.newPage({ viewport: { width: 390, height: 844 } });
  const button = (page: Page, name: string) =>
    page.getByRole("button", { name, exact: true });
  async function login(page: Page, token: string) {
    await page.goto(url);
    await page.getByLabel("Access token").fill(token);
    await button(page, "Open board").click();
  }
  await login(manager, "invalid");
  await expect(manager.getByRole("alert")).toContainText("Invalid");
  await login(manager, process.env.MANAGER_TOKEN!);
  // Simulate a dropped stream and hold the reconnect until a change is missed.
  let resume!: () => void;
  const offline = new Promise<void>((resolve) => {
    resume = resolve;
  });
  let first = true;
  await crew.route("**/events", async (route) => {
    if (first) {
      first = false;
      await route.fulfill({
        contentType: "text/event-stream",
        body: "data: ready\n\n",
      });
      return;
    }
    await offline;
    await route.continue();
  });
  await login(crew, process.env.CREW_TOKEN!);
  await expect(crew.getByText("Task board")).toBeVisible();
  await expect(button(crew, "New task")).toHaveCount(0);
  await expect(crew.getByText("Reconnecting to live updates…")).toBeVisible();
  const name = "Door frame " + Date.now();
  await button(manager, "New task").click();
  await manager.getByLabel("Description").fill(name);
  await manager.getByLabel("Location").fill("Level 3");
  await manager.getByLabel("Crew ID").fill(process.env.CREW_ID!);
  await manager.getByLabel("Due date").fill("2027-01-15");
  await button(manager, "Create task").click();
  const version = (page: Page, n: number) =>
    expect(page.locator("dialog small")).toContainText("v" + n);
  await version(manager, 1);
  await expect(crew.getByText("Reconnecting to live updates…")).toBeVisible();
  resume();
  await crew.locator(".card").filter({ hasText: name }).click();
  await version(crew, 1);
  await button(crew, "Start work").click();
  await version(crew, 2);
  await button(crew, "Submit for inspection").click();
  await version(crew, 3);
  await version(manager, 3);
  await manager.getByLabel("Correction reason").fill("Realign frame");
  await button(manager, "Request correction").click();
  await version(manager, 4);
  await version(crew, 4);
  await button(crew, "Submit for inspection").click();
  await version(crew, 5);
  await version(manager, 5);
  await button(manager, "Approve").click();
  await expect(manager.locator("dialog small")).toContainText("Done · v6");
  await expect(manager.locator(".event")).toHaveCount(6);
  await expect(manager.locator(".event").nth(3)).toContainText("Realign frame");
  await version(crew, 6);
  await expect(crew.locator(".event")).toHaveCount(6);
  await crew.close();
});
