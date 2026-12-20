import { RouterContextProvider } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("~/lib/supabase/server", () => ({
  createSupabaseServerClient: vi.fn(),
}));

import { authContext } from "~/lib/auth/refresh-middleware.server";
import { createSupabaseServerClient } from "~/lib/supabase/server";
import { action, loader } from "./signup";

type LoaderArgs = Parameters<typeof loader>[0];
type ActionArgs = Parameters<typeof action>[0];

function loaderArgs(context: RouterContextProvider): LoaderArgs {
  const request = new Request("http://localhost/signup");
  return { request, params: {}, context } as unknown as LoaderArgs;
}

describe("signup loader", () => {
  it("should redirect to / when the middleware exposes an access token", async () => {
    // given
    const context = new RouterContextProvider();
    context.set(authContext, { accessToken: "at" });

    // when
    const result = await loader(loaderArgs(context));

    // then
    expect((result as Response).headers.get("Location")).toBe("/");
  });

  it("should render the signup page when the middleware exposes no access token", async () => {
    // given
    const context = new RouterContextProvider();
    context.set(authContext, null);

    // when
    const result = await loader(loaderArgs(context));

    // then
    expect(result).toBeNull();
  });
});

describe("signup action", () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
    vi.stubEnv("AUTH_BASE_URL", "http://localhost:8080");
    vi.stubEnv("AUTH_API_KEY", "test-api-key");
    vi.spyOn(console, "info").mockImplementation(() => {});
    vi.spyOn(console, "error").mockImplementation(() => {});
    vi.mocked(createSupabaseServerClient).mockReturnValue({
      auth: {
        signUp: vi
          .fn()
          .mockResolvedValue({ data: { session: { access_token: "jwt" } }, error: null }),
      },
    } as unknown as ReturnType<typeof createSupabaseServerClient>);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
    vi.restoreAllMocks();
    fetchMock.mockReset();
  });

  it.each([
    { name: "token exchange", appEnv: "test" },
    { name: "ID token fetch", appEnv: "production" },
  ])("should log one error when the $name gets an error response", async ({ appEnv }) => {
    // given
    vi.stubEnv("APP_ENV", appEnv);
    fetchMock.mockResolvedValue(new Response(null, { status: 503 }));
    const request = new Request("http://localhost/signup", {
      method: "POST",
      body: new URLSearchParams({ email: "learner@example.com", password: "password" }),
    });

    // when
    await action({ request } as unknown as ActionArgs);

    // then
    expect(console.error).toHaveBeenCalledOnce();
  });
});
