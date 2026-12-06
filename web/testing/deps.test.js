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
  const file = new URL("../static/js/", import.meta.url);
  expect(existsSync(file)).toBe(true);
  const files = readdirSync(file, { recursive: true });
  const jsFiles = files.filter(
    (name) => name.endsWith(".js") && !name.endsWith(".test.js"),
  );
  expect(jsFiles.length).toBeGreaterThan(0);
  for (const name of jsFiles) {
    const filePath = new URL(name, file);
    const jsStr = readFileSync(filePath, "utf-8");
    const patternEnd = /\b(from|import)\b\s*\(?\s*["'][^./]/;
    expect(patternEnd.test(jsStr), `Unexpected bare import in ${name}`).toBe(
      false,
    );
  }
});
test("exist exactly one HTML file", () => {
  const file = new URL("../", import.meta.url);
  const files = readdirSync(file, { recursive: true });
  const htmlFiles = files.filter((name) => name.endsWith(".html"));
  expect(htmlFiles.length).toBe(1);
  expect(htmlFiles[0]).toBe("index.html");
});
