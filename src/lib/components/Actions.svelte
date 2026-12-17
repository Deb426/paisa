<script lang="ts">
  import { onMount } from "svelte";
  import { sync } from "$lib/sync";
  import { isLoggedIn, isMobile, logout } from "$lib/utils";
  import { refresh } from "../../store";
  import { obscure } from "../../persisted_store";
  import { goto } from "$app/navigation";
  import * as toast from "bulma-toast";
  import FontSettings from "./FontSettings.svelte";
  import DataDirectorySetting from "./DataDirectorySetting.svelte";

  async function syncWithLoader(request: Record<string, any>) {
    try {
      await sync(request);
    } finally {
      refresh();
    }
  }

  const obscureId = "obscure";
  let last = $obscure;
  obscure.subscribe(() => {
    if ($obscure === last) return;

    refresh();
  });

  function doLogout() {
    logout();
    goto("/login");
  }

  let showLogout = isLoggedIn();
  let isFullscreen = false;
  let desktopApp: DesktopApp = null;
  let showTrayControls = false;
  let traySettings: TraySettings = { closeToTray: true, startOnLogin: false };

  onMount(() => {
    const updateFullscreen = () => {
      isFullscreen = Boolean(document.fullscreenElement);
    };
    document.addEventListener("fullscreenchange", updateFullscreen);

    if (typeof runtime !== "undefined" && runtime.WindowIsFullscreen) {
      runtime.WindowIsFullscreen().then((fullscreen) => (isFullscreen = fullscreen));
    }

    let stopListening = () => {};
    const app = window.go?.main?.App;
    if (app?.SupportsTray && app.GetTraySettings) {
      (async () => {
        try {
          if (!(await app.SupportsTray())) return;
          desktopApp = app;
          showTrayControls = true;
          traySettings = await app.GetTraySettings();
        } catch (error) {
          showTraySettingsError(error);
        }
      })();
      if (typeof runtime !== "undefined" && runtime.EventsOn) {
        stopListening = runtime.EventsOn("paisa:tray-settings", (settings: TraySettings) => {
          traySettings = settings;
        });
      }
    }

    return () => {
      document.removeEventListener("fullscreenchange", updateFullscreen);
      stopListening();
    };
  });

  function showTraySettingsError(error: unknown) {
    const message = error instanceof Error ? error.message : String(error);
    toast.toast({
      message: `Could not update tray settings: ${message}`,
      type: "is-danger",
      duration: 7000
    });
  }

  async function setCloseToTray(enabled: boolean) {
    if (!desktopApp?.SetCloseToTray) return;
    const previous = traySettings.closeToTray;
    traySettings = { ...traySettings, closeToTray: enabled };
    try {
      await desktopApp.SetCloseToTray(enabled);
    } catch (error) {
      traySettings = { ...traySettings, closeToTray: previous };
      showTraySettingsError(error);
    }
  }

  async function setStartOnLogin(enabled: boolean) {
    if (!desktopApp?.SetStartOnLogin) return;
    const previous = traySettings.startOnLogin;
    traySettings = { ...traySettings, startOnLogin: enabled };
    try {
      await desktopApp.SetStartOnLogin(enabled);
    } catch (error) {
      traySettings = { ...traySettings, startOnLogin: previous };
      showTraySettingsError(error);
    }
  }

  function onCloseToTrayChange(event: Event) {
    const input = event.currentTarget;
    if (input instanceof HTMLInputElement) setCloseToTray(input.checked);
  }

  function onStartOnLoginChange(event: Event) {
    const input = event.currentTarget;
    if (input instanceof HTMLInputElement) setStartOnLogin(input.checked);
  }

  function quitCompletely() {
    desktopApp?.QuitCompletely?.();
  }

  async function toggleFullscreen() {
    if (typeof runtime !== "undefined" && runtime.WindowFullscreen && runtime.WindowUnfullscreen) {
      const currentFullscreen = runtime.WindowIsFullscreen
        ? await runtime.WindowIsFullscreen()
        : isFullscreen;
      if (currentFullscreen) {
        runtime.WindowUnfullscreen();
        isFullscreen = false;
      } else {
        runtime.WindowFullscreen();
        isFullscreen = true;
      }
      return;
    }

    if (document.fullscreenElement) {
      await document.exitFullscreen();
    } else {
      await document.documentElement.requestFullscreen();
    }
  }
</script>

<div class="dropdown ml-2 is-hoverable {isMobile() ? 'is-left' : 'is-right'}">
  <div class="dropdown-trigger dropdown-icon">
    <button class="button is-large" aria-haspopup="true">
      <span class="icon">
        <i class="fas fa-ellipsis-vertical" />
      </span>
    </button>
  </div>
  <div class="dropdown-menu" id="dropdown-menu4" role="menu">
    <div class="dropdown-content">
      <DataDirectorySetting compact />
      {#if showTrayControls}
        <a class="dropdown-item icon-text">
          <label for="close-to-tray" class="cursor-pointer w-full inline-block">
            <input
              id="close-to-tray"
              type="checkbox"
              checked={traySettings.closeToTray}
              on:change={onCloseToTrayChange}
            />
            <span class="ml-1">Keep Paisa in the tray when the window closes</span>
          </label>
        </a>
        <a class="dropdown-item icon-text">
          <label for="start-on-login" class="cursor-pointer w-full inline-block">
            <input
              id="start-on-login"
              type="checkbox"
              checked={traySettings.startOnLogin}
              on:change={onStartOnLoginChange}
            />
            <span class="ml-1">Start at login, minimized</span>
          </label>
        </a>
        <a on:click={quitCompletely} class="dropdown-item icon-text">
          <span class="icon is-small">
            <i class="fas fa-power-off" />
          </span>
          <span>Quit Paisa completely</span>
        </a>
        <hr class="dropdown-divider" />
      {/if}
      <a on:click={(_e) => syncWithLoader({ prices: true })} class="dropdown-item icon-text">
        <span class="icon is-small">
          <i class="fas fa-dollar-sign" />
        </span>
        <span>Update Prices</span></a
      >
      <a on:click={(_e) => syncWithLoader({ portfolios: true })} class="dropdown-item icon-text">
        <span class="icon is-small">
          <i class="fas fa-layer-group" />
        </span>
        <span>Update Mutual Fund Portfolios</span></a
      >
      <hr class="dropdown-divider" />
      <FontSettings />
      <hr class="dropdown-divider" />
      <a on:click={toggleFullscreen} class="dropdown-item icon-text">
        <span class="icon is-small">
          <i class="fas {isFullscreen ? 'fa-compress' : 'fa-expand'}" />
        </span>
        <span>{isFullscreen ? "Exit fullscreen" : "Fullscreen"}</span>
      </a>
      <hr class="dropdown-divider" />
      <a class="dropdown-item icon-text">
        <label for={obscureId} class="cursor-pointer w-full inline-block">
          <input bind:checked={$obscure} id={obscureId} type="checkbox" class="is-hidden" />
          <span class="ml-0 icon is-small">
            <i class="fas {$obscure ? 'fa-eye-slash' : 'fa-eye'}" />
          </span>
          <span>{$obscure ? "Show" : "Hide"} numbers</span>
        </label>
      </a>
      {#if showLogout}
        <hr class="dropdown-divider" />
        <a on:click={(_e) => doLogout()} class="dropdown-item icon-text">
          <span class="icon is-small">
            <i class="fas fa-arrow-right-from-bracket" />
          </span>
          <span>Logout</span>
        </a>
      {/if}
    </div>
  </div>
</div>
