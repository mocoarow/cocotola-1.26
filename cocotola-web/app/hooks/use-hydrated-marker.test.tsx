import { renderHook } from "@testing-library/react";
import { renderToString } from "react-dom/server";
import { afterEach, describe, expect, it } from "vitest";

import { HYDRATED_ATTRIBUTE, useHydratedMarker } from "./use-hydrated-marker";

function MarkerProbe() {
  useHydratedMarker();
  return null;
}

describe("useHydratedMarker", () => {
  afterEach(() => {
    document.documentElement.removeAttribute(HYDRATED_ATTRIBUTE);
  });

  it("should mark the html element when mounted on the client", () => {
    // given / when
    renderHook(() => useHydratedMarker());

    // then
    expect(document.documentElement).toHaveAttribute(HYDRATED_ATTRIBUTE, "true");
  });

  it("should not mark the html element when rendered to a string", () => {
    // given / when
    renderToString(<MarkerProbe />);

    // then
    expect(document.documentElement).not.toHaveAttribute(HYDRATED_ATTRIBUTE);
  });
});
