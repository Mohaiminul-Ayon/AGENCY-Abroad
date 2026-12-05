import type { MetadataRoute } from "next";

// Makes the site installable as a desktop/phone app (Chrome/Edge "Install", Safari "Add to Home Screen").
export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Agent Abroad",
    short_name: "Agent Abroad",
    description: "AI study-abroad assistant: funded PhD/Masters, scholarships, fee waivers and professor matching.",
    start_url: "/",
    scope: "/",
    display: "standalone",
    background_color: "#0b0d12",
    theme_color: "#0b0d12",
    icons: [
      { src: "/icon/192", sizes: "192x192", type: "image/png" },
      { src: "/icon/512", sizes: "512x512", type: "image/png" },
      { src: "/icon/512", sizes: "512x512", type: "image/png", purpose: "maskable" },
    ],
  };
}
