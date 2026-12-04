import { test, expect } from "@playwright/test";

// Web 版示例加载后，MyGo 的 wasm 后端会在 #mygo 里挂一张全屏画布。
test("gallery mounts a full-page canvas", async ({ page }) => {
  await page.goto("/");
  const canvas = page.locator("#mygo canvas");
  await expect(canvas).toBeVisible({ timeout: 30_000 });
  await expect.poll(() => canvas.evaluate((c) => (c as HTMLCanvasElement).width)).toBeGreaterThan(0);
});
