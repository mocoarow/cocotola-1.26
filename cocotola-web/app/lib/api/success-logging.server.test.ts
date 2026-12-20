import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { exchangeSupabaseToken, refreshAccessToken, revokeRefreshToken } from "./auth.server";
import { getIdToken } from "./id-token.server";
import {
  listPublicWorkbooks,
  listSharedWorkbooks,
  shareWorkbook,
  unshareWorkbook,
} from "./sharing.server";
import { findPrivateSpace, listSpaces } from "./space.server";
import { jsonResponse, newClient, spyConsoleOutput } from "./test-helpers";
import { updateUserDailyGoal, updateUserLanguage, updateUserTimezone } from "./user-setting.server";
import { createWorkbook, deleteWorkbook, listWorkbooks } from "./workbook.server";

const fetchMock = vi.fn();
vi.stubGlobal("fetch", fetchMock);

const WORKBOOK = {
  workbookId: "wb-1",
  spaceId: "sp-1",
  ownerId: "user-1",
  organizationId: "org-1",
  title: "Phrasal verbs",
  description: "",
  visibility: "private" as const,
  language: "fr",
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

const REFERENCE = { referenceId: "ref-1", workbookId: "wb-1", addedAt: "2026-01-01T00:00:00Z" };

const noContent = () => new Response(null, { status: 204 });

beforeEach(() => {
  vi.stubEnv("APP_ENV", "test");
  vi.stubEnv("AUTH_BASE_URL", "http://localhost:8080");
  vi.stubEnv("QUESTION_BASE_URL", "http://localhost:8090");
  vi.stubEnv("AUTH_API_KEY", "test-api-key");
});

afterEach(() => {
  vi.unstubAllEnvs();
  vi.restoreAllMocks();
  fetchMock.mockReset();
});

describe("api calls that succeed", () => {
  it.each([
    {
      name: "exchangeSupabaseToken",
      response: () => jsonResponse({ accessToken: "at", refreshToken: "rt" }),
      call: () => exchangeSupabaseToken("jwt", "org"),
    },
    {
      name: "refreshAccessToken",
      response: () => jsonResponse({ accessToken: "at" }),
      call: () => refreshAccessToken("rt"),
    },
    {
      name: "revokeRefreshToken",
      response: noContent,
      call: () => revokeRefreshToken("at", "rt"),
    },
    {
      name: "listPublicWorkbooks",
      response: () => jsonResponse({ workbooks: [] }),
      call: () => listPublicWorkbooks(newClient()),
    },
    {
      name: "listSharedWorkbooks",
      response: () => jsonResponse({ references: [] }),
      call: () => listSharedWorkbooks(newClient()),
    },
    {
      name: "shareWorkbook",
      response: () => jsonResponse(REFERENCE),
      call: () => shareWorkbook(newClient(), "wb-1"),
    },
    {
      name: "unshareWorkbook",
      response: noContent,
      call: () => unshareWorkbook(newClient(), "ref-1"),
    },
    {
      name: "listSpaces",
      response: () => jsonResponse({ spaces: [] }),
      call: () => listSpaces(newClient()),
    },
    {
      name: "findPrivateSpace",
      response: () => jsonResponse({ spaces: [] }),
      call: () => findPrivateSpace(newClient()),
    },
    {
      name: "updateUserLanguage",
      response: noContent,
      call: () => updateUserLanguage(newClient(), "ja"),
    },
    {
      name: "updateUserDailyGoal",
      response: noContent,
      call: () => updateUserDailyGoal(newClient(), 25),
    },
    {
      name: "updateUserTimezone",
      response: noContent,
      call: () => updateUserTimezone(newClient(), "America/Los_Angeles"),
    },
    {
      name: "listWorkbooks",
      response: () => jsonResponse({ workbooks: [] }),
      call: () => listWorkbooks(newClient(), "sp-1"),
    },
    {
      name: "createWorkbook",
      response: () => jsonResponse(WORKBOOK, 201),
      call: () => createWorkbook(newClient(), WORKBOOK),
    },
    {
      name: "deleteWorkbook",
      response: noContent,
      call: () => deleteWorkbook(newClient(), "wb-1"),
    },
  ])("should log nothing when $name succeeds", async ({ response, call }) => {
    // given
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(response());

    // when
    await call();

    // then
    expect(consoleOutput()).toBe("");
  });

  it("should log nothing when the metadata server returns an ID token", async () => {
    // given
    vi.stubEnv("APP_ENV", "production");
    const consoleOutput = spyConsoleOutput();
    fetchMock.mockResolvedValue(new Response("id-token"));

    // when
    await getIdToken("https://question.example.com");

    // then
    expect(consoleOutput()).toBe("");
  });
});
