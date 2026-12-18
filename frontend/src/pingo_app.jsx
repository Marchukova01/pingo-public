import { Navigate, Route, Routes } from 'react-router-dom';
import Layout from './components/layout.jsx';
import ProtectedRoute from './components/protected_route.jsx';
import LoginPage from './pages/login_page.jsx';
import PasswordRecoveryPage from './pages/password_recovery_page.jsx';
import OnboardingPage from './pages/onboarding_page.jsx';
import ProfilePage from './pages/profile_page.jsx';
import SubscriptionsPage from './pages/subscriptions_page.jsx';
import SubscriptionDetailPage from './pages/subscription_detail_page.jsx';
import CalendarPage from './pages/calendar_page.jsx';
import ThemeToggle from './components/theme_toggle.jsx';
import AnalyticsPage from './pages/analytics_page.jsx';

export default function App() {
  return (
    <>
      <ThemeToggle />
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/recover-password" element={<PasswordRecoveryPage />} />
        <Route path="/register" element={<OnboardingPage />} />

        <Route element={<ProtectedRoute />}>
          <Route element={<Layout />}>
            <Route path="/" element={<Navigate to="/subscriptions" replace />} />
            <Route path="/subscriptions" element={<SubscriptionsPage />} />
            <Route path="/subscriptions/:id" element={<SubscriptionDetailPage />} />
            <Route path="/calendar" element={<CalendarPage />} />
            <Route path="/analytics" element={<AnalyticsPage />} />
            <Route path="/profile" element={<ProfilePage />} />
            <Route path="*" element={<Navigate to="/subscriptions" replace />} />
          </Route>
        </Route>
      </Routes>
    </>
  );
}
