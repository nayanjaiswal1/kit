import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { renderToStaticMarkup } from "react-dom/server";
import { PasswordInput } from "./password-input";
import { Switch } from "./switch";

const css = readFileSync(new URL("../styles/components.css", import.meta.url), "utf8");
const coarse = css.slice(css.indexOf("@media (pointer: coarse)"), css.indexOf(".touch-target"));

test("switch and segmented items are 44px to touch", () => {
  expect(renderToStaticMarkup(<Switch />)).toContain("hit-area");
  expect(coarse).toMatch(/\.hit-area::after \{[^}]*height: 44px/);
  expect(coarse).toMatch(/\.segmented-item \{[^}]*height: 44px/);
});

test("the reveal button takes translated labels", () => {
  expect(renderToStaticMarkup(<PasswordInput />)).toContain('aria-label="Show password"');
  expect(renderToStaticMarkup(<PasswordInput showLabel="पासवर्ड दिखाएँ" />)).toContain('aria-label="पासवर्ड दिखाएँ"');
});
