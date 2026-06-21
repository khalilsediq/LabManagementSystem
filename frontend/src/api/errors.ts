import {ApiError} from './client';

// Shared rejection payload for createAsyncThunk so every slice surfaces backend
// validation field errors consistently.
export interface RejectValue {
  message: string;
  fields?: Record<string, string>;
}

export function toReject(e: unknown): RejectValue {
  if (e instanceof ApiError) {
    return {message: e.message, fields: e.fields};
  }
  return {message: e instanceof Error ? e.message : 'Unexpected error'};
}
