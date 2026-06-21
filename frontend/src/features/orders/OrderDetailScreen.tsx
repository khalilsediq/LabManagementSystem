import {useEffect, useState} from 'react';
import {ScrollView, StyleSheet, Text, View} from 'react-native';

import {Badge, Banner, Button, Card, Field} from '../../components/ui';
import {colors, spacing} from '../../theme';
import {useAppDispatch, useAppSelector} from '../../store/hooks';
import {navigate} from '../ui/uiSlice';
import {getBaseURL} from '../../api/client';
import type {OrderTest} from '../../api/types';
import {enterResult, fetchOrder, fetchReport, updateOrderStatus} from './ordersSlice';
import {flagLabel, flagTone, statusTone} from './status';

const STATUS_ACTIONS = ['collected', 'in_progress', 'completed', 'cancelled'];

export default function OrderDetailScreen() {
  const dispatch = useAppDispatch();
  const orderId = useAppSelector(s => s.ui.selectedOrderId);
  const {current, currentStatus, saving, saveError} = useAppSelector(s => s.orders);

  useEffect(() => {
    if (orderId) {
      dispatch(fetchOrder(orderId));
    }
  }, [dispatch, orderId]);

  if (currentStatus === 'loading' || !current) {
    return (
      <View style={styles.center}>
        <Text style={styles.meta}>{currentStatus === 'loading' ? 'Loading order…' : 'No order selected.'}</Text>
      </View>
    );
  }

  const patient = current.patient;
  return (
    <ScrollView>
      <View style={styles.headerRow}>
        <Button label="← Orders" variant="secondary" onPress={() => dispatch(navigate({screen: 'orders'}))} />
        <Button
          label="View report"
          onPress={() => {
            if (orderId) {
              dispatch(fetchReport(orderId));
            }
            dispatch(navigate({screen: 'report'}));
          }}
        />
      </View>

      <Card style={{marginBottom: spacing.lg}}>
        <View style={styles.titleRow}>
          <Text style={styles.title}>Order {current.accession}</Text>
          <Badge label={current.status} tone={statusTone(current.status)} />
        </View>
        {patient ? (
          <Text style={styles.meta}>
            {patient.last_name}, {patient.first_name} · {patient.mrn} · {patient.sex}
            {patient.date_of_birth ? ` · DOB ${patient.date_of_birth}` : ''}
          </Text>
        ) : null}
        <Text style={styles.meta}>Ordered {new Date(current.ordered_at).toLocaleString()}</Text>
        {current.ordering_provider ? <Text style={styles.meta}>Provider: {current.ordering_provider}</Text> : null}

        <View style={styles.statusRow}>
          {STATUS_ACTIONS.map(s => (
            <View key={s} style={{marginRight: spacing.sm}}>
              <Button
                label={s}
                variant={current.status === s ? 'primary' : 'secondary'}
                onPress={() => orderId && dispatch(updateOrderStatus({id: orderId, status: s}))}
              />
            </View>
          ))}
        </View>
      </Card>

      {saveError ? <Banner message={saveError} /> : null}

      {(current.items ?? []).map(item => (
        <ResultRow key={item.id} orderId={current.id} item={item} saving={saving} />
      ))}
    </ScrollView>
  );
}

function ResultRow({orderId, item, saving}: {orderId: string; item: OrderTest; saving: boolean}) {
  const dispatch = useAppDispatch();
  const numeric = item.result_type === 'numeric';
  const existing = item.result;
  const initial = existing ? (numeric ? String(existing.value_numeric ?? '') : existing.value_text ?? '') : '';
  const [value, setValue] = useState(initial);

  // Re-sync the field when the order is refreshed (e.g. after saving a result),
  // so it shows the canonical saved value rather than a stale local one.
  useEffect(() => {
    setValue(initial);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [item.id, existing]);

  const save = () => {
    dispatch(
      enterResult({
        orderId,
        orderTestId: item.id,
        // Empty numeric input must be null, not Number('') === 0, which would
        // store a spurious 0 instead of being rejected as "value required".
        input: numeric
          ? {value_numeric: value.trim() === '' ? null : Number(value)}
          : {value_text: value},
      }),
    );
  };

  return (
    <Card style={styles.itemCard}>
      <View style={styles.itemHeader}>
        <Text style={styles.itemTitle}>
          {item.test_code} · {item.test_name}
        </Text>
        {existing ? <Badge label={flagLabel(existing.flag)} tone={flagTone(existing.flag)} /> : <Badge label="pending" tone="neutral" />}
      </View>
      <View style={styles.itemBody}>
        <View style={{flex: 1}}>
          <Field
            label={numeric ? `Value${item.unit ? ` (${item.unit})` : ''}` : 'Value'}
            value={value}
            onChangeText={setValue}
            keyboardType={numeric ? 'numeric' : 'default'}
            placeholder={numeric ? '0.0' : 'e.g. Negative'}
          />
        </View>
        <View style={styles.saveBtn}>
          <Button label={existing ? 'Update' : 'Save'} onPress={save} busy={saving} />
        </View>
      </View>
      {existing ? (
        <Text style={styles.refText}>
          {existing.reference_low !== null || existing.reference_high !== null
            ? `Reference: ${existing.reference_low ?? '−∞'} – ${existing.reference_high ?? '+∞'}`
            : existing.reference_text
              ? `Reference: ${existing.reference_text}`
              : 'No reference range applied'}
          {existing.performed_by ? ` · by ${existing.performed_by}` : ''}
        </Text>
      ) : null}
    </Card>
  );
}

// Convenience: the printable HTML report URL (open in a browser to print/export).
export function reportHtmlUrl(orderId: string): string {
  return `${getBaseURL()}/api/orders/${orderId}/report.html`;
}

const styles = StyleSheet.create({
  center: {flex: 1, alignItems: 'center', justifyContent: 'center'},
  headerRow: {flexDirection: 'row', justifyContent: 'space-between', marginBottom: spacing.md},
  titleRow: {flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center'},
  title: {fontSize: 20, fontWeight: '700', color: colors.text},
  meta: {fontSize: 13, color: colors.textMuted, marginTop: 2},
  statusRow: {flexDirection: 'row', flexWrap: 'wrap', marginTop: spacing.md},
  itemCard: {marginBottom: spacing.sm},
  itemHeader: {flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center'},
  itemTitle: {fontSize: 15, fontWeight: '600', color: colors.text},
  itemBody: {flexDirection: 'row', alignItems: 'flex-end', marginTop: spacing.sm, gap: spacing.sm},
  saveBtn: {paddingBottom: spacing.md},
  refText: {fontSize: 12, color: colors.textMuted, marginTop: 4},
});
