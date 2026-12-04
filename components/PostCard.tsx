import Link from "next/link";

import { formatDate, readingTime } from "@/lib/format";
import type { Post } from "@/lib/types";

export function PostCard({ post, index }: { post: Post; index: number }) {
  return (
    <article
      className="group relative flex h-full animate-rise flex-col rounded-2xl border border-line bg-card/80 p-6 transition duration-300 hover:-translate-y-0.5 hover:border-accent/40 hover:shadow-[0_24px_70px_-45px_rgba(15,118,110,0.55)] sm:p-7"
      style={{ animationDelay: `${index * 45}ms` }}
    >
      <div className="flex items-center justify-between gap-4">
        <span className="font-mono text-[11px] tracking-[0.2em] text-muted">
          {String(index + 1).padStart(2, "0")}
        </span>
        <span className="text-[11px] text-muted">
          {formatDate(post.createdAt)} · {readingTime(post.body)}
        </span>
      </div>

      <h2 className="mt-6 font-serif text-[1.6rem] leading-[1.15] tracking-tight text-ink">
        <Link href={`/posts/${post.slug}`} className="transition group-hover:text-accent">
          {post.title}
        </Link>
      </h2>

      <p className="mt-3 line-clamp-3 text-sm leading-6 text-muted">{post.excerpt}</p>

      <div className="mt-auto flex flex-wrap items-center gap-2 pt-6">
        {post.tags.map((tag) => (
          <span
            key={tag}
            className="rounded-full border border-line bg-paper px-2.5 py-1 font-mono text-[10px] tracking-wide text-muted"
          >
            #{tag}
          </span>
        ))}
        <span className="ml-auto text-sm text-accent opacity-0 transition group-hover:opacity-100">
          Leer →
        </span>
      </div>
    </article>
  );
}
