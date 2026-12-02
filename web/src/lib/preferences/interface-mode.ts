"use client";

import { useSyncExternalStore } from "react";

import { getClientCookie, setClientCookie } from "@/lib/cookie.client";

const eventName = "artex-interface-mode";

export function isModernInterface() {
  return typeof document !== "undefined" && getClientCookie("artex_interface") === "modern";
}

export function setModernInterface(modern: boolean) {
  setClientCookie("artex_interface", modern ? "modern" : "classic", 365);
  window.dispatchEvent(new Event(eventName));
}

function subscribe(update: () => void) {
  window.addEventListener(eventName, update);
  window.addEventListener("focus", update);
  return () => {
    window.removeEventListener(eventName, update);
    window.removeEventListener("focus", update);
  };
}

export function useModernInterface() {
  return useSyncExternalStore(subscribe, isModernInterface, () => false);
}

export function preferredLandingPage() {
  return isModernInterface() ? "/dashboard" : "/function/tasks";
}
