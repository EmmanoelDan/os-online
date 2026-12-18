import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider } from './auth'
import { AppShell } from './components/AppShell'
import { Account } from './pages/Account'
import { Login, Register } from './pages/Auth'
import { Privacy } from './pages/Privacy'
import { Dashboard } from './pages/Dashboard'
import { NewOrder } from './pages/NewOrder'
import { OrderDetail } from './pages/OrderDetail'
import { Track } from './pages/Track'

export function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <Routes>
          <Route path="/" element={<Navigate to="/entrar" replace />} />
          <Route path="/entrar" element={<Login />} />
          <Route path="/cadastro" element={<Register />} />
          <Route path="/acompanhar/:code" element={<Track />} />
          <Route path="/privacidade" element={<Privacy />} />
          <Route element={<AppShell />}>
            <Route path="/painel" element={<Dashboard />} />
            <Route path="/ordens/nova" element={<NewOrder />} />
            <Route path="/ordens/:id" element={<OrderDetail />} />
            <Route path="/conta" element={<Account />} />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </AuthProvider>
    </BrowserRouter>
  )
}
