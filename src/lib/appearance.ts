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

type UiFont = (typeof uiFontOptions)[number]["value"];
type EditorFont = (typeof editorFontOptions)[number]["value"];

export interface AppearancePreference {
  ui_font: UiFont;
  editor_font: EditorFont;
}

export const defaultAppearance: AppearancePreference = {
  ui_font: "roboto-flex",
  editor_font: "roboto-mono"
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

export function applyAppearancePreference(value?: Partial<AppearancePreference>) {
  if (typeof document === "undefined") return;

  const uiFont = isUiFont(value?.ui_font) ? value.ui_font : defaultAppearance.ui_font;
  const editorFont = isEditorFont(value?.editor_font)
    ? value.editor_font
    : defaultAppearance.editor_font;

  document.documentElement.style.setProperty("--app-font-family", uiFontFamilies[uiFont]);
  document.documentElement.style.setProperty("--app-font-weight", uiFontWeights[uiFont]);
  document.documentElement.style.setProperty(
    "--editor-font-family",
    editorFontFamilies[editorFont]
  );
  document.documentElement.style.setProperty("--editor-font-weight", editorFontWeights[editorFont]);
}
