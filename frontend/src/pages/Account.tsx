import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { api, ApiError } from '../api'
import { useAuth } from '../auth'
import { Alert, Field } from '../components/ui'

export function Account() {
  const { user, signOut } = useAuth()
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [fields, setFields] = useState<Record<string, string>>({})
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  if (!user) return null
  const isDemo = user.is_demo
  const matches = confirm.trim() === user.org_name

  async function remove(ev: FormEvent) {
    ev.preventDefault()
    setBusy(true)
    setError('')
    setFields({})
    try {
      await api.deleteAccount(password, confirm)
      // Ao sair, o AppShell leva para /entrar, que mostra este aviso.
      signOut(isDemo ? 'Demonstração apagada.' : 'Conta e dados excluídos.')
    } catch (e) {
      if (e instanceof ApiError) {
        setFields(e.fields)
        if (e.code === 'wrong_password') setFields({ password: e.message })
        else if (e.code !== 'validation') setError(e.message)
      } else setError('Erro inesperado.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <div className="page-head">
        <div>
          <Link to="/painel" className="back">← Painel</Link>
          <h1>Minha conta</h1>
        </div>
      </div>

      <div className="account-grid">
        <section className="card">
          <h2>Dados da conta</h2>
          <dl className="facts">
            <dt>Assistência</dt><dd>{user.org_name}</dd>
            <dt>Nome</dt><dd>{user.name}</dd>
            <dt>E-mail</dt><dd>{user.is_demo ? 'conta de demonstração' : user.email}</dd>
          </dl>
          <p className="muted small">
            Saiba quais dados guardamos e por quê na <Link to="/privacidade">política de privacidade</Link>.
          </p>
        </section>

        <section className="card danger-card">
          <h2>{user.is_demo ? 'Apagar esta demonstração' : 'Excluir conta e todos os dados'}</h2>
          <p>
            Apaga <strong>na hora e para sempre</strong> a assistência, seus clientes, todas as ordens de serviço
            e o histórico. Os links de acompanhamento enviados aos clientes deixam de funcionar.
          </p>
          <form onSubmit={remove} noValidate>
            <Alert>{error}</Alert>
            {!user.is_demo && (
              <Field label="Sua senha" type="password" autoComplete="current-password" value={password}
                onChange={(e) => setPassword(e.target.value)} error={fields.password} />
            )}
            <Field label={`Para confirmar, digite: ${user.org_name}`} value={confirm} autoComplete="off"
              onChange={(e) => setConfirm(e.target.value)} error={fields.confirm_org_name} />
            <button className="btn btn-danger" disabled={busy || !matches || (!user.is_demo && !password)}>
              {busy ? 'Excluindo…' : user.is_demo ? 'Apagar demonstração' : 'Excluir tudo definitivamente'}
            </button>
          </form>
        </section>
      </div>
    </>
  )
}
