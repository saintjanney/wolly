import { spawn, execFileSync } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, rmSync } from "node:fs";
import { readFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { setTimeout as delay } from "node:timers/promises";
import { parseEnv } from "node:util";
import { server } from "./server.js";

const root = fileURLToPath(new URL("../../", import.meta.url));
const local = "http://127.0.0.1:8084";
const origin = process.env.WOLLY_API_ORIGIN || local;
const port = Number(process.env.PORT || 3004);
const reader = server(origin);
let api;
const shutdown = new AbortController();

function stop() {
  shutdown.abort();
  reader.close();
  api?.kill("SIGTERM");
}
process.once("SIGINT", stop);
process.once("SIGTERM", stop);

async function available() {
  try {
    const response = await fetch(new URL("/api/v1/folio/stories", origin), {
      signal: AbortSignal.any([shutdown.signal, AbortSignal.timeout(10000)]),
      redirect: "error",
    });
    await response.body?.cancel();
    if (!response.ok) {
      throw new Error(`Wolly returned ${response.status}. Check WOLLY_FOLIO_ENABLED=1 and the Folio migration.`);
    }
    return true;
  } catch (error) {
    if (error.cause?.code === "ECONNREFUSED") return false;
    throw error;
  }
}

async function startAPI() {
  const config = process.env.WOLLY_DATABASE_URL
    ? process.env
    : parseEnv(await readFile(new URL("../../.local/accounts.env", import.meta.url), "utf8"));
  if (!config.WOLLY_DATABASE_URL) throw new Error("Set WOLLY_DATABASE_URL in the Wolly API environment.");
  console.log("Starting Wolly with Folio on", local);
  // Run the binary directly so closing this dev session stops only its own API.
  const temp = mkdtempSync(join(tmpdir(), "wolly-folio-dev-"));
  const binary = join(temp, "api");
  process.once("exit", () => rmSync(temp, { recursive: true, force: true }));
  execFileSync("go", ["build", "-o", binary, "./backend/go/cmd/api"], {
    cwd: root,
    stdio: "inherit",
    env: { ...process.env, GOCACHE: process.env.GOCACHE || "/tmp/wolly-go-cache" },
  });
  shutdown.signal.throwIfAborted();
  api = spawn(binary, [], {
    cwd: root,
    stdio: "inherit",
    env: {
      ...process.env,
      ...config,
      WOLLY_HTTP_ADDRESS: "127.0.0.1:8084",
      WOLLY_FOLIO_ENABLED: "1",
      WOLLY_PUBLISHING_ENABLED: "0",
    },
  });
  api.once("error", (error) => {
    console.error(error.message);
    stop();
  });
  api.once("exit", (code) => {
    if (code) process.exitCode = code;
    reader.close();
  });
  for (let i = 0; i < 100 && api.exitCode === null; i++) {
    await delay(150);
    if (await available()) return;
  }
  throw new Error("Wolly failed to start. Check the API log above.");
}

try {
  if (!(await available())) {
    if (origin !== local) throw new Error("The configured WOLLY_API_ORIGIN is unreachable.");
    await startAPI();
  }
  shutdown.signal.throwIfAborted();
  reader.listen(port, "127.0.0.1");
  await once(reader, "listening");
  console.log(`Folio is ready at http://127.0.0.1:${port}`);
} catch (error) {
  if (!shutdown.signal.aborted) {
    console.error(error.message);
    process.exitCode = 1;
    stop();
  }
}
