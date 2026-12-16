import { readonly, writable } from "svelte/store";

export const uiFontOptions = [
  { value: "roboto-flex", label: "Roboto Flex" },
  { value: "roboto-mono", label: "Roboto Mono" },
  { value: "free-mono", label: "FreeMono" },
  { value: "free-mono-bold", label: "FreeMono Bold" },
  { value: "system-sans", label: "System sans-serif" },
  { value: "serif", label: "Serif" }
] as const;

export const editorFontOptions = [
  { value: "roboto-mono", label: "Roboto Mono" },
  { value: "roboto-flex", label: "Roboto Flex" },
  { value: "free-mono", label: "FreeMono" },
  { value: "free-mono-bold", label: "FreeMono Bold" },
  { value: "system-monospace", label: "System monospace" },
  { value: "system-sans", label: "System sans-serif" }
] as const;

export type UiFont = (typeof uiFontOptions)[number]["value"];
export type EditorFont = (typeof editorFontOptions)[number]["value"];

interface AppearancePreference {
  uiFont: UiFont;
  editorFont: EditorFont;
}

const storageKey = "appearance-preference";
const defaultPreference: AppearancePreference = {
  uiFont: "roboto-flex",
  editorFont: "roboto-mono"
};

const uiFontFamilies: Record<UiFont, string> = {
  "roboto-flex": '"Roboto Flex Variable", sans-serif',
  "roboto-mono": '"Roboto Mono Variable", monospace',
  "free-mono": '"FreeMono", monospace',
  "free-mono-bold": '"FreeMono", monospace',
  "system-sans": "system-ui, sans-serif",
  serif: "serif"
};

const uiFontWeights: Record<UiFont, string> = {
  "roboto-flex": "400",
  "roboto-mono": "400",
  "free-mono": "400",
  "free-mono-bold": "700",
  "system-sans": "400",
  serif: "400"
};

const editorFontFamilies: Record<EditorFont, string> = {
  "roboto-mono": '"Roboto Mono Variable", monospace',
  "roboto-flex": '"Roboto Flex Variable", sans-serif',
  "free-mono": '"FreeMono", monospace',
  "free-mono-bold": '"FreeMono", monospace',
  "system-monospace": "monospace",
  "system-sans": "system-ui, sans-serif"
};

const editorFontWeights: Record<EditorFont, string> = {
  "roboto-mono": "400",
  "roboto-flex": "400",
  "free-mono": "400",
  "free-mono-bold": "700",
  "system-monospace": "400",
  "system-sans": "400"
};

function isUiFont(value: unknown): value is UiFont {
  return uiFontOptions.some((option) => option.value === value);
}

function isEditorFont(value: unknown): value is EditorFont {
  return editorFontOptions.some((option) => option.value === value);
}

function readPreference(): AppearancePreference {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) || "{}");
    return {
      uiFont: isUiFont(saved.uiFont) ? saved.uiFont : defaultPreference.uiFont,
      editorFont: isEditorFont(saved.editorFont) ? saved.editorFont : defaultPreference.editorFont
    };
  } catch {
    return defaultPreference;
  }
}

const preference = writable<AppearancePreference>(readPreference());
export const appearancePreference = readonly(preference);

function applyPreference(value: AppearancePreference) {
  if (typeof document === "undefined") return;

  document.documentElement.style.setProperty("--app-font-family", uiFontFamilies[value.uiFont]);
  document.documentElement.style.setProperty("--app-font-weight", uiFontWeights[value.uiFont]);
  document.documentElement.style.setProperty(
    "--editor-font-family",
    editorFontFamilies[value.editorFont]
  );
  document.documentElement.style.setProperty(
    "--editor-font-weight",
    editorFontWeights[value.editorFont]
  );
}

preference.subscribe((value) => {
  try {
    localStorage.setItem(storageKey, JSON.stringify(value));
  } catch {
    // Keep the appearance preference working for this session when storage is unavailable.
  }
  applyPreference(value);
});

export function setUiFont(value: UiFont) {
  preference.update((current) => ({ ...current, uiFont: value }));
}

export function setEditorFont(value: EditorFont) {
  preference.update((current) => ({ ...current, editorFont: value }));
}
