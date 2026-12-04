// 把 examples/demo 交叉编译成 web/main.wasm，并从 GOROOT 拷来 wasm_exec.js。
//
// 为什么自己拼这一步而不叫 mygo build：mygo build 面向原生桌面产物，Web 这层
// 只是「GOOS=js GOARCH=wasm go build + 一个静态宿主」。放这里，CI 和本地一条命令
// 就能出可部署的三件套：index.html、wasm_exec.js、main.wasm。
// 路径按脚本自身位置算，npm（cwd=web）与仓库根直接 node 调用都对。
import { execFileSync } from "node:child_process";
import { copyFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url)); // web/
const repo = join(here, "..");

const goroot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim();
copyFileSync(join(goroot, "lib", "wasm", "wasm_exec.js"), join(here, "wasm_exec.js"));

execFileSync("go", ["build", "-o", join(here, "main.wasm"), "./examples/demo"], {
  cwd: repo,
  env: { ...process.env, GOOS: "js", GOARCH: "wasm" },
  stdio: "inherit",
});

console.log("web: main.wasm + wasm_exec.js 就绪，跑 node web/serve.mjs 预览");
