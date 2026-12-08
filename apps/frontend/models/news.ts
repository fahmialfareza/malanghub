import { User } from "./user";

export interface News {
  _id: string;
  id?: string;
  user: User;
  slug: string;
  title: string;
  // category may be populated object or just an id string depending on API
  category: NewsCategory | string;
  time_read: number;
  mainImage: string;
  content: string;
  // tags may be array of objects or array of id strings
  tags: NewsTag[] | string[];
  views: number;
  status: string;
  message?: string;
  approved: boolean;
  created_at?: Date;
  updated_at?: Date;
}

export interface NewsWithPagination {
  // older endpoints use `meta`, some components expect `pagination`.
  meta?: {
    limit: number;
    page: number;
    total: number;
  };
  data: News[];
}

export interface NewsCategory {
  _id: string;
  id?: string;
  name: string;
  slug: string;
  created_at: Date;
  updated_at: Date;
}

export interface NewsCategoryFull extends NewsCategory {
  news: News[];
}

export interface NewsCommentReply {
  _id: string;
  id?: string;
  user: string;
  comment: string;
}

export interface NewsTag {
  _id?: string;
  id?: string;
  name?: string;
  slug?: string;
  created_at?: Date;
  updated_at?: Date;
}

/** The populated category, or undefined when the API sent only an id. */
export const newsCategoryOf = (
  news: Pick<News, "category"> | null | undefined,
): NewsCategory | undefined =>
  news && typeof news.category === "object" && news.category !== null
    ? news.category
    : undefined;

/** The populated tags; bare tag ids are skipped. */
export const newsTagsOf = (
  news: Pick<News, "tags"> | null | undefined,
): NewsTag[] =>
  Array.isArray(news?.tags)
    ? (news.tags as (NewsTag | string)[]).filter(
        (tag): tag is NewsTag => typeof tag === "object" && tag !== null,
      )
    : [];

/** The category id, whether the API sent the category populated or as an id. */
export const newsCategoryIdOf = (
  news: Pick<News, "category"> | null | undefined,
): string | undefined => {
  const category = news?.category;
  if (typeof category === "string") return category;
  return category?.id || category?._id || undefined;
};

/** The tag ids, whether the API sent the tags populated or as ids. */
export const newsTagIdsOf = (
  news: Pick<News, "tags"> | null | undefined,
): string[] =>
  Array.isArray(news?.tags)
    ? (news.tags as (NewsTag | string)[])
        .map((tag) => (typeof tag === "string" ? tag : tag?.id || tag?._id))
        .filter((id): id is string => !!id)
    : [];
