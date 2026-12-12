import assert from "node:assert/strict";
import { beforeEach, describe, test } from "node:test";
import { get } from "svelte/store";

class SystemTheme extends EventTarget {
  matches = false;

  setDark(dark: boolean) {
    this.matches = dark;
    this.dispatchEvent(new Event("change"));
  }
}

const media = new SystemTheme();
const browser = Object.assign(new EventTarget(), { matchMedia: () => media });
const root = { dataset: { theme: "" }, style: { colorScheme: "" } };

Object.defineProperties(globalThis, {
  window: { configurable: true, value: browser },
  document: { configurable: true, value: { documentElement: root } }
});

const { getColorPreference, initializeTheme, setColorPreference, themePreference } = await import(
  "../src/lib/theme"
);

describe("theme preferences from configuration", () => {
  beforeEach(() => {
    media.matches = false;
    setColorPreference("system");
  });

  test("uses the system theme until configuration selects an explicit mode", () => {
    const resolved: string[] = [];
    const dispose = initializeTheme((value) => resolved.push(value));
    try {
      assert.equal(get(themePreference), "system");
      assert.equal(getColorPreference(), "light");
      assert.equal(root.dataset.theme, "light");
      media.setDark(true);
      assert.equal(getColorPreference(), "dark");
      assert.equal(root.dataset.theme, "dark");

      setColorPreference("light");
      media.setDark(false);
      assert.equal(root.dataset.theme, "light");
      assert.deepEqual(resolved, ["light", "dark", "light"]);
    } finally {
      dispose();
    }
  });

  test("ignores system changes in explicit modes and applies system mode immediately", () => {
    const dispose = initializeTheme(() => undefined);
    try {
      setColorPreference("dark");
      media.setDark(false);
      assert.equal(root.dataset.theme, "dark");

      setColorPreference("system");
      assert.equal(root.dataset.theme, "light");
      media.setDark(true);
      assert.equal(root.dataset.theme, "dark");
    } finally {
      dispose();
    }
  });

  test("removes system preference listeners on cleanup", () => {
    const resolved: string[] = [];
    const dispose = initializeTheme((value) => resolved.push(value));
    dispose();

    media.setDark(true);
    setColorPreference("dark");
    assert.deepEqual(resolved, ["light"]);
  });
});
