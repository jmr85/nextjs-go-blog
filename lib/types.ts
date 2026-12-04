export type Post = {
  id: number;
  slug: string;
  title: string;
  excerpt: string;
  body: string;
  tags: string[];
  published: boolean;
  createdAt: string;
  updatedAt: string;
};

export type PostList = {
  posts: Post[];
  total: number;
  limit: number;
  offset: number;
};

export type TagCount = {
  name: string;
  count: number;
};

export type TagsResponse = {
  tags: TagCount[];
};

export type PostResponse = {
  post: Post;
};

export type HealthResponse = {
  status: string;
  runtime: string;
  goVersion: string;
  database: string;
};

export type ApiErrorBody = {
  error?: {
    code?: string;
    message?: string;
  };
};

export type PostInput = {
  title: string;
  slug?: string;
  excerpt?: string;
  body: string;
  tags?: string[];
  published?: boolean;
};

export type PostPatch = Partial<PostInput>;
