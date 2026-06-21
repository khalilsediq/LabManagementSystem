import {useEffect, useState} from 'react';
import {FlatList, Pressable, StyleSheet, Text, View} from 'react-native';

import {Badge, Banner, Button, Card, EmptyState, Field, ScreenTitle} from '../../components/ui';
import {colors, radius, spacing} from '../../theme';
import {useAppDispatch, useAppSelector} from '../../store/hooks';
import {fetchTests} from '../catalog/catalogSlice';
import type {Panel} from '../../api/types';
import type {PanelInput} from './panelsSlice';
import {clearSaveError, fetchPanel, fetchPanels, savePanel, selectPanel} from './panelsSlice';

export default function PanelsScreen() {
  const dispatch = useAppDispatch();
  const {items, status, error, selected, saving, saveError, fieldErrors} = useAppSelector(s => s.panels);
  const tests = useAppSelector(s => s.catalog.items);

  const [editing, setEditing] = useState(false);
  const [form, setForm] = useState<PanelInput>({code: '', name: '', description: '', test_ids: []});

  useEffect(() => {
    dispatch(fetchPanels({}));
    dispatch(fetchTests({}));
  }, [dispatch]);

  const startCreate = () => {
    setEditing(true);
    setForm({code: '', name: '', description: '', test_ids: []});
    dispatch(selectPanel(null));
    dispatch(clearSaveError());
  };

  const startEdit = (p: Panel) => {
    setEditing(true);
    setForm({
      code: p.code,
      name: p.name,
      description: p.description ?? '',
      test_ids: (p.tests ?? []).map(t => t.test_id),
    });
    dispatch(clearSaveError());
  };

  const toggleTest = (id: string) =>
    setForm(f =>
      f.test_ids.includes(id)
        ? {...f, test_ids: f.test_ids.filter(t => t !== id)}
        : {...f, test_ids: [...f.test_ids, id]},
    );

  const submit = async () => {
    const action = await dispatch(savePanel({id: selected?.id, input: form}));
    if (savePanel.fulfilled.match(action)) {
      setEditing(false);
    }
  };

  return (
    <View style={styles.layout}>
      <View style={styles.listPane}>
        <ScreenTitle title="Panels" subtitle={`${items.length} panels`} />
        <Button label="New panel" onPress={startCreate} />
        <View style={{height: spacing.md}} />
        {status === 'failed' && error ? <Banner message={error} /> : null}
        <FlatList
          data={items}
          keyExtractor={p => p.id}
          ItemSeparatorComponent={() => <View style={{height: spacing.sm}} />}
          ListEmptyComponent={<EmptyState message={status === 'loading' ? 'Loading…' : 'No panels.'} />}
          renderItem={({item}) => (
            <Card style={styles.row}>
              <View style={{flex: 1}}>
                <Text style={styles.name}>
                  {item.code} · {item.name}
                </Text>
                {item.description ? <Text style={styles.meta}>{item.description}</Text> : null}
              </View>
              <Button
                label="Edit"
                variant="secondary"
                onPress={() => {
                  dispatch(fetchPanel(item.id));
                  startEdit(item);
                }}
              />
            </Card>
          )}
        />
      </View>

      <View style={styles.formPane}>
        {editing ? (
          <Card>
            <Text style={styles.formTitle}>{selected ? 'Edit panel' : 'New panel'}</Text>
            {saveError ? <Banner message={saveError} /> : null}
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
            <Field
              label="Description"
              value={form.description ?? ''}
              onChangeText={v => setForm(f => ({...f, description: v}))}
            />
            <Text style={styles.label}>
              Member tests ({form.test_ids.length}){fieldErrors?.test_ids ? ` — ${fieldErrors.test_ids}` : ''}
            </Text>
            <View style={styles.picker}>
              {tests.map(t => {
                const on = form.test_ids.includes(t.id);
                return (
                  <Pressable key={t.id} onPress={() => toggleTest(t.id)} style={[styles.chip, on && styles.chipOn]}>
                    <Text style={[styles.chipText, on && styles.chipTextOn]}>{t.code}</Text>
                  </Pressable>
                );
              })}
            </View>
            <View style={styles.formActions}>
              <Button label={selected ? 'Save' : 'Create'} onPress={submit} busy={saving} />
              <View style={{width: spacing.sm}} />
              <Button label="Cancel" variant="secondary" onPress={() => setEditing(false)} />
            </View>
          </Card>
        ) : selected ? (
          <Card>
            <Text style={styles.formTitle}>
              {selected.code} · {selected.name}
            </Text>
            <Text style={styles.sectionTitle}>Tests</Text>
            {(selected.tests ?? []).map(t => (
              <View key={t.test_id} style={{marginBottom: 4}}>
                <Badge label={`${t.code} · ${t.name}`} />
              </View>
            ))}
          </Card>
        ) : (
          <Card>
            <EmptyState message="Select a panel to view it, or create a new one." />
          </Card>
        )}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  layout: {flex: 1, flexDirection: 'row', gap: spacing.lg},
  listPane: {flex: 2},
  formPane: {flex: 2, minWidth: 340},
  row: {flexDirection: 'row', alignItems: 'center'},
  name: {fontSize: 15, fontWeight: '600', color: colors.text},
  meta: {fontSize: 13, color: colors.textMuted, marginTop: 2},
  formTitle: {fontSize: 17, fontWeight: '700', color: colors.text, marginBottom: spacing.sm},
  sectionTitle: {fontSize: 14, fontWeight: '700', color: colors.text, marginTop: spacing.md, marginBottom: spacing.sm},
  label: {fontSize: 13, color: colors.textMuted, marginBottom: spacing.sm, marginTop: spacing.sm},
  picker: {flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm, marginBottom: spacing.md},
  chip: {
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    borderRadius: radius.sm,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: '#fff',
  },
  chipOn: {backgroundColor: colors.primary, borderColor: colors.primary},
  chipText: {color: colors.text, fontSize: 13},
  chipTextOn: {color: '#fff', fontWeight: '700'},
  formActions: {flexDirection: 'row', marginTop: spacing.sm},
});
