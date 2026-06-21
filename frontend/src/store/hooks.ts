import {useDispatch, useSelector} from 'react-redux';
import type {TypedUseSelectorHook} from 'react-redux';

import type {AppDispatch, RootState} from './index';

// Pre-typed versions of the react-redux hooks so components get full type
// inference for state and dispatch.
export const useAppDispatch = () => useDispatch<AppDispatch>();
export const useAppSelector: TypedUseSelectorHook<RootState> = useSelector;
