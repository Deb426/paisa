<script lang="ts">
  import { afterNavigate, beforeNavigate } from "$app/navigation";
  import { onMount } from "svelte";
  import { followCursor, delegate, hideAll } from "tippy.js";
  import _ from "lodash";
  import { ajax } from "$lib/utils";
  import { editorState } from "$lib/editor";
  import Spinner from "$lib/components/Spinner.svelte";
  import Navbar from "$lib/components/Navbar.svelte";
  import { willClearTippy, willRefresh } from "../../store";

  let isBurger: boolean = null;

  function clearTippy() {
    hideAll();
  }

  function setupTippy() {
    delegate("body", {
      target: "[data-tippy-content]",
      theme: "light",
      onShow: (instance) => {
        const content = instance.reference.getAttribute("data-tippy-content");
        if (!_.isEmpty(content)) {
          instance.setContent(content);
        } else {
          return false;
        }
      },
      maxWidth: "none",
      delay: 0,
      allowHTML: true,
      followCursor: true,
      popperOptions: {
        modifiers: [
          {
            name: "flip",
            options: {
              fallbackPlacements: ["auto"]
            }
          }
        ]
      },
      plugins: [followCursor]
    });
  }

  willClearTippy.subscribe(clearTippy);
  beforeNavigate(clearTippy);
  willRefresh.subscribe(() => {
    clearTippy();
    setupTippy();
  });

  afterNavigate(() => {
    isBurger = null;
    setupTippy();
  });

  onMount(() => {
    const clientId = window.crypto.randomUUID
      ? window.crypto.randomUUID()
      : `${Date.now()}-${Math.random().toString(36).slice(2)}`;

    let journalDirty = false;
    let lastInteractionAt = Date.now();
    let reportTimer: number | undefined;
    const reportStatus = () => {
      reportTimer = undefined;
      void ajax("/api/idle", {
        method: "POST",
        body: JSON.stringify({
          clientId,
          journalDirty,
          active:
            document.visibilityState === "visible" && Date.now() - lastInteractionAt < 90_000
        }),
        background: true,
        keepalive: true
      }).catch(() => {});
    };
    const scheduleStatusReport = () => {
      if (reportTimer !== undefined) {
        window.clearTimeout(reportTimer);
      }
      reportTimer = window.setTimeout(reportStatus, 250);
    };
    const markActive = () => {
      lastInteractionAt = Date.now();
      scheduleStatusReport();
    };
    const unsubscribe = editorState.subscribe((state) => {
      if (journalDirty !== state.hasUnsavedChanges) {
        journalDirty = state.hasUnsavedChanges;
        scheduleStatusReport();
      }
    });

    const heartbeat = window.setInterval(reportStatus, 30_000);
    document.addEventListener("pointerdown", markActive, { passive: true });
    document.addEventListener("pointermove", markActive, { passive: true });
    document.addEventListener("keydown", markActive, { passive: true });
    document.addEventListener("wheel", markActive, { passive: true });
    document.addEventListener("touchstart", markActive, { passive: true });
    document.addEventListener("visibilitychange", scheduleStatusReport);
    window.addEventListener("focus", markActive);
    window.addEventListener("pagehide", reportStatus);
    reportStatus();

    return () => {
      unsubscribe();
      window.clearInterval(heartbeat);
      if (reportTimer !== undefined) {
        window.clearTimeout(reportTimer);
      }
      document.removeEventListener("pointerdown", markActive);
      document.removeEventListener("pointermove", markActive);
      document.removeEventListener("keydown", markActive);
      document.removeEventListener("wheel", markActive);
      document.removeEventListener("touchstart", markActive);
      document.removeEventListener("visibilitychange", scheduleStatusReport);
      window.removeEventListener("focus", markActive);
      window.removeEventListener("pagehide", reportStatus);
    };
  });
</script>

{#key $willRefresh}
  <Navbar bind:isBurger />

  <Spinner>
    <slot />
  </Spinner>
{/key}
