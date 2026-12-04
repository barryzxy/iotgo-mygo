import { defineConfig } from "@playwright/test";

// e2e 起本地 wasm 服务器，只验一件事：页面确实挂出了全屏画布——Web 版没白屏的
// 最低保证。组件是否画对靠肉眼看，不在 CI 里逐像素断言（见 AGENTS.md 的视觉策略）。
export default defineConfig({
  testDir: "./e2e",
  timeout: 60_000,
  use: { baseURL: "http://localhost:8790" },
  webServer: {
    command: "node serve.mjs",
    port: 8790,
    reuseExistingServer: !process.env.CI,
  },
});
