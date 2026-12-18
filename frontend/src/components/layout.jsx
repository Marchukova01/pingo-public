import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useCurrentUser } from '../context/current_user_context';
import Logo from './logo.jsx';

export default function Layout() {
  const { user, logout } = useCurrentUser();
  const navigate = useNavigate();

  const handleLogout = async () => {
    await logout();
    navigate('/login', { replace: true });
  };

  return (
    <div className="app-shell">
      <header className="app-header">
        <div className="brand"> 
          <Logo size={28} />
          <span>PINGO</span>
        </div>
        <nav className="nav">
          <NavLink to="/subscriptions">Подписки</NavLink>
          <NavLink to="/calendar">Календарь</NavLink>
          <NavLink to="/analytics">Аналитика</NavLink>
          <NavLink to="/profile">Профиль</NavLink>
        </nav>
        <div className="user-block">
          <span className="username">{user?.userName}</span>
          <button className="btn btn-ghost" onClick={handleLogout}>
            Выйти
          </button>
        </div>
      </header>
      <main className="app-main">
        <Outlet />
      </main>
    </div>
  );
}
