import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // 静态导出（仅生产构建时启用，通过 NEXT_OUTPUT=export 环境变量控制）
  // Dev 模式不启用，否则 rewrites 代理会被禁用
  ...(process.env.NEXT_OUTPUT === "export"
    ? { output: "export" as const }
    : {}),

  // API 代理到 Go 后端（仅开发模式有效）
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: "http://localhost:8080/api/:path*",
      },
    ];
  },
};

export default nextConfig;
