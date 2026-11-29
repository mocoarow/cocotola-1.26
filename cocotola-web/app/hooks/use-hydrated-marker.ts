import { useEffect } from "react";

// E2E tests wait for this before interacting: input typed before hydration is
// overwritten by React. Mirrored in cocotola-test/playwright/tests/helpers/hydration.ts.
export const HYDRATED_ATTRIBUTE = "data-hydrated";

export function useHydratedMarker(): void {
  useEffect(() => {
    document.documentElement.setAttribute(HYDRATED_ATTRIBUTE, "true");
  }, []);
}
