import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { exchangeSupabaseToken, refreshAccessToken, revokeRefreshToken } from "./auth.server";
import { catchError, spyConsoleOutput } from "./test-helpers";
import { UpstreamError } from "./upstream-error";

const fetchMock = vi.fn();
vi.stubGlobal("fetch", fetchMock);

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("exchangeSupabaseToken", () => {
  const ERROR_BODY = { code: "organization_not_found", message: "organization not found" };

  beforeEach(() => {
    vi.stubEnv("AUTH_BASE_URL", "http://localhost:8080");
    vi.stubEnv("AUTH_API_KEY", "test-api-key");
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.restoreAllMocks();
    fetchMock.mockReset();
  });

  it("should not log the response body when the API rejects the exchange", async () => {
    // given
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(jsonResponse(400, ERROR_BODY));

    // when
    await catchError(exchangeSupabaseToken("supabase-jwt", "org"));

    // then
    expect(consoleOutput()).not.toContain(ERROR_BODY.code);
  });

  it("should reject with only the status when the API rejects the exchange", async () => {
    // given
    spyConsoleOutput();
    fetchMock.mockResolvedValue(jsonResponse(400, ERROR_BODY));

    // when
    const error = await catchError(exchangeSupabaseToken("supabase-jwt", "org"));

    // then
    expect(error).toEqual(new UpstreamError("Token exchange", 400));
  });

  it("should leave logging to the caller when the API rejects the exchange", async () => {
    // given
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(jsonResponse(500, ERROR_BODY));

    // when
    await catchError(exchangeSupabaseToken("supabase-jwt", "org"));

    // then
    expect(consoleOutput()).toBe("");
  });
});

describe("refreshAccessToken", () => {
  beforeEach(() => {
    vi.stubEnv("AUTH_BASE_URL", "http://localhost:8080");
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.restoreAllMocks();
    fetchMock.mockReset();
  });

  it("should POST the refresh token to the refresh endpoint", async () => {
    // given
    fetchMock.mockResolvedValue(jsonResponse(200, { accessToken: "new-at" }));

    // when
    await refreshAccessToken("rt");

    // then
    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:8080/api/v1/auth/refresh",
      expect.objectContaining({
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refreshToken: "rt" }),
      }),
    );
  });

  it("should pass an abort signal to fetch", async () => {
    // given
    fetchMock.mockResolvedValue(jsonResponse(200, { accessToken: "new-at" }));

    // when
    await refreshAccessToken("rt");

    // then
    expect(fetchMock).toHaveBeenCalledWith(
      expect.any(String),
      expect.objectContaining({ signal: expect.any(AbortSignal) }),
    );
  });

  it("should time out the refresh request after 3 seconds", async () => {
    // given
    const timeoutSpy = vi.spyOn(AbortSignal, "timeout");
    fetchMock.mockResolvedValue(jsonResponse(200, { accessToken: "new-at" }));

    // when
    await refreshAccessToken("rt");

    // then
    expect(timeoutSpy).toHaveBeenCalledWith(3_000);
  });

  it("should return the new access token when the API returns 200", async () => {
    // given
    fetchMock.mockResolvedValue(jsonResponse(200, { accessToken: "new-at" }));

    // when
    const result = await refreshAccessToken("rt");

    // then
    expect(result).toEqual({ kind: "refreshed", accessToken: "new-at" });
  });

  it("should return unauthorized when the API returns 401", async () => {
    // given
    fetchMock.mockResolvedValue(jsonResponse(401, { code: "invalid_refresh_token" }));

    // when
    const result = await refreshAccessToken("rt");

    // then
    expect(result).toEqual({ kind: "unauthorized" });
  });

  it("should log the rejection when the API returns 401", async () => {
    // given
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(jsonResponse(401, { code: "invalid_refresh_token" }));

    // when
    await refreshAccessToken("rt");

    // then
    expect(consoleOutput()).toBe("[auth] token refresh rejected: status=401");
  });

  it("should reject when the API returns 500", async () => {
    // given
    fetchMock.mockResolvedValue(jsonResponse(500, { code: "internal_server_error" }));

    // when / then
    await expect(refreshAccessToken("rt")).rejects.toThrow("Token refresh failed (500)");
  });

  it.each([
    { name: "empty", body: { accessToken: "" } },
    { name: "missing", body: {} },
    { name: "a number", body: { accessToken: 123 } },
    { name: "in a null body", body: null },
  ])("should reject when accessToken in the 200 response is $name", async ({ body }) => {
    // given
    fetchMock.mockResolvedValue(jsonResponse(200, body));

    // when / then
    await expect(refreshAccessToken("rt")).rejects.toThrow(
      "Token refresh returned no access token",
    );
  });

  it("should reject when fetch times out", async () => {
    // given
    fetchMock.mockRejectedValue(new DOMException("timed out", "TimeoutError"));

    // when / then
    await expect(refreshAccessToken("rt")).rejects.toThrow("timed out");
  });

  it("should reject when AUTH_BASE_URL is not set", async () => {
    // given
    vi.stubEnv("AUTH_BASE_URL", "");

    // when / then
    await expect(refreshAccessToken("rt")).rejects.toThrow(
      "AUTH_BASE_URL environment variable is required",
    );
  });
});

describe("revokeRefreshToken", () => {
  beforeEach(() => {
    vi.stubEnv("AUTH_BASE_URL", "http://localhost:8080");
    vi.spyOn(console, "info").mockImplementation(() => {});
    vi.spyOn(console, "error").mockImplementation(() => {});
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.restoreAllMocks();
    fetchMock.mockReset();
  });

  it("should POST the refresh token to the revoke endpoint with the access token as bearer", async () => {
    // given
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }));

    // when
    await revokeRefreshToken("at", "rt");

    // then
    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:8080/api/v1/auth/revoke",
      expect.objectContaining({
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: "Bearer at" },
        body: JSON.stringify({ token: "rt" }),
      }),
    );
  });

  it("should time out the revoke request after 3 seconds", async () => {
    // given
    const timeoutSpy = vi.spyOn(AbortSignal, "timeout");
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }));

    // when
    await revokeRefreshToken("at", "rt");

    // then
    expect(timeoutSpy).toHaveBeenCalledWith(3_000);
  });

  it("should return revoked when the API returns 204", async () => {
    // given
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }));

    // when
    const result = await revokeRefreshToken("at", "rt");

    // then
    expect(result).toEqual({ kind: "revoked" });
  });

  it("should return unauthorized when the API returns 401", async () => {
    // given
    fetchMock.mockResolvedValue(new Response(null, { status: 401 }));

    // when
    const result = await revokeRefreshToken("at", "rt");

    // then
    expect(result).toEqual({ kind: "unauthorized" });
  });

  it("should log the rejection when the API returns 401", async () => {
    // given
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(new Response(null, { status: 401 }));

    // when
    await revokeRefreshToken("at", "rt");

    // then
    expect(consoleOutput()).toBe("[auth] token revoke rejected: status=401");
  });

  it.each([{ status: 404 }, { status: 500 }])("should reject when the API returns $status", async ({
    status,
  }) => {
    // given
    fetchMock.mockResolvedValue(jsonResponse(status, { code: "error" }));

    // when / then
    await expect(revokeRefreshToken("at", "rt")).rejects.toMatchObject({
      target: "Token revoke",
      status,
    });
  });

  it("should leave logging to the caller when the API returns 500", async () => {
    // given
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(jsonResponse(500, { code: "error" }));

    // when
    await catchError(revokeRefreshToken("at", "rt"));

    // then
    expect(consoleOutput()).toBe("");
  });

  it("should reject when fetch times out", async () => {
    // given
    fetchMock.mockRejectedValue(new DOMException("timed out", "TimeoutError"));

    // when / then
    await expect(revokeRefreshToken("at", "rt")).rejects.toThrow("timed out");
  });
});
