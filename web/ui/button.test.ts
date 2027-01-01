import { expect, test } from "bun:test";
import { buttonVariants } from "./button";

test("outline buttons share the form-control edge colour", () => {
  const classes = buttonVariants({ variant: "outline" }).split(" ");
  expect(classes).toContain("border-input");
  expect(classes).not.toContain("border-border");
});
