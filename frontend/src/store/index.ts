import {configureStore} from '@reduxjs/toolkit';

import patientsReducer from '../features/patients/patientsSlice';
import catalogReducer from '../features/catalog/catalogSlice';
import panelsReducer from '../features/panels/panelsSlice';
import ordersReducer from '../features/orders/ordersSlice';
import uiReducer from '../features/ui/uiSlice';

// Single Redux store. Each feature owns a slice; async work is done with
// createAsyncThunk (redux-toolkit bundles thunk middleware by default).
export const store = configureStore({
  reducer: {
    patients: patientsReducer,
    catalog: catalogReducer,
    panels: panelsReducer,
    orders: ordersReducer,
    ui: uiReducer,
  },
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
