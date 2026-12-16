"use client";

import Link from "next/link";
import { useEffect, useState, type FormEvent } from "react";

import { ApiError, createPost, deletePost, listPosts, updatePost } from "@/lib/api";
import { cn, formatDate, slugify } from "@/lib/format";
import type { Post } from "@/lib/types";

type FormState = {
  title: string;
  slug: string;
  excerpt: string;
  body: string;
  tags: string;
  published: boolean;
};

const emptyForm: FormState = {
  title: "",
  slug: "",
  excerpt: "",
  body: "",
  tags: "",
  published: true,
};

function errorMessage(value: unknown): string {
  if (value instanceof ApiError) {
    return value.message;
  }
  if (value instanceof Error) {
    return value.message;
  }
  return "Algo salió mal.";
}

const fieldClass =
  "w-full rounded-xl border border-line bg-paper px-3.5 py-2.5 text-sm text-ink outline-none transition placeholder:text-muted/60 focus:border-accent/60";

export function AdminClient() {
  const [token, setToken] = useState("");
  const [tokenDraft, setTokenDraft] = useState("");
  const [posts, setPosts] = useState<Post[]>([]);
  const [form, setForm] = useState<FormState>(emptyForm);
  const [editingSlug, setEditingSlug] = useState<string | null>(null);
  const [slugTouched, setSlugTouched] = useState(false);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  useEffect(() => {
    const saved = window.sessionStorage.getItem("blog-token") ?? "";
    let cancelled = false;

    // Defer the first state updates so the effect never triggers a cascading
    // synchronous render during hydration.
    const timer = window.setTimeout(async () => {
      if (cancelled) {
        return;
      }
      setToken(saved);
      setTokenDraft(saved);
      setLoading(true);
      try {
        const response = await listPosts({ all: true, limit: 100, token: saved });
        if (!cancelled) {
          setPosts(response.posts);
        }
      } catch (loadError) {
        if (!cancelled) {
          setError(errorMessage(loadError));
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }, 0);

    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, []);

  async function load(authToken: string): Promise<boolean> {
    setLoading(true);
    setError("");
    try {
      const response = await listPosts({ all: true, limit: 100, token: authToken });
      setPosts(response.posts);
      return true;
    } catch (loadError) {
      setError(errorMessage(loadError));
      return false;
    } finally {
      setLoading(false);
    }
  }

  function saveToken() {
    const next = tokenDraft.trim();
    window.sessionStorage.setItem("blog-token", next);
    setToken(next);
    setSuccess("Token guardado para esta pestaña.");
    void load(next);
  }

  function resetForm() {
    setForm(emptyForm);
    setEditingSlug(null);
    setSlugTouched(false);
    setError("");
    setSuccess("");
  }

  function startEdit(post: Post) {
    setForm({
      title: post.title,
      slug: post.slug,
      excerpt: post.excerpt,
      body: post.body,
      tags: post.tags.join(", "),
      published: post.published,
    });
    setEditingSlug(post.slug);
    setSlugTouched(true);
    setError("");
    setSuccess("");
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  function handleTitleChange(value: string) {
    setForm((current) => ({
      ...current,
      title: value,
      slug: slugTouched ? current.slug : slugify(value),
    }));
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    setSuccess("");

    const payload = {
      title: form.title.trim(),
      slug: form.slug.trim() || slugify(form.title),
      excerpt: form.excerpt.trim(),
      body: form.body.trim(),
      tags: form.tags
        .split(",")
        .map((tag) => tag.trim())
        .filter(Boolean),
      published: form.published,
    };

    const message = editingSlug ? "Post actualizado." : "Post creado.";

    try {
      if (editingSlug) {
        await updatePost(editingSlug, payload, token);
      } else {
        await createPost(payload, token);
      }
      setForm(emptyForm);
      setEditingSlug(null);
      setSlugTouched(false);
      const reloaded = await load(token);
      if (reloaded) {
        setSuccess(message);
      }
    } catch (submitError) {
      setError(errorMessage(submitError));
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(slug: string) {
    if (!window.confirm(`¿Borrar "${slug}"?`)) {
      return;
    }
    setError("");
    setSuccess("");
    try {
      await deletePost(slug, token);
      if (editingSlug === slug) {
        resetForm();
      }
      const reloaded = await load(token);
      if (reloaded) {
        setSuccess("Post borrado.");
      }
    } catch (deleteError) {
      setError(errorMessage(deleteError));
    }
  }

  const publishedCount = posts.filter((post) => post.published).length;

  return (
    <main className="mx-auto w-full max-w-6xl px-5 pb-10 pt-12 sm:px-8 sm:pt-16">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="font-mono text-[11px] uppercase tracking-[0.24em] text-accent">
            Panel de control
          </p>
          <h1 className="mt-2 font-serif text-4xl tracking-tight text-ink sm:text-5xl">
            Admin del blog
          </h1>
          <p className="mt-3 max-w-xl text-sm leading-6 text-muted">
            Crea, edita y borra posts. Los cambios pasan por la API en Go y persisten
            en SQLite.
          </p>
        </div>
        <Link
          href="/"
          className="inline-flex w-fit items-center gap-2 rounded-full border border-line bg-card px-4 py-2 text-sm text-muted transition hover:border-accent/40 hover:text-accent"
        >
          ← Ver el blog
        </Link>
      </div>

      <div className="mt-8 rounded-2xl border border-line bg-card p-4 sm:p-5">
        <label htmlFor="write-token" className="font-mono text-[10px] uppercase tracking-[0.2em] text-muted">
          Token de escritura
        </label>
        <div className="mt-2 flex flex-col gap-2 sm:flex-row">
          <input
            id="write-token"
            type="password"
            value={tokenDraft}
            onChange={(event) => setTokenDraft(event.target.value)}
            placeholder="BLOG_WRITE_TOKEN"
            autoComplete="off"
            className={fieldClass}
          />
          <button
            type="button"
            onClick={saveToken}
            className="shrink-0 rounded-xl bg-ink px-4 py-2.5 text-sm font-medium text-paper transition hover:bg-accent"
          >
            Guardar token
          </button>
        </div>
        <p className="mt-2 text-xs leading-5 text-muted">
          Se guarda en sessionStorage. Si <span className="font-mono">BLOG_WRITE_TOKEN</span>{" "}
          está vacío, podés escribir sin token.
        </p>
      </div>

      {error ? (
        <div
          role="alert"
          className="mt-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
        >
          {error}
        </div>
      ) : null}
      {success ? (
        <div
          role="status"
          className="mt-4 rounded-xl border border-accent/20 bg-accent-soft px-4 py-3 text-sm text-accent"
        >
          {success}
        </div>
      ) : null}

      <div className="mt-8 grid gap-6 lg:grid-cols-[1.05fr_0.95fr]">
        <section className="rounded-2xl border border-line bg-card p-5 sm:p-6">
          <div className="flex items-center justify-between gap-4">
            <h2 className="font-serif text-2xl tracking-tight">
              {editingSlug ? "Editar post" : "Nuevo post"}
            </h2>
            {editingSlug ? (
              <button
                type="button"
                onClick={resetForm}
                className="text-xs text-muted transition hover:text-accent"
              >
                Cancelar edición
              </button>
            ) : null}
          </div>

          <form onSubmit={handleSubmit} className="mt-5 space-y-4">
            <div>
              <label htmlFor="title" className="text-xs font-medium text-muted">
                Título
              </label>
              <input
                id="title"
                value={form.title}
                onChange={(event) => handleTitleChange(event.target.value)}
                required
                className={`${fieldClass} mt-1.5`}
                placeholder="Un título que valga la pena leer"
              />
            </div>

            <div>
              <label htmlFor="slug" className="text-xs font-medium text-muted">
                Slug
              </label>
              <input
                id="slug"
                value={form.slug}
                onChange={(event) => {
                  setSlugTouched(true);
                  setForm((current) => ({ ...current, slug: event.target.value }));
                }}
                className={`${fieldClass} mt-1.5 font-mono text-xs`}
                placeholder="se-genera-desde-el-titulo"
              />
            </div>

            <div>
              <label htmlFor="excerpt" className="text-xs font-medium text-muted">
                Resumen
              </label>
              <textarea
                id="excerpt"
                value={form.excerpt}
                onChange={(event) =>
                  setForm((current) => ({ ...current, excerpt: event.target.value }))
                }
                rows={2}
                className={`${fieldClass} mt-1.5 resize-y`}
                placeholder="Una o dos frases para el listado y el RSS"
              />
            </div>

            <div>
              <label htmlFor="body" className="text-xs font-medium text-muted">
                Contenido (Markdown)
              </label>
              <textarea
                id="body"
                value={form.body}
                onChange={(event) =>
                  setForm((current) => ({ ...current, body: event.target.value }))
                }
                required
                rows={14}
                className={`${fieldClass} mt-1.5 min-h-72 resize-y font-mono text-xs leading-6`}
                placeholder={"## Un subtítulo\n\nEscribí el post acá. Acepta Markdown y GFM."}
              />
            </div>

            <div>
              <label htmlFor="tags" className="text-xs font-medium text-muted">
                Tags
              </label>
              <input
                id="tags"
                value={form.tags}
                onChange={(event) =>
                  setForm((current) => ({ ...current, tags: event.target.value }))
                }
                className={`${fieldClass} mt-1.5`}
                placeholder="go, nextjs, sqlite"
              />
              <p className="mt-1.5 text-xs text-muted">
                Separados por coma. Máximo 5; se normalizan a minúsculas.
              </p>
            </div>

            <label className="flex items-center gap-2.5 text-sm text-ink">
              <input
                type="checkbox"
                checked={form.published}
                onChange={(event) =>
                  setForm((current) => ({ ...current, published: event.target.checked }))
                }
                className="h-4 w-4 rounded border-line accent-[var(--color-accent)]"
              />
              Publicado
            </label>

            <div className="flex flex-wrap items-center gap-2 pt-1">
              <button
                type="submit"
                disabled={saving}
                className="rounded-xl bg-ink px-5 py-2.5 text-sm font-medium text-paper transition hover:bg-accent disabled:cursor-not-allowed disabled:opacity-60"
              >
                {saving ? "Guardando…" : editingSlug ? "Guardar cambios" : "Crear post"}
              </button>
              <button
                type="button"
                onClick={resetForm}
                className="rounded-xl border border-line px-4 py-2.5 text-sm text-muted transition hover:border-ink/30 hover:text-ink"
              >
                Limpiar
              </button>
            </div>
          </form>
        </section>

        <section className="rounded-2xl border border-line bg-card/60 p-5 sm:p-6">
          <div className="flex items-end justify-between gap-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-muted">
                Inventario
              </p>
              <h2 className="mt-1 font-serif text-2xl tracking-tight">
                {posts.length} posts
              </h2>
            </div>
            <p className="text-xs text-muted">{publishedCount} publicados</p>
          </div>

          {loading && posts.length === 0 ? (
            <div className="mt-5 space-y-3">
              {[0, 1, 2].map((item) => (
                <div
                  key={item}
                  className="h-24 animate-pulse rounded-xl border border-line bg-paper/70"
                />
              ))}
            </div>
          ) : posts.length === 0 ? (
            <div className="mt-5 rounded-xl border border-dashed border-line bg-paper/60 px-4 py-10 text-center">
              <p className="font-serif text-xl text-ink">Todavía no hay posts.</p>
              <p className="mt-1 text-sm text-muted">Creá el primero con el formulario.</p>
            </div>
          ) : (
            <div className="mt-5 space-y-3">
              {posts.map((post) => (
                <div
                  key={post.slug}
                  data-testid={`admin-post-${post.slug}`}
                  className="rounded-xl border border-line bg-paper/70 p-4 transition hover:border-accent/30"
                >
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <p className="truncate font-serif text-lg leading-tight text-ink">
                        {post.title}
                      </p>
                      <p className="mt-1 truncate font-mono text-[10px] text-muted">
                        /{post.slug} · {formatDate(post.createdAt)}
                      </p>
                    </div>
                    <span
                      className={cn(
                        "shrink-0 rounded-full px-2 py-1 font-mono text-[9px] uppercase tracking-wide",
                        post.published
                          ? "bg-accent-soft text-accent"
                          : "bg-warm/10 text-warm",
                      )}
                    >
                      {post.published ? "publicado" : "borrador"}
                    </span>
                  </div>

                  <div className="mt-3 flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => startEdit(post)}
                      className="rounded-lg border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-accent"
                    >
                      Editar
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDelete(post.slug)}
                      className="rounded-lg border border-red-200 px-3 py-1.5 text-xs text-red-700 transition hover:bg-red-50"
                    >
                      Borrar
                    </button>
                    <Link
                      href={`/posts/${post.slug}`}
                      className="ml-auto text-xs text-muted transition hover:text-accent"
                    >
                      Ver →
                    </Link>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
