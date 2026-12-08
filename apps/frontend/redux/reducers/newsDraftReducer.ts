import {
  GET_ALL_NEWS_DRAFTS,
  GET_MY_DRAFTS,
  ADD_NEWS_DRAFT,
  SELECT_NEWS_DRAFT,
  UPDATE_NEWS_DRAFT,
  UPDATE_NEWS_DRAFT_APPROVED,
  DELETE_NEWS_DRAFT,
  NEWS_DRAFTS_ERROR,
  NEWS_DRAFTS_CLEAR_ERROR,
} from "../actions/types";
import { NewsDraftReducerState } from "../types";
import { News } from "../../models/news";

const initialState: NewsDraftReducerState = {
  allNewsDrafts: [],
  myNewsDrafts: [],
  currentNewsDraft: null,
  loading: false,
  error: null,
};

type NewsDraftAction =
  | { type: typeof GET_ALL_NEWS_DRAFTS | typeof GET_MY_DRAFTS; payload: News[] }
  | {
      type:
        | typeof ADD_NEWS_DRAFT
        | typeof UPDATE_NEWS_DRAFT
        | typeof UPDATE_NEWS_DRAFT_APPROVED;
      payload: News;
    }
  | { type: typeof SELECT_NEWS_DRAFT; payload: News | null }
  | { type: typeof DELETE_NEWS_DRAFT; payload: string }
  | { type: typeof NEWS_DRAFTS_ERROR; payload: string | null }
  | { type: typeof NEWS_DRAFTS_CLEAR_ERROR };

const newsDraftReducer = (state = initialState, action: NewsDraftAction) => {
  switch (action.type) {
    case GET_ALL_NEWS_DRAFTS:
      return {
        ...state,
        allNewsDrafts: action.payload,
        loading: false,
      };
    case GET_MY_DRAFTS:
      return {
        ...state,
        myNewsDrafts: action.payload,
        loading: false,
      };
    case ADD_NEWS_DRAFT:
      return {
        ...state,
        loading: false,
        myNewsDrafts: [action.payload, ...state.myNewsDrafts],
      };
    case SELECT_NEWS_DRAFT:
      return {
        ...state,
        loading: false,
        currentNewsDraft: action.payload,
      };
    case UPDATE_NEWS_DRAFT:
      return {
        ...state,
        loading: false,
        myNewsDrafts: state.myNewsDrafts.map((draft) =>
          draft.id === action.payload.id ? action.payload : draft
        ),
        allNewsDrafts: state.allNewsDrafts.map((draft) =>
          draft.id === action.payload.id ? action.payload : draft
        ),
      };
    case UPDATE_NEWS_DRAFT_APPROVED:
      return {
        ...state,
        loading: false,
        myNewsDrafts: action.payload.approved
          ? state.myNewsDrafts?.filter(
              (draft) => draft.id !== action.payload.id
            )
          : state.myNewsDrafts?.map((draft) =>
              draft.id === action.payload.id ? action.payload : draft
            ),
        allNewsDrafts: action.payload.approved
          ? state.allNewsDrafts?.filter(
              (draft) => draft.id !== action.payload.id
            )
          : state.allNewsDrafts?.map((draft) =>
              draft.id === action.payload.id ? action.payload : draft
            ),
      };
    case DELETE_NEWS_DRAFT:
      return {
        ...state,
        loading: false,
        myNewsDrafts: state.myNewsDrafts?.filter(
          (draft) => draft.id !== action.payload
        ),
        allNewsDrafts: state.allNewsDrafts?.filter(
          (draft) => draft.id !== action.payload
        ),
      };
    case NEWS_DRAFTS_ERROR:
      return {
        ...state,
        loading: false,
        error: action.payload,
      };
    case NEWS_DRAFTS_CLEAR_ERROR:
      return {
        ...state,
        loading: false,
        error: null,
      };
    default:
      return state;
  }
};

export default newsDraftReducer;
