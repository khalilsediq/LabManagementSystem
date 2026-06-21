import {createAsyncThunk, createSlice} from '@reduxjs/toolkit';
import type {PayloadAction} from '@reduxjs/toolkit';

import {api, qs} from '../../api/client';
import {toReject} from '../../api/errors';
import type {RejectValue} from '../../api/errors';
import type {Order, Page, Report} from '../../api/types';

export interface OrderInput {
  patient_id: string;
  test_ids: string[];
  panel_ids: string[];
  ordering_provider?: string | null;
  note?: string | null;
}

export interface ResultInput {
  value_numeric?: number | null;
  value_text?: string | null;
  performed_by?: string | null;
  comment?: string | null;
}

interface OrdersState {
  items: Order[];
  total: number;
  status: 'idle' | 'loading' | 'succeeded' | 'failed';
  error: string | null;
  current: Order | null;
  currentStatus: 'idle' | 'loading' | 'succeeded' | 'failed';
  saving: boolean;
  saveError: string | null;
  fieldErrors: Record<string, string> | null;
  report: Report | null;
}

const initialState: OrdersState = {
  items: [],
  total: 0,
  status: 'idle',
  error: null,
  current: null,
  currentStatus: 'idle',
  saving: false,
  saveError: null,
  fieldErrors: null,
  report: null,
};

export const fetchOrders = createAsyncThunk<
  Page<Order>,
  {patientId?: string; status?: string} | undefined,
  {rejectValue: RejectValue}
>('orders/fetch', async (args, {rejectWithValue}) => {
  try {
    return await api.get<Page<Order>>(
      `/api/orders${qs({patient_id: args?.patientId, status: args?.status, limit: 100})}`,
    );
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const fetchOrder = createAsyncThunk<Order, string, {rejectValue: RejectValue}>(
  'orders/fetchOne',
  async (id, {rejectWithValue}) => {
    try {
      return await api.get<Order>(`/api/orders/${id}`);
    } catch (e) {
      return rejectWithValue(toReject(e));
    }
  },
);

export const createOrder = createAsyncThunk<Order, OrderInput, {rejectValue: RejectValue}>(
  'orders/create',
  async (input, {rejectWithValue}) => {
    try {
      return await api.post<Order>('/api/orders', input);
    } catch (e) {
      return rejectWithValue(toReject(e));
    }
  },
);

// Entering a result returns the refreshed order so the detail view reflects the
// new value, flag and (possibly advanced) order status.
export const enterResult = createAsyncThunk<
  Order,
  {orderId: string; orderTestId: string; input: ResultInput},
  {rejectValue: RejectValue}
>('orders/enterResult', async ({orderId, orderTestId, input}, {rejectWithValue}) => {
  try {
    await api.put(`/api/order-tests/${orderTestId}/result`, input);
    return await api.get<Order>(`/api/orders/${orderId}`);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const updateOrderStatus = createAsyncThunk<
  Order,
  {id: string; status: string},
  {rejectValue: RejectValue}
>('orders/updateStatus', async ({id, status}, {rejectWithValue}) => {
  try {
    return await api.put<Order>(`/api/orders/${id}/status`, {status});
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const fetchReport = createAsyncThunk<Report, string, {rejectValue: RejectValue}>(
  'orders/report',
  async (orderId, {rejectWithValue}) => {
    try {
      return await api.get<Report>(`/api/orders/${orderId}/report`);
    } catch (e) {
      return rejectWithValue(toReject(e));
    }
  },
);

const ordersSlice = createSlice({
  name: 'orders',
  initialState,
  reducers: {
    clearSaveError(state) {
      state.saveError = null;
      state.fieldErrors = null;
    },
    clearCurrent(state) {
      state.current = null;
      state.report = null;
    },
  },
  extraReducers: builder => {
    builder
      .addCase(fetchOrders.pending, state => {
        state.status = 'loading';
        state.error = null;
      })
      .addCase(fetchOrders.fulfilled, (state, action) => {
        state.status = 'succeeded';
        state.items = action.payload.items;
        state.total = action.payload.total;
      })
      .addCase(fetchOrders.rejected, (state, action) => {
        state.status = 'failed';
        state.error = action.payload?.message ?? 'Failed to load orders';
      })
      .addCase(fetchOrder.pending, state => {
        state.currentStatus = 'loading';
      })
      .addCase(fetchOrder.fulfilled, (state, action) => {
        state.currentStatus = 'succeeded';
        state.current = action.payload;
      })
      .addCase(fetchOrder.rejected, (state, action) => {
        state.currentStatus = 'failed';
        state.error = action.payload?.message ?? 'Failed to load order';
      })
      .addCase(createOrder.pending, startSave)
      .addCase(createOrder.fulfilled, (state, action) => {
        state.saving = false;
        state.items.unshift(action.payload);
        state.total += 1;
        state.current = action.payload;
      })
      .addCase(createOrder.rejected, failSave)
      .addCase(enterResult.pending, startSave)
      .addCase(enterResult.fulfilled, (state, action) => {
        state.saving = false;
        state.current = action.payload;
        replaceInList(state, action.payload);
      })
      .addCase(enterResult.rejected, failSave)
      .addCase(updateOrderStatus.fulfilled, (state, action) => {
        state.current = action.payload;
        replaceInList(state, action.payload);
      })
      .addCase(fetchReport.fulfilled, (state, action) => {
        state.report = action.payload;
      });
  },
});

function startSave(state: OrdersState) {
  state.saving = true;
  state.saveError = null;
  state.fieldErrors = null;
}

function failSave(state: OrdersState, action: PayloadAction<RejectValue | undefined>) {
  state.saving = false;
  state.saveError = action.payload?.message ?? 'Save failed';
  state.fieldErrors = action.payload?.fields ?? null;
}

function replaceInList(state: OrdersState, order: Order) {
  const idx = state.items.findIndex(o => o.id === order.id);
  if (idx >= 0) {
    // List rows carry a lighter shape; keep status/accession fresh.
    state.items[idx] = {...state.items[idx], status: order.status};
  }
}

export const {clearSaveError, clearCurrent} = ordersSlice.actions;
export default ordersSlice.reducer;
