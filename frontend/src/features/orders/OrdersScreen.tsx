import {useEffect, useState} from 'react';
import {FlatList, Pressable, StyleSheet, Text, View} from 'react-native';

import {Badge, Banner, Button, Card, EmptyState, Field, ScreenTitle} from '../../components/ui';
import {colors, radius, spacing} from '../../theme';
import {useAppDispatch, useAppSelector} from '../../store/hooks';
import {navigate} from '../ui/uiSlice';
import {fetchTests} from '../catalog/catalogSlice';
import {fetchPanels} from '../panels/panelsSlice';
import {fetchPatients} from '../patients/patientsSlice';
import type {Order} from '../../api/types';
import {clearSaveError, createOrder, fetchOrders} from './ordersSlice';
import {statusTone} from './status';

export default function OrdersScreen() {
  const dispatch = useAppDispatch();
  const {items, status, error, saving, saveError, fieldErrors} = useAppSelector(s => s.orders);
  const patients = useAppSelector(s => s.patients.items);
  const tests = useAppSelector(s => s.catalog.items);
  const panels = useAppSelector(s => s.panels.items);

  const [showForm, setShowForm] = useState(false);
  const [patientId, setPatientId] = useState<string | null>(null);
  const [patientQuery, setPatientQuery] = useState('');
  const [testIds, setTestIds] = useState<string[]>([]);
  const [panelIds, setPanelIds] = useState<string[]>([]);
  const [provider, setProvider] = useState('');

  useEffect(() => {
    dispatch(fetchOrders({}));
    dispatch(fetchTests({}));
    dispatch(fetchPanels({}));
    dispatch(fetchPatients({}));
  }, [dispatch]);

  const selectedPatient = patients.find(p => p.id === patientId);

  const toggle = (id: string, list: string[], set: (v: string[]) => void) =>
    set(list.includes(id) ? list.filter(x => x !== id) : [...list, id]);

  const reset = () => {
    setPatientId(null);
    setPatientQuery('');
    setTestIds([]);
    setPanelIds([]);
    setProvider('');
    dispatch(clearSaveError());
  };

  const submit = async () => {
    const action = await dispatch(
      createOrder({
        patient_id: patientId ?? '',
        test_ids: testIds,
        panel_ids: panelIds,
        ordering_provider: provider || null,
      }),
    );
    if (createOrder.fulfilled.match(action)) {
      const order = action.payload;
      reset();
      setShowForm(false);
      dispatch(navigate({screen: 'orderDetail', orderId: order.id}));
    }
  };

  const filteredPatients = patientQuery
    ? patients.filter(p =>
        `${p.first_name} ${p.last_name} ${p.mrn}`.toLowerCase().includes(patientQuery.toLowerCase()),
      )
    : patients.slice(0, 8);

  return (
    <View style={styles.layout}>
      <View style={styles.listPane}>
        <ScreenTitle title="Orders" subtitle={`${items.length} visits`} />
        <Button label={showForm ? 'Close new order' : 'New order'} onPress={() => setShowForm(s => !s)} />
        <View style={{height: spacing.md}} />
        {status === 'failed' && error ? <Banner message={error} /> : null}
        <FlatList
          data={items}
          keyExtractor={o => o.id}
          ItemSeparatorComponent={() => <View style={{height: spacing.sm}} />}
          ListEmptyComponent={<EmptyState message={status === 'loading' ? 'Loading…' : 'No orders yet.'} />}
          renderItem={({item}) => <OrderRow order={item} onOpen={() => dispatch(navigate({screen: 'orderDetail', orderId: item.id}))} />}
        />
      </View>

      {showForm ? (
        <View style={styles.formPane}>
          <Card>
            <Text style={styles.formTitle}>New order</Text>
            {saveError ? <Banner message={saveError} /> : null}

            <Field
              label={`Patient *${selectedPatient ? `: ${selectedPatient.last_name}, ${selectedPatient.first_name}` : ''}`}
              value={patientQuery}
              onChangeText={setPatientQuery}
              placeholder="search name or MRN"
              error={fieldErrors?.patient_id}
            />
            <View style={styles.patientList}>
              {filteredPatients.map(p => (
                <Pressable
                  key={p.id}
                  onPress={() => setPatientId(p.id)}
                  style={[styles.patientRow, patientId === p.id && styles.patientRowOn]}>
                  <Text style={patientId === p.id ? styles.patientTextOn : styles.patientText}>
                    {p.last_name}, {p.first_name} · {p.mrn} · {p.sex}
                  </Text>
                </Pressable>
              ))}
            </View>

            <Text style={styles.label}>Panels{fieldErrors?.tests ? ` — ${fieldErrors.tests}` : ''}</Text>
            <Chips items={panels.map(p => ({id: p.id, label: p.code}))} selected={panelIds} onToggle={id => toggle(id, panelIds, setPanelIds)} />

            <Text style={styles.label}>Individual tests</Text>
            <Chips items={tests.map(t => ({id: t.id, label: t.code}))} selected={testIds} onToggle={id => toggle(id, testIds, setTestIds)} />

            <Field label="Ordering provider" value={provider} onChangeText={setProvider} />
            <View style={styles.formActions}>
              <Button label="Create order" onPress={submit} busy={saving} disabled={!patientId} />
              <View style={{width: spacing.sm}} />
              <Button label="Reset" variant="secondary" onPress={reset} />
            </View>
          </Card>
        </View>
      ) : null}
    </View>
  );
}

function OrderRow({order, onOpen}: {order: Order; onOpen: () => void}) {
  const name = order.patient ? `${order.patient.last_name}, ${order.patient.first_name}` : order.patient_id;
  return (
    <Card style={styles.row}>
      <View style={{flex: 1}}>
        <Text style={styles.name}>
          {order.accession} · {name}
        </Text>
        <Text style={styles.meta}>{new Date(order.ordered_at).toLocaleString()}</Text>
      </View>
      <Badge label={order.status} tone={statusTone(order.status)} />
      <View style={{width: spacing.sm}} />
      <Button label="Open" variant="secondary" onPress={onOpen} />
    </Card>
  );
}

function Chips({
  items,
  selected,
  onToggle,
}: {
  items: {id: string; label: string}[];
  selected: string[];
  onToggle: (id: string) => void;
}) {
  return (
    <View style={styles.chips}>
      {items.map(it => {
        const on = selected.includes(it.id);
        return (
          <Pressable key={it.id} onPress={() => onToggle(it.id)} style={[styles.chip, on && styles.chipOn]}>
            <Text style={[styles.chipText, on && styles.chipTextOn]}>{it.label}</Text>
          </Pressable>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  layout: {flex: 1, flexDirection: 'row', gap: spacing.lg},
  listPane: {flex: 2},
  formPane: {flex: 2, minWidth: 360},
  row: {flexDirection: 'row', alignItems: 'center'},
  name: {fontSize: 15, fontWeight: '600', color: colors.text},
  meta: {fontSize: 13, color: colors.textMuted, marginTop: 2},
  formTitle: {fontSize: 17, fontWeight: '700', color: colors.text, marginBottom: spacing.sm},
  label: {fontSize: 13, color: colors.textMuted, marginTop: spacing.md, marginBottom: spacing.sm},
  formActions: {flexDirection: 'row', marginTop: spacing.lg},
  patientList: {marginBottom: spacing.sm},
  patientRow: {paddingVertical: spacing.sm, paddingHorizontal: spacing.sm, borderRadius: radius.sm},
  patientRowOn: {backgroundColor: '#e7f0ff'},
  patientText: {color: colors.text, fontSize: 13},
  patientTextOn: {color: colors.primary, fontSize: 13, fontWeight: '700'},
  chips: {flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm},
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
});
