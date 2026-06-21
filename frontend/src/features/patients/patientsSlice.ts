import {createAsyncThunk, createSlice} from '@reduxjs/toolkit';
import type {PayloadAction} from '@reduxjs/toolkit';

import {ApiError, api, qs} from '../../api/client';
import type {Page, Patient, PatientInput} from '../../api/types';

export interface RejectValue {
  message: string;
  fields?: Record<string, string>;
}

interface PatientsState {
  items: Patient[];
  total: number;
  limit: number;
  offset: number;
  search: string;
  status: 'idle' | 'loading' | 'succeeded' | 'failed';
  error: string | null;
  saving: boolean;
  saveError: string | null;
  fieldErrors: Record<string, string> | null;
}

const initialState: PatientsState = {
  items: [],
  total: 0,
  limit: 20,
  offset: 0,
  search: '',
  status: 'idle',
  error: null,
  saving: false,
  saveError: null,
  fieldErrors: null,
};

function toReject(e: unknown): RejectValue {
  if (e instanceof ApiError) {
    return {message: e.message, fields: e.fields};
  }
  return {message: e instanceof Error ? e.message : 'Unexpected error'};
}

export const fetchPatients = createAsyncThunk<
  Page<Patient>,
  {search?: string; limit?: number; offset?: number} | undefined,
  {rejectValue: RejectValue}
>('patients/fetch', async (args, {rejectWithValue}) => {
  try {
    const query = qs({
      q: args?.search,
      limit: args?.limit ?? 20,
      offset: args?.offset ?? 0,
    });
    return await api.get<Page<Patient>>(`/api/patients${query}`);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const createPatient = createAsyncThunk<
  Patient,
  PatientInput,
  {rejectValue: RejectValue}
>('patients/create', async (input, {rejectWithValue}) => {
  try {
    return await api.post<Patient>('/api/patients', input);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

export const updatePatient = createAsyncThunk<
  Patient,
  {id: string; input: PatientInput},
  {rejectValue: RejectValue}
>('patients/update', async ({id, input}, {rejectWithValue}) => {
  try {
    return await api.put<Patient>(`/api/patients/${id}`, input);
  } catch (e) {
    return rejectWithValue(toReject(e));
  }
});

const patientsSlice = createSlice({
  name: 'patients',
  initialState,
  reducers: {
    setSearch(state, action: PayloadAction<string>) {
      state.search = action.payload;
    },
    clearSaveError(state) {
      state.saveError = null;
      state.fieldErrors = null;
    },
  },
  extraReducers: builder => {
    builder
      .addCase(fetchPatients.pending, state => {
        state.status = 'loading';
        state.error = null;
      })
      .addCase(fetchPatients.fulfilled, (state, action) => {
        state.status = 'succeeded';
        state.items = action.payload.items;
        state.total = action.payload.total;
        state.limit = action.payload.limit;
        state.offset = action.payload.offset;
      })
      .addCase(fetchPatients.rejected, (state, action) => {
        state.status = 'failed';
        state.error = action.payload?.message ?? 'Failed to load patients';
      })
      .addCase(createPatient.pending, prepareSave)
      .addCase(createPatient.fulfilled, (state, action) => {
        state.saving = false;
        state.items.unshift(action.payload);
        state.total += 1;
      })
      .addCase(createPatient.rejected, handleSaveError)
      .addCase(updatePatient.pending, prepareSave)
      .addCase(updatePatient.fulfilled, (state, action) => {
        state.saving = false;
        const idx = state.items.findIndex(p => p.id === action.payload.id);
        if (idx >= 0) {
          state.items[idx] = action.payload;
        }
      })
      .addCase(updatePatient.rejected, handleSaveError);
  },
});

function prepareSave(state: PatientsState) {
  state.saving = true;
  state.saveError = null;
  state.fieldErrors = null;
}

function handleSaveError(
  state: PatientsState,
  action: PayloadAction<RejectValue | undefined>,
) {
  state.saving = false;
  state.saveError = action.payload?.message ?? 'Save failed';
  state.fieldErrors = action.payload?.fields ?? null;
}

export const {setSearch, clearSaveError} = patientsSlice.actions;
export default patientsSlice.reducer;
