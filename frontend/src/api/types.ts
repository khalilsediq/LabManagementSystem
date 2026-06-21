// TypeScript shapes mirroring the backend JSON contracts (internal/domain).
// Kept in one place so screens and slices share a single source of truth.

export type Sex = 'male' | 'female' | 'other' | 'unknown';
export type RangeSex = 'male' | 'female' | 'any';
export type ResultType = 'numeric' | 'qualitative' | 'text';
export type OrderStatus =
  | 'ordered'
  | 'collected'
  | 'in_progress'
  | 'completed'
  | 'cancelled';
export type Flag = 'none' | 'low' | 'high' | 'abnormal' | 'no_range';

export interface Patient {
  id: string;
  mrn: string;
  first_name: string;
  last_name: string;
  sex: Sex;
  date_of_birth: string | null; // YYYY-MM-DD
  phone: string | null;
  email: string | null;
  address: string | null;
  notes: string | null;
  created_at: string;
  updated_at: string;
}

export interface PatientInput {
  first_name: string;
  last_name: string;
  sex: Sex;
  date_of_birth?: string | null;
  phone?: string | null;
  email?: string | null;
  address?: string | null;
  notes?: string | null;
}

export interface ReferenceRange {
  id: string;
  test_id: string;
  sex: RangeSex;
  age_min_days: number | null;
  age_max_days: number | null;
  range_low: number | null;
  range_high: number | null;
  normal_text: string | null;
  note: string | null;
}

export interface Test {
  id: string;
  code: string;
  name: string;
  specimen: string | null;
  unit: string | null;
  result_type: ResultType;
  decimal_places: number;
  price: number | null;
  is_active: boolean;
  reference_ranges?: ReferenceRange[];
}

export interface PanelTestMember {
  test_id: string;
  code: string;
  name: string;
  sort_order: number;
}

export interface Panel {
  id: string;
  code: string;
  name: string;
  description: string | null;
  is_active: boolean;
  tests?: PanelTestMember[];
}

export interface Result {
  id: string;
  order_test_id: string;
  value_numeric: number | null;
  value_text: string | null;
  unit: string | null;
  flag: Flag;
  reference_low: number | null;
  reference_high: number | null;
  reference_text: string | null;
  reference_note: string | null;
  performed_by: string | null;
  resulted_at: string | null;
  comment: string | null;
}

export interface OrderTest {
  id: string;
  order_id: string;
  test_id: string;
  panel_id: string | null;
  status: string;
  test_code: string;
  test_name: string;
  unit: string | null;
  result_type: ResultType;
  decimal_places: number;
  result: Result | null;
}

export interface Order {
  id: string;
  accession: string;
  patient_id: string;
  status: OrderStatus;
  ordered_at: string;
  ordering_provider: string | null;
  note: string | null;
  patient?: Patient;
  items?: OrderTest[];
}

export interface ReportLine {
  test_code: string;
  test_name: string;
  value: string;
  unit: string | null;
  flag: Flag;
  flag_label: string;
  reference_text: string;
  resulted: boolean;
  comment: string | null;
}

export interface Report {
  generated_at: string;
  order: Order;
  patient: Patient;
  patient_age_days_at_order: number | null;
  patient_age_at_order: string;
  lines: ReportLine[];
  abnormal_count: number;
  resulted_count: number;
  total_count: number;
}

export interface Page<T> {
  items: T[];
  total: number;
  limit: number;
  offset: number;
}
