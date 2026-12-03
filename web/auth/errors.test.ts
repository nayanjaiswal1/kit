import { describe, expect, it } from "bun:test";
import { signInErrorMessage } from "./errors";

describe("signInErrorMessage", () => {
  it("is null without a code", () => {
    expect(signInErrorMessage(undefined)).toBeNull();
    expect(signInErrorMessage("")).toBeNull();
  });
  it("maps known and unknown codes", () => {
    expect(signInErrorMessage("missing_code")).toBe("Sign-in was cancelled.");
    expect(signInErrorMessage("<script>")).toBe("Sign-in failed. Start again.");
  });
});
