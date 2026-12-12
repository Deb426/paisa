import { get, readonly, writable } from "svelte/store";

export type ColorTheme = "light" | "dark";
export type ThemePreference = "system" | ColorTheme;

const mediaQuery = "(prefers-color-scheme: dark)";

const preference = writable<ThemePreference>("system");
export const themePreference = readonly(preference);

// Existing chart/color helpers always need a resolved light or dark theme.
export function getColorPreference(): ColorTheme {
  const value = get(preference);
  if (value !== "system") return value;
  return typeof window !== "undefined" && window.matchMedia(mediaQuery).matches ? "dark" : "light";
}

export function setColorPreference(value: ThemePreference) {
  preference.set(value);
}

// Owned by the root layout, so page refreshes do not register extra listeners.
export function initializeTheme(onChange: (theme: ColorTheme) => void) {
  const media = window.matchMedia(mediaQuery);
  const apply = () => {
    const theme = getColorPreference();
    document.documentElement.dataset.theme = theme;
    document.documentElement.style.colorScheme = theme;
    onChange(theme);
  };
  const onSystemChange = () => {
    if (get(preference) === "system") apply();
  };
  const unsubscribe = preference.subscribe(apply);
  media.addEventListener("change", onSystemChange);

  return () => {
    unsubscribe();
    media.removeEventListener("change", onSystemChange);
  };
}
