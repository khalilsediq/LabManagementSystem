// Web preview harness. Renders the REAL feature screens and the REAL Redux store
// via react-native-web, talking to the live Go backend. This exists because the
// native react-native-windows build is blocked on this machine (no Visual
// Studio/MSBuild). Preview only — not the shipping target.
//
// Pick a screen with ?screen=patients|catalog|panels|orders|orderDetail|report
import {createRoot} from 'react-dom/client';
import {Provider} from 'react-redux';
import {StyleSheet, Text, View} from 'react-native';

import {store} from '../src/store';
import {colors, spacing} from '../src/theme';
import {navigate} from '../src/features/ui/uiSlice';
import type {Screen} from '../src/features/ui/uiSlice';
import {getBaseURL} from '../src/api/client';
import PatientsScreen from '../src/features/patients/PatientsScreen';
import CatalogScreen from '../src/features/catalog/CatalogScreen';
import PanelsScreen from '../src/features/panels/PanelsScreen';
import OrdersScreen from '../src/features/orders/OrdersScreen';
import OrderDetailScreen from '../src/features/orders/OrderDetailScreen';
import ReportScreen from '../src/features/report/ReportScreen';

const NAV = [
  {key: 'patients', label: 'Patients'},
  {key: 'catalog', label: 'Test Catalog'},
  {key: 'panels', label: 'Panels'},
  {key: 'orders', label: 'Orders'},
];

function screenComponent(screen: string) {
  switch (screen) {
    case 'catalog':
      return <CatalogScreen />;
    case 'panels':
      return <PanelsScreen />;
    case 'orders':
      return <OrdersScreen />;
    case 'orderDetail':
      return <OrderDetailScreen />;
    case 'report':
      return <ReportScreen />;
    default:
      return <PatientsScreen />;
  }
}

function activeTop(screen: string) {
  return screen === 'orderDetail' || screen === 'report' || screen === 'newOrder' ? 'orders' : screen;
}

function WebApp({screen}: {screen: string}) {
  const top = activeTop(screen);
  return (
    <Provider store={store}>
      <View style={styles.row}>
        <View style={styles.sidebar}>
          <Text style={styles.brand}>🧪 LabMS</Text>
          <Text style={styles.brandSub}>Lab Management System</Text>
          <View style={{height: spacing.lg}} />
          {NAV.map(it => (
            <View key={it.key} style={[styles.navItem, top === it.key && styles.navActive]}>
              <Text style={[styles.navText, top === it.key && styles.navTextActive]}>{it.label}</Text>
            </View>
          ))}
        </View>
        <View style={styles.main}>{screenComponent(screen)}</View>
      </View>
    </Provider>
  );
}

async function boot() {
  const screen = (new URLSearchParams(location.search).get('screen') || 'patients') as Screen;
  if (screen === 'orderDetail' || screen === 'report') {
    try {
      const res = await fetch(`${getBaseURL()}/api/orders?limit=1`);
      const data = await res.json();
      const orderId = data.items && data.items[0] ? data.items[0].id : null;
      store.dispatch(navigate({screen, orderId}));
    } catch {
      store.dispatch(navigate({screen}));
    }
  } else {
    store.dispatch(navigate({screen}));
  }
  const el = document.getElementById('root');
  if (el) {
    createRoot(el).render(<WebApp screen={screen} />);
  }
}

void boot();

const styles = StyleSheet.create({
  row: {flexDirection: 'row', height: '100%', backgroundColor: colors.bg},
  sidebar: {width: 220, backgroundColor: colors.sidebar, paddingVertical: spacing.xl, paddingHorizontal: spacing.lg},
  brand: {color: '#fff', fontSize: 20, fontWeight: '800'},
  brandSub: {color: colors.sidebarText, fontSize: 12, marginTop: 2},
  navItem: {paddingVertical: spacing.sm + 2, paddingHorizontal: spacing.md, borderRadius: 6, marginBottom: 4},
  navActive: {backgroundColor: colors.sidebarActive},
  navText: {color: colors.sidebarText, fontSize: 15},
  navTextActive: {color: '#fff', fontWeight: '700'},
  main: {flex: 1, padding: spacing.xl},
});
