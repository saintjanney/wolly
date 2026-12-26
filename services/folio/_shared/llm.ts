// OpenAI-compatible chat client.
//
// PRD §8: Groq primary, Cloudflare Workers AI as fallback, both written against
// the same request shape so failover is a base-URL change rather than a rewrite.
//
// One call per day, one retry at most. Nowhere near any free-tier ceiling.

export interface ChatMessage {
  role: "system" | "user" | "assistant";
  content: string;
}

export interface CompletionRequest {
  messages: ChatMessage[];
  temperature?: number;
  maxTokens?: number;
  /** Ask the provider for strict JSON where it supports it. */
  jsonMode?: boolean;
}

export interface CompletionResult {
  text: string;
  provider: string;
  model: string;
  usage: Record<string, number> | null;
}

interface Provider {
  name: string;
  baseUrl: string;
  model: string;
  apiKey: string;
}

const TIMEOUT_MS = 90_000;

/** Providers in preference order, skipping any whose key is absent. */
export function configuredProviders(): Provider[] {
  const providers: Provider[] = [];

  const groqKey = process.env.GROQ_API_KEY;
  if (groqKey) {
    providers.push({
      name: "groq",
      baseUrl: "https://api.groq.com/openai/v1",
      model: process.env.GROQ_MODEL ?? "openai/gpt-oss-120b",
      apiKey: groqKey,
    });
  }

  const cfToken = process.env.CLOUDFLARE_AI_TOKEN;
  const cfAccount = process.env.CLOUDFLARE_ACCOUNT_ID;
  if (cfToken && cfAccount) {
    providers.push({
      name: "cloudflare",
      baseUrl: `https://api.cloudflare.com/client/v4/accounts/${cfAccount}/ai/v1`,
      model: process.env.CLOUDFLARE_MODEL ?? "@cf/meta/llama-3.3-70b-instruct-fp8-fast",
      apiKey: cfToken,
    });
  }

  return providers;
}

export async function complete(request: CompletionRequest): Promise<CompletionResult> {
  const providers = configuredProviders();
  if (providers.length === 0) {
    throw new Error("no LLM provider configured: set GROQ_API_KEY or CLOUDFLARE_AI_TOKEN");
  }

  const failures: string[] = [];
  for (const provider of providers) {
    for (let attempt = 1; attempt <= 3; attempt++) {
      try {
        return await callProvider(provider, request);
      } catch (error) {
        const message = (error as Error).message;
        // Groq's free tier binds on tokens per minute, not requests, and one
        // generation plus a retry exceeds it. The 429 says how long to wait,
        // so wait rather than failing over to a worse model.
        const retryAfter = parseRetryAfter(message);
        if (attempt < 3 && retryAfter !== null) {
          // Floor of 25s: the suggested wait assumes a smaller request than
          // ours and consistently comes back short. This runs once a day, so
          // waiting out a rolling window costs nothing that matters.
          await sleep(Math.min(Math.max(retryAfter + 2_000, 25_000), 70_000));
          continue;
        }
        failures.push(`${provider.name}: ${message}`);
        break;
      }
    }
  }
  throw new Error(`all providers failed -> ${failures.join(" | ")}`);
}

async function callProvider(
  provider: Provider,
  request: CompletionRequest,
): Promise<CompletionResult> {
  const body: Record<string, unknown> = {
    model: provider.model,
    messages: request.messages,
    temperature: request.temperature ?? 0.9,
    max_tokens: request.maxTokens ?? 8192,
  };
  if (request.jsonMode) body.response_format = { type: "json_object" };

  const response = await fetch(`${provider.baseUrl}/chat/completions`, {
    method: "POST",
    headers: {
      "Authorization": `Bearer ${provider.apiKey}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(TIMEOUT_MS),
  });

  if (!response.ok) {
    // Read the body for the reason, but never let a key echo back in an error.
    const detail = (await response.text()).slice(0, 300);
    throw new Error(`HTTP ${response.status}: ${redact(detail)}`);
  }

  const payload = await response.json();
  const text = payload?.choices?.[0]?.message?.content;
  if (typeof text !== "string" || text.trim() === "") {
    throw new Error("provider returned an empty completion");
  }

  return {
    text,
    provider: provider.name,
    model: provider.model,
    usage: payload?.usage ?? null,
  };
}

/** Milliseconds to wait from a 429 body, or null when it is not a rate limit. */
function parseRetryAfter(message: string): number | null {
  if (!message.includes("429")) return null;
  const seconds = message.match(/try again in ([\d.]+)\s*s/i);
  if (seconds) return Math.ceil(parseFloat(seconds[1]) * 1000);
  const ms = message.match(/try again in ([\d.]+)\s*ms/i);
  if (ms) return Math.ceil(parseFloat(ms[1]));
  return 20_000;
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function redact(text: string): string {
  return text.replace(/\b(gsk_|sk-|Bearer\s+)[A-Za-z0-9_\-]{8,}/g, "$1<redacted>");
}
