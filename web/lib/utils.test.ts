import { describe, expect, it } from "bun:test";
import { safeNextPath } from "./utils";

describe("safeNextPath", () => {
  it("keeps internal paths", () => {
    expect(safeNextPath("/projects/app?x=1#y")).toBe("/projects/app?x=1#y");
  });
  it.each(["https://evil.com", "//evil.com", "/\\evil.com", "projects", "", null, undefined])("rejects %s", (v) => {
    expect(safeNextPath(v)).toBeNull();
  });
});
