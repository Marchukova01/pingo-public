import { Navigate, Route, Routes } from 'react-router-dom';
import Layout from './components/layout.jsx';
import ProtectedRoute from './components/protected_route.jsx';
import LoginPage from './pages/login_page.jsx';
import OnboardingPage from './pages/onboarding_page.jsx';
import ProfilePage from './pages/profile_page.jsx';
import SubscriptionsPage from './pages/subscription_page.jsx';
import SubscriptionDetailPage from './pages/subscription_detail_page.jsx';

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<OnboardingPage />} />

      <Route element={<ProtectedRoute />}>
        <Route element={<Layout />}>
          <Route path="/" element={<Navigate to="/subscriptions" replace />} />
          <Route path="/subscriptions" element={<SubscriptionsPage />} />
          <Route path="/subscriptions/:id" element={<SubscriptionDetailPage />} />
          <Route path="/profile" element={<ProfilePage />} />
          <Route path="*" element={<Navigate to="/subscriptions" replace />} />
        </Route>
      </Route>
    </Routes>
  );
}
