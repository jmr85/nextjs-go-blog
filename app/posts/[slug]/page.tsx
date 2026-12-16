import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { Markdown } from "@/components/Markdown";
import { ApiError } from "@/lib/api";
import { formatDate, readingTime } from "@/lib/format";
import { serverGetPost } from "@/lib/server-api";
import type { Post } from "@/lib/types";

type PostParams = Promise<{ slug: string }>;

export async function generateMetadata({
  params,
}: {
  params: PostParams;
}): Promise<Metadata> {
  const { slug } = await params;
  try {
    const { post } = await serverGetPost(slug);
    return {
      title: post.title,
      description: post.excerpt,
      openGraph: {
        type: "article",
        title: post.title,
        description: post.excerpt,
        publishedTime: post.createdAt,
        modifiedTime: post.updatedAt,
        tags: post.tags,
      },
      twitter: {
        card: "summary_large_image",
        title: post.title,
        description: post.excerpt,
      },
    };
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      notFound();
    }
    return { title: "Post no encontrado" };
  }
}

export default async function PostPage({ params }: { params: PostParams }) {
  const { slug } = await params;

  let post: Post;
  try {
    const response = await serverGetPost(slug);
    post = response.post;
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      notFound();
    }
    throw error;
  }

  return (
    <main className="mx-auto w-full max-w-6xl px-5 pb-10 pt-12 sm:px-8 sm:pt-16">
      <Link
        href="/"
        className="inline-flex items-center gap-2 text-sm text-muted transition hover:text-accent"
      >
        ← Volver al blog
      </Link>

      <article className="mx-auto mt-10 max-w-3xl">
        <div className="flex flex-wrap items-center gap-2">
          {post.tags.map((tag) => (
            <Link
              key={tag}
              href={`/?tag=${encodeURIComponent(tag)}`}
              className="rounded-full border border-line bg-card px-2.5 py-1 font-mono text-[10px] tracking-wide text-muted transition hover:border-accent/40 hover:text-accent"
            >
              #{tag}
            </Link>
          ))}
          <span className="ml-auto rounded-full bg-accent-soft px-2.5 py-1 font-mono text-[10px] tracking-wide text-accent">
            API: Go
          </span>
        </div>

        <h1 className="mt-6 text-balance font-serif text-4xl leading-[1.02] tracking-tight text-ink sm:text-5xl">
          {post.title}
        </h1>
        <p className="mt-5 text-lg leading-8 text-muted">{post.excerpt}</p>

        <div className="mt-7 flex flex-wrap items-center gap-x-3 gap-y-1 border-y border-line py-4 text-xs text-muted">
          <span>{formatDate(post.createdAt)}</span>
          <span aria-hidden="true">·</span>
          <span>{readingTime(post.body)} de lectura</span>
          <span aria-hidden="true">·</span>
          <span className="font-mono">/{post.slug}</span>
        </div>

        <div className="mt-10">
          <Markdown>{post.body}</Markdown>
        </div>

        <div className="mt-12 flex flex-wrap items-center justify-between gap-4 border-t border-line pt-6 text-sm">
          <Link href="/" className="text-muted transition hover:text-accent">
            ← Seguir leyendo
          </Link>
          <Link href="/admin" className="text-muted transition hover:text-accent">
            Editar este post →
          </Link>
        </div>
      </article>
    </main>
  );
}
