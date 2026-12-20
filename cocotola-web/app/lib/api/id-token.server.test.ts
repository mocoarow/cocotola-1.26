import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { getIdToken } from "./id-token.server";
import { spyConsoleOutput } from "./test-helpers";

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
});
