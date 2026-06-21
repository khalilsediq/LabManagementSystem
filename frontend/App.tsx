import {Pressable, SafeAreaView, StatusBar, StyleSheet, Text, View} from 'react-native';
import {Provider} from 'react-redux';

import {store} from './src/store';
import {useAppDispatch, useAppSelector} from './src/store/hooks';
import {navigate} from './src/features/ui/uiSlice';
import type {Screen} from './src/features/ui/uiSlice';
import {colors, spacing} from './src/theme';
import PatientsScreen from './src/features/patients/PatientsScreen';

const NAV: {key: Screen; label: string; phase1?: boolean}[] = [
  {key: 'patients', label: 'Patients'},
  {key: 'catalog', label: 'Test Catalog', phase1: true},
  {key: 'panels', label: 'Panels', phase1: true},
  {key: 'orders', label: 'Orders', phase1: true},
];

function Sidebar() {
  const dispatch = useAppDispatch();
  const screen = useAppSelector(s => s.ui.screen);
  return (
    <View style={styles.sidebar}>
      <Text style={styles.brand}>🧪 LabMS</Text>
      <Text style={styles.brandSub}>Lab Management System</Text>
      <View style={{height: spacing.lg}} />
      {NAV.map(item => {
        const active = screen === item.key;
        return (
          <Pressable
            key={item.key}
            onPress={() => dispatch(navigate({screen: item.key}))}
            style={[styles.navItem, active && styles.navItemActive]}>
            <Text style={[styles.navText, active && styles.navTextActive]}>{item.label}</Text>
          </Pressable>
        );
      })}
    </View>
  );
}

function Placeholder({title}: {title: string}) {
  return (
    <View style={styles.placeholder}>
      <Text style={styles.placeholderTitle}>{title}</Text>
      <Text style={styles.placeholderText}>
        This screen is delivered in Phase 1 (test catalog, panels, orders, result entry and
        reports). The Patients screen demonstrates the full Redux ↔ backend round-trip.
      </Text>
    </View>
  );
}

function Content() {
  const screen = useAppSelector(s => s.ui.screen);
  switch (screen) {
    case 'patients':
      return <PatientsScreen />;
    case 'catalog':
      return <Placeholder title="Test Catalog" />;
    case 'panels':
      return <Placeholder title="Panels" />;
    case 'orders':
      return <Placeholder title="Orders" />;
    default:
      return <PatientsScreen />;
  }
}

function Shell() {
  return (
    <SafeAreaView style={styles.root}>
      <StatusBar barStyle="light-content" />
      <View style={styles.appRow}>
        <Sidebar />
        <View style={styles.main}>
          <Content />
        </View>
      </View>
    </SafeAreaView>
  );
}

export default function App() {
  return (
    <Provider store={store}>
      <Shell />
    </Provider>
  );
}

const styles = StyleSheet.create({
  root: {flex: 1, backgroundColor: colors.bg},
  appRow: {flex: 1, flexDirection: 'row'},
  sidebar: {width: 220, backgroundColor: colors.sidebar, paddingVertical: spacing.xl, paddingHorizontal: spacing.lg},
  brand: {color: '#fff', fontSize: 20, fontWeight: '800'},
  brandSub: {color: colors.sidebarText, fontSize: 12, marginTop: 2},
  navItem: {paddingVertical: spacing.sm + 2, paddingHorizontal: spacing.md, borderRadius: 6, marginBottom: 4},
  navItemActive: {backgroundColor: colors.sidebarActive},
  navText: {color: colors.sidebarText, fontSize: 15},
  navTextActive: {color: '#fff', fontWeight: '700'},
  main: {flex: 1, padding: spacing.xl},
  placeholder: {flex: 1, alignItems: 'center', justifyContent: 'center', padding: spacing.xl},
  placeholderTitle: {fontSize: 22, fontWeight: '700', color: colors.text, marginBottom: spacing.sm},
  placeholderText: {fontSize: 14, color: colors.textMuted, textAlign: 'center', maxWidth: 480, lineHeight: 20},
});
