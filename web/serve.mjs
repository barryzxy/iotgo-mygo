// 本地静态服务器，专给 wasm 用：instantiateStreaming 要求 .wasm 以
// application/wasm 返回，普通 http.server 会给成 octet-stream 从而失败。
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { dirname, extname, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const dir = dirname(fileURLToPath(import.meta.url)); // web/
const port = Number(process.env.PORT || 8790);
const types = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".wasm": "application/wasm",
  ".css": "text/css; charset=utf-8",
};

createServer(async (req, res) => {
  const rel = decodeURIComponent((req.url || "/").split("?")[0]);
  // resolve 会折叠 ..，越界后不再落在 web/ 之内，据此拒绝目录穿越。
  const file = resolve(dir, "." + (rel === "/" ? "/index.html" : rel));
  if (file !== dir && !file.startsWith(dir + sep)) {
    res.writeHead(403).end("forbidden");
    return;
  }
  try {
    const body = await readFile(file);
    res.writeHead(200, { "content-type": types[extname(file)] || "application/octet-stream" }).end(body);
  } catch {
    res.writeHead(404).end("not found");
  }
}).listen(port, () => console.log(`gallery: http://localhost:${port}`));
