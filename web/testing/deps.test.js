import { readFileSync } from "node:fs";
import { test, expect } from "vitest";
test("package.json is private, uses ES modules, and has no runtime dependencies", () => {
  const file = new URL("../../package.json", import.meta.url);
  const jsonStr = readFileSync(file, "utf-8");
  const jsonObj = JSON.parse(jsonStr);
  expect(jsonObj).not.toHaveProperty("dependencies");
  expect(jsonObj).toHaveProperty("type", "module");
  expect(jsonObj).toHaveProperty("private", true);
});
