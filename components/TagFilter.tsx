import Link from "next/link";

import { cn } from "@/lib/format";
import type { TagCount } from "@/lib/types";

function tagHref(tag: string, query: string): string {
  const params = new URLSearchParams();
  if (query) params.set("q", query);
  if (tag) params.set("tag", tag);
  const search = params.toString();
  return search ? `/?${search}` : "/";
}

export function TagFilter({
  tags,
  activeTag,
  query,
}: {
  tags: TagCount[];
  activeTag: string;
  query: string;
}) {
  if (tags.length === 0) {
    return null;
  }

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Link
        href={tagHref("", query)}
        className={cn(
          "rounded-full border px-3 py-1.5 font-mono text-[11px] tracking-wide transition",
          activeTag
            ? "border-line bg-card text-muted hover:border-ink/30 hover:text-ink"
            : "border-ink bg-ink text-paper",
        )}
      >
        todos
      </Link>
      {tags.map((tag) => (
        <Link
          key={tag.name}
          href={tagHref(tag.name, query)}
          className={cn(
            "rounded-full border px-3 py-1.5 font-mono text-[11px] tracking-wide transition",
            activeTag === tag.name
              ? "border-ink bg-ink text-paper"
              : "border-line bg-card text-muted hover:border-accent/40 hover:text-accent",
          )}
        >
          {tag.name}
          <span className="ml-1.5 opacity-60">{tag.count}</span>
        </Link>
      ))}
    </div>
  );
}
