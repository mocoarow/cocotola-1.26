import { type RouterContextProvider, redirect } from "react-router";
import { revokeRefreshToken } from "~/lib/api/auth.server";
import { authContext } from "~/lib/auth/refresh-middleware.server";
import { destroySession, getSession } from "~/lib/auth/session.server";
import { createSupabaseServerClient } from "~/lib/supabase/server";
import type { Route } from "./+types/logout";

async function revokeOnLogout(
  context: Readonly<RouterContextProvider>,
  refreshToken: string | undefined,
): Promise<void> {
  if (!refreshToken) return;
  // The session's access token may have expired; the middleware's may have been refreshed.
  const auth = context.get(authContext);
  if (!auth) {
    console.info("[logout] refresh token not revoked: no access token");
    return;
  }
  try {
    await revokeRefreshToken(auth.accessToken, refreshToken);
  } catch (error) {
    const errorName = error instanceof Error ? error.name : typeof error;
    console.error(`[logout] refresh token revoke failed: error=${errorName}`);
  }
}

export async function action({ request, context }: Route.ActionArgs) {
  const session = await getSession(request);
  await revokeOnLogout(context, session.get("refreshToken"));

  const headers = new Headers();
  const supabase = createSupabaseServerClient(request, headers);
  await supabase.auth.signOut();

  headers.append("Set-Cookie", await destroySession(session));

  return redirect("/login", { headers });
}

export async function loader(_args: Route.LoaderArgs) {
  return redirect("/");
}
