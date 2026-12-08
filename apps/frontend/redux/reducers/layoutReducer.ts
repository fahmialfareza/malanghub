import {
  SET_THEME,
  SET_ACTIVE_LINK,
  SET_ALERT,
  REMOVE_ALERT,
} from "../actions/types";
import { Alert, LayoutReducerState } from "../types";

const initialState: LayoutReducerState = {
  activeLink: "home",
  alert: null,
  // The inline script in _document.tsx resolves the saved/OS theme before paint.
  theme:
    typeof document !== "undefined"
      ? document.documentElement.getAttribute("data-theme")
      : null,
};

type LayoutAction =
  | { type: typeof SET_THEME | typeof SET_ACTIVE_LINK; payload: string }
  | { type: typeof SET_ALERT; payload: Alert }
  | { type: typeof REMOVE_ALERT };

const layoutReducer = (state = initialState, action: LayoutAction) => {
  switch (action.type) {
    case SET_THEME:
      document.documentElement.setAttribute("data-theme", action.payload);
      localStorage.setItem("theme", action.payload);
      return {
        ...state,
        theme: action.payload,
      };
    case SET_ACTIVE_LINK:
      return {
        ...state,
        activeLink: action.payload,
      };
    case SET_ALERT:
      return {
        ...state,
        alert: action.payload,
      };
    case REMOVE_ALERT:
      return {
        ...state,
        alert: null,
      };
    default:
      return state;
  }
};

export default layoutReducer;
