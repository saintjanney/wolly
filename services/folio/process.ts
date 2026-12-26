// One bounded invocation per source or edition. Only the Go worker owns SQL.
import { createInterface } from "node:readline";
import { ingest } from "./ingest-source/process.ts";
import { generate } from "./generate-story/process.ts";

const lines = createInterface({ input: process.stdin })[Symbol.asyncIterator]();

async function receive() {
  const line = await lines.next();
  if (line.done) throw new Error("missing worker input");
  return JSON.parse(line.value);
}

async function run() {
  const input = await receive();
  if (input.source) {
    return ingest(input.source, async hashes => {
      console.log(JSON.stringify({ lookup: hashes }));
      return new Set<string>(await receive());
    });
  }
  return generate(input.articles, input.date, input.audience);
}

try {
  console.log(JSON.stringify(await run()));
} catch {
  // Provider errors may contain credentials or rejected output.
  console.log(JSON.stringify({ status: "error" }));
  process.exitCode = 1;
} finally {
  process.stdin.destroy();
}
