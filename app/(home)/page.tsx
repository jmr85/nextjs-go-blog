import Link from "next/link";

import { PostCard } from "@/components/PostCard";
import { SearchForm } from "@/components/SearchForm";
import { TagFilter } from "@/components/TagFilter";
import { serverListPosts, serverListTags } from "@/lib/server-api";

type HomeSearchParams = Promise<{
  q?: string | string[];
  tag?: string | string[];
}>;

function firstValue(value: string | string[] | undefined): string {
  return typeof value === "string" ? value.trim() : "";
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl border border-line/70 bg-paper/60 px-4 py-3">
      <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-muted">{label}</p>
      <p className="mt-1 font-serif text-xl text-ink">{value}</p>
    </div>
  );
}

export default async function HomePage({
  searchParams,
}: {
  searchParams: HomeSearchParams;
}) {
  const params = await searchParams;
  const query = firstValue(params.q);
  const activeTag = firstValue(params.tag);

  const [posts, tags] = await Promise.all([
    serverListPosts({ q: query, tag: activeTag, limit: 50 }),
    serverListTags(),
  ]);

  const hasFilters = Boolean(query || activeTag);
  const clearHref = "/";

  return (
    <main>
      <section className="mx-auto w-full max-w-6xl px-5 pt-14 sm:px-8 sm:pt-20">
        <div className="grid gap-10 lg:grid-cols-[1.35fr_0.65fr] lg:items-end">
          <div className="animate-rise">
            <div className="flex items-center gap-3">
              <span className="h-px w-10 bg-accent" />
              <span className="font-mono text-[11px] uppercase tracking-[0.24em] text-accent">
                Next.js 16.5 · Go Route Handlers
              </span>
            </div>
            <h1 className="mt-6 max-w-3xl text-balance font-serif text-5xl leading-[0.98] tracking-tight text-ink sm:text-6xl lg:text-7xl">
              Un blog con la API en <span className="text-accent">Go</span> y la UI en
              React.
            </h1>
            <p className="mt-6 max-w-2xl text-base leading-7 text-muted sm:text-lg">
              Notas sobre la migración de Route Handlers de TypeScript a Go, SQLite
              pure-Go y las costuras del App Router. El código corre, las limitaciones
              están documentadas y el CRUD se puede probar.
            </p>
          </div>

          <div className="grid grid-cols-3 gap-3 rounded-2xl border border-line bg-card/70 p-4 sm:p-5 lg:grid-cols-1">
            <Stat label="Posts" value={String(posts.total).padStart(2, "0")} />
            <Stat label="Tags" value={String(tags.tags.length).padStart(2, "0")} />
            <Stat label="Runtime" value="Go 1.24+" />
          </div>
        </div>
      </section>

      <section className="mx-auto mt-12 w-full max-w-6xl px-5 sm:px-8">
        <div className="flex flex-col gap-4 rounded-2xl border border-line bg-card/60 p-4 sm:p-5 lg:flex-row lg:items-center lg:justify-between">
          <div className="w-full lg:max-w-md">
            <SearchForm initialQuery={query} tag={activeTag} />
          </div>
          <TagFilter tags={tags.tags} activeTag={activeTag} query={query} />
        </div>
      </section>

      <section className="mx-auto mt-14 w-full max-w-6xl px-5 sm:px-8">
        <div className="flex items-end justify-between gap-6">
          <div>
            <p className="font-mono text-[11px] uppercase tracking-[0.24em] text-muted">
              {hasFilters ? "Resultados" : "Últimas notas"}
            </p>
            <h2 className="mt-2 font-serif text-3xl tracking-tight sm:text-4xl">
              {hasFilters
                ? `${posts.total} ${posts.total === 1 ? "post" : "posts"}`
                : "Recién salidas del horno"}
            </h2>
          </div>
          <a
            href="/rss.xml"
            className="hidden text-sm text-muted transition hover:text-accent sm:block"
          >
            Suscribirse por RSS →
          </a>
        </div>

        {posts.posts.length > 0 ? (
          <div className="mt-8 grid gap-5 md:grid-cols-2">
            {posts.posts.map((post, index) => (
              <PostCard key={post.slug} post={post} index={index} />
            ))}
          </div>
        ) : (
          <div className="mt-8 rounded-2xl border border-dashed border-line bg-card/50 px-6 py-14 text-center">
            <p className="font-serif text-2xl text-ink">No hay posts con ese filtro.</p>
            <p className="mt-2 text-sm text-muted">
              Probá con otra búsqueda o volvé a la lista completa.
            </p>
            <Link
              href={clearHref}
              className="mt-6 inline-flex rounded-full bg-ink px-5 py-2.5 text-sm font-medium text-paper transition hover:bg-accent"
            >
              Ver todos los posts
            </Link>
          </div>
        )}
      </section>

      <section className="mx-auto mt-20 w-full max-w-6xl px-5 sm:px-8">
        <div className="grid gap-6 rounded-2xl bg-ink p-6 text-paper sm:p-8 md:grid-cols-3">
          <div>
            <p className="font-mono text-[11px] uppercase tracking-[0.24em] text-accent-soft/80">
              01 / route.go
            </p>
            <h3 className="mt-3 font-serif text-2xl">Go dentro del App Router</h3>
            <p className="mt-2 text-sm leading-6 text-paper/70">
              La API vive en Go con net/http. React y el renderizado siguen en Node.
            </p>
          </div>
          <div>
            <p className="font-mono text-[11px] uppercase tracking-[0.24em] text-accent-soft/80">
              02 / SQLite
            </p>
            <h3 className="mt-3 font-serif text-2xl">Pure-Go, sin CGO</h3>
            <p className="mt-2 text-sm leading-6 text-paper/70">
              modernc.org/sqlite compila con CGO deshabilitado y sobrevive al build de
              Next.
            </p>
          </div>
          <div>
            <p className="font-mono text-[11px] uppercase tracking-[0.24em] text-accent-soft/80">
              03 / skill
            </p>
            <h3 className="mt-3 font-serif text-2xl">Migración reproducible</h3>
            <p className="mt-2 text-sm leading-6 text-paper/70">
              El repo incluye un skill con mapeos, plantillas, tests de paridad y los
              gotchas reales.
            </p>
          </div>
        </div>
      </section>
    </main>
  );
}
