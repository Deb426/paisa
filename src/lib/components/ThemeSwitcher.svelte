<script lang="ts">
  import { themePreference, type ThemePreference } from "$lib/theme";
  import { ajax, configUpdated } from "$lib/utils";
  import { defaultAppearance } from "$lib/appearance";
  import { refresh } from "../../store";
  import _ from "lodash";
  import * as toast from "bulma-toast";
  export let menuItem = false;

  const nextPreference: Record<ThemePreference, ThemePreference> = {
    system: "light",
    light: "dark",
    dark: "system"
  };

  $: next = nextPreference[$themePreference];

  async function toggle() {
    if (!refresh()) return;

    const config = _.cloneDeep(globalThis.USER_CONFIG);
    config.appearance = {
      ...defaultAppearance,
      ...config.appearance,
      theme: next
    };

    try {
      const { success, error } = await ajax("/api/config", {
        method: "POST",
        body: JSON.stringify(config),
        background: true
      });

      if (success) {
        globalThis.USER_CONFIG = config;
        configUpdated();
      } else {
        toast.toast({
          message: `Failed to save theme. ${error || ""}`,
          type: "is-danger",
          duration: 10000
        });
      }
    } catch (error) {
      toast.toast({
        message: `Failed to save theme. ${error}`,
        type: "is-danger",
        duration: 10000
      });
    }
  }
</script>

<button
  type="button"
  on:click={toggle}
  class={menuItem
    ? "dropdown-item theme-menu-item is-flex is-align-items-center is-justify-content-space-between"
    : "theme-toggle p-1"}
  title="Switch to {next} mode"
  aria-label="Switch to {next} mode"
>
  {#if menuItem}<span>Theme</span>{/if}
  {#if $themePreference === "system"}
    <svg
      aria-hidden="true"
      width="24"
      height="24"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
    >
      <rect x="3" y="3" width="18" height="13" rx="2" />
      <path d="M12 16v5m-4 0h8" />
    </svg>
  {:else}
    <svg class="sun-and-moon" aria-hidden="true" width="24" height="24" viewBox="0 0 24 24">
      <mask class="moon" id="moon-mask">
        <rect x="0" y="0" width="100%" height="100%" fill="white" />
        <circle cx="24" cy="10" r="6" fill="black" />
      </mask>
      <circle class="sun" cx="12" cy="12" r="6" mask="url(#moon-mask)" fill="currentColor" />
      <g class="sun-beams" stroke="currentColor">
        <line x1="12" y1="1" x2="12" y2="3" />
        <line x1="12" y1="21" x2="12" y2="23" />
        <line x1="4.22" y1="4.22" x2="5.64" y2="5.64" />
        <line x1="18.36" y1="18.36" x2="19.78" y2="19.78" />
        <line x1="1" y1="12" x2="3" y2="12" />
        <line x1="21" y1="12" x2="23" y2="12" />
        <line x1="4.22" y1="19.78" x2="5.64" y2="18.36" />
        <line x1="18.36" y1="5.64" x2="19.78" y2="4.22" />
      </g>
    </svg>
  {/if}
</button>

<style>
  button.theme-menu-item {
    width: 100%;
    border: 0;
    border-radius: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
</style>
