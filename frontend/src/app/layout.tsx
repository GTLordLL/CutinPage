import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";
import { AuthProvider } from "@/contexts/AuthContext";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "CutinPage - AI Agent 平台",
  description: "接入 DeepSeek-v4，自研工作流和工具的 AI Agent 平台",
  metadataBase: new URL("https://gtlord.cloud"),
  openGraph: {
    title: "CutinPage - AI Agent 平台",
    description: "接入 DeepSeek-v4，自研工作流和工具的 AI Agent 平台",
    url: "https://gtlord.cloud",
    siteName: "CutinPage",
    locale: "zh_CN",
    type: "website",
  },
  twitter: {
    card: "summary",
    title: "CutinPage - AI Agent 平台",
    description: "接入 DeepSeek-v4，自研工作流和工具的 AI Agent 平台",
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="zh-CN"
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <AuthProvider>{children}</AuthProvider>
      </body>
    </html>
  );
}
