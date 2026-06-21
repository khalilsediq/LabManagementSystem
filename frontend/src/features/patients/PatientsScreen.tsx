import {useEffect, useMemo, useState} from 'react';
import {FlatList, StyleSheet, Text, View} from 'react-native';

import {Badge, Banner, Button, Card, EmptyState, Field, ScreenTitle} from '../../components/ui';
import {colors, spacing} from '../../theme';
import {useAppDispatch, useAppSelector} from '../../store/hooks';
import type {Patient, PatientInput, Sex} from '../../api/types';
import {clearSaveError, createPatient, fetchPatients, updatePatient} from './patientsSlice';

const SEX_OPTIONS: Sex[] = ['male', 'female', 'other', 'unknown'];

const emptyForm: PatientInput = {
  first_name: '',
  last_name: '',
  sex: 'unknown',
  date_of_birth: '',
  phone: '',
  email: '',
  address: '',
  notes: '',
};

export default function PatientsScreen() {
  const dispatch = useAppDispatch();
  const {items, total, status, error, saving, saveError, fieldErrors} = useAppSelector(
    s => s.patients,
  );

  const [search, setSearchText] = useState('');
  const [form, setForm] = useState<PatientInput>(emptyForm);
  const [editingId, setEditingId] = useState<string | null>(null);

  useEffect(() => {
    dispatch(fetchPatients({search: ''}));
  }, [dispatch]);

  const runSearch = () => dispatch(fetchPatients({search}));

  const set = <K extends keyof PatientInput>(key: K, value: PatientInput[K]) =>
    setForm(f => ({...f, [key]: value}));

  const resetForm = () => {
    setForm(emptyForm);
    setEditingId(null);
    dispatch(clearSaveError());
  };

  const startEdit = (p: Patient) => {
    setEditingId(p.id);
    setForm({
      first_name: p.first_name,
      last_name: p.last_name,
      sex: p.sex,
      date_of_birth: p.date_of_birth ?? '',
      phone: p.phone ?? '',
      email: p.email ?? '',
      address: p.address ?? '',
      notes: p.notes ?? '',
    });
    dispatch(clearSaveError());
  };

  const submit = async () => {
    const payload: PatientInput = {
      ...form,
      date_of_birth: form.date_of_birth ? form.date_of_birth : null,
    };
    const action = editingId
      ? await dispatch(updatePatient({id: editingId, input: payload}))
      : await dispatch(createPatient(payload));
    if (
      createPatient.fulfilled.match(action) ||
      updatePatient.fulfilled.match(action)
    ) {
      resetForm();
    }
  };

  const fieldErr = (name: string) => fieldErrors?.[name];

  const sortedItems = useMemo(() => items, [items]);

  return (
    <View style={styles.layout}>
      {/* Left: list + search */}
      <View style={styles.listPane}>
        <ScreenTitle title="Patients" subtitle={`${total} registered`} />
        <View style={styles.searchRow}>
          <View style={{flex: 1}}>
            <Field
              label="Search by name, MRN or phone"
              value={search}
              onChangeText={setSearchText}
              onSubmitEditing={runSearch}
              placeholder="e.g. Lovelace"
            />
          </View>
          <View style={{justifyContent: 'flex-end', paddingBottom: spacing.md}}>
            <Button label="Search" onPress={runSearch} variant="secondary" />
          </View>
        </View>

        {status === 'failed' && error ? <Banner message={error} /> : null}

        <FlatList
          data={sortedItems}
          keyExtractor={p => p.id}
          ListEmptyComponent={
            status === 'loading' ? (
              <EmptyState message="Loading…" />
            ) : (
              <EmptyState message="No patients found." />
            )
          }
          renderItem={({item}) => (
            <Card style={styles.row}>
              <View style={{flex: 1}}>
                <Text style={styles.name}>
                  {item.last_name}, {item.first_name}
                </Text>
                <Text style={styles.meta}>
                  {item.mrn} · {item.sex}
                  {item.date_of_birth ? ` · DOB ${item.date_of_birth}` : ''}
                  {item.phone ? ` · ${item.phone}` : ''}
                </Text>
              </View>
              <Badge label="Edit" tone="neutral" />
              <View style={{width: spacing.sm}} />
              <Button label="Edit" variant="secondary" onPress={() => startEdit(item)} />
            </Card>
          )}
          ItemSeparatorComponent={() => <View style={{height: spacing.sm}} />}
        />
      </View>

      {/* Right: register / edit form */}
      <View style={styles.formPane}>
        <Card>
          <Text style={styles.formTitle}>
            {editingId ? 'Edit patient' : 'Register patient'}
          </Text>
          {saveError ? <Banner message={saveError} /> : null}

          <Field
            label="First name *"
            value={form.first_name}
            onChangeText={v => set('first_name', v)}
            error={fieldErr('first_name')}
          />
          <Field
            label="Last name *"
            value={form.last_name}
            onChangeText={v => set('last_name', v)}
            error={fieldErr('last_name')}
          />

          <Text style={styles.label}>Sex</Text>
          <View style={styles.sexRow}>
            {SEX_OPTIONS.map(opt => (
              <View key={opt} style={{marginRight: spacing.sm, marginBottom: spacing.sm}}>
                <Button
                  label={opt}
                  variant={form.sex === opt ? 'primary' : 'secondary'}
                  onPress={() => set('sex', opt)}
                />
              </View>
            ))}
          </View>

          <Field
            label="Date of birth (YYYY-MM-DD)"
            value={form.date_of_birth ?? ''}
            onChangeText={v => set('date_of_birth', v)}
            placeholder="1990-12-10"
            error={fieldErr('date_of_birth')}
          />
          <Field label="Phone" value={form.phone ?? ''} onChangeText={v => set('phone', v)} />
          <Field label="Email" value={form.email ?? ''} onChangeText={v => set('email', v)} />
          <Field label="Address" value={form.address ?? ''} onChangeText={v => set('address', v)} />

          <View style={styles.formActions}>
            <Button
              label={editingId ? 'Save changes' : 'Register'}
              onPress={submit}
              busy={saving}
            />
            {editingId ? (
              <>
                <View style={{width: spacing.sm}} />
                <Button label="Cancel" variant="secondary" onPress={resetForm} />
              </>
            ) : null}
          </View>
        </Card>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  layout: {flex: 1, flexDirection: 'row', gap: spacing.lg},
  listPane: {flex: 2},
  formPane: {flex: 1, minWidth: 320},
  searchRow: {flexDirection: 'row', gap: spacing.sm},
  row: {flexDirection: 'row', alignItems: 'center'},
  name: {fontSize: 15, fontWeight: '600', color: colors.text},
  meta: {fontSize: 13, color: colors.textMuted, marginTop: 2},
  formTitle: {fontSize: 17, fontWeight: '700', color: colors.text, marginBottom: spacing.md},
  label: {fontSize: 13, color: colors.textMuted, marginBottom: 4},
  sexRow: {flexDirection: 'row', flexWrap: 'wrap', marginBottom: spacing.sm},
  formActions: {flexDirection: 'row', marginTop: spacing.sm},
});
