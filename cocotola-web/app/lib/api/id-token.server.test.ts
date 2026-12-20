import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { getIdToken } from "./id-token.server";
import { catchError, spyConsoleOutput } from "./test-helpers";
import { UpstreamError } from "./upstream-error";

const AUDIENCE = "https://question.example.com";
const ID_TOKEN = "eyJhbGciOiJSUzI1NiJ9.payload.signature";

const fetchMock = vi.fn();
vi.stubGlobal("fetch", fetchMock);

beforeEach(() => {
  vi.stubEnv("APP_ENV", "production");
});

afterEach(() => {
  vi.unstubAllEnvs();
  vi.restoreAllMocks();
  fetchMock.mockReset();
});

describe("getIdToken", () => {
  it("should return the token from the metadata server", async () => {
    // given
    spyConsoleOutput();
    fetchMock.mockResolvedValue(new Response(ID_TOKEN));

    // when
    const token = await getIdToken(AUDIENCE);

    // then
    expect(token).toBe(ID_TOKEN);
  });

  it("should not log any part of the token", async () => {
    // given
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(new Response(ID_TOKEN));

    // when
    await getIdToken(AUDIENCE);

    // then
    expect(consoleOutput()).not.toMatch(/eyJ|payload|signature/);
  });

  it("should reject with only the status when the metadata server returns an error", async () => {
    // given
    spyConsoleOutput();
    fetchMock.mockResolvedValue(new Response("metadata-error-body", { status: 503 }));

    // when
    const error = await catchError(getIdToken(AUDIENCE));

    // then
    expect(error).toEqual(new UpstreamError("ID token fetch", 503));
  });

  it.each([
    {
      name: "returns an error",
      arrange: () => fetchMock.mockResolvedValue(new Response("body", { status: 503 })),
    },
    {
      name: "is unreachable",
      arrange: () => fetchMock.mockRejectedValue(new TypeError("network")),
    },
  ])("should leave logging to the caller when the metadata server $name", async ({ arrange }) => {
    // given
    const consoleOutput = spyConsoleOutput();
    arrange();

    // when
    await catchError(getIdToken(AUDIENCE));

    // then
    expect(consoleOutput()).toBe("");
  });
});
