import type { NextConfig } from "next";

// Proxy the Management API through Next so the browser talks same-origin
// (no CORS, no backend change). Override the target with API_URL in the env.
const API = process.env.API_URL ?? "http://localhost:8080";
const DELIVERY = process.env.DELIVERY_URL ?? "http://localhost:8081";

const nextConfig: NextConfig = {
  output: "standalone", // self-contained server bundle for the Docker image
  async rewrites() {
    return [
      { source: "/admin/:path*", destination: `${API}/admin/:path*` },
      // Public Delivery API — used for media previews (<img src="/api/media/…">).
      { source: "/api/:path*", destination: `${DELIVERY}/api/:path*` },
    ];
  },
};

export default nextConfig;
