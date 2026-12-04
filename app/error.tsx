"use client";

import Link from "next/link";
import { useEffect } from "react";

export default function ErrorPage({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <main className="mx-auto flex min-h-[60vh] w-full max-w-2xl flex-col items-start justify-center px-5 py-20 sm:px-8">
      <p className="font-mono text-[11px] uppercase tracking-[0.24em] text-warm">
        Error inesperado
      </p>
      <h1 className="mt-4 text-balance font-serif text-5xl leading-[1.02] tracking-tight text-ink">
        Algo se rompió en el camino.
      </h1>
      <p className="mt-4 max-w-md text-base leading-7 text-muted">
        La API en Go o la base SQLite no respondieron como esperábamos. Podés
        reintentar o volver al listado.
      </p>
      {error.digest ? (
        <p className="mt-3 font-mono text-xs text-muted">digest: {error.digest}</p>
      ) : null}
      <div className="mt-8 flex flex-wrap gap-3">
        <button
          type="button"
          onClick={reset}
          className="rounded-full bg-ink px-5 py-2.5 text-sm font-medium text-paper transition hover:bg-accent"
        >
          Reintentar
        </button>
        <Link
          href="/"
          className="rounded-full border border-line bg-card px-5 py-2.5 text-sm text-muted transition hover:border-accent/40 hover:text-accent"
        >
          Volver al blog
        </Link>
      </div>
    </main>
  );
}
