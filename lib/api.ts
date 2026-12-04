import type {
  ApiErrorBody,
  HealthResponse,
  PostInput,
  PostList,
  PostPatch,
  PostResponse,
  TagsResponse,
} from "./types";

export class ApiError extends Error {
  status: number;
  code?: string;

  constructor(status: number, message: string, code?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export async function parseApiResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    let body: ApiErrorBody | undefined;
    try {
      body = (await response.json()) as ApiErrorBody;
    } catch {
      // Non-JSON error body; fall back to the status text.
    }
    throw new ApiError(
      response.status,
      body?.error?.message ?? response.statusText ?? "Request failed",
      body?.error?.code,
    );
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    cache: "no-store",
    ...init,
  });
  return parseApiResponse<T>(response);
}

function authHeaders(token?: string): HeadersInit {
  const headers: Record<string, string> = {};
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  return headers;
}

export async function listPosts(params: {
  q?: string;
  tag?: string;
  limit?: number;
  offset?: number;
  all?: boolean;
  token?: string;
} = {}): Promise<PostList> {
  const search = new URLSearchParams();
  if (params.q) search.set("q", params.q);
  if (params.tag) search.set("tag", params.tag);
  if (params.limit) search.set("limit", String(params.limit));
  if (params.offset) search.set("offset", String(params.offset));
  if (params.all) search.set("all", "1");

  const query = search.toString();
  return request<PostList>(`/api/posts${query ? `?${query}` : ""}`, {
    headers: authHeaders(params.token),
  });
}

export async function getPost(slug: string): Promise<PostResponse> {
  return request<PostResponse>(`/api/posts/${encodeURIComponent(slug)}`);
}

export async function listTags(): Promise<TagsResponse> {
  return request<TagsResponse>("/api/tags");
}

export async function createPost(input: PostInput, token?: string): Promise<PostResponse> {
  return request<PostResponse>("/api/posts", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...authHeaders(token),
    },
    body: JSON.stringify(input),
  });
}

export async function updatePost(
  slug: string,
  input: PostPatch,
  token?: string,
): Promise<PostResponse> {
  return request<PostResponse>(`/api/posts/${encodeURIComponent(slug)}`, {
    method: "PATCH",
    headers: {
      "Content-Type": "application/json",
      ...authHeaders(token),
    },
    body: JSON.stringify(input),
  });
}

export async function deletePost(slug: string, token?: string): Promise<void> {
  await request<void>(`/api/posts/${encodeURIComponent(slug)}`, {
    method: "DELETE",
    headers: authHeaders(token),
  });
}

export async function health(): Promise<HealthResponse> {
  return request<HealthResponse>("/api/health");
}
