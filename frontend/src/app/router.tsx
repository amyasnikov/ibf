import { createBrowserRouter } from 'react-router-dom';
import { FoundationPage } from '../pages/foundation-page';

export const router = createBrowserRouter([
  {
    path: '*',
    element: <FoundationPage />,
  },
]);
