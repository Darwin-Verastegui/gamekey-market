import { createBrowserRouter } from 'react-router-dom';

import { AppLayout } from './layout/AppLayout';
import { HomePage } from '@/features/home/HomePage';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <AppLayout />,
    children: [{ index: true, element: <HomePage /> }],
  },
]);
