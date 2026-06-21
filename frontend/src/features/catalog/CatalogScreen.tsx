import {useEffect, useState} from 'react';
import {FlatList, StyleSheet, Text, View} from 'react-native';

import {Badge, Banner, Button, Card, EmptyState, Field, ScreenTitle} from '../../components/ui';
import {colors, spacing} from '../../theme';
import {useAppDispatch, useAppSelector} from '../../store/hooks';
import type {Test} from '../../api/types';
import type {RangeInput, TestInput} from './catalogSlice';
import {
  clearSaveError,
  deleteRange,
  fetchTest,
  fetchTests,
  saveRange,
  saveTest,
  selectTest,
} from './catalogSlice';

const RESULT_TYPES = ['numeric', 'qualitative', 'text'];
const RANGE_SEX = ['any', 'male', 'female'];

const emptyTest: TestInput = {
  code: '',
  name: '',
  specimen: '',
  unit: '',
  result_type: 'numeric',
  decimal_places: 1,
  is_active: true,
};

const emptyRange: RangeInput = {sex: 'any'};

export default function CatalogScreen() {
  const dispatch = useAppDispatch();
  const {items, status, error, selected, saving, saveError, fieldErrors} = useAppSelector(
    s => s.catalog,
  );
  const [search, setSearch] = useState('');
  const [creating, setCreating] = useState(false);
  const [testForm, setTestForm] = useState<TestInput>(emptyTest);
  const [rangeForm, setRangeForm] = useState<RangeInput>(emptyRange);

  useEffect(() => {
    dispatch(fetchTests({}));
  }, [dispatch]);

  const open = (t: Test) => {
    setCreating(false);
    dispatch(fetchTest(t.id));
  };

  const startCreate = () => {
    setCreating(true);
    setTestForm(emptyTest);
    dispatch(selectTest(null));
    dispatch(clearSaveError());
  };

  const submitTest = async () => {
    const action = await dispatch(saveTest({input: numify(testForm)}));
    if (saveTest.fulfilled.match(action)) {
      setCreating(false);
    }
  };

  const submitRange = async () => {
    if (!selected) {
      return;
    }
    const action = await dispatch(saveRange({testId: selected.id, input: numifyRange(rangeForm)}));
    if (saveRange.fulfilled.match(action)) {
      setRangeForm(emptyRange);
    }
  };

  return (
    <View style={styles.layout}>
      <View style={styles.listPane}>
        <ScreenTitle title="Test Catalog" subtitle={`${items.length} tests`} />
        <View style={styles.searchRow}>
          <View style={{flex: 1}}>
            <Field
              label="Search code or name"
              value={search}
              onChangeText={setSearch}
              onSubmitEditing={() => dispatch(fetchTests({search}))}
              placeholder="e.g. Glucose"
            />
          </View>
          <View style={styles.searchBtns}>
            <Button label="Search" variant="secondary" onPress={() => dispatch(fetchTests({search}))} />
            <View style={{width: spacing.sm}} />
            <Button label="New test" onPress={startCreate} />
          </View>
        </View>

        {status === 'failed' && error ? <Banner message={error} /> : null}

        <FlatList
          data={items}
          keyExtractor={t => t.id}
          ItemSeparatorComponent={() => <View style={{height: spacing.sm}} />}
          ListEmptyComponent={<EmptyState message={status === 'loading' ? 'Loading…' : 'No tests.'} />}
          renderItem={({item}) => (
            <Card style={styles.row}>
              <View style={{flex: 1}}>
                <Text style={styles.name}>
                  {item.code} · {item.name}
                </Text>
                <Text style={styles.meta}>
                  {item.result_type}
                  {item.unit ? ` · ${item.unit}` : ''}
                  {item.specimen ? ` · ${item.specimen}` : ''}
                </Text>
              </View>
              {item.is_active ? null : <Badge label="inactive" tone="warn" />}
              <View style={{width: spacing.sm}} />
              <Button label="Open" variant="secondary" onPress={() => open(item)} />
            </Card>
          )}
        />
      </View>

      <View style={styles.detailPane}>
        {creating ? (
          <Card>
            <Text style={styles.formTitle}>New test</Text>
            {saveError ? <Banner message={saveError} /> : null}
            <TestFields form={testForm} setForm={setTestForm} fieldErrors={fieldErrors} />
            <View style={styles.formActions}>
              <Button label="Create" onPress={submitTest} busy={saving} />
              <View style={{width: spacing.sm}} />
              <Button label="Cancel" variant="secondary" onPress={() => setCreating(false)} />
            </View>
          </Card>
        ) : selected ? (
          <Card>
            <Text style={styles.formTitle}>
              {selected.code} · {selected.name}
            </Text>
            <Text style={styles.meta}>
              {selected.result_type}
              {selected.unit ? ` · ${selected.unit}` : ''} · {selected.decimal_places} dp
            </Text>

            <Text style={styles.sectionTitle}>Reference ranges</Text>
            {(selected.reference_ranges ?? []).length === 0 ? (
              <Text style={styles.meta}>No ranges yet. Values will flag as “no range”.</Text>
            ) : (
              (selected.reference_ranges ?? []).map(r => (
                <View key={r.id} style={styles.rangeRow}>
                  <Text style={styles.rangeText}>
                    <Text style={{fontWeight: '700'}}>{r.sex}</Text>
                    {ageText(r.age_min_days, r.age_max_days)} ·{' '}
                    {r.normal_text
                      ? `normal: ${r.normal_text}`
                      : `${r.range_low ?? '−∞'} – ${r.range_high ?? '+∞'}`}
                    {r.note ? `  (${r.note})` : ''}
                  </Text>
                  <Button
                    label="Delete"
                    variant="danger"
                    onPress={() => dispatch(deleteRange({testId: selected.id, rangeId: r.id}))}
                  />
                </View>
              ))
            )}

            <Text style={styles.sectionTitle}>Add range</Text>
            {saveError ? <Banner message={saveError} /> : null}
            <ChoiceRow
              label="Sex"
              options={RANGE_SEX}
              value={rangeForm.sex}
              onChange={v => setRangeForm(f => ({...f, sex: v}))}
            />
            <View style={styles.twoCol}>
              <Field
                label="Age min (days)"
                keyboardType="numeric"
                value={str(rangeForm.age_min_days)}
                onChangeText={v => setRangeForm(f => ({...f, age_min_days: toNum(v)}))}
              />
              <Field
                label="Age max (days)"
                keyboardType="numeric"
                value={str(rangeForm.age_max_days)}
                onChangeText={v => setRangeForm(f => ({...f, age_max_days: toNum(v)}))}
              />
            </View>
            {selected.result_type === 'qualitative' ? (
              <Field
                label="Normal value"
                value={rangeForm.normal_text ?? ''}
                onChangeText={v => setRangeForm(f => ({...f, normal_text: v}))}
                placeholder="Negative"
              />
            ) : (
              <View style={styles.twoCol}>
                <Field
                  label="Low"
                  keyboardType="numeric"
                  value={str(rangeForm.range_low)}
                  onChangeText={v => setRangeForm(f => ({...f, range_low: toNum(v)}))}
                />
                <Field
                  label="High"
                  keyboardType="numeric"
                  value={str(rangeForm.range_high)}
                  onChangeText={v => setRangeForm(f => ({...f, range_high: toNum(v)}))}
                />
              </View>
            )}
            <Field
              label="Note"
              value={rangeForm.note ?? ''}
              onChangeText={v => setRangeForm(f => ({...f, note: v}))}
            />
            <Button label="Add range" onPress={submitRange} busy={saving} />
          </Card>
        ) : (
          <Card>
            <EmptyState message="Select a test to view its reference ranges, or add a new test." />
          </Card>
        )}
      </View>
    </View>
  );
}

function TestFields({
  form,
  setForm,
  fieldErrors,
}: {
  form: TestInput;
  setForm: (f: (p: TestInput) => TestInput) => void;
  fieldErrors: Record<string, string> | null;
}) {
  return (
    <>
      <Field
        label="Code *"
        value={form.code}
        onChangeText={v => setForm(f => ({...f, code: v}))}
        error={fieldErrors?.code}
      />
      <Field
        label="Name *"
        value={form.name}
        onChangeText={v => setForm(f => ({...f, name: v}))}
        error={fieldErrors?.name}
      />
      <ChoiceRow
        label="Result type"
        options={RESULT_TYPES}
        value={form.result_type}
        onChange={v => setForm(f => ({...f, result_type: v}))}
      />
      <View style={styles.twoCol}>
        <Field label="Unit" value={form.unit ?? ''} onChangeText={v => setForm(f => ({...f, unit: v}))} />
        <Field
          label="Specimen"
          value={form.specimen ?? ''}
          onChangeText={v => setForm(f => ({...f, specimen: v}))}
        />
      </View>
      <Field
        label="Decimal places"
        keyboardType="numeric"
        value={String(form.decimal_places)}
        onChangeText={v => setForm(f => ({...f, decimal_places: Number(v) || 0}))}
      />
    </>
  );
}

function ChoiceRow({
  label,
  options,
  value,
  onChange,
}: {
  label: string;
  options: string[];
  value: string;
  onChange: (v: string) => void;
}) {
  return (
    <View style={{marginBottom: spacing.md}}>
      <Text style={styles.label}>{label}</Text>
      <View style={{flexDirection: 'row', flexWrap: 'wrap'}}>
        {options.map(opt => (
          <View key={opt} style={{marginRight: spacing.sm, marginBottom: spacing.sm}}>
            <Button
              label={opt}
              variant={value === opt ? 'primary' : 'secondary'}
              onPress={() => onChange(opt)}
            />
          </View>
        ))}
      </View>
    </View>
  );
}

const str = (n: number | null | undefined) => (n === null || n === undefined ? '' : String(n));
const toNum = (v: string): number | null => (v.trim() === '' ? null : Number(v));
function numify(t: TestInput): TestInput {
  return {...t, decimal_places: Number(t.decimal_places) || 0};
}
function numifyRange(r: RangeInput): RangeInput {
  return r;
}
function ageText(min: number | null, max: number | null): string {
  if (min === null && max === null) {
    return '';
  }
  return ` · age ${min ?? 0}–${max ?? '∞'}d`;
}

const styles = StyleSheet.create({
  layout: {flex: 1, flexDirection: 'row', gap: spacing.lg},
  listPane: {flex: 3},
  detailPane: {flex: 2, minWidth: 340},
  searchRow: {flexDirection: 'row', gap: spacing.sm, alignItems: 'flex-end'},
  searchBtns: {flexDirection: 'row', paddingBottom: spacing.md},
  row: {flexDirection: 'row', alignItems: 'center'},
  name: {fontSize: 15, fontWeight: '600', color: colors.text},
  meta: {fontSize: 13, color: colors.textMuted, marginTop: 2},
  formTitle: {fontSize: 17, fontWeight: '700', color: colors.text},
  sectionTitle: {fontSize: 14, fontWeight: '700', color: colors.text, marginTop: spacing.lg, marginBottom: spacing.sm},
  label: {fontSize: 13, color: colors.textMuted, marginBottom: 4},
  twoCol: {flexDirection: 'row', gap: spacing.sm},
  formActions: {flexDirection: 'row', marginTop: spacing.sm},
  rangeRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingVertical: spacing.sm,
    borderBottomWidth: 1,
    borderBottomColor: colors.border,
  },
  rangeText: {flex: 1, fontSize: 13, color: colors.text, paddingRight: spacing.sm},
});
