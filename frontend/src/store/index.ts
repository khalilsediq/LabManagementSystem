import {configureStore} from '@reduxjs/toolkit';

import patientsReducer from '../features/patients/patientsSlice';
import uiReducer from '../features/ui/uiSlice';

// Single Redux store. Each feature owns a slice; async work is done with
// createAsyncThunk (redux-toolkit bundles thunk middleware by default).
// Reducers are added here as features land (Phase 1: catalog, panels, orders,
// report).
export const store = configureStore({
  reducer: {
    patients: patientsReducer,
    ui: uiReducer,
  },
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
