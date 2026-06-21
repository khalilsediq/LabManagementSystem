import {createSlice} from '@reduxjs/toolkit';
import type {PayloadAction} from '@reduxjs/toolkit';

// Lightweight, Redux-driven navigation. The desktop client is a single window
// with a left nav; the active screen and any route parameters live in Redux so
// every screen can navigate by dispatching an action. This avoids pulling in a
// native navigation library (react-navigation needs native modules that the
// fully-offline Windows target does not require for v1).
export type Screen =
  | 'patients'
  | 'catalog'
  | 'panels'
  | 'orders'
  | 'newOrder'
  | 'orderDetail'
  | 'report';

interface UiState {
  screen: Screen;
  selectedOrderId: string | null;
  selectedPatientId: string | null;
}

const initialState: UiState = {
  screen: 'patients',
  selectedOrderId: null,
  selectedPatientId: null,
};

const uiSlice = createSlice({
  name: 'ui',
  initialState,
  reducers: {
    navigate(
      state,
      action: PayloadAction<{
        screen: Screen;
        orderId?: string | null;
        patientId?: string | null;
      }>,
    ) {
      state.screen = action.payload.screen;
      if (action.payload.orderId !== undefined) {
        state.selectedOrderId = action.payload.orderId;
      }
      if (action.payload.patientId !== undefined) {
        state.selectedPatientId = action.payload.patientId;
      }
    },
  },
});

export const {navigate} = uiSlice.actions;
export default uiSlice.reducer;
