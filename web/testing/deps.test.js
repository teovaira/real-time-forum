// @vitest-environment node
import { readFileSync, readdirSync, existsSync } from "node:fs";
import { test, expect } from "vitest";
test("package.json is private, uses ES modules, and has no runtime dependencies", () => {
  const file = new URL("../../package.json", import.meta.url);
  const jsonStr = readFileSync(file, "utf-8");
  const jsonObj = JSON.parse(jsonStr);
  expect(jsonObj).not.toHaveProperty("dependencies");
  expect(jsonObj).toHaveProperty("type", "module");
  expect(jsonObj).toHaveProperty("private", true);
});
test("browser JavaScript contains no bare imports", () => {
  const jsDir = new URL("../static/js/", import.meta.url);
  expect(existsSync(jsDir)).toBe(true);
  const files = readdirSync(jsDir, { recursive: true });
  const jsFiles = files.filter(
    (name) => name.endsWith(".js") && !name.endsWith(".test.js"),
  );
  expect(jsFiles.length).toBeGreaterThan(0);
  const bareImportPattern =
    /^\s*(?:import|export)\b(?:[^;"']*?\bfrom\s*|\s*\(?\s*)["'][^./]/m;
  for (const name of jsFiles) {
    const filePath = new URL(name, jsDir);
    const jsStr = readFileSync(filePath, "utf-8");
    expect(
      bareImportPattern.test(jsStr),
      `Unexpected bare import in ${name}`,
    ).toBe(false);
  }
});
test("exist exactly one HTML file", () => {
  const webDir = new URL("../", import.meta.url);
  const files = readdirSync(webDir, { recursive: true });
  const htmlFiles = files.filter((name) => name.endsWith(".html"));
  expect(htmlFiles.length).toBe(1);
  expect(htmlFiles[0]).toBe("index.html");
});
