import { describe, expect, it } from "bun:test";
import { OFFSET_PAGE_SIZE, offsetPage } from "./pagination";

describe("offsetPage", () => {
  it("continues only after a full page", () => {
    const full = Array.from({ length: OFFSET_PAGE_SIZE }, (_, i) => i);
    expect(offsetPage(full, 100).next_cursor).toBe("200");
    expect(offsetPage([1], 200).next_cursor).toBeUndefined();
  });
});
