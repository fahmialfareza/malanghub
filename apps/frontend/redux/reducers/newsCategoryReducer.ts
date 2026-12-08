import {
  GET_ALL_NEWS_CATEGORIES,
  ADD_NEWS_CATEGORY,
  SELECT_NEWS_CATEGORY,
  UPDATE_NEWS_CATEGORY,
  DELETE_NEWS_CATEGORY,
  NEWS_CATEGORIES_ERROR,
  NEWS_CATEGORIES_CLEAR_ERROR,
  SET_LOADING,
} from "../actions/types";
import { NewsCategoryReducerState } from "../types";
import { NewsCategory, NewsCategoryFull } from "../../models/news";

const initialState: NewsCategoryReducerState = {
  newsCategories: [],
  currentNewsCategory: null,
  loading: false,
  error: null,
};

type NewsCategoryAction =
  | { type: typeof GET_ALL_NEWS_CATEGORIES; payload: NewsCategoryFull[] }
  | {
      type: typeof ADD_NEWS_CATEGORY | typeof UPDATE_NEWS_CATEGORY;
      payload: NewsCategoryFull;
    }
  | { type: typeof SELECT_NEWS_CATEGORY; payload: NewsCategory | null }
  | { type: typeof DELETE_NEWS_CATEGORY; payload: string }
  | { type: typeof NEWS_CATEGORIES_ERROR; payload: string | null }
  | { type: typeof NEWS_CATEGORIES_CLEAR_ERROR | typeof SET_LOADING };

const newsCategoryReducer = (
  state = initialState,
  action: NewsCategoryAction
) => {
  switch (action.type) {
    case GET_ALL_NEWS_CATEGORIES: {
      return {
        ...state,
        loading: false,
        newsCategories: action.payload,
      };
    }
    case ADD_NEWS_CATEGORY:
      return {
        ...state,
        loading: false,
        newsCategories: [...state.newsCategories, action.payload],
      };
    case SELECT_NEWS_CATEGORY:
      return {
        ...state,
        loading: false,
        currentNewsCategory: action.payload,
      };
    case UPDATE_NEWS_CATEGORY:
      console.log(action.payload);
      console.log(state.newsCategories);
      return {
        ...state,
        loading: false,
        currentNewsCategory: { name: "" },
        newsCategories: state.newsCategories.map((category) => {
          return category.id === action.payload.id ? action.payload : category;
        }),
      };
    case DELETE_NEWS_CATEGORY:
      return {
        ...state,
        loading: false,
        currentNewsCategory: { name: "" },
        newsCategories: state.newsCategories.filter(
          (category) => category.id !== action.payload
        ),
      };
    case NEWS_CATEGORIES_ERROR:
      return {
        ...state,
        error: action.payload,
        currentNewsCategory: { name: "" },
        loading: false,
      };
    case NEWS_CATEGORIES_CLEAR_ERROR:
      return {
        ...state,
        loading: false,
        error: null,
      };
    case SET_LOADING:
      return {
        ...state,
        loading: true,
      };
    default:
      return state;
  }
};

export default newsCategoryReducer;
