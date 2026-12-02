"use client";

import { useEffect } from "react";

import { preferredLandingPage } from "@/lib/preferences/interface-mode";

export default function Home() {
  useEffect(() => window.location.replace(preferredLandingPage()), []);
  return null;
}
