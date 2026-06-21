/**
 * Entry point. Registers the root component with React Native's AppRegistry.
 * react-native-windows uses this same entry to host the app in a Windows window.
 */
import {AppRegistry} from 'react-native';
import App from './App';
import {name as appName} from './app.json';

AppRegistry.registerComponent(appName, () => App);
