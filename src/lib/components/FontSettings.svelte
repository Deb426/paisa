<script lang="ts">
  import {
    appearancePreference,
    editorFontOptions,
    setEditorFont,
    setUiFont,
    uiFontOptions,
    type EditorFont,
    type UiFont
  } from "$lib/appearance";

  function updateUiFont(event: Event) {
    setUiFont((event.currentTarget as HTMLSelectElement).value as UiFont);
  }

  function updateEditorFont(event: Event) {
    setEditorFont((event.currentTarget as HTMLSelectElement).value as EditorFont);
  }
</script>

<div class="dropdown-item font-settings">
  <div class="field">
    <label class="label" for="interface-font">Interface font</label>
    <div class="control">
      <div class="select is-small is-fullwidth">
        <select id="interface-font" value={$appearancePreference.uiFont} on:change={updateUiFont}>
          {#each uiFontOptions as option}
            <option value={option.value}>{option.label}</option>
          {/each}
        </select>
      </div>
    </div>
  </div>

  <div class="field mb-1">
    <label class="label" for="editor-font">Editor font</label>
    <div class="control">
      <div class="select is-small is-fullwidth">
        <select
          id="editor-font"
          value={$appearancePreference.editorFont}
          on:change={updateEditorFont}
        >
          {#each editorFontOptions as option}
            <option value={option.value}>{option.label}</option>
          {/each}
        </select>
      </div>
    </div>
  </div>
</div>

<style>
  .font-settings {
    min-width: 17rem;
  }

  .font-settings .label {
    font-size: 0.75rem;
    font-weight: 600;
    margin-bottom: 0.25rem;
  }
</style>
