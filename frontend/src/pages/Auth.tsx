import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { api, ApiError } from '../api'
import { useAuth } from '../auth'
import { Alert, Field, Logo } from '../components/ui'

function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="auth-page">
      <section className="auth-hero">
        <Logo />
        <h1>Ordens de serviço sem papel, sem planilha e sem cliente ligando para perguntar “já ficou pronto?”</h1>
        <ul className="hero-points">
          <li><strong>Fluxo de status com regras:</strong> recebido → análise → aprovação → reparo → pronto → entregue.</li>
          <li><strong>Link de acompanhamento</strong> para mandar ao cliente pelo WhatsApp.</li>
          <li><strong>Multiempresa:</strong> cada assistência vê só os próprios dados.</li>
        </ul>
        <p className="hero-stack">Go · PostgreSQL · React · TypeScript · Docker</p>
      </section>
      <section className="auth-panel">
        {children}
        <p className="legal">Projeto de portfólio · <Link to="/privacidade">Privacidade</Link></p>
      </section>
    </div>
  )
}

export function Login() {
  const { user, notice, signIn } = useAuth()
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState<'' | 'form' | 'demo'>('')

  if (user) return <Navigate to="/painel" replace />

  async function go(kind: 'form' | 'demo') {
    setBusy(kind)
    setError('')
    try {
      signIn(kind === 'demo' ? await api.demo() : await api.login(email, password))
      navigate('/painel')
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Erro inesperado.')
    } finally {
      setBusy('')
    }
  }

  function submit(ev: FormEvent) {
    ev.preventDefault()
    go('form')
  }

  return (
    <AuthLayout>
      <div className="card auth-card">
        <Alert tone="info">{notice}</Alert>
        <h2>Experimente agora</h2>
        <p className="muted">Uma assistência fictícia só sua, com ordens em todas as etapas. Sem cadastro.</p>
        <button className="btn btn-accent btn-block" onClick={() => go('demo')} disabled={!!busy}>
          {busy === 'demo' ? 'Preparando sua demo…' : 'Entrar na conta demo'}
        </button>

        <div className="divider"><span>ou com sua conta</span></div>

        <form onSubmit={submit} noValidate>
          <Alert>{error}</Alert>
          <Field label="E-mail" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          <Field label="Senha" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          <button className="btn btn-primary btn-block" disabled={!!busy}>{busy === 'form' ? 'Entrando…' : 'Entrar'}</button>
        </form>
        <p className="auth-switch">Ainda não tem conta? <Link to="/cadastro">Cadastre sua assistência</Link></p>
      </div>
    </AuthLayout>
  )
}

export function Register() {
  const { user, signIn } = useAuth()
  const navigate = useNavigate()
  const [form, setForm] = useState({ org_name: '', name: '', email: '', password: '' })
  const [fields, setFields] = useState<Record<string, string>>({})
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  if (user) return <Navigate to="/painel" replace />

  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm({ ...form, [k]: e.target.value })

  async function submit(ev: FormEvent) {
    ev.preventDefault()
    setBusy(true)
    setError('')
    setFields({})
    try {
      signIn(await api.register(form))
      navigate('/painel')
    } catch (err) {
      if (err instanceof ApiError) {
        setFields(err.fields)
        setError(err.code === 'validation' ? '' : err.message)
      } else setError('Erro inesperado.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout>
      <div className="card auth-card">
        <h2>Cadastre sua assistência</h2>
        <p className="muted">Leva menos de um minuto.</p>
        <div className="notice small">
          Este é um <strong>projeto de portfólio</strong>: não cadastre dados reais de clientes.
          Veja a <Link to="/privacidade">política de privacidade</Link>.
        </div>
        <form onSubmit={submit} noValidate>
          <Alert>{error}</Alert>
          <Field label="Nome da assistência" value={form.org_name} onChange={set('org_name')} error={fields.org_name} />
          <Field label="Seu nome" autoComplete="name" value={form.name} onChange={set('name')} error={fields.name} />
          <Field label="E-mail" type="email" autoComplete="email" value={form.email} onChange={set('email')} error={fields.email} />
          <Field label="Senha" type="password" autoComplete="new-password" value={form.password} onChange={set('password')}
            error={fields.password} hint="Mínimo de 8 caracteres" />
          <button className="btn btn-primary btn-block" disabled={busy}>{busy ? 'Criando…' : 'Criar conta'}</button>
        </form>
        <p className="auth-switch">Já tem conta? <Link to="/entrar">Entrar</Link></p>
      </div>
    </AuthLayout>
  )
}
