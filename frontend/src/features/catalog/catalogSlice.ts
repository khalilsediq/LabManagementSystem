import {createAsyncThunk, createSlice} from '@reduxjs/toolkit';
import type {PayloadAction} from '@reduxjs/toolkit';

import {api, qs} from '../../api/client';
import {toReject} from '../../api/errors';
import type {RejectValue} from '../../api/errors';
import type {Page, ReferenceRange, Test} from '../../api/types';

export interface TestInput {
  code: string;
  name: string;
  specimen?: string | null;
  unit?: string | null;
  result_type: string;
  decimal_places: number;
  price?: number | null;
  is_active?: boolean;
}

export interface RangeInput {
  sex: string;
  age_min_days?: number | null;
  age_max_days?: number | null;
  range_low?: number | null;
  range_high?: number | null;
  normal_text?: string | null;
  note?: string | null;
}

interface CatalogState {
  items: Test[];
  total: number;
  status: 'idle' | 'loading' | 'succeeded' | 'failed';
  error: string | null;
  selected: Test | null;
  saving: boolean;
  saveError: string | null;
  fieldErrors: Record<string, string> | null;
}

const initialState: CatalogState = {
  items: [],
  total: 0,
  status: 'idle',
  error: null,
  selected: null,
  saving: false,
  saveError: null,
  fieldErrors: null,
};

export const fetchTests = createAsyncThunk<
  Page<Test>,
  {search?: string; includeInactive?: boolean} | undefined,
  {rejectValue: RejectValue}
>('catalog/fetchTests', async (args, {rejectWithValue}) => {
  try {
    const query = qs({q: args?.search, include_inactive: args?.includeInactive ? 'true' : '', limit: 200});
    return await api.get<Page<Test>>(`/api/tests${query}`);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const fetchTest = createAsyncThunk<Test, string, {rejectValue: RejectValue}>(
  'catalog/fetchTest',
  async (id, {rejectWithValue}) => {
    try {
      return await api.get<Test>(`/api/tests/${id}`);
    } catch (e) {
      return rejectWithValue(toReject(e));
    }
  },
);

export const saveTest = createAsyncThunk<
  Test,
  {id?: string; input: TestInput},
  {rejectValue: RejectValue}
>('catalog/saveTest', async ({id, input}, {rejectWithValue}) => {
  try {
    return id
      ? await api.put<Test>(`/api/tests/${id}`, input)
      : await api.post<Test>('/api/tests', input);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

// Range mutations return the refreshed parent test so the detail view stays in sync.
export const saveRange = createAsyncThunk<
  Test,
  {testId: string; rangeId?: string; input: RangeInput},
  {rejectValue: RejectValue}
>('catalog/saveRange', async ({testId, rangeId, input}, {rejectWithValue}) => {
  try {
    if (rangeId) {
      await api.put<ReferenceRange>(`/api/tests/${testId}/ranges/${rangeId}`, input);
    } else {
      await api.post<ReferenceRange>(`/api/tests/${testId}/ranges`, input);
    }
    return await api.get<Test>(`/api/tests/${testId}`);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const deleteRange = createAsyncThunk<
  Test,
  {testId: string; rangeId: string},
  {rejectValue: RejectValue}
>('catalog/deleteRange', async ({testId, rangeId}, {rejectWithValue}) => {
  try {
    await api.del<void>(`/api/tests/${testId}/ranges/${rangeId}`);
    return await api.get<Test>(`/api/tests/${testId}`);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

const catalogSlice = createSlice({
  name: 'catalog',
  initialState,
  reducers: {
    selectTest(state, action: PayloadAction<Test | null>) {
      state.selected = action.payload;
      state.saveError = null;
      state.fieldErrors = null;
    },
    clearSaveError(state) {
      state.saveError = null;
      state.fieldErrors = null;
    },
  },
  extraReducers: builder => {
    builder
      .addCase(fetchTests.pending, state => {
        state.status = 'loading';
        state.error = null;
      })
      .addCase(fetchTests.fulfilled, (state, action) => {
        state.status = 'succeeded';
        state.items = action.payload.items;
        state.total = action.payload.total;
      })
      .addCase(fetchTests.rejected, (state, action) => {
        state.status = 'failed';
        state.error = action.payload?.message ?? 'Failed to load tests';
      })
      .addCase(fetchTest.fulfilled, (state, action) => {
        state.selected = action.payload;
      })
      .addCase(saveTest.pending, startSave)
      .addCase(saveTest.fulfilled, (state, action) => {
        state.saving = false;
        upsertTest(state, action.payload);
        state.selected = action.payload;
      })
      .addCase(saveTest.rejected, failSave)
      .addCase(saveRange.pending, startSave)
      .addCase(saveRange.fulfilled, (state, action) => {
        state.saving = false;
        upsertTest(state, action.payload);
        state.selected = action.payload;
      })
      .addCase(saveRange.rejected, failSave)
      .addCase(deleteRange.fulfilled, (state, action) => {
        upsertTest(state, action.payload);
        state.selected = action.payload;
      });
  },
});

function startSave(state: CatalogState) {
  state.saving = true;
  state.saveError = null;
  state.fieldErrors = null;
}

function failSave(state: CatalogState, action: PayloadAction<RejectValue | undefined>) {
  state.saving = false;
  state.saveError = action.payload?.message ?? 'Save failed';
  state.fieldErrors = action.payload?.fields ?? null;
}

function upsertTest(state: CatalogState, test: Test) {
  const idx = state.items.findIndex(t => t.id === test.id);
  if (idx >= 0) {
    state.items[idx] = test;
  } else {
    state.items.unshift(test);
  }
}

export const {selectTest, clearSaveError} = catalogSlice.actions;
export default catalogSlice.reducer;
