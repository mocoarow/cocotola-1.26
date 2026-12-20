import { UpstreamError } from "./upstream-error";

const METADATA_URL =
  "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/identity";

function isLocalOrTest(): boolean {
  const appEnv = process.env.APP_ENV ?? "local";
  return appEnv === "local" || appEnv === "test";
}

export async function getIdToken(
  audience: string,
  signal?: AbortSignal,
): Promise<string | undefined> {
  if (isLocalOrTest()) return undefined;

  const response = await fetch(`${METADATA_URL}?audience=${encodeURIComponent(audience)}`, {
    headers: { "Metadata-Flavor": "Google" },
    signal,
  });
  if (!response.ok) {
    throw new UpstreamError("ID token fetch", response.status);
  }
  return response.text();
}
