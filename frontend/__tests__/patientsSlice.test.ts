import reducer, {
  setSearch,
  clearSaveError,
  fetchPatients,
  createPatient,
} from '../src/features/patients/patientsSlice';
import type {Page, Patient} from '../src/api/types';

const samplePatient: Patient = {
  id: '11111111-1111-1111-1111-111111111111',
  mrn: 'P001000',
  first_name: 'Ada',
  last_name: 'Lovelace',
  sex: 'female',
  date_of_birth: '1990-12-10',
  phone: null,
  email: null,
  address: null,
  notes: null,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

describe('patients reducer', () => {
  it('starts idle and empty', () => {
    const state = reducer(undefined, {type: '@@INIT'});
    expect(state.items).toEqual([]);
    expect(state.status).toBe('idle');
  });

  it('records the search term', () => {
    const state = reducer(undefined, setSearch('lovelace'));
    expect(state.search).toBe('lovelace');
  });

  it('populates items on fetchPatients.fulfilled', () => {
    const page: Page<Patient> = {items: [samplePatient], total: 1, limit: 20, offset: 0};
    const state = reducer(undefined, fetchPatients.fulfilled(page, 'req-1', undefined));
    expect(state.status).toBe('succeeded');
    expect(state.items).toHaveLength(1);
    expect(state.total).toBe(1);
  });

  it('prepends a created patient and bumps the total', () => {
    const start = reducer(
      undefined,
      fetchPatients.fulfilled({items: [], total: 0, limit: 20, offset: 0}, 'r', undefined),
    );
    const state = reducer(start, createPatient.fulfilled(samplePatient, 'req-2', {
      first_name: 'Ada',
      last_name: 'Lovelace',
      sex: 'female',
    }));
    expect(state.items[0].mrn).toBe('P001000');
    expect(state.total).toBe(1);
    expect(state.saving).toBe(false);
  });

  it('captures field errors on createPatient.rejected', () => {
    const action = createPatient.rejected(
      null,
      'req-3',
      {first_name: 'No', last_name: '', sex: 'unknown'},
      {message: 'validation failed', fields: {last_name: 'is required'}},
    );
    const state = reducer(undefined, action);
    expect(state.saveError).toBe('validation failed');
    expect(state.fieldErrors?.last_name).toBe('is required');
  });

  it('clears save errors', () => {
    const dirty = reducer(
      undefined,
      createPatient.rejected(null, 'r', {first_name: '', last_name: '', sex: 'unknown'}, {
        message: 'x',
        fields: {first_name: 'is required'},
      }),
    );
    const state = reducer(dirty, clearSaveError());
    expect(state.saveError).toBeNull();
    expect(state.fieldErrors).toBeNull();
  });
});
