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
            <NavLink to="/conta" className="org-name" title="Minha conta">{user.org_name}</NavLink>
            <button className="btn-link" onClick={() => signOut()}>Sair</button>
          </div>
        </div>
      </header>
      {user.is_demo && (
        <div className="demo-banner">
          Esta é a <strong>sua demonstração</strong>: só você vê estes dados, e eles são apagados em até 6 horas.{' '}
          <NavLink to="/conta">Apagar agora</NavLink>
        </div>
      )}
      <main className="container">
        <Outlet />
      </main>
    </div>
  )
}
