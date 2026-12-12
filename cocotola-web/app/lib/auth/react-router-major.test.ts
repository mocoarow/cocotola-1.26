import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

const webPackageJsonPath = "../../../package.json";
const playwrightPackageJsonPath = "../../../../cocotola-test/playwright/package.json";

type PackageJson = {
  dependencies?: Record<string, string>;
  devDependencies?: Record<string, string>;
};

function readPackageJson(relativePath: string): PackageJson {
  return JSON.parse(readFileSync(resolve(import.meta.dirname, relativePath), "utf8"));
}

function reactRouterMajor(pkg: PackageJson): string | undefined {
  const version = pkg.dependencies?.["react-router"] ?? pkg.devDependencies?.["react-router"];
  return version?.match(/^\D*(\d+)/)?.[1];
}

describe("react-router major version", () => {
  it("should be read from the cocotola-web package.json", () => {
    // given
    const web = readPackageJson(webPackageJsonPath);

    // when
    const webMajor = reactRouterMajor(web);

    // then
    expect(webMajor).toMatch(/^\d+$/);
  });

  it("should match between cocotola-web and the Playwright session cookie helper", () => {
    // given
    const web = readPackageJson(webPackageJsonPath);
    const playwright = readPackageJson(playwrightPackageJsonPath);

    // when
    const webMajor = reactRouterMajor(web);
    const playwrightMajor = reactRouterMajor(playwright);

    // then
    expect(playwrightMajor).toBe(webMajor);
  });
});
