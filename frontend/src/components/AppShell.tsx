import { NavLink, Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../auth'
import { Logo, Spinner } from './ui'

export function AppShell() {
  const { user, loading, signOut } = useAuth()
  if (loading) return <div className="center-page"><Spinner /></div>
  if (!user) return <Navigate to="/entrar" replace />

  return (
    <div className="shell">
      <header className="topbar">
        <div className="topbar-inner">
          <Logo to="/painel" />
          <nav className="topnav">
            <NavLink to="/painel" end>Painel</NavLink>
            <NavLink to="/ordens/nova" className="btn btn-accent btn-sm">+ Nova OS</NavLink>
          </nav>
          <div className="topbar-user">
            <span className="org-name">{user.org_name}</span>
            <button className="btn-link" onClick={signOut}>Sair</button>
          </div>
        </div>
      </header>
      {user.is_demo && (
        <div className="demo-banner">
          Você está na <strong>conta demo</strong>: fique à vontade para mexer. Os dados são recriados a cada 6 horas.
        </div>
      )}
      <main className="container">
        <Outlet />
      </main>
    </div>
  )
}
