import Link from "next/link";

const navItems = [
  { href: "/", label: "Posts" },
  { href: "/admin", label: "Admin" },
  { href: "/rss.xml", label: "RSS" },
];

export function SiteHeader() {
  return (
    <header className="sticky top-0 z-40 border-b border-line/80 bg-paper/85 backdrop-blur-md">
      <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-6 px-5 py-4 sm:px-8">
        <Link href="/" className="group flex items-center gap-3">
          <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-ink font-mono text-[13px] font-bold tracking-tight text-paper transition group-hover:bg-accent">
            Go
          </span>
          <span className="flex flex-col leading-none">
            <span className="font-serif text-lg tracking-tight">Go / Blog</span>
            <span className="mt-1 font-mono text-[10px] uppercase tracking-[0.22em] text-muted">
              Next.js 16.5
            </span>
          </span>
        </Link>

        <nav className="flex items-center gap-1 text-sm">
          {navItems.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              className="rounded-full px-3 py-2 text-muted transition hover:bg-ink/5 hover:text-ink"
            >
              {item.label}
            </Link>
          ))}
        </nav>
      </div>
    </header>
  );
}
