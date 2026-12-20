export type UpstreamTarget = "Token exchange" | "Token refresh" | "Token revoke" | "ID token fetch";

export class UpstreamError extends Error {
  readonly target: UpstreamTarget;
  readonly status: number;

  constructor(target: UpstreamTarget, status: number) {
    super(`${target} failed (${status})`);
    this.name = "UpstreamError";
    this.target = target;
    this.status = status;
  }
}
