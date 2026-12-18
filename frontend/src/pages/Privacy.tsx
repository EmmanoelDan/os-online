import { Link } from 'react-router-dom'
import { Logo } from '../components/ui'

const REPO = 'https://github.com/EmmanoelDan/os-online'

export function Privacy() {
  return (
    <div className="doc-page">
      <header className="doc-head">
        <Logo />
      </header>
      <article className="card doc">
        <h1>Política de privacidade</h1>
        <p className="muted">Última atualização: 17 de dezembro de 2026</p>

        <div className="notice">
          O OS Online é um <strong>projeto de portfólio</strong>, não um serviço comercial. Use para testar e avaliar o
          código. <strong>Não cadastre dados reais de clientes.</strong>
        </div>

        <h2>Que dados guardamos</h2>
        <ul>
          <li><strong>Da sua conta:</strong> nome da assistência, seu nome, e-mail e senha. A senha é guardada só como hash (PBKDF2), nunca em texto.</li>
          <li><strong>Que você cadastra:</strong> nome e telefone dos clientes da assistência, aparelhos, defeitos, diagnósticos, valores e o histórico de cada ordem de serviço.</li>
          <li><strong>Registros técnicos:</strong> endereço IP, rota acessada, horário e resultado de cada requisição, para segurança (limitar tentativas de login) e para investigar erros.</li>
        </ul>

        <h2>Para que usamos</h2>
        <p>Só para o sistema funcionar e ficar seguro. Não usamos os dados para publicidade, não vendemos e não compartilhamos com terceiros além da infraestrutura abaixo.</p>

        <h2>Onde ficam</h2>
        <ul>
          <li><strong>Render:</strong> hospedagem da aplicação e dos registros técnicos.</li>
          <li><strong>Neon:</strong> banco de dados PostgreSQL.</li>
        </ul>
        <p>Os dois provedores podem processar os dados fora do Brasil.</p>

        <h2>O que o cliente final vê</h2>
        <p>
          O link de acompanhamento mostra o nome da assistência, o aparelho, o número da ordem, o status, as mensagens
          escritas para o cliente e, quando aguardando aprovação, o orçamento. Ele <strong>não</strong> mostra nome nem
          telefone do cliente, o diagnóstico interno, o histórico de valores nem quem fez cada alteração.
        </p>

        <h2>Por quanto tempo</h2>
        <ul>
          <li><strong>Demonstrações:</strong> apagadas automaticamente em até 6 horas.</li>
          <li><strong>Contas:</strong> até você excluir.</li>
        </ul>

        <h2>Seus direitos (LGPD)</h2>
        <p>
          Você pode ver seus dados no painel e <strong>excluir a conta com todos os dados a qualquer momento</strong>,
          em <Link to="/conta">Minha conta</Link>. A exclusão é imediata e definitiva. Para outras solicitações, abra uma
          issue em <a href={REPO + '/issues'}>{REPO.replace('https://', '')}</a>.
        </p>

        <h2>Cookies</h2>
        <p>Não usamos cookies nem rastreadores. A sessão fica guardada no armazenamento local do seu navegador e é apagada ao sair.</p>
      </article>
      <p className="track-footer"><Link to="/">Voltar ao OS Online</Link></p>
    </div>
  )
}
