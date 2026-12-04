import type { Metadata } from "next";

import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import "./globals.css";

const siteUrl = process.env.BLOG_SITE_URL ?? "http://localhost:3000";

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: "Go / Blog — Next.js 16.5 + Go Route Handlers",
    template: "%s · Go / Blog",
  },
  description:
    "Notas sobre Next.js 16.5, Go Route Handlers experimentales, SQLite pure-Go y la migración de una API de TypeScript a Go.",
  keywords: [
    "Next.js",
    "Next.js 16.5",
    "Go",
    "Golang",
    "route.go",
    "Route Handlers",
    "SQLite",
    "modernc",
    "Turbopack",
  ],
  authors: [{ name: "Juani" }],
  openGraph: {
    type: "website",
    locale: "es_AR",
    url: siteUrl,
    siteName: "Go / Blog",
    title: "Go / Blog — Next.js 16.5 + Go Route Handlers",
    description:
      "Una API de blog en Go dentro del App Router, con SQLite pure-Go y la UI en React.",
  },
  twitter: {
    card: "summary_large_image",
    title: "Go / Blog — Next.js 16.5 + Go Route Handlers",
    description:
      "Una API de blog en Go dentro del App Router, con SQLite pure-Go y la UI en React.",
  },
  alternates: {
    canonical: "/",
    types: {
      "application/rss+xml": "/rss.xml",
    },
  },
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="es">
      <body className="min-h-dvh bg-paper text-ink antialiased">
        <SiteHeader />
        {children}
        <SiteFooter />
      </body>
    </html>
  );
}
