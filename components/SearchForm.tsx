"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import type { FormEvent } from "react";

export function SearchForm({
  initialQuery,
  tag,
}: {
  initialQuery: string;
  tag: string;
}) {
  const router = useRouter();

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formData = new FormData(event.currentTarget);
    const query = String(formData.get("q") ?? "").trim();

    const params = new URLSearchParams();
    if (query) params.set("q", query);
    if (tag) params.set("tag", tag);

    const search = params.toString();
    router.push(search ? `/?${search}` : "/");
  }

  const clearHref = tag ? `/?tag=${encodeURIComponent(tag)}` : "/";

  return (
    <form
      onSubmit={handleSubmit}
      className="flex w-full items-center gap-2 rounded-full border border-line bg-card p-1.5 shadow-[0_18px_50px_-40px_rgba(29,26,23,0.9)] focus-within:border-accent/50"
    >
      <span className="pl-3 text-muted" aria-hidden="true">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <circle cx="11" cy="11" r="7" />
          <path d="m20 20-3.5-3.5" />
        </svg>
      </span>
      <input
        name="q"
        defaultValue={initialQuery}
        placeholder="Buscar por título, resumen o contenido…"
        aria-label="Buscar posts"
        className="min-w-0 flex-1 bg-transparent px-1 py-2 text-sm text-ink outline-none placeholder:text-muted/70"
      />
      {initialQuery ? (
        <Link
          href={clearHref}
          className="rounded-full px-3 py-2 text-xs text-muted transition hover:text-ink"
        >
          Limpiar
        </Link>
      ) : null}
      <button
        type="submit"
        className="rounded-full bg-ink px-4 py-2 text-xs font-medium text-paper transition hover:bg-accent"
      >
        Buscar
      </button>
    </form>
  );
}
