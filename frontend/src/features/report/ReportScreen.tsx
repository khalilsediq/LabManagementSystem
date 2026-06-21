import {useEffect} from 'react';
import {Linking, ScrollView, StyleSheet, Text, View} from 'react-native';

import {Badge, Button, Card, EmptyState} from '../../components/ui';
import {colors, spacing} from '../../theme';
import {useAppDispatch, useAppSelector} from '../../store/hooks';
import {navigate} from '../ui/uiSlice';
import {fetchReport} from '../orders/ordersSlice';
import {reportHtmlUrl} from '../orders/OrderDetailScreen';
import {flagTone} from '../orders/status';

export default function ReportScreen() {
  const dispatch = useAppDispatch();
  const orderId = useAppSelector(s => s.ui.selectedOrderId);
  const report = useAppSelector(s => s.orders.report);

  useEffect(() => {
    if (orderId && (!report || report.order.id !== orderId)) {
      dispatch(fetchReport(orderId));
    }
  }, [dispatch, orderId, report]);

  if (!report) {
    return (
      <View style={styles.center}>
        <EmptyState message="No report loaded. Open an order and choose “View report”." />
      </View>
    );
  }

  const p = report.patient;
  return (
    <ScrollView>
      <View style={styles.headerRow}>
        <Button
          label="← Order"
          variant="secondary"
          onPress={() => dispatch(navigate({screen: 'orderDetail', orderId: report.order.id}))}
        />
        <Button label="Open printable (HTML)" onPress={() => Linking.openURL(reportHtmlUrl(report.order.id))} />
      </View>

      <Card style={{marginBottom: spacing.lg}}>
        <Text style={styles.title}>Laboratory Report</Text>
        <Text style={styles.meta}>
          Accession {report.order.accession} · Status {report.order.status} · Generated{' '}
          {new Date(report.generated_at).toLocaleString()}
        </Text>
        <View style={styles.grid}>
          <Text style={styles.cell}>
            <Text style={styles.k}>Patient: </Text>
            {p.last_name}, {p.first_name}
          </Text>
          <Text style={styles.cell}>
            <Text style={styles.k}>MRN: </Text>
            {p.mrn}
          </Text>
          <Text style={styles.cell}>
            <Text style={styles.k}>Sex: </Text>
            {p.sex}
          </Text>
          <Text style={styles.cell}>
            <Text style={styles.k}>Age at order: </Text>
            {report.patient_age_at_order}
          </Text>
        </View>
        <View style={styles.summary}>
          <Badge label={`${report.resulted_count} / ${report.total_count} resulted`} />
          <View style={{width: spacing.sm}} />
          {report.abnormal_count > 0 ? (
            <Badge label={`${report.abnormal_count} abnormal`} tone="danger" />
          ) : (
            <Badge label="no abnormal flags" tone="ok" />
          )}
        </View>
      </Card>

      <Card>
        <View style={[styles.trow, styles.thead]}>
          <Text style={[styles.th, styles.cCode]}>Code</Text>
          <Text style={[styles.th, styles.cName]}>Test</Text>
          <Text style={[styles.th, styles.cVal]}>Result</Text>
          <Text style={[styles.th, styles.cRef]}>Reference</Text>
          <Text style={[styles.th, styles.cFlag]}>Flag</Text>
        </View>
        {report.lines.map((ln, i) => (
          <View key={i} style={styles.trow}>
            <Text style={[styles.td, styles.cCode]}>{ln.test_code}</Text>
            <Text style={[styles.td, styles.cName]}>{ln.test_name}</Text>
            <Text style={[styles.td, styles.cVal]}>
              {ln.resulted ? `${ln.value}${ln.unit ? ` ${ln.unit}` : ''}` : '—'}
            </Text>
            <Text style={[styles.td, styles.cRef, styles.muted]}>{ln.reference_text}</Text>
            <View style={styles.cFlag}>
              {ln.resulted ? <Badge label={ln.flag_label} tone={flagTone(ln.flag)} /> : <Text style={styles.muted}>pending</Text>}
            </View>
          </View>
        ))}
      </Card>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  center: {flex: 1, alignItems: 'center', justifyContent: 'center'},
  headerRow: {flexDirection: 'row', justifyContent: 'space-between', marginBottom: spacing.md},
  title: {fontSize: 20, fontWeight: '700', color: colors.text},
  meta: {fontSize: 13, color: colors.textMuted, marginTop: 2},
  grid: {flexDirection: 'row', flexWrap: 'wrap', marginTop: spacing.md},
  cell: {width: '50%', fontSize: 14, color: colors.text, marginBottom: 4},
  k: {color: colors.textMuted},
  summary: {flexDirection: 'row', marginTop: spacing.md},
  trow: {flexDirection: 'row', alignItems: 'center', paddingVertical: 7, borderBottomWidth: 1, borderBottomColor: colors.border},
  thead: {borderBottomWidth: 2},
  th: {fontSize: 12, fontWeight: '700', color: colors.textMuted},
  td: {fontSize: 13, color: colors.text},
  muted: {color: colors.textMuted},
  cCode: {width: 70},
  cName: {flex: 1},
  cVal: {width: 110},
  cRef: {width: 150},
  cFlag: {width: 90},
});
