const TELEGRAM_TOKEN_URL = "https://oauth.telegram.org/token";
const TELEGRAM_JWKS_URL = "https://oauth.telegram.org/.well-known/jwks.json";

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (!isAuthorized(request, env.RELAY_SECRET)) {
      return json({ error: "unauthorized" }, 401);
    }

    if (url.pathname === "/telegram/token") {
      if (request.method !== "POST") {
        return new Response("Method not allowed", { status: 405, headers: { Allow: "POST" } });
      }
      return exchangeToken(request, env);
    }

    if (url.pathname === "/telegram/jwks") {
      if (request.method !== "GET") {
        return new Response("Method not allowed", { status: 405, headers: { Allow: "GET" } });
      }
      return fetchJWKS();
    }

    return new Response("Not found", { status: 404 });
  },
};

function isAuthorized(request, secret) {
  if (!secret || secret.length < 32) return false;
  const provided = request.headers.get("Authorization") || "";
  const expected = "Bearer " + secret;
  let difference = provided.length ^ expected.length;
  const length = Math.max(provided.length, expected.length);
  for (let i = 0; i < length; i += 1) {
    difference |= (provided.charCodeAt(i) || 0) ^ (expected.charCodeAt(i) || 0);
  }
  return difference === 0;
}

async function exchangeToken(request, env) {
  if (!env.TELEGRAM_CLIENT_ID || !env.TELEGRAM_CLIENT_SECRET || !env.TELEGRAM_REDIRECT_URL) {
    return json({ error: "relay is not configured" }, 500);
  }

  const declaredLength = Number(request.headers.get("Content-Length") || 0);
  if (declaredLength > 8192) return json({ error: "request too large" }, 413);

  let body;
  try {
    body = await request.text();
  } catch {
    return json({ error: "invalid request body" }, 400);
  }
  if (new TextEncoder().encode(body).byteLength > 8192) {
    return json({ error: "request too large" }, 413);
  }

  const form = new URLSearchParams(body);
  const code = form.get("code") || "";
  const redirectURI = form.get("redirect_uri") || "";
  const verifier = form.get("code_verifier") || "";
  if (
    form.get("grant_type") !== "authorization_code" ||
    !code || code.length > 4096 ||
    !verifier || verifier.length > 256 ||
    redirectURI !== env.TELEGRAM_REDIRECT_URL
  ) {
    return json({ error: "invalid authorization request" }, 400);
  }

  const telegramForm = new URLSearchParams({
    grant_type: "authorization_code",
    code,
    redirect_uri: env.TELEGRAM_REDIRECT_URL,
    client_id: env.TELEGRAM_CLIENT_ID,
    code_verifier: verifier,
  });

  try {
    const response = await fetch(TELEGRAM_TOKEN_URL, {
      method: "POST",
      headers: {
        Authorization: "Basic " + btoa(env.TELEGRAM_CLIENT_ID + ":" + env.TELEGRAM_CLIENT_SECRET),
        "Content-Type": "application/x-www-form-urlencoded",
        Accept: "application/json",
      },
      body: telegramForm.toString(),
    });
    return new Response(response.body, {
      status: response.status,
      headers: {
        "Content-Type": response.headers.get("Content-Type") || "application/json",
        "Cache-Control": "no-store",
      },
    });
  } catch {
    return json({ error: "Telegram token endpoint is unavailable" }, 502);
  }
}

async function fetchJWKS() {
  try {
    const response = await fetch(TELEGRAM_JWKS_URL, {
      headers: { Accept: "application/json" },
    });
    return new Response(response.body, {
      status: response.status,
      headers: {
        "Content-Type": response.headers.get("Content-Type") || "application/json",
        "Cache-Control": "public, max-age=300",
      },
    });
  } catch {
    return json({ error: "Telegram signing keys are unavailable" }, 502);
  }
}

function json(value, status = 200) {
  return Response.json(value, {
    status,
    headers: { "Cache-Control": "no-store" },
  });
}
