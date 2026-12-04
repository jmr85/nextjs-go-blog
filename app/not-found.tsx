import Link from "next/link";

export default function NotFound() {
  return (
    <main className="mx-auto flex min-h-[60vh] w-full max-w-2xl flex-col items-start justify-center px-5 py-20 sm:px-8">
      <p className="font-mono text-[11px] uppercase tracking-[0.24em] text-accent">
        404 · not found
      </p>
      <h1 className="mt-4 text-balance font-serif text-5xl leading-[1.02] tracking-tight text-ink">
        Esta página no existe.
      </h1>
      <p className="mt-4 max-w-md text-base leading-7 text-muted">
        Puede que el post se haya movido, que el slug esté mal o que todavía no lo
        hayamos escrito.
      </p>
      <Link
        href="/"
        className="mt-8 rounded-full bg-ink px-5 py-2.5 text-sm font-medium text-paper transition hover:bg-accent"
      >
        Volver al blog
      </Link>
    </main>
  );
}
