import catalog, {fetchTests, saveTest} from '../src/features/catalog/catalogSlice';
import panels, {fetchPanels} from '../src/features/panels/panelsSlice';
import orders, {createOrder, enterResult} from '../src/features/orders/ordersSlice';
import {statusTone, flagTone, flagLabel} from '../src/features/orders/status';
import type {Order, Panel, Test} from '../src/api/types';

const test1: Test = {
  id: 't1',
  code: 'GLU',
  name: 'Glucose',
  specimen: 'Serum',
  unit: 'mg/dL',
  result_type: 'numeric',
  decimal_places: 0,
  price: null,
  is_active: true,
  reference_ranges: [],
};

const panel1: Panel = {id: 'p1', code: 'CBC', name: 'Complete Blood Count', description: null, is_active: true};

const order1: Order = {
  id: 'o1',
  accession: 'A00010001',
  patient_id: 'pt1',
  status: 'ordered',
  ordered_at: '2026-01-01T00:00:00Z',
  ordering_provider: null,
  note: null,
  items: [],
};

describe('catalog slice', () => {
  it('loads tests', () => {
    const s = catalog(undefined, fetchTests.fulfilled({items: [test1], total: 1, limit: 200, offset: 0}, 'r', undefined));
    expect(s.items).toHaveLength(1);
    expect(s.status).toBe('succeeded');
  });
  it('upserts a saved test and selects it', () => {
    const s = catalog(undefined, saveTest.fulfilled(test1, 'r', {input: {} as never}));
    expect(s.selected?.code).toBe('GLU');
    expect(s.items[0].id).toBe('t1');
  });
});

describe('panels slice', () => {
  it('loads panels', () => {
    const s = panels(undefined, fetchPanels.fulfilled({items: [panel1], total: 1, limit: 200, offset: 0}, 'r', undefined));
    expect(s.items[0].code).toBe('CBC');
  });
});

describe('orders slice', () => {
  it('prepends a created order and sets current', () => {
    const s = orders(undefined, createOrder.fulfilled(order1, 'r', {} as never));
    expect(s.items[0].accession).toBe('A00010001');
    expect(s.current?.id).toBe('o1');
    expect(s.total).toBe(1);
  });
  it('refreshes current on result entry', () => {
    const completed = {...order1, status: 'completed' as const};
    const s = orders(undefined, enterResult.fulfilled(completed, 'r', {orderId: 'o1', orderTestId: 'ot1', input: {}}));
    expect(s.current?.status).toBe('completed');
    expect(s.saving).toBe(false);
  });
});

describe('status helpers', () => {
  it('maps order status tones', () => {
    expect(statusTone('completed')).toBe('ok');
    expect(statusTone('cancelled')).toBe('danger');
  });
  it('maps flag tones and labels', () => {
    expect(flagTone('high')).toBe('danger');
    expect(flagTone('no_range')).toBe('warn');
    expect(flagLabel('no_range')).toBe('No range');
  });
});
