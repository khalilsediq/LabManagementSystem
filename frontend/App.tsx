import {Pressable, SafeAreaView, StatusBar, StyleSheet, Text, View} from 'react-native';
import {Provider} from 'react-redux';

import {store} from './src/store';
import {useAppDispatch, useAppSelector} from './src/store/hooks';
import {navigate} from './src/features/ui/uiSlice';
import type {Screen} from './src/features/ui/uiSlice';
import {colors, spacing} from './src/theme';
import PatientsScreen from './src/features/patients/PatientsScreen';
import CatalogScreen from './src/features/catalog/CatalogScreen';
import PanelsScreen from './src/features/panels/PanelsScreen';
import OrdersScreen from './src/features/orders/OrdersScreen';
import OrderDetailScreen from './src/features/orders/OrderDetailScreen';
import ReportScreen from './src/features/report/ReportScreen';

const NAV: {key: Screen; label: string}[] = [
  {key: 'patients', label: 'Patients'},
  {key: 'catalog', label: 'Test Catalog'},
  {key: 'panels', label: 'Panels'},
  {key: 'orders', label: 'Orders'},
];

function Sidebar() {
  const dispatch = useAppDispatch();
  const screen = useAppSelector(s => s.ui.screen);
  // Order detail/report are sub-screens of Orders; keep Orders highlighted there.
  const activeTop: Screen = screen === 'orderDetail' || screen === 'report' || screen === 'newOrder' ? 'orders' : screen;
  return (
    <View style={styles.sidebar}>
      <Text style={styles.brand}>🧪 LabMS</Text>
      <Text style={styles.brandSub}>Lab Management System</Text>
      <View style={{height: spacing.lg}} />
      {NAV.map(item => {
        const active = activeTop === item.key;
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

function Content() {
  const screen = useAppSelector(s => s.ui.screen);
  switch (screen) {
    case 'patients':
      return <PatientsScreen />;
    case 'catalog':
      return <CatalogScreen />;
    case 'panels':
      return <PanelsScreen />;
    case 'orders':
    case 'newOrder':
      return <OrdersScreen />;
    case 'orderDetail':
      return <OrderDetailScreen />;
    case 'report':
      return <ReportScreen />;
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
});
