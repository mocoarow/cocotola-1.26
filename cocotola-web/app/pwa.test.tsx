import { readFileSync } from "node:fs";
import { join } from "node:path";
import { renderToStaticMarkup } from "react-dom/server";
import { createRoutesStub } from "react-router";
import { describe, expect, it } from "vitest";
import { Layout, links } from "./root";

type ManifestIcon = { src: string; sizes: string; type: string; purpose: string };

const PUBLIC_DIR = join(process.cwd(), "public");
const PNG_SIGNATURE = "89504e470d0a1a0a";

const manifest = JSON.parse(readFileSync(join(PUBLIC_DIR, "manifest.webmanifest"), "utf8"));
const icons: ManifestIcon[] = manifest.icons;

function pngSize(src: string): string {
  const png = readFileSync(join(PUBLIC_DIR, src));
  if (png.subarray(0, 8).toString("hex") !== PNG_SIGNATURE) {
    throw new Error(`not a PNG file: ${src}`);
  }
  return `${png.readUInt32BE(16)}x${png.readUInt32BE(20)}`;
}

describe("web app manifest", () => {
  it("should_launchStandaloneFromRoot_when_installed", () => {
    // given
    const { icons: _icons, ...settings } = manifest;

    // when / then
    expect(settings).toEqual({
      id: "/",
      name: "Cocotola",
      short_name: "Cocotola",
      start_url: "/",
      scope: "/",
      display: "standalone",
      theme_color: "#ffffff",
      background_color: "#ffffff",
    });
  });

  it.each([
    ["192x192", "any"],
    ["512x512", "any"],
    ["512x512", "maskable"],
  ])("should_declarePngIcon_when_sizeIs%sAndPurposeIs%s", (sizes, purpose) => {
    // given
    const expected = expect.objectContaining({ sizes, purpose, type: "image/png" });

    // when / then
    expect(icons).toContainEqual(expected);
  });

  it.each(icons)("should_matchDeclaredSize_when_iconIs$src", ({ src, sizes }) => {
    // given / when
    const actual = pngSize(src);

    // then
    expect(actual).toBe(sizes);
  });
});

describe("root document head", () => {
  it("should_linkManifest", () => {
    // given / when
    const actual = links();

    // then
    expect(actual).toContainEqual({ rel: "manifest", href: "/manifest.webmanifest" });
  });

  it("should_linkAppleTouchIconWithActualSize", () => {
    // given
    const href = "/icons/apple-touch-icon.png";
    const sizes = pngSize(href);

    // when
    const actual = links();

    // then
    expect(actual).toContainEqual({ rel: "apple-touch-icon", sizes, href });
  });

  it("should_renderThemeColorOfManifest", () => {
    // given
    const Stub = createRoutesStub([{ path: "/", Component: () => <Layout>content</Layout> }]);

    // when
    const html = renderToStaticMarkup(<Stub />);

    // then
    expect(html).toContain(`<meta name="theme-color" content="${manifest.theme_color}"/>`);
  });
});
