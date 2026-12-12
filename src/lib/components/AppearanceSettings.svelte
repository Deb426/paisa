<script lang="ts">
  import {
    appearancePreference,
    editorFontOptions,
    setEditorFont,
    setUiFont,
    uiFontOptions
  } from "$lib/appearance";
  import { setColorPreference, themePreference, type ThemePreference } from "$lib/theme";
  import { refresh } from "../../store";

  function changeTheme(event: Event) {
    const select = event.currentTarget as HTMLSelectElement;
    const next = select.value as ThemePreference;
    if (refresh()) {
      setColorPreference(next);
    } else {
      select.value = $themePreference;
    }
  }

  function changeUiFont(event: Event) {
    setUiFont(
      (event.currentTarget as HTMLSelectElement).value as (typeof uiFontOptions)[number]["value"]
    );
  }

  function changeEditorFont(event: Event) {
    setEditorFont(
      (event.currentTarget as HTMLSelectElement)
        .value as (typeof editorFontOptions)[number]["value"]
    );
  }
</script>

<div class="box px-3 appearance-settings" style="max-width: 1024px;">
  <h2 class="title is-5">Appearance</h2>

  <div class="field is-horizontal">
    <div class="field-label is-small">
      <label for="color-theme" class="label">Color theme</label>
    </div>
    <div class="field-body">
      <div class="field">
        <div class="control">
          <div class="select is-small">
            <select id="color-theme" value={$themePreference} on:change={changeTheme}>
              <option value="system">System</option>
              <option value="light">Light</option>
              <option value="dark">Dark</option>
            </select>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div class="field is-horizontal">
    <div class="field-label is-small">
      <label for="ui-font" class="label">Interface font</label>
    </div>
    <div class="field-body">
      <div class="field">
        <div class="control">
          <div class="select is-small">
            <select id="ui-font" value={$appearancePreference.uiFont} on:change={changeUiFont}>
              {#each uiFontOptions as font}
                <option value={font.value}>{font.label}</option>
              {/each}
            </select>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div class="field is-horizontal">
    <div class="field-label is-small">
      <label for="editor-font" class="label">Editor font</label>
    </div>
    <div class="field-body">
      <div class="field">
        <div class="control">
          <div class="select is-small">
            <select
              id="editor-font"
              value={$appearancePreference.editorFont}
              on:change={changeEditorFont}
            >
              {#each editorFontOptions as font}
                <option value={font.value}>{font.label}</option>
              {/each}
            </select>
          </div>
        </div>
      </div>
    </div>
  </div>
</div>
