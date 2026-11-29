import { createCookieSessionStorage } from "react-router";

// The web app's loader accepts the value only when the cookie name, signing secret and
// session keys match cocotola-web/app/lib/auth/session.server.ts. Callers set the cookie
// attributes themselves.

type SessionData = {
  accessToken: string;
  refreshToken: string;
};

const SESSION_COOKIE_NAME = "__cocotola_session";

function getSessionSecret(): string {
  const secret = process.env.SESSION_SECRET;
  if (!secret) {
    throw new Error("SESSION_SECRET environment variable is required (must match cocotola-web/.env)");
  }
  return secret;
}

const storage = createCookieSessionStorage<SessionData>({
  cookie: {
    name: SESSION_COOKIE_NAME,
    secrets: [getSessionSecret()],
  },
});

export async function buildSessionCookieValue(data: SessionData): Promise<string> {
  const session = await storage.getSession();
  session.set("accessToken", data.accessToken);
  session.set("refreshToken", data.refreshToken);
  const setCookieHeader = await storage.commitSession(session);
  const valuePart = setCookieHeader.split(";")[0]?.split("=").slice(1).join("=");
  if (!valuePart) {
    throw new Error("failed to extract cookie value from Set-Cookie header");
  }
  return valuePart;
}

export const sessionCookieName = SESSION_COOKIE_NAME;
