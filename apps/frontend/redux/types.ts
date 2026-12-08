import {
  News,
  NewsCategory,
  NewsCategoryFull,
  NewsTag,
} from "../models/news";
import { UserProfile } from "../models/user";

export interface UserReducerState {
  isAuthenticated: boolean;
  loading: boolean;
  userProfile: UserProfile | null;
  user: UserProfile | null;
  error: string | null;
  token: string | null;
}

export interface Alert {
  message: string;
  type: string;
}

export interface LayoutReducerState {
  activeLink: string;
  alert: null | Alert;
  theme: string | null;
}

export interface NewsCategoryReducerState {
  newsCategories: NewsCategoryFull[];
  currentNewsCategory: Partial<NewsCategory> | null;
  loading: boolean;
  error: string | null;
}

export interface NewsTagReducerState {
  newsTags: NewsTag[];
  currentNewsTag: NewsTag | null;
  loading: boolean;
  error: string | null;
}

export interface NewsDraftReducerState {
  allNewsDrafts: News[];
  myNewsDrafts: News[];
  currentNewsDraft: News | null;
  loading: boolean;
  error: string | null;
}

export interface NewsReducerState {
  relatedNews: News[];
  myNews: News[];
  currentNews: News | null;
  loading: boolean;
  error: string | null;
}
