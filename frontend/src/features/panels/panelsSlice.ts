import {createAsyncThunk, createSlice} from '@reduxjs/toolkit';
import type {PayloadAction} from '@reduxjs/toolkit';

import {api, qs} from '../../api/client';
import {toReject} from '../../api/errors';
import type {RejectValue} from '../../api/errors';
import type {Page, Panel} from '../../api/types';

export interface PanelInput {
  code: string;
  name: string;
  description?: string | null;
  is_active?: boolean;
  test_ids: string[];
}

interface PanelsState {
  items: Panel[];
  total: number;
  status: 'idle' | 'loading' | 'succeeded' | 'failed';
  error: string | null;
  selected: Panel | null;
  saving: boolean;
  saveError: string | null;
  fieldErrors: Record<string, string> | null;
}

const initialState: PanelsState = {
  items: [],
  total: 0,
  status: 'idle',
  error: null,
  selected: null,
  saving: false,
  saveError: null,
  fieldErrors: null,
};

export const fetchPanels = createAsyncThunk<
  Page<Panel>,
  {search?: string} | undefined,
  {rejectValue: RejectValue}
>('panels/fetch', async (args, {rejectWithValue}) => {
  try {
    return await api.get<Page<Panel>>(`/api/panels${qs({q: args?.search, limit: 200})}`);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const fetchPanel = createAsyncThunk<Panel, string, {rejectValue: RejectValue}>(
  'panels/fetchOne',
  async (id, {rejectWithValue}) => {
    try {
      return await api.get<Panel>(`/api/panels/${id}`);
    } catch (e) {
      return rejectWithValue(toReject(e));
    }
  },
);

export const savePanel = createAsyncThunk<
  Panel,
  {id?: string; input: PanelInput},
  {rejectValue: RejectValue}
>('panels/save', async ({id, input}, {rejectWithValue}) => {
  try {
    return id
      ? await api.put<Panel>(`/api/panels/${id}`, input)
      : await api.post<Panel>('/api/panels', input);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

const panelsSlice = createSlice({
  name: 'panels',
  initialState,
  reducers: {
    selectPanel(state, action: PayloadAction<Panel | null>) {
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
      .addCase(fetchPanels.pending, state => {
        state.status = 'loading';
        state.error = null;
      })
      .addCase(fetchPanels.fulfilled, (state, action) => {
        state.status = 'succeeded';
        state.items = action.payload.items;
        state.total = action.payload.total;
      })
      .addCase(fetchPanels.rejected, (state, action) => {
        state.status = 'failed';
        state.error = action.payload?.message ?? 'Failed to load panels';
      })
      .addCase(fetchPanel.fulfilled, (state, action) => {
        state.selected = action.payload;
      })
      .addCase(savePanel.pending, state => {
        state.saving = true;
        state.saveError = null;
        state.fieldErrors = null;
      })
      .addCase(savePanel.fulfilled, (state, action) => {
        state.saving = false;
        const idx = state.items.findIndex(p => p.id === action.payload.id);
        if (idx >= 0) {
          state.items[idx] = action.payload;
        } else {
          state.items.unshift(action.payload);
        }
        state.selected = action.payload;
      })
      .addCase(savePanel.rejected, (state, action) => {
        state.saving = false;
        state.saveError = action.payload?.message ?? 'Save failed';
        state.fieldErrors = action.payload?.fields ?? null;
      });
  },
});

export const {selectPanel, clearSaveError} = panelsSlice.actions;
export default panelsSlice.reducer;
