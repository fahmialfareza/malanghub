import { useEffect, useState } from "react";
import { useRouter } from "next/router";
import { News } from "../models/news";
import { fetchJson, pageCountOf, PageMeta, parsePage } from "./pagination";
import { pageHref } from "@malanghub/ui";

export interface PagedNews {
  page: number;
  news: News[];
  pageCount: number;
  /** A later page is being fetched. */
  loading: boolean;
  /** `?page=N` is past the last page. */
  notFound: boolean;
}

/**
 * Page 1 of a listing is prerendered at build time; `?page=N` can't be
 * (static export has no query strings), so later pages are fetched in the
 * browser from the public API once the router knows the query.
 *
 * `listPath(page)` is the API path for a page, e.g.
 * `/api/news?page=${page}&limit=5`.
 */
export function usePagedNews(
  basePath: string,
  firstPage: { news: News[]; pageCount: number },
  listPath: (page: number) => string,
): PagedNews {
  const router = useRouter();
  // The last later page fetched, tagged with the request it answers.
  const [result, setResult] = useState<
    (Omit<PagedNews, "loading"> & { key: string }) | null
  >(null);

  const rawPage = router.isReady ? router.query.page : undefined;
  const listKey = listPath(1);
  // Before the router is ready the prerendered page 1 is shown; null means
  // `?page=1` or junk, which the effect redirects to the clean URL.
  const page = router.isReady ? parsePage(rawPage) : 1;
  const requestKey = `${listKey}|${page}`;

  useEffect(() => {
    if (!router.isReady) return;

    if (page === null) {
      // `?page=1` or junk: same clean URL the server used to redirect to.
      router.replace(pageHref(basePath, 1));
      return;
    }
    if (page === 1) return;

    let cancelled = false;
    fetchJson<{ meta?: PageMeta; data?: News[] }>(
      `${process.env.NEXT_PUBLIC_API_ADDRESS}${listPath(page)}`,
    )
      .then((json) => {
        if (cancelled) return;
        const pageCount = pageCountOf(json.meta);
        setResult({
          key: requestKey,
          page,
          news: json.data ?? [],
          pageCount,
          notFound: page > Math.max(pageCount, 1),
        });
      })
      .catch(() => {
        if (cancelled) return;
        setResult({
          key: requestKey,
          page,
          news: [],
          pageCount: result?.pageCount ?? firstPage.pageCount,
          notFound: true,
        });
      });

    return () => {
      cancelled = true;
    };
    // listKey identifies the listing (category, tag, author) for listPath.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [router.isReady, rawPage, basePath, listKey]);

  if (page === null || page === 1) {
    return { page: 1, ...firstPage, loading: false, notFound: false };
  }
  if (result?.key === requestKey) {
    return { ...result, loading: false };
  }
  // A later page is on its way; keep the last list until it arrives.
  const shown = result ?? firstPage;
  return {
    page,
    news: shown.news,
    pageCount: shown.pageCount,
    loading: true,
    notFound: false,
  };
}
