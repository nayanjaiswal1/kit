import { describe, expect, it } from "bun:test";
import { EditorEcho } from "./editor-echo";

describe("EditorEcho", () => {
  it("ignores the editor's own values, even late or with renders skipped", () => {
    const echo = new EditorEcho();
    for (const typed of ["a", "ab", "abc", "abcd"]) echo.typed(typed);
    expect(echo.isExternal("a")).toBe(false);
    expect(echo.isExternal("abc")).toBe(false);
    expect(echo.isExternal("abcd")).toBe(false);
  });

  it("applies a change made outside the editor, including a return to text typed earlier", () => {
    const echo = new EditorEcho();
    echo.typed("a");
    echo.typed("ab");
    expect(echo.isExternal("ab")).toBe(false);
    expect(echo.isExternal("a")).toBe(true);
    expect(echo.isExternal("starter")).toBe(true);
  });
});
