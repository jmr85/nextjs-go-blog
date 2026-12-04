import { headers } from "next/headers";

import { parseApiResponse } from "./api";
import type { PostList, PostResponse, TagsResponse } from "./types";

async function baseUrl(): Promise<string> {
  const requestHeaders = await headers();
  const host = requestHeaders.get("x-forwarded-host") ?? requestHeaders.get("host") ?? "localhost:3000";
  const protocol =
    requestHeaders.get("x-forwarded-proto") ??
    (host.startsWith("localhost") || host.startsWith("127.0.0.1") ? "http" : "https");
  return `${protocol}://${host}`;
}

export async function serverListPosts(params: {
  q?: string;
  tag?: string;
  limit?: number;
  offset?: number;
} = {}): Promise<PostList> {
  const search = new URLSearchParams();
  if (params.q) search.set("q", params.q);
  if (params.tag) search.set("tag", params.tag);
  if (params.limit) search.set("limit", String(params.limit));
  if (params.offset) search.set("offset", String(params.offset));

  const query = search.toString();
  const response = await fetch(`${await baseUrl()}/api/posts${query ? `?${query}` : ""}`, {
    cache: "no-store",
  });
  return parseApiResponse<PostList>(response);
}

export async function serverGetPost(slug: string): Promise<PostResponse> {
  const response = await fetch(`${await baseUrl()}/api/posts/${encodeURIComponent(slug)}`, {
    cache: "no-store",
  });
  return parseApiResponse<PostResponse>(response);
}

export async function serverListTags(): Promise<TagsResponse> {
  const response = await fetch(`${await baseUrl()}/api/tags`, {
    cache: "no-store",
  });
  return parseApiResponse<TagsResponse>(response);
}
