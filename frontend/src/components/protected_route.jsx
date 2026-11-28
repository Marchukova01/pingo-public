import { Navigate, Outlet } from 'react-router-dom';
import { useCurrentUser } from '../context/current_user_context.jsx';

export default function ProtectedRoute() {
    const { user, loading } = useCurrentUser();
    if (loading) return <div className="loader">Загрузка…</div>;
    if (!user) return <Navigate to="/login" replace />;
    return <Outlet />;
}