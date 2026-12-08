import {
  GET_RELATED_NEWS,
  GET_MY_NEWS,
  GET_ONE_NEWS,
  NEWS_ERROR,
  NEWS_CLEAR_ERROR,
  SET_LOADING,
} from "../actions/types";
import { NewsReducerState } from "../types";
import { News } from "../../models/news";

const initialState: NewsReducerState = {
  relatedNews: [],
  myNews: [],
  currentNews: null,
  loading: false,
  error: null,
};

type NewsAction =
  | { type: typeof GET_RELATED_NEWS | typeof GET_MY_NEWS; payload: News[] }
  | { type: typeof GET_ONE_NEWS; payload: News | null }
  | { type: typeof NEWS_ERROR; payload: string | null }
  | { type: typeof NEWS_CLEAR_ERROR | typeof SET_LOADING };

const newsReducer = (state = initialState, action: NewsAction) => {
  switch (action.type) {
    case GET_RELATED_NEWS:
      return {
        ...state,
        loading: false,
        relatedNews: action.payload,
      };
    case GET_MY_NEWS:
      return {
        ...state,
        loading: false,
        myNews: action.payload,
      };
    case GET_ONE_NEWS:
      return {
        ...state,
        loading: false,
        currentNews: action.payload,
      };
    case NEWS_ERROR:
      return {
        ...state,
        error: action.payload,
        loading: false,
      };
    case NEWS_CLEAR_ERROR:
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

export default newsReducer;
