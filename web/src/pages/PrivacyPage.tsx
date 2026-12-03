import { useDocumentTitle } from '@/hooks/useDocumentTitle'

// Política de privacidade. Os prazos de 12 meses valem para reportes e auditoria;
// manter em sincronia com o README e com docs/deploy.md.
export function PrivacyPage() {
  useDocumentTitle('Privacidade')
  return (
    <article className="max-w-prose space-y-6">
      <h1 className="type-title text-foreground">Privacidade</h1>
      <p>
        O Caminhos da Fé guarda o mínimo para você estudar e para o autor corrigir o conteúdo.
        Esta página diz o que fica guardado, para quê e por quanto tempo.
      </p>

      <section aria-labelledby="priv-conta" className="space-y-2">
        <h2 id="priv-conta" className="type-ui font-bold text-foreground">
          Sua conta e seu progresso
        </h2>
        <p>
          Com conta, guardamos seu e-mail, a senha (só um resumo criptografado, nunca o texto), o
          papel na plataforma e o que você estuda: lições concluídas, tentativas de quiz, favoritos,
          pontos de experiência e a última lição aberta. A finalidade é salvar e mostrar o seu
          progresso. Esses dados ficam até a conta ser excluída, e a exclusão apaga tudo isso junto. Não há
          exclusão pelo próprio site: ela é feita pelo autor a pedido, que você pode fazer pelo
          formulário “Reportar um problema”, disponível nas páginas de conteúdo.
        </p>
      </section>

      <section aria-labelledby="priv-reportes" className="space-y-2">
        <h2 id="priv-reportes" className="type-ui font-bold text-foreground">
          Reportes de erro no conteúdo
        </h2>
        <p>
          Quem usa “Reportar um problema” envia o texto e, se quiser, um e-mail para receber
          resposta. O e-mail é opcional, só o autor o lê e a finalidade é corrigir o conteúdo.
          Removemos os reportes após 12 meses.
        </p>
      </section>

      <section aria-labelledby="priv-auditoria" className="space-y-2">
        <h2 id="priv-auditoria" className="type-ui font-bold text-foreground">
          Registro de auditoria
        </h2>
        <p>
          Ações da administração (como publicar conteúdo ou mudar o papel de uma conta) ficam num
          registro de segurança e de prestação de contas. Ele guarda a conta de quem agiu e o alvo
          da ação, nunca e-mail nem dado de aprendizado. Removemos esse registro após 12 meses.
        </p>
      </section>

      <section aria-labelledby="priv-rastreio" className="space-y-2">
        <h2 id="priv-rastreio" className="type-ui font-bold text-foreground">
          Cookies, análise e endereço IP
        </h2>
        <p>
          Só usamos o cookie de sessão, para manter você conectado. Não há cookies de terceiros
          nem ferramentas externas de análise ou publicidade. Não gravamos IP em
          registro de acesso nem no banco: ele é usado apenas na memória do servidor, por pouco
          tempo, para limitar tentativas abusivas. O registro de erros do servidor web pode conter
          o IP em caso de falha, só para diagnóstico.
        </p>
      </section>

      <section aria-labelledby="priv-metricas" className="space-y-2">
        <h2 id="priv-metricas" className="type-ui font-bold text-foreground">
          Métricas de uso
        </h2>
        <p>
          Para saber como o estudo vai, o autor consulta números agregados e anônimos de quem tem
          conta: quantas pessoas concluíram lições ou fizeram quizzes por dia, quantas concluíram
          cada trilha e em quais perguntas mais se erra. Não há lista de pessoas e qualquer grupo
          com menos de 5 aparece só como “&lt;5”. Visitantes sem conta não são medidos, e quem só
          lê sem concluir nada também não entra nesses números.
        </p>
      </section>
    </article>
  )
}
