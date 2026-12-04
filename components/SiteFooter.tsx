import Link from "next/link";

export function SiteFooter() {
  return (
    <footer className="mt-24 border-t border-line">
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-5 px-5 py-10 text-sm text-muted sm:flex-row sm:items-center sm:justify-between sm:px-8">
        <p>
          Next.js 16.5 · Go Route Handlers · SQLite pure-Go.{" "}
          <span className="text-ink">Experimental, no production-ready.</span>
        </p>
        <div className="flex flex-wrap items-center gap-4">
          <a
            href="https://github.com/jmr85/nextjs-go-blog"
            target="_blank"
            rel="noreferrer"
            className="transition hover:text-ink"
          >
            GitHub
          </a>
          <Link href="/rss.xml" className="transition hover:text-ink">
            RSS
          </Link>
          <Link href="/admin" className="transition hover:text-ink">
            Admin
          </Link>
        </div>
      </div>
    </footer>
  );
}
