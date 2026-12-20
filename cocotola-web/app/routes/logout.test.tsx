import { RouterContextProvider } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("~/lib/supabase/server", () => ({
  createSupabaseServerClient: vi.fn(),
}));

vi.mock("~/lib/api/auth.server", () => ({
  exchangeSupabaseToken: vi.fn(),
  refreshAccessToken: vi.fn(),
  revokeRefreshToken: vi.fn(),
}));

import { revokeRefreshToken } from "~/lib/api/auth.server";
import { UpstreamError } from "~/lib/api/upstream-error";
import { authContext } from "~/lib/auth/refresh-middleware.server";
import { commitSession, getSession, SESSION_COOKIE_NAME } from "~/lib/auth/session.server";
import { createSupabaseServerClient } from "~/lib/supabase/server";
import { action } from "./logout";

type ActionArgs = Parameters<typeof action>[0];

const mockedRevoke = vi.mocked(revokeRefreshToken);

const signOut = vi.fn();

async function requestWithSession(tokens: {
  accessToken?: string;
  refreshToken?: string;
}): Promise<Request> {
  const session = await getSession(new Request("http://localhost/"));
  if (tokens.accessToken) session.set("accessToken", tokens.accessToken);
  if (tokens.refreshToken) session.set("refreshToken", tokens.refreshToken);
  const cookie = (await commitSession(session)).split(";")[0];
  return new Request("http://localhost/logout", { method: "POST", headers: { Cookie: cookie } });
}

function contextWithAccessToken(accessToken: string | null): RouterContextProvider {
  const context = new RouterContextProvider();
  context.set(authContext, accessToken === null ? null : { accessToken });
  return context;
}

async function runAction(request: Request, context: RouterContextProvider): Promise<Response> {
  return (await action({ request, params: {}, context } as unknown as ActionArgs)) as Response;
}

function sessionCookies(response: Response): string[] {
  return response.headers.getSetCookie().filter((c) => c.startsWith(`${SESSION_COOKIE_NAME}=`));
}

const DESTROYED = expect.stringContaining("Expires=Thu, 01 Jan 1970 00:00:00 GMT");

describe("logout action", () => {
  beforeEach(() => {
    vi.spyOn(console, "info").mockImplementation(() => {});
    vi.spyOn(console, "error").mockImplementation(() => {});
    signOut.mockResolvedValue({ error: null });
    vi.mocked(createSupabaseServerClient).mockReturnValue({
      auth: { signOut },
    } as unknown as ReturnType<typeof createSupabaseServerClient>);
  });

  afterEach(() => {
    vi.resetAllMocks();
    vi.restoreAllMocks();
  });

  it("should revoke the session refresh token with the middleware access token", async () => {
    // given
    mockedRevoke.mockResolvedValue({ kind: "revoked" });
    const request = await requestWithSession({ accessToken: "old-at", refreshToken: "rt" });

    // when
    await runAction(request, contextWithAccessToken("refreshed-at"));

    // then
    expect(mockedRevoke).toHaveBeenCalledWith("refreshed-at", "rt");
  });

  it("should sign out of Supabase", async () => {
    // given
    mockedRevoke.mockResolvedValue({ kind: "revoked" });
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    await runAction(request, contextWithAccessToken("at"));

    // then
    expect(signOut).toHaveBeenCalledOnce();
  });

  it("should destroy the session cookie when the revoke succeeds", async () => {
    // given
    mockedRevoke.mockResolvedValue({ kind: "revoked" });
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    const response = await runAction(request, contextWithAccessToken("at"));

    // then
    expect(sessionCookies(response)).toEqual([DESTROYED]);
  });

  it("should redirect to /login when the revoke succeeds", async () => {
    // given
    mockedRevoke.mockResolvedValue({ kind: "revoked" });
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    const response = await runAction(request, contextWithAccessToken("at"));

    // then
    expect(response.headers.get("Location")).toBe("/login");
  });

  it.each([
    { name: "throws", arrange: () => mockedRevoke.mockRejectedValue(new Error("boom")) },
    {
      name: "is unauthorized",
      arrange: () => mockedRevoke.mockResolvedValue({ kind: "unauthorized" }),
    },
  ])("should destroy the session cookie when the revoke $name", async ({ arrange }) => {
    // given
    arrange();
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    const response = await runAction(request, contextWithAccessToken("at"));

    // then
    expect(sessionCookies(response)).toEqual([DESTROYED]);
  });

  it.each([
    { name: "throws", arrange: () => mockedRevoke.mockRejectedValue(new Error("boom")) },
    {
      name: "is unauthorized",
      arrange: () => mockedRevoke.mockResolvedValue({ kind: "unauthorized" }),
    },
  ])("should redirect to /login when the revoke $name", async ({ arrange }) => {
    // given
    arrange();
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    const response = await runAction(request, contextWithAccessToken("at"));

    // then
    expect(response.headers.get("Location")).toBe("/login");
  });

  it("should sign out of Supabase when the revoke throws", async () => {
    // given
    mockedRevoke.mockRejectedValue(new Error("boom"));
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    await runAction(request, contextWithAccessToken("at"));

    // then
    expect(signOut).toHaveBeenCalledOnce();
  });

  it.each([
    {
      name: "the failed call and its status when the revoke gets an error response",
      error: new UpstreamError("Token revoke", 503),
      log: "[logout] refresh token revoke failed: error=UpstreamError, target=Token revoke, status=503",
    },
    {
      name: "only the error name when the revoke gets no response",
      error: new TypeError("network"),
      log: "[logout] refresh token revoke failed: error=TypeError",
    },
  ])("should log $name", async ({ error, log }) => {
    // given
    mockedRevoke.mockRejectedValue(error);
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    await runAction(request, contextWithAccessToken("at"));

    // then
    expect(vi.mocked(console.error).mock.calls).toEqual([[log]]);
  });

  it("should not revoke when the session has no refresh token", async () => {
    // given
    const request = await requestWithSession({ accessToken: "at" });

    // when
    await runAction(request, contextWithAccessToken("at"));

    // then
    expect(mockedRevoke).not.toHaveBeenCalled();
  });

  it("should destroy the session cookie when the session has no refresh token", async () => {
    // given
    const request = await requestWithSession({ accessToken: "at" });

    // when
    const response = await runAction(request, contextWithAccessToken("at"));

    // then
    expect(sessionCookies(response)).toEqual([DESTROYED]);
  });

  it("should not revoke when the middleware exposes no access token", async () => {
    // given
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    await runAction(request, contextWithAccessToken(null));

    // then
    expect(mockedRevoke).not.toHaveBeenCalled();
  });

  it("should destroy the session cookie when the middleware exposes no access token", async () => {
    // given
    const request = await requestWithSession({ accessToken: "at", refreshToken: "rt" });

    // when
    const response = await runAction(request, contextWithAccessToken(null));

    // then
    expect(sessionCookies(response)).toEqual([DESTROYED]);
  });
});
