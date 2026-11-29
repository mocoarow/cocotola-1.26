import { type Page, expect } from "@playwright/test";

// Must mirror HYDRATED_ATTRIBUTE in cocotola-web/app/hooks/use-hydrated-marker.ts.
const HYDRATED_ATTRIBUTE = "data-hydrated";

// The first load on the CI dev server transforms client modules on demand.
const HYDRATION_TIMEOUT_MS = 15_000;

// Input typed into SSR markup before hydration is overwritten by React.
export async function gotoHydrated(page: Page, url: string): Promise<void> {
  await page.goto(url);
  await expect(page.locator("html")).toHaveAttribute(HYDRATED_ATTRIBUTE, "true", {
    timeout: HYDRATION_TIMEOUT_MS,
  });
}
