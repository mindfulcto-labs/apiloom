import type { NextConfig } from "next";
import { createMDX } from "fumadocs-mdx/next";
import bundleAnalyzer from "@next/bundle-analyzer";

const withBundleAnalyzer = bundleAnalyzer({
  enabled: process.env.ANALYZE === "true",
});

const nextConfig: NextConfig = {
  output: "standalone",
  reactStrictMode: true,
  experimental: {
    optimizePackageImports: ["lucide-react", "recharts", "date-fns"],
  },
  async headers() {
    return [
      {
        source: "/(.*)",
        headers: [
          // Block indexing in non-production environments
          ...(process.env.NODE_ENV !== "production"
            ? [{ key: "X-Robots-Tag", value: "noindex" }]
            : []),
        ],
      },
    ];
  },
};

const withMDX = createMDX();

export default withBundleAnalyzer(withMDX(nextConfig));
